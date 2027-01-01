"""CLI entry point for `cvx-agent` (JSON stdin/stdout protocol)."""

from __future__ import annotations

import json
import logging
import sys
from collections.abc import Mapping
from typing import TextIO

from dotenv import load_dotenv
from pydantic import ValidationError

from cvx_agent.actions import dispatch
from cvx_agent.config import Settings
from cvx_agent.providers import AgentExecutionError
from cvx_agent.schemas import parse_request

EXIT_OK = 0
EXIT_RUNTIME_ERROR = 1
EXIT_INPUT_ERROR = 2

logger = logging.getLogger(__name__)


def configure_logging(level_name: str, stream: TextIO) -> None:
    """Configure package logging to stderr without touching stdout."""
    level = getattr(logging, level_name.upper(), logging.WARNING)
    pkg_logger = logging.getLogger("cvx_agent")
    pkg_logger.handlers.clear()
    handler = logging.StreamHandler(stream)
    handler.setFormatter(logging.Formatter("%(levelname)s %(name)s: %(message)s"))
    pkg_logger.addHandler(handler)
    pkg_logger.setLevel(level)
    pkg_logger.propagate = False


def run_cli(
    stdin: TextIO | None = None,
    stdout: TextIO | None = None,
    stderr: TextIO | None = None,
    env: Mapping[str, str] | None = None,
) -> int:
    """Read a JSON request from `stdin`, execute it, and write JSON to `stdout`."""
    in_stream = sys.stdin if stdin is None else stdin
    out_stream = sys.stdout if stdout is None else stdout
    err_stream = sys.stderr if stderr is None else stderr

    try:
        settings = Settings.from_env(env)
    except ValueError as exc:
        print(f"Error: invalid configuration: {exc}", file=err_stream)
        return EXIT_INPUT_ERROR

    configure_logging(settings.log_level, err_stream)

    try:
        raw = json.load(in_stream)
        request = parse_request(raw)
    except json.JSONDecodeError as exc:
        print(f"Error: {exc}", file=err_stream)
        return EXIT_INPUT_ERROR
    except (ValidationError, ValueError) as exc:
        print(f"Error: invalid input: {exc}", file=err_stream)
        return EXIT_INPUT_ERROR

    try:
        output = dispatch(request, settings)
    except AgentExecutionError as exc:
        print(f"Error: {exc}", file=err_stream)
        return EXIT_RUNTIME_ERROR
    except Exception as exc:
        logger.debug("Unhandled exception during agent execution", exc_info=True)
        print(f"Error: {exc}", file=err_stream)
        return EXIT_RUNTIME_ERROR

    json.dump(output, out_stream, indent=2)
    out_stream.write("\n")
    return EXIT_OK


def main() -> None:
    """Console script entry point."""
    load_dotenv(override=False)
    sys.exit(run_cli())
