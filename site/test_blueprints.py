from __future__ import annotations

import json
import re
import tempfile
import unittest
from html.parser import HTMLParser
from pathlib import Path

import build

class _IdCollector(HTMLParser):
    def __init__(self) -> None:
        super().__init__(convert_charrefs=False)
        self.ids: list[str] = []

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        for k, v in attrs:
            if k == "id" and v is not None:
                self.ids.append(v)


def _extract_ids(html_text: str) -> list[str]:
    parser = _IdCollector()
    parser.feed(html_text)
    parser.close()
    return parser.ids
ROOT = Path(__file__).resolve().parent
REPO = ROOT.parent

FORBIDDEN_PUBLIC_PATTERNS = (
    "/tmp/",
    "~/repos/",
    "/Users/",
    "/home/",
    "../shared/",
    "../comlink",
    "../nexum",
    "../fari",
    "../nectere",
    "_research/",
    "DESIGN_SYSTEM",
    "fairi.fyi",
    "shields.io",
    "ContainerLabs",
    "uncommitted local WIP",
    "Elora",
    "Hestia",
    "23 Mothers",
)

SUBPATH_CANONICALS = {
    "portus": "Portus",
    "forum": "Forum",
    "concordia": "Concordia",
    "instantia": "Instantia",
    "legatus": "Legatus",
    "testis": "Testis",
    "posta": "Posta",
    "probatio": "Probatio",
}


class CatenaBlueprintsTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls._tmp = tempfile.TemporaryDirectory()
        cls.out = Path(cls._tmp.name) / "dist"
        build.build(cls.out)
        # Second build into the same output directory must remain clean and idempotent.
        build.build(cls.out)

    @classmethod
    def tearDownClass(cls) -> None:
        cls._tmp.cleanup()

    def test_double_build_and_shared_assets_verbatim(self) -> None:
        for asset in ("tokens.css", "shell.css", "blueprint.css", "ecosystem.js", "engineering.html"):
            built = self.out / asset
            src = ROOT / asset
            self.assertTrue(built.is_file(), f"missing built asset {asset}")
            self.assertEqual(built.read_bytes(), src.read_bytes(), f"{asset} must be copied unchanged")
        self.assertTrue((self.out / "atlas.html").is_file(), "missing rendered atlas.html")

    def test_strict_output_hygiene_and_unique_ids(self) -> None:
        files_to_scan = [
            self.out / "index.html",
            self.out / "engineering.html",
            self.out / "atlas.html",
            self.out / "style.css",
            self.out / "site.js",
            self.out / "agents.md",
            REPO / "collection.json",
        ]
        for path in files_to_scan:
            text = path.read_text(encoding="utf-8")
            self.assertIsNone(re.search(r"\{\{[A-Z0-9_]+\}\}", text), f"unresolved placeholder in {path.name}")
            for marker in FORBIDDEN_PUBLIC_PATTERNS:
                self.assertNotIn(marker, text, f"forbidden public pattern {marker!r} in {path.name}")

        for html_name in ("index.html", "engineering.html", "atlas.html"):
            html_text = (self.out / html_name).read_text(encoding="utf-8")
            self.assertNotIn('id="agent-brief"', html_text, f"removed shared modal #agent-brief in {html_name}")
            self.assertNotIn("data-eco-brief-open", html_text, f"removed shared modal hook in {html_name}")
            self.assertNotIn("cdn.", html_text, f"external CDN reference in {html_name}")
            self.assertNotIn("gstatic.com", html_text, f"gstatic reference in {html_name}")
            ids = _extract_ids(html_text)
            self.assertEqual(len(ids), len(set(ids)), f"duplicate id attributes in {html_name}")

    def test_homepage_rail_envelope_inspector_and_preserved_routes(self) -> None:
        index = (self.out / "index.html").read_text(encoding="utf-8")
        rail_match = re.search(r'<nav class="eco-rail"[^>]*>(.*?)</nav>', index, re.DOTALL)
        self.assertIsNotNone(rail_match, "missing .eco-rail in index.html")
        rail = rail_match.group(1)
        expected_rail = [
            "00 Catena",
            "01 Comlink",
            "02 Nexum",
            "03 Fari",
            "04 Nectere",
        ]
        positions = [rail.find(label) for label in expected_rail]
        self.assertTrue(all(p >= 0 for p in positions), "missing product tabs in .eco-rail")
        self.assertEqual(positions, sorted(positions), "product rail order must be Catena, Comlink, Nexum, Fari, Nectere")

        self.assertIn('href="./engineering.html"', index)
        self.assertIn('href="./atlas.html"', index)
        for view_id in ("view-wire", "view-map", "view-inspector", "view-labs", "view-collection", "wire-envelope"):
            self.assertIn(f'id="{view_id}"', index)
        for btn_id in ("cat-path-normal", "cat-path-error", "cat-peel-buttons", "cat-peel-next", "cat-peel-reset"):
            self.assertIn(f'id="{btn_id}"', index)

    def test_engineering_page_contract_and_gallery_controls(self) -> None:
        eng = (self.out / "engineering.html").read_text(encoding="utf-8")
        self.assertIn('data-root="." data-project="catena" data-page="engineering"', eng)
        for asset in ("./tokens.css", "./shell.css", "./blueprint.css", "./ecosystem.js"):
            self.assertIn(asset, eng)
        self.assertIn('data-catena-shell="header"', eng)
        self.assertIn('data-catena-shell="footer"', eng)
        for i in range(1, 16):
            self.assertIn(f'data-callout="{i:02d}"', eng)
        for cid in ("view-grid-btn", "view-stack-btn", "view-split-btn", "split-left-select", "split-right-select", "split-range", "split-divider"):
            self.assertIn(f'id="{cid}"', eng)
        for layer in ("all", "comlink", "nexum", "fari", "nectere"):
            self.assertIn(f'data-gal-layer="{layer}"', eng)
        prefixes = re.findall(r'data-clone-prefix="([^"]+)"', eng)
        self.assertEqual(prefixes, ["p2", "p3", "p4", "sla", "slb"])
        self.assertIn("VerifyTaskHandoffs (&lt;=64 w)", eng)
        self.assertNotIn("VerifyTaskHandoff (&lt;=64 w)", eng)

    def test_atlas_covers_all_25_entries_with_exact_anchors(self) -> None:
        data = json.loads((REPO / "collection.json").read_text(encoding="utf-8"))
        components = data["components"]
        research = data["research"]
        self.assertEqual(len(components), 23)
        self.assertEqual(len(research), 2)

        atlas = (self.out / "atlas.html").read_text(encoding="utf-8")
        self.assertIn('data-root="." data-project="catena" data-page="atlas"', atlas)
        for asset in ("./tokens.css", "./shell.css", "./blueprint.css", "./ecosystem.js"):
            self.assertIn(asset, atlas)
        for item in (*components, *research):
            cid = item["id"]
            self.assertIn(f'id="{cid}"', atlas, f"missing anchor id={cid!r} in atlas.html")
            self.assertIn(f'data-atlas-id="{cid}"', atlas)
        for filter_key in ("all", "core-layer", "tier0-nonlayer", "Tier 1", "Integration", "Experiment", "Research", "Archived"):
            self.assertIn(f'data-atlas-filter="{filter_key}"', atlas)

    def test_vercel_redirects_subpaths_archives_and_no_loops(self) -> None:
        vercel = json.loads((self.out / "vercel.json").read_text(encoding="utf-8"))
        redirects = vercel.get("redirects", [])
        atlas_html = (self.out / "atlas.html").read_text(encoding="utf-8")

        by_src: dict[str, list[dict]] = {}
        for rule in redirects:
            src = rule["source"]
            by_src.setdefault(src, []).append(rule)
            self.assertNotEqual(src, rule["destination"], f"self-redirect on {src}")

        for slug, exact_id in SUBPATH_CANONICALS.items():
            for src in (f"/{slug}", f"/{slug}/"):
                rules = by_src.get(src, [])
                self.assertEqual(len(rules), 1, f"expected single redirect rule for {src}")
                rule = rules[0]
                self.assertFalse(rule.get("permanent", True), f"{src} must use non-permanent redirect")
                self.assertEqual(rule["destination"], f"/atlas.html#{exact_id}")
                self.assertIn(f'id="{exact_id}"', atlas_html)

        for archive_src in ("/casus", "/casus/", "/forma", "/forma/", "/tessera", "/tessera/", "/testis/forma", "/testis/forma/", "/testis/tessera", "/testis/tessera/"):
            rules = by_src.get(archive_src, [])
            self.assertEqual(len(rules), 1, f"expected redirect for {archive_src}")
            dest = rules[0]["destination"]
            self.assertTrue(dest.startswith("https://github.com/"), f"unexpected destination for {archive_src}: {dest}")

        # Verify no internal destination chains back to a redirected internal source path.
        internal_dest_bases = {
            rule["destination"].split("#", 1)[0]
            for rule in redirects
            if rule["destination"].startswith("/")
        }
        all_sources = {rule["source"] for rule in redirects}
        self.assertFalse(internal_dest_bases & all_sources, f"potential redirect loop between {internal_dest_bases & all_sources}")


if __name__ == "__main__":
    unittest.main()
