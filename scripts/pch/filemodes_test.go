package main

import (
	"archive/tar"
	"compress/gzip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// gitIn runs a git command against dir with an identity and no prompts, so the
// tests never depend on the developer's git configuration.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{
		"-C", dir,
		"-c", "user.name=Pantheon Test",
		"-c", "user.email=test@example.invalid",
		"-c", "commit.gpgsign=false",
		"-c", "core.autocrlf=false",
	}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// newGitFixture creates a git repository and a challenge version directory inside
// it. It skips when git is unavailable, and when the temporary directory sits
// inside some other repository (a checkout would answer for the wrong root).
func newGitFixture(t *testing.T) (root, src string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	root = t.TempDir()
	if out, err := gitOutput(root, "rev-parse", "--show-toplevel"); err == nil {
		t.Skipf("the temporary directory is already inside a repository: %s", out)
	}

	gitIn(t, root, "init", "-q")
	src = filepath.Join(root, "challenges", "a-test-challenge", "1.0.0")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	return root, src
}

func writeFile(t *testing.T, path, body string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
	// WriteFile is subject to the umask; set the mode explicitly.
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

// readTarModes returns the permission bits of every regular file in a package.
func readTarModes(t *testing.T, path string) map[string]int64 {
	t.Helper()

	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()

	modes := map[string]int64{}
	reader := tar.NewReader(gz)
	for {
		hdr, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if hdr.Typeflag == tar.TypeReg {
			modes[hdr.Name] = hdr.Mode
		}
	}
	return modes
}

// TestPackageModesComeFromTheGitIndex is the regression test for a digest that
// changed without a byte of content changing: on a filesystem that marks every
// file executable (NTFS, CIFS, some container volumes) the tar entries were
// archived 0755, and every published SHA-256 stopped matching.
//
// The index is deliberately set to the opposite of the working tree: git declares
// run.sh executable and the other files not, while the worktree says otherwise as
// far as the OS allows. The archive must follow git, which is the only source that
// means the same thing on every machine.
func TestPackageModesComeFromTheGitIndex(t *testing.T) {
	root, src := newGitFixture(t)

	writeFile(t, filepath.Join(src, "keep.txt"), "not executable\n", 0o644)
	writeFile(t, filepath.Join(src, "run.sh"), "#!/bin/sh\ntrue\n", 0o644)
	writeFile(t, filepath.Join(src, "with space.txt"), "spaces survive\n", 0o644)

	// On this filesystem both files may look executable; the index is corrected
	// explicitly so the test means the same thing on every platform.
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "update-index", "--chmod=-x", "challenges/a-test-challenge/1.0.0/keep.txt")
	gitIn(t, root, "update-index", "--chmod=-x", "challenges/a-test-challenge/1.0.0/with space.txt")
	gitIn(t, root, "update-index", "--chmod=+x", "challenges/a-test-challenge/1.0.0/run.sh")

	// Make the working tree disagree with the index where the OS allows it.
	_ = os.Chmod(filepath.Join(src, "keep.txt"), 0o755)
	_ = os.Chmod(filepath.Join(src, "run.sh"), 0o644)

	pkg := filepath.Join(t.TempDir(), "package.tar.gz")
	if err := writePackage(src, pkg, time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("writePackage: %v", err)
	}

	modes := readTarModes(t, pkg)
	for name, want := range map[string]int64{
		"keep.txt":       0o644,
		"with space.txt": 0o644,
		"run.sh":         0o755,
	} {
		if got := modes[name]; got != want {
			t.Errorf("%s archived as %o, want %o (git index decides)", name, got, want)
		}
	}
}

// TestExecutableIndexIgnoresTheFilesystemForTrackedFiles is the unit form of the
// same rule: when the index knows the file, its answer wins over the filesystem's.
func TestExecutableIndexIgnoresTheFilesystemForTrackedFiles(t *testing.T) {
	full := filepath.Join("some", "tree", "keep.txt")
	index := executableIndex{tracked: map[string]bool{filepath.Clean(full): false}}

	if index.executable(full, true) {
		t.Error("a non-executable index entry must win over an executable-looking file")
	}

	executable := executableIndex{tracked: map[string]bool{filepath.Clean(full): true}}
	if !executable.executable(full, false) {
		t.Error("an executable index entry must win over a non-executable file")
	}
}

// TestExecutableIndexFallsBackOutsideACheckout keeps packaging usable without git:
// an untracked tree keeps the filesystem's answer, as before.
func TestExecutableIndexFallsBackOutsideACheckout(t *testing.T) {
	dir := t.TempDir()
	if out, err := gitOutput(dir, "rev-parse", "--show-toplevel"); err == nil {
		t.Skipf("the temporary directory is inside a repository: %s", out)
	}

	index := loadExecutableIndex(dir)
	if len(index.tracked) != 0 {
		t.Fatalf("a directory outside a checkout must yield no index entries, got %d", len(index.tracked))
	}

	full := filepath.Join(dir, "file")
	if !index.executable(full, true) {
		t.Error("an untracked file must keep the filesystem's answer")
	}
	if index.executable(full, false) {
		t.Error("an untracked file must keep the filesystem's answer")
	}
}
