/* Catena atlas: search, filter and follow dependencies. No storage, no network. */
(function () {
  "use strict";
  var doc = document;
  function get(id) { return doc.getElementById(id); }
  function all(selector) { return Array.prototype.slice.call(doc.querySelectorAll(selector)); }

  var data = JSON.parse(get("collection-data").textContent);
  var items = {}, names = {};
  data.components.concat(data.research || []).forEach(function (item) {
    items[item.id] = item;
    names[item.id.toLowerCase()] = item.id;
  });
  var cards = all("[data-atlas-id]"), filters = all("[data-atlas-filter]");
  var search = get("atlas-search"), count = get("atlas-count"), empty = get("atlas-empty");
  var active = "all";

  function apply() {
    var query = search.value.trim().toLowerCase(), shown = 0;
    cards.forEach(function (card) {
      var inGroup = active === "all" || card.getAttribute("data-atlas-group") === active || card.getAttribute("data-atlas-tier") === active;
      var match = inGroup && (!query || card.getAttribute("data-atlas-search").indexOf(query) >= 0);
      card.hidden = !match;
      if (match) shown += 1;
    });
    count.textContent = "Showing " + shown + " of " + cards.length;
    empty.hidden = shown > 0;
  }
  function filter(name) {
    active = name;
    filters.forEach(function (button) {
      var on = button.getAttribute("data-atlas-filter") === name;
      button.classList.toggle("on", on);
      button.setAttribute("aria-pressed", String(on));
    });
    apply();
  }
  function reset() { search.value = ""; filter("all"); }

  function links(node, ids, none) {
    node.textContent = "";
    if (!ids.length) { node.textContent = none; return; }
    ids.forEach(function (id, i) {
      if (i) node.appendChild(doc.createTextNode(", "));
      var link = doc.createElement("a");
      link.href = "#" + id;
      link.textContent = id;
      node.appendChild(link);
    });
  }
  function select(raw, move) {
    var id = names[(raw || "").toLowerCase()], item = items[id];
    if (!item) return false;
    var card = get(id);
    if (card.hidden) reset();
    cards.forEach(function (other) { other.classList.toggle("is-selected", other === card); });
    get("ins-name").textContent = item.id;
    get("ins-tier").textContent = item.latin + " \u00b7 " + item.tier;
    get("ins-role").textContent = item.role;
    get("ins-gate").textContent = item.gate;
    links(get("ins-up"), item.up || [], "Nothing else in the atlas");
    links(get("ins-dn"), item.dn || [], "Nothing else in the atlas");
    if (move) {
      card.scrollIntoView({ block: "center" });
      card.focus({ preventScroll: true });
    }
    return true;
  }

  filters.forEach(function (button) {
    button.addEventListener("click", function () { filter(button.getAttribute("data-atlas-filter")); });
  });
  search.addEventListener("input", apply);
  get("atlas-reset-btn").addEventListener("click", reset);
  cards.forEach(function (card) {
    var id = card.getAttribute("data-atlas-id");
    card.addEventListener("click", function (ev) {
      if (ev.target.closest("a")) return;
      select(id, false);
      history.replaceState(null, "", "#" + id);
    });
    card.addEventListener("keydown", function (ev) {
      if (ev.target !== card || (ev.key !== "Enter" && ev.key !== " ")) return;
      ev.preventDefault();
      select(id, false);
    });
  });
  window.addEventListener("hashchange", function () { select(location.hash.slice(1), true); });
  apply();
  if (!select(location.hash.slice(1), true)) select("Eventum", false);
})();
