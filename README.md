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

## Repository Layout

| Path | Purpose |
| --- | --- |
| [ROADMAP.md](ROADMAP.md) | Canonical ecosystem roadmap, tiers, drills, and milestone acceptance checks (promoted from `WillBeebe/nexum/docs/ECOSYSTEM_ROADMAP.md`). |
| [collection.json](collection.json) | Single source of truth for the 20 components, dependency edges, acceptance gates, Center Stage proofs, and site fixtures. |
| [assets/](assets) | Shared Catena mark (`logo.svg`) and light/dark four-layer stack diagrams. |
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
