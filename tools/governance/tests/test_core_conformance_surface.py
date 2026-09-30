"""Core conformance surface (Issue #116 P2-H1/H2): the standalone gate for generic ADS Core.

This test is deliberately project-neutral: it asserts generic behaviour of the Core checker
surface against HyAgent's own registry instance, plus the fail-closed contract that a missing
project declaration is reported instead of silently inheriting another project's expectations.

Ownership class: CORE_CONFORMANCE.
"""
from __future__ import annotations

import json
import subprocess
import sys
import unittest
from pathlib import Path

GOV = Path(__file__).resolve().parents[1]
REPO = GOV.parents[1]
REGISTRY = REPO / ".agents" / "registry.json"

# Core checkers that are registry/profile driven: they must pass on HyAgent's own registry.
REGISTRY_DRIVEN = {
    "apply_action_plan.py", "check_agent_assets.py", "check_agent_command_freshness.py",
    "check_agent_instruction_scopes.py", "check_agent_memory.py", "check_agent_references.py",
    "check_agent_routes.py", "check_agent_skill_format.py", "check_agent_tool_neutrality.py",
    "check_merge_gate.py", "check_policy_enforcement_coverage.py", "classify_pr.py",
    "collect_baseline.py", "generate_action_plan.py", "sync_current_state.py", "validate_issue.py",
}
# Core checkers that require explicit input; their CLI contract is asserted via argparse usage.
INPUT_DRIVEN = {
    "check_atomic_issue.py", "check_claim_arbitration.py", "check_local_workspace_authority.py",
    "check_owner_delegation_gate.py", "check_ready_admission.py", "check_runtime_action_gate.py",
    "render_agent_adapter.py", "show_agent_context.py", "show_agent_projection.py",
    "sync_project_options.py", "temp_workspace_guard.py", "validation_tiers.py",
}
# Origin/project-scenario assertions are NOT Core; they live under reference/ or bindings/.
ORIGIN_MARKERS = (
    "skawu/huayan", "tools/ai-governance", "ui.qml", "apps/designer",
    "git-review-rules", "huayan-ui-ux", "industry-suite", "qt-cmake-qml",
)


def _run(script: Path, args: list[str] | None = None) -> subprocess.CompletedProcess:
    return subprocess.run([sys.executable, "-B", str(script)] + (args or []),
                          capture_output=True, text=True, encoding="utf-8", errors="replace",
                          cwd=str(REPO), timeout=180)


class CoreCheckerSurface(unittest.TestCase):
    def test_core_module_set_is_fully_classified(self) -> None:
        present = {p.name for p in GOV.glob("*.py") if p.stem != "__init__"}
        declared = REGISTRY_DRIVEN | INPUT_DRIVEN
        self.assertEqual(present, declared,
                         f"unclassified Core modules: {sorted(present - declared)} / "
                         f"missing: {sorted(declared - present)}")

    def test_registry_driven_core_checkers_pass_on_hyagent_registry(self) -> None:
        for name in sorted(REGISTRY_DRIVEN):
            with self.subTest(checker=name):
                proc = _run(GOV / name)
                self.assertEqual(proc.returncode, 0,
                                 f"{name} must pass (exit 0); got {proc.returncode}\n{proc.stdout}")

    def test_input_driven_core_checkers_expose_a_cli_contract(self) -> None:
        for name in sorted(INPUT_DRIVEN):
            with self.subTest(checker=name):
                proc = _run(GOV / name, ["--help"])
                self.assertEqual(proc.returncode, 0, f"{name} --help must work\n{proc.stderr}")

    def test_core_code_carries_no_origin_project_references(self) -> None:
        offenders: list[str] = []
        for path in sorted(list(GOV.glob("*.py")) + list((GOV / "agent_governance").glob("*.py"))):
            text = path.read_text(encoding="utf-8", errors="replace")
            for marker in ORIGIN_MARKERS:
                if marker in text:
                    offenders.append(f"{path.relative_to(GOV).as_posix()}:{marker}")
        self.assertEqual(offenders, [], f"origin-project references left in Core: {offenders}")

    def test_registry_declares_its_own_expectation_baselines(self) -> None:
        data = json.loads(REGISTRY.read_text(encoding="utf-8"))
        for key in ("phase_skills_frozen", "conditional_phases_frozen",
                    "mutually_exclusive_ownership"):
            self.assertIn(key, data, f"HyAgent registry must declare {key}")
        policies = data.get("governance_policies") or {}
        for key in ("required_routes", "required_cross_cutting_rules", "required_memory_layers",
                    "required_initial_shadow_scopes"):
            self.assertIn(key, policies, f"HyAgent registry must declare governance_policies.{key}")


class FailClosedDeclarations(unittest.TestCase):
    """#116 P2-H2: a missing project declaration is reported, never silently defaulted."""

    def _registry_variant(self, mutate) -> Path:
        import tempfile

        data = json.loads(REGISTRY.read_text(encoding="utf-8"))
        mutate(data)
        tmp = Path(tempfile.mkdtemp(prefix="hy-core-decl-"))
        (tmp / ".agents").mkdir(parents=True, exist_ok=True)
        (tmp / ".agents" / "registry.json").write_text(
            json.dumps(data, ensure_ascii=False, indent=2), encoding="utf-8", newline="")
        return tmp

    def test_missing_baseline_is_fail_closed(self) -> None:
        from agent_governance.registry import Registry, validate_registry

        root = self._registry_variant(lambda d: d.pop("phase_skills_frozen", None))
        codes = {d.code for d in validate_registry(Registry.load(root))}
        self.assertIn("R056", codes, "omitting phase_skills_frozen must fail closed with R056")

    def test_declared_empty_baseline_is_accepted(self) -> None:
        from agent_governance.registry import Registry, validate_registry

        root = self._registry_variant(lambda d: d.update({"phase_skills_frozen": {},
                                                          "conditional_phases_frozen": {},
                                                          "mutually_exclusive_ownership": []}))
        codes = {d.code for d in validate_registry(Registry.load(root))}
        self.assertNotIn("R056", codes, "an explicitly empty declaration owns the answer")

    def test_missing_policy_declaration_is_fail_closed(self) -> None:
        root = self._registry_variant(
            lambda d: (d.get("governance_policies") or {}).pop("required_memory_layers", None))
        proc = _run(GOV / "check_agent_memory.py", ["--repo-root", str(root)])
        self.assertNotEqual(proc.returncode, 0,
                            "an undeclared required_memory_layers must fail, not silently pass")
        self.assertIn("M002", proc.stdout + proc.stderr)


if __name__ == "__main__":
    unittest.main()
