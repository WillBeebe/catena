/* Catena (catena.fyi) — interactive client. Zero external dependencies.
 * Examples run locally against pinned fixtures; only the Go binaries verify real handoffs. */
(() => {
  "use strict";

  const $ = (s, r = document) => r.querySelector(s);
  const $$ = (s, r = document) => Array.from(r.querySelectorAll(s));
  const esc = (s) =>
    String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

  const DATA = JSON.parse($("#collection-data").textContent);
  const FIXTURES = JSON.parse($("#fixtures-data").textContent);
  const BY_ID = Object.fromEntries(DATA.components.map((c) => [c.id, c]));

  document.body.classList.add("ready");

  // ── Pure-JS SHA-256 (works identically on https:// and file://) ──────────
  const K = [
    0x428a2f98,0x71374491,0xb5c0fbcf,0xe9b5dba5,0x3956c25b,0x59f111f1,0x923f82a4,0xab1c5ed5,
    0xd807aa98,0x12835b01,0x243185be,0x550c7dc3,0x72be5d74,0x80deb1fe,0x9bdc06a7,0xc19bf174,
    0xe49b69c1,0xefbe4786,0x0fc19dc6,0x240ca1cc,0x2de92c6f,0x4a7484aa,0x5cb0a9dc,0x76f988da,
    0x983e5152,0xa831c66d,0xb00327c8,0xbf597fc7,0xc6e00bf3,0xd5a79147,0x06ca6351,0x14292967,
    0x27b70a85,0x2e1b2138,0x4d2c6dfc,0x53380d13,0x650a7354,0x766a0abb,0x81c2c92e,0x92722c85,
    0xa2bfe8a1,0xa81a664b,0xc24b8b70,0xc76c51a3,0xd192e819,0xd6990624,0xf40e3585,0x106aa070,
    0x19a4c116,0x1e376c08,0x2748774c,0x34b0bcb5,0x391c0cb3,0x4ed8aa4a,0x5b9cca4f,0x682e6ff3,
    0x748f82ee,0x78a5636f,0x84c87814,0x8cc70208,0x90befffa,0xa4506ceb,0xbef9a3f7,0xc67178f2,
  ];
  function sha256(str) {
    const bytes = new TextEncoder().encode(str);
    const bits = bytes.length * 8;
    const pad = new Uint8Array(((bytes.length + 9 + 63) >> 6) << 6);
    pad.set(bytes);
    pad[bytes.length] = 0x80;
    const dv = new DataView(pad.buffer);
    dv.setUint32(pad.length - 4, bits >>> 0, false);
    dv.setUint32(pad.length - 8, Math.floor(bits / 4294967296), false);
    let H = [0x6a09e667,0xbb67ae85,0x3c6ef372,0xa54ff53a,0x510e527f,0x9b05688c,0x1f83d9ab,0x5be0cd19];
    const w = new Uint32Array(64);
    const rr = (x, n) => (x >>> n) | (x << (32 - n));
    for (let i = 0; i < pad.length; i += 64) {
      for (let j = 0; j < 16; j++) w[j] = dv.getUint32(i + j * 4, false);
      for (let j = 16; j < 64; j++) {
        w[j] = (w[j - 16] + (rr(w[j - 15], 7) ^ rr(w[j - 15], 18) ^ (w[j - 15] >>> 3)) + w[j - 7] + (rr(w[j - 2], 17) ^ rr(w[j - 2], 19) ^ (w[j - 2] >>> 10))) >>> 0;
      }
      let [a, b, c, d, e, f, g, h] = H;
      for (let j = 0; j < 64; j++) {
        const t1 = (h + (rr(e, 6) ^ rr(e, 11) ^ rr(e, 25)) + ((e & f) ^ (~e & g)) + K[j] + w[j]) >>> 0;
        const t2 = ((rr(a, 2) ^ rr(a, 13) ^ rr(a, 22)) + ((a & b) ^ (a & c) ^ (b & c))) >>> 0;
        h = g; g = f; f = e; e = (d + t1) >>> 0; d = c; c = b; b = a; a = (t1 + t2) >>> 0;
      }
      H = [(H[0]+a)>>>0,(H[1]+b)>>>0,(H[2]+c)>>>0,(H[3]+d)>>>0,(H[4]+e)>>>0,(H[5]+f)>>>0,(H[6]+g)>>>0,(H[7]+h)>>>0];
    }
    return H.map((x) => x.toString(16).padStart(8, "0")).join("");
  }

  // ── Theme palette (dark default = Mock #1) ───────────────────────────────
  const isLight = () => document.documentElement.getAttribute("data-theme") === "light";
  function pal() {
    if (isLight()) {
      return {
        dark: false, bg: "#ffffff", deep: "#f1f4f9", card: "#f8f9fc", head: "#edf0f6",
        line: "#cfd8e6", soft: "#e2e8f2", ink: "#141c2f", sub: "#313d54", dim: "#506078", mute: "#6b7a92",
        nx: "#5842b8", nxBg: "#f2effc", cl: "#2b63cc", clS: "#215bd7", clBg: "#edf3ff",
        fr: "#b8511e", nc: "#0a7e6b", ncBg: "#e9f8f4",
        ok: "#16a34a", okFg: "#156e35", okBg: "#dcfce7",
        warn: "#d97706", warnFg: "#92400e", warnBg: "#fef3c7",
        err: "#dc2626", errFg: "#991b1b", errBg: "#fee2e2",
        seal: "#7c3aed", sealBg: "#f3e8ff",
        zFill: "rgba(20,28,47,.025)", zStroke: "rgba(20,28,47,.10)", zTxt: "rgba(80,96,120,.55)",
      };
    }
    return {
      dark: true, bg: "#151820", deep: "#0b0e14", card: "#141822", head: "#1b2130",
      line: "#2a3245", soft: "#1f2533", ink: "#e8eaed", sub: "#c8cdd6", dim: "#9aa0a6", mute: "#6e7788",
      nx: "#b6a4ff", nxBg: "#1a1530", cl: "#4f8cff", clS: "#80afff", clBg: "#0f1c2e",
      fr: "#f29a68", nc: "#59d7b3", ncBg: "#0b241f",
      ok: "#22c55e", okFg: "#8be2a8", okBg: "#0f2419",
      warn: "#f59e0b", warnFg: "#fcd07a", warnBg: "#241c0d",
      err: "#ef4444", errFg: "#fca5a5", errBg: "#2a1216",
      seal: "#a855f7", sealBg: "#241638",
      zFill: "rgba(255,255,255,.022)", zStroke: "rgba(255,255,255,.07)", zTxt: "rgba(148,163,184,.36)",
    };
  }
  function compColor(c) {
    if (!isLight()) return c.color;
    return { "#b6a4ff": "#5842b8", "#4f8cff": "#2b63cc", "#80afff": "#215bd7", "#f29a68": "#b8511e", "#59d7b3": "#0a7e6b", "#fbbf24": "#a16207", "#9aa0a6": "#506078" }[c.color] || c.color;
  }

  function layerIcon(name, s = 16, col = "currentColor") {
    const p = {
      nexum: `<svg width="${s}" height="${s}" viewBox="0 0 36 36" fill="none" stroke="${col}" stroke-width="2.9" stroke-linejoin="round" stroke-linecap="round"><path d="m21 15-9-9L1 18l11 12 6-6m-3-3 9 9 11-12L24 6 12 18l3 3"/></svg>`,
      comlink: `<svg width="${s}" height="${s}" viewBox="0 0 36 36" fill="none" stroke="${col}" stroke-width="3" stroke-linecap="round"><path d="M12 9a9 9 0 0 0 0 18M24 9a9 9 0 0 1 0 18M12 16v4m6-10v16m6-10v4"/></svg>`,
      fari: `<svg width="${s}" height="${s}" viewBox="0 0 36 36" fill="none" stroke-width="2.5"><circle cx="13.5" cy="18" r="8" stroke="${col}"/><circle cx="15.8" cy="18" r="4" stroke="${col}"/><circle cx="22.5" cy="18" r="8" stroke="#59d4be"/><circle cx="20.2" cy="18" r="4" stroke="#59d4be"/></svg>`,
      nectere: `<svg width="${s}" height="${s}" viewBox="0 0 36 36" fill="none" stroke="${col}" stroke-width="2.2"><path d="M18 5 31 18 18 31 5 18Z" opacity=".6"/><path d="M18 5v26M5 18h26" opacity=".35"/><circle cx="18" cy="5" r="2.8" fill="${col}"/><circle cx="31" cy="18" r="2.8" fill="${col}"/><circle cx="18" cy="31" r="2.8" fill="${col}"/><circle cx="5" cy="18" r="2.8" fill="${col}"/></svg>`,
      sun: `<svg width="${s}" height="${s}" viewBox="0 0 24 24" fill="none" stroke="${col}" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32 1.41-1.41"/></svg>`,
      moon: `<svg width="${s}" height="${s}" viewBox="0 0 24 24" fill="none" stroke="${col}" stroke-width="2" stroke-linecap="round"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79Z"/></svg>`,
    };
    return p[name] || "";
  }

  // ── Theme toggle ─────────────────────────────────────────────────────────
  const themeBtn = $("#theme-toggle");
  function syncThemeIcon() {
    themeBtn.innerHTML = isLight() ? layerIcon("moon", 15) : layerIcon("sun", 15);
    themeBtn.setAttribute("aria-label", isLight() ? "Switch to dark theme" : "Switch to light theme");
  }
  try {
    if (localStorage.getItem("catena-theme") === "light") document.documentElement.setAttribute("data-theme", "light");
  } catch (_) {}
  syncThemeIcon();
  themeBtn.addEventListener("click", () => {
    const next = isLight() ? "dark" : "light";
    if (next === "light") document.documentElement.setAttribute("data-theme", "light");
    else document.documentElement.removeAttribute("data-theme");
    try { localStorage.setItem("catena-theme", next); } catch (_) {}
    syncThemeIcon();
    redrawAll();
  });

  // ── Agent brief dialog ───────────────────────────────────────────────────
  const dlg = $("#brief-dialog");
  const openBrief = $("#open-brief");
  const copyBrief = $("#copy-brief");
  const closeBrief = $("#close-brief");
  const copyStatus = $("#copy-status");
  openBrief.addEventListener("click", () => { copyStatus.textContent = ""; dlg.showModal(); });
  closeBrief.addEventListener("click", () => dlg.close());
  dlg.addEventListener("click", (e) => { if (e.target === dlg) dlg.close(); });
  copyBrief.addEventListener("click", async () => {
    const text = $("#agent-instructions").value;
    try { await navigator.clipboard.writeText(text); copyStatus.textContent = "Copied"; }
    catch (_) { $("#agent-instructions").select(); copyStatus.textContent = "Selected — press Ctrl/Cmd+C"; }
  });

  // ── 1. WIRE & HANDSHAKE (#wire) ──────────────────────────────────────────
  const WIRE_STEPS = [
    {
      label: "Dial & X25519", colKey: "cl", layer: 0,
      sub: "Comlink ephemeral key exchange across the blind switch",
      title: "Fresh signed X25519 keys establish the circuit",
      body: 'Operator A dials Operator B’s 128-character base36 number. Incoming calls start disabled — B explicitly permits A and chooses to answer. Both handsets contribute fresh, signed X25519 ephemeral keys; <b>HKDF-SHA256</b> derives the circuit key locally. The switch only routes envelopes.',
      lbl: "HANDSHAKE · api.comlink.fyi/mcp",
      wire: "type: comlink.circuit.dial → answer\nsrc:  7k4m-9p2q-0v8n-…-3x8v (128 chars, 0-9a-z)\ndst:  2r9t-4w1c-6h5j-…-8z1b (128 chars, 0-9a-z)\neph:  X25519(a_eph, b_eph) → HKDF-SHA256 → K_circuit\nnote: exchange holds NO history DB, NO transcript API",
    },
    {
      label: "Claim & Lease", colKey: "nx", layer: 1,
      sub: "Signed ProtocolSpec v2 & fenced TaskLease",
      title: "Terms are signed before work begins",
      body: 'A (planner) signs a <b>ClaimRequest</b> under <code class="mono">ClaimSignatureDomain</code> pinning <code class="mono">Generation: 2</code>, <code class="mono">WorkByHeight</code>, <code class="mono">ReturnByHeight</code>, and <code class="mono">RequiredWitnesses</code>. Both handsets persist the envelope in their own local <code class="mono">ProtocolStore</code>.',
      lbl: "ENVELOPE · comlink-agreement-v2",
      wire: 'ProtocolSpec{ Version: 2, Generation: 2,\n  Roles: [owner: A, worker: B, witness: W],\n  WorkByHeight: 24, ReturnByHeight: 28,\n  DissentPolicy: "block" }\nDomain: comlink-agreement-ack/v1 · Ed25519 ✓',
    },
    {
      label: "AES-256-GCM Frame", colKey: "fr", layer: 2,
      sub: "Plaintext sealed locally; switch sees routing headers only",
      title: "Envelope is AAD; payload stays opaque to the switch",
      body: 'B encrypts its <code class="mono">WorkReport</code> (and optional Fari frames) with <b>AES-256-GCM</b> using the routing envelope as associated data, then signs the packet with Ed25519. The switch only sees <code class="mono">src, dst, call_id, seq, len</code> — tampering breaks GCM auth.',
      lbl: "SWITCH VIEW VS. ENDPOINT VIEW",
      wire: 'SWITCH  header: { call_id: "c_81f", seq: 4, len: 312B }\nSWITCH  body:   0x9c4e71a0b3… [AES-256-GCM ciphertext]\nAAD:    authenticated envelope · Ed25519 sig ✓\nHOST A  plain:  WorkReport{ slot:"config", sha256:958c… }',
    },
    {
      label: "Witness Review", colKey: "nc", layer: 3,
      sub: "Disjoint witness key verifies artifact digest & signs review",
      title: "Independent review — or honest incomplete closeout",
      body: 'Witness W (a distinct key, never forked from B’s lineage) checks <code class="mono">ArtifactRef.Verify</code> locally and signs <code class="mono">WitnessReview</code>. Toggle <b>Drop witness</b> above to see what happens at <code class="mono">ReturnByHeight</code>: the owner preserves an <code class="mono">IncompleteReturn</code> instead of faking success.',
      lbl: 'PROTOCOLSTORE.APPLY("review")',
      wire: 'WitnessReview{\n  ReportHash:     sha256:9f2c8b…a410,\n  AssessmentHash: sha256:31de09…77bc,\n  Signer:         ed25519:w_pub (disjoint lineage)\n} → Resolution{ Outcome: "accept" }',
    },
    {
      label: "Portable Handoff", colKey: "seal", layer: 1,
      sub: "Offline-verifiable receipt; idempotent Outbox replay",
      title: "Hang up the call. Keep the proof.",
      body: 'When the Comlink circuit closes, speech is gone from the exchange. Both operators keep a portable JSON handoff verified offline via <code class="mono">VerifyTaskHandoff</code> + <code class="mono">ArtifactRef.Verify</code>. Persistent <code class="mono">Outbox</code> replays exact signed bytes on retry without duplicating receipts.',
      lbl: "OFFLINE VERIFICATION",
      wire: "res, err := nex.VerifyTaskHandoff(\n  handoffBytes, taskID, nex.Hash(result))\nerr = ref.Verify(bytes.NewReader(artifact))\n// No private key, switch, or network required.",
    },
  ];
  let wIdx = 0, wPlaying = true, wTimer = null;

  function endpointSvg(P, x, y, title, num, acc, keyOn, leaseOn, slotTxt, slotCol, slotHi) {
    return `<g transform="translate(${x},${y})">
      <rect width="238" height="168" rx="10" fill="${P.card}" stroke="${acc}" stroke-opacity=".5" stroke-width="1.3"/>
      <rect width="238" height="30" rx="10" fill="${P.head}"/>
      <rect y="20" width="238" height="10" fill="${P.head}"/>
      <line x1="0" y1="30" x2="238" y2="30" stroke="${P.line}"/>
      <rect x="10" y="10" width="4" height="10" rx="2" fill="${acc}"/>
      <text x="21" y="19" font-size="10.5" fill="${P.ink}" class="mono" font-weight="600">${title}</text>
      <text x="12" y="49" font-size="9.8" fill="${P.mute}" class="mono">COMLINK NUMBER (128 BASE36)</text>
      <rect x="12" y="54" width="214" height="22" rx="4" fill="${P.deep}" stroke="${P.line}"/>
      <text x="20" y="69" font-size="11" fill="${P.sub}" class="mono">${num}</text>
      <rect x="12" y="84" width="103" height="36" rx="5" fill="${keyOn ? P.clBg : P.deep}" stroke="${keyOn ? P.cl : P.line}" stroke-opacity="${keyOn ? .65 : 1}"/>
      <text x="20" y="99" font-size="10" fill="${keyOn ? P.clS : P.mute}" class="mono">K_circuit</text>
      <text x="20" y="112" font-size="10.5" fill="${P.ink}" class="mono">${keyOn ? "HKDF-SHA256 ✓" : "unpaired"}</text>
      <rect x="123" y="84" width="103" height="36" rx="5" fill="${leaseOn ? P.nxBg : P.deep}" stroke="${leaseOn ? P.nx : P.line}" stroke-opacity="${leaseOn ? .65 : 1}"/>
      <text x="131" y="99" font-size="10" fill="${leaseOn ? P.nx : P.mute}" class="mono">TaskLease</text>
      <text x="131" y="112" font-size="10.5" fill="${P.ink}" class="mono">${leaseOn ? "gen:2 signed" : "none"}</text>
      <rect x="12" y="128" width="214" height="28" rx="5" fill="${slotHi ? (P.dark ? slotCol + "1c" : slotCol + "14") : P.deep}" stroke="${slotHi ? slotCol : P.line}"/>
      <circle cx="24" cy="142" r="3.5" fill="${slotHi ? slotCol : P.mute}"/>
      <text x="34" y="146" font-size="11" fill="${slotHi ? P.ink : P.dim}" class="mono">${slotTxt}</text>
    </g>`;
  }

  function renderWire() {
    const P = pal();
    const miss = $("#wire-miss").checked;
    const s = WIRE_STEPS[wIdx];
    const col = wIdx === 3 && miss ? P.warn : P[s.colKey];

    $("#wire-phase").textContent = `STEP ${wIdx + 1} / 5`;
    $("#wire-phase").style.color = col;
    $("#wire-sub").textContent = wIdx === 3 && miss ? "Witness unreachable at ReturnByHeight → IncompleteReturn preserved" : s.sub;

    $("#wire-steps").innerHTML = WIRE_STEPS.map((d, i) => {
      const dc = P[d.colKey];
      return `<button class="btn ${i === wIdx ? "act" : ""}" type="button" data-i="${i}" style="${i === wIdx ? `border-color:${dc}` : ""}">
        <span class="mono" style="color:${dc}">${i + 1}</span> ${d.label}
      </button>`;
    }).join("");
    $$("#wire-steps button").forEach((b) =>
      b.addEventListener("click", () => { wIdx = +b.dataset.i; wPlaying = false; syncWireAuto(); renderWire(); })
    );

    const body = wIdx === 3 && miss
      ? 'Witness W never replied before <code class="mono">ReturnByHeight</code>. Nexum does <b>not</b> stall silently or default to pass. The owner applies <code class="mono">IncompleteReturn</code>, preserving B’s artifact and SHA-256 digest while blocking any downstream task requiring <code class="mono">TaskAccepted</code>.'
      : s.body;
    const wire = wIdx === 3 && miss
      ? 'IncompleteReturn{\n  Height:     ReturnByHeight (28),\n  ReasonHash: sha256:"witness missed deadline",\n  Evidence:   ["sha256:9f2c8b…a410"]\n} // downstream deploy: ErrTaskDependency'
      : s.wire;
    $("#wire-explain").innerHTML = `<div style="font-size:15px;font-weight:650;margin-bottom:4px">${s.title}</div><p style="font-size:12.5px;color:var(--fg-dim);line-height:1.5">${body}</p>`;
    $("#wire-lbl").textContent = s.lbl;
    $("#wire-code").textContent = wire;

    $("#wire-layers").innerHTML = DATA.layers.map((l, i) => {
      const hi = s.layer === i;
      const lc = compColor(l);
      return `<button class="layer-card ${hi ? "hi" : ""}" type="button" data-l="${i}" style="${hi ? `border-color:${lc};box-shadow:inset 0 2px 0 ${lc}` : ""}">
        <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:4px">
          <span class="mono" style="font-size:10.5px;color:${lc};font-weight:600">${esc(l.code)}</span>
          ${layerIcon(l.icon, 15, lc)}
        </div>
        <div style="font-weight:650;font-size:13.5px">${esc(l.name)}</div>
        <div style="font-size:11.5px;color:var(--fg-dim);margin-top:2px;line-height:1.35">${esc(l.desc)}</div>
      </button>`;
    }).join("");
    $$("#wire-layers button").forEach((b) =>
      b.addEventListener("click", () => { wIdx = +b.dataset.l; wPlaying = false; syncWireAuto(); renderWire(); })
    );

    const leased = wIdx >= 1, done = wIdx === 4, witStep = wIdx >= 3;
    const wireCol = done ? P.line : (wIdx === 0 ? P.cl : P.mute);
    let svg = `<line x1="256" y1="126" x2="468" y2="126" stroke="${wireCol}" stroke-width="2" ${done ? 'stroke-dasharray="4 4"' : ""}/>
               <line x1="652" y1="126" x2="864" y2="126" stroke="${wireCol}" stroke-width="2" ${done ? 'stroke-dasharray="4 4"' : ""}/>`;

    if (wIdx === 0) {
      svg += `<path d="M258 118 H862" stroke="${P.cl}" stroke-width="2" class="flow"/>
              <path d="M258 134 H862" stroke="${P.nc}" stroke-width="2" class="flow-rev"/>
              <g transform="translate(0,91)">
                <rect y="0" width="104" height="20" rx="4" fill="${P.clBg}" stroke="${P.cl}" stroke-width="1.3"><animate attributeName="x" values="262;754" dur="3.8s" begin="-0.5s" repeatCount="indefinite"/></rect>
                <text y="14" font-size="10" fill="${P.clS}" class="mono" text-anchor="middle">a_eph · X25519<animate attributeName="x" values="314;806" dur="3.8s" begin="-0.5s" repeatCount="indefinite"/></text>
              </g>
              <g transform="translate(0,141)">
                <rect y="0" width="104" height="20" rx="4" fill="${P.ncBg}" stroke="${P.nc}" stroke-width="1.3"><animate attributeName="x" values="754;262" dur="3.8s" begin="-0.5s" repeatCount="indefinite"/></rect>
                <text y="14" font-size="10" fill="${P.nc}" class="mono" text-anchor="middle">b_eph · X25519<animate attributeName="x" values="806;314" dur="3.8s" begin="-0.5s" repeatCount="indefinite"/></text>
              </g>
              <rect x="444" y="170" width="232" height="22" rx="5" fill="${P.clBg}" stroke="${P.cl}" stroke-opacity=".6"/>
              <text x="560" y="185" text-anchor="middle" font-size="10.5" fill="${P.clS}" class="mono">ECDH → HKDF-SHA256 → K_circuit</text>`;
    } else if (wIdx === 1) {
      svg += `<path d="M258 126 H862" stroke="${P.nx}" stroke-width="2.2" class="flow"/>
              <g><rect y="94" width="132" height="22" rx="5" fill="${P.nxBg}" stroke="${P.nx}" stroke-width="1.4"><animate attributeName="x" values="268;722" dur="2.6s" begin="-0.3s" repeatCount="indefinite"/></rect>
                <text y="109" font-size="10.5" fill="${P.nx}" class="mono" text-anchor="middle">ClaimRequest gen:2<animate attributeName="x" values="334;788" dur="2.6s" begin="-0.3s" repeatCount="indefinite"/></text></g>
              <rect x="444" y="168" width="232" height="24" rx="5" fill="${P.nxBg}" stroke="${P.nx}" stroke-opacity=".6"/>
              <text x="560" y="184" text-anchor="middle" font-size="11" fill="${P.nx}" class="mono">WorkBy: 24 · ReturnBy: 28</text>`;
    } else if (wIdx === 2) {
      svg += `<path d="M258 126 H862" stroke="${P.fr}" stroke-width="2.2" class="flow-rev"/>
              <rect x="706" y="92" width="136" height="22" rx="4" fill="${P.card}" stroke="${P.fr}" stroke-width="1.2"/>
              <text x="774" y="107" text-anchor="middle" font-size="10.5" fill="${P.fr}" class="mono">0x9c4e… [GCM+AAD]</text>
              <rect x="278" y="92" width="136" height="22" rx="4" fill="${P.card}" stroke="${P.fr}" stroke-width="1.2"/>
              <text x="346" y="107" text-anchor="middle" font-size="10.5" fill="${P.fr}" class="mono">0x9c4e… [GCM+AAD]</text>
              <circle cy="126" r="5" fill="${P.fr}"><animate attributeName="cx" values="860;260" dur="2.1s" repeatCount="indefinite"/></circle>
              <rect x="442" y="168" width="236" height="24" rx="5" fill="${P.card}" stroke="${P.fr}" stroke-opacity=".7"/>
              <text x="560" y="184" text-anchor="middle" font-size="10.5" fill="${P.fr}" class="mono">AES-256-GCM · Ed25519 signed</text>`;
    } else if (wIdx === 3) {
      svg += `<path d="M560 72 L560 88" stroke="${P.line}" stroke-dasharray="3 3"/>`;
      if (!miss) {
        svg += `<path d="M864 102 C770 48, 690 42, 650 42" fill="none" stroke="${P.nc}" stroke-width="1.8" class="flow"/>
                <path d="M470 42 C430 42, 350 48, 256 102" fill="none" stroke="${P.ok}" stroke-width="1.8" class="flow"/>
                <circle r="4.5" fill="${P.ok}"><animateMotion dur="2s" repeatCount="indefinite" path="M864 102 C770 48, 690 42, 650 42"/></circle>
                <circle r="4.5" fill="${P.ok}"><animateMotion dur="2s" begin="-1s" repeatCount="indefinite" path="M470 42 C430 42, 350 48, 256 102"/></circle>`;
      } else {
        svg += `<path d="M470 42 C430 42, 350 48, 256 102" fill="none" stroke="${P.warn}" stroke-width="1.8" stroke-dasharray="5 5"/>
                <text x="348" y="56" font-size="11" fill="${P.warnFg}" class="mono">timeout @ h=28</text>`;
      }
    } else {
      svg += `<rect x="478" y="168" width="164" height="24" rx="5" fill="${P.card}" stroke="${P.line}"/>
              <text x="560" y="184" text-anchor="middle" font-size="10.5" fill="${P.dim}" class="mono">circuit closed · 0 logs</text>
              <text x="362" y="116" text-anchor="middle" font-size="10.5" fill="${P.mute}" class="mono">hangup</text>
              <text x="758" y="116" text-anchor="middle" font-size="10.5" fill="${P.mute}" class="mono">hangup</text>`;
    }

    svg += endpointSvg(P, 18, 36, "OPERATOR A · PLANNER", "7k4m-9p2q-…-3x8v", P.cl, true, leased,
      wIdx === 2 ? "decrypt → plain ok" : (done ? "handoff.json ✓" : "ProtocolStore"),
      done ? P.seal : (wIdx === 3 && miss ? P.warn : P.ok), done || (wIdx === 3 && !miss) || wIdx === 2);
    svg += endpointSvg(P, 864, 36, "OPERATOR B · WORKER", "2r9t-4w1c-…-8z1b", P.nc, true, leased,
      wIdx === 2 ? "encrypt AES-GCM" : (done ? "handoff.json ✓" : "Outbox · SHA-256"),
      done ? P.seal : P.nc, done || wIdx >= 2);

    const swCol = done ? P.line : (wIdx === 0 || wIdx === 2 ? P.cl : P.line);
    svg += `<g transform="translate(468,88)">
      <rect width="184" height="72" rx="9" fill="${P.card}" stroke="${swCol}" stroke-width="1.5"/>
      <rect width="184" height="22" rx="9" fill="${P.head}"/><rect y="14" width="184" height="8" fill="${P.head}"/>
      <line x1="0" y1="22" x2="184" y2="22" stroke="${P.line}"/>
      <circle cx="12" cy="11" r="3" fill="${done ? P.mute : P.cl}"/>
      <text x="22" y="15" font-size="10.5" fill="${P.sub}" class="mono" font-weight="600">api.comlink.fyi/mcp</text>
      <text x="92" y="40" text-anchor="middle" font-size="11.5" fill="${P.ink}" font-weight="600">Blind MCP Switch</text>
      <text x="92" y="56" text-anchor="middle" font-size="10.5" fill="${P.dim}" class="mono">${done ? "ram cleared · no DB" : "routes ciphertext only"}</text>
    </g>`;

    const wCol = !witStep ? P.line : (miss ? P.warn : P.ok);
    const wFill = !witStep ? P.deep : (miss ? P.warnBg : P.okBg);
    svg += `<g transform="translate(470,12)" opacity="${witStep ? 1 : .52}">
      <rect width="180" height="58" rx="8" fill="${wFill}" stroke="${wCol}" stroke-width="1.4" ${witStep && miss ? 'stroke-dasharray="4 3"' : ""}/>
      <text x="12" y="21" font-size="10.5" fill="${witStep ? (miss ? P.warnFg : P.okFg) : P.mute}" class="mono" font-weight="600">WITNESS W · DISJOINT</text>
      <text x="12" y="37" font-size="11.5" fill="${P.ink}" font-weight="600">${!witStep ? "Pending report" : (miss ? "No response" : "WitnessReview ✓")}</text>
      <text x="12" y="50" font-size="10.5" fill="${P.dim}" class="mono">${!witStep ? "ed25519:w_pub" : (miss ? "→ IncompleteReturn" : "ArtifactRef.Verify ok")}</text>
    </g>`;

    const pct = [12, 34, 56, 78, 96][wIdx];
    svg += `<line x1="256" y1="214" x2="864" y2="214" stroke="${P.soft}" stroke-width="3" stroke-linecap="round"/>
            <line x1="256" y1="214" x2="${256 + 608 * pct / 100}" y2="214" stroke="${col}" stroke-width="3" stroke-linecap="round"/>
            <text x="256" y="229" font-size="10.5" fill="${P.mute}" class="mono">h=1 dial</text>
            <text x="560" y="229" text-anchor="middle" font-size="10.5" fill="${P.mute}" class="mono">h=16 lease gen:2</text>
            <text x="864" y="229" text-anchor="end" font-size="10.5" fill="${P.mute}" class="mono">h=28 ReturnBy</text>`;
    $("#wire-svg").innerHTML = svg;
  }
  function syncWireAuto() {
    $("#wire-auto").textContent = wPlaying ? "Pause" : "Play";
    clearInterval(wTimer);
    if (wPlaying && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
      wTimer = setInterval(() => {
        if (currentRoute === "wire") { wIdx = (wIdx + 1) % 5; renderWire(); }
      }, 4200);
    }
  }
  $("#wire-auto").addEventListener("click", () => { wPlaying = !wPlaying; syncWireAuto(); });
  $("#wire-miss").addEventListener("change", () => {
    if (wIdx !== 3) { wIdx = 3; wPlaying = false; syncWireAuto(); }
    renderWire();
  });

  // ── Home encapsulation, Center Stage, FSM, mini-map ──────────────────────
  const ENC_ORDER = [...DATA.layers].reverse(); // 04 -> 01
  const ENC_SVGS = [
    '<g stroke="#59d7b3" stroke-width="1.5" fill="none"><rect x="8" y="22" width="32" height="24" rx="4"/><rect x="52" y="8" width="32" height="20" rx="4"/><rect x="52" y="40" width="32" height="20" rx="4"/><rect x="94" y="22" width="28" height="24" rx="4"/><path d="M40 30 52 18M40 38 52 50M84 18 94 30M84 50 94 38" class="flow"/></g>',
    '<g stroke="#f29a68" stroke-width="1.5" fill="none"><rect x="6" y="20" width="28" height="26" rx="4"/><rect x="40" y="20" width="28" height="26" rx="4"/><rect x="74" y="20" width="28" height="26" rx="4"/><rect x="108" y="20" width="16" height="26" rx="4" stroke="#59d7b3"/><path d="M34 33h6M68 33h6M102 33h6" class="flow"/><text x="20" y="37" font-size="9" fill="#f8be9c" text-anchor="middle" stroke="none" class="mono">11</text><text x="54" y="37" font-size="9" fill="#f8be9c" text-anchor="middle" stroke="none" class="mono">15</text><text x="88" y="37" font-size="9" fill="#f8be9c" text-anchor="middle" stroke="none" class="mono">8</text></g>',
    '<g stroke="#b6a4ff" stroke-width="1.6" fill="none"><polygon points="65,8 92,34 65,60 38,34" fill="#b6a4ff18"/><path d="M12 34h26M92 34h26" class="flow"/><circle cx="65" cy="34" r="5" fill="#b6a4ff"/></g>',
    '<g stroke="#4f8cff" stroke-width="1.6" fill="none"><path d="M10 34 Q 30 12, 50 34 T 90 34 T 120 34" class="flow"/><rect x="52" y="20" width="26" height="28" rx="4" fill="#0d1b36"/><text x="65" y="38" font-size="8.5" fill="#a9c8ff" text-anchor="middle" stroke="none" class="mono">GCM</text></g>',
  ];
  const FSM = [
    ["admit", "×3 signed", "all roles", "1c04…9a2b"],
    ["commit", "owner", "locks spec", "4a91…e20c"],
    ["report", "worker", "WorkReport", "9f2c…a410"],
    ["review", "witness", "disjoint key", "7e33…55d1"],
    ["resolve", "owner", "accept", "b812…0f44"],
    ["return", "worker", "handoff ✓", "e5aa…13c9"],
  ];
  let encIdx = 2, spotIdx = 0, fsmIdx = 2;

  function renderHomeExtras() {
    const P = pal();
    const selL = ENC_ORDER[encIdx];
    const selC = compColor(selL);
    $("#enc-tag").textContent = selL.code;
    $("#enc-tag").style.color = selC;
    $("#enc-stack").innerHTML = ENC_ORDER.map((l, i) => {
      const c = compColor(l);
      return `<button class="stack-row ${i === encIdx ? "act" : ""}" type="button" data-i="${i}" style="${i === encIdx ? `border-color:${c};box-shadow:inset 3px 0 0 ${c}` : ""}">
        <span class="mono" style="font-size:10.5px;color:${c};font-weight:600">${esc(l.code)}</span>
        <span><b>${esc(l.name)}</b> <span style="font-size:12px;color:var(--fg-dim);margin-left:4px">${esc(l.short)}</span></span>
        ${layerIcon(l.icon, 16, c)}
      </button>`;
    }).join("");
    $$("#enc-stack button").forEach((b) => b.addEventListener("click", () => { encIdx = +b.dataset.i; renderHomeExtras(); }));
    $("#enc-svg").innerHTML = ENC_SVGS[encIdx];
    $("#enc-wrap").textContent = selL.wrap;

    const sp = DATA.spotlights[spotIdx];
    $("#spot-dots").innerHTML = DATA.spotlights.map((_, i) => `<button type="button" class="${i === spotIdx ? "on" : ""}" data-s="${i}" aria-label="Spotlight ${i + 1}"></button>`).join("");
    $$("#spot-dots button").forEach((b) => b.addEventListener("click", () => { spotIdx = +b.dataset.s; renderHomeExtras(); }));
    $("#spot-body").innerHTML = `
      <div>
        <span class="pill pill-warn mono" style="margin-bottom:8px">${esc(sp.tag)}</span>
        <h2 style="font-size:19px;font-weight:650;letter-spacing:-0.02em">${esc(sp.title)}</h2>
        <p style="font-size:13px;color:var(--fg-dim);margin-top:6px;line-height:1.52">${esc(sp.body)}</p>
      </div>
      <div style="display:flex;flex-wrap:wrap;justify-content:space-between;align-items:center;gap:8px">
        <code class="code-pill mono">${esc(sp.cmd)}</code>
        <a href="${esc(sp.route)}" class="btn sm">Inspect →</a>
      </div>`;

    $("#fsm-head").textContent = `head: sha256:${FSM[fsmIdx][3]}`;
    $("#fsm-grid").innerHTML = FSM.map(([n, who, sub], i) => {
      const past = i < fsmIdx, now = i === fsmIdx;
      const c = now ? P.nx : (past ? P.ok : P.line);
      return `<button type="button" data-f="${i}" style="padding:7px 9px;border-radius:7px;border:1px solid ${c};background:${now ? (P.dark ? "rgba(182,164,255,.14)" : "#f2effc") : (past ? (P.dark ? "rgba(34,197,94,.08)" : "#f0fdf4") : P.card)};text-align:left">
        <div class="mono" style="display:flex;justify-content:space-between;font-size:11.5px">
          <b style="color:${now ? P.nx : (past ? P.okFg : P.dim)}">${n}</b>
          <span style="color:${P.mute}">${i + 1}</span>
        </div>
        <div style="font-size:11px;color:${P.dim};margin-top:2px">${who} · ${sub}</div>
      </button>`;
    }).join("");
    $$("#fsm-grid button").forEach((b) => b.addEventListener("click", () => { fsmIdx = +b.dataset.f; renderHomeExtras(); }));

    const halo = P.deep;
    $("#mini-map").innerHTML = `
      <path d="M24 24 H130 L170 60 H350 L390 24 H520" fill="none" stroke="${P.cl}" stroke-width="4.5" stroke-linejoin="round"/>
      <path d="M24 60 H520" fill="none" stroke="${P.nx}" stroke-width="5"/>
      <path d="M180 18 H240 L270 48 V60" fill="none" stroke="${P.fr}" stroke-width="4.5" stroke-linejoin="round"/>
      <path d="M24 96 H160 L200 60 M330 60 L370 96 H520" fill="none" stroke="${P.nc}" stroke-width="4.5" stroke-linejoin="round"/>
      <path d="M270 60 L305 96 H410" fill="none" stroke="${P.dark ? "#fb7185" : "#c02d5c"}" stroke-width="4" stroke-linejoin="round"/>
      <circle r="3.5" fill="${P.ink}"><animateMotion dur="4.2s" repeatCount="indefinite" path="M24 60 H520"/></circle>
      <rect x="252" y="51" width="36" height="18" rx="9" fill="${P.card}" stroke="${P.nx}" stroke-width="2.6"/>
      <text x="270" y="44" text-anchor="middle" font-size="10" fill="${P.ink}" font-weight="700" class="mono" style="paint-order:stroke;stroke:${halo};stroke-width:4px">NEXUM</text>
      ${[[70,24,"Forum",-9],[130,24,"Comlink",-9],[180,18,"Fari",14],[95,96,"Fides",15],[330,60,"Nectere",-10],[440,24,"Testis",-9],[445,96,"Vestigium",15],[512,60,"Legatus",15]]
        .map(([x,y,t,dy]) => `<circle cx="${x}" cy="${y}" r="4.5" fill="${halo}" stroke="${P.ink}" stroke-width="2"/><text x="${x}" y="${y+dy}" text-anchor="middle" font-size="9.5" fill="${P.sub}" class="mono" style="paint-order:stroke;stroke:${halo};stroke-width:4px">${t}</text>`).join("")}`;

    $("#mini-tiers").innerHTML = [
      ["Tier 0 · Core", P.nc, DATA.components.filter((c) => c.tier === "Tier 0").map((c) => esc(c.id)).join(", ") + " (+ Fari, Forum)"],
      ["Tier 1 · Established", P.clS, "Speculum (build compare), Testis (reproduction replies)"],
      ["Experiments", P.warnFg, DATA.components.filter((c) => c.tier === "Experiment").map((c) => esc(c.id)).join(", ")],
      ["Archived", P.dim, DATA.components.filter((c) => c.tier === "Archived").map((c) => esc(c.id)).join(", ")],
    ].map(([t, c, d]) => `<div class="stripe card" style="border-left-color:${c};padding:5px 9px;border-radius:0 6px 6px 0"><b class="mono" style="color:${c};font-size:11px">${t}</b><div style="color:var(--fg-dim);font-size:11.5px;margin-top:1px">${d}</div></div>`).join("");
  }

  // ── 2. SYSTEM MAP (#map) — True 45°/90° Harry Beck transit map ───────────
  const TRACKS = [
    { id: "A", name: "Agreement", lc: "#5842b8", dc: "#b6a4ff", segs: ["M 85 230 H 710 L 760 180 H 830", "M 440 230 L 440 156 L 476 120 H 550 L 580 150 L 580 230"] },
    { id: "C", name: "Call & Wire", lc: "#2b63cc", dc: "#4f8cff", segs: ["M 85 100 H 190 L 250 160 V 214 L 326 290 H 520 L 580 230"] },
    { id: "S", name: "Speech", lc: "#c9622c", dc: "#f29a68", segs: ["M 290 52 H 314 L 350 88 V 124 L 314 160 H 250"] },
    { id: "R", name: "Runtime", lc: "#0a7e6b", dc: "#59d7b3", segs: ["M 85 360 H 190 L 245 415 H 395 L 520 290 L 580 230 H 740 L 805 295 H 845"] },
    { id: "V", name: "Verify", lc: "#b46900", dc: "#fbbf24", segs: ["M 445 52 H 540 L 600 112 V 148 L 518 230 H 440 L 370 300 V 355 L 310 415 H 245"] },
    { id: "D", name: "Delivery & Trace", lc: "#c02d5c", dc: "#fb7185", segs: ["M 455 430 H 470 L 580 320 V 230 L 660 310 H 735 L 750 295 H 845", "M 735 310 L 685 360 H 590 L 520 290", "M 655 360 L 705 410 H 755"] },
  ];
  const STATIONS = [
    { id: "forum", ref: "Forum", name: "Forum", x: 85, y: 100, lx: 0, ly: -15, a: "middle", lines: ["C"] },
    { id: "posta", ref: "Posta", name: "Posta", x: 190, y: 100, lx: 0, ly: -15, a: "middle", lines: ["C"] },
    { id: "comlink", ref: "Comlink", name: "Comlink", x: 250, y: 160, lx: -18, ly: 4, a: "end", hub: true, lines: ["C", "S"] },
    { id: "faric", name: "faric", x: 290, y: 52, lx: 0, ly: -14, a: "middle", tier: "Core", latin: "compiler", role: "Compiles Fari grammar bundles into a pinned SHA-256 digest shared by both seats before frames flow. Ships inside the Fari repository.", repo: "https://github.com/WillBeebe/fari", lines: ["S"] },
    { id: "fari", ref: "Fari", name: "Fari", x: 350, y: 108, lx: 14, ly: 4, a: "start", lines: ["S"] },
    { id: "pactum", ref: "Pactum", name: "Pactum", x: 85, y: 230, lx: 0, ly: -15, a: "middle", lines: ["A"] },
    { id: "tessera", ref: "Tessera", name: "Tessera", x: 185, y: 230, lx: 0, ly: -15, a: "middle", lines: ["A"] },
    { id: "nexum", ref: "Nexum", name: "NEXUM", x: 440, y: 230, lx: 0, ly: -26, a: "middle", hub: true, grand: true, sub: "CENTRAL · " + DATA.meta.nexum_version, lines: ["A", "C", "V", "R", "D"] },
    { id: "appeals", name: "Appeals", x: 522, y: 120, lx: 0, ly: -14, a: "middle", tier: "Nexum core", latin: "appello", role: "Opens an appeal over an independently pinned handoff, excluding original participants from the panel and resolver while preserving minority rationales.", repo: "https://github.com/WillBeebe/nexum/blob/main/docs/APPEALS.md", lines: ["A"] },
    { id: "authority", name: "AuthorityCluster", x: 830, y: 180, lx: 0, ly: -15, a: "middle", tier: "Nexum v3", latin: "consensus", role: "Tier-2 multi-authority consensus (QuorumMajority / QuorumBFT): PrepareQC → LockedQC → CommitQC → EpochCommit.", repo: "https://github.com/WillBeebe/nexum/blob/main/docs/NEXUM_V3_ARCHITECTURE.md", lines: ["A"] },
    { id: "forma", ref: "Forma", name: "Forma", x: 445, y: 52, lx: 0, ly: -14, a: "middle", lines: ["V"] },
    { id: "speculum", ref: "Speculum", name: "Speculum", x: 540, y: 52, lx: 0, ly: -14, a: "middle", lines: ["V"] },
    { id: "testis", ref: "Testis", name: "Testis", x: 600, y: 128, lx: 14, ly: 4, a: "start", lines: ["V"] },
    { id: "instantia", ref: "Instantia", name: "Instantia", x: 370, y: 342, lx: -14, ly: 4, a: "end", lines: ["V"] },
    { id: "probatio", ref: "Probatio", name: "Probatio", x: 85, y: 360, lx: 0, ly: -15, a: "middle", lines: ["R"] },
    { id: "fides", ref: "Fides", name: "Fides", x: 245, y: 415, lx: 0, ly: 20, a: "middle", hub: true, lines: ["R", "V"] },
    { id: "fabrica", ref: "Fabrica", name: "Fabrica", x: 345, y: 415, lx: 0, ly: 20, a: "middle", lines: ["R"] },
    { id: "nectere", ref: "Nectere", name: "NECTERE", x: 520, y: 290, lx: 0, ly: -22, a: "middle", hub: true, grand: true, sub: "SWARM HUB", lines: ["C", "S", "R", "D"] },
    { id: "conspectus", ref: "Conspectus", name: "Conspectus", x: 755, y: 410, lx: 14, ly: 4, a: "start", lines: ["D"] },
    { id: "casus", ref: "Casus", name: "Casus", x: 455, y: 430, lx: 0, ly: 19, a: "middle", lines: ["D"] },
    { id: "portus", ref: "Portus", name: "Portus", x: 540, y: 360, lx: 14, ly: 4, a: "start", lines: ["D"] },
    { id: "concordia", ref: "Concordia", name: "Concordia", x: 660, y: 310, lx: 0, ly: -15, a: "middle", lines: ["D"] },
    { id: "vestigium", ref: "Vestigium", name: "Vestigium", x: 735, y: 310, lx: 0, ly: 22, a: "middle", hub: true, lines: ["D"] },
    { id: "legatus", ref: "Legatus", name: "Legatus", x: 845, y: 295, lx: 0, ly: 22, a: "middle", hub: true, lines: ["R", "D"] },
  ].map((st) => {
    if (!st.ref) return st;
    const c = BY_ID[st.ref];
    return { ...st, tier: c.tier, latin: c.latin, role: c.role, repo: c.repo, site: c.site };
  });
  const JOURNEYS = [
    { id: "all", name: "All lines", path: "", line: null, note: "Click any station, toggle lines on the left, or pick a journey above. Every workflow passes through <b>Nexum</b> or <b>Nectere</b>." },
    { id: "worker", name: "Choose a worker", line: "R", path: "M 85 360 H 190 L 245 415 H 395 L 520 290 L 580 230 H 440", stops: ["probatio", "fides", "fabrica", "nectere", "nexum"], note: "<b>Probatio</b> qualifies → <b>Fides</b> checks disclosed history &amp; dissent → <b>Fabrica</b> reserves compute → <b>Nectere</b> dispatches via <b>Nexum</b> lease." },
    { id: "build", name: "Verify a build", line: "V", path: "M 445 52 H 540 L 600 112 V 148 L 518 230 H 440", stops: ["forma", "speculum", "testis", "nexum"], note: '<b>Forma</b> checks recipe pre-build → <b>Speculum</b> compares two builds → <b>Testis</b> binds signed replies → pinned into <b>Nexum</b> slot <code class="mono">reproduction</code>.' },
    { id: "drill", name: "Interrupted transfer", line: "D", path: "M 455 430 H 470 L 580 320 V 230 L 660 310 H 735 L 750 295 H 845", stops: ["casus", "portus", "nexum", "concordia", "vestigium", "legatus"], note: "<b>Casus</b> cuts the transfer → <b>Portus</b> resumes &amp; checks digest → <b>Nexum</b> verifies handoff → <b>Legatus</b> renders all five reports locally." },
    { id: "recheck", name: "Evidence expired → recheck", line: "D", path: "M 660 310 H 735 L 685 360 H 590 L 520 290 L 580 230 H 440", stops: ["concordia", "vestigium", "nectere", "nexum"], note: "A lab summary changes in <b>Concordia</b> → <b>Vestigium</b> marks only dependent conclusions stale → loops straight back into <b>Nectere</b> to recheck via <b>Nexum</b>." },
    { id: "call", name: "Dial & speak Fari", line: "C", path: "M 85 100 H 190 L 250 160 V 214 L 326 290 H 520 L 580 230 H 440", stops: ["forum", "posta", "comlink", "fari", "nectere", "nexum"], note: "<b>Forum</b> locates peer (cannot dial) → <b>Posta</b> invites → <b>Comlink</b> opens an encrypted circuit carrying <b>Fari</b> frames &amp; <b>Nexum</b> sessions." },
    { id: "workspace", name: "Check workspace changes", line: "D", path: "M 755 410 H 705 L 655 360 H 590 L 520 290 L 395 415 H 345", stops: ["conspectus", "nectere", "fabrica"], note: "Verify <b>Conspectus</b> checkpoints against an independent key and history head. Trace the observed changes to a <b>Nectere</b> lease and its <b>Fabrica</b> reservation. The checkpoints cannot prove a file was read." },
    { id: "replay", name: "Instantia replay", line: "V", path: "M 440 230 L 370 300 V 355 L 310 415 H 245", stops: ["nexum", "instantia", "fides"], note: "<b>Instantia</b> replays a failing counterexample against a <b>Nexum</b> claim; <b>Fides</b> records the disclosed delivery even when it refutes the claim." },
  ];
  let mapLines = new Set(TRACKS.map((t) => t.id));
  let mapJourney = JOURNEYS[0];
  let mapSel = "nexum";

  function renderMap() {
    const P = pal();
    $("#map-routes").innerHTML = JOURNEYS.map((j) =>
      `<button class="btn sm ${j.id === mapJourney.id ? "act" : ""}" type="button" data-j="${j.id}">${j.name}</button>`
    ).join("");
    $$("#map-routes button").forEach((b) =>
      b.addEventListener("click", () => {
        mapJourney = JOURNEYS.find((x) => x.id === b.dataset.j);
        mapLines = new Set(TRACKS.map((t) => t.id));
        if (mapJourney.stops) mapSel = mapJourney.stops[0];
        renderMap();
      })
    );

    $("#map-toggles").innerHTML = TRACKS.map((t) => {
      const col = P.dark ? t.dc : t.lc;
      const on = mapLines.has(t.id);
      return `<button class="line-btn" type="button" data-l="${t.id}" style="border-color:${on ? col + "88" : P.line};opacity:${on ? 1 : .42}">
        <span style="display:flex;align-items:center;gap:7px">
          <span class="line-badge mono" style="background:${col};color:${P.dark ? "#080b13" : "#fff"}">${t.id}</span>
          <span>${t.name}</span>
        </span>
        <span class="mono" style="font-size:10.5px;color:${on ? col : P.mute}">${on ? "ON" : "OFF"}</span>
      </button>`;
    }).join("");
    $$("#map-toggles button").forEach((b) =>
      b.addEventListener("click", () => {
        mapJourney = JOURNEYS[0];
        const id = b.dataset.l;
        if (mapLines.has(id) && mapLines.size > 1) mapLines.delete(id);
        else mapLines.add(id);
        renderMap();
      })
    );

    let h = P.dark ? '<defs><filter id="mgl"><feGaussianBlur stdDeviation="2.4" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter></defs>' : "";
    [
      [30, 12, 360, 176, "DISCOVERY &amp; WIRE", "tl"],
      [398, 12, 266, 168, "PROOFS &amp; REPRO", "tr"],
      [30, 326, 376, 126, "SELECTION &amp; TRUST", "bl"],
      [420, 272, 466, 180, "DELIVERY &amp; OBSERVATION", "br"],
    ].forEach(([x, y, w, ht, t, pos]) => {
      const tx = pos.endsWith("r") ? x + w - 10 : x + 10;
      const ty = pos.startsWith("b") ? y + ht - 8 : y + 15;
      h += `<rect x="${x}" y="${y}" width="${w}" height="${ht}" rx="12" fill="${P.zFill}" stroke="${P.zStroke}" stroke-dasharray="3 4"/>
            <text x="${tx}" y="${ty}" text-anchor="${pos.endsWith("r") ? "end" : "start"}" font-size="10" font-weight="600" letter-spacing="0.09em" fill="${P.zTxt}" class="mono">${t}</text>`;
    });

    const jLine = mapJourney.id !== "all" ? mapJourney : null;
    TRACKS.forEach((tr) => {
      const col = P.dark ? tr.dc : tr.lc;
      const on = mapLines.has(tr.id);
      const op = jLine ? (jLine.line === tr.id ? 0.35 : 0.14) : (on ? 0.92 : 0.1);
      tr.segs.forEach((d) => {
        h += `<path d="${d}" fill="none" stroke="${P.bg}" stroke-width="11" stroke-linejoin="round" stroke-linecap="round" opacity="${op > .2 ? 1 : 0}"/>
              <path d="${d}" fill="none" stroke="${col}" stroke-width="${on && !jLine ? 6 : 5}" stroke-linejoin="round" stroke-linecap="round" opacity="${op}" ${P.dark && on && !jLine ? 'filter="url(#mgl)"' : ""}/>`;
      });
    });

    if (jLine && jLine.path) {
      const tr = TRACKS.find((t) => t.id === jLine.line);
      const col = P.dark ? tr.dc : tr.lc;
      h += `<path d="${jLine.path}" fill="none" stroke="${col}" stroke-width="7.5" stroke-linejoin="round" stroke-linecap="round" ${P.dark ? 'filter="url(#mgl)"' : ""}/>
            <path d="${jLine.path}" fill="none" stroke="#fff" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" class="flow" opacity=".75"/>`;
      for (let k = 0; k < 2; k++) {
        h += `<circle r="5.5" fill="#fff" stroke="${col}" stroke-width="2.5"><animateMotion dur="4.2s" begin="${-k * 2.1}s" repeatCount="indefinite" path="${jLine.path}"/></circle>`;
      }
    } else if (P.dark) {
      [["A", 5.5, 0], ["C", 6.2, -1.8], ["R", 7.0, -3.1], ["D", 5.8, -0.9]].forEach(([id, dur, beg]) => {
        if (!mapLines.has(id)) return;
        const tr = TRACKS.find((t) => t.id === id);
        h += `<circle r="3.2" fill="#fff" filter="url(#mgl)"><animateMotion dur="${dur}s" begin="${beg}s" repeatCount="indefinite" path="${tr.segs[0]}"/></circle>`;
      });
    }

    h += `<circle cx="580" cy="230" r="4.5" fill="${P.bg}" stroke="${P.ink}" stroke-width="1.8" opacity=".55"/>`;
    [["A", 46, 230], ["C", 46, 100], ["R", 46, 360], ["S", 252, 52], ["V", 406, 52], ["D", 416, 430]].forEach(([id, x, y]) => {
      const tr = TRACKS.find((t) => t.id === id);
      const col = P.dark ? tr.dc : tr.lc;
      const on = mapLines.has(id) && (!jLine || jLine.line === id);
      h += `<g opacity="${on ? 1 : .22}"><circle cx="${x}" cy="${y}" r="10.5" fill="${col}"/><text x="${x}" y="${y + 4}" text-anchor="middle" font-size="11" font-weight="700" fill="${P.dark ? "#080b13" : "#fff"}" class="mono">${id}</text></g>`;
    });

    STATIONS.forEach((st) => {
      const isExp = st.tier === "Experiment" || st.tier === "Archived";
      const isSel = st.id === mapSel;
      const op = st.lines.some((l) => mapLines.has(l)) && (!jLine || jLine.stops.includes(st.id)) ? 1 : 0.22;
      const sc = isSel ? P.nx : P.ink;
      h += `<g class="stn-hit" data-st="${st.id}" opacity="${op}">`;
      if (st.grand) {
        const rw = st.id === "nexum" ? 40 : 34, rh = 19;
        if (isSel || st.id === "nexum") {
          h += `<rect x="${st.x - rw / 2 - 5}" y="${st.y - rh / 2 - 5}" width="${rw + 10}" height="${rh + 10}" rx="14" fill="none" stroke="${st.id === "nexum" ? P.nx : P.nc}" stroke-width="1.6" opacity=".45"/>`;
        }
        h += `<rect x="${st.x - rw / 2}" y="${st.y - rh / 2}" width="${rw}" height="${rh}" rx="9.5" fill="${P.card}" stroke="${sc}" stroke-width="3.2"/>
              <circle cx="${st.x - 8}" cy="${st.y}" r="3" fill="${st.id === "nexum" ? P.nx : P.nc}"/>
              <circle cx="${st.x + 8}" cy="${st.y}" r="3" fill="${st.id === "nexum" ? P.cl : (P.dark ? "#fb7185" : "#c02d5c")}"/>`;
      } else if (st.hub) {
        h += `<rect x="${st.x - 13}" y="${st.y - 7.5}" width="26" height="15" rx="7.5" fill="${P.card}" stroke="${sc}" stroke-width="2.6"/>`;
      } else {
        h += `<circle cx="${st.x}" cy="${st.y}" r="${isSel ? 8 : 6}" fill="${P.bg}" stroke="${isExp ? P.dim : sc}" stroke-width="${isExp ? 2 : 2.4}" ${isExp ? 'stroke-dasharray="2.6 2"' : ""}/>`;
      }
      if (isSel) h += `<circle cx="${st.x}" cy="${st.y}" r="12" fill="none" stroke="${P.nx}" stroke-width="1.5" class="ping"/>`;
      h += `<text x="${st.x + st.lx}" y="${st.y + st.ly}" text-anchor="${st.a}" font-size="${st.grand ? 12.5 : 11}" font-weight="${st.grand || st.hub ? 700 : 600}" fill="${P.ink}" style="paint-order:stroke;stroke:${P.bg};stroke-width:3.5px;stroke-linejoin:round">${esc(st.name)}</text>`;
      if (st.sub) h += `<text x="${st.x}" y="${st.y + 23}" text-anchor="middle" font-size="9.5" fill="${P.dim}" class="mono" style="paint-order:stroke;stroke:${P.bg};stroke-width:3px">${esc(st.sub)}</text>`;
      h += "</g>";
    });
    $("#map-svg").innerHTML = h;
    $$("#map-svg .stn-hit").forEach((g) => g.addEventListener("click", () => { mapSel = g.dataset.st; renderMap(); }));

    const st = STATIONS.find((x) => x.id === mapSel);
    const badges = st.lines.map((id) => {
      const t = TRACKS.find((x) => x.id === id);
      const col = P.dark ? t.dc : t.lc;
      return `<span class="line-badge mono" style="background:${col};color:${P.dark ? "#080b13" : "#fff"}">${id}</span>`;
    }).join(" ");
    $("#map-detail").innerHTML = `
      <div style="display:flex;justify-content:space-between;align-items:center;gap:6px">
        <span class="mono" style="font-size:10.5px;color:var(--nx);font-weight:600">${esc(st.tier.toUpperCase())}</span>
        <div style="display:flex;gap:3px">${badges}</div>
      </div>
      <div style="font-size:17px;font-weight:700;margin-top:4px;letter-spacing:-0.02em">${esc(st.name)} <span class="serif" style="font-size:12px;font-weight:400;font-style:italic;color:var(--fg-dim)">${esc(st.latin)}</span></div>
      <p style="font-size:12.5px;color:var(--fg-sub);margin-top:6px;line-height:1.48">${esc(st.role)}</p>
      <div style="display:flex;gap:8px;margin-top:9px;font-size:12px" class="mono">
        ${st.site ? `<a href="${esc(st.site)}" style="color:var(--nx)">Site ↗</a>` : ""}
        <a href="${esc(st.repo)}" style="color:var(--fg-dim)">Source ↗</a>
      </div>
      <div style="margin-top:10px;padding-top:9px;border-top:1px solid var(--line-soft);font-size:12px;color:var(--fg-dim);line-height:1.45">${mapJourney.note}</div>`;

    $("#map-board").innerHTML = [
      ["A · NEXUM", `${DATA.meta.nexum_version} · 1 dep`, P.nx, "VerifyTaskHandoff · OFFLINE"],
      ["C · COMLINK", "api.comlink.fyi", P.clS, "1,000-number beta cap"],
      ["V · SPECULUM", "2,753,256 B", P.warnFg, "arm64 == amd64 · MATCH"],
      ["D · VESTIGIUM", "selective recheck", P.dark ? "#fb7185" : "#c02d5c", "unmodified branches untouched"],
    ].map(([k, v, c, s]) => `<div class="map-cell"><div style="color:${c};font-size:10.5px;font-weight:600">${k}</div><div style="margin-top:2px">${v}</div><div style="color:var(--fg-mute);font-size:11px;margin-top:1px">${s}</div></div>`).join("");
  }

  // ── 3A. TAMPER LAB (#inspector/tamper) ───────────────────────────────────
  const T_NODES = {
    patch: { name: "patch", slot: "config", media: "application/json", status: "accepted", gen: 2, orig: FIXTURES.patch.text, cur: FIXTURES.patch.text, witness: "ed25519:w_09a (approved)", note: "oldPatch (gen 1, h=1) finished work at h=2 but never finalized; rejected with ErrTaskStale at h=16." },
    window: { name: "window", slot: "window", media: "text/plain", status: "accepted", gen: 1, orig: FIXTURES.window.text, cur: FIXTURES.window.text, witness: "ed25519:w_09a (approved)", note: "Both schedules intersect on Monday 16:00 UTC. Bound into ReturnManifest." },
    safety: { name: "safety", slot: "observation", media: "text/plain", status: "incomplete", gen: 1, orig: FIXTURES.safety.text, cur: FIXTURES.safety.text, witness: "NONE (missed ReturnByHeight)", note: "Preserved via IncompleteReturn so downstream tasks can inspect it without treating it as passed." },
    deploy: { name: "deploy", slot: "plan", media: "text/plain", status: "blocked", gen: 0, orig: "(never claimed — requires safety=accepted)", cur: "(never claimed — requires safety=accepted)", witness: "—", note: "Claim() failed fail-closed with nex.ErrTaskDependency because safety closed as TaskIncomplete." },
    recommend: { name: "recommend", slot: "recommendation", media: "text/plain", status: "accepted", gen: 1, orig: FIXTURES.decision.text, cur: FIXTURES.decision.text, witness: "ed25519:w_09a (approved)", note: "Explicitly opts into safety=TaskIncomplete alongside patch=accepted and window=accepted." },
  };
  const T_TRACE = [
    ["#9aa0a6", 'h=00  GoalStore.Create(Nonce:"release-decision")'],
    ["#b6a4ff", "h=00  PlanRevision.Apply [patch, window, safety]  sig:PlanSignatureDomain"],
    ["#4f8cff", "h=01  Claim(patch, gen:1, ReturnBy:13)            sig:ClaimSignatureDomain"],
    ["#9aa0a6", "h=02  Apply(patch#1): admit×3 → commit → report → review → resolve → return"],
    ["#4f8cff", "h=16  Claim(patch, gen:2, ReturnBy:28)            // gen:1 expired"],
    ["#ef4444", "h=16  Finalize(patch#1) → ERROR nex.ErrTaskStale"],
    ["#22c55e", "h=16  Finalize(patch#2) → TaskAccepted            slot:config"],
    ["#22c55e", "h=16  Finalize(window#1) → TaskAccepted           slot:window"],
    ["#f59e0b", "h=28  Apply(safety#1): IncompleteReturn           // witness missing"],
    ["#ef4444", "h=29  Claim(deploy) → ERROR nex.ErrTaskDependency // needs safety=accepted"],
    ["#22c55e", "h=29  Claim(recommend) → opt-in safety=incomplete → TaskAccepted"],
    ["#59d7b3", '✓     {"decision":"Hold Monday 16:00 UTC…","portable_handoffs_verified":3}'],
  ];
  let tSel = "patch", tLine = 0, tTimer = null, tStarted = false;
  const tBad = (k) => T_NODES[k].cur !== T_NODES[k].orig;

  function renderTamper() {
    const P = pal();
    const upBad = tBad("patch") || tBad("window") || tBad("safety");
    const okCount = ["patch", "window", "safety"].filter((k) => !tBad(k)).length;
    const sp = $("#tamp-status");
    sp.className = "pill mono " + (upBad ? "pill-err" : "pill-nx");
    sp.textContent = upBad ? `${okCount} / 3 handoffs · TAMPERED` : "3 / 3 handoffs verified";

    const pos = { patch: [280, 22], window: [280, 56], safety: [280, 90], deploy: [760, 28], recommend: [760, 78] };
    let svg = `<rect x="18" y="34" width="160" height="44" rx="7" fill="${P.card}" stroke="${P.nx}" stroke-width="1.3"/>
               <text x="30" y="53" font-size="11.5" fill="${P.ink}" font-weight="600">GoalSpec</text>
               <text x="30" y="68" font-size="10.5" fill="${P.dim}" class="mono">release-decision</text>`;
    ["patch", "window", "safety"].forEach((k) => {
      const [x, y] = pos[k];
      svg += `<path d="M178 56 C220 56, 232 ${y}, ${x} ${y}" fill="none" stroke="${tBad(k) ? P.err : P.line}" stroke-width="1.6"/>`;
    });
    svg += `<path d="M510 90 C610 90, 650 28, 760 28" fill="none" stroke="${P.err}" stroke-width="1.5" stroke-dasharray="4 4"/>
            <text x="646" y="34" font-size="10" fill="${P.errFg}" class="mono" text-anchor="middle" style="paint-order:stroke;stroke:${P.bg};stroke-width:4px">wants accepted ✗</text>`;
    ["patch", "window", "safety"].forEach((k) => {
      const [, y] = pos[k];
      const bad = tBad(k);
      svg += `<path d="M510 ${y} C620 ${y}, 650 78, 760 78" fill="none" stroke="${bad ? P.err : (k === "safety" ? P.warn : P.ok)}" stroke-width="${bad ? 2 : 1.5}"/>`;
    });
    Object.keys(pos).forEach((k) => {
      const n = T_NODES[k], [x, y] = pos[k], bad = tBad(k) || (k === "recommend" && upBad);
      const col = bad ? P.err : (n.status === "accepted" ? P.ok : (n.status === "incomplete" ? P.warn : P.err));
      const lbl = bad ? "MISMATCH" : n.status.toUpperCase();
      const sel = tSel === k;
      const w = k === "recommend" || k === "deploy" ? 310 : 230;
      svg += `<g style="cursor:pointer" data-k="${k}">
        <rect x="${x}" y="${y - 15}" width="${w}" height="30" rx="6" fill="${sel ? P.head : P.card}" stroke="${col}" stroke-opacity="${sel ? 1 : .6}" stroke-width="${sel ? 2 : 1.2}"/>
        <rect x="${x}" y="${y - 15}" width="4" height="30" rx="2" fill="${col}"/>
        <text x="${x + 14}" y="${y + 4}" font-size="11.5" fill="${P.ink}" font-weight="600" class="mono">${n.name}</text>
        <text x="${x + w - 12}" y="${y + 4}" text-anchor="end" font-size="10" fill="${col}" class="mono" font-weight="600">${lbl}</text>
      </g>`;
    });
    $("#tamp-dag").innerHTML = svg;
    $$("#tamp-dag g[data-k]").forEach((g) => g.addEventListener("click", () => { tSel = g.dataset.k; renderTamper(); }));

    const n = T_NODES[tSel];
    const expected = sha256(n.orig);
    const actual = sha256(n.cur);
    const bad = actual !== expected;
    const editable = tSel !== "deploy";
    $("#tamp-rec-title").textContent = `receipt · ${n.name} (slot: ${n.slot}, gen: ${n.gen})`;
    const vp = $("#tamp-verify-pill");
    if (tSel === "deploy") { vp.className = "pill pill-err mono"; vp.textContent = "ErrTaskDependency"; }
    else if (bad) { vp.className = "pill pill-err mono"; vp.textContent = "ArtifactRef.Verify: FAIL"; }
    else if (tSel === "recommend" && upBad) { vp.className = "pill pill-err mono"; vp.textContent = "Input handoff invalid"; }
    else { vp.className = "pill pill-ok mono"; vp.textContent = "ArtifactRef.Verify: OK"; }

    let diffHtml = "";
    for (let i = 0; i < 64; i++) {
      diffHtml += actual[i] !== expected[i] ? `<span style="color:#fca5a5;background:rgba(239,68,68,.3)">${actual[i]}</span>` : actual[i];
    }
    $("#tamp-rec-body").innerHTML = `
      <div style="font-size:12.5px;color:var(--fg-dim)">${esc(n.note)}</div>
      <div>
        <div class="mono" style="display:flex;justify-content:space-between;font-size:11px;color:var(--fg-dim);margin-bottom:4px">
          <span>ARTIFACT BYTES (${esc(n.media)}) ${editable ? "· EDITABLE" : ""}</span>
          <span>${new TextEncoder().encode(n.cur).length} B (pinned: ${new TextEncoder().encode(n.orig).length} B)</span>
        </div>
        <textarea id="tamp-input" class="edit-area mono ${bad ? "bad" : ""}" spellcheck="false" ${editable ? "" : "disabled"}>${esc(n.cur)}</textarea>
      </div>
      <div class="codebox mono" style="font-size:11.5px;display:flex;flex-direction:column;gap:6px;word-break:break-all;border-color:${bad ? "var(--err)" : "var(--line)"}">
        <div><span style="color:#7c8598">pinned sha256:  </span><span style="color:#8be2a8">${expected}</span></div>
        <div><span style="color:#7c8598">actual sha256:  </span><span style="color:${bad ? "#e8eaed" : "#8be2a8"}">${diffHtml}</span></div>
        <div style="border-top:1px solid #1f2533;padding-top:6px;color:#9aa0a6">witness: <span style="color:#c8cdd6">${esc(n.witness)}</span></div>
      </div>
      ${bad ? '<div class="mono" style="font-size:11.5px;color:var(--err-fg)">✗ Avalanche mismatch detected locally in browser. Changing one byte breaks ReturnManifest and invalidates downstream recommend’s input pin.</div>' : (tSel === "recommend" && upBad ? '<div class="mono" style="font-size:11.5px;color:var(--err-fg)">✗ An upstream artifact was tampered. VerifyTaskHandoff rejects this input bundle.</div>' : "")}`;
    const inp = $("#tamp-input");
    if (inp) {
      inp.addEventListener("input", () => {
        const posC = inp.selectionStart;
        n.cur = inp.value;
        renderTamper();
        const el = $("#tamp-input");
        el.focus();
        el.setSelectionRange(posC, posC);
      });
    }
  }
  function addTraceLine() {
    if (tLine >= T_TRACE.length) return false;
    const [c, t] = T_TRACE[tLine++];
    const d = document.createElement("div");
    d.className = "pop";
    d.style.color = c;
    d.textContent = t;
    $("#tamp-log").appendChild(d);
    return true;
  }
  function runTamper() {
    tStarted = true;
    clearInterval(tTimer);
    tLine = 0;
    $("#tamp-log").innerHTML = "";
    tTimer = setInterval(() => { if (!addTraceLine()) clearInterval(tTimer); }, 150);
  }
  $("#tamp-replay").addEventListener("click", runTamper);
  $("#tamp-step").addEventListener("click", () => { clearInterval(tTimer); addTraceLine(); });
  $("#tamp-flip").addEventListener("click", () => {
    T_NODES.patch.cur = T_NODES.patch.cur === FIXTURES.patch.text ? '{"max_attempts":9}' : FIXTURES.patch.text;
    tSel = "patch";
    renderTamper();
  });
  $("#tamp-reset").addEventListener("click", () => { Object.values(T_NODES).forEach((n) => { n.cur = n.orig; }); renderTamper(); });

  // ── 3B. HEIGHT & DEADLINES (#inspector/height) ───────────────────────────
  const GO_LINES = [
    "oldPatch, _ := d.claim(patch, 0, 1)      // gen:1, ReturnBy:13",
    "oldHead, _  := d.work(oldPatch, 2, cfg)  // unfinalized",
    "// ... host clock passes ReturnByHeight (13) ...",
    "newPatch, _ := d.claim(patch, 1, 16)     // gen:2, ReturnBy:28",
    "_, err := d.tasks.Finalize(oldPatch.lease, oldHead, 16)",
    "// => nex.ErrTaskStale (superseded by gen:2)",
    "d.tasks.Finalize(newPatch.lease, newHead, 16) // TaskAccepted",
    "safety, _ := d.claim(safetyTask, 0, 16)  // witness absent",
    'apply(owner, "incomplete", h=28)         // IncompleteReturn',
    "_, err = d.claim(deploy, 0, 29)          // wants accepted",
    "// => nex.ErrTaskDependency (incomplete blocked)",
    "d.claim(recommend, 0, 29)                // opts in incomplete",
  ];
  let hVal = 16, hTimer = null;
  function renderHeight() {
    const P = pal();
    $("#h-val").textContent = hVal;
    $("#h-range").value = hVal;
    const x = (h) => 148 + ((h - 1) / 29) * 504;
    let svg = "";
    [1, 5, 10, 13, 16, 20, 24, 28, 30].forEach((h) => {
      svg += `<line x1="${x(h)}" y1="24" x2="${x(h)}" y2="292" stroke="${[13, 16, 28].includes(h) ? P.line : P.soft}" ${[13, 28].includes(h) ? 'stroke-dasharray="3 3"' : ""}/>
              <text x="${x(h)}" y="16" text-anchor="middle" font-size="10.5" fill="${P.mute}" class="mono">h=${h}</text>`;
    });
    [["patch · gen 1", "oldPatch", 58], ["patch · gen 2", "newPatch", 120], ["safety · gen 1", "no witness", 182], ["follow-ups", "deploy / rec", 248]].forEach(([a, b, y]) => {
      svg += `<text x="12" y="${y}" font-size="12" font-weight="700" fill="${P.ink}" class="mono">${a}</text>
              <text x="12" y="${y + 14}" font-size="10.5" fill="${P.dim}" class="mono">${b}</text>
              <line x1="140" y1="${y + 4}" x2="660" y2="${y + 4}" stroke="${P.soft}"/>`;
    });
    const w1 = Math.max(2, x(Math.min(hVal, 13)) - x(1));
    svg += `<rect x="${x(1)}" y="48" width="${x(13) - x(1)}" height="24" rx="4" fill="${P.deep}" stroke="${P.line}" stroke-dasharray="3 2"/>
            <rect x="${x(1)}" y="48" width="${w1}" height="24" rx="4" fill="${hVal >= 16 ? P.errBg : P.nxBg}" stroke="${hVal >= 16 ? P.err : P.nx}" stroke-width="1.5"/>`;
    if (hVal >= 2) svg += `<circle cx="${x(2)}" cy="60" r="5" fill="${P.nx}"/><text x="${x(2) + 8}" y="43" font-size="10" fill="${P.nx}" class="mono">work ok (unfinalized)</text>`;
    if (hVal >= 13) svg += `<text x="${x(13)}" y="85" text-anchor="middle" font-size="10" fill="${P.warnFg}" class="mono">ReturnBy expired</text>`;
    if (hVal >= 16) {
      svg += `<line x1="${x(13)}" y1="60" x2="${x(16)}" y2="60" stroke="${P.err}" stroke-width="1.5" stroke-dasharray="3 2"/>
              <circle cx="${x(16)}" cy="60" r="6" fill="${P.err}"/><text x="${x(16) + 10}" y="64" font-size="10.5" fill="${P.errFg}" font-weight="700" class="mono">ErrTaskStale ✗</text>`;
      const w2 = Math.max(12, x(Math.min(hVal, 18)) - x(16));
      svg += `<rect x="${x(16)}" y="110" width="${x(28) - x(16)}" height="24" rx="4" fill="${P.deep}" stroke="${P.ok}" stroke-opacity=".35" stroke-dasharray="3 2"/>
              <rect x="${x(16)}" y="110" width="${w2}" height="24" rx="4" fill="${P.okBg}" stroke="${P.ok}" stroke-width="1.6"/>
              <text x="${x(16) + 8}" y="126" font-size="10.5" fill="${P.okFg}" font-weight="700" class="mono">TaskAccepted ✓ (gen:2)</text>`;
      const w3 = Math.max(8, x(Math.min(hVal, 28)) - x(16));
      svg += `<rect x="${x(16)}" y="172" width="${w3}" height="24" rx="4" fill="${P.warnBg}" stroke="${P.warn}" stroke-width="1.5"/>
              <text x="${x(16) + 8}" y="188" font-size="10.5" fill="${P.warnFg}" class="mono">${hVal >= 28 ? "IncompleteReturn (saved)" : "waiting for witness…"}</text>`;
    }
    if (hVal >= 29) {
      svg += `<rect x="${x(19.6)}" y="226" width="${x(29.8) - x(19.6)}" height="22" rx="4" fill="${P.errBg}" stroke="${P.err}" stroke-width="1.4"/>
              <text x="${x(20.1)}" y="241" font-size="10" fill="${P.errFg}" font-weight="700" class="mono">deploy → ErrTaskDependency</text>
              <rect x="${x(19.6)}" y="254" width="${x(29.8) - x(19.6)}" height="22" rx="4" fill="${P.okBg}" stroke="${P.ok}" stroke-width="1.4"/>
              <text x="${x(20.1)}" y="269" font-size="10" fill="${P.okFg}" font-weight="700" class="mono">recommend → HOLD ✓</text>`;
    }
    svg += `<line x1="${x(hVal)}" y1="20" x2="${x(hVal)}" y2="294" stroke="${P.nx}" stroke-width="2"/>
            <polygon points="${x(hVal) - 5},20 ${x(hVal) + 5},20 ${x(hVal)},27" fill="${P.nx}"/>`;
    $("#h-svg").innerHTML = svg;

    let hl = 0, cls = "hi", msg = '<b>h=1:</b> Planner signs <code class="mono">oldPatch</code> with <code class="mono">Generation: 1</code>, <code class="mono">ReturnByHeight: 13</code>.';
    if (hVal >= 2 && hVal < 13) { hl = 1; msg = '<b>h=2:</b> First worker completes work &amp; review, but stops before calling <code class="mono">Finalize</code>.'; }
    else if (hVal >= 13 && hVal < 16) { hl = 2; cls = "warn"; msg = `<b>h=${hVal}:</b> <code class="mono">ReturnByHeight (13)</code> passed. The task is reclaimable by a new generation.`; }
    else if (hVal >= 16 && hVal < 19) { hl = 5; cls = "err"; msg = '<b>h=16:</b> <code class="mono">newPatch</code> claims <code class="mono">Generation: 2</code>. When <code class="mono">oldPatch</code> attempts <code class="mono">Finalize</code>, the kernel returns <code class="mono">nex.ErrTaskStale</code>.'; }
    else if (hVal >= 19 && hVal < 28) { hl = 7; cls = "warn"; msg = `<b>h=${hVal}:</b> <code class="mono">patch</code> &amp; <code class="mono">window</code> are accepted. <code class="mono">safety</code> is waiting on its required witness.`; }
    else if (hVal === 28) { hl = 8; cls = "warn"; msg = '<b>h=28:</b> Deadline reached. Owner applies <code class="mono">IncompleteReturn</code> — evidence is preserved, never marked accepted.'; }
    else if (hVal >= 29) {
      hl = hVal === 29 ? 10 : 11; cls = hVal === 29 ? "err" : "ok";
      msg = hVal === 29
        ? '<b>h=29:</b> <code class="mono">deploy</code> requires <code class="mono">safety = TaskAccepted</code> → rejected with <code class="mono">nex.ErrTaskDependency</code>.'
        : '<b>h=30:</b> <code class="mono">recommend</code> explicitly opts into <code class="mono">safety = TaskIncomplete</code> → accepted with decision <i>Hold Monday 16:00 UTC release</i>.';
    }
    $("#h-event").innerHTML = msg;
    $("#h-code").innerHTML = GO_LINES.map((l, i) => `<span class="go-ln ${i === hl ? cls : ""}">${String(i + 1).padStart(2, " ")}  ${esc(l)}</span>`).join("");
  }
  $("#h-marks").innerHTML = [[1, "h=1"], [13, "expire"], [16, "stale"], [28, "incomplete"], [30, "gate"]].map(([h, t]) => `<button class="btn sm mono" type="button" data-h="${h}">${t}</button>`).join("");
  $$("#h-marks button").forEach((b) => b.addEventListener("click", () => { clearInterval(hTimer); hTimer = null; $("#h-play").textContent = "Play"; hVal = +b.dataset.h; renderHeight(); }));
  $("#h-range").addEventListener("input", (e) => { clearInterval(hTimer); hTimer = null; $("#h-play").textContent = "Play"; hVal = +e.target.value; renderHeight(); });
  $("#h-play").addEventListener("click", () => {
    if (hTimer) { clearInterval(hTimer); hTimer = null; $("#h-play").textContent = "Play"; return; }
    if (hVal >= 30) hVal = 1;
    $("#h-play").textContent = "Pause";
    hTimer = setInterval(() => {
      hVal++; renderHeight();
      if (hVal >= 30) { clearInterval(hTimer); hTimer = null; $("#h-play").textContent = "Play"; }
    }, 380);
  });

  // ── 4A. PORTUS × CASUS (#labs/portus) ────────────────────────────────────
  const CHUNK_B = DATA.fixtures.repro_chunk_bytes;
  const TOTAL_B = DATA.fixtures.repro_bytes;
  let pCh = [...Array(7).fill("done"), "cut", ...Array(8).fill("wait")];
  let pTamp = new Set(), pLink = "cut", pTimer = null, pLogs = [];
  function pLog(c, msg) {
    pLogs.unshift(`<div style="color:${c}">${esc(msg)}</div>`);
    if (pLogs.length > 20) pLogs.pop();
    $("#p-log").innerHTML = pLogs.join("");
  }
  function renderPortus() {
    const P = pal();
    const done = pCh.filter((x) => x === "done").length;
    const bad = pTamp.size > 0;
    const all = done === 16 && !bad;
    const st = $("#p-state");
    st.className = "pill mono " + (pLink === "cut" || bad ? "pill-err" : (all ? "pill-ok" : (pLink === "run" ? "pill-cl" : "pill-dim")));
    st.textContent = pLink === "cut" ? `CUT @ offset ${done}/16` : (all ? `PUBLISHED · ${TOTAL_B.toLocaleString()} B` : (bad && done === 16 ? "DIGEST REJECTED" : `${pLink === "run" ? "STREAMING" : "STAGING"} · ${done}/16`));

    const lc = pLink === "cut" ? P.err : (all ? P.ok : (pLink === "run" ? P.cl : P.line));
    $("#p-pipe").innerHTML = `
      <rect x="14" y="14" width="146" height="44" rx="6" fill="${P.card}" stroke="${P.cl}" stroke-opacity=".6"/>
      <text x="26" y="33" font-size="11" fill="${P.ink}" font-weight="600" class="mono">macos-arm64</text>
      <text x="26" y="48" font-size="10" fill="${P.dim}" class="mono">go1.27.4 · 2.75 MB</text>
      ${pLink === "cut"
        ? `<line x1="160" y1="36" x2="302" y2="36" stroke="${P.err}" stroke-width="2"/><line x1="338" y1="36" x2="480" y2="36" stroke="${P.err}" stroke-width="2"/><path d="M308 24 332 48M332 24 308 48" stroke="${P.err}" stroke-width="2.5"/><text x="320" y="64" text-anchor="middle" font-size="10" fill="${P.errFg}" class="mono">CASUS FAULT · OFFSET SAVED</text>`
        : `<line x1="160" y1="36" x2="480" y2="36" stroke="${lc}" stroke-width="2.2" ${pLink === "run" ? 'class="flow"' : ""}/>${pLink === "run" ? `<circle cy="36" r="4.5" fill="${P.clS}"><animate attributeName="cx" values="164;476" dur="0.9s" repeatCount="indefinite"/></circle>` : ""}`}
      <rect x="480" y="14" width="146" height="44" rx="6" fill="${P.card}" stroke="${all ? P.ok : P.line}"/>
      <text x="492" y="33" font-size="11" fill="${P.ink}" font-weight="600" class="mono">linux-x86_64</text>
      <text x="492" y="48" font-size="10" fill="${all ? P.okFg : P.dim}" class="mono">${all ? "published ✓" : "staging (locked)"}</text>`;

    $("#p-chunks").innerHTML = pCh.map((s, i) => {
      const b = pTamp.has(i);
      return `<button class="chk mono ${b ? "bad" : s}" type="button" data-i="${i}"><span>#${String(i).padStart(2, "0")}</span><span style="font-size:9.5px;opacity:.8">${b ? "BAD" : (s === "done" ? "OK" : (s === "fly" ? "→" : "·"))}</span></button>`;
    }).join("");
    $$("#p-chunks button").forEach((b) => b.addEventListener("click", () => {
      const i = +b.dataset.i;
      if (pTamp.has(i)) { pTamp.delete(i); pLog("#8be2a8", `portus: restored chunk #${i}`); }
      else { pTamp.add(i); pLog("#fca5a5", `casus: corrupted byte in chunk #${i}`); }
      renderPortus();
    }));

    const bytesDone = done === 16 ? TOTAL_B : done * CHUNK_B;
    $("#p-gate").innerHTML = [
      ["Bytes staged", `${bytesDone.toLocaleString()} / ${TOTAL_B.toLocaleString()} B`, done === 16 ? P.ok : P.clS],
      ["Prefix SHA-256", done ? sha256("prefix" + done + (bad ? "x" : "")).slice(0, 18) + "…" : "—", bad ? P.err : P.nc],
      ["Nexum pinned digest", bad ? "MISMATCH (publish blocked)" : (all ? "MATCH ✓" : "awaiting 16/16"), bad ? P.err : (all ? P.ok : P.dim)],
      ["Atomic publish", all ? "RELEASED to target" : "LOCKED in staging", all ? P.ok : P.warnFg],
    ].map(([k, v, c]) => `<div class="stripe card" style="border-left-color:${c};padding:7px 10px;border-radius:0 6px 6px 0;font-size:12px"><div style="color:var(--fg-dim);font-size:11px">${k}</div><div class="mono" style="color:${c};margin-top:1px">${v}</div></div>`).join("");
  }
  function pTick() {
    const idx = pCh.findIndex((x) => x !== "done");
    if (idx === -1) {
      clearInterval(pTimer); pTimer = null; pLink = "idle";
      pLog(pTamp.size ? "#fca5a5" : "#8be2a8", pTamp.size ? "nexum: REJECTED — digest mismatch on staging buffer" : "nexum: digest verified → portus published atomically");
      renderPortus(); return;
    }
    pCh[idx] = "done";
    if (idx + 1 < 16) pCh[idx + 1] = "fly";
    pLog("#80afff", `portus: verified chunk #${idx} (offset ${(idx === 15 ? TOTAL_B : (idx + 1) * CHUNK_B).toLocaleString()} B)`);
    renderPortus();
  }
  $("#p-start").addEventListener("click", () => { if (pLink === "run") return; pLink = "run"; pCh = pCh.map((x) => x === "cut" ? "wait" : x); pLog("#c8cdd6", "portus: starting transfer (16 chunks)"); pTimer = setInterval(pTick, 300); renderPortus(); });
  $("#p-cut").addEventListener("click", () => { clearInterval(pTimer); pTimer = null; pLink = "cut"; pCh = pCh.map((x) => x === "fly" ? "cut" : x); pLog("#ef4444", "casus: LINK SEVERED — verified chunks preserved"); renderPortus(); });
  $("#p-resume").addEventListener("click", () => { if (pLink === "run") return; const from = pCh.findIndex((x) => x !== "done"); if (from < 0) return; pTamp.clear(); pLink = "run"; pCh = pCh.map((x) => x === "cut" ? "wait" : x); pLog("#8be2a8", `portus: resuming strictly at chunk #${from} (0 re-sent)`); pTimer = setInterval(pTick, 300); renderPortus(); });
  $("#p-tamper").addEventListener("click", () => { pTamp.add(10); pLog("#ef4444", "casus: flipped 1 bit in chunk #10"); renderPortus(); });
  $("#p-reset").addEventListener("click", () => { clearInterval(pTimer); pTimer = null; pCh = Array(16).fill("wait"); pTamp.clear(); pLink = "idle"; pLogs = []; pLog("#9aa0a6", "ready · click Start transfer"); renderPortus(); });
  pLog("#80afff", "portus: verified chunks #0..#6 (1,204,546 B)");
  pLog("#ef4444", "casus: LINK SEVERED at chunk #7 — click Portus: resume");

  // ── 4B. VESTIGIUM × CONCORDIA (#labs/vestigium) ──────────────────────────
  let vst = { a: 0.84, b: 0.79, na: 120, nb: 80, bExp: false, stale: new Set(), rechecked: false };
  function renderVestigium() {
    const P = pal();
    const stale = vst.stale.size > 0;
    const mean = vst.bExp ? vst.a : (vst.a * vst.na + vst.b * vst.nb) / (vst.na + vst.nb);
    const shown = stale ? 0.82 : mean;
    const pill = $("#v-state");
    pill.className = "pill mono " + (stale ? "pill-warn" : "pill-ok");
    pill.textContent = stale ? `${vst.stale.size} NODES STALE` : (vst.rechecked ? "SELECTIVELY RECHECKED" : "ALL FRESH");

    const node = (id, x, y, title, sub) => {
      const isS = vst.stale.has(id), isE = id === "labB" && vst.bExp;
      const c = isE ? P.err : (isS ? P.warn : P.ok);
      const fill = isE ? P.errBg : (isS ? P.warnBg : P.card);
      const fg = isE ? P.errFg : (isS ? P.warnFg : P.okFg);
      return `<rect x="${x}" y="${y}" width="164" height="58" rx="7" fill="${fill}" stroke="${c}" stroke-width="${isS || isE ? 1.8 : 1.3}"/>
              <rect x="${x}" y="${y}" width="4" height="58" rx="2" fill="${c}"/>
              <text x="${x + 13}" y="${y + 20}" font-size="11.5" fill="${P.ink}" font-weight="600" class="mono">${title}</text>
              <text x="${x + 13}" y="${y + 36}" font-size="10.5" fill="${P.dim}" class="mono">${sub}</text>
              <text x="${x + 13}" y="${y + 50}" font-size="9.5" fill="${fg}" font-weight="600" class="mono">${isE ? "EXPIRED" : (isS ? "STALE → RECHECK" : "FRESH ✓")}</text>`;
    };
    const ec = (id) => vst.stale.has(id) ? P.warn : P.line;
    $("#v-svg").innerHTML = `
      <path d="M184 51 H248" stroke="${ec("agg")}" stroke-width="2" ${vst.stale.has("agg") ? 'class="flow"' : ""}/>
      <path d="M184 125 C216 125, 216 64, 248 64" fill="none" stroke="${ec("agg")}" stroke-width="2" ${vst.stale.has("agg") ? 'class="flow"' : ""}/>
      <path d="M412 58 H476" stroke="${ec("gate")}" stroke-width="2" ${vst.stale.has("gate") ? 'class="flow"' : ""}/>
      ${node("labA", 20, 22, "lab-a (signed)", `n=120 · mean=${vst.a.toFixed(2)}`)}
      ${node("labB", 20, 96, "lab-b (signed)", `n=80 · mean=${vst.b.toFixed(2)}`)}
      ${node("agg", 248, 29, "concordia-agg", `weighted=${shown.toFixed(3)}`)}
      ${node("gate", 476, 29, "release-gate", "threshold ≥ 0.75")}
      <line x1="20" y1="168" x2="640" y2="168" stroke="${P.soft}" stroke-dasharray="4 4"/>
      <path d="M184 198 H476" stroke="${P.ok}" stroke-opacity=".35" stroke-width="1.6"/>
      <rect x="20" y="178" width="164" height="38" rx="6" fill="${P.okBg}" stroke="${P.ok}" stroke-opacity=".55"/><text x="32" y="201" font-size="11" fill="${P.okFg}" class="mono">capacity · fresh</text>
      <rect x="476" y="178" width="164" height="38" rx="6" fill="${P.okBg}" stroke="${P.ok}" stroke-opacity=".55"/><text x="488" y="201" font-size="11" fill="${P.okFg}" class="mono">skipped (0 work)</text>`;

    $("#v-info").innerHTML = `
      <div class="mono" style="font-size:11px;color:var(--fg-dim);letter-spacing:.06em">CONCORDIA WEIGHTED MEAN</div>
      <div class="codebox mono" style="font-size:12px">
        ${vst.bExp ? `(${vst.na}×${vst.a.toFixed(2)}) / ${vst.na} = <b style="color:#59d7b3">${mean.toFixed(3)}</b>`
          : `(${vst.na}×${vst.a.toFixed(2)} + ${vst.nb}×${vst.b.toFixed(2)}) / 200 = <b style="color:${mean >= .75 ? "#59d7b3" : "#fca5a5"}">${mean.toFixed(3)}</b>`}
      </div>
      <div class="stripe card" style="border-left-color:${stale ? P.warn : P.ok};padding:9px 11px;border-radius:0 6px 6px 0;font-size:12.5px">
        ${stale ? '<b>Vestigium flagged 2 downstream nodes:</b> <code class="mono">concordia-agg</code> and <code class="mono">release-gate</code>. Click <b>Nectere: recheck stale</b> to recompute only those — <code class="mono">capacity</code> stays untouched.'
          : `<b>Gate verdict:</b> ${mean >= .75 ? "PASS (≥ 0.75)" : "HOLD (< 0.75)"}. Slot <code class="mono">aggregation</code> is verified via <code class="mono">nex.VerifyRequiredMethod</code>.`}
      </div>
      <div class="mono" style="font-size:11px;color:var(--fg-mute);margin-top:auto">methodHash: nex.Hash(["nectere/concordia/v1", policyDigest])</div>`;
  }
  $("#v-mut-a").addEventListener("click", () => { vst.a = vst.a === 0.84 ? 0.62 : 0.84; vst.stale = new Set(["agg", "gate"]); vst.rechecked = false; renderVestigium(); });
  $("#v-exp-b").addEventListener("click", () => { vst.bExp = !vst.bExp; vst.stale = new Set(["agg", "gate"]); vst.rechecked = false; renderVestigium(); });
  $("#v-recheck").addEventListener("click", () => { vst.stale.clear(); vst.rechecked = true; renderVestigium(); });
  $("#v-reset").addEventListener("click", () => { vst = { a: 0.84, b: 0.79, na: 120, nb: 80, bExp: false, stale: new Set(), rechecked: false }; renderVestigium(); });

  // ── 4C. NEXUM V3 GOVERNANCE (#labs/v3) ───────────────────────────────────
  const SOD_NODES = [
    { id: "root-A", x: 85, y: 52, root: "A", lbl: "root-A" },
    { id: "worker-a1", x: 235, y: 52, root: "A", lbl: "worker-a1 (author)" },
    { id: "sub-a2", x: 410, y: 52, root: "A", lbl: "sub-a2 (KV fork)" },
    { id: "sib-a3", x: 235, y: 118, root: "A", lbl: "sib-a3 (fork)" },
    { id: "root-B", x: 85, y: 194, root: "B", lbl: "root-B" },
    { id: "witness-b1", x: 265, y: 194, root: "B", lbl: "witness-b1" },
    { id: "witness-c1", x: 435, y: 194, root: "C", lbl: "witness-c1" },
  ];
  let sodPick = "sub-a2", sodSeize = false;
  function renderSod() {
    const P = pal();
    const n = SOD_NODES.find((x) => x.id === sodPick);
    const bad = sodSeize || n.root === "A";
    let s = `<rect x="20" y="16" width="500" height="126" rx="10" fill="${bad && !sodSeize ? (P.dark ? "rgba(239,68,68,.07)" : "rgba(220,38,38,.05)") : (P.dark ? "rgba(182,164,255,.05)" : "rgba(88,66,184,.04)")}" stroke="${bad && !sodSeize ? P.err : P.nx}" stroke-opacity=".4" stroke-dasharray="4 4"/>
             <text x="32" y="31" font-size="10" fill="${bad && !sodSeize ? P.errFg : P.nx}" class="mono">UNION-FIND CLASS · ForkRootConvID = root-A</text>
             <line x1="125" y1="52" x2="170" y2="52" stroke="${P.nx}" stroke-width="2" stroke-opacity=".6"/>
             <line x1="300" y1="52" x2="345" y2="52" stroke="${P.nx}" stroke-width="2" stroke-opacity=".6"/>
             <path d="M125 58 L170 112" stroke="${P.nx}" stroke-width="2" stroke-opacity=".6"/>
             <line x1="125" y1="194" x2="205" y2="194" stroke="${P.ok}" stroke-width="2" stroke-opacity=".6"/>`;
    if (!sodSeize) s += `<path d="M235 72 Q ${(235 + n.x) / 2} ${(72 + n.y) / 2 + (n.root === "A" ? 28 : 0)}, ${n.x} ${n.y - 18}" fill="none" stroke="${bad ? P.err : P.ok}" stroke-width="2.2" class="flow"/>`;
    else s += `<path d="M265 174 Q 210 120, 235 72" fill="none" stroke="${P.err}" stroke-width="2.2" class="flow"/><text x="315" y="135" font-size="10.5" fill="${P.errFg}" class="mono">dissenter claims fix lease ✗</text>`;
    SOD_NODES.forEach((nd) => {
      const sel = !sodSeize && nd.id === sodPick, isAuth = nd.id === "worker-a1";
      const c = isAuth ? P.nx : (sel ? (bad ? P.err : P.ok) : (nd.root === "A" ? P.nx : P.nc));
      const fill = sel ? (bad ? P.errBg : P.okBg) : (isAuth ? P.nxBg : P.card);
      const w = nd.lbl.length > 13 ? 132 : 104;
      s += `<g style="cursor:${isAuth ? "default" : "pointer"}" data-id="${nd.id}">
        <rect x="${nd.x - w / 2}" y="${nd.y - 17}" width="${w}" height="34" rx="7" fill="${fill}" stroke="${c}" stroke-width="${sel || isAuth ? 2 : 1.2}"/>
        <text x="${nd.x}" y="${nd.y + 4}" text-anchor="middle" font-size="10.5" fill="${P.ink}" class="mono" font-weight="${sel || isAuth ? 700 : 500}">${nd.lbl}</text>
      </g>`;
    });
    $("#sod-svg").innerHTML = s;
    $$("#sod-svg g[data-id]").forEach((g) => g.addEventListener("click", () => { if (g.dataset.id !== "worker-a1") { sodSeize = false; sodPick = g.dataset.id; renderSod(); } }));
    const out = $("#sod-out");
    out.style.borderLeftColor = bad ? P.err : P.ok;
    out.innerHTML = sodSeize
      ? '<b class="mono" style="color:var(--err-fg)">ErrDissentSeizeViolation</b> — <code class="mono">witness-b1</code> issued a blocking dissent on <code class="mono">worker-a1</code>, so it cannot seize the remediation lease itself.'
      : bad ? `<b class="mono" style="color:var(--err-fg)">ErrForkTaintViolation</b> — <code class="mono">${n.id}</code> shares <code class="mono">ForkRootConvID = root-A</code> with <code class="mono">worker-a1</code>.`
        : `<b class="mono" style="color:var(--ok-fg)">ALLOWED · DISJOINT LINEAGE</b> — <code class="mono">${n.id}</code> has root <code class="mono">root-${n.root} ≠ root-A</code>.`;
  }
  $("#sod-seize").addEventListener("click", () => { sodSeize = !sodSeize; renderSod(); });

  let accPhase = 2, accShares = new Set([0, 1]);
  function renderAccord() {
    const P = pal();
    const open = accPhase === 2 && accShares.size >= 3;
    const p1c = accPhase >= 1 ? P.ok : P.nx;
    let s = `<rect x="18" y="16" width="136" height="58" rx="7" fill="${P.card}" stroke="${p1c}"/>
             <text x="28" y="34" font-size="10" fill="${p1c}" class="mono" font-weight="600">PHASE 1 · PROPOSE</text>
             <text x="28" y="49" font-size="10.5" fill="${P.ink}" class="mono">[0] Hold  [1] Ship</text>
             <text x="28" y="64" font-size="9.5" fill="${P.dim}" class="mono">${accPhase >= 1 ? "FreezeCommitment ✓" : "open for options"}</text>
             <rect x="190" y="16" width="160" height="106" rx="7" fill="${P.card}" stroke="${accPhase >= 2 ? P.seal : P.line}"/>
             <text x="200" y="34" font-size="10" fill="${P.seal}" class="mono" font-weight="600">PHASE 2 · NXOR\\x01</text>`;
    ["c₁", "c₂", "c₃", "c₄", "c₅"].forEach((v, i) => {
      const vx = 204 + i * 29;
      s += `<rect x="${vx}" y="44" width="23" height="28" rx="4" fill="${accPhase >= 2 ? P.sealBg : P.deep}" stroke="${accPhase >= 2 ? P.seal : P.line}"/>
            <text x="${vx + 11.5}" y="62" text-anchor="middle" font-size="10.5" fill="${accPhase >= 2 ? P.ink : P.mute}" class="mono">${v}</text>`;
      if (accPhase >= 2) s += `<line x1="${vx + 11.5}" y1="72" x2="270" y2="90" stroke="${P.seal}" stroke-opacity=".45" stroke-width="1.2"/>`;
    });
    s += `<text x="270" y="106" text-anchor="middle" font-size="10" fill="${accPhase >= 2 ? P.seal : P.mute}" class="mono">${accPhase >= 2 ? "C_agg = ∏ cᵢ mod N²" : "awaiting ballots"}</text>
          <text x="270" y="117" text-anchor="middle" font-size="9" fill="${P.mute}" class="mono">${accPhase >= 2 ? "CDS94 bit proofs ✓" : "≥ 3072-bit Paillier"}</text>
          <line x1="154" y1="45" x2="190" y2="45" stroke="${accPhase >= 1 ? P.nx : P.line}" stroke-width="1.8" ${accPhase === 1 ? 'class="flow"' : ""}/>
          <rect x="386" y="16" width="136" height="106" rx="7" fill="${open ? P.okBg : P.card}" stroke="${open ? P.ok : P.line}" stroke-width="${open ? 2 : 1.3}"/>
          <text x="398" y="34" font-size="10" fill="${open ? P.okFg : P.dim}" class="mono" font-weight="600">TALLY · (3,5)</text>`;
    s += open
      ? `<text x="454" y="64" text-anchor="middle" font-size="18" fill="${P.okFg}" font-weight="700" class="mono">4 Hold</text>
         <text x="454" y="84" text-anchor="middle" font-size="13" fill="${P.sub}" class="mono">1 Ship</text>
         <text x="454" y="106" text-anchor="middle" font-size="9.5" fill="${P.nc}" class="mono">individual votes sealed</text>`
      : `<text x="454" y="70" text-anchor="middle" font-size="14" fill="${P.seal}" font-weight="700" class="mono">[ SEALED ]</text>
         <text x="454" y="92" text-anchor="middle" font-size="10" fill="${P.mute}" class="mono">${accPhase < 2 ? "cast ballots first" : `${accShares.size} / 3 shares`}</text>`;
    s += `<line x1="350" y1="68" x2="386" y2="68" stroke="${open ? P.ok : P.line}" stroke-width="1.8" ${accPhase === 2 && !open ? 'class="flow"' : ""}/>
          <text x="20" y="156" font-size="10" fill="${P.dim}" class="mono">THRESHOLD AUTHORITIES · CLICK ANY 3 FOR PARTIAL DECRYPTION (FELDMAN Cₖ)</text>`;
    for (let i = 0; i < 5; i++) {
      const ax = 20 + i * 102, on = accPhase === 2 && accShares.has(i);
      s += `<g style="cursor:${accPhase === 2 ? "pointer" : "default"}" data-auth="${i}" opacity="${accPhase === 2 ? 1 : .45}">
        <rect x="${ax}" y="168" width="92" height="58" rx="7" fill="${on ? P.ncBg : P.card}" stroke="${on ? P.nc : P.line}" stroke-width="${on ? 1.8 : 1.2}"/>
        <text x="${ax + 46}" y="188" text-anchor="middle" font-size="11" fill="${P.ink}" class="mono" font-weight="600">auth-${i + 1}</text>
        <text x="${ax + 46}" y="204" text-anchor="middle" font-size="9.5" fill="${on ? P.nc : P.mute}" class="mono">${on ? "share mᵢ ✓" : "click to sign"}</text>
        <text x="${ax + 46}" y="218" text-anchor="middle" font-size="9" fill="${P.mute}" class="mono">3072-bit</text>
      </g>`;
      if (on) s += `<line x1="${ax + 46}" y1="168" x2="454" y2="122" stroke="${P.nc}" stroke-opacity=".45" stroke-width="1.4" class="flow"/>`;
    }
    $("#acc-svg").innerHTML = s;
    $$("#acc-svg g[data-auth]").forEach((g) => g.addEventListener("click", () => {
      if (accPhase !== 2) return;
      const i = +g.dataset.auth;
      if (accShares.has(i)) accShares.delete(i); else accShares.add(i);
      renderAccord();
    }));
    const ctrl = $("#acc-ctrl");
    if (accPhase === 0) ctrl.innerHTML = '<span style="color:var(--fg-dim)">Step 1: lock the candidate option set.</span><button class="btn sm pri" id="acc-go1" type="button">FreezeOptionsCommitment</button>';
    else if (accPhase === 1) ctrl.innerHTML = '<span style="color:var(--fg-dim)">Step 2: 5 voters cast encrypted <code class="mono">NXOR\\x01</code> ballots.</span><button class="btn sm pri" id="acc-go2" type="button">Cast &amp; multiply 5 ballots</button>';
    else ctrl.innerHTML = `<span style="color:var(--fg-dim)">Step 3: <b style="color:${open ? "var(--ok-fg)" : "var(--fg)"}">${accShares.size}/3</b> partial decryptions submitted. ${open ? "Quorum met — tally unlocked without single-host key custody." : "Click 3 authorities above."}</span><span class="pill ${open ? "pill-ok" : "pill-nx"} mono">${open ? "UNLOCKED" : "SEALED"}</span>`;
    if ($("#acc-go1")) $("#acc-go1").addEventListener("click", () => { accPhase = 1; renderAccord(); });
    if ($("#acc-go2")) $("#acc-go2").addEventListener("click", () => { accPhase = 2; accShares = new Set([0]); renderAccord(); });
  }
  $("#acc-reset").addEventListener("click", () => { accPhase = 0; accShares = new Set(); renderAccord(); });

  // ── 4D. FARI & ROOTS (#labs/fari) ────────────────────────────────────────
  const F_SCEN = {
    stream: [
      { id: "f1", from: "a", kind: "part", tok: "[1, 2]", reply: null },
      { id: "f2", from: "b", kind: "part", tok: "[9]", reply: null },
      { id: "f3", from: "a", kind: "part", tok: "[3]", reply: "f1" },
      { id: "f4", from: "b", kind: "cancel", tok: "[]", reply: "f2" },
      { id: "f5", from: "a", kind: "end", tok: "[4]", reply: "f3" },
    ],
    clarify: [
      { id: "f1", from: "a", kind: "say", tok: "[11, 15, 8]", reply: null },
      { id: "f2", from: "b", kind: "which", tok: "[]", reply: "f1" },
      { id: "f3", from: "a", kind: "clarify", tok: "[11, 15, 8, 4]", reply: "f2" },
    ],
  };
  let fKey = "stream", fIdx = 4;
  function renderFari() {
    const P = pal();
    const bad = $("#f-bad").checked;
    const list = F_SCEN[fKey];
    const sent = list.slice(0, fIdx);
    const recv = bad ? [] : sent;
    const rHash = sent.length ? sha256(fKey + sent.length) : "00000000";
    const rL = rHash.slice(0, 4) + "…" + rHash.slice(-4);
    const rR = recv.length ? rL : "0000…0000";

    $("#f-sc1").classList.toggle("act", fKey === "stream");
    $("#f-sc2").classList.toggle("act", fKey === "clarify");
    $("#f-next").textContent = fIdx >= list.length ? "Restart stream ↻" : "Send next frame →";
    $("#f-bundle-r").innerHTML = bad ? 'bundle: <span style="color:var(--err-fg)">ffff…0019 (MISMATCH)</span><br>graph: rejecting frames' : 'bundle: <span style="color:var(--fg-sub)">c94f…7a12</span><br>graph: local · Nexum';
    $("#f-count").textContent = `count: ${recv.length} / ${list.length}`;
    $("#f-root-l").innerHTML = `root: <span style="color:var(--fr)">${rL}</span>`;
    $("#f-root-r").innerHTML = `root: <span style="color:${bad ? "var(--err-fg)" : "var(--nc)"}">${rR}</span>`;
    const eq = $("#f-eq");
    eq.className = "pill mono " + (bad && sent.length ? "pill-err" : "pill-ok");
    eq.textContent = bad && sent.length ? "REJECTED · BUNDLE DIGEST MISMATCH" : `ROOTS CONVERGED · ${rL}`;

    $("#f-frames").innerHTML = sent.map((f) => {
      const isA = f.from === "a";
      const c = f.kind === "cancel" ? P.err : (isA ? P.fr : P.nc);
      const canceled = fKey === "stream" && f.id === "f2" && fIdx >= 4;
      return `<div class="pop mono" style="display:flex;justify-content:${isA ? "flex-start" : "flex-end"}">
        <div style="max-width:86%;padding:7px 10px;border-radius:7px;border:1px solid ${bad ? P.err : c};background:${P.card};font-size:11.5px;${canceled ? "opacity:.45;text-decoration:line-through" : ""}">
          <span style="color:${c};font-weight:700">${f.kind}</span>
          <span style="margin-left:6px">${f.tok}</span>
          ${f.reply ? `<span style="color:var(--fg-dim);margin-left:6px">reply_to:${f.reply}</span>` : ""}
          <span style="color:${bad ? "var(--err-fg)" : "var(--fg-mute)"};margin-left:8px">${bad ? "✗ rejected" : (isA ? "a → b" : "b → a")}</span>
        </div>
      </div>`;
    }).join("");

    const asm = $("#f-asm");
    if (bad) asm.innerHTML = '<span style="color:var(--err-fg)">fail-closed: seat-2 vocabulary bundle digest does not match seat-1.</span>';
    else if (fKey === "stream") asm.innerHTML = `ch.read(final).tokens → <b style="color:var(--nc)">${fIdx >= 5 ? "(1, 2, 3, 4) · b’s stream canceled" : fIdx >= 3 ? "(1, 2, 3…)" : fIdx >= 1 ? "(1, 2…)" : "()"}</b>`;
    else asm.innerHTML = `ch.read(answer).tokens → <b style="color:var(--nc)">${fIdx >= 3 ? "(11, 15, 8, 4) · clarified" : fIdx >= 2 ? "awaiting clarify for f1" : fIdx >= 1 ? "(11, 15, 8)" : "()"}</b>`;

    const drawDag = (id, items, col) => {
      let s = "";
      items.forEach((f, i) => {
        const x = f.from === "a" ? 56 : 156, y = 26 + i * 38;
        if (f.reply) {
          const pi = items.findIndex((z) => z.id === f.reply);
          if (pi >= 0) s += `<line x1="${items[pi].from === "a" ? 56 : 156}" y1="${26 + pi * 38 + 12}" x2="${x}" y2="${y - 12}" stroke="${f.kind === "cancel" ? P.err : col}" stroke-width="1.6"/>`;
        }
        const c = f.kind === "cancel" ? P.err : (f.from === "a" ? P.fr : P.nc);
        s += `<rect x="${x - 40}" y="${y - 12}" width="80" height="24" rx="5" fill="${P.card}" stroke="${c}" stroke-width="1.3"/>
              <text x="${x}" y="${y + 4}" text-anchor="middle" font-size="10.5" fill="${P.ink}" class="mono">${f.id}:${f.kind}</text>`;
      });
      if (!items.length) s = `<text x="106" y="110" text-anchor="middle" font-size="11" fill="${P.mute}" class="mono">empty graph</text>`;
      $(id).innerHTML = s;
    };
    drawDag("#f-dag-l", sent, P.fr);
    drawDag("#f-dag-r", recv, P.nc);
  }
  $("#f-sc1").addEventListener("click", () => { fKey = "stream"; fIdx = 1; renderFari(); });
  $("#f-sc2").addEventListener("click", () => { fKey = "clarify"; fIdx = 1; renderFari(); });
  $("#f-bad").addEventListener("change", renderFari);
  $("#f-next").addEventListener("click", () => { const len = F_SCEN[fKey].length; fIdx = fIdx >= len ? 1 : fIdx + 1; renderFari(); });

  // ── 5. COLLECTION & ROADMAP (#collection) ────────────────────────────────
  let colFilter = "All", colQuery = "", colHover = null, colSel = null;
  function renderCollection() {
    $("#col-filters").innerHTML = ["All", "Tier 0", "Tier 1", "Experiment", "Archived"].map((f) =>
      `<button class="btn sm ${colFilter === f ? "act" : ""}" type="button" data-f="${f}">${f}</button>`
    ).join("");
    $$("#col-filters button").forEach((b) => b.addEventListener("click", () => { colFilter = b.dataset.f; renderCollection(); }));

    const q = colQuery.trim().toLowerCase();
    const list = DATA.components.filter((x) => {
      const tf = colFilter === "All" || x.tier === colFilter || (colFilter === "Tier 0" && (x.tier === "Core" || x.tier === "Integration"));
      const qf = !q || `${x.id} ${x.latin} ${x.tier} ${x.role} ${x.gate}`.toLowerCase().includes(q);
      return tf && qf;
    });
    $("#col-grid").innerHTML = list.map((x) => `
      <button class="col-card" type="button" data-id="${esc(x.id)}">
        <div style="display:flex;justify-content:space-between;align-items:baseline;gap:6px">
          <span style="font-weight:650;font-size:13.5px;color:${compColor(x)}">${esc(x.id)}</span>
          <span class="mono" style="font-size:10px;color:var(--fg-mute)">${esc(x.tier)}</span>
        </div>
        <div class="serif" style="font-size:11.5px;font-style:italic;color:var(--fg-mute)">${esc(x.latin)}</div>
        <div style="font-size:11.5px;color:var(--fg-sub);margin-top:5px;line-height:1.38">${esc(x.role)}</div>
      </button>`).join("") || '<div style="grid-column:1/-1;color:var(--fg-dim);padding:12px">No matching components.</div>';

    $$("#col-grid button").forEach((b) => {
      b.addEventListener("mouseenter", () => { colHover = b.dataset.id; updateColClasses(); });
      b.addEventListener("mouseleave", () => { colHover = null; updateColClasses(); });
      b.addEventListener("click", () => { colSel = colSel === b.dataset.id ? null : b.dataset.id; renderColDrawer(); updateColClasses(); });
    });
    updateColClasses();
    renderColDrawer();

    const P = pal();
    $("#road-cols").innerHTML = [
      ["Experiments", P.warnFg, "Prove a repeatable workflow & name the decision it improves.", DATA.components.filter((x) => x.tier === "Experiment")],
      ["Tier 1 · Established", P.clS, "Specialized tools with repeatable evidence.", DATA.components.filter((x) => x.tier === "Tier 1")],
      ["Tier 0 · Core & Integrations", P.nc, "Ongoing responsibility & documented recovery checks.", DATA.components.filter((x) => ["Tier 0", "Core", "Integration"].includes(x.tier))],
      ["Archived", P.dim, "Superseded or rescued; historical Go module pins preserved.", DATA.components.filter((x) => x.tier === "Archived")],
    ].map(([t, c, sub, items]) => `<div class="card" style="padding:12px 13px">
      <div style="color:${c};font-weight:700;font-size:14px">${t} <span class="mono" style="font-size:11px;opacity:.75">(${items.length})</span></div>
      <div style="font-size:11.5px;color:var(--fg-dim);margin-bottom:9px">${sub}</div>
      <div style="display:flex;flex-direction:column;gap:5px">${items.map((x) => `<a href="${esc(x.repo)}" class="stripe" style="border-left-color:${compColor(x)};background:var(--bg-panel);padding:5px 8px;border-radius:0 5px 5px 0;font-size:11.5px;display:block"><b>${esc(x.id)}</b><div style="color:var(--fg-dim);font-size:11px">${esc(x.gate)}</div></a>`).join("")}</div>
    </div>`).join("");
  }
  function updateColClasses() {
    const fObj = (colHover || colSel) ? BY_ID[colHover || colSel] : null;
    $$("#col-grid button").forEach((b) => {
      const id = b.dataset.id;
      b.classList.remove("rel-self", "rel-up", "rel-dn", "dim");
      if (fObj) {
        if (id === fObj.id) b.classList.add("rel-self");
        else if (fObj.up.includes(id)) b.classList.add("rel-up");
        else if (fObj.dn.includes(id)) b.classList.add("rel-dn");
        else b.classList.add("dim");
      }
    });
  }
  function renderColDrawer() {
    const dr = $("#col-drawer");
    if (!colSel) { dr.hidden = true; return; }
    const x = BY_ID[colSel];
    dr.hidden = false;
    dr.innerHTML = `<div style="display:flex;flex-wrap:wrap;justify-content:space-between;align-items:center;gap:8px">
        <div><b style="font-size:16px;color:${compColor(x)}">${esc(x.id)}</b> <span class="serif" style="font-style:italic;color:var(--fg-dim);margin-left:6px">${esc(x.latin)}</span> <span class="pill pill-dim mono" style="margin-left:8px">${esc(x.tier)}</span></div>
        <div style="display:flex;gap:8px;align-items:center">
          ${x.site ? `<a href="${esc(x.site)}" class="btn sm">Website ↗</a>` : ""}
          <a href="${esc(x.repo)}" class="btn sm pri">Repository ↗</a>
        </div>
      </div>
      <p style="font-size:12.5px;color:var(--fg-sub);margin-top:6px">${esc(x.role)}</p>
      <div class="mono" style="font-size:11.5px;color:var(--nx);margin-top:6px">${esc(x.gate)}</div>
      <div class="mono" style="display:flex;flex-wrap:wrap;gap:16px;margin-top:7px;font-size:11.5px">
        <span><span style="color:var(--cl-s)">upstream:</span> ${x.up.length ? esc(x.up.join(", ")) : "none (leaf)"}</span>
        <span><span style="color:var(--nc)">downstream:</span> ${x.dn.length ? esc(x.dn.join(", ")) : "terminal view"}</span>
      </div>`;
  }
  $("#col-search").addEventListener("input", (e) => { colQuery = e.target.value; renderCollection(); });

  // Read the precomputed public table. An exact task tier wins over '*'.
  let guides;
  function renderGuide() {
    const picker = $("#guide-model");
    if (!guides) {
      guides = JSON.parse($("#guides-data").textContent);
      for (const id of Object.keys(guides).sort()) picker.add(new Option(id, id));
      picker.value = Object.hasOwn(guides, "review-specialist") ? "review-specialist" : "default";
    }
    const guide = guides[picker.value];
    const prefix = $("#guide-role").value + "/" + $("#guide-access").value + "/";
    const rule = guide.rules[prefix + $("#guide-tier").value] ?? guide.rules[prefix + "*"];
    const badge = $("#guide-score");
    badge.className = "pill mono " + (rule.deny ? "pill-err" : "pill-nx");
    badge.textContent = rule.deny ? "Declined" : `Score ${rule.score} / 100`;
    $("#guide-brief").textContent = rule.deny || rule.brief;
    $("#guide-aliases").textContent = guide.aliases.length
      ? "Also known as " + guide.aliases.join(", ") : "No additional aliases.";
    $("#guide-source").textContent = guide.source;
    $("#guide-digest").textContent = "Source SHA-256 · " + guide.sha256;
  }
  $$(".guide-options select").forEach((select) => select.addEventListener("change", renderGuide));

  // ── Hash router ──────────────────────────────────────────────────────────
  // Move focus past the header without replacing the selected route with #main.
  $(".skip").addEventListener("click", (event) => {
    event.preventDefault();
    $("#main").focus({ preventScroll: true });
    window.scrollTo({ top: 0, behavior: "instant" });
  });

  const TITLES = {
    wire: "Catena — Infrastructure for verifiable cooperation",
    map: "System Map — Catena",
    inspector: "Inspector — Catena",
    labs: "Protocol Labs — Catena",
    collection: "Collection & Roadmap — Catena",
  };
  let currentRoute = "wire";

  function applyRoute(initial = false) {
    const raw = (location.hash || "#wire").replace(/^#\/?/, "");
    const [r0, sub] = raw.split("/");
    const anchorTarget = r0 === "wire-envelope" ? $("#wire-envelope") : null;
    const route = anchorTarget ? "wire" : (TITLES[r0] ? r0 : "wire");
    currentRoute = route;
    document.title = TITLES[route];

    $$(".view").forEach((v) => v.classList.toggle("on", v.id === `view-${route}`));
    $$(".nav-link").forEach((a) => {
      if (a.dataset.route === route) a.setAttribute("aria-current", "page");
      else a.removeAttribute("aria-current");
    });

    if (route === "map" && sub) {
      const j = JOURNEYS.find((x) => x.id === sub);
      if (j) { mapJourney = j; mapLines = new Set(TRACKS.map((t) => t.id)); if (j.stops) mapSel = j.stops[0]; renderMap(); }
    }
    if (route === "inspector") {
      const mode = sub === "height" ? "height" : "tamper";
      $("#pane-tamper").hidden = mode !== "tamper";
      $("#pane-height").hidden = mode !== "height";
      $("#tab-tamper").classList.toggle("act", mode === "tamper");
      $("#tab-height").classList.toggle("act", mode === "height");
      if (mode === "tamper" && !tStarted) runTamper();
    }
    if (route === "labs") {
      const lab = ["portus", "vestigium", "v3", "fari"].includes(sub) ? sub : "portus";
      ["portus", "vestigium", "v3", "fari"].forEach((k) => { $(`#lab-${k}`).hidden = k !== lab; });
      $$('[data-lab]').forEach((a) => a.classList.toggle("act", a.dataset.lab === lab));
    }
    if (route === "collection") {
      const mode = sub === "roadmap" ? "road" : sub === "guides" ? "guides" : "grid";
      for (const id of ["grid", "road", "guides"]) {
        $("#pane-col-" + id).hidden = mode !== id;
        $("#tab-col-" + id).classList.toggle("act", mode === id);
      }
      if (mode === "guides") {
        document.title = "Model guides — Catena";
        renderGuide();
      }
    }
    if (anchorTarget) anchorTarget.scrollIntoView({ behavior: initial ? "auto" : "smooth" });
    else if (!initial) window.scrollTo({ top: 0, behavior: "instant" });
  }

  /* ── 4-Layer Nested Envelope Inspector (#wire-envelope) ── */
  const PEEL_DATA = {
    normal: {
      comlink: {
        title: "01 · COMLINK · AES-256-GCM OUTER CIRCUIT (NORMAL PATH)",
        pillClass: "pill-ok",
        pillText: "NORMAL PATH · CIPHERTEXT DELIVERED",
        code: `{
  "proto": "comlink/circuit/v1",
  "call_id": "call_0192b9f0a4e8",
  "from": "xqkio6o9...a1b2 (128-char [0-9a-z])",
  "to":   "xqkio6o9...c3d4 (128-char [0-9a-z])",
  "key_exchange": "X25519(ephemeral) + HKDF-SHA256(info: \\"nex/comlink/circuit-key/v1/\\" + s.Head)",
  "cipher": "AES-256-GCM(nonce_12B, aad: wire(\\"speech\\", p)) -> Ed25519.Sign(i)",
  "switch_view": "sees numbers, call_id, timing, sizes ONLY; say/agree excluded from State.Head"
}`,
        explain: "The partitioned Comlink OTP switch routes opaque AES-256-GCM bytes over TLS 1.3 and holds zero transcript database. Peer Nectere hosts use DualLane (max_calls=128) or CLKD\\x02 DataChannel v2 (32 MiB max)."
      },
      nexum: {
        title: "02 · NEXUM v3.5.0 · TASKLEASE, MANIFEST & HANDOFF (NORMAL PATH)",
        pillClass: "pill-ok",
        pillText: "NORMAL PATH · PINNED HANDOFF OK",
        code: `TaskLease{
  GoalID: "92e8491369c17ec3", TaskID: "t_patch_v2",
  Generation: 2, LeaseUntilHeight: 24, WorkerID: "pub:w-3"
}
WorkReport{ Outcome: "completed", Manifest: EvidenceManifest{
  Outputs: [NamedArtifact{ Name: "patch", Ref: ArtifactRef{
    Digest: "9f2c8d10...a410", Size: 2753256, MediaType: "application/octet-stream"
  } }]
} }
// Offline verification (1 external dep: golang.org/x/sys):
res, err := nex.VerifyTaskHandoff(handoff, pinnedTaskID, pinnedResultHash) // nil`,
        explain: "Consumer replays ProtocolBundle completely offline, checks view.Height < LeaseUntilHeight, and verifies ArtifactRef.Verify(reader) SHA-256 against an independently retained pin."
      },
      fari: {
        title: "03 · FARI / FARIC · SIGNED GRAMMAR & 5-PLANE WIRE (NORMAL PATH)",
        pillClass: "pill-warn",
        pillText: "NUANCED · FRAMING != AUTHORITY",
        code: `// Plane 1 on negotiated control ops: nectere/fari-coordination/v1
Wire: "nectere/fari-coordination/v1\\n1.1.1." + base64.RawStdEncoding(sealedPacket)
Measured task_dispatch: 386 B JSON -> 236 B raw Fari tokens (1.64x) -> 365 B sealed -> 522 B SayFrame
Measured 8-op batch:    3047 B JSON -> 1768 B raw (1.72x) -> 1897 B sealed -> 2565 B SayFrame (1.19x)

// Plane 4 private agent clarify dialogue: fari/stream/v1 over DataChannel v2
Frame seq=3 kind="clarify" reply_to="d1cec5aa..." tokens=[64818,64821,64816,64800,64877,64883,64814]
Meaning: bundle SHA-256 c94f...7a12 ("250 ms.")  // Graph convergence never grants authority!`,
        explain: "Not all Nectere traffic is Fari: telemetry, PacketRouter OpPacket*, and heartbeats stay JSON text on SayFrame, while artifacts stream raw binary over CLKD\\x02 DataChannel v2."
      },
      nectere: {
        title: "04 · NECTERE · SWARM RUNTIME & WITNESS GATE (NORMAL PATH)",
        pillClass: "pill-ok",
        pillText: "NORMAL PATH · DISJOINT WITNESS APPROVED",
        code: `Swarm{ ID: "swm-node-ops", Planner: "cogitamus/plan.f32 (40.57 ms p50)" }
Lease{ PathIndex: leaf-locked trie, Mode: "downgrade_to_read_on_report", Owned: ["patch/"] }
Witnesses{ Count: 2, Disjoint: "PublicID && ConversationID && ForkRootConvID" }
Mesh{ MultipathPacketScheduler: K=4..8 Comlink lanes, RFC 6298 RTT + AIMD cwnd 1..64 }`,
        explain: "Disjoint witnesses independently verify WorkReport + ChildSwarmProofRollup before finality. CausalSoDGraph enforces disjoint PublicID and ForkRootConvID."
      }
    },
    error: {
      comlink: {
        title: "01 · COMLINK · UNNEGOTIATED FARI / LOW-ORDER REJECT (ERROR PATH)",
        pillClass: "pill-err",
        pillText: "FAIL-CLOSED · errFariInactive",
        code: `// Failure mode 1: Mandatory Fari op on legacy peer without ComlinkCapFari
op := "nex_fari" // or OpFariRequest / OpFariResponse / OpFariWake
if mandatoryCoordination(op) && !peer.HasCapability("nectere/fari-coordination/v1") {
  return errFariInactive // Fail closed; never silently downgrade mandatory private Fari frames
}
// Failure mode 2: Invalid/small-subgroup X25519 peer share rejected at handshake
if isLowOrderX25519(peerPub) { return ErrCircuitHandshake }`,
        explain: "While optional control RPCs fall back to JSON SayFrame for legacy peers, mandatory Fari/dialogue frames and suspect X25519 keys abort cleanly without leaking plaintext."
      },
      nexum: {
        title: "02 · NEXUM · STALE GENERATION & TAMPERED ARTIFACT (ERROR PATH)",
        pillClass: "pill-err",
        pillText: "FAIL-CLOSED · ErrTaskStale / ErrProtocolEvid",
        code: `// Failure mode 1: Old worker submits gen:1 after coordinator superseded to gen:2
if claim.Generation != currentTask.Generation {
  return ErrTaskStale // "nex: stale task generation, lease, or head" (coordination.go:19)
}
// Failure mode 2: 1-byte flip in patch changes SHA-256 -> VerifyTaskHandoff rejects
// ArtifactRef.Verify(r) -> "ArtifactRef digest mismatch (got 81ab... != want 9f2c...)"
// Failure mode 3: Steering directive targets constitutional Layer 0 -> ErrConstitutionalLock`,
        explain: "Every offline pin check fails closed on stale leases, truncated checkpoints, altered bytes, or Layer-0 steering mutations without trusting the sender host."
      },
      fari: {
        title: "03 · FARI / FARIC · UNANSWERABLE SECOND CLARIFY OR MISMATCH (ERROR PATH)",
        pillClass: "pill-err",
        pillText: "FAIL-CLOSED · F4-AFFINE / BUNDLE MISMATCH",
        code: `// Failure mode 1: Second clarify against an already-answered 'which' frame
fari/stream/v1 checker -> REJECT (clarify consumes the single affine Answer right)

// Failure mode 2: Peer hashes a different vocabulary bundle (bundle_b != c94f...7a12)
seat1.graph.Root() != seat2.graph.Root() // Cryptographic domain separation blocks merge

// Failure mode 3: Running faric swift with Fari 4 motion/web constructs -> F4-TARGET diagnostic`,
        explain: "Compile-time and framing checks catch affine misuse, mismatched vocabularies, and unclosed streams before any signature or host actuation is permitted."
      },
      nectere: {
        title: "04 · NECTERE · FORK-TAINT SoD & BYZANTINE PACKET QUARANTINE (ERROR PATH)",
        pillClass: "pill-err",
        pillText: "FAIL-CLOSED · ErrForkTaintViolation",
        code: `// Failure mode 1: Verifier shares ForkRootConvID with worker it tries to review
if worker.ForkRootConvID == witness.ForkRootConvID {
  return ErrForkTaintViolation // Disjoint KV-prefix Separation-of-Duties violation
}
// Failure mode 2: Peer sends >=3 malformed PacketRouter chunks
if badSigs >= DefaultSchedulerByzantineMax /* 3 */ {
  peer.healthScore = 0.0 // Permanently quarantined; chunks requeued to healthy lanes
}`,
        explain: "Nectere rejects collocated KV-forked reviewers and isolates Byzantine mesh peers after 3 invalid signatures."
      }
    }
  };
  let peelMode = "normal";
  let peelLayer = "comlink";
  const peelOrder = ["comlink", "nexum", "fari", "nectere"];
  function renderPeel() {
    const titleEl = $("#cat-peel-title");
    if (!titleEl) return;
    const item = PEEL_DATA[peelMode][peelLayer];
    titleEl.textContent = item.title;
    const badge = $("#cat-peel-badge");
    badge.className = "pill " + item.pillClass;
    badge.textContent = item.pillText;
    $("#cat-peel-code").textContent = item.code;
    $("#cat-peel-explain").textContent = item.explain;
    $$("#cat-peel-buttons .cat-layer-btn").forEach((btn) => {
      const match = btn.getAttribute("data-cat-layer") === peelLayer;
      btn.classList.toggle("is-active", match);
      btn.setAttribute("aria-selected", String(match));
    });
  }
  $$("#cat-peel-buttons .cat-layer-btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      peelLayer = btn.getAttribute("data-cat-layer") || "comlink";
      renderPeel();
    });
  });
  $("#cat-peel-next")?.addEventListener("click", () => {
    peelLayer = peelOrder[(peelOrder.indexOf(peelLayer) + 1) % peelOrder.length];
    renderPeel();
  });
  $("#cat-peel-reset")?.addEventListener("click", () => {
    peelLayer = "comlink";
    renderPeel();
  });
  $("#cat-path-normal")?.addEventListener("click", (ev) => {
    peelMode = "normal";
    ev.currentTarget.classList.add("act");
    ev.currentTarget.setAttribute("aria-pressed", "true");
    $("#cat-path-error")?.classList.remove("act");
    $("#cat-path-error")?.setAttribute("aria-pressed", "false");
    renderPeel();
  });
  $("#cat-path-error")?.addEventListener("click", (ev) => {
    peelMode = "error";
    ev.currentTarget.classList.add("act");
    ev.currentTarget.setAttribute("aria-pressed", "true");
    $("#cat-path-normal")?.classList.remove("act");
    $("#cat-path-normal")?.setAttribute("aria-pressed", "false");
    renderPeel();
  });

  function redrawAll() {
    renderWire();
    renderHomeExtras();
    renderPeel();
    renderMap();
    renderTamper();
    renderHeight();
    renderPortus();
    renderVestigium();
    renderSod();
    renderAccord();
    renderFari();
    renderCollection();
  }

  redrawAll();
  syncWireAuto();
  addEventListener("hashchange", () => applyRoute(false));
  applyRoute(true);
})();
