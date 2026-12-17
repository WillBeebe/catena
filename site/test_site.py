"""Verify the Catena static site build, manifest integrity, and repo links."""
import hashlib
import html
import json
from pathlib import Path
import re
import tempfile
import unittest

import build

REPO = Path(__file__).resolve().parent.parent


class CatenaSiteTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        tmp = tempfile.TemporaryDirectory()
        cls.addClassCleanup(tmp.cleanup)
        cls.out = Path(tmp.name)
        build.build(cls.out)
        cls.page = (cls.out / "index.html").read_text(encoding="utf-8")
        cls.data = build.load_collection()

    def test_output_files_and_placeholders(self):
        expected = set(build.ASSETS) | {"index.html", "vercel.json"}
        self.assertEqual({p.name for p in self.out.iterdir()}, expected)
        for name in expected:
            self.assertGreater((self.out / name).stat().st_size, 0, name)
        self.assertNotRegex(self.page, r"\{\{[A-Z0-9_]+\}\}")
        self.assertNotIn("gstatic.com", self.page)
        self.assertNotIn("cdn.", self.page)

    def test_agents_brief_matches_embedded(self):
        m = re.search(
            r'<textarea id="agent-instructions"[^>]*>(.*?)</textarea>',
            self.page,
            re.S,
        )
        self.assertIsNotNone(m)
        self.assertEqual(
            html.unescape(m.group(1)).encode("utf-8"),
            (self.out / "agents.md").read_bytes(),
        )
        self.assertIn(self.data["meta"]["nexum_version"], m.group(1))

    def test_unique_ids_and_routes(self):
        ids = re.findall(r'\bid="([^"]+)"', self.page)
        self.assertEqual(len(ids), len(set(ids)), "Duplicate element IDs found")
        for route in ("wire", "map", "inspector", "labs", "collection"):
            self.assertIn(f"view-{route}", ids)

    def test_skip_target_and_static_roadmap(self):
        self.assertIn('href="#main" class="skip"', self.page)
        main = self.page.split('<main id="main" tabindex="-1">', 1)[1]
        # Views are hidden by default. The fallback must be outside them.
        fallback = main.split('<section class="view"', 1)[0]
        self.assertIn('<noscript>', fallback)
        self.assertIn('id="collection"', fallback)
        self.assertIn('id="collection/roadmap"', fallback)
        self.assertIn('href="https://github.com/WillBeebe/catena/blob/main/ROADMAP.md"', fallback)
        for component in self.data["components"]:
            self.assertIn(f'<strong>{component["id"]}</strong>', fallback)

    def test_collection_schema_and_graph_symmetry(self):
        comps = self.data["components"]
        self.assertEqual(len(comps), 20)
        by_id = {c["id"]: c for c in comps}
        self.assertEqual(len(by_id), len(comps))
        valid_tiers = {"Tier 0", "Tier 1", "Experiment", "Core", "Integration"}
        for c in comps:
            self.assertIn(c["tier"], valid_tiers)
            self.assertTrue(c["repo"].startswith("https://"))
            self.assertTrue(c["role"].strip())
            self.assertTrue(c["gate"].strip())
            for u in c["up"]:
                self.assertIn(u, by_id, f"{c['id']}.up references unknown {u}")
                self.assertIn(c["id"], by_id[u]["dn"], f"Missing symmetric {u}.dn -> {c['id']}")
            for d in c["dn"]:
                self.assertIn(d, by_id, f"{c['id']}.dn references unknown {d}")
                self.assertIn(c["id"], by_id[d]["up"], f"Missing symmetric {d}.up -> {c['id']}")

    def test_fixtures_and_digests(self):
        fx = self.data["fixtures"]
        self.assertEqual(
            (fx["repro_chunks"] - 1) * fx["repro_chunk_bytes"] + fx["repro_last_chunk_bytes"],
            fx["repro_bytes"],
        )
        m = re.search(
            r'<script id="fixtures-data" type="application/json">(.*?)</script>',
            self.page,
            re.S,
        )
        self.assertIsNotNone(m)
        embedded = json.loads(m.group(1))
        for key in ("patch", "window", "safety", "decision"):
            raw = fx[key].encode("utf-8")
            self.assertEqual(embedded[key]["size"], len(raw))
            self.assertEqual(embedded[key]["sha256"], hashlib.sha256(raw).hexdigest())

    def test_vercel_config(self):
        cfg = json.loads((self.out / "vercel.json").read_text(encoding="utf-8"))
        source = json.loads((REPO / "vercel.json").read_text(encoding="utf-8"))
        self.assertEqual(source["buildCommand"], "python3 site/build.py")
        self.assertEqual(source["outputDirectory"], "site/dist")
        self.assertEqual(cfg["headers"], source["headers"])
        self.assertEqual(cfg["buildCommand"], "")
        self.assertEqual(cfg["outputDirectory"], ".")
        sources = {h["source"]: h["headers"] for h in cfg["headers"]}
        self.assertIn("/agents.md", sources)

    def test_markdown_relative_links_resolve(self):
        for md in (REPO / "README.md", REPO / "ROADMAP.md"):
            text = md.read_text(encoding="utf-8")
            for target in re.findall(r"\]\(([^)]+)\)", text):
                if target.startswith(("http://", "https://", "#", "mailto:")):
                    continue
                path_part = target.split("#", 1)[0]
                if not path_part:
                    continue
                self.assertTrue((md.parent / path_part).exists(), f"{md.name} broken link: {target}")


if __name__ == "__main__":
    unittest.main()
