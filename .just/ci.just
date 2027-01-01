# The checks `just ci` runs, each also on its own (`just ci lint`).
# Quiet on success, so `just ci` is its ✓ lines; a failure prints the tool's full output.
import 'shared.just'

set working-directory := '..'

# Run every check
_default: (_step "Running ci: hooks, lint, vulnerabilities, tests") prek lint vuln test && (_done "ci passed")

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
test:
    just _live "Running the Go tests" "go tests passed" go test ./...
    just _live "Running the agent tests" "agent tests passed" uv run --locked --directory agent pytest
