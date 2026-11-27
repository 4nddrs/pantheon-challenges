package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

// Manifest is the typed view of challenge.yaml. The authoritative contract is
// schemas/challenge.schema.json; these structs exist so the tool can reason
// about already-validated data without re-parsing maps.
type Manifest struct {
	SpecVersion   string     `yaml:"spec_version"`
	ID            string     `yaml:"id"`
	Version       string     `yaml:"version"`
	Title         string     `yaml:"title"`
	Subtitle      string     `yaml:"subtitle"`
	Description   string     `yaml:"description"`
	Category      string     `yaml:"category"`
	Difficulty    string     `yaml:"difficulty"`
	Authors       []string   `yaml:"authors"`
	License       string     `yaml:"license"`
	EstimatedTime *int       `yaml:"estimated_time"`
	Tags          []string   `yaml:"tags"`
	Requirements  []string   `yaml:"requirements"`
	Instructions  string     `yaml:"instructions"`
	Hints         string     `yaml:"hints"`
	Languages     []Language `yaml:"languages"`
	Validation    Limits     `yaml:"validation"`
}

// Language binds one language to the parts of the package that implement it.
// The manifest never names a command; Runner selects the conventions.
type Language struct {
	ID      string `yaml:"id"`
	Name    string `yaml:"name"`
	Runner  string `yaml:"runner"`
	Starter string `yaml:"starter"`
	Tests   string `yaml:"tests"`
}

// Limits bounds a test run. The runner decides how to build and test.
type Limits struct {
	TimeoutSeconds int  `yaml:"timeout_seconds"`
	MaxOutputBytes *int `yaml:"max_output_bytes"`
}

// Challenge is a discovered, parsed, schema-valid challenge version.
type Challenge struct {
	Manifest *Manifest
	// Dir is the absolute path to the version directory.
	Dir string
	// RelDir is repository-relative, for messages and package paths.
	RelDir string
	// YamlPath is the path to challenge.yaml, for messages.
	YamlPath string
}

// loadManifest reads and parses a manifest, rejecting duplicate keys and
// non-mapping documents before schema validation ever runs.
func loadManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var probe any
	dec := yaml.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&probe); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}
	if _, ok := probe.(map[string]any); !ok {
		return nil, fmt.Errorf("manifest must be a YAML mapping at the top level")
	}

	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("invalid manifest: %w", err)
	}
	return &m, nil
}

// manifestAsJSONValue converts YAML to a JSON-compatible value so the schema
// validator sees the same types a JSON consumer would.
func manifestAsJSONValue(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}
	raw = normalizeYAML(raw)

	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("manifest is not representable as JSON: %w", err)
	}
	return jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
}

// normalizeYAML converts the map[any]any that older YAML libraries produce into
// map[string]any, which json.Marshal requires.
func normalizeYAML(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = normalizeYAML(val)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[fmt.Sprint(k)] = normalizeYAML(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = normalizeYAML(val)
		}
		return out
	default:
		return v
	}
}

// compileSchemaFile compiles a JSON Schema from disk. Format assertions are
// enabled so date-time and uri fields are actually checked.
func compileSchemaFile(path string) (*jsonschema.Schema, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	doc, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		return nil, fmt.Errorf("%s: invalid JSON: %w", path, err)
	}

	c := jsonschema.NewCompiler()
	c.AssertFormat()

	url := filepath.ToSlash(path)
	if err := c.AddResource(url, doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return c.Compile(url)
}
