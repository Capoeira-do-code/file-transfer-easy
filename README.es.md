<p align="center">
  <img src="docs/icono.png" alt="" width="90" height="90">
</p>

<h1 align="center">File Transfer Easy</h1>

<p align="center">
  Comparte archivos y carpetas desde tu ordenador con un enlace o un código QR.<br>
  La otra persona solo necesita un navegador para descargar o enviarte archivos.
</p>

<p align="center">
  <a href="README.md" lang="en">English</a> ·
  <a href="#descargas">Descargar 1.3.3</a> ·
  <a href="go-app/README.md">Guía de uso</a> ·
  <a href="RELEASE_NOTES.md">Novedades</a> ·
  <a href="go-app/BUILDING.md">Compilación</a>
</p>

## Descargas

| Sistema | Descarga |
| --- | --- |
| **Windows x64** | [Instalador EXE](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-Setup-1.3.3.exe) · [EXE portable](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-windows-amd64.exe) |
| **macOS 13 o posterior** | [DMG universal · Apple Silicon e Intel](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3.dmg) |
| **Linux x64** (AMD64) | [DEB](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-amd64.deb) · [TAR.GZ](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-amd64.tar.gz) |
| **Linux ARM64** | [DEB](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-arm64.deb) · [TAR.GZ](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-arm64.tar.gz) |

[Versión 1.3.3 en GitHub](https://github.com/Capoeira-do-code/file-transfer-easy/releases/tag/v1.3.3) · [Sumas SHA-256](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-SHA256SUMS.txt) · [Instalación en macOS](go-app/MACOS_RELEASE.md) · [Instalación en Linux](go-app/LINUX_RELEASE.md)

Si vas a actualizar, pulsa **Salir** en la bandeja del sistema o en la barra de menús antes de abrir la nueva versión. Windows necesita WebView2. Los EXE se distribuyen sin firma y el DMG lleva firma ad hoc, sin notarización de Apple. El sistema puede mostrar un aviso o bloquear la apertura.

## Comparte en tres pasos

1. Elige **Internet** o **Red local**. En **Acceso** puedes pedir contraseña, aprobar a cada visitante o combinar ambas opciones.
2. Arrastra los archivos o carpetas a la ventana. El primer elemento inicia la sesión.
3. Pulsa **Copiar enlace** o **Ampliar QR**. Mantén el ordenador encendido y la app abierta hasta que termine la transferencia.

![Pantalla de inicio con la zona de arrastre, el selector de red y los controles de acceso y recepción](docs/inicio.png)

## Idioma y aprobación de visitantes

Elige una de las 89 opciones en **Configuración → General → Idioma de la aplicación** y pulsa **Guardar cambios**. El escritorio y la bandeja recuerdan tu elección. La página compartida detecta el idioma del navegador y permite cambiarlo desde el menú superior. Las traducciones funcionan sin conexión. Parte de los textos se ha traducido automáticamente y puede contener errores.

Activa **Configuración → Seguridad → Aprobar a cada visitante**. El aviso junto al icono de la bandeja o de la barra de menús permite **Aceptar** o **Rechazar**. Verás la IP y, si el visitante escribe su nombre, aparecerá junto a ella. Si cierras el aviso, puedes volver a abrirlo desde el icono o responder en la ventana principal.

Al aceptar se guarda el nombre para esa IP en **Historial**. Los nombres que hayas asignado tú tienen prioridad. Varias personas pueden compartir una IP, por lo que cada sesión nueva vuelve a pedir permiso.

## Del ordenador al móvil y de vuelta

En el ordenador puedes seguir cada descarga, ver quién está conectado y cancelar una transferencia. En el móvil puedes explorar carpetas, descargar un archivo o reunir varios en un ZIP.

<p align="center">
  <a href="docs/sesion.png"><img src="docs/sesion.png" width="74%" alt="Sesión en modo oscuro con el QR, los archivos y el progreso de las descargas"></a>
  <a href="docs/recibir.png"><img src="docs/recibir.png" width="22.6%" alt="Vista móvil para descargar o enviar archivos desde el navegador"></a>
</p>
<p align="center"><em>Las capturas muestran archivos, visitantes y enlaces de ejemplo.</em></p>

Para recoger documentos, activa **Recibir archivos**. Si la lista está vacía, pulsa **Crear enlace para recibir**. **Los archivos que recibas se añadirán a la lista compartida** y estarán disponibles para los demás visitantes con acceso.

Pulsa **Dejar de compartir** para cerrar el enlace. Cerrar la ventana mantiene la sesión activa en segundo plano.

## Internet o red local

**Por internet**, elige Cloudflare, Pinggy o localhost.run en **Configuración → Internet**. Si el enlace tarda más de 30 segundos o falla, puedes probar otro proveedor para esa sesión. Cambia la dirección pública y se conservan el enlace y el QR locales. [Consulta las condiciones de cada proveedor](go-app/README.md#elegir-el-proveedor-de-internet).

**En la misma red**, elige **Red local** para compartir sin conexión a internet entre equipos de la misma subred IPv4 privada. El enlace usa HTTP sin cifrado. Resérvalo para redes de confianza.

<details>
<summary>Ver la selección de proveedor y el cambio durante una sesión</summary>

<p>
  <a href="docs/proveedores.png"><img src="docs/proveedores.png" width="49%" alt="Selección del proveedor predeterminado"></a>
  <a href="docs/cambiar-proveedor.png"><img src="docs/cambiar-proveedor.png" width="49%" alt="Cambio de proveedor mientras se prepara un enlace"></a>
</p>

[Pantalla de publicación con el enlace local disponible](docs/publicacion.png)

</details>

## Accesos rápidos

- **Windows** · Con el instalador, selecciona archivos en el Explorador y usa **Enviar a → File Transfer Easy**.
- **macOS** · Suelta archivos sobre el Dock o el icono de la barra de menús, incluso con la ventana oculta.
- **Linux** · Elige **Abrir con** en el gestor de archivos. Si tu escritorio oculta la bandeja, vuelve a abrir la app desde el lanzador.

![Estados de la barra de menús de macOS al preparar, compartir o recibir archivos](docs/barra-macos.png)

## Desarrollo

La [aplicación de escritorio](go-app/) utiliza Go y Wails con la vista web del sistema. Para generar los siete paquetes desde macOS, instala los [requisitos de compilación](go-app/BUILDING.md) y ejecuta este comando desde la raíz del repositorio.

```bash
bash go-app/scripts/build-all-macos.sh
```

El script ejecuta las pruebas y deja los instaladores y las sumas SHA-256 en `go-app/dist/`.

[Compilar por plataforma](go-app/BUILDING.md#compilaciones-individuales) · [Pruebas realizadas](go-app/VALIDATION.md) · [Versión original en Python](docs/python.md)
