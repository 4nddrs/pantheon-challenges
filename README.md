# pantheon-challenges

Challenge content for **[Pantheon](../pantheon)** — a terminal-first playground for people who program because they enjoy programming.

This repository contains **content only**. It holds no Go code required by the application, has no compile-time relationship with Pantheon Core, and versions independently of it. Authoring a challenge requires a text editor, not the Go toolchain.

> Status: **Challenge Specification 1.0 implemented.** Three example challenges, both schemas, contributor tooling, and a reproducible catalog generator.

## What is here

```
pantheon-challenges/
├── catalog.json               # generated discovery index, committed for review
├── catalog.schema.json        # catalog contract
├── SPEC.md                    # the public specification
├── CONTRIBUTING.md            # how to author a challenge
├── challenges/
│   ├── build-your-own-grep/1.0.0/
│   ├── build-your-own-shell/1.0.0/
│   └── implement-a-hashmap/1.0.0/
├── schemas/
│   └── challenge.schema.json  # manifest contract
└── scripts/pch/               # validator and catalog generator (own Go module)
```

## The three rules that matter

1. **Published versions are immutable.** `/challenges/<id>/<version>/` is never edited after publication. A fix is a new version.
2. **Declarative only.** A manifest declares *what the challenge needs*. It never contains a command. Pantheon Core decides how to build and test.
3. **Tests must exit non-zero on failure.** That single obligation is the whole authoring contract; richer reporting is an enhancement.

## Commands

```bash
make validate    # validate every challenge against the specification
make test        # tooling tests, including a whole-repository check
make catalog     # rebuild packages and regenerate catalog.json
```

## The initial collection

| Challenge | Category | Difficulty | Time |
| --- | --- | --- | --- |
| [Build your own grep](challenges/build-your-own-grep/1.0.0/README.md) | low-level | intermediate | 2h |
| [Implement a hash map](challenges/implement-a-hashmap/1.0.0/README.md) | data-structures | intermediate | 1.5h |
| [Build your own shell](challenges/build-your-own-shell/1.0.0/README.md) | operating-systems | advanced | 3h |

Each ships one language — Go. The schema supports up to eight; the content policy starts at one because authoring five translations of the same lesson is a fivefold cost for no additional teaching. Declaring a language whose starter and tests do not actually run would be worse than not declaring it.

## Documents

- [**SPEC.md**](SPEC.md) — the specification: manifest, catalog, package format, validation rules, versioning
- [**CONTRIBUTING.md**](CONTRIBUTING.md) — authoring, validating, packaging
- Core architecture: [../pantheon/docs/ARCHITECTURE.md](../pantheon/docs/ARCHITECTURE.md)
