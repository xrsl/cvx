## Rules for Claude Code

- Run `just ci` before calling work complete: hooks, Go lint, vulnerability scan, tests.
- `just agent live` calls the real model with the keys in `.env`; every other test is offline.
- Recipes live in `.just/<module>.just`; the root `justfile` holds what spans modules, plus aliases.
- Run `just build` to build and install the cli.
