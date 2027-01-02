# Check service compatibility at the boundaries

## COM01 Cover Forum in local verification
comlink | parallel | LOCK | comlink-forum

**Build** Include `forum` in formatting and `./forum/...` in the public package lists of `scripts/verify.sh` and `.github/workflows/ci.yml`. The CI race shards already discover Forum through `go list`. Preserve that coverage. Add `comlink/endpoint` explicitly beside `comlink/handset` in `forum/boundary_test.go`, keeping the broader restriction to the standard library and Forum itself.

**Accept** From Comlink run `go vet -mod=readonly ./forum/...`, `go test -mod=readonly -race -count=1 ./forum/...` and `bash scripts/verify.sh --quick`. Verify both local test branches include Forum. Require the import guard to reject a synthetic endpoint subpackage and accept a Forum subpackage. Prove omitting Forum from the local list fails the coverage check.

**Return** Supply the package inventories, named boundary test results and any unavailable Elixir or switch checks. Keep Forum free of delivery authority.

## COM02 Migrate one receiver and keep old clients working
comlink | parallel | LOCK | comlink-endpoint

**Build** Change only the contact handling in `adapter/receiver_setup.go` to use `endpoint.AddressBook` and `endpoint.Contact`. Preserve existing contact paths, approval flags, budget initialization and errors. Extend `handset/compat_facade_test.go` with a client that writes through the old import and reads through the new one, then reverses direction. Retain the facade’s SDK capabilities and mutable version.

**Accept** From Comlink run `go test -mod=readonly -race -count=1 ./adapter ./endpoint ./handset` and inspect `go list -mod=readonly -deps ./endpoint` for handset or MCP imports. Reject a changed test number and missing existing budget. With a pinned previous binary in `COMLINK_INTEROP_PREV_BIN`, run `go test -count=1 -v ./internal/handsetmcp -run TestCrossVersionInterop` on loopback.

**Return** Report byte and error parity, old client version, actual interoperability coverage and deferred callers. A skipped previous binary test leaves compatibility unverified.

## EVT01 Compare three event producers on identical inputs
catena | parallel | LOCK | event-compat

**Build** Add a standard-library test under `qualification/eventcompat`. Freeze synthetic byte vectors and run package-local probes using temporary Go test overlays against locked Comlink `events`, Nectere `internal/codevents` and Nexum `event`. Keep all three source trees unchanged. Record `SanitizeToken`, `SanitizeValue`, validation errors and encoded record bytes separately from verification of identical existing envelopes.

**Accept** From Catena run `go test -mod=readonly -count=1 ./qualification/eventcompat` with `COMLINK_ROOT`, `NECTERE_ROOT` and `NEXUM_ROOT` pointing to the locked checkouts. Cover empty values, outer spaces, NUL, CRLF, invalid UTF-8, token lengths 95 through 97 and multibyte text straddling 256 bytes. Require embedded CRLF to produce one space in Comlink and two in Nectere. Reject a report claiming identical normalization or missing a producer.

**Return** Supply input digests, per-producer golden bytes, error classes and the first difference per case. Identify shared operations eligible for consolidation. Preserve all v1 behavior.

## FID01 Stage an independent Fides verifier
nectere | stretch | LOCK | n-fides

**Build** Prototype a separately versioned module under `fidesverify/` with the public types and offline operations needed by `fides/standing.go`, `binding.go`, `attestation.go` and `publication.go`. Keep `nectere/v2/fides` as a compatibility facade in a staging checkout. Use the existing portable fixtures. Keep `internal/fidestest` in root tests. The new module must build independently of the host.

**Accept** From Nectere run `GOWORK=off go -C fidesverify test -mod=readonly -race -count=1 ./...`. Compare `go test -count=1 ./fides` on the locked base and staged facade using a separate temporary workspace for the candidate. Match canonical standing, coverage, receipt roots and publication verdicts. Reject an omitted appeal under its original attestation and a changed observer revision.

**Return** Supply the standalone dependency list, old-client compilation results, parity traces and staged provider revision. Leave publication and release pins untouched.

## FID02 Remove the host dependency from staged extensions
nectere-extensions | stretch | FID01 | extensions-fides

**Build** In an isolated candidate, switch `helpers/fides_gate.go`, `helpers/fides_gate_test.go` and `helpers/gatesw5_parity_test.go` to FID01. Update the candidate module requirements and `helpers/deps_guard_test.go` together. Allow the exact verifier module and existing SDK. Remove the exception for `nectere/v2/fides` and reject every host package including test imports. Keep the nested Concordia module isolated.

**Accept** From Extensions run `go test -mod=readonly -race -count=1 ./helpers ./cmd/nectere-fides-gate` and `go list -mod=readonly -test -deps ./...` on the published baseline and again in a temporary workspace containing the candidate and verifier. Compare gate verdicts and CLI output. Require a synthetic host import to fail the guard. Run `GOWORK=off go -C concordia test -mod=readonly ./...` separately.

**Return** Show both dependency closures and refusal parity. Keep changes staged pending a published provider. Leave signed packages untouched.
