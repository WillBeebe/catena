# Cross-Repo Release Waves & Pin-Safety Policy

This runbook defines the preventive guardrails against cross-repo pin failures, silent `go.work` leaks, and provider-side semantic breaks across the Catena stack. It complements [QUALIFICATION.md](../QUALIFICATION.md) and leaves immutable Catena 1.0.1 release records untouched.

## 1. Never Merge Unpublished Symbols to `main`

- Any consumer change referencing an unreleased provider symbol, method, or behavior **must stay on a staging branch** (for example `staging/<topic>`) until the provider tag exists and resolves cleanly under `GOWORK=off`.
- Prove cross-repo integration on the staging branch with a disposable, **use-only** `probe.work` (Section 2).
- Never commit `replace` directives to library/host `go.mod` files.
- Before merging or pushing to `main`, run the opt-in main-pin guard (or call it from `.git/hooks/pre-push` when pushing `refs/heads/main`):

```sh
bash catena/qualification/check-main-pins.sh <repo-dir>
# Or against the public Go proxy when verifying a freshly published tag:
bash catena/qualification/check-main-pins.sh <repo-dir> --goproxy proxy.golang.org,direct
```

## 2. Sibling `probe.work` Consumer Gate (Before Tagging a Provider)

Before tagging any provider repository, run the curated consumer contract suites (`qualification/consumer-probes.json`) against a temporary, use-only `probe.work` written outside all repositories:

```sh
out=$(mktemp -d /tmp/catena-probe.XXXXXX)
bash qualification/verify-consumer-probes.sh .. "$out/all"
# Or probe a single provider repo/module (auto-filters dependent suites):
bash qualification/verify-consumer-probes.sh .. "$out/nectere" --providers nectere
# Add --include-transitive=true if the provider also depends on another in-flight sibling.
```

- `probe.work` is strictly **use-only** (zero `replace` directives) and is stored in the output directory, never inside a Git repository.
- By default, clean sibling modules already pinned at `HEAD` across the selected modules (such as an unchanged `nexum` tag) are omitted from `probe.work` so Go resolves them from the module cache with their real SemVer instead of `(devel)` (required by `nectere-ext` manifest validation in `nectere-extcompat`). Pass `--include-clean` to force them in. Note: when explicitly probing an unreleased `nexum` change (`--providers nexum`), `nectere-extcompat`'s `nectere-ext publish` checks require a real SemVer `nexum` build-info version.
- Tune parallelism with `GOMAXPROCS` and `GO_BUILD_P` (default `4`).
- A passing probe proves **sibling dev compatibility only** — never published-pin compatibility. Published compatibility still requires `GOWORK=off` (Section 4).

## 3. Keep Consumer-Facing Invariants on the Provider's Exported API

- Whenever a consumer relies on a semantic rule of a provider's exported API (such as `nectere/v2/turnloopapi`, `nectere/v2/voicecli`, `eventum/reviewwatch`, `eventum/adapter/nectere`, `mater/*`, `pgwire/cas`, `nectere/sdk/exthelper`, or `ada-conversation/turn`), encode that invariant in the **provider's own exported-package `*_test.go`** (`package <pkg>_test`), not solely in the consumer.
- Example: `OutboxUnknown` forward resolution (`Unknown -> Applied|Rejected|Stale`), reopen durability, `IsTerminal()` alignment with `DecisionSettled`, composite-key isolation, and deterministic read ordering live in `nectere/turnloopapi/turnloopapi_test.go` (alongside `TestOutboxStoreUnknownForwardResolution` from `aab45aa2`).
- Every bug fix for a cross-repo semantic break must include its regression test in the provider's exported package in the same commit.

## 4. Temp-Dir Test Helpers Must Set `GOWORK=off`

- Under `verify-consumer-probes.sh`, tests inherit `GOWORK=<out>/probe.work`. Any test helper that executes `go build`/`go test`/`go run`/`go mod` inside a temporary directory (`t.TempDir()`, `os.MkdirTemp()`, or `go -C <tmp>`) **must** set `GOWORK=off` (via `cmd.Env` or `t.Setenv("GOWORK", "off")`).
- Do **not** set `GOWORK=off` on tests whose `cmd.Dir` is the repository root (even if `-o` writes into `t.TempDir()`), because those must inherit `probe.work` during sibling probes.
- Enforce with the AST check (included in `catena` CI and `verify-consumer-probes.sh`):

```sh
GOWORK=off go run -mod=readonly ./cmd/farisite check-gowork           # catena only
GOWORK=off go run -mod=readonly ./cmd/farisite check-gowork -repos .. # all sibling repos
```

- Tests that intentionally exercise `go.work` discovery inside a temp directory may annotate the call with `//gowork:allow <reason>` (a non-empty reason is required).

## 5. Bottom-Up Topological Release Waves

Do not hardcode wave ordering by hand — compute it dynamically from the actual sibling `go.mod` files (excluding `examples/`, `experiments/`, `tools/`, `claude/`, and `site/` / `sites/` by default; pass `-include-site` to inspect `mater/site/go.mod`). Per-module `ahead` counts are scoped to each Go module's own directory tree (excluding nested `go.mod` subdirectories) so commits to one module in a multi-module repo do not mark untouched sibling modules `NEEDS_RELEASE`:

```sh
GOWORK=off go run -mod=readonly ./cmd/farisite waves -repos .. -check
# For strict release readiness (fails on pseudo-versions, missing tags, or stale pins):
GOWORK=off go run -mod=readonly ./cmd/farisite waves -repos .. -strict-pins
```

For each wave `0..N` in order (ending with `catena` as the final hub ledger):

1. Ensure the repo is clean, all consumer probes pass, and `go.mod`/`go.sum` pin the newly published tags from earlier waves.
2. Verify strictly offline with `GOWORK=off` using the read-only wave verifier (never tags, commits, or pushes):
   ```sh
   out=$(mktemp -d /tmp/catena-wave.XXXXXX)
   bash qualification/verify-wave.sh .. "$out/w0" 0 --mode test
   ```
3. Tag using each module's exact Go module tag prefix (note: nested modules carry subdirectory prefixes):
   - `fari`: compiler product tags (`v5.x.y`) are separate from Go module tags `file/v0.x.y` and `wire/v0.x.y`.
   - `memoria`: nested `mater/v0.x.y`.
   - `nectere`: root uses major tag `v2.x.y`; nested `sdk/v0.x.y`, `runtime/v0.x.y`, and (Host Split v1 optional enhanced voice module, published only after a clean root `v2.x.y` tag resolves on the proxy) `voice/v0.x.y` (module path `github.com/WillBeebe/nectere/voice`, not `nectere/v2/voice`; retrain `internal/cogitamus/difficulty/difficulty_v1.f32` per `catena/AGENTS.md` before tagging `v2.x.y`).
   - `nectere-extensions`: nested `concordia/v0.x.y`.
   - `ada`: nested `adapters/self/sharedstore/pgwirecas/v0.x.y`, and (Host Split v1 optional nested modules, repo-relative prefixes with no implied tag numbers, published only after a clean root `ada` tag resolves on the proxy) `conversation/v0.x.y`, `adapters/nectere/v0.x.y`, `adapters/self/operational/nectere/v0.x.y`, and `bundle/v0.x.y` (after root `ada`, `conversation/`, and `adapters/nectere/`).
4. Only after wave `k` tags are published and resolvable, bump wave `k+1` consumer pins and repeat.

## 6. CI Parity Across Repositories

- Every repository's GitHub Actions workflow targeting `main` should set `GOWORK: "off"` and run at minimum `go build ./...`, `go vet ./...`, and `go test -run='^$' ./...` (plus unit/race tests) on PRs and pushes to `main`.
- `catena`, `nectere`, `eventum`, `ada` (`.github/workflows/test.yml`), and `mater` (`.github/workflows/test.yml`) all enforce `GOWORK: "off"` in CI; keep the remaining satellite repos aligned with the same baseline.
