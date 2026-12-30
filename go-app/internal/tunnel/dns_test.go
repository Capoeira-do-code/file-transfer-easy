package tunnel

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

const testHostname = "fixture.trycloudflare.com"

func TestHTTPSLookupRequiresMatchingPublicRecord(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       dnsResult
	}{
		{"A record", `{"Status":0,"Answer":[{"name":"fixture.trycloudflare.com.","type":1,"data":"203.0.113.1"}]}`, published},
		{"alias", `{"Status":0,"Answer":[{"name":"fixture.trycloudflare.com","type":5,"data":"cdn.example."},{"name":"cdn.example.","type":1,"data":"203.0.113.1"}]}`, published},
		{"not published", `{"Status":3,"Answer":[]}`, unpublished},
		{"no data", `{"Status":0,"Question":[{"name":"fixture.trycloudflare.com.","type":1}],"Answer":[]}`, unpublished},
		{"CNAME alone", `{"Status":0,"Answer":[{"name":"fixture.trycloudflare.com","type":5,"data":"cdn.example"}]}`, unreachable},
		{"unrelated", `{"Status":0,"Answer":[{"name":"other.example.","type":1,"data":"203.0.113.1"}]}`, unreachable},
		{"loopback", `{"Status":0,"Answer":[{"name":"fixture.trycloudflare.com.","type":1,"data":"127.0.0.1"}]}`, unreachable},
		{"private", `{"Status":0,"Answer":[{"name":"fixture.trycloudflare.com.","type":1,"data":"192.168.10.1"}]}`, unreachable},
		{"invalid", `{"Status":0,"Answer":[{"name":"fixture.trycloudflare.com.","type":1,"data":"bad"}]}`, unreachable},
		{"captive portal", `<html>login</html>`, unreachable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("name") != testHostname || r.URL.Query().Get("type") != "A" || r.Header.Get("Accept") != "application/dns-json" {
					t.Errorf("unexpected query %s / %v", r.URL, r.Header)
				}
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			if got := httpsLookup(server.URL)(t.Context(), testHostname); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestDNSBlockedTransportDoesNotDelayFallback(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()
		cancelled := make(chan struct{})
		blocked := dnsProbe{0, func(ctx context.Context, _ string) dnsResult {
			<-ctx.Done()
			close(cancelled)
			return unreachable
		}}
		fallback := dnsProbe{time.Second, func(_ context.Context, host string) dnsResult { return published }}
		if !waitForRecord(t.Context(), testHostname, nil, blocked, fallback) || time.Since(started) != time.Second {
			t.Fatal("blocked resolver delayed the positive answer")
		}
		<-cancelled
	})
}

func TestDNSWaitsForPublicationWithoutPrimingRecursiveCaches(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()
		authority := dnsProbe{0, func(context.Context, string) dnsResult {
			if time.Since(started) < 14*time.Minute {
				return unpublished
			}
			return published
		}}
		fallback := dnsProbe{time.Second, func(context.Context, string) dnsResult {
			t.Error("primed a recursive cache during DNS propagation")
			return unreachable
		}}
		if !waitForRecord(t.Context(), testHostname, nil, authority, fallback) || time.Since(started) < 14*time.Minute {
			t.Fatal("gave up on an active but delayed tunnel")
		}
	})
}

func TestDNSNeverPublishesOnTimeout(t *testing.T) {
	for _, tc := range []struct {
		result dnsResult
		want   time.Duration
	}{{unreachable, noReplyTimeout}, {unpublished, ResolveTimeout}} {
		synctest.Test(t, func(t *testing.T) {
			started := time.Now()
			blocked := dnsProbe{0, func(ctx context.Context, _ string) dnsResult { return tc.result }}
			if waitForRecord(t.Context(), testHostname, nil, blocked) || time.Since(started) != tc.want {
				t.Fatalf("unexpected DNS result after %s", time.Since(started))
			}
		})
	}
}

type fixtureZone struct{ t *testing.T }

func (z fixtureZone) LookupNS(_ context.Context, name string) ([]*net.NS, error) {
	if name != "trycloudflare.com." {
		z.t.Fatalf("unexpected NS query %q", name)
	}
	return []*net.NS{
		{Host: "unrelated.example."},
		{Host: "test.ns.cloudflare.com.invalid."},
		{Host: "private.ns.cloudflare.com."},
		{Host: "one.ns.cloudflare.com."},
		{Host: "two.ns.cloudflare.com."},
	}, nil
}

func (z fixtureZone) LookupIP(_ context.Context, network, name string) ([]net.IP, error) {
	if network != "ip4" {
		z.t.Fatal("unexpected lookup", network)
	}
	switch name {
	case "private.ns.cloudflare.com.":
		return []net.IP{net.IPv4(192, 168, 0, 1)}, nil
	case "one.ns.cloudflare.com.":
		return []net.IP{net.IPv4(203, 0, 113, 1)}, nil
	case "two.ns.cloudflare.com.":
		return []net.IP{net.IPv4(203, 0, 113, 2)}, nil
	}
	z.t.Fatal("unexpected lookup of untrusted name", name)
	return nil, nil
}

func TestAuthoritativeLookupRotatesOnlyValidServers(t *testing.T) {
	var queried string
	lookup := authoritativeLookup(fixtureZone{t}, func(server string) lookupFunc {
		return func(_ context.Context, name string) dnsResult {
			if name != testHostname {
				t.Fatal("unexpected record query", name)
			}
			queried = server
			return unpublished
		}
	})
	for _, want := range []string{"203.0.113.1:53", "203.0.113.2:53", "203.0.113.1:53"} {
		if got := lookup(t.Context(), testHostname); got != unpublished || queried != want {
			t.Fatalf("queried %s, want %s, result %v", queried, want, got)
		}
	}
}

func TestDirectLookupDistinguishesPublicationFromNXDOMAIN(t *testing.T) {
	// Loopback-only authoritative fixture. Echo the question and query ID,
	// omitting the client's optional EDNS records from our response.
	for _, want := range []dnsResult{unpublished, published} {
		server, err := net.ListenPacket("udp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			var buf [2048]byte
			const questionEnd = 12 + len(testHostname) + 2 + 4
			for {
				n, peer, err := server.ReadFrom(buf[:])
				if err != nil {
					return
				}
				if n < questionEnd {
					continue
				}
				response := buf[:questionEnd]
				binary.BigEndian.PutUint16(response[2:4], 0x8500) // QR, AA, RD
				clear(response[6:12])
				if want == unpublished {
					response[3] = 3 // NXDOMAIN
				} else if binary.BigEndian.Uint16(response[questionEnd-4:]) == 1 {
					response[7] = 1
					response = append(response, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 203, 0, 113, 1)
				}
				_, _ = server.WriteTo(response, peer)
			}
		}()
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		got := directLookup(server.LocalAddr().String())(ctx, testHostname)
		cancel()
		server.Close()
		if got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestDNSPublicReplyProtectsSystemCache(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := time.Now()
		authority := dnsProbe{0, func(context.Context, string) dnsResult { return unreachable }}
		https := dnsProbe{4 * time.Second, func(context.Context, string) dnsResult {
			if time.Since(started) < 90*time.Second {
				return unpublished
			}
			return published
		}}
		system := dnsProbe{24 * time.Second, func(context.Context, string) dnsResult {
			t.Error("queried system cache despite a valid DNS response")
			return unreachable
		}}
		if !waitForRecord(t.Context(), testHostname, nil, authority, https, system) {
			t.Fatal("did not wait for HTTPS DNS publication")
		}
	})
}
