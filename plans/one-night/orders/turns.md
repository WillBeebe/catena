# Observe a Nectere turn and recover one local review

## OBS01 Wire observation through both startup paths
nectere | core | LOCK | n-bootstrap,n-swarm

**Build** Add `NECTERE_TURNLOOP_GRAPH=off|observe` to `internal/turnloop/bootstrap/config.go`. Default to off. Pass the existing `WholeTurnShadowConfig` through both managed and reasoning-only calls in `bootstrap/stack.go` and through `TurnLoopConfig` in `internal/swarm/turnloop.go`. Retain the prohibition on `NECTERE_TURNLOOP_SHADOW_MODE`. Observation uses the bounded runtime queue and owns no writer, actuator or model. Leave local review ownership unchanged.

**Accept** From the Nectere root run `go test -mod=readonly -race -count=1 -p=1 ./internal/turnloop/bootstrap ./internal/swarm`. Add startup tests proving unset and explicit off create no observer or replay files. In observe mode drive a turn. Require a submission for a supported evaluator and an explicit gap for an unsupported one. Reject an unknown mode and the prohibited flag combined with observe. Exercise startup failure and shutdown without leaving a worker running.

**Return** Record the effective mode, evaluator type, queue bound, submitted count and shutdown result for each entry point. A submission alone earns no comparison credit.

## OBS02 Capture the evaluator’s one proposal
nectere | core | LOCK | n-runtime,n-shadow

**Build** In `internal/turnloop/collective/deliberation.go` trace the existing Cogitamus call once. In `internal/turnloop/runtime/{service,shadow_runner}.go` retain the pre-evaluation clone, prior index and cache, actual clock, role, policy pins, advice or fallback, arbitration, candidates, validation and probe outcomes. Distinguish raw proposal, normalized policy and IDs, challenge and sorted final batch. Derive the supported single-pass final result independently, including the deliberation summary. Never feed expected actions to the graph.

**Accept** From the Nectere root run `go test -mod=readonly -race -count=1 ./internal/turnloop/collective ./internal/turnloop/runtime ./internal/turnloop/shadow`. Retain the wrapper with deliberation enabled and disabled. Compare callback and inference counts against off. Exercise timeout and unavailable advice. Force a challenge to change the proposal. An unreplayable challenge must yield an unsupported final stage even when the proposal matches.

**Return** Provide an immutable capture fixture, stage comparisons and callback counts. List unsupported paths and any extra work observed on the writer.

## OBS03 Reconcile replay records with durable commits
nectere | core | OBS02 | n-runtime

**Build** Extend `internal/turnloop/runtime/{interfaces,shadow_runner,service}.go` with a bounded asynchronous local recorder. Join the frozen inputs to existing `outbox.go` snapshots and batches by swarm, trigger, attempt, rebase, snapshot, decision and stage. Include schema, build and program pins. Keep payloads local under a retention limit. Enqueue precedes freshness checks, so resolve commit status against durable rows after drain. Preserve superseded and aborted attempts separately. Mark incomplete historical records unreplayable.

**Accept** From the Nectere root run `go test -mod=readonly -race -count=1 ./internal/turnloop/runtime`. Force a rebase, precommit failure, lost commit reply, blocked recorder, full queue, observation overflow and shutdown. Reopen and reconcile. A stale attempt cannot earn a committed match. Remove a delivered observation and require a visible gap. Saturation must leave writer progress intact.

**Return** Supply a versioned synthetic replay record and reconciliation report. Assign every committed final decision exactly one category among matched, divergent, unsupported, dropped, failed and unaccounted. Report attempted counts separately.

## OBS04 Prove final coverage through ordinary startup
nectere | core | OBS01,OBS03,ORACLE,CASE | n-bootstrap,n-runtime

**Build** Add `TestBootstrapDeliberativeShadowCoverage` in `internal/turnloop/bootstrap`. Freeze a nonempty cohort of supported local single-pass turns before running the case. Start disposable daemons through both startup paths with the default wrapper. Supply only the approved facts and recorded external responses. Keep the legacy actuator inert. Compare off and observe on identical inputs. Include other evaluator paths in a separate coverage breakdown.

**Accept** From the Nectere root run `go test -mod=readonly -race -count=1 -p=1 -json ./internal/turnloop/bootstrap ./internal/turnloop/runtime`. Reconcile after drain and reopen. Require every in-scope committed final batch to match, with zero missing observations, shadow effects, authoritative writes or extra probes. Check ordered actions, reasons, vetoes and witness identities. Reject a run with zero comparable turns, a proposal-only match and a changed witness.

**Return** Give the independent verifier stage counts by evaluator, the committed denominator, first disagreement and missing paths. Keep isolated dispatch disabled on any cohort gap.

## RUN01 Bound recovery and serve later work
nectere | core | LOCK | n-recovery

**Build** In `internal/turnloop/runtime/{outbox,mater_recovery,dispatch,local_review}.go` page by indexed `decisions.seq_order` through a fixed high-water mark. Persist versioned scan progress per target and owner separately from acknowledgments. Preflight sizes and action counts before hydration. Bound examined rows, decoded bytes and receiver calls alongside the 64-item and 256 KiB snapshot limits. Recheck each selected assignment and lease before acting. Surface oversized duties as blocked. Rotate owners through sparse and held pages across startup, periodic, manual and rollback recovery.

**Accept** From the Nectere root run `go test -mod=readonly -race -count=1 ./internal/turnloop/runtime ./internal/turnloop/bootstrap`. Put 65 holds before runnable work in another swarm. Drop its wake, limit pages to one, append arrivals and restart mid-sweep. Require service within the first complete sweep, no duplicate effects and idle after a held-only sweep. Fail a reader that repeats page one.

**Return** Provide migration checks, query plans, peak work per pass, first service page and retained operation IDs.

## RUN02 Persist acceptance at the receiver
nectere | core | LOCK | n-receiver

**Build** In `internal/swarm/turnloop_local_review.go` and `turnloop_local_review_store.go` add a receiver for the isolated local trial. Validate the operation key, issuer, target, payload digest, binding and current attempt. Atomically record one accepted review request and its confirmation in receiver-owned storage. Return the original receipt on identical replay. Permit retry only with durable deduplication, proven absence excluding delayed execution and renewed authorization. Keep the reviewer’s verdict separate. Retain existing transport outside the trial. The receiver must work without reading the sender’s database.

**Accept** From the Nectere root run `go test -mod=readonly -race -count=1 -p=1 ./internal/swarm ./turnloopapi`. Race two deliveries, lose the first response and reopen the receiver. Require one durable acceptance. Reject changed payload or destination under the same key. Suppress proof after a successful transport call and require a held operation. A decline must leave the delivery record intact.

**Return** Supply the receiver contract, independently read mutation count, receipt digest, lookup history and unresolved cases. Describe the evidence required to exclude delayed execution.

## RUN03 Let the graph select one local review
nectere | core | OBS04,K01,RUN01,RUN02 | n-bootstrap,n-runtime,n-shadow,n-swarm,n-recovery,n-receiver

**Build** Under `internal/turnloop` bind a separate obligation program in `shadow/whole_turn_graph.go` with one request source and one local verification slot. Keep observation at zero slots. In `bootstrap/stack.go` allow one fresh synthetic swarm, task and independent witness with legacy dispatch inert. In `runtime/{service,ownership,local_review}.go` refuse unsupported intake before assignment. Persist replayable facts and pinned program generation with assignment. Recover assignments lacking decisions through bounded scans. Run `Prepare` and `Decide` on facts only. Commit `SupportFor`, decision, binding, cursor and one native outbox action atomically. Map the logical operation one-to-one to the existing receiver key.

**Accept** From the staged Nectere root run `go test -mod=readonly -race -count=1 -p=1 ./internal/turnloop/... ./internal/swarm`. Change one fact and require a changed selection with unchanged sibling. Reject supplied actions and legacy substitution. Recheck freshness, authorization and witness identity at claim and delivery.

**Return** Give graph and profile digests, selection provenance, both IDs, support, vetoes and receiver readback. Keep defaults unchanged.

## RUN04 Verify interruption and rollback independently
nectere | core | RUN03,WAKE01 | n-bootstrap,n-wake

**Build** Have an independent reviewer add a subprocess drill in `cmd/dag-runner` using ordinary bootstrap and a separate persistent receiver. Interrupt after assignment before decision, after commit before delivery, after receiver acceptance before reply, and after settlement before wake acknowledgment. Reopen in a fresh process without a new wake. Recover the original assignment or hold it. Stop new admissions and drain under the original generation. Preserve one scheduling owner.

**Accept** From the staged Nectere root run `go test -mod=readonly -race -count=1 -p=1 -json ./cmd/dag-runner ./internal/turnloop/bootstrap`. Correct evidence again during uncertainty. Require continued exclusion after timeout, one verified late settlement, zero stale refreshes and acknowledgment retry alone. Check one acceptance in the receiver’s store. Reject duplicate acceptance, vanished holds and an old receipt refreshing the new revision.

**Return** Give the independent verifier durable readbacks per cut, native IDs, reservation history, sibling digests, unresolved duties and missing hooks. Identify simulated faults separately from process interruption.

## PERF01 Separate turn identity from reusable facts
nectere | parallel | OBS03 | n-shadow

**Build** Trace the fields read by each reducer in `internal/turnloop/shadow/whole_turn_*.go`. Separate stable demand from trigger and snapshot identity. Attach volatile action IDs and summaries at finalization. Preserve time wherever expiry, damping or coalescing uses it. Version the schemas and cache keys. Check scope, lineage, generation and support before reuse. Retain the whole-pass commit guard.

**Accept** From the Nectere root run `go test -mod=readonly -race -count=1 ./internal/turnloop/shadow ./internal/turnloop/replay`. Add successive captured snapshots with only identity changed. Require current action IDs with zero packing or workforce recomputations. Compare cold, cached and legacy decisions on quota, advice, permission, expiry and task-generation changes. Drop a necessary permission dependency in a negative control. A stale reuse must fail even when latency improves.

**Return** Supply before and after dependency tables, changed inputs, actual reducer calls, bytes processed, cache hits and full semantic differences. Keep unrelated swarms isolated.

## PERF02 Measure decoding and writer costs separately
nectere | parallel | LOCK | n-shadow

**Build** Profile `internal/turnloop/shadow/schemas.go` and `whole_turn_reducers*.go` on the locked baseline. Precompute validated port positions. Try reusing immutable decoded inputs within one pass by schema and content digest. Preserve strict decoding, bounds and ownership. Leave Mater’s public byte API alone. Reject malformed inputs identically and test a wrong-schema cache hit as a negative control.

**Accept** From the Nectere root run `GOMAXPROCS=1 go test -mod=readonly -count=5 -v -run TestN02PairedOverheadAndCounters ./internal/turnloop/replay` and `GOMAXPROCS=1 go test -mod=readonly -run '^$' -bench WholeTurnShadowActiveWriter -benchmem -count=5 ./internal/turnloop/runtime`. Alternate base and candidate. Require identical decision bytes, reasons and IDs. Apply the reference profile’s 25 ms cold and 10 ms cached p95 ceilings across nine cases. Treat 5 ms as a stretch goal.

**Return** Report machine class, sample ranges, background latency and writer overhead versus off, allocations and drops. Label measurements on different hardware as noncomparable.
