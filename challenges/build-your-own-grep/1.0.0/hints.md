# Hints

Read top to bottom, one at a time. Each hint assumes you already tried the previous one.

---

## 1. Start with the smallest possible Match

Before worrying about flags, make `Match` answer one question: does this one line match this one pattern? Compile the pattern, ask it about the line, return the answer. Run `pantheon test` and see how many tests go green. It will be more than zero, and that tells you the rest is flags, not matching.

---

## 2. Case insensitivity has two honest implementations

You can prefix the compiled expression with an inline flag (`(?i)`) or compile with a case-folded approach. One of these is a one-line change; the other is a rewrite. Both are correct. Pick the one you can explain to someone else in a sentence.

Careful: if you prefix `(?i)` to a pattern, do it once, in one place. Doing it in `Match` *and* in `Search` is how you end up with `(?i)(?i)pattern` and a future bug.

---

## 3. Inversion is not a matcher

`-v` does not mean "find lines that differ from the pattern". It means "take the matcher's answer and flip it". If your code has two separate matching paths for normal and inverted mode, you have duplicated the part that is actually hard and made both harder to get right.

Negate at the end. One `return`, one `!`.

---

## 4. An invalid pattern is an error, not a non-match

`regexp.Compile` returns `(nil, err)`. If you ignore the error and keep going, you will be matching against a nil `*Regexp`, which panics. Return the error.

The subtle part: `Search` must propagate that error *before* reading any lines. Compiling once at the top of `Search`, rather than per line, is both faster and what makes this behaviour natural.

---

## 5. `bufio.Scanner` has a limit, and it will bite you

By default, a scanner token has a maximum size of 64 KB. A longer line produces `bufio.ErrTooLong`, and if you ignore `scanner.Err()` you will silently return fewer lines than you should. That is the worst kind of bug: it passes on small inputs and loses data on real ones.

Either raise the buffer with `scanner.Buffer(...)` or read with `bufio.Reader.ReadString('\n')`. Both are defensible. Choose deliberately.

---

## 6. If you are stuck on ordering

The tests compare slices, so order matters. Read line by line, append on match, and never sort. The input order is the output order — that is what makes `grep` usable in pipelines.

---

## 7. If you want the reference shape

A complete solution is roughly thirty lines: one compile, one negate, one loop. If yours is two hundred, the extra size is almost certainly a second matching path you did not need.
