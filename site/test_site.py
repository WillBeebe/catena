"""Verify the Catena static site build, manifest integrity, and repo links."""
import hashlib
import html
import json
from pathlib import Path
import re
import tempfile
import unittest

import build
import model_guides
import model_tapers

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
        expected = {Path(name) for name in (*build.ASSETS, "index.html", "vercel.json")}
        expected.update({model_guides.BUNDLE, model_guides.CHECKSUM, model_tapers.BUNDLE, model_tapers.CHECKSUM})
        self.assertEqual({p.relative_to(self.out) for p in self.out.rglob("*") if p.is_file()}, expected)
        for name in expected:
            self.assertGreater((self.out / name).stat().st_size, 0, name)
        self.assertNotRegex(self.page, r"\{\{[A-Z0-9_]+\}\}")
        self.assertNotIn("gstatic.com", self.page)
        self.assertNotIn("cdn.", self.page)

    def test_public_guides_match_preview_and_download(self):
        raw, bundle = model_guides.load(self.out)
        self.assertEqual(raw, (REPO / "site/guides/v1.json").read_bytes())
        self.assertEqual(
            (self.out / "guides/v1.sha256").read_text(),
            hashlib.sha256(raw).hexdigest() + "  v1.json\n",
        )
        m = re.search(r'<script id="guides-data" type="application/json">(.*?)</script>', self.page, re.S)
        self.assertIsNotNone(m)
        self.assertEqual(json.loads(m.group(1)), bundle["guides"])
        self.assertIn('href="#collection/guides"', self.page)
        self.assertIn('href="./guides/v1.json"', self.page)
        self.assertIn('https://catena.fyi/guides/v1.json', (self.out / "agents.md").read_text())
        specialist = bundle["guides"]["review-specialist"]["rules"]
        self.assertEqual(specialist["review/read/*"]["score"], 95)
        self.assertIn("deny", specialist["review/write/*"])

    def test_guides_reject_corruption_and_incomplete_tables(self):
        raw, bundle = model_guides.load(self.out)
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "guides").mkdir()
            (root / model_guides.BUNDLE).write_bytes(raw + b" ")
            (root / model_guides.CHECKSUM).write_bytes(model_guides.checksum(raw))
            with self.assertRaisesRegex(ValueError, "checksum"):
                model_guides.load(root)
        for change in ("source", "alias", "case", "score", "unknown"):
            with self.subTest(change=change):
                data = json.loads(raw)
                guide = data["guides"]["default"]
                if change == "source":
                    guide["source"] += " "
                elif change == "alias":
                    guide["aliases"].append("review-specialist")
                elif change == "case":
                    del guide["rules"]["review/read/*"]
                elif change == "score":
                    guide["rules"]["review/read/*"]["score"] = 101
                else:
                    guide["overlay"] = {}
                with self.assertRaises(ValueError):
                    model_guides.validate(json.dumps(data).encode())

    def test_import_requires_exact_public_catalog(self):
        raw, bundle = model_guides.load(self.out)
        with tempfile.TemporaryDirectory() as tmp:
            checkout = Path(tmp)
            package = checkout / "internal/modelguide"
            sources = package / "guides"
            sources.mkdir(parents=True)
            (package / "bundle.json").write_bytes(raw)
            aliases = {}
            for name, guide in bundle["guides"].items():
                (sources / (name + ".fari")).write_bytes(guide["source"].encode())
                aliases[name] = guide["aliases"]
            catalog = sources / "catalog.json"
            catalog.write_text(json.dumps(aliases))
            self.assertEqual(model_guides.public_bundle(checkout), raw)
            aliases["default"].append("extra-alias")
            catalog.write_text(json.dumps(aliases))
            with self.assertRaisesRegex(ValueError, "differs from public guide"):
                model_guides.public_bundle(checkout)
            del aliases["default"]
            catalog.write_text(json.dumps(aliases))
            with self.assertRaisesRegex(ValueError, "inventory"):
                model_guides.public_bundle(checkout)

    def test_rebuild_rejects_unpublished_guide_files(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            build.build(out)
            build.build(out)
            (out / "guides/other.json").write_text("{}")
            with self.assertRaisesRegex(ValueError, "non-clean"):
                build.build(out)
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)
            build.build(out)
            (out / "tapers/other.json").write_text("{}")
            with self.assertRaisesRegex(ValueError, "non-clean"):
                build.build(out)

    def test_public_tapers_match_download(self):
        raw, bundle = model_tapers.load(self.out)
        self.assertEqual(raw, (REPO / "site/tapers/v1.json").read_bytes())
        self.assertEqual(
            (self.out / "tapers/v1.sha256").read_text(),
            hashlib.sha256(raw).hexdigest() + "  v1.json\n",
        )
        self.assertIn("default", bundle["tapers"])
        self.assertIn("opus", bundle["tapers"])
        self.assertEqual(bundle["tapers"]["opus"]["params"]["cache_ttl_sec"], 1800)
        self.assertEqual(len(model_tapers.PARAM_KEYS), 21)
        self.assertEqual(set(bundle["tapers"]["default"]["params"]), model_tapers.PARAM_KEYS)

    def test_tapers_reject_corruption_and_unsafe_rules(self):
        raw, bundle = model_tapers.load(self.out)
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "tapers").mkdir()
            (root / model_tapers.BUNDLE).write_bytes(raw + b" ")
            (root / model_tapers.CHECKSUM).write_bytes(model_tapers.checksum(raw))
            with self.assertRaisesRegex(ValueError, "checksum"):
                model_tapers.load(root)
        for change in ("source", "alias", "case", "up-deny", "param", "mode", "budget-order", "quota-order", "pair", "unknown"):
            with self.subTest(change=change):
                data = json.loads(raw)
                taper = data["tapers"]["default"]
                if change == "source":
                    taper["source"] += " "
                elif change == "alias":
                    taper["aliases"].append("opus")
                elif change == "case":
                    del taper["rules"]["up/*/*/*/*"]
                elif change == "up-deny":
                    taper["rules"]["up/*/*/*/*"] = {"deny": "blocked"}
                elif change == "param":
                    taper["params"]["cache_ttl_sec"] = 99999
                elif change == "mode":
                    taper["params"]["arbiter_mode"] = "invalid"
                elif change == "budget-order":
                    taper["params"]["budget_critical_pct"] = taper["params"]["budget_tight_pct"]
                elif change == "quota-order":
                    taper["params"]["quota_critical_pct"] = taper["params"]["quota_tight_pct"]
                elif change == "pair":
                    taper.setdefault("pairs", {})["bad pair"] = {"status": "bust", "reason": "bad"}
                else:
                    taper["overlay"] = {}
                with self.assertRaises(ValueError):
                    model_tapers.validate(json.dumps(data).encode())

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
        self.assertEqual(len(comps), 23)
        by_id = {c["id"]: c for c in comps}
        self.assertEqual(len(by_id), len(comps))
        valid_tiers = {"Tier 0", "Tier 1", "Experiment", "Core", "Integration", "Archived"}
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

    def test_workspace_experiment_is_discoverable(self):
        components = {c["id"]: c for c in self.data["components"]}
        experiment = components["Conspectus"]
        self.assertEqual(experiment["tier"], "Experiment")
        self.assertEqual(set(experiment["up"]), {"Nectere", "Fabrica"})
        self.assertIn(experiment["repo"], (self.out / "agents.md").read_text())
        self.assertIn(f'all {len(components)} Catena components', self.page)
        count = sum(c["tier"] == "Experiment" for c in components.values())
        self.assertIn(f"{count} Experiments", self.page)
        spotlight = next(s for s in self.data["spotlights"] if s["route"] == "#map/workspace")
        self.assertEqual(spotlight["cmd"], "go run ./cmd/conspectus demo")
        script = (self.out / "site.js").read_text()
        self.assertIn('id: "workspace"', script)
        self.assertIn('ref: "Conspectus"', script)
        roadmap = (REPO / "ROADMAP.md").read_text().split("## Experiments\n", 1)[1].split("\n## ", 1)[0]
        self.assertIn(experiment["repo"], roadmap)
        self.assertIn(spotlight["cmd"], roadmap)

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
        self.assertEqual(cfg["redirects"], source["redirects"])
        self.assertEqual(cfg["buildCommand"], "")
        self.assertEqual(cfg["outputDirectory"], ".")
        redirects = {r["source"]: r for r in cfg["redirects"]}
        for path, dest in (
            ("/casus", "https://github.com/WillBeebe/catena/tree/main/conformance"),
            ("/forma", "https://github.com/WillBeebe/catena-kit/tree/main/speculum"),
            ("/tessera", "https://github.com/WillBeebe/catena-kit/tree/main/speculum"),
        ):
            self.assertIn(path, redirects)
            self.assertEqual(redirects[path]["destination"], dest)
            self.assertTrue(redirects[path]["permanent"])
        sources = {h["source"]: h["headers"] for h in cfg["headers"]}
        self.assertIn("/agents.md", sources)
        self.assertIn({"key": "Content-Type", "value": "application/json; charset=utf-8"}, sources["/guides/v1.json"])
        self.assertIn({"key": "Content-Type", "value": "text/plain; charset=utf-8"}, sources["/guides/v1.sha256"])
        self.assertIn({"key": "Content-Type", "value": "application/json; charset=utf-8"}, sources["/tapers/v1.json"])
        self.assertIn({"key": "Content-Type", "value": "text/plain; charset=utf-8"}, sources["/tapers/v1.sha256"])

    def test_archived_components_and_conformance_assets(self):
        by_id = {c["id"]: c for c in self.data["components"]}
        expected = {
            "Casus": "https://github.com/WillBeebe/catena/tree/main/conformance",
            "Forma": "https://github.com/WillBeebe/catena-kit/tree/main/speculum",
            "Tessera": "https://github.com/WillBeebe/catena-kit/tree/main/speculum",
        }
        for name, target in expected.items():
            comp = by_id[name]
            self.assertEqual(comp["tier"], "Archived")
            self.assertTrue(comp.get("archived"))
            self.assertEqual(comp.get("superseded_by"), target)
            self.assertEqual(comp["repo"], target)
        for name, comp in by_id.items():
            if name not in expected:
                self.assertFalse(comp.get("archived", False), name)
                self.assertNotEqual(comp["tier"], "Archived", name)
        for rel in ("conformance/cooperate.py", "conformance/cooperation.yml", "conformance/README.md"):
            path = REPO / rel
            self.assertTrue(path.is_file() and path.stat().st_size > 0, rel)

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
