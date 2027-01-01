"""Model provider routing, request timeouts, retries, and fallback orchestration."""

from __future__ import annotations

import logging
import random
import sys
import time
from collections.abc import Callable
from typing import TextIO

from pydantic_ai.exceptions import (
    ModelAPIError,
    ModelHTTPError,
    UnexpectedModelBehavior,
    UserError,
)
from pydantic_ai.models import Model, infer_model
from pydantic_ai.models.anthropic import AnthropicModel
from pydantic_ai.models.google import GoogleModel
from pydantic_ai.models.openai import OpenAIResponsesModel
from pydantic_ai.settings import ModelSettings

from cvx_agent.config import Settings

logger = logging.getLogger(__name__)

_MAX_RETRY_DELAY_SECONDS = 30.0
_TRANSIENT_HTTP_STATUS_CODES = frozenset({408, 409, 429})
_OPENAI_REASONING_PREFIXES = ("o1", "o3", "o4")


class AgentExecutionError(RuntimeError):
    """Raised when all configured models and retry attempts fail."""


def _is_openai_model(name_lower: str) -> bool:
    if name_lower.startswith(("gpt-", "chatgpt-", "codex-", "ft:")):
        return True
    for prefix in _OPENAI_REASONING_PREFIXES:
        if name_lower == prefix or name_lower.startswith((f"{prefix}-", f"{prefix}.")):
            return True
    return False


def resolve_model(model_name: str) -> Model:
    """Resolve a model identifier to a `pydantic-ai` `Model` instance.

    Accepts explicit `provider:model` strings (delegated to `pydantic_ai.models.infer_model`)
    as well as bare OpenAI, Google Gemini, and Anthropic Claude model names.
    """
    cleaned = model_name.strip()
    if not cleaned:
        raise UserError("Model name must not be empty")

    lower = cleaned.lower()

    # Check OpenAI first: "gpt-5.5-pro" contains "pro", and fine-tuned "ft:gpt-..." contains ":".
    if _is_openai_model(lower):
        return OpenAIResponsesModel(cleaned)

    if ":" in cleaned:
        return infer_model(cleaned)

    if any(token in lower for token in ("gemini", "flash", "pro")):
        return GoogleModel(cleaned)

    if any(token in lower for token in ("claude", "sonnet", "opus", "haiku", "fable")):
        return AnthropicModel(cleaned)

    raise UserError(
        f"Unrecognized model {cleaned!r}: use a known model name (gpt-*, gemini-*, claude-*) "
        "or explicit 'provider:model' syntax."
    )


def build_model_settings(settings: Settings) -> ModelSettings:
    """Build per-request `ModelSettings` with configured timeouts."""
    return ModelSettings(
        timeout=settings.request_timeout,
        request_timeout=settings.request_timeout,
    )


def is_transient_error(error: Exception) -> bool:
    """Return True if retrying or failing over may succeed for `error`."""
    if isinstance(error, ModelHTTPError):
        return error.status_code in _TRANSIENT_HTTP_STATUS_CODES or error.status_code >= 500
    # UnexpectedModelBehavior: malformed output, which another try or model may get right.
    return isinstance(
        error, (ModelAPIError, UnexpectedModelBehavior, TimeoutError, ConnectionError)
    )


def _compute_retry_delay(attempt: int, error: Exception, base_delay: float) -> float:
    """Compute bounded exponential backoff with jitter (honoring Retry-After if present)."""
    headers = getattr(error, "headers", None)
    if isinstance(headers, dict):
        retry_after = headers.get("retry-after") or headers.get("Retry-After")
        if retry_after is not None:
            try:
                parsed = float(retry_after)
                if parsed > 0:
                    return min(_MAX_RETRY_DELAY_SECONDS, parsed)
            except ValueError:
                pass

    jitter = random.uniform(0.8, 1.2)
    delay = base_delay * (2 ** (attempt - 1)) * jitter
    return min(_MAX_RETRY_DELAY_SECONDS, delay)


def run_with_fallback[T](
    action_fn: Callable[[str], T],
    settings: Settings,
    *,
    sleep_fn: Callable[[float], None] = time.sleep,
    notice_stream: TextIO | None = None,
) -> T:
    """Execute `action_fn(model_name)` with retries and optional fallback model."""
    stream = sys.stderr if notice_stream is None else notice_stream
    models = [settings.primary_model]
    if settings.fallback_model and settings.fallback_model != settings.primary_model:
        models.append(settings.fallback_model)

    last_error: Exception | None = None
    last_model = models[0]

    for model_index, model_name in enumerate(models):
        last_model = model_name
        if model_index > 0 and last_error is not None:
            # The Go CLI surfaces stderr lines prefixed with "cvx: " to the user.
            reason = " ".join(str(last_error).split())[:200]
            print(
                f"cvx: {models[0]} failed ({reason}), using {model_name}",
                file=stream,
            )

        for attempt in range(1, settings.max_retries + 1):
            if attempt > 1 and last_error is not None:
                delay = _compute_retry_delay(attempt - 1, last_error, settings.retry_base_delay)
                logger.debug("Retrying %s in %.2fs (attempt %d)", model_name, delay, attempt)
                sleep_fn(delay)

            try:
                return action_fn(model_name)
            except Exception as exc:
                last_error = exc
                logger.warning(
                    "Attempt %d/%d failed for %s: %s",
                    attempt,
                    settings.max_retries,
                    model_name,
                    exc,
                )
                if not is_transient_error(exc):
                    raise AgentExecutionError(f"{model_name} failed: {exc}") from exc

    raise AgentExecutionError(f"{last_model} failed: {last_error}") from last_error
