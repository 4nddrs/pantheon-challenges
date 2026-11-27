// Command pch is the contributor tooling for the Pantheon challenge content
// repository. It validates challenge packages against the public specification
// and generates the distribution catalog.
//
// It is intentionally a separate Go module: it never imports Pantheon Core, and
// Core v1.0 is not required to validate content.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

const toolVersion = "0.1.0"

const usage = `pch — Pantheon challenge tooling

Usage:
  pch validate [flags]     Validate every challenge against the specification
  pch catalog  [flags]     Build packages and generate catalog.json
  pch version              Print the tool version

Run "pch <command> -h" for command flags.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "validate":
		err = runValidate(os.Args[2:])
	case "catalog":
		var code int
		code, err = runCatalog(os.Args[2:])
		if err != nil {
			fail(err)
		}
		os.Exit(code)
	case "version", "-version", "--version":
		fmt.Println(toolVersion)
		return
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "pch: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}

	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "pch: %v\n", err)
	os.Exit(1)
}

func runValidate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	root := fs.String("root", ".", "repository root containing challenges/ and schemas/")
	asJSON := fs.Bool("json", false, "emit problems as JSON")
	_ = fs.Parse(args)

	validator, err := NewValidator(*root)
	if err != nil {
		return err
	}

	challenges, problems := validator.ValidateAll()

	if *asJSON {
		return emitJSONProblems(challenges, problems)
	}

	for _, c := range challenges {
		fmt.Printf("ok  %s@%s  (%d language(s): %s)\n",
			c.Manifest.ID, c.Manifest.Version, len(c.Manifest.Languages),
			strings.Join(languageIDs(c.Manifest.Languages), ", "))
	}

	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "\n%d problem(s) found:\n", len(problems))
		for _, p := range problems {
			fmt.Fprintf(os.Stderr, "  %s\n", p)
		}
		return fmt.Errorf("validation failed")
	}

	if len(challenges) == 0 {
		return fmt.Errorf("no challenges found under %s", validator.ChallengesDir())
	}

	fmt.Printf("\n%d challenge version(s) valid.\n", len(challenges))
	return nil
}

func languageIDs(langs []Language) []string {
	ids := make([]string, len(langs))
	for i, l := range langs {
		ids[i] = l.ID
	}
	return ids
}

func emitJSONProblems(challenges []*Challenge, problems []Problem) error {
	type out struct {
		Valid      []string  `json:"valid"`
		Problems   []Problem `json:"problems"`
		Count      int       `json:"challenge_count"`
		ProblemCnt int       `json:"problem_count"`
	}
	o := out{Valid: []string{}, Problems: problems, Count: len(challenges), ProblemCnt: len(problems)}
	if o.Problems == nil {
		o.Problems = []Problem{}
	}
	for _, c := range challenges {
		o.Valid = append(o.Valid, c.Manifest.ID+"@"+c.Manifest.Version)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(o); err != nil {
		return err
	}
	if len(problems) > 0 {
		return fmt.Errorf("validation failed")
	}
	return nil
}

func runCatalog(args []string) (int, error) {
	fs := flag.NewFlagSet("catalog", flag.ExitOnError)
	root := fs.String("root", ".", "repository root")
	out := fs.String("out", "dist/catalog.json", "catalog output path")
	packages := fs.String("packages", "dist", "directory for generated packages")
	baseURL := fs.String("base-url", "", "absolute base URL for package links (empty: relative)")
	catalogVersion := fs.String("catalog-version", "0.1.0", "SemVer version of this catalog release")
	publisher := fs.String("publisher", "Pantheon", "publisher name")
	publisherURL := fs.String("publisher-url", "", "publisher URL")
	nowFlag := fs.String("now", "", "RFC3339 generation timestamp (overrides SOURCE_DATE_EPOCH; default: now)")
	_ = fs.Parse(args)

	generatedAt, err := resolveTimestamp(*nowFlag)
	if err != nil {
		return 1, err
	}

	res, err := GenerateCatalog(CatalogOptions{
		Root:           *root,
		Out:            *out,
		PackagesDir:    *packages,
		BaseURL:        *baseURL,
		CatalogVersion: *catalogVersion,
		Publisher:      *publisher,
		PublisherURL:   *publisherURL,
		GeneratedAt:    generatedAt,
	})
	if err != nil {
		return 1, err
	}

	fmt.Printf("wrote %s (%d entries)\n", res.CatalogPath, len(res.Catalog.Challenges))
	fmt.Printf("wrote %d package(s) under %s\n", len(res.Packages), res.PackagesDir)
	return 0, nil
}

// resolveTimestamp makes generation reproducible: an explicit flag wins, then
// SOURCE_DATE_EPOCH, then the wall clock.
func resolveTimestamp(flagValue string) (time.Time, error) {
	if flagValue != "" {
		t, err := time.Parse(time.RFC3339, flagValue)
		if err != nil {
			return time.Time{}, fmt.Errorf("-now must be RFC3339: %w", err)
		}
		return t.UTC(), nil
	}
	if epoch := os.Getenv("SOURCE_DATE_EPOCH"); epoch != "" {
		var sec int64
		if _, err := fmt.Sscanf(epoch, "%d", &sec); err != nil {
			return time.Time{}, fmt.Errorf("SOURCE_DATE_EPOCH must be an integer: %w", err)
		}
		return time.Unix(sec, 0).UTC(), nil
	}
	return time.Now().UTC().Truncate(time.Second), nil
}
