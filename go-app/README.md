# File Transfer Easy 1.3.3

Comparte y recibe archivos desde Windows, macOS o Linux. Quien recibe el enlace
solo necesita un navegador. Los archivos se leen desde tu equipo a medida que
se descargan, así que debe permanecer encendido y conectado.

Esta carpeta contiene la aplicación actual en Go. La versión original en Python
se conserva en la raíz del repositorio.

## Compartir

1. Elige **Internet** o **Red local** antes de añadir archivos. Revisa **Acceso** y
   **Recibir archivos** en la pantalla de inicio.
2. Arrastra archivos o carpetas a la ventana, o usa **Añadir archivos** y
   **Añadir carpeta**. Al añadir el primer elemento se crea el enlace.
3. Pulsa el icono de apertura junto a la dirección para verla en tu navegador. Usa
   **Copiar enlace** o **Ampliar QR** para abrirla en otro dispositivo.
4. En **Actividad** puedes consultar el progreso de las transferencias,
   cancelarlas y ver quién ha abierto el enlace.

Cerrar la ventana mantiene la sesión en la bandeja del sistema o la barra de
menús. **Dejar de compartir** interrumpe las transferencias e invalida el
enlace, pero conserva la lista para que puedas volver a compartirla. **Salir**
cierra la aplicación. La lista se vacía al salir y los originales siguen en el
disco.

### Elegir el tipo de enlace

| Opción | Cuándo usarla | Cómo funciona |
| --- | --- | --- |
| **Público por internet** | Para dispositivos en redes distintas. Es la opción inicial. | La app abre un túnel a través del servicio seleccionado y verifica el recorrido por HTTPS antes de habilitar la copia del enlace público. |
| **Solo red local** | Para dispositivos de la misma subred IPv4 privada. | La app escucha en la dirección local seleccionada y rechaza conexiones desde fuera de esa subred. Funciona sin internet ni túnel. |

**Los enlaces locales usan HTTP sin cifrado.** Úsalos en redes de confianza.
En modo público también puedes copiar la dirección de **Red local** si aparece,
incluso si falla el túnel. Para cambiar el tipo de enlace, deja de compartir primero.

### Elegir el proveedor de internet

En **Configuración → Internet**, elige el servicio predeterminado y pulsa
**Guardar cambios**. La selección se aplicará al próximo enlace. Los tres
servicios tienen una modalidad gratuita sin registro. El proveedor elegido
gestiona el tráfico HTTPS y puede ver el contenido de la transferencia.
Para archivos sensibles, cifra los archivos antes de compartirlos.

| Servicio | Qué conviene saber |
| --- | --- |
| [Cloudflare](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/) | Opción inicial. La app descarga `cloudflared` si hace falta. Puede tardar varios minutos en publicar la dirección. |
| [Pinggy](https://pinggy.io/help/) | Hasta 60 minutos por enlace. El navegador muestra un [aviso inicial](https://pinggy.io/docs/http_tunnels/screening/) que puede incluir la IP pública del remitente. Si confías en el enlace, pulsa **Enter site** para continuar. |
| [localhost.run](https://localhost.run/docs/free-tier) | La dirección puede cambiar. El ancho de banda se comparte con otros usuarios y las descargas pueden ser lentas. |

Pinggy y localhost.run usan el cliente SSH integrado. La app verifica la
identidad del servidor y no necesita tus claves SSH. Algunas redes bloquean
las conexiones SSH, incluso en los puertos 443 (Pinggy) o 22 (localhost.run).

### Si aparece «Esperando a Cloudflare»

El túnel puede estar conectado mientras Cloudflare todavía publica la dirección
en DNS. La app espera hasta 15 minutos. Si ningún servidor DNS responde en
los primeros 30 segundos, muestra un error. Puedes ocultar la ventana y seguir
añadiendo archivos. Si estás en la misma red, usa **Copiar enlace local** o
amplía el **QR local**.

- Si el servicio falla o pasan 30 segundos, la app muestra un aviso una vez
  por intento. Puedes **Seguir esperando** o elegir otro servicio y confirmar
  con **Probar**. Si se publica el enlace, el aviso se cierra.
- **Cambiar proveedor** está disponible durante la espera y después de un
  fallo. Afecta solo a esa sesión. Se cierra el túnel anterior y se crea un
  enlace público nuevo. El enlace local y su QR se conservan.
- Marca **No volver a mostrar** para ocultar los avisos. Puedes volver a
  activar **Sugerir otros proveedores** en **Configuración → Internet**.
  El botón manual sigue disponible aunque ocultes el aviso.
- **Reintentar** crea otra sesión con el proveedor predeterminado y también
  renueva el enlace local. **Cancelar** cierra toda la sesión.

[Ver el aviso](../docs/cambiar-proveedor.png) · [Ver los ajustes](../docs/proveedores.png)

### Acceso y descargas

- De forma predeterminada, cualquiera con el enlace puede acceder. En
  **Configuración → Seguridad** puedes exigir contraseña, aprobar a cada
  visitante o combinar ambas opciones. Puedes **Aceptar** o **Rechazar**
  desde el aviso de la bandeja o la barra de menús. Si lo cierras, la solicitud
  sigue disponible en el menú del icono y en la ventana principal. El aviso
  muestra la IP y se actualiza si el visitante escribe un nombre. Al aceptar,
  el nombre se asocia a la IP sin sustituir el que hayas asignado tú. El permiso
  solo sirve para esa sesión.
- Con el menú **…** o el botón derecho puedes proteger un archivo o carpeta,
  mostrarlo en el gestor de archivos o quitarlo de la lista. La contraseña
  propia de un archivo tiene prioridad sobre la de su carpeta.
- La página compartida muestra las subcarpetas y permite buscar por nombre o
  ruta a partir de ocho archivos. El ZIP incluye todos los archivos disponibles
  para ese visitante, aunque la búsqueda oculte algunos.
- En **Historial** puedes buscar por nombre o IP, asignar nombres y bloquear
  direcciones. El bloqueo revoca los permisos de esa IP y cancela sus
  transferencias. Quitar a alguien de la lista de visitantes no bloquea su IP.

### Idioma

En **Configuración → General → Idioma de la aplicación** puedes elegir entre
89 opciones. Pulsa **Guardar cambios** para aplicar el idioma al escritorio y
la bandeja. La página del visitante detecta el idioma del navegador y tiene su
propio selector. Las traducciones vienen incluidas con la app. Algunos textos
se han traducido automáticamente y pueden contener errores.

### Recibir archivos

En **Configuración → Recepción**, permite que los visitantes envíen archivos,
elige la carpeta de destino y fija el tamaño máximo del envío completo.
Para empezar con una lista vacía, guarda los cambios y pulsa
**Crear enlace para recibir**.

**Los archivos recibidos se añaden a la lista compartida.** Los demás visitantes
con acceso al enlace podrán descargarlos. Mientras la recepción esté activa,
vaciar la lista mantiene el enlace abierto.

En el navegador puedes elegir o arrastrar hasta 64 archivos por envío, revisar
el tamaño total, quitar elementos y pulsar **Enviar**. Si ya existe un archivo
con el mismo nombre, se guarda la nueva copia con un sufijo numérico.

## Atajos y bandeja

| Acción | Windows y Linux | macOS |
| --- | --- | --- |
| Añadir archivos | Ctrl + O | ⌘O |
| Añadir carpeta | Ctrl + Mayús + O | ⇧⌘O |
| Configuración | Ctrl + , | ⌘, |

En **macOS**, arrastra archivos o carpetas al Dock o al icono de las dos flechas
en la barra de menús. El signo **+** indica que puedes soltarlos. Un punto hueco
indica que se está preparando el enlace. El punto sólido indica una sesión
disponible. Abre el menú para comprobar si es pública o local, copiar el enlace
o detener la sesión.

En **Windows** usa **Enviar a → File Transfer Easy** si instalaste la aplicación.
También puedes soltar archivos sobre el ejecutable o su acceso directo.
En **Linux**, usa **Abrir con** o un lanzador compatible con arrastre. Si el
escritorio no muestra la bandeja, vuelve a abrir la app desde el lanzador.

## Datos guardados

El tema claro u oscuro se aplica a la ventana y a la página compartida.
Los ajustes, el historial y los hashes de contraseñas con sal (PBKDF2)
se guardan en `access.json`. Los permisos del navegador se revocan al detener
la sesión. La carpeta de datos depende del sistema.

| Sistema | Carpeta |
| --- | --- |
| Windows | `%APPDATA%\FileTransferEasy` |
| macOS | `~/Library/Application Support/FileTransferEasy` |
| Linux | `$XDG_CONFIG_HOME/FileTransferEasy` o `~/.config/FileTransferEasy` |

## Compilación y desarrollo

[BUILDING.md](BUILDING.md) detalla cómo generar y verificar el instalador y el
portable de Windows x64, el DMG universal de macOS y los paquetes DEB y TAR.GZ
de Linux AMD64 y ARM64. Los resultados se guardan en `dist/`. Antes de actualizar,
pulsa **Salir** en la bandeja. El DMG local lleva firma ad hoc, sin notarización
de Apple.

La ventana usa Wails v3 con WebView2 en Windows, WKWebView en macOS y WebKitGTK
4.1 con GTK3 en Linux. Tanto [la ventana](frontend/) como [la página compartida](public/)
usan HTML, CSS y JavaScript incluidos en el ejecutable. El [servidor de control](internal/uiserver/)
escucha en `127.0.0.1` con un token propio y envía el estado por SSE. El
[servidor de archivos](internal/publicweb/) atiende a los visitantes bajo
`/s/<token>/` en otro puerto.

Usa la versión de Go indicada en [go.mod](go.mod) y ejecuta estos comandos
desde `go-app/`.

```bash
go run ./cmd/genicons
go test -race ./internal/...

# Windows y macOS
go run .
go test ./...

# Linux con GTK3
go run -tags gtk3 .
go test -tags gtk3 ./...
```

La prueba de arrastre usa una sesión gráfica y una red de prueba local.
Las pruebas en JavaScript requieren Node.js 22 o superior. La prueba de
transferencias usa WebView2 en Windows y Chrome en macOS y Linux. Puedes
indicar la ruta del ejecutable de Chrome con `CHROME_BIN`.

```bash
python3 scripts/test-desktop-drop.py

# macOS
swift scripts/test-ui.swift
bash scripts/test-native-macos.sh

# Windows
node scripts/test-windows-ui.mjs

# Transferencias en dos ventanas con datos temporales
node scripts/test-sharing-features.mjs
```

Cada prueba opcional abre un túnel público real con archivos de prueba.
Están desactivadas por defecto. Ejecuta la correspondiente al servicio que
quieras comprobar.

```bash
FTE_E2E=cloudflare go test ./internal/app -run EndToEnd -count=1 -v -timeout 20m
FTE_E2E=pinggy go test ./internal/app -run EndToEnd -count=1 -v -timeout 5m
FTE_E2E=localhost.run go test ./internal/app -run EndToEnd -count=1 -v -timeout 5m
```
