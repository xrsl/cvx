# The checks `just ci` runs, each also on its own (`just ci lint`).
# Quiet on success, so `just ci` is its ✓ lines; a failure prints the tool's full output.
import 'shared.just'

set working-directory := '..'

# Run every check
_default: (_step "Running ci: hooks, lint, vulnerabilities, tests") prek lint vuln cov test-agent && (_done "ci passed")

# What .github/workflows/ci.yml runs: the same checks, plus the docs build, which needs the network
[doc("Run the checks GitHub Actions runs")]
gh: (_step "Running GitHub ci: hooks, lint, vulnerabilities, tests, docs") prek lint vuln cov test-agent docs && (_done "GitHub ci passed")

# Lists the files itself, because `prek run --all-files` skips new files not yet in git.
[doc("Run the pre-commit hooks, new files included; they fix what they can")]
prek:
    just _live "Running the pre-commit hooks" "hooks passed" \
        bash -o pipefail -c 'git ls-files -z --cached --others --exclude-standard | prek run --files0-from -'

# Lint Go and Python agent code
lint:
    just _live "Linting the Go code" "go linted" golangci-lint run
    just _live "Linting the agent code" "agent linted" uv run --locked --directory agent ruff check .
    just _live "Checking agent formatting" "agent formatted" uv run --locked --directory agent ruff format --check .
    just _live "Typechecking the agent code" "agent typechecked" uv run --locked --directory agent mypy

# Scan for known vulnerabilities in the Go code
vuln:
    just _live "Scanning for vulnerabilities" "no known vulnerabilities" govulncheck ./...

# Raise the minimum as coverage grows, never lower it.
[doc("Run the Go tests with the race detector, fail below the minimum coverage, update coverage.svg")]
[script]
cov min="21":
    just _live "Running the Go tests (coverage >= {{ min }}%)" "go tests passed" \
        go test -race -timeout=5m -coverprofile=coverage.out -covermode=atomic ./...
    pct="$(go tool cover -func=coverage.out | awk '/^total:/ {print int($NF)}')"
    if (( pct < {{ min }} )); then
        echo "Go coverage is $pct%, below the minimum of {{ min }}%" >&2
        exit 1
    fi
    color="#e05d44"
    if (( pct >= 50 )); then color="#dfb317"; fi
    if (( pct >= 80 )); then color="#4c1"; fi
    cat > coverage.svg <<SVG
    <svg xmlns="http://www.w3.org/2000/svg" width="96" height="20" role="img" aria-label="coverage: $pct%">
      <title>coverage: $pct%</title>
      <clipPath id="r"><rect width="96" height="20" rx="3"/></clipPath>
      <g clip-path="url(#r)"><rect width="61" height="20" fill="#555"/><rect x="61" width="35" height="20" fill="$color"/></g>
      <g fill="#fff" text-anchor="middle" font-family="Verdana,Geneva,DejaVu Sans,sans-serif" font-size="11"><text x="31" y="14">coverage</text><text x="78" y="14">$pct%</text></g>
    </svg>
    SVG

# Run the agent tests, offline
test-agent:
    just _live "Running the agent tests" "agent tests passed" uv run --locked --directory agent pytest

# Build the docs; only in `gh`, as it needs the network
docs:
    just _live "Building the docs" "docs built" uvx zensical build --strict
