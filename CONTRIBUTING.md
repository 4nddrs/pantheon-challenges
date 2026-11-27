# Contributing a challenge

Status: **current for Challenge Specification 1.0.**

You are writing a programming experience, not a test fixture. The tests decide whether the user is done; the instructions decide whether they want to be.

---

## 1. What you need

| To author | To validate locally |
| --- | --- |
| a text editor | Go 1.21+ **or** nothing at all — CI validates every pull request |

You do **not** need Pantheon, Pantheon Core, or any knowledge of the Core codebase. You do **not** need to modify anything outside `challenges/`.

Go is required only to run the validator from source. If you skip it, CI will tell you what is wrong — you lose a round trip, not correctness.

---

## 2. The shape of a challenge

```
challenges/<challenge-id>/<version>/
├── challenge.yaml      # authoritative definition
├── README.md           # instructions
├── hints.md            # optional but strongly recommended
├── starter/<language>/ # what the user edits
├── tests/<language>/   # the suite that decides pass/fail
└── assets/             # optional fixtures
```

- `<challenge-id>`: lowercase, hyphenated, stable forever. It becomes the user's workspace directory name. **Renaming it later orphans every existing workspace**, so choose deliberately.
- `<version>`: SemVer. `1.0.0` for a first publication.

Start from the closest existing challenge rather than from an empty directory. `build-your-own-grep` is the smallest complete example.

---

## 3. The manifest

```yaml
spec_version: "1.0"
id: build-your-own-grep
version: 1.0.0
title: Build your own grep
subtitle: A pattern-matching engine, from the inside out
description: Implement the matching core of grep - literal and regular-expression search.
category: low-level
difficulty: intermediate
authors:
  - Your Name
license: MIT
estimated_time: 120
tags:
  - cli
  - regexp
requirements:
  - Go 1.21 or newer must already be installed; Pantheon never installs toolchains.
instructions: README.md
hints: hints.md
languages:
  - id: go
    name: Go
    runner: go
    starter: starter/go
    tests: tests/go
validation:
  timeout_seconds: 120
```

Rules the validator enforces:

- **No commands.** There is no `build:`, no `test:`, no `shell:`. Unknown fields are rejected, so adding one fails validation rather than quietly running.
- **`id` and `version` must equal their directory names.** The directory is the identity.
- **Closed vocabularies.** Category, difficulty, language id, and runner come from fixed lists. See [`SPEC.md`](SPEC.md#5-manifest-reference).
- **`runner` equals `id`** in spec 1.0.
- **Contained paths only.** Relative, no `..`, no absolute paths, no symlinks anywhere in the package.
- **A language entry needs both `starter` and `tests`**, and both must contain at least one file.

`estimated_time` is in **minutes**. Be honest — an overestimate is kinder than a lie.

---

## 4. Instructions

`README.md` is the product. Write it for someone who has two hours and no context.

A structure that works:

1. **What the thing is** — one paragraph, no jargon.
2. **The contract** — the exact signatures or CLI surface. Tables beat prose.
3. **Rules and edge cases** — the ones the tests check, stated plainly.
4. **Ground rules** — standard library only? no network? which files not to touch?
5. **What "done" means** — how many tests, what they cover.
6. **Stretch goals** — clearly marked as not graded.

What to avoid:

- Hiding the difficulty in undocumented edge cases. If a user can only pass by guessing, that is a bad test, not a hard challenge.
- Copy-paste-ready solutions, in prose or in comments. Not even commented out.
- Personality. Pantheon's voice is calm; the challenge's voice is a colleague explaining a problem, not a mascot.

---

## 5. The starter

- **Must compile on day one.**
- **Must fail the tests as shipped.** A starter that passes is not a challenge.
- Minimal: the plumbing you are not testing, and stubs for the part you are.
- Leave `TODO` comments that point at the instructions, not at the algorithm.
- Never include the solution, its outline, or a "reference" branch in the package.

For Go, the starter is a module (`go.mod`) and the tests are copied into it at grading time. That means your stale imports must be clean: an unused import in the starter is a compile error the user inherits before writing a line.

---

## 6. Tests

### The one obligation

> **The test command must exit non-zero when any test fails, and zero when all pass.**

That is true of `go test`, `cargo test`, `pytest`, and `node --test` without extra work. Per-test detail is a bonus that the runner extracts when it can.

### Rules

- **Deterministic.** No network, no clocks, no randomness without a fixed seed, no reliance on the user's home directory.
- **Independent.** Each test must pass or fail on its own.
- **Fast.** The whole suite under 60 seconds on a laptop.
- **No free passes.** A test must not pass on the untouched starter. If it does, add a positive control so it cannot pass on a stub — for example, assert a working lookup *and* a missing one in the same test.
- **One lesson each.** If a test failure message does not tell the user what concept they got wrong, rewrite the message.

### Do not test the plumbing

If the starter already implements argument parsing, do not test argument parsing. Test the part the challenge is about. A suite that fails for reasons unrelated to the lesson teaches the user to distrust the tests.

---

## 7. Validate locally

```bash
make validate          # from the repository root
```

or, without Make:

```bash
cd scripts/pch && go run . validate -root ../..
```

You will get one line per valid challenge, and an actionable error per problem:

```
challenges/foo/1.0.0/challenge.yaml: languages[0].starter: "starter/go" does not exist or contains no files
```

Machine-readable output for scripting:

```bash
cd scripts/pch && go run . validate -root ../.. -json
```

The tool validates your working tree, not your commit — which means it will catch a file you forgot to `git add`.

### Verify your suite the way a runner will

The test suite is copied **into** the starter's module before running, and it runs from a scratch copy. Reproduce that by hand:

```bash
CH=challenges/<id>/<version>
WORK=$(mktemp -d)
cp -R "$CH/starter/go/." "$WORK/"
cp "$CH/tests/go/"*.go "$WORK/"
cd "$WORK"

go test ./...        # must FAIL on the untouched starter
```

Then implement a solution **outside the repository**, drop it in the scratch copy, and confirm `go test ./...` passes. Delete the scratch directory. Never commit the solution — not to this repository, not to a branch, not to a pull request description.

---

## 8. Versioning and changes after publication

Published versions are immutable:

- Typo in the instructions? New version.
- A test is wrong? New version.
- You want to add a language? New version.

Do not edit `challenges/<id>/<published-version>/`. Every cached copy on a user's machine carries the SHA-256 from the catalog it was downloaded under; editing the source does not update those copies, it only makes future downloads silently different from existing ones.

If the change is to the *shape of the manifest*, that is a specification change — see [`SPEC.md` §10](SPEC.md#10-changing-the-specification), not a per-challenge edit.

---

## 9. Packaging and the catalog

Maintainers only; contributors do not need this.

```bash
make catalog            # builds packages into dist/, regenerates catalog.json
make test               # tooling tests, including the whole-repository check
```

`make catalog` regenerates every package, computes SHA-256 and size, rewrites `dist/catalog.json`, and copies it to the committed `catalog.json`. The generated catalog is validated against `catalog.schema.json` before it is written, so a generator bug fails the build.

Generation fails as a whole if any challenge is invalid. There is no partial catalog — a silently omitted challenge is indistinguishable from a deleted one.

---

## 10. Review criteria

A challenge is rejected when:

- the starter passes its own tests,
- a test passes without any implementation,
- instructions omit a rule the tests enforce,
- the suite depends on network, time, or the user's filesystem,
- the solution appears anywhere in the pull request,
- the challenge duplicates an existing one's lesson without a clearly different angle,
- the manifest uses a language whose starter or tests do not actually run.

That last one is not pedantry. A declared language that does not work is a broken user experience attributed to Pantheon, not to the challenge.

---

## 11. Checklist before opening a pull request

- [ ] `make validate` passes with no problems
- [ ] The starter compiles
- [ ] `go test ./...` **fails** on the untouched starter
- [ ] A solution kept outside the repo makes it **pass**
- [ ] The suite finishes in under 60 seconds
- [ ] Every rule in the instructions is enforced by a test, and every rule enforced by a test is in the instructions
- [ ] No solution, hint-to-the-answer, or reference implementation is committed
- [ ] `estimated_time` is honest
- [ ] `README.md` reads well to someone with no context

---

## 12. What makes a good challenge

- **A real thing.** Build something recognizable — grep, a shell, a hash map — rather than an abstract puzzle.
- **Layered.** Something works in twenty minutes, and the hard case takes the rest of the evening.
- **Honest hints.** Each hint unblocks one specific wall. A hint that contains the answer is a spoiler with extra steps.
- **No trivia.** Difficulty should come from thinking, not from guessing.
- **Worth two hours.** The test is simple: would *you* still be interested at minute 90?
