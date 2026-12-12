package transport

import (
	"context"
	"crypto/tls"
	"net"
	"net/http/httptrace"
	"net/netip"
	"sync"
)

// Probe keeps only the stage reached and a possible synthetic DNS signal.
// Trace hooks may run concurrently and even after RoundTrip returns.
type Probe struct {
	mu        sync.Mutex
	stage     string
	synthetic bool
}
type probeKey struct{}

func WithProbe(ctx context.Context) (context.Context, *Probe) {
	p := &Probe{stage: "unknown"}
	trace := &httptrace.ClientTrace{
		DNSStart: func(httptrace.DNSStartInfo) { p.set("dns") },
		DNSDone: func(i httptrace.DNSDoneInfo) {
			if i.Err == nil {
				p.set("unknown")
			}
		},
		ConnectStart: func(_, address string) {
			host, _, _ := net.SplitHostPort(address)
			ip, _ := netip.ParseAddr(host)
			p.mu.Lock()
			p.stage = "tcp"
			p.synthetic = netip.MustParsePrefix("198.18.0.0/15").Contains(ip.Unmap())
			p.mu.Unlock()
		},
		ConnectDone: func(_, _ string, err error) {
			if err == nil {
				p.set("unknown")
			}
		},
		TLSHandshakeStart: func() { p.set("tls") },
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err == nil {
				p.set("unknown")
			}
		},
		GotConn:              func(httptrace.GotConnInfo) { p.set("http") },
		GotFirstResponseByte: func() { p.set("http") },
	}
	return httptrace.WithClientTrace(context.WithValue(ctx, probeKey{}, p), trace), p
}
func (p *Probe) set(stage string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stage = stage
}

// MarkResponse records failures after HTTP headers, including on custom transports.
func MarkResponse(ctx context.Context, parse bool) {
	if p, _ := ctx.Value(probeKey{}).(*Probe); p != nil {
		if parse {
			p.set("gateway_parse")
		} else {
			p.set("http")
		}
	}
}

func (p *Probe) Failure() (string, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.stage, p.stage == "tcp" && p.synthetic
}
