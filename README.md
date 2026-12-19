<p align="center">
  <img src="assets/logo.svg" width="72" height="72" alt="Catena" />
</p>

<h1 align="center">Catena</h1>

<p align="center">
  <em>ca·tē·na</em> (Lat. “chain”) — <strong>Your machine. Their machine. Zero blind trust on the wire.</strong><br />
  Infrastructure for verifiable multi-agent cooperation — umbrella roadmap, collection atlas, conformance suite, and model bundles anchored on <a href="https://nexum.fyi">Nexum</a> <code>v3.5.0</code>.
</p>

<p align="center">
  <a href="https://catena.fyi">Website</a> ·
  <a href="https://catena.fyi/engineering.html">Blueprints</a> ·
  <a href="https://catena.fyi/#collection">Collection (23)</a> ·
  <a href="ROADMAP.md">Roadmap</a> ·
  <a href="collection.json">Collection Manifest</a> ·
  <a href="https://catena.fyi/#collection/guides">Model Guides</a> ·
  <a href="site/agents.md">Agent Brief</a> ·
  <a href="https://comlink.fyi">Comlink</a> ·
  <a href="https://nexum.fyi">Nexum</a> ·
  <a href="https://fari.fyi">Fari</a> ·
  <a href="https://nectere.fyi">Nectere</a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/stack-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="assets/stack-light.svg" />
    <img src="assets/stack-dark.svg" width="840" alt="Catena architectural stack blueprint highlighting all four core layers: Comlink encrypted transport, Nexum verifiable agreements, Fari grammar and faric compiler, and Nectere multi-agent swarms" />
  </picture>
</p>

---

Two operators should be able to agree on a job, do the work on their own machines, and check each other’s results. Each operator decides which tests may run and which evidence may leave their machine.

Catena carries the shared [roadmap](ROADMAP.md), machine-readable [`collection.json`](collection.json) taxonomy, rescued five-project fault-injection harness ([`conformance/`](conformance)), mirrored public Fari guides/tapers, and showcase ([catena.fyi](https://catena.fyi)) so **[Nexum](https://github.com/WillBeebe/nexum)** can stay focused as the minimal cryptographic agreement and verification kernel underneath everything.

> [!NOTE]
> **Umbrella Core (`v3.5.0`)** · **[Apache-2.0](LICENSE)** · Python `3.10+` stdlib site build (zero network or third-party packages). Experimental infrastructure: assess production readiness and support separately for each repository. None of the cryptography has received an independent third-party security audit.

## Core Stack

| Layer | Project | Role | Links |
| --- | --- | --- | --- |
| `01 · Transport` | **Comlink** | Encrypted live MCP calls between approved peers (`X25519`, `HKDF-SHA256`, `AES-256-GCM`, `Ed25519`), `CLKD\x02` binary data channels, and a RAM-only Elixir/OTP switch with no transcript DB (`v1.4.0`). | [comlink.fyi](https://comlink.fyi) · [blueprints](https://comlink.fyi/engineering.html) · [repo](https://github.com/WillBeebe/comlink) |
| `02 · Agreements` | **Nexum** | Core Go kernel (`v3.5.0`, single external dep `golang.org/x/sys`): signed terms, bilateral sessions, generation-fenced leases, witness reviews, sealed Accords, BFT epoch commits, and offline-verifiable handoffs. | [nexum.fyi](https://nexum.fyi) · [blueprints](https://nexum.fyi/engineering.html) · [repo](https://github.com/WillBeebe/nexum) |
| `03 · Grammar` | **Fari / faric** | Separates framing from meaning and authority; compact grammar-checked frames (`fari/stream/v0`, `v1`), 64-pitch acoustic spelling, Gorilla `.ftm` timelines, and the multi-target `faric` compiler (`wire/cmd/faric`). | [fari.fyi](https://fari.fyi) · [blueprints](https://fari.fyi/engineering.html) · [repo](https://github.com/WillBeebe/fari) |
| `04 · Runtime` | **Nectere** | Multi-host swarms, live task graphs, leased workspaces, 43 shipped agents, 35 `nex_*` MCP tools, independent witness reviews, and restart recovery. Embeds Nexum, Fides, and in-process Cogitamus routing. | [nectere.fyi](https://nectere.fyi) · [blueprints](https://nectere.fyi/engineering.html) · [repo](https://github.com/WillBeebe/nectere) |

## Ecosystem Taxonomy (`collection.json`)

Catena registers **23 cataloged components** in `components[]` (`4` core layers + `16` active non-layer components + `3` archived), alongside **2 research satellites** ([Cogitamus](https://cogitamus.fyi/) and [Memoria](https://fari.fyi/memoria/)) listed separately in `collection.json` `research[]`:

| Layer / Tier | Count | Components | Canonical Surface |
| --- | ---: | --- | --- |
| **Core Stack (`layers[]`)** | **4** | `Comlink` (`Tier 0`), `Nexum` (`Tier 0`), `Fari` (`Core`, includes `faric`), `Nectere` (`Tier 0`) | [comlink.fyi](https://comlink.fyi) · [nexum.fyi](https://nexum.fyi) · [fari.fyi](https://fari.fyi) · [nectere.fyi](https://nectere.fyi) |
| **Non-Layer Tier 0** | **6** | `Fides` *(embedded in Nectere)*, `Fabrica`, `Portus`, `Concordia`, `Vestigium`, `Legatus` | [fides.fyi](https://fides.fyi) · [fabrica.fyi](https://fabrica.fyi) · [vestigium.fyi](https://vestigium.fyi) · [Collection](https://catena.fyi/#collection) |
| **Tier 1** | **2** | `Speculum` *(consolidated in `catena-kit/speculum`)*, `Testis` | [speculum.fyi](https://speculum.fyi) · [Collection](https://catena.fyi/#collection) |
| **Integration** | **1** | `Forum` *(signed peer discovery, `AdvisoryOnly=true`, zero authority)* | [Collection](https://catena.fyi/#collection) |
| **Experiment** | **7** | `Conspectus`, `Instantia`, `Probatio`, `Pactum`, `Posta`, `Vitrum` *(Fari 4 → Swift 6)*, `Modus` *(Fari 4 → Swift 6)* | [pactum.fyi](https://pactum.fyi) · [ROADMAP.md](ROADMAP.md) |
| **Archived** | **3** | `Casus` *(drill moved to [`conformance/`](conformance))*, `Tessera` & `Forma` *(absorbed into `catena-kit/speculum`)* | [conformance/](conformance) · [catena-kit](https://github.com/WillBeebe/catena-kit) |

## Architecture & Blueprints

Inspect the interactive four-theme architectural schematics (Cyanotype, Vellum, Mechanics, Slate CAD) on [catena.fyi/engineering.html](https://catena.fyi/engineering.html):

| Schematic / Artifact | Focus | Reference |
| --- | --- | --- |
| **Stack Architecture (`CAT-00`)** | Four-layer data, control, and proof boundaries from Comlink circuits to Nectere task leases | [catena.fyi/engineering.html](https://catena.fyi/engineering.html) |
| **Rescued Conformance (`conformance/`)** | Five-project fault-injection drill (`cooperate.py`) and pinned workflow (`cooperation.yml`) from archived Casus | [conformance/](conformance) |
| **Model Guides & Tapers** | Mirrored public Fari 2 assignment guides and 96-state tapering bundles | [`site/guides/v1.json`](site/guides/v1.json) · [`site/tapers/v1.json`](site/tapers/v1.json) |
| **Reproducible Manifest** | Lexicographically sorted SHA-256 manifest covering every tracked file in this repository | [`SOURCE_MANIFEST.json`](SOURCE_MANIFEST.json) |

## Workspace evidence experiment

[Conspectus](https://github.com/WillBeebe/conspectus) compares signed observations of the files in a leased task’s scope. Follow the [workspace handoff](https://catena.fyi/#map/workspace) or try the [local exercise and review criteria](ROADMAP.md#conspectus-workspace-checkpoints).

## Collective cognition research

[Cogitamus](https://cogitamus.fyi/) studies how models teach each other. Two teachers send four signed examples to a listener whose weights stay fixed. Can the listener use both lessons on a new problem? [Cogito](https://cogitamus.fyi/#cogito) is the individual model that chooses one question before selecting a patch.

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
python3 -B site/model_guides.py --import-from ../nectere
python3 -B site/model_guides.py --check --import-from ../nectere
python3 -B site/model_guides.py --check
```

The importer checks the exact catalog, aliases, and Fari source bytes under `internal/modelguide/guides`. It never reads operator configuration. The standalone check and site build validate the bundle checksum, each source digest, the schema, and all assignment combinations offline. They do not recompile the programs. Stage new files before refreshing `SOURCE_MANIFEST.json` with `python3 scripts/refresh_manifest.py`.

## Model tapers

Download the [public v1 taper bundle](https://catena.fyi/tapers/v1.json) and its [SHA-256 checksum](https://catena.fyi/tapers/v1.sha256). Each profile carries a Fari 2 program, source digest, model aliases, bounded scalar taper parameters, the compiled 96-state routing table, and learned KV-cache transition pair rules. Upward escalations can never be denied. Point `NECTERE_MODEL_TAPERS` at a reviewed bundle path (or `builtin` to ignore local overlays), and refresh the mirror from a Nectere checkout with `python3 -B site/model_tapers.py --import-from ../nectere` followed by `python3 -B site/model_tapers.py --check --import-from ../nectere`.

## Repository Layout

| Path | Purpose |
| --- | --- |
| [ROADMAP.md](ROADMAP.md) | Canonical ecosystem roadmap, tiers, drills, and milestone acceptance checks. |
| [collection.json](collection.json) | Single source of truth for all 23 cataloged components, dependency edges, acceptance gates, Center Stage proofs, and site fixtures. |
| [conformance/](conformance) | Rescued five-project fault-injection drill (`cooperate.py`) and pinned workflow (`cooperation.yml`) from archived Casus. |
| [assets/](assets) | Shared Catena mark (`logo.svg`) and light/dark `840×176` four-layer stack blueprint banners. |
| [site/guides/v1.json](site/guides/v1.json) | Public Fari assignment guides mirrored byte for byte from Nectere. |
| [site/tapers/v1.json](site/tapers/v1.json) | Public Fari model tapers mirrored byte for byte from Nectere. |
| [site/](site) | Zero-dependency static source for [catena.fyi](https://catena.fyi), `/engineering.html`, and `/agents.md`. |
| [SOURCE_MANIFEST.json](SOURCE_MANIFEST.json) | Lexicographically sorted SHA-256 manifest covering every tracked file in this repository. |

## Build & Verify the Site

Requires Python 3.10+ (stdlib only, no network or third-party packages):

```sh
python3 -B site/model_guides.py --check
python3 -B site/model_tapers.py --check
python3 site/build.py
python3 -B -m unittest discover -s site
python3 scripts/refresh_manifest.py --check
```

Vercel builds `main` from the repository root so the site can read `collection.json`. It publishes only `site/dist/` (ignored by Git). The same directory can be deployed directly as a static site.

## License

Apache License 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).

---

## Part of the Catena Ecosystem

**[00 · Catena](https://catena.fyi)** · [01 · Comlink](https://comlink.fyi) · [02 · Nexum](https://nexum.fyi) · [03 · Fari / faric](https://fari.fyi) · [04 · Nectere](https://nectere.fyi)

<sub>23 cataloged components (`collection.json` `components[]`): 4 core layers · 6 Tier 0 tools · 2 Tier 1 tools · 1 Integration · 7 Experiments · 3 Archived (plus 2 `research[]` entries: [Cogitamus](https://cogitamus.fyi/) and [Memoria](https://fari.fyi/memoria/)). Canonical <a href="ROADMAP.md">Roadmap</a> · <a href="https://github.com/WillBeebe/comlink">Comlink</a> · Apache-2.0.</sub>
