package tunnel

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/provider"
)

func TestVerifiedOriginRequiresExactProofOverHTTPS(t *testing.T) {
	const proof = "unique-test-value"
	content := proof
	hits := 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.RequestURI != probePath || r.Header.Get("Cookie") != "" {
			t.Error("route check sent credentials or unexpected path")
		}
		hits++
		fmt.Fprint(w, content)
	}))
	defer server.Close()
	client := server.Client()
	for _, body := range []string{"", "interstitial", proof + " trailing", proof} {
		content = body
		if checkOnce(t.Context(), client, server.URL, proof) != (body == proof) {
			t.Fatalf("bad verification of %q", body)
		}
	}
	for _, base := range []string{"http://127.0.0.1", server.URL + "/s/private", server.URL + "?secret=1"} {
		if checkOnce(t.Context(), client, base, proof) {
			t.Fatalf("invalid base %q", base)
		}
	}
	if hits != 4 {
		t.Fatalf("invalid destinations received %d additional requests", hits-4)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	start := time.Now()
	if CheckRoute(canceled, server.URL, proof) || time.Since(start) > time.Second {
		t.Fatal("cancellation was ignored")
	}
}

func TestProxyVisitorAndProbeAreIsolated(t *testing.T) {
	for _, id := range []string{provider.Pinggy, provider.Localhost, provider.Cloudflare} {
		t.Run(id, func(t *testing.T) {
			calls := 0
			handler := PublicHandler(id, "test-marker", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if id != provider.Cloudflare && (r.Header.Get("CF-Connecting-IP") != "" || r.Header.Get("X-Real-IP") != "" || r.Header.Get("X-Forwarded-For") != "203.0.113.42") {
					t.Fatal("untrusted peer metadata reached recipient handler")
				}
				w.WriteHeader(204)
			}))
			request := func(path, host, proto string) *httptest.ResponseRecorder {
				r := httptest.NewRequest("GET", path, nil)
				r.RemoteAddr = host
				r.Header.Set("X-Forwarded-Proto", proto)
				r.Header.Add("X-Forwarded-For", "192.0.2.1, 192.0.2.2")
				r.Header.Add("X-Forwarded-For", "203.0.113.42")
				r.Header.Set("CF-Connecting-IP", "192.0.2.1")
				r.Header.Set("X-Real-IP", "192.0.2.2")
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, r)
				return w
			}
			const host = "127.0.0.1:8000"
			if res := request(probePath, host, "https"); res.Code != 200 || res.Body.String() != "test-marker" || res.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("probe failed")
			}
			if request(probePath, "192.168.1.1:8102", "https").Code != 404 || request("/", host, "http").Code != 403 || calls != 0 {
				t.Fatal("bad proxy source or probe reached recipient endpoint")
			}
			if request("/", host, "https").Code != 204 || calls != 1 {
				t.Fatal("missing visitor request")
			}
		})
	}
}
