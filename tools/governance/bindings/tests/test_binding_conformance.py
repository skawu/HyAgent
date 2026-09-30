"""Selected-binding conformance (Issue #116 P2-H3).

Ownership class: BINDING_CONFORMANCE. The selected standalone reference binding must be declared,
generic (no origin literals) and self-describing; OpenCode specifics live under the named binding,
never in Core.
"""
from __future__ import annotations

import json
import unittest
from pathlib import Path

BINDINGS = Path(__file__).resolve().parents[1]
MANIFEST = BINDINGS / "manifest.json"
SELECTED = "opencode"
ORIGIN_MARKERS = ("huayan", "skawu", "HUAYAN_")
TEXT_SUFFIXES = {".md", ".tmpl", ".ts", ".py", ".json", ".ps1", ".sh"}


class SelectedBindingConformance(unittest.TestCase):
    def setUp(self) -> None:
        self.manifest = json.loads(MANIFEST.read_text(encoding="utf-8"))

    def test_manifest_declares_the_selected_binding(self) -> None:
        self.assertEqual(self.manifest.get("schema_version"), 1)
        names = [b.get("name") for b in self.manifest.get("bindings", [])]
        self.assertEqual(names, [SELECTED], f"exactly one selected binding expected, got {names}")

    def test_binding_is_not_core(self) -> None:
        self.assertTrue(self.manifest.get("not_core"))
        binding = self.manifest["bindings"][0]
        self.assertEqual(binding.get("kind"), "HYAGENT_PROVIDER_OR_EXECUTOR_BINDING")
        self.assertEqual(binding.get("host"), SELECTED)

    def test_declared_assets_exist(self) -> None:
        for rel in self.manifest["bindings"][0]["assets"]:
            with self.subTest(asset=rel):
                self.assertTrue((BINDINGS / rel).is_file(), f"declared asset missing: {rel}")

    def test_binding_assets_carry_no_origin_literals(self) -> None:
        offenders: list[str] = []
        for path in sorted(BINDINGS.rglob("*")):
            if not path.is_file() or path.suffix not in TEXT_SUFFIXES or "tests" in path.parts:
                continue
            low = path.read_text(encoding="utf-8", errors="replace").lower()
            for marker in ORIGIN_MARKERS:
                if marker.lower() in low:
                    offenders.append(f"{path.relative_to(BINDINGS).as_posix()}:{marker}")
        self.assertEqual(offenders, [], f"origin literals left in the binding layer: {offenders}")


if __name__ == "__main__":
    unittest.main()
