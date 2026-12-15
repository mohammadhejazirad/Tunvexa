package main

import (
	"context"
	"net"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/outbound"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/protocol/trojan"
	M "github.com/sagernet/sing/common/metadata"
)

// The 1.14.9 HTTPUpgrade server flushes 101 before Hijack cancels the HTTP
// background reader. If that reader consumes a byte, the Trojan inbound's
// single Read can reject an otherwise valid header. Allow the peer a brief
// handoff interval before releasing the lazy upstream connection. This is
// a compatibility mitigation, not proof of remote readiness. Never replay data.
const upgradeHandoff = 8 * time.Millisecond

type upgradeOutbound struct{ *trojan.Outbound }

func registerTrojan(registry *outbound.Registry) {
	outbound.Register(registry, C.TypeTrojan, func(ctx context.Context, router adapter.Router, logger log.ContextLogger, tag string, options option.TrojanOutboundOptions) (adapter.Outbound, error) {
		raw, err := trojan.NewOutbound(ctx, router, logger, tag, options)
		if err != nil || options.Transport == nil || options.Transport.Type != C.V2RayTransportTypeHTTPUpgrade {
			return raw, err
		}
		return &upgradeOutbound{raw.(*trojan.Outbound)}, nil
	})
}

func handoff[T interface{ Close() error }](ctx context.Context, c T, err error) (T, error) {
	if err != nil {
		return c, err
	}
	timer := time.NewTimer(upgradeHandoff)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
	if err := ctx.Err(); err != nil {
		_ = c.Close()
		var zero T
		return zero, err
	}
	return c, nil
}

func (o *upgradeOutbound) DialContext(ctx context.Context, network string, dst M.Socksaddr) (net.Conn, error) {
	c, err := o.Outbound.DialContext(ctx, network, dst)
	return handoff(ctx, c, err)
}
func (o *upgradeOutbound) ListenPacket(ctx context.Context, dst M.Socksaddr) (net.PacketConn, error) {
	c, err := o.Outbound.ListenPacket(ctx, dst)
	return handoff(ctx, c, err)
}
