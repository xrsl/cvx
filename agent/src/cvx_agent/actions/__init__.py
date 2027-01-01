"""Action dispatcher routing typed requests to their handlers."""

from __future__ import annotations

from typing import Any

from cvx_agent.actions.build import run_build
from cvx_agent.actions.extract import run_extract
from cvx_agent.actions.fit import run_fit
from cvx_agent.config import Settings
from cvx_agent.schemas import BuildRequest, ExtractRequest, FitRequest, parse_request


def dispatch(
    request: BuildRequest | ExtractRequest | FitRequest | dict[str, Any],
    settings: Settings | None = None,
) -> dict[str, Any]:
    """Validate (if raw dict) and execute the requested agent action."""
    parsed = parse_request(request) if isinstance(request, dict) else request
    cfg = Settings.from_env() if settings is None else settings

    if isinstance(parsed, BuildRequest):
        return run_build(parsed, cfg)
    if isinstance(parsed, ExtractRequest):
        return run_extract(parsed, cfg)
    if isinstance(parsed, FitRequest):
        return run_fit(parsed, cfg)

    raise ValueError(f"Unsupported request type: {type(parsed).__name__}")
