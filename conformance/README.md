# Catena Conformance Harness

Rescued from the archived [WillBeebe/casus](https://github.com/WillBeebe/casus) repository.

This directory holds the five-project fault-injection and recovery conformance drill (`cooperate.py`) and the historical pinned GitHub Actions workflow (`cooperation.yml`). It exercises pairing, reproducible single-file builds, missing witnesses, signed disagreements, replay rejection, interrupted resumable delivery, duplicate publication refusal, and strict local dashboard rendering.

## Files

- [cooperate.py](cooperate.py) — Runs the end-to-end fault drill using real compiled binaries, ephemeral keys, local files, and two fresh Go build caches. Emits five `agent-report/v1` JSON reports (`tessera.json`, `forma.json`, `testis.json`, `portus.json`, `casus.json`) ready for `legatus render -strict`.
- [cooperation.yml](cooperation.yml) — Rescued reference GitHub Actions workflow (`casus/.github/workflows/cooperation.yml`) preserving the original pinned companion commits and two-runner rebuild check.

## Run Against `catena-kit/{speculum,portus,legatus}`

Requires Go 1.26 or later, Python 3.11 or later, and a Linux or macOS host with hard links and advisory file locks.

`catena-kit/speculum` absorbs `tessera`, `forma`, and `testis` (building `./cmd/tessera`, `./cmd/forma`, and `./cmd/testis`), `catena-kit/portus` provides `./cmd/portus`, and `catena-kit/legatus` provides `./cmd/legatus`.

From the parent directory containing sibling checkouts of `catena` and `catena-kit`:

```bash
set -euo pipefail
out="$(mktemp -d)"
trap 'rm -rf "$out"' EXIT

go -C catena-kit/speculum build -o "$out/" ./cmd/tessera ./cmd/forma ./cmd/testis
go -C catena-kit/portus build -o "$out/portus" ./cmd/portus
go -C catena-kit/legatus build -o "$out/legatus" ./cmd/legatus

python3 catena/conformance/cooperate.py \
  --bin-dir "$out" \
  --builtin-check \
  --source catena-kit/speculum/forma/examples/digest/main.go \
  --reports "$out/reports"

"$out/legatus" render -strict -dir "$out/reports" -out "$out/dashboard.html"
```

### Using Explicit Binary Paths or the Archived `casus` Checker

`cooperate.py` remains 100% backwards-compatible with the original five-binary `--bin-dir` layout (`tessera`, `forma`, `testis`, `portus`, `casus`):

```bash
set -euo pipefail
out="$(mktemp -d)"

# Legacy standalone checkouts (or substitute catena-kit/speculum and catena-kit/portus)
go -C testis build -o "$out/" ./cmd/tessera ./cmd/forma ./cmd/testis
go -C portus build -o "$out/portus" ./cmd/portus
go -C casus build -o "$out/casus" ./cmd/casus
go -C legatus build -o "$out/legatus" ./cmd/legatus

python3 catena/conformance/cooperate.py \
  --bin-dir "$out" \
  --source testis/forma/examples/digest/main.go \
  --reports "$out/reports"

"$out/legatus" render -strict -dir "$out/reports" -out "$out/dashboard.html"
```

You can also point directly at binaries built in separate locations without assembling a single `--bin-dir`:

- `--tessera-bin PATH`, `--forma-bin PATH`, `--testis-bin PATH`, `--portus-bin PATH`, `--casus-bin PATH` — override any individual tool executable.
- `--builtin-check` — validate `casus/observations/v1` directly in Python with the exact 12 `casus.Check` invariants and write `reports/casus.json` (mutually exclusive with `--casus-bin`).

## What the Drill Verifies

| Stage | Expected invariant |
| --- | --- |
| Tessera pairing | Owner and witness receive distinct public identities; stored `pair.json` matches its reported `pair_sha256`. |
| Forma recipe guard | Editing `main.go` fails pre-compile (`exit 1`) without creating an output file; approved source builds twice deterministically. |
| Missing witness | `testis compare` returns `exit 3` with verdict `unavailable` while the owner holds the only signed reply. |
| Signed disagreement | A divergent artifact signed under a separate request returns `exit 2` with verdict `signed_mismatch` and exact `first_difference`. |
| Replay rejection | Replaying that signed reply under the original request fails (`exit 1`). |
| Portus interruption | Stopping at one third of the artifact (`--max-bytes`) exits `2` without making a partial file visible; resuming reuses the exact prefix. |
| Duplicate & conflicting publication | Legacy Portus v1.0 refuses a same-approval retry (`exit 1`); Portus v1.1+/v2 completes same-approval retries idempotently (`exit 0`, `already_published: true`) and refuses a conflicting publication to the existing destination (`exit 1`). In both cases inode and `mtime_ns` remain unchanged. |
| Final verification & check | `testis compare` reproduces the delivered file (`exit 0`, verdict `reproduced`); `casus` (or `--builtin-check`) verifies all 12 `casus/observations/v1` invariants and emits `casus.json`. |

## Verification Boundaries

- The local drill shares one administrator and one machine. It exercises tool contracts and failure recovery, not independent operator custody.
- Temporary private keys, requests, and replies are discarded when the drill exits. The five `agent-report/v1` JSON summaries are for inspection in `legatus` and never replace retaining and verifying original signed proofs and pins independently.
- Output artifacts are never executed by `forma`, `testis`, `portus`, or `cooperate.py`.
