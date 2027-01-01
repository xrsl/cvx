"""Offline tests for the CVX agent: pydantic-ai's TestModel stands in for the real model."""
import pytest
from pydantic_ai.exceptions import ModelHTTPError, UserError
from pydantic_ai.models.anthropic import AnthropicModel
from pydantic_ai.models.google import GoogleModel
from pydantic_ai.models.openai import OpenAIResponsesModel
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


def test_extract_returns_fields(monkeypatch):
    answer = TestModel(custom_output_text='{"title": "Engineer"}')
    monkeypatch.setattr(agents, "get_model", lambda name: answer)
    result = agents.dispatch({"action": "extract", "job_text": "Engineer at Acme"})
    assert result == {"title": "Engineer"}


def test_fit_returns_analysis(offline):
    result = agents.dispatch({"action": "fit", "job_posting": "Engineer", "context": "Remote"})
    assert result["analysis"]


def test_unknown_action_is_rejected():
    with pytest.raises(ValueError, match="Unknown action"):
        agents.dispatch({"action": "nope"})


@pytest.mark.parametrize(
    ("name", "expected"),
    [
        ("gemini-helium", GoogleModel),
        ("claude-haiku-5-5", AnthropicModel),
        ("gemini-4-neon", GoogleModel),
        ("gpt-6.2-sol", OpenAIResponsesModel),
        ("gpt-5.5-pro", OpenAIResponsesModel),
    ],
)
def test_model_name_picks_provider(monkeypatch, name, expected):
    for key in ("GOOGLE_API_KEY", "ANTHROPIC_API_KEY", "OPENAI_API_KEY"):
        monkeypatch.setenv(key, "test")
    assert isinstance(agents.get_model(name), expected)


@pytest.fixture
def run(monkeypatch):
    """Run an action whose primary model fails with `error`; return the result and the models asked."""
    monkeypatch.setattr(agents.time, "sleep", lambda seconds: None)

    def _run(error, fallback):
        monkeypatch.setattr(agents, "PRIMARY_MODEL", "primary")
        monkeypatch.setattr(agents, "FALLBACK_MODEL", fallback)
        asked = []

        def action(name):
            asked.append(name)
            if name == "primary":
                raise error
            return name

        try:
            return agents.run_with_fallback(action), asked
        except RuntimeError as e:
            return str(e), asked

    return _run


def test_uses_the_fallback_only_when_set(run, capsys):
    overloaded = ModelHTTPError(529, "primary")

    result, asked = run(overloaded, None)
    assert result.startswith("primary failed: ") and asked == ["primary"] * 2
    assert "cvx: " not in capsys.readouterr().err

    assert run(overloaded, "fallback") == ("fallback", ["primary", "primary", "fallback"])
    assert "cvx: primary failed (" in capsys.readouterr().err


@pytest.mark.parametrize("error", [ModelHTTPError(404, "primary"), ModelHTTPError(401, "primary"), UserError("no key")])
def test_a_lasting_error_fails_at_once(run, error):
    result, asked = run(error, "fallback")
    assert result.startswith("primary failed: ") and asked == ["primary"]
