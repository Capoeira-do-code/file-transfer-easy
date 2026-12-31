#!/usr/bin/env python3
"""Validate both Linux packages without running their executables."""
import hashlib
import io
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import struct
import subprocess
import sys
import tarfile
import tempfile

if not __debug__:
    raise SystemExit("Vuelve a ejecutar el verificador sin -O")
root = Path(__file__).resolve().parent.parent / 'dist'
version = os.environ.get('VERSION', (root.parent / 'VERSION').read_text().strip())
if not re.fullmatch(r'\d+\.\d+\.\d+', version):
    raise SystemExit("VERSION debe usar X.Y.Z")

# Only run the source tree's desktop writer. Never evaluate code from a package.
installer = Path(__file__).with_name('install-linux.sh').read_text(encoding='utf-8')
if shutil.which('sh'):
    subprocess.run(['sh', '-n'], input=installer, text=True, check=True)
writer = installer.split("<<'PY'\n")[1].split('\nPY\n')[0]
desktop_name = 'org.wails.file_transfer_easy.desktop'
with tempfile.TemporaryDirectory() as temp:
    Path(temp, desktop_name).write_text('Exec=file-transfer-easy %F\n')
    path = r'/home/name $cash `tick` "quote" \slash%/.local/bin/file-transfer-easy'
    subprocess.run([sys.executable, '-I', '-', path, 'test.desktop'],
                   cwd=temp, input=writer, text=True, check=True)
    escaped = r'/home/name \\$cash \\`tick\\` \\"quote\\" \\\\slash%%/.local/bin/file-transfer-easy'
    assert Path(temp, 'test.desktop').read_text() == f'Exec="{escaped}" %F\n'

for arch, machine in [('amd64', 62), ('arm64', 183)]:
    prefix = f'FileTransferEasy-{version}-linux-{arch}'
    for extension in ('.deb', '.tar.gz'):
        path = root / (prefix + extension)
        expected = Path(str(path) + '.sha256').read_text().split()
        assert expected == [hashlib.sha256(path.read_bytes()).hexdigest(), path.name], path
    raw = (root / (prefix + '.deb')).read_bytes()
    assert raw[:8] == b'!<arch>\n'
    members = {}
    offset = 8
    while offset < len(raw):
        header = raw[offset:offset + 60]
        assert header[58:60] == b'`\n'
        size = int(header[48:58])
        assert 0 <= size <= len(raw) - offset - 60
        members[header[:16].decode().strip().rstrip('/')] = raw[offset + 60:offset + 60 + size]
        offset += 60 + size + size % 2
    assert members['debian-binary'] == b'2.0\n'
    with tarfile.open(fileobj=io.BytesIO(members['control.tar.gz'])) as t:
        control = t.extractfile('control').read().decode()
        assert f'Architecture: {arch}' in control.splitlines()
        assert f'Version: {version}' in control.splitlines()
    with tarfile.open(fileobj=io.BytesIO(members['data.tar.gz'])) as t:
        # dpkg creates directories from entries in the archive, in order.
        directories = {PurePosixPath('.')}
        for member in t.getmembers():
            path = PurePosixPath(member.name)
            assert path.parent in directories, f'{prefix}: missing {path.parent} before {path}'
            if member.isdir():
                assert member.mode == 0o755, path
                directories.add(path)
        assert t.getmember('usr/share/doc/file-transfer-easy/README.txt').isfile()
        binary = t.extractfile('usr/bin/file-transfer-easy').read()
        assert binary.startswith(b'\x7fELF\x02\x01')
        assert struct.unpack_from('<H', binary, 18)[0] == machine
        info = t.getmember('usr/bin/file-transfer-easy')
        assert info.mode == 0o755
        desktop = t.extractfile('usr/share/applications/' + desktop_name).read()
        assert b'Exec=file-transfer-easy %F' in desktop
        icon = t.extractfile('usr/share/icons/hicolor/256x256/apps/com.filetransfereasy.desktop.png').read()
        assert icon.startswith(b'\x89PNG')
    with tarfile.open(root / (prefix + '.tar.gz')) as t:
        assert t.getmember(prefix + '/file-transfer-easy').mode == 0o755
        assert t.extractfile(prefix + '/file-transfer-easy').read() == binary
        assert t.extractfile(prefix + '/' + desktop_name).read() == desktop
        assert t.extractfile(prefix + '/icon.png').read() == icon
        assert t.getmember(prefix + '/install.sh').mode == 0o755
        assert t.extractfile(prefix + '/install.sh').read() == installer.encode()
    eh = struct.unpack_from('<16sHHIQQQIHHHHHH', binary)
    phoff, phentsize, phnum = (eh[5], eh[9], eh[10])
    segments = [struct.unpack_from('<IIQQQQQQ', binary, phoff + i * phentsize) for i in range(phnum)]
    interp = next((p for p in segments if p[0] == 3))
    print(arch, 'interpreter:', binary[interp[2]:interp[2] + interp[5]].rstrip(b'\x00').decode())
    dynamic = next((p for p in segments if p[0] == 2))
    entries = [struct.unpack_from('<qQ', binary, i) for i in range(dynamic[2], dynamic[2] + dynamic[5], 16)]
    assert not any((tag in (15, 29) for tag, val in entries)), 'Unexpected RPATH/RUNPATH'
    straddr = next((val for tag, val in entries if tag == 5))
    seg = next((p for p in segments if p[0] == 1 and p[3] <= straddr < p[3] + p[5]))
    start = seg[2] + straddr - seg[3]
    libs = [binary[start + v:binary.index(b'\x00', start + v)].decode() for tag, v in entries if tag == 1]
    print(arch, 'libraries:', ', '.join(libs))
    assert 'libwebkit2gtk-4.1.so.0' in libs and 'libgtk-3.so.0' in libs
    versions = {tuple(map(int, v.split(b'.'))) for v in re.findall(b'GLIBC_(\\d+\\.\\d+(?:\\.\\d+)?)\\x00', binary)}
    assert versions and max(versions) <= (2, 36), 'Requires newer glibc than Debian 12'
    print('PASS', arch, 'DEB, TAR, ELF, permissions, desktop entry, installer syntax, checksums')
