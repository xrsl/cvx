"""Shared pytest fixtures for cvx_agent tests."""

from __future__ import annotations

from typing import Any

import pytest
from pydantic_ai.models.test import TestModel

from cvx_agent.actions import build, extract, fit


@pytest.fixture
def patch_models(monkeypatch: pytest.MonkeyPatch):
    """Replace `resolve_model` across all action modules with a factory returning a TestModel."""

    def _apply(model: TestModel) -> None:
        for mod in (build, extract, fit):
            monkeypatch.setattr(mod, "resolve_model", lambda _name, m=model: m)

    return _apply


@pytest.fixture
def sample_build_input() -> dict[str, Any]:
    return {
        "job_posting": "We are looking for a Senior Software Engineer...",
        "cv": {"name": "John Doe", "email": "john@example.com"},
        "letter": {"sender": {"name": "John Doe", "email": "john@example.com"}},
    }
