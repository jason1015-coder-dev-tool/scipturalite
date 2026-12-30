#!/bin/bash
# Build an Arch Linux package for Scriptura Lite with makepkg.
# Usage: packaging/build-arch.sh [binary] [output-dir]
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${1:-$ROOT/press}"
OUT="${2:-${OUT:-$ROOT/dist}}"
VERSION="${VERSION:-$(bash "$ROOT/packaging/version.sh")}"
PKGVER="$(printf '%s' "$VERSION" | sed 's/[^A-Za-z0-9._]/./g')"

if [ ! -f "$BIN" ]; then
    echo "error: binary not found: $BIN" >&2
    exit 1
fi
if ! command -v makepkg >/dev/null 2>&1; then
    echo "error: makepkg is required (run on Arch Linux or in archlinux:base-devel)" >&2
    exit 1
fi

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

cp "$BIN" "$WORK/press"
sed "s|__VERSION__|$VERSION|g" "$ROOT/packaging/scriptura-lite" > "$WORK/scriptura-lite"
chmod 755 "$WORK/scriptura-lite"
cp "$ROOT/README.md" "$WORK/README.md"
cp "$ROOT/LICENSE" "$WORK/LICENSE"

SUM_BIN="$(sha256sum "$WORK/press" | cut -d ' ' -f1)"
SUM_LAUNCHER="$(sha256sum "$WORK/scriptura-lite" | cut -d ' ' -f1)"
SUM_README="$(sha256sum "$WORK/README.md" | cut -d ' ' -f1)"
SUM_LICENSE="$(sha256sum "$WORK/LICENSE" | cut -d ' ' -f1)"

cat > "$WORK/PKGBUILD" <<EOF
pkgname=scriptura-lite
pkgver=$PKGVER
pkgrel=1
pkgdesc="Small terminal text editor written in Press"
arch=('x86_64')
url="https://github.com/press-lang/press"
license=('MIT')
depends=('bash' 'coreutils')
source=('press' 'scriptura-lite' 'README.md' 'LICENSE')
sha256sums=('$SUM_BIN' '$SUM_LAUNCHER' '$SUM_README' '$SUM_LICENSE')

package() {
  install -Dm755 "\$srcdir/press" "\$pkgdir/usr/lib/scriptura-lite/press"
  install -Dm755 "\$srcdir/scriptura-lite" "\$pkgdir/usr/bin/scriptura-lite"
  install -Dm644 "\$srcdir/README.md" "\$pkgdir/usr/share/doc/scriptura-lite/README.md"
  install -Dm644 "\$srcdir/LICENSE" "\$pkgdir/usr/share/doc/scriptura-lite/LICENSE"
}
EOF

mkdir -p "$OUT"
( cd "$WORK" && makepkg --noconfirm --nodeps )
pkgfile="$(find "$WORK" -maxdepth 1 -name 'scriptura-lite-*.pkg.tar.*' | head -n 1)"
if [ -z "$pkgfile" ]; then
    echo "error: makepkg did not produce a package" >&2
    exit 1
fi
cp "$pkgfile" "$OUT/"
echo "Built: $OUT/$(basename "$pkgfile")"
