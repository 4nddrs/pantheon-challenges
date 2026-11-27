# Contributing a challenge

Status: **draft** — finalized in milestone M1 alongside the JSON Schemas.

You do not need Go, or Pantheon, to author a challenge. You need a text editor, the schema, and a working toolchain for the language you are writing tests in.

## 1. Shape

```
challenges/<challenge-id>/<version>/
├── challenge.yaml
├── README.md
├── hints.md            # optional but recommended
├── starter/<language>/
├── tests/<language>/
└── assets/             # optional
```

- `<challenge-id>`: lowercase, hyphenated, stable forever. It is the workspace directory name.
- `<version>`: SemVer. `1.0.0` for the first publication.

## 2. The manifest

```yaml
spec_version: "1.0"
id: build-your-own-grep
version: 1.0.0
title: Build your own grep
description: |
  Implement a subset of grep: pattern matching, line numbers, and recursion.
category: low-level
difficulty: intermediate
author: Your Name
license: MIT
languages:
  go:
    starter: starter/go
    tests: tests/go
    test_framework: go-test
```

Rules the schema enforces:

- **No commands.** There is no `build:`, `test:` or `shell:` key, and the schema forbids additional properties.
- **Closed vocabularies.** `category`, `difficulty`, `test_framework`, and language identifiers are enumerations.
- **Contained paths.** Relative only. No `..`, no absolute paths, no symlinks.
- **A language entry must have both `starter` and `tests`.**

## 3. Tests

The single requirement:

> **`<test command>` exits non-zero if any test fails, and zero if all pass.**

That is satisfied by `go test`, `cargo test`, `pytest`, and `node --test` without any extra work.

Per-test reporting is a bonus. If your framework can emit TAP, declare `test_framework: tap` and Pantheon will show individual results. If it cannot, the suite still works — the user just sees a verdict instead of a list. **Never make a challenge harder to author solely to produce nicer output.**

### Tests run from the cache, not from the workspace

The user's editable tree never contains the real suite. Pantheon runs your tests against the cached, immutable copy, with the user's workspace as the working directory. If your tests need fixtures, put them in `tests/<language>/` or `assets/`, and reference them relative to the test root.

### Tests must be independent of the user's editor state

No assumptions about git, no reading `~/.config`, no network.

## 4. The starter

- Minimal but runnable. It should compile on day one.
- It must **fail the tests as shipped** — that is what makes the challenge a challenge.
- Include a comment block stating what to implement, not how.
- Never include a working solution, not even commented out, and not in git history of a published version.

## 5. Versioning

Published versions are immutable. To fix a typo, change a hint, or tighten a test: increment the version and publish a new directory. Never edit `challenges/<id>/<published-version>/`.

If you need to change the *shape* of a manifest, that is a `spec_version` change and a discussion — not a per-challenge edit.

## 6. Before opening a pull request

1. Validate every manifest against `schemas/challenge.schema.json`.
2. Confirm the starter fails your tests.
3. Confirm a reference solution passes your tests. **Do not include the reference solution in the repository** — keep it out of the package and out of history.
4. Confirm the suite completes in under 60 seconds on a laptop.
5. Confirm the instructions are enough for someone to understand the goal without asking you a question.

## 7. What makes a good challenge

- **A real thing.** Building something recognizable — grep, a shell, a hash map — beats an abstract puzzle.
- **Progressive.** It should be solvable in layers: get something working, then handle the hard case.
- **Honest hints.** Hints should unblock, not solve. `hints.md` is ordered from nudge to nudge.
- **No trivia.** If the difficulty comes from guessing an undocumented edge case rather than thinking through a design, it is a bad test, not a hard challenge.

## 8. Review

Official challenges are reviewed before publication. Community challenges carry an explicit "community, unreviewed" label in the consent notice shown when a user first executes them. Do not imply a review that did not happen.
