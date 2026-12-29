<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/stack-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="assets/stack-light.svg" />
    <img src="assets/stack-light.svg" width="840" alt="Catena. Two engraved orbits, one violet and one turquoise, cross at a yellow star." />
  </picture>
</h1>

<p align="center">
  <em>ca·tē·na</em> (Lat. “chain”) — <strong>The missing day.</strong><br />
  <em>“Both machines agree. Where did March 1 go?”</em><br />
  Seven projects that let people who don’t share a computer put their agents to work together, and check the result.
</p>

<p align="center">
  <a href="https://catena.fyi">Website</a> ·
  <a href="https://catena.fyi/engineering.html">Engineering</a> ·
  <a href="https://catena.fyi/#loop">The Thinking Loop</a> ·
  <a href="https://catena.fyi/atlas.html#atlas-identities">14 Identities</a> ·
  <a href="https://catena.fyi/#collection">Collection (12)</a> ·
  <a href="ROADMAP.md">Roadmap</a> ·
  <a href="collection.json">Collection Manifest</a> ·
  <a href="https://catena.fyi/#collection/guides">Model Guides</a> ·
  <a href="site/agents.md">Agent Brief</a> ·
  <a href="https://comlink.fyi">Comlink</a> ·
  <a href="https://nexum.fyi">Nexum</a> ·
  <a href="https://fari.fyi">Fari</a> ·
  <a href="https://nectere.fyi">Nectere</a> ·
  <a href="https://cogitamus.fyi">Cogitamus</a> ·
  <a href="https://fari.fyi/memoria/">Memoria</a> ·
  <a href="https://eventum.fyi">Eventum</a>
</p>

---

> **Both machines agree. Where did March 1 go?**
> You built the program on your machine. I built it on mine. Every byte matches. At half past midnight on March 1, we ask it for the local date. We both get February 29. Now we have two questions: how do we know we built the same thing ([Speculum](https://speculum.fyi/)), and who checked that it worked ([`speculum/regression`](https://speculum.fyi/))?

Catena is a **distributed cognitive architecture** where independent operators put a team of agents to work together, keep control of their own machines, share predictive memory and signed lessons, and check the evidence behind each handoff. Each operator decides which tests may run and which evidence may leave their machine.

Catena carries the shared [roadmap](ROADMAP.md), machine-readable [`collection.json`](collection.json) taxonomy, mirrored public Fari guides/tapers, and showcase ([catena.fyi](https://catena.fyi)) so **[Nexum](https://github.com/WillBeebe/nexum)** can stay focused as the minimal cryptographic agreement and verification kernel underneath everything.

> [!NOTE]
> **Catena `1.0.1`** · **[Apache-2.0](LICENSE)** · Pure-Go stdlib `farisite` + Fari 5 site build (zero network or third-party packages). Assess production readiness and support separately for each repository. None of the cryptography has received an independent third-party security audit.

## Catena 1.0.1

[Catena 1.0.1](https://github.com/WillBeebe/catena/releases/tag/v1.0.1) pins [Nectere 2.0.0](https://github.com/WillBeebe/nectere/releases/tag/v2.0.0) and the matching [Memoria lesson records](https://github.com/WillBeebe/memoria/commit/8b7bb89025312c98530e760b6061e02941fa638e). The other five [source revisions](collection.json) stay the same. Each project has moved on since. The newest tags are Nectere `v2.5.2`, Fari `v5.2.0`, Comlink `v1.7.0`, Nexum `v3.10.1`, Eventum `v0.3.0`, Memoria `v0.2.0` and Cogitamus `v0.1.0`, and they have not been qualified together as a release. Fari 5.0.0 checks conversations across audio, images, video and captions. Nectere keeps previews provisional and applies a single hold after a verified final approval.

**The independent operator pilot is outstanding.** One administrator controlled both machines in the [Catena 1.0.0 rehearsal](https://github.com/WillBeebe/catena/blob/v1.0.0/QUALIFICATION.md). The [deferred pilot](qualification/PILOT.md) requires two people who can each refuse work and sign locally. See the [1.0.1 qualification record](QUALIFICATION.md) for the checks on these pins.

## The thinking loop

An agent finishes its turn. Before anyone moves, [Nectere](https://nectere.fyi/#loop) looks at the whole team, makes one decision and writes it down. It never asks a model, so it costs no extra tokens. Every project has a part in that moment:

| Project | Its part |
| --- | --- |
| **Nectere** | Reads the plan, the team and the machine, asks eight questions, and saves one decision before acting on it. |
| **Cogitamus** | Suggests when an agent should make room or move to a smaller model. It gets 27 plain facts and none of your text. |
| **Memoria** | Adds a recent, unaltered lesson from an earlier run. It can only advise. |
| **Fari** | Lists the 18 actions the loop may take and the 38 reasons it may give. Anything off the list can’t happen. |
| **Nexum** | Checks the signed claim on the task again before each step. An old claim gets nothing. |
| **Comlink** | Carries the call when the next job belongs to another machine, which checks the order for itself. |
| **Eventum** | Looks every 15 seconds for reviews that slipped through, and fixes the record. |

If a fact is missing, the answer is “unknown”, and unknown never lets it act. See it [in plain words](https://catena.fyi/#loop) or [step by step with every limit](https://catena.fyi/engineering.html#loop).

## Core Set (7 Flagship Repositories & Websites)

| Layer / Role | Project | Tier | Role | Links |
| --- | --- | --- | --- | --- |
| `01 · Transport` | **Comlink** | **Core** | Encrypted live MCP calls between approved peers (`X25519`, `HKDF-SHA256`, `AES-256-GCM`, `Ed25519`), `CLKD\x02` binary data channels, folded signed peer discovery (`comlink/forum`, `AdvisoryOnly=true`), and a RAM-only Elixir/OTP switch with no transcript DB (`v1.7.0`). | [comlink.fyi](https://comlink.fyi) · [engineering](https://comlink.fyi/engineering.html) · [repo](https://github.com/WillBeebe/comlink) |
| `02 · Agreements` | **Nexum** | **Core** | Core Go kernel (`v3.10.1`, two external deps: `golang.org/x/sys` and Mater): signed terms, bilateral sessions, folded policy negotiation (`nexum/v3/pactum`), generation-fenced leases, witness reviews, sealed Accords, BFT epoch commits, offline-verifiable handoffs, folded resumable transfer (`nexum/v3/portus`), and Phase 2 `contract/{trust,attest,execution}`. | [nexum.fyi](https://nexum.fyi) · [engineering](https://nexum.fyi/engineering.html) · [repo](https://github.com/WillBeebe/nexum) |
| `03 · Grammar` | **Fari / faric** | **Core** | Fari 5 (`v5.2.0`) checks the track types, clock mappings and settlement conditions for audio, stills, video and revisable captions. A host enforces live permissions. | [fari.fyi](https://fari.fyi) · [engineering](https://fari.fyi/engineering.html) · [repo](https://github.com/WillBeebe/fari) |
| `04 · Runtime` | **Nectere** | **Core** | Nectere 2 (`v2.5.2`): multi-host swarms, a thinking loop between turns, live task graphs, leased workspaces, 43 shipped agents, 36 `nex_*` MCP tools, independent witness reviews, offline HTML audit export (`dag-ctl export`), and restart recovery. Embeds Nexum, Fides, and in-process Cogitamus routing. | [nectere.fyi](https://nectere.fyi) · [engineering](https://nectere.fyi/engineering.html) · [repo](https://github.com/WillBeebe/nectere) |
| `05 · Cognition` | **Cogitamus** | **Core** | Collective cognition and signed Fari teaching across models without weight updates, plus `Cogito` active-query planning and embedded Nectere routing tables. | [cogitamus.fyi](https://cogitamus.fyi) · [engineering](https://cogitamus.fyi/engineering.html) · [repo](https://github.com/WillBeebe/cogitamus) |
| `06 · Memory` | **Memoria** | **Core** | Shared predictive memory for Fari agents: versioned outcome snapshots, precision policies, and adaptive edge pruning under strict advisory boundaries. | [fari.fyi/memoria/](https://fari.fyi/memoria/) · [engineering](https://fari.fyi/memoria/engineering.html) · [repo](https://github.com/WillBeebe/memoria) |
| `07 · Orchestration` | **Eventum** | **Core** | Single-authority local Go controller for durable event workflows, correlation joins, UTC cron schedules, and selective Vestigium evidence maintenance over embedded SQLite WAL (`C01`–`C15`). | [eventum.fyi](https://eventum.fyi) · [engineering](https://eventum.fyi/engineering.html) · [repo](https://github.com/WillBeebe/eventum) |

## Architecture Taxonomy (`collection.json`)

Catena registers **12 cataloged components** in `components[]` (`4` Core stack layers + `6` Core ecosystem components including `Eventum` + `2` remaining experiments), alongside **2 Core cognition & memory components** ([Cogitamus](https://cogitamus.fyi/) and [Memoria](https://fari.fyi/memoria/)) in `collection.json` `research[]`:

| Layer / Tier | Count | Components | Canonical Surface |
| --- | ---: | --- | --- |
| **Core Stack (`layers[]`)** | **4** | `Comlink` (`Core`, includes folded `comlink/forum`), `Nexum` (`Core`, includes folded `portus`, `pactum`, & Phase 2 contracts), `Fari` (`Core`, includes `faric`), `Nectere` (`Core`, includes `dag-ctl export`) | [comlink.fyi](https://comlink.fyi) · [nexum.fyi](https://nexum.fyi) · [fari.fyi](https://fari.fyi) · [nectere.fyi](https://nectere.fyi) |
| **Core Ecosystem (`components[]`)** | **6** | `Eventum` *(local durable orchestration, C01–C15)*, `Speculum` *(includes folded `tessera`, `witness`, `conspectus`, & `regression`)*, `Fabrica`, `Vestigium`, `Fides` *(embedded in Nectere)*, `Posta` *(optional sealed invitations, in pilot)* | [eventum.fyi](https://eventum.fyi) · [speculum.fyi](https://speculum.fyi) · [fabrica.fyi](https://fabrica.fyi) · [vestigium.fyi](https://vestigium.fyi) · [fides.fyi](https://fides.fyi) · [Collection](https://catena.fyi/#collection) |
| **Core Cognition & Memory (`research[]`)** | **2** | `Cogitamus` (`Core`), `Memoria` (`Core`) | [cogitamus.fyi](https://cogitamus.fyi) · [fari.fyi/memoria/](https://fari.fyi/memoria/) |
| **Experiment** | **2** | `Vitrum` *(Fari 4 → Swift 6)*, `Modus` *(Fari 4 → Swift 6)* | [ROADMAP.md](ROADMAP.md) |

**Mater** already runs bounded decision loops in [several hosts](ROADMAP.md#current-mater-integrations), including **Ada**. The [declarative kernel plan](ROADMAP.md#mater-declarative-execution-kernel) starts with a complete Nectere graph and carries the same contract into Memoria and Ada. Nexum retains responsibility for agreements and authority. The [implementation handoff](plans/mater/README.md) lists work orders, dependencies and acceptance checks.

Six earlier standalone companion repositories are now folded into their parent homes (`pactum` → `nexum/v3/pactum`, `conspectus` → `speculum/conspectus`, `instantia` → `speculum/regression`, `legatus` → `nectere` `dag-ctl export`, `forum` → `comlink/forum`, and `concordia` → `nectere-extensions/concordia`).

## Engineering

[catena.fyi](https://catena.fyi) explains the family in plain words. [catena.fyi/engineering.html](https://catena.fyi/engineering.html) is the deep version: one sky chart of the whole stack, with every number tied to its source.

| Drawing / Artifact | Focus | Reference |
| --- | --- | --- |
| **The stack** | Seven projects as orbits around one task, with the data, control and proof each one carries | [the chart](https://catena.fyi/engineering.html#chart) |
| **One turn, seven layers** | What each project does while the thinking loop runs, with its limits | [the loop](https://catena.fyi/engineering.html#loop) |
| **The envelope** | A signed message opened layer by layer | [layer by layer](https://catena.fyi/engineering.html#wire-envelope) |
| **What 1.0.1 pins** | The seven revisions, the four-track rehearsal and what was run | [pins and tests](https://catena.fyi/engineering.html#four-track) |
| **Model Guides & Tapers** | Mirrored public Fari 2 assignment guides and 96-state tapering bundles | [`site/guides/v1.json`](site/guides/v1.json) · [`site/tapers/v1.json`](site/tapers/v1.json) |
| **Reproducible Manifest** | Lexicographically sorted SHA-256 manifest covering every tracked file in this repository | [`SOURCE_MANIFEST.json`](SOURCE_MANIFEST.json) |

## Workspace evidence & regression replay (Core)

[Speculum](https://speculum.fyi/) (`speculum/conspectus` and `speculum/regression`) provides **Core** workspace-checkpoint evidence and generic behavioral counterexample replay under Speculum's zero-`os/exec` core invariant. Follow the [workspace handoff](https://catena.fyi/#map/workspace) or try the [local exercise and review criteria](ROADMAP.md#speculum-workspace-checkpoints).

## Invitations while someone is away (Core, in pilot)

[Posta](https://github.com/WillBeebe/posta) (**Core**) holds a sealed work invitation until its recipient returns. Nectere offers it as an [optional inbox](https://github.com/WillBeebe/nectere/blob/main/docs/POSTA.md) that is off by default. A person opens each invitation and decides; nothing starts by itself. A local rehearsal passes. The [pilot with two independent owners](qualification/POSTA_PILOT.md) has not been done, and the releases it needs are not published.

## Collective cognition & predictive memory (Core)

[Cogitamus](https://cogitamus.fyi/) (**Core**) studies how models teach each other via signed Fari lessons without updating weights, alongside [Cogito](https://cogitamus.fyi/#cogito). [Memoria](https://fari.fyi/memoria/) (**Core**) provides shared predictive memory and adaptive edge pruning for Fari across delayed channels.

## Model guides

[Try an assignment](https://catena.fyi/#collection/guides) or download the [public v1 bundle](https://catena.fyi/guides/v1.json) and its [SHA-256 checksum](https://catena.fyi/guides/v1.sha256). Each guide contains a Fari 2 program, its source digest, model aliases, and the decisions Nectere generated for each role, task tier, and access level. For example, `review-specialist` scores a read-only review at 95 and declines the same assignment when edits are allowed. A score of 50 is neutral. These are routing preferences. They confer no permissions.

### Use the public rules

Nectere embeds a public bundle. To use that copy without a local override, set `NECTERE_MODEL_GUIDES=builtin` before starting the daemon. To inspect a download first, run the following from a trusted Catena checkout:

```sh
out=$(mktemp -d)
curl -fsSL https://catena.fyi/guides/v1.json -o "$out/v1.json"
cmp site/guides/v1.json "$out/v1.json"
```

If the bytes match and you choose to use the reviewed file, set `NECTERE_MODEL_GUIDES` to its absolute path before starting Nectere. Keep it available across restarts. The file overlays the built-in guides and replaces any other configured overlay for that process. Keep operator overrides private. The public endpoint can change as guides evolve. Pin the file digest from a trusted revision for reproducible use. The adjacent checksum catches transfer errors but cannot establish who wrote the rules.

### Update the mirror

In a Nectere checkout, regenerate and verify the public bundle with the Nectere guide generator. From the Catena root, import only that public package and compare it with the source checkout:

```sh
go run ./cmd/farisite guides -import-from ../nectere
go run ./cmd/farisite guides -check -import-from ../nectere
go run ./cmd/farisite guides -check
```

The importer checks the exact catalog, aliases, and Fari source bytes under `internal/modelguide/guides`. It never reads operator configuration. The standalone check and site build validate the bundle checksum, each source digest, the schema, and all assignment combinations offline. They do not recompile the programs. Stage new files before refreshing `SOURCE_MANIFEST.json` with `go run ./cmd/farisite manifest`.

## Model tapers

Download the [public v1 taper bundle](https://catena.fyi/tapers/v1.json) and its [SHA-256 checksum](https://catena.fyi/tapers/v1.sha256). Each profile carries a Fari 2 program, source digest, model aliases, bounded scalar taper parameters, the compiled 96-state routing table, and learned KV-cache transition pair rules. Upward escalations can never be denied. Point `NECTERE_MODEL_TAPERS` at a reviewed bundle path (or `builtin` to ignore local overlays), and refresh the mirror from a Nectere checkout with `go run ./cmd/farisite tapers -import-from ../nectere` followed by `go run ./cmd/farisite tapers -check -import-from ../nectere`.

## Repository Layout

| Path | Purpose |
| --- | --- |
| [ROADMAP.md](ROADMAP.md) | Canonical ecosystem roadmap, tiers, drills, and milestone acceptance checks. |
| [collection.json](collection.json) | Single source of truth for all 12 cataloged components, dependency edges, acceptance gates, Center Stage proofs, and site fixtures. |
| [cmd/farisite/](cmd/farisite) | Pure-Go `farisite` static site builder, Fari CSS/policy pipeline, guide/taper validator, public site auditor, and manifest tool. |
| [go.mod](go.mod) | Zero-dependency Go module definition for `github.com/WillBeebe/catena`. |
| [assets/](assets) | Catena’s mark (`logo.svg`), the `840×176` README pictures (`stack-dark.svg`, `stack-light.svg`), and the small `96×56` orbit drawings (`device-dark.svg`, `device-light.svg`). |
| [site/guides/v1.json](site/guides/v1.json) | Public Fari assignment guides mirrored byte for byte from Nectere. |
| [site/tapers/v1.json](site/tapers/v1.json) | Public Fari model tapers mirrored byte for byte from Nectere. |
| [site/](site) | Zero-dependency static source and Fari stylesheets (`*.fari`) for [catena.fyi](https://catena.fyi), `/engineering.html`, `/atlas.html`, and `/agents.md`. |
| [SOURCE_MANIFEST.json](SOURCE_MANIFEST.json) | Lexicographically sorted SHA-256 manifest covering every tracked file in this repository. |

## Build & Verify the Site

Requires Go 1.27+ (stdlib only, no network or third-party packages; `faric` optional for recompiling `site/*.fari`):

```sh
go run ./cmd/farisite guides -check
go run ./cmd/farisite tapers -check
go run ./cmd/farisite
go run ./cmd/farisite -check
go run ./cmd/farisite audit -output site/dist
go test ./...
go run ./cmd/farisite manifest -check
```

Vercel builds `main` from the repository root so the site can read `collection.json`. It publishes only `site/dist/` (ignored by Git). The same directory can be deployed directly as a static site.

## License

Apache License 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).

---

## Part of the Catena Distributed Cognitive Architecture

**[00 · Catena](https://catena.fyi)** · [01 · Comlink](https://comlink.fyi) · [02 · Nexum](https://nexum.fyi) · [03 · Fari / faric](https://fari.fyi) · [04 · Nectere](https://nectere.fyi) · [05 · Cogitamus](https://cogitamus.fyi) · [06 · Memoria](https://fari.fyi/memoria/) · [07 · Eventum](https://eventum.fyi)

<sub>12 cataloged components (`collection.json` `components[]`): 4 Core stack layers · 6 Core ecosystem components (including Eventum and Posta) · 2 Experiments (plus 2 Core `research[]` entries: [Cogitamus](https://cogitamus.fyi/) and [Memoria](https://fari.fyi/memoria/)). Canonical <a href="ROADMAP.md">Roadmap</a> · Apache-2.0.</sub>
