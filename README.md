[![CI](https://github.com/xrsl/cvx/actions/workflows/ci.yml/badge.svg)](https://github.com/xrsl/cvx/actions/workflows/ci.yml)
[![Docs](https://github.com/xrsl/cvx/actions/workflows/docs.yml/badge.svg)](https://xrsl.github.io/cvx)
[![codecov](https://codecov.io/gh/xrsl/cvx/graph/badge.svg)](https://codecov.io/gh/xrsl/cvx)
[![GitHub release](https://img.shields.io/github/v/release/xrsl/cvx?style=flat&color=blue)](https://github.com/xrsl/cvx/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

# cvx

Track job applications in GitHub Issues/Projects and tailor your CV and cover letter from Git—using your **AI subscription** (`claude`, `agy`, `codex`) or **BYOK** (Anthropic, Google, OpenAI APIs).

## Install

```bash
# Build from source with Go
go install github.com/xrsl/cvx@latest

# Or install a prebuilt binary with mise (no Go required)
mise use -g github:xrsl/cvx
```

Requires `git`, authenticated [`gh`](https://cli.github.com/), and either a coding-agent CLI (`claude`, `agy`, or `codex`) for AI sub mode or [`uv`](https://docs.astral.sh/uv/) + an API key for BYOK.

## Quickstart

```bash
cvx init                            # link repo, GitHub Project, and default CLI
cvx doctor                          # verify setup
cvx add https://company.com/job     # extract posting -> GitHub Issue + Project item
cvx fit 42                          # assess how well your CV fits
cvx build 42 -b                     # tailor CV/letter on issue branch (AI sub)
cvx build 42 -m sonnet              # tailor CV/letter via API (BYOK, schema-validated)
cvx apply 42                        # commit, push a tag, mark "Applied"
cvx view 42                         # open the submitted PDF from its git tag
```

## AI Sub vs. BYOK

| Mode                   | Invocation                                | Auth                                                                | Behavior                                                                                   |
| ---------------------- | ----------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| **AI sub** _(default)_ | `cvx build 42` or `-a claude\|agy\|codex` | Existing CLI login                                                  | Interactive edits, tool use, resumable sessions per issue                                  |
| **BYOK**               | `cvx build 42 -m <model>`                 | `ANTHROPIC_API_KEY`, `GEMINI_API_KEY`, or `OPENAI_API_KEY` (+ `uv`) | Direct API calls via `pydantic-ai`, JSON-Schema-validated output, retry, optional fallback |

## Documentation

Full docs live at [xrsl.github.io/cvx](https://xrsl.github.io/cvx):

- [Getting Started](docs/getting-started.md) — installation, prerequisites, first application
- [CLI Reference](docs/cli-reference.md) — generated `--help` output for every command
- [Configuration](docs/configuration.md) — `cvx.toml`, BYOK model aliases, `.env` lookup, custom prompts
- [Schema](docs/schema.md) — CV and cover letter TOML/YAML structure
- [Architecture](docs/architecture.md) — Go CLI, embedded Python runner, schema codegen

## License

MIT
