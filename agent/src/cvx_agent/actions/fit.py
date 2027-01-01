"""Fit action: analyze candidate-to-job match and provide career advice."""

from __future__ import annotations

import logging
from typing import Any

from pydantic_ai import Agent

from cvx_agent.config import Settings
from cvx_agent.providers import build_model_settings, resolve_model, run_with_fallback
from cvx_agent.schemas import FitRequest, FitResponse

logger = logging.getLogger(__name__)


def _build_user_prompt(request: FitRequest) -> str:
    parts = [f"<job_posting>\n{request.job_posting}\n</job_posting>"]
    if request.cv_content:
        parts.append(f"<current_cv>\n{request.cv_content}\n</current_cv>")
    if request.context:
        parts.append(f"<additional_context>\n{request.context}\n</additional_context>")
    return "\n\n".join(parts)


def run_fit(request: FitRequest, settings: Settings) -> dict[str, Any]:
    """Execute the `fit` action and return `{"analysis": "..."}`."""
    prompt = _build_user_prompt(request)
    model_settings = build_model_settings(settings)

    def _execute(model_name: str) -> dict[str, Any]:
        model = resolve_model(model_name)
        agent = Agent(
            model=model,
            system_prompt=request.workflow_prompt,
            output_type=str,
        )
        result = agent.run_sync(prompt, model_settings=model_settings)
        logger.debug("fit usage (%s): %s", model_name, result.usage)
        return FitResponse(analysis=result.output).model_dump()

    return run_with_fallback(_execute, settings)
