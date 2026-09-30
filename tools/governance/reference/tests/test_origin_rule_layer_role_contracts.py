"""Reference evidence: the originating project's rule-layer role contract.

Ownership class: REFERENCE_CASE (Issue #116 P2-H1). These assertions were part of the migrated
`test_role_authority_neutrality.py` but they pin the *originating project's* rule documents
(`<origin>/.agents/rules/owner-execution-delegation.md` and its root contract phrasing), which
HyAgent does not own. They are preserved here as reference evidence and are deliberately outside
`tools/governance/tests/`, so they cannot enter a Core standalone PASS.

To reuse this contract for another project, express the required phrases through that project's
registry/profile data instead of hard-coding them.
"""
from __future__ import annotations

import os
from pathlib import Path

ORIGIN_ROOT = Path(os.environ.get("HYAGENT_ORIGIN_PROJECT_ROOT", "")).expanduser() if os.environ.get(
    "HYAGENT_ORIGIN_PROJECT_ROOT") else None
RULE_REL = Path(".agents") / "rules" / "owner-execution-delegation.md"


def _require_origin() -> Path:
    if ORIGIN_ROOT is None or not (ORIGIN_ROOT / RULE_REL).is_file():
        import pytest

        pytest.skip("origin project root not available (set HYAGENT_ORIGIN_PROJECT_ROOT); "
                    "reference-only evidence")
    return ORIGIN_ROOT


def test_active_rule_freezes_role_first_runtime_model_neutrality() -> None:
    root = _require_origin()
    text = (root / RULE_REL).read_text(encoding="utf-8")
    required = (
        "Role-first / runtime-model neutral",
        "Human role assignment -> ADS Role -> semantic Authority",
        "local/remote -> role",
        "client/provider/model -> role",
    )
    for phrase in required:
        assert phrase in text, phrase


def test_role_first_contract_lives_in_its_canonical_rule() -> None:
    root = _require_origin()
    text = (root / RULE_REL).read_text(encoding="utf-8")
    required = (
        "## 2. 核心角色模型：Role-first Authority，运行载体中立",
        "### 2.0 Role 是唯一 Authority 身份；Local/Remote/Model 都不是角色",
        "Human role assignment -> ADS Role -> semantic Authority",
    )
    for phrase in required:
        assert phrase in text, phrase
    contract = (root / "AGENTS.md").read_text(encoding="utf-8")
    assert ".agents/rules/owner-execution-delegation.md" in contract


def test_root_contract_does_not_equate_local_with_developer_or_remote_with_owner() -> None:
    root = _require_origin()
    contract = (root / "AGENTS.md").read_text(encoding="utf-8")
    forbidden = (
        "本地 Agent 只承担 Owner 无法直接完成的有界本地执行",
        "本地 Agent **不是**任务调度器、Owner、GitHub 生命周期管理器或自治项目经理",
    )
    for phrase in forbidden:
        assert phrase not in contract, phrase
