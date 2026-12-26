# Catena — Distributed cognitive architecture

> [!NOTE]
> The [collection](collection.json) lists the projects. The [engineering drawings](https://catena.fyi/engineering.html) show how they fit together.

Catena is a **distributed cognitive architecture** for verifiable multi-agent cooperation. Two operators should be able to agree on a job, share predictive memory and signed lessons, do the work on their own machines, and check each other’s results. Each operator decides which tests may run and which evidence may leave their machine.

This roadmap groups projects by their role in the architecture and the evidence for their use. Assess production readiness and support separately for each project.

<img width="1493" height="640" alt="Gemini_Generated_Image_f112ba34" src="https://github.com/WillBeebe/catena/assets/345cab83-42f0-4d56-989b-d55ce68a3877" />

## Architecture layers, separate responsibilities

[Comlink](https://comlink.fyi/engineering.html) carries encrypted calls and signed peer discovery (`comlink/forum`, `AdvisoryOnly=true`) without granting permission to dial.
[Nexum](https://nexum.fyi/engineering.html) records the agreement, negotiates bilateral policies (`nexum/v3/pactum`), and verifies the handoff.
[Fari](https://fari.fyi/engineering.html) checks how agents frame their messages.
[Nectere](https://nectere.fyi/engineering.html) assigns the work, coordinates independent reviews, and exports offline HTML audit views (`dag-ctl export`).
[Cogitamus](https://cogitamus.fyi/) enables collective cognition and signed cross-model teaching without weight updates.
[Memoria](https://fari.fyi/memoria/) provides shared predictive memory and adaptive edge pruning across delayed channels.
[Eventum](https://eventum.fyi/engineering.html) coordinates independent graphs and selective rechecks durably from one local SQLite WAL store.
[Mater](https://github.com/WillBeebe/mater) provides the bounded decision loop and recovery primitives for the [declarative execution kernel](#mater-declarative-execution-kernel).
[Ada](https://github.com/WillBeebe/ada) runs Mater's Projection scopes, durable Obligation ledger, and live Eventum and Nectere adapters locally.

## Core set — Flagship repositories & websites (Core)

These seven **Core** repositories form the primary GitHub and website surface of the Catena distributed cognitive architecture, spanning transport, cryptographic agreements, verified grammar, swarm execution, collective cognition, predictive memory, and durable graph orchestration. Nectere embeds Nexum and Fides; you can run a local task in your coding host without installing any other project on this list.

| Project | Tier | Role in the distributed cognitive architecture | Where to see it |
| --- | --- | --- | --- |
| [Comlink](https://github.com/WillBeebe/comlink) | **Core** | Connects approved peers over encrypted calls (`X25519`, `HKDF-SHA256`, `AES-256-GCM`, `Ed25519`) and provides folded signed peer discovery (`comlink/forum`, `AdvisoryOnly=true`). Carries Nexum agreement sessions without defining them or storing transcripts. | [comlink.fyi](https://comlink.fyi/) · [Endpoint library](https://github.com/WillBeebe/comlink/tree/main/handset) |
| [Nexum](https://github.com/WillBeebe/nexum/blob/main/README.md) | **Core** | Records agreed terms, runs bilateral agreement sessions and folded policy negotiation (`nexum/v3/pactum`), enforces leases and Accords, verifies signed results and handoffs offline, provides folded resumable artifact delivery (`nexum/v3/portus`), and defines Phase 2 `contract/{trust,attest,execution}`. | [nexum.fyi](https://nexum.fyi/) · [Agreement sessions](https://github.com/WillBeebe/nexum/blob/main/session/doc.go) · [Two-host transfer](#two-host-checks) |
| [Fari](https://github.com/WillBeebe/fari) | **Core** | Separates framing from meaning and authority via compact grammar-checked frames (`fari/stream/v1`), Gorilla `.ftm` timelines, and the multi-target `faric` compiler. | [fari.fyi](https://fari.fyi/) · [Wire & `faric` compiler](https://github.com/WillBeebe/fari/tree/main/wire) |
| [Nectere](https://github.com/WillBeebe/nectere) | **Core** | Assigns leased work across hosts on a live task graph, collects independent witness reviews, exports offline HTML audit reports (`dag-ctl export`), and owns daemon restart reconciliation. | [nectere.fyi](https://nectere.fyi/) · [First local task](https://github.com/WillBeebe/nectere/blob/main/docs/first-swarm.md) |
| [Cogitamus](https://github.com/WillBeebe/cogitamus) | **Core** | Collective cognition and signed Fari teaching across models without weight updates, plus the `Cogito` active-querying planner and embedded Nectere routing weights. | [cogitamus.fyi](https://cogitamus.fyi/) · [Reproduce labs](https://github.com/WillBeebe/cogitamus/tree/main/lab) |
| [Memoria](https://github.com/WillBeebe/memoria) | **Core** | Shared predictive memory for Fari agents: versioned outcome snapshots, precision rounding, and adaptive edge pruning under strict advisory boundaries. | [fari.fyi/memoria/](https://fari.fyi/memoria/) · [Advisory boundary](https://github.com/WillBeebe/memoria/blob/main/docs/advisory-boundary.md) |
| [Eventum](https://github.com/WillBeebe/eventum) | **Core** | Coordinates independent Nectere graphs, correlation joins, UTC schedules, and selective Vestigium rechecks durably from one embedded SQLite WAL store. | [eventum.fyi](https://eventum.fyi/) · [Local v1 qualification (`C01`–`C15`)](https://github.com/WillBeebe/eventum/blob/main/docs/qualification.md) |

## Core companion components (Core)

These five **Core** components — four standalone companion repositories (`Speculum`, `Fabrica`, `Vestigium`, `Posta`) plus embedded `Fides` — specialize in reproducible builds, workspace checkpoints, behavioral regression replay, compute reservations, selective rechecks, sealed invitations, and worker standing.

| Project | Tier | What it does | Where to see it |
| --- | --- | --- | --- |
| [Speculum](https://github.com/WillBeebe/speculum) | **Core** | Compares builds, binds signed witness challenges (`speculum/witness`), pins independent identities (`speculum/tessera`), compares signed workspace checkpoints (`speculum/conspectus`), replays behavioral counterexamples (`speculum/regression`), and verifies `.speculum` capsules across 8 lifecycle verdicts. | [Release checks](#release-checks), [Two-host checks](#two-host-checks), [Workspace checkpoints](#speculum-workspace-checkpoints), and [Regression replay](#speculum-regression-replay) |
| [Fabrica](https://github.com/WillBeebe/fabrica) | **Core** | Reserves available compute, checks the budget and returns capacity when work ends. | [Reservation and restart checks](https://github.com/WillBeebe/nectere/tree/main/cmd/nectere-compute#check-restart-recovery) |
| [Vestigium](https://github.com/WillBeebe/vestigium) | **Core** | Identifies which conclusions need rechecking after evidence changes or expires. | [Selective rechecks](https://github.com/WillBeebe/nectere/blob/main/docs/VESTIGIUM.md) |
| [Fides](https://github.com/WillBeebe/nectere/blob/main/docs/FIDES.md) | **Core** | Checks a worker’s disclosed history, including dissent and appeals, against records the reviewer kept independently (embedded in Nectere). | [Cross-swarm history checks](https://github.com/WillBeebe/nectere/blob/main/fides/portability_test.go) |
| [Posta](https://github.com/WillBeebe/posta) | **Core** | Holds sealed, signed work invitations for an operator who is offline. Optional, off by default and in pilot. | [Operator runbook](https://github.com/WillBeebe/nectere/blob/main/docs/POSTA.md) and [pilot status](qualification/POSTA_PILOT.md) |

### Consolidated capabilities (folded into parent homes)

| Former standalone repo | Canonical package / surface | Role & redirect |
| --- | --- | --- |
| `Pactum` | `github.com/WillBeebe/nexum/v3/pactum` | Bilateral policy intersection and revision-bound amendments at Comlink remote swarm/child boundaries. |
| `Conspectus` | `github.com/WillBeebe/speculum/conspectus` | Signed workspace checkpoints under Speculum's zero-`os/exec` core (`/conspectus*` → [speculum.fyi](https://speculum.fyi/)). |
| `Instantia` | `github.com/WillBeebe/speculum/regression` | Generic behavioral counterexample verifier and `regression.Runner` interface (`/instantia*` → [speculum.fyi](https://speculum.fyi/)). |
| `Legatus` | `nectere` `dag-ctl export --html` | Zero-dependency offline HTML audit exporter (`/legatus*` → [nectere.fyi](https://nectere.fyi/)). |
| `Forum` | `github.com/WillBeebe/comlink/forum` | Signed peer discovery with `AdvisoryOnly=true`, zero dial authority (`/forum*` → [comlink.fyi](https://comlink.fyi/)). |
| `Concordia` | `github.com/WillBeebe/nectere-extensions/concordia` | Domain-specific weighted aggregation extension sub-module (`/concordia*` → [catena.fyi/extensions/](https://catena.fyi/extensions/)). |

## Mater declarative execution kernel

**Architecture decision · 26 December 2026.** Mater will be Catena’s declarative execution kernel for bounded, reactive, recoverable computation. Nectere will be the first host to run a complete application graph. Memoria and Ada will exercise the same contract in different domains. The graph and kernel packages below are planned work. The [current integrations](#current-mater-integrations) continue to run throughout the transition.

**Implementation handoff.** Use the [work queue and assignment template](plans/mater/README.md) for the delivery sequence, [Nectere and Fari](plans/mater/NECTERE.md) for the first host, [delivery and learning](plans/mater/HOSTS.md) for subsequent hosts, and [qualification](plans/mater/QUALIFICATION.md) for release criteria.

**First proof.** Correct one observation in a synthetic review. The affected conclusion must immediately become unavailable for new decisions. Recompute only its dependents, retain one review obligation even if several wakeups arrive, and preserve a second, independent review unchanged. Interrupt the process after a receiver acts but before its reply arrives. On restart the host must recover the result or explicitly hold the operation open. Replaying the correction must never create a second effect.

### Who owns each decision

```text
Fari declarations ──┐
                    ├── versioned graph ── Mater kernel ── proposal
Native Go SDK ──────┘                                         │
                                      host checks and commits │
                    ┌──────────────────────┬──────────────────┤
                    ▼                      ▼                  ▼
                 Nectere                Memoria              Ada
              task decisions         derived views       commitments
```

Each host embeds Mater locally. A deployment can start with a Go binary, an in-memory projection and a pure reducer. Durable duties require a host store. No shared daemon, model, network connection or compiler is required at runtime.

| Owner | Responsibility |
| --- | --- |
| Fari | Check declarations and pure behavior. Emit the same versioned representation that the Go SDK constructs. |
| Mater | Validate and order dependencies, bound each pass, track which inputs a proposal used, and classify recovery. Keep the core independent of application vocabulary. |
| Nexum | Govern agreements, leases, witness separation and handoff verification. The host calls Nexum when work crosses an agreement boundary. A Mater owner epoch fences writes to a scope. Only the relevant authority can grant permission. |
| Host | Authenticate input, own storage and the current writer, select approved policies and executors, recheck permission, commit decisions and perform effects. Every veto remains effective. |
| Eventum | Journal durable facts, deliver and coalesce wakeups, track acknowledgments and schedule cross-workflow work. A job has one scheduling owner. |
| Vestigium | Track evidence revisions, expiry and dependencies across claims. Supply the ordered rechecks for changed evidence. |
| Memoria and Cogitamus | Derive pinned advisory views and lessons from verified outcomes. Preserve attribution, room boundaries and abstention. Keep forecasts and held-out cases outside observed training outcomes. |
| Catena | Record revisions, check dependency directions, exercise host contracts and publish evidence for each migration decision. |

Mater and Nexum are sibling kernels. Nexum can use Mater’s pure recovery helpers. The reverse import would create a cycle. A host adapter combines the two, so a locally authorized projection can run without Nexum. Comlink, Posta, Fabrica and Speculum remain host integrations for transport, invitations, compute and verification.

### One lifecycle across hosts

1. **Observe.** The host accepts an identified fact or correction, checks scope and records it before acknowledging it. Wakes may coalesce. Accepted facts and obligations must survive.
2. **Invalidate and project.** A changed input fences affected views before refresh. Vestigium identifies affected claims across systems. Mater follows dependencies inside each graph. Each derived generation records its source versions and policy pin.
3. **Decide.** A pure reducer evaluates a bounded snapshot with recorded time. It can abstain, deny, update a view or propose named work. A stale input blocks publication. Previous decisions remain in the audit history.
4. **Commit and act.** The host checks ownership, revision and grants. It commits the decision, cursor and named work together, then checks the live lease, purpose and budget before sending. Accepted obligations retain their identities through recovery.
5. **Learn.** The host verifies the result, settles the reservation and publishes a new fact. A correction can trigger reconsideration. Undoing an applied effect needs a separately authorized operation. Feedback re-enters through a later bounded pass.

| Same contract | Nectere | Memoria | Ada |
| --- | --- | --- | --- |
| Fact | Turn completed | Outcome corrected | Commitment became due |
| Projection | Eligible work | Pinned room forecast | Outstanding commitments |
| Decision | Propose a review or hold | Publish or abstain | Follow up or defer |
| Recovery | Reconcile the original outbox slot | Reject late generation and rebuild | Resolve the original duty and its budget hold |

A projection may discard a superseded result. An obligation remains until the host records a resolution. This distinction prevents a burst of observations from erasing promises.

### Delivery sequence

Each phase produces a replayable result. The first three phases can run entirely offline. Keep application-specific decisions in their host even when multiple hosts use the same graph shape.

| Phase | Deliverable | Required evidence to advance |
| --- | --- | --- |
| 0 · Baseline | Freeze the existing TurnLoop traces, decisions, reason codes, action order, recovery outcomes and package dependency graph. Record host pins, clock, limits, latency, allocations and idle work. | Replay the current path twice with identical semantic output. Track unmeasured values explicitly. Use a clean candidate checkout for each branch. |
| 1 · Mater composition | Add `mater/graph` and `mater/kernel` over the existing runner. Expose `obligation` and `budget` through compatible package boundaries. See the [package and replay plan](https://github.com/WillBeebe/mater/blob/main/INTEGRATION.md#declarative-kernel-plan). | The two-review proof passes locally with synthetic host adapters. Invalid graphs fail before any host action. Existing clients compile unchanged. |
| 2 · Fari and Go | Generate the graph from a checked Fari declaration. Keep native Go construction available. Pin the graph schema, policy, compiler and generated output independently. | Compare canonical graph bytes, validation failures and complete replay traces across both paths. Test bounds and cancellation. |
| 3 · Nectere shadow | Feed frozen `DecisionSnapshot` inputs to the new graph alongside the existing [TurnLoop replay](https://github.com/WillBeebe/nectere/tree/2452baf0e1085597e78c57612aa57cd231f9dcdb/internal/turnloop/replay). Start with review eligibility. Expand to the full turn before switching writers. | Match decisions, reasons, abstentions, ordered slots and budget changes on golden, held-out and adversarial cases. The shadow has no writer lease, model access or actuator. |
| 4 · First live obligation | Opt in one class of new local review requests. Keep Nectere’s transaction, outbox, authorization and receipt lookup. Thread stable request and operation identities through the executor. | Interrupt intake, commit, send and receipt persistence. Recover without double spending, duplicate receiver changes, dropped duties or stale writes. Demonstrate rollback with an uncertain operation still open. |
| 5 · Reactive delivery | Adapt Eventum’s [campaign triggers](https://github.com/WillBeebe/eventum/tree/main/trigger) to review and provenance work. Give each scope a durable cursor. Retain a bounded reconciliation path for missed wakes. | Drop, duplicate and reorder notifications. Restart with a backlog. Match the old sweep’s final state, account for every fact and measure idle work before retiring redundant sweeps. |
| 6 · Revisable knowledge | Connect Vestigium rechecks to Memoria’s nested watcher and Cogitamus lesson lineage. Attach source pins to decisions. Keep Memoria’s root module dependency-free. | Revoke or correct one source while a view loads. Only dependent views and lessons become unavailable. Rebuild from verified outcomes and prove the unrelated branch and historical decisions are unchanged. |
| 7 · Independent host | Run an Ada commitment through the same graph interface, with its own storage and permissions. Preserve Ada’s budget veto and Nectere’s runtime veto on shared work. | Exercise missed wakes, restart, revocation and budget exhaustion. Neither host can waive the other’s refusal. No Nectere imports or domain branches enter Mater. |

### SDK and package boundaries

The **Mater SDK** is the small public Go API for building graphs, binding typed reducers and embedding the runner. The **Nectere SDK** is the separate protocol for host capabilities and external helpers. A third-party helper needs neither the host implementation nor direct access to the kernel’s storage.

Start the Nectere SDK split alongside phase 1. Extract the NDJSON v1 types and client contract from `exthelper`, keep a forwarding adapter for existing clients, and isolate real helper compatibility tests in `integration/extcompat`. Separate the Fides gate dependency before removing the extension repository’s need for the host module. Keep issuance, revocation, execution and verification in the host. Check existing signed helpers against the new host and new helpers against the previous compatible host. Remove the host’s dependency on extension implementations before live promotion.

### Qualification and rollback

Use [the candidate profile](qualification/candidate-spec.json) to track this work independently of the historical [qualification record](QUALIFICATION.md). Add the planned packages as they land. Extend the [Fari architecture rules](cmd/farisite/archpolicy/archpolicy.fari) and Mater’s dependency tests to reject imports from the pure kernel into hosts, providers, storage drivers or the compiler. Check module, binary, test and runtime relationships separately.

Extend the candidate tool to produce a reproducible workspace lock, an impact report and an ordered upgrade plan. For a proposed Mater change, show the exact consumers, which evidence would expire and which replay suites must run. Test this by changing one policy pin in a temporary profile. The report must select all affected consumers and leave an independent branch alone. Keep historical pins immutable.

For each release candidate, record the exact source revisions, resolved module versions, graph and policy digests, schema versions, authority owners, replay results and evidence expiry. Compare the actual module pins with the sibling revisions under test. A partial profile is useful for development. Missing required checkouts, skipped dependency expansion, stale evidence or unexplained differences block promotion. Keep the [independent operator pilot](qualification/PILOT.md) separate from local simulations.

Promote per scope with one persisted execution owner. Stop on any unauthorized send, duplicate effect, missing accepted request, stale publication, budget violation or divergent decision. Compare p95 pass time, allocations, wake counts and idle work against the frozen baseline before expanding. To roll back, close admission, fence the new writer, preserve existing receipts and reservations, and reconcile in-flight requests under their original bindings. Route fresh requests back only after verifying exclusive ownership.

### Current Mater integrations

| Project | Tier | Role in the distributed cognitive architecture | Where to see it |
| --- | --- | --- | --- |
| [Mater](https://github.com/WillBeebe/mater) | **Core** | The core uses the Go standard library. The optional checkpoint adapter uses an injected `pgwire/cas` store. Current primitives include bounded `Projection` and `Obligation` scopes, `effect.Recover` and `ShadowRecorder`, `BudgetLedger` snapshot/restore, `ClassifyCheckpointRepair` 4-way checkpoint repair, coalescing `activity.Loop`, generic `projection.View[I,O]`, rebuildable `memory`, and the 53-check `contracttest` suite. | [mater/README](https://github.com/WillBeebe/mater/blob/main/README.md) · [Integration guide](https://github.com/WillBeebe/mater/blob/main/INTEGRATION.md) |
| [Ada](https://github.com/WillBeebe/ada) | **Core** | Catena's runnable Mater host (`v0.2.0`) combining `mater/projection.View[I,O]`, pinned [Memoria/mater](https://github.com/WillBeebe/memoria/tree/main/mater) room views, rebuildable `mater/memory.FileStore` generations, a durable `BudgetLedger` obligation host, and live Eventum (`reviewwatch`) and Nectere (`turnloopapi`) adapters. | [ada/README](https://github.com/WillBeebe/ada/blob/main/README.md) · [Local runs](https://github.com/WillBeebe/ada#run-locally) |

- **Shared Mater base across Catena:** [Nectere](https://github.com/WillBeebe/nectere) wires `MaterRecoveryAdapter` into `turnloop/bootstrap`, runs `eventum_reconciler` and `metricmemory` root recovery on `mater/activity.Loop`, exposes `turnloopapi` for Ada, and delegates `runtime/taskpoll` policy to `mater/taskpoll`. [Eventum](https://github.com/WillBeebe/eventum) routes `internal/dispatch` and `reviewwatch` intent recovery through `mater/effect.Recover` and Vestigium/generic apply recovery through `mater.ClassifyCheckpointRepair`. [Nexum](https://github.com/WillBeebe/nexum) unifies `adapter/effect.go` with `mater/effect` and `contracttest.Recovery`, while [Memoria](https://github.com/WillBeebe/memoria) backs `memoria/mater` watcher projections with `mater/projection.View`.

### How the core works together

- **Choosing a worker.** Fides can show whether a worker has delivered similar work and where reviewers disagreed. Its coverage depends on the records available. The operator still decides whether to offer work. Fabrica checks whether the host can reserve the resources.
- **Sharing cognition and memory safely.** Cogitamus transfers routing and query policies via signed Fari lessons without mutating model weights, while Memoria serves versioned predictive snapshots strictly under the advisory invariant — neither can grant authority or bypass Nexum verification.
- **Rechecking a measurement.** The joint check for `nectere-extensions/concordia`, Vestigium, and Eventum starts with two studies. Correct one lab’s signed summary in the first study. Only the affected aggregate and its dependent conclusions should need a fresh calculation. The second study should stay current.
- **Recovering a delivery.** In the [two-host checks](#two-host-checks), `nexum/v3/portus` resumes an interrupted transfer and verifies the approved digest before publishing. Nectere (`dag-ctl export --html`) renders the verified reports together so the operator can inspect the recovery offline. Keep the signed evidence for independent verification.

### Restart and dispatch recovery in Nectere

Nectere owns daemon restart reconciliation, coordinator wakes and transport re-attachment above Nexum's durable stores. A failed or interrupted remote dispatch must record a non-self-authored hazard that wakes the coordinator and blocks parking until read, while leaving any uncertain lease held for reconciliation rather than retrying blindly.

The recovery check restarts the daemon while a remote dispatch is in flight, while a local worker holds an active lease and while the Comlink endpoint is temporarily unreachable. Confirm that the coordinator is woken for failed or interrupted dispatches, an unreachable Comlink endpoint retries in the background with bounded backoff without retrying permanent configuration errors, and idle or held swarms stay quiet across restarts.

## Experiments

| Project | Local workflow | Next acceptance check |
| --- | --- | --- |
| [Vitrum](https://github.com/WillBeebe/vitrum) | Compile bare-glass macOS WebKit viewport menus and navigation state from checked Fari 4 via `faric swift`. | Regenerate with `make fari-check`, pass `make test`, and build a signed `Vitrum.app` with zero Python. |
| [Modus](https://github.com/WillBeebe/modus) | Compile macOS menu bar external display mode presets, thermal rules, and `NSMenu` from checked Fari 4 via `faric swift`. | Regenerate with `make fari-check`, pass `make test`, and build a signed `Modus.app` with zero Python. |

### Speculum workspace checkpoints

`speculum/conspectus` (folded into [Speculum](https://github.com/WillBeebe/speculum) under its zero-`os/exec` core invariant) provides **Core** workspace-checkpoint evidence. A reviewer can ask which files changed between two observations of a leased worker’s workspace. Nectere supplies the task identity, grant digest and any Fabrica reservation. The observer signs checkpoints before and after the worker runs. The reviewer checks the handoff offline against a public key and history head retained independently.

Run the local verification suite from the Speculum checkout:

```sh
go test -race ./conspectus/...
```

A changed byte range can include unchanged bytes between two edits. A grant records permission. Neither the grant nor the checkpoints establish that a worker read a file, made every intervening edit or caused a defect. The worker sandbox remains responsible for enforcing access.

**Verification drill.** Run the same task on two independently operated hosts with one permitted input and one writable output. Verify the signed handoff and compare the reported range with the saved file bytes. Repeat with a different grant, a missing checkpoint and a stale history head. The reviewer must withhold acceptance in each altered case. Record the evidence and the review decision.

### Speculum regression replay

`speculum/regression` (folded into [Speculum](https://github.com/WillBeebe/speculum) with a generic `regression.Runner` interface and zero `os/exec` core dependencies) verifies signed behavioral counterexample claims and replays them with an independent key. In the canonical calendar example, converting a March 1 timestamp to UTC first can produce February 29 even when two builds match byte for byte; a reviewer signs a second observation and consumers verify both signatures and replay the suite locally. Missing observations or disagreement block the gate.

Run the regression verifier suite from the Speculum checkout:

```sh
go test -race ./regression/...
```

End-to-end cooperation drills pair `nexum/v3/portus` (resumable proof transfers), `Fides` (recording disclosed deliveries including refuted claims), `nectere-extensions/concordia` (weighted multi-site cohort summaries), and `Vestigium` + `Eventum` (selective rechecks of affected conclusions). Approval always requires the full agreed suite.

## How projects change tiers

To propose a move from Experiments to Core, link a repeatable workflow, show which decision or architectural capability it improves, and document its limits. A Core component has an ongoing responsibility across the Catena distributed cognitive architecture: document which workflows depend on it, what happens when it fails, and how operators verify recovery.

## Core integrations

- **`comlink/forum` in Nectere.** [Filter live peers](https://github.com/WillBeebe/nectere/blob/main/docs/COOPERATION_CLI.md#find-available-peers) using signed listings (`AdvisoryOnly=true`), trusted issuers, local permissions and live availability. The operator maps each discovered peer to one full Comlink number. Discovery cannot place a call or start work.
- **Posta in Nectere (in pilot).** [Leave a sealed invitation](https://github.com/WillBeebe/nectere/blob/main/docs/POSTA.md) for an approved contact who is offline. The recipient opens it and decides. If Posta is off or fails, local Nectere work is unaffected and senders keep their mail queued. Working today: invitations, replies, and file or restricted SSH delivery. Planned: connecting reproduction, study, compute and live-call follow-ups to the daemon.
- **Independent appeals in Nexum.** [Open an appeal](https://github.com/WillBeebe/nexum/blob/main/docs/APPEALS.md) over an independently pinned handoff. Nexum excludes original participants from the panel and resolver, binds the case to a signed Accord, retains minority rationales and authorizes only the winning disposition. The original handoff remains unchanged.

## Verify a required method

A coordinator can commit a task to an evidence-producing method before leasing it. Each pin below is independent of the worker's submission. Build `pins` of type `nex.TaskHandoffV3Pins` from independently trusted inputs. Verify the exact acceptance criteria and approved policy digest.

| Required method | Method hash | Evidence slot |
| --- | --- | --- |
| Speculum witness reproduction | `nex.Hash([2]string{"nectere/testis-speculum/v1", policyDigest})` | `reproduction` |
| Concordia weighted aggregate (`nectere-extensions/concordia`) | `nex.Hash([2]string{"nectere/concordia/v1", policyDigest})` | `aggregation` |

The task acceptance hash is `nex.Hash([4]string{"nex/required-method/v1", nex.Hash(criteria), methodHash, slot})`. A signed work manifest must name the method and return the evidence as a named artifact. Ordinary tasks retain their existing acceptance hash.

```go
err := nex.VerifyRequiredMethod(handoff, pins,
    nex.Hash(criteria), methodHash, slot, proofReader)
```

This offline check replays the accepted handoff and verifies that the supplied proof bytes match the signed return. The caller still needs a verifier for the method's semantics. [Nectere](https://github.com/WillBeebe/nectere/blob/main/docs/COOPERATION_CLI.md) checks the signed replies and both build files or recomputes the aggregate from signed summaries. It enforces those checks at submission and acceptance. An offline HTML report exported via `dag-ctl export --html` is a local read-only summary of a settlement. Use the signed handoff and independent pins when relying on the result.

Nectere also accepts an approved `speculum/regression` claim digest in `counterexample_sha256`. At submission and acceptance it verifies the signatures, replays the configured suite through `regression.Runner`, and derives the verdict. Only `no_counterexample_in_suite` passes. A worker can separately prove delivery of a confirmed failure through Nexum’s `counterexample` slot. That finding still blocks approval of the candidate.

## Two-host checks

A two-host rehearsal used macOS on Arm and Linux on x86-64. Both hosts built the same 2,753,256-byte executable with Go 1.27.4 and signed their results locally. One administrator controlled both hosts.

| Tool | Observed result |
| --- | --- |
| Speculum (`witness`) | Verified both files, located a one-byte difference in a separate signed test and rejected replay against 32 other requests. Both hosts rejected the old request after adopting a new witness identity. |
| Nexum (`portus`) | Resumed over an SSH range reader after five short reads and two receiver exits. The last process fetched only the remaining 918,248 bytes. Rejected corrupted data in transit and on disk. One of 12 competing receivers published the file and 32 later deliveries left it unchanged. |

The next pilot needs two owners who independently confirm and retain fingerprints for the paired identities, source file and recipe. Each owner should review the inputs locally and exchange only the agreed evidence.

## Release checks

### Catena 1.0.1 qualification

[Catena 1.0.1](QUALIFICATION.md) keeps [Fari 5.0.0](https://github.com/WillBeebe/fari/releases/tag/v5.0.0) and updates the runtime to [Nectere 2.0.0](https://github.com/WillBeebe/nectere/releases/tag/v2.0.0). The [Memoria revision](https://github.com/WillBeebe/memoria/commit/8b7bb89025312c98530e760b6061e02941fa638e) follows Nectere’s Go dependency so that the evidence for all 187 lessons matches the source under test. The [native package checks](.github/workflows/published-packages.yml) use the published v2 archives. Apple signing remains deferred.

The [Catena 1.0.0 rehearsal](https://github.com/WillBeebe/catena/blob/v1.0.0/QUALIFICATION.md) covered a two-host handoff with synthetic evidence under one administrator. The [independent operator pilot](qualification/PILOT.md) remains outstanding. It requires two owners who independently retain the updated inputs and can each decline a request.

### Prior release evidence

The [release runner](https://github.com/WillBeebe/nexum/blob/main/scripts/release/README.md) checks whether a proposed Nexum revision still works with Comlink and Nectere. For [Nexum v3.4.0](https://github.com/WillBeebe/nexum/tree/v3.4.0), Fabrica modeled the work before it ran. Speculum verified paired builds of `nex`, `comlink` and `dag-ctl` against their source revisions, recipes and signing keys. Vestigium checked which conclusions would become stale after a change to Nexum. Current release checks export the consolidated HTML audit summary directly via `dag-ctl export --html` (replacing standalone `legatus`).

The two builds had separate caches and signing keys on the same machine. A second operator with independently retained pins is the next step. [Run the checks locally](https://github.com/WillBeebe/nexum/blob/main/scripts/release/README.md) before publishing a candidate.

### Shared Mater and Ada cross-repo checks

Run offline cross-repo verification of Mater, Ada, and downstream integration consumers (`nexum/adapter`, `eventum`, `memoria/mater` + `memoria/bank`, and `nectere` Mater + `runtime` suites) via [qualification/verify.sh](qualification/verify.sh) (`mater` mode) or direct `make verify`:

```sh
bash qualification/verify.sh "$REPOS" "$work/mater" mater
make -C "$REPOS/mater" verify
make -C "$REPOS/ada" verify
```

`mater` mode uses only sibling source trees and pure shell/Go tooling (no Python) with `GOWORK=off GOPROXY=off`, checking Mater’s dependency allowlist, all 53 `contracttest` checks in `mater` and `ada`, live Eventum/Nectere adapter recovery tests, and `-race` consumer suites.

## Project milestones and acceptance checks

| Project | Milestone | Acceptance check |
| --- | --- | --- |
| Speculum | Reproduce a Nexum release with both downstream modules on independent Nectere workers, with two independent owners approving inputs and signing locally. | Record a matching build, a divergent build and an unavailable worker separately; verify each owner's locally retained fingerprints and confirm one owner can decline without the other accepting work on their behalf. |
| Fides | Verify a worker’s disclosed history with a second operator. | Check that the same pinned history preserves dissent. Omit one attested handoff and require verification to fail for that scope. |
| Posta | Complete the [two-owner pilot](qualification/POSTA_PILOT.md) with published releases. A local rehearsal passes; the pilot has not been done. | Each owner refuses one invitation. Cover an offline period, a changed key, a revoked key, a provider restart and a failed verification. Both owners publish matching records. |
| Fabrica | Recover a contested accelerator reservation after a provider restart. | Have two workers compete for one slot. Drop the grant reply and restart the provider. Confirm only the current reservation can start and capacity returns exactly once. |
| Nexum (`portus` & `pactum`) | Recover an approved delivery across hosts after a restart and negotiate bilateral policies once per Comlink circuit. | Resume from the last saved byte, reject changed content, enforce `pactum` approval on remote dispatch before slot acquisition, and leave any existing destination untouched. |
| Vestigium | Import a verified Nexum handoff with task and result pins. Schedule rechecks in dependency order. | Change one input in a three-step build. Recheck only affected claims and reject stale answers to newer changes. |
| Eventum | Coordinate independent graphs and selective Vestigium maintenance from one local SQLite WAL authority (`C01`–`C15`), with M4 two-peer federation (`C16`) gated opt-in. | Pass all 6 golden scenarios (`join`, `moving-input`, `expiry`, `revocation`, `after-write`, `guard`), OS `SIGKILL` crash boundaries, and `1..LatestSeq` isolated prefix replay with zero unauthorized writes. |
| Nectere (`dag-ctl export`) | Render verified Nectere, Nexum, and Comlink reports in a self-contained read-only offline HTML view. | Export with `dag-ctl export --html`, verify zero external asset requests, and detect expired actions or changes between inspection and approval. |
| Concordia (`nectere-extensions/concordia`) | Compare study definitions before combining summaries from separate sites as an opt-in Nectere extension. | Test unequal cohorts, missing participants and withdrawal. Assess repeated queries and minimum cohort sizes before using sensitive data. |
| Mater | Compose bounded scopes through the [declarative execution kernel](#mater-declarative-execution-kernel). Keep the pure packages stdlib-only and preserve the current Go API. | Pass `make verify` (`check-deps`, `go vet`, `-race`), all 53 `contracttest` checks, the two-review correction and restart proof, and the downstream race suites. |
| Ada | Run `Projection` views, rebuildable `FileStore` memory, durable `Obligation` scopes, and live SQLite WAL + HTTP adapters for Eventum and Nectere locally on `v0.2.0` (`github.com/WillBeebe/ada`). | Pass `make verify` (`go vet`, `-race -shuffle=on`), all 53 `contracttest` checks, live crash-recovery drills, and failing-closed `Total` ceiling checks on store reopen. |

## Repository split: `catena-labs` and `catena-docs`

Standalone research labs, experiments, large study outputs/datasets, and archived long-form documentation have been migrated out of the active leaf code repositories into dedicated [catena-labs](https://github.com/WillBeebe/catena-labs) and [catena-docs](https://github.com/WillBeebe/catena-docs) repositories (~79.9 MiB across 866 files moved) so core Catena codebases stay lightweight:

- **[catena-labs](https://github.com/WillBeebe/catena-labs):** `cogitamus/{resilience,ada,living}` (~75.2 MiB, preserving the Pkg 13 `live-cpu-llm-gate` `hold_gate` guardrails and standalone `go.mod` with zero local `replace` directives) and `nectere/{resilience,shared-prediction,inline-inquiry,agy-compact,context-elasticity}` (~1.16 MiB).
- **[catena-docs](https://github.com/WillBeebe/catena-docs):** `cogitamus/resilient-intelligence/`, archived `nectere/` plans and `fari-decisions` logs (`fari-decisions.md`, `fari-decisions/`, `plans/outcome/`, archived `plans/*.md`, `context-elasticity.md`, `crossover.md`, `graph-planning-shadow.md`; ~3.28 MiB), `fari/` historical phase plans/runs (`phase5`–`phase11`, `plan.md`, and archived study notes), `nexum/{ECOSYSTEM_ROADMAP.md,wire-contract.md}`, `comlink/{ADDRESS_BOOK.md,BETA_RELEASE.md}`, and `memoria/experiments.md`.
- **Retained in leaf repositories:** Core-imported and transitively imported `cogitamus/lab` packages (`check`, `curiosity`, `forgetting`, `intervention`, `investigation`, `recursive`, `skepticism`, `trust`, `uncertainty`, `verification`, `discovery`, `invention`, `structure`, `shared`, `calibration`), `lab/check` & `site/` SHA-256 evidence (`lessons`, `patch`, `wire`, `probe`), CI-pinned suites (`base`, `curriculum`, `metalearn`, `talk`, `revision`), `human`, `vinyl` (imported by `catena-labs/cogitamus/resilience` and `memoria/cogito/run.sh`), `compiler`/`async`/`synthesis`; `nectere/experiments/{latent-coordination,consilium,ember-library,stream-window,latent-rung2}` (referenced by Go tests, `internal/` imports, `Makefile` `faricss`, `sitebuild`, or `memoria/lessons/records.json`); `fari/training/` (72 KiB quarantined legacy archive); and active CI-pinned, release-bundled, or site/README-linked `docs/`.
- **Pending / excluded:** `eventum/docs` is deferred until the in-flight Eventumd swarm completes. `origin-comlink/docs` remains in private `WillBeebe/origin-comlink` because `catena-docs` is public.

## Pre-release Cogitamus difficulty retrain

Before cutting every new Nectere release, retrain `internal/cogitamus/difficulty/difficulty_v1.f32` against the latest settled `run_history.db` (and `routing-observations-v1.json`, if present) using the deterministic pure-Go trainer (`go run ./internal/cogitamus/cmd/train-difficulty`), verify `TrainReport` metrics, `<100 µs` inference, and `internal/schema/...` hygiene, and commit the refreshed `<1 MiB` weights with the release so task-difficulty predictions stay calibrated on real Catena runs.

## Held research gate: `live-cpu-llm-gate`

Per the Cogitamus Pkg 13 Ship Accord (`gate-prereg-freeze-v3`), keep `live-cpu-llm-gate` on **`hold_gate`** (zero live calls) until a **second, independent non-local-GGUF provider failure domain** is wired and reachable alongside the local Qwen3 endpoints (which currently collide on a single `local-gguf` failure domain). Do not fund the sealed `N=128` (`≤79,360` calls, Bonferroni `α=0.01`) confirmation run or claim live LLM resilience gains before that second failure domain passes pre-flight probing.

## Shared demo report

Individual companion demos (`Speculum`, `Vestigium`, `Fabrica`, `Eventum`, and the `nectere-extensions/concordia` extension) emit a shared `agent-report/v1` JSON report format for synthetic inputs, which `dag-ctl export --html` renders into one read-only offline inspection view.

Run an individual demo with `go run ./cmd/<project> demo` from its repository root. Standard output contains one JSON object. Diagnostics go to standard error.

```json
{
  "schema": "agent-report/v1",
  "project": "speculum",
  "status": "ok",
  "summary": "Two example builds match.",
  "result": {"match": true}
}
```

The project is the lowercase repository name. Status is one of `ok`, `attention` or `error`. The summary is a nonempty sentence and the result is a project-specific object. Exclude secrets, raw call text and personal data from reports. A dashboard can present this data, but a status field cannot authorize a task or authenticate a claim. Consumers must verify evidence separately.
