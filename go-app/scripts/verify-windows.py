#!/usr/bin/env python3
"""Verify Windows packages with 7-Zip, without running Windows executables."""
import hashlib
import os
from pathlib import Path
import re
import shutil
import subprocess


root = Path(__file__).resolve().parent.parent
version = os.environ.get("VERSION", (root / "VERSION").read_text().strip())
if not re.fullmatch(r"\d+\.\d+\.\d+", version):
    raise SystemExit("VERSION debe usar X.Y.Z")
sevenzip = shutil.which("7zz") or shutil.which("7z")
if not sevenzip:
    raise SystemExit("Falta 7-Zip (7zz o 7z) para inspeccionar el instalador")


def inspect(*args):
    return subprocess.check_output([sevenzip, *args])


def check(condition, message):
    if not condition:
        raise SystemExit(message)


portable = root / "dist" / f"FileTransferEasy-{version}-windows-amd64.exe"
installer = root / "dist" / f"FileTransferEasy-Setup-{version}.exe"
for path in (portable, installer):
    expected = Path(str(path) + ".sha256").read_text().split()
    check(expected == [hashlib.sha256(path.read_bytes()).hexdigest(), path.name],
          f"Checksum o nombre incorrecto: {path.name}")
    details = inspect("l", "-tPE", path).decode(errors="replace").replace("\\", "/")
    for field in ("Subsystem = Windows GUI", f"ProductVersion: {version}", f"FileVersion: {version}"):
        check(field in details.splitlines(), f"{path.name} no contiene {field}")
    check("/GROUP_ICON/" in details and "/MANIFEST/" in details,
          f"Falta el icono o el manifiesto de {path.name}")
    if path == portable:
        check("CPU = x64" in details.splitlines(), "El ejecutable debe ser x64")

manifest = inspect("x", "-so", portable, ".rsrc/1033/MANIFEST/1")
check(b"permonitorv2" in manifest and b'level="asInvoker"' in manifest,
      "Falta la configuración de DPI o de permisos")
contents = inspect("l", installer)
check(b"Type = Nsis" in contents and b"Uninstall.exe" in contents,
      "Se esperaba un instalador NSIS con desinstalador")
check(inspect("x", "-so", installer, "FileTransferEasy.exe") == portable.read_bytes(),
      "El ejecutable del instalador no coincide con el portable")
print("PASS Windows x64, GUI, versión, icono, DPI, NSIS, ejecutable y checksums")
