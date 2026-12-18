<p align="center">
  <img src="assets/logo.svg" width="72" height="72" alt="Catena" />
</p>

<h1 align="center">Catena</h1>

<p align="center">
  <strong>Infrastructure for verifiable multi-agent cooperation.</strong><br />
  <em>ca·tē·na</em> (Lat. “chain”) — the umbrella roadmap, collection, and website for the ecosystem anchored on <a href="https://nexum.fyi">Nexum</a>.
</p>

<p align="center">
  <a href="https://catena.fyi">Website</a> ·
  <a href="ROADMAP.md">Roadmap</a> ·
  <a href="collection.json">Collection Manifest</a> ·
  <a href="site/agents.md">Agent Brief</a> ·
  <a href="https://catena.fyi/#collection/guides">Model guides</a> ·
  <a href="https://nexum.fyi">Nexum</a> ·
  <a href="https://comlink.fyi">Comlink</a> ·
  <a href="https://fari.fyi">Fari</a> ·
  <a href="https://nectere.fyi">Nectere</a>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/stack-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="assets/stack-light.svg" />
    <img src="assets/stack-light.svg" alt="Catena four-layer stack: Comlink encrypted transport, Nexum signed agreements and decision graphs at the core, Fari and faric grammar and compiler, and Nectere multi-agent swarms" />
  </picture>
</p>

---

Two operators should be able to agree on a job, do the work on their own machines, and check each other’s results. Each operator decides which tests may run and which evidence may leave their machine.

Catena carries the shared roadmap, cross-project map, and showcase ([catena.fyi](https://catena.fyi)) so **[Nexum](https://github.com/WillBeebe/nexum)** can stay focused as the minimal cryptographic agreement and verification kernel underneath everything.

> [!NOTE]
> **Experimental** · **[Apache-2.0](LICENSE)** · Assess production readiness and support separately for each repository. None of the cryptography has received an independent third-party security audit.

## Core Stack

| Layer | Project | Role | Links |
| --- | --- | --- | --- |
| `01 · Transport` | **Comlink** | Encrypted live MCP calls between approved peers (X25519, HKDF-SHA256, AES-256-GCM, Ed25519). No transcript DB. | [comlink.fyi](https://comlink.fyi) · [repo](https://github.com/WillBeebe/comlink) |
| `02 · Agreements` | **Nexum** | Core kernel: signed terms, bilateral sessions, leases, witness reviews, Accords, and offline-verifiable handoffs. | [nexum.fyi](https://nexum.fyi) · [repo](https://github.com/WillBeebe/nexum) |
| `03 · Grammar` | **Fari / faric** | Separates framing from meaning and authority; compact grammar-checked frames over Nexum decision graphs. | [fari.fyi](https://fari.fyi) · [repo](https://github.com/WillBeebe/fari) |
| `04 · Runtime` | **Nectere** | Multi-host swarms, leased tasks, independent witness reviews, and restart recovery. Embeds Nexum and Fides. | [nectere.fyi](https://nectere.fyi) · [repo](https://github.com/WillBeebe/nectere) |

## Workspace evidence experiment

[Conspectus](https://github.com/WillBeebe/conspectus) compares signed observations
of the files in a leased task’s scope. Follow the [workspace handoff](https://catena.fyi/#map/workspace)
or try the [local exercise and review criteria](ROADMAP.md#conspectus-workspace-checkpoints).

## Collective cognition research

[Cogitamus](https://cogitamus.fyi/) studies how models teach each other.
Two teachers send four signed examples to a listener whose weights stay
fixed. Can the listener use both lessons on a new problem?
[Cogito](https://cogitamus.fyi/#cogito) is the individual model that
chooses one question before selecting a patch.

## Model guides

[Try an assignment](https://catena.fyi/#collection/guides) or download the
[public v1 bundle](https://catena.fyi/guides/v1.json) and its
[SHA-256 checksum](https://catena.fyi/guides/v1.sha256).
Each guide contains a Fari 2 program, its source digest, model aliases and
the decisions Nectere generated for each role, task tier and access level.
For example, `review-specialist` scores a read-only review at 95 and declines
the same assignment when edits are allowed. A score of 50 is neutral.
These are routing preferences. They confer no permissions.

### Use the public rules

Nectere embeds a public bundle. To use that copy without a local override,
set `NECTERE_MODEL_GUIDES=builtin` before starting the daemon. To inspect a
download first, run the following from a trusted Catena checkout.

```sh
out=$(mktemp -d)
curl -fsSL https://catena.fyi/guides/v1.json -o "$out/v1.json"
cmp site/guides/v1.json "$out/v1.json"
```

If the bytes match and you choose to use the reviewed file, set
`NECTERE_MODEL_GUIDES` to its absolute path before starting Nectere.
Keep it available across restarts. The file overlays the built-in guides
and replaces any other configured overlay for that process. Keep operator
overrides private. The public endpoint can change as guides evolve. Pin the
file digest from a trusted revision for reproducible use. The adjacent
checksum catches transfer errors but cannot establish who wrote the rules.

### Update the mirror

In a Nectere checkout, regenerate and verify the public bundle with the
Nectere guide generator. From the Catena root, import only that public
package and compare it with the source checkout.

```sh
python3 -B site/model_guides.py --import-from ../nectere
python3 -B site/model_guides.py --check --import-from ../nectere
python3 -B site/model_guides.py --check
```

The importer checks the exact catalog, aliases and Fari source bytes under
`internal/modelguide/guides`. It never reads operator configuration. The
standalone check and site build validate the bundle checksum, each source
digest, the schema and all assignment combinations offline. They do not
recompile the programs. Stage new files before refreshing
`SOURCE_MANIFEST.json` with `python3 scripts/refresh_manifest.py`.

## Model tapers

Download the [public v1 taper bundle](https://catena.fyi/tapers/v1.json) and its
[SHA-256 checksum](https://catena.fyi/tapers/v1.sha256). Each profile carries a
Fari 2 program, source digest, model aliases, bounded scalar taper parameters,
the compiled 96-state routing table, and learned KV-cache transition pair rules.
Upward escalations can never be denied. Point `NECTERE_MODEL_TAPERS` at a
reviewed bundle path (or `builtin` to ignore local overlays), and refresh the
mirror from a Nectere checkout with `python3 -B site/model_tapers.py --import-from ../nectere`
followed by `python3 -B site/model_tapers.py --check --import-from ../nectere`.

## Repository Layout

| Path | Purpose |
| --- | --- |
| [ROADMAP.md](ROADMAP.md) | Canonical ecosystem roadmap, tiers, drills, and milestone acceptance checks (promoted from `WillBeebe/nexum/docs/ECOSYSTEM_ROADMAP.md`). |
| [collection.json](collection.json) | Single source of truth for the components, dependency edges, acceptance gates, Center Stage proofs, and site fixtures. |
| [conformance/](conformance) | Rescued five-project fault-injection drill (`cooperate.py`) and pinned workflow (`cooperation.yml`) from archived Casus. |
| [assets/](assets) | Shared Catena mark (`logo.svg`) and light/dark four-layer stack diagrams. |
| [site/guides/v1.json](site/guides/v1.json) | Public Fari assignment guides mirrored byte for byte from Nectere. |
| [site/tapers/v1.json](site/tapers/v1.json) | Public Fari model tapers mirrored byte for byte from Nectere. |
| [site/](site) | Zero-dependency static source for [catena.fyi](https://catena.fyi) and `/agents.md`. |
| [SOURCE_MANIFEST.json](SOURCE_MANIFEST.json) | Lexicographically sorted SHA-256 manifest covering every tracked file in this repository. |

## Build & Verify the Site

Requires Python 3.10+ (stdlib only, no network or third-party packages).

```sh
python3 site/build.py
python3 -B -m unittest discover -s site
python3 scripts/refresh_manifest.py --check
```

Vercel builds `main` from the repository root so the site can read `collection.json`. It publishes only `site/dist/` (ignored by Git). The same directory can be deployed directly as a static site.
