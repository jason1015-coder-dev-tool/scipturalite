#!/bin/bash
# Build a .deb package for Scriptura Lite.
# Usage: packaging/build-deb.sh [binary] [output-dir]
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${1:-$ROOT/press}"
OUT="${2:-$ROOT/dist}"
VERSION="${VERSION:-$(bash "$ROOT/packaging/version.sh")}"

if [ ! -f "$BIN" ]; then
    echo "error: binary not found: $BIN" >&2
    exit 1
fi
if ! command -v dpkg-deb >/dev/null 2>&1; then
    echo "error: dpkg-deb is required" >&2
    exit 1
fi

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
STAGE="$WORK/scriptura-lite_${VERSION}_amd64"

mkdir -p "$STAGE/DEBIAN" \
    "$STAGE/usr/bin" \
    "$STAGE/usr/lib/scriptura-lite" \
    "$STAGE/usr/share/doc/scriptura-lite"

install -m 755 "$BIN" "$STAGE/usr/lib/scriptura-lite/press"
sed "s|__VERSION__|$VERSION|g" "$ROOT/packaging/scriptura-lite" > "$STAGE/usr/bin/scriptura-lite"
chmod 755 "$STAGE/usr/bin/scriptura-lite"
cp "$ROOT/README.md" "$STAGE/usr/share/doc/scriptura-lite/README.md"
cp "$ROOT/LICENSE" "$STAGE/usr/share/doc/scriptura-lite/copyright"
chmod 644 "$STAGE/usr/share/doc/scriptura-lite/README.md" "$STAGE/usr/share/doc/scriptura-lite/copyright"

SIZE="$(du -sk "$STAGE" | cut -f1)"
cat > "$STAGE/DEBIAN/control" <<EOF
Package: scriptura-lite
Version: $VERSION
Section: editors
Priority: optional
Architecture: amd64
Installed-Size: $SIZE
Depends: bash, coreutils
Maintainer: Scriptura Lite contributors <noreply@example.com>
Description: Small terminal text editor written in Press
 Scriptura Lite is a terminal (TUI) text editor written in Press.
 It follows the Bubble Tea model -> update -> view loop.
EOF

mkdir -p "$OUT"
deb="$OUT/scriptura-lite_${VERSION}_amd64.deb"
dpkg-deb --build --root-owner-group "$STAGE" "$deb"
echo "Built: $deb"
