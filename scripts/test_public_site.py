import tempfile
from pathlib import Path
import unittest

from check_public_site import check_banner, check_page


class PublicationTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()

    def page(self, source):
        path = self.root / 'engineering.html'
        path.write_text(source)
        return list(check_page(self.root, path))

    def test_links(self):
        (self.root / 'sheet.css').touch()
        self.assertEqual(self.page('<link href="./sheet.css?v=1"><a href="#a"></a><i id="a">'), [])
        for link in ('missing.js', '../missing.css', '#missing'):
            self.assertTrue(self.page(f'<a href="{link}">'))

    def test_public_copy_and_ids(self):
        self.assertEqual(self.page('<g data-bp-id="x"><i id="x">64&#8309;</i></g>'), [])
        for markup in ('<g id="x"><i id="x">', '64&sup5;', '~/repos/example', 'DESIGN_SYSTEM.md'):
            self.assertTrue(self.page(markup))

    def test_guide_alias_does_not_exempt_the_page(self):
        data = '<script id="guides-data" type="application/json">{"alias":"luna"}</script>'
        self.assertEqual(self.page(data), [])
        self.assertTrue(self.page(data + '<p>Luna</p>'))
        self.assertTrue(self.page(data.replace('luna', '~/repos/example')))

    def test_svg_assets(self):
        path = self.root / 'plate.svg'
        for body in ('<script/>', '<g onclick="x"/>', '<image href="https://example.org"/>', '<path/>'):
            path.write_text(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 840 176">{body}</svg>')
            self.assertEqual(bool(list(check_banner(path))), body != '<path/>')
