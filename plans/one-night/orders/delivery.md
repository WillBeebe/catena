# Recover notifications and evidence refreshes

## WAKE01 Prove acknowledgment recovery for both consumers
nectere | core | LOCK | n-wake

**Build** In `cmd/dag-runner/eventum_review_wake_test.go` and `eventum_provenance_wake_test.go` exercise each bridge independently. Expose the existing `reviewCrashAfterConsumerCommitNoAck` and `reviewCrashAfterAckBeforeHostClear` hooks through a reusable subprocess test helper for RUN04. Record durable progress, receipt, generation, writer and epoch before interruption. Extract only common bounds and recovery steps into `internal/eventumwake` after both proofs pass. Preserve review gap handling and provenance validation separately.

**Accept** From Nectere run `go test -mod=readonly -race -count=1 ./cmd/dag-runner -run 'TestEventumReviewWake|TestEventumProvenanceWake'` before and after extraction. Reopen with the same owner. Require one acknowledgment retry, zero journal reads, consumer runs or receiver calls, and duplicate recognition after prior acknowledgment. Change owner and require revalidation. Neither consumer may advance the other’s cursor.

**Return** Supply both restart traces, hook coverage, receipt readbacks and counts. Flag any recovery path that repeated a domain mutation.

## COR01 Withdraw stale advice through ordinary startup
nectere | core | CASE | n-correction

**Build** Wire `cmd/dag-runner/l03_correction_host.go` into opt-in startup and shutdown beside the provenance reconciler in `main.go`. Pin both Vestigium heads and evaluation times across pages. Commit the advice fence and notification intent before local wake delivery. Preserve each intent’s original head across restart. Use `integration/correctiondrill` to exercise real Memoria view invalidation and Cogitamus withdrawal on the same CASE facts. Keep dispatch disconnected.

**Accept** From Nectere run `go test -mod=readonly -race -count=1 ./cmd/dag-runner -run TestL03` and separately `GOWORK=off go -C integration/correctiondrill test -mod=readonly -count=1 ./...`. Lose the wake, correct again and reopen. Reject stale advice before delivery. Require the build and capacity digests unchanged, zero sibling refreshes, agreement with a clean rebuild and zero sends. Off creates no correction state.

**Return** Give VIEW02 ordered claim revisions, retained facts, withdrawn pins, recovered intents and separate daemon and nested-module build identities.

## PORT01 Define one scoped evidence refresh
eventum | parallel | LOCK | e-refresh

**Build** Add a pure `refresh_evidence` contract in `adapter/nectere/refresh_port.go` following `review_port.go`. Bound scope, caller, approved target, node, claim, evidence revision, input digest and approval reference. Derive a stable operation key from scope and logical request identity. Bind all request fields to a separate canonical digest. Define conditional start and lookup results carrying the original run ID, status and proof references. Leave general executor capabilities unchanged.

**Accept** From Eventum run `go test -mod=readonly -race -count=1 ./adapter/nectere`. In a memory implementation repeat the same request and require one binding. Reject altered input under the same key, stale revisions and cross-scope lookup. Missing proof remains unresolved. Check `LiveCapabilities` still declines general idempotent start and lookup.

**Return** Supply portable request, result and refusal vectors, canonical bytes, key derivation and a versioned contract for PORT02. Keep transport and storage outside the contract.

## PORT02 Recover an approved refresh by its original run
nectere | parallel | PORT01,CASE | n-engine,n-recheck

**Build** Stage PORT01 beside `internal/recheck/pipeline.go` and `internal/engine/runner.go`. Enable only the approved CASE refresh with Eventum as its sole scheduler. Keep RUN03 local review separate. Durably bind scope, operation key, request digest and one run ID before launch or acknowledgment. The asynchronous snapshot queue in `run_state.go` cannot establish durability. Recover ambiguous starts by lookup. Preserve ordinary pipeline behavior.

**Accept** From staged Nectere run `go test -mod=readonly -race -count=1 ./internal/engine ./internal/recheck`. Race duplicate starts, interrupt after binding, lose the start reply and lose the result acknowledgment. Require one run after reopening. Reject conflicting requests. Use `verifyNode` in `verify.go` to check the accepted Nexum handoff and exact output. Withhold publication on a changed revision or missing proof.

**Return** Provide durable readbacks, launch counts, lookup traces, refusal cases and selective versus full results. Identify the staging dependency explicitly.
