package tunnel

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

const (
	// ResolveTimeout lets an already running Quick Tunnel survive slow DNS
	// publication. Recreating the tunnel would start that wait from zero.
	ResolveTimeout = 15 * time.Minute
	noReplyTimeout = 30 * time.Second
	queryTimeout   = 3 * time.Second
)

type dnsResult int

const (
	unreachable dnsResult = iota
	unpublished
	published
)

type lookupFunc func(context.Context, string) dnsResult

type dnsProbe struct {
	delay  time.Duration
	lookup lookupFunc
}

// WaitUntilResolvable sends only the hostname, never the sharing token.
// Prefer the authoritative servers: polling recursive DNS before publication
// can leave a cached NXDOMAIN long after the record actually exists.
func WaitUntilResolvable(ctx context.Context, rawURL string, log Logf) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || ctx.Err() != nil {
		return false
	}
	return waitForRecord(ctx, parsed.Hostname(), log,
		dnsProbe{0, authoritativeLookup(net.DefaultResolver, directLookup)},
		dnsProbe{4 * time.Second, httpsLookup("https://cloudflare-dns.com/dns-query")},
		dnsProbe{7 * time.Second, directLookup("1.1.1.1:53")},
		dnsProbe{15 * time.Second, directLookup("8.8.8.8:53")},
		dnsProbe{18 * time.Second, httpsLookup("https://dns.google/resolve")},
		dnsProbe{24 * time.Second, resolverLookup(net.DefaultResolver)},
	)
}

func pollInterval(elapsed time.Duration) time.Duration {
	switch {
	case elapsed < 20*time.Second:
		return 2 * time.Second
	case elapsed < time.Minute:
		return 5 * time.Second
	default:
		return 10 * time.Second
	}
}

// The first probe is authoritative. When it responds, leave recursive
// caches untouched. The last probe (OS cache) is only for networks on
// which neither direct queries nor DNS over HTTPS receive any answer.
func waitForRecord(parent context.Context, host string, log Logf, probes ...dnsProbe) bool {
	ctx, cancel := context.WithTimeout(parent, ResolveTimeout)
	defer cancel()
	if log != nil {
		log("info", "Comprobando la publicación del enlace…")
	}
	started := time.Now()
	results := make(chan dnsResult)
	var authoritative, publicReply atomic.Bool
	for i, probe := range probes {
		go func() {
			delay := probe.delay
			failures := 0
			for {
				select {
				case <-ctx.Done():
					return
				case <-time.After(delay):
				}
				delay = pollInterval(time.Since(started))
				if i != 0 && (authoritative.Load() || (i == len(probes)-1 && publicReply.Load())) {
					continue
				}
				query, stop := context.WithTimeout(ctx, queryTimeout)
				result := probe.lookup(query, host)
				stop()
				if result != unreachable {
					failures = 0
					if i == 0 {
						authoritative.Store(true)
					}
					if i != len(probes)-1 {
						publicReply.Store(true)
					}
				} else if i == 0 {
					// A single lost packet on one NS must not immediately
					// send the name to every other resolver.
					failures++
					if failures >= 2 {
						authoritative.Store(false)
					}
				}
				select {
				case results <- result:
				case <-ctx.Done():
					return
				}
			}
		}()
	}

	noReply := time.After(noReplyTimeout)
	for {
		select {
		case <-ctx.Done():
			if log != nil && parent.Err() == nil {
				log("warn", "Cloudflare no ha publicado el enlace en %d minutos", int(ResolveTimeout.Minutes()))
			}
			return false
		case <-noReply:
			if log != nil {
				log("warn", "Ningún servidor DNS ha podido verificar el enlace. Comprueba tu conexión")
			}
			return false
		case result := <-results:
			if result == unreachable {
				continue
			}
			noReply = nil // NXDOMAIN is a valid reply while publication is pending.
			if result == published && ctx.Err() == nil {
				if log != nil {
					log("info", "Enlace verificado en %s", time.Since(started).Round(time.Millisecond))
				}
				return true
			}
		}
	}
}

// A captive portal or DNS filter can return a loopback or LAN address.
func publicAddress(ip net.IP) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate()
}

type zoneResolver interface {
	LookupNS(context.Context, string) ([]*net.NS, error)
	LookupIP(context.Context, string, string) ([]net.IP, error)
}

// Discover nameservers for the fixed parent zone, never for a user-supplied
// domain. Accept only Cloudflare NS hosts with a public IPv4 address.
func authoritativeLookup(resolver zoneResolver, dial func(string) lookupFunc) lookupFunc {
	var servers []lookupFunc
	var next int
	return func(ctx context.Context, host string) dnsResult {
		if len(servers) == 0 {
			records, err := resolver.LookupNS(ctx, "trycloudflare.com.")
			if err != nil {
				return unreachable
			}
			for _, record := range records {
				name := strings.ToLower(strings.TrimSuffix(record.Host, "."))
				label, ok := strings.CutSuffix(name, ".ns.cloudflare.com")
				if !ok || label == "" || strings.Contains(label, ".") {
					continue
				}
				ips, _ := resolver.LookupIP(ctx, "ip4", name+".")
				for _, ip := range ips {
					if publicAddress(ip.To4()) {
						servers = append(servers, dial(net.JoinHostPort(ip.String(), "53")))
						break
					}
				}
				if len(servers) == 2 {
					break
				}
			}
		}
		if len(servers) == 0 {
			return unreachable
		}
		lookup := servers[next%len(servers)]
		next++
		return lookup(ctx, host)
	}
}

func directLookup(server string) lookupFunc {
	return resolverLookup(&net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: queryTimeout}).DialContext(ctx, network, server)
		},
	})
}

func resolverLookup(resolver *net.Resolver) lookupFunc {
	return func(ctx context.Context, host string) dnsResult {
		ips, err := resolver.LookupIP(ctx, "ip", host+".")
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return unpublished
		}
		for _, ip := range ips {
			if publicAddress(ip) {
				return published
			}
		}
		return unreachable
	}
}

// Cloudflare and Google support the same DNS-over-HTTPS JSON response.
// Reject redirects (including captive portals) and unrelated answers.
func httpsLookup(endpoint string) lookupFunc {
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return func(ctx context.Context, host string) dnsResult {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?type=A&name="+url.QueryEscape(host), nil)
		if err != nil {
			return unreachable
		}
		req.Header.Set("Accept", "application/dns-json")
		resp, err := client.Do(req)
		if err != nil {
			return unreachable
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return unreachable
		}
		var result struct {
			Status   *int
			TC       bool
			Question []struct {
				Name string
				Type int
			}
			Answer []struct {
				Name string
				Type int
				Data string
			}
		}
		err = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&result)
		if err != nil || result.Status == nil || result.TC {
			return unreachable
		}
		if *result.Status == 3 {
			return unpublished
		}
		if *result.Status != 0 {
			return unreachable
		}
		// A successful reply without an A record (NODATA) also proves
		// the service is reachable. Keep waiting for publication.
		if len(result.Answer) == 0 && len(result.Question) == 1 && result.Question[0].Type == 1 &&
			strings.EqualFold(strings.TrimSuffix(result.Question[0].Name, "."), host) {
			return unpublished
		}
		for _, answer := range result.Answer {
			if !strings.EqualFold(strings.TrimSuffix(answer.Name, "."), host) {
				continue
			}
			switch answer.Type {
			case 5: // CNAME
				host = strings.TrimSuffix(answer.Data, ".")
			case 1: // A
				if ip := net.ParseIP(answer.Data).To4(); publicAddress(ip) {
					return published
				}
			}
		}
		return unreachable
	}
}
