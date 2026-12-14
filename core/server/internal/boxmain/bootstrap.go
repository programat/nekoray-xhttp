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
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
)

// On macOS sing-box's direct mDNSResponder transport can stall before a
// proxy connection is opened. Use the OS lookup API for proxy addresses
// only. Keep normal DNS routing, explicit resolver options and TLS names.
type proxyHosts map[string]bool

func withProxyHosts(ctx context.Context, outbounds []option.Outbound) context.Context {
	if runtime.GOOS != "darwin" {
		return ctx
	}
	hosts := make(proxyHosts)
	for _, out := range outbounds {
		if v, ok := out.Options.(option.ServerOptionsWrapper); ok {
			server := v.TakeServerOptions()
			if server.ServerIsDomain() {
				hosts[mdns.CanonicalName(server.Server)] = true
			}
		}
	}
	return context.WithValue(ctx, proxyHostsKey{}, hosts)
}

type proxyHostsKey struct{}

func desktopDNSRegistry() *dns.TransportRegistry {
	r := include.DNSTransportRegistry()
	dns.RegisterTransport(r, C.DNSTypeLocal, func(ctx context.Context, logger log.ContextLogger, tag string, opts option.LocalDNSServerOptions) (adapter.DNSTransport, error) {
		base, err := local.NewTransport(ctx, logger, tag, opts)
		hosts, _ := ctx.Value(proxyHostsKey{}).(proxyHosts)
		if err != nil || tag != "dns-direct" || len(hosts) == 0 || !reflect.ValueOf(opts).IsZero() {
			return base, err
		}
		return &bootstrapDNS{base.(*local.Transport), hosts, net.DefaultResolver.LookupNetIP}, nil
	})
	return r
}

type bootstrapDNS struct {
	*local.Transport
	hosts  proxyHosts
	lookup func(context.Context, string, string) ([]netip.Addr, error)
}

func (d *bootstrapDNS) handles(m *mdns.Msg) bool {
	if len(m.Question) != 1 {
		return false
	}
	q := m.Question[0]
	return q.Qclass == mdns.ClassINET && (q.Qtype == mdns.TypeA || q.Qtype == mdns.TypeAAAA) && d.hosts[mdns.CanonicalName(q.Name)]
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
