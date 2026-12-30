package tunnel

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/Capoeira-do-code/file-transfer-easy/go-app/internal/provider"
)

const sshStartTimeout = 20 * time.Second

type sshProvider struct {
	address, user, fingerprint string
	algorithms                 []string
	forward, command           string
	names                      *regexp.Regexp
	jsonEvents                 bool
}

// Public pins from https://pinggy.io/help/ and https://localhost.run/docs/security.
// A change must be verified before updating the app. No TOFU, local SSH agent,
// keys, environment credentials, known_hosts or system SSH client are used.
var sshProviders = map[string]sshProvider{
	provider.Pinggy: {
		address: "free.pinggy.io:443", user: "a",
		fingerprint: "SHA256:nFd5rfJMGuZXvfeRzJ/BtT3TfksAxTWMajcrHRcI7AM",
		algorithms:  []string{ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256},
		forward:     "localhost:0", command: "x:https x:passpreflight",
		names: regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,61}[a-z0-9]\.(run\.pinggy-free\.link|free\.pinggy\.net|a\.pinggy\.link)$`),
	},
	provider.Localhost: {
		address: "localhost.run:22", user: "nokey", jsonEvents: true,
		fingerprint: "SHA256:pG6qrBxubYfWa1Zadu/V0NUgjEDiBds/7e2xzte/QNM",
		algorithms:  []string{ssh.KeyAlgoED25519},
		forward:     "localhost:80", command: "--output json --inject-http-proxy-headers",
		names: regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,61}[a-z0-9]\.(app\.lhr\.life|lhr\.life|localhost\.run)$`),
	},
}

// Only parse a registration event or a complete HTTPS announcement. Server
// output may also contain request URLs, connection IDs, QR codes and ads.
func (p sshProvider) announcement(line string) string {
	var host string
	if p.jsonEvents {
		var event struct {
			Type string
			Data struct{ Address string }
		}
		if json.Unmarshal([]byte(line), &event) != nil || event.Type != "run.localhost.tunnel.registered" {
			return ""
		}
		host = event.Data.Address
	} else {
		var ok bool
		host, ok = strings.CutPrefix(strings.TrimSpace(line), "https://")
		if !ok {
			return ""
		}
	}
	if !p.names.MatchString(host) {
		return ""
	}
	return "https://" + host
}

var (
	errSSHKey     = errors.New("la identidad del servidor SSH no coincide con la publicada por el proveedor")
	errSSHClosed  = errors.New("el proveedor ha cerrado la conexión del enlace")
	errSSHRotated = errors.New("el proveedor ha cambiado la dirección. Crea un enlace nuevo")
)

type sshSession struct {
	ctx       context.Context
	cancel    context.CancelFunc
	ready     chan string
	announced bool
	done      chan struct{}
	err       error
}

// SSHRunner forwards only to the loopback HTTP port of the share session.
type SSHRunner struct {
	provider       sshProvider
	startupTimeout time.Duration
	log            Logf
	mu             sync.Mutex
	current        *sshSession
}

func NewSSHRunner(id string, log Logf) *SSHRunner {
	return &SSHRunner{provider: sshProviders[id], startupTimeout: sshStartTimeout, log: log}
}

func (r *SSHRunner) Running() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.current != nil && r.current.ctx.Err() == nil
}

func (r *SSHRunner) Stop() {
	r.mu.Lock()
	s := r.current
	if s != nil {
		s.cancel()
	}
	r.mu.Unlock()
	if s != nil {
		<-s.done
	}
}

func (r *SSHRunner) Start(parent context.Context, port int, onExit func(error)) (string, error) {
	if r.provider.address == "" || port <= 0 || port > 65535 {
		return "", errors.New("proveedor o puerto de transferencia no válido")
	}
	if err := parent.Err(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(parent)
	s := &sshSession{ctx: ctx, cancel: cancel, ready: make(chan string), done: make(chan struct{})}
	r.mu.Lock()
	if r.current != nil {
		r.current.cancel()
	}
	r.current = s
	r.mu.Unlock()

	if r.log != nil {
		r.log("info", "Conectando por SSH a %s", r.provider.address)
	}
	go func() {
		err := r.provider.run(s, port)
		r.mu.Lock()
		notify := r.current == s && s.announced && ctx.Err() == nil
		if r.current == s {
			r.current = nil
		}
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		s.err = err
		cancel()
		close(s.done)
		r.mu.Unlock()
		if notify && onExit != nil {
			onExit(err)
		}
	}()

	select {
	case base := <-s.ready:
		return base, nil
	case <-s.done:
		return "", s.err
	case <-time.After(r.startupTimeout):
		cancel()
		<-s.done
		return "", errors.New("el proveedor SSH no ha confirmado el enlace a tiempo")
	}
}

func (p sshProvider) run(s *sshSession, port int) error {
	// Generate a fresh identity for this connection only. The SSH library
	// attempts anonymous authentication first.
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return errors.New("no se pudo generar la identidad temporal SSH")
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		return errors.New("no se pudo iniciar la identidad temporal SSH")
	}
	cfg := &ssh.ClientConfig{
		User: p.user, HostKeyAlgorithms: p.algorithms, Auth: []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			if ssh.FingerprintSHA256(key) != p.fingerprint {
				return errSSHKey
			}
			return nil
		},
	}
	dialer := net.Dialer{Timeout: 10 * time.Second, KeepAliveConfig: net.KeepAliveConfig{Enable: true, Idle: 15 * time.Second, Interval: 10 * time.Second, Count: 3}}
	raw, err := dialer.DialContext(s.ctx, "tcp", p.address)
	if err != nil {
		return errors.New("no se pudo conectar al proveedor SSH. Comprueba tu conexión")
	}
	defer raw.Close()
	// Close the underlying socket to interrupt a handshake, a stalled
	// channel request or a blocked read, even before we have an SSH client.
	stop := context.AfterFunc(s.ctx, func() { raw.Close() })
	defer stop()
	conn, channels, requests, err := ssh.NewClientConn(raw, p.address, cfg)
	if err != nil {
		if errors.Is(err, errSSHKey) {
			return errSSHKey
		}
		return errors.New("no se pudo establecer una conexión SSH con el proveedor")
	}
	client := ssh.NewClient(conn, channels, requests)
	defer client.Close()
	listener, err := client.Listen("tcp", p.forward)
	if err != nil {
		return errors.New("el proveedor SSH no aceptó el enlace")
	}
	go func() {
		forwardSSH(s.ctx, listener, port)
		// If we lose the forward, stop reporting this tunnel as available.
		raw.Close()
	}()
	shell, control, err := client.OpenChannel("session", nil)
	if err != nil {
		return errSSHClosed
	}
	go ssh.DiscardRequests(control)
	go io.Copy(io.Discard, shell.Stderr())
	// localhost.run emits registration events without confirming exec.
	// Requesting an acknowledgement can leave Session.Start blocked.
	if _, err := shell.SendRequest("exec", false, ssh.Marshal(struct{ Command string }{p.command})); err != nil {
		return errSSHClosed
	}
	scanner := bufio.NewScanner(shell)
	scanner.Buffer(make([]byte, 0, 16384), 256*1024)
	var selected string
	var alias string
	for scanner.Scan() {
		base := p.announcement(scanner.Text())
		if base == "" || base == selected {
			continue
		}
		if selected != "" {
			// Pinggy advertises two aliases at startup. Track changes to
			// the selected domain independently of the secondary alias.
			_, a, _ := strings.Cut(base, ".")
			_, b, _ := strings.Cut(selected, ".")
			if !p.jsonEvents && a != b && (alias == "" || alias == base) {
				alias = base
				continue
			}
			return errSSHRotated
		}
		selected = base
		select {
		case s.ready <- base:
			s.announced = true
		case <-s.ctx.Done():
			return s.ctx.Err()
		}
	}
	return errSSHClosed
}

func forwardSSH(ctx context.Context, listener net.Listener, port int) {
	target := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	for {
		remote, err := listener.Accept()
		if err != nil {
			return
		}
		go relaySSH(ctx, remote, target)
	}
}

func relaySSH(ctx context.Context, remote net.Conn, target string) {
	defer remote.Close()
	local, err := (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "tcp4", target)
	if err != nil {
		return
	}
	defer local.Close()
	stop := context.AfterFunc(ctx, func() { local.Close() })
	defer stop()
	go func() {
		io.Copy(local, remote)
		// Preserve the HTTP response after the peer half-closes its request.
		if tcp, ok := local.(*net.TCPConn); ok {
			tcp.CloseWrite()
		}
	}()
	io.Copy(remote, local)
}
