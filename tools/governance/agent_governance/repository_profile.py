#!/usr/bin/env python3
"""Repository/project identity profile (V3-REF R2 / #2687).

The Store boundary takes repository identity as an explicit constructor input and
embeds no the origin project constant.  Production consumers still need *one* place that
answers "which repository/project is this execution bound to?" without each
consumer carrying its own literal.

This module is that single place.  Consumers resolve identity here instead of
carrying their own literal; an execution environment declares it through the
documented environment inputs (or the local checkout's origin remote), and tests
inject their own profile.

Scope discipline (do not widen):
  * This is a *profile*, not a second fact Store and not a policy engine.
  * It resolves identity only -- no lifecycle, no resolver, no admission rules.
  * Legacy read-only CLIs may keep an argparse default; the prohibition is on
    *canonical Store / production consumer* hard-codes.
"""
from __future__ import annotations

import os
import re
import subprocess
from pathlib import Path
from typing import NamedTuple

#: Environment override for the repository full name (``owner/name``).
ENV_REPOSITORY = "HYAGENT_REPOSITORY"
#: Environment override for the native Project (v2) number, when a project uses one.
ENV_PROJECT_NUMBER = "HYAGENT_PROJECT_NUMBER"

#: No repository literal is carried in Core (#116 P2-H3). Identity is resolved from the
#: environment or from the local checkout's ``origin`` remote, and an unresolved identity is an
#: error rather than an implicit fallback to the originating project.
DEFAULT_REPOSITORY: str | None = None
DEFAULT_PROJECT_NUMBER: int | None = None

_REMOTE_RE = re.compile(r"github\.com[:/]+([^/]+)/([^/\s]+?)(?:\.git)?/?$")


def _repository_from_origin(root: Path | None = None) -> str | None:
    """Derive ``owner/name`` from the local checkout's origin remote (project-neutral)."""
    try:
        proc = subprocess.run(
            ["git", "-C", str(root or Path.cwd()), "remote", "get-url", "origin"],
            capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=10)
    except (OSError, subprocess.SubprocessError):
        return None
    if proc.returncode != 0:
        return None
    match = _REMOTE_RE.search(proc.stdout.strip())
    return f"{match.group(1)}/{match.group(2)}" if match else None


def default_repository_or_empty() -> str:
    """CLI default: the declared repository, or ``""`` when nothing declares one."""
    try:
        return repository()
    except (OSError, ValueError, subprocess.SubprocessError):
        return ""


class RepositoryProfile(NamedTuple):
    """Resolved repository + Project identity for one execution."""

    repository: str
    project_number: int

    @property
    def owner(self) -> str:
        return self.repository.split("/", 1)[0]

    @property
    def name(self) -> str:
        return self.repository.split("/", 1)[1]

    @property
    def owner_repo(self) -> tuple[str, str]:
        owner, _, name = self.repository.partition("/")
        return owner, name


def _validate(repository: str) -> str:
    value = str(repository or "").strip()
    if value.count("/") != 1 or any(not part for part in value.split("/")):
        raise ValueError(
            f"repository identity must be 'owner/name': {repository!r}")
    return value


def resolve_profile(*, repository: str | None = None,
                    project_number: int | None = None) -> RepositoryProfile:
    """Resolve the active profile: explicit args > environment > local origin remote.

    Fails closed when no source declares the identity; Core never assumes another project's repo.
    """
    repo = repository
    if repo is None:
        repo = os.environ.get(ENV_REPOSITORY) or _repository_from_origin()
    if not repo:
        raise ValueError(
            "repository identity is not declared: pass repository=..., set "
            f"{ENV_REPOSITORY}, or run inside a checkout with an origin remote")
    number = project_number
    if number is None:
        raw = os.environ.get(ENV_PROJECT_NUMBER)
        number = int(raw) if raw and str(raw).strip().isdigit() else DEFAULT_PROJECT_NUMBER
    return RepositoryProfile(repository=_validate(repo),
                             project_number=int(number) if number is not None else None)


def repository() -> str:
    """Full name of the active repository (``owner/name``)."""
    return resolve_profile().repository


def project_number() -> int:
    """Native Project (v2) number for the active profile."""
    return resolve_profile().project_number


__all__ = [
    "DEFAULT_PROJECT_NUMBER",
    "DEFAULT_REPOSITORY",
    "ENV_PROJECT_NUMBER",
    "ENV_REPOSITORY",
    "RepositoryProfile",
    "project_number",
    "repository",
    "resolve_profile",
]
