# cvx

Track job applications in GitHub Issues and Projects and tailor your CV and cover letter from Git—using your existing **AI subscription** or **BYOK** API keys.

## Lifecycle

```mermaid
flowchart LR
  A["cvx add URL<br/>GitHub Issue + Project"] --> B["cvx fit 42<br/>Fit analysis"]
  B --> C["cvx build 42 -b<br/>Tailor on branch"]
  C --> D["cvx apply 42<br/>Commit + git tag + Applied"]
  D --> E["cvx view 42<br/>Open PDF from tag"]
```

Branches isolate in-progress tailoring (`{issue}-{company}-{role}`), and tags archive the exact files you submitted (`{issue}-{company}-{role}-YYYY-MM-DD`).

## AI Sub vs. BYOK

Commands that run inference (`add`, `fit`, `build`) work in either mode:

=== "AI sub"

    Delegates to your installed coding-agent CLI (`claude`, `agy`, or `codex`) under your existing subscription. Edits files directly with tool use and keeps resumable per-issue sessions.

    ```bash
    cvx add https://company.com/job
    cvx fit 42
    cvx build 42 -b
    ```

=== "BYOK"

    Calls Anthropic, Google, or OpenAI APIs directly with your own API key via an embedded `pydantic-ai` runner (`uvx`). Validates CV/letter output against `schema/schema.json` with automatic retry and an optional fallback model.

    ```bash
    cvx add https://company.com/job -m helium
    cvx fit 42 -m sonnet
    cvx build 42 -b -m sonnet
    ```

## Install

=== ":material-language-go: Go"

    ```bash
    go install github.com/xrsl/cvx@latest
    ```

=== ":lucide-package: mise"

    ```bash
    mise use -g github:xrsl/cvx
    ```

Follow [Getting Started](getting-started.md) to configure your repository and run your first application.
