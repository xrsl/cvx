# The Python agent.
import 'shared.just'

set default-list
set working-directory := '../agent'

# Run the offline tests; a stand-in model answers, so no keys and no cost
[positional-arguments]
test *args: && (_ok "agent tests passed")
    uv run --locked pytest "$@"

# Run the tests that call the real model with the keys in .env; costs money
live: && (_ok "live agent tests passed")
    uv run --locked pytest -v -m live

# Write agent/htmlcov from the offline tests
cover: && (_ok "agent coverage: agent/htmlcov/index.html")
    uv run --locked --with pytest-cov pytest --cov=cvx_agent --cov-report=html
