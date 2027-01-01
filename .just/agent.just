# The Python agent.
import 'shared.just'

set default-list
set working-directory := '../agent'

# Run the offline tests; a stand-in model answers, so no keys and no cost
[positional-arguments]
test *args: && (_ok "agent tests passed")
    uv run --locked pytest "$@"

# Lint and check formatting with ruff
lint: && (_ok "agent linted")
    uv run --locked ruff check .
    uv run --locked ruff format --check .

# Format and auto-fix lint issues with ruff
fix: && (_ok "agent formatted")
    uv run --locked ruff check --fix .
    uv run --locked ruff format .

# Strict static type checking with mypy
typecheck: && (_ok "agent typechecked")
    uv run --locked mypy

# Run all offline agent checks (lint, typecheck, tests)
check: lint typecheck test

# Run the tests that call the real model with the keys in .env; costs money
live: && (_ok "live agent tests passed")
    uv run --locked pytest -v -m live

# Write agent/htmlcov from the offline tests
cover: && (_ok "agent coverage: agent/htmlcov/index.html")
    uv run --locked --with pytest-cov pytest --cov=cvx_agent --cov-report=html
