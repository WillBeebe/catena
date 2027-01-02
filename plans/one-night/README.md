# Catena overnight execution plan

**Revision 3 handoff · 2 January 2027 · proposed work**

By morning, a fresh operator should be able to open an offline record, identify a false conclusion, follow a single graph-selected review through two restarts, change a Fari rule and explain what is still owed. The operator can decline further work. Preserve the unchanged branch and existing defaults throughout.

**Start with [LOCK](orders/proof.md#lock-confirm-the-source-snapshot-and-issue-the-run-id). Then release up to [21 independent orders](BOARD.md#set-1--21-orders).** One conductor owns assignments across swarms. Each order has a primary repository, an implementation boundary, prerequisites, exclusive edit locks, a negative control, a check and a required handback.

[Dispatch board](BOARD.md) · [Acceptance and handbacks](contracts.md) · [Exact source revisions](pins.txt) · [Release policy](../../qualification/RELEASE_WAVES.md)

| Work | Orders | Morning decision |
|---|---:|---|
| Core | 20 | Can the graph reproduce a committed decision, safely own one local review and explain a rule change offline? |
| Parallel | 35 | Which improvements have independent evidence, even if the demo stops early? |
| Stretch | 8 | Which follow-ups fit after protecting integration and review capacity? |
| Gated | 1 | STUDY05 needs separate model, data, budget and timing authority. Keep it out of automatic dispatch. |

The 64 orders share 17 source pins. A pin can be a read-only dependency. The first 55 orders by priority form the default run. Time boxes below assume eight hours from launch. Record the actual cutoff at LOCK. Start each order when its own inputs are accepted. A slow optional track never holds the core.

## Give this to the conductor

Start in a clean checkout of the Catena commit containing this directory. Keep it available to every worker. Use Go 1.27 or later. The helper only reads the packet and a local state snapshot. It prints data and has no access to swarm management, model calls or Git writes.

```sh
set -eu
export GOWORK=off
umask 077
run_dir=$(mktemp -d)
printf 'Keep this run directory %s\n' "$run_dir"
git rev-parse HEAD > "$run_dir/handoff"
go test -mod=readonly ./plans/one-night
go build -mod=readonly -o "$run_dir/queue" ./plans/one-night
"$run_dir/queue" check
"$run_dir/queue" json > "$run_dir/orders.json"
"$run_dir/queue" init > "$run_dir/state"
"$run_dir/queue" -state "$run_dir/state" ready
"$run_dir/queue" -state "$run_dir/state" brief LOCK > "$run_dir/LOCK.md"
```

Use a persistent, access-controlled run directory for overnight recovery. The example uses a fresh temporary directory. Save its path outside the repo and copy the handbacks and state into the approved run store at every transition. For a restart, recover that snapshot and confirm live claims before issuing anything. Keep the original packet commit throughout.

**Assign LOCK to the conductor and a separate verifier.** Check the [pins](pins.txt) in the target checkouts. For a given repo use `git cat-file -e "$pin^{commit}"` and `git rev-parse HEAD`. Eventum uses 64-character Git object IDs. Record nested module paths separately. The pinned Nectere correction drill selects v2.10.0. A sibling probe uses different inputs. A missing optional checkout holds only its order and descendants.

**Pin the compiler in each job.** In the clean pinned Fari checkout build `go -C wire build -mod=readonly -o "$run_dir/faric" ./cmd/faric` with `GOWORK=off`. Export both `FARIC="$run_dir/faric"` and `PATH="$run_dir:$PATH"`. Record source revision, `go version -m "$FARIC"` and binary digest. A development build can report only `devel`. An older `faric` can lack `app`. Prove the actual generation path from Catena with `go test -count=1 ./cmd/farisite -run 'TestC01GeneratedOutputRegenerationWhenFaricAvailable|TestCandidateArchPolicyFariParityWhenFaricAvailable' -v`. Inspect both test outcomes for skips.

### Maintain one state snapshot

Only the conductor writes this file. Its first line, from `init`, binds the work orders, pins and contracts by digest. Keep one whitespace-separated row per claimed, held or accepted order. Omit unclaimed work. Replace rows on transitions, preserving old snapshots separately. Write a candidate alongside the current file, run `queue -state candidate check` and rename it into place. Avoid concurrent writers.

| Row shape | Meaning |
|---|---|
| `ID active SWARM-OR-CLAIM-REF` | Reserve locks before launch. Keep them through witness review and integration. |
| `ID held BLOCKER-REF` | Release only after the writer has stopped and relinquished paths. Store the unmet condition, owner and retry trigger. Remove the row when eligible to retry. |
| `ID accepted HANDBACK-SHA256` | The conductor verified the current generation, result revision, acceptance checks and required independent witnesses. Use the full lowercase digest of the finalized handback. |

The helper validates the shape of references and dependency closure. **The conductor verifies the evidence.** A digest alone grants no approval. For LOCK, once the verifier accepts, save the exact finalized bytes as `$run_dir/LOCK.handback`. The example replaces only LOCK's row after the reservation and review.

```sh
state="$run_dir/state"
queue="$run_dir/queue"
digest=$(shasum -a 256 "$run_dir/LOCK.handback" | cut -d' ' -f1)
awk '$1 != "LOCK"' "$state" > "$state.next"
printf 'LOCK accepted %s\n' "$digest" >> "$state.next"
"$queue" -state "$state.next" check
mv "$state.next" "$state"
"$queue" -state "$state" ready > "$run_dir/ready.tsv"
cat "$run_dir/ready.tsv"
```

The ready list is a deterministic compatible subset ordered by tier then ID. Fields are ID, repo, tier, comma-separated locks and title. Issue briefs from the same snapshot, mark the selected subset active in one validated update and only then launch. Discard unsent briefs at the next state change. For example, with LOCK accepted and no other claims, run `"$queue" -state "$state" brief OBS02`. To prepare a whole batch for review use this Bash loop.

```bash
batch=$(mktemp -d "$run_dir/batch.XXXXXX")
while IFS=$'\t' read -r id repo tier locks title; do
  "$queue" -state "$state" brief "$id" > "$batch/$id.md"
done < "$run_dir/ready.tsv"
```

Recompute `ready` after every acceptance or release. Use `-stretch` before both `ready` and `brief` only for surplus capacity. No flag enables the gated study. The full `json` export includes all tiers for planning. It is never a launch request. The board lists one possible schedule. For example, when OBS02 is accepted, start OBS03 even if CASE is still running.

### Worker assignment

Copy the following with the generated brief and attach the referenced handbacks. Reserve an isolated checkout for each independent writer. Share the verified base with its read-only reviewers. A worker can use smaller internal tasks within that order.

> Execute only the attached order from WillBeebe/catena at handoff commit `<SHA>` for run `<run>`. Your implementation base is `<repo>@<SHA>`, your writable paths are `<paths>` and your stop time is `<UTC>`. Read the packet's contracts and target repository instructions. Resolve and verify all upstream handbacks at `<run-store>`. Name any scope collision before editing. Run the negative control and the assigned checks. Return one reviewable result and the required handback. Stop on lost authority, unavailable prerequisites or unresolved evidence. Preserve a minimal reproduction and continue only independent work already assigned to you.

### Nectere coordination

Use the [manual planning flow](https://github.com/WillBeebe/nectere/blob/ba28802ab122dedd58374b2b212841061d64bc90/docs/first-swarm.md) for the first call on a fresh root. Use one order per swarm or group orders in the same repo under one coordinator. Start with `planner="manual"`, `guided_review=true`, `auto_dispatch=false` and `auto_settle=false`. Record each returned swarm ID. Keep existing stronger witness and placement requirements.

1. Enroll workers and independent read-only verifiers with `nex_worker_spawn`. Reserve review capacity before filling remaining seats. Start verifiers parked. A worker cannot review its own result. Keep ORACLE independent from host authors. Assign RUN04 and FINAL to fresh reviewers.
2. With `nex_task_create` use the lowercased ID as the task name, Build as purpose, Accept and Return as acceptance criteria, and pin actual enrolled witnesses. Give the implementation worker exact repo-relative `owned_paths`. Use `read_only` for evidence-only work. A logical lock such as `n-shadow` is never a path. In one swarm, use `depends_on` with accepted outcomes. Across swarms the conductor must resolve and supply reviewed artifacts before creation.
3. Claim only the intended task with `nex_task_claim`. Require `nex_work_report`, read the exact reported bytes with `nex_artifact_read`, and collect `nex_witness_review` before `nex_task_resolve`. Dissent reopens work on a new generation. Earlier approvals cannot cover changed bytes. Record missing capacity or missing independent witnesses as a hold.
4. Check `nex_swarm_status` and the native handoff before updating state. A reported task remains active until the result is integrated and rerun. Drain or explicitly park outstanding work at cutoff. Keep failed attempts and review history.

## Eight-hour run sheet

| Elapsed | Protect first | Work to overlap | Exit or fallback |
|---|---|---|---|
| 00:00–00:20 | LOCK confirms packet, clean trees, compiler and witnesses | Prepare isolated roots and artifact storage. Verify nested pins. | Missing optional targets are held. A missing core input gets an owner and retry trigger. |
| 00:20–02:00 | CASE, ORACLE, K01, OBS01, OBS02, RUN01, RUN02, WAKE01 | Start up to 13 other first-set orders. Favor STUDY01, API01, ADA01, PORT01, LAB01, DOC01 and FAR04. | Freeze the supported cohort, adverse cases and expected observations. If capacity shrinks, keep core authors and independent reviewers. |
| 02:00–03:30 | OBS03, OBS04, POL01, POL02, COR01 and VIEW01 | Prepare scoring and synthetic controls, host adapters, shared assets and study registrations. | Record real final-batch coverage. A gap blocks dispatch. Continue pure policy and receiver tests on synthetic inputs. |
| 03:30–05:30 | RUN03 and POL03 in separate integrated trees | Launch STUDY03 as soon as its test path is free. Run independent host checks, lab relocation, compiler comparison and approved previews. | Prove one selected action and both policy controls. Keep the real graph inert if prerequisites fail. |
| 05:30–06:30 | RUN04 interrupts and rolls back the same generation | Reproduce both hosts' results, reduce compiler differences and compare clean and selective builds. | Require durable readbacks. No new stretch work. Freeze candidate revisions and unreconciled holds. |
| 06:30–07:30 | VIEW02 assembles the reviewed branches and repeats the proof | JOIN, LAB05, DOC02 and study reports close independently. | Stop broad edits. Fix only integration failures with a regression witness and renewed review. |
| 07:30–08:00 | FINAL replays from clean inputs | DOC06 prepares the walkthrough. Conductor writes the [morning report](contracts.md#morning-report). | Drain assigned work, retain holds, record exact resume points. Time never substitutes for acceptance. |

### Core dependency map

```mermaid
flowchart LR
  LOCK --> CASE & ORACLE & K01 & OBS01 & OBS02 & RUN01 & RUN02 & WAKE01
  OBS02 --> OBS03
  OBS01 & OBS03 & ORACLE & CASE --> OBS04
  CASE --> POL01 --> POL02
  OBS04 & POL02 --> POL03
  OBS04 & K01 & RUN01 & RUN02 --> RUN03
  RUN03 & WAKE01 --> RUN04
  CASE --> COR01
  CASE & ORACLE --> VIEW01
  RUN04 & POL03 & COR01 & VIEW01 --> VIEW02
  VIEW02 --> FINAL
```

**Protect the two independent questions.** The observation score measures whether Mater reproduces committed decisions. The task score measures whether a worker's claim survives hidden acceptance. A perfectly matched turn can lead to a wrong answer. The default rehearsal exercises both scoring systems using synthetic controls. Only an independently authorized study can estimate real review benefit.

### Ownership and integration

The card's second line gives `repository | tier | needs | locks`. A lock protects an edit surface across swarms. Actual path leases are narrower. Claim all locks together. When a new shared file is needed, stop both conflicting writers, assign one owner, amend their path leases and record the order in the run log. Use the following boundaries even across independent worktrees.

| Shared surface | Integration owner and ordering |
|---|---|
| Nectere service and shadow | OBS01 owns bootstrap wiring and `swarm/turnloop.go`. OBS02 and OBS03 own evaluator capture and runtime recording. RUN01 owns recovery files. RUN02 owns receiver files. Join the reviewed results before RUN03. Keep observation incapable of sending. |
| Nectere policy and CLI | POL02 owns replay bindings. RUN03 owns obligation bindings. Integrate additive changes once, then rerun both suites. POL03 owns the CLI first. VIEW01 stays in the renderer until VIEW02 owns export. Keep performance and graph generation experiments on separate bases until parity. |
| Correction and evidence refresh | WAKE01 owns acknowledgment bridges. COR01 owns correction wiring. VIEW02 combines them. PORT02 runs a distinct evidence refresh test. Never count it as a second sender or an extra local review in RUN04. |
| Mater and Ada | K01 owns public kernel support. ORACLE owns the independent test package. ADA01 then ADA02 own persistence. ADA03 consumes the reviewed API01 contract via a sibling probe. |
| Integrator per repository | Own module files, generated indexes, shared build wiring and conflict resolution. Keep a separate integration ref per run. Apply accepted changes in dependency order. Rerun original checks on that exact result. Any new behavior reopens review. |

The Catena integrator stages the reviewed files before running `GOWORK=off go run -mod=readonly ./cmd/farisite manifest`. Its input comes from `git ls-files`, so checking before staging can miss new files. Inspect and stage only the intended `SOURCE_MANIFEST.json` changes, run `manifest -check` and repeat the hub checks on the assembled tree. Give the integrator exclusive ownership of this generated file.

A slot is available only when both an author and the required independent review capacity are available. If there are only four active writers, start OBS02, CASE, ORACLE and K01. Refill with OBS01, RUN01, RUN02 and WAKE01 as slots open. Prioritize OBS03 and OBS04 on readiness. Delay long optional work on `n-shadow` or `n-bootstrap` when it could strand a core author. Parallelize read-only fixture exploration and independent checks on pinned copies.

### Failure and resumption

- After one failed acceptance, keep the smallest reproducible case. Return dissent with the missing invariant, open a new generation for the owner and preserve the previous output. A second failure on the same invariant goes to the conductor for isolation. Keep unrelated work moving.
- On a changed accepted handback, pause descendants, record the invalidated digest and remove affected acceptances in reverse dependency order. Rebuild descendants on the new integrated base and obtain fresh reviews. The helper checks state consistency. It cannot detect a changed artifact behind a reference.
- On a crash or lease loss, stop the writer, reconcile actual receipts and native claims, then regenerate readiness. Never restart a sender just because a coordinator timed out. On delivery uncertainty, hold the original identity and budget.
- Preserve incomplete proof as an explicit result. If timing collapses, retain the nonempty observation proof, both policy controls, the crash schedules and the offline readout. Defer broad module work, new backends, site cutovers, deduplication and all release decisions.

## Work order files

[Baseline and independent proof](orders/proof.md) · [TurnLoop and recovery](orders/turns.md) · [Fari and replay](orders/policy.md) · [Host contracts](orders/hosts.md) · [Wake and evidence delivery](orders/delivery.md) · [Timeline and qualification](orders/timeline.md) · [Review study](orders/study.md) · [Docs and Labs](orders/garden.md) · [Service refinements](orders/extras.md)

Edit cards in `orders/` before freezing a new packet. Run `go run ./plans/one-night board > plans/one-night/BOARD.md` and `go test ./plans/one-night` from Catena. Restart with a new snapshot for a different packet digest. Never edit the board as a live status file.
