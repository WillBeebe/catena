# Independent checks and the first release of work

## LOCK Confirm the source snapshot and issue the run ID
catena | core | - | source-lock

**Build** The conductor and a separate verifier compare `pins.txt` against the objects available to the run. Record the packet commit, run ID, start and stop times, clean bases, Go and Fari tool identities, budget and eligible hosts. Run the pinned compiler preflight in the packet README. Record actual module selections, particularly `nectere/integration/correctiondrill`, `memoria/mater`, `ada/adapters/nectere` and `fari/wire`. This is a read-only order. Use `git rev-parse --verify HEAD` and `GOWORK=off go list -mod=readonly -m -json` per module. Start baseline tests in parallel with the next orders.

**Accept** Re-read the lock in a second checkout. Reject a substituted commit, wrong nested module and implicit workspace. Accept the fixed packet even when an optional checkout is unavailable by marking its orders held. Never substitute a local dirty tree. Keep the handoff SHA separate from the Catena implementation base.

**Return** An immutable run manifest, SHA-256, unavailable targets, baseline jobs, and the initial state snapshot for the conductor. No service changes.

## CASE Freeze the missing-day inputs and fault schedule
catena | core | LOCK | case-inputs

**Build** Add synthetic inputs under `qualification/testdata/one-night/` and an input validator in `cmd/farisite`. Pin one formatter, two reproducible builds, a civil-date claim, its release dependent and unrelated capacity evidence. Use local midnight on March 1, 2024 at UTC+01 so conversion to UTC crosses into February 29. Include a second correction and distinct generations 17 and 18. Hand collectors facts, host permissions, clock and fault markers only. Keep expected decisions, selected branches, outcomes and operation IDs in the verifier.

**Accept** Run `go test -count=1 ./cmd/farisite -run TestNightCase`. Require deterministic bytes, a no-op replay, a control away from midnight, a missing-input rejection, a content change and equal bytes under changed lineage. Demonstrate the input loader rejects an injected selected action. Freeze before collecting results.

**Return** Case digest, versioned input files, supported cohort, fault schedule, load command and digest of the exact public subset.

## ORACLE Freeze the independent verifier and reject plausible lies
mater | core | LOCK | m-oracle

**Build** An independent team owns `contracttest/lifecycle`. Define a pure `Verify(expectation, trace)` over bounded observations as described in `contracts.md`. Predeclare case coverage, allowed terminal states, support relationships and expected causal order. Keep the verifier free of host packages, production classifiers, storage and clocks. Let host teams consume the schema as a test dependency or exchange data. Keep reference-file corruption tests in the old harness. Publish examples before inspecting collector output.

**Accept** Run `go test -race -count=1 ./contracttest/...`. Accept a valid trace with reversed independent scopes. Reject duplicate effects, stale receipts refreshing generation 18, a forgotten pending wake, a repaired transient double debit, missing hooks, unobserved counts reported as zero, and an empty cohort. Return the first violated invariant even if the terminal state looks right.

**Return** Schema, expectation and control digests, test names and a callable independent check. Freeze host-specific case bindings against CASE inputs before collecting either host's evidence.

## K01 Expose the exact support of a prepared decision
mater | core | LOCK | m-kernel

**Build** In `kernel/input.go` and the existing view projection, add `Prepared.SupportFor(nodeID string) ([]SourceSupport, bool)`. Use `Program.Support` and bound source indices. Return owned, sorted transitive support with lineage, revision, status and digest. For an unavailable source retain status and omit bytes. Unknown nodes and zero preparations return false. Preserve whole-pass guards, trace formats, existing public shapes and operation IDs.

**Accept** Run `go test -race -count=1 ./kernel/... ./internal/f02fixtures/...`. Test an input, a diamond with repeated ports, a clean cached parent, unrelated sibling, denial, idle, read-only rebuild and a lineage change with identical content. Mutate the result and read again concurrently. Compare Go and Fari declarations, view support and historical fixture IDs. Benchmark by support width.

**Return** Provider commit with external-package contract tests, tiny call example, parity digest and allocation counts. Consumers use an isolated sibling probe pending publication.

## K02 Teach the proof through a public example
mater | parallel | K01,ORACLE | m-examples

**Build** Write a runnable example in `kernel/example_test.go` and update the introductory section of `README.md`. Use public APIs to prepare two independent branches, inspect support, deny a stale commit, then rebuild read-only. Add a private test that builds the same declaration from `internal/f02fixtures`. Clearly identify any staging-only method. Check published install instructions separately.

**Accept** Run `go test -count=1 -run 'Example|Support' ./kernel/...` and compile the documented public example as an external consumer. Give a fresh agent only the example and a reminder that must survive restart. Record which obligations it misses. A sender invoked on rebuild must fail the exercise.

**Return** Example, dependency pins, independent reproduction notes and the smallest missing abstraction, if any. No new SDK.

## JOIN Compare recovery claims across real hosts
catena | parallel | RUN04,ADA04,EV01 | host-matrix

**Build** In a new `qualification` report compare Nectere action delivery, Ada commitments, Eventum effect delivery and repair intents on the same failure classes. Run the pinned independent verifier over each collector's trace. Keep application-specific claims in host tests. Require native IDs stable within each host. Compare obligations and observation order across hosts. Use the current `qualification/MATER_C02_REPORT.md` only for historical comparison.

**Accept** Re-run `go test -count=1 ./contracttest/lifecycle` in the Mater probe plus each producer's exact reproduction command. Tabulate pass, fail, untested and verifier-approved inapplicable cells. Remove a receipt and drop a required case to prove the matrix loses coverage. A missing host stays an explicit gap in the morning report.

**Return** Per-host pins, cases, observed counts, replay commands, first disagreement and justified candidates for shared code. Leave all stores separate.
