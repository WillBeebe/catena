# Implementing the Mater execution kernel

**Implementation handoff · design v1 · 26 December 2026**

Start here. The roadmap sets the [architectural direction](../../ROADMAP.md#mater-declarative-execution-kernel). This directory assigns work. All tickets below are **planned**. Nothing here asserts that a graph runner, new protocol, helper SDK or live cutover already exists.

The goal is a reusable execution model. When an observation changes, invalidate the dependent knowledge, reconsider the affected decision, retain each accepted duty and recover its effects after interruption. Prove this on two independent reviews before attempting a complete thinking loop. Nectere is the first host. Mater stays usable without Nectere.

## Give an agent one ticket

Start **M00** for the kernel. **N00**, **S00** and **C00** can start independently. They freeze host behavior, extension compatibility and the qualification baseline. If two agents work on Nectere, use separate clean worktrees. Neither owns a dependency update during baseline capture.

Copy the following assignment and substitute one ticket ID and the two revision values. It is safe to give different tickets to different agents with no shared conversation.

> Implement only ticket `<ID>` from `WillBeebe/catena/plans/mater/README.md` at `<handoff revision>`. Start in the assigned repository at `<implementation base>`. Read its AGENTS.md, the ticket, the linked contract sections and prerequisite results. Verify prerequisites against actual merged code. Keep the existing behavior and tests as the oracle. Implement the listed slice and its negative tests. Stay inside its ownership boundary. Do not enable a live writer, touch production data, publish releases or change external policy. Return the handback below with exact revisions and commands. If a contract is impossible, give the smallest failing example and flag the dependent tickets. Do not silently change the contract or broaden the task.

The **handoff revision** is the Catena commit containing this document. The **implementation base** is the clean revision containing the prerequisite changes in the target repo. Keep these distinct from the historical baselines below. Fetch source by revision and check it out in an isolated worktree. Never switch a dirty user checkout to another branch.

## Sources of truth

| Question | Read |
| --- | --- |
| Who owns execution, authorization and scheduling? | [Architecture decision](../../ROADMAP.md#mater-declarative-execution-kernel) |
| What types, ordering, bytes and failure semantics are required? | [Mater v1 contract](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/CONTRACT.md) |
| What do I build in Mater? | [M00–M06](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/IMPLEMENTATION.md) |
| What is the independent test oracle? | [Two reviews and fault matrix](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/ACCEPTANCE.md) |
| How do I connect Fari, helpers and TurnLoop? | [Compiler, SDK and Nectere tickets](NECTERE.md) |
| How do event delivery, learning and a second host work? | [Eventum, Vestigium, Memoria, Cogitamus and Ada tickets](HOSTS.md) |
| What must CI and the operator prove? | [Qualification, migration and rollback](QUALIFICATION.md) |

The three Mater documents are also in `mater/docs/kernel/` at `5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f`. Use the pinned text for v1. The contract governs generic semantics. The host documents narrow eligibility and retain existing authority. In a conflict preserve the stricter existing gate, record the contradiction and return the affected case for review. Do not infer a future Fari edition from examples.

## Work queue

**Needs** means completed with evidence. A ticket may use isolated local source for development. Before merging a consumer change, verify it against resolvable dependency pins. See [module and release sequencing](QUALIFICATION.md#module-and-release-sequencing). A ticket that touches two repositories is split at their public boundary below.

| ID | Target | Needs | Deliverable |
| --- | --- | --- | --- |
| M00 | mater | — | [Freeze existing APIs, ledger bytes, IDs and conformance](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/IMPLEMENTATION.md#L13) |
| N00 | nectere | — | [Freeze the full decision and recovery traces](NECTERE.md#n00-freeze-the-actual-baseline) |
| S00 | nectere | — | [Inventory helper compatibility and dependency edges](NECTERE.md#s00-freeze-the-wire-and-import-inventory) |
| C00 | catena | — | [Reproduce baseline qualification gaps and target inventory](QUALIFICATION.md#c00-record-what-is-actually-present) |
| M01 | mater | M00 | [Bounded checked graph, canonical bytes and ordering](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/IMPLEMENTATION.md#L23) |
| M02 | mater | M01 | [Bind policies, verify snapshot and source versions](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/IMPLEMENTATION.md#L33) |
| M03 | mater | M02 | [Pure bounded evaluation and runner integration](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/IMPLEMENTATION.md#L43) |
| M04 | mater | M03 | [Compatible budget package extraction](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/IMPLEMENTATION.md#L53) |
| M05 | mater | M04 | [Pure obligation transitions](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/IMPLEMENTATION.md#L63) |
| M06 | mater | M05 | [Reusable conformance harness and crash proof](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/IMPLEMENTATION.md#L73) |
| F01 | fari | M01 | [Fari 5 checked declaration and deterministic emission](NECTERE.md#f01-emit-a-bounded-declaration-from-a-checked-application) |
| F02 | mater | F01, M06 | [Native and generated graph parity](NECTERE.md#f02-prove-parity-at-the-public-mater-boundary) |
| S01 | nectere | S00 | [Standalone helper SDK and existing import compatibility](NECTERE.md#s01-extract-the-leaf-protocol) |
| S02 | nectere-extensions | S01 | [Migrate implementations and isolate Fides dependency](NECTERE.md#s02-migrate-extensions-while-preserving-fides) |
| S03 | nectere | S02 | [Separate integration tests and remove implementation requirement](NECTERE.md#s03-remove-the-host-to-implementation-edge) |
| C01 | catena | C00, M06 | [Check graph boundaries and compute candidate impact](QUALIFICATION.md#c01-make-architecture-and-change-impact-executable) |
| N01 | nectere | N00, M06 | [Read-only verification decision on frozen state](NECTERE.md#n01-shadow-review-eligibility) |
| N02 | nectere | N01, F02 | [Whole-turn shadow parity and divergence reporting](NECTERE.md#n02-shadow-a-complete-turn) |
| N03 | nectere | N02, S03, C01 | [Persist ownership, ID mapping and single-writer claim](NECTERE.md#n03-make-ownership-durable) |
| N04 | nectere | N03 | [Local verification adapter, crash recovery and rollback drill](NECTERE.md#n04-one-opt-in-local-review) |
| E01 | eventum | C00 | [Durable scoped wake contract with bounded reads](HOSTS.md#e01-give-review-and-provenance-consumers-a-bounded-wake-port) |
| E02 | nectere | E01, N04 | [Review consumer and acknowledgment recovery](HOSTS.md#e02-connect-the-nectere-review-reconciler) |
| E03 | nectere | E02 | [Provenance consumer and scheduling ownership](HOSTS.md#e03-add-the-provenance-consumer-and-remove-duplicate-scheduling-in-opt-in-mode) |
| V01 | vestigium | C00 | [Revision-bound evidence change outputs](HOSTS.md#v01-export-evidence-changes-in-dependency-order) |
| L01 | memoria | V01, M06 | [Pinned, revocable projections in the nested module](HOSTS.md#l01-invalidate-pinned-projections-synchronously) |
| L02 | cogitamus | L01 | [Retractable advice and independent lesson replay](HOSTS.md#l02-withdraw-advice-with-stale-evidence) |
| L03 | nectere | E03, L02 | [Selective correction through both review branches](HOSTS.md#l03-run-the-end-to-end-correction-drill) |
| A01 | ada | M06, F02 | [Independent commitment and receipt recovery](HOSTS.md#a01-represent-a-commitment-in-ada) |
| A02 | ada | A01, L03 | [Real local adapters and independent vetoes](HOSTS.md#a02-exercise-both-local-adapters-and-vetoes) |
| C02 | catena | C01, A02 | [Release rehearsal, upgrade evidence and rollback report](QUALIFICATION.md#c02-rehearse-an-integrated-candidate-and-rollback) |

### Parallel work and integration

- Serialize M00 through M06. F01 can work on the pinned byte contract after M01. F02 owns only the Mater parity consumer. Keep the compiler and Mater import graphs independent.
- S00 through S03 is its own track. N00 through N02 may proceed alongside it. The integration owner merges module changes one at a time, then rechecks exact import paths and both old and new helper builds. Never solve an integration collision by discarding a lockfile.
- E01 and V01 are standalone contracts. L01 and L02 can progress while Nectere is still in shadow. A01 is the independent proof that the API is general. L03 and A02 join the tracks.
- C00 through C02 owns the candidate spec and source manifest. Regenerate the manifest on the final tracked file set after each Catena change. A draft package in a target list does not establish implementation.
- **Review point after M06.** Deliver the reference trace, crash evidence, pure dependency graph and compatibility results for independent review before binding a real writer. **Review point after N02.** Show the exact shadow differences and SDK boundaries before integrating the opt-in path. N03 onward implements disabled-by-default paths and local drills only. **Review point after C02.** Release, rollout and removal of fallback paths are separate decisions.

## Source map at design time

These are reading anchors and reproduction baselines. They are **not** a tested release set. Compare the target revision with its anchor before editing. Inspect nested modules explicitly. In particular, Eventum uses a 64-character Git object ID. Preserve the whole ID and object format.

| Repository | Reviewed main revision before this design | First files to inspect |
| --- | --- | --- |
| mater | `2edb531dc7daf6c3b3f7869ebfe6b3a102167915` | `mater.go`, `boundary.go`, `policy.go`, `effect/recovery.go`, `projection/invalidation.go` |
| catena | `349f4a5396facb7ad606a55e9ac1c5a3dab72ec1` | `cmd/farisite/candidate.go`, `qualification/candidate-spec.json` |
| nectere | `2452baf0e1085597e78c57612aa57cd231f9dcdb` | `internal/turnloop/runtime`, `internal/turnloop/collective`, `turnloopapi`, `exthelper` |
| nectere-extensions | `c6eabc5b3f938ef6ce717a232ec537c5e2feb39c` | `helpers`, `go.mod` |
| fari | `a0a1b41f9160470a7ac2599872d2d06f614ec008` | `wire/cmd/faric/app.go`, `wire/fari5app` |
| eventum | `29289c752b5defa23b22645a16ad8f55cd00fa215793f3dc8999577b8080792c` | `trigger/local.go`, `trigger/wake.go`, `reviewwatch` |
| nexum | `1fcb14f12ba2a57450f256b9498e963a9ddb6934` | `adapter/effect.go`, `adapter` tests |
| vestigium | `d0984c941067b02c03c2c3dfb33378576030c223` | `graph.go`, `types.go`, `store.go` |
| memoria | `48678821fb0909883d32bc6c7dbf01d110dd6454` | `pinned`, `bank` and separate `mater/go.mod` |
| cogitamus | `e55669d9bf3e1d17aef06136158f3f38b0f72fa7` | `base/handoff`, `handoff` |
| ada | `70ad3abebd817bdea1736a749f7266c7697b6286` | `obligation.go`, `store.go`, `view.go`, `adapters` |

## Required handback

Use this compact report for every ticket. Preserve the tests, code and reviewed synthetic fixtures in the implementing repository. Keep machine-specific output in the run artifacts.

```text
Ticket / repository / base SHA / result SHA
Prerequisites with result SHAs and resolved dependency versions
Files owned and changed / exported API or stored-format change
Invariant proved / named expected case / actual observation
Commands, tool versions, flags, exit codes and skipped checks
Negative control and first mismatch if any
Before and after counts, resource measurements and artifact digests
Recovery and rollback outcome, or why no state changed
Open questions, blocked evidence and next eligible tickets
```

A green unit test cannot stand in for a missing integration or crash case. Report missing measurements as unknown. Keep approvals, live authority, non-synthetic records and secrets out of agent artifacts.
