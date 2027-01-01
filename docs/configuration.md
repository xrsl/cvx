# Configuration

## `cvx.toml`

`cvx init` writes `cvx.toml` at your repository root:

```toml
[github]
repo = "owner/repo"
project = "owner/1"

[agent]
default = "claude"

[cv]
source = "src/cv.toml"
output = "out/cv.pdf"
schema = "schema/schema.json"

[letter]
source = "src/letter.toml"
output = "out/letter.pdf"
schema = "schema/schema.json"

[paths]
reference = "reference/"

[schema]
job-ad = ".github/ISSUE_TEMPLATE/job-ad-schema.yaml"
```

### Keys

| Section    | Key         | Purpose                                                         | Default                                     |
| ---------- | ----------- | --------------------------------------------------------------- | ------------------------------------------- |
| `[github]` | `repo`      | Repository (`owner/repo`)                                       | Inferred from git remote                    |
| `[github]` | `project`   | Linked GitHub Project (`owner/number`)                          | —                                           |
| `[agent]`  | `default`   | Default AI sub CLI (`claude`, `agy`, `codex`, or `agent:model`) | `claude`                                    |
| `[cv]`     | `source`    | CV data file (`.toml` or `.yaml`)                               | `src/cv.yaml`                               |
| `[cv]`     | `output`    | Not read yet: `cvx view` looks in `out/`, then `build/`         | `out/cv.pdf`                                |
| `[cv]`     | `schema`    | JSON Schema for BYOK validation                                 | `schema/schema.json`                        |
| `[letter]` | `source`    | Cover letter data file (`.toml` or `.yaml`)                     | `src/letter.yaml`                           |
| `[letter]` | `output`    | Not read yet, as above                                          | `out/letter.pdf`                            |
| `[letter]` | `schema`    | Not read yet: `[cv] schema` covers both files                   | `schema/schema.json`                        |
| `[paths]`  | `reference` | Directory of background notes/guidelines for prompts            | `reference/`                                |
| `[schema]` | `job-ad`    | GitHub issue template YAML driving `cvx add` extraction         | `.github/ISSUE_TEMPLATE/job-ad-schema.yaml` |

Legacy `agent.default = "gemini"` values are automatically mapped to `agy`.

## AI Sub Agents

Supported CLI agents for `agent.default` and `-a`:

| Value    | CLI                                                      |
| -------- | -------------------------------------------------------- |
| `claude` | [Claude Code](https://github.com/anthropics/claude-code) |
| `agy`    | [Antigravity CLI](https://antigravity.google/docs/cli)   |
| `codex`  | [Codex CLI](https://github.com/openai/codex)             |

Append `:model` to pass `--model` through to the CLI (for example, `claude:opus` or `agy:gemini-4-neon-high`).

## BYOK Models

When you pass `-m <model>`, `cvx` resolves short family aliases to the latest API model ID, or passes any unrecognized name straight through to `pydantic-ai`:

| Alias    | Provider  | API Model           | Required Env Var    |
| -------- | --------- | ------------------- | ------------------- |
| `sonnet` | Anthropic | `claude-sonnet-5-6` | `ANTHROPIC_API_KEY` |
| `opus`   | Anthropic | `claude-opus-5-6`   | `ANTHROPIC_API_KEY` |
| `fable`  | Anthropic | `claude-fable-5-2`  | `ANTHROPIC_API_KEY` |
| `haiku`  | Anthropic | `claude-haiku-5-5`  | `ANTHROPIC_API_KEY` |
| `helium` | Google    | `gemini-helium`     | `GEMINI_API_KEY`    |
| `neon`   | Google    | `gemini-4-neon`     | `GEMINI_API_KEY`    |
| `carbon` | Google    | `gemini-4-carbon`   | `GEMINI_API_KEY`    |
| `astra`  | OpenAI    | `gpt-6.3-astra`     | `OPENAI_API_KEY`    |
| `sol`    | OpenAI    | `gpt-6.2-sol`       | `OPENAI_API_KEY`    |
| `luna`   | OpenAI    | `gpt-6-luna`        | `OPENAI_API_KEY`    |

## Environment Variables

| Variable                   | Purpose                                                                                                                       |
| -------------------------- | ----------------------------------------------------------------------------------------------------------------------------- |
| `ANTHROPIC_API_KEY`        | Anthropic API key for BYOK Claude models                                                                                      |
| `GEMINI_API_KEY`           | Google API key for BYOK Gemini models                                                                                         |
| `OPENAI_API_KEY`           | OpenAI API key for BYOK GPT models                                                                                            |
| `CVX_FALLBACK_MODEL`       | BYOK model to switch to, with a notice, when the chosen one is down, rate-limited or returns malformed output (default: none) |
| `CVX_MAX_RETRIES`          | Attempts per BYOK model (default: 2)                                                                                          |
| `CVX_REQUEST_TIMEOUT`      | Seconds before a BYOK request times out (default: 120)                                                                        |
| `CVX_NO_COLOR`, `NO_COLOR` | Disable ANSI colors when non-empty                                                                                            |
| `CVX_DEBUG`                | Print the raw agent output in `cvx fit` when non-empty                                                                        |

### `.env` Lookup Order

`cvx` loads environment files before running any command, with higher-priority sources overriding lower ones:

1. `--env-file` / `-e` flag (highest)
2. `./.env` in the current directory
3. Main repository `.env` when running inside a `git worktree`
4. Nearest `.env` in parent directories
5. `~/.config/cvx/env` (lowest)

Values from 1–4 also replace variables already set in your shell; `~/.config/cvx/env` only fills in missing ones. `CVX_NO_COLOR` and `NO_COLOR` are read before these files, so set them in the shell.

## GitHub Project

When `cvx init` creates a GitHub Project, it configures these fields:

- **Status** (single-select): `To be Applied`, `Applied`, `Interview`, `Offered`, `Accepted`, `Gone`, `Let Go`
- **Company** (text)
- **Deadline** (date; defaults to +7 days when omitted from a posting)
- **AppliedDate** (date; set by `cvx apply`)

Discovered GraphQL IDs are cached in `.cvx/cache.yaml`. In a linked `git worktree`, `cvx` uses the main checkout's `.cvx/`, so all worktrees share it.

## Repository Layout and Workflow Prompts

```text
cvx.toml                 # User configuration
.cvx/
  cache.yaml             # Cached GitHub Project field and status IDs
  workflows/             # Optional prompt overrides (fit.md, build.md)
  sessions/              # Saved AI sub CLI session IDs per issue
  matches/               # Saved cvx fit reports
```

If `.cvx/workflows/fit.md` or `build.md` exists, `cvx` uses it instead of the embedded default prompt (`build.md` only in AI sub mode). The `cvx add` prompt comes from the `[schema] job-ad` template instead. Prompts are Go `text/template` files with these variables:

- `{{.CVYAMLPath}}` — value of `cv.source` (legacy name; works for both `.toml` and `.yaml`)
- `{{.LetterPath}}` — value of `letter.source` (available in `build.md`)
- `{{.ReferencePath}}` — value of `paths.reference`
