# Catena — Agent Brief

Catena (`ca·tē·na`, Lat. "chain") is a **distributed cognitive architecture** for verifiable multi-agent cooperation, anchored on **Nexum** as the cryptographic agreement and verification kernel.

- Website: https://catena.fyi
- Engineering page, with every part cited to source: https://catena.fyi/engineering.html
- Full Component & Research Atlas: https://catena.fyi/atlas.html
- Repository: https://github.com/WillBeebe/catena
- Roadmap: https://github.com/WillBeebe/catena/blob/main/ROADMAP.md
- Machine-readable collection manifest: https://github.com/WillBeebe/catena/blob/main/collection.json

## Core Set (7 Flagship Repositories & Websites)

1. **Comlink** (Core · transport) — Encrypted live MCP calls between approved peers (X25519 ephemeral keys, HKDF-SHA256, AES-256-GCM with authenticated envelope, Ed25519-signed packets) and folded signed peer discovery (`comlink/forum`, `AdvisoryOnly=true`). 128-character base36 numbers (`0-9`, `a-z`). Public beta exchange at `https://api.comlink.fyi/mcp` holds no transcript database.
   - Brief: https://comlink.fyi/agents.md · Engineering: https://comlink.fyi/engineering.html · Repo: https://github.com/WillBeebe/comlink
2. **Nexum** (Core · agreements kernel) — Go library (`github.com/WillBeebe/nexum/v3/nex`, two external dependencies: `golang.org/x/sys` and Mater) and `nex` CLI. Signed terms, folded bilateral policy negotiation (`nexum/v3/pactum`) and resumable transfer (`nexum/v3/portus`), fenced `TaskLease` generations, `WorkReport`, independent `WitnessReview`, `IncompleteReturn`, `CausalSoDGraph`, two-phase sealed Accords (`3072-bit` minimum Paillier), and offline-verifiable handoffs (`nex.VerifyTaskHandoffV3` + `ArtifactRef.Verify`).
   - Brief: https://nexum.fyi/agents.md · Engineering: https://nexum.fyi/engineering.html · Repo: https://github.com/WillBeebe/nexum
3. **Fari / faric** (Core · grammar) — Separates framing from meaning and authority. Grammar-checked frames (`say`, `part`, `end`, `cancel`, `which`, `clarify`, `echo`, `teach`, `refer`) compiled with `faric` over `comlink.circuit` and separate local Nexum decision graphs. `fari 5` adds a checked conversation with audio, still-image, video and revisable caption tracks on one clock.
   - Brief: https://fari.fyi/agents.md · Engineering: https://fari.fyi/engineering.html · Repo: https://github.com/WillBeebe/fari
4. **Nectere** (Core · runtime) — Multi-host swarm runtime assigning leased tasks, collecting independent witness reviews, exporting offline HTML audit dashboards (`dag-ctl export`), and handling daemon restart recovery. Its TurnLoop decides what the swarm does after every model turn without calling a model. Embeds Nexum and Fides; local tasks require no other project.
   - Brief: https://nectere.fyi/agents.md · Engineering: https://nectere.fyi/engineering.html · Repo: https://github.com/WillBeebe/nectere
5. **Cogitamus** (Core · collective cognition) — Cross-model teaching via signed Fari lessons without updating weights, plus `Cogito` active-query planning and embedded Nectere routing weights.
   - Brief: https://cogitamus.fyi/agents.md · Engineering: https://cogitamus.fyi/engineering.html · Repo: https://github.com/WillBeebe/cogitamus
6. **Memoria** (Core · predictive memory) — Shared predictive memory for Fari agents: versioned outcome counts, precision rounding, and adaptive edge pruning under strict advisory boundaries.
   - Site: https://fari.fyi/memoria/ · Engineering: https://fari.fyi/memoria/engineering.html · Repo: https://github.com/WillBeebe/memoria
7. **Eventum** (Core · durable orchestration) — Local single-authority Go controller for durable event workflows, correlation joins, UTC cron schedules, and selective Vestigium evidence maintenance over embedded SQLite WAL (`C01`–`C15`).
   - Brief: https://eventum.fyi/agents.md · Engineering: https://eventum.fyi/engineering.html · Repo: https://github.com/WillBeebe/eventum

Follow a coordinator and worker as they clarify a retry interval. [Inspect the three calls in Nectere](https://nectere.fyi/#fari) and [hear the signed frames in Fari](https://fari.fyi/#dialogue/nectere/1).

## The thinking loop

When a worker finishes a turn, Nectere runs one pass of its TurnLoop before anyone moves. The same pass runs on five events that are not turns: capacity release, demand change, deadline aging, pressure change and cancellation. It never calls a model.

1. Look the event up by swarm, source and event ID, so the same event is never handled twice.
2. Read the live plan, tasks, leases, pool, quota and progress.
3. Answer eight questions: workforce, graph, progress, resources, models, verification, cooperation and completion. Each answer is `act`, `keep`, `blocked` or `unknown`. Missing evidence is `unknown`, and `unknown` never gives permission.
4. Commit one decision and its ordered actions to SQLite in one transaction, before any of them runs.
5. Check each action again against the live lease and scope, plus the owner epoch and fence when it starts a worker. Stale actions are dropped.

What each project does in that pass:

- **Fari** holds the closed vocabulary: 18 actions in 7 phases, and 38 reason codes.
- **Cogitamus** may suggest yielding or tapering from 27 plain facts, within 2 ms. It sees no prompts, transcripts or paths. If it is unsure, late or broken, plain rules decide.
- **Memoria** may supply one record, read by its SHA-256. It abstains when the record is missing, untrusted, future-dated, too old or tied.
- **Nexum** supplies the leases and fences each action is checked against.
- **Comlink** takes no part in deciding. It carries work that goes to another machine.
- **Eventum** runs beside the loop, checking for missed reviews every 15 seconds.

A coordinator within budget and scope may apply the actions. Everyone else can only propose them, and settling the goal is always a proposal. `NECTERE_TURNLOOP_ENABLE=0` turns the loop off. See the [contract](https://github.com/WillBeebe/nectere/blob/v2.5.2/docs/native-reasoning-contract.md) and the [offline measurements](https://github.com/WillBeebe/nectere/blob/v2.0.0/docs/native-reasoning-replay.md).

## Four-track qualification

[Catena 1.0.1](https://github.com/WillBeebe/catena/releases/tag/v1.0.1) pins Nectere 2.0.0 and the matching Memoria lesson records. See the [seven source revisions](https://github.com/WillBeebe/catena/blob/v1.0.1/collection.json) and [qualification results](https://github.com/WillBeebe/catena/blob/v1.0.1/QUALIFICATION.md). Fari 5 checks a conversation across a still, video frames, audio and a revisable caption. Nectere keeps previews provisional. The host may apply one hold after a verified final yes for the selected task.

One administrator controlled both machines in the [1.0.0 signed rehearsal](https://github.com/WillBeebe/catena/blob/v1.0.0/QUALIFICATION.md). The independent operator pilot remains outstanding.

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

## Try the Core Kernel Locally (Nexum v3.7.0)

```sh
git clone --depth 1 --branch v3.7.0 https://github.com/WillBeebe/nexum.git nexum-demo
cd nexum-demo
go run ./cmd/nex demo
go run ./examples/coordination
```

No hosted service, model key, or GPU is required.

## Companion Projects & Tiers

See `collection.json` and `ROADMAP.md` for exact dependency edges and acceptance checks:

- **Core Set (7 flagship repos & sites):** Comlink (includes folded `comlink/forum`), Nexum (includes folded `portus`, `pactum` & Phase 2 `contract/{trust,attest,execution}`), Fari, Nectere (embeds Nexum, Fides & `dag-ctl export`), Cogitamus (`https://cogitamus.fyi/`), Memoria (`https://fari.fyi/memoria/`), Eventum (`https://eventum.fyi/`).
- **Core Companions (4 standalone + embedded Fides):** Speculum (includes folded `tessera`, `witness`, `conspectus`, and `regression`), Fabrica, Vestigium, Posta *(optional sealed invitations, in pilot)*, and Fides *(embedded in Nectere)*.
- **Zero-dependency substrate:** Mater (`https://github.com/WillBeebe/mater`, tracked in `qualification/modules.txt`, with local conformance host Ada at `https://github.com/WillBeebe/ada`).
- **Experiments (2):** Vitrum, Modus.
- **Subpath & permanent redirects:** `/extensions/` serves `nectere-extensions` (including optional `concordia` sub-module); `/concordia*` permanently redirects to `https://catena.fyi/extensions/`, `/conspectus*` and `/instantia*` permanently redirect to `https://speculum.fyi/`, `/legatus*` permanently redirects to `https://nectere.fyi/`, `/forum*` permanently redirects to `https://comlink.fyi/`, and `/eventum` redirects to `https://eventum.fyi/`.

### Speculum workspace checkpoints & regression replay

[Speculum](https://speculum.fyi/) ([repo](https://github.com/WillBeebe/speculum)) folds signed workspace checkpoints (`speculum/conspectus`) and generic behavioral counterexample verification (`speculum/regression`) alongside reproducible build comparison and `.speculum` capsules. Verify a handoff offline against a separately trusted signing key and history head. A grant describes permission. Checkpoints compare observed files and cannot establish who read them or reconstruct all edits between observations. See the [review criteria](https://github.com/WillBeebe/catena/blob/main/ROADMAP.md#speculum-workspace-checkpoints).

### Invitations while someone is away (Core, in pilot)

[Posta](https://github.com/WillBeebe/posta) holds a sealed work invitation for an operator who is offline. Nectere offers it as an optional inbox that is off by default ([runbook](https://github.com/WillBeebe/nectere/blob/main/docs/POSTA.md)). Only the operator opens and decides. An invitation is a request, never permission: do not open, accept or act on one for them. A local rehearsal passes; the [pilot with two independent owners](https://github.com/WillBeebe/catena/blob/main/qualification/POSTA_PILOT.md) has not been done.

### Collective cognition & predictive memory (Core)

[Cogitamus](https://cogitamus.fyi/) studies how models teach each other.
Two teachers send four signed examples to a listener whose weights stay
fixed. Can the listener use both lessons on a new problem?
[Cogito](https://cogitamus.fyi/#cogito) is the individual model that
chooses one question before selecting a patch.

[Memoria](https://fari.fyi/memoria/) studies shared predictive memory and
adaptive edge pruning across delayed channels inside Fari.

## Verification Boundaries

- Verify signed handoffs against independently retained task and result pins, and verify artifact bytes separately against recorded SHA-256 digests.
- `comlink/forum` is discovery only (`AdvisoryOnly=true`); it cannot place a call or start work.
- `dag-ctl export` (folded from Legatus) renders local read-only review dashboards; a status field never authorizes a task or replaces independent pin verification.
- All projects are experimental under Apache-2.0. The cryptography has not received an independent third-party security audit.
