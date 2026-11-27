# pantheon-challenges

Challenge content for **[Pantheon](../pantheon)** — a terminal-first playground for people who program because they enjoy programming.

This repository contains **content only**. It holds no Go code required by the application, has no compile-time relationship with Pantheon Core, and versions independently of it. Authoring a challenge requires a text editor — not the Go toolchain.

> Status: **Phase 01 — structure only.** Schemas, the catalog, and the first challenge arrive in milestone M1.

## Structure

```
pantheon-challenges/
├── catalog.json                    # discovery index (generated, M2)
├── catalog.schema.json             # catalog contract
├── schemas/
│   └── challenge.schema.json       # manifest contract (authoritative)
├── challenges/
│   └── <challenge-id>/
│       └── <version>/
│           ├── challenge.yaml      # the authoritative definition
│           ├── README.md           # instructions
│           ├── hints.md            # optional, progressive hints
│           ├── starter/
│           │   └── <language>/     # scaffolding the user edits
│           ├── tests/
│           │   └── <language>/     # the suite that decides pass/fail
│           └── assets/             # optional fixtures
└── scripts/                        # validation and catalog generation
```

## The three rules that matter

1. **Published versions are immutable.** `/challenges/<id>/<version>/` is never edited after publication. A fix is a new version. This is what makes SHA-256 verification meaningful.
2. **Declarative only.** A manifest declares *what the challenge needs*. It never contains a command to run. Pantheon Core decides how to build and test — see [ADR-004](../pantheon/docs/adr/ADR-004-declarative-challenge-specification.md).
3. **Tests must exit non-zero on failure.** That single obligation is the whole authoring contract. Richer per-test reporting is an optional enhancement — see [ADR-009](../pantheon/docs/adr/ADR-009-runner-result-contract.md).

## Scope

Initial categories: `algorithms`, `data-structures`, `systems`, `operating-systems`, `networking`, `compilers`, `databases`, `low-level`, `creative-coding`.

Initial difficulties: `beginner`, `intermediate`, `advanced`, `expert`.

Quality over quantity. A challenge that teaches something and stays interesting for two hours is worth more than ten that teach nothing.

## Related documents

- [Challenge Specification 1.0](../pantheon/docs/adr/ADR-004-declarative-challenge-specification.md)
- [Distribution model](../pantheon/docs/adr/ADR-005-catalog-and-package-distribution.md)
- [Contributing guide](CONTRIBUTING.md)
