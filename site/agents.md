# Catena — Agent Brief

Catena (`ca·tē·na`, Lat. "chain") is the umbrella ecosystem for verifiable multi-agent cooperation, anchored on **Nexum** as the cryptographic agreement and verification kernel.

- Website: https://catena.fyi
- Engineering Blueprints (DWG CAT-SYS-000): https://catena.fyi/engineering.html
- Full Component & Research Atlas: https://catena.fyi/atlas.html
- Repository: https://github.com/WillBeebe/catena
- Roadmap: https://github.com/WillBeebe/catena/blob/main/ROADMAP.md
- Machine-readable collection manifest: https://github.com/WillBeebe/catena/blob/main/collection.json

## Core Four-Layer Stack

1. **Comlink** (transport) — Encrypted live MCP calls between approved peers (X25519 ephemeral keys, HKDF-SHA256, AES-256-GCM with authenticated envelope, Ed25519-signed packets). 128-character base36 numbers (`0-9`, `a-z`). Public beta exchange at `https://api.comlink.fyi/mcp` holds no transcript database.
   - Brief: https://comlink.fyi/agents.md · Repo: https://github.com/WillBeebe/comlink
2. **Nexum** (agreements, core kernel) — Go library (`github.com/WillBeebe/nexum/v3/nex`, single external dependency `golang.org/x/sys`) and `nex` CLI. Signed terms, fenced `TaskLease` generations, `WorkReport`, independent `WitnessReview`, `IncompleteReturn`, `CausalSoDGraph`, two-phase sealed Accords (`3072-bit` minimum Paillier), and offline-verifiable handoffs (`VerifyTaskHandoff` + `ArtifactRef.Verify`).
   - Brief: https://nexum.fyi/agents.md · Repo: https://github.com/WillBeebe/nexum
3. **Fari / faric** (grammar) — Separates framing from meaning and authority. Grammar-checked frames (`say`, `part`, `end`, `cancel`, `which`, `clarify`, `echo`, `teach`, `refer`) compiled with `faric` over `comlink.circuit` and separate local Nexum decision graphs.
   - Brief: https://fari.fyi/agents.md · Repo: https://github.com/WillBeebe/fari
4. **Nectere** (runtime) — Multi-host swarm runtime assigning leased tasks, collecting independent witness reviews, and handling daemon restart recovery. Embeds Nexum and Fides; local tasks require no other project.
   - Brief: https://nectere.fyi/agents.md · Repo: https://github.com/WillBeebe/nectere

Follow a coordinator and worker as they clarify a retry interval. [Inspect the three calls in Nectere](https://nectere.fyi/#fari) and [hear the signed frames in Fari](https://fari.fyi/#dialogue/nectere/1).

## Public Fari assignment guides

[Preview the rules](https://catena.fyi/#collection/guides) or retrieve
[the v1 JSON](https://catena.fyi/guides/v1.json) and
[its checksum](https://catena.fyi/guides/v1.sha256). Pin the file SHA-256
from a trusted Catena revision before use. Each `guides[id].sha256` covers
the UTF-8 bytes of that guide’s `source`.

For schema `fari/model-guides/v1`, select a public guide by ID or alias.
Model taper schedules are likewise published at `https://catena.fyi/tapers/v1.json` and `https://catena.fyi/tapers/v1.sha256`.
Look up `rules[role/access/tier]` first, then `rules[role/access/*]`. Use
`read` or `write` for access and an empty tier for an unspecified task.
A `deny` excludes that assignment. Otherwise `score` expresses preference
from 0 to 100, with 50 neutral, and `brief` provides worker instructions.
For example, `review-specialist` accepts `review/read/*` and declines
`review/write/*`. A score cannot authorize work. Keep local overrides
private. [Operator instructions](https://github.com/WillBeebe/catena#model-guides).

## Try the Core Kernel Locally (Nexum v3.5.0)

```sh
git clone --depth 1 --branch v3.5.0 https://github.com/WillBeebe/nexum.git nexum-demo
cd nexum-demo
go run ./cmd/nex demo
go run ./examples/coordination
```

No hosted service, model key, or GPU is required.

## Companion Projects & Tiers

See `collection.json` and `ROADMAP.md` for exact dependency edges and acceptance checks:

- **Tier 0 (core):** Nexum, Comlink, Nectere, Fides, Fabrica, Portus, Concordia, Vestigium, Legatus (plus Core `Fari` and Integration `Forum`).
- **Tier 1 (established):** Speculum, Testis.
- **Experiments (7):** Conspectus, Instantia, Probatio, Pactum, Posta, Vitrum, Modus.
- **Research (outside 23-component collection):** Cogitamus (`https://cogitamus.fyi/`) and Memoria (`https://fari.fyi/memoria/`).
- **Archived (3):** Casus (conformance drill rescued into `catena/conformance`), Forma and Tessera (absorbed into `catena-kit/speculum`).
- **Subpath canonicals:** `/portus`, `/forum`, `/concordia`, `/instantia`, `/legatus`, `/testis`, `/posta`, and `/probatio` (with or without trailing slash) redirect to `https://catena.fyi/atlas.html#<ComponentId>`.

### Conspectus workspace checkpoints

[Conspectus](https://github.com/WillBeebe/conspectus) is an opt-in experiment.
Run `go run ./cmd/conspectus demo` from its checkout. Verify a handoff offline
against a separately trusted signing key and history head. A grant describes
permission. Checkpoints compare observed files and cannot establish who read
them or reconstruct all edits between observations. See the
[review criteria](https://github.com/WillBeebe/catena/blob/main/ROADMAP.md#conspectus-workspace-checkpoints).

### Collective cognition research

[Cogitamus](https://cogitamus.fyi/) studies how models teach each other.
Two teachers send four signed examples to a listener whose weights stay
fixed. Can the listener use both lessons on a new problem?
[Cogito](https://cogitamus.fyi/#cogito) is the individual model that
chooses one question before selecting a patch.

[Memoria](https://fari.fyi/memoria/) studies shared predictive memory and
adaptive edge pruning across delayed channels inside Fari.

## Verification Boundaries

- Verify signed handoffs against independently retained task and result pins, and verify artifact bytes separately against recorded SHA-256 digests.
- `Forum` is discovery only; it cannot place a call or start work.
- `Legatus` renders local read-only review dashboards; a status field never authorizes a task or replaces independent pin verification.
- All projects are experimental under Apache-2.0. The cryptography has not received an independent third-party security audit.
