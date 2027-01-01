package main

import "embed"

// Globs, because naming a directory skips files that start with "_", such as __init__.py.
//
//go:embed agent/pyproject.toml agent/uv.lock agent/README.md
//go:embed agent/src/cvx_agent/*.py agent/src/cvx_agent/py.typed agent/src/cvx_agent/actions/*.py
var AgentFS embed.FS
