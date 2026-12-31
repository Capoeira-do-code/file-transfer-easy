# Compilaciones de escritorio

La versión predeterminada está en `VERSION`. `VERSION=X.Y.Z` permite
sobrescribirla. Los scripts generan artefactos de producción y checksums SHA-256
en `dist/`, conservando otras versiones presentes.

## Todos los paquetes desde macOS

En una sesión gráfica de macOS, instala las herramientas de línea de comandos
de Xcode y la versión de Go indicada en `go.mod`. Necesitarás también Python 3,
pkg-config, NSIS y 7-Zip. Con Homebrew puedes instalar estos últimos con
`brew install python pkgconf makensis sevenzip`.

```bash
bash scripts/build-all-macos.sh
```

El script genera iconos, ejecuta `go vet`, las pruebas con detector de carreras,
las pruebas de interfaz, la prueba de bandeja y la prueba de arrastre en una
ventana temporal. Esta última usa datos de ejemplo y direcciones de loopback.
Simula una publicación lenta de Cloudflare y un cambio manual a Pinggy sin
abrir túneles externos. También comprueba que se conserva el QR local.
Después compila y comprueba los siete paquetes y crea
`dist/FileTransferEasy-<versión>-SHA256SUMS.txt`. Puedes volver a verificarlos
desde `dist/` con `shasum -a 256 -c FileTransferEasy-1.3.2-SHA256SUMS.txt`,
ajustando el número de versión.

El proceso reemplaza `dist/File Transfer Easy.app` y los artefactos de la
misma versión. Conserva los instaladores de las versiones anteriores. El DMG
lleva firma ad hoc y los ejecutables de Windows carecen de firma Authenticode.
Para instalar los paquetes consulta las guías de [macOS](MACOS_RELEASE.md) y
[Linux](LINUX_RELEASE.md). En Windows, ejecuta el instalador o abre el portable.
Ambos requieren WebView2.

## Compilaciones individuales

| Plataforma | Comando desde `go-app` | Entrega |
|---|---|---|
| Windows AMD64 desde Windows | `./scripts/build-windows.ps1` | EXE portable versionado e instalador si encuentra NSIS |
| Windows AMD64 desde macOS o Linux | `bash scripts/build-windows.sh` | EXE portable versionado e instalador si encuentra NSIS |
| macOS universal | `bash scripts/build-macos.sh` | DMG para Apple Silicon e Intel, con firma ad hoc |
| Linux nativo | `bash scripts/build-linux.sh` | DEB y TAR.GZ de la arquitectura del host |
| Linux AMD64 + ARM64 desde Windows/macOS | `python3 scripts/build-linux-cross.py` | DEB y TAR.GZ de ambas arquitecturas |

Se necesitan Go de `go.mod` y Python 3. macOS requiere Xcode Command Line Tools,
incluidos SDK, clang, lipo, iconutil, hdiutil y codesign. Linux nativo requiere
GTK3, WebKitGTK 4.1, X11 y pkg-config. Windows usa WebView2 del sistema.

El cross-build de Linux descarga Zig 0.15.2 y paquetes SDK de Debian 12 con sus
checksums. En Windows extrae pkgconf 3.0.10 dentro de la caché, sin instalar
software en el sistema. `--prepare-only` prepara herramientas sin compilar.
`ARCH=amd64` o `ARCH=arm64` selecciona una arquitectura; `FTE_CROSS_CACHE`
cambia la caché. En Unix debe existir pkg-config. Los binarios apuntan a glibc
2.36, GTK3 y WebKitGTK 4.1; no incluyen esas bibliotecas.

Para incluir el instalador Windows, añade `makensis` (NSIS 3) al PATH antes de
compilar. En macOS se puede instalar con `brew install makensis` y en Debian con
`sudo apt install nsis`. Para generar solo el portable, usa `-SkipInstaller` en
PowerShell o `SKIP_INSTALLER=1 bash scripts/build-windows.sh` en Unix.
Se generan `FileTransferEasy-<versión>-windows-amd64.exe` y, con NSIS,
`FileTransferEasy-Setup-<versión>.exe`.

El instalador permite reintentar si el ejecutable está ocupado. Espera a que
terminen las transferencias y pulsa «Salir» en la bandeja del sistema antes de
actualizar. El desinstalador conserva los archivos recibidos, los ajustes y el
historial en `%APPDATA%\FileTransferEasy`.

### Verificación de las compilaciones cruzadas

Ejecuta estos comandos desde `go-app` con la misma versión usada al compilar.
En Windows puedes usar `python` en lugar de `python3`.

```bash
python3 scripts/verify-windows.py
python3 scripts/verify-linux.py
```

La comprobación de Windows necesita 7-Zip (`7zz` o `7z`). Revisa el formato
del portable, los recursos, el manifiesto y las sumas SHA-256. Extrae el
ejecutable del instalador en memoria y lo compara con el portable. La de Linux
comprueba los cuatro paquetes de ambas arquitecturas, sus binarios ELF,
dependencias, permisos, lanzadores y sumas SHA-256. Las pruebas de arranque
se ejecutan en los sistemas de destino mediante el workflow de compilación.

El workflow `.github/workflows/build.yml` construye los tres sistemas. Su
ejecución manual acepta una versión y conserva los artefactos durante 14 días
sin publicar. El trabajo para macOS usa el runner `macos-15`.

Para una release, añade a `RELEASE_NOTES.md` un apartado con el encabezado
`# File Transfer Easy X.Y.Z` y una línea `---` al final. Usa enlaces absolutos
para las imágenes y descargas de GitHub. Al enviar la etiqueta `vX.Y.Z`, el
workflow espera a que pasen las pruebas y compilaciones de las tres plataformas,
verifica las siete sumas SHA-256 y publica los paquetes con el manifiesto y
las notas de esa versión.

Para preparar una copia exacta del código local, incluidos cambios sin commit:

```text
python scripts/package-source.py --check-only
python scripts/package-source.py
```

El ZIP contiene únicamente fuentes y assets de escritorio, el workflow y un
`BUILD-SNAPSHOT.json` con hashes de cada archivo. Excluye `.git`, cachés,
configuración de usuario y ejecutables anteriores. No sube archivos ni cambia
repositorios remotos. Los scripts `.sh` usan finales de línea LF en el ZIP para
poder ejecutarse también al extraerlo en macOS o Linux.

## Compilación macOS desde Windows

`scripts/macos-ci.py prepare` crea únicamente una carpeta local revisable a
partir del ZIP de fuentes. Sustituye el workflow de esa copia por
`scripts/macos-artifacts.yml`: pruebas Ubuntu (vet y race), pruebas Swift y
nativas de macOS, DMG universal y checksum, sin jobs de publicación ni builds
repetidos de Windows/Linux.

```text
python scripts/macos-ci.py prepare --source dist/FileTransferEasy-1.3.2-source.zip --directory dist/macos-ci-1.3.2
```

Tras elegir y autorizar el destino, `submit` puede crear un repositorio privado
nuevo (`--mode private`) o una rama pública nueva (`--mode public-branch`). La
ruta debe indicarse explícitamente; no se toca `main` en modo público. La
autenticación usa Git Credential Manager en memoria y no guarda tokens.

```text
python scripts/macos-ci.py submit --directory dist/macos-ci-1.3.2 --mode private --repository USUARIO/REPOSITORIO-PRIVADO-NUEVO --branch main
python scripts/macos-ci.py status --directory dist/macos-ci-1.3.2
python scripts/macos-ci.py download --directory dist/macos-ci-1.3.2 --output dist
```

Para la rama pública autorizada, el envío se realiza con
`--mode public-branch --repository Capoeira-do-code/file-transfer-easy
--branch build/1.3.2-macos-...`. Una nueva carpeta preparada puede actualizar
esa misma rama con `--update-branch`: sólo permite avanzar su historial, sin
force push. `cancel` detiene únicamente la corrida del snapshot indicado cuando
otra corrección lo deja obsoleto.

`status` es de lectura. `download` comprueba SHA-256 y la firma de formato UDIF
del DMG. El helper conserva el repositorio o la rama remotos; no crea tags, PRs
ni releases y nunca los borra automáticamente.
