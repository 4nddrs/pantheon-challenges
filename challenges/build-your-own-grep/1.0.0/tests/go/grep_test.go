package main

import (
	"strings"
	"testing"
)

func mustMatch(t *testing.T, pattern, line string, opts Options) bool {
	t.Helper()
	got, err := Match(pattern, line, opts)
	if err != nil {
		t.Fatalf("Match(%q, %q) returned an unexpected error: %v", pattern, line, err)
	}
	return got
}

func TestMatchLiteralSubstring(t *testing.T) {
	if !mustMatch(t, "beta", "the beta release", Options{}) {
		t.Error(`Match("beta", "the beta release") = false, want true`)
	}
	if mustMatch(t, "beta", "the alpha release", Options{}) {
		t.Error(`Match("beta", "the alpha release") = true, want false`)
	}
}

func TestMatchTreatsPatternAsRegularExpression(t *testing.T) {
	cases := []struct {
		pattern, line string
		want          bool
		why           string
	}{
		{"^foo", "foobar", true, "anchor at the start of the line"},
		{"^foo", "barfoo", false, "anchor must not match mid-line"},
		{"bar$", "foobar", true, "end anchor"},
		{"b.r", "bar", true, "dot matches a single character"},
		{"b.r", "br", false, "dot requires exactly one character"},
		{"[0-9]+", "abc123", true, "character class with quantifier"},
		{"[0-9]+", "abc", false, "character class must not match letters"},
	}
	for _, c := range cases {
		if got := mustMatch(t, c.pattern, c.line, Options{}); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v (%s)", c.pattern, c.line, got, c.want, c.why)
		}
	}
}

func TestMatchIgnoreCase(t *testing.T) {
	if mustMatch(t, "BETA", "the beta release", Options{}) {
		t.Error("case-sensitive match should not match a different case")
	}
	if !mustMatch(t, "BETA", "the beta release", Options{IgnoreCase: true}) {
		t.Error("IgnoreCase should make the match case-insensitive")
	}
	if !mustMatch(t, "^beta", "Beta Release", Options{IgnoreCase: true}) {
		t.Error("IgnoreCase must still honour anchors")
	}
}

func TestMatchInvertFlipsTheResult(t *testing.T) {
	if !mustMatch(t, "beta", "the alpha release", Options{Invert: true}) {
		t.Error("Invert should accept a line that does not match")
	}
	if mustMatch(t, "beta", "the beta release", Options{Invert: true}) {
		t.Error("Invert should reject a line that does match")
	}
	if !mustMatch(t, "BETA", "the alpha release", Options{Invert: true, IgnoreCase: true}) {
		t.Error("Invert and IgnoreCase must compose")
	}
}

func TestMatchInvalidPatternIsAnError(t *testing.T) {
	got, err := Match("(", "anything", Options{})
	if err == nil {
		t.Fatal("Match with an invalid pattern must return an error, got nil")
	}
	if got {
		t.Error("Match must not report a match when the pattern is invalid")
	}

	if _, err := Search("(", strings.NewReader("anything\n"), Options{}); err == nil {
		t.Error("Search with an invalid pattern must return an error, got nil")
	}
}

func TestSearchPreservesInputOrder(t *testing.T) {
	input := "alpha\nbeta\ngamma\ndelta\n"
	got, err := Search("a", strings.NewReader(input), Options{})
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	want := []string{"alpha", "beta", "gamma", "delta"}
	if !equalStrings(got, want) {
		t.Errorf("Search = %v, want %v", got, want)
	}
}

func TestSearchStripsLineTerminatorsAndFilters(t *testing.T) {
	input := "alpha\nbeta\ngamma\n"
	got, err := Search("^[bg]", strings.NewReader(input), Options{})
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	want := []string{"beta", "gamma"}
	if !equalStrings(got, want) {
		t.Errorf("Search = %v, want %v (trailing newlines must be stripped)", got, want)
	}
}

func TestSearchEmptyInput(t *testing.T) {
	got, err := Search("anything", strings.NewReader(""), Options{})
	if err != nil {
		t.Fatalf("Search on empty input returned an error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("Search on empty input = %v, want no lines", got)
	}

	// Positive control: an empty result must mean "no lines matched", not
	// "Search returns nothing".
	got, err = Search("anything", strings.NewReader("anything\n"), Options{})
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	if len(got) != 1 || got[0] != "anything" {
		t.Errorf("Search on a matching single line = %v, want [anything]", got)
	}
}

func TestSearchHandlesLinesLongerThanAScannerBuffer(t *testing.T) {
	long := strings.Repeat("x", 200_000) + "needle"
	input := "short\n" + long + "\n"

	got, err := Search("needle", strings.NewReader(input), Options{})
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("Search found %d line(s), want 1 (a long line must not be dropped)", len(got))
	}
	if got[0] != long {
		t.Errorf("Search returned a line of length %d, want %d", len(got[0]), len(long))
	}
}

func TestSearchAppliesInvert(t *testing.T) {
	input := "alpha\nbeta\n"
	got, err := Search("^a", strings.NewReader(input), Options{Invert: true})
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	if !equalStrings(got, []string{"beta"}) {
		t.Errorf("Search with Invert = %v, want [beta]", got)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
