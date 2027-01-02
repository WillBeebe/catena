# Keep decisions, delivery and acceptance distinct across hosts

## API01 Name both meanings of completion
nectere | parallel | LOCK | n-api

**Build** In `turnloopapi/outbox.go` expose `OutboxStatus.CompletesSnapshot()` with the existing `IsTerminal` semantics and `OutcomeResolved()` for applied, rejected and stale only. Document that unknown satisfies a settled decision's snapshot check while the operation still fences competing work. Neither predicate proves business acceptance. Preserve `IsTerminal`, wire values, storage and the existing `RecordActionOutcome` transition path.

**Accept** From the Nectere root run `go test -mod=readonly -race -count=1 ./turnloopapi`. In `turnloopapi/turnloopapi_test.go` cover every status plus zero and invalid values. Extend the unknown forward resolution test through close and reopen. Resolve separate unknowns to each allowed outcome. Repeat an identical result and compare durable state. Try a conflicting receipt, reason and backward transition separately. Require refusal with the original outcome intact.

**Return** Provide the public truth table, restart observations and provider commit for Ada's isolated sibling probe. Leave published module pins unchanged.

## ADA01 Bind the program when Ada admits a request
ada | parallel | LOCK | a-store

**Build** In `commitment_host.go` and `store.go` share the locked intake path. Check replay before capacity or program selection. Atomically save request, order, binding digest, logical owner, generation, engine, plan, profile, policy, codec, rights and ceiling in versioned private state. Advance a scoped invalidation epoch and clear projection eligibility in that write. Fence approval, subscribers and `Current` in `view.go` across reopen. Preserve public receipts and historical views. Hold legacy pending work without a provable assignment.

**Accept** From Ada run `go test -mod=readonly -race -count=1 .`. Stop before the first pass under A and reopen under B. Require A with current restrictions or a visible hold. Replay at capacity without another signal or invalidation. Refuse changed bindings. Exercise equal bytes, A to B to A, delayed callbacks, malformed metadata and unrelated scopes. No stale value may reappear.

**Return** Give the cutover sequence, admission receipt, epoch history and subscriber counts. Roll back by stopping intake and draining with one compatible writer.

## ADA02 Bind support and receiver proof to one operation
ada | parallel | ADA01,K01 | a-store,a-dispatch

**Build** In `commitment_host.go` capture `SupportFor(NodeCommitmentDecision)` against the prepared guard and assignment. In `store.go` commit support once with decision, cursor and slot links. Fence superseded evidence at intake. In `commitment_dispatch.go` add `DispatchOperation` using the batch path's claim, sending mark, exclusion and release. Recheck lineage, destination, task, grant, purpose and remaining ceiling at claim, send and retry. In `commitment_receiver.go` retain private issuer, binding, attempt, coverage, receipt and cost evidence across reopen. Keep `DeliveryReceipt` compatible.

**Accept** From Ada with the pinned K01 probe run `go test -mod=readonly -race -count=1 .`. Reject identical bytes under superseded lineage. Preserve a duty after a display snooze. Race two claimants. Require one settlement across direct reply, lookup and late receipt. A coverage gap or missing response holds funds. Quarantine conflicting proof. Revocation stops new sends while verified past delivery can settle.

**Return** Supply the guarded support vector, selected operation, proof and reservation histories, and batch compatibility results. Report domain verdict separately.

## ADA03 Dispatch only the operation authorized by both sides
ada | parallel | API01,ADA02 | a-adapters

**Build** In `adapters/{nectere,eventum}/authority.go` pass only the verified envelope's operation to `DispatchOperation`. Replace blanket sibling refusal with exclusion for the same explicit duty and governed target. Preserve independent Ada and runtime vetoes through send. In `adapters/nectere/nectere.go` use `CompletesSnapshot` for consistency and `OutcomeResolved` for memory closure. Verify late proof before `RecordActionOutcome`. Keep inspection read-only and runtime imports outside Ada core.

**Accept** From Ada with pinned sibling probes run `go test -mod=readonly -race -count=1 ./adapters/eventum` and `go -C adapters/nectere test -mod=readonly -race -count=1 ./...`. Extend both `a02_veto_test.go` fixtures. Authorize unrelated slots in either order and show the sibling untouched. Race conflicting duties. Withdraw each grant separately before send. Reopen an unknown action with a settled decision. Require open memory, held reservation and blocked competition until verified resolution.

**Return** Supply the two veto decisions, exact operation and receiver counts, snapshot and memory states, and linked Ada hold evidence. Never infer expenditure from Nectere status.

## ADA04 Prove recovery against the receiver and ledger
ada | parallel | ADA03,CASE,ORACLE | a-proof

**Build** Extend `commitment_test.go` and `store_fault_test.go` using the four fault hooks, existing subprocess harness and independent receiver store. Feed only public CASE inputs through both Go and Fari policies. Observe admissions, decisions, support, durable attempts, receiver mutations, holds, costs and domain verdicts before and after each stop. Emit bounded ORACLE observations with native IDs. Keep all fault handling in Ada.

**Accept** From Ada with pinned probes run `go test -mod=readonly -race -count=1 -json . ./adapters/eventum`. Stop after admission, commit and receiver acceptance before reply. Inject replacement failure before rename and ambiguity after rename. Require rollback or quarantine until verified reload. Reopen twice. Prove one debit and one effect after duplicate late proof. A decline after delivery stays a decline. A stale generation 17 receipt cannot refresh generation 18. Remove one recorded debit observation and require verifier rejection.

**Return** Send JOIN the trace, policy pins, receiver and ledger readbacks, verifier result and first failing prefix or explicit coverage gaps.

## EV01 Observe both Eventum recovery paths separately
eventum | parallel | CASE,ORACLE | e-supervisor

**Build** Extend `supervisor/reconciler_test.go` and `supervisor/overnight_replay_test.go` using existing host fixtures. For `effect_outbox` observe effect key, generation, epoch, attempt latch and delivery state through `supervisor/store.go`. For `rw_repair_intents` observe effect key, canonical digest, slot and obligation state through `supervisor/rw_store.go`. Bind CASE triggers to native identities and emit two bounded traces. Leave production schemas and scheduling unchanged. Add no process hooks, host calls or storage to pure libraries.

**Accept** From Eventum run `go test -mod=readonly -race -count=1 -json ./supervisor ./reviewwatch`. Exercise lost replies, duplicate delivery, ownership changes, missing proof and reopen. Read back each store and compare receiver observations independently. Replay a key with conflicting repair content. Check shadow activity causes zero observed sends. Pass each trace separately to the pinned pure verifier. Inject a duplicate receiver mutation and require rejection even with matching final rows.

**Return** Give JOIN both trace digests, native key mappings, attempt and mutation counts, failing prefixes and untested hooks. Reserve inapplicability decisions for the verifier.
