"""
Unified AI agent for cvx operations.
Supports build, extract, and fit actions using pydantic-ai.
"""
import os
import sys
import json
import time
from typing import Any
from pydantic import BaseModel
from dotenv import load_dotenv

from pydantic_ai import Agent, PromptedOutput, StructuredDict
from pydantic_ai.exceptions import ModelAPIError, ModelHTTPError, UserError
from pydantic_ai.models.google import GoogleModel
from pydantic_ai.models.openai import OpenAIResponsesModel
from pydantic_ai.models.anthropic import AnthropicModel

load_dotenv()

# ------------------------
# Configuration
# ------------------------
PRIMARY_MODEL = os.getenv("CVX_MODEL", "gemini-helium")
FALLBACK_MODEL = os.getenv("CVX_FALLBACK_MODEL")  # unset: no other provider gets the CV


# ------------------------
# Dynamic output models
# ------------------------
class ExtractedJob(BaseModel):
    """Dynamic job extraction output - fields vary by schema."""
    model_config = {"extra": "allow"}


class FitOutput(BaseModel):
    """Career advice output."""
    analysis: str


# ------------------------
# Agent helper
# ------------------------
def get_model(model_name: str):
    """
    Return a pydantic-ai model for a given model name.
    Supports Google, Anthropic and OpenAI.
    """
    model_name_lower = model_name.lower()

    # Check for OpenAI models first: "gpt-5.5-pro" would match Gemini's "pro"
    # Responses API: the newer GPT models need it for tool calls (structured output)
    if model_name_lower.startswith("gpt-"):
        return OpenAIResponsesModel(model_name)

    # Check for Gemini models
    if any(x in model_name_lower for x in ["gemini", "flash", "pro"]):
        return GoogleModel(model_name)

    # Check for Claude models
    if any(x in model_name_lower for x in ["claude", "sonnet", "opus", "haiku"]):
        return AnthropicModel(model_name)

    # Default to OpenAI
    return OpenAIResponsesModel(model_name)


def is_temporary(error: Exception) -> bool:
    """Whether asking again may help; a wrong model name or a missing or refused key stays wrong."""
    if isinstance(error, ModelHTTPError):
        return error.status_code in (408, 409, 429) or error.status_code >= 500
    return not isinstance(error, UserError)


def run_with_fallback(action_fn, max_retries: int = 2) -> Any:
    """Run an action with the chosen model, and with CVX_FALLBACK_MODEL only if that is set."""
    models = [PRIMARY_MODEL]
    if FALLBACK_MODEL and FALLBACK_MODEL != PRIMARY_MODEL:
        models.append(FALLBACK_MODEL)

    for i, model_name in enumerate(models):
        if i > 0:
            # cvx shows the lines that start with "cvx: "
            reason = " ".join(str(error).split())[:200]
            print(f"cvx: {models[0]} failed ({reason}), using {model_name}", file=sys.stderr)
        for attempt in range(max_retries):
            if attempt > 0 and isinstance(error, ModelAPIError):
                time.sleep(2)
            try:
                return action_fn(model_name)
            except Exception as e:
                error = e
                print(f"Attempt {attempt+1} failed with {model_name}: {e}", file=sys.stderr)
                if not is_temporary(e):
                    raise RuntimeError(f"{model_name} failed: {e}") from e

    raise RuntimeError(f"{model_name} failed: {error}") from error


# ------------------------
# Build action
# ------------------------
def build_cv_and_letter(input_data: dict) -> dict:
    """
    Build tailored CV and letter.

    input_data: dict with keys:
      - job_posting
      - cv (current cv data)
      - letter (current letter data)

    returns: dict with cv and letter
    """
    # Import Model here to avoid circular imports and allow dynamic regeneration
    from cvx_agent.models import Model

    def do_build(model_name: str) -> dict:
        model = get_model(model_name)
        agent = Agent(
            model=model,
            system_prompt="""You are a structured CV and letter generator.
Input is a JSON object containing:
  - job_posting
  - current cv
  - current letter
Return ONLY JSON conforming to the Pydantic Model 'Model'.
Do not include extra text or explanations."""
        )

        prompt = (
            "Here is the structured input JSON:\n"
            f"{json.dumps(input_data, indent=2)}\n\n"
            "Produce valid JSON output matching the Pydantic Model 'Model'."
        )

        result = agent.run_sync(user_prompt=prompt, output_type=Model)
        return result.output.model_dump(exclude_none=False)

    return run_with_fallback(do_build)


# ------------------------
# Extract action (for add command)
# ------------------------
def extract_job(input_data: dict) -> dict:
    """
    Extract job posting fields.

    input_data: dict with keys:
      - job_text: the job posting content
      - url: the job posting URL
      - schema_prompt: the extraction prompt with field definitions

    returns: dict with extracted fields
    """
    def do_extract(model_name: str) -> dict:
        model = get_model(model_name)
        agent = Agent(
            model=model,
            system_prompt=input_data.get("schema_prompt", "Extract job posting information as JSON.")
        )

        user_prompt = f"Job URL: {input_data.get('url', 'N/A')}\n\nJob posting:\n{input_data.get('job_text', '')}"

        # Prompted: as a tool or native schema, an open dict makes Claude return {}
        result = agent.run_sync(user_prompt=user_prompt, output_type=PromptedOutput(StructuredDict({"type": "object"})))
        return result.output

    return run_with_fallback(do_extract)


# ------------------------
# Fit action
# ------------------------
def fit_job_match(input_data: dict) -> dict:
    """
    Analyze job-CV match and provide advice.

    input_data: dict with keys:
      - job_posting: the job posting content
      - cv_content: the current CV content
      - workflow_prompt: the fit workflow prompt
      - context: optional additional context

    returns: dict with analysis
    """
    def do_fit(model_name: str) -> dict:
        model = get_model(model_name)
        agent = Agent(
            model=model,
            system_prompt=input_data.get("workflow_prompt", "Analyze the job-CV match and provide strategic career advice.")
        )

        user_parts = [f"## Job Posting\n{input_data.get('job_posting', '')}"]
        if input_data.get("cv_content"):
            user_parts.append(f"## Current CV\n{input_data.get('cv_content', '')}")
        if input_data.get("context"):
            user_parts.append(f"## Additional Context\n{input_data.get('context', '')}")

        user_prompt = "\n\n".join(user_parts)

        result = agent.run_sync(user_prompt=user_prompt, output_type=str)
        return {"analysis": result.output}

    return run_with_fallback(do_fit)


# ------------------------
# Main dispatcher
# ------------------------
def dispatch(input_data: dict) -> dict:
    """
    Dispatch to the appropriate action based on input.

    input_data must contain an "action" field:
      - "build": build CV and letter
      - "extract": extract job posting fields
      - "fit": analyze job match
    """
    action = input_data.get("action", "build")

    if action == "build":
        return build_cv_and_letter(input_data)
    elif action == "extract":
        return extract_job(input_data)
    elif action == "fit":
        return fit_job_match(input_data)
    else:
        raise ValueError(f"Unknown action: {action}")
