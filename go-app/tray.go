package main

import (
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/app"
)

// buildTray puts the app in the macOS menu bar or the Windows notification
// area. The top of the menu is a live summary, so the user can see what is
// being shared and who is on it without opening the window at all.
func buildTray(wails *application.App, core *app.App, desktop *desktopBridge) {
	if buildNativeTray(wails, core, desktop) {
		return
	}
	// New starts the tray automatically when the application is running.
	// Calling Run again would create another native icon and leak the first.
	tray := wails.SystemTray.New()

	if runtime.GOOS == "darwin" {
		// A template icon adapts to light and dark menu bars automatically.
		if data := icon("tray-template.png"); data != nil {
			tray.SetTemplateIcon(data)
		}
	} else if data := icon("tray.png"); data != nil {
		tray.SetIcon(data)
	}

	menu := application.NewMenu()

	// Two read-only lines at the top: what is shared, and what is happening.
	// They are disabled because they are information, not actions.
	content := menu.Add("Nada compartido todavía")
	content.SetEnabled(false)
	activity := menu.Add("Listo")
	activity.SetEnabled(false)

	menu.AddSeparator()

	menu.Add("Abrir la ventana").OnClick(func(*application.Context) {
		desktop.ShowWindow()
	})

	openPage := menu.Add("Abrir el enlace")
	openPage.OnClick(func(*application.Context) {
		if err := core.OpenPublicPage(); err != nil {
			core.Tracker.Logf("warn", "%s", err.Error())
		}
	})

	copyLink := menu.Add("Copiar enlace")
	copyLink.OnClick(func(*application.Context) {
		if err := core.CopyLink(); err != nil {
			core.Tracker.Logf("warn", "%s", err.Error())
		}
	})

	copyLocal := menu.Add("Copiar enlace local")
	copyLocal.OnClick(func(*application.Context) {
		if err := core.CopyLocalLink(); err != nil {
			core.Tracker.Logf("warn", "%s", err.Error())
		}
	})

	menu.AddSeparator()

	// Adding from the tray matters because the window is often hidden.
	menu.Add("Añadir archivos…").OnClick(func(*application.Context) {
		desktop.ShowWindow()
		go func() {
			if err := core.AddFilesDialog(); err != nil {
				core.Tracker.Logf("warn", "%s", err.Error())
			}
		}()
	})
	menu.Add("Añadir carpeta…").OnClick(func(*application.Context) {
		desktop.ShowWindow()
		go func() {
			if err := core.AddFolderDialog(); err != nil {
				core.Tracker.Logf("warn", "%s", err.Error())
			}
		}()
	})

	menu.AddSeparator()

	start := menu.Add("Compartir")
	start.OnClick(func(*application.Context) {
		if err := core.BeginShare(); err != nil {
			core.Tracker.Logf("warn", "%s", err.Error())
		}
	})

	stop := menu.Add("Dejar de compartir")
	stop.OnClick(func(*application.Context) { go core.StopShare() })

	menu.Add("Salir").OnClick(func(*application.Context) {
		core.Close()
		wails.Quit()
	})

	for _, action := range []*application.MenuItem{openPage, copyLink, copyLocal, start, stop} {
		action.SetEnabled(false)
	}
	tray.SetMenu(menu)
	if runtime.GOOS == "darwin" {
		tray.OnClick(tray.ShowMenu)
	} else {
		tray.OnClick(func() { desktop.ShowWindow() })
	}

	desktop.adoptTray(&trayHandles{
		tray:      tray,
		content:   content,
		activity:  activity,
		copyLink:  copyLink,
		copyLocal: copyLocal,
		start:     start,
		openPage:  openPage,
		stop:      stop,
	})
	core.MarkDirty()
}

// trayHandles are the menu items the bridge keeps up to date.
type trayHandles struct {
	refreshNative func(app.Summary)
	tray          *application.SystemTray
	content       *application.MenuItem
	activity      *application.MenuItem
	copyLink      *application.MenuItem
	copyLocal     *application.MenuItem
	start         *application.MenuItem
	openPage      *application.MenuItem
	stop          *application.MenuItem
}

// refresh rewrites the summary lines and enables only the actions that can
// actually do something right now.
func (h *trayHandles) refresh(summary app.Summary) {
	if h == nil {
		return
	}
	if h.refreshNative != nil {
		h.refreshNative(summary)
		return
	}

	h.content.SetLabel(summary.ContentLine())
	h.activity.SetLabel(summary.ActivityLine())

	live := summary.Status == app.StatusLive && summary.URL != ""
	h.copyLink.SetEnabled(live)
	h.copyLocal.SetEnabled(summary.CanCopyLocal())
	h.openPage.SetEnabled(live || summary.CanCopyLocal())
	h.start.SetEnabled(summary.CanStart())
	if summary.Status == app.StatusError {
		h.start.SetLabel("Reintentar")
	} else {
		h.start.SetLabel("Compartir")
	}
	h.stop.SetEnabled(summary.CanStop())
	if summary.IsPreparing() {
		h.stop.SetLabel("Cancelar")
	} else {
		h.stop.SetLabel("Dejar de compartir")
	}

	h.tray.SetTooltip(summary.Tooltip())
}
