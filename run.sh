#!/bin/bash
# Build and run Scriptura Lite TUI (Press project).
# Usage: ./run.sh [file]
set -e
cd "$(dirname "$0")"

export PRESS_RHO_HOME="$PWD/.rho"

# The Go guest source lives in guest/; refresh the sandbox manifest and member
# index so edits to guest/bubbletea.go are always picked up by rho build.
# Keep the Go toolchain directory in $PRESS_RHO_HOME/go/toolchain.
rm -f "$PRESS_RHO_HOME/go/.rho-environment.json" "$PRESS_RHO_HOME/go/bubbletea.go"
rm -rf pressINDEX

rho build

if [ "${1:-}" = "--build-only" ]; then
    exit 0
fi

STORE="$(mktemp -d "${TMPDIR:-/tmp}/scriptura-run.XXXXXX")"
RAW=0
cleanup() {
    if [ "$RAW" = 1 ]; then
        stty sane 2>/dev/null || true
    fi
    rm -rf "$STORE"
}
trap cleanup EXIT

# The stolen Go guest sees $PRESS_RHO_HOME/go as its filesystem preopen.
# Link fs/ to the current directory and root/ to / so the editor can open
# relative paths and absolute paths.
mkdir -p "$STORE/go"
ln -s "$PWD" "$STORE/go/fs"
ln -s / "$STORE/go/root"

ROWS=24
COLS=80
if [ -t 0 ] && command -v stty >/dev/null 2>&1; then
    SIZE="$(stty size 2>/dev/null || true)"
    if [ -n "$SIZE" ]; then
        read -r ROWS COLS <<< "$SIZE"
    fi
fi

FILE="${1:-}"
ABS=""
if [ -n "$FILE" ]; then
    case "$FILE" in
        /*) ABS="$FILE" ;;
        *) ABS="$PWD/$FILE" ;;
    esac
fi
# The guest WASI runtime cannot read directories (readdirent is missing), so
# build a small file manifest for the interactive file browser.
MANIFEST="$STORE/go/.scriptura_files"
: > "$MANIFEST"
emit_manifest() {
    local root="$1" prefix="$2" depth="$3"
    [ -d "$root" ] || return 0
    find "$root" -mindepth 1 -maxdepth "$depth" \
        \( -name .rho -o -name .git -o -name pressINDEX -o -name node_modules \) -prune -o \
        -printf '%y\t%P\n' 2>/dev/null |
    while IFS=$'\t' read -r typ rel; do
        [ -z "$rel" ] && continue
        local dir name disp t
        if [ "${rel#*/}" = "$rel" ]; then dir=""; else dir="${rel%/*}"; fi
        name="${rel##*/}"
        if [ -n "$prefix" ]; then
            if [ -n "$dir" ]; then disp="$prefix/$dir"; else disp="$prefix"; fi
        else
            disp="$dir"
        fi
        case "$typ" in d) t=D ;; *) t=F ;; esac
        printf '%s\t%s\t%s\n' "$disp" "$name" "$t" >> "$MANIFEST"
    done
}
emit_manifest "$PWD" "" 6
emit_manifest "$PWD" "$PWD" 6
if [ -n "$ABS" ]; then
    LAUNCH_DIR="$(dirname "$ABS")"
    if [ -d "$LAUNCH_DIR" ] && [ "$LAUNCH_DIR" != "$PWD" ]; then
        emit_manifest "$LAUNCH_DIR" "$LAUNCH_DIR" 4
    fi
fi

printf '%s %s\n%s\n' "$ROWS" "$COLS" "$ABS" > "$STORE/go/.scriptura_launch"

if [ -t 0 ]; then
    stty raw -echo
    RAW=1
fi

PRESS_RHO_HOME="$STORE" ./scripturalite
