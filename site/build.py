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
)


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


def build(out: Path) -> None:
    data = load_collection()
    raw_guides, bundle = model_guides.load()
    raw_tapers, _ = model_tapers.load()
    digests = fixture_digests(data["fixtures"])
    brief = (ROOT / "agents.md").read_text(encoding="utf-8")
    template = (ROOT / "index.html").read_text(encoding="utf-8")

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

    page = template
    for name, value in replacements.items():
        marker = "{{" + name + "}}"
        if page.count(marker) == 0:
            raise ValueError(f"Missing placeholder {marker}")
        page = page.replace(marker, value)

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
