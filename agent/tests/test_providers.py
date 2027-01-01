"""Tests for model resolution, transient error classification, retries, and fallback."""

from __future__ import annotations

import io

import pytest
from pydantic_ai.exceptions import (
    ModelAPIError,
    ModelHTTPError,
    UnexpectedModelBehavior,
    UserError,
)
from pydantic_ai.models.anthropic import AnthropicModel
from pydantic_ai.models.google import GoogleModel
from pydantic_ai.models.openai import OpenAIResponsesModel

from cvx_agent.config import Settings
from cvx_agent.providers import (
    AgentExecutionError,
    is_transient_error,
    resolve_model,
    run_with_fallback,
)


@pytest.mark.parametrize(
    ("name", "expected"),
    [
        ("gemini-helium", GoogleModel),
        ("gemini-4-neon", GoogleModel),
        ("claude-haiku-5-5", AnthropicModel),
        ("claude-fable-5-2", AnthropicModel),
        ("gpt-6.2-sol", OpenAIResponsesModel),
        ("gpt-5.5-pro", OpenAIResponsesModel),
        ("o3-pro", OpenAIResponsesModel),
        ("o4-mini", OpenAIResponsesModel),
        ("codex-mini-latest", OpenAIResponsesModel),
        ("ft:gpt-6-luna:acme::abc123", OpenAIResponsesModel),
        ("openai-responses:gpt-6.2-sol", OpenAIResponsesModel),
        ("anthropic:claude-sonnet-5-6", AnthropicModel),
    ],
)
def test_resolve_model_picks_provider(
    monkeypatch: pytest.MonkeyPatch, name: str, expected: type
) -> None:
    for key in ("GOOGLE_API_KEY", "ANTHROPIC_API_KEY", "OPENAI_API_KEY"):
        monkeypatch.setenv(key, "test")
    assert isinstance(resolve_model(name), expected)


@pytest.mark.parametrize("bad_name", ["", "   ", "unknown-model-xyz"])
def test_resolve_model_rejects_unknown_or_empty(bad_name: str) -> None:
    with pytest.raises(UserError):
        resolve_model(bad_name)


@pytest.mark.parametrize(
    ("error", "expected"),
    [
        (ModelHTTPError(408, "m"), True),
        (ModelHTTPError(409, "m"), True),
        (ModelHTTPError(429, "m"), True),
        (ModelHTTPError(500, "m"), True),
        (ModelHTTPError(529, "m"), True),
        (ModelHTTPError(400, "m"), False),
        (ModelHTTPError(401, "m"), False),
        (ModelHTTPError(404, "m"), False),
        (ModelAPIError("m", "connection reset"), True),
        (TimeoutError("timed out"), True),
        (ConnectionError("dropped"), True),
        (UnexpectedModelBehavior("malformed output"), True),
        (UserError("missing key"), False),
        (ValueError("bug"), False),
    ],
)
def test_is_transient_error(error: Exception, expected: bool) -> None:
    assert is_transient_error(error) is expected


def _run_scenario(
    error: Exception,
    fallback: str | None,
    *,
    max_retries: int = 2,
) -> tuple[str, list[str], list[float], str]:
    settings = Settings(
        primary_model="primary",
        fallback_model=fallback,
        max_retries=max_retries,
        retry_base_delay=0.5,
    )
    asked: list[str] = []
    delays: list[float] = []
    notices = io.StringIO()

    def action(name: str) -> str:
        asked.append(name)
        if name == "primary":
            raise error
        return name

    try:
        result = run_with_fallback(
            action,
            settings,
            sleep_fn=delays.append,
            notice_stream=notices,
        )
    except AgentExecutionError as exc:
        result = str(exc)

    return result, asked, delays, notices.getvalue()


@pytest.mark.parametrize(
    "error",
    [ModelHTTPError(529, "primary"), UnexpectedModelBehavior("malformed output")],
)
def test_uses_fallback_only_when_set(error: Exception) -> None:
    result, asked, delays, notice = _run_scenario(error, None)
    assert result.startswith("primary failed: ")
    assert asked == ["primary", "primary"]
    assert len(delays) == 1
    assert "cvx: " not in notice

    result, asked, delays, notice = _run_scenario(error, "fallback")
    assert result == "fallback"
    assert asked == ["primary", "primary", "fallback"]
    assert len(delays) == 1
    assert notice.startswith("cvx: primary failed (")
    assert "using fallback" in notice


@pytest.mark.parametrize(
    "error",
    [
        ModelHTTPError(404, "primary"),
        ModelHTTPError(401, "primary"),
        UserError("no key"),
        KeyError("bug"),
    ],
)
def test_permanent_error_fails_at_once(error: Exception) -> None:
    result, asked, delays, notice = _run_scenario(error, "fallback")
    assert result.startswith("primary failed: ")
    assert asked == ["primary"]
    assert delays == []
    assert notice == ""


def test_same_primary_and_fallback_not_duplicated() -> None:
    settings = Settings(primary_model="primary", fallback_model="primary", max_retries=1)
    asked: list[str] = []

    def fail(name: str) -> str:
        asked.append(name)
        raise ModelHTTPError(503, name)

    with pytest.raises(AgentExecutionError):
        run_with_fallback(fail, settings, sleep_fn=lambda _: None, notice_stream=io.StringIO())

    assert asked == ["primary"]
