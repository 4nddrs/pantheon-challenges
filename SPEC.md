# Pantheon Challenge Specification 1.0

| | |
| --- | --- |
| **Specification version** | `1.0` |
| **Status** | Implemented, pending review |
| **Schemas** | [`schemas/challenge.schema.json`](schemas/challenge.schema.json), [`catalog.schema.json`](catalog.schema.json) |
| **Tooling** | [`scripts/pch`](scripts/pch) — validate, package, catalog |
| **Related** | [ADR-004](../pantheon/docs/adr/ADR-004-declarative-challenge-specification.md), [ADR-005](../pantheon/docs/adr/ADR-005-catalog-and-package-distribution.md), [ADR-009](../pantheon/docs/adr/ADR-009-runner-result-contract.md) |

This document defines the public contract between Pantheon Core and this repository. If the schemas and this document disagree, **the schemas win** and this document is a bug.

---

## 1. Design goals

1. **Declarative.** A manifest describes *what a challenge is and what it needs*. It never describes *what to execute*. There is no field that accepts a command, and `additionalProperties: false` makes "just add a `build:` key" a validation error rather than a new feature.
2. **Authorable without Go.** A challenge is YAML, Markdown, and source files. No contributor compiles anything to publish content.
3. **Independently versioned.** Challenge content evolves without a Core release, and Core evolves without a content release.
4. **Verifiable before execution.** Every package has a SHA-256 in the catalog, and every package is a deterministic artifact of its directory.

---

## 2. Versioning model

Four version numbers, deliberately decoupled:

| Version | Where | Bumped when | Compatibility rule |
| --- | --- | --- | --- |
| **Specification** | `spec_version` in a manifest | The manifest *shape* changes | A Core build declares a supported set. A manifest outside it is skipped with an explanation, never fatal. |
| **Challenge** | `version` in a manifest; directory name | Any published byte changes | Immutable once published. A fix is a new version. |
| **Catalog schema** | `schema_version` in `catalog.json` | The catalog shape changes | Consumers ignore unknown fields; a newer major is refused. |
| **Catalog release** | `catalog_version` in `catalog.json` | Any content change | SemVer for the collection as a whole; lets a publisher identify what users have. |

**Immutability rule.** `/challenges/<id>/<version>/` is never edited after publication. Tarballs are published alongside their SHA-256; editing a version would silently break every cached copy and every signature of trust the catalog provides. Tooling cannot enforce this (the filesystem has no memory), so it is a review rule and a CI convention.

---

## 3. Repository layout

```
pantheon-challenges/
├── catalog.json                  # committed copy of the generated index
├── catalog.schema.json           # catalog contract
├── challenges/
│   └── <id>/<version>/           # one package per directory
│       ├── challenge.yaml        # authoritative manifest
│       ├── README.md             # instructions (must be reachable from the manifest)
│       ├── hints.md              # optional
│       ├── starter/<lang>/       # what the user edits
│       ├── tests/<lang>/         # the suite that decides pass/fail
│       └── assets/               # optional fixtures
├── schemas/
│   └── challenge.schema.json     # manifest contract
└── scripts/pch/                  # tooling (separate Go module)
```

`<id>` is lowercase alphanumeric words joined by single hyphens, 3–64 characters, and must equal the manifest's `id`. `<version>` is SemVer and must equal the manifest's `version`.

### Allowed top-level entries in a package

`challenge.yaml`, any `*.md`, `starter/`, `tests/`, `assets/`. Anything else is a validation error — an unexpected file is how a package stops being reproducible. `.DS_Store` and `.git` are ignored.

### Forbidden in a package

- **Symlinks.** They are the classic archive-escape primitive and they make a package non-reproducible from a flat file listing.
- Absolute paths and `..` segments anywhere in a manifest-declared path.
- Nested `starter` and `tests` directories.

---

## 4. Package format

A package is a `.tar.gz` of the version directory, published at:

```
challenges/<id>/<version>.tar.gz
```

- **No top-level prefix.** Files sit at the archive root, so extracting into `cache/challenges/<id>/<version>/` yields the directory layout above.
- **Regular files and directories only.** No device nodes, no hardlinks, no symlinks.
- **Deterministic.** Entries sorted lexicographically; `mtime` fixed to the generation timestamp; uid/gid `0`; uname/gname empty. Permission bits are normalised to `0644` (or `0755` when the source file is executable). Two people packaging the same directory at the same timestamp produce identical bytes. The executable bit is read from git's index when the directory is a checkout, because NTFS, CIFS and some container volumes report every file as executable; the filesystem is only consulted for files git does not track.

Determinism exists so that the SHA-256 in the catalog means something. A package that changes between builds cannot be verified by anyone.

---

## 5. Manifest reference

```yaml
spec_version: "1.0"
id: build-your-own-grep
version: 1.0.0
title: Build your own grep
subtitle: A pattern-matching engine, from the inside out
description: Implement the matching core of grep - literal and regular-expression search.
category: low-level
difficulty: intermediate
authors: [Pantheon]
license: MIT
estimated_time: 120
tags: [cli, regexp]
requirements:
  - Go 1.21 or newer must already be installed.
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

### Required

| Field | Type | Constraint |
| --- | --- | --- |
| `spec_version` | string | Exactly `"1.0"` |
| `id` | string | `^[a-z0-9]+(-[a-z0-9]+)*$`, 3–64 chars, equals the directory name |
| `version` | string | SemVer, equals the directory name |
| `title` | string | 3–80 chars |
| `description` | string | 10–280 chars, stands alone without the instructions |
| `category` | enum | see below |
| `difficulty` | enum | `beginner`, `intermediate`, `advanced`, `expert` |
| `authors` | string[] | ≥1, unique |
| `license` | string | SPDX identifier |
| `languages` | array | ≥1 language entry |
| `instructions` | path | Markdown file that exists and is non-empty |
| `validation` | object | `timeout_seconds` (5–900) |

### Optional

| Field | Type | Notes |
| --- | --- | --- |
| `subtitle` | string | ≤120 chars, one line under the title |
| `estimated_time` | integer | **minutes**, 5–6000 |
| `tags` | string[] | ≤12, lowercase kebab-case |
| `requirements` | string[] | human-readable prerequisites, never commands |
| `hints` | path | Markdown file that exists and is non-empty |
| `validation.max_output_bytes` | integer | 1 KiB–10 MiB combined output cap |

### Categories

`algorithms`, `data-structures`, `systems`, `operating-systems`, `networking`, `compilers`, `databases`, `low-level`, `creative-coding`.

### Language entry

| Field | Type | Notes |
| --- | --- | --- |
| `id` | enum | `go`, `c`, `rust`, `python`, `javascript` |
| `name` | string | display name |
| `runner` | enum | In spec 1.0 it **must equal** `id` |
| `starter` | path | directory that exists and contains at least one file |
| `tests` | path | directory that exists and contains at least one file |

**Why `runner` exists if it must equal `id`:** it is the seam for a future spec where one language maps to a variant runner (for example, a `c` challenge built with a specific toolchain). Making it explicit now costs one field and avoids a breaking change later. Core selects the runner from `runner`, never by matching on `id`.

---

## 6. Runner conventions

The manifest names no command. The runner decides how to build and test. This section documents what a spec-1.0 `go` runner must do; equivalent sections will exist for other runners before those languages are accepted.

### Go

- The starter is a module: it contains `go.mod`.
- **Tests are copied into the module root** before running. They are written in the same package as the starter (`package main` or the package it declares) so they can call its exported identifiers directly.
- The suite runs from a scratch copy of the workspace, never from the workspace itself, so a user cannot weaken the suite by editing it.
- Verdict comes from the exit code of `go test`. Per-test detail comes from `go test -json`.
- A user's `go.mod` edit that removes the module will fail the run; the runner does not repair it.

### Obligations for every runner

1. Report `toolchain_missing` **before** the user invests time, not as a build error.
2. Run with a timeout and an output cap.
3. Never inherit the parent environment wholesale.
4. Never write into the user's workspace.
5. Reject a language the runner cannot serve at validation time, not at run time.

---

## 7. Catalog reference

```json
{
  "schema_version": "1.0",
  "catalog_version": "0.1.0",
  "generated_at": "2026-11-27T00:00:00Z",
  "publisher": { "name": "Pantheon", "url": "https://..." },
  "challenges": [
    {
      "id": "build-your-own-grep",
      "version": "1.0.0",
      "spec_version": "1.0",
      "title": "Build your own grep",
      "description": "...",
      "category": "low-level",
      "difficulty": "intermediate",
      "languages": ["go"],
      "tags": ["cli"],
      "estimated_time": 120,
      "package": {
        "url": "challenges/build-your-own-grep/1.0.0.tar.gz",
        "format": "tar.gz",
        "size": 5236,
        "sha256": "abf3..."
      }
    }
  ]
}
```

Rules:

- **One entry per (id, version).** Multiple versions of a challenge are multiple entries — this is what makes rollback possible without republishing.
- `tags` is always present (possibly `[]`). `estimated_time` is present and may be `null`, meaning *unknown* — never `0`.
- `package.url` is relative to the catalog's own URL, or absolute when the catalog was generated with `--base-url`.
- Publications are ordered by `id` ascending, then version **descending**.
- The catalog is generated. Hand-editing it is a validation error waiting to happen; the tool re-validates the committed copy on every run.

---

## 8. Validation rules

`pch validate` enforces, in layers:

**Schema layer** (JSON Schema 2020-12, `additionalProperties: false`)

- required fields present, unknown fields rejected
- enum membership for category, difficulty, language, runner
- SemVer and identifier patterns
- relative-path pattern (no absolute paths, no `..`, no backslashes)

**Semantic layer** (cannot be expressed in schema)

- `id` equals the directory name; `version` equals the directory name
- `spec_version` is supported
- declared Markdown files exist, are files, and are non-empty
- `starter`/`tests` exist, are directories, contain at least one file
- declared paths resolve **inside** the challenge directory
- `starter` and `tests` are distinct and not nested
- no duplicate language entries; `runner` equals `id`
- no symlinks anywhere in the package
- no unexpected top-level entries
- challenge ids unique case-insensitively; (id, version) pairs unique
- a committed `catalog.json`, if present, matches its schema

**Generation layer**

- every challenge must validate; generation fails as a whole otherwise
- the generated catalog is re-validated against its own schema before writing

---

## 9. Security posture of content

- Nothing in this repository executes during validation. `pch` parses files.
- Nothing in a manifest can request execution. The transfer of capability from content author to Core is limited to *naming* a language and providing files.
- Package integrity is SHA-256 over a deterministic archive.
- **What this does not do:** it does not make challenge *code* safe to run. Test suites and starters are still programs. Isolation is Core's problem, and Core v1 is explicitly not a sandbox — see ADR-008.

---

## 10. Changing the specification

Additive, non-breaking changes (a new optional field, a new category) still require a `spec_version` bump to `1.1` because `additionalProperties: false` means an older Core would reject the new field rather than ignore it.

The process:

1. Propose the change with a concrete challenge that needs it. "A future challenge might want X" is not a reason.
2. Publish the schema change and the manifest enforcement together in one commit.
3. Keep `1.0` manifests valid for as long as any are published. Core supports a range, not a point.
4. Never introduce a field that carries an executable command, however convenient the challenge would be.

---

## 11. Open questions recorded for spec 1.1

- **Prose versioning.** Immutability covers tests and starters, which affect execution. Instructions and hints do not, yet a typo currently costs a full version bump. A split between immutable *executable* content and independently versioned *prose* is worth considering.
- **Package signing.** SHA-256 protects against corruption and accidental mutation, not a compromised origin.
- **Multi-language reality.** The schema supports up to eight languages; the content policy currently authorizes one, because authoring five is a fivefold cost for the same lesson.
