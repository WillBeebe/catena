"""Build the static Catena site into site/dist. Stdlib only; no network."""
from hashlib import sha256
from html import escape
import json
from pathlib import Path
import shutil

import model_guides
import model_tapers

ROOT = Path(__file__).resolve().parent
REPO = ROOT.parent
ASSETS = (
    "style.css",
    "site.js",
    "agents.md",
    "robots.txt",
    "favicon.png",
    "favicon.ico",
    "tokens.css",
    "shell.css",
    "blueprint.css",
    "ecosystem.js",
    "engineering.html",
    "atlas.html",
)
CORE_LAYER_IDS = frozenset({"Comlink", "Nexum", "Fari", "Nectere"})
LAB_LINKS = {
    "Portus": ("./#labs/portus", "Portus × Casus Lab"),
    "Casus": ("./#labs/portus", "Portus × Casus Lab"),
    "Concordia": ("./#labs/vestigium", "Vestigium × Concordia Lab"),
    "Vestigium": ("./#labs/vestigium", "Vestigium × Concordia Lab"),
    "Forum": ("./#map/call", "Dial & Wire Map"),
    "Posta": ("./#map/call", "Dial & Wire Map"),
    "Testis": ("./#map/build", "Build Verification Map"),
    "Speculum": ("./#map/build", "Build Verification Map"),
    "Instantia": ("./#map/replay", "Instantia Replay Map"),
    "Conspectus": ("./#map/workspace", "Workspace Checkpoints Map"),
    "Probatio": ("./#map/worker", "Worker Selection Map"),
    "Fides": ("./#map/worker", "Worker Selection Map"),
    "Fabrica": ("./#map/worker", "Worker Selection Map"),
    "Legatus": ("./#map/drill", "Fault Drill Map"),
    "Comlink": ("https://comlink.fyi/engineering.html", "Comlink Blueprints ↗"),
    "Nexum": ("https://nexum.fyi/engineering.html", "Nexum Blueprints ↗"),
    "Fari": ("https://fari.fyi/engineering.html", "Fari Blueprints ↗"),
    "Nectere": ("https://nectere.fyi/engineering.html", "Nectere Blueprints ↗"),
}


def load_collection() -> dict:
    return json.loads((REPO / "collection.json").read_text(encoding="utf-8"))


def fixture_digests(fixtures: dict) -> dict[str, dict]:
    out = {}
    for key in ("patch", "window", "safety", "decision"):
        raw = fixtures[key].encode("utf-8")
        out[key] = {
            "text": fixtures[key],
            "size": len(raw),
            "sha256": sha256(raw).hexdigest(),
        }
    return out


def safe_json(obj: object) -> str:
    return json.dumps(obj, ensure_ascii=False, separators=(",", ":")).replace("</", "<\\/")


def noscript_summary(data: dict) -> str:
    items = []
    for c in data["components"]:
        href = escape(c.get("site") or c["repo"], quote=True)
        items.append(
            f'<li><a href="{href}"><strong>{escape(c["id"])}</strong></a> '
            f'({escape(c["tier"])}) — {escape(c["role"])}</li>'
        )
    return "\n".join(items)


def _tier_badge_class(tier: str, is_core: bool = False) -> str:
    if is_core and tier == "Core":
        return "badge-core"
    return {
        "Core": "badge-core",
        "Tier 0": "badge-tier0",
        "Tier 1": "badge-tier1",
        "Integration": "badge-integration",
        "Experiment": "badge-experiment",
        "Research": "badge-research",
        "Archived": "badge-archived",
    }.get(tier, "")


def atlas_cards_html(data: dict) -> str:
    entries = [*data["components"], *data.get("research", ())]
    cards = []
    for c in entries:
        cid = c["id"]
        tier = c["tier"]
        is_core = cid in CORE_LAYER_IDS
        group = "core-layer" if is_core else ("tier0-nonlayer" if tier == "Tier 0" else tier)
        badge_cls = _tier_badge_class(tier, is_core)
        archived_cls = " is-archived" if c.get("archived") else ""
        links = []
        site_url = c.get("site")
        if site_url and not site_url.startswith("https://catena.fyi/"):
            links.append(f'<a class="atlas-link" href="{escape(site_url, quote=True)}">Site ↗</a>')
        links.append(f'<a class="atlas-link" href="{escape(c["repo"], quote=True)}">GitHub ↗</a>')
        if cid in LAB_LINKS:
            lab_href, lab_lbl = LAB_LINKS[cid]
            links.append(f'<a class="atlas-link" href="{escape(lab_href, quote=True)}">{escape(lab_lbl)}</a>')
        up_list = ", ".join(c.get("up", ())) or "none"
        dn_list = ", ".join(c.get("dn", ())) or "terminal"
        search_text = f'{cid} {c.get("latin", "")} {tier} {c["role"]} {c["gate"]} {up_list} {dn_list}'.lower()
        route_note = ""
        if site_url and site_url.startswith("https://catena.fyi/"):
            route_note = f'<span class="atlas-route mono">{escape(site_url.removeprefix("https://"))}</span>'
        elif site_url:
            route_note = f'<span class="atlas-route mono">{escape(site_url.removeprefix("https://"))}</span>'
        cards.append(
            f'<article id="{escape(cid, quote=True)}" class="atlas-card{archived_cls}" '
            f'data-atlas-id="{escape(cid, quote=True)}" data-atlas-tier="{escape(tier, quote=True)}" '
            f'data-atlas-group="{escape(group, quote=True)}" data-atlas-search="{escape(search_text, quote=True)}" tabindex="0">\n'
            f'  <div class="atlas-card-hd">\n'
            f'    <div><h3 class="atlas-card-name">{escape(cid)}</h3>'
            f'<span class="atlas-card-latin editorial">{escape(c.get("latin", ""))}</span></div>\n'
            f'    <span class="badge {badge_cls}">{escape(tier)}</span>\n'
            f'  </div>\n'
            f'  <p class="atlas-card-role">{escape(c["role"])}</p>\n'
            f'  <div class="atlas-card-gate mono">{escape(c["gate"])}</div>\n'
            f'  <div class="atlas-card-meta">\n'
            f'    {route_note}\n'
            f'    <div class="atlas-card-links">{"".join(links)}</div>\n'
            f'  </div>\n'
            f'</article>'
        )
    return "\n".join(cards)


def render_template(template: str, replacements: dict[str, str]) -> str:
    page = template
    for name, value in replacements.items():
        marker = "{{" + name + "}}"
        if page.count(marker) == 0:
            raise ValueError(f"Missing placeholder {marker}")
        page = page.replace(marker, value)
    return page


def build(out: Path) -> None:
    data = load_collection()
    raw_guides, bundle = model_guides.load()
    raw_tapers, _ = model_tapers.load()
    digests = fixture_digests(data["fixtures"])
    brief = (ROOT / "agents.md").read_text(encoding="utf-8")
    template = (ROOT / "index.html").read_text(encoding="utf-8")

    research = data.get("research", [])
    replacements = {
        "COLLECTION_JSON": safe_json(data),
        "GUIDES_JSON": safe_json(bundle["guides"]),
        "GUIDE_COUNT": str(len(bundle["guides"])),
        "FIXTURES_JSON": safe_json(digests),
        "AGENTS_BRIEF": escape(brief),
        "NEXUM_VERSION": escape(data["meta"]["nexum_version"]),
        "COMPONENT_COUNT": str(len(data["components"])),
        "TIER0_COUNT": str(sum(c["tier"] == "Tier 0" for c in data["components"])),
        "EXPERIMENT_COUNT": str(sum(c["tier"] == "Experiment" for c in data["components"])),
        "ARCHIVED_COUNT": str(sum(c["tier"] == "Archived" for c in data["components"])),
        "NOSCRIPT_LIST": noscript_summary(data),
        "PATCH_DIGEST": digests["patch"]["sha256"],
        "PATCH_SIZE": str(digests["patch"]["size"]),
    }
    page = render_template(template, replacements)

    atlas_template = (ROOT / "atlas.html").read_text(encoding="utf-8")
    atlas_page = render_template(
        atlas_template,
        {
            "COLLECTION_JSON": safe_json(data),
            "ATLAS_CARDS": atlas_cards_html(data),
            "NEXUM_VERSION": escape(data["meta"]["nexum_version"]),
            "COMPONENT_COUNT": str(len(data["components"])),
            "RESEARCH_COUNT": str(len(research)),
            "TOTAL_ATLAS_COUNT": str(len(data["components"]) + len(research)),
            "TIER0_NONLAYER_COUNT": str(
                sum(c["tier"] == "Tier 0" and c["id"] not in CORE_LAYER_IDS for c in data["components"])
            ),
            "TIER1_COUNT": str(sum(c["tier"] == "Tier 1" for c in data["components"])),
            "INTEGRATION_COUNT": str(sum(c["tier"] == "Integration" for c in data["components"])),
            "EXPERIMENT_COUNT": str(sum(c["tier"] == "Experiment" for c in data["components"])),
            "ARCHIVED_COUNT": str(sum(c["tier"] == "Archived" for c in data["components"])),
        },
    )

    out.mkdir(parents=True, exist_ok=True)
    bundle_dirs = {model_guides.BUNDLE.parent, model_tapers.BUNDLE.parent}
    allowed = {Path(name) for name in (*ASSETS, "index.html", "vercel.json")}
    allowed.update((model_guides.BUNDLE, model_guides.CHECKSUM, model_tapers.BUNDLE, model_tapers.CHECKSUM))
    for existing in out.rglob("*"):
        rel = existing.relative_to(out)
        expected = existing.is_dir() if rel in bundle_dirs else rel in allowed and existing.is_file()
        if existing.is_symlink() or not expected:
            raise ValueError(f"Refusing to build into non-clean output dir: {existing}")

    (out / "index.html").write_text(page, encoding="utf-8")
    for name in ASSETS:
        if name == "atlas.html":
            (out / name).write_text(atlas_page, encoding="utf-8")
        else:
            shutil.copyfile(ROOT / name, out / name)

    (out / model_guides.BUNDLE).parent.mkdir(exist_ok=True)
    (out / model_guides.BUNDLE).write_bytes(raw_guides)
    (out / model_guides.CHECKSUM).write_bytes(model_guides.checksum(raw_guides))

    (out / model_tapers.BUNDLE).parent.mkdir(exist_ok=True)
    (out / model_tapers.BUNDLE).write_bytes(raw_tapers)
    (out / model_tapers.CHECKSUM).write_bytes(model_tapers.checksum(raw_tapers))

    # A standalone upload of dist/ already contains the rendered site.
    config = json.loads((REPO / "vercel.json").read_text(encoding="utf-8"))
    config.update(buildCommand="", outputDirectory=".")
    (out / "vercel.json").write_text(json.dumps(config, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    build(ROOT / "dist")
    print("Built site/dist")
