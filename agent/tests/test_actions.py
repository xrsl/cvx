"""Offline tests for build, extract, and fit actions."""

from __future__ import annotations

from typing import Any

import pytest
from pydantic_ai.models.test import TestModel

from cvx_agent.actions import dispatch
from cvx_agent.config import Settings
from cvx_agent.providers import AgentExecutionError

DEFAULT_SETTINGS = Settings(primary_model="gemini-helium", max_retries=1)


@pytest.mark.parametrize("missing", [None, "cv", "letter"])
def test_build_returns_cv_and_letter(
    patch_models: Any,
    sample_build_input: dict[str, Any],
    missing: str | None,
) -> None:
    answer = {
        "cv": {"name": "John Doe", "email": "john@example.com"},
        "letter": {
            "sender": {"name": "John Doe", "email": "john@example.com"},
            "recipient": {"name": "Jane", "company": "Acme", "address": "Main St 1"},
            "content": {"salutation": "Dear Jane", "opening": "Hi", "closing": "Bye"},
            "metadata": {"date": "auto"},
        },
    }
    patch_models(TestModel(custom_output_args=answer))
    if missing:
        sample_build_input[missing] = None

    result = dispatch({"action": "build", **sample_build_input}, DEFAULT_SETTINGS)

    assert result["cv"]["name"] == "John Doe"
    assert result["letter"]["recipient"]["company"] == "Acme"


def test_build_validates_against_custom_json_schema(
    patch_models: Any,
    sample_build_input: dict[str, Any],
) -> None:
    custom_schema = {
        "type": "object",
        "properties": {
            "cv": {"$ref": "#/$defs/#CustomCV"},
            "letter": {"type": "object", "properties": {"greeting": {"type": "string"}}},
        },
        "required": ["cv", "letter"],
        "$defs": {
            "#CustomCV": {
                "type": "object",
                "properties": {"full_name": {"type": "string"}},
                "required": ["full_name"],
            }
        },
    }
    answer = {"cv": {"full_name": "Ada Lovelace"}, "letter": {"greeting": "Hello"}}
    patch_models(TestModel(custom_output_args=answer))

    result = dispatch(
        {"action": "build", **sample_build_input, "output_schema": custom_schema},
        DEFAULT_SETTINGS,
    )

    assert result == answer


def test_build_accepts_null_for_optional_fields_only(
    patch_models: Any,
    sample_build_input: dict[str, Any],
) -> None:
    schema = {
        "type": "object",
        "properties": {"cv": {"$ref": "#/$defs/#CV"}, "letter": {"type": "object"}},
        "required": ["cv", "letter"],
        "$defs": {
            "#CV": {
                "type": "object",
                "properties": {"name": {"type": "string"}, "phone": {"type": "string"}},
                "required": ["name"],
            }
        },
    }
    request = {"action": "build", **sample_build_input, "output_schema": schema}

    answer = {"cv": {"name": "Ada", "phone": None}, "letter": {}}
    patch_models(TestModel(custom_output_args=answer))
    assert dispatch(request, DEFAULT_SETTINGS) == answer

    patch_models(TestModel(custom_output_args={"cv": {"name": None}, "letter": {}}))
    with pytest.raises(AgentExecutionError):
        dispatch(request, DEFAULT_SETTINGS)


def test_build_falls_back_to_default_model_for_recursive_schema(
    capsys: pytest.CaptureFixture[str],
    patch_models: Any,
    sample_build_input: dict[str, Any],
) -> None:
    recursive_schema = {
        "type": "object",
        "properties": {"node": {"$ref": "#/$defs/Node"}},
        "$defs": {
            "Node": {
                "type": "object",
                "properties": {"child": {"$ref": "#/$defs/Node"}},
            }
        },
    }
    answer = {
        "cv": {"name": "Grace Hopper", "email": "grace@example.com"},
        "letter": {
            "sender": {"name": "Grace Hopper", "email": "grace@example.com"},
            "recipient": {"name": "HR", "company": "Navy", "address": "DC"},
            "content": {"salutation": "Dear HR", "opening": "Hi", "closing": "Best"},
            "metadata": {"date": "auto"},
        },
    }
    patch_models(TestModel(custom_output_args=answer))

    result = dispatch(
        {"action": "build", **sample_build_input, "output_schema": recursive_schema},
        DEFAULT_SETTINGS,
    )
    assert result["cv"]["name"] == "Grace Hopper"
    assert "cvx: project schema not usable" in capsys.readouterr().err


def test_extract_returns_fields(patch_models: Any) -> None:
    patch_models(TestModel(custom_output_text='{"title": "Engineer"}'))
    result = dispatch(
        {"action": "extract", "job_text": "Engineer at Acme", "url": "https://acme.example"},
        DEFAULT_SETTINGS,
    )
    assert result == {"title": "Engineer"}


def test_fit_returns_analysis(patch_models: Any) -> None:
    patch_models(TestModel(custom_output_text="Strong match on backend systems."))
    result = dispatch(
        {
            "action": "fit",
            "job_posting": "Backend Engineer",
            "cv_content": "5 years Go/Python",
            "context": "Remote",
        },
        DEFAULT_SETTINGS,
    )
    assert result == {"analysis": "Strong match on backend systems."}
