# File Transfer Easy 1.3.3

**Approve visitors from the tray or menu bar.** See the requesting IP address, watch the name appear if the visitor enters one, and choose **Accept** or **Reject** without opening the main window.

<p align="center">
  <img src="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.3/docs/request-en.png" width="390" alt="An example request showing a name, IP address and the Reject and Accept buttons">
</p>

## Downloads

| Platform | Download |
| --- | --- |
| **Windows x64** | [EXE installer](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-Setup-1.3.3.exe) · [Portable EXE](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-windows-amd64.exe) |
| **macOS 13 or later** | [Universal DMG for Apple Silicon and Intel](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3.dmg) |
| **Linux x64** (AMD64) | [DEB](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-amd64.deb) · [TAR.GZ](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-amd64.tar.gz) |
| **Linux ARM64** | [DEB](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-arm64.deb) · [TAR.GZ](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-arm64.tar.gz) |

[SHA-256 checksums](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-SHA256SUMS.txt) · [Quick start](https://github.com/Capoeira-do-code/file-transfer-easy/blob/v1.3.3/README.md#share-in-three-steps) · [Guía en español](https://github.com/Capoeira-do-code/file-transfer-easy/blob/v1.3.3/README.es.md) · [Changes since 1.3.2](https://github.com/Capoeira-do-code/file-transfer-easy/compare/v1.3.2...v1.3.3)

## What changed

- **Choose a language.** Open the gear menu, go to **General → Idioma de la aplicación**, select a language and click **Guardar cambios**. The desktop and tray remember your selection. Visitors can change the language detected by their browser independently.
- **Review requests in order.** Enable **Settings → Security → Approve each visitor**. If you dismiss the prompt, reopen it from the icon or use the main window.
- **Recognize returning visitors.** Accepting saves the submitted name for that IP. Your own aliases take priority. Rejecting a request leaves saved names unchanged. Each new session still requires approval, even on a known IP.

All 89 language options are bundled with the app and work offline. Some translations are machine-generated and may contain errors. Technical diagnostics may still appear in Spanish or English.

<p align="center">
  <a href="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.3/docs/sesion.png"><img src="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.3/docs/sesion.png" width="74%" alt="Shared files, a QR code and transfer progress on the desktop"></a>
  <a href="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.3/docs/recibir.png"><img src="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.3/docs/recibir.png" width="22.6%" alt="Downloads and uploads in a mobile browser"></a>
</p>

## Installation

Quit the previous version from the system tray or menu bar before updating.

- **Windows x64** · Run the installer or open the portable EXE. Both require WebView2 and are unsigned.
- **macOS 13 or later** · Open the DMG and drag the app into Applications. The app has an ad hoc signature and is not notarized by Apple. Gatekeeper may block it.
- **Linux** · Install your DEB with APT or extract the TAR.GZ and run `./install.sh`. Both require GTK 3 and WebKitGTK 4.1.

---

# File Transfer Easy 1.3.2

**This update fixes Linux installation on AMD64 and ARM64.** If the 1.3.1 DEB failed while unpacking `README.txt`, install the matching 1.3.2 package below. The package now creates each directory before installing its files.

## Downloads

| Platform | Download |
| --- | --- |
| **Windows x64** | [EXE installer](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.2/FileTransferEasy-Setup-1.3.2.exe) · [Portable EXE](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.2/FileTransferEasy-1.3.2-windows-amd64.exe) |
| **macOS 13 or later** | [Universal DMG for Apple Silicon and Intel](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.2/FileTransferEasy-1.3.2.dmg) |
| **Linux x64** (AMD64) | [DEB](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.2/FileTransferEasy-1.3.2-linux-amd64.deb) · [TAR.GZ](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.2/FileTransferEasy-1.3.2-linux-amd64.tar.gz) |
| **Linux ARM64** | [DEB](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.2/FileTransferEasy-1.3.2-linux-arm64.deb) · [TAR.GZ](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.2/FileTransferEasy-1.3.2-linux-arm64.tar.gz) |

[SHA-256 checksums](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.2/FileTransferEasy-1.3.2-SHA256SUMS.txt) · [Quick start](https://github.com/Capoeira-do-code/file-transfer-easy/blob/v1.3.2/README.md#share-in-three-steps) · [Guía en español](https://github.com/Capoeira-do-code/file-transfer-easy/blob/v1.3.2/README.es.md) · [Changes since 1.3.1](https://github.com/Capoeira-do-code/file-transfer-easy/compare/v1.3.1...v1.3.2)

## What changed

- **Linux** packages now include parent directories. The local verifier checks the archive order, and GitHub Actions installs the DEBs on both architectures.
- **Windows** tests now keep the recipient window visible while checking theme changes and file transfers in WebView2. This changes the test setup only.
- **Documentation** now opens in English, with a Spanish version available from the top of the README.

<p align="center">
  <a href="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.2/docs/sesion.png"><img src="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.2/docs/sesion.png" width="74%" alt="Shared files, a QR code and transfer progress on the desktop"></a>
  <a href="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.2/docs/recibir.png"><img src="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.2/docs/recibir.png" width="22.6%" alt="Downloads and uploads in a mobile browser"></a>
</p>

## Installation

Quit the previous version from the system tray or menu bar before updating.

- **Windows x64** · Run the installer or open the portable EXE. Both require WebView2 and are unsigned.
- **macOS 13 or later** · Open the DMG and drag the app into Applications. The app has an ad hoc signature and is not notarized by Apple. Gatekeeper may block it.
- **Linux** · Install your DEB with APT or extract the TAR.GZ and run `./install.sh`. Both require GTK 3 and WebKitGTK 4.1.

---

# File Transfer Easy 1.3.1

Comparte una carpeta con un enlace o un QR y recibe archivos desde el navegador del móvil. En la **versión 1.3.1** puedes usar tu red local o elegir entre tres proveedores de internet. El icono del Dock también conserva el tamaño de las aplicaciones de macOS al arrancar.

## Descargas

| Sistema | Descarga |
| --- | --- |
| **Windows x64** | [Instalador EXE](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.1/FileTransferEasy-Setup-1.3.1.exe) · [EXE portable](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.1/FileTransferEasy-1.3.1-windows-amd64.exe) |
| **macOS 13 o posterior** | [DMG universal · Apple Silicon e Intel](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.1/FileTransferEasy-1.3.1.dmg) |
| **Linux x64** (AMD64) | [DEB](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.1/FileTransferEasy-1.3.1-linux-amd64.deb) · [TAR.GZ](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.1/FileTransferEasy-1.3.1-linux-amd64.tar.gz) |
| **Linux ARM64** | [DEB](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.1/FileTransferEasy-1.3.1-linux-arm64.deb) · [TAR.GZ](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.1/FileTransferEasy-1.3.1-linux-arm64.tar.gz) |

[Sumas SHA-256 de los siete paquetes](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.1/FileTransferEasy-1.3.1-SHA256SUMS.txt) · [Guía de uso](https://github.com/Capoeira-do-code/file-transfer-easy/blob/v1.3.1/go-app/README.md) · [Ver cambios desde 1.1.0](https://github.com/Capoeira-do-code/file-transfer-easy/compare/v1.1.0...v1.3.1)

## Novedades desde la última versión publicada

- **Red local sin internet.** Elige la red antes de añadir archivos. Los equipos de la misma subred IPv4 privada pueden usar el enlace local y su QR. Usa esta opción en una red de confianza porque el enlace utiliza HTTP sin cifrado.
- **Tres proveedores de internet.** Elige Cloudflare, Pinggy o localhost.run. Si falla el enlace o pasan 30 segundos, puedes cambiar de proveedor para esa sesión sin perder el QR local.
- **Envíos desde el móvil.** Abre un enlace para recibir archivos y revisa el progreso en el escritorio. Los archivos recibidos también estarán disponibles para las demás personas con acceso a la sesión.
- **Accesos rápidos.** En Windows, el instalador añade **Enviar a → File Transfer Easy** al Explorador. En macOS, puedes soltar archivos en la barra de menús aunque la ventana esté oculta.

![Sesión en el escritorio con enlaces de internet y red local, QR y progreso de las descargas](https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.1/docs/sesion.png)

<p align="center">
  <a href="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.1/docs/proveedores.png"><img src="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.1/docs/proveedores.png" width="49%" alt="Elegir el proveedor de internet"></a>
  <a href="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.1/docs/cambiar-proveedor.png"><img src="https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.1/docs/cambiar-proveedor.png" width="49%" alt="Cambiar de proveedor durante la espera"></a>
</p>

Las capturas usan datos de ejemplo. [Ver la página del móvil](https://raw.githubusercontent.com/Capoeira-do-code/file-transfer-easy/v1.3.1/docs/recibir.png).

## Instalación

Si ya tienes File Transfer Easy, pulsa **Salir** en la bandeja del sistema o la barra de menús antes de actualizar.

- **Windows x64** · Ejecuta el instalador o abre el portable. Ambos requieren WebView2 y se distribuyen sin firma Authenticode.
- **[macOS 13 o posterior](https://github.com/Capoeira-do-code/file-transfer-easy/blob/v1.3.1/go-app/MACOS_RELEASE.md)** · Abre el DMG y arrastra la app a Aplicaciones. La firma es ad hoc, sin notarización de Apple. Gatekeeper puede bloquear la apertura.
- **[Linux](https://github.com/Capoeira-do-code/file-transfer-easy/blob/v1.3.1/go-app/LINUX_RELEASE.md)** · Instala el DEB de tu arquitectura con APT o extrae el TAR.GZ y ejecuta `./install.sh` para instalar en tu cuenta. Necesitas GTK3 y WebKitGTK 4.1.

---

# File Transfer Easy 1.3.0

- Elige **Cloudflare**, **Pinggy** o **localhost.run** en **Configuración →
  Internet**. Las tres opciones se pueden usar gratis sin crear una cuenta.
- Si el proveedor falla o tarda 30 segundos, puedes seguir esperando o probar
  otro servicio. El cambio requiere confirmación y solo se aplica a esa sesión.
  Marca **No volver a mostrar** para ocultar el aviso. Puedes reactivarlo en
  ajustes o usar **Cambiar proveedor** cuando lo necesites.
- El enlace y el QR locales siguen funcionando al cambiar de proveedor. Cada
  túnel usa un enlace público nuevo y sus propios permisos de visitante.
- La app comprueba que la dirección HTTPS llega a tu sesión antes de permitir
  copiar el enlace. El navegador puede recibir la página comprimida para
  reducir la espera en conexiones lentas.

[Comparar servicios y límites](go-app/README.md#elegir-el-proveedor-de-internet) · [Ver el aviso](docs/cambiar-proveedor.png) · [Pruebas](go-app/VALIDATION.md)

---

# File Transfer Easy 1.2.1

- La comprobación de la dirección pública continúa en segundo plano mientras
  Cloudflare publica el nombre. La ventana muestra la fase y el tiempo de
  espera. Cuando hay red local, ya puedes copiar su enlace y ampliar el QR.
- Elige **Internet** o **Red local** directamente en la pantalla de inicio.
  Durante una sesión pública puedes alternar entre el QR de internet y el local.
- En macOS puedes soltar archivos y carpetas sobre el icono de la barra de
  menús hasta el borde superior de la pantalla. La ventana reaparece si estaba
  oculta. El menú incluye acciones para compartir, copiar, cancelar y reintentar.
- En Windows el instalador añade **Enviar a → File Transfer Easy** al Explorador.
- Se corrige el cierre del puerto si el túnel falla justo al arrancar.

[Guía de uso](go-app/README.md) · [Pruebas realizadas](go-app/VALIDATION.md)

---

# File Transfer Easy 1.2.0

Versión de trabajo para Windows x64, macOS universal y Linux AMD64 y ARM64.

- La ventana de inicio muestra el tipo de enlace, los permisos y la recepción
  de archivos antes de compartir. Hay vistas clara y oscura, un QR ampliable y
  un panel de actividad con el progreso de cada transferencia.
- El modo **Solo red local** permite compartir en una subred IPv4 privada sin
  iniciar Cloudflare. El enlace usa HTTP sin cifrado. Usa una red de confianza.
- La página del navegador agrupa carpetas, ofrece búsqueda y permite revisar
  los archivos seleccionados antes de enviarlos desde el móvil o el ordenador.
- Se corrigen el arrastre de archivos a la ventana y un cierre inesperado
  de macOS al recuperar la ventana. Los enlaces caducados dejan de mostrar el QR.
- Se controlan los nombres duplicados al crear un ZIP, la interrupción de las
  transferencias y los fallos al preparar un enlace de internet.
- En Windows, el desinstalador conserva los archivos recibidos. En Linux se
  corrige la instalación en rutas con espacios y caracteres especiales.

[Guía de uso](go-app/README.md) · [Compilación y verificación](go-app/BUILDING.md)

---

# File Transfer Easy 1.1.0

Publicada el 14 de noviembre de 2026.

## Novedades

- Interfaz compacta, con menos textos auxiliares y controles de uso directo.
- Temas claro y oscuro sincronizados entre la app y las páginas públicas abiertas.
- Ajustes de uso, seguridad, recepción e historial que se conservan entre sesiones.
- Contraseñas para archivos, carpetas o toda la página. Los archivos de una carpeta
  heredan su contraseña salvo que tengan una propia.
- Subidas configurables, con carpeta de destino y límite de tamaño. También se
  pueden crear enlaces sólo para recibir archivos.
- Historial de visitantes con nombres asociados a las IP.
- Bloqueo de IP, con revocación de permisos y cancelación de transferencias activas.
- Aprobación o rechazo de visitantes desde la app.
- Errores que muestran el motivo concreto del fallo.
- Correcciones de Windows: ventana vacía, elementos duplicados en la bandeja y
  sustitución de la «W» por el icono de File Transfer Easy en la barra de tareas.

## Descargas

| Plataforma | Archivo |
| --- | --- |
| Windows x64 — instalador | [FileTransferEasy-Setup-1.1.0.exe](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-Setup-1.1.0.exe) |
| Windows x64 — portable | [FileTransferEasy-1.1.0-windows-amd64.exe](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-1.1.0-windows-amd64.exe) |
| macOS — universal, Intel y Apple Silicon | [FileTransferEasy-1.1.0.dmg](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-1.1.0.dmg) |
| Linux AMD64 — Debian/Ubuntu | [FileTransferEasy-1.1.0-linux-amd64.deb](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-1.1.0-linux-amd64.deb) |
| Linux ARM64 — Debian/Ubuntu | [FileTransferEasy-1.1.0-linux-arm64.deb](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-1.1.0-linux-arm64.deb) |
| Linux AMD64 — archivo con instalador por usuario | [FileTransferEasy-1.1.0-linux-amd64.tar.gz](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-1.1.0-linux-amd64.tar.gz) |
| Linux ARM64 — archivo con instalador por usuario | [FileTransferEasy-1.1.0-linux-arm64.tar.gz](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-1.1.0-linux-arm64.tar.gz) |
| Fuentes utilizadas para las compilaciones | [FileTransferEasy-1.1.0-source.zip](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-1.1.0-source.zip) |

Cada paquete incluye un archivo `.sha256` correspondiente en los adjuntos de la
release. También están disponibles las
[sumas SHA-256 conjuntas](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-1.1.0-SHA256SUMS.txt),
el [manifiesto de archivos](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-1.1.0-artifacts.json)
y el [informe de validación](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.1.0/FileTransferEasy-1.1.0-validation.json).

## Instalación y actualización

**Cierra la versión anterior con «Salir» desde la bandeja del sistema antes de
abrir la nueva.**

- **Windows:** ejecuta el instalador o abre el portable. Se necesita el runtime
  WebView2.
- **macOS:** abre el DMG y arrastra la app a Aplicaciones. El paquete universal
  sirve para Intel y Apple Silicon y requiere macOS 13 o posterior. Lleva firma
  ad hoc, sin notarización de Apple; Gatekeeper puede bloquearlo al abrirlo en
  otro equipo. Consulta la [guía de macOS](https://github.com/Capoeira-do-code/file-transfer-easy/blob/main/go-app/MACOS_RELEASE.md).
- **Linux:** elige tu arquitectura. En Debian 12 o Ubuntu 24.04 y posteriores,
  instala el DEB con `sudo apt install ./FileTransferEasy-1.1.0-linux-amd64.deb`
  (usa `arm64` si corresponde). El TAR.GZ incluye un instalador por usuario.
  Se necesitan GTK3 y WebKitGTK 4.1; la bandeja depende del entorno de escritorio.

La primera vez que compartas archivos, la app descarga `cloudflared` si no está
disponible.

## Comprobaciones realizadas

- Pruebas de acceso, contraseñas, aprobación de visitantes, descargas individuales
  y ZIP, y subidas reales mediante Cloudflare.
- Pruebas de la ventana, el ciclo de vida de la bandeja, los ajustes y las
  transferencias con WebView2 en Windows.
- Pruebas de Go y `go vet`; detector de carreras en Ubuntu y macOS.
- Compilación universal de macOS y comprobaciones de interfaz y recepción nativa:
  [ejecución de GitHub Actions completada correctamente](https://github.com/Capoeira-do-code/file-transfer-easy/actions/runs/43573901266).
- Verificación de los paquetes Linux AMD64/ARM64, dependencias, permisos y sumas
  SHA-256. La validación local de Linux fue estructural, sin ejecutar un escritorio
  Linux en este equipo.

La preparación y validación de esta entrega se completó en aproximadamente una hora.
