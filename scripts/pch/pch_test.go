package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fixtureRepo copies the real schemas into a temporary repository so each test
// validates against the published contract rather than a hand-written stub.
func fixtureRepo(t *testing.T) string {
	t.Helper()

	realRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("resolving repository root: %v", err)
	}

	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "schemas"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"schemas/challenge.schema.json", "catalog.schema.json"} {
		data, err := os.ReadFile(filepath.Join(realRoot, rel))
		if err != nil {
			t.Fatalf("reading %s: %v", rel, err)
		}
		if err := os.WriteFile(filepath.Join(root, rel), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "challenges"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

func validManifest(id, version string) string {
	return `spec_version: "1.0"
id: ` + id + `
version: ` + version + `
title: A test challenge
description: A challenge used by the tooling tests, long enough to pass validation.
category: algorithms
difficulty: beginner
authors:
  - Tester
license: MIT
estimated_time: 30
tags:
  - testing
instructions: README.md
hints: hints.md
languages:
  - id: go
    name: Go
    runner: go
    starter: starter/go
    tests: tests/go
validation:
  timeout_seconds: 30
`
}

// writeChallenge creates a challenge version directory with the given files.
// Keys are forward-slash relative paths inside the version directory.
func writeChallenge(t *testing.T, root, id, version, manifest string, files map[string]string) string {
	t.Helper()

	dir := filepath.Join(root, "challenges", id, version)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "challenge.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	base := map[string]string{
		"README.md":             "# Test challenge\n\nDo the thing.\n",
		"hints.md":              "# Hints\n\nTry harder.\n",
		"starter/go/main.go":    "package main\n\nfunc main() {}\n",
		"tests/go/main_test.go": "package main\n\nimport \"testing\"\n\nfunc TestNothing(t *testing.T) {}\n",
	}
	if files == nil {
		files = map[string]string{}
	}
	for rel, body := range base {
		if _, overridden := files[rel]; overridden {
			continue
		}
		files[rel] = body
	}
	for rel, body := range files {
		if body == "" {
			continue
		}
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func validateRepo(t *testing.T, root string) ([]*Challenge, []Problem) {
	t.Helper()
	v, err := NewValidator(root)
	if err != nil {
		t.Fatalf("NewValidator: %v", err)
	}
	return v.ValidateAll()
}

func hasProblemMentioning(problems []Problem, substr string) bool {
	for _, p := range problems {
		if strings.Contains(p.String(), substr) {
			return true
		}
	}
	return false
}

func TestValidateAcceptsAValidChallenge(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"), nil)

	challenges, problems := validateRepo(t, root)
	if len(problems) != 0 {
		t.Fatalf("expected no problems, got:\n%s", formatProblemList(problems))
	}
	if len(challenges) != 1 {
		t.Fatalf("expected 1 challenge, got %d", len(challenges))
	}
}

func TestValidateRejectsUnknownManifestField(t *testing.T) {
	root := fixtureRepo(t)
	manifest := strings.Replace(validManifest("a-test-challenge", "1.0.0"),
		"validation:", "test_command: ./run.sh\nvalidation:", 1)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", manifest, nil)

	_, problems := validateRepo(t, root)
	if len(problems) == 0 {
		t.Fatal("a manifest with an unknown field must be rejected")
	}
	if !hasProblemMentioning(problems, "additional") && !hasProblemMentioning(problems, "test_command") {
		t.Errorf("expected the message to name the offending field, got:\n%s", formatProblemList(problems))
	}
}

func TestValidateRejectsShellCommandField(t *testing.T) {
	root := fixtureRepo(t)
	manifest := strings.Replace(validManifest("a-test-challenge", "1.0.0"),
		"    tests: tests/go", "    tests: tests/go\n    build: \"go build ./...\"", 1)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", manifest, nil)

	_, problems := validateRepo(t, root)
	if len(problems) == 0 {
		t.Fatal("a language entry carrying a command must be rejected: the manifest is declarative")
	}
}

func TestValidateRejectsIDMismatch(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "first-name", "1.0.0", validManifest("other-name", "1.0.0"), nil)

	_, problems := validateRepo(t, root)
	if !hasProblemMentioning(problems, "does not match its directory name") {
		t.Fatalf("expected an id mismatch problem, got:\n%s", formatProblemList(problems))
	}
}

func TestValidateRejectsVersionMismatch(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "2.0.0"), nil)

	_, problems := validateRepo(t, root)
	if !hasProblemMentioning(problems, "does not match its directory name") {
		t.Fatalf("expected a version mismatch problem, got:\n%s", formatProblemList(problems))
	}
}

func TestValidateRejectsMissingInstructionsFile(t *testing.T) {
	root := fixtureRepo(t)
	dir := writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"), nil)
	if err := os.Remove(filepath.Join(dir, "README.md")); err != nil {
		t.Fatal(err)
	}

	_, problems := validateRepo(t, root)
	if !hasProblemMentioning(problems, "does not exist") {
		t.Fatalf("expected a missing-instructions problem, got:\n%s", formatProblemList(problems))
	}
}

func TestValidateRejectsEmptyStarter(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"),
		map[string]string{"starter/go/main.go": ""})

	_, problems := validateRepo(t, root)
	if !hasProblemMentioning(problems, "does not exist or contains no files") {
		t.Fatalf("expected an empty-starter problem, got:\n%s", formatProblemList(problems))
	}
}

func TestValidateRejectsPathTraversal(t *testing.T) {
	root := fixtureRepo(t)
	manifest := strings.Replace(validManifest("a-test-challenge", "1.0.0"),
		"    starter: starter/go", "    starter: ../../etc", 1)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", manifest, nil)

	_, problems := validateRepo(t, root)
	if len(problems) == 0 {
		t.Fatal("a path with parent traversal must be rejected")
	}
}

func TestValidateRejectsSymlinks(t *testing.T) {
	root := fixtureRepo(t)
	dir := writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"), nil)

	outside := filepath.Join(t.TempDir(), "secret.txt")
	if err := os.WriteFile(outside, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "starter", "go", "link.txt")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("cannot create symlinks on this platform: %v", err)
	}

	_, problems := validateRepo(t, root)
	if !hasProblemMentioning(problems, "symlink") {
		t.Fatalf("expected a symlink problem, got:\n%s", formatProblemList(problems))
	}
}

func TestValidateRejectsDuplicateLanguage(t *testing.T) {
	root := fixtureRepo(t)
	manifest := strings.Replace(validManifest("a-test-challenge", "1.0.0"),
		`  - id: go
    name: Go
    runner: go
    starter: starter/go
    tests: tests/go`,
		`  - id: go
    name: Go
    runner: go
    starter: starter/go
    tests: tests/go
  - id: go
    name: Go again
    runner: go
    starter: starter/go
    tests: tests/go`, 1)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", manifest, nil)

	_, problems := validateRepo(t, root)
	if !hasProblemMentioning(problems, "declared more than once") {
		t.Fatalf("expected a duplicate-language problem, got:\n%s", formatProblemList(problems))
	}
}

func TestValidateRejectsUnknownCategory(t *testing.T) {
	root := fixtureRepo(t)
	manifest := strings.Replace(validManifest("a-test-challenge", "1.0.0"),
		"category: algorithms", "category: underwater-basket-weaving", 1)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", manifest, nil)

	_, problems := validateRepo(t, root)
	if len(problems) == 0 {
		t.Fatal("an unknown category must be rejected")
	}
}

func TestValidateReportsEveryChallengeNotJustTheFirstBroken(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"), nil)

	bad := strings.Replace(validManifest("broken-challenge", "1.0.0"),
		"category: algorithms", "category: nope", 1)
	writeChallenge(t, root, "broken-challenge", "1.0.0", bad, nil)

	challenges, problems := validateRepo(t, root)
	if len(problems) == 0 {
		t.Fatal("expected problems for the broken challenge")
	}
	if len(challenges) != 1 {
		t.Fatalf("the valid challenge must still be reported, got %d", len(challenges))
	}
}

func TestCatalogIsDeterministic(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"), nil)

	fixed := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)

	var outputs [2]string
	for i := 0; i < 2; i++ {
		out := filepath.Join(t.TempDir(), "catalog.json")
		pkgs := filepath.Join(t.TempDir(), "dist")
		_, err := GenerateCatalog(CatalogOptions{
			Root:           root,
			Out:            out,
			PackagesDir:    pkgs,
			CatalogVersion: "0.1.0",
			Publisher:      "Pantheon",
			GeneratedAt:    fixed,
		})
		if err != nil {
			t.Fatalf("GenerateCatalog: %v", err)
		}
		data, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		outputs[i] = string(data)
	}

	if outputs[0] != outputs[1] {
		t.Errorf("catalog output is not deterministic:\n%s\n---\n%s", outputs[0], outputs[1])
	}
}

func TestCatalogRecordsSizeAndChecksumOfTheBuiltPackage(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"), nil)

	distDir := t.TempDir()
	res, err := GenerateCatalog(CatalogOptions{
		Root:           root,
		Out:            filepath.Join(distDir, "catalog.json"),
		PackagesDir:    distDir,
		CatalogVersion: "0.1.0",
		Publisher:      "Pantheon",
		GeneratedAt:    time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("GenerateCatalog: %v", err)
	}
	if len(res.Catalog.Challenges) != 1 {
		t.Fatalf("expected 1 catalog entry, got %d", len(res.Catalog.Challenges))
	}

	entry := res.Catalog.Challenges[0]
	pkgPath := filepath.Join(distDir, filepath.FromSlash(entry.Package.URL))
	sum, size, err := fileSHA256(pkgPath)
	if err != nil {
		t.Fatalf("reading built package: %v", err)
	}
	if sum != entry.Package.SHA256 {
		t.Errorf("catalog sha256 = %s, actual = %s", entry.Package.SHA256, sum)
	}
	if size != entry.Package.Size {
		t.Errorf("catalog size = %d, actual = %d", entry.Package.Size, size)
	}
}

func TestCatalogFailsOnInvalidChallengeInsteadOfSkipping(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"), nil)

	bad := strings.Replace(validManifest("broken-challenge", "1.0.0"),
		"category: algorithms", "category: nope", 1)
	writeChallenge(t, root, "broken-challenge", "1.0.0", bad, nil)

	_, err := GenerateCatalog(CatalogOptions{
		Root:           root,
		Out:            filepath.Join(t.TempDir(), "catalog.json"),
		PackagesDir:    t.TempDir(),
		CatalogVersion: "0.1.0",
		Publisher:      "Pantheon",
		GeneratedAt:    time.Now(),
	})
	if err == nil {
		t.Fatal("generation must fail when any challenge is invalid, not silently omit it")
	}
	if !strings.Contains(err.Error(), "broken-challenge") {
		t.Errorf("the error must name the broken challenge, got: %v", err)
	}
}

func TestCatalogSupportsMultipleVersionsOfOneChallenge(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"), nil)
	writeChallenge(t, root, "a-test-challenge", "2.0.0", validManifest("a-test-challenge", "2.0.0"), nil)

	res, err := GenerateCatalog(CatalogOptions{
		Root:           root,
		Out:            filepath.Join(t.TempDir(), "catalog.json"),
		PackagesDir:    t.TempDir(),
		CatalogVersion: "0.1.0",
		Publisher:      "Pantheon",
		GeneratedAt:    time.Now(),
	})
	if err != nil {
		t.Fatalf("GenerateCatalog: %v", err)
	}
	if len(res.Catalog.Challenges) != 2 {
		t.Fatalf("expected 2 entries for two versions, got %d", len(res.Catalog.Challenges))
	}
	// Newest version first within an id.
	if res.Catalog.Challenges[0].Version != "2.0.0" {
		t.Errorf("first entry version = %s, want 2.0.0 (newest first)", res.Catalog.Challenges[0].Version)
	}
}

func TestCatalogRejectsAnInvalidCatalogVersion(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"), nil)

	_, err := GenerateCatalog(CatalogOptions{
		Root:           root,
		Out:            filepath.Join(t.TempDir(), "catalog.json"),
		PackagesDir:    t.TempDir(),
		CatalogVersion: "not-semver",
		Publisher:      "Pantheon",
		GeneratedAt:    time.Now(),
	})
	if err == nil {
		t.Fatal("an invalid catalog_version must be rejected by the schema")
	}
}

func TestPackageIsReproducible(t *testing.T) {
	root := fixtureRepo(t)
	writeChallenge(t, root, "a-test-challenge", "1.0.0", validManifest("a-test-challenge", "1.0.0"), nil)

	fixed := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	src := filepath.Join(root, "challenges", "a-test-challenge", "1.0.0")

	a := filepath.Join(t.TempDir(), "a.tar.gz")
	b := filepath.Join(t.TempDir(), "b.tar.gz")
	if err := writePackage(src, a, fixed); err != nil {
		t.Fatalf("writePackage: %v", err)
	}
	if err := writePackage(src, b, fixed); err != nil {
		t.Fatalf("writePackage: %v", err)
	}

	sumA, _, err := fileSHA256(a)
	if err != nil {
		t.Fatal(err)
	}
	sumB, _, err := fileSHA256(b)
	if err != nil {
		t.Fatal(err)
	}
	if sumA != sumB {
		t.Errorf("packaging the same directory twice produced different bytes: %s vs %s", sumA, sumB)
	}
}

func TestSemverOrdering(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "2.0.0", -1},
		{"2.0.0", "1.9.9", 1},
		{"1.0.0", "1.0.0", 0},
		{"1.0.0-alpha", "1.0.0", -1},
		{"1.0.0-alpha", "1.0.0-beta", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha.2", -1},
		{"1.0.0-alpha.2", "1.0.0-alpha.10", -1},
		{"1.0.10", "1.0.9", 1},
	}
	for _, c := range cases {
		if got := compareSemver(c.a, c.b); got != c.want {
			t.Errorf("compareSemver(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

// TestRealRepositoryIsValid is the acceptance gate: the repository shipped in
// this checkout must validate cleanly.
func TestRealRepositoryIsValid(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "challenges")); err != nil {
		t.Skip("not running inside the content repository")
	}

	challenges, problems := validateRepo(t, root)
	if len(problems) != 0 {
		t.Fatalf("the repository does not validate:\n%s", formatProblemList(problems))
	}
	if len(challenges) < 3 {
		t.Fatalf("expected the three example challenges, found %d", len(challenges))
	}
}
