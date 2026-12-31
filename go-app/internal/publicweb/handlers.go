package publicweb

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"html"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/activity"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/core"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/format"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/i18n"
)

// copyBuffer is the chunk size used when streaming downloads. Big enough to
// keep syscalls cheap, small enough that cancelling feels immediate.
const copyBuffer = 256 * 1024

// ------------------------------------------------------------------- the page

func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Vary", "Accept-Language")
	if !s.authorised(r) {
		s.expiredPage(w, r)
		return
	}
	s.observe(r, true)
	if id, err := s.ensureSession(w, r); err == nil && s.access != nil {
		_, _ = s.access.Access(id, clientIP(r), activity.DescribeUserAgent(r.UserAgent()), "", "", false)
	}

	page, err := fs.ReadFile(s.assets, "index.html")
	if err != nil {
		http.Error(w, "No se pudo cargar la página", http.StatusInternalServerError)
		return
	}
	// Replace only the quoted placeholder, so that the surrounding
	// `window.__FTE_BASE__=` identifier survives intact.
	body := strings.ReplaceAll(string(page), `"__FTE_BASE__"`, strconv.Quote("/s/"+s.token))
	body = i18n.Page(body, i18n.Browser(r.URL.Query().Get("lang"), r.Header.Get("Accept-Language")))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	writePageAsset(w, r, []byte(body))
}

// expiredPage answers a stale link with a minimal self-contained page, since
// the real bundle is keyed to a token that no longer exists.
func (s *Server) expiredPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusGone)
	code := i18n.Browser(r.URL.Query().Get("lang"), r.Header.Get("Accept-Language"))
	page := strings.Replace(expiredHTML, `lang="es"`, `lang="`+code+`" dir="`+i18n.Direction(code)+`"`, 1)
	for _, key := range []string{"Enlace no disponible", "Este enlace ya no está disponible", "Quien te lo envió ha dejado de compartir estos archivos. Pídele un enlace nuevo si todavía los necesitas."} {
		page = strings.Replace(page, key, html.EscapeString(i18n.Text(code, key)), 1)
	}
	w.Write([]byte(page))
}

func (s *Server) handleAsset(w http.ResponseWriter, r *http.Request) {
	if !s.authorised(r) {
		http.Error(w, "No encontrado", http.StatusNotFound)
		return
	}

	name := path.Base(r.PathValue("name"))
	data, err := fs.ReadFile(s.assets, name)
	if err != nil {
		http.Error(w, "No encontrado", http.StatusNotFound)
		return
	}

	contentType := mime.TypeByExtension(path.Ext(name))
	if path.Ext(name) == ".js" {
		contentType = "text/javascript; charset=utf-8"
	}
	if path.Ext(name) == ".css" {
		contentType = "text/css; charset=utf-8"
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	writePageAsset(w, r, data)
}

// The free tunnels can have very little bandwidth. Compress only the
// application bundle, never a download, range response or visitor input.
func writePageAsset(w http.ResponseWriter, r *http.Request, data []byte) {
	w.Header().Add("Vary", "Accept-Encoding")
	if len(data) > 1024 {
		for _, encoding := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
			if strings.EqualFold(strings.TrimSpace(encoding), "gzip") {
				var compressed bytes.Buffer
				gz := gzip.NewWriter(&compressed)
				_, _ = gz.Write(data)
				_ = gz.Close()
				data = compressed.Bytes()
				w.Header().Set("Content-Encoding", "gzip")
				break
			}
		}
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Write(data)
}

func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	if !s.authorised(r) {
		writeJSON(w, http.StatusGone, map[string]any{"expired": true})
		return
	}
	if !s.requireAccess(w, r) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// --------------------------------------------------------------- the manifest

type manifestFile struct {
	ProtectionName string `json:"protectionName"`
	ProtectionKind string `json:"protectionKind"`
	OwnerID        string `json:"ownerId"`
	Protected      bool   `json:"protected"`
	Locked         bool   `json:"locked"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	Ext            string `json:"ext"`
	Size           int64  `json:"size"`
	SizeText       string `json:"sizeText"`
	Folder         string `json:"folder"`
	FolderID       string `json:"folderId"`
	RelativePath   string `json:"relativePath"`
	ModifiedText   string `json:"modifiedText"`
	ModifiedDate   string `json:"modifiedDate"`
}

type manifestFolder struct {
	ID        string `json:"id"`
	Protected bool   `json:"protected"`
	Locked    bool   `json:"locked"`
	Name      string `json:"name"`
	FileCount int    `json:"fileCount"`
	SizeText  string `json:"sizeText"`
}

type manifestTotals struct {
	Files     int    `json:"files"`
	Bytes     int64  `json:"bytes"`
	BytesText string `json:"bytesText"`
}

type manifest struct {
	Theme                   string           `json:"theme"`
	UploadsEnabled          bool             `json:"uploadsEnabled"`
	MaxUploadMB             int64            `json:"maxUploadMB"`
	Settings                map[string]any   `json:"settings"`
	ZipIncludesUnlockedOnly bool             `json:"zipIncludesUnlockedOnly"`
	Title                   string           `json:"title"`
	Files                   []manifestFile   `json:"files"`
	Folders                 []manifestFolder `json:"folders"`
	Totals                  manifestTotals   `json:"totals"`
	Expired                 bool             `json:"expired"`
}

func (s *Server) handleManifest(w http.ResponseWriter, r *http.Request) {
	if !s.authorised(r) {
		writeJSON(w, http.StatusGone, manifest{Expired: true})
		return
	}
	if !s.requireAccess(w, r) {
		return
	}

	// Pick up files the host added or deleted since the last poll.
	s.store.Rescan(false)

	entries := s.store.Entries()
	payload := manifest{
		Title:   "File Transfer Easy",
		Files:   make([]manifestFile, 0, len(entries)),
		Folders: make([]manifestFolder, 0),
	}
	settings := s.publicSettings()
	payload.Title = settings.PageTitle
	payload.Theme = settings.Theme
	payload.UploadsEnabled = settings.UploadsEnabled
	payload.MaxUploadMB = settings.MaxUploadMB
	payload.ZipIncludesUnlockedOnly = true
	payload.Settings = map[string]any{"theme": settings.Theme, "uploadsEnabled": settings.UploadsEnabled, "maxUploadMB": settings.MaxUploadMB, "pageTitle": settings.PageTitle, "errorMessage": settings.ErrorMessage}

	var total int64
	for _, entry := range entries {
		owner, name, kind, protected, allowed := s.effectiveProtection(r, entry)
		// The folder for display and the owner of the effective password
		// can differ (a protected file inside an unprotected folder).
		var folderID string
		if entry.Folder != "" {
			folderID = entry.OwnerID
		}
		payload.Files = append(payload.Files, manifestFile{
			OwnerID: owner, ProtectionName: name, ProtectionKind: kind, Protected: protected, Locked: !allowed,
			ID:           entry.ID,
			Name:         entry.Name,
			Ext:          entry.Ext,
			Size:         entry.Size,
			SizeText:     format.Bytes(entry.Size),
			Folder:       entry.Folder,
			FolderID:     folderID,
			RelativePath: entry.RelativePath(),
			ModifiedText: format.Date(entry.ModTime),
			ModifiedDate: entry.ModTime.Format("2006-01-02"),
		})
		total += entry.Size
	}

	for _, folder := range s.store.Folders() {
		payload.Folders = append(payload.Folders, manifestFolder{
			ID: folder.ID, Protected: s.access != nil && s.access.ItemProtected(folder.ID), Locked: s.access != nil && !s.access.ItemAllowed(s.sessionID(r), clientIP(r), folder.ID),
			Name:      folder.Name,
			FileCount: folder.FileCount,
			SizeText:  format.Bytes(folder.Size),
		})
	}

	payload.Totals = manifestTotals{
		Files:     len(payload.Files),
		Bytes:     total,
		BytesText: format.Bytes(total),
	}
	writeJSON(w, http.StatusOK, payload)
}

// ---------------------------------------------------------------- downloading

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	if !s.authorised(r) {
		http.Error(w, "Este enlace ya no está disponible", http.StatusGone)
		return
	}
	if !s.requireAccess(w, r) {
		return
	}

	entry, ok := s.store.Entry(r.PathValue("id"))
	if !ok {
		http.Error(w, "Ese archivo ya no está compartido", http.StatusNotFound)
		return
	}
	if !s.itemAllowed(r, entry) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "locked": true, "error": "Introduce la contraseña de este archivo o carpeta"})
		return
	}
	file, info, err := openRegular(entry.Path)
	if err != nil {
		code, message := fileError(err)
		writeJSON(w, code, map[string]any{"ok": false, "error": message})
		return
	}
	defer file.Close()

	ip := clientIP(r)
	s.tracker.Seen(ip, r.Header.Get("User-Agent"))

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	w.Header().Set("Content-Disposition", contentDisposition(entry.Name))
	if r.Method == http.MethodHead {
		return
	}

	transfer := s.tracker.StartTransfer("file", entry.Name, ip, info.Size())
	status := s.streamEntry(w, file, transfer, r, entry)
	s.tracker.FinishTransfer(transfer, status)
	if status == "done" {
		s.downloaded(ip, info.Size())
	}
}

func (s *Server) handleZip(w http.ResponseWriter, r *http.Request) {
	if !s.authorised(r) {
		http.Error(w, "Este enlace ya no está disponible", http.StatusGone)
		return
	}
	if !s.requireAccess(w, r) {
		return
	}

	entries := make([]core.Entry, 0)
	for _, entry := range s.store.Entries() {
		if s.itemAllowed(r, entry) {
			entries = append(entries, entry)
		}
	}
	if len(entries) == 0 {
		if len(s.store.Entries()) > 0 {
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "locked": true, "error": "Desbloquea algún archivo antes de descargar el ZIP"})
		} else {
			http.Error(w, "No hay nada que descargar", http.StatusNotFound)
		}
		return
	}

	ip := clientIP(r)
	s.tracker.Seen(ip, r.Header.Get("User-Agent"))

	// The compressed size is unknowable up front, so progress is tracked
	// against the total bytes read from disk instead of bytes on the wire.
	var total int64
	for _, entry := range entries {
		total += entry.Size
	}

	name := "file-transfer-easy.zip"
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", contentDisposition(name))
	if r.Method == http.MethodHead {
		return
	}

	transfer := s.tracker.StartTransfer("zip", name, ip, total)
	status := s.streamZip(w, entries, transfer, r)
	s.tracker.FinishTransfer(transfer, status)
	if status != "done" {
		// ZIP responses have no Content-Length. Terminate the HTTP stream so
		// a browser won't save an incomplete archive as a successful download.
		panic(http.ErrAbortHandler)
	}
	s.downloaded(ip, total)
}

func (s *Server) streamEntry(w http.ResponseWriter, src io.Reader, transfer *activity.Transfer, r *http.Request, entry core.Entry) string {
	return s.copyEntry(w, src, transfer, r, entry, make([]byte, copyBuffer), 0, transfer.Total)
}

// Use the same accounting and revocation checks for direct files and ZIPs.
// The expected length is the advertised file size, not the compressed size.
func (s *Server) copyEntry(dst io.Writer, src io.Reader, transfer *activity.Transfer, r *http.Request, entry core.Entry, buffer []byte, offset, expected int64) string {
	flusher, _ := dst.(http.Flusher)
	var sent int64
	for {
		if !s.canStream(r, transfer, entry) {
			return "cancelled"
		}
		n, readErr := src.Read(buffer)
		if sent+int64(n) > expected {
			return "error"
		}
		if n > 0 {
			written, writeErr := dst.Write(buffer[:n])
			sent += int64(written)
			s.tracker.Progress(transfer, offset+sent)
			if writeErr != nil || written != n {
				return "error"
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if errors.Is(readErr, io.EOF) && sent == expected {
			return "done"
		}
		if readErr != nil {
			return "error"
		}
	}
}

func (s *Server) canStream(r *http.Request, transfer *activity.Transfer, entry core.Entry) bool {
	select {
	case <-transfer.Cancelled():
		return false
	case <-r.Context().Done():
		return false
	default:
		return s.transferAllowed(r) && s.itemAllowed(r, entry)
	}
}

// Stream the ZIP straight onto the wire. Write the central directory only
// after every selected file has been read in full.
func (s *Server) streamZip(w http.ResponseWriter, entries []core.Entry, transfer *activity.Transfer, r *http.Request) string {
	archive := zip.NewWriter(w)
	buffer := make([]byte, copyBuffer)
	names := newArchiveNames()
	var offset int64
	for _, entry := range entries {
		if !s.canStream(r, transfer, entry) {
			return "cancelled"
		}
		file, info, err := openRegular(entry.Path)
		if err != nil {
			return "error"
		}
		header := &zip.FileHeader{
			Name:     names.pathFor(entry),
			Method:   zip.Deflate,
			Modified: info.ModTime(),
		}
		writer, err := archive.CreateHeader(header)
		if err != nil {
			file.Close()
			return "error"
		}
		status := s.copyEntry(writer, file, transfer, r, entry, buffer, offset, entry.Size)
		file.Close()
		if status != "done" {
			return status
		}
		offset += entry.Size
	}
	if err := archive.Close(); err != nil {
		return "error"
	}
	return "done"
}

// contentDisposition builds a header that survives non-ASCII filenames on every
// browser, pairing an ASCII fallback with the RFC 5987 encoded form.
func contentDisposition(name string) string {
	ascii := make([]rune, 0, len(name))
	for _, r := range name {
		if r < 32 || r > 126 || r == '"' || r == '\\' {
			ascii = append(ascii, '_')
			continue
		}
		ascii = append(ascii, r)
	}
	fallback := strings.TrimSpace(string(ascii))
	if fallback == "" {
		fallback = "descarga"
	}
	return `attachment; filename="` + fallback + `"; filename*=UTF-8''` + url.PathEscape(name)
}

// expiredHTML is the standalone page shown for a link that no longer works.
var expiredHTML = `<!doctype html>
<html lang="es"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Enlace no disponible</title>
<style>
:root{color-scheme:light dark;--bg:#f4f7f8;--fg:#12212c;--muted:#4a5f66;--card:#fff;--line:#dae5e7}
@media(prefers-color-scheme:dark){:root{--bg:#0e1618;--fg:#e8f1f2;--muted:#a3b8bc;--card:#162226;--line:#24343a}}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:grid;place-items:center;padding:24px;background:var(--bg);color:var(--fg);
font:16px/1.5 -apple-system,BlinkMacSystemFont,"Segoe UI",system-ui,sans-serif}
.card{max-width:420px;text-align:center;background:var(--card);border:1px solid var(--line);
border-radius:20px;padding:40px 32px;box-shadow:0 18px 48px rgba(16,38,48,.08)}
h1{margin:0 0 12px;font-size:22px;letter-spacing:-.01em}
p{margin:0;color:var(--muted)}
svg{margin-bottom:20px;color:var(--muted)}
</style></head><body>
<main class="card">
<svg width="44" height="44" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6"
 stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
<path d="M10.6 13.4a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1.2 1.2"/>
<path d="M13.4 10.6a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1.2-1.2"/>
</svg>
<h1>Este enlace ya no está disponible</h1>
<p>Quien te lo envió ha dejado de compartir estos archivos. Pídele un enlace nuevo si todavía los necesitas.</p>
</main></body></html>`
