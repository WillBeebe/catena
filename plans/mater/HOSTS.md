# Delivery, knowledge and independent hosts

Read the [work queue](README.md) and [host verification rules](QUALIFICATION.md). These tickets connect independently owned systems. Keep the public contracts small. A provider reports a fact or checks authority within its domain. The embedding host combines these answers and makes the final local commit.

## Shared rules for adapters

| Input | Stable identity | Owner of truth | Meaning of an unavailable source |
| --- | --- | --- | --- |
| Work fact | Namespace, authenticated source and event ID, plus immutable payload binding | Source journal and Eventum receipt | Retain delivery intent. Do not invent a fact. |
| Pending wake | Consumer, scope, covered high-water mark and generation | Eventum | Recover the outstanding cursor. A wake alone authorizes no effect. |
| Claim | Scope, claim ID, revision, evidence digest and evaluation time | Vestigium and independently verified source | Mark dependent values unavailable. Preserve the reason. |
| Knowledge | Room, immutable pin, policy and complete input support | Memoria or Cogitamus publisher | Abstain. No auto-selection of a previous generation. |
| Decision and effect | Scope, trigger, step, version and named slot | Host transaction and verified receiver record | Keep uncertain operations open with their reservations. |

Only send minimal identifiers, time, schema, scope, reference and digest across the boundary. Never put prompts, raw records, transcripts, completion text, credentials or private filesystem paths into journals or traces. Every consumer validates namespace, schema, principal, purpose, generation and size before use. Distinct tenants using the same local label remain distinct.

### E01. Give review and provenance consumers a bounded wake port

**Eventum · after C00.** Own `trigger`, any additive journal index in `internal/store` and tests. Read `trigger/facts.go`, `local.go` and `wake.go` first. `ExperimentFact` has a closed vocabulary. Preserve it. Do not turn review work into a fake experiment event.

1. Add a typed adapter for review and provenance changes using the existing event envelope, registry, authorizer, journal, readiness and outbox. Keep domain-specific parsing outside the journal. Propose stable topics `review.changed` and `provenance.changed` under a separately registered local workflow. Validate allowlisted sources and references. Preserve all existing experiment workflows and tests. No import from Ada or Nectere host internals.
2. Give review and provenance separate readiness keys even for one swarm. Scope correlation by tenant, application, subject, workflow and consumer, using an unambiguous versioned encoding. For each key persist the highest fact sequence, delivered boundary, acknowledged boundary, active generation and receipt reference. A duplicate identical event returns its prior fact. Conflicting bytes under the same identity are refused.
3. Append the fact and mark dirty in one local transaction. Coalesce deliveries, never facts. Cover only one outstanding wake per key. A new fact arriving during a drain must be represented by the current bounded read or a follow-up wake. Restart after the dirty mark but before emission must converge.
4. Support reads after a committed cursor through a fixed boundary with positive row, scanned-record and byte caps. `ReadCampaignFacts` currently filters journal pages. An output limit alone cannot bound work on a sparse key. Use an indexed range or a resumable scanned cursor. Keep a scan continuation distinct from an acknowledged fact sequence. Reject a malformed required record and report the blocked location. Never advance through it.
5. Acknowledge the greatest processed prefix for that consumer using a stable receipt. Global journal sequence gaps can belong to other keys. Refuse an acknowledgment outside the delivered window, future generation, stale writer or conflicting receipt at the same cursor. Retain compatibility with the existing campaign API by applying any tighter semantics to the new port.

**Exit**. Run `go test -race -count=1 ./trigger/... ./internal/store/... ./internal/engine/... ./reviewwatch/... ./integration/qualification/...`. Interleave two tenants and two consumers. Record 100 distinct facts plus 100 exact retries. Expect 100 unique fact records, no lost work, at most one active wake per key and zero outstanding facts after verified drain. Repeat with page size one, unrelated journal traffic, acknowledgment loss, restart, an injected conflict and writes during drain. Show bounded reads with measured scan counts.

### E02. Connect the Nectere review reconciler

**Nectere · after E01 and N04.** Own review paths in `cmd/dag-runner/eventum_reconciler.go` and `eventum_recovery.go` plus tests. Use the real `eventum/reviewwatch` reconciler and `internal/swarm/review_port.go`. Retain existing cursor and repair identity semantics.

- Treat `NotifySwarm` as a hint. Source facts must be discoverable through a durable intent or replayable review-port history even if a process dies before notification. Persist source sequence and stable event ID. Resubmit only the same fact after ambiguous delivery. Do not block normal review submission on an optional observer.
- In a disabled-by-default comparison path, read a fixed wake boundary, process a bounded page and save the consumer’s result and progress before acknowledging. Use a stable receipt across retries. A separate Eventum transaction cannot share the host commit. Recover completion through the saved receipt and retry the acknowledgment alone.
- Compare the existing 15-second sweep with the new path in separate stores over the same history. The shadow must have no actuator. For active local drills choose exactly one scheduler per scope. On handoff freeze previous admission, capture the last durable cursor, fence the previous owner, then resume after that cursor. Keep reconciliation for genuinely lost wakes.

**Exit**. Run `go test -race -count=1 -p=1 ./cmd/dag-runner ./internal/swarm ./turnloopapi`. Exercise loss before notification, after delivery, after consumer commit and before acknowledgment. Reopen with a pending repair. Assert identical decisions, witness assignments and retained events, no duplicate repair and eventual quiescence. Do not shorten the legacy timer to manufacture parity.

### E03. Add the provenance consumer and remove duplicate scheduling in opt-in mode

**Nectere · after E02.** Own the provenance half of `eventum_reconciler.go`, associated tests and shared wiring. Extract shared wake mechanics only after comparing both implementations.

- Preserve observe, candidate verification and conditional apply as separate domain steps. Keep the expected evidence head, original apply intent, independent verification and stale-write check. Never interpret a stale result as permission to overwrite a newer head.
- Reuse E02’s durable handoff with an independent cursor and consumer key. A review acknowledgment cannot drain provenance. Discard transient pending maps freely during restart tests. Existing storage must suffice to reconstruct progress.
- Compare with the previous 30-second sweep using deterministic time. Test all-idle, one changed scope and simultaneous changes across multiple scopes. When Eventum owns scheduling, disable competing normal sweeps for that scope. Keep a bounded recovery check and explicit legacy fallback.

**Exit**. Run E02 tests plus `go test -race ./internal/provenance/...`. Verify final head and claim status equality, no duplicate application, quiet scopes with no unnecessary evaluations, and restart with one consumer acknowledged while the other remains pending. Return idle scans, journal reads and time to drain with both configurations.

## Correct knowledge without rewriting history

### V01. Export evidence changes in dependency order

**Vestigium · after C00.** Own additive graph query code and `graph_test.go` or focused adjacent tests. Reuse `Graph.Revise`, `RevokeClaim`, `RevokeIdentity`, `StaleAt`, `Provenance` and `RevalidationQueue`. Preserve `vestigium/v1` and root module dependencies.

1. Define a read-only change result over a verified before/after snapshot and explicit evaluation time. Include root claim, impacted claim, pinned prior and current revision, prior and current evidence digest, stale reason and dependency path or immediate cause. Distinguish an updated but now-current root from stale descendants. Include time-only expiry at the exact boundary.
2. Follow the graph’s existing ordering. Preserve multiple independent reasons without scheduling the same claim twice. Bind pagination to graph head and evaluation instant. Reject partial results whose head changed between pages. Keep payload and walk bounds explicit. Do not add a persistent scheduler or write through a query.
3. Verify a diamond, disconnected branch, revoked identity, stale ancestor, expired root, corrected content, genuine mismatch and late superseded recheck. Publish a synthetic result for L01 to consume without importing Vestigium into the memory root.

**Exit**. `go test -mod=readonly -race -count=1 ./...` passes. A changed root reports all affected claims once, in dependency order, and never schedules the disconnected branch. Reopening gives the same result at the same recorded time.

### L01. Invalidate pinned projections synchronously

**Memoria · after V01 and M06.** Own `mater/` nested module and its tests. Reuse `bank.Open` and `pinned.Read`. Keep the root module dependency-free. The embedding host maps V01 results into a bounded neutral list of invalidations.

- Bind each view to room, approved immutable pin, reader policy, source claim revisions and authorization scope. Keep a reverse mapping to affected views. Use `projection.FencedView` and the existing invalidation mechanisms. Attach before approving. Detach on stop or replacement. On a relevant change, mark every affected view unavailable synchronously at local admission. Publish a replacement only after all required inputs and the new pin are verified.
- Preserve the 4 KiB bank bound and existing watcher wire schema. A tied or unseen query yields an explicit abstention. A missing, untrusted, corrupt or oversized pin cannot retain a previous leader. No reads through mutable `current`. A generation rollback cannot remove revocations. Verify a change arriving during read, an A→B→A pin sequence, and a late result after detachment.
- Keep revision metadata separate from exact observations. A corrected event supersedes its predecessor once. Derive new counts from the accepted observed set, or prove equivalence to a complete rebuild. Count source duplicates, excluded forecasts and contested inputs explicitly. If support cannot be reconstructed, abstain.

**Exit**. Run `go test -race ./bank/... ./pinned/...` at the root and `go -C mater test -race -count=1 ./...`. Repeat the watcher projections, invalidation and lifecycle checks. Preserve unrelated reader availability and verify zero retained subscriptions after shutdown.

### L02. Withdraw advice with stale evidence

**Cogitamus · after L01.** Own advisory metadata and replay tests in `handoff` and `base/handoff`. Keep frozen weights and existing signed bytes intact. No training or inference run is required.

- Add a separately versioned support record binding the exact lesson or vote-bank digest, schema, policy, room, writer provenance, source generations and claim revisions. Verify its binding against independent approved inputs. An internally consistent recording alone does not establish authority. Do not retrofit metadata into signed artifacts.
- At selection, require complete current evidence for every declared input. On revocation quarantine only dependent advice. Record a specific abstention reason for absent support, stale revision, conflict or revoked identity. Keep historical lessons replayable and mark replay output historical. Do not mutate earlier decisions.
- Preserve `cogitamus-votes-v1` isolation. Never feed teacher votes, forecasts or held-out answers into observed outcomes. Recompute new advice from eligible inputs only. Legacy lessons without verified lineage remain available for historical replay and outside the new active selection path.

**Exit**. Run `go test -race -count=1 ./handoff/... ./base/handoff/...`. Supply signed synthetic positive and altered cases, a missing support case and a pair of lessons with only one dependency changed. Compare the new active result to a clean replay. Confirm no change to the observed counts due to advice.

### L03. Run the end-to-end correction drill

**Nectere · after E03 and L02.** Own host integration under `internal/turnloop/evidence`, `internal/provenance` and `cmd/dag-runner`. Cross-repository fixtures can live in a dedicated integration module if importing test providers would pull them into host production. Keep live grant checks in Nectere and Nexum.

1. Create two synthetic review branches and a shared diamond within alpha. Pin an observed generation, an advisory generation, claim revisions, a policy and a decision for each branch. Record counts. Split the drill into independently replayable input and expected-output records.
2. Correct one source in alpha. In the host commit, fence affected advice and write the intent to notify Eventum. If a remote source is unavailable, require a current verified version before use. Never claim instantaneous cross-host invalidation during a partition. Feed V01 rechecks in order. Rebuild and reapprove alpha. Beta receives no refresh. Preserve the original decision and its old support for audit.
3. Preserve Nectere’s **separate** outcome snapshot limits of 4 MiB and 256 records, trust, purpose and expiry checks. A memory hint cannot alter a lease, override selection constraints, approve its own result or suppress required review. Missing advice follows the current host abstention policy.
4. Repeat with a lost wake, expired lesson, early and late receipts, a denied grant and a prior uncertain slot. The earlier duty remains bound to its own resolution. New work needs fresh checks and an explicit non-conflicting decision.

**Exit**. Run the Nectere suites in [NECTERE.md](NECTERE.md) plus the evidence and provenance packages. Report exact sets of invalidated views, revisited decisions, emitted slots, settled effects and unchanged branches. Compare against a clean rebuild at the same evidence head. No silent last-known-good use, duplicate cost or training leakage.

## A second independent host

### A01. Represent a commitment in Ada

**Ada · after M06 and F02.** Target `WillBeebe/ada`. Read `obligation.go`, `store.go`, `view.go`, `room.go` and `store_fault_test.go`. Use the existing durable store, receiver and fault hooks. Keep local adapters local. Do not change deployed services.

- Use a pending commitment, its due observation, current budget and operator permission. Derive a projection and a follow-up, defer or refusal disposition. Bind the same graph through Go and generated Fari. An accepted duty survives a superseding projection. No task or swarm vocabulary in Mater.
- Integrate through `Intake`, `ReadPendingBatch`, `CommitDecisionAndSlots` and `MarkSlotSending`. Preserve the original IDs and persisted assignment. Exercise `BeforeCommit`, `AfterCommitBeforeAck`, `AfterMarkSending` and `AfterSendBeforeSettle`. Receiver state must outlive the host. Preserve the existing quarantine after ambiguous file replacement and `ReconcileDurability` semantics.
- Reopen with changed profile rights, lower budget ceiling, lost acknowledgment and late receipt. Verify budget holds, prior decision lookup and no duplicate send. Compare with the existing decision path using independent telemetry. A shadow must never compare the same classifier against itself.

**Exit**. Run `GOWORK=off GOPROXY=off make verify` and `make conformance`. Report original 53 cases plus new host cases separately. Verify the pure graph path needs no Nectere runtime, network access or model calls.

### A02. Exercise both local adapters and vetoes

**Ada · after A01 and L03.** Own `adapters/eventum`, `adapters/nectere` and local integration tests. Use actual Eventum `reviewwatch.SQLiteStore` and Nectere `turnloopapi.OutboxStore` and `ReviewHost` in temporary stores over authenticated loopback. Use the public interfaces. Do not replicate private tables.

| Ada eligibility and budget | Nectere runtime authority | Expected |
| --- | --- | --- |
| Allow | Allow | One eligible request may proceed if all other gates pass. |
| Refuse | Allow | No dispatch. Preserve Ada’s refusal. |
| Allow | Refuse | No dispatch. Preserve the runtime refusal. |
| Refuse | Refuse | No dispatch. Retain both observed reasons. |
| Missing or stale on either side | Any | Hold or abstain according to the duty type. Never infer permission. |

Repeat with one side offline, evidence corrected after admission, late receipt and restart of each store independently. Test a change after eligibility but before dispatch. No unilateral transfer of ownership. A prior verified result still settles under its original ID.

**Exit**. `make verify`, `make conformance` and the existing local `make adapters` drill pass. Demonstrate the veto matrix and a complete trace from correction through receipt. Hand C02 the exact tested pins, proof of actual adapter use and all missing counters.
