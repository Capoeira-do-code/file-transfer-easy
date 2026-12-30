package tunnel

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/provider"
)

// This endpoint exists only on the internet listener. An HTTPS response from
// the correct app instance proves that DNS, TLS and forwarding all work. The
// request carries no sharing token, filename, cookie or visitor information.
const probePath = "/.well-known/fte-ready"

func PublicHandler(id, proof string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || !net.ParseIP(host).IsLoopback() {
			http.NotFound(w, r)
			return
		}
		if id != provider.Cloudflare {
			// SSH providers add the real visitor to the end of the chain.
			// Do not accept client-supplied Cloudflare or X-Real-IP headers.
			r.Header.Del("CF-Connecting-IP")
			r.Header.Del("X-Real-IP")
			forwarded := strings.Join(r.Header.Values("X-Forwarded-For"), ",")
			ip := strings.TrimSpace(forwarded[strings.LastIndexByte(forwarded, ',')+1:])
			if net.ParseIP(ip) == nil {
				http.Error(w, "No se ha podido identificar al visitante", http.StatusBadGateway)
				return
			}
			r.Header.Set("X-Forwarded-For", ip)
		}
		if !strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
			http.Error(w, "Abre el enlace con HTTPS", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == probePath {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "text/plain")
			io.WriteString(w, proof)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func CheckRoute(parent context.Context, base, proof string) bool {
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	for {
		if checkOnce(ctx, client, base, proof) {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(1500 * time.Millisecond):
		}
	}
}

func checkOnce(ctx context.Context, client *http.Client, base, proof string) bool {
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || proof == "" {
		return false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+probePath, nil)
	if err != nil {
		return false
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(len(proof)+1)))
	return err == nil && string(body) == proof
}
