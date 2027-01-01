# The documentation site (zensical.toml, docs/). Pushing to main publishes it
# to https://xrsl.github.io/cvx (.github/workflows/docs.yml).
import 'shared.just'

set working-directory := '..'

[doc("Serve the docs locally")]
_default: serve

# `-` so no running server is not an error; without the `pkill` a second
# `just docs` dies on "Address already in use".
[doc("Serve the docs at localhost:8000, reloading on edits, and open the browser")]
serve:
    -pkill -f "zensical serve"
    uvx zensical serve --open

# Not part of `just ci`: it needs the network.
[doc("Build the docs into site/; any warning, such as a broken link, fails")]
build: && (_ok "built docs under site/")
    uvx zensical build --strict

[doc("Regenerate docs/cli-reference.md from the current Cobra definitions")]
reference: && (_ok "updated docs/cli-reference.md")
    python3 scripts/generate-reference.py
