package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/access"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/provider"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/tunnel"
)

func waitForStatus(t *testing.T, a *App, want ShareStatus) ShareView {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		v := a.shareView()
		if v.Status == string(want) {
			return v
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("waiting for %s got %+v", want, a.shareView())
	return ShareView{}
}

func TestSwitchDuringPublicationPreservesLANAndRejectsLateActions(t *testing.T) {
	a, original := lifecycleFixture(t)
	replacement := &fakeTunnel{}
	a.newTunnel = func(id string) tunnelRunner {
		switch id {
		case provider.Cloudflare:
			return original
		case provider.Pinggy:
			return replacement
		}
		t.Errorf("unexpected provider %q", id)
		return &fakeTunnel{}
	}
	waiting := make(chan struct{})
	a.waitDNS = func(ctx context.Context, _ string, _ tunnel.Logf) bool {
		close(waiting)
		<-ctx.Done()
		return false
	}
	if err := a.BeginShare(); err != nil {
		t.Fatal(err)
	}
	await(t, waiting)
	before := a.shareView()
	secret := a.ShareToken()
	if before.Provider != provider.Cloudflare || before.Attempt == "" || before.Attempt == secret ||
		secret == "" || before.LanURL == "" || before.URL != "" {
		t.Fatalf("invalid pending share: %+v", before)
	}
	if a.SwitchProvider("evil.example", before.Attempt) == nil || a.SwitchProvider(provider.Pinggy, "") == nil ||
		a.SwitchProvider(provider.Cloudflare, before.Attempt) == nil || a.SwitchProvider(provider.Pinggy, "stale") == nil {
		t.Fatal("an invalid switch was accepted")
	}
	if !original.Running() || replacement.Running() {
		t.Fatal("wrong tunnel was started")
	}

	// The LAN listener, session and download must survive. The old public
	// credential and session must not work with the replacement provider.
	lan := before.LanURL + "/download/" + a.Store.Items()[0].ID
	readFile := func() {
		t.Helper()
		resp, err := (&http.Client{Timeout: time.Second}).Get(lan)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil || string(data) != "hello" {
			t.Fatalf("LAN download failed: %v, %d", err, resp.StatusCode)
		}
	}
	readFile()
	const ip = "192.0.2.2"
	lanSession, _ := a.Access.NewLinkSession(ip, "LAN")
	oldSession, _ := a.Access.NewLinkSession(ip, secret)
	if err := a.SwitchProvider(provider.Pinggy, before.Attempt); err != nil {
		t.Fatal(err)
	}
	after := waitForStatus(t, a, StatusLive)
	if before.LanURL != after.LanURL || after.Provider != provider.Pinggy || after.Attempt == before.Attempt ||
		after.URL == "" || a.ShareToken() == secret || original.Running() || !replacement.Running() || a.CopyLink() != nil {
		t.Fatalf("unexpected replacement: %+v", after)
	}
	if a.Access.ValidLinkSession(oldSession, ip, secret) || !a.Access.ValidLinkSession(lanSession, ip, "LAN") {
		t.Error("provider switch did not isolate visitor sessions")
	}
	readFile()
	// The client can finish reading Content-Length before the handler saves
	// the final download. Wait for that write before tearing down the fixture.
	deadline := time.Now().Add(3 * time.Second)
	for {
		history := a.Access.History()
		if len(history) == 1 && history[0].Downloads == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("missing LAN downloads: %+v", history)
		}
		time.Sleep(5 * time.Millisecond)
	}
	if a.Access.Settings().Provider != provider.Cloudflare {
		t.Error("temporary choice replaced preference")
	}
	if a.SwitchProvider(provider.Localhost, before.Attempt) == nil || a.SwitchProvider(provider.Localhost, after.Attempt) == nil {
		t.Fatal("published share was replaced")
	}
	original.die() // late process callback must not kill the new link
	if a.PublicURL() != after.URL {
		t.Fatal("late exit closed the new link")
	}
	if err := a.StopShare(); err != nil {
		t.Fatal(err)
	}
	if a.SwitchProvider(provider.Cloudflare, after.Attempt) == nil || a.Status() != StatusStopped || replacement.Running() {
		t.Fatal("stale dialog restored stopped session")
	}
}

func TestProviderErrorSwitchAndSettingsAreIndependent(t *testing.T) {
	a, _ := lifecycleFixture(t)
	sel, hide := provider.Pinggy, true
	if err := a.UpdateSettings(access.SettingsPatch{Provider: &sel, HideProviderPrompt: &hide}); err != nil {
		t.Fatal(err)
	}
	a.newTunnel = func(id string) tunnelRunner {
		if id == provider.Pinggy {
			return &fakeTunnel{start: func(context.Context) (string, error) { return "", errors.New("offline") }}
		}
		return &fakeTunnel{}
	}
	a.waitDNS = func(context.Context, string, tunnel.Logf) bool { t.Error("wrong provider used for DNS"); return false }
	if a.StartShare() == nil {
		t.Fatal("expected start failure")
	}
	failed := a.shareView()
	if failed.Status != "error" || failed.Attempt == "" || failed.Provider != sel || failed.LanURL == "" {
		t.Fatal(failed)
	}
	if err := a.SwitchProvider(provider.Localhost, failed.Attempt); err != nil {
		t.Fatal(err)
	}
	live := waitForStatus(t, a, StatusLive)
	if live.Provider != provider.Localhost || live.LanURL != failed.LanURL {
		t.Fatal(live)
	}
	sel, hide = provider.Cloudflare, false
	if err := a.UpdateSettings(access.SettingsPatch{Provider: &sel, HideProviderPrompt: &hide}); err != nil {
		t.Fatal(err)
	}
	if a.shareView() != live {
		t.Fatal("changing preference interrupted the current link")
	}
}

func TestSwitchDuringStartupAndStop(t *testing.T) {
	a, f := lifecycleFixture(t)
	entered := make(chan struct{})
	f.start = func(ctx context.Context) (string, error) { close(entered); <-ctx.Done(); return "", ctx.Err() }
	replacement := &fakeTunnel{}
	a.newTunnel = func(id string) tunnelRunner {
		if id == provider.Cloudflare {
			return f
		}
		return replacement
	}
	if err := a.BeginShare(); err != nil {
		t.Fatal(err)
	}
	await(t, entered)
	if err := a.SwitchProvider(provider.Pinggy, a.shareView().Attempt); err != nil {
		t.Fatal(err)
	}
	if err := a.StopShare(); err != nil {
		t.Fatal(err)
	}
	if a.Status() != StatusStopped || a.LocalURL() != "" || a.PublicURL() != "" || replacement.Running() {
		t.Fatal("stop lost to switch")
	}
}

func TestVerificationFailureDoesNotPublishSSHLink(t *testing.T) {
	a, f := lifecycleFixture(t)
	sel := provider.Localhost
	if err := a.UpdateSettings(access.SettingsPatch{Provider: &sel}); err != nil {
		t.Fatal(err)
	}
	a.checkRoute = func(_ context.Context, _ string, proof string) bool {
		if proof == "" || proof == a.ShareToken() || proof == a.shareView().Attempt {
			t.Error("probe exposed a credential")
		}
		return false
	}
	if a.StartShare() == nil || a.Status() != StatusError || f.Running() || a.CopyLink() == nil || a.CopyLocalLink() != nil {
		t.Fatal("unverified route is usable")
	}
}

// Pause a real multipart upload midway, switch providers, then finish the
// exact same HTTP request. Checking only the URL would miss cancelled streams.
func TestLocalUploadInFlightSurvivesSwitch(t *testing.T) {
	a, _ := lifecycleFixture(t)
	enabled := true
	if err := a.UpdateSettings(access.SettingsPatch{UploadsEnabled: &enabled}); err != nil {
		t.Fatal(err)
	}
	waiting := make(chan struct{})
	a.waitDNS = func(ctx context.Context, _ string, _ tunnel.Logf) bool {
		close(waiting)
		<-ctx.Done()
		return false
	}
	if err := a.BeginShare(); err != nil {
		t.Fatal(err)
	}
	await(t, waiting)
	before := a.shareView()
	reader, writer := io.Pipe()
	defer writer.Close()
	form := multipart.NewWriter(writer)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, before.LanURL+"/upload", reader)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	done := make(chan struct{})
	go func() {
		defer close(done)
		response, err := (&http.Client{Timeout: 12 * time.Second}).Do(req)
		if err != nil {
			t.Errorf("interrupted upload: %v", err)
			return
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Errorf("upload HTTP %d", response.StatusCode)
		}
	}()
	const name = "transferencia.txt"
	part, err := form.CreateFormFile("files", name)
	if err != nil {
		t.Fatal(err)
	}
	first := bytes.Repeat([]byte("a"), 65536)
	if _, err := part.Write(first); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(4 * time.Second)
	for {
		transfers := a.Snapshot().Transfers
		if len(transfers) > 0 && transfers[0].Status == "active" && transfers[0].Bytes > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("upload did not begin")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := a.SwitchProvider(provider.Pinggy, before.Attempt); err != nil {
		t.Fatal(err)
	}
	waitForStatus(t, a, StatusLive)
	last := []byte("después del cambio")
	if _, err := part.Write(last); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	await(t, done)
	got, err := os.ReadFile(filepath.Join(a.Access.Settings().UploadDir, name))
	if err != nil || !bytes.Equal(got, append(first, last...)) {
		t.Fatalf("upload after switch: %d bytes, %v", len(got), err)
	}
}
