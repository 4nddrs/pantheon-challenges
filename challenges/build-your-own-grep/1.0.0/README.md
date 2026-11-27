# Build your own grep

`grep` is one of the oldest tools you use every day, and one of the most under-appreciated. Strip away the flags and it does one thing: **tell you which lines of a stream match a pattern**.

In this challenge you implement that one thing. The command-line plumbing — flags, files, stdin — is already written. Your job is the matching engine underneath it.

## The shape of the program

```
grep [-i] [-v] PATTERN [FILE...]
```

| Flag | Meaning |
| --- | --- |
| `-i` | Ignore case |
| `-v` | Invert: print lines that do **not** match |

With no `FILE`, read standard input. With files, search each one in order.

## What you implement

Two functions in `starter/go/main.go`. Their signatures are fixed — the tests call them directly.

### `Match`

```go
func Match(pattern, line string, opts Options) (bool, error)
```

Reports whether a single line satisfies the pattern.

- `pattern` is a **regular expression** in Go's `regexp` syntax (RE2). Not a glob, not a fixed string.
- `Options.IgnoreCase` makes matching case-insensitive.
- `Options.Invert` reverses the result: a non-matching line becomes a match.
- An invalid `pattern` must return a non-nil error, not `false`.
- `Invert` applies **after** matching. `-v` is a filter, not a different matcher.

### `Search`

```go
func Search(pattern string, input io.Reader, opts Options) ([]string, error)
```

Reads `input` line by line and returns the lines that `Match` accepts, **in the order they appear**, without trailing newlines.

- Empty input returns an empty slice, not an error.
- A pattern that fails to compile returns the error and no lines.
- Lines longer than a default buffer must not be silently dropped. Think about what `bufio.Scanner` does by default and whether that is acceptable here.

## Ground rules

- Use only the Go standard library. `regexp` is the intended tool; `strings` alone is not enough, because the pattern is a real regular expression.
- Do not change the function signatures: the tests compile against them.
- Do not edit anything under `tests/`. Those files are replaced at grading time; your edits there are ignored.
- Do not shell out to the system `grep`. That is not the exercise, and it will fail on a machine without it.

## How you will know you are done

```
pantheon test
```

Ten tests. They are not hidden. Read them if you want — they are the specification in executable form. The intended reading order is this document first, tests second, and only then `hints.md`.

## Why this is worth two hours

The interesting part is not regex. It is the boundary decisions: where does inversion apply, what does an invalid pattern mean, what happens to a 5 MB line. Those choices are what separate a program that passes tests from one that behaves.

## Stretch goals (not graded)

- `-n` line numbers.
- `-c` count-only output.
- `-r` recursive directory search with path prefixes.
- `-F` fixed-string matching, implemented without `regexp`.
- Multiple patterns with `-e`.

Pick one. Implement it well enough that you would ship it, then delete it — the point was the thinking, not the feature.
