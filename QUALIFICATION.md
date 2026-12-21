# Catena 1.0 qualification

These are candidate inputs for the first release. The seven Git revisions in [collection.json](collection.json) define the set. Each target is a version to check before promotion. Cogitamus and Memoria use exact commits.

Run `go run ./cmd/farisite pins` to list the revisions. With all seven repositories cloned beside Catena and their tags fetched, run `go run ./cmd/farisite pins ..`. That check reads Git objects without changing worktrees and fails on a missing tag, an unavailable commit or a tag pointing elsewhere. It does not verify installed binaries.

## Source and package checks

- Compare Fari's release manifest and the four archives with the published checksum list. Check that both conversation examples generate the recorded Go and Erlang code. The caption replay must reach a final yes at receipt 5, revision 4.
- Confirm that Nectere uses the pinned Fari wire commit, Memoria commit, Comlink 1.6.0, Nexum 3.7.0 and Eventum 0.1.0. Test with an empty workspace and the published dependencies. Reject local module overrides.
- Use the [Nexum joint release runner](https://github.com/WillBeebe/nexum/tree/b34c0458f1352dfab22c32b509c3919d3e7c4ce8/scripts/release) with `NEXUM_NECTERE_MODULE=published` and the three candidate source revisions. Keep the runner revision separate from the Nexum runtime tag. Verify the handoff against independent pins and reject a settlement after changing its subject.
- Run the shared lesson audit across the pinned Cogitamus, Memoria and Nectere trees. Retain the evidence digests for all 187 records. Study results supply no authority to edit a task.

### Repeat the Linux qualification

Use Linux amd64, Go 1.26.0 on PATH, Git with SHA-256 repository support, Bash, GNU coreutils and an existing Go module cache. Tests need local sockets. The [qualification script](qualification/verify.sh) reads the seven source pins from this checkout. The four extra tools and the separate Nexum runner revision are in [tools.txt](qualification/tools.txt). Keep their Git repositories alongside the seven projects. The Nexum clone needs both v3.7.0 and the runner commit. If the runner lives in a separate clone, set `RUNNER` to its absolute path.

Set `REPOS` to the parent directory containing the clones and `FARI_DIST` to a directory with all seven files from the Fari v5.0.0 release. The script exports committed files into a fresh directory and disables Go module downloads. Use a short path with space for two clean builds and broker scratch files. Set `NECTERE_SCRATCH_ROOT` to a separate short, private path if needed. For the joint run, point TMPDIR outside any Git checkout so directory discovery tests can exercise a non-repository path. The [host check](qualification/runner-preflight.sh) tests JavaScript timer support. If Gjs is installed, ensure its matching GjsPrivate typelib is discoverable via `GI_TYPELIB_PATH`. Treat test logs and test identities as private.

```sh
export REPOS FARI_DIST
work=$(mktemp -d)
bash qualification/verify.sh "$REPOS" "$work/direct" direct
bash qualification/verify.sh "$REPOS" "$work/joint" runner
```

The `direct` run verifies the compiler archives and selected modules, regenerates the signed fixture and policies, audits the lessons and runs the 169 selected checks under the race detector. The quicker `stage` mode stops before the race tests. The `runner` run adds separate builds, signed comparisons, full downstream tests and a graph of claims affected by a changed input. Run `go run ./cmd/farisite pins "$REPOS"` separately to compare the published tags.

## Installed rehearsal

Use clean hosts and disposable tasks. Verify artifact digests before installation. Run a four-track call with an explicitly selected task. Require zero edits on previews, one hold and one verified checkpoint after a valid final answer. Repeat cancellation, mismatched grants and duplicate delivery. Restart the daemon and verify Eventum review state and late dissent. Check the same signed evidence independently on the receiving host.

For rollback, stop new calls, drain or cancel pending turns, preserve current stores and restore the previously verified binaries with their matching stores. Confirm that redelivering an old final result cannot apply another edit. Keep older registry objects available. The original Nectere 1.29.0 Mac package fails during default TurnLoop startup and is unsuitable for a Mac rollback.

Apple Developer ID signing and notarization are deferred. List the supported platforms and verified limitations with the final receipts. A passing source test alone cannot qualify published downloads.

## Results recorded on 21 December 2026

The [Fari 5.0.0 release](https://github.com/WillBeebe/fari/releases/tag/v5.0.0) passed [Linux and macOS checks](https://github.com/WillBeebe/fari/actions/runs/50898484729). All seven files downloaded from the public release matched the staged files. Two Linux builds produced identical archives for each target. An Apple silicon Mac independently reproduced the Darwin arm64 and Linux amd64 compiler binaries. Both machines were operated by the same administrator.

| Download | SHA-256 of the published `SHA256SUMS` |
| --- | --- |
| Fari 5.0.0 | `6e6546ae83f23df9c7683eb9e400b80ed02d1dd02d3e1845ceefa38467276915` |
| Comlink 1.6.0 | `213870870e2b5aa34c2fd751912536717861e1d938212b3bff4092a4faf9e8c3` |

On Linux amd64 and macOS arm64 the [default installer](https://github.com/WillBeebe/comlink/commit/eb9baec5151d8643dc73e1d359a28424ffd428ea) installed Comlink 1.6.0 into temporary homes. Both passed the V3 binary interoperability test. The downloaded Fari compilers checked the timing program and returned identical final caption receipts. Each machine also passed all eight selected Nexum handoff and review tests. Those tests used fixtures on each host. The Nectere release and the independent operator pilot are separate steps.

### Cross-host transfer and recovery

On macOS arm64 we ran [the public fixture generator](https://github.com/WillBeebe/nectere/blob/d931f63adb6444f0e7e7cffc46ff4eb814e36e15/internal/reproduction/testdata/fari5/generate.go) from the Fari 5.0.0 wire module. The generator uses a deterministic test identity. The Linux amd64 receiver pinned 2,802 bytes and SHA-256 `c84558ab3972634b8c2ab45502a2913725e236ed37e1860441a205e357e309f1` before the transfer.

Nexum 3.7.0 Portus read ranges over SSH. A one-byte change failed the integrity check and left the destination unpublished. Two fresh processes stopped after writing 711 and 931 bytes. A third resumed at 1,642 and read the remaining 1,160. The next delivery read zero bytes. Both Nectere and Speculum verified the received embedded and detached receipts and rejected an altered trial count. The Mac also passed the required reproduction, aggregation and counterexample handoff tests.

This exercise used one administrator, a public test vector and an SSH reader. It establishes transfer recovery for that fixture. Independent operators and a production Comlink call were outside its scope.

### Integration findings

Using a local replacement for Nexum made Go report a development build to Nectere's extension checker. The release runner now compares the downloaded module with the pinned Nexum source tree in each build and test directory. In published mode a replacement or any source difference fails the check. The four affected tests passed using the released dependency.

Nectere [d931f63a](https://github.com/WillBeebe/nectere/commit/d931f63adb6444f0e7e7cffc46ff4eb814e36e15) passed [clean-cache and offline dependency verification](https://github.com/WillBeebe/nectere/actions/runs/50912603872) and the [release preflight](https://github.com/WillBeebe/nectere/actions/runs/50912593368). The Linux core build passed package checks for 21 executables and five extensions. Default and journaled runs each passed four packaged checks, including a four-track conversation and an Eventum restart. The Linux 1.29.0 control passed the same four checks.

### Selected checks at the pinned revisions

The Linux pass covered 166 tests and three fuzz seed suites. This included 1,000 fault seeds, 1,440 review schedules, settlement after a subject change, simultaneous delivery, process death and recovery. All 187 study records matched their pinned evidence and all 16 generated policy pairs matched the published compiler's output. Speculum checked matching signed pairs of `nex`, `comlink` and `dag-ctl` from separate build caches on one Linux machine.

The packaged Linux recovery exercise retried the same final after restart. The daemon returned HTTP 409. The board stayed unchanged with one hold and the same checkpoint. A separate restore test saved a 1.29.0 store, opened and edited a copy with 1.29.1, then restored the saved bytes and reopened them with 1.29.0. The later task was absent. Both tests passed with the operation journal enabled and disabled. They used orderly daemon shutdowns.

An earlier Linux package lost the first dissent from Eventum's projection when its first observation followed a rejection and reclaim. The new observer samples the cursor and review slots under one lock. After restart or a new snapshot it can restore a complete settled review from retained events. It excludes incomplete, conflicting, repaired and revoked histories. This recovery never initiates a live repair.

The delayed-observer check started the first daemon without Eventum. On restart the [corrected binary](https://github.com/WillBeebe/nectere/commit/d931f63adb6444f0e7e7cffc46ff4eb814e36e15) preserved the first rejection, its safety hold and both later approvals. The ordinary package test passed 20 consecutive restarts. Separate regression tests interrupted persistence between the event marker and the obligation write, then reopened the store twice. Recovery beyond the retained event history is unverified.
