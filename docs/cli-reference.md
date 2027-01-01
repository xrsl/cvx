# CLI Reference

Generated from Cobra by `scripts/generate-reference.py`. Do not edit help text here.

## `cvx`

```text
cvx automates CV-related workflows with Claude, Gemini or OpenAI models,
through a CLI agent (claude, agy, codex) or an API key.

Manage job applications from the command line - add postings, analyze matches,
tailor your CV and cover letters, and track everything in GitHub Issues.

Usage:
  cvx [flags] [command]

Commands:
  add          Add a job application
  apply        Record an application as submitted: commit, tag, mark Applied
  build        Build tailored CV and cover letter
  completion   Generate shell completion scripts
  doctor       Check system setup for cvx build
  fit          Assess how well your CV fits a job
  init         Initialize cvx configuration
  list         List job applications
  rm           Remove a job application
  version      Print cvx version
  view         View submitted application documents

Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -h, --help              help for cvx
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging

Use "cvx [command] --help" for more information about a command.
```

## `cvx init`

```text
Initialize cvx configuration file (cvx.toml).

Run this once per repository to set up cvx.

Usage:
  cvx init [flags]

Options:
  -h, --help   help for init

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```

## `cvx doctor`

```text
Verify all dependencies and configurations needed for cvx build.

Usage:
  cvx doctor [flags]

Options:
  -h, --help   help for doctor

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```

## `cvx add`

```text
Fetch job posting, extract details with AI, and create a GitHub issue.

Fields are extracted based on schema (GitHub issue template YAML).
Use --body to read job posting from a file instead of fetching URL.
Use --from-json to create issues from exported job CLI JSON.

Two modes (like cvx build):
  1. CLI agent (default): Uses claude/agy/codex CLI tools
  2. API mode (-m flag): Direct API access with specified model

Examples:
  cvx add https://company.com/job                 # CLI agent (default)
  cvx add https://company.com/job -m sonnet       # Claude API
  cvx add https://company.com/job -m helium       # Gemini API
  cvx add https://company.com/job -a agy          # Antigravity CLI agent
  cvx add https://company.com/job -a codex        # Codex CLI agent
  cvx add https://company.com/job --body          # Read from .cvx/body.md
  cvx add https://company.com/job --dry-run       # Extract only
  cvx add --from-json job.json                    # Create issues from job export

Usage:
  cvx add [url] [flags]

Options:
  -b, --body string         Read job posting from file (default: .cvx/body.md)
      --call-api-directly   Deprecated: use -m flag instead
      --dry-run             Extract only, don't create issue
  -f, --from-json string    Create issues from job CLI JSON export
  -h, --help                help for add
  -r, --repo string         GitHub repo (overrides config)
  -s, --schema string       Schema file (overrides config)

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```

## `cvx fit`

```text
Assess how well your CV fits a job and get strategic career advice.

Takes a GitHub issue number or job posting URL and analyzes
how well your CV matches the position.

Two modes (like cvx build):
  1. CLI agent (default): Uses claude/agy/codex CLI tools
  2. API mode (-m flag): Direct API access with specified model

Examples:
  cvx fit 42                       # CLI agent (default)
  cvx fit 42 -m sonnet             # Claude API
  cvx fit 42 -m helium             # Gemini API
  cvx fit 42 -a agy                # Antigravity CLI agent
  cvx fit 42 -a codex              # Codex CLI agent
  cvx fit 42 --post-as-comment     # Post analysis as comment
  cvx fit 42 -c "Focus on backend" # Add context

Usage:
  cvx fit <issue-number-or-url> [flags]

Options:
      --call-api-directly   Deprecated: use -m flag instead
  -c, --context string      Additional context for analysis
  -h, --help                help for fit
      --post-as-comment     Post analysis to GitHub issue as comment

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```

## `cvx build`

```text
Build tailored CV and cover letter for a job posting.

Two build modes:
  1. Interactive CLI (default): Real-time editing with your CLI agent; needs a terminal
  2. API mode (-m flag): Structured output with validation

Examples:
  cvx build                      # Interactive mode (default)
  cvx build 42                   # Interactive for issue #42
  cvx build -c "focus on ML"     # Interactive with context

  cvx build -m sonnet            # Claude API
  cvx build -m helium            # Gemini API
  cvx build -m sol               # OpenAI API

Supported models (short → full name):
  fable  → claude-fable-5-2
  haiku  → claude-haiku-5-5
  opus   → claude-opus-5-6
  sonnet → claude-sonnet-5-6
  carbon → gemini-4-carbon
  neon   → gemini-4-neon
  helium → gemini-helium
  luna   → gpt-6-luna
  sol    → gpt-6.2-sol
  astra  → gpt-6.3-astra


Usage:
  cvx build [issue-number] [flags]

Options:
  -b, --branch           Switch to issue branch (creates if not exists, format: issue_number-company_name-role)
  -c, --context string   Feedback or additional context
  -h, --help             help for build
  -s, --schema string    Schema path (defaults to schema from config)

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```

## `cvx apply`

```text
Record a tailored application as submitted. It does not send anything
to the company; do that yourself.

This command:
1. Commits changes with message "Tailored application for [Company] [Role]"
2. Creates a git tag: <issue>-<company>-<role>-YYYY-MM-DD
3. Pushes the tag to origin
4. Updates GitHub project status to "Applied"

Run it on the issue's branch: every uncommitted change is committed.
Without an issue number, it is inferred from the branch name.

Examples:
  cvx apply            # Infer issue from branch (e.g., 42-acme-corp-...)
  cvx apply 42         # Explicit issue number

Usage:
  cvx apply [issue-number] [flags]

Options:
  -h, --help   help for apply

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```

## `cvx view`

```text
Open submitted CV or cover letter for a job application.

Finds the git tag for the issue and extracts the PDF documents
that were submitted with the application.

By default, opens the combined PDF (CV + letter) if available,
otherwise falls back to CV only.

Shows the PDF in the terminal with tdf if it is installed, otherwise
opens it with the system viewer.

Examples:
  cvx view 42              # Open combined or CV
  cvx view 42 -l           # Open cover letter
  cvx view 42 -c           # Open CV only

Usage:
  cvx view <issue-number> [flags]

Options:
  -c, --cv       Open CV only
  -h, --help     help for view
  -l, --letter   Open cover letter

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```

## `cvx list`

```text
List job application issues from configured GitHub repository.

Examples:
  cvx list
  cvx list --state closed
  cvx list --company google
  cvx list -r owner/repo

Usage:
  cvx list [flags]

Options:
      --apps             List submitted applications (from git tags)
      --company string   Filter by company name
  -h, --help             help for list
      --limit int        Max issues to list (default 50)
  -r, --repo string      GitHub repo (overrides config)
      --state string     Issue state (open|closed|all) (default "open")

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```

## `cvx rm`

```text
Delete a GitHub issue by its number.

Examples:
  cvx rm 123
  cvx rm 123 -r owner/repo

Usage:
  cvx rm <issue-number> [flags]

Options:
  -h, --help          help for rm
  -r, --repo string   GitHub repo (overrides config)

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```

## `cvx completion`

```text
Generate shell completion scripts for cvx.

To load completions:

Bash:
  $ source <(cvx completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ cvx completion bash > /etc/bash_completion.d/cvx
  # macOS:
  $ cvx completion bash > $(brew --prefix)/etc/bash_completion.d/cvx

Zsh:
  # If shell completion is not already enabled in your environment,
  # you will need to enable it. You can execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ cvx completion zsh > "${fpath[1]}/_cvx"

  # You will need to start a new shell for this setup to take effect.

Fish:
  $ cvx completion fish | source

  # To load completions for each session, execute once:
  $ cvx completion fish > ~/.config/fish/completions/cvx.fish

PowerShell:
  PS> cvx completion powershell | Out-String | Invoke-Expression

  # To load completions for every new session, run:
  PS> cvx completion powershell > cvx.ps1
  # and source this file from your PowerShell profile.


Usage:
  cvx completion [bash|zsh|fish|powershell]

Options:
  -h, --help   help for completion

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```

## `cvx version`

```text
Print cvx version

Usage:
  cvx version [flags]

Options:
  -h, --help   help for version

Global Options:
  -a, --agent string      Use CLI agent (claude, agy, codex), optionally with a model (claude:opus)
  -e, --env-file string   Path to .env file (overrides default locations)
  -m, --model string      Use API with specified model (sonnet, helium, etc.)
  -q, --quiet             Suppress non-essential output
  -v, --verbose           Enable debug logging
```
