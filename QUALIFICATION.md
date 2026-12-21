# Catena 1.0 qualification

These are candidate inputs for the first release. The seven Git revisions in [collection.json](collection.json) define the set. Each target is a version to check before promotion. Cogitamus and Memoria use exact commits.

Run `go run ./cmd/farisite pins` to list the revisions. With all seven repositories cloned beside Catena and their tags fetched, run `go run ./cmd/farisite pins ..`. That check reads Git objects without changing worktrees and fails on a missing tag, an unavailable commit or a tag pointing elsewhere. It does not verify installed binaries.

## Source and package checks

- Compare Fari's release manifest and the four archives with the published checksum list. Check that both conversation examples generate the recorded Go and Erlang code. The caption replay must reach a final yes at receipt 5, revision 4.
- Confirm that Nectere uses the pinned Fari wire commit, Memoria commit, Comlink 1.6.0, Nexum 3.7.0 and Eventum 0.1.0. Test with an empty workspace and the published dependencies. Reject local module overrides.
- Use the [Nexum joint release runner](https://github.com/WillBeebe/nexum/tree/05a4f227992bfd0b560f622f70cd5f2083a64634/scripts/release) with the three candidate source revisions. Keep the runner revision separate from the Nexum runtime tag. Verify the handoff against independent pins and reject a settlement after changing its subject.
- Run the shared lesson audit across the pinned Cogitamus, Memoria and Nectere trees. Retain the evidence digests for all 187 records. Study results supply no authority to edit a task.

## Installed rehearsal

Use clean hosts and disposable tasks. Verify artifact digests before installation. Run a four-track call with an explicitly selected task. Require zero edits on previews, one hold and one verified checkpoint after a valid final answer. Repeat cancellation, mismatched grants and duplicate delivery. Restart the daemon and verify Eventum review state and late dissent. Check the same signed evidence independently on the receiving host.

For rollback, stop new calls, drain or cancel pending turns, preserve current stores and restore the previously verified binaries with their matching stores. Confirm that redelivering an old final result cannot apply another edit. Keep older registry objects available. The original Nectere 1.29.0 Mac package fails during default TurnLoop startup and is unsuitable for a Mac rollback.

Apple Developer ID signing and notarization are deferred. List the supported platforms and verified limitations with the final receipts. A passing source test alone cannot qualify published downloads.
