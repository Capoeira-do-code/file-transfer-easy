#!/usr/bin/env bash
#
# Cross-builds the Windows executable and, with NSIS, its installer.
#
#   ./scripts/build-windows.sh
#   VERSION=1.2.0 ./scripts/build-windows.sh
#
#   SKIP_INSTALLER=1 ./scripts/build-windows.sh
#
# Wails v3 drives WebView2 through pure-Go bindings. No cgo or Wine required.
set -euo pipefail

cd "$(dirname "$0")/.."

VERSION="${VERSION:-$(cat VERSION)}"
DIST="dist"
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "VERSION debe usar X.Y.Z" >&2; exit 1; }
EXE="$DIST/FileTransferEasy-$VERSION-windows-amd64.exe"

say() { printf '\033[36m▸\033[0m %s\n' "$1"; }

checksum() {
  local name
  name="$(basename "$1")"
  (
    cd "$DIST"
    if command -v sha256sum >/dev/null; then
      sha256sum "$name"
    else
      shasum -a 256 "$name"
    fi
  ) > "$1.sha256"
}

mkdir -p "$DIST"

say "Generando iconos…"
go run ./cmd/genicons >/dev/null

# go-winres writes rsrc_windows_amd64.syso next to main.go, which `go build`
# links in automatically. That is what gives the .exe its icon, its version
# information and its per-monitor DPI awareness.
say "Incrustando icono y manifiesto…"
resource=rsrc_windows_amd64.syso
work="$(mktemp -d "${TMPDIR:-/tmp}/fte-windows.XXXXXX")"
if [[ -f "$resource" ]]; then mv "$resource" "$work/"; fi
cleanup() {
  rm -f "$resource"
  if [[ -f "$work/$resource" ]]; then mv "$work/$resource" .; fi
  rmdir "$work"
}
trap cleanup EXIT

go run github.com/tc-hib/go-winres@v0.3.3 make \
  --in winres/winres.json \
  --arch amd64 \
  --product-version "$VERSION" \
  --file-version "$VERSION"

say "Compilando windows/amd64…"
# -H windowsgui stops a console window from opening behind the app.
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -tags production -trimpath \
    -ldflags "-s -w -H windowsgui -X main.version=$VERSION" \
    -o "$EXE" .

checksum "$EXE"
say "Listo: $EXE"

if [[ "${SKIP_INSTALLER:-0}" == 1 ]]; then exit 0; fi
if ! command -v makensis >/dev/null; then
  say "Falta makensis (NSIS). Solo se ha generado el ejecutable portable."
  exit 0
fi

say "Construyendo el instalador…"
makensis -V2 "-DVERSION=$VERSION" installer/windows.nsi
installer="$DIST/FileTransferEasy-Setup-$VERSION.exe"
checksum "$installer"
say "Listo: $installer"
