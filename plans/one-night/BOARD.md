# Dispatch board

Generated with `go run ./plans/one-night board`. Use [the conductor instructions](README.md) for live readiness. Each set assumes every earlier result was accepted. The Needs column alone gives hard prerequisites. Keep each listed lock exclusive through review. The final two sections are outside the default run.

## Set 0 · 1 order

| Order | Repository | Tier | Needs | Exclusive locks | Work |
|---|---|---|---|---|---|
| [LOCK](orders/proof.md#lock-confirm-the-source-snapshot-and-issue-the-run-id) | catena | core | — | source-lock | Confirm the source snapshot and issue the run ID |

## Set 1 · 21 orders

| Order | Repository | Tier | Needs | Exclusive locks | Work |
|---|---|---|---|---|---|
| [CASE](orders/proof.md#case-freeze-the-missing-day-inputs-and-fault-schedule) | catena | core | LOCK | case-inputs | Freeze the missing-day inputs and fault schedule |
| [K01](orders/proof.md#k01-expose-the-exact-support-of-a-prepared-decision) | mater | core | LOCK | m-kernel | Expose the exact support of a prepared decision |
| [OBS01](orders/turns.md#obs01-wire-observation-through-both-startup-paths) | nectere | core | LOCK | n-bootstrap, n-swarm | Wire observation through both startup paths |
| [OBS02](orders/turns.md#obs02-capture-the-evaluators-one-proposal) | nectere | core | LOCK | n-runtime, n-shadow | Capture the evaluator’s one proposal |
| [ORACLE](orders/proof.md#oracle-freeze-the-independent-verifier-and-reject-plausible-lies) | mater | core | LOCK | m-oracle | Freeze the independent verifier and reject plausible lies |
| [RUN01](orders/turns.md#run01-bound-recovery-and-serve-later-work) | nectere | core | LOCK | n-recovery | Bound recovery and serve later work |
| [RUN02](orders/turns.md#run02-persist-acceptance-at-the-receiver) | nectere | core | LOCK | n-receiver | Persist acceptance at the receiver |
| [WAKE01](orders/delivery.md#wake01-prove-acknowledgment-recovery-for-both-consumers) | nectere | core | LOCK | n-wake | Prove acknowledgment recovery for both consumers |
| [ADA01](orders/hosts.md#ada01-bind-the-program-when-ada-admits-a-request) | ada | parallel | LOCK | a-store | Bind the program when Ada admits a request |
| [API01](orders/hosts.md#api01-name-both-meanings-of-completion) | nectere | parallel | LOCK | n-api | Name both meanings of completion |
| [COM01](orders/extras.md#com01-cover-forum-in-local-verification) | comlink | parallel | LOCK | comlink-forum | Cover Forum in local verification |
| [COM02](orders/extras.md#com02-migrate-one-receiver-and-keep-old-clients-working) | comlink | parallel | LOCK | comlink-endpoint | Migrate one receiver and keep old clients working |
| [DOC01](orders/garden.md#doc01-share-only-the-identical-site-inputs) | catena-docs | parallel | LOCK | docs-assets | Share only the identical site inputs |
| [DOC03](orders/garden.md#doc03-distinguish-published-releases-from-qualified-pins) | catena-docs | parallel | LOCK | docs-guides, docs-versions | Distinguish published releases from qualified pins |
| [DOC04](orders/garden.md#doc04-export-maters-conformance-inventory) | mater | parallel | LOCK | mater-site | Export Mater's conformance inventory |
| [EVT01](orders/extras.md#evt01-compare-three-event-producers-on-identical-inputs) | catena | parallel | LOCK | event-compat | Compare three event producers on identical inputs |
| [FAR04](orders/policy.md#far04-extend-the-existing-compiler-hunt) | fari | parallel | LOCK | f-hunt | Extend the existing compiler hunt |
| [LAB01](orders/garden.md#lab01-verify-both-copies-of-continuum) | catena-labs | parallel | LOCK | labs-continuum | Verify both copies of Continuum |
| [LAB03](orders/garden.md#lab03-separate-cogitamus-registrations-from-presentation) | cogitamus | parallel | LOCK | cogitamus-register | Separate Cogitamus registrations from presentation |
| [PORT01](orders/delivery.md#port01-define-one-scoped-evidence-refresh) | eventum | parallel | LOCK | e-refresh | Define one scoped evidence refresh |
| [STUDY01](orders/study.md#study01-freeze-the-comparison-before-seeing-outcomes) | catena-labs | parallel | LOCK | study-protocol | Freeze the comparison before seeing outcomes |

## Set 2 · 14 orders

| Order | Repository | Tier | Needs | Exclusive locks | Work |
|---|---|---|---|---|---|
| [COR01](orders/delivery.md#cor01-withdraw-stale-advice-through-ordinary-startup) | nectere | core | CASE | n-correction | Withdraw stale advice through ordinary startup |
| [OBS03](orders/turns.md#obs03-reconcile-replay-records-with-durable-commits) | nectere | core | OBS02 | n-runtime | Reconcile replay records with durable commits |
| [POL01](orders/policy.md#pol01-freeze-two-policy-controls) | nectere | core | CASE | n-policy-controls | Freeze two policy controls |
| [VIEW01](orders/timeline.md#view01-render-the-offline-decision) | nectere | core | CASE, ORACLE | n-html | Render the offline decision |
| [ADA02](orders/hosts.md#ada02-bind-support-and-receiver-proof-to-one-operation) | ada | parallel | ADA01, K01 | a-store, a-dispatch | Bind support and receiver proof to one operation |
| [DOC02](orders/garden.md#doc02-reconcile-the-four-prepared-previews) | catena-docs | parallel | DOC01 | docs-previews | Reconcile the four prepared previews |
| [EV01](orders/hosts.md#ev01-observe-both-eventum-recovery-paths-separately) | eventum | parallel | CASE, ORACLE | e-supervisor | Observe both Eventum recovery paths separately |
| [HUB01](orders/timeline.md#hub01-separate-qualification-entry-points-from-site-building) | catena | parallel | LOCK | hub-cli, case-inputs | Separate qualification entry points from site building |
| [K02](orders/proof.md#k02-teach-the-proof-through-a-public-example) | mater | parallel | K01, ORACLE | m-examples | Teach the proof through a public example |
| [LAB02](orders/garden.md#lab02-register-the-nectere-studies-independently) | nectere | parallel | LAB01 | nectere-promotions | Register the Nectere studies independently |
| [PERF02](orders/turns.md#perf02-measure-decoding-and-writer-costs-separately) | nectere | parallel | LOCK | n-shadow | Measure decoding and writer costs separately |
| [PORT02](orders/delivery.md#port02-recover-an-approved-refresh-by-its-original-run) | nectere | parallel | PORT01, CASE | n-engine, n-recheck | Recover an approved refresh by its original run |
| [STUDY02](orders/study.md#study02-separate-eligible-tasks-by-family) | catena-labs | parallel | STUDY01 | study-eligibility | Separate eligible tasks by family |
| [STUDY04](orders/study.md#study04-score-claims-and-completions-independently) | catena-labs | parallel | STUDY01 | study-score | Score claims and completions independently |

## Set 3 · 4 orders

| Order | Repository | Tier | Needs | Exclusive locks | Work |
|---|---|---|---|---|---|
| [OBS04](orders/turns.md#obs04-prove-final-coverage-through-ordinary-startup) | nectere | core | OBS01, OBS03, ORACLE, CASE | n-bootstrap, n-runtime | Prove final coverage through ordinary startup |
| [POL02](orders/policy.md#pol02-recompute-dependent-decisions-in-isolation) | nectere | core | POL01 | n-shadow | Recompute dependent decisions in isolation |
| [ADA03](orders/hosts.md#ada03-dispatch-only-the-operation-authorized-by-both-sides) | ada | parallel | API01, ADA02 | a-adapters | Dispatch only the operation authorized by both sides |
| [LAB04](orders/garden.md#lab04-audit-all-three-owner-registers) | memoria | parallel | LAB02, LAB03 | memoria-lessons | Audit all three owner registers |

## Set 4 · 5 orders

| Order | Repository | Tier | Needs | Exclusive locks | Work |
|---|---|---|---|---|---|
| [POL03](orders/policy.md#pol03-explain-a-captured-turn-offline) | nectere | core | POL02, OBS04 | n-ctl, n-policy-replay | Explain a captured turn offline |
| [RUN03](orders/turns.md#run03-let-the-graph-select-one-local-review) | nectere | core | OBS04, K01, RUN01, RUN02 | n-bootstrap, n-runtime, n-shadow, n-swarm, n-recovery, n-receiver | Let the graph select one local review |
| [ADA04](orders/hosts.md#ada04-prove-recovery-against-the-receiver-and-ledger) | ada | parallel | ADA03, CASE, ORACLE | a-proof | Prove recovery against the receiver and ledger |
| [LAB05](orders/garden.md#lab05-rehearse-evidence-relocation-with-the-originals-absent) | memoria | parallel | LAB04 | memoria-lessons | Rehearse evidence relocation with the originals absent |
| [STUDY03](orders/study.md#study03-fork-one-draft-and-observe-all-three-endings) | nectere | parallel | STUDY04, OBS04 | study-fork | Fork one draft and observe all three endings |

## Set 5 · 4 orders

| Order | Repository | Tier | Needs | Exclusive locks | Work |
|---|---|---|---|---|---|
| [RUN04](orders/turns.md#run04-verify-interruption-and-rollback-independently) | nectere | core | RUN03, WAKE01 | n-bootstrap, n-wake | Verify interruption and rollback independently |
| [FAR01](orders/policy.md#far01-generate-the-whole-turn-graph) | nectere | parallel | POL02 | n-shadow | Generate the whole-turn graph |
| [FAR02](orders/policy.md#far02-separate-compiler-changes-from-rule-changes) | fari | parallel | POL03 | f-cli, f-diff | Separate compiler changes from rule changes |
| [HUB02](orders/timeline.md#hub02-check-selective-qualification-against-a-full-run) | catena | parallel | HUB01, COR01, POL03, PORT02 | hub-cli | Check selective qualification against a full run |

## Set 6 · 4 orders

| Order | Repository | Tier | Needs | Exclusive locks | Work |
|---|---|---|---|---|---|
| [VIEW02](orders/timeline.md#view02-rehearse-both-interruptions-on-the-integrated-build) | nectere | core | VIEW01, COR01, RUN04, POL03 | n-ctl, n-html, n-wake, n-correction | Rehearse both interruptions on the integrated build |
| [FAR03](orders/policy.md#far03-save-the-smallest-reproducing-case) | fari | parallel | FAR02 | f-cli, f-witness | Save the smallest reproducing case |
| [JOIN](orders/proof.md#join-compare-recovery-claims-across-real-hosts) | catena | parallel | RUN04, ADA04, EV01 | host-matrix | Compare recovery claims across real hosts |
| [PERF01](orders/turns.md#perf01-separate-turn-identity-from-reusable-facts) | nectere | parallel | OBS03 | n-shadow | Separate turn identity from reusable facts |

## Set 7 · 2 orders

| Order | Repository | Tier | Needs | Exclusive locks | Work |
|---|---|---|---|---|---|
| [FINAL](orders/timeline.md#final-have-a-fresh-operator-reproduce-the-core) | catena | core | VIEW02 | closeout | Have a fresh operator reproduce the core |
| [DOC06](orders/garden.md#doc06-explain-the-missing-day-from-checked-evidence) | catena-docs | parallel | VIEW02 | docs-guides, docs-walkthrough | Explain the missing day from checked evidence |

## Optional backlog

| Order | Repository | Tier | Needs | Exclusive locks | Work |
|---|---|---|---|---|---|
| [DOC05](orders/garden.md#doc05-stage-the-next-sites-behind-explicit-inputs) | catena-docs | stretch | DOC02, DOC04 | docs-migration | Stage the next sites behind explicit inputs |
| [FAR05](orders/policy.md#far05-link-one-shared-report-envelope) | fari | stretch | FAR02 | f-front, f-link | Link one shared report envelope |
| [FAR06](orders/policy.md#far06-check-generated-output-freshness) | fari | stretch | FAR05 | f-cli, f-sync | Check generated output freshness |
| [FAR07](orders/policy.md#far07-preserve-comments-when-formatting) | fari | stretch | LOCK | f-front | Preserve comments when formatting |
| [FID01](orders/extras.md#fid01-stage-an-independent-fides-verifier) | nectere | stretch | LOCK | n-fides | Stage an independent Fides verifier |
| [FID02](orders/extras.md#fid02-remove-the-host-dependency-from-staged-extensions) | nectere-extensions | stretch | FID01 | extensions-fides | Remove the host dependency from staged extensions |
| [LAB06](orders/garden.md#lab06-map-remaining-experiments-to-their-consumers) | catena-labs | stretch | LOCK | labs-inventory | Map remaining experiments to their consumers |
| [STUDY06](orders/study.md#study06-test-when-to-withdraw-learned-advice) | catena-labs | stretch | LOCK | study-advice | Test when to withdraw learned advice |

## Separate authorization

| Order | Repository | Tier | Needs | Exclusive locks | Work |
|---|---|---|---|---|---|
| [STUDY05](orders/study.md#study05-run-only-an-independently-authorized-trial) | catena-labs | gated | STUDY02, STUDY03 | study-trial | Run only an independently authorized trial |
