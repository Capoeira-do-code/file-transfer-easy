package app

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/access"
	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/tunnel"
)

func TestLocalOnlyLifecycle(t *testing.T) {
	a, tunnel := lifecycleFixture(t)
	tunnel.start = func(context.Context) (string, error) {
		t.Fatal("local sharing must not start a tunnel")
		return "", nil
	}
	local := true
	if err := a.UpdateSettings(access.SettingsPatch{LocalOnly: &local}); err != nil {
		t.Fatal(err)
	}
	saved, err := access.New(a.dataDir, nil)
	if err != nil || !saved.Settings().LocalOnly {
		t.Fatalf("local mode not saved: %v", err)
	}
	a.localNetwork = func() *net.IPNet { return nil }
	if err := a.StartShare(); err == nil || a.Status() != StatusError || a.PublicURL() != "" {
		t.Fatal("missing LAN did not fail closed")
	}

	// Exercise real HTTP and clipboard state without publishing to the LAN.
	a.localNetwork = func() *net.IPNet {
		return &net.IPNet{IP: net.IPv4(127, 0, 0, 1), Mask: net.CIDRMask(8, 32)}
	}
	if err := a.StartShare(); err != nil {
		t.Fatal(err)
	}
	s := a.Snapshot()
	if s.Share.Status != "live" || s.Share.URL != s.Share.LanURL || !strings.HasPrefix(s.Share.URL, "http://127.0.0.1:") {
		t.Fatal(s.Share)
	}
	if err := a.CopyLink(); err != nil || a.native.(*noopNative).clipboard != s.Share.URL {
		t.Fatalf("failed to copy local link: %v", err)
	}
	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Get(s.Share.URL + "/download/" + s.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil || string(data) != "hello" {
		t.Fatalf("download: %v, %q (%d)", err, data, res.StatusCode)
	}
	local = false
	if err := a.UpdateSettings(access.SettingsPatch{LocalOnly: &local}); err == nil || !a.Access.Settings().LocalOnly {
		t.Fatal("changed mode during active session")
	}
	if err := a.StopShare(); err != nil || a.CopyLocalLink() == nil || a.CopyLink() == nil {
		t.Fatal("local links still available after stop")
	}
	if err := a.UpdateSettings(access.SettingsPatch{LocalOnly: &local}); err != nil {
		t.Fatal(err)
	}
}

func TestLocalOnlyChecksPeerSubnet(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.168.10.0/24")
	handler := subnetOnly(network, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for addr, want := range map[string]int{"192.168.10.21:8888": 204, "192.168.11.21:8888": 403, "invalid": 403} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = addr
		req.Header.Set("X-Forwarded-For", "192.168.10.21")
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s: got %d want %d", addr, rec.Code, want)
		}
	}
}

func TestFailureWithoutLANReleasesListener(t *testing.T) {
	for _, phase := range []string{"dns", "live"} {
		t.Run(phase, func(t *testing.T) {
			a, f := lifecycleFixture(t)
			a.localNetwork = func() *net.IPNet { return nil }
			var addr string
			a.waitDNS = func(context.Context, string, tunnel.Logf) bool {
				addr = fmt.Sprintf("127.0.0.1:%d", a.publicPort)
				return phase == "live"
			}
			err := a.StartShare()
			if phase == "live" {
				if err != nil {
					t.Fatal(err)
				}
				f.die()
			} else if err == nil {
				t.Fatal("expected failure during DNS check")
			}
			if addr == "" || a.Status() != StatusError || a.publicSrv != nil || a.publicPort != 0 || a.shareToken != "" || a.CopyLocalLink() == nil {
				t.Fatal("failed session still available")
			}
			if c, err := net.DialTimeout("tcp", addr, time.Second); err == nil {
				c.Close()
				t.Fatal("listener survived failure without LAN")
			}
			local := true
			if err := a.UpdateSettings(access.SettingsPatch{LocalOnly: &local}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
