# cvx-agent

Embedded BYOK AI runner for the `cvx` CLI, powered by [`pydantic-ai`](https://ai.pydantic.dev/).

## Protocol

`cvx-agent` reads a single JSON request object from `stdin` and writes a JSON response object to `stdout`. Diagnostics go to `stderr`; lines prefixed with `cvx: ` are surfaced as user-facing notices by the Go CLI.

Supported `action` values:

- `build` (default): tailors a CV and cover letter to a job posting, validated against an optional JSON schema (`output_schema`) or the built-in `Model`.
- `extract`: extracts structured job-posting fields according to `schema_prompt`.
- `fit`: analyzes CV-to-job fit and returns `{"analysis": "..."}`.

## Environment variables

| Variable              | Default         | Description                                                            |
| --------------------- | --------------- | ---------------------------------------------------------------------- |
| `CVX_MODEL`           | `gemini-helium` | Primary model name or `provider:model` identifier                      |
| `CVX_FALLBACK_MODEL`  | unset           | Optional fallback model used on transient failures or malformed output |
| `CVX_MAX_RETRIES`     | `2`             | Attempts per model on transient errors or malformed output             |
| `CVX_REQUEST_TIMEOUT` | `120`           | Per-request timeout in seconds                                         |
| `CVX_LOG_LEVEL`       | `WARNING`       | Python log level (`DEBUG`, `INFO`, `WARNING`, `ERROR`)                 |

## Development

```bash
just agent test       # Offline unit & CLI tests
just agent lint       # Ruff lint + format check
just agent typecheck  # Mypy strict type check
just agent live       # Live tests calling real models (uses keys in .env)
```
