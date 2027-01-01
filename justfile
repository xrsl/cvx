# Recipes live in .just/<module>.just; the root holds what spans modules, plus aliases.
import '.just/shared.just'

set default-list

# the Go CLI: test, cover, fix
mod go '.just/go.just'
# the Python agent: test, cover, live
mod agent '.just/agent.just'
# the documentation site: serve (bare `just docs`), build
mod docs '.just/docs.just'
# releases: ship, bump, dry-bump
mod release '.just/release.just'
# every check: hooks, lint, vulnerabilities, tests
mod ci '.just/ci.just'

alias prek := ci::prek
alias lint := ci::lint
alias fix := go::fix
alias test-go := go::test
alias test-python := agent::test
alias serve-docs := docs::serve
alias ship := release::ship
alias t := test

# Run all tests (Go + Python), offline
test: go::test agent::test

# Run all tests with coverage reports
test-coverage: go::cover agent::cover

# Build and install the CLI to ~/.local/bin
#
# The cache holds the agent extracted from the previous binary, so it goes too.
[doc("Build and install the CLI to ~/.local/bin")]
build: && (_ok "Installed to ~/.local/bin/cvx")
    rm -rf ~/.cache/cvx/agent*
    mkdir -p ~/.local/bin
    go build -o ~/.local/bin/cvx .

# Clean test and coverage artifacts
clean: && (_ok "Cleaned")
    rm -rf coverage.out coverage.html
    rm -rf agent/htmlcov agent/.coverage agent/.pytest_cache agent/.mypy_cache agent/.ruff_cache
    rm -f agent/test_input.json agent/output.json

# Print the file tree
tree:
    tree -a -L 4 -I ".venv|__pycache__|.git"
