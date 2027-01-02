# Move studies and sites without losing their evidence

## LAB01 Verify both copies of Continuum
catena-labs | parallel | LOCK | labs-continuum

**Build** Add `nectere/cogito-continuum/locations.json` and a Go test beside it. Read the locked Nectere archive under `experiments/latent-coordination/cogito/continuum`. Pair eight evidence files from Memoria with their Labs copies, including both pause and replay observations. Compare six protocols with Nectere's `promotions.sha256`. Record the original logical paths, destinations and SHA-256 values. Inventory the relocated `roundtable` library separately because its code can change independently.

**Accept** From the Labs root run `GOWORK=off go test -mod=readonly ./nectere/cogito-continuum`. Exercise both locked trees with explicit test inputs. Reject a substituted protocol even if all eight results match. Ensure the test also runs from Labs alone against its manifest.

**Return** Supply the reviewed map, external revision pins and discrepancy list. Leave both trees and historical results intact.

## LAB02 Register the Nectere studies independently
nectere | parallel | LAB01 | nectere-promotions

**Build** In `experiments/latent-coordination/cogito`, add `studies.json` with owner, ID, protocol where present, evidence path, digest and disposition. Verify the 121 Nectere records against source artifacts. Extend `promotions/main.go` to render the existing protocol table in `PROMOTIONS.md` and verify its original pins. For a relocation rehearsal, supply the verified LAB01 files through an explicit read-only overlay at their original logical paths.

**Accept** From Nectere run `GOWORK=off go test ./experiments/latent-coordination/cogito/promotions` and `go run ./experiments/latent-coordination/cogito/promotions`. Test a temporary tree without Continuum. Reproduce `promotions.sha256` exactly and reject a missing protocol, unregistered addition or promoted failed trial.

**Return** Supply registration bytes, rendered table and pin comparison. Keep the original archive and native replay checks.

## LAB03 Separate Cogitamus registrations from presentation
cogitamus | parallel | LOCK | cogitamus-register

**Build** Add `lab/studies.json` and a deterministic Go renderer under `lab/check`. Register the 37 Cogitamus findings by owner, ID, protocol, evidence, digest and disposition. Verify each against its original report. Preserve the labels, secondary links and limitations in `lab/README.md`. Keep the existing routing and patch verification independent. Inventory the 24 primary evidence paths under `lab/talk` and their replay jobs in `.github/workflows/check.yml`.

**Accept** From Cogitamus run `GOWORK=off go test ./lab/check` and `go run ./lab/check`. Compare the generated experiment table with its checked-in bytes. Reject a repeated ID and a missing registered result even when its guide link still resolves.

**Return** Provide the owner register, coverage report and fixture inventory. Leave audio, replay shards and production imports untouched.

## LAB04 Audit all three owner registers
memoria | parallel | LAB02,LAB03 | memoria-lessons

**Build** Add `lessons/studies.json` for Memoria's 49 records. Update `cmd/lessons/register.go` to compare each owner's independently reviewed register against `lessons/records.json` in both directions. Render the study table in `docs/retention.md`. Preserve `lessons.Check` and the Fari reuse rule. A verified hold still withholds. A control only compares. An eligible baseline applies solely to its recorded task.

**Accept** From Memoria run `GOWORK=off go test ./lessons/... ./cmd/lessons`. Against locked sibling snapshots run `go run ./cmd/lessons -audit -verify memoria=. -verify cogitamus=../cogitamus -verify nectere=../nectere`. Require 207 findings and 17 holds. Reject a missing owner row, changed disposition or substituted digest. Test cross-room withholding.

**Return** Supply per-ID results and generated table parity. Keep every study advisory and exclude forecasts from observations.

## LAB05 Rehearse evidence relocation with the originals absent
memoria | parallel | LAB04 | memoria-lessons

**Build** Extend `cmd/lessons/main.go` and `register.go` with `-archive` for a reviewed Labs snapshot. Verify its lock and LAB01 manifest before resolving only listed paths. Preserve three study owners. Bind the eight results, six protocols and `roundtable` reference to their pinned destinations. Reject escaping paths, symlinks, duplicate destinations and stale pins. Keep Labs out of runtime dependencies.

**Accept** From Memoria repeat LAB04's CLI audit with `-archive ../catena-labs` against a disposable Nectere snapshot excluding Continuum. Compare all 207 outcomes, findings and digests with LAB04. Restore the old copy and corrupt one byte in the disposable archive. The audit must fail without falling back. Run `GOWORK=off go test ./cmd/lessons ./lessons/...`.

**Return** Provide paired audit summaries and failed controls. Defer all source deletion.

## LAB06 Map remaining experiments to their consumers
catena-labs | stretch | LOCK | labs-inventory

**Build** Add `migration/inventory.json` and a Go checker in `migration/`. Cover Nectere's `consilium`, `ember-library`, `latent-coordination`, `latent-rung2` and `stream-window`, Fari's `training` and Cogitamus's `lab/talk`. Track direct imports, replay paths, Makefile CSS checks, native verification, CI and lesson references. Distinguish small product regression witnesses from full research replays. Preserve the public scripts' private-input restrictions.

**Accept** Run `GOWORK=off go test ./migration` from Labs. Reject a proposed move leaving `cogitamus/turn/replay_test.go` without its warm fixtures or Cogitamus Base importing a removed `lab/forgetting`. Require the resilience catalog's `live-cpu-llm-gate` to remain `hold_gate` with zero live calls.

**Return** Give a dependency-ordered move list and named blockers. Keep raw recordings, private inputs and archived toolchains in place.

## DOC01 Share only the identical site inputs
catena-docs | parallel | LOCK | docs-assets

**Build** Start from Catena Docs revision `5a496ccf3bb83a6b12afcc8bad0fbe37000cf67e`. Create `sites/shared` with a pinned manifest for `tokens.fari`, `shell.fari`, `blueprint.fari` and `ecosystem.js`. Compare eight original site roots, the Fari Memoria mirror and the Cogitamus and Nexum previews. Stage those four files into isolated build directories with a small Go tool in a standalone module under `sites/shared`. Keep `identity.fari`, `style.fari`, fonts and local policies project-owned.

**Accept** From `sites/shared` run `GOWORK=off go test ./...`. Compare rendered bytes for Cogitamus and Nexum before and after staging offline. Fail on a modified shared digest. Change a preview's local identity fixture and verify the other preview stays byte-identical.

**Return** Supply the manifest, isolated build recipe and parity report. Leave live project roots unchanged.

## DOC02 Reconcile the four prepared previews
catena-docs | parallel | DOC01 | docs-previews

**Build** Reconcile each snapshot in `sites/README.md` against its locked source. Prepare Cogitamus, Nexum, Nectere Extensions and Posta locally. Record expected redirects, headers, setup briefs, static assets, both external Blue Jeans media links, Nexum's source manifest and the Extensions alias. Compare the proposed Posta route with the hub's pinned `vercel.json`. Report a missing route as a blocker.

**Accept** From each `sites/<name>` module run `GOWORK=off go run ./cmd/<name>-site --check` and `GOWORK=off go test ./...` using its directory name. Test a broken subpath and missing font. Mark skipped browser checks and unverified external downloads explicitly.

**Return** Provide four local previews, differences and rollback targets. Reserve deployment, public smoke checks and subsequent leaf retirement for separate changes.

## DOC03 Distinguish published releases from qualified pins
catena-docs | parallel | LOCK | docs-guides,docs-versions

**Build** Add a standalone Go module in `versions/` to render public status from frozen release records, the hub's `collection.json` qualification section and approved deployment evidence when available. Include Mater and Ada in the current architecture guide linked from `GUIDES.md`. Label latest published, qualified together and observed deployment independently. Show unknown for absent observations. Keep dated roadmap decisions and historical pins intact.

**Accept** From `versions` run `GOWORK=off go test ./...`. Insert a newer unqualified tag in a fixture and require only the published field to advance. Detect a stale installation snippet against its intended release. Preserve commands explicitly teaching an older version.

**Return** Provide rendered status blocks, source revisions and proposed owner corrections. Exclude private deployment identifiers and automatic pin updates.

## DOC04 Export Mater's conformance inventory
mater | parallel | LOCK | mater-site

**Build** Split the two inputs of `site/main_test.go`'s `TestConformanceNames`. Generate a sorted public inventory from `contracttest/operations.go`, `memory.go` and `projections.go` with a test helper. Have the engineering page consume that inventory in its parity test. Keep executable README and link checks local. Preserve `TestRecoveryAnswers` against the published Mater module and keep the library independent of the website.

**Accept** From Mater run `make site` and `make check-deps`. Verify all 12 operation, 14 memory and four projection identifiers. Compare all 20 demo and engineering answers with `effect.Recover`. In fixtures remove a check and change one pending answer. Each must fail independently.

**Return** Supply the pinned inventory, parity results and runnable example. Leave library contracts and production behavior unchanged.

## DOC05 Stage the next sites behind explicit inputs
catena-docs | stretch | DOC02,DOC04 | docs-migration

**Build** Stage independent modules under `sites/` for Comlink, Fides and Mater. Use DOC04's check inventory. Keep Comlink's strict documentation validator and Nectere's Fides checks in their products. Limit Eventum to offline preview eligibility while Eventumd work defers its documentation move under Catena's `ROADMAP.md`. Leave all seven specifications in place. Pilot a pinned Memoria build under `/memoria/` using reviewed aggregates and the existing replay. Inventory remaining Fari player, media, Nectere build and hub dependencies in `sites/README.md`.

**Accept** From each staged module run `GOWORK=off go test ./...` offline without sibling checkouts. Reject a missing aggregate, wrong Mater answer and broken nested asset. Compare legacy URL paths, fragments and redirects. Confirm no workstation path is required.

**Return** Supply local previews and remaining input gaps. Keep qualification in Catena. Defer heavy site cutovers and all removals.

## DOC06 Explain the missing day from checked evidence
catena-docs | parallel | VIEW02 | docs-guides,docs-walkthrough

**Build** Add a standalone Go module under `walkthrough/missing-day` and a guide entry in `GUIDES.md`. Render only CASE's synthetic branches and VIEW02's independently checked output. Explain why matching builds still rendered February 29, which conclusion changed, why capacity stayed current, and how a late receipt settled one review while the corrected revision still needs evidence. Show the consequence of declining without sending an action.

**Accept** From `walkthrough/missing-day` run `GOWORK=off go test ./...`. Open the artifact offline with networking disabled. Withhold the independent result and require an explicit unknown. Substitute the older receipt for current evidence and reject the release claim.

**Return** Provide one portable walkthrough, input digests and a reviewer checklist. Exclude host state, trial traces, credentials and live controls.
