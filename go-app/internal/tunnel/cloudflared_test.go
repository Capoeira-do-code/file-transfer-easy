package tunnel

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

func TestDownloadCancellation(t *testing.T) {
	entered := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(entered); <-r.Context().Done() }))
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	target := filepath.Join(t.TempDir(), "binary")
	go func() { result <- download(ctx, s.URL, target, false) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("request did not start")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("unexpected error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("download ignored cancellation")
	}
}

func TestCancelledDNSReturnsImmediately(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan bool, 1)
	go func() { done <- WaitUntilResolvable(ctx, "https://fixture.trycloudflare.com", nil) }()
	select {
	case ok := <-done:
		if ok {
			t.Fatal("cancelled DNS reported ready")
		}
	case <-time.After(time.Second):
		t.Fatal("DNS ignored cancellation")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCancelledInstallLeavesNoCachedBinary(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	entered := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		close(entered)
		<-r.Context().Done()
	}))
	defer server.Close()
	local, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	// Keep the production installer and HTTP cancellation path, while serving
	// the archive locally so the regression test does not depend on GitHub.
	original := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		copy := r.Clone(r.Context())
		copy.URL = local
		return original.RoundTrip(copy)
	})
	defer func() { http.DefaultTransport = original }()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() { _, err := Ensure(ctx, dir, nil); result <- err }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("install download did not start")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled install returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("install ignored cancellation")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("cancelled install left cache files: %v", entries)
	}
}

func TestStalledInstallDoesNotWaitForFullDownloadTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		original := http.DefaultTransport
		http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			<-r.Context().Done()
			return nil, r.Context().Err()
		})
		defer func() { http.DefaultTransport = original }()
		started := time.Now()
		err := download(t.Context(), "https://fixture.invalid/", "", false)
		if !errors.Is(err, errDownloadStalled) || time.Since(started) != downloadIdleTimeout {
			t.Fatalf("after %v: %v", time.Since(started), err)
		}
	})
}

func TestExtractBinaryRejectsIncompleteGzip(t *testing.T) {
	var body bytes.Buffer
	gz := gzip.NewWriter(&body)
	archive := tar.NewWriter(gz)
	content := []byte("fixture binary")
	if err := archive.WriteHeader(&tar.Header{Name: "./cloudflared", Typeflag: tar.TypeReg, Size: int64(len(content))}); err != nil {
		t.Fatal(err)
	}
	if _, err := archive.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "cloudflared")
	if err := extractBinary(bytes.NewReader(body.Bytes()[:body.Len()-3]), target); err == nil {
		t.Fatal("incomplete gzip accepted")
	}
	if err := extractBinary(bytes.NewReader(body.Bytes()), target); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(target); err != nil || !bytes.Equal(got, content) {
		t.Fatalf("invalid extracted file: %q, %v", got, err)
	}
}
