"""Live integration tests for the `cvx-agent` CLI entry point.

Tests marked `live` call the real model with the keys in `.env`; `just agent live` runs them.
"""

from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path

import pytest

AGENT_DIR = Path(__file__).resolve().parent.parent


@pytest.mark.live
def test_agent_stdin_stdout() -> None:
    """Test that the agent reads a build request from stdin and writes CV + letter JSON."""
    input_data = {
        "action": "build",
        "job_posting": "We are hiring a Python developer with 5+ years of experience.",
        "cv": {
            "name": "Alice Smith",
            "email": "alice@example.com",
            "phone": "+1234567890",
            "experience": [
                {
                    "company": "Previous Corp",
                    "position": "Python Developer",
                    "start_date": "2018-01",
                    "end_date": "2023-12",
                    "highlights": ["Built REST APIs", "Optimized database queries"],
                }
            ],
            "skills": [
                {"group": "Programming", "items": ["Python", "Go", "JavaScript"]},
            ],
        },
        "letter": {
            "sender": {
                "name": "Alice Smith",
                "email": "alice@example.com",
                "phone": "+1234567890",
            },
            "recipient": {
                "name": "HR Manager",
                "company": "Target Company",
                "address": "123 Market St",
            },
            "content": {
                "salutation": "Dear HR Manager",
                "opening": "I am excited to apply for the Python Developer position.",
                "closing": "Best regards",
            },
            "metadata": {"date": "auto"},
        },
    }

    proc = subprocess.run(
        [sys.executable, "-m", "cvx_agent"],
        input=json.dumps(input_data),
        capture_output=True,
        text=True,
        cwd=AGENT_DIR,
        check=False,
    )

    assert proc.returncode == 0, f"Agent failed with stderr: {proc.stderr}"

    output = json.loads(proc.stdout)
    assert isinstance(output.get("cv"), dict)
    assert "name" in output["cv"]
    assert isinstance(output.get("letter"), dict)
    assert "sender" in output["letter"]
    assert "recipient" in output["letter"]
    assert "content" in output["letter"]


@pytest.mark.live
def test_agent_with_minimal_input() -> None:
    """Test that the agent handles minimal build input gracefully."""
    minimal_input = {
        "action": "build",
        "job_posting": "Test position",
        "cv": {"name": "Test"},
        "letter": {
            "sender": {"name": "Test", "email": "test@example.com"},
            "recipient": {"name": "HR", "company": "Co", "address": "1 Main St"},
            "content": {"salutation": "Dear", "opening": "Hi", "closing": "Bye"},
            "metadata": {"date": "auto"},
        },
    }

    proc = subprocess.run(
        [sys.executable, "-m", "cvx_agent"],
        input=json.dumps(minimal_input),
        capture_output=True,
        text=True,
        cwd=AGENT_DIR,
        check=False,
    )

    assert proc.returncode == 0, f"Agent failed: {proc.stderr}"
    output = json.loads(proc.stdout)
    assert "cv" in output
    assert "letter" in output
