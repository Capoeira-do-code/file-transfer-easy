# Validación

## Versión 1.3.3

En macOS se compilaron los siete paquetes y se verificaron sus sumas. El DMG
se montó en modo de solo lectura y se comprobaron la firma y las dos
arquitecturas. Las pruebas nativas cubren la llegada de una solicitud, la
actualización del nombre, las dos respuestas, la siguiente solicitud y el
menú para recuperar el aviso. La prueba integrada también verifica que la
ventana principal siga oculta al aceptar.

Las pruebas de Go verifican la cobertura de 455 textos por catálogo, la
selección de idioma y la asociación de nombres a direcciones IP. Se comprobaron
los nombres con caracteres Unicode, la prioridad de los alias del propietario,
las sesiones caducadas y los errores de escritura del historial.

Se recorrieron las 89 opciones de idioma en Chrome con un escritorio de
820 píxeles de ancho y una página de visitante de 360 píxeles. La comprobación
automática cubrió el cambio de idioma, la dirección del texto y el ancho de las
páginas iniciales. La revisión lingüística es parcial.

En [Windows con WebView2](https://github.com/Capoeira-do-code/file-transfer-easy/actions/runs/52938072109/job/163897689344)
se comprobó que la ventana de aprobación estuviera visible y mostrara la IP
y el nombre actualizado. Al pulsar **Aceptar**, el navegador del visitante
accedió a los archivos. También se probó el rechazo de una segunda solicitud
y se verificaron los dos EXE.

## Versión 1.3.2

La [comprobación de los cambios en GitHub Actions](https://github.com/Capoeira-do-code/file-transfer-easy/actions/runs/52930696820)
instaló el DEB y arrancó la aplicación con GTK y WebKit tanto en AMD64 como en
ARM64. Pasaron la apertura de un archivo, la incorporación de una carpeta desde
una segunda instancia, la cancelación y el instalador por usuario. El verificador
local también comprueba que los directorios aparezcan antes que sus archivos
en el DEB. La versión 1.3.1 omitía esos directorios y fallaba al instalarse con
`dpkg` en un sistema limpio.

En Windows se ejecutaron las pruebas de WebView2 con la ventana de recepción
visible. Se comprobaron la sincronización del tema, los permisos, las descargas,
las subidas y el contenido del instalador NSIS.

En macOS Apple Silicon se ejecutaron las pruebas de Go con `-race`, las de
JavaScriptCore, las de arrastre y las de recepción en Chrome. Se montó el DMG
local y se comprobaron la firma ad hoc y las arquitecturas arm64 y x86_64.
Las sumas de los siete paquetes se verifican de nuevo antes de publicar.


## Versión 1.3.1 · 30 de diciembre de 2026

La compilación local en macOS Apple Silicon pasó `go vet`, las pruebas con
`-race`, las pruebas de interfaz en JavaScriptCore y las de arrastre y cambio
de proveedor con datos de ejemplo. La prueba nativa de AppKit midió 1638 píxeles
visibles de 2048 en el icono del Dock tras el arranque, con el mismo margen a
ambos lados.

Se verificaron los siete paquetes locales y sus sumas SHA-256. El DMG pasó
la verificación de imagen, firma ad hoc y arquitecturas arm64 y x86_64.
El ejecutable del instalador de Windows coincidió con el portable. En Linux
se comprobaron las dos arquitecturas, el contenido de los DEB y TAR.GZ,
los permisos y las bibliotecas requeridas. Estas comprobaciones locales
de Windows y Linux se hicieron sin ejecutar los binarios.

[Pruebas de GitHub Actions para la etiqueta v1.3.1](https://github.com/Capoeira-do-code/file-transfer-easy/actions/workflows/build.yml?query=branch%3Av1.3.1)

## Versión 1.3.0 · 30 de diciembre de 2026

### Proveedores en macOS Apple Silicon

Cada prueba abrió un único túnel con datos sintéticos, sin publicar la red
local. Se midió el tiempo hasta verificar por HTTPS que la dirección respondía
desde la sesión correcta. Son observaciones de una ejecución por proveedor.
La última columna incluye toda la prueba, desde el inicio hasta el cierre.

| Servicio | Enlace verificado | Prueba completa |
| --- | ---: | ---: |
| Cloudflare | 3 min 48 s | 3 min 50 s |
| Pinggy | 2 s | 6 s |
| localhost.run | 5 s | 1 min 25 s |

Pasaron las tres pruebas de manifiesto, descarga de archivo, ZIP, cookie HTTPS,
contraseña de página y de archivo, aprobación, cambio de tema y subida de
3100 bytes. Se comprobaron los datos recibidos y se cerraron los túneles.
Los [comandos de prueba](README.md#compilación-y-desarrollo) requieren
habilitar cada servicio de forma explícita.

En una segunda prueba, Chrome abrió los dos servicios nuevos en una ventana
de 390 × 844. Pinggy mostró el aviso inicial con el campo «Website IP» y se
confirmó **Enter site** antes de continuar. En localhost.run la primera
carga superó el límite de 45 segundos. Tras comprimir los recursos web,
se comprobó la lista y la descarga exacta en ambos servicios. En esa ronda
la descarga terminó a los 8,4 s con Pinggy y a los 30,3 s con localhost.run,
contando desde el arranque de la prueba.

### Comprobaciones locales

- Pasaron `go vet`, las pruebas con `-race` y la comprobación de módulos.
  Los servidores SSH simulados cubren cambios de dominio o de identidad,
  desconexión, cancelación y tiempo de espera al conectar.
- La prueba nativa de macOS comprueba el arrastre, la ventana, las sugerencias,
  la preferencia guardada y el cambio manual de Cloudflare a Pinggy con
  proveedores simulados. Verifica que cambie el token público y que se
  conserven el enlace y los píxeles del QR local.
- Una petición HTTP de subida en curso se detuvo a mitad del envío para
  cambiar el proveedor simulado. En ocho ejecuciones, la misma conexión
  local terminó el envío y el archivo coincidió byte a byte.
- Pasaron los 25 escenarios de JavaScriptCore y el recorrido de dos ventanas
  en Chrome con datos temporales, incluida la selección de los tres servicios
  y la desactivación y reactivación de sugerencias. Se revisó la interfaz
  de escritorio en ambos temas, desde 820 × 560 hasta 1040 × 720.
- Las capturas de la documentación usan nombres, archivos y direcciones
  de ejemplo.

### Paquetes 1.3.0

Se verificaron los siete paquetes y el ZIP conjunto con SHA-256. Se montó
el DMG universal y se comprobaron las dos arquitecturas y la firma ad hoc.
La copia extraída arrancó con un perfil temporal de macOS. Se verificaron
la interfaz incluida, el proveedor inicial y el guardado de las preferencias
de servicio y avisos.

Se comprobó el contenido del instalador NSIS y del ejecutable de Windows x64.
En Linux se inspeccionaron los ELF, bibliotecas y permisos de las dos
arquitecturas. Los instaladores de los TAR.GZ funcionaron en directorios
temporales con espacios. Quedan pendientes las pruebas de ejecución nativa
en Windows, Linux y Mac Intel.

## Versión 1.2.1 · 30 de diciembre de 2026

**Prueba de internet en macOS Apple Silicon.** Se reprodujo el bloqueo con
`cloudflared` 2026.8.2. El proceso recibió una dirección y registró la
conexión en unos cinco segundos. Una consulta directa a los servidores
autoritativos aún devolvía `NXDOMAIN` después de tres minutos, cuando el plazo
anterior ya habría vencido. Cloudflare reconoce estas demoras en la
[incidencia sobre Quick Tunnels](https://github.com/cloudflare/cloudflared/issues/1835).

Con la nueva espera, `TestEndToEndOverCloudflare` terminó correctamente en
430 segundos. Se comprobó el manifiesto público, la descarga, el ZIP, la
cookie segura, las contraseñas de página y archivo, la aprobación del
visitante y la subida de 3300 bytes sintéticos. Se cerró el túnel al finalizar.
Los tiempos de publicación dependen de Cloudflare.

**Pruebas locales.** Pasaron `go vet`, las pruebas de Go con `-race`, las 22
comprobaciones de JavaScriptCore y el recorrido de dos ventanas en Chrome.
La prueba de cierre tras un fallo de arranque sin red local pasó 100 veces.

- La prueba nativa de AppKit usa un arrastre simulado con archivos reales
  sobre un NSStatusItem. Comprueba el borde superior, rutas duplicadas,
  carpetas, Unicode, cancelación, restauración de la ventana y sesión local.
- La prueba de WKWebView simula una publicación pendiente y luego exitosa
  en loopback. Comprueba la espera, la copia pública deshabilitada, ambos QR,
  la continuidad del enlace local y la detención.
- El verificador de paquetes comprueba la firma ad hoc de la app del DMG, la inclusión
  del portable x64 en el instalador NSIS y los ELF de los dos paquetes Linux
  para cada arquitectura. Las pruebas nativas en Windows, Linux y Mac Intel
  quedan pendientes. El acceso directo de «Enviar a» requiere probarse en
  el Explorador de Windows.

## Versión 1.2.0 · 30 de diciembre de 2026

Pruebas locales en macOS con Apple Silicon. Los datos de visitantes, rutas y
enlaces de las capturas son ejemplos.

| Prueba | Resultado |
| --- | --- |
| `go vet ./...` y `go test -race ./...` | Superadas. Incluyen reintentos, cancelación, fallos de túnel con y sin red local, comprobación de subred, permisos, ZIP, subida y recepción. |
| `swift scripts/test-ui.swift` | Pasaron 19 comprobaciones de interfaz, incluidos los contrastes claro y oscuro. |
| `bash scripts/test-native-macos.sh` | Pasaron las pruebas del menú y de la entrega de rutas de archivos y carpetas en la bandeja. |
| `python3 scripts/test-desktop-drop.py` | Una entrega simulada de rutas del sistema atravesó el puente de Wails en WKWebView. Se verificaron lista, eventos, enlace local, ilustración, QR ampliado y detención. |
| `node scripts/test-sharing-features.mjs` | Superada con dos ventanas de Chrome y servidor local. Incluye autorización, contraseña heredada, tema, descarga y subida con comparación de bytes, historial y bloqueo. |
| DMG | Montado en modo lectura. Se comprobaron las dos arquitecturas, la firma ad hoc y el contenido. La aplicación copiada desde el DMG arrancó con un perfil temporal y se comprobó su estado mediante la API autenticada. |
| Windows x64 | El verificador revisó el formato PE, la versión, el icono, el manifiesto, los permisos, DPI, NSIS y la coincidencia entre el portable y el ejecutable del instalador. |
| Linux AMD64 y ARM64 | Se verificaron los archivos DEB y TAR.GZ, los ELF, el intérprete, la versión de glibc, las bibliotecas, los permisos, el lanzador y el instalador por usuario. |

El [flujo de compilación](BUILDING.md) genera siete paquetes con SHA-256.
La compilación cruzada deja pendientes las pruebas de ejecución en máquinas
Windows y Linux. También quedan pendientes el arranque en Mac Intel y una
sesión real de Cloudflare para esta versión. Los resultados de versiones
anteriores se conservan a continuación como referencia histórica.

## Ajustes y transferencias 1.1.0 — 14 de noviembre de 2026

- `go test ./...` y `go vet ./...`: ajustes persistentes, protección de página
  y de archivos/carpetas, revocación de permisos, solicitudes, bloqueo de IP,
  historial y subidas. Las rutas administrativas requieren el token local.
- `node scripts/test-windows-ui.mjs`: carga con asociaciones MIME incorrectas,
  un solo tray, iconos nativos, reapertura y recuperación de WebView2.
- `node scripts/test-sharing-features.mjs`: dos WebView2 y servidor real en
  loopback. Tema claro inicial y sincronización del oscuro, configuración,
  contraseñas, aceptar/rechazar, descargas protegidas, subida con comparación de
  bytes, nombres del historial y bloqueo/desbloqueo. No inicia un túnel.
- `FTE_E2E=1 go test ./internal/app -run EndToEnd -v -timeout 5m`: Cloudflare
  real, descarga y ZIP, cookie HTTPS, contraseña incorrecta, aprobación,
  desbloqueo y subida multipart. El contenido recibido coincide byte a byte;
  se usan archivos sintéticos y el túnel se cierra al terminar.
- Escenarios del adaptador `scripts/test-ui.swift` ejecutados también en Node:
  estados de conexión y errores, ajustes, recepción sin archivos, solicitudes,
  historial, menús y protección. Abrir ajustes antes de recibir el estado
  inicial espera la configuración; un error transitorio conserva el último estado válido.
- Capturas de WebView2: escritorio vacío/activo, ajustes por pestañas y menús,
  página pública y acceso con contraseña/solicitud, claro/oscuro y móvil de
  390 px. Sin desbordamiento horizontal en las vistas comprobadas.
- Las subidas comprueban autorización durante la recepción y el commit,
  límites, nombres, enlaces y ausencia de sobrescritura. Los destinos en
  preparación quedan excluidos de las carpetas compartidas hasta completarse.
- Los errores muestran el motivo concreto, incluidas las comprobaciones
  previas a la descarga y ZIP. El HTML público no contiene los avisos retirados
  sobre mantener encendido el equipo o abierta la aplicación.

El detector de carreras no pudo iniciarse en este escritorio Windows con el
toolchain auxiliar (ThreadSanitizer, error de asignación de memoria 87). El
workflow de compilación incluye la comprobación `-race` en Ubuntu.

Los paquetes versionados, sus SHA-256 y las instrucciones de compilación están
descritos en [BUILDING.md](BUILDING.md).

## Interfaz e iconos de Windows 1.0.3 — 14 de noviembre de 2026

- Interfaz de escritorio con superficies neutras, acento azul, tipografía del
  sistema y controles compactos. Se retiran el título de portada, las
  ilustraciones decorativas, las sombras de las tarjetas y las etiquetas redundantes.
- Capturas de WebView2 con datos simulados, sin iniciar túneles: vista vacía y
  sesión activa en claro/oscuro, a 1024 × 681 y 820 × 520. Sin desbordamiento
  horizontal; contraste de texto superior a 4.5:1 en ambas paletas.
- El ICO se incrusta como recurso `#3`, que espera Wails. Se asignan también
  los iconos grande, pequeño y de clase de la ventana de Windows.
- `node scripts/test-windows-ui.mjs` compara los iconos nativos con el ICO
  píxel a píxel y comprueba bandeja, reapertura y recuperación tras caídas.
- `go test ./...`, `go vet ./...` y estados de frontend vacío, preparación,
  enlace activo y error.

El ejecutable se entrega como `dist/FileTransferEasy-1.0.3.exe` para conservar
la versión anterior mientras está abierta.

## Corrección de Windows — 14 de noviembre de 2026

- Wails actualizado de `v3.0.0-beta.11` a `v3.0.0`: recupera la WebView tras
  caídas del renderer o del proceso del navegador, que antes dejaban la ventana vacía.
- Eliminado el segundo `tray.Run()`: `SystemTray.New()` ya inicia el icono.
  Un arranque instrumentado con `WndProcInterceptor` pasó de cuatro ventanas
  nativas a tres al eliminar la creación extra del tray.
- JavaScript y CSS se sirven con tipos MIME explícitos, independientemente de
  las asociaciones del registro de Windows. La regresión simula `.js=text/csv`
  y `.css=application/octet-stream`: fallaba antes y pasa con la corrección.
- Los controles para añadir archivos se muestran desde el HTML inicial,
  mientras llega el estado del servidor.
- `node scripts/test-windows-ui.mjs`: WebView2 real con MIME incorrecto,
  opciones y estilos, ocultar/reabrir sin duplicados y recuperación tras
  `Page.crash` y `Browser.crash` manteniendo la misma sesión local.
- `go test ./...`, `go vet ./...` y estados de frontend vacío, preparación,
  enlace activo y error con un user-agent de Windows.

El controlador visual del escritorio no estaba disponible. Estas comprobaciones
usan el protocolo de diagnóstico de WebView2; no sustituyen una revisión manual
de los menús y del icono sobre la barra de tareas.

## Validación 1.0.1 — macOS y Linux

Realizada el 4 de octubre de 2026 desde Apple Silicon, macOS 27.2.
Los artefactos están generados; las comprobaciones nativas pendientes se indican abajo.

## Controles superados en 1.0.1

- `go vet ./internal/...`, `go test -race ./internal/...` y `go test -race .`.
  Regresiones de reapertura: omitir el ejecutable y resolver rutas de la segunda instancia.
- `swift scripts/test-ui.swift`: HTML/JavaScript real, arranque, estados,
  controles de copia/apertura/reintento, página pública y contraste de ambas paletas.
- `./scripts/test-native-macos.sh`: receptor AppKit con archivos y carpetas reales
  temporales, espacios, acentos y comillas; rechazo de texto, URL web y operaciones
  de movimiento; despacho del menú. Las rutas recibidas siguen apuntando al archivo
  original aunque AppKit descomponga Unicode.
- Compilación macOS universal, arquitecturas `arm64` y `x86_64`, versión `1.0.1`,
  mínimo `13.0` en plist y ambas órdenes `LC_BUILD_VERSION`.
- Firma ad hoc estricta de la app dentro del DMG y de la copia extraída a Descargas.
  Montaje de solo lectura, enlace a `/Applications` y checksum SHA-256.
- Compilación Linux AMD64 y ARM64 con Zig 0.15.2 y SDK oficial de Debian Bookworm.
- `python3 scripts/verify-linux.py`: formato DEB y TAR, ELF y arquitectura, cargador
  dinámico, GTK3/WebKitGTK 4.1, símbolos glibc compatibles con Debian 12, ausencia de RPATH al SDK local, permisos, entrada del
  lanzador, sintaxis y escape de rutas del instalador, checksums.
- Sintaxis del workflow y de los scripts Python; `git diff --check`.

## Comprobaciones de la versión anterior

En 1.0.0 se probó la transferencia real por Cloudflare:
`FTE_E2E=1 go test -race ./internal/app/ -run EndToEnd -v -timeout 5m`.
Pasaron la descarga individual y ZIP con comparación de bytes. El backend no ha
cambiado entre 1.0.0 y 1.0.1.

También se revisaron ambas interfaces en claro y oscuro, ventana de 820 × 560,
página pública de 320 px, selección nativa mediante ⌘O y ⇧⌘O, copia, QR, vista
pública, cancelación de transferencia y cancelación/reintento durante preparación.
No se observaron excepciones de JavaScript. En 1.0.1 se han simplificado los textos
sin cambiar la distribución de las vistas, salvo retirar el bloque de frases inicial.

Las regresiones internas cubren cancelación de descarga, arranque y DNS; DNS sin
verificar; caída del túnel; reintentos sin servidores anteriores y cierre definitivo.

## Comprobaciones pendientes

- Arrastre manual desde Finder sobre ventana, Dock y nuevo icono de la barra de menús.
- Recuperar la ventana desde el nuevo menú y el Dock conservando la sesión.
- Revisión visual y ejecución en un escritorio Linux.
- Ejecutar la nueva CI Linux: incluye instalación del DEB y prueba GTK/WebKit bajo
  Xvfb/DBus, archivo inicial, carpeta desde segunda instancia y cancelación.

El control del escritorio falló con `cgWindowNotFound` durante la revisión anterior;
esta sesión no dispone del controlador. La prueba AppKit comprueba el receptor,
pero no sustituye un arrastre manual sobre el icono del sistema.

La ejecución Intel y en macOS 13 necesita equipos con esas condiciones. La entrega
macOS usa firma ad hoc; no se ha realizado firma Developer ID ni notarización.

## Artefactos

Todos los instaladores, checksums y la `.app` extraída están en
`~/Downloads/FileTransferEasy-1.0.1/`. Las instrucciones están en
[MACOS_RELEASE.md](MACOS_RELEASE.md) y [LINUX_RELEASE.md](LINUX_RELEASE.md).
Cierra una versión anterior con «Salir» antes de abrir la nueva.

La copia de Descargas y la del DMG conservan una firma estricta válida. Documentos
está sincronizado mediante File Provider, que puede volver a añadir FinderInfo a
la `.app` de `dist/` y alterar su firma; usa el DMG o la copia de Descargas.

```text
4e5fd100c4ff0db50017e3840bd0b3db3310da54714c12f8167c1de4d059fd1c  FileTransferEasy-1.0.1-linux-amd64.deb
bf4f57f0c5b50918989017842077eece1a74a4d2f731716e9b9ca0a4acc62be9  FileTransferEasy-1.0.1-linux-amd64.tar.gz
feef9f21d150058030bcc11758c3555cbc83824fbf4ca69c4f2ea6eb323cc4f9  FileTransferEasy-1.0.1-linux-arm64.deb
ea860679c718d410651a14bc997f4993cb4cfb9a234bc432f65a8b7adcfb2e2f  FileTransferEasy-1.0.1-linux-arm64.tar.gz
6b72c665527c2313896c180c3f03e32601095161dc1ec1f5e5ef7f754de73103  FileTransferEasy-1.0.1.dmg
```
