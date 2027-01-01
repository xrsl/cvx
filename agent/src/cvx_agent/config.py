"""Runtime configuration loaded from environment variables."""

from __future__ import annotations

import os
from collections.abc import Mapping
from dataclasses import dataclass

DEFAULT_MODEL = "gemini-helium"
DEFAULT_MAX_RETRIES = 2
DEFAULT_RETRY_BASE_DELAY = 1.0
DEFAULT_REQUEST_TIMEOUT = 120.0
DEFAULT_LOG_LEVEL = "WARNING"


def _parse_positive_int(raw: str | None, default: int, name: str) -> int:
    if raw is None or not raw.strip():
        return default
    try:
        value = int(raw)
    except ValueError as exc:
        raise ValueError(f"{name} must be an integer, got {raw!r}") from exc
    if value < 1:
        raise ValueError(f"{name} must be >= 1, got {value}")
    return value


def _parse_positive_float(raw: str | None, default: float, name: str) -> float:
    if raw is None or not raw.strip():
        return default
    try:
        value = float(raw)
    except ValueError as exc:
        raise ValueError(f"{name} must be a number, got {raw!r}") from exc
    if value <= 0:
        raise ValueError(f"{name} must be > 0, got {value}")
    return value


@dataclass(frozen=True, slots=True)
class Settings:
    """Configuration for a single agent invocation."""

    primary_model: str = DEFAULT_MODEL
    fallback_model: str | None = None
    max_retries: int = DEFAULT_MAX_RETRIES
    retry_base_delay: float = DEFAULT_RETRY_BASE_DELAY
    request_timeout: float = DEFAULT_REQUEST_TIMEOUT
    log_level: str = DEFAULT_LOG_LEVEL

    @classmethod
    def from_env(cls, env: Mapping[str, str] | None = None) -> Settings:
        """Build settings from `env` (defaults to `os.environ`) at call time."""
        source = os.environ if env is None else env
        primary = (source.get("CVX_MODEL") or DEFAULT_MODEL).strip() or DEFAULT_MODEL
        raw_fallback = source.get("CVX_FALLBACK_MODEL")
        fallback = raw_fallback.strip() if raw_fallback and raw_fallback.strip() else None
        max_retries = _parse_positive_int(
            source.get("CVX_MAX_RETRIES"), DEFAULT_MAX_RETRIES, "CVX_MAX_RETRIES"
        )
        timeout = _parse_positive_float(
            source.get("CVX_REQUEST_TIMEOUT"), DEFAULT_REQUEST_TIMEOUT, "CVX_REQUEST_TIMEOUT"
        )
        log_level = (source.get("CVX_LOG_LEVEL") or DEFAULT_LOG_LEVEL).strip().upper()
        return cls(
            primary_model=primary,
            fallback_model=fallback,
            max_retries=max_retries,
            request_timeout=timeout,
            log_level=log_level or DEFAULT_LOG_LEVEL,
        )
