"""Generate docs/cli-reference.md from a compiled cvx executable."""

import os
import pathlib
import subprocess
import sys
import tempfile

COMMANDS = [
    "",
    # setup
    "init",
    "doctor",
    # one application, start to finish
    "add",
    "fit",
    "build",
    "apply",
    "view",
    # all applications
    "list",
    "rm",
    # the tool itself
    "completion",
    "version",
]


def render(binary: pathlib.Path) -> str:
    env = {**os.environ, "CVX_NO_COLOR": "1"}
    parts = [
        "# CLI Reference",
        "Generated from Cobra by `scripts/generate-reference.py`. Do not edit help text here.",
    ]
    for command in COMMANDS:
        args = [str(binary), *command.split(), "--help"]
        help_text = subprocess.check_output(args, text=True, env=env)
        help_text = "\n".join(line.rstrip() for line in help_text.splitlines()).strip()
        heading = f"cvx {command}".strip()
        parts.append(f"## `{heading}`\n\n```text\n{help_text}\n```")
    return "\n\n".join(parts) + "\n"


def main() -> None:
    if len(sys.argv) > 1:
        binary = pathlib.Path(sys.argv[1]).resolve()
        content = render(binary)
    else:
        with tempfile.TemporaryDirectory() as tmpdir:
            binary = pathlib.Path(tmpdir) / "cvx"
            subprocess.check_call(["go", "build", "-buildvcs=false", "-o", str(binary), "."])
            content = render(binary)

    pathlib.Path("docs/cli-reference.md").write_text(content)


if __name__ == "__main__":
    main()
