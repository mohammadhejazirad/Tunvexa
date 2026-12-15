// Command tunvexa-core hosts the pinned upstream networking library in an
// unprivileged process. Only the private controller protocol is accepted.
package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/certificate"
	"github.com/sagernet/sing-box/adapter/endpoint"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/adapter/service"
	"github.com/sagernet/sing-box/dns"
	"github.com/sagernet/sing-box/dns/transport/local"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/protocol/anytls"
	"github.com/sagernet/sing-box/protocol/http"
	"github.com/sagernet/sing-box/protocol/hysteria2"
	"github.com/sagernet/sing-box/protocol/mixed"
	"github.com/sagernet/sing-box/protocol/shadowsocks"
	"github.com/sagernet/sing-box/protocol/socks"
	"github.com/sagernet/sing-box/protocol/trojan"
	"github.com/sagernet/sing-box/protocol/tuic"
	tunin "github.com/sagernet/sing-box/protocol/tun"
	"github.com/sagernet/sing-box/protocol/vless"
	"github.com/sagernet/sing-box/protocol/vmess"
	tun "github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/bufio"
	sj "github.com/sagernet/sing/common/json"
	"github.com/sagernet/sing/common/network"
	services "github.com/sagernet/sing/service"
	"tunvexa/internal/profiles"
)

type totals struct{ upload, download atomic.Int64 }

func (t *totals) RoutedConnection(_ context.Context, c net.Conn, _ adapter.InboundContext, _ adapter.Rule, _ adapter.Outbound) net.Conn {
	return bufio.NewInt64CounterConn(c, []*atomic.Int64{&t.upload}, []*atomic.Int64{&t.download})
}
func (t *totals) RoutedPacketConnection(_ context.Context, c network.PacketConn, _ adapter.InboundContext, _ adapter.Rule, _ adapter.Outbound) network.PacketConn {
	return bufio.NewInt64CounterPacketConn(c, []*atomic.Int64{&t.upload}, nil, []*atomic.Int64{&t.download}, nil)
}

// Byte counters cover routed connections and packet connections only.
func (*totals) RoutedFlow(context.Context, adapter.InboundContext, adapter.Rule, adapter.Outbound) tun.FlowTracker {
	return nil
}

func registry(ctx context.Context) context.Context {
	in, out := inbound.NewRegistry(), outbound.NewRegistry()
	http.RegisterInbound(in)
	mixed.RegisterInbound(in)
	tunin.RegisterInbound(in)
	socks.RegisterInbound(in)
	for _, register := range []func(*outbound.Registry){
		socks.RegisterOutbound, http.RegisterOutbound, shadowsocks.RegisterOutbound, vmess.RegisterOutbound,
		vless.RegisterOutbound, trojan.RegisterOutbound, anytls.RegisterOutbound, hysteria2.RegisterOutbound, tuic.RegisterOutbound,
	} {
		register(out)
	}
	resolver := dns.NewTransportRegistry()
	local.RegisterTransport(resolver)
	return box.Context(ctx, in, out, endpoint.NewRegistry(), resolver, service.NewRegistry(), certificate.NewRegistry())
}
func main() { os.Exit(run()) }
func run() int {
	if len(os.Args) != 4 || os.Args[2] != "-c" || os.Args[3] != "stdin" || os.Args[1] != "run" && os.Args[1] != "check" || os.Geteuid() == 0 {
		return 2
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	ctx = registry(ctx)
	var request profiles.Request
	data, e := io.ReadAll(io.LimitReader(os.Stdin, 65537))
	defer clear(data)
	if e != nil || len(data) > 65536 || json.Unmarshal(data, &request) != nil {
		return 2
	}
	if request.MTU != 0 {
		ctx = services.ContextWith[adapter.PlatformInterface](ctx, descriptorPlatform{})
	}
	cfg, e := request.Configuration()
	if e != nil {
		return 2
	}
	defer clear(cfg)
	var options option.Options
	if sj.UnmarshalContext(ctx, cfg, &options) != nil {
		return 8
	}
	instance, e := box.New(box.Options{Context: ctx, Options: options})
	if e != nil {
		return 8
	}
	defer instance.Close()
	if os.Args[1] == "check" {
		return 0
	}
	var counters totals
	instance.Router().AppendTracker(&counters)
	if instance.Start() != nil {
		return 5
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		// Fixed-size output, never include connection metadata. The first frame
		// acknowledges successful startup. Health still requires external probes.
		values := [2]int64{counters.upload.Load(), counters.download.Load()}
		if binary.Write(os.Stdout, binary.BigEndian, values) != nil {
			return 5
		}
		select {
		case <-ctx.Done():
			return 0
		case <-ticker.C:
		}
	}
}
