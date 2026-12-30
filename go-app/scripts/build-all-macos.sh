#!/usr/bin/env bash
# Build the seven desktop downloads from one checkout in a macOS GUI session.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ "$(uname -s)" == Darwin ]] || { echo "Este flujo necesita macOS." >&2; exit 1; }
for tool in go python3 swift clang lipo iconutil hdiutil codesign makensis shasum; do
  command -v "$tool" >/dev/null || { echo "Falta la herramienta $tool" >&2; exit 1; }
done
command -v 7zz >/dev/null || command -v 7z >/dev/null || { echo "Falta 7-Zip" >&2; exit 1; }
command -v "${PKG_CONFIG:-pkg-config}" >/dev/null || command -v pkgconf >/dev/null || { echo "Falta pkg-config" >&2; exit 1; }
export VERSION="${VERSION:-$(cat VERSION)}"
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "VERSION debe usar X.Y.Z" >&2; exit 1; }
unset ARCH SKIP_INSTALLER

echo "Comprobando File Transfer Easy ${VERSION}…"
go run ./cmd/genicons >/dev/null
(
  export MACOSX_DEPLOYMENT_TARGET="${MACOSX_DEPLOYMENT_TARGET:-13.0}"
  export CGO_CFLAGS="-mmacosx-version-min=$MACOSX_DEPLOYMENT_TARGET"
  export CGO_LDFLAGS="-mmacosx-version-min=$MACOSX_DEPLOYMENT_TARGET"
  go vet ./...
  go test -race ./...
  swift scripts/test-ui.swift
  bash scripts/test-native-macos.sh
  python3 scripts/test-desktop-drop.py
)
bash scripts/build-macos.sh
bash scripts/build-windows.sh
python3 scripts/verify-windows.py
python3 scripts/build-linux-cross.py
python3 scripts/verify-linux.py

cd dist
prefix="FileTransferEasy-$VERSION"
files=("$prefix.dmg" "$prefix-windows-amd64.exe" "FileTransferEasy-Setup-$VERSION.exe"
       "$prefix-linux-"{amd64,arm64}.{deb,tar.gz})
manifest="$prefix-SHA256SUMS.txt"
for path in "${files[@]}"; do
  shasum -a 256 -c "$path.sha256"
done
shasum -a 256 "${files[@]}" > "$manifest"
echo "Verificados ${#files[@]} paquetes. Sumas en dist/$manifest"
