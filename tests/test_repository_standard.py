"""Repository-standard sanity tests for goference."""

import json
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


class RepositoryStandardTests(unittest.TestCase):
    def test_license_metadata_matches_license(self) -> None:
        title = (ROOT / "LICENSE").read_text(encoding="utf-8").splitlines()[0]
        self.assertEqual(title, "MIT License")
        identifier = title.removesuffix(" License")
        metadata = json.loads((ROOT / "codemeta.json").read_text(encoding="utf-8"))
        self.assertEqual(metadata["license"], f"https://spdx.org/licenses/{identifier}")
        citation = (ROOT / "CITATION.cff").read_text(encoding="utf-8").splitlines()
        self.assertIn(f"license: {identifier}", citation)

    def test_required_docs_exist(self) -> None:
        for rel in ("docs/README.md", "docs/repository-standard.md", "docs/documentation-index.md", "docs/verification.md", "docs/manuscript/config.yaml", "docs/manuscript/references.bib", "docs/api/README.md"):
            self.assertTrue((ROOT / rel).is_file(), rel)

    def test_manuscript_sections_exist(self) -> None:
        self.assertIn("files:", (ROOT / "docs" / "manuscript" / "config.yaml").read_text(encoding="utf-8"))


if __name__ == "__main__":
    unittest.main()
