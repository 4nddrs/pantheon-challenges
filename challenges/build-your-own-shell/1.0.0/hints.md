# Hints

One at a time. This challenge rewards going slowly at the start.

---

## 1. Write the tokenizer as a machine with one state

Before writing code, sketch the states on paper: *between words*, *inside an unquoted word*, *inside a single-quoted string*, *inside a double-quoted string*. Four states. Each character either keeps the state or moves to exactly one other state.

If your design needs a fifth state, you have probably folded pipeline splitting into it. That belongs in the second pass.

---

## 2. "Is a word being built" is not the same as "the buffer is empty"

`echo ''` must produce an **empty argument**, not nothing. That means you cannot use `len(current) > 0` to decide whether an argument exists: the argument exists, it is just empty.

Keep an explicit boolean. Set it to true when you enter a quote, even if nothing is written inside it.

---

## 3. Single quotes are not double quotes

In single quotes, backslash is an ordinary character: `'a\nb'` is five characters. In double quotes, backslash escapes only `"` and `\` — nothing else.

If you handle both the same way, the test for `'no \ escapes'` will fail, and it will be the only test that fails, which makes it easy to misdiagnose as a test bug. It is not.

---

## 4. Unterminated quote must fail loudly

A loop `for line[i] != quote` that runs off the end of the string will panic. Check your index **before** dereferencing, every iteration, and return `ErrUnterminatedQuote`.

Same idea for a trailing backslash: `if i+1 >= len(line)`.

---

## 5. Split pipelines before you tokenize, not during

Two clean passes:

1. Walk the line tracking only *quote state*. When you meet an unquoted `|`, cut. Keep the quotes in the resulting slices.
2. Run your tokenizer on each slice.

Because pass 1 preserves the quotes, pass 2 sees exactly the same text it would have seen without a pipe. That is why the two passes compose — and why `echo "a | b"` works without special cases.

---

## 6. Empty stages are errors, and the empty line is not

These look contradictory and are not:

- `""` → no stages at all → `(nil, nil)`.
- `"a || b"` → three slices, the middle one is whitespace → tokenizes to zero words → `ErrEmptyStage`.

Test the empty-line case first, before you slice, or you will report an error for a line the user just pressed Enter on.

---

## 7. `cd` with no argument is not `cd ""`

`cd` alone means "go home". `cd ""` means "try to chdir to the empty path", which fails everywhere. Read `HOME` from `s.Getenv`, and return an error if it is unset — this is behaviour real shells differ on, so state your choice in a comment.

---

## 8. Why the fields are callbacks

`s.Chdir` exists so the test can assert *what would have been called* without leaving the test's working directory. If you call `os.Chdir` directly, the test process changes directory and every subsequent test inherits the mess.

Every dependency you cannot control in a test is a dependency you cannot verify. That is the design lesson hiding under the parsing lesson.

---

## 9. If everything passes except the pipeline tests

Check that your splitter does not split on the pipe characters **stored inside** the slices it produced. A common bug is splitting, then splitting again inside the per-stage parse. Pass 1 produces raw slices; pass 2 never sees a pipe.
