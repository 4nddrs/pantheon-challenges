package main

import (
	"fmt"
	"strconv"
	"strings"
)

// semver is the subset of SemVer 2.0.0 this tool needs: parse, validate, and a
// total ordering for deterministic catalog output. It is deliberately not a
// dependency: the tool has no business carrying a library for forty lines.
type semver struct {
	major, minor, patch int
	prerelease          []string
}

func parseSemver(s string) (semver, error) {
	var v semver

	// Build metadata is ignored for ordering and validity here; the schema
	// pattern is authoritative for the exact shape.
	if i := strings.IndexByte(s, '+'); i >= 0 {
		if i == len(s)-1 {
			return v, fmt.Errorf("empty build metadata in %q", s)
		}
		s = s[:i]
	}

	if i := strings.IndexByte(s, '-'); i >= 0 {
		pre := s[i+1:]
		s = s[:i]
		if pre == "" {
			return v, fmt.Errorf("empty prerelease in %q", s)
		}
		v.prerelease = strings.Split(pre, ".")
		for _, id := range v.prerelease {
			if id == "" {
				return v, fmt.Errorf("empty prerelease identifier in %q", s)
			}
		}
	}

	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return v, fmt.Errorf("%q is not SemVer (expected MAJOR.MINOR.PATCH)", s)
	}
	nums := make([]int, 3)
	for i, p := range parts {
		if p == "" {
			return v, fmt.Errorf("%q has an empty numeric segment", s)
		}
		if len(p) > 1 && p[0] == '0' {
			return v, fmt.Errorf("%q has a leading zero in segment %d", s, i+1)
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, fmt.Errorf("%q is not SemVer (segment %q is not a number)", s, p)
		}
		nums[i] = n
	}
	v.major, v.minor, v.patch = nums[0], nums[1], nums[2]
	return v, nil
}

func isValidSemver(s string) error {
	_, err := parseSemver(s)
	return err
}

// compareSemver returns -1, 0 or 1 using SemVer precedence rules.
func compareSemver(a, b string) int {
	av, aerr := parseSemver(a)
	bv, berr := parseSemver(b)
	if aerr != nil || berr != nil {
		// Fall back to a stable string comparison so ordering never becomes
		// nondeterministic; validation reports the real problem separately.
		return strings.Compare(a, b)
	}

	switch {
	case av.major != bv.major:
		return cmpInt(av.major, bv.major)
	case av.minor != bv.minor:
		return cmpInt(av.minor, bv.minor)
	case av.patch != bv.patch:
		return cmpInt(av.patch, bv.patch)
	}

	// A version with a prerelease has lower precedence than one without.
	switch {
	case len(av.prerelease) == 0 && len(bv.prerelease) == 0:
		return 0
	case len(av.prerelease) == 0:
		return 1
	case len(bv.prerelease) == 0:
		return -1
	}

	for i := 0; i < len(av.prerelease) && i < len(bv.prerelease); i++ {
		if c := comparePrereleaseID(av.prerelease[i], bv.prerelease[i]); c != 0 {
			return c
		}
	}
	return cmpInt(len(av.prerelease), len(bv.prerelease))
}

func comparePrereleaseID(a, b string) int {
	an, aerr := strconv.Atoi(a)
	bn, berr := strconv.Atoi(b)
	switch {
	case aerr == nil && berr == nil:
		return cmpInt(an, bn)
	case aerr == nil:
		return -1 // numeric identifiers rank below alphanumeric
	case berr == nil:
		return 1
	default:
		return strings.Compare(a, b)
	}
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}
