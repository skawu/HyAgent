from __future__ import annotations

import inspect
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
REPO_ROOT = ROOT.parents[1]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

import check_owner_delegation_gate as odg  # noqa: E402


# NOTE (#116 P2-H1): the assertions that pinned the originating project's rule documents
# (`<origin>/.agents/rules/owner-execution-delegation.md`, root contract phrasing) were reference
# evidence, not generic Core semantics, and now live in
# `tools/governance/reference/tests/test_origin_rule_layer_role_contracts.py`.
# Core keeps only the mechanical delegation-gate assertions below.


def test_hr03_is_owner_role_independent_of_runtime_location() -> None:
    assert "HR-03" in odg.OWNER_ROLES
    decision = odg.evaluate_delegation(
        authority_role="HR-03",
        work_nature="authority",
        required_capability="local-checkout",
        owner_capability="unavailable",
        delegation_reason="LOCAL_CHECKOUT_REQUIRED",
        executor_profile="HR-DEV-01",
        evidence="role-neutrality regression",
    )
    assert decision.ok is False
    assert decision.code == odg.ODG102


def test_delegation_gate_authority_inputs_do_not_include_runtime_or_model() -> None:
    params = set(inspect.signature(odg.evaluate_delegation).parameters)
    assert params == {
        "authority_role",
        "work_nature",
        "required_capability",
        "owner_capability",
        "delegation_reason",
        "executor_profile",
        "evidence",
    }
    forbidden = {
        "runtime_location",
        "locality",
        "client",
        "provider",
        "model",
        "workspace",
    }
    assert params.isdisjoint(forbidden)


def test_local_capability_does_not_grant_developer_owner_authority() -> None:
    decision = odg.evaluate_delegation(
        authority_role="HR-04",
        work_nature="authority",
        required_capability="local-build",
        owner_capability="available",
        delegation_reason="LOCAL_BUILD_REQUIRED",
        executor_profile="HR-DEV-01",
        evidence="developer has local shell",
    )
    assert decision.ok is False
    assert decision.code == odg.ODG102


def test_runtime_location_or_model_is_not_a_delegation_reason() -> None:
    reasons = set(odg.REASON_TO_CAPABILITY)
    forbidden_fragments = ("REMOTE", "MODEL", "PROVIDER", "CLIENT", "CODEBUDDY", "CHATGPT")
    assert not any(
        fragment in reason
        for reason in reasons
        for fragment in forbidden_fragments
    )


def test_hr06_authority_is_independent_of_runtime_client_and_model() -> None:
    """F28 (#2812): HR-06 is a machine role, not a location/client/model fact."""
    assert "HR-06" in odg.OWNER_ROLES
    params = set(inspect.signature(odg.evaluate_delegation).parameters)
    for forbidden in ("runtime_location", "locality", "client", "provider",
                      "model", "workspace"):
        assert forbidden not in params
    decision = odg.evaluate_delegation(
        authority_role="HR-06",
        work_nature="authority",
        required_capability="local-build",
        owner_capability="available",
        delegation_reason="LOCAL_BUILD_REQUIRED",
        executor_profile="HR-DEV-01",
        evidence="HR-06 runtime/model neutrality regression",
    )
    assert decision.ok is False
    assert decision.code == odg.ODG102
    executable = odg.evaluate_delegation(
        authority_role="HR-06",
        work_nature="local-execution",
        required_capability="local-file-mutation",
        owner_capability="unavailable",
        delegation_reason="REPOSITORY_FILE_MUTATION_REQUIRES_LOCAL",
        executor_profile="HR-DEV-01",
        evidence="HR-06 bounded local mutation regardless of runtime",
    )
    assert executable.ok is True
    assert executable.code == odg.ODG_OK
