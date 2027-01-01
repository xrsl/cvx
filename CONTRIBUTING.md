# Contributing

## Dev Environment

1. Run `mise install` to get the tools, or install them yourself: Go 1.27.5 or newer, [`just`](https://just.systems/) 1.60 or newer, [`uv`](https://docs.astral.sh/uv/), [`prek`](https://prek.j178.dev/), `golangci-lint` 2.16 or newer and `govulncheck`.
2. Run `just build` to build and install the cli.
3. Run `just ci` to run every check: hooks, lint, vulnerability scan and tests.
4. After changing help text, run `just docs reference`; `just docs` previews the site.

## Pull Requests

- Keep changes focused and atomic
- Ensure all tests pass
- Follow existing code style

## Releasing

From a clean, up-to-date `main`, run `just ship patch|minor|major`. It heads the `[Unreleased]` section of `CHANGELOG.md` with the new version, commits, tags and pushes; GitHub Actions then publishes the release with that section as its notes. `just release dry-bump` shows what would change.

## Understanding Claude Code Usage

Search and find the session that started with "fix one".

```
grep -l "fix one" ~/.claude/projects/**/*.jsonl
grep -l "fix one" ~/.claude/projects/**/*.jsonl | xargs -n 1 basename -s .jsonl
```

Then see session usage using [`ccusage`](https://ccusage.com/) with [`bunx`](https://bun.com/docs/installation#package-managers)

```
bunx ccusage session --id agent-a45e0e7
```

To list your most recent Claude Code session IDs and limit the output to the first N results (newest first), use this command:

```
ls -t ~/.claude/projects/**/*.jsonl | head -n 5 | xargs -n 1 basename -s .jsonl
```

# To run the checks of ci.yml locally

```
just ci::gh
```

It is `just ci` plus the docs build. Both fail if Go coverage drops below the minimum in `.just/ci.just`, and update the `coverage.svg` badge.
