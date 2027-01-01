# Changelog

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Releases up to v0.5.0 are described on the [releases page](https://github.com/xrsl/cvx/releases).

## [Unreleased]

## v0.6.0

### Added

- **`cvx build`** replaces `cvx tailor`: interactive with a CLI agent, or through a provider's API with `-m`.
- **`cvx apply`** records an application as submitted: it commits, pushes a tag and marks it "Applied"; **`cvx doctor`** checks the setup.
- **OpenAI models**: `-m astra`, `sol` or `luna`, with `OPENAI_API_KEY`.
- **Codex CLI** as an agent: `-a codex`, or `default = "codex"` in `cvx.toml`.
- `-m` also takes `provider:model` names, such as `anthropic:claude-sonnet-5-6`.
- `CVX_MAX_RETRIES` (default 2 attempts per model) and `CVX_REQUEST_TIMEOUT` (default 120 seconds) for `-m` calls.

### Changed

- **`cvx fit` replaces `cvx advise`**, which is gone. Rename a custom `.cvx/workflows/advise.md` to `fit.md`; saved reports and sessions keep working.
- **Antigravity CLI (`agy`) replaces Gemini CLI.** `default = "gemini"` in `cvx.toml` now means `agy`. Saved Gemini sessions cannot be resumed; delete their files in `.cvx/sessions/`.
- **Short model names no longer carry a version** and follow the latest model: `sonnet`, `opus`, `fable`, `haiku`, `helium`, `neon`, `carbon`, `astra`, `sol`, `luna`. The old ones (`sonnet-4`, `flash-2-5`, …) are gone; full API names still work.
- **`cvx view`** shows the PDF in the terminal when `tdf` is installed, otherwise in the system viewer.
- **No silent fallback to Gemini.** A failed `-m` call ends in an error, at once for a wrong model name or a missing key. Set `CVX_FALLBACK_MODEL` to switch models instead, also when the model returns malformed output; `cvx` then says so.
- `CVX_DEBUG` replaces `DEBUG`, which other tools also read; `NO_COLOR` now works like `CVX_NO_COLOR`.
- Sessions are kept per agent, so switching agents starts a new one and switching back resumes the old.
- In a linked `git worktree`, `cvx` uses the main checkout's `.cvx/`, so project status, sessions, reports and custom prompts work there.
- API mode needs Python 3.15.3 or newer, which `uv` fetches if missing; building needs Go 1.27.5.
- `cvx build -m` checks the result directly against your `schema/schema.json`, and warns when it cannot use that schema and falls back to the built-in one.

### Removed

- **Groq**, along with `qwen3-32b`, `gpt-oss-120b` and `GROQ_API_KEY`.

### Fixed

- `cvx add` and `cvx fit` accept the same short model names as `cvx build`.
- `-a claude:<model>` and `default = "claude:<model>"` (or `agy:`, `codex:`) pass the model to the CLI agent.
- `cvx build` ignored `-a`, and ran Claude without letting you answer. Without a terminal it now stops and points to `-m`.
- `cvx doctor` reports "Setup OK" with only a CLI agent, and fails if there is neither an agent nor an API key.
- `cvx build` lost Claude sessions when the folder's path contained a dot or an underscore.
- `cvx init` crashed when no agent CLI was installed.
- `cvx add -m` with a Claude model returned no fields.
- An upgraded `cvx` kept running the previous version's cached agent.
- `cvx view` failed because it opened PDFs with `agy`, which no longer opens files.
