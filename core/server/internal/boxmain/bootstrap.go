package boxmain

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"reflect"
	"runtime"

	mdns "github.com/miekg/dns"
	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/dns"
	"github.com/sagernet/sing-box/dns/transport/local"
	multicast "github.com/sagernet/sing-box/dns/transport/mdns"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
)

// The local mDNSResponder transport can stall on macOS. In proxy mode
// let the OS resolve A/AAAA after sing-box has selected dns-direct.
// In TUN mode system DNS can point back at the tunnel, so preserve the
// existing bootstrap-only scope for that mode.
type localLookupScope struct {
	direct bool
	hosts  map[string]bool
}

type scopeKey struct{}

func withLocalLookup(ctx context.Context, opts *option.Options) context.Context {
	if runtime.GOOS != "darwin" {
		return ctx
	}
	scope := localLookupScope{direct: true}
	for _, in := range opts.Inbounds {
		if in.Type == C.TypeTun {
			scope.direct = false
			break
		}
	}
	if !scope.direct {
		scope.hosts = make(map[string]bool)
		for _, out := range opts.Outbounds {
			if v, ok := out.Options.(option.ServerOptionsWrapper); ok {
				server := v.TakeServerOptions()
				if server.ServerIsDomain() {
					scope.hosts[mdns.CanonicalName(server.Server)] = true
				}
			}
		}
	}
	return context.WithValue(ctx, scopeKey{}, scope)
}

func desktopDNSRegistry() *dns.TransportRegistry {
	r := include.DNSTransportRegistry()
	dns.RegisterTransport(r, C.DNSTypeLocal, func(ctx context.Context, logger log.ContextLogger, tag string, opts option.LocalDNSServerOptions) (adapter.DNSTransport, error) {
		base, err := local.NewTransport(ctx, logger, tag, opts)
		scope, ok := ctx.Value(scopeKey{}).(localLookupScope)
		if err != nil || tag != "dns-direct" || !ok || !reflect.ValueOf(opts).IsZero() {
			return base, err
		}
		return &bootstrapDNS{base.(*local.Transport), scope, net.DefaultResolver.LookupNetIP}, nil
	})
	return r
}

type bootstrapDNS struct {
	*local.Transport
	scope  localLookupScope
	lookup func(context.Context, string, string) ([]netip.Addr, error)
}

func (d *bootstrapDNS) handles(m *mdns.Msg) bool {
	if len(m.Question) != 1 {
		return false
	}
	q := m.Question[0]
	return q.Qclass == mdns.ClassINET && (q.Qtype == mdns.TypeA || q.Qtype == mdns.TypeAAAA) && (d.scope.direct && !multicast.IsLocalDomain(q.Name) || d.scope.hosts[mdns.CanonicalName(q.Name)])
}

func (d *bootstrapDNS) Exchange(ctx context.Context, m *mdns.Msg) (*mdns.Msg, error) {
	if !d.handles(m) {
		return d.Transport.Exchange(ctx, m)
	}
	q := m.Question[0]
	network := "ip4"
	if q.Qtype == mdns.TypeAAAA {
		network = "ip6"
	}
	ips, err := d.lookup(ctx, network, mdns.Fqdn(q.Name))
	var dnsErr *net.DNSError
	if err != nil && !(errors.As(err, &dnsErr) && dnsErr.IsNotFound) {
		return nil, err
	}
	// An absent address family is NODATA, not NXDOMAIN for the other family.
	return dns.FixedResponse(m.Id, q, ips, 60), nil
}

func (d *bootstrapDNS) ExchangeAsync(ctx context.Context, m *mdns.Msg, cb func(*mdns.Msg, error)) {
	if !d.handles(m) {
		d.Transport.ExchangeAsync(ctx, m, cb)
		return
	}
	go func() { cb(d.Exchange(ctx, m)) }()
}
