# Catena 1.0.1 qualification

Catena 1.0.1 pins [Nectere 2.0.0](https://github.com/WillBeebe/nectere/releases/tag/v2.0.0) and [Memoria 8b7bb890](https://github.com/WillBeebe/memoria/commit/8b7bb89025312c98530e760b6061e02941fa638e). The Memoria revision contains the reviewed lesson digests for the new Nectere module path. Fari 5.0.0, Comlink 1.6.0, Nexum 3.7.0, Eventum 0.1.0 and Cogitamus 7d761d0f are unchanged.

**The [independent operator pilot](qualification/PILOT.md) remains outstanding.** The [1.0.0 rehearsal](https://github.com/WillBeebe/catena/blob/v1.0.0/QUALIFICATION.md) used two machines under one administrator. Its signed replies belong to that earlier release. Generate new inputs for 1.0.1.

The seven Git revisions in [collection.json](collection.json) define this release. Five projects use a release tag and its expected commit. Cogitamus and Memoria use exact commits. Go users should follow [Nectere’s v2 migration guide](https://github.com/WillBeebe/nectere/blob/v2.0.0/docs/nectere-2.md) before updating imports.

Run `go run ./cmd/farisite pins` to list the revisions. With all seven repositories cloned beside Catena and their tags fetched, run `go run ./cmd/farisite pins ..`. That check reads Git objects without changing worktrees and fails on a missing tag, an unavailable commit or a tag pointing elsewhere. It does not verify installed binaries.

## Source and package checks

- Compare Fari's release manifest and the four archives with the published checksum list. Check that both conversation examples generate the recorded Go and Erlang code. The caption replay must reach a final yes at receipt 5, revision 4.
- Confirm that Nectere uses the pinned Fari wire commit, Memoria commit, Comlink 1.6.0, Nexum 3.7.0 and Eventum 0.1.0. Check the Nectere v2 module path and the signed Nectere Extensions 1.2.0 dependency. Test with an empty workspace and the published dependencies. Reject local module overrides.
- Use the [Nexum joint release runner](https://github.com/WillBeebe/nexum/tree/b34c0458f1352dfab22c32b509c3919d3e7c4ce8/scripts/release) with `NEXUM_NECTERE_MODULE=published` and the three pinned source revisions. Keep the runner revision separate from the Nexum runtime tag. Verify the handoff against independent pins and reject a settlement after changing its subject.
- Run the shared lesson audit across the pinned Cogitamus, Memoria and Nectere trees. Retain the evidence digests for all 187 records. Study results supply no authority to edit a task.

### Repeat the Linux qualification

Use Linux amd64, Go 1.26.0 on PATH, Git with SHA-256 repository support, Bash, GNU patch, GNU coreutils and an existing Go module cache. Tests need local sockets. The [qualification script](qualification/verify.sh) reads the seven source pins from this checkout. The four extra tools and the separate Nexum runner revision are in [tools.txt](qualification/tools.txt). Keep their Git repositories alongside the seven projects. The Nexum clone needs both v3.7.0 and the runner commit. If the runner lives in a separate clone, set `RUNNER` to its absolute path.

Run with Go and the standard system tools on `PATH`. Keep any existing `faric` off `PATH` during the joint run. The native test gets the verified compiler through `FARIC` and the matching source through `FARI_WIRE`. A separate test clears `FARIC` to exercise verification without a compiler.

Set `REPOS` to the parent directory containing the clones and `FARI_DIST` to a directory with all seven files from the Fari v5.0.0 release. The script exports committed files into a fresh directory and disables Go module downloads. Use a short path with space for two clean builds. For the joint run, set `TMPDIR` to a short, private path outside Git, such as the output of `mktemp -d /var/tmp/t.XXXXXX`. Go test fixtures use both temporary directories. Long paths can exceed the Unix socket limit, and a parent checkout changes the non-repository test. Check the free space and quota on `/tmp` separately. The swarm tests clear `NECTERE_SCRATCH_ROOT` and can compile there even when other temporary files use another volume.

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

To repeat the [native package workflow](.github/workflows/published-packages.yml) on Linux or macOS, amd64 or arm64, use a trusted Nectere clone with the v2.0.0 tag and a populated Go module cache. Download `SHA256SUMS` and the core `nectere-<os>-<arch>.tar.gz` for the host from [Nectere 2.0.0](https://github.com/WillBeebe/nectere/releases/tag/v2.0.0) to `NECTERE_DIST`. Use Bash, Git, Go, shasum and a short, private temporary path. The [script](qualification/packaged.sh) checks the manifest and archive before extraction, compares the daemon revision and verifies the extensions. It starts isolated daemons with disposable tasks and saves the results. The installed plugin is untouched.

```sh
work=$(mktemp -d)
bash qualification/packaged.sh "$REPOS/nectere" "$NECTERE_DIST" "$work/native"
```

Use clean hosts and disposable tasks. Verify artifact digests before installation. Run a four-track call with an explicitly selected task. Require zero edits on previews, one hold and one verified checkpoint after a valid final answer. Repeat cancellation, mismatched grants and duplicate delivery. Restart the daemon and verify Eventum review state and late dissent. Check the same signed evidence independently on the receiving host.

For rollback, stop new calls, drain or cancel pending turns, preserve current stores and restore the previously verified binaries with their matching stores. Confirm that redelivering an old final result cannot apply another edit. Keep older registry objects available. The original Nectere 1.29.0 Mac package fails during default TurnLoop startup and is unsuitable for a Mac rollback.

Apple Developer ID signing and notarization are deferred. List the supported platforms and verified limitations with the final receipts. A passing source test alone cannot qualify published downloads.

## Package verification

For a return to Catena 1.0.0, restore Nectere 1.29.1 with the matching store. The new extension snapshot has five signed packages at registry sequence 3. The earlier objects remain available for clients using the previous lock.

| Download | SHA-256 of the published `SHA256SUMS` |
| --- | --- |
| Fari 5.0.0 | `6e6546ae83f23df9c7683eb9e400b80ed02d1dd02d3e1845ceefa38467276915` |
| Comlink 1.6.0 | `213870870e2b5aa34c2fd751912536717861e1d938212b3bff4092a4faf9e8c3` |
| Nectere 2.0.0 | `888b5c7103920a0a4d11103eacc48af5f757a3d26b321063c9706693dda87127` |

## Checks on the published packages

The [native package jobs](https://github.com/WillBeebe/catena/actions/runs/50985653201) downloaded Nectere 2.0.0 from the public release on Linux and macOS, amd64 and arm64. Each checked the archive hash, module path, clean source revision, signed extensions and runtime version. Each ran a four-track call and exercised witness review, pending review recovery and brokered worker restart. The package checker and its inputs are unchanged since [dbc17eb](https://github.com/WillBeebe/catena/commit/dbc17eba62284f7bbd8d9c94b0938a3dd9dc069c).

The Linux amd64 rehearsal used synthetic stills, video, audio and revised captions. In both default and journal modes, previews at receipts 6 and 7 left the graph unchanged. The approved final at receipt 11 applied one hold and wrote one checkpoint. Cancellation, a stale grant and a superseded continuation all prevented a stale final from applying. A duplicate final after restart returned HTTP 409 and left the checkpoint byte for byte unchanged.

A delayed observer recovered the first rejection and the two approvals. Restoring a frozen Nectere 1.29.1 store with its matching binary removed the 2.0.0 marker and preserved the original checkpoint. This exercised a disposable store.

## Helper version checks

The [original Nectere dispatch test](https://github.com/WillBeebe/nectere/blob/v2.0.0/cmd/nectere-exec/main_test.go#L312) expects every role to report the host version. Ten built-in roles report 2.0.0. The signed gate witness and pacer delegate to [Nectere Extensions 1.2.0](https://github.com/WillBeebe/nectere-extensions/tree/v1.2.0), whose executable helpers report the v1.29.0 SDK version. All 56 helper copies in the 28 public archives matched the eight signed platform assets. The two helpers retained NDJSON protocol 1.

The joint run applies a [test-only correction](qualification/helper-version.patch) to this one expectation. It requires exactly 1.29.0 for those two roles, checks both standalone commands and preserves the other ten version checks. The [setup script](qualification/prepare-overlay.sh) checks the upstream test and runner hashes. It prepares a Go overlay and [adds it to the Nectere race-test invocation](qualification/runner-test.patch) in the temporary runner export. Production code, build inputs, vet, publisher keys and distributed binaries are unchanged. Running the unmodified upstream test at this tag still reproduces the incorrect expectation.

The four-platform check covers execution. It confers no Apple Developer ID signature or notarization.

## Joint qualification

The [release reports](qualification/results) cover Nectere, Comlink and Nexum. They include a comparison of three commands built twice under separate local signing identities, a capacity simulation and a dependency check. The simulation makes no claim about production capacity. On Linux amd64, Go 1.26.0 passed vet and race tests in 331 packages. Another 80 had no tests.

| Project | Packages with race tests | Additional checks |
| --- | ---: | --- |
| [Nectere 2.0.0](qualification/results/nectere.json) | 256 | Three Nexum handoff methods and the published Nexum dependency |
| [Nexum 3.7.0](qualification/results/nexum.json) | 43 | Handoff settlement, changed inputs and independent review slots |
| [Comlink 1.6.0](qualification/results/comlink.json) | 32 | 51 adapter tests |

After an interrupted terminal session, the final Nectere run divided the same 326 package paths into three disjoint groups. Each used the test overlay above and race detection with the Go test cache disabled. The pinned runner's collector checked the combined logs against the complete package list. The 169 selected cross-project checks and all 187 lesson records passed separately.

The [signed build comparison](qualification/results/speculum.json) reproduced all three Linux amd64 command binaries. A separate cold build on Linux and a cross-build on an Apple silicon Mac matched all three [expected digests](qualification/linux-amd64.sha256). Only `dag-ctl` changed from 1.0.0. These machines shared one administrator.

The [dependency report](qualification/results/vestigium.json) verified nine current claims on 22 December 2026 at 06:03:48 UTC. Changing the Nexum source digest in a copy invalidated five dependent claims. Three unrelated claims stayed current. The [original graph](qualification/results/memory.json) was preserved. Recheck the evidence after **23 December 2026 at 06:03:48 UTC** or whenever the inputs change.

For a future independent pilot, follow the [two-operator instructions](qualification/PILOT.md) and retain the exact 1.0.1 inputs on both machines before comparing signed responses.
