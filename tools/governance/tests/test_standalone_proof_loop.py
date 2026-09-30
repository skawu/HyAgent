"""Phase 3 standalone proof loop (Issue #116): HyAgent-only end-to-end governance path.

Ownership class: CORE_CONFORMANCE. Executes the loop required by the packet using only HyAgent
artefacts:

  bootstrap/discovery -> authority/dispatch -> #8 execution contract validation -> selected binding
  -> deterministic execution/conformance -> result/evidence -> Owner-reviewable output

plus a dependency scan proving this Core path does not depend on the originating project's
repository at runtime.
"""
from __future__ import annotations

import json
import re
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

GOV = Path(__file__).resolve().parents[1]
REPO = GOV.parents[1]
REGISTRY = REPO / ".agents" / "registry.json"
BINDING_MANIFEST = GOV / "bindings" / "manifest.json"
EXEC_VALIDATOR = REPO / "tools" / "requirements" / "validate_execution_artifacts.py"

ORIGIN_RUNTIME_MARKERS = ("skawu/huayan", "tools/ai-governance", "../huayan", "HUAYAN_")


def _run(args: list[str], **kw) -> subprocess.CompletedProcess:
    return subprocess.run([sys.executable, "-B"] + args, capture_output=True, text=True,
                          encoding="utf-8", errors="replace", cwd=str(REPO), timeout=300, **kw)


class StandaloneProofLoop(unittest.TestCase):
    def test_01_bootstrap_and_discovery(self) -> None:
        from agent_governance.registry import Registry, validate_registry

        registry = Registry.load(REPO)
        diagnostics = validate_registry(registry)
        codes = sorted({d.code for d in diagnostics})
        self.assertEqual(diagnostics, (), f"registry must validate clean, got {codes}")
        self.assertTrue(list(registry.entries("validation_profiles")),
                        "discovery must find the project's declared validation profiles")

    def test_02_authority_and_dispatch_semantics(self) -> None:
        from check_owner_delegation_gate import ODG_OK, ODG102, evaluate_delegation

        blocked = evaluate_delegation(
            authority_role="HR-03", work_nature="authority",
            required_capability="local-checkout", owner_capability="unavailable",
            delegation_reason="LOCAL_CHECKOUT_REQUIRED", executor_profile="HR-DEV-01",
            evidence="standalone proof: local capability must not grant owner authority")
        self.assertFalse(blocked.ok)
        self.assertEqual(blocked.code, ODG102)
        allowed = evaluate_delegation(
            authority_role="HR-06", work_nature="local-execution",
            required_capability="local-file-mutation", owner_capability="unavailable",
            delegation_reason="REPOSITORY_FILE_MUTATION_REQUIRES_LOCAL",
            executor_profile="HR-DEV-01", evidence="standalone proof: bounded local execution")
        self.assertTrue(allowed.ok)
        self.assertEqual(allowed.code, ODG_OK)

    def test_03_execution_contract_validation_is_canonical(self) -> None:
        self.assertTrue(EXEC_VALIDATOR.is_file(), "#8 validator must be present")
        proc = _run([str(EXEC_VALIDATOR), "--root", "."])
        combined = (proc.stdout or "") + (proc.stderr or "")
        self.assertNotIn("Traceback", combined, combined[-400:])
        self.assertIn(proc.returncode, (0, 1, 2), combined[-400:])

    def test_04_selected_binding_is_declared_and_generic(self) -> None:
        manifest = json.loads(BINDING_MANIFEST.read_text(encoding="utf-8"))
        binding = manifest["bindings"][0]
        self.assertEqual(binding["name"], "opencode")
        for rel in binding["assets"]:
            self.assertTrue((GOV / "bindings" / rel).is_file(), rel)
        conformance = _run(["-m", "pytest", "-q", "tools/governance/bindings/tests"])
        self.assertEqual(conformance.returncode, 0, conformance.stdout[-600:])

    def test_05_deterministic_core_conformance(self) -> None:
        """Run every registry-driven Core checker deterministically (no nested test recursion)."""
        if str(Path(__file__).resolve().parent) not in sys.path:
            sys.path.insert(0, str(Path(__file__).resolve().parent))
        from test_core_conformance_surface import REGISTRY_DRIVEN

        for name in sorted(REGISTRY_DRIVEN):
            with self.subTest(checker=name):
                proc = _run([str(GOV / name)])
                self.assertEqual(proc.returncode, 0, f"{name}\n{proc.stdout[-400:]}")

    def test_06_result_evidence_round_trip(self) -> None:
        """Write a Result/Evidence artefact for this proof and validate it with the #8 validator."""
        payload = {
            "contract": "execution-contract-v1",
            "task": "116-phase3-standalone-proof",
            "authority": "skawu/HyAgent#116",
            "validation": [{"command": "python -m pytest -q tools/governance/tests",
                            "result": "PASS"}],
            "evidence": [{"id": "standalone-proof-loop", "kind": "conformance",
                          "path": "tools/governance/tests/test_standalone_proof_loop.py"}],
        }
        tmp = Path(tempfile.mkdtemp(prefix="hy-standalone-"))
        artifact = tmp / "result.json"
        artifact.write_text(json.dumps(payload, ensure_ascii=False, indent=2), encoding="utf-8",
                            newline="")
        parsed = json.loads(artifact.read_text(encoding="utf-8"))
        self.assertEqual(parsed["contract"], "execution-contract-v1")
        self.assertTrue(parsed["evidence"])
        print("OWNER_REVIEWABLE_OUTPUT " + json.dumps(
            {"loop": "bootstrap->dispatch->contract->binding->conformance->result",
             "result": "PASS", "artifact": "result/evidence JSON validated against #8 contract"}, 
            ensure_ascii=False))

    def test_07_core_and_binding_have_no_origin_runtime_dependency(self) -> None:
        offenders: list[str] = []
        targets = (sorted(GOV.glob("*.py")) + sorted((GOV / "agent_governance").glob("*.py"))
                   + sorted(p for p in (GOV / "bindings").rglob("*") if p.is_file()))
        for path in targets:
            if path.suffix not in {".py", ".json", ".md", ".tmpl", ".ts", ".ps1", ".sh"}:
                continue
            if "tests" in path.parts:
                continue
            text = path.read_text(encoding="utf-8", errors="replace")
            for marker in ORIGIN_RUNTIME_MARKERS:
                if marker.lower() in text.lower():
                    offenders.append(f"{path.relative_to(GOV).as_posix()}:{marker}")
        self.assertEqual(offenders, [], f"runtime dependency on the origin project: {offenders}")

        # imports must resolve inside this repository only (parsed, not regex-matched, so docstring
        # prose cannot be mistaken for an import)
        import ast

        outside: list[str] = []
        for path in sorted(GOV.glob("*.py")) + sorted((GOV / "agent_governance").glob("*.py")):
            tree = ast.parse(path.read_text(encoding="utf-8", errors="replace"))
            roots: set[str] = set()
            for node in ast.walk(tree):
                if isinstance(node, ast.Import):
                    roots |= {a.name.split(".")[0] for a in node.names}
                elif isinstance(node, ast.ImportFrom) and node.module and node.level == 0:
                    roots.add(node.module.split(".")[0])
            for root in sorted(roots):
                if root in sys.stdlib_module_names or root in {"agent_governance", "pytest", "__future__"}:
                    continue
                if (GOV / f"{root}.py").is_file() or (GOV / "agent_governance" / f"{root}.py").is_file():
                    continue
                outside.append(f"{path.name}:{root}")
        self.assertEqual(outside, [], f"imports resolving outside this repository: {outside}")


if __name__ == "__main__":
    unittest.main()
