# macOS 1.3.0

Entrega de prueba para macOS 13 o superior. El ejecutable contiene arm64 y
x86_64, y la app usa WKWebView del sistema. No requiere instalar Python ni npm.

## Instalar y usar

1. Cierra la versión anterior con «Salir». Abre `FileTransferEasy-1.3.0.dmg` y arrastra la app a Aplicaciones.
2. Antes de añadir archivos, elige el tipo de enlace y los permisos. Puedes
   pedir contraseña, aprobación manual o ambas.
3. Arrastra los archivos o carpetas a la ventana, al Dock o al icono de la
   barra de menús. Cuando aparezca «Compartiendo», copia el enlace o amplía el QR.

En **Configuración → Internet** puedes elegir Cloudflare, Pinggy o localhost.run.
Cloudflare descarga `cloudflared` si es necesario. Si el enlace tarda en
publicarse, **Cambiar proveedor** permite probar otro servicio para esa sesión
sin cambiar tu elección predeterminada. El enlace y el QR locales se conservan.

**Solo red local** permite compartir sin internet en la misma subred IPv4
privada. La dirección local usa HTTP sin cifrado. Úsala en redes de confianza.

Mantén el equipo encendido y la app abierta. Al cerrar la ventana puedes
recuperarla desde la barra de menús. **Dejar de compartir** cancela las
transferencias e invalida el enlace. **Salir** cierra la aplicación.
Retirar archivos de la lista conserva los originales.

Este paquete tiene firma **ad hoc**, sin notarización ni Developer ID.
Gatekeeper puede bloquearlo en otros equipos. Mantén activas las protecciones
del sistema. Para instalar, utiliza la copia incluida en el DMG. En una
carpeta sincronizada, el proveedor de archivos puede añadir metadatos de
Finder a la copia de desarrollo de `dist/`.

Comprueba el checksum desde la carpeta que contiene el DMG:

```bash
shasum -a 256 -c FileTransferEasy-1.3.0.dmg.sha256
```

## Reproducir el build

Instala la versión de Go indicada en `go.mod` y las Command Line Tools de Xcode.
Desde `go-app`:

```bash
go run ./cmd/genicons
go vet ./internal/...
go test -race ./internal/...
swift scripts/test-ui.swift
bash scripts/test-native-macos.sh
python3 scripts/test-desktop-drop.py
bash scripts/build-macos.sh
```

El script acepta `ARCH=universal` (por defecto), `arm64` o `amd64`, y una versión
numérica `X.Y.Z`. macOS mínimo: `MACOSX_DEPLOYMENT_TARGET=13.0`. Un build fallido
conserva la app anterior y elimina su directorio temporal. Los diagnósticos del
compilador y la firma se muestran completos.

## Distribución pública posterior

Requiere una identidad **Developer ID Application** y credenciales de
notarización configuradas en tu llavero. No se guardan credenciales en el repo.
Sigue la [guía de Apple para notarizar software](https://developer.apple.com/documentation/security/notarizing-macos-software-before-distribution)
y su [flujo por línea de comandos](https://developer.apple.com/documentation/security/customizing-the-notarization-workflow).

La secuencia de release será:

1. Firmar la app con Developer ID, timestamp y hardened runtime; validar la firma.
2. Crear un ZIP con `ditto`, enviarlo mediante `xcrun notarytool submit --wait`
   usando un perfil de llavero y comprobar que Apple lo acepta.
3. Adjuntar el ticket a la app con `xcrun stapler staple` y validarlo.
4. Crear el DMG con esa app, firmarlo, enviarlo a notarización y adjuntar su ticket.
5. Validar app y DMG con `stapler validate`, comprobar Gatekeeper con
   `spctl --assess --type execute` y regenerar el checksum del DMG final.
6. Probar el paquete descargado en un Mac sin las credenciales de desarrollo.

Esta compilación local usa firma ad hoc. Se ha comprobado la presencia de ambas
arquitecturas en el binario universal y el arranque en Apple Silicon. Quedan
pendientes las pruebas en un Mac Intel y en la versión mínima de macOS 13.

Los controles realizados y los pendientes de esta entrega están registrados en
[VALIDATION.md](VALIDATION.md).
