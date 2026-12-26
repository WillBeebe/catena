# Qualification and safe migration

This is a design for qualification tooling and a runbook for future implementers. The current commands below exercise existing entry points. C01 and C02 describe additions. A successful design or repository test run makes no claim about an assembled release.

## C00. Record what is actually present

**Catena · independent.** Own a baseline test and synthetic profiles beside [candidate_test.go](../../cmd/farisite/candidate_test.go). Read [candidate.go](../../cmd/farisite/candidate.go), [architecture policy](../../cmd/farisite/archpolicy/archpolicy.fari), [candidate spec](../../qualification/candidate-spec.json) and [verify.sh](../../qualification/verify.sh). No new packages or changes to historical records in this ticket.

1. Build a table of required versus present repos, modules, binary targets, test targets, runtime handoffs, generated sources and helper locks. Give each target an explicit state and explanation. Compare the reviewed [source map](README.md#source-map-at-design-time) to real revisions. Check nested module paths and Git object formats. The 21-repository catalog contains planned surfaces. Some checkouts can be absent even when `-check` exits successfully.
2. Reproduce three cases in temporary fixtures. A missing repo appears in `missing_repos`. A declared target with no nested `go.mod` may be skipped in `buildCandidateProfile`. The host dependency on extension implementations is reported at module level. Use a separate binary closure check to distinguish compiled code from a module required for tests.
3. Preserve a test exposing each coverage gap without forcing obsolete behavior after C01. Record exact root and nested module pins and the toolchain. At the design baseline, Nectere main selects Mater v0.3.0 and Eventum v0.3.0, while Eventum and Nexum main select Mater v0.4.0. Running against sibling source alone cannot establish published compatibility.
4. Record status of the Fari edition and compiler, module versions, wire schemas and generated code independently. Check actual target existence. For instance, `ada/conversation` and `ada/adapters/localtrial` are candidate targets outside the reviewed Ada tree. Flag them. Never create empty packages to satisfy a scanner.

**Exit**. Return a redacted inventory with each mismatch classified as pre-existing or new. Include focused tests for missing modules, mismatched pins and forbidden edges. A baseline may document a failed check. It cannot call it passed.

### Existing commands

Run from the Catena checkout with its sibling sources present. Keep outputs outside all working trees. The checker writes its profile before returning policy errors. Preserve the exit code and diagnostics. Use an absolute path to a freshly built, reviewed Fari compiler that supports the application target.

```sh
REPOS="$(cd .. && pwd)"
OUT="$(mktemp -d)"
export GOWORK=off
go version
go run -mod=readonly ./cmd/farisite pins
bash qualification/candidate-check.sh "$REPOS" "$OUT/candidate.json" -strict
```

The historic `pins` command reads the original release catalog. The candidate command evaluates available targets. `-strict` ignores exceptions, it does not require all repositories. `-no-deps` and `-no-gen` are diagnostic aids only. The compiler check is independent of the generation scan.

## C01. Make architecture and change impact executable

**Catena · after C00 and M06.** Own additive candidate validation, Fari policy, fixtures and profile-based CLI tests. Keep existing partial development checks. Add an explicit complete-candidate mode. Do not silently change v1 semantics for existing profile consumers.

### Required target coverage

- Define a versioned kernel qualification profile with explicit required and optional sets. Include every binary and test target used to claim a milestone, also module directory, actual expanded package IDs and handoff owner. A target is identified by repo, module directory, layer and pattern. Require at least one expected package per required pattern. Reject duplicate identities, missing modules, expansion errors, unknown or unsupported fields and unobserved required edges. Enumerate which targets are planned but unavailable for the full ecosystem check.
- Include Mater root, graph, kernel, obligation, budget, projection, effect, activity, memory, checkpoint, decision, durable, taskpoll and contract suites. Include all Nectere adapter paths, nested runtime, SDK, compatibility module, Eventum trigger/reviewwatch, Memoria root and nested watcher, Vestigium, Cogitamus, Ada adapters, Nexum adapter, helper implementations and Fari emitter as they arrive. Distinguish pure production, provider, test and runtime relationships.
- Store the complete profile separately from `collection.json`, `QUALIFICATION.md` and prior results. Compare measured coverage against a reviewed expectation held outside the candidate result. A profile cannot mark its own missing evidence optional. Reject skipped expansion or unverified generated code for promotion.
- Record repo revision, object format, clean/dirty state, selected module version and checksum, replacement status, source and generated digests, compiler and toolchain, schema and policy pins, helper lock versions, authority owner, verification command, case counts, evaluation time and expiry. Sort all sets. Keep timestamps outside byte-stable structural digests. Avoid a self-referential hash by recording the final commit in the run artifact rather than a tracked file within that commit.

### Rules and negative controls

Use Fari for decision rules and Go for gathering evidence. Test the compiled Fari result and source regeneration. Preserve the existing rule IDs and negative cases. Verify both the declared module graph and what each target actually imports. A broad allowlist for all Mater packages would mask a leaked storage dependency.

| Input | Required verdict |
| --- | --- |
| Mater pure packages depend on the compiler, a host, storage package, driver or network client | Reject, even when reached transitively through a helper. Check stdlib imports separately if the scanner omits them. |
| Mater checkpoint consumes the injected `pgwire/cas` package | Allow exact production boundary. Keep concrete test backends and storage fixtures under their reviewed scopes. |
| Nexum adapter uses pure effect recovery, host combines Nexum and Mater | Allow. Reject the reverse Mater-to-Nexum import. |
| SDK imports parent host internals or an extension implementation | Reject. Moving the edge into a test in the same module cannot waive the module check. |
| Host directly requires extension implementations | Reject. A distinct integration-test module may depend on both using the existing test exemption. |
| Eventum imports Ada, or Memoria root requires Mater | Reject. Permit Ada-owned bridges and the separate `memoria/mater` module. |
| Required target missing, fixture forged as complete, source dirty, evidence expired, mismatched dependency pin, release build with a local replacement | Block promotion with a specific reason. Historical evidence remains historically accurate. |

### Workspace lock and impact calculation

Generate a deterministic revision lock from the reviewed target set. For each declared component record its source revision, module directory, resolved versions, graph and policy digests, declared runtime handoffs, owner, test IDs and evidence dependencies. A dry run reports local drift only. Never reset a working tree from a candidate file.

Build a reverse index from provider to consumers for compile, test, generated, runtime and evidence relations. Seed changes from two lock snapshots. Walk affected consumers transitively with a visited set, retain edge reasons, and order provider builds before dependent tests. Treat mutual runtime handoffs as one coordinated test group, not a circular package import. A removed provider still invalidates its old consumers. Missing ownership yields a blocked step.

**Exit**. In a temporary fixture change only one reducer policy pin. Include the compiled artifact, consuming graph and its replay suite. Leave an independent branch untouched. Remove a module, reverse a forbidden edge and expire evidence at exactly the evaluation instant. Assert distinct failures. Regenerate the lock twice byte-for-byte. Run all Catena checks below.

## Module and release sequencing

1. Develop in clean sibling worktrees. An untracked workspace outside the repos may select exact local sources during integration. Record `go env GOWORK`, `go list -m -json all` and `go list -deps -test` for each involved module. Never commit a `replace` directive, machine path, private module cache or fabricated version.
2. Test old consumers against current pins, then against candidate sources. Preserve failures independently. A provider’s main branch and the module a consumer resolves can differ. Record both. A local workspace result is useful development evidence.
3. Resolve supplier changes first. Mater’s new API must be available before consumers can pin it. For S01 make the new SDK available before updating host forwards or extension imports. Next verify S02, then S03. For E02 pin the actual E01 provider. For L03 select the reviewed V01, L01 and L02 artifacts. Respect every nested module’s own release path. A public protocol version and a Go module major are independent.
4. When a required dependency lacks a resolvable source revision, submit the provider change and the consumer’s isolated workspace proof. Mark release verification pending. Do not tag, publish or enable deployments as part of a ticket. A reviewed resolvable commit may supply a valid Go pseudo-version where the project permits it.
5. Re-run each consumer from a clean checkout with `GOWORK=off`, read-only module files and the approved versions available in cache. Verify the selected module build list after minimum version selection. Confirm no unintended upgrades, reverse dependencies, transient workspaces or unreviewed replacements.

## C02. Rehearse an integrated candidate and rollback

**Catena · after C01 and A02.** Own additive verification under `qualification/`, profile tests and an aggregate report. Keep the old release evidence untouched. Include the Mater graph tests, TurnLoop replay, Eventum trigger, SDK, extension, memory, lesson and Ada gates missing from the earlier stack runner. Preserve compatible execution of the old checks.

### Evidence matrix

Run the work orders’ focused suites on actual selected revisions. The following failures stop that promotion regardless of benchmark numbers.

| Gate | Evidence | Blocking observation |
| --- | --- | --- |
| Contract | M00–M06 and F01–F02, independent golden bytes, positive and negative traces | Changed old API behavior, nondeterminism, unexplained parity difference or missing mandatory case |
| Dependency | S00–S03 and C01 production, test and runtime checks | Forbidden edge, missing required target, wrong provider, skipped verification or relaxed gate |
| Shadow | N00–N02, matched cold and cached turns, coverage denominator | Nonzero candidate writes, model calls, lost comparisons, mismatched reason, disposition, action or authority |
| Durability | N03–N04 and A01 against real stores | Duplicate receiver change, lost duty, stale commit, budget discrepancy, ambiguous result reported as success |
| Delivery | E01–E03, restart and sparse backlog | Lost fact, skipped required sequence, conflicting receipt accepted, double scheduler or unbounded scan |
| Knowledge | V01 and L01–L03 | Stale advice served after invalidation, unrelated branch recomputed in the isolation proof, forecast or held-out observation contamination |
| Independence | A02 veto matrix and local adapters | Permission inferred across owners, local drill presented as an independent operator pilot |
| Rollback | Resume after a change in ownership with a pending receipt | Two writers, dropped hold, incompatible old reader, unmatched historical decision or lost receipt |

Label the evidence by mode — pure unit, simulated host, durable subprocess, local integration, or independent operator. Every row needs an exact command, target and result SHA, pass/fail/skip count, artifact digest and first failure. A missing denominator or counter stays unknown. Keep known unresolved operations separate from actual duplicate effects. Intentionally held operations in fault tests must match their expected set exactly.

### Performance comparison

Use the same machine, toolchain, concurrency, corpus, cache policy, clock inputs and no network calls for both paths. Record CPU count and limits. Measure cold startup separately from steady passes. Alternate old/new order for at least five paired runs. Report sample counts, p50, p95, allocations and bytes per pass, affected node count, idle wakeups, journal records scanned, backlog drain time and retained memory after repeated attach/detach. Use race builds for correctness and normal builds for timings.

Test empty, single-branch, diamond, high fan-out, full-dirty and fully idle inputs. Include a slow receiver in a separate delivery test. Show the distribution and raw paired samples. Before evaluating a release candidate, record the project’s reviewed latency and resource ceilings. Missing ceilings or unexplained regressions require review before rollout. Do not invent a performance win from a smaller workload.

### Rollback drill

1. Start in legacy mode. Complete one task and retain one pending legacy request. Enter shadow and prove it has no authority. Admit one new isolated candidate request only after the previous checks pass.
2. Interrupt after the candidate receiver changes state and before the sender records its response. Close new candidate admissions. Test a concurrent legacy request for the same resource. It must respect the existing ownership and conflict fence.
3. Drain admitted work, fence the candidate sender, keep a single compatible receipt reconciler with the original binding, and confirm exclusive ownership from persisted state. A timeout alone cannot transfer custody. If the old binary cannot understand the new assignments, use the compatible binary in legacy-admission mode.
4. Recover the old receipt by ID. Verify one mutation and settlement, original epoch history, unchanged historical decisions and budget conservation. If lookup is inconclusive, keep the hold visible across restart. Never remove rows, rewind a database or issue a replacement request.
5. Resume only fresh, non-conflicting work on the old path. Reopen both stores, compare before/after counts and prove no second scheduler starts. Preserve old schema readers and flags until all retained duties and evidence have an approved archival path.

### Local verification commands

Run in a clean test workspace with pinned dependencies cached. The existing stack script requires a new output path. It does not alone cover all the new tickets.

```sh
export GOWORK=off GOPROXY=off
make -C "$REPOS/mater" verify
make -C "$REPOS/ada" verify
bash qualification/verify.sh "$REPOS" "$OUT/stack" mater
go vet -mod=readonly ./...
go test -mod=readonly -race -count=1 ./...
go run -mod=readonly ./cmd/farisite guides -check
go run -mod=readonly ./cmd/farisite tapers -check
go run -mod=readonly ./cmd/farisite manifest -check
go run -mod=readonly ./cmd/farisite -check
sh -n site/vercel-build.sh
```

For Catena changes, add only the intended files to the index **before** running `go run -mod=readonly ./cmd/farisite manifest`. The tool enumerates tracked paths. Review the new `SOURCE_MANIFEST.json` diff and stage it separately, then re-run verification. Never rewrite release pins to get a clean result.

**Exit**. Submit a reproducible report covering every gate, evidence limits, actual drift and a recommendation to hold or proceed to independent review. Deployment and release remain outside this implementation assignment.
