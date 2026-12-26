# Fari, helper SDK and Nectere work orders

Use the [queue and handback](README.md). Follow [qualification rules](QUALIFICATION.md) for every ticket. All new execution paths start off. The current TurnLoop is the comparison oracle. Preserve its public action vocabulary, persisted identifiers and host vetoes.

## Fari authoring path

### F01. Emit a bounded declaration from a checked application

**Fari · after M01.** Own the new fixture and emitter tests under `wire/fari5app` and CLI wiring under `wire/cmd/faric` if required. Read the pinned [wire contract](https://github.com/WillBeebe/mater/blob/5a7a5d313de7c4a3bc154f1f6cf83aaccc1a0a2f/docs/kernel/CONTRACT.md). Keep the compiler independent of Mater and every host.

1. Start with a Fari 5 `export application` containing bounded records and a pure exported entry point returning the fixed declaration. Use explicit arrays for ports and slots. Verify the existing support in `frontend`, `ir`, `eval` and `emitgo` first. Use the existing `faric app -experimental-app -target go_lib` flow. If the compiler needs an adapter, keep it at the emission boundary. Preserve the language edition and other target outputs.
2. Emit typed **data** and pure reducer functions. A small host-side mapper builds the public Go graph spec. Store the source, expected neutral record shape, schema and independent policy pins. The policy digest identifies reducer behavior separately from the declaration. Avoid a source file containing its own computed hash. Keep the reducer in a separately hashed artifact.
3. Create the one-decision canonical example, the two-review declaration and invalid declarations for a cycle, duplicate slot, excessive loop bound and incompatible port. Distinguish compile-time language failures from semantic graph errors that must reach the shared validator. Never parse an illustrative roadmap grammar with string matching.
4. Check output reproducibility in two clean directories. Compare interpreted and generated record fields, lengths, order and trap outcomes. Capture compiler revision, exact command, profile bounds, source digests and generated artifact digests. Generated output must run without a Fari compiler installation.

**Exit**. From `fari/wire` run `go test -mod=readonly ./fari5app/... ./cmd/faric` and `go run -mod=readonly ./cmd/faricheck editions`. A compiler built before this change must still handle the legacy fixtures. Give F02 the reviewed source and exact reproduction command.

### F02. Prove parity at the public Mater boundary

**Mater · after F01 and M06.** Own external tests under `graph` and `kernel` and synthetic generated fixtures in a test-only internal package. No new module imports. Include source pins and a deterministic regeneration command.

- Build the spec once via native constructors and once from F01 data. Both paths call the same `graph.Compile`. Compare canonical bytes and the independent digest, affected node order, validation classes, source support, dispositions, reasons, slot order, operation identity and committed trace across T01–T08. Changing input declaration order must preserve the result.
- Compare independently written Go fixture reducers against generated Fari reducers. Keep both paths outside the production package. Include denial, missing source, cost bound, cancellation and typed trap tests. Change a reason code in a disposable generated test double to prove the comparator can fail.
- Verify from a clean pinned compiler and again offline with only the checked-in outputs. Missing compiler may preclude a regeneration claim. It must never skip the normal offline comparison.

**Exit**. `make verify` plus explicit regeneration and clean diff. Report any known field excluded from parity and why. Excluding a decision, authorization or state field blocks the ticket.

## Separate the helper SDK

The Mater SDK constructs graphs. The Nectere SDK speaks the existing v1 NDJSON helper protocol. A helper must remain usable without importing the graph kernel, daemon or host internals. Keep all signing keys, issuance, grants, expiry decisions and revocation checks with the host.

### S00. Freeze the wire and import inventory

**Nectere · independent.** Add compatibility fixtures and tests. Read `exthelper/{protocol,client}.go`, `internal/activeconv/meta.go`, `internal/execauth`, `internal/exttest` and `internal/extension`. Inventory all helper imports in root, nested modules, build scripts and overlay builds. Include type assertions in package tests and strings used to invoke `go build`. Report production package, test-only and module edges separately.

- Capture synthetic init, turn, shutdown, credential refresh, failure and cancellation behavior from the actual parser. Preserve version 1, scanner limit, response cap, deadlines, optional fields, normalization, unknown frame behavior, loopback restrictions and error envelopes. Record the SDK consumer’s use of `Engine`, `SidecarClient`, `ExecAuthEnvelope` and concrete constructors.
- Freeze a helper compiled against the previous interface in the test run. Use ephemeral local credentials and synthetic identities only. Test token rotation, stale credentials, non-loopback input, redirection refusal and oversized messages. No secrets, auth frames or host URLs in stored results.
- Record `go list -deps` and `go list -deps -test` for `./exthelper`, `./cmd/nectere-exec` and affected tests with `GOWORK=off`. Document why the root module currently needs `nectere-extensions` even when binaries do not link it.

**Exit**. Existing helper and host tests pass unchanged. Show a fixture detecting one deliberately mismatched protocol field.

### S01. Extract the leaf protocol

**Nectere · after S00.** Own `sdk/go.mod`, `sdk/exthelper`, old `exthelper` forwards, minimum type-alias changes in `internal/activeconv` and relevant build checks. Use `github.com/WillBeebe/nectere/sdk` as the independent module path, with no `/v2` suffix.

1. Move the wire DTOs, normalization, independent validation, client interface and runner into the leaf. The old exported envelope currently aliases an internal type with methods. Move the type and those methods to the SDK and alias inward where compatible. Keep existing sentinel identities and the host’s live authorization checks. Move the shared token header constant without importing the host auth package.
2. Preserve client loopback checks, disabled proxy and redirects, body and frame limits, cancellation, error handling and token update behavior. Keep old public import paths as source-compatible aliases and thin function forwards. Do not import production extensions into SDK tests.
3. Run S00 in both directions, plus compile-time assignments across old and new types. In an external temporary module build a new engine with only the SDK and standard library. Inspect production and test closures. The root module cannot depend on an unpublished SDK version. Stage extraction and forwarding separately if release ordering requires it.

**Exit**. In `sdk` run `go test -race ./...`, `go vet ./...` and `go list -deps -test ./...`. From the root run `go test -race ./exthelper ./internal/activeconv ./cmd/nectere-exec`. Provide both module pins or label the result workspace-only.

### S02. Migrate extensions while preserving Fides

**nectere-extensions · after S01.** Own helper consumers, packaging and tests. Move all helper protocol imports to `nectere/sdk/exthelper`. Audit `helpers/fides_gate.go` separately. It uses real identity bindings, receipts, coverage and publication verification.

Keep Fides-specific code behind a small adapter with its existing typed API. Keep the existing verified `nectere/v2/fides` implementation as an explicit dependency until an independently versioned verifier is available. Do not copy verification logic, trust an unverified summary, or remove a required import to make a module graph look clean. The remaining extension-to-host Fides edge is allowed in this direction. Record it in qualification. Verify no non-Fides helper imports host implementation types.

**Exit**. Run `go test -race ./helpers/...`, helper command builds and the project’s package checks. Replay approved, incomplete, altered and disputed evidence. Preserve offline verification and refusal reasons. Supply an isolated build for S03 without changing published locks.

### S03. Remove the host-to-implementation edge

**Nectere · after S02.** Own `integration/extcompat`, `internal/exttest`, affected root tests, module files and CI wiring.

- Keep host-only tests in the root using a minimal SDK engine with deterministic fixtures. Move real helper tests requiring both modules to an independent module under `integration/extcompat`. Use supported public APIs or binaries over stdio and loopback. Do not export private internals for tests. Keep internal white-box assertions with the local fixture. Map every moved assertion to a successor.
- Remove the root module requirement only after checking package imports, build commands, scripts and generated fixtures. Preserve real signed helper staging, descriptor checks, lock verification, and old/new protocol tests. Use disposable keys and local artifacts. Keep the integration module explicitly in CI.
- Check all four host/helper combinations across previous and candidate builds. Validate one revoked permission and one mismatched binary, with zero accepted unauthorized calls.

**Exit**. Root `go list -m all` and binary/test closures have no implementation dependency. SDK closures contain no host implementation. Run `go test -race ./internal/execagents ./internal/mcp ./internal/swarm ./cmd/nectere-exec` and `go test -race ./...` inside `integration/extcompat`. Confirm the architecture violation disappears without adding exceptions.

## Embed the graph under TurnLoop

### N00. Freeze the actual baseline

**Nectere · independent.** Own new synthetic replay fixtures and baseline tests in `internal/turnloop/replay` and `turnloopapi`. Start from main, never an older release worktree. Inspect `runtime/service.go`, `runtime/outbox.go`, `runtime/dispatch.go`, `collective/deterministic.go` and `collective/dimensions.go` under `internal/turnloop`.

1. Replay `contract.LoadGoldenFixtures`, `RunBaselineComparisons`, held-out and adversarial traces. Cover exhausted versus unset quotas, unknown coverage, tied, missing or revoked memory, inactive leases, zero actionable work, prior direction, stale rebase, fallback and coalesced inputs.
2. A `DecisionSnapshot` alone is insufficient. Freeze recorded time, policy and vocabulary versions, role, index epoch and read context, advice, packing inputs, arbitration outcome, prior cache state, damping context and current revisions. Freeze any fallback error classification. Repeat from independently initialized indexes. Never share a cache between the oracle and the candidate.
3. Preserve the full validated `DecisionBatch` and sorted actions. Compare all semantic fields including action parameters, IDs, reasons, evidence, dependencies, reused dimensions, preconditions, fallback and no-change explanations. Inject the same clock. Exclude only elapsed execution timings and process-specific telemetry, enumerated in the comparator. Keep a structured first-field difference.
4. Use `turnloopapi.TestOutboxStoreRealRoundTripAndCompositePK` and `TestReviewHostRealHTTPWatchAndRepairPort` as starting fixtures. Record pre-visibility, post-visibility and lost-response behavior. Count actual receiver mutations separately from calls. Capture baseline CPU, allocations, p50/p95, peak bounded inputs and idle passes.

**Exit**. Two cold replays match. A changed witness or changed reason fails the comparator. Run the Nectere verification commands below and report the actual fixture count by family.

### N01. Shadow review eligibility

**Nectere · after N00 and M06.** Own a new adapter under `internal/turnloop` and replay tests. Keep shadow execution offline with no writer, live callback, model, budget reservation or actuator.

- Build a versioned input for demand, live resource limits, quota configuration, actor authority, pinned advice and prior context. Distinguish absent from zero. Keep domain-specific ‘unknown’ as a typed host value where the current policy must still emit eight dispositions. A missing required authenticated source still abstains at the kernel boundary.
- Decompose packing, availability, workforce and review eligibility into separate pure views. Preserve the external arbitrator success and fallback paths. A terminal decision emits the expected verification disposition and proposed `ActionStartVerification` metadata without dispatch. Compare the same pre-finalization boundary in the oracle. Compare final eligibility again in N02.
- Use a clone of each input. Verify execution cannot alter the host index, decision cache, quota, evidence store or outbox. A duplicate observation does not change the committed state. Test independent branches with call counters.

**Exit**. Zero unexplained review mismatches against N00. An injected stale input blocks the correct branch. Use `go test -race ./internal/turnloop/replay/... ./internal/turnloop/collective/...` plus the new adapter package.

### N02. Shadow a complete turn

**Nectere · after N01 and F02.** Own graph composition and comparison under `internal/turnloop`. Keep feature defaults unchanged.

| Stage | Inputs and expected behavior |
| --- | --- |
| Read | Validate snapshot and policy pins. Supply recorded index context, previous cache, role, clock, packing and advice. Preserve early reuse eligibility. |
| Derive | Compute progress, quota, resources and workforce. Produce verification with workforce planning. Evaluate models and cooperation with the same demand and fallback context. |
| Check | Evaluate graph changes with pre-graph unknowns, completion with resulting unknowns, damping, coverage correction and action filtering. Preserve current dependency order even when it differs from display order. |
| Finalize | Construct all eight dispositions in `contract.AllDimensions()` order. Validate batch, run `SortActionsForExecution` and compare full N00 output. Keep host actions as typed proposal data. Only the N04 single-action class can acquire an effect slot. |

Use intermediate **views** for calculations consumed elsewhere and a **terminal decision** for the batch. Dynamic action lists must be bounded by the host contract. Do not generate arbitrary graph edges or unbounded slot names per turn. Reuse existing pure policy functions. Calling the legacy evaluator as a single graph node or comparing its own result twice fails this ticket.

First replay both paths offline. Then permit an opt-in read-only shadow fed from an immutable copy captured before legacy evaluation. A full shadow queue records an explicit comparison gap and drops shadow work only. Never block the active writer or promote based on incomplete comparisons. Compare cached and cold runs separately. Record zero shadow sends, writes, stale publications and model calls. A lost comparison is unknown.

**Exit**. Every N00 scenario matches. Provide measured overhead, counts of evaluated nodes, source support changes and a negative control. Keep the old path authoritative.

### N03. Make ownership durable

**Nectere · after N02, S03 and C01.** Own `internal/turnloop/runtime/{service,outbox,dispatch}.go` and migration tests. No enabled writer. Use additive tables alongside the existing SQLite WAL. Preserve public `turnloopapi` behavior.

1. In a single schema migration add immutable execution assignment keyed by the existing unique trigger tuple `(swarm_id, trigger_source, trigger_event_id)`. Bind request digest, graph/profile pin, owner path, epoch and logical parent for rebases. Enforce one assignment before acknowledging new work. Existing triggers without assignments remain legacy. A retry must match the original request. Never key by event ID alone.
2. Map each newly admitted `(decision_id, action_id)` to one unique Mater operation ID, slot, original binding digest, task generation, conflict key, state, reservation and attempt count. Preserve native decision and action IDs. Refuse a second mapping or a mismatched body. Keep the existing `action_outbox` authoritative. A mapping records identity and linked accounting, never a second dispatch queue.
3. Follow `ObserveTurnWithResult` through `handleExistingTriggerLocked`, `evaluateCommitAndDispatchLocked` and `CommitDecisionAndOutbox`. Make the ownership read, final guarded decision insertion, action mapping, outbox insertion and cursor update consistent in the existing transaction. Preserve duplicate lookup inside the transaction. Before visibility revalidate live revisions. Rebase only uncommitted work within existing bounds. Carry assignment across child trigger IDs.
4. Require every fast path, recovery scan, daemon restart and dispatch worker to respect the same assignment. Claim with a conditional update on state, ownership, fence and binding. Exactly one winner persists the sending mark and reservation. Reject incomplete state. For state outside SQLite use existing version checks and a durable intent, then reconcile. Never assume cross-store atomicity.

**Exit**. Race two claimants using different connections. Kill a child before and after the visibility boundary. Open pre-migration and upgraded databases, interrupt the migration and retry. Verify unchanged legacy decisions, no partial rows, duplicate conflict refusal and no new send. An older binary that ignores ownership must not see open candidate work. Roll back via the compatible flag and drain procedure.

### N04. One opt-in local review

**Nectere · after N03.** Own the selected dispatch path, `internal/swarm/turnloop_actions.go` boundary tests and `turnloopapi` integration tests. Use the real database in temporary directories. Do not turn the feature on by default.

- Begin with `CommitVerificationAction` to verify storage and lookup using synthetic data. Then test the real runtime entry point. The public fixture alone bypasses some runtime gates. Admit only a new, explicitly enabled local scope constrained to a single independent verification with one assigned witness and no other effects. Unsupported work stays legacy if selected **before** intake. After candidate assignment, unexpected output blocks the duty for reconciliation. Never fall through to a second executor.
- Inspect both planning and `execStartVerification`. One action can cover more tasks or wake several witnesses. Check the **resolved** task and witness set at claim and again at the mutation boundary. Reject expansion beyond the admitted binding. Preserve the no-pending and zero-wake outcomes, required witnesses, review independence, capacity and no-spawn rule. No automatic permission from eligibility.
- Keep `CheckBatchFreshness`, action validation, current actor and policy, Nexum lease, generation, live permission and budget checks. A receiver-side lookup must prove an operation actually happened. A sender outbox status alone cannot. Without durable receiver proof after a lost reply, hold. Never blindly wake another witness. Late verified receipts close the old operation even if a new authorization would fail.
- Test T04–T08 and H01–H12 against the actual host. Inject stale lease, cancelled client, manager crash, unavailable lookup, duplicate receipt and a task that acquires extra witnesses between planning and applying. Exercise rollback with a pending receipt, then prove a second sender cannot start.

**Exit**. Exactly one intended receiver mutation on the success trace, zero unauthorized effects, all uncertainty recorded and budget conserved. Return redacted trace and rollback evidence. The writer remains opt-in for local drills only.

## Nectere verification

From the appropriate module roots with dependencies pinned, use the project checks plus the following focused commands. Include all added packages explicitly.

```sh
go test -mod=readonly -race -count=1 ./internal/turnloop/contract/... ./internal/turnloop/collective/... ./internal/turnloop/replay/...
go test -mod=readonly -race -count=1 ./internal/turnloop/runtime/... ./turnloopapi/...
go test -mod=readonly -race -count=1 -p=1 ./internal/turnloop/bootstrap/... ./cmd/dag-runner/... ./internal/swarm/...
go -C runtime test -mod=readonly -race -count=1 ./...
```

Use a short isolated temporary directory for local sockets. A skipped integration, stubbed receiver, missing provider or incomplete dependency resolution must appear in the handback.
