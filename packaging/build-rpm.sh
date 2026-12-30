#!/bin/bash
# Build an .rpm package for Scriptura Lite.
# Usage: packaging/build-rpm.sh [binary] [output-dir]
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="${1:-$ROOT/press}"
OUT="${2:-$ROOT/dist}"
VERSION="${VERSION:-$(bash "$ROOT/packaging/version.sh")}"
RPMVER="$(printf '%s' "$VERSION" | sed 's/[^A-Za-z0-9._+~]/./g')"

if [ ! -f "$BIN" ]; then
    echo "error: binary not found: $BIN" >&2
    exit 1
fi
if ! command -v rpmbuild >/dev/null 2>&1; then
    echo "error: rpmbuild is required" >&2
    exit 1
fi

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
mkdir -p "$WORK"/{BUILD,RPMS,SOURCES,SPECS,SRPMS}

cp "$BIN" "$WORK/SOURCES/press"
sed "s|__VERSION__|$VERSION|g" "$ROOT/packaging/scriptura-lite" > "$WORK/SOURCES/scriptura-lite"
chmod 755 "$WORK/SOURCES/scriptura-lite"
cp "$ROOT/README.md" "$WORK/SOURCES/README.md"
cp "$ROOT/LICENSE" "$WORK/SOURCES/LICENSE"

CHANGELOG_DATE="$(LC_ALL=C date "+%a %b %d %Y")"
cat > "$WORK/SPECS/scriptura-lite.spec" <<EOF
Name: scriptura-lite
Version: $RPMVER
Release: 1
Summary: Small terminal text editor written in Press
License: MIT
URL: https://github.com/press-lang/press
Architecture: x86_64
AutoReqProv: no

%description
Scriptura Lite is a terminal (TUI) text editor written in Press.
It follows the Bubble Tea model -> update -> view loop.

%install
install -Dm755 %{_sourcedir}/press %{buildroot}/usr/lib/scriptura-lite/press
install -Dm755 %{_sourcedir}/scriptura-lite %{buildroot}/usr/bin/scriptura-lite
install -Dm644 %{_sourcedir}/README.md %{buildroot}/usr/share/doc/scriptura-lite/README.md
install -Dm644 %{_sourcedir}/LICENSE %{buildroot}/usr/share/doc/scriptura-lite/LICENSE

%files
/usr/lib/scriptura-lite/press
/usr/bin/scriptura-lite
%doc /usr/share/doc/scriptura-lite/README.md
%doc /usr/share/doc/scriptura-lite/LICENSE

%changelog
* $CHANGELOG_DATE Scriptura Lite contributors <noreply@example.com> - $RPMVER-1
- Release $RPMVER
EOF

rpmbuild -bb --define "_topdir $WORK" --target x86_64 "$WORK/SPECS/scriptura-lite.spec"
mkdir -p "$OUT"
rpmfile="$(find "$WORK/RPMS" -name 'scriptura-lite-*.rpm' | head -n 1)"
if [ -z "$rpmfile" ]; then
    echo "error: rpmbuild did not produce an rpm" >&2
    exit 1
fi
cp "$rpmfile" "$OUT/"
echo "Built: $OUT/$(basename "$rpmfile")"
