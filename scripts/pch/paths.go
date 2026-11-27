package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Problem is a single validation finding, addressed to a file so the message is
// actionable without re-reading the tool's source.
type Problem struct {
	Path string `json:"path"`
	Msg  string `json:"message"`
}

func (p Problem) String() string { return p.Path + ": " + p.Msg }

func problem(path, format string, args ...any) Problem {
	return Problem{Path: path, Msg: fmt.Sprintf(format, args...)}
}

// cleanRelative enforces the containment rules the schema approximates with a
// pattern: relative, no parent traversal, no absolute paths, no backslashes.
// The schema is the published contract; this is the authoritative check,
// because a path that survives the pattern must still be verified against the
// filesystem.
func cleanRelative(p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("path is empty")
	}
	if strings.ContainsRune(p, '\\') {
		return "", fmt.Errorf("path %q contains a backslash; use forward slashes", p)
	}
	if filepath.IsAbs(p) || strings.HasPrefix(p, "/") {
		return "", fmt.Errorf("path %q is absolute; paths must be repository-relative", p)
	}
	// Reject Windows drive letters and UNC-ish prefixes explicitly.
	if len(p) >= 2 && p[1] == ':' {
		return "", fmt.Errorf("path %q looks like a drive-qualified path", p)
	}
	segments := strings.Split(p, "/")
	for _, seg := range segments {
		switch seg {
		case "":
			return "", fmt.Errorf("path %q has an empty segment", p)
		case ".", "..":
			return "", fmt.Errorf("path %q contains a %q segment; parent traversal is not allowed", p, seg)
		}
	}
	return p, nil
}

// resolveWithin joins rel onto root and verifies the result did not escape.
func resolveWithin(root, rel string) (string, error) {
	clean, err := cleanRelative(rel)
	if err != nil {
		return "", err
	}
	joined := filepath.Join(root, filepath.FromSlash(clean))

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	absJoined, err := filepath.Abs(joined)
	if err != nil {
		return "", err
	}
	if absJoined != absRoot && !strings.HasPrefix(absJoined, absRoot+string(os.PathSeparator)) {
		return "", fmt.Errorf("path %q escapes the challenge directory", rel)
	}
	return absJoined, nil
}

// isNested reports whether one of the two relative paths is inside the other.
func isNested(a, b string) bool {
	if a == b {
		return true
	}
	if strings.HasPrefix(b, a+"/") {
		return true
	}
	if strings.HasPrefix(a, b+"/") {
		return true
	}
	return false
}

// dirHasFiles reports whether dir exists, is a directory, and contains at least
// one regular file (recursively).
func dirHasFiles(dir string) (bool, error) {
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if !info.IsDir() {
		return false, fmt.Errorf("not a directory")
	}

	found := false
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if found {
			return nil
		}
		if d.Type().IsRegular() {
			found = true
		}
		return nil
	})
	return found, err
}

// findSymlinks returns every symlink under root. Spec 1.0 forbids symlinks in
// challenge packages: they are the classic archive-escape primitive, and a
// package must be reproducible from a plain file tree.
func findSymlinks(root string) ([]string, error) {
	var links []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			rel, relErr := filepath.Rel(root, path)
			if relErr != nil {
				rel = path
			}
			links = append(links, filepath.ToSlash(rel))
		}
		return nil
	})
	return links, err
}

// formatProblemList renders problems one per line, indented, for terminal use.
func formatProblemList(problems []Problem) string {
	var b strings.Builder
	for _, p := range problems {
		b.WriteString("  ")
		b.WriteString(p.String())
		b.WriteString("\n")
	}
	return b.String()
}
