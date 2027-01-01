# Settings and helpers every justfile here imports (`import`, not `mod`, so they land in
# each file's own scope). Importing files must not repeat these settings.

set minimum-version := "1.60.0"
set quiet

# What a `[script]` recipe runs under: strict bash, so none repeats it.
set script-interpreter := ['bash', '-euo', 'pipefail']

# ── helpers ── all to stderr, so stdout stays clean. Same look as modex.

[doc("Print a green ✓ and MSG in grey; attach as `&& (_ok \"…\")`, which runs only on success")]
_ok msg:
    printf '\033[32m✓\033[0m \033[2m%s\033[0m\n' {{ quote(msg) }} >&2

[doc("Print ✓ MSG in bold green: the line that closes a recipe of many steps")]
_done msg:
    printf '\033[1;32m✓ %s\033[0m\n' {{ quote(msg) }} >&2

[doc("Print a cyan ◎ and MSG: something starting that takes a while")]
_step msg:
    printf '\033[36m◎\033[0m %s\n' {{ quote(msg) }} >&2

# CMD runs from the repo root, in the background with no stdin. Without a terminal (CI, a
# pipe) there is no animation, so logs carry no carriage returns.
[doc("Run CMD under a spinner labelled MSG, then say DONE and how long it took; CMD's output only on failure")]
[positional-arguments]
[script]
_live msg done +cmd:
    msg="$1" done="$2"; shift 2
    log="$(mktemp)"
    trap 'rm -f "$log"' EXIT
    start=$SECONDS
    rc=0
    if [[ -t 2 && -z "${CI:-}" ]]; then
        "$@" >"$log" 2>&1 &
        pid=$!
        trap 'kill "$pid" 2>/dev/null; printf "\r\033[K" >&2; exit 130' INT TERM
        frames=(     )  # U+EE06–EE0B: Fira Code's spinner, in every Nerd Font
        i=0
        while kill -0 "$pid" 2>/dev/null; do
            printf '\r\033[1;32m%s\033[0m \033[2m%s %ds\033[0m\033[K' "${frames[i % ${#frames[@]}]}" "$msg" $((SECONDS - start)) >&2
            i=$((i + 1))
            sleep 0.15
        done
        printf '\r\033[K' >&2
        wait "$pid" || rc=$?
    else
        printf '\033[36m◎\033[0m %s\n' "$msg" >&2
        "$@" >"$log" 2>&1 || rc=$?
    fi
    took=$((SECONDS - start))
    if [[ $rc -ne 0 ]]; then
        cat "$log" >&2
        printf '\033[31m✗\033[0m %s \033[2m· failed after %ds\033[0m\n' "$msg" "$took" >&2
        exit "$rc"
    fi
    printf '\033[32m✓\033[0m \033[2m%s in %ds\033[0m\n' "$done" "$took" >&2
