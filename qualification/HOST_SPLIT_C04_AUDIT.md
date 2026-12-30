# Host Split v1 — C04 Independent Coverage & Expectation Audit

## 1. Scope & Independence

- **Card:** C04 (independent audit of C01–C03 and C02b; Gates C and P; no publishing, tagging, or version bumps).
- **Independence:** Executed by a separate reviewer distinct from the authors of C01, C02, C03, and C02b, and verified by independent cross-family witnesses.
- **Base & prerequisite chain (`catena`, `sha1`):**
  - Base tag `v1.5.0`: `10167444c7acf9ed955aee347a40443b4050de8f`
  - C01 (`c01_module_ownership`): `0452a1cdac26e1beb07e664ff9aebd8e6bc5d5f3`
  - C02 (`c02_archpolicy_fari`): `a47cc4ea3ffa9ad0d7830e37e1e639c8f1ffdc40` (tree `c3ef6bbd8804a5b3a9b8c653dbebde61405aa691`)
  - C03 (`c03_candidate_targets_probes`): `2ef65d6e4a9fc7c554857e77d56d282da0d36941` (tree `c90a50e79d0539f9f41051bde6992e247ba71182`)
  - C02b (`c02b_archpolicy_reconcile`): `285adad99feb217e51fec5c08eb4ef148481f361` (tree `e7f991f8ff02318f731b7ce272f00144a649c347`)
- **Candidate sibling snapshots audited (read-only; live repositories untouched):**
  - `ada`: A09 candidate `8327b2b9266313cb91cc25717d582625450d99ee` (tree `6595e44dad39ac23163f74c4417c3aac2d093ef2`, atop `v0.4.4` / `adapters/self/sharedstore/pgwirecas/v0.1.1` `b2e066e29170e641a1cc26b0fdfeabe0986efacc`)
  - `nectere`: V08 candidate `5237aaf990ec1e8f5d68310a3d9b9040abc45be8` (tree `499f6a621a8c14948ab022a576bc93caeeb9c434`, atop `v2.9.0` `dfd9724848dc39fd77a125429ec9c103826d7848`)
  - `ada-conversation`: `v0.2.1` `e44cd55ea353fe2977a7b1be28efd1b22f758a77`
  - `catena-labs`: `v0.2.3` `446cece84571de81fe233c3e20469ae6f8f995dd`
  - Note on `nectere` baseline vs B00-final: `v2.9.0` (`dfd97248`) differs from B00-final `cd2bf184` by 2 commits (`2723615d`, `cd2bf184`) touching only `integration/{correctiondrill,extcompat}/go.{mod,sum}` (0 Go source edits).
- **Immutable historical records preserved byte-identical:**
  - `QUALIFICATION.md` (`bd9b3ceff4dbdfabb0e8554b48f2cf1feeab879eb623343b5890848ab4bf4552`)
  - `collection.json` (`16a7ac13cf0c5ace2cdbff0aa9e6263974b07b1862b1af1c7b03291f0f46c3b2`)
  - `qualification/packaged.sh` (`178f49379e52fa198fd8d9733caf264ca7e848008a736b70fac45a312b092367`)
  - `qualification/MATER_C02_REPORT.md` (`fff0fb442089d91595a6497893a54f52d45c7f270b9bf7981ec579a4a4e71b33`)
  - `qualification/results/*` (all 12 files untouched)

## 2. Locked Policy & Compiler Digests

| Artifact | SHA-256 / Digest |
|---|---|
| `faric` (`github.com/WillBeebe/fari/wire/cmd/faric`, `vcs.revision=7b8720b9b3f4ff39aeea43b1ca6ee803c3e38089`, `vcs.modified=false`, `linux/amd64`) | `f50a142a451dead67838e36afa66de2a3054528132215d3d171def7106e8e1cd` |
| `cmd/farisite/archpolicy/archpolicy.fari` (`FariSourceDigest`) | `b118c0eee6f3394cdfa722af115fabee42dcea37af71c43c49eefbbfdaa86943` |
| `cmd/farisite/archpolicy/archpolicy_gen.go` (byte-identical to fresh `faric` regeneration) | `bd4313204e9f564df897366083fc7b273d321061743059b56110474a9fb3b9a5` |
| `archpolicy.FariInterfaceDigest` | `59a712ee67a9a1bee1b8f0aeedd524866c46ecb558e34acef9328df7f4aba824` |
| `archpolicy.FariPlanDigest` | `b0218506a8283cc3ad5389e005276460804077632b5c2b95ec60e80ae0e46c75` |

## 3. Target, Module & Stale-Reference Audit

- **Required targets (`113 -> 137`, net `+24`):**
  - `109 / 109` shared baseline targets are identical across `repo`, `module_dir`, `layer`, `pattern`, `expected_packages`, `handoff_owner`, and `milestone` (0 dropped).
  - `4` targets relocated in-place to nested modules with identical `expected_packages` and `handoff_owner`: `ada(.)/{provider,test}:./conversation` -> `ada(conversation)/{provider,test}:.`; `ada(.)/{provider,test}:./adapters/nectere` -> `ada(adapters/nectere)/{provider,test}:.`.
  - `24` net new targets (`+4` `nectere` root `./voicecli` and `./cmd/nectere-voice`; `+5` `nectere/voice` `./driver`, `./cmd/nectere-voice` [provider only, 0 `*_test.go`], `./internal/timingobs`; `+2` `ada` root `./cmd/ada`; `+3` `ada/conversation` `./cli`, `./cmd/ada` [provider only]; `+4` `ada/adapters/nectere` `./cli`, `./cmd/ada` [provider only], `./eventumtest` [test only]; `+2` `ada/adapters/self/operational/nectere` `.`; `+2` `ada/bundle` `./cmd/ada`; `+2` runtime `ada-nectere-review-port` and `nectere-voice-client-host`).
- **Stale gate targets:** `0` stale root `ada` `./conversation`, `./adapters/nectere`, or `./adapters/self/operational/nectere` targets remain in `qualification/kernel-expectation.json`, `qualification/kernel-profile-spec.json`, `qualification/candidate-spec.json`, `qualification/consumer-probes.json`, `qualification/verify.sh`, or `.github/workflows/ci.yml`. `0` residual moved packages remain under `ada` root (`34` pkgs) or `nectere` root (`423` pkgs).
- **Runtime handoffs & protocol edges:** `8 / 8` `runtime_handoffs` match identically between `kernel-profile-spec.json` and `kernel-expectation.json`, match `candidate-spec.json` on `(id, from, to, protocol, protocol_version, decision_owner, status)`, pass `archpolicy_check_runtime_handoff`, and are all locked in `kernel-expectation.json` `required_edges` (`11 -> 16`: `3` module, `5` package, `8` runtime).
- **Independent review of C02b `archpolicy.fari` adjustments (all verified narrow):**
  - `r8/p8` (`ada/adapters/nectere -> nectere`, `nectere-review-port-http`, `v1`) and `r9/p9` (`nectere/voice -> nectere`, `nectere-voice-http`, `v1`): exact tuple match with owner required.
  - `is_n_turnwire_pkg`: exact `eq512` on `github.com/WillBeebe/nectere/v2/internal/turnwire` (stdlib-only; direct imports and subpackages remain denied); `voicecli` reaches only `internal/turnwire` and `internal/voicegraph/timingapi` inside `nectere/v2/internal`.
  - `is_ada_self_pkg` vs `is_ada_sharedstore_pkg`: `ada/adapters/nectere` and `eventumtest` have `0` direct imports of `ada/self` (reachable strictly transitively through `github.com/WillBeebe/ada`, matching root `ada`'s 7 `ada/self` packages); direct `ada/self` and both direct and transitive `ada/adapters/self` remain denied.

## 4. Audit Findings & Reported Blockers

### A. Reported Missing-Coverage Finding (C03-owned files; NOT silently dropped)

- **`ada/adapters/nectere/internal/loopbacktest` (`12 / 13` nested packages covered in C03 specs; `1` omitted):**
  - Contains `loopback.go` (test helper importing `testing` and `net/http/httptest`) and `loopback_test.go` (`2` top-level tests, `14` subtests: `TestLoopbackPortAuthAndCounting` and `TestRunContractSuiteBothCapabilityProfilesLoopback`), split out of `ada/adapters/internal/adaptertest/adaptertest_test.go` in A05.
  - Executed by `ada`'s `make verify-integrations` (`go -C adapters/nectere test ./...`), `qualification/verify-wave.sh` (`./...`), and (as of C04b) `qualification/verify.sh`, and transitively dependency-scanned via `ada/adapters/nectere` and `eventumtest` tests.
  - **Gap (resolved in C04b follow-up for G01 `REG-01`):** In C04, `qualification/verify.sh:182` (`mater_stack`) and `qualification/verify.sh:337` (`mater_c02` with `MATER_C02_GOWORK=off`) ran `(cd adapters/nectere && suite_pkg ada-adapters-nectere . ./cli ./eventumtest)`, omitting `./internal/loopbacktest`; C04 left it unedited to stay strictly within C04 ownership. Resolved in C04b by appending `./internal/loopbacktest` to both `qualification/verify.sh` invocations (`mater_stack` and `mater_c02` `GOWORK=off`) and listing it in the `mater-c02` dry-run echo. `qualification/consumer-probes.json`, `qualification/candidate-spec.json`, `qualification/kernel-profile-spec.json`, and `qualification/kernel-expectation.json` remain intentionally untouched (matching pre-split `ada/adapters/internal/adaptertest` convention and preserving the `137` required-target count).
- **New root-module internal packages (informational, matches baseline convention):** `nectere/v2/internal/reviewhttp`, `nectere/v2/internal/turnwire`, and `ada/internal/adacli` are root-module internal packages tested by each repo's root `go test ./...` and transitively scanned via `turnloopapi`, `voicecli`, and `cmd/ada` (matching pre-existing `internal/voicegraph`, `internal/conversation/*`, and `adapters/internal/delivery`).

### B. Non-Blocking C03 Spec / Release-Metadata Discrepancies (documented, C03-owned files untouched)

1. **Stale `"Pending archpolicy.fari allowlist addition alongside C04."` sentence** in `candidate-spec.json:374,414` and `kernel-profile-spec.json:236,240` (now satisfied by C02b `r8/p8` and `r9/p9`). Preserved verbatim in `kernel-expectation.json` `runtime_handoffs` because `TestC01TrackedKernelSpecAndExpectationValid` enforces exact `slices.Equal`.
2. **Three `milestone` labels in `kernel-profile-spec.json`** (mirrored in `kernel-expectation.json` for strict parity): `nectere-voicecli-{provider,test}` labeled `V04` (introduced in `V05`); `ada-adapters-nectere-{provider,test,cli-provider,cli-test,cmd-provider}` labeled `A04` (extracted in `A06`/`A07`, module in `A08`); `ada-operational-nectere-{provider,test}` labeled `A06` (extracted in `A04`, module in `A08`).
3. **Pre-existing `kernel-profile-spec.json` metadata drift vs `candidate-spec.json`:** `protocol_versions` lists `wire/v0.2.0` and `file/v0.1.0` (`status: active`) vs `candidate-spec.json`'s `wire/v0.4.0` and `file/v0.2.2` (`status: candidate`), and line 4 `description` still cites `Mater v0.5.0`.
4. **Runtime handoff `from` granularity:** `r2` (`ada-nectere-adapter`), `r6` (`nectere-voice-conversation`), and `r7` (`ada-host-conversation`) retain repo-level `from` IDs (`ada`, `nectere`), while `r8`/`r9` use module-level IDs (`ada/adapters/nectere`, `nectere/voice`).
5. **`ada/adapters/self/sharedstore/pgwirecas` `ahead=1`:** Legitimate test-only A02 update (`q2_multiproc_test.go` adds `internal/adacli`, `mater/checkpoint`, and `fencedstaging` to the C21 exclusion check); note for P01 wave planning.
6. **`ada/.github/workflows/test.yml` vs `nested-modules.yml` (clarified in C04b for G01 `REG-05`):** `test.yml` itself covers root `ada` and does not declare standalone `GOWORK=off` jobs for `AV`/`AN`/`AO`/`AF`, keeping `Test` free of unpublished-module self-references during P01 root tagging. However, A09 already added `ada/.github/workflows/nested-modules.yml` declaring all 5 explicit standalone `GOWORK=off -mod=readonly` jobs (`AV`, `AN`, `AO`, `AF`, and `pgwirecas`) plus the `nested-modules` aggregate check, pending promotion to a required status check in P02 once published pins are committed (with `make verify-integrations` covering pre-release staging).

### C. Provider-Tag Blocks (`BLOCKED_ON_PROVIDER`, Expected Pre-P01/P02)

- Standalone `GOWORK=off` builds and `candidate-check` / `candidate -complete` fail on the 5 new nested modules (`AV`, `AN`, `AO`, `AF`, `NV`) because their parent/sibling `require` pins and `go.sum` entries await published clean `ada` and `nectere/v2` tags in P01/P02. Staging Gate W checks (`GOWORK=<external>`) prove sibling compatibility only and are never relabeled as published-pin verification.

### D. Unrelated Legacy Blockers (Archived Separately — Not Host Split v1 Regressions)

- **Preserved `expected_module_pins` (`catena-mater-v1.0.1-expectation`):** `github.com/WillBeebe/mater` expected `v1.0.1` vs `v1.0.2` in the `v1.5.0` wave, and `github.com/WillBeebe/pgwire` expected `v0.1.1` vs `v0.1.2` (retained per `TestC02TrackedSpecExpectationCoverageAndPinPreservation`; `nectere/sdk v0.1.0` matches).
- **Pre-existing `unverified-generated-code`:** `23` in `nectere` (7 missing `.fari` CSS sources, 10 `source_digest_mismatch`, 1 `no_source_digest`, 5 `regeneration_mismatch`), plus `5` in `fari`, `1` in `nexum`, and `1` in `vestigium` (per B03 fleet baseline).
- **Planned unavailable target:** `nectere(.)[test]:./internal/exttest` (ticket `S03`, absent from `nectere` `main`).
- **Pre-existing `waves -strict-pins` post-tag `ahead=1` modules (B03):** `comlink`, `fari/wire`, `mater`, `memoria`, `memoria/mater`, `pgwire`, `posta` (Go 1.27 / `gofmt` commits past latest tags).
- **Isolated 5-repo stack absence:** `15` sibling repos omitted in `waves -check` and `76` `missing-required-repo` blockers in `candidate -complete` (scoped engineering verification, **not** fleet readiness).
