package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// The categories and difficulties are closed vocabularies in spec 1.0. They are
// duplicated here only to produce a better error message than "no enum match".
var knownCategories = []string{
	"algorithms", "data-structures", "systems", "operating-systems",
	"networking", "compilers", "databases", "low-level", "creative-coding",
}

var knownRunners = []string{"go", "c", "rust", "python", "javascript"}

// allowedTopLevel lists the entries a challenge version directory may contain.
var allowedTopLevel = map[string]bool{
	"challenge.yaml": true,
	"starter":        true,
	"tests":          true,
	"assets":         true,
}

// ignoredTopLevel holds entries that are never package content but are common in
// a working tree. They are skipped rather than rejected.
var ignoredTopLevel = map[string]bool{
	".DS_Store": true,
	".git":      true,
}

// Validator validates the whole content repository.
type Validator struct {
	root            string
	challengeSchema *jsonschema.Schema
	catalogSchema   *jsonschema.Schema
	printer         *message.Printer
}

// NewValidator loads the repository's own schemas. Validating content against
// the schemas shipped in the same repository is deliberate: there is one copy of
// the contract in the content repository, and Core pins its own copy by digest.
func NewValidator(root string) (*Validator, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return nil, fmt.Errorf("root %q: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("root %q is not a directory", root)
	}

	challengeSchemaPath := filepath.Join(absRoot, "schemas", "challenge.schema.json")
	challengeSchema, err := compileSchemaFile(challengeSchemaPath)
	if err != nil {
		return nil, fmt.Errorf("cannot load challenge schema: %w", err)
	}

	catalogSchemaPath := filepath.Join(absRoot, "catalog.schema.json")
	catalogSchema, err := compileSchemaFile(catalogSchemaPath)
	if err != nil {
		return nil, fmt.Errorf("cannot load catalog schema: %w", err)
	}

	return &Validator{
		root:            absRoot,
		challengeSchema: challengeSchema,
		catalogSchema:   catalogSchema,
		printer:         message.NewPrinter(language.English),
	}, nil
}

// ChallengesDir is the absolute path to the challenges root.
func (v *Validator) ChallengesDir() string { return filepath.Join(v.root, "challenges") }

// ValidateAll validates every challenge version and the committed catalog.
// A problem in one challenge never hides a problem in another.
func (v *Validator) ValidateAll() ([]*Challenge, []Problem) {
	var challenges []*Challenge
	var problems []Problem

	entries, err := os.ReadDir(v.ChallengesDir())
	if err != nil {
		return nil, []Problem{problem("challenges/", "cannot read challenges directory: %v", err)}
	}

	// Detect duplicate ids across case-insensitive filesystems before per-id work.
	seenID := make(map[string]string)
	seenVersion := make(map[string]string)

	for _, e := range entries {
		if !e.IsDir() {
			if ignoredTopLevel[e.Name()] {
				continue
			}
			problems = append(problems, problem("challenges/"+e.Name(),
				"unexpected file at this level; challenges must be directories named by challenge id"))
			continue
		}
		idDir := e.Name()
		idLower := strings.ToLower(idDir)
		if prev, dup := seenID[idLower]; dup {
			problems = append(problems, problem("challenges/"+idDir,
				"duplicate challenge id: also defined by %q (ids are unique case-insensitively)", prev))
			continue
		}
		seenID[idLower] = idDir

		if err := validateIDShape(idDir); err != nil {
			problems = append(problems, problem("challenges/"+idDir, "%v", err))
			continue
		}

		versionDirs, err := os.ReadDir(filepath.Join(v.ChallengesDir(), idDir))
		if err != nil {
			problems = append(problems, problem("challenges/"+idDir, "cannot read: %v", err))
			continue
		}
		if len(versionDirs) == 0 {
			problems = append(problems, problem("challenges/"+idDir,
				"contains no version directories (expected e.g. 1.0.0)"))
			continue
		}

		for _, vd := range versionDirs {
			relDir := idDir + "/" + vd.Name()
			if !vd.IsDir() {
				problems = append(problems, problem("challenges/"+relDir,
					"expected a version directory"))
				continue
			}
			if err := isValidSemver(vd.Name()); err != nil {
				problems = append(problems, problem("challenges/"+relDir,
					"version directory name is not SemVer: %v", err))
				continue
			}
			key := idLower + "@" + strings.ToLower(vd.Name())
			if prev, dup := seenVersion[key]; dup {
				problems = append(problems, problem("challenges/"+relDir,
					"duplicate challenge version: also defined by %q", prev))
				continue
			}
			seenVersion[key] = relDir

			before := len(problems)
			c, probs := v.validateOne(filepath.Join(v.ChallengesDir(), idDir, vd.Name()), "challenges/"+relDir)
			problems = append(problems, probs...)
			if len(problems) == before && c != nil {
				challenges = append(challenges, c)
			}
		}
	}

	// Guard against drift between the committed catalog and the content.
	problems = append(problems, v.validateCommittedCatalog()...)

	sort.Slice(challenges, func(i, j int) bool {
		if challenges[i].Manifest.ID != challenges[j].Manifest.ID {
			return challenges[i].Manifest.ID < challenges[j].Manifest.ID
		}
		return compareSemver(challenges[i].Manifest.Version, challenges[j].Manifest.Version) < 0
	})

	return challenges, problems
}

func validateIDShape(id string) error {
	if len(id) < 3 {
		return fmt.Errorf("challenge id %q is too short (minimum 3 characters)", id)
	}
	if len(id) > 64 {
		return fmt.Errorf("challenge id %q is too long (maximum 64 characters)", id)
	}
	for i, r := range id {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || (r == '-' && i > 0 && i < len(id)-1)
		if !ok {
			return fmt.Errorf("challenge id %q must be lowercase alphanumeric words separated by single hyphens", id)
		}
	}
	if strings.Contains(id, "--") {
		return fmt.Errorf("challenge id %q must not contain consecutive hyphens", id)
	}
	return nil
}

// validateOne performs the semantic checks the schema cannot express: agreement
// between directory names and the manifest, file existence, containment, and
// runner/language consistency.
func (v *Validator) validateOne(dir, relDir string) (*Challenge, []Problem) {
	var problems []Problem
	yamlPath := filepath.Join(dir, "challenge.yaml")

	if info, err := os.Stat(yamlPath); err != nil || info.IsDir() {
		return nil, []Problem{problem(relDir+"/", "missing challenge.yaml")}
	}

	m, err := loadManifest(yamlPath)
	if err != nil {
		return nil, []Problem{problem(relDir+"/challenge.yaml", "%v", err)}
	}

	// Schema validation first: everything downstream may assume a valid shape.
	value, err := manifestAsJSONValue(yamlPath)
	if err != nil {
		return nil, []Problem{problem(relDir+"/challenge.yaml", "%v", err)}
	}
	if err := v.challengeSchema.Validate(value); err != nil {
		return nil, schemaProblems(relDir+"/challenge.yaml", err, v.printer)
	}

	idDir := filepath.Base(filepath.Dir(dir))
	versionDir := filepath.Base(dir)

	if m.ID != idDir {
		problems = append(problems, problem(relDir+"/challenge.yaml",
			"id %q does not match its directory name %q", m.ID, idDir))
	}
	if m.Version != versionDir {
		problems = append(problems, problem(relDir+"/challenge.yaml",
			"version %q does not match its directory name %q", m.Version, versionDir))
	}
	if m.SpecVersion != "1.0" {
		problems = append(problems, problem(relDir+"/challenge.yaml",
			"spec_version %q is not supported by this tool (supported: 1.0)", m.SpecVersion))
	}

	problems = append(problems, validateTopLevel(dir, relDir)...)
	problems = append(problems, validateMarkdownRefs(dir, relDir, m)...)
	problems = append(problems, v.validateLanguages(dir, relDir, m)...)

	if links, err := findSymlinks(dir); err != nil {
		problems = append(problems, problem(relDir+"/", "cannot scan for symlinks: %v", err))
	} else if len(links) > 0 {
		problems = append(problems, problem(relDir+"/",
			"symlinks are not allowed in a challenge package (found %s)", strings.Join(links, ", ")))
	}

	if len(problems) > 0 {
		return nil, problems
	}
	return &Challenge{Manifest: m, Dir: dir, RelDir: relDir, YamlPath: yamlPath}, nil
}

// validateTopLevel rejects files that would ship but are not part of the
// package contract. Silent extras are how a package stops being reproducible.
func validateTopLevel(dir, relDir string) []Problem {
	var problems []Problem
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []Problem{problem(relDir+"/", "cannot read: %v", err)}
	}
	hasMarkdown := false
	for _, e := range entries {
		name := e.Name()
		if ignoredTopLevel[name] {
			continue
		}
		if allowedTopLevel[name] {
			if strings.HasSuffix(name, ".md") {
				hasMarkdown = true
			}
			continue
		}
		if strings.HasSuffix(name, ".md") && !e.IsDir() {
			hasMarkdown = true
			continue
		}
		problems = append(problems, problem(relDir+"/"+name,
			"unexpected entry; allowed at this level: challenge.yaml, *.md, starter/, tests/, assets/"))
	}
	if !hasMarkdown {
		problems = append(problems, problem(relDir+"/",
			"no Markdown instructions found; declare them with the instructions field"))
	}
	return problems
}

func validateMarkdownRefs(dir, relDir string, m *Manifest) []Problem {
	var problems []Problem

	check := func(field, rel string, required bool) {
		if rel == "" {
			if required {
				problems = append(problems, problem(relDir+"/challenge.yaml",
					"%s is required but empty", field))
			}
			return
		}
		if !strings.HasSuffix(strings.ToLower(rel), ".md") {
			problems = append(problems, problem(relDir+"/challenge.yaml",
				"%s must reference a Markdown file ending in .md", field))
			return
		}
		full, err := resolveWithin(dir, rel)
		if err != nil {
			problems = append(problems, problem(relDir+"/challenge.yaml", "%s: %v", field, err))
			return
		}
		info, err := os.Stat(full)
		if err != nil {
			problems = append(problems, problem(relDir+"/challenge.yaml",
				"%s references %q, which does not exist", field, rel))
			return
		}
		if info.IsDir() {
			problems = append(problems, problem(relDir+"/challenge.yaml",
				"%s references %q, which is a directory", field, rel))
			return
		}
		if info.Size() == 0 {
			problems = append(problems, problem(relDir+"/challenge.yaml",
				"%s references %q, which is empty", field, rel))
			return
		}
		for _, lang := range m.Languages {
			if isNested(rel, lang.Starter) || isNested(rel, lang.Tests) {
				problems = append(problems, problem(relDir+"/challenge.yaml",
					"%s must not live inside a starter or tests directory", field))
				return
			}
		}
	}

	check("instructions", m.Instructions, true)
	check("hints", m.Hints, false)
	return problems
}

func (v *Validator) validateLanguages(dir, relDir string, m *Manifest) []Problem {
	var problems []Problem
	seen := make(map[string]bool)

	for i, lang := range m.Languages {
		field := fmt.Sprintf("languages[%d]", i)

		if seen[lang.ID] {
			problems = append(problems, problem(relDir+"/challenge.yaml",
				"%s: language %q is declared more than once", field, lang.ID))
		}
		seen[lang.ID] = true

		// Spec 1.0 maps one language to exactly one runner. Keeping them equal
		// means a reader never has to consult a compatibility table.
		if lang.Runner != lang.ID {
			problems = append(problems, problem(relDir+"/challenge.yaml",
				"%s: runner %q must equal language id %q in spec 1.0", field, lang.Runner, lang.ID))
		}

		if lang.Starter == lang.Tests {
			problems = append(problems, problem(relDir+"/challenge.yaml",
				"%s: starter and tests must be different directories", field))
		} else if isNested(lang.Starter, lang.Tests) {
			problems = append(problems, problem(relDir+"/challenge.yaml",
				"%s: starter and tests must not be nested inside each other", field))
		}

		for name, rel := range map[string]string{"starter": lang.Starter, "tests": lang.Tests} {
			full, err := resolveWithin(dir, rel)
			if err != nil {
				problems = append(problems, problem(relDir+"/challenge.yaml",
					"%s.%s: %v", field, name, err))
				continue
			}
			ok, err := dirHasFiles(full)
			if err != nil {
				problems = append(problems, problem(relDir+"/challenge.yaml",
					"%s.%s: %q: %v", field, name, rel, err))
				continue
			}
			if !ok {
				problems = append(problems, problem(relDir+"/challenge.yaml",
					"%s.%s: %q does not exist or contains no files", field, name, rel))
			}
		}
	}
	return problems
}

// validateCommittedCatalog checks a committed catalog.json against the catalog
// schema, so a hand-edited index is caught before it reaches a user.
func (v *Validator) validateCommittedCatalog() []Problem {
	path := filepath.Join(v.root, "catalog.json")
	if _, err := os.Stat(path); err != nil {
		return nil
	}

	f, err := os.Open(path)
	if err != nil {
		return []Problem{problem("catalog.json", "cannot read: %v", err)}
	}
	defer f.Close()

	doc, err := jsonschema.UnmarshalJSON(f)
	if err != nil {
		return []Problem{problem("catalog.json", "invalid JSON: %v", err)}
	}
	if err := v.catalogSchema.Validate(doc); err != nil {
		return schemaProblems("catalog.json", err, v.printer)
	}
	return nil
}

// schemaProblems flattens the validator's error tree into one message per leaf,
// addressed by a readable instance path.
func schemaProblems(path string, err error, printer *message.Printer) []Problem {
	ve, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return []Problem{problem(path, "%v", err)}
	}

	var out []Problem
	var walk func(e *jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		if len(e.Causes) > 0 {
			for _, c := range e.Causes {
				walk(c)
			}
			return
		}
		msg := e.ErrorKind.LocalizedString(printer)
		out = append(out, problem(path, "%s: %s", prettyInstancePath(e.InstanceLocation), msg))
	}
	walk(ve)

	if len(out) == 0 {
		out = append(out, problem(path, "%v", err))
	}
	return out
}

func prettyInstancePath(parts []string) string {
	if len(parts) == 0 {
		return "(manifest)"
	}
	var b strings.Builder
	for _, p := range parts {
		if isIndex(p) {
			b.WriteString("[")
			b.WriteString(p)
			b.WriteString("]")
			continue
		}
		if b.Len() > 0 {
			b.WriteString(".")
		}
		b.WriteString(p)
	}
	return b.String()
}

func isIndex(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
