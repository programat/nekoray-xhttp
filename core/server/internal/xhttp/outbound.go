// Package xhttp embeds a TCP-only VLESS/REALITY client in the sing-box router.
package xhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/log"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	_ "github.com/xtls/xray-core/app/dispatcher"
	_ "github.com/xtls/xray-core/app/log"
	_ "github.com/xtls/xray-core/app/proxyman/inbound"
	_ "github.com/xtls/xray-core/app/proxyman/outbound"
	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/infra/conf/serial"
	_ "github.com/xtls/xray-core/proxy/vless/outbound"
	_ "github.com/xtls/xray-core/transport/internet/reality"
	_ "github.com/xtls/xray-core/transport/internet/splithttp"
)

const Type = "xray-xhttp"

type Options struct {
	Server      string `json:"server"`
	Port        uint16 `json:"server_port"`
	UUID        string `json:"uuid"`
	SNI         string `json:"sni"`
	PublicKey   string `json:"public_key"`
	ShortID     string `json:"short_id"`
	Fingerprint string `json:"fingerprint"`
	SpiderX     string `json:"spider_x"`
	Host        string `json:"host"`
	Path        string `json:"path"`
	Mode        string `json:"mode"`
	Extra       string `json:"extra"`
}

func Register(r *outbound.Registry) {
	outbound.Register(r, Type, newOutbound)
}

type client struct {
	outbound.Adapter
	instance *core.Instance
	lifetime context.Context
}

func newOutbound(_ context.Context, _ adapter.Router, _ log.ContextLogger, tag string, opts Options) (adapter.Outbound, error) {
	config, err := opts.build()
	if err != nil {
		return nil, err
	}
	instance, err := core.New(config)
	if err != nil {
		return nil, errors.New("cannot initialize XHTTP client")
	}
	return &client{Adapter: outbound.NewAdapter(Type, tag, []string{N.NetworkTCP}, nil), instance: instance}, nil
}

func (opts Options) build() (*core.Config, error) {
	if opts.Server == "" || opts.Port == 0 || opts.UUID == "" || opts.PublicKey == "" || opts.SNI == "" {
		return nil, errors.New("incomplete VLESS XHTTP REALITY profile")
	}
	if opts.Fingerprint == "" {
		opts.Fingerprint = "chrome"
	}
	type object = map[string]any
	transport := object{"path": opts.Path, "host": opts.Host, "mode": opts.Mode}
	if opts.Extra != "" {
		var extra map[string]json.RawMessage
		if json.Unmarshal([]byte(opts.Extra), &extra) != nil || extra == nil {
			return nil, errors.New("invalid XHTTP extra")
		}
		// Only pass transport tuning. A subscription must not inject another dialer.
		for key := range extra {
			switch key {
			case "xmux", "xPaddingBytes", "scMaxEachPostBytes", "scMinPostsIntervalMs", "scMaxBufferedPosts", "scStreamUpServerSecs", "noGRPCHeader", "noSSEHeader":
			default:
				return nil, errors.New("unsupported XHTTP extra field")
			}
		}
		transport["extra"] = extra
	}
	reality := object{"serverName": opts.SNI, "publicKey": opts.PublicKey, "shortId": opts.ShortID, "fingerprint": opts.Fingerprint, "spiderX": opts.SpiderX}
	server := object{"address": opts.Server, "port": opts.Port, "users": []object{{"id": opts.UUID, "encryption": "none"}}}
	proxy := object{
		"protocol": "vless", "settings": object{"vnext": []object{server}},
		"streamSettings": object{"network": "xhttp", "security": "reality", "realitySettings": reality, "xhttpSettings": transport},
	}
	raw, err := json.Marshal(object{"log": object{"loglevel": "none"}, "outbounds": []object{proxy}})
	if err != nil {
		return nil, errors.New("invalid XHTTP options")
	}
	config, err := serial.LoadJSONConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, errors.New("invalid VLESS XHTTP REALITY configuration")
	}
	return config, nil
}

func (c *client) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage != adapter.StartStateStart {
		return nil
	}
	c.lifetime = scope.Context()
	scope.Add(c.Close)
	return c.instance.Start()
}

func (c *client) Close() error { return c.instance.Close() }

func (c *client) DialContext(ctx context.Context, network string, dest M.Socksaddr) (net.Conn, error) {
	if N.NetworkName(network) != N.NetworkTCP {
		return nil, net.UnknownNetworkError(network)
	}
	return dialStream(ctx, c.lifetime, func(streamCtx context.Context) (net.Conn, error) {
		return core.Dial(streamCtx, c.instance, xnet.TCPDestination(xnet.ParseAddress(dest.AddrString()), xnet.Port(dest.Port)))
	})
}

// Xray keeps the context for the entire stream. sing-box may cancel the
// dial context immediately after adding a DNS connection to its pool.
func dialStream(ctx, lifetime context.Context, dial func(context.Context) (net.Conn, error)) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := lifetime.Err(); err != nil {
		return nil, err
	}
	streamCtx, cancel := context.WithCancel(lifetime)
	stop := context.AfterFunc(ctx, cancel)
	conn, err := dial(streamCtx)
	if !stop() || err != nil {
		cancel()
		if conn != nil {
			conn.Close()
		}
		if err != nil {
			return nil, err
		}
		return nil, ctx.Err()
	}
	return &streamConn{Conn: conn, cancel: cancel}, nil
}

type streamConn struct {
	net.Conn
	cancel context.CancelFunc
}

func (c *streamConn) Close() error {
	c.cancel()
	return c.Conn.Close()
}

func (c *client) ListenPacket(context.Context, M.Socksaddr) (net.PacketConn, error) {
	return nil, net.UnknownNetworkError("udp")
}
