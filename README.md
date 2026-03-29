# ReproDocker Doctor 🔬

> Diagnose Docker image reproducibility, classify differences, and get fix recommendations — all in one command.

[![Repro Score](https://img.shields.io/badge/repro%20score-95-97CA00)](https://github.com/momosuke/reprodoctor)
[![Go](https://img.shields.io/badge/go-1.22+-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

## Problem

Docker builds are **not reproducible by default**. The same Dockerfile can produce different images on each build due to:

- 📅 **Timestamps** — file mtimes, layer creation dates, `.pyc` compilation times
- 📦 **Package resolution** — apt/pip/npm resolving different versions over time
- 🗂️ **Archive metadata** — tar/gzip headers containing OS info and timestamps
- 🔀 **Ordering** — non-deterministic file and package ordering
- 🌐 **Network** — downloaded content changing between builds
- 🖥️ **Environment** — build host information leaking into images

## Solution

ReproDocker Doctor builds your image twice, compares the results, classifies every difference, and tells you exactly how to fix each one.

```
$ reprodoctor run -f Dockerfile .

🔨 Building image #1... done (45s)
🔨 Building image #2... done (43s)
🔍 Comparing images... done
📊 Classifying differences... done
💊 Finding prescriptions... done
📈 Calculating score... done

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Repro Score: 78 / 100 — Grade C

  TS  Timestamp  5 files  ████████░░░░░░░  55.6%
  PKG Package    2 files  ███░░░░░░░░░░░░  22.2%
  NET Network    1 file   █░░░░░░░░░░░░░░  11.1%
  UNK Unknown    1 file   █░░░░░░░░░░░░░░  11.1%

  Top Fix: Set SOURCE_DATE_EPOCH (+15% improvement)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

## Install

```bash
go install github.com/momosuke/reprodoctor/cmd/reprodoctor@latest
```

**Prerequisites:**

- Docker (with BuildKit)
- [diffoci](https://github.com/reproducible-containers/diffoci)

## Usage

### Full Diagnosis

```bash
# Basic diagnosis
reprodoctor run -f Dockerfile .

# With score threshold (CI mode — exits 1 if below)
reprodoctor run -f Dockerfile . --threshold 90

# JSON output
reprodoctor run -f Dockerfile . --format json -o report.json

# With build arguments
reprodoctor run -f Dockerfile . --build-arg GO_VERSION=1.22
```

### Compare Existing Images

```bash
reprodoctor diff myapp:build-1 myapp:build-2
reprodoctor diff myapp:v1.0 myapp:v1.0-rebuild --format json
```

### Generate Badge

```bash
reprodoctor badge --score 95 -o badge.svg
```

## Diff Categories

| Category    | ID    | Description                                   |
| ----------- | ----- | --------------------------------------------- |
| Timestamp   | `TS`  | File mtimes, layer dates, `.pyc` timestamps   |
| Package     | `PKG` | apt/pip/npm/go version resolution differences |
| Archive     | `ARC` | tar/gzip header metadata                      |
| Ordering    | `ORD` | Non-deterministic file ordering               |
| Network     | `NET` | Downloaded content changes, CA certs          |
| Environment | `ENV` | Build host info, UID/GID differences          |
| Unknown     | `UNK` | Unclassified differences                      |

## Built-in Prescriptions

| Fix                             | Category | Impact                             |
| ------------------------------- | -------- | ---------------------------------- |
| `SOURCE_DATE_EPOCH`             | TS       | High — fixes most timestamp diffs  |
| BuildKit `--source-date-epoch`  | TS       | High — clamps layer timestamps     |
| `PYTHONDONTWRITEBYTECODE=1`     | TS       | Low — eliminates `.pyc` timestamps |
| Pin apt versions                | PKG      | High — prevents version drift      |
| `pip install --require-hashes`  | PKG      | High — locks pip with hashes       |
| `npm ci` with lockfile          | PKG      | High — deterministic npm installs  |
| `go build -mod=vendor`          | PKG      | Medium — vendored Go modules       |
| Deterministic tar options       | ARC      | Medium — sorted, clamped archives  |
| `gzip -n`                       | ARC      | Low — removes gzip header metadata |
| SHA-256 download verification   | NET      | High — detects content changes     |
| `LC_ALL=C sort`                 | ORD      | Low — deterministic file ordering  |
| Multi-stage build + `-trimpath` | ENV      | Medium — isolates build env        |

## GitHub Actions

```yaml
name: Reproducibility Check
on:
    pull_request:
        paths: ["Dockerfile", "docker/**"]

jobs:
    repro-check:
        runs-on: ubuntu-latest
        steps:
            - uses: actions/checkout@v4
            - name: Install reprodoctor
              run: go install github.com/momosuke/reprodoctor/cmd/reprodoctor@latest
            - name: Run diagnosis
              run: reprodoctor run -f Dockerfile . --threshold 90 --format markdown
```

## Architecture

```
reprodoctor run
  → Build Engine (docker buildx × 2)
  → Diff Engine (diffoci)
  → Classifier Engine (14 rules, 7 categories)
  → Prescription Engine (12 built-in fixes)
  → Scoring Engine (0-100 score, A+-F grade)
  → Report Engine (Markdown / JSON)
```

## Development

```bash
# Build
make build

# Run tests
make test

# Run tests with coverage
make test-coverage

# Lint
make lint
```

## References

- [Reproducible Builds](https://reproducible-builds.org/)
- [SOURCE_DATE_EPOCH spec](https://reproducible-builds.org/specs/source-date-epoch/)
- [BuildKit reproducible builds](https://github.com/moby/buildkit/blob/master/docs/build-repro.md)
- [diffoci](https://github.com/reproducible-containers/diffoci)

## License

[MIT](LICENSE)
