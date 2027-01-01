"""Tests for runtime Settings loading."""

from __future__ import annotations

import pytest

from cvx_agent.config import (
    DEFAULT_LOG_LEVEL,
    DEFAULT_MAX_RETRIES,
    DEFAULT_MODEL,
    DEFAULT_REQUEST_TIMEOUT,
    Settings,
)


def test_defaults_when_env_empty() -> None:
    settings = Settings.from_env({})
    assert settings.primary_model == DEFAULT_MODEL
    assert settings.fallback_model is None
    assert settings.max_retries == DEFAULT_MAX_RETRIES
    assert settings.request_timeout == DEFAULT_REQUEST_TIMEOUT
    assert settings.log_level == DEFAULT_LOG_LEVEL


def test_reads_custom_env_values() -> None:
    settings = Settings.from_env(
        {
            "CVX_MODEL": "  claude-sonnet-5-6  ",
            "CVX_FALLBACK_MODEL": " gemini-helium ",
            "CVX_MAX_RETRIES": "4",
            "CVX_REQUEST_TIMEOUT": "45.5",
            "CVX_LOG_LEVEL": "debug",
        }
    )
    assert settings.primary_model == "claude-sonnet-5-6"
    assert settings.fallback_model == "gemini-helium"
    assert settings.max_retries == 4
    assert settings.request_timeout == 45.5
    assert settings.log_level == "DEBUG"


def test_blank_fallback_is_treated_as_unset() -> None:
    settings = Settings.from_env({"CVX_FALLBACK_MODEL": "   "})
    assert settings.fallback_model is None


@pytest.mark.parametrize(
    ("env", "match"),
    [
        ({"CVX_MAX_RETRIES": "0"}, "CVX_MAX_RETRIES must be >= 1"),
        ({"CVX_MAX_RETRIES": "abc"}, "CVX_MAX_RETRIES must be an integer"),
        ({"CVX_REQUEST_TIMEOUT": "0"}, "CVX_REQUEST_TIMEOUT must be > 0"),
        ({"CVX_REQUEST_TIMEOUT": "-5"}, "CVX_REQUEST_TIMEOUT must be > 0"),
        ({"CVX_REQUEST_TIMEOUT": "nope"}, "CVX_REQUEST_TIMEOUT must be a number"),
    ],
)
def test_invalid_numeric_env_raises(env: dict[str, str], match: str) -> None:
    with pytest.raises(ValueError, match=match):
        Settings.from_env(env)
