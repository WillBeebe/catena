# What counts as a result

Read the [runbook](README.md) and take one [order](BOARD.md). These are proposed interfaces for tonight's rehearsal. Reuse existing formats and IDs wherever possible. Keep this packet immutable during the run. Put changing results in the run's artifact store.

## Source and authority

- The handoff commit identifies this packet. [pins.txt](pins.txt) fixes original source objects under `WillBeebe`. An implementation base is a clean tree assembled from that pin and reviewed prerequisite changes. Record all three. A trigger, a decision, a logical operation, a receiver key, a delivery attempt and a review verdict each have their own identity.
- Product owners retain authority. Mater computes from bytes. Hosts own durable intake, permission checks, budgets, dispatch and recovery. A reviewer can decline. A verdict cannot widen scope. Keep production writers, release history, model routing, rollout flags, credentials and deployed sites untouched. Rollback stops new admissions, drains assigned work on the compatible generation and preserves unresolved holds. Never clear ownership records to make a test pass.
- Keep `mater`, `eventum`, `vestigium`, `cogitamus` and `speculum/regression` on the data plane. Add no host syscalls, container control, service plumbing or secret scanners there. Local Elora Mothers own raw discovery, untrusted execution and red-green verification through `catena-runner` and `catena-workgraph verify-go`. For that work only clean `catena/evidence-bundle/v1` leaves the fleet. Use `catena-mothers models` for allowlisted roles. Cloud agents consume sanitized evidence, write pure Go and Fari changes, and review contracts.
- The default run uses trusted synthetic fixtures and scripted model responses. Keep trial data, grants, databases, state directories, queues and training artifacts separate from production and other trials. No live model study, provider purchases, private-data export, external publication, tags, deployments or destructive cleanup. Use Ada first for any independently authorized hosted evaluation. Keep `live-cpu-llm-gate` held.

## The case to prove

CASE owns only public, synthetic inputs. ORACLE writes independent expectations without reading implementation output. Freeze the case digest and allowed observation variants before collection. Do not feed expected actions, branch lists or settlements to the host. Use a fixed clock and bounded local receivers. Repeat in a fresh process for durable recovery. A test overlay or in-memory exception is a separate observation.

| Step | Input or interruption | Required independent observation |
|---|---|---|
| A | Reproducible builds, release depends on civil date, capacity is independent | Both build digests agree. Capacity has its own current support. |
| B | A regression witness for March 1 just after local midnight | The behavioral conclusion and release recommendation become ineligible. Build and capacity remain current. Stale advice is unreadable even if the wake is lost. |
| C | Approve revision 17 for one eligible local verification | One immutable assignment, one decision, one supported slot, one native outbox mapping and one hold. A current denial must prevent delivery. |
| D | Receiver accepts, reply lost, restart without another wake | One durable receiver acceptance. Lookup by original key. The unresolved duty blocks competing work and retains funds. Transport success alone grants no verdict. |
| E | Input becomes revision 18 before releasing the proof for 17 | Verify and settle 17 once. No release of 18. A duplicate receipt is inert. A conflicting receipt is held for review. |
| F | Commit a verified result, stop before wake acknowledgment, restart again | Same owner retries only the acknowledgment. A new owner revalidates first. One receiver mutation across both restarts. |
| G | Operator declines revision 18 | No new send. Show the remaining obligation, unavailable advice and unchanged sibling in the offline export. |

Also interrupt independently after assignment before decision and after commit before delivery. In D keep the receipt unavailable until E even after lookup. Allow lookup to return unknown. Record a positive lookup on a separate replay. Require positive evidence before a retry, including absent prior execution, exclusion of delayed execution, durable deduplication and renewed authority. Distinguish receiving a request, verifying its outcome and accepting the business result.

## Shared observations

**OBS03 → OBS04, POL03 and STUDY03.** In bounded private storage keep the pre-evaluation snapshot, trigger and attempt including rebase, policy and implementation pins, source versions, effective clock, role, prior context and cache, provider and callback results, advice and fallback state. Keep the raw and normalized proposals, challenge, sorted final batch, durable decision reference and commit status separate. Treat all output fields as comparison targets. Passing a recorded decision back to the candidate invalidates the comparison. Never invent missing historical inputs.

Predeclare a nonempty supported single-pass cohort including ordinary bootstrap and the unchanged default evaluator wrapper. Record reasoning-only separately. Reconcile asynchronously after drain against authoritative committed rows, even if the callback was lost. Count all attempts and rebases separately. For each final committed decision assign exactly one bucket.

```text
committed = matched + divergent + unsupported + dropped + failed + unaccounted
```

Count a queue drop only when attributable. Otherwise report an unaccounted decision and the separate aggregate drop counter. A proposal-only match cannot cover a final challenge. Dispatch stays disabled unless the entire declared cohort matches with no gaps, no additional model or probe calls, no authority changes and no observer effects. Report deliberately forced failures and other unsupported cohorts outside that success count. Keep the observer permanently sender-free.

**K01 → RUN03 and ADA02.** Source identity includes input ID, lineage, revision, status and content digest when available. Persist support against the committed guard and immutable program generation. An identical payload with a changed lineage can invalidate a decision. Compare the original support, current eligibility and receiver state independently.

**ORACLE → collectors and reviewers.** Keep the trace deterministic, bounded and versioned. A header identifies run, scope, case, variant, fixture digest, program/profile pins and limits. Each event records host-local ordinal, durable sequence when present, stage, native references, source generation, attempt, disposition, reason, support, evidence reference, hold and cost deltas, receiver and acknowledgment counts as applicable. Distinguish unobserved from observed zero. Record a causal link before ordering events across hosts. Use opaque synthetic references or approved digests. No raw host content in a report.

Check each prefix and all terminal obligations. Reject duplicate receiver mutation, stale support used transiently, double debit later repaired, dropped obligation, source mismatch, missing case, missing end and impossible ordering. Report the first divergent event and invariant. Only the independent expectation can mark a capability inapplicable. Keep the reference host's file-specific H08 tests local.

**POL01 → POL03.** At 0%, 1% and 2% remaining with a 5% tight threshold, quota available, positive fitting demand and openings, no helper, contraction, cordon or pressure, only 1% should move from tight to exhausted. Require the resource classification to change from `act_fit` to `blocked_budget` there. Separately remove `completion_unknown` from the degraded filter. Exactly one of 512 vectors changes, with only that bit true. The current completion reducer cannot produce that vector. Require zero changed host decisions from this mutation. Record changes to actions independently of reasons and pin-derived identities. These are isolated one-turn comparisons. Later recorded inputs cannot predict the trajectory after divergence.

**STUDY01 → STUDY04.** Score final false claims and verified completions per assigned task. Separate observation agreement from task correctness. Run the synthetic control where every comparison matches and the claimed solution fails. For any such case ask which information available at that turn might have justified review. Count delays to correct work on separate examples. Keep all held-out decisions sealed until the protocol permits opening. No result from synthetic runs is a claim of model performance.

## Verification and release boundaries

Run each card from its named repository or nested module. The card's test names include tests the worker must add. Record exact selectors, test and subtest counts, skips, failures and environment. A package exit of zero with no intended tests executed is a gap. Run the same command on the clean base where meaningful. A pre-existing failure needs its own witness and scope. Never weaken an assertion to clear the queue.

1. **Published baseline.** Use `GOWORK=off` and `-mod=readonly` for Go commands. Check nested modules separately. Record `go version`, `go env GOWORK`, `go list -m -json` and actual resolved dependencies. Use the pinned Fari toolchain, including separate compiler and wire module identities. Keep old generated outputs as observed baselines when provenance is unknown.
2. **Staged integration.** For unpublished provider changes use a disposable, outside-repo, use-only `probe.work` with exact prerequisite checkouts. Run the affected suites using its absolute `GOWORK`. Keep temporary-directory helpers isolated as specified by [release waves](../../qualification/RELEASE_WAVES.md). No committed replacements. Attach provider contract tests and distinguish staging passes from published compatibility.
3. **Clean independent rerun.** Apply reviewed changes to the locked base in dependency order. Run the same required commands again plus `go test -mod=readonly -race -count=1 ./...` in affected modules where applicable. For Nectere include `./internal/turnloop/... ./turnloopapi/...` and `-p=1 ./cmd/dag-runner ./internal/swarm`. For changed Mater or Ada contracts use the repository verification targets. For the hub run the checks in [AGENTS.md](../../AGENTS.md). Report unrun checks. Keep the [performance profile](../../qualification/MATER_CEILINGS.md) and [two-owner pilot](../../qualification/PILOT.md) separate.

## Required handback

Use the existing signed report and witness flow. Keep the summary under 200 lines, large logs in approved storage and one small reproducible counterexample per distinct disagreement. The conductor hashes the exact finalized handback bytes after review. Include every field below, marking a field inapplicable with a reason. Give each downstream agent an immutable way to resolve its prerequisite handbacks.

```text
Run / packet commit / packet digest / order / generation / swarm
Target / original pin / actual base / result commit or read-only artifact digest
Accepted prerequisite IDs and handback digests / resolved module versions
Owned and changed paths / API or migration impact / rollback or drain steps
Input and oracle digests / commands, working directories, flags and exit status
Named tests executed, skipped and missing / baseline comparison
Expected observation / actual observation / negative control / first mismatch
Sanitized artifact refs and SHA-256 / performance and resource observations
Worker / independent witness identities / reviewed generation and report hash
Decision and reason / remaining holds / affected downstream orders
```

## Morning report

The conductor publishes a **private run artifact** at cutoff even if FINAL is blocked. Give separate rows for OBS04 coverage, RUN04 recovery, POL03 consequences, VIEW02 offline reproduction, JOIN cross-host coverage, STUDY04 synthetic scoring, optional STUDY05 authorization status, LAB05 relocation, DOC02 previews and any other accepted changes. For each record the pins, evidence link, pass/fail/held/unmeasured, unresolved risk, next action and owner. List every active or held order with its last checkpoint. Include zeroes only for measured counts. End with the exact answer to what is still owed and how the next shift can resume without repeating an effect.
