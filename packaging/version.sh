#!/bin/bash
# Print the package version. Uses $VERSION when set, the exact git tag when
# available, or a development version based on the commit hash.
set -e

if [ -n "${VERSION:-}" ]; then
    v="$VERSION"
else
    cd "$(dirname "$0")/.."
    if tag="$(git describe --tags --exact-match 2>/dev/null)"; then
        v="$tag"
    else
        sha="$(git rev-parse --short HEAD 2>/dev/null || echo local)"
        v="0.0.0.g$sha"
    fi
fi

v="${v#v}"
if [ -z "$v" ]; then
    v="0.0.0"
fi
printf '%s\n' "$v"
