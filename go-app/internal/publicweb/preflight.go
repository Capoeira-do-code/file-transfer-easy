package publicweb

import (
	"errors"
	"net/http"
	"net/url"
	"os"
)

var errNotRegular = errors.New("este elemento ya no es un archivo descargable")

// Check the type before opening (a pipe could block) and verify that the
// handle still refers to the same file. Preflight and both download routes
// must agree on what is downloadable.
func openRegular(path string) (*os.File, os.FileInfo, error) {
	before, err := os.Lstat(path)
	if err != nil {
		return nil, nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, nil, errNotRegular
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err == nil && (!info.Mode().IsRegular() || !os.SameFile(info, before)) {
		err = errNotRegular
	}
	if err != nil {
		file.Close()
		return nil, nil, err
	}
	return file, info, nil
}

func fileError(err error) (int, string) {
	if errors.Is(err, errNotRegular) {
		return http.StatusConflict, "Este elemento ya no es un archivo descargable"
	}
	if errors.Is(err, os.ErrNotExist) {
		return http.StatusNotFound, "El archivo ya no existe en el equipo del propietario"
	}
	if errors.Is(err, os.ErrPermission) {
		return http.StatusForbidden, "El propietario no tiene permiso para leer este archivo"
	}
	return http.StatusConflict, "El archivo está ocupado o no se puede leer en este momento"
}
func (s *Server) handleDownloadCheck(w http.ResponseWriter, r *http.Request) {
	if !s.requireAccess(w, r) {
		return
	}
	entry, ok := s.store.Entry(r.PathValue("id"))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "Ese archivo ya no está compartido"})
		return
	}
	if !s.itemAllowed(r, entry) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "locked": true, "error": "Introduce la contraseña de este archivo o carpeta"})
		return
	}
	f, _, err := openRegular(entry.Path)
	if err != nil {
		code, message := fileError(err)
		writeJSON(w, code, map[string]any{"ok": false, "error": message})
		return
	}
	f.Close()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "url": "/s/" + s.token + "/download/" + url.PathEscape(entry.ID)})
}
func (s *Server) handleZipCheck(w http.ResponseWriter, r *http.Request) {
	if !s.requireAccess(w, r) {
		return
	}
	count, skipped := 0, 0
	for _, entry := range s.store.Entries() {
		if !s.itemAllowed(r, entry) {
			skipped++
			continue
		}
		f, info, err := openRegular(entry.Path)
		if err != nil {
			code, message := fileError(err)
			writeJSON(w, code, map[string]any{"ok": false, "error": message})
			return
		}
		f.Close()
		if info.Size() != entry.Size {
			s.store.Rescan(true)
			writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": "La lista de archivos ha cambiado. Vuelve a descargar el ZIP"})
			return
		}
		count++
	}
	if count == 0 {
		code, message := http.StatusNotFound, "No hay archivos para descargar"
		if skipped > 0 {
			code, message = http.StatusForbidden, "Desbloquea algún archivo antes de descargar el ZIP"
		}
		writeJSON(w, code, map[string]any{"ok": false, "error": message})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "url": "/s/" + s.token + "/zip", "files": count, "skippedLocked": skipped})
}
