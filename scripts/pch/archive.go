package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// writePackage builds a deterministic .tar.gz of a challenge version directory.
//
// Determinism is a requirement, not a nicety: the catalog publishes a SHA-256,
// and two developers generating the same tag must produce the same bytes. So the
// archive is fixed in every dimension an OS normally varies — entry order,
// timestamps, ownership, and permission bits. The executable bit comes from git's
// index when the directory is a checkout, because some filesystems report every
// file as executable (see executableIndex).
func writePackage(srcDir, destPath string, modTime time.Time) error {
	entries, err := collectPackageEntries(srcDir)
	if err != nil {
		return err
	}

	modes := loadExecutableIndex(srcDir)

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}

	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		return err
	}

	tw := tar.NewWriter(gz)

	for _, rel := range entries {
		if err := addToArchive(tw, srcDir, rel, modTime, modes); err != nil {
			return fmt.Errorf("adding %q: %w", rel, err)
		}
	}

	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return f.Close()
}

// collectPackageEntries returns every directory and regular file to archive,
// sorted lexicographically so the stream order is stable.
func collectPackageEntries(srcDir string) ([]string, error) {
	var entries []string

	err := filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)

		base := path.Base(rel)
		if base == ".DS_Store" || base == ".git" {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symlink %q is not allowed in a package", rel)
		}
		entries = append(entries, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(entries)
	return entries, nil
}

func addToArchive(tw *tar.Writer, srcDir, rel string, modTime time.Time, modes executableIndex) error {
	full := filepath.Join(srcDir, filepath.FromSlash(rel))
	info, err := os.Stat(full)
	if err != nil {
		return err
	}

	hdr := &tar.Header{
		Name:    rel,
		ModTime: modTime.UTC().Truncate(time.Second),
		Uid:     0,
		Gid:     0,
		Uname:   "",
		Gname:   "",
	}

	switch {
	case info.IsDir():
		hdr.Typeflag = tar.TypeDir
		hdr.Mode = 0o755
		hdr.Name = rel + "/"
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		return nil
	case info.Mode().IsRegular():
		hdr.Typeflag = tar.TypeReg
		hdr.Mode = 0o644
		if modes.executable(full, info.Mode()&0o111 != 0) {
			hdr.Mode = 0o755
		}
		hdr.Size = info.Size()

		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		in, err := os.Open(full)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(tw, in)
		return err
	default:
		return fmt.Errorf("unsupported file type (only regular files and directories are allowed)")
	}
}

// fileSHA256 returns the hex digest and size of a file.
func fileSHA256(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// packageRelPath is the canonical location of a package relative to the catalog
// base URL. It is the one place that decides the published layout.
func packageRelPath(id, version string) string {
	return strings.Join([]string{"challenges", id, version + ".tar.gz"}, "/")
}
