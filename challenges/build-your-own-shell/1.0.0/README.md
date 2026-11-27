# Build your own shell

A shell looks like magic the first time you see it work. It is not magic. It is three things in a row:

1. **Tokenize** a line into words, understanding quotes and escapes.
2. **Split** the line into pipeline stages on `|`.
3. **Dispatch** the first word to a builtin or to a program.

You will do all three. You will not spawn processes — that is a systems-programming exercise of its own and depends on the platform. The interesting part, the part everyone gets subtly wrong, is step 1.

## The contract

```go
func Parse(line string) ([]string, error)
func SplitPipeline(line string) ([][]string, error)

type Shell struct {
	Out    io.Writer
	Getenv func(string) (string, bool)
	Getwd  func() (string, error)
	Chdir  func(string) error
}

func NewShell(out io.Writer) *Shell
func (s *Shell) Run(line string) (quit bool, err error)
```

### Quoting rules

These are the rules you must implement, and no others:

| Input | Words produced |
| --- | --- |
| `echo hello world` | `echo`, `hello`, `world` |
| `echo    spaced` | `echo`, `spaced` (runs of whitespace collapse) |
| `echo 'a b'` | `echo`, `a b` |
| `echo "a b"` | `echo`, `a b` |
| `echo "say \"hi\""` | `echo`, `say "hi"` |
| `echo 'no \ escapes'` | `echo`, `no \ escapes` (single quotes are literal) |
| `echo a\ b` | `echo`, `a b` |
| `echo ''` | `echo`, `` (an empty argument is still an argument) |

Errors:

- An unterminated single or double quote returns `ErrUnterminatedQuote`.
- A trailing backslash with nothing to escape returns `ErrDanglingEscape`.

An empty or whitespace-only line returns an empty slice and no error.

### Pipelines

`SplitPipeline` splits on `|` **outside** quotes, then parses each stage.

- `ls | grep x` → two stages, each already tokenized.
- `echo "a | b"` → one stage: the pipe is inside quotes.
- `a || b` → `ErrEmptyStage`, because the middle stage is empty.
- `a |` → `ErrEmptyStage`.
- An empty line → no stages, no error.

Splitting and tokenizing are separate passes on purpose. Doing them in one function is how shells end up with quoting bugs inside pipelines.

### Builtins

`Run` parses the line and dispatches. Exactly four builtins:

| Command | Behaviour |
| --- | --- |
| `echo ARGS...` | Writes args joined by a single space, then a newline |
| `pwd` | Writes the current directory from `Getwd`, then a newline |
| `cd [DIR]` | Calls `Chdir(DIR)`; with no argument, calls `Chdir($HOME)` and errors if `HOME` is unset |
| `exit` | Returns `quit = true` |

- An unknown command returns an error wrapping `ErrCommandNotFound`.
- A pipeline with more than one stage returns `ErrPipelineExecution`. Return the error; do not silently run only the first stage.
- An empty line is a no-op: `(false, nil)`.

`Getenv`, `Getwd` and `Chdir` are fields so the tests can substitute them. Never call `os.Getenv` or `os.Chdir` directly — the tests will fail, and more importantly, an unshellable dependency is a design bug, not a test nuisance.

## Ground rules

- Standard library only.
- Do not change the signatures or the exported error values; the tests use `errors.Is` against them.
- Do not edit anything under `tests/`. Those files are replaced at grading time.

## The trap

The obvious implementation does everything in one pass: walk the line, split on spaces, handle quotes inline. It will pass `echo hello` and fail on `echo "a b" | grep a`.

Do it in two passes. Pass one decides **where words end**. Pass two decides **where commands end**. Each pass has a small, testable state machine, and each has its own tests. If you find yourself writing a third state variable to remember whether you are "inside a word or inside a quote or inside a stage", you have merged the passes and invented a bug.

## Stretch goals (not graded)

- `$VAR` expansion, and a decision about whether it happens before or after tokenizing. (It happens after, and the reason is worth thinking about.)
- `>` and `<` redirection, parsed but not necessarily executed.
- Background execution with `&`.
- A real `PATH` lookup, and the honest answer to whether you handled the empty-`PATH`-element case (`.`).
