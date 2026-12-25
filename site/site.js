/* Catena homepage. Every drill runs here in the page on fixed examples: no storage, no network, no dependencies. */
(function () {
  "use strict";
  var doc = document;
  function one(selector, root) { return (root || doc).querySelector(selector); }
  function all(selector, root) { return Array.prototype.slice.call((root || doc).querySelectorAll(selector)); }
  function get(id) { return doc.getElementById(id); }
  function data(id) { return JSON.parse(get(id).textContent); }
  function press(buttons, chosen) {
    buttons.forEach(function (button) {
      var on = button === chosen;
      button.classList.toggle("on", on);
      button.setAttribute("aria-pressed", String(on));
    });
  }
  function say(node, text, mood) {
    node.textContent = text;
    node.classList.toggle("good", mood === "good");
    node.classList.toggle("bad", mood === "bad");
  }
  /* A drawn control is a <g role="button">: give it the keys a button has. */
  function act(node, fn) {
    node.addEventListener("click", fn);
    node.addEventListener("keydown", function (ev) {
      if (ev.key === "Enter" || ev.key === " ") { ev.preventDefault(); fn(); }
    });
  }

  /* 1. One small job, start to finish */
  var walk = get("walk"), strip = one(".steps", walk), steps = all("button", strip), nobody = get("walk-nobody");
  var proof = one("span", steps[4]), proofText = proof.textContent;
  function step(number) {
    walk.setAttribute("data-step", number);
    steps.forEach(function (button, i) {
      if (i === number - 1) button.setAttribute("aria-current", "step");
      else button.removeAttribute("aria-current");
    });
  }
  steps.forEach(function (button, i) {
    button.addEventListener("click", function () {
      step(i + 1);
      if (strip.scrollWidth > strip.clientWidth) {
        strip.scrollTo({ left: button.parentNode.offsetLeft - strip.firstElementChild.offsetLeft, behavior: "smooth" });
      }
    });
  });
  var waiting = 0;
  strip.addEventListener("scroll", function () {
    window.clearTimeout(waiting);
    waiting = window.setTimeout(function () {
      var width = strip.children[1].offsetLeft - strip.children[0].offsetLeft;
      var end = strip.scrollLeft + strip.clientWidth >= strip.scrollWidth - 4;
      step(end ? 5 : Math.min(5, Math.round(strip.scrollLeft / width) + 1));
    }, 90);
  }, { passive: true });
  nobody.addEventListener("change", function () {
    walk.classList.toggle("nobody", nobody.checked);
    proof.textContent = nobody.checked
      ? "There is nothing to keep. The job stays marked unfinished, and anything that was waiting for it keeps waiting."
      : proofText;
    if (nobody.checked || walk.getAttribute("data-step") !== "5") step(4);
  });

  /* 2. One turn, seven projects */
  var orbit = get("orbit"), planets = all("a.pl", orbit), parts = all(".turns li", orbit);
  function turn(number) {
    orbit.setAttribute("data-turn", number);
    planets.forEach(function (planet, i) {
      planet.classList.toggle("on", i === number - 1);
      if (i === number - 1) planet.setAttribute("aria-current", "true");
      else planet.removeAttribute("aria-current");
    });
    parts.forEach(function (part, i) { part.classList.toggle("on", i === number - 1); });
  }
  orbit.classList.add("live");
  planets.forEach(function (planet, i) {
    planet.addEventListener("click", function (ev) { ev.preventDefault(); turn(i + 1); });
  });
  turn(1);

  /* 3. Fourteen projects, eight lines */
  var TRIPS = {
    worker: ["R", ["Fides", "Fabrica", "Nectere", "Nexum"], "Fides shows how each worker\u2019s past jobs went. Fabrica books a computer. Nectere hands over the task, and Nexum holds the signed claim on it."],
    build: ["V", ["Speculum", "Nexum"], "Speculum pairs two builders and compares what they made, byte for byte. The signed result goes into a Nexum record."],
    drill: ["D", ["Nexum", "Vestigium", "Nectere"], "The cable is cut halfway. Nexum (portus) picks up at the first missing piece and checks the whole file. Nectere (dag-ctl export) then lays the verified reports side by side."],
    recheck: ["D", ["Vestigium", "Eventum", "Nectere", "Nexum"], "A lab changes its summary. Vestigium finds the answers that depended on it. Eventum sends only those back to Nectere, and Nexum records the new ones."],
    call: ["CS", ["Comlink", "Fari", "Nectere", "Nexum"], "Comlink (forum) finds a machine without granting authority, Comlink makes the call, Fari is what they speak, and Nexum (pactum) holds what they agree."],
    invite: ["I", ["Posta", "Nectere"], "Someone leaves you a sealed invitation while you are away. Nectere shows it when you return, and you decide. It can\u2019t start a call or a job by itself. This one is still in pilot."],
    workspace: ["VR", ["Speculum", "Nectere", "Fabrica"], "Speculum (conspectus) signs the folder before and after. The changes lead back to one Nectere task and one Fabrica booking. It can\u2019t prove that somebody read a file."],
    replay: ["V", ["Nexum", "Speculum", "Fides"], "Speculum (regression) replays the failing input against the signed claim. Fides keeps the result on record, even when it proves the worker wrong."],
    lessons: ["L", ["Fari", "Cogitamus", "Memoria", "Nectere"], "A lesson is written in Fari and signed. Cogitamus passes it to other models, and Memoria keeps the measurements. Nectere can ask both, and both can only advise."]
  };
  var chart = one(".map-art"), stars = all(".st", chart), lines = all(".ln", chart), trips = all("[data-journey]");
  var stMain = get("st-main"), stNote = get("st-note"), allNote = stNote.textContent;
  function star(name) {
    var entry = get("Project-" + name), link = one("h4 a", entry), title = doc.createElement("h3"), site = doc.createElement("a"), text = doc.createElement("p");
    site.href = link.href;
    site.textContent = name;
    title.appendChild(site);
    text.textContent = one("p", entry).textContent;
    stMain.textContent = "";
    stMain.appendChild(title);
    stMain.appendChild(text);
    stars.forEach(function (node) { node.classList.toggle("on", node.getAttribute("data-st") === name); });
  }
  function trip(id) {
    var plan = TRIPS[id];
    chart.classList.toggle("trip", !!plan);
    press(trips, trips.filter(function (button) { return button.getAttribute("data-journey") === id; })[0]);
    lines.forEach(function (line) { line.classList.toggle("lit", !!plan && plan[0].indexOf(line.getAttribute("data-line")) >= 0); });
    stars.forEach(function (node) {
      var at = plan ? plan[1].indexOf(node.getAttribute("data-st")) : -1;
      node.classList.toggle("lit", at >= 0);
      one(".ord", node).textContent = at >= 0 ? at + 1 : "";
    });
    stNote.textContent = plan ? plan[2] : allNote;
    star(plan ? plan[1][0] : "Nexum");
  }
  trips.forEach(function (button) {
    button.addEventListener("click", function () { trip(button.getAttribute("data-journey")); });
  });
  stars.forEach(function (node) {
    node.addEventListener("click", function (ev) { ev.preventDefault(); star(node.getAttribute("data-st")); });
  });
  trip("all");

  /* 4. A real SHA-256, drawn as thirty-two stars */
  var K = [], H0 = [];
  (function () {
    function frac(x) { return ((x - Math.floor(x)) * 4294967296) >>> 0; }
    for (var n = 2; K.length < 64; n += 1) {
      var prime = true;
      for (var d = 2; d * d <= n; d += 1) if (n % d === 0) { prime = false; break; }
      if (prime) {
        if (H0.length < 8) H0.push(frac(Math.sqrt(n)));
        K.push(frac(Math.cbrt(n)));
      }
    }
  })();
  function rot(x, n) { return (x >>> n) | (x << (32 - n)); }
  function sha256(text) {
    var bytes = new TextEncoder().encode(text), size = ((bytes.length + 72) >> 6) << 6;
    var block = new Uint8Array(size), view = new DataView(block.buffer), w = new Uint32Array(64), h = H0.slice();
    block.set(bytes);
    block[bytes.length] = 128;
    view.setUint32(size - 4, bytes.length * 8);
    for (var at = 0; at < size; at += 64) {
      var i, v = h.slice();
      for (i = 0; i < 16; i += 1) w[i] = view.getUint32(at + i * 4);
      for (; i < 64; i += 1) {
        var a = w[i - 15], b = w[i - 2];
        w[i] = (w[i - 16] + (rot(a, 7) ^ rot(a, 18) ^ (a >>> 3)) + w[i - 7] + (rot(b, 17) ^ rot(b, 19) ^ (b >>> 10))) >>> 0;
      }
      for (i = 0; i < 64; i += 1) {
        var t1 = (v[7] + (rot(v[4], 6) ^ rot(v[4], 11) ^ rot(v[4], 25)) + ((v[4] & v[5]) ^ (~v[4] & v[6])) + K[i] + w[i]) >>> 0;
        var t2 = ((rot(v[0], 2) ^ rot(v[0], 13) ^ rot(v[0], 22)) + ((v[0] & v[1]) ^ (v[0] & v[2]) ^ (v[1] & v[2]))) >>> 0;
        v = [(t1 + t2) >>> 0, v[0], v[1], v[2], (v[3] + t1) >>> 0, v[4], v[5], v[6]];
      }
      h = h.map(function (x, k) { return (x + v[k]) >>> 0; });
    }
    return h.map(function (x) { return x.toString(16).padStart(8, "0"); }).join("");
  }
  function sky(svg, hex) {
    var line = "", dots = "";
    for (var i = 0; i < 32; i += 1) {
      var r = 34 + parseInt(hex.substr(i * 2, 2), 16) / 255 * 128, a = (i * 11.25 - 90) * Math.PI / 180;
      var p = (180 + r * Math.cos(a)).toFixed(1) + " " + (180 + r * Math.sin(a)).toFixed(1);
      line += (i ? "L" : "M") + p;
      dots += "M" + p + "h0";
    }
    one(".f-line", svg).setAttribute("d", line + "Z");
    one(".f-star", svg).setAttribute("d", dots);
  }
  var FILES = data("fixtures-data"), NEXT = {
    patch: "so the handoff is accepted.",
    window: "so the handoff is accepted.",
    safety: "but nobody has signed a review, so this one stays unfinished.",
    decision: "so the handoff is accepted."
  };
  var picks = all("[data-file]"), box = get("file-text"), now = one(".f-now"), pin = one(".f-pin"), verdict = get("file-say");
  var file = "patch";
  function compare() {
    var want = FILES[file], have = sha256(box.value), moved = 0;
    for (var i = 0; i < 32; i += 1) if (have.substr(i * 2, 2) !== want.sha256.substr(i * 2, 2)) moved += 1;
    sky(now, have);
    now.classList.toggle("off", moved > 0);
    get("hex-now").textContent = have;
    if (!moved) say(verdict, "Same stars, same file. All " + want.size + " bytes match, " + NEXT[file], file === "safety" ? "" : "good");
    else say(verdict, (moved === 32 ? "All 32 stars moved." : moved + " of 32 stars moved.") + " It isn\u2019t the file you agreed on, so the handoff is refused.", "bad");
  }
  function open(name) {
    file = name;
    press(picks, picks.filter(function (button) { return button.getAttribute("data-file") === name; })[0]);
    box.value = FILES[name].text;
    sky(pin, FILES[name].sha256);
    get("hex-pin").textContent = FILES[name].sha256;
    compare();
  }
  picks.forEach(function (button) {
    button.addEventListener("click", function () { open(button.getAttribute("data-file")); });
  });
  box.addEventListener("input", compare);
  get("flip").addEventListener("click", function () {
    var text = FILES[file].text;
    box.value = file === "patch" ? text.replace("3", "9") : text.slice(0, -1) + (text.slice(-1) === "?" ? "!" : "?");
    compare();
  });
  get("put-back").addEventListener("click", function () { open(file); });
  open("patch");

  /* 5. The worker went quiet */
  var clock = one(".tick-art"), dial = get("tick"), told = get("tick-say");
  function fill(name, from, to, end) {
    var done = Math.max(0, Math.min(end, Number(dial.value)) - from) / (to - from) * 100;
    one("." + name + " .fill", clock).setAttribute("stroke-dasharray", done.toFixed(1) + " 200");
  }
  function tick() {
    var h = Number(dial.value);
    one(".now", clock).setAttribute("transform", "translate(" + (250 + (h - 1) * 38) + " 0)");
    fill("b1", 1, 13, 13);
    fill("b2", 16, 28, 17);
    fill("b3", 16, 28, 28);
    [["m1", 2], ["m2", 13], ["m3", 16], ["m4", 16], ["m5", 28], ["m6", 29], ["m7", 30]].forEach(function (mark) {
      one("." + mark[0], clock).classList.toggle("on", h >= mark[1]);
    });
    var text = h < 2 ? "A worker claims the job. It has until tick 13."
      : h < 13 ? "The work is done, but it never gets handed in."
      : h < 16 ? "Time\u2019s up. Now anyone may claim the job."
      : h === 16 ? "Someone else claims the job and finishes it. The first worker turns up with the old answer, and is refused."
      : h < 28 ? "The job is settled. The safety check is still waiting for someone to look at it."
      : h === 28 ? "Nobody came. The safety check is kept, marked unfinished. It doesn\u2019t count as done."
      : h === 29 ? "Going ahead needs that safety check, so it\u2019s blocked."
      : "Holding off only needs to know that the check is missing. So the answer is: hold the release.";
    told.textContent = text;
    dial.setAttribute("aria-valuetext", "Tick " + h + " of 30. " + text);
  }
  dial.addEventListener("input", tick);
  all("[data-tick]").forEach(function (button) {
    button.addEventListener("click", function () { dial.value = button.getAttribute("data-tick"); tick(); });
  });
  tick();

  /* 6. Drills */
  var tabs = all("[data-lab]");
  function lab(name) {
    tabs.forEach(function (tab) {
      var on = tab.getAttribute("data-lab") === name;
      tab.classList.toggle("on", on);
      tab.setAttribute("aria-selected", String(on));
      tab.tabIndex = on ? 0 : -1;
      get("lab-" + tab.getAttribute("data-lab")).hidden = !on;
    });
  }
  tabs.forEach(function (tab, i) {
    tab.addEventListener("click", function () { lab(tab.getAttribute("data-lab")); });
    tab.addEventListener("keydown", function (ev) {
      var move = ev.key === "ArrowRight" ? 1 : ev.key === "ArrowLeft" ? -1 : 0;
      if (!move) return;
      var next = tabs[(i + move + tabs.length) % tabs.length];
      ev.preventDefault();
      lab(next.getAttribute("data-lab"));
      next.focus();
    });
  });
  lab("portus");

  /* Cut the cable: sixteen pieces, 2,753,256 bytes */
  var cable = get("cable"), cableSay = get("cable-say"), go = get("c-go"), cut = get("c-cut"), harm = get("c-bad");
  var arrived = 7, link = "cut", harmed = false, timer = 0;
  function bytes(pieces) { return (pieces === 16 ? 2753256 : pieces * 172078).toLocaleString("en-US"); }
  function drawCable() {
    var done = arrived === 16;
    cable.setAttribute("data-state", done ? (harmed ? "spoiled" : "done") : link);
    all(".port-art", cable).forEach(function (svg) {
      var beads = all(".bead", svg);
      beads.forEach(function (bead, i) {
        bead.classList.toggle("have", i < arrived);
        bead.classList.toggle("next", i === arrived && link === "run");
        bead.classList.toggle("broken", harmed && i === 10 && i < arrived);
      });
      var to = one(".dot", beads[Math.min(arrived, 15)]), from = one(".dot", beads[Math.max(0, arrived - 1)]);
      var x = (Number(to.getAttribute("cx")) + Number(from.getAttribute("cx"))) / 2, y = (Number(to.getAttribute("cy")) + Number(from.getAttribute("cy"))) / 2;
      one(".cut-mark", svg).setAttribute("transform", "translate(" + x + " " + y + ")");
    });
    go.textContent = arrived ? "Reconnect" : "Send it";
    go.disabled = link === "run" || done;
    cut.disabled = link !== "run";
    harm.disabled = harmed || (done && !harmed);
    if (done && harmed) say(cableSay, "All sixteen pieces are here, but the fingerprint is wrong. The file stays locked. Start over to send a clean copy.", "bad");
    else if (done) say(cableSay, "All 2,753,256 bytes match the fingerprint. Now the file can be opened.", "good");
    else if (link === "run") say(cableSay, "Sending piece " + (arrived + 1) + ". Nothing that already arrived is sent again.");
    else if (link === "cut") say(cableSay, "The cable is cut. " + arrived + (arrived === 1 ? " piece" : " pieces") + " made it across, " + bytes(arrived) + " bytes, and they stay.", "bad");
    else say(cableSay, "Sixteen pieces, 2,753,256 bytes, ready to go.");
  }
  function stop() { window.clearInterval(timer); timer = 0; }
  go.addEventListener("click", function () {
    link = "run";
    stop();
    timer = window.setInterval(function () {
      arrived += 1;
      if (arrived === 16) { stop(); link = "idle"; }
      drawCable();
    }, 420);
    drawCable();
  });
  cut.addEventListener("click", function () { stop(); link = "cut"; drawCable(); });
  harm.addEventListener("click", function () { harmed = true; drawCable(); });
  get("c-reset").addEventListener("click", function () { stop(); arrived = 0; link = "idle"; harmed = false; drawCable(); });
  drawCable();

  /* Change the evidence: 120 results at 0.84, 80 at 0.79 */
  var study = { a: 0.84, b: true, stale: false, shown: 0.82 }, proofSay = get("proof-say"), touched = "";
  function mean() { return study.b ? (120 * study.a + 80 * 0.79) / 200 : study.a; }
  function drawProof() {
    all(".ev-art").forEach(function (svg) {
      var narrow = svg.viewBox.baseVal.width < 500;
      function set(name, text, stale, gone, fail) {
        var node = one('[data-ev="' + name + '"]', svg);
        one(".val", node).textContent = text;
        node.classList.toggle("stale", !!stale);
        node.classList.toggle("gone", !!gone);
        node.classList.toggle("fail", !!fail);
      }
      var ok = study.shown >= 0.75;
      set("a", narrow ? "120, avg " + study.a.toFixed(2) : "120 results, " + study.a.toFixed(2) + " on average");
      set("b", study.b ? (narrow ? "80, avg 0.79" : "80 results, 0.79 on average") : "expired", false, !study.b);
      set("mean", study.stale ? "out of date" : study.shown.toFixed(3), study.stale);
      set("gate", study.stale ? "out of date" : ok ? "yes, above 0.75" : "no, below 0.75", study.stale, false, !study.stale && !ok);
      one(".e-a", svg).classList.toggle("stale", study.stale && touched === "a");
      one(".e-b", svg).classList.toggle("stale", study.stale && touched === "b" && study.b);
      one(".e-b", svg).classList.toggle("gone", !study.b);
      one(".e-g", svg).classList.toggle("stale", study.stale);
    });
    get("e-redo").disabled = !study.stale;
    if (study.stale) say(proofSay, "Two answers were built on that, so two are out of date. The other study has nothing to do with it and stays as it was.");
    else if (!touched) say(proofSay, "Together the two labs come to 0.820. That clears the bar of 0.75.");
    else if (study.shown >= 0.75) say(proofSay, "Two answers redone, nothing else. The number is now " + study.shown.toFixed(3) + ", and it still clears the bar.", "good");
    else say(proofSay, "Two answers redone, nothing else. The number is now " + study.shown.toFixed(3) + ". That is under the bar, so the answer changed to no.", "bad");
  }
  get("e-a").addEventListener("click", function () { study.a = study.a === 0.84 ? 0.62 : 0.84; study.stale = true; touched = "a"; drawProof(); });
  get("e-b").addEventListener("click", function () { study.b = !study.b; study.stale = true; touched = "b"; this.textContent = study.b ? "Lab B\u2019s result expires" : "Lab B sends a fresh one"; drawProof(); });
  get("e-redo").addEventListener("click", function () { study.stale = false; study.shown = mean(); drawProof(); });
  get("e-reset").addEventListener("click", function () { study = { a: 0.84, b: true, stale: false, shown: 0.82 }; touched = ""; get("e-b").textContent = "Lab B\u2019s result expires"; drawProof(); });
  drawProof();

  /* Choose the judge */
  var KIN = {
    copy: "No. A copy knows only what the author knew, so it would miss the same things.",
    helper: "No. The author set it up, so it starts from the author\u2019s point of view.",
    cousin: "No. It grew out of the same conversation as the author.",
    ada: "Yes. A separate start and a separate key.",
    ben: "Yes. Another team, with nothing in common with the author."
  };
  var kin = all("[data-kin][role]"), kinSay = get("kin-say");
  function judge(name) {
    kin.forEach(function (node) {
      var on = node.getAttribute("data-kin") === name, fine = name === "ada" || name === "ben";
      node.classList.toggle("fine", on && fine);
      node.classList.toggle("no-way", on && !fine);
    });
    say(kinSay, KIN[name] || "", name === "ada" || name === "ben" ? "good" : "bad");
  }
  kin.forEach(function (node) { act(node, function () { judge(node.getAttribute("data-kin")); }); });
  get("kin-seize").addEventListener("click", function () {
    judge("");
    say(kinSay, "No. Whoever blocked the work can\u2019t then take it over. Otherwise saying no would be a way to win the job.", "bad");
  });
  judge("cousin");

  /* Open a sealed vote: any three of five keys */
  var safe = one(".vault-art"), keys = all("[data-key]"), voteSay = get("vote-say");
  function count() {
    var used = keys.filter(function (key) { return key.classList.contains("on"); }).length, open = used >= 3;
    safe.classList.toggle("opened", open);
    say(voteSay, open ? "Open. Four said wait and one said go. How each person voted stays sealed."
      : used ? used + " of 3 keys. Nobody can look yet." : "Locked. No single person can look.", open ? "good" : "");
  }
  keys.forEach(function (key) {
    act(key, function () {
      var on = !key.classList.contains("on");
      key.classList.toggle("on", on);
      key.setAttribute("aria-pressed", String(on));
      count();
    });
  });
  get("vote-reset").addEventListener("click", function () {
    keys.forEach(function (key) { key.classList.remove("on"); key.setAttribute("aria-pressed", "false"); });
    count();
  });
  count();

  /* Interrupt a conversation. The labels on each line are the real frame kinds. */
  var TALK = {
    stream: [
      ["a", "The build starts at nine and\u2026", "part"],
      ["b", "Wait, I was going to\u2026", "part"],
      ["a", "\u2026it takes an hour\u2026", "part, continues line 1"],
      ["b", "Never mind. Drop mine.", "cancel, takes back line 2"],
      ["a", "\u2026so it\u2019s done by ten.", "end, continues line 3"]
    ],
    clarify: [
      ["a", "Restart the server.", "say"],
      ["b", "Which one?", "which, asks about line 1"],
      ["a", "The one in Paris.", "clarify, answers line 2"]
    ]
  };
  var talk = get("talk"), talkSay = get("talk-say"), wrong = get("talk-bad"), next = get("talk-next"), chats = all("[data-talk]");
  var chat = "stream", said = 2;
  function drawTalk() {
    var list = TALK[chat], bad = wrong.checked;
    talk.textContent = "";
    list.slice(0, said).forEach(function (line, i) {
      var row = doc.createElement("li"), text = doc.createElement("p"), kind = doc.createElement("span");
      row.className = line[0] + (bad ? " refused" : chat === "stream" && i === 1 && said > 3 ? " struck" : "");
      text.textContent = line[1];
      kind.textContent = (i + 1) + ". " + (bad ? "not accepted" : line[2]);
      row.appendChild(text);
      row.appendChild(kind);
      talk.appendChild(row);
    });
    next.textContent = said === list.length ? "Start again" : "Next line";
    if (bad) say(talkSay, "Their dictionaries don\u2019t match, so nothing gets through. Silence is safer than a guess.", "bad");
    else if (said < list.length) say(talkSay, "");
    else say(talkSay, chat === "stream"
      ? "Both now hold the same record: \u201cThe build starts at nine and it takes an hour, so it\u2019s done by ten.\u201d"
      : "Both now mean the same machine. Nobody had to guess, and nothing was restarted by mistake.", "good");
  }
  chats.forEach(function (button) {
    button.addEventListener("click", function () { chat = button.getAttribute("data-talk"); said = 1; press(chats, button); drawTalk(); });
  });
  wrong.addEventListener("change", drawTalk);
  next.addEventListener("click", function () { said = said === TALK[chat].length ? 1 : said + 1; drawTalk(); });
  drawTalk();

  /* 7. Model guides: an exact difficulty wins over "not said" */
  var guides = data("guides-data"), model = get("guide-model");
  Object.keys(guides).sort().forEach(function (id) { model.add(new Option(id, id)); });
  model.value = guides["review-specialist"] ? "review-specialist" : "default";
  function guide() {
    var sheet = guides[model.value], prefix = get("guide-role").value + "/" + get("guide-access").value + "/";
    var rule = sheet.rules[prefix + get("guide-tier").value] || sheet.rules[prefix + "*"];
    var score = get("guide-score");
    score.textContent = rule.deny ? "Declined" : "Score " + rule.score + " / 100";
    score.classList.toggle("bad", !!rule.deny);
    get("guide-brief").textContent = rule.deny || rule.brief;
    get("guide-aliases").textContent = sheet.aliases.length ? "Also known as " + sheet.aliases.join(", ") + "." : "No other names.";
    get("guide-source").textContent = sheet.source;
    get("guide-digest").textContent = "SHA-256 of this sheet: " + sheet.sha256;
  }
  all(".guide-options select").forEach(function (select) { select.addEventListener("change", guide); });
  guide();

  /* 8. Links into the page keep working, including the ones from before this was one page. */
  function route() {
    var id = decodeURIComponent(location.hash.slice(1)), at = id.split("/");
    if (id === "wire-envelope") { location.replace("./engineering.html#wire-envelope"); return; }
    if (at[0] === "map" && TRIPS[at[1]]) { trip(at[1]); get("map").scrollIntoView(); }
    else if (at[0] === "labs" && get("lab-" + at[1])) { lab(at[1]); get("labs").scrollIntoView(); }
    else if (id && !get(id) && get(at[0])) get(at[0]).scrollIntoView();
  }
  window.addEventListener("hashchange", route);
  route();
})();
