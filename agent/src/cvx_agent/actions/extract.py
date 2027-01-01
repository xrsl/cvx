"""Extract action: pull structured fields from a job posting."""

from __future__ import annotations

import logging
from typing import Any

from pydantic_ai import Agent, PromptedOutput, StructuredDict

from cvx_agent.config import Settings
from cvx_agent.providers import build_model_settings, resolve_model, run_with_fallback
from cvx_agent.schemas import ExtractRequest

logger = logging.getLogger(__name__)


def _build_user_prompt(request: ExtractRequest) -> str:
    return f"<job_url>{request.url}</job_url>\n\n<job_posting>\n{request.job_text}\n</job_posting>"


def run_extract(request: ExtractRequest, settings: Settings) -> dict[str, Any]:
    """Execute the `extract` action and return extracted job fields."""
    prompt = _build_user_prompt(request)
    model_settings = build_model_settings(settings)
    # PromptedOutput: as a tool or native schema, an open object dict makes Claude return {}.
    output_type = PromptedOutput(StructuredDict({"type": "object"}))

    def _execute(model_name: str) -> dict[str, Any]:
        model = resolve_model(model_name)
        agent = Agent(
            model=model,
            system_prompt=request.schema_prompt,
            output_type=output_type,
        )
        result = agent.run_sync(prompt, model_settings=model_settings)
        logger.debug("extract usage (%s): %s", model_name, result.usage)
        return dict(result.output)

    return run_with_fallback(_execute, settings)
