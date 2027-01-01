# Getting Started

## Requirements

**Core:**

- `git` and [GitHub CLI](https://cli.github.com/) (`gh`), authenticated (`gh auth status`)
- [Go](https://go.dev/dl/) 1.21+ (only if installing via `go install`; downloads the required Go 1.27.5+ toolchain automatically) — or [mise](https://mise.jdx.dev/) for prebuilt binaries

**Inference** (choose one or both):

=== "AI sub"

    Install and sign in to one of:

    - [Claude Code](https://github.com/anthropics/claude-code) (`claude`)
    - [Antigravity CLI](https://antigravity.google/docs/cli) (`agy`)
    - [Codex CLI](https://github.com/openai/codex) (`codex`)

=== "BYOK"

    - [uv](https://docs.astral.sh/uv/) (fetches Python 3.15.3+ automatically)
    - One API key in your environment or `.env`: `ANTHROPIC_API_KEY`, `GEMINI_API_KEY`, or `OPENAI_API_KEY`

**Optional:**

- A PDF renderer in your CV repository (for example, [Typst](https://typst.app/) or LaTeX) — `cvx` edits structured data files and opens built PDFs from `out/` or `build/`
- [tdf](https://github.com/itsjunetime/tdf) to view PDFs in the terminal (falls back to `open` / `xdg-open`)
- [tombi](https://tombi-toml.github.io/tombi/) to auto-format TOML written by BYOK builds

## Install

=== ":material-language-go: Go"

    Builds and installs from source (Go 1.21+ downloads the required toolchain automatically):

    ```bash
    go install github.com/xrsl/cvx@latest
    ```

=== ":lucide-package: mise"

    Downloads a prebuilt binary from [GitHub Releases](https://github.com/xrsl/cvx/releases) (no Go toolchain required):

    ```bash
    mise use -g github:xrsl/cvx
    ```

## Initialize a Repository

Run the setup wizard inside your CV repository:

```bash
cvx init
```

The wizard writes `cvx.toml` and walks through:

1. GitHub repository (`owner/repo`, inferred from `origin`)
2. Default AI sub CLI (`claude`, `agy`, or `codex`)
3. CV source path (e.g. `src/cv.toml` or `src/cv.yaml`)
4. Cover letter source path (e.g. `src/letter.toml` or `src/letter.yaml`)
5. Reference directory (background notes, achievements, guidelines)
6. Job ad extraction schema path
7. GitHub Project (create new or link an existing project number)

!!! tip "Verify your setup"

    Run `cvx doctor` after `cvx init` to check `cvx.toml`, source files, `gh` project access, `uv`, your configured CLI agent, `tdf`, and API keys.

## Your First Application

### 1. Capture a job posting

```bash
cvx add https://company.com/careers/software-engineer
```

`cvx` fetches the page, extracts structured fields, opens a GitHub Issue (say `#42`), and adds it to your GitHub Project with status `To be Applied`.

For JS-rendered or login-walled postings, paste the text into `.cvx/body.md` and pass `--body`; for JSON exports, use `cvx add --from-json jobs.json`.

### 2. Evaluate the match

```bash
cvx fit 42
```

Saves a strengths/gaps analysis under `.cvx/matches/42.md`. Pass `--post-as-comment` to attach it to the issue, or `-c "your follow-up"` in AI sub mode to continue the saved session.

### 3. Tailor CV and cover letter

Create or switch to the issue branch (`-b`) and build:

=== "AI sub"

    ```bash
    cvx build 42 -b
    cvx build -c "tighten the summary to two lines"   # resume session on current branch
    ```

=== "BYOK"

    ```bash
    cvx build 42 -b -m sonnet
    ```

On an issue branch (`42-<company>-<role>`), you can omit the issue number for `build` and `apply`. Render your PDFs using your repository's build step (for example, `just render` with Typst).

### 4. Record the application

Once you have sent the application yourself, on the issue's branch:

```bash
cvx apply 42
```

Stages and commits your changes, creates and pushes the tag `42-<company>-<role>-YYYY-MM-DD`, and updates the GitHub Project item to `Applied` with today's date.

### 5. Reopen later

```bash
cvx view 42
```

Extracts the PDF from the git tag and opens it in `tdf` or your system viewer (`-c` for CV only, `-l` for cover letter). Run `cvx list` for open deadlines or `cvx list --apps` for submitted applications.
