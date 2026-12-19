import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).with_name("release-notes.py").resolve()


class ReleaseNotesTest(unittest.TestCase):
    def generate(self, changelog):
        with tempfile.TemporaryDirectory() as workdir:
            path = Path(workdir) / "supplemental" / "CHANGELOG.md"
            path.parent.mkdir()
            path.write_text(changelog, encoding="utf-8")
            return subprocess.run(
                [sys.executable, SCRIPT, "0.22.1", "--from-changelog"],
                cwd=workdir, text=True, capture_output=True,
            )

    def test_fork_only_release(self):
        entry = "- Built-in healthchecks.\n\n### Upgrade notes\n\nKeep `--http`."
        result = self.generate(
            f"## Vial 0.22.11\n\nNewer\n\n## Vial 0.22.1\n\n{entry}\n\n## 0.21.2\n\nOlder"
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn(f"## New in 0.22.1\n\n{entry}\n", result.stdout)
        self.assertNotIn("Newer", result.stdout)
        self.assertNotIn("Older", result.stdout)

    def test_missing_empty_or_duplicate_entry_stops_release(self):
        for md in (
            "## Vial 0.22.11\nWrong version",
            "## Vial 0.22.1\n  \n## Vial 0.22.0\nOlder",
            "## Vial 0.22.1\nFirst\n## Vial 0.22.1\nSecond",
        ):
            with self.subTest(changelog=md):
                result = self.generate(md)
                self.assertNotEqual(result.returncode, 0)
                self.assertEqual(result.stdout, "")
                self.assertIn("## Vial 0.22.1", result.stderr)
