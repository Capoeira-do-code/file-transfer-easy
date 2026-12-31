<p align="center">
  <img src="docs/icono.png" alt="" width="90" height="90">
</p>

<h1 align="center">File Transfer Easy</h1>

<p align="center">
  Share files and folders from your computer with a link or QR code.<br>
  Anyone you invite can download files or send them back using just a browser.
</p>

<p align="center">
  <a href="#downloads">Download 1.3.3</a> ·
  <a href="#share-in-three-steps">Quick start</a> ·
  <a href="RELEASE_NOTES.md">Release notes</a> ·
  <a href="#development">Build from source</a> ·
  <a href="README.es.md" lang="es">Español</a>
</p>

## Downloads

| Platform | Download |
| --- | --- |
| **Windows x64** | [EXE installer](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-Setup-1.3.3.exe) · [Portable EXE](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-windows-amd64.exe) |
| **macOS 13 or later** | [Universal DMG for Apple Silicon and Intel](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3.dmg) |
| **Linux x64** (AMD64) | [DEB](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-amd64.deb) · [TAR.GZ](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-amd64.tar.gz) |
| **Linux ARM64** | [DEB](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-arm64.deb) · [TAR.GZ](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-linux-arm64.tar.gz) |

[All release files](https://github.com/Capoeira-do-code/file-transfer-easy/releases/tag/v1.3.3) · [SHA-256 checksums](https://github.com/Capoeira-do-code/file-transfer-easy/releases/download/v1.3.3/FileTransferEasy-1.3.3-SHA256SUMS.txt)

**Upgrading?** Quit the previous version from the system tray or menu bar before opening the new one.

- **Windows** requires WebView2. Both executables are unsigned.
- **macOS** users can drag the app from the DMG into Applications. The app has an ad hoc signature and is not notarized by Apple, so Gatekeeper may block it.
- **Linux** users can install the DEB with APT or extract the TAR.GZ and run `./install.sh` for a per-user installation. Both require GTK 3 and WebKitGTK 4.1.

## Share in three steps

1. Choose **Internet** or **Local network**. Under **Access**, you can require a password, approve each visitor, or use both options.
2. Drag files or folders into the window. The first item starts a sharing session.
3. Copy the link or enlarge the QR code for someone nearby to scan. Keep your computer awake and the app running until the transfer finishes.

![Home screen with a drop zone, network selector, access controls and an option to receive files](docs/desktop-en.png)

## Language and visitor approval

The app starts in Spanish. Click the gear, open **General → Idioma de la aplicación**, choose **English** and click **Guardar cambios**. The desktop and tray remember your choice. Visitors can use the language menu at the top of the shared page to override their browser’s preference. All 89 language options work offline. Some translations are machine-generated and may need corrections.

Turn on **Settings → Security → Approve each visitor** to get an **Accept** or **Reject** prompt by the tray or menu bar icon. The prompt shows the visitor’s IP address. If they enter a name, it appears alongside the IP. Dismissed requests remain available from the icon and the main window.

Accepting a request saves the name for that IP in **History**. A name you assign yourself takes priority. People can share an IP address, so every new session still needs approval.

<table>
  <tr><th>Desktop settings and tray prompt</th><th>Visitor’s browser</th></tr>
  <tr>
    <td align="center" width="69%"><img src="docs/language-en.png" alt="App language selector in General settings"><br><img src="docs/request-en.png" width="340" alt="Tray prompt showing a sample visitor name, IP, Reject and Accept buttons"></td>
    <td valign="middle"><img src="docs/gate-en.png" alt="Visitor waiting for approval with the option to enter their name"></td>
  </tr>
</table>

## From desktop to phone and back

On your computer, see who is connected, track each download, and cancel transfers. On a phone, browse folders, download individual files, or save several files as a ZIP.

<p align="center">
  <a href="docs/sesion.png"><img src="docs/sesion.png" width="74%" alt="Desktop session in dark mode showing a QR code, shared files and download progress"></a>
  <a href="docs/recibir.png"><img src="docs/recibir.png" width="22.6%" alt="Mobile browser with folder navigation, downloads and an upload form"></a>
</p>
<p align="center"><em>The transfer examples above use the Spanish interface with sample files, visitors and links.</em></p>

To collect files, enable **Receive files**. You can create a link even when your list is empty. **Incoming files join the shared list** and become available to other visitors who have access.

Choose **Stop sharing** to invalidate the link. Closing the window keeps the session running in the background.

## Internet or local network

**Over the internet**, choose Cloudflare, Pinggy or localhost.run in the internet settings. If the link fails or takes more than 30 seconds to become available, you can switch providers for that session. You get a new public address and keep the same local link and QR code. The provider handles your traffic and can see the contents of the transfer.

**On a local network**, devices on the same private IPv4 subnet can exchange files without internet access. Local links use unencrypted HTTP, so only use them on a trusted network.

<details>
<summary>Choosing a provider and switching during a session</summary>

<p>
  <a href="docs/proveedores.png"><img src="docs/proveedores.png" width="49%" alt="Selecting the default internet provider"></a>
  <a href="docs/cambiar-proveedor.png"><img src="docs/cambiar-proveedor.png" width="49%" alt="Switching providers while waiting for a link"></a>
</p>

[See the local link while the public address is being prepared](docs/publicacion.png)

</details>

## Desktop shortcuts

- **Windows** · After installing the app, select files in File Explorer and choose **Send to → File Transfer Easy**.
- **macOS** · Drop files onto the Dock or menu bar icon, even when the window is hidden.
- **Linux** · Choose **Open With** in your file manager. If your desktop hides the system tray, reopen the window from the app launcher.

![macOS menu bar icons for starting a session, sharing and accepting a drop](docs/barra-macos.png)

## Development

The [desktop app](go-app/) uses Go, Wails and the system webview. To build all seven packages on macOS, install the [build prerequisites](go-app/BUILDING.md) and run this command from the repository root.

```bash
bash go-app/scripts/build-all-macos.sh
```

The script runs the tests and writes the packages and SHA-256 checksums to `go-app/dist/`.

Further documentation in Spanish includes the [user guide](go-app/README.md), [platform-specific builds](go-app/BUILDING.md#compilaciones-individuales), [test results](go-app/VALIDATION.md) and [original Python version](docs/python.md).
