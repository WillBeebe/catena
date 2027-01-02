# Does a fresh reviewer catch more false claims at the same cost?

## STUDY01 Freeze the comparison before seeing outcomes
catena-labs | parallel | LOCK | study-protocol

**Build** A benchmark author writes `proving/review/protocol.json` and its Go validator. Study customer tasks through ordinary Nectere workflows. Exclude the implementation swarm and its witnesses. Separate the author, participating agents, blinded acceptance scorer and independent verifier. Assign tasks before drafting. Freeze model revision, tools, total token cap, draft and critique allowances, order randomization, timeouts and stopping rules. Compare independent review with self-review first. Keep solo as a secondary comparison.

**Accept** From Labs run `GOWORK=off go test ./proving/review`. Require a structured completion claim, private acceptance contract digest, family count target, uncertainty method, minimum useful reduction in false claims and maximum tolerated loss of verified completions. Reject unequal caps, missing handoff charges and post-freeze changes.

**Return** Supply the protocol digest, synthetic packets, expected telemetry schema and sealed scoring instructions for the separate scorer. Authorize zero calls.

## STUDY02 Separate eligible tasks by family
catena-labs | parallel | STUDY01 | study-eligibility

**Build** Add `proving/review/eligibility` for clean `catena/evidence-bundle/v1` inputs. The local Mother fleet owns discovery, sandbox execution and regression witness verification behind `catena-runner`. Use `proving/miner/main.go` as a selection reference. Require a healthy baseline and the same changed Go test failing three times before the fix and passing three times after. Two extra repeats give three runs. Classify unsupported, unstable and unbuildable cases separately.

**Accept** From Labs run `GOWORK=off go test ./proving/review/eligibility` on synthetic bundles. Group related fixes and backports before splitting older public calibration, later public validation and untouched private confirmation. Reject a family crossing splits or a compile failure counted as a counterexample.

**Return** Report counts and exclusions by repository, family and split. Keep solutions, Git history, hidden tests and private joins outside candidate packets.

## STUDY03 Fork one draft and observe all three endings
nectere | parallel | STUDY04,OBS04 | study-fork

**Build** In `internal/turnloop/bootstrap/review_study_test.go` use OBS04 startup with scripted replies and disposable stores. Fork identical draft bytes and worker history into three randomized continuations. Solo continues freely. Self-review critiques then revises. A fresh reviewer sees only task and draft, returns findings under the same critique cap, then the worker revises. Charge every arm the shared draft and all subsequent input and output tokens, including retries and handoffs. Record actual spend separately.

**Accept** From Nectere run `GOWORK=off go test -race -count=1 ./internal/turnloop/bootstrap -run 'ReviewStudy|BootstrapDeliberativeShadowCoverage'`. Reject unequal draft digests, shared writable stores and over-budget continuations. Tag every trial `eval`. Isolate history and model directories. Retrain a frozen release fixture before and after inserting a trial row in the study database. Require identical model digests.

**Return** Give the independent scorer the three outputs and draft. Run the STUDY04 scorer on the resulting synthetic records. Report paired outcomes and committed-turn reconciliation separately. Keep dispatch inert.

## STUDY04 Score claims and completions independently
catena-labs | parallel | STUDY01 | study-score

**Build** In `proving/review/score` blind the hidden scorer to arm and graph agreement. Grade the draft and all three endings independently. After scoring, join by assignment. Count final completion claims refuted by hidden tests and verified completions separately. Divide each count by all assigned tasks per arm. Retain timeouts, abstentions and missing evidence. Bound unresolved outcomes. Pair by task and estimate uncertainty by resampling whole families.

**Accept** From Labs run `GOWORK=off go test ./proving/review/score` on synthetic controls. Reject duplicate arms. Missing grades cannot shrink denominators. A silent arm cannot win by abstaining. Include a fully matched Mater trace with a wrong answer.

**Return** Supply paired changes, uncertainty, per-repo results, analysis excluding Nectere, elapsed time, tokens and cost per verified completion. Mark zero-completion cost undefined. Make no live claim.

## STUDY05 Run only an independently authorized trial
catena-labs | gated | STUDY02,STUDY03 | study-trial

**Build** Require separate operator approval for data, model, calls, spend, deadline and rollback. Check Ada's authenticated model catalog first. Rehearse `proving/review` with STUDY03 telemetry before any hosted trial. Use Ada for approved inference and keep verification offline. Freeze any routing proposal after public validation. Open untouched private confirmation once. Labs revision `e1f7a410` verifies offline I05 receipts. Live Decathlon use requires independently closing its open B1, B2, B4 and B5 gates.

**Accept** From Labs run `GOWORK=off go test ./proving/review/... ./nectere/decathlon/internal/isolation`. Prove an expired approval or insufficient remaining budget starts zero calls. On drift or leakage stop admissions, account for outstanding spend and retire disposable daemons.

**Return** Report a hold or independently checked findings, including a correction and a regression if observed. Keep routing unchanged and the resilience study held.

## STUDY06 Test when to withdraw learned advice
catena-labs | stretch | LOCK | study-advice

**Build** Extend the offline experiments in `nectere/cogito-continuum/lookahead` beside `PROTOCOL.md`. Keep the original results frozen. Compare learned ranking, depth-first search, the existing online selector and a new rule that abstains from learned advice after a decline in verified yield. Charge the fallback against the same eight reads. Freeze thresholds before new synthetic streams with concealed reversals, neutral periods and recovery.

**Accept** From Labs run `GOWORK=off go test ./nectere/cogito-continuum/lookahead/...`. Only reveal outcomes from the selected strategy. Change an unchosen outcome and require identical subsequent choices. Reject a proof based on an unpaid read. Include a stationary stream to measure unnecessary withdrawals.

**Return** Supply paired verified routes, wrong answers, abstentions, reads and recovery delay by stream. Preserve opt-in advice, host authority and the original study disposition.
