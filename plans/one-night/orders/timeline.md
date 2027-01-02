# Give an operator a rehearsal

## VIEW01 Render the offline decision
nectere | core | CASE,ORACLE | n-html

**Build** Add a timeline model, fixtures and renderer in `internal/htmlexport`. Start with precomputed CASE branches and the verifier's synthetic examples. Show the current decision, retained build and capacity, withdrawn claim, applied work, held cost, current duty and decline path. Provide recorded, rehearsed and independently checked views. Link native IDs with explicit causal references. Mark unknown ordering across hosts. Use the existing strict content policy and verification states.

**Accept** Run `go test -race -count=1 ./internal/htmlexport`. Open the static export offline. Require zero fetches and no controls capable of sending, signing or restoring rights. Remove the verifier result, supply a report's own success flag and reorder unrelated events. Trust must stay unknown and branch semantics stable. Exercise long identifiers and escaped input.

**Return** Standalone synthetic preview, input allowlist, field map and regeneration command. Leave `cmd/dag-ctl` to VIEW02.

## VIEW02 Rehearse both interruptions on the integrated build
nectere | core | VIEW01,COR01,RUN04,POL03 | n-ctl,n-html,n-wake,n-correction

**Build** Integrate only the accepted core revisions. Add `dag-ctl export --html --timeline` in `cmd/dag-ctl/export.go` using the VIEW01 renderer. Run CASE through ordinary disposable startup. Reconcile a delayed acceptance and separately verified result against the older request. Restart before wake acknowledgment. Join actual RUN04 readbacks and ORACLE results. Attach POL03's separately identified policy comparisons. Never fabricate a cross-run causal link.

**Accept** Run `go test -mod=readonly -race -count=1 -p=1 ./cmd/dag-ctl ./cmd/dag-runner ./internal/htmlexport`. Verify one review across both interruptions, unchanged sibling, original hold until proof, stale lesson excluded, review 18 still owed and no extra actuation on decline. Compare with clean recomputation. A substituted receipt, absent verifier or missing phase must prevent a complete verdict.

**Return** Offline export, build and input digests, sanitized verifier result, reader checklist and one copyable replay command. Distinguish all remaining fixture-only components.

## HUB01 Separate qualification entry points from site building
catena | parallel | LOCK | hub-cli,case-inputs

**Build** Inventory `cmd/farisite/{main,candidate_lock,candidate_impact,probe,waves}.go`. Expose lock, impact, probes and waves through `cmd/catena` with shared Go logic. Preserve old invocations, output contracts, manifest checks and dependency exclusions. Start with one command if extraction crosses unrelated site code.

**Accept** Run `go test -mod=readonly ./cmd/...` and compare exit statuses, canonical output and diagnostics on stale pins, missing providers, nested modules and a changed generated file. Run `go run -mod=readonly ./cmd/farisite manifest -check` and `go run -mod=readonly ./cmd/farisite -check`. Refuse a wrapper requiring a site build.

**Return** Command parity, remaining extraction gaps and clean module graph. No release pin edits.

## HUB02 Check selective qualification against a full run
catena | parallel | HUB01,COR01,POL03,PORT02 | hub-cli

**Build** Add read-only `catena rehearse` consuming two candidate locks and an approved case. Join package impact, recorded Mater support and Vestigium claim changes by existing IDs. For a compiler change show which generated outputs could change, which turns read changed facts and which conclusions need fresh evidence. Show a proposed PORT02 binding without launching it.

**Accept** Run `go test -count=1 ./cmd/catena/...`. Compare selective and full qualification from clean fixtures under identical pins. Drop a generated dependency, change an imported function body with stable interface and change an unrelated source. Any missed semantic change blocks the shortcut. Count excess checks separately. Require an explicit hold on unresolved dependencies.

**Return** Paired reports, minimal disagreement, missed and excess counts and fallback full command.

## FINAL Have a fresh operator reproduce the core
catena | core | VIEW02 | closeout

**Build** Give a reviewer outside the implementation teams only the pinned packet, offline export, approved inputs and reproduction instructions. Create the core row of the morning report in `contracts.md`. Keep this independent of study, migration and publication outcomes. If a prerequisite fails, the conductor still prepares a partial report at cutoff and leaves this order unaccepted.

**Accept** Re-run OBS04, POL03 and RUN04 handbacks against the integrated revision. Recompute artifact digests and verify reviewed handoffs. In five minutes locate the first changed decision, explain the untouched branch, show one receiver mutation, decline the new duty and identify what remains owed. Withhold one verifier input and require an honest gap. Record where assistance was needed.

**Return** Clean-room instructions, results, first counterexample, remaining holds and off/drain rollback status. This rehearsal cannot complete the two-owner pilot.
