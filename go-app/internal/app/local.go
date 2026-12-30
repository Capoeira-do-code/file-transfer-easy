package app

import (
	"errors"
	"net"
	"net/http"
)

// Prefer the interface with the default route. A LAN with no Internet
// gateway still works. UDP connect selects a route without sending data.
func localNetwork() *net.IPNet {
	var preferred net.IP
	if conn, err := net.Dial("udp4", "192.0.2.1:80"); err == nil {
		preferred = conn.LocalAddr().(*net.UDPAddr).IP
		conn.Close()
	}
	interfaces, _ := net.Interfaces()
	var first *net.IPNet
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			n, ok := addr.(*net.IPNet)
			if !ok || n.IP.To4() == nil || !n.IP.IsPrivate() {
				continue
			}
			if n.IP.Equal(preferred) {
				return n
			}
			if first == nil {
				first = n
			}
		}
	}
	return first
}

// Check the TCP peer, not any client-supplied forwarding headers.
func subnetOnly(network *net.IPNet, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || !network.Contains(net.ParseIP(host)) {
			http.Error(w, "Este enlace solo está disponible en la red local", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// LocalURL is usable while the public name is pending or unavailable.
func (a *App) LocalURL() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.lanSrv == nil || a.stopRequested {
		return ""
	}
	return a.lanURL
}

func (a *App) CopyLocalLink() error {
	url := a.LocalURL()
	if url == "" {
		return errors.New("el enlace local no está disponible")
	}
	if !a.native.SetClipboard(url) {
		return errors.New("no se pudo copiar al portapapeles")
	}
	return nil
}
