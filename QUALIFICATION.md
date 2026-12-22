# Catena 1.0 qualification

**Catena 1.0.0 ships with the [independent operator pilot](qualification/PILOT.md) outstanding.** On 21–22 December 2026 the published packages ran the same compiler-checked four-track conversation on four platforms. Two machines reproduced all three command binaries under one administrator. The rehearsal tested verification and refusal handling. Independent human decisions remain untested.

The seven Git revisions in [collection.json](collection.json) define this release. Five projects use a release tag and its expected commit. Cogitamus and Memoria use exact commits. Nectere 2.0 has a separate release process.

Run `go run ./cmd/farisite pins` to list the revisions. With all seven repositories cloned beside Catena and their tags fetched, run `go run ./cmd/farisite pins ..`. That check reads Git objects without changing worktrees and fails on a missing tag, an unavailable commit or a tag pointing elsewhere. It does not verify installed binaries.

## Source and package checks

- Compare Fari's release manifest and the four archives with the published checksum list. Check that both conversation examples generate the recorded Go and Erlang code. The caption replay must reach a final yes at receipt 5, revision 4.
- Confirm that Nectere uses the pinned Fari wire commit, Memoria commit, Comlink 1.6.0, Nexum 3.7.0 and Eventum 0.1.0. Test with an empty workspace and the published dependencies. Reject local module overrides.
- Use the [Nexum joint release runner](https://github.com/WillBeebe/nexum/tree/b34c0458f1352dfab22c32b509c3919d3e7c4ce8/scripts/release) with `NEXUM_NECTERE_MODULE=published` and the three pinned source revisions. Keep the runner revision separate from the Nexum runtime tag. Verify the handoff against independent pins and reject a settlement after changing its subject.
- Run the shared lesson audit across the pinned Cogitamus, Memoria and Nectere trees. Retain the evidence digests for all 187 records. Study results supply no authority to edit a task.

### Repeat the Linux qualification

Use Linux amd64, Go 1.26.0 on PATH, Git with SHA-256 repository support, Bash, GNU coreutils and an existing Go module cache. Tests need local sockets. The [qualification script](qualification/verify.sh) reads the seven source pins from this checkout. The four extra tools and the separate Nexum runner revision are in [tools.txt](qualification/tools.txt). Keep their Git repositories alongside the seven projects. The Nexum clone needs both v3.7.0 and the runner commit. If the runner lives in a separate clone, set `RUNNER` to its absolute path.

Set `REPOS` to the parent directory containing the clones and `FARI_DIST` to a directory with all seven files from the Fari v5.0.0 release. The script exports committed files into a fresh directory and disables Go module downloads. Use a short path with space for two clean builds. For the joint run, point `TMPDIR` outside any Git checkout so directory discovery tests can exercise a non-repository path. Check the free space and quota on `/tmp` separately. The swarm tests clear `NECTERE_SCRATCH_ROOT` and can compile there even when other temporary files use another volume.

The [host check](qualification/runner-preflight.sh) tests JavaScript timer support. If Gjs is installed, ensure its matching GjsPrivate typelib is discoverable via `GI_TYPELIB_PATH`. Treat test logs and test identities as private.

```sh
export REPOS FARI_DIST
work=$(mktemp -d)
bash qualification/verify.sh "$REPOS" "$work/direct" direct
bash qualification/verify.sh "$REPOS" "$work/joint" runner
```

The `direct` run verifies the compiler archives and selected modules, regenerates the signed fixture and policies, audits the lessons and runs the 169 selected checks under the race detector. The quicker `stage` mode stops before the race tests. The `runner` run adds separate builds, signed comparisons, full downstream tests and a graph of claims affected by a changed input. Run `go run ./cmd/farisite pins "$REPOS"` separately to compare the published tags.

To reproduce just the three Linux amd64 command binaries with Go 1.26.0, run `bash qualification/rebuild.sh "$REPOS" "$work/build"`. This [smaller check](qualification/rebuild.sh) needs the Nexum, Comlink and Nectere clones, cached modules and shasum. It exports the recorded commits, uses a new build cache and compares the files with the [expected digests](qualification/linux-amd64.sha256). Those hashes apply to this specific build recipe. The distributed archives use separate checksums. Retain your own copy of the reviewed pins and recipes before comparing builds with another operator.

## Installed rehearsal

To repeat the [native package workflow](.github/workflows/published-packages.yml) on Linux or macOS, amd64 or arm64, use a trusted Nectere clone with the v1.29.1 tag and a populated Go module cache. Download `SHA256SUMS` and the core `nectere-<os>-<arch>.tar.gz` for the host from [Nectere 1.29.1](https://github.com/WillBeebe/nectere/releases/tag/v1.29.1) to `NECTERE_DIST`. Use Bash, Git, Go, shasum and a short, private temporary path. The [script](qualification/packaged.sh) checks the manifest and archive before extraction, compares the daemon revision and verifies the extensions. It starts isolated daemons with disposable tasks and saves the results. The installed plugin is untouched.

```sh
work=$(mktemp -d)
bash qualification/packaged.sh "$REPOS/nectere" "$NECTERE_DIST" "$work/native"
```

Use clean hosts and disposable tasks. Verify artifact digests before installation. Run a four-track call with an explicitly selected task. Require zero edits on previews, one hold and one verified checkpoint after a valid final answer. Repeat cancellation, mismatched grants and duplicate delivery. Restart the daemon and verify Eventum review state and late dissent. Check the same signed evidence independently on the receiving host.

For rollback, stop new calls, drain or cancel pending turns, preserve current stores and restore the previously verified binaries with their matching stores. Confirm that redelivering an old final result cannot apply another edit. Keep older registry objects available. The original Nectere 1.29.0 Mac package fails during default TurnLoop startup and is unsuitable for a Mac rollback.

Apple Developer ID signing and notarization are deferred. List the supported platforms and verified limitations with the final receipts. A passing source test alone cannot qualify published downloads.

## Results recorded on 21 December 2026

### Joint release checks

The [six reports](qualification/results) cover the pinned releases below, two signed builds of each command, a capacity simulation and a dependency check. Go 1.26.0 on Linux amd64 passed vet and race tests in 331 packages. Another 80 packages had no test files. Reruns used the same inputs for unchanged projects. The capacity simulation makes no claim about available production resources.

| Project | Packages with race tests | Additional checks |
| --- | ---: | --- |
| [Nectere 1.29.1](qualification/results/nectere.json) | 256 | Three Nexum handoff methods and the published Nexum dependency |
| [Nexum 3.7.0](qualification/results/nexum.json) | 43 | Handoff settlement, changed inputs and independent review slots |
| [Comlink 1.6.0](qualification/results/comlink.json) | 32 | 51 adapter tests |

One earlier Nectere run missed an optional Codex post-edit advisory under load. The cause was unconfirmed. The same test passed 50 consecutive retries, the whole hook package passed and the unshortened Nectere run passed in 58 minutes. No deadline changed.

The [dependency report](qualification/results/vestigium.json) verified nine current claims at 23:27:21 UTC. Changing only the Nexum source digest in a copy invalidated five dependent claims. The three unrelated claims stayed current. The [original graph](qualification/results/memory.json) was unchanged. The report records a freshness deadline of **22 December 2026 at 23:27:21 UTC**. Rerun the checks before relying on the conclusion after that time or after changing inputs. The snapshot remains a historical record.

### Compiler and client evidence

The [Fari 5.0.0 release](https://github.com/WillBeebe/fari/releases/tag/v5.0.0) passed [Linux and macOS checks](https://github.com/WillBeebe/fari/actions/runs/50898484729). All seven files downloaded from the public release matched the staged files. Two Linux builds produced identical archives for each target. An Apple silicon Mac independently reproduced the Darwin arm64 and Linux amd64 compiler binaries. Both machines were operated by the same administrator.

| Download | SHA-256 of the published `SHA256SUMS` |
| --- | --- |
| Fari 5.0.0 | `6e6546ae83f23df9c7683eb9e400b80ed02d1dd02d3e1845ceefa38467276915` |
| Comlink 1.6.0 | `213870870e2b5aa34c2fd751912536717861e1d938212b3bff4092a4faf9e8c3` |
| Nectere 1.29.1 | `0c3c9e23f40c82688a1ab21eec9cbbf0df8e0ef28c1979b43d3dee5cf0229114` |

On Linux amd64 and macOS arm64 the [default installer](https://github.com/WillBeebe/comlink/commit/eb9baec5151d8643dc73e1d359a28424ffd428ea) installed Comlink 1.6.0 into temporary homes. Both passed the V3 binary interoperability test. The downloaded Fari compilers checked the timing program and returned identical final caption receipts. Each machine also passed all eight selected Nexum handoff and review tests.

### Published Nectere 1.29.1 packages

All 34 jobs in the [tag build](https://github.com/WillBeebe/nectere/actions/runs/50916741365) passed. The published checksum list matched the separate build artifact. All 28 archives matched the release inventory, sizes and digests. The bundle checker verified the embedded revisions, dependencies, documents, extension signatures and contents on all four targets. Two negative checks rejected a modified checksum list and a damaged archive before extraction.

The [published package run](https://github.com/WillBeebe/catena/actions/runs/50921483938) passed 16 tests across four native runners. Each runner started the downloaded core daemon. The [earlier native build](https://github.com/WillBeebe/nectere/actions/runs/50912598277) separately checked the corresponding source revision. The other host packages received archive checks. Only the Linux Codex package received the additional four-track test shown below.

| Platform | Runtime evidence from downloaded files |
| --- | --- |
| Linux amd64 | The core passed four daemon tests. The isolated Codex bundle also completed the four-track call. Additional core checks covered cancellation, stale grants, duplicate finals, delayed observation and restoration to 1.29.0. |
| macOS arm64 | The Mac fetched the public core archive and passed the same four daemon tests. No rollback to 1.29.0 was attempted. |
| Linux arm64 and macOS amd64 | Each hosted runner verified the checksums and completed the four daemon tests on its native core download. |

The native tests exercised a worker restart, review and pending-review recovery, and a four-track call. The audio, image, video and caption inputs were synthetic. On all four platforms, previews at receipts 6 and 7 left the graph unchanged. The final yes at receipt 11 applied a hold and produced a checkpoint. The Eventum store preserved the rejection and both approvals across restart.

On the public Linux core, cancelling after the corrected preview prevented a subsequent final from applying. An intervening voice draft invalidated the hold grant even with the latest continuation. Both cases returned HTTP 409 on the final request, with zero checkpoints and no graph edits. A stale continuation also returned 409. The valid continuation then applied exactly one hold and one durable checkpoint. All three cases passed with the operation journal enabled and disabled.

### Cross-host transfer and recovery

On macOS arm64 we ran [the public fixture generator](https://github.com/WillBeebe/nectere/blob/d931f63adb6444f0e7e7cffc46ff4eb814e36e15/internal/reproduction/testdata/fari5/generate.go) from the Fari 5.0.0 wire module. The generator uses a deterministic test identity. The Linux amd64 receiver pinned 2,802 bytes and SHA-256 `c84558ab3972634b8c2ab45502a2913725e236ed37e1860441a205e357e309f1` before the transfer.

Nexum 3.7.0 Portus read ranges over SSH. A one-byte change failed the integrity check and left the destination unpublished. Two fresh processes stopped after writing 711 and 931 bytes. A third resumed at 1,642 and read the remaining 1,160. The next delivery read zero bytes. Both Nectere and Speculum verified the received embedded and detached receipts and rejected an altered trial count. The Mac also passed the required reproduction, aggregation and counterexample handoff tests.

This exercise used one administrator, a public test vector and an SSH reader. It establishes transfer recovery for that fixture. Independent operators and a production Comlink call were outside its scope.

### Integration findings

Using a local replacement for Nexum made Go report a development build to Nectere's extension checker. The release runner now compares the downloaded module with the pinned Nexum source tree in each build and test directory. In published mode a replacement or any source difference fails the check. The four affected tests passed using the released dependency.

Nectere [d931f63a](https://github.com/WillBeebe/nectere/commit/d931f63adb6444f0e7e7cffc46ff4eb814e36e15) passed [clean-cache and offline dependency verification](https://github.com/WillBeebe/nectere/actions/runs/50912603872) and the [release preflight](https://github.com/WillBeebe/nectere/actions/runs/50912593368). The Linux core build passed package checks for 21 executables and five extensions. Default and journaled runs each passed four packaged checks, including a four-track conversation and an Eventum restart. The Linux 1.29.0 control passed the same four checks.

### Selected checks at the pinned revisions

The Linux pass covered 166 tests and three fuzz seed suites. This included 1,000 fault seeds, 1,440 review schedules, settlement after a subject change, simultaneous delivery, process death and recovery. All 187 study records matched their pinned evidence and all 16 generated policy pairs matched the published compiler's output. Speculum checked matching signed pairs of `nex`, `comlink` and `dag-ctl` from separate build caches on one Linux machine. An Apple silicon Mac used the same recipe and Go 1.26.0 to cross-compile all three Linux amd64 binaries from the pinned Git objects. Each SHA-256 matched the Linux pair. A further Linux run of the portable rebuild script matched too. One operator supplied the inputs to both machines.

The packaged Linux recovery exercise retried the same final after restart. The daemon returned HTTP 409. The board stayed unchanged with one hold and the same checkpoint. A separate restore test saved a 1.29.0 store, opened and edited a copy with 1.29.1, then restored the saved bytes and reopened them with 1.29.0. The later task was absent. Both tests passed with the operation journal enabled and disabled. They used orderly daemon shutdowns.

An earlier Linux package lost the first dissent from Eventum's projection when its first observation followed a rejection and reclaim. The new observer samples the cursor and review slots under one lock. After restart or a new snapshot it can restore a complete settled review from retained events. It excludes incomplete, conflicting, repaired and revoked histories. This recovery never initiates a live repair.

The delayed-observer check started the first daemon without Eventum. On restart the [corrected binary](https://github.com/WillBeebe/nectere/commit/d931f63adb6444f0e7e7cffc46ff4eb814e36e15) preserved the first rejection, its safety hold and both later approvals. The ordinary package test passed 20 consecutive restarts. Separate regression tests interrupted persistence between the event marker and the obligation write, then reopened the store twice. Recovery beyond the retained event history is unverified.

## Signed challenges on 22 December 2026

Linux amd64 and macOS arm64 each rebuilt the Linux amd64 commands with Go 1.26.0 and a clean cache. Both machines checked the same seven source pins, six recipes, public pair fingerprint and signed requests. [Speculum](https://github.com/WillBeebe/speculum/tree/2d3527fc122b13185c5c23af567e2227a91bc03a) and Nectere 1.29.1 agreed on all six outcomes.

| Case | Observed on both machines |
| --- | --- |
| Three builds | The signed replies and both files for each of `nex`, `comlink` and `dag-ctl` verified as `reproduced`. |
| One altered byte | The signed comparison found the difference at byte zero and reported `signed_mismatch`. |
| Missing witness and simulated refusal | Each reported `unavailable`. A local decision record distinguished the refusal. Neither could authorize acceptance. |

An isolated Nectere swarm test replayed the six staged policies under the Go race detector. All three matching builds passed review and released the dependent task. For the altered file and both missing replies, the work report, acceptance and dependent task remained blocked even with two test votes. This was an in-process test using the two machines’ evidence.

A wrong-role signing attempt failed. Both verifiers rejected replay of a valid reply against a different request. The test identities stayed on separate machines controlled by one administrator. These results cover the verification mechanism. Independent review remains open.

## Before a wider pilot

Follow the [two-operator instructions](qualification/PILOT.md). Have two owners retain the agreed source, identity and recipe pins on their own machines. Each should verify the other build, exercise a refusal and confirm that no action can proceed on behalf of the declining owner. Use disposable tasks for the first operator call. Preserve a matching state backup for each host. Mac rollback to 1.29.0 remains unsuitable and Apple distribution signing is deferred.
