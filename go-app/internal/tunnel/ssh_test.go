package tunnel

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/provider"
)

const registration = `{"type":"run.localhost.tunnel.registered","data":{"address":"fixture.app.lhr.life"}}`

func TestSSHAnnouncementAcceptsOnlyProviderAddresses(t *testing.T) {
	for _, tc := range []struct{ id, line, want string }{
		{provider.Pinggy, "https://abc123.run.pinggy-free.link", "https://abc123.run.pinggy-free.link"},
		{provider.Pinggy, "https://abc123.free.pinggy.net", "https://abc123.free.pinggy.net"},
		{provider.Pinggy, "http://abc123.free.pinggy.net", ""},
		{provider.Pinggy, "https://abc123.free.pinggy.net@other.test", ""},
		{provider.Pinggy, "https://abc123.free.pinggy.net/path", ""},
		{provider.Pinggy, "https://abc123.free.pinggy.net.example", ""},
		{provider.Pinggy, "https://admin.pinggy.io", ""},
		{provider.Localhost, registration, "https://fixture.app.lhr.life"},
		{provider.Localhost, strings.Replace(registration, "registered", "request", 1), ""},
		{provider.Localhost, strings.Replace(registration, "app.lhr.life", "example.com", 1), ""},
		{provider.Localhost, strings.Replace(registration, "app.lhr.life", "app.lhr.life:444", 1), ""},
		{provider.Localhost, "https://fixture.app.lhr.life", ""},
	} {
		if got := sshProviders[tc.id].announcement(tc.line); got != tc.want {
			t.Errorf("%s %q: got %q", tc.id, tc.line, got)
		}
	}
}

// A local SSH server emulates both providers, including localhost.run's
// session channel with no acknowledgement for exec.
type sshFixture struct {
	conn  *ssh.ServerConn
	shell ssh.Channel
	port  uint32
}

func localSSHServer(t *testing.T, id, banner string) (*SSHRunner, <-chan sshFixture) {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{NoClientAuth: true}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	runner := NewSSHRunner(id, nil)
	runner.provider.address = listener.Addr().String()
	runner.provider.algorithms = []string{ssh.KeyAlgoED25519}
	runner.provider.fingerprint = ssh.FingerprintSHA256(signer.PublicKey())
	runner.startupTimeout = 2 * time.Second
	t.Cleanup(runner.Stop)
	available := make(chan sshFixture, 1)
	go func() {
		raw, err := listener.Accept()
		if err != nil {
			return
		}
		defer raw.Close()
		raw.SetDeadline(time.Now().Add(5 * time.Second))
		conn, channels, globals, err := ssh.NewServerConn(raw, config)
		if err != nil {
			return
		}
		defer conn.Close()
		if conn.User() != sshProviders[id].user {
			return
		}
		req := <-globals
		var forward struct {
			Addr string
			Port uint32
		}
		if req == nil || req.Type != "tcpip-forward" || ssh.Unmarshal(req.Payload, &forward) != nil ||
			fmt.Sprintf("%s:%d", forward.Addr, forward.Port) != sshProviders[id].forward {
			return
		}
		var payload []byte
		if forward.Port == 0 {
			forward.Port = 8080
			payload = ssh.Marshal(struct{ Port uint32 }{forward.Port})
		}
		req.Reply(true, payload)
		newChannel := <-channels
		if newChannel == nil || newChannel.ChannelType() != "session" {
			return
		}
		session, requests, err := newChannel.Accept()
		if err != nil {
			return
		}
		command := <-requests
		var data struct{ Command string }
		if command == nil || command.Type != "exec" || command.WantReply || ssh.Unmarshal(command.Payload, &data) != nil ||
			data.Command != sshProviders[id].command {
			return
		}
		available <- sshFixture{conn, session, forward.Port}
		fmt.Fprintln(session, banner)
		conn.Wait()
	}()
	return runner, available
}

func TestSSHTunnelForwardsHTTPAndReportsRotations(t *testing.T) {
	for _, id := range []string{provider.Pinggy, provider.Localhost} {
		t.Run(id, func(t *testing.T) {
			banner := registration
			want := "https://fixture.app.lhr.life"
			if id == provider.Pinggy {
				want = "https://fixture.run.pinggy-free.link"
				banner = "https://dashboard.pinggy.io\r\n" + want + "\r\nhttps://second.free.pinggy.net"
			}
			runner, ready := localSSHServer(t, id, banner)
			exits := make(chan error, 1)
			local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "test data") }))
			defer local.Close()
			url, err := runner.Start(t.Context(), local.Listener.Addr().(*net.TCPAddr).Port, func(err error) { exits <- err })
			if err != nil || url != want || !runner.Running() {
				t.Fatalf("startup: %q, %v", url, err)
			}
			remote := <-ready
			forward := struct {
				Addr       string
				Port       uint32
				Origin     string
				OriginPort uint32
			}{"localhost", remote.port, "192.0.2.1", 12345}
			stream, requests, err := remote.conn.OpenChannel("forwarded-tcpip", ssh.Marshal(forward))
			if err != nil {
				t.Fatal(err)
			}
			go ssh.DiscardRequests(requests)
			defer stream.Close()
			io.WriteString(stream, "GET / HTTP/1.1\r\nHost: fixture\r\nConnection: close\r\n\r\n")
			resp, err := http.ReadResponse(bufio.NewReader(stream), nil)
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil || string(body) != "test data" {
				t.Fatalf("unexpected response %q: %v", body, err)
			}
			fmt.Fprintln(remote.shell, strings.Replace(banner, "fixture", "rotated", 1))
			select {
			case err := <-exits:
				if !errors.Is(err, errSSHRotated) || runner.Running() {
					t.Fatal("rotation not reported", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("rotation left stale tunnel active")
			}
		})
	}
}

func TestSSHRejectsChangedHostKey(t *testing.T) {
	runner, _ := localSSHServer(t, provider.Localhost, registration)
	runner.provider.fingerprint = "SHA256:wrong"
	if _, err := runner.Start(t.Context(), 12345, nil); !errors.Is(err, errSSHKey) || runner.Running() {
		t.Fatal("bad host identity not rejected", err)
	}
}

func TestSSHDetectsUnexpectedDisconnect(t *testing.T) {
	runner, ready := localSSHServer(t, provider.Localhost, registration)
	exits := make(chan error, 1)
	if _, err := runner.Start(t.Context(), 12345, func(err error) { exits <- err }); err != nil {
		t.Fatal(err)
	}
	(<-ready).conn.Close()
	select {
	case err := <-exits:
		if !errors.Is(err, errSSHClosed) || runner.Running() {
			t.Fatal("disconnect not reported", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("connection loss left tunnel active")
	}
}

func TestSSHStopClosesActiveTunnelWithoutFailure(t *testing.T) {
	runner, ready := localSSHServer(t, provider.Localhost, registration)
	if _, err := runner.Start(t.Context(), 12345, func(error) { t.Error("user stop reported as failure") }); err != nil {
		t.Fatal(err)
	}
	remote := <-ready
	stopped := make(chan struct{})
	go func() {
		runner.Stop()
		runner.Stop()
		remote.conn.Wait()
		close(stopped)
	}()
	select {
	case <-stopped:
		if runner.Running() {
			t.Fatal("runner still active after stop")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("stop did not close the remote connection")
	}
}

func TestSSHStopAndTimeoutInterruptStalledHandshake(t *testing.T) {
	for _, mode := range []string{"stop", "cancel", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			listener, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			listener.(*net.TCPListener).SetDeadline(time.Now().Add(2 * time.Second))
			runner := NewSSHRunner(provider.Localhost, nil)
			runner.provider.address = listener.Addr().String()
			if mode == "timeout" {
				runner.startupTimeout = 100 * time.Millisecond
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan error, 1)
			go func() {
				_, err := runner.Start(ctx, 12345, func(error) { t.Error("unexpected exit callback") })
				done <- err
			}()
			raw, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer raw.Close()
			switch mode {
			case "cancel":
				cancel()
			case "stop":
				go runner.Stop()
			}
			select {
			case err := <-done:
				if err == nil || runner.Running() || (mode != "timeout" && !errors.Is(err, context.Canceled)) {
					t.Fatal("stalled handshake", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("timeout or cancellation not honored")
			}
		})
	}
}
