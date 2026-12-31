// Package app wires the shared store, the activity tracker, the public web
// server and the selected tunnel into the single object the UI drives.
package app

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/access"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/activity"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/core"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/provider"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/publicweb"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/tunnel"
)

// Native is the set of desktop capabilities the app needs from the windowing
// layer. main.go implements it against Wails; tests can stub it.
type Native interface {
	PickFiles() ([]string, error)
	PickFolder() (string, error)
	Reveal(path string) error
	SetClipboard(text string) bool
	MinimiseWindow()
	HideWindow()
	ShowWindow()
	OpenInBrowser(url string) error

	// StateChanged is called whenever anything the tray shows has changed.
	StateChanged(Summary)
}

// Summary is the condensed view of the app that the tray menu displays, so a
// user can tell what is going on without opening the window.
type Summary struct {
	Language     string
	Pending      access.Request
	PendingCount int
	Status       ShareStatus
	StatusText   string
	URL          string
	LANURL       string
	Items        int
	Files        int
	BytesText    string
	Online       int // visitors currently viewing the link
	Active       int // transfers in flight
	Receiving    bool
	LocalOnly    bool
}

type tunnelRunner interface {
	Start(context.Context, int, func(error)) (string, error)
	Stop()
	Running() bool
}

// App is the application core.
type App struct {
	Store   *core.Store
	Tracker *activity.Tracker
	Access  *access.Manager

	dataDir      string
	native       Native
	tunnel       tunnelRunner
	newTunnel    func(string) tunnelRunner
	checkRoute   func(context.Context, string, string) bool
	localNetwork func() *net.IPNet
	waitDNS      func(context.Context, string, tunnel.Logf) bool
	publicAssets fs.FS

	mu             sync.RWMutex
	status         ShareStatus
	provider       string
	attempt        string
	checkingRoute  bool
	lanSrv         *shareServer
	publicURL      string
	lanURL         string
	shareError     string
	settingsError  string
	liveSince      time.Time
	preparingSince time.Time
	shareToken     string
	publicPort     int
	publicSrv      *shareServer
	shareCtx       context.Context
	shareCancel    context.CancelFunc
	stopRequested  bool

	// shareMu serialises start/stop so two clicks cannot race.
	shareMu sync.Mutex
	stopMu  sync.Mutex

	// Broadcast plumbing for the SSE stream.
	busMu            sync.Mutex
	clients          map[chan []byte]struct{}
	dirty            chan struct{}
	shutdown         chan struct{}
	once             sync.Once
	notifiedRequests map[string]bool
}

// New builds the application core. dataDir is where cloudflared is cached, and
// publicAssets is the embedded bundle for the share page.
func New(dataDir string, native Native, publicAssets fs.FS) *App {
	a := &App{
		dataDir:      dataDir,
		native:       native,
		publicAssets: publicAssets,
		status:       StatusIdle,
		localNetwork: localNetwork,
		waitDNS:      tunnel.WaitUntilResolvable,
		clients:      make(map[chan []byte]struct{}),
		dirty:        make(chan struct{}, 1),
		shutdown:     make(chan struct{}),
	}

	a.Store = core.NewStore(a.MarkDirty)
	a.Tracker = activity.New(a.MarkDirty)
	policy, err := access.New(dataDir, a.MarkDirty)
	a.Access = policy
	if err != nil {
		a.Tracker.Logf("error", "No se pudo cargar la configuración: %s", err)
		a.settingsError = "No se pudo cargar la configuración guardada. Revisa y guarda los ajustes antes de compartir: " + err.Error()
		a.status, a.shareError = StatusError, a.settingsError
	}
	a.notifiedRequests = make(map[string]bool)
	a.newTunnel = func(id string) tunnelRunner {
		if id == provider.Cloudflare {
			return tunnel.NewRunner(dataDir, a.Tracker.Logf)
		}
		return tunnel.NewSSHRunner(id, a.Tracker.Logf)
	}
	a.checkRoute = tunnel.CheckRoute

	go a.broadcastLoop()
	return a
}

// Close tears everything down on quit.
func (a *App) Close() {
	a.once.Do(func() {
		close(a.shutdown)
		a.StopShare()
	})
}

func newToken() (string, error) {
	buf := make([]byte, 18)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("no se pudo generar un enlace seguro: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// ---------------------------------------------------------------- broadcasting

// MarkDirty schedules a state broadcast. It never blocks.
func (a *App) MarkDirty() {
	select {
	case a.dirty <- struct{}{}:
	default:
	}
}

// Subscribe registers an SSE client. The returned function unregisters it.
func (a *App) Subscribe() (<-chan []byte, func()) {
	// Each event is a complete snapshot. Only the latest one is needed.
	channel := make(chan []byte, 1)

	a.busMu.Lock()
	a.clients[channel] = struct{}{}
	a.busMu.Unlock()

	return channel, func() {
		a.busMu.Lock()
		if _, ok := a.clients[channel]; ok {
			delete(a.clients, channel)
			close(channel)
		}
		a.busMu.Unlock()
	}
}

// broadcastLoop coalesces state changes so a burst of updates becomes one
// frame, and keeps ticking while transfers are running so progress animates.
func (a *App) broadcastLoop() {
	const (
		coalesce = 120 * time.Millisecond
		progress = 400 * time.Millisecond
	)

	ticker := time.NewTicker(progress)
	defer ticker.Stop()

	var pending bool
	settle := time.NewTimer(time.Hour)
	settle.Stop()
	defer settle.Stop()

	for {
		select {
		case <-a.shutdown:
			return

		case <-a.dirty:
			if !pending {
				pending = true
				settle.Reset(coalesce)
			}

		case <-settle.C:
			pending = false
			a.publish()

		case now := <-ticker.C:
			if a.Tracker.Tick(now) {
				a.publish()
			}
		}
	}
}

func (a *App) publish() {
	state := a.Snapshot()
	a.notifyAccessRequests(state.Requests)

	if a.native != nil {
		a.native.StateChanged(summaryOf(state))
	}

	payload, err := encodeState(state)
	if err != nil {
		return
	}

	a.busMu.Lock()
	for channel := range a.clients {
		// The last frame (e.g. "stopped") may have no successor. Replace a
		// queued frame instead of dropping the final state for a slow window.
		// The bus lock serializes all sends and closes.
		select {
		case <-channel:
		default:
		}
		channel <- payload
	}
	a.busMu.Unlock()
}

// ---------------------------------------------------------------------- items

// AddPaths shares the given files and folders, starting the tunnel the first
// time something is added.
func (a *App) AddPaths(paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	wasEmpty := a.Store.IsEmpty()

	added, err := a.Store.AddPaths(paths)
	if added > 0 {
		a.Tracker.Logf("info", "Añadidos %d elementos", added)
	}
	if wasEmpty && added > 0 {
		go a.autoStart()
	}
	return err
}

// autoStart brings the link up on its own after the first item is added, which
// is the whole point of the drag-and-drop flow.
func (a *App) autoStart() {
	a.mu.RLock()
	status := a.status
	a.mu.RUnlock()

	switch status {
	case StatusIdle, StatusStopped, StatusError:
		if err := a.StartShare(); err != nil {
			a.Tracker.Logf("error", "%s", err.Error())
		}
	}
}

// AddFilesDialog opens the native multi-file picker.
func (a *App) AddFilesDialog() error {
	paths, err := a.native.PickFiles()
	if err != nil {
		return err
	}
	return a.AddPaths(paths)
}

// AddFolderDialog opens the native folder picker.
func (a *App) AddFolderDialog() error {
	path, err := a.native.PickFolder()
	if err != nil {
		return err
	}
	if path == "" {
		return nil
	}
	return a.AddPaths([]string{path})
}

// RemoveItems drops shared items, stopping the share when nothing is left.
func (a *App) RemoveItems(ids []string) error {
	if a.Store.Remove(ids) == 0 {
		return nil
	}
	if a.Store.IsEmpty() && !a.Access.Settings().UploadsEnabled {
		go a.StopShare()
	}
	return nil
}

// ClearItems removes everything and stops sharing.
func (a *App) ClearItems() error {
	a.Store.Clear()
	if !a.Access.Settings().UploadsEnabled {
		go a.StopShare()
	}
	return nil
}

// RevealItem shows an item in the system file manager.
func (a *App) RevealItem(id string) error {
	path, ok := a.Store.ItemPath(id)
	if !ok {
		return errors.New("ese elemento ya no está en la lista")
	}
	return a.native.Reveal(path)
}

// ---------------------------------------------------------------------- share

// ShareToken is the secret path segment of the public link.
func (a *App) ShareToken() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.shareToken
}

// PublicURL returns the current public link, empty when not sharing.
func (a *App) PublicURL() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.publicURL
}

// Status returns the current share status.
func (a *App) Status() ShareStatus {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.status
}

// StartShare brings up the public server and the selected tunnel.
func (a *App) StartShare() error { return a.startShare(false) }

// BeginShare validates synchronously, then returns once the session has been
// reserved. Network progress and errors are delivered over the state stream.
// A slow DNS publication must never hold a desktop HTTP request open.
func (a *App) BeginShare() error { return a.startShare(true) }

func (a *App) startShare(background bool) error {
	a.mu.Lock()
	if a.stopRequested || (a.status != StatusIdle && a.status != StatusStopped && a.status != StatusError) {
		a.mu.Unlock()
		return nil
	}
	settings := a.Access.Settings()
	if err := a.canStartLocked(settings); err != nil {
		a.mu.Unlock()
		return err
	}
	if !a.shareMu.TryLock() {
		a.mu.Unlock()
		return nil
	}
	ctx, cancel := a.reserveLocked()
	a.lanURL = ""
	a.mu.Unlock()
	a.MarkDirty()
	if background {
		go a.runShare(ctx, cancel, settings, false)
		return nil
	}
	return a.runShare(ctx, cancel, settings, false)
}

func (a *App) canStartLocked(settings access.SettingsView) error {
	select {
	case <-a.shutdown:
		return errors.New("la aplicación se está cerrando")
	default:
	}
	if a.settingsError != "" {
		return errors.New(a.settingsError)
	}
	if a.Store.IsEmpty() && !settings.UploadsEnabled {
		return errors.New("añade archivos o activa la recepción en Ajustes antes de crear un enlace")
	}
	return nil
}

func (a *App) reserveLocked() (context.Context, context.CancelFunc) {
	if a.shareCancel != nil {
		a.shareCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.shareCtx, a.shareCancel = ctx, cancel
	a.status, a.shareError, a.publicURL = StatusPreparing, "", ""
	a.preparingSince, a.liveSince = time.Now(), time.Time{}
	a.provider, a.attempt = "", ""
	a.checkingRoute = false
	return ctx, cancel
}

// SwitchProvider replaces only the internet connection. Check and retire the
// attempt under the same lock used to publish an URL. A delayed click cannot
// tear down an already working link, change the default or start a stopped share.
func (a *App) SwitchProvider(id, attempt string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	settings := a.Access.Settings()
	if err := a.canStartLocked(settings); err != nil {
		return err
	}
	if provider.Name(id) == "" || id == a.provider {
		return errors.New("elige otro proveedor de internet disponible")
	}
	canSwitch := a.status == StatusChecking || a.status == StatusStarting ||
		a.status == StatusInstalling || a.status == StatusError
	if !canSwitch || a.stopRequested || settings.LocalOnly || a.provider == "" ||
		attempt == "" || attempt != a.attempt {
		return errors.New("el estado del enlace ha cambiado. Revisa la sesión actual")
	}
	ctx, cancel := a.reserveLocked()
	settings.Provider = id // for this attempt only
	a.MarkDirty()
	go func() {
		// Wait off the UI thread for the previous runner to stop. If a
		// simultaneous StopShare won the lock, do not resurrect the share.
		a.shareMu.Lock()
		if ctx.Err() != nil {
			a.shareMu.Unlock()
			return
		}
		a.runShare(ctx, cancel, settings, true)
	}()
	return nil
}

func (a *App) runShare(ctx context.Context, cancel context.CancelFunc, settings access.SettingsView, switching bool) error {
	defer a.shareMu.Unlock()
	if !switching {
		a.Tracker.CancelAll()
	}
	a.stopTunnel()
	if !switching {
		a.stopLAN()
		a.Access.RevokeSessions()
	}

	fail := func(err error) error {
		a.stopTunnel()
		a.mu.Lock()
		interrupted := ctx.Err() != nil || a.stopRequested
		if !interrupted {
			a.status, a.shareError, a.publicURL = StatusError, err.Error(), ""
		}
		a.mu.Unlock()
		cancel()
		a.MarkDirty()
		if interrupted {
			return nil
		}
		a.Tracker.Logf("error", "%s", err.Error())
		return err
	}

	if ctx.Err() != nil {
		return nil
	}
	if !switching {
		if err := a.startLAN(settings.LocalOnly); err != nil {
			if settings.LocalOnly {
				return fail(err)
			}
			a.Tracker.Logf("warn", "Red local no disponible. %s", err.Error())
		}
	}
	if settings.LocalOnly {
		a.mu.Lock()
		if ctx.Err() == nil && !a.stopRequested {
			a.status, a.publicURL, a.liveSince = StatusLive, a.lanURL, time.Now()
		}
		a.mu.Unlock()
		a.MarkDirty()
		return nil
	}

	// Do not pass the sharing secret to DNS or to the readiness probe.
	// An unrelated ID identifies the attempt to the desktop UI.
	token, err := newToken()
	if err != nil {
		return fail(err)
	}
	attempt, err := newToken()
	if err != nil {
		return fail(err)
	}
	proof, err := newToken()
	if err != nil {
		return fail(err)
	}
	id := settings.Provider
	runner := a.newTunnel(id)
	handler := tunnel.PublicHandler(id, proof, a.recipientHandler(token))
	server, port, err := a.serve("127.0.0.1", handler)
	if err != nil {
		return fail(err)
	}
	installing := id == provider.Cloudflare && tunnel.Locate(a.dataDir) == ""
	a.mu.Lock()
	a.tunnel, a.publicSrv, a.shareToken, a.publicPort = runner, server, token, port
	if !a.stopRequested && ctx.Err() == nil {
		a.provider, a.attempt = id, attempt
		a.status = StatusStarting
		if installing {
			a.status = StatusInstalling
		}
	}
	a.mu.Unlock()
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	a.MarkDirty()
	a.Tracker.Logf("info", "Conectando con %s…", provider.Name(id))
	base, err := runner.Start(ctx, port, func(err error) { a.onTunnelDied(ctx, err) })
	if err != nil {
		return fail(err)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	a.mu.Lock()
	if !a.stopRequested && ctx.Err() == nil && a.status != StatusError {
		a.status = StatusChecking
	}
	a.mu.Unlock()
	a.MarkDirty()

	// Quick Tunnels create individual DNS records. The SSH providers use
	// wildcard DNS, so they go straight to the end-to-end HTTPS check.
	if id == provider.Cloudflare {
		checkingSince := time.Now()
		if !a.waitDNS(ctx, base, a.Tracker.Logf) {
			if time.Since(checkingSince) >= tunnel.ResolveTimeout {
				return fail(fmt.Errorf("Cloudflare no ha publicado la dirección en %d minutos. Inténtalo más tarde.", int(tunnel.ResolveTimeout.Minutes())))
			}
			return fail(errors.New("No pudimos comprobar la dirección pública. Revisa la conexión a internet o el DNS de tu red."))
		}
	}
	a.mu.Lock()
	if ctx.Err() != nil || a.stopRequested {
		a.mu.Unlock()
		return fail(ctx.Err())
	}
	a.checkingRoute = true
	a.mu.Unlock()
	a.MarkDirty()
	if !a.checkRoute(ctx, base, proof) {
		return fail(fmt.Errorf("La dirección de %s no responde. Prueba otro proveedor o revisa tu conexión.", provider.Name(id)))
	}
	if !runner.Running() {
		return fail(errors.New("el túnel se cerró antes de que el enlace estuviera listo"))
	}
	a.mu.Lock()
	if ctx.Err() != nil || a.stopRequested || a.status == StatusError {
		a.mu.Unlock()
		return nil
	}
	a.publicURL = base + "/s/" + token
	a.status, a.shareError, a.liveSince = StatusLive, "", time.Now()
	a.mu.Unlock()
	a.MarkDirty()
	a.Tracker.Logf("info", "Enlace público listo con %s", provider.Name(id))
	return nil
}

// onTunnelDied handles the active provider disconnecting unexpectedly.
func (a *App) onTunnelDied(ctx context.Context, err error) {
	message := "el túnel se cerró de forma inesperada"
	if err != nil {
		message = "el túnel se cerró: " + err.Error()
	}
	a.mu.Lock()
	if a.shareCtx != ctx || ctx.Err() != nil || a.stopRequested {
		a.mu.Unlock()
		return
	}
	a.status, a.shareError, a.publicURL = StatusError, message, ""
	server, token := a.detachPublicLocked()
	if a.shareCancel != nil {
		a.shareCancel()
	}
	a.mu.Unlock()
	if server != nil {
		server.closeAndWait()
		a.Access.RevokeLink(token)
	}
	a.MarkDirty()
	a.Tracker.Logf("error", "%s", message)
}

// StopShare tears down the tunnel and the public server.
func (a *App) StopShare() error {
	a.stopMu.Lock()
	defer a.stopMu.Unlock()
	// Cancel before waiting for StartShare's lifecycle lock: this interrupts
	// the HTTP download, process startup and DNS lookup immediately.
	a.mu.Lock()
	a.stopRequested = true
	if a.shareCancel != nil {
		a.shareCancel()
	}
	if a.status != StatusIdle && a.status != StatusStopped {
		a.status, a.publicURL = StatusStopping, ""
	}
	a.mu.Unlock()
	a.MarkDirty()
	a.shareMu.Lock()
	defer a.shareMu.Unlock()

	a.Tracker.CancelAll()
	a.stopTunnel()
	a.stopLAN()
	a.Access.RevokeSessions()
	a.Tracker.Reset()

	a.mu.Lock()
	a.publicURL = ""
	a.lanURL = ""
	a.shareToken = ""
	a.publicPort = 0
	a.liveSince = time.Time{}
	a.shareCtx, a.shareCancel = nil, nil
	a.provider, a.attempt = "", ""
	a.stopRequested = false
	a.status, a.shareError = StatusStopped, ""
	a.mu.Unlock()

	a.MarkDirty()
	a.Tracker.Logf("info", "Has dejado de compartir")
	return nil
}

// OpenPublicPage opens the share link in the user's real browser, so they can
// see exactly what a recipient sees.
func (a *App) OpenPublicPage() error {
	a.mu.RLock()
	url := a.publicURL
	if url == "" {
		url = a.lanURL
	}
	a.mu.RUnlock()

	if url == "" {
		return errors.New("todavía no hay ninguna página que abrir")
	}
	return a.native.OpenInBrowser(url)
}

// CopyLink puts the public link on the clipboard.
func (a *App) CopyLink() error {
	a.mu.RLock()
	url := a.publicURL
	local := url == a.lanURL
	live := a.status == StatusLive
	runner := a.tunnel
	a.mu.RUnlock()

	if !live || url == "" || (!local && (runner == nil || !runner.Running())) {
		return errors.New("el enlace público todavía no está listo para copiar")
	}
	if !a.native.SetClipboard(url) {
		return errors.New("no se pudo copiar al portapapeles")
	}
	return nil
}

// CancelTransfer aborts a download in progress.
func (a *App) CancelTransfer(id string) error {
	if !a.Tracker.Cancel(id) {
		return errors.New("esa descarga ya había terminado")
	}
	return nil
}

// ForgetVisitor removes a visitor from the list.
func (a *App) ForgetVisitor(id string) error {
	if !a.Tracker.Forget(id) {
		return errors.New("ese visitante ya no está en la lista")
	}
	return nil
}

// MinimiseWindow, HideWindow and ShowWindow forward to the native layer.
func (a *App) MinimiseWindow() { a.native.MinimiseWindow() }
func (a *App) HideWindow()     { a.native.HideWindow() }
func (a *App) ShowWindow()     { a.native.ShowWindow() }

// ------------------------------------------------------------- public server

// If startup fails before net/http registers its listener, Close can return
// before Serve has even run. Join Serve so a retry never leaves that port open.
type shareServer struct {
	*http.Server
	done chan struct{}
}

func (s *shareServer) closeAndWait() {
	_ = s.Close()
	<-s.done
}

func (a *App) recipientHandler(token string) http.Handler {
	return publicweb.New(a.publicAssets, a.Store, a.Tracker, token, publicweb.Options{
		Access:   a.Access,
		OnUpload: a.ReceivePaths,
	})
}

// LAN and internet have independent listeners, credentials and lifetimes.
// No provider can reach a LAN path through its loopback forwarding port.
func (a *App) startLAN(required bool) error {
	network := a.localNetwork()
	if network == nil {
		if required {
			return errors.New("no se ha encontrado una red local. Conéctate a una red wifi o Ethernet y vuelve a intentarlo")
		}
		return nil
	}
	token, err := newToken()
	if err != nil {
		return err
	}
	server, port, err := a.serve(network.IP.String(), subnetOnly(network, a.recipientHandler(token)))
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.lanSrv = server
	a.lanURL = fmt.Sprintf("http://%s:%d/s/%s", network.IP, port, token)
	if required {
		a.shareToken = token
	}
	a.mu.Unlock()
	return nil
}

func (a *App) serve(host string, handler http.Handler) (*shareServer, int, error) {
	listener, err := net.Listen("tcp4", net.JoinHostPort(host, "0"))
	if err != nil {
		return nil, 0, fmt.Errorf("no se pudo abrir un puerto local: %w", err)
	}
	server := &shareServer{Server: &http.Server{
		Handler: handler, ReadHeaderTimeout: 15 * time.Second,
		// No WriteTimeout: downloads of large files must be able to run long.
		IdleTimeout: 60 * time.Second,
	}, done: make(chan struct{})}
	go func() {
		defer close(server.done)
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			a.Tracker.Logf("error", "El servidor local falló: %s", err.Error())
		}
	}()
	return server, listener.Addr().(*net.TCPAddr).Port, nil
}

func (a *App) detachPublicLocked() (*shareServer, string) {
	server, token := a.publicSrv, a.shareToken
	a.publicSrv, a.publicPort, a.shareToken = nil, 0, ""
	a.liveSince = time.Time{}
	return server, token
}

// Called with shareMu held. Stop() may wait for a callback taking a.mu.
func (a *App) stopTunnel() {
	a.mu.Lock()
	runner := a.tunnel
	a.tunnel = nil
	server, token := a.detachPublicLocked()
	a.mu.Unlock()
	if runner != nil {
		runner.Stop()
	}
	if server != nil {
		server.closeAndWait()
		a.Access.RevokeLink(token)
	}
}

func (a *App) stopLAN() {
	a.mu.Lock()
	server := a.lanSrv
	a.lanSrv, a.lanURL = nil, ""
	a.mu.Unlock()
	if server != nil {
		server.closeAndWait()
	}
}
