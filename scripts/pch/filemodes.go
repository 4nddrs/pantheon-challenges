package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// executableIndex resolves a file's executable bit from git's index instead of
// from the filesystem.
//
// The digest in catalog.json is a promise of byte-identical packages: the same
// tree must produce the same tar.gz everywhere (SPEC.md §5). Trusting the
// filesystem breaks that promise quietly. NTFS and CIFS mounts, and some container
// volumes, report 0755 for every file, so a maintainer on such a machine
// regenerates packages whose SHA-256 no longer matches the published catalog —
// without editing a single byte of content. The first Linux run against an NTFS
// mount hit exactly that.
//
// For a checkout, git's index is the authority for what the repository declares.
// The filesystem remains the fallback for files git does not track, so packaging a
// directory that is not a repository keeps working.
type executableIndex struct {
	// tracked maps cleaned absolute paths to the executable bit in the index.
	tracked map[string]bool
}

// loadExecutableIndex reads the index entry modes for the tree under srcDir.
//
// Any failure — not a checkout, no git, a Git that cannot read the index — yields
// an empty index rather than an error: packaging must not depend on git being
// present. The caller keeps the previous filesystem behaviour in that case.
func loadExecutableIndex(srcDir string) executableIndex {
	index := executableIndex{tracked: map[string]bool{}}

	root, err := gitOutput(srcDir, "rev-parse", "--show-toplevel")
	if err != nil {
		return index
	}
	root = strings.TrimRight(root, "\r\n")

	rel, err := filepath.Rel(root, srcDir)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return index
	}

	// Run from the repository root: ls-files resolves a pathspec against the
	// process directory, so the same command from srcDir would look for
	// challenges/<id>/<version> inside itself and match nothing.
	out, err := gitOutput(root, "ls-files", "-z", "--stage", "--", filepath.ToSlash(rel))
	if err != nil {
		return index
	}

	for _, record := range strings.Split(out, "\x00") {
		// "<mode> <object> <stage>\t<path>"; paths are relative to the repository
		// root and use forward slashes.
		meta, path, ok := strings.Cut(record, "\t")
		if !ok {
			continue
		}
		fields := strings.Fields(meta)
		if len(fields) < 3 {
			continue
		}
		full := filepath.Clean(filepath.Join(root, filepath.FromSlash(path)))
		index.tracked[full] = fields[0] == "100755"
	}
	return index
}

// executable reports whether the file is executable. The index decides when it
// tracks the file; otherwise the filesystem's answer is the only one available.
func (x executableIndex) executable(full string, fromFilesystem bool) bool {
	if executable, ok := x.tracked[filepath.Clean(full)]; ok {
		return executable
	}
	return fromFilesystem
}

func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(cmd.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}
