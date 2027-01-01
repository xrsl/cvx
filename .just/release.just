# Version bumping and shipping, as in modex and mpcli. The root aliases only `ship`.
import 'shared.just'

set working-directory := '..'
set default-list

[doc("Show what a version bump (default minor) would change, writing nothing")]
dry-bump type="minor":
    uvx bump-my-version bump {{ type }} --dry-run --verbose --allow-dirty

[doc("Bump the version, then commit and tag it; no push")]
bump type:
    uvx bump-my-version bump {{ type }} --verbose

# Everything here has to hold *before* `bump`, which commits and tags: a check after it
# would leave both to undo by hand.
[doc("Fail unless on a clean, up-to-date main with a non-empty [Unreleased] section")]
[script]
_ship-guard:
    branch="$(git rev-parse --abbrev-ref HEAD)"
    [[ "$branch" == "main" ]] || { echo "ship from main only (on '$branch')" >&2; exit 1; }
    if [[ -n "$(git status --porcelain)" ]]; then
        echo "working tree is not clean:" >&2
        git status --short >&2
        exit 1
    fi
    git fetch --quiet --tags origin main
    git merge-base --is-ancestor FETCH_HEAD HEAD || { echo "main is behind origin: pull first" >&2; exit 1; }
    # A version set by hand would ship one version too far.
    current="$(sed -n 's/^current_version = "\(.*\)"$/\1/p' .bumpversion.toml)"
    latest="$(git describe --tags --abbrev=0 --match 'v[0-9]*')"
    [[ "v$current" == "$latest" ]] || { echo ".bumpversion.toml says $current but the latest release tag is $latest" >&2; exit 1; }
    awk '/^## \[Unreleased\]/{on=1; next} /^## /{on=0} on && NF {found=1} END {exit !found}' CHANGELOG.md \
        || { echo "CHANGELOG.md's [Unreleased] section is empty" >&2; exit 1; }

[doc("Release from a clean main: bump patch|minor|major, commit, tag and push")]
ship type: _ship-guard (bump type) && (_ok "released and shipped new version")
    git push --atomic --follow-tags origin main
