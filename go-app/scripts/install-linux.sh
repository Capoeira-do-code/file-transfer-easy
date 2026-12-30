#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")"
command -v python3 >/dev/null || { printf '%s\n' 'Falta Python 3'; exit 1; }
base="${XDG_DATA_HOME:-$HOME/.local/share}"
mkdir -p "$HOME/.local/bin" "$base/applications" "$base/icons/hicolor/256x256/apps"
install -m 755 file-transfer-easy "$HOME/.local/bin/file-transfer-easy"
install -m 644 icon.png "$base/icons/hicolor/256x256/apps/com.filetransfereasy.desktop.png"
python3 - "$HOME/.local/bin/file-transfer-easy" "$base/applications/org.wails.file_transfer_easy.desktop" <<'PY'
import pathlib, sys
slash = chr(92)
executable = sys.argv[1].replace(slash, slash * 4).replace('"', slash * 2 + '"').replace('`', slash * 2 + '`').replace('$', slash * 2 + '$').replace('%', '%%')
text = pathlib.Path("org.wails.file_transfer_easy.desktop").read_text()
text = text.replace('Exec=file-transfer-easy %F', 'Exec="' + executable + '" %F')
pathlib.Path(sys.argv[2]).write_text(text)
PY
if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database "$base/applications"; fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then gtk-update-icon-cache -f -t "$base/icons/hicolor" >/dev/null 2>&1 || true; fi
printf '%s\n' "Instalado. Abre File Transfer Easy desde el lanzador."
