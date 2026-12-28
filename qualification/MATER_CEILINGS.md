# Mater v1.0.0 Ratified Latency & Resource Ceilings

Ratified: **2026-12-28** (owner decision A1/A3 following Phase 7 C02 qualification in `qualification/MATER_C02_REPORT.md` and `plans/mater/QUALIFICATION.md`).

All primary latency ceilings below apply to the **reference isolated measurement profile**: `64`-vCPU `AMD EPYC 7B13`, `GOMAXPROCS=1`, `-race=false`, sequential single-process execution, `go1.27.4 linux/amd64`, alternating `AB/BA` pairs (`n >= 5` pairs) unless noted otherwise.

## 1. Nectere `N02` Whole-Turn Shadow (`10 ms` steady / `25 ms` cold)

| Workload | Mode | Observed Oracle p95 (ms) | Observed Shadow p95 med `[min..max]` (ms) | Ratified Ceiling (p95) | Status |
| --- | --- | ---: | --- | ---: | --- |
| `golden_5p60` | `cold` | `0.581` | `5.333` `[5.040..5.910]` | **`<= 25.0 ms`** (oracle `<= 5.0 ms`) | PASS (`10/10`) |
| `golden_5p60` | `cached_coalesced` | `0.161` | `2.855` `[2.779..3.900]` | **`<= 10.0 ms`** (oracle `<= 5.0 ms`) | PASS (`10/10`) |
| `golden_5p60` | `cached_idle` | `0.160` | `1.332` `[1.268..1.459]` | **`<= 10.0 ms`** (oracle `<= 5.0 ms`) | PASS (`10/10`) |
| `peak_bounded_256m` | `cold` | `2.369` | `21.503` `[20.617..25.888]` | **`<= 25.0 ms`** (oracle `<= 5.0 ms`) | PASS (med `21.503 ms`) |
| `peak_bounded_256m` | `cached_coalesced` | `0.622` | `9.216` `[8.660..9.923]` | **`<= 10.0 ms`** (oracle `<= 5.0 ms`) | PASS (`10/10`) |
| `peak_bounded_256m` | `cached_idle` | `0.615` | `3.846` `[3.666..4.601]` | **`<= 10.0 ms`** (oracle `<= 5.0 ms`) | PASS (`10/10`) |
| `idle_zero_actionable` | `cold` | `0.092` | `1.324` `[1.290..1.482]` | **`<= 25.0 ms`** (oracle `<= 5.0 ms`) | PASS (`10/10`) |
| `idle_zero_actionable` | `cached_coalesced` | `0.026` | `1.298` `[1.263..1.467]` | **`<= 10.0 ms`** (oracle `<= 5.0 ms`) | PASS (`10/10`) |
| `idle_zero_actionable` | `cached_idle` | `0.025` | `0.577` `[0.544..0.611]` | **`<= 10.0 ms`** (oracle `<= 5.0 ms`) | PASS (`10/10`) |

- **Hardware-class note:** Non-reference Phase 5 measurements on a loaded `24`-vCPU `Intel Xeon @ 2.20 GHz` (`GOMAXPROCS=4`, load ~10–11) observed higher latencies (gen 3: `golden_5p60/cold` `16.641 ms`, `peak_bounded_256m/cold` `44.190 ms`, `peak_bounded_256m/cached_coalesced` `22.337 ms`). Re-baseline before promoting on lower-IPC or contended hosts.
- **Root cause note:** `pprof` showed ~83% of `Program.Decide` in `shadow.decodeStrict` / `encoding/json.(*Decoder).Decode` / `shadow.findNamedPort` rather than the Mater kernel (`4.3–44.6 µs` p50).
- **Test alignment:** Update `nectere/internal/turnloop/replay/n02_whole_turn_test.go` (`ShadowLatency` target `25 * time.Millisecond` for `cold`, `10 * time.Millisecond` for cached modes; keep `OracleLatency` at `5 * time.Millisecond`) in the Wave 6 `nectere` release.

## 2. Starting Ceilings for Previously `MISSING` C02 Surfaces

Baseline starting ceilings set with ~2x headroom over Phase 7 C02 observed values (replace `MISSING` in `MATER_C02_REPORT.md` without modifying that historical record):

| Surface / Benchmark | Host Profile | Observed (C02) | Ratified Starting Ceiling |
| --- | --- | --- | --- |
| `mater` pure kernel `empty` (2 nodes, 0 dirty) | EPYC (`GOMAXPROCS=1`) | p95 `9.13 µs/pass` | `<= 25 µs/pass` (`0` affected calls) |
| `mater` pure kernel `single-branch` (8 nodes) | EPYC (`GOMAXPROCS=1`) | p95 `13.58 µs/pass` | `<= 35 µs/pass` |
| `mater` pure kernel `diamond` (6 nodes) | EPYC (`GOMAXPROCS=1`) | p95 `16.10 µs/pass` | `<= 35 µs/pass` |
| `mater` pure kernel `fully_idle` (24 nodes, 0 dirty) | EPYC (`GOMAXPROCS=1`) | p95 `15.23 µs/pass` | `<= 35 µs/pass` (`0` affected calls) |
| `mater` pure kernel `high_fan_out` (19 nodes) | EPYC (`GOMAXPROCS=1`) | p95 `34.83 µs/pass` | `<= 75 µs/pass` |
| `mater` pure kernel `full-dirty` (24 nodes) | EPYC (`GOMAXPROCS=1`) | p95 `48.75 µs/pass` | `<= 100 µs/pass` |
| `nectere` active-writer `OnAsync` (`QueueSize=64`) | EPYC (`-count=5`) | `26.02 ms/op` vs `21.33 ms/op` `Off` (`0` drops) | `<= 40 ms/op` (`<= +10 ms/op` delta, `0` drops) |
| `nectere` active-writer `OnQueueFullDrop` (`QueueSize=1`) | EPYC / Xeon gen 3 | `20.02 ms/op` (`+438 B/op`, `-1 alloc/op` sync) | `<= +2 ms/op`, `<= +2 KB/op` sync delta vs `Off` |
| `eventum` `E01` sparse backlog (`WakePort.ReadChanges`) | EPYC (`GOMAXPROCS=1`) | p95 `7.82 ms/drain`, `20` scanned, `0` empty hit pages | `<= 20 ms/drain`, `0` empty hit pages |
| `eventum` `E01` slow-receiver (`2 ms/fact` × 20) | EPYC (`GOMAXPROCS=1`) | p95 `324.12 ms`, `0` duplicates | `<= 650 ms`, `0` duplicates |
| `memoria/mater` `L01` attach/detach (50/100/200 cycles) | EPYC (`GOMAXPROCS=1`) | p50 `669–802 µs/cycle`, `0` retained subs, `0` goroutine Δ, `<= 0` heap Δ | `<= 2 ms/cycle`, `0` retained subs, `0` goroutine Δ |
| `turnloopapi.ReviewHost` HTTP loopback (6 ops/run) | EPYC (`GOMAXPROCS=1`) | fast p95 `141.48 ms`, slow (`5 ms/POST`) p95 `189.72 ms`, `0` dupes | `<= 300 ms` fast / `<= 400 ms` slow, `0` duplicates |
| `ada` slow-receiver loopback | Xeon (`GOMAXPROCS=1`) | fast p95 `46.75 ms`, slow (`5 ms/POST`) p95 `53.65 ms`, `0` dupes | `<= 100 ms` fast / `<= 120 ms` slow, `0` duplicates |
| `ada/self` `BenchmarkQ0` (`Small_10` / `Large_500` cold / inv / restart) | Xeon (`-count=3`) | `~7.4` / `~124.2` / `~191.9` / `~37.1 ms/op` | `<= 20` / `<= 250` / `<= 400` / `<= 80 ms/op` |

## 3. Deferred External Gates (Option 1 / Mater `v1.0.0`)

- `mater/checkpoint :: TestPostgreSQLIntegration`: skipped during Option 1 release (no live PostgreSQL endpoint configured via `MATER_TEST_PG_ADDR`); deferred to post-release / Option 2.
- `qualification/PILOT.md` (independent two-operator reproducible-build pilot): deferred to post-tag / Option 2; requires a second operator/machine against published tags.
