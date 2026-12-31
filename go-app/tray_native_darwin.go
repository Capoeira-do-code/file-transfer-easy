package main

/*
#cgo CFLAGS: -mmacosx-version-min=13.0
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
#include "tray_native_darwin.h"
*/
import "C"

import (
	"encoding/json"
	"unsafe"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/app"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// These handlers are installed before the status item is created, then remain
// immutable. Native callbacks queue work so drag tracking never waits on Go.
var nativeTrayAction func(int)
var nativeTrayDrop func([]string)
var nativeTrayRespond func(string, bool)

//export fteTrayRespond
func fteTrayRespond(id *C.char, accept C.int) {
	if nativeTrayRespond != nil {
		go nativeTrayRespond(C.GoString(id), accept != 0)
	}
}

//export fteTrayAction
func fteTrayAction(action C.int) {
	if nativeTrayAction != nil {
		go nativeTrayAction(int(action))
	}
}

//export fteTrayDrop
func fteTrayDrop(payload *C.char) {
	var paths []string
	if json.Unmarshal([]byte(C.GoString(payload)), &paths) == nil && len(paths) > 0 && nativeTrayDrop != nil {
		go nativeTrayDrop(paths)
	}
}

func buildNativeTray(wails *application.App, core *app.App, desktop *desktopBridge) bool {
	data := icon("tray-template.png")
	if len(data) == 0 {
		return false
	}
	nativeTrayDrop = desktop.AddDroppedPaths
	nativeTrayRespond = func(id string, accept bool) {
		if err := core.Access.Respond(id, accept); err != nil {
			core.Tracker.Logf("warn", "%s", err.Error())
			core.MarkDirty()
			desktop.ShowWindow()
		}
	}
	nativeTrayAction = func(action int) {
		var err error
		switch action {
		case C.FTEOpenWindow:
			desktop.ShowWindow()
		case C.FTEOpenLink:
			err = core.OpenPublicPage()
		case C.FTECopyLink:
			err = core.CopyLink()
		case C.FTECopyLocal:
			err = core.CopyLocalLink()
		case C.FTEStart:
			err = core.BeginShare()
		case C.FTEAddFiles:
			desktop.ShowWindow()
			err = core.AddFilesDialog()
		case C.FTEAddFolder:
			desktop.ShowWindow()
			err = core.AddFolderDialog()
		case C.FTEStop:
			err = core.StopShare()
		case C.FTEQuit:
			core.Close()
			wails.Quit()
		}
		if action == C.FTECopyLink || action == C.FTECopyLocal {
			application.InvokeAsync(func() { C.fteTrayCopyFeedback(C.bool(err == nil)) })
		}
		if err != nil {
			core.Tracker.Logf("warn", "%s", err.Error())
		}
	}
	application.InvokeSync(func() {
		C.fteTrayCreate(unsafe.Pointer(&data[0]), C.size_t(len(data)))
	})
	// Transfer progress can change at every broadcast without changing
	// the menu. Avoid invalidating AppKit's tooltip while the user hovers.
	var previous app.Summary
	desktop.adoptTray(&trayHandles{refreshNative: func(summary app.Summary) {
		if previous == summary {
			return
		}
		if previous.Language != summary.Language {
			labels := map[string]string{}
			for _, key := range []string{"Arrastra archivos o carpetas aquí para compartirlos.", "Abrir la ventana", "Abrir el enlace", "Copiar enlace", "Copiar enlace local", "Añadir archivos…", "Añadir carpeta…", "Compartir", "Reintentar", "Cancelar preparación", "Dejar de compartir", "Salir"} {
				labels[key] = summary.Text(key)
			}
			data, _ := json.Marshal(labels)
			raw := C.CString(string(data))
			C.fteTrayLabels(raw)
			C.free(unsafe.Pointer(raw))
		}
		if previous.Pending != summary.Pending || previous.PendingCount != summary.PendingCount || previous.Language != summary.Language {
			data, _ := json.Marshal(summary.Approval())
			raw := C.CString(string(data))
			C.fteTrayApproval(raw)
			C.free(unsafe.Pointer(raw))
		}
		previous = summary
		content, activity := C.CString(summary.ContentLine()), C.CString(summary.ActivityLine())
		defer C.free(unsafe.Pointer(content))
		defer C.free(unsafe.Pointer(activity))
		var flags C.int
		if summary.Status == app.StatusLive && summary.URL != "" {
			flags |= C.FTETrayLive
		}
		if summary.CanCopyLocal() {
			flags |= C.FTETrayCopyLocal
		}
		if summary.CanStart() {
			flags |= C.FTETrayStart
		}
		if summary.CanStop() {
			flags |= C.FTETrayStop
		}
		if summary.IsPreparing() {
			flags |= C.FTETrayPreparing
		}
		if summary.Status == app.StatusError {
			flags |= C.FTETrayError
		}
		C.fteTrayUpdate(content, activity, flags)
	}})
	core.MarkDirty()
	return true
}
