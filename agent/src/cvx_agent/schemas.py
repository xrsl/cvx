"""Typed IPC request/response schemas and JSON Schema utilities."""

from __future__ import annotations

import copy
from typing import Annotated, Any, Literal

from pydantic import BaseModel, ConfigDict, Field, TypeAdapter

DEFAULT_EXTRACT_PROMPT = "Extract job posting information as JSON."
DEFAULT_FIT_PROMPT = "Analyze the job-CV match and provide strategic career advice."


class BuildRequest(BaseModel):
    """Input payload for tailoring a CV and cover letter."""

    model_config = ConfigDict(extra="ignore")

    action: Literal["build"] = "build"
    job_posting: str = Field(min_length=1)
    cv: dict[str, Any] | None = None
    letter: dict[str, Any] | None = None
    output_schema: dict[str, Any] | None = None


class ExtractRequest(BaseModel):
    """Input payload for extracting structured fields from a job posting."""

    model_config = ConfigDict(extra="ignore")

    action: Literal["extract"]
    job_text: str = Field(min_length=1)
    url: str = "N/A"
    schema_prompt: str = DEFAULT_EXTRACT_PROMPT


class FitRequest(BaseModel):
    """Input payload for analyzing CV-to-job fit."""

    model_config = ConfigDict(extra="ignore")

    action: Literal["fit"]
    job_posting: str = Field(min_length=1)
    cv_content: str | None = None
    workflow_prompt: str = DEFAULT_FIT_PROMPT
    context: str | None = None


class FitResponse(BaseModel):
    """Output payload for fit analysis."""

    analysis: str


AgentRequest = Annotated[
    BuildRequest | ExtractRequest | FitRequest,
    Field(discriminator="action"),
]

_REQUEST_ADAPTER: TypeAdapter[AgentRequest] = TypeAdapter(AgentRequest)
_KNOWN_ACTIONS = frozenset({"build", "extract", "fit"})


def parse_request(raw: Any) -> BuildRequest | ExtractRequest | FitRequest:
    """Validate an incoming JSON payload into a typed action request.

    Callers omitting `action` default to `"build"` for backward compatibility.
    """
    if not isinstance(raw, dict):
        raise ValueError(f"Input JSON must be an object, got {type(raw).__name__}")

    payload = dict(raw)
    action = payload.get("action")
    if action is None:
        payload["action"] = "build"
    elif not isinstance(action, str) or action not in _KNOWN_ACTIONS:
        raise ValueError(f"Unknown action: {action!r}")

    return _REQUEST_ADAPTER.validate_python(payload)


def clean_json_schema(schema: dict[str, Any]) -> dict[str, Any]:
    """Return a copy of `schema` with CUE-style `#` prefixes removed from `$defs` and `$ref`."""
    cleaned: dict[str, Any] = copy.deepcopy(schema)
    defs = cleaned.get("$defs")
    if isinstance(defs, dict):
        cleaned["$defs"] = {
            (key.removeprefix("#") if isinstance(key, str) else key): value
            for key, value in defs.items()
        }
    _strip_ref_hashes(cleaned)
    return cleaned


def allow_null_for_optional(schema: dict[str, Any]) -> None:
    """Let optional properties be null, in place: models answer null for a field they leave out."""
    for key, child in schema.items():
        if key in ("properties", "patternProperties", "$defs", "definitions"):
            children = list(child.values()) if isinstance(child, dict) else []
        elif key in ("enum", "const", "default", "examples"):
            continue
        else:
            children = child if isinstance(child, list) else [child]
        for sub in children:
            if isinstance(sub, dict):
                allow_null_for_optional(sub)

    properties = schema.get("properties")
    if isinstance(properties, dict):
        required = schema.get("required", [])
        for name, sub in properties.items():
            if name not in required and isinstance(sub, dict):
                properties[name] = {"anyOf": [sub, {"type": "null"}]}


def _strip_ref_hashes(node: Any) -> None:
    if isinstance(node, dict):
        ref = node.get("$ref")
        if isinstance(ref, str):
            node["$ref"] = ref.replace("#/$defs/#", "#/$defs/")
        for child in node.values():
            _strip_ref_hashes(child)
    elif isinstance(node, list):
        for item in node:
            _strip_ref_hashes(item)
