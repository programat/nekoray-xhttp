package boxbox

import (
	"context"
	"net"
	"sync/atomic"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/trafficcontrol"
	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/bufio"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/service"
)

type Options = box.Options
type Box struct {
	*box.Box
	ctx      context.Context
	counters trafficCounters
}

func (s *Box) Context() context.Context { return s.ctx }
func New(opts Options) (*Box, error) {
	opts.Context = service.ContextWithDefaultRegistry(opts.Context)
	instance, err := box.New(opts)
	if err != nil {
		return nil, err
	}
	b := &Box{Box: instance, ctx: opts.Context}
	if service.PtrFromContext[trafficcontrol.Manager](opts.Context) != nil {
		b.counters = make(trafficCounters)
		for _, out := range instance.Outbound().Outbounds() {
			b.counters[out.Tag()] = new(counter)
		}
		instance.Router().AppendTracker(b.counters)
	}
	return b, nil
}

// The desktop adds every sample to its own totals, so drain each interval once.
type counter struct{ up, down atomic.Int64 }
type trafficCounters map[string]*counter

func (s *Box) TotalOutbound(tag string) (int64, int64) {
	if c := s.counters[tag]; c != nil {
		return c.up.Swap(0), c.down.Swap(0)
	}
	return 0, 0
}
func (t trafficCounters) RoutedConnection(_ context.Context, conn net.Conn, _ adapter.InboundContext, _ adapter.Rule, out adapter.Outbound) net.Conn {
	if out != nil {
		if c := t[out.Tag()]; c != nil {
			return bufio.NewInt64CounterConn(conn, []*atomic.Int64{&c.up}, []*atomic.Int64{&c.down})
		}
	}
	return conn
}
func (t trafficCounters) RoutedPacketConnection(_ context.Context, conn N.PacketConn, _ adapter.InboundContext, _ adapter.Rule, out adapter.Outbound) N.PacketConn {
	if out != nil {
		if c := t[out.Tag()]; c != nil {
			return bufio.NewInt64CounterPacketConn(conn, []*atomic.Int64{&c.up}, nil, []*atomic.Int64{&c.down}, nil)
		}
	}
	return conn
}
func (t trafficCounters) RoutedFlow(context.Context, adapter.InboundContext, adapter.Rule, adapter.Outbound) tun.FlowTracker {
	return nil
}
