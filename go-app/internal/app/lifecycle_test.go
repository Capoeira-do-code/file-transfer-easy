package app

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/tunnel"
)

type fakeTunnel struct {
	mu      sync.Mutex
	running bool
	start   func(context.Context) (string, error)
	exit    func(error)
	stops   int
}

func (f *fakeTunnel) Start(ctx context.Context, _ int, exit func(error)) (string, error) {
	f.mu.Lock()
	f.exit = exit
	f.mu.Unlock()
	if f.start != nil {
		if _, err := f.start(ctx); err != nil {
			return "", err
		}
	}
	f.mu.Lock()
	f.running = true
	f.mu.Unlock()
	return "https://fixture.trycloudflare.com", nil
}
func (f *fakeTunnel) Stop()         { f.mu.Lock(); f.running = false; f.stops++; f.mu.Unlock() }
func (f *fakeTunnel) Running() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.running }
func (f *fakeTunnel) die() {
	f.mu.Lock()
	f.running = false
	exit := f.exit
	f.mu.Unlock()
	exit(errors.New("fixture exit"))
}

func lifecycleFixture(t *testing.T) (*App, *fakeTunnel) {
	t.Helper()
	a := New(t.TempDir(), &noopNative{}, testAssets())
	f := &fakeTunnel{}
	a.newTunnel = func(string) tunnelRunner { return f }
	a.checkRoute = func(context.Context, string, string) bool { return true }
	a.localNetwork = func() *net.IPNet {
		return &net.IPNet{IP: net.IPv4(127, 0, 0, 1), Mask: net.CIDRMask(8, 32)}
	}
	a.waitDNS = func(context.Context, string, tunnel.Logf) bool { return true }
	p := filepath.Join(t.TempDir(), "hello.txt")
	if err := os.WriteFile(p, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Store.AddPaths([]string{p}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	return a, f
}

func await(t *testing.T, c <-chan struct{}) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(2 * time.Second):
		t.Fatal("operation did not finish promptly")
	}
}

func TestStopInterruptsPreparation(t *testing.T) {
	for _, phase := range []string{"tunnel", "dns"} {
		t.Run(phase, func(t *testing.T) {
			a, f := lifecycleFixture(t)
			entered := make(chan struct{})
			if phase == "tunnel" {
				f.start = func(ctx context.Context) (string, error) { close(entered); <-ctx.Done(); return "", ctx.Err() }
			} else {
				a.waitDNS = func(ctx context.Context, _ string, _ tunnel.Logf) bool { close(entered); <-ctx.Done(); return false }
			}
			finished := make(chan struct{})
			go func() { defer close(finished); a.StartShare() }()
			await(t, entered)
			stopped := make(chan struct{})
			go func() { defer close(stopped); a.StopShare() }()
			await(t, stopped)
			await(t, finished)
			s := a.Snapshot().Share
			if s.Status != "stopped" || s.URL != "" || s.LanURL != "" || f.Running() {
				t.Fatalf("incomplete shutdown: %+v", s)
			}
		})
	}
}

func TestDNSFailureDoesNotPublishAndRetryClosesOldServer(t *testing.T) {
	a, f := lifecycleFixture(t)
	a.waitDNS = func(context.Context, string, tunnel.Logf) bool { return false }
	if err := a.StartShare(); err == nil {
		t.Fatal("expected DNS failure")
	}
	if a.PublicURL() != "" || a.Status() != StatusError || f.Running() {
		t.Fatal("unverified link published")
	}
	if err := a.CopyLink(); err == nil {
		t.Fatal("copied an unverified link")
	}
	old := a.LocalURL() + "/"
	if old == "/" || a.ShareToken() != "" {
		t.Fatal("only the independent local listener should survive DNS failure")
	}
	if err := a.CopyLocalLink(); err != nil || a.native.(*noopNative).clipboard+"/" != old {
		t.Fatalf("LAN link not copied: %v", err)
	}
	client := &http.Client{Timeout: time.Second}
	res, err := client.Get(old)
	if err != nil {
		t.Fatalf("LAN fallback unavailable: %v", err)
	}
	res.Body.Close()
	a.waitDNS = func(context.Context, string, tunnel.Logf) bool { return true }
	if err := a.StartShare(); err != nil {
		t.Fatal(err)
	}
	if a.Status() != StatusLive || a.PublicURL() == "" {
		t.Fatal("retry did not start")
	}
	if res, err := client.Get(old); err == nil {
		res.Body.Close()
		t.Fatal("old listener survived retry")
	}
}

func TestTunnelDeathClearsReadyLink(t *testing.T) {
	a, f := lifecycleFixture(t)
	if err := a.StartShare(); err != nil {
		t.Fatal(err)
	}
	if err := a.CopyLink(); err != nil {
		t.Fatal(err)
	}
	f.die()
	if a.Status() != StatusError || a.PublicURL() != "" {
		t.Fatal("dead tunnel still advertised")
	}
	if err := a.CopyLink(); err == nil {
		t.Fatal("dead link copied")
	}
}

func TestTunnelDeathDuringDNSCannotBecomeLive(t *testing.T) {
	a, f := lifecycleFixture(t)
	a.waitDNS = func(ctx context.Context, _ string, _ tunnel.Logf) bool { f.die(); return ctx.Err() == nil }
	a.StartShare()
	if a.Status() != StatusError || a.PublicURL() != "" {
		t.Fatal("dead startup became live")
	}
}

func TestClosingPreventsLaterStartup(t *testing.T) {
	a, f := lifecycleFixture(t)
	a.Close()
	if err := a.StartShare(); err == nil {
		t.Fatal("closed app restarted")
	}
	if f.Running() {
		t.Fatal("tunnel running after quit")
	}
}

func TestSlowSubscriberGetsFinalStateWithoutAnotherUpdate(t *testing.T) {
	a := New(t.TempDir(), nil, testAssets())
	defer a.Close()
	updates, unsubscribe := a.Subscribe()
	defer unsubscribe()
	for _, status := range []ShareStatus{StatusPreparing, StatusStarting, StatusLive, StatusStopping, StatusStopped} {
		a.mu.Lock()
		a.status = status
		a.mu.Unlock()
		a.publish()
	}
	var state State
	if err := json.Unmarshal(<-updates, &state); err != nil {
		t.Fatal(err)
	}
	if state.Share.Status != string(StatusStopped) {
		t.Fatalf("slow subscriber saw stale link state: %+v", state.Share)
	}
}

func TestBeginShareKeepsLocalLinkWhilePublishing(t *testing.T) {
	a, runner := lifecycleFixture(t)
	waiting, publish := make(chan struct{}), make(chan struct{})
	a.waitDNS = func(ctx context.Context, _ string, _ tunnel.Logf) bool {
		close(waiting)
		select {
		case <-ctx.Done():
			return false
		case <-publish:
			return true
		}
	}
	updates, unsubscribe := a.Subscribe()
	defer unsubscribe()
	started := make(chan struct{})
	go func() {
		defer close(started)
		if err := a.BeginShare(); err != nil {
			t.Errorf("begin share: %v", err)
		}
	}()
	await(t, started)
	await(t, waiting)
	before := a.Snapshot().Share
	if before.Status != "checking" || before.URL != "" || before.PreparingSince == "" || before.LanURL == "" {
		t.Fatalf("unexpected publishing state %+v", before)
	}
	if a.CopyLink() == nil || a.CopyLocalLink() != nil || a.LocalURL() != before.LanURL {
		t.Fatal("only the local link should be available")
	}
	second := make(chan struct{})
	go func() { defer close(second); _ = a.BeginShare() }()
	await(t, second)
	close(publish)
	timeout := time.After(4 * time.Second)
	for {
		select {
		case payload := <-updates:
			var state State
			if err := json.Unmarshal(payload, &state); err != nil {
				t.Fatal(err)
			}
			if state.Share.Status != "live" {
				continue
			}
			if !runner.Running() || before.LanURL != state.Share.LanURL || state.Share.PreparingSince != "" || a.CopyLink() != nil {
				t.Fatalf("failed transition to live %+v", state.Share)
			}
			if err := a.StopShare(); err != nil || a.LocalURL() != "" || runner.Running() {
				t.Fatalf("session survived stop: %v", err)
			}
			return
		case <-timeout:
			t.Fatal("no publication update")
		}
	}
}
