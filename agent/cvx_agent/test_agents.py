"""Offline tests for the CVX agent: pydantic-ai's TestModel stands in for the real model."""
import pytest
from pydantic_ai.models.anthropic import AnthropicModel
from pydantic_ai.models.google import GoogleModel
from pydantic_ai.models.groq import GroqModel
from pydantic_ai.models.openai import OpenAIChatModel
from pydantic_ai.models.test import TestModel

from cvx_agent import agents


@pytest.fixture
def offline(monkeypatch):
    """Answer every model call with schema-valid made-up data."""
    monkeypatch.setattr(agents, "get_model", lambda name: TestModel())


@pytest.fixture
def sample_input():
    return {
        "job_posting": "We are looking for a Senior Software Engineer...",
        "cv": {"name": "John Doe", "email": "john@example.com"},
        "letter": {"sender": {"name": "John Doe", "email": "john@example.com"}},
    }


@pytest.mark.parametrize("missing", [None, "cv", "letter"])
def test_build_returns_cv_and_letter(monkeypatch, sample_input, missing):
    answer = {
        "cv": {"name": "John Doe", "email": "john@example.com"},
        "letter": {
            "sender": {"name": "John Doe", "email": "john@example.com"},
            "recipient": {"name": "Jane", "company": "Acme", "address": "Main St 1"},
            "content": {"salutation": "Dear Jane", "opening": "Hi", "closing": "Bye"},
            "metadata": {"date": "auto"},
        },
    }
    monkeypatch.setattr(agents, "get_model", lambda name: TestModel(custom_output_args=answer))
    if missing:
        sample_input[missing] = None

    result = agents.dispatch({"action": "build", **sample_input})

    assert result["cv"]["name"] == "John Doe"
    assert result["letter"]["recipient"]["company"] == "Acme"


def test_extract_returns_fields(offline):
    result = agents.dispatch({"action": "extract", "job_text": "Engineer at Acme"})
    assert isinstance(result, dict)


def test_advise_returns_analysis(offline):
    result = agents.dispatch({"action": "advise", "job_posting": "Engineer", "context": "Remote"})
    assert result["analysis"]


def test_unknown_action_is_rejected():
    with pytest.raises(ValueError, match="Unknown action"):
        agents.dispatch({"action": "nope"})


@pytest.mark.parametrize(
    ("name", "expected"),
    [
        ("gemini-2.5-flash", GoogleModel),
        ("claude-haiku-4-5-20251001", AnthropicModel),
        ("llama-3.3-70b-versatile", GroqModel),
        ("gpt-4o", OpenAIChatModel),
    ],
)
def test_model_name_picks_provider(monkeypatch, name, expected):
    for key in ("GOOGLE_API_KEY", "ANTHROPIC_API_KEY", "GROQ_API_KEY", "OPENAI_API_KEY"):
        monkeypatch.setenv(key, "test")
    assert isinstance(agents.get_model(name), expected)


def test_falls_back_when_primary_fails(monkeypatch):
    monkeypatch.setattr(agents, "PRIMARY_MODEL", "primary")
    monkeypatch.setattr(agents, "FALLBACK_MODEL", "fallback")

    def action(name):
        if name == "primary":
            raise RuntimeError("down")
        return name

    assert agents.run_with_fallback(action) == "fallback"
