# Architecture

`cvx` splits responsibilities cleanly across two layers:

- **Go CLI (`cmd/`, `pkg/`):** argument parsing (Cobra), configuration (Viper), Git/GitHub operations (`gh`), HTML scraping (`goquery`), session tracking, and subprocess lifecycle.
- **Embedded Python runner (`agent/`):** BYOK API calls across Anthropic, Google, and OpenAI via [`pydantic-ai`](https://ai.pydantic.dev/) with Pydantic validation, retry and an optional fallback.

```mermaid
flowchart TD
  CLI["cvx (Go CLI)"]
  GH["pkg/gh + pkg/project<br/>gh CLI (REST + GraphQL)"]
  SUB["AI sub path (pkg/ai)<br/>claude / agy / codex CLI"]
  BYOK["BYOK path (cmd/agent.go)<br/>uvx --from ~/.cache/cvx/agent-{hash} cvx-agent"]
  API["Anthropic / Google / OpenAI APIs"]

  CLI --> GH
  CLI --> SUB
  CLI --> BYOK
  BYOK -- "JSON stdin/stdout" --> API
```

## AI Sub Execution Path

Used by default (or with `-a <agent[:model]>`):

1. For `fit` and `build`, `cvx` renders the workflow prompt template (`pkg/workflow`) with `cv.source`, `letter.source`, and `paths.reference`. For `add`, it builds the prompt from the job-ad schema (`pkg/schema`).
2. For `add` and `fit`, `pkg/ai` invokes the selected CLI (`claude`, `agy`, or `codex`) non-interactively and parses JSON output (`result`/`response` and `session_id`/`conversation_id`).
3. For `build`, `cvx` hands terminal stdin/stdout/stderr directly to the CLI agent so it can edit files with tool use.
4. Session IDs are stored in `.cvx/sessions/<issue>.sid` (`fit`) and `.cvx/sessions/<issue>-build.sid` (`build`) so subsequent invocations resume them. Agents cannot resume each other's sessions, so `agy` and `codex` have their own files (`<issue>.codex.sid`). One-off URL `fit` sessions are cleaned up after completion.

## BYOK Execution Path

Triggered whenever `-m <model>` is set:

1. `embed.go` embeds the `agent/` directory into the Go binary (`//go:embed agent`).
2. On first run, `cvx` extracts it to `~/.cache/cvx/agent-<hash>/`, one directory per agent version.
3. `cvx` resolves short model aliases (`pkg/ai.GetModel`) into `CVX_MODEL` and invokes `uvx --from ~/.cache/cvx/agent-<hash> cvx-agent` with the current environment (including loaded `.env` keys).
4. Communication happens over JSON on stdin/stdout using an `action` discriminator:
   - `extract` (`cvx add`): returns a dynamic field map matching the job-ad schema prompt.
   - `fit` (`cvx fit`): returns `{"analysis": "..."}`.
   - `build` (`cvx build`): validates output against the generated Pydantic `Model` and returns `{"cv": {...}, "letter": {...}}`.
5. `agent/cvx_agent/agents.py` routes models by name prefix/family (`OpenAIResponsesModel`, `GoogleModel`, `AnthropicModel`) and makes up to 2 attempts. A wrong model name or a missing key fails at once. It switches to another model only if `CVX_FALLBACK_MODEL` is set, and `cvx` then says so.
6. On `build`, Go strips `nil` values, marshals back to TOML or YAML based on the source extension, prepends the editor schema directive, and runs `tombi format` for TOML files when available.

## Schema Codegen

Before running a BYOK `build`, `cvx` hashes `schema/schema.json` (SHA-256) against `~/.cache/cvx/agent-<hash>/.schema_hash`:

- If unchanged, existing `cvx_agent/models.py` is reused.
- If changed, `cvx` strips leading `#` prefixes from `$defs` keys and `$ref` targets (avoiding recursion bugs in codegen) and runs `uv run datamodel-codegen` inside the cached agent directory to regenerate `pydantic_v2.BaseModel` classes.

## GitHub Integration and Caching

`pkg/gh` and `pkg/project` shell out to the authenticated `gh` CLI rather than managing OAuth tokens directly. During `cvx init`, `cvx` queries GitHub's GraphQL API to discover Project V2 node IDs, field IDs (`Status`/`Application Status`, `Company`, `Deadline`, `AppliedDate`), and single-select option IDs, caching them in `.cvx/cache.yaml` so `add` and `apply` avoid repeated schema lookups.
