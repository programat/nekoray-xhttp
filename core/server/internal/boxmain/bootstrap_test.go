package boxmain

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"runtime"
	"testing"
	"time"

	mdns "github.com/miekg/dns"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing/service"
)

func TestDesktopBootstrap(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	b, cancel, err := Create([]byte(`{
  "log":{"disabled":true},
  "dns":{"servers":[{"type":"local","tag":"dns-direct"},{"type":"local","tag":"dns-local"}]},
  "route":{"default_domain_resolver":"dns-direct"},
  "outbounds":[
   {"type":"shadowsocks","tag":"proxy","server":"SS.example","server_port":443,"method":"aes-256-gcm","password":"test"},
   {"type":"hysteria2","tag":"proxy2","server":"hy.example","server_port":443,"password":"test","tls":{"enabled":true}}
  ]
 }`))
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	defer b.Close()
	manager := service.FromContext[adapter.DNSTransportManager](b.Context())
	direct, _ := manager.Transport("dns-direct")
	d, ok := direct.(*bootstrapDNS)
	if !ok {
		t.Fatalf("missing bootstrap resolver: %T", direct)
	}
	other, _ := manager.Transport("dns-local")
	if _, wrapped := other.(*bootstrapDNS); wrapped {
		t.Fatal("unrelated resolver changed")
	}
	for _, test := range []struct {
		name string
		typ  uint16
		want bool
	}{
		{"ss.example.", mdns.TypeA, true}, {"HY.example.", mdns.TypeAAAA, true},
		{"www.example.", mdns.TypeA, true}, {"meet.example.ru.", mdns.TypeAAAA, true}, {"printer.local.", mdns.TypeA, false}, {"ss.example.", mdns.TypeHTTPS, false},
	} {
		if d.handles(new(mdns.Msg).SetQuestion(test.name, test.typ)) != test.want {
			t.Errorf("unexpected routing for %v", test)
		}
	}
}

func TestProxyAddressLookup(t *testing.T) {
	d := &bootstrapDNS{scope: localLookupScope{hosts: map[string]bool{"ss.example.": true}}}
	if d.handles(new(mdns.Msg).SetQuestion("www.example.", mdns.TypeA)) {
		t.Fatal("unexpected lookup in TUN mode")
	}
	d.lookup = func(ctx context.Context, network, name string) ([]netip.Addr, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if name != "ss.example." {
			return nil, errors.New("unexpected host")
		}
		if network == "ip6" {
			return nil, &net.DNSError{IsNotFound: true}
		}
		if network != "ip4" {
			return nil, errors.New("unexpected address family")
		}
		return []netip.Addr{netip.MustParseAddr("192.0.2.1")}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := new(mdns.Msg).SetQuestion("ss.example.", mdns.TypeA)
	done := make(chan struct{})
	d.ExchangeAsync(ctx, q, func(m *mdns.Msg, err error) {
		defer close(done)
		if err != nil || m == nil || m.Id != q.Id || len(m.Answer) != 1 || m.Answer[0].(*mdns.A).A.String() != "192.0.2.1" {
			t.Errorf("unexpected A reply: %v %v", m, err)
		}
	})
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("callback timeout")
	}
	m, err := d.Exchange(ctx, new(mdns.Msg).SetQuestion("ss.example.", mdns.TypeAAAA))
	if err != nil || m.Rcode != mdns.RcodeSuccess || len(m.Answer) != 0 {
		t.Fatal("missing AAAA must not invalidate A")
	}
	cancel()
	if _, err = d.Exchange(ctx, q); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
