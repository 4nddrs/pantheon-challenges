package main

import (
	"bytes"
	"errors"
	"testing"
)

// testShell builds a Shell whose dependencies are all substitutable, so no test
// touches the real process environment or filesystem.
type testShell struct {
	shell   *Shell
	out     *bytes.Buffer
	chdirTo string
	chdirs  int
}

func newTestShell() *testShell {
	ts := &testShell{out: &bytes.Buffer{}}
	ts.shell = &Shell{
		Out: &stubWriter{buf: ts.out},
		Getenv: func(key string) (string, bool) {
			if key == "HOME" {
				return "/home/tester", true
			}
			return "", false
		},
		Getwd: func() (string, error) { return "/work", nil },
		Chdir: func(path string) error {
			ts.chdirTo = path
			ts.chdirs++
			return nil
		},
	}
	return ts
}

// stubWriter exists so the test keeps a reference to the bytes. A bytes.Buffer
// would also work; this keeps the struct literal readable.
type stubWriter struct{ buf *bytes.Buffer }

func (w *stubWriter) Write(p []byte) (int, error) { return w.buf.Write(p) }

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

func TestParseSimpleWords(t *testing.T) {
	got, err := Parse("echo hello world")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"echo", "hello", "world"}
	if !equalStrings(got, want) {
		t.Errorf("Parse = %q, want %q", got, want)
	}
}

func TestParseCollapsesWhitespace(t *testing.T) {
	got, err := Parse("  echo \t  spaced   out  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"echo", "spaced", "out"}
	if !equalStrings(got, want) {
		t.Errorf("Parse = %q, want %q", got, want)
	}
}

func TestParseSingleQuotesAreLiteral(t *testing.T) {
	got, err := Parse(`echo 'a b'`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"echo", "a b"}) {
		t.Errorf("Parse = %q, want [echo \"a b\"]", got)
	}

	// Backslash has no special meaning inside single quotes.
	got, err = Parse(`echo 'no \ escapes'`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"echo", `no \ escapes`}) {
		t.Errorf("Parse = %q, want backslash preserved", got)
	}
}

func TestParseDoubleQuotes(t *testing.T) {
	got, err := Parse(`echo "a b"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"echo", "a b"}) {
		t.Errorf("Parse = %q, want [echo \"a b\"]", got)
	}
}

func TestParseDoubleQuoteEscapes(t *testing.T) {
	got, err := Parse(`echo "say \"hi\""`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"echo", `say "hi"`}) {
		t.Errorf("Parse = %q, want [echo say \\\"hi\\\"]", got)
	}

	// Inside double quotes a backslash before an ordinary character is literal.
	got, err = Parse(`echo "a\nb"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"echo", `a\nb`}) {
		t.Errorf("Parse = %q, want the backslash preserved", got)
	}
}

func TestParseBackslashEscapesOutsideQuotes(t *testing.T) {
	got, err := Parse(`echo a\ b`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"echo", "a b"}) {
		t.Errorf("Parse = %q, want [echo \"a b\"]", got)
	}
}

func TestParseKeepsEmptyArgument(t *testing.T) {
	got, err := Parse(`echo ''`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"echo", ""}) {
		t.Errorf(`Parse("echo ''") = %q, want two words with an empty second`, got)
	}
}

func TestParseEmptyLine(t *testing.T) {
	for _, line := range []string{"", "   ", "\t"} {
		got, err := Parse(line)
		if err != nil {
			t.Errorf("Parse(%q) returned an error: %v", line, err)
		}
		if len(got) != 0 {
			t.Errorf("Parse(%q) = %q, want no words", line, got)
		}
	}

	// Positive control: an empty result must come from having nothing to parse,
	// not from a parser that never parses anything.
	got, err := Parse("one")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"one"}) {
		t.Errorf(`Parse("one") = %q, want ["one"]`, got)
	}
}

func TestParseUnterminatedQuote(t *testing.T) {
	for _, line := range []string{`echo "abc`, `echo 'abc`} {
		_, err := Parse(line)
		if !errors.Is(err, ErrUnterminatedQuote) {
			t.Errorf("Parse(%q) error = %v, want ErrUnterminatedQuote", line, err)
		}
	}
}

func TestParseDanglingEscape(t *testing.T) {
	_, err := Parse(`echo trailing\`)
	if !errors.Is(err, ErrDanglingEscape) {
		t.Fatalf("error = %v, want ErrDanglingEscape", err)
	}
}

func TestSplitPipeline(t *testing.T) {
	got, err := SplitPipeline("ls | grep x | wc -l")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := [][]string{{"ls"}, {"grep", "x"}, {"wc", "-l"}}
	if len(got) != len(want) {
		t.Fatalf("got %d stages, want %d: %q", len(got), len(want), got)
	}
	for i := range want {
		if !equalStrings(got[i], want[i]) {
			t.Errorf("stage %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestSplitPipelineIgnoresQuotedPipes(t *testing.T) {
	got, err := SplitPipeline(`echo "a | b"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d stages, want 1: %q", len(got), got)
	}
	if !equalStrings(got[0], []string{"echo", "a | b"}) {
		t.Errorf("stage 0 = %q, want [echo \"a | b\"]", got[0])
	}
}

func TestSplitPipelineEmptyStage(t *testing.T) {
	for _, line := range []string{"a || b", "a |", "| a"} {
		_, err := SplitPipeline(line)
		if !errors.Is(err, ErrEmptyStage) {
			t.Errorf("SplitPipeline(%q) error = %v, want ErrEmptyStage", line, err)
		}
	}
}

func TestSplitPipelineEmptyLine(t *testing.T) {
	got, err := SplitPipeline("   ")
	if err != nil {
		t.Errorf("SplitPipeline on a blank line returned an error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("SplitPipeline on a blank line = %q, want no stages", got)
	}

	// Positive control: a blank line yields no stages because there is nothing
	// to split, not because splitting is unimplemented.
	got, err = SplitPipeline("ls")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || !equalStrings(got[0], []string{"ls"}) {
		t.Errorf(`SplitPipeline("ls") = %q, want one stage [ls]`, got)
	}
}

func TestRunEcho(t *testing.T) {
	ts := newTestShell()
	quit, err := ts.shell.Run("echo hello world")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quit {
		t.Error("echo must not request exit")
	}
	if got, want := ts.out.String(), "hello world\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}

	ts = newTestShell()
	if _, err := ts.shell.Run("echo"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := ts.out.String(), "\n"; got != want {
		t.Errorf("bare echo output = %q, want a single newline", got)
	}
}

func TestRunPwd(t *testing.T) {
	ts := newTestShell()
	if _, err := ts.shell.Run("pwd"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := ts.out.String(), "/work\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestRunCd(t *testing.T) {
	ts := newTestShell()
	if _, err := ts.shell.Run("cd /tmp"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.chdirs != 1 || ts.chdirTo != "/tmp" {
		t.Errorf("Chdir called %d time(s) with %q, want once with /tmp", ts.chdirs, ts.chdirTo)
	}
	if ts.out.Len() != 0 {
		t.Errorf("cd must not write output, wrote %q", ts.out.String())
	}
}

func TestRunCdWithoutArgumentUsesHome(t *testing.T) {
	ts := newTestShell()
	if _, err := ts.shell.Run("cd"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts.chdirTo != "/home/tester" {
		t.Errorf("Chdir called with %q, want the HOME value", ts.chdirTo)
	}
}

func TestRunCdWithoutHomeIsAnError(t *testing.T) {
	ts := newTestShell()
	ts.shell.Getenv = func(string) (string, bool) { return "", false }

	_, err := ts.shell.Run("cd")
	if err == nil {
		t.Fatal("cd with no argument and no HOME must return an error")
	}
	if ts.chdirs != 0 {
		t.Error("cd must not change directory when HOME is unset")
	}
}

func TestRunExit(t *testing.T) {
	ts := newTestShell()
	quit, err := ts.shell.Run("exit")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !quit {
		t.Error("exit must request quit")
	}
}

func TestRunUnknownCommand(t *testing.T) {
	ts := newTestShell()
	_, err := ts.shell.Run("definitely-not-a-builtin")
	if !errors.Is(err, ErrCommandNotFound) {
		t.Fatalf("error = %v, want ErrCommandNotFound", err)
	}
}

func TestRunEmptyLineIsNoop(t *testing.T) {
	ts := newTestShell()
	quit, err := ts.shell.Run("   ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quit {
		t.Error("a blank line must not request exit")
	}
	if ts.out.Len() != 0 {
		t.Errorf("a blank line must not write output, wrote %q", ts.out.String())
	}
}

func TestRunRejectsMultiStagePipeline(t *testing.T) {
	ts := newTestShell()
	_, err := ts.shell.Run("echo a | wc -l")
	if !errors.Is(err, ErrPipelineExecution) {
		t.Fatalf("error = %v, want ErrPipelineExecution", err)
	}
	if ts.out.Len() != 0 {
		t.Errorf("a rejected pipeline must not execute its first stage, wrote %q", ts.out.String())
	}
}
