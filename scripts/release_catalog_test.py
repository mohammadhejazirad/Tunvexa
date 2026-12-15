"""Offline catalog checks use the recorded development inventory and label-only test data."""
import json
from pathlib import Path
import unittest

from release_catalog import table, targets


class CatalogTests(unittest.TestCase):
    def setUp(self):
        self.files = json.loads(Path("docs/package-sizes.json").read_bytes())

    def test_preview(self):
        text = table(self.files, False)
        self.assertEqual(text.count("Requires Apple runner"), 2)
        self.assertNotIn("https:", text)
        for name in self.files:
            self.assertEqual(text.count(name), 1)
        with self.assertRaises(ValueError):
            table(self.files, True)

    def test_mismatch(self):
        for field, value in (("target", "windows-arm64"), ("package", 50_000_001), ("package", True)):
            bad = {**self.files}
            name = "internal-linux-amd64.tar.gz"
            bad[name] = {**bad[name], field: value}
            with self.assertRaises(ValueError):
                table(bad, False)
        with self.assertRaises(ValueError):
            table({**self.files, "unexpected": {}}, False)

    def test_stable_names_and_links_only(self):
        names = targets("1.0.0")
        self.assertEqual(len(names), 20)
        self.assertIn("tunvexa_1.0.0-1_arm64.deb", names)
        self.assertIn("tunvexa-1.0.0-1.x86_64.rpm", names)
        self.assertIn("tunvexa_1.0.0_darwin_arm64.pkg", names)
        self.assertIn("tunvexa_1.0.0_windows_amd64.msi", names)
        rows = {}
        for name, (system, arch, _) in names.items():
            osname = "darwin" if system == "macOS" else system.lower()
            rows[name] = dict(target=f"{osname}-{arch}", package=1)
        text = table(rows, True, "1.0.0", "https://example.invalid")
        for name in names:
            self.assertEqual(text.count("/" + name + ")"), 1)
        with self.assertRaises(ValueError):
            table(self.files, True, "1.0.0", "https://example.invalid")
        with self.assertRaises(ValueError):
            targets("1.0.0-rc1")


if __name__ == "__main__":
    unittest.main()
