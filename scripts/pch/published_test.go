package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestPublishedCatalogMatchesContent keeps the committed catalog honest.
//
// The published tree is the repository's catalog.json plus dist/, served as-is. If
// someone edits a challenge and forgets to regenerate, the index describes content
// that no longer exists — and every user downloads a package whose digest they were
// told about yesterday. This test turns that into a build failure.
func TestPublishedCatalogMatchesContent(t *testing.T) {
	root := "../.."

	committed, err := os.ReadFile(filepath.Join(root, "catalog.json"))
	if err != nil {
		t.Fatalf("reading the published catalog: %v", err)
	}

	var head struct {
		GeneratedAt    time.Time `json:"generated_at"`
		CatalogVersion string    `json:"catalog_version"`
		Publisher      struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"publisher"`
	}
	if err := json.Unmarshal(committed, &head); err != nil {
		t.Fatalf("parsing the published catalog: %v", err)
	}

	tmp := t.TempDir()
	result, err := GenerateCatalog(CatalogOptions{
		Root:           root,
		Out:            filepath.Join(tmp, "catalog.json"),
		PackagesDir:    tmp,
		CatalogVersion: head.CatalogVersion,
		Publisher:      head.Publisher.Name,
		PublisherURL:   head.Publisher.URL,
		GeneratedAt:    head.GeneratedAt,
	})
	if err != nil {
		t.Fatalf("regenerating: %v", err)
	}

	regenerated, err := os.ReadFile(result.CatalogPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.TrimSpace(committed), bytes.TrimSpace(regenerated)) {
		t.Fatal("the committed catalog does not match the content.\n" +
			"Run `make catalog` and commit the result.")
	}
}
