"""Tests for the stdin/stdout CLI boundary."""

from __future__ import annotations

import io
import json
import subprocess
import sys
from pathlib import Path
from typing import Any

import pytest
from pydantic_ai.models.test import TestModel

from cvx_agent.cli import EXIT_INPUT_ERROR, EXIT_OK, EXIT_RUNTIME_ERROR, run_cli
from cvx_agent.providers import AgentExecutionError

AGENT_DIR = Path(__file__).resolve().parent.parent


def test_cli_succeeds_and_writes_json_stdout(patch_models: Any) -> None:
    patch_models(TestModel(custom_output_text="Great fit."))
    stdin = io.StringIO(json.dumps({"action": "fit", "job_posting": "Engineer"}))
    stdout = io.StringIO()
    stderr = io.StringIO()

    code = run_cli(stdin=stdin, stdout=stdout, stderr=stderr, env={})

    assert code == EXIT_OK
    assert json.loads(stdout.getvalue()) == {"analysis": "Great fit."}
    assert stderr.getvalue() == ""


def test_cli_malformed_json_returns_input_error() -> None:
    stdin = io.StringIO("{ not json")
    stdout = io.StringIO()
    stderr = io.StringIO()

    code = run_cli(stdin=stdin, stdout=stdout, stderr=stderr, env={})

    assert code == EXIT_INPUT_ERROR
    assert stdout.getvalue() == ""
    assert stderr.getvalue().startswith("Error: Expecting property name")


def test_cli_validation_error_returns_input_error() -> None:
    stdin = io.StringIO(json.dumps({"action": "extract"}))
    stdout = io.StringIO()
    stderr = io.StringIO()

    code = run_cli(stdin=stdin, stdout=stdout, stderr=stderr, env={})

    assert code == EXIT_INPUT_ERROR
    assert "invalid input" in stderr.getvalue()


def test_cli_invalid_config_returns_input_error() -> None:
    stdin = io.StringIO(json.dumps({"action": "fit", "job_posting": "Engineer"}))
    stdout = io.StringIO()
    stderr = io.StringIO()

    code = run_cli(stdin=stdin, stdout=stdout, stderr=stderr, env={"CVX_MAX_RETRIES": "0"})

    assert code == EXIT_INPUT_ERROR
    assert "invalid configuration" in stderr.getvalue()


def test_cli_provider_failure_returns_runtime_error(monkeypatch: pytest.MonkeyPatch) -> None:
    def boom(_req: Any, _settings: Any) -> dict[str, Any]:
        raise AgentExecutionError("primary failed: 503")

    monkeypatch.setattr("cvx_agent.cli.dispatch", boom)
    stdin = io.StringIO(json.dumps({"action": "fit", "job_posting": "Engineer"}))
    stdout = io.StringIO()
    stderr = io.StringIO()

    code = run_cli(stdin=stdin, stdout=stdout, stderr=stderr, env={})

    assert code == EXIT_RUNTIME_ERROR
    assert stdout.getvalue() == ""
    assert "primary failed: 503" in stderr.getvalue()


def test_module_entrypoint_rejects_malformed_json() -> None:
    proc = subprocess.run(
        [sys.executable, "-m", "cvx_agent"],
        input="{ this is not valid json",
        capture_output=True,
        text=True,
        cwd=AGENT_DIR,
        check=False,
    )

    assert proc.returncode == EXIT_INPUT_ERROR
    assert proc.stderr.startswith("Error: Expecting property name"), proc.stderr
