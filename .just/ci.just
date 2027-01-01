# The checks `just ci` runs, each also on its own (`just ci lint`).
# Quiet on success, so `just ci` is its ✓ lines; a failure prints the tool's full output.
import 'shared.just'

set working-directory := '..'

# Run every check
_default: (_step "Running ci: hooks, lint, vulnerabilities, tests") prek lint vuln test && (_done "ci passed")

# What .github/workflows/ci.yml runs: the same checks, with the race detector, coverage and the docs
[doc("Run the checks GitHub Actions runs")]
gh: (_step "Running GitHub ci: hooks, lint, vulnerabilities, tests, docs") prek lint vuln test-race test-agent docs && (_done "GitHub ci passed")

# Lists the files itself, because `prek run --all-files` skips new files not yet in git.
[doc("Run the pre-commit hooks, new files included; they fix what they can")]
prek:
    just _live "Running the pre-commit hooks" "hooks passed" \
        bash -o pipefail -c 'git ls-files -z --cached --others --exclude-standard | prek run --files0-from -'

# Lint every Go file (the pre-commit hook reports only new issues)
lint:
    just _live "Linting the Go code" "go linted" golangci-lint run

# Scan for known vulnerabilities in the Go code
vuln:
    just _live "Scanning for vulnerabilities" "no known vulnerabilities" govulncheck ./...

# Run the Go and agent tests, offline
test: && test-agent
    just _live "Running the Go tests" "go tests passed" go test ./...

# Run the Go tests with the race detector, writing coverage.out
test-race:
    just _live "Running the Go tests with the race detector" "go tests passed" \
        go test -race -timeout=5m -coverprofile=coverage.out -covermode=atomic ./...

# Run the agent tests, offline
test-agent:
    just _live "Running the agent tests" "agent tests passed" uv run --locked --directory agent pytest

# Build the docs; only in `gh`, as it needs the network
docs:
    just _live "Building the docs" "docs built" uvx zensical build --strict
