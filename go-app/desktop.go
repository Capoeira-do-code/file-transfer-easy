package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/app"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/i18n"
)

// desktopBridge implements app.Native against Wails. It is created before the
// Wails application exists so it can be handed to the core, then wired up with
// attach once the window is built.
type desktopBridge struct {
	mu     sync.RWMutex
	wails  *application.App
	window *application.WebviewWindow
	core   *app.App

	tray        *trayHandles
	approvalURL string
}

// adoptTray hands the bridge the menu items it keeps in sync.
func (d *desktopBridge) adoptTray(handles *trayHandles) {
	d.mu.Lock()
	d.tray = handles
	d.mu.Unlock()
}

func (d *desktopBridge) attach(wails *application.App, window *application.WebviewWindow, core *app.App) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.wails = wails
	d.window = window
	d.core = core
}

func (d *desktopBridge) parts() (*application.App, *application.WebviewWindow) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.wails, d.window
}

func (d *desktopBridge) HandlesAccessRequests() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.tray != nil
}

func (d *desktopBridge) text(key string) string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.core == nil {
		return key
	}
	return i18n.Text(d.core.Access.Settings().Language, key)
}

// PickFiles opens the native multi-file picker.
func (d *desktopBridge) PickFiles() ([]string, error) {
	wails, window := d.parts()
	if wails == nil {
		return nil, nil
	}

	dialog := wails.Dialog.OpenFile().
		CanChooseFiles(true).
		CanChooseDirectories(false).
		SetTitle(d.text("Elige los archivos que quieres compartir"))
	if window != nil {
		dialog.AttachToWindow(window)
	}

	paths, err := dialog.PromptForMultipleSelection()
	if err != nil {
		return nil, err
	}
	return paths, nil
}

// PickFolder opens the native folder picker.
func (d *desktopBridge) PickFolder() (string, error) {
	wails, window := d.parts()
	if wails == nil {
		return "", nil
	}

	dialog := wails.Dialog.OpenFile().
		CanChooseFiles(false).
		CanChooseDirectories(true).
		SetTitle(d.text("Elige la carpeta que quieres compartir"))
	if window != nil {
		dialog.AttachToWindow(window)
	}

	return dialog.PromptForSingleSelection()
}

// PickUploadFolder selects the local destination for incoming files.
func (d *desktopBridge) PickUploadFolder() (string, error) {
	wails, window := d.parts()
	if wails == nil {
		return "", nil
	}
	dialog := wails.Dialog.OpenFile().CanChooseFiles(false).CanChooseDirectories(true).
		SetTitle(d.text("Dónde guardar los archivos recibidos"))
	if window != nil {
		dialog.AttachToWindow(window)
	}
	return dialog.PromptForSingleSelection()
}

// SetClipboard copies text to the system clipboard.
func (d *desktopBridge) SetClipboard(text string) bool {
	wails, _ := d.parts()
	if wails == nil {
		return false
	}
	return wails.Clipboard.SetText(text)
}

// MinimiseWindow minimises the window.
func (d *desktopBridge) MinimiseWindow() {
	if _, window := d.parts(); window != nil {
		window.Minimise()
	}
}

// HideWindow hides the window, leaving the app in the tray.
func (d *desktopBridge) HideWindow() {
	if _, window := d.parts(); window != nil {
		window.Hide()
	}
}

// ShowWindow brings the window back to the front from the tray.
func (d *desktopBridge) ShowWindow() {
	wails, window := d.parts()
	if window == nil {
		return
	}
	// Drops, access notifications and second instances arrive on background
	// goroutines. App.Show calls AppKit directly and must run on its thread.
	application.InvokeAsync(func() {
		if wails != nil {
			wails.Show()
		}
		window.Show()
		window.Restore()
		window.Focus()
	})
}

// AddDroppedPaths handles file-open events and native icon drops alike.
func (d *desktopBridge) AddDroppedPaths(paths []string) {
	d.mu.RLock()
	core := d.core
	d.mu.RUnlock()
	if core == nil || len(paths) == 0 {
		return
	}
	if err := core.AddPaths(paths); err != nil {
		core.Tracker.Logf("warn", "%s", err.Error())
	}
	d.ShowWindow()
}

// StateChanged keeps the tray summary in step with the app.
//
// It arrives on the broadcast goroutine, but updating a menu item reaches
// straight into AppKit/Win32 with no marshalling of its own, so the work has to
// be handed to the main thread explicitly. The dispatch is asynchronous on
// purpose: a modal file dialog owns the main thread while it is open, and
// waiting for it would stall the whole event stream behind it.
func (d *desktopBridge) StateChanged(summary app.Summary) {
	d.mu.RLock()
	tray := d.tray
	d.mu.RUnlock()

	if tray == nil {
		return
	}
	application.InvokeAsync(func() { tray.refresh(summary) })
}

// OpenInBrowser opens a URL in the user's default browser.
func (d *desktopBridge) OpenInBrowser(url string) error {
	wails, _ := d.parts()
	if wails == nil {
		return nil
	}
	return wails.Browser.OpenURL(url)
}

// Reveal shows a file or folder in the system file manager.
func (d *desktopBridge) Reveal(path string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", "-R", path).Start()
	case "windows":
		// explorer always exits non-zero here, so the error is not meaningful.
		exec.Command("explorer", "/select,"+filepath.Clean(path)).Start()
		return nil
	default:
		return exec.Command("xdg-open", filepath.Dir(path)).Start()
	}
}

// newUIToken mints the secret that guards the loopback UI server for this run.
func newUIToken() string {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		// Without randomness the UI server would be unguarded, so refuse to run.
		panic("no se pudo generar el token de la interfaz: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}

// The loopback UI does not serve the Wails HTTP runtime. Return resolved
// drops to Go through native IPC only, never a local HTTP add-paths route.
// WKWebView reports frame identity, WebView2 supplies both URLs, and
// WebKitGTK supplies only the top-level URI.
func trustedDropOrigin(origin *application.OriginInfo, uiURL string) bool {
	return origin != nil && origin.Origin == uiURL &&
		(origin.TopOrigin == "" || origin.TopOrigin == uiURL) &&
		(runtime.GOOS != "darwin" || origin.IsMainFrame)
}

func droppedPaths(message, token string) []string {
	raw, ok := strings.CutPrefix(message, "fte:drop:"+token+":")
	if !ok || token == "" {
		return nil
	}
	var paths []string
	if json.Unmarshal([]byte(raw), &paths) != nil {
		return nil
	}
	for _, path := range paths {
		if !filepath.IsAbs(path) || strings.ContainsRune(path, 0) {
			return nil
		}
	}
	return paths
}
