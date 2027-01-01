"""Tests for IPC request validation and JSON Schema cleaning."""

from __future__ import annotations

import pytest
from pydantic import ValidationError

from cvx_agent.schemas import (
    BuildRequest,
    ExtractRequest,
    FitRequest,
    clean_json_schema,
    parse_request,
)


def test_parse_request_defaults_to_build() -> None:
    req = parse_request({"job_posting": "Senior Go Engineer"})
    assert isinstance(req, BuildRequest)
    assert req.action == "build"
    assert req.cv is None
    assert req.letter is None


def test_parse_request_handles_extract_and_fit() -> None:
    extract_req = parse_request({"action": "extract", "job_text": "Hiring Python dev"})
    assert isinstance(extract_req, ExtractRequest)
    assert extract_req.url == "N/A"

    fit_req = parse_request({"action": "fit", "job_posting": "Role", "context": "Remote"})
    assert isinstance(fit_req, FitRequest)
    assert fit_req.context == "Remote"


@pytest.mark.parametrize("raw", [[], "hello", 42, None])
def test_parse_request_rejects_non_object(raw: object) -> None:
    with pytest.raises(ValueError, match="must be an object"):
        parse_request(raw)


def test_parse_request_rejects_unknown_action() -> None:
    with pytest.raises(ValueError, match="Unknown action"):
        parse_request({"action": "nope"})


def test_parse_request_rejects_missing_required_fields() -> None:
    with pytest.raises(ValidationError):
        parse_request({"action": "extract"})

    with pytest.raises(ValidationError):
        parse_request({"action": "fit", "job_posting": ""})


def test_clean_json_schema_strips_hash_prefixes_without_mutating_input() -> None:
    original = {
        "type": "object",
        "properties": {
            "cv": {"$ref": "#/$defs/#CV"},
            "items": [{"$ref": "#/$defs/#Entry"}],
        },
        "$defs": {
            "#CV": {"type": "object"},
            "#Entry": {"type": "object"},
        },
    }

    cleaned = clean_json_schema(original)

    assert cleaned["$defs"] == {"CV": {"type": "object"}, "Entry": {"type": "object"}}
    assert cleaned["properties"]["cv"]["$ref"] == "#/$defs/CV"
    assert cleaned["properties"]["items"][0]["$ref"] == "#/$defs/Entry"
    # Original input remains untouched.
    assert "#CV" in original["$defs"]
