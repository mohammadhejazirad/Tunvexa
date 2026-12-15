package subscriptions

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/proxy"
	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

type Policy struct {
	// Zero selects direct HTTPS with public destinations only.
	SOCKS     int
	Host      string
	PrivateIP string
	Format    string
	Timeout   time.Duration
}

type lookupFunc func(context.Context, string, string) ([]netip.Addr, error)
type dialFunc func(context.Context, string, string) (net.Conn, error)

// Check all answers before using any. Neither a SOCKS server nor a second
// DNS lookup gets to reinterpret a name after the destination check.
func checkedDial(lookup lookupFunc, connect dialFunc, pin netip.Addr) dialFunc {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, e := net.SplitHostPort(address)
		if e != nil {
			return nil, blocked
		}
		addrs, e := lookup(ctx, "ip", host)
		if e != nil || len(addrs) == 0 {
			return nil, failed
		}
		for _, ip := range addrs {
			if pin.IsValid() {
				if ip.Unmap() != pin {
					return nil, blocked
				}
			} else if !PublicAddress(ip) {
				return nil, blocked
			}
		}
		for _, ip := range addrs {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if c, e := connect(ctx, network, net.JoinHostPort(ip.Unmap().String(), port)); e == nil {
				return c, nil
			}
		}
		return nil, failed
	}
}

// PublicURL checks a candidate without DNS or network access. Fetch validates
// every resolved address again and dials only checked IP literals.
func PublicURL(raw string) bool {
	if (Policy{}).Validate(raw) != nil || strings.ContainsAny(raw, " #") {
		return false
	}
	u, _ := url.Parse(raw)
	host := strings.ToLower(u.Hostname())
	if ip, err := netip.ParseAddr(host); err == nil {
		return PublicAddress(ip)
	}
	return host != "localhost" && !strings.HasSuffix(host, ".localhost") && strings.Trim(host, "0123456789.") != ""
}

func (p Policy) Validate(raw string) error {
	if !profiles.FormatValid(p.Format) {
		return domain.Fail(domain.Invalid, "Unknown subscription format.")
	}
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 8192 || !allowed(u) || !domain.Text(raw) || strings.HasSuffix(u.Host, ":") {
		return blocked
	}
	if u.Port() != "" {
		if port, e := strconv.ParseUint(u.Port(), 10, 16); e != nil || port == 0 {
			return blocked
		}
	}
	if p.Timeout != 0 && (p.Timeout < time.Second || p.Timeout > 2*time.Minute) {
		return domain.Fail(domain.Invalid, "Choose a subscription timeout between 1s and 2m.")
	}
	if p.SOCKS != 0 && (p.SOCKS < 1024 || p.SOCKS > 65535) {
		return blocked
	}
	if p.PrivateIP != "" {
		// A private exception is for one exact, user-owned HTTPS service.
		// Never send a private address into the remote proxy's network.
		ip, e := netip.ParseAddr(p.PrivateIP)
		if e != nil || ip.Zone() != "" || ip.Is4In6() || (!ip.IsLoopback() && !ip.IsPrivate()) || p.SOCKS != 0 || u.Hostname() != p.PrivateIP {
			return blocked
		}
	}
	return nil
}

func (p Policy) Fetch(ctx context.Context, raw, etag, modified string) (Snapshot, error) {
	if e := p.Validate(raw); e != nil {
		return Snapshot{}, e
	}
	if p.Timeout == 0 {
		p.Timeout = 15 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, p.Timeout)
	defer cancel()

	tr, err := p.transport(ctx, net.DefaultResolver.LookupNetIP)
	if err != nil {
		return Snapshot{}, err
	}
	defer tr.CloseIdleConnections()
	return fetchAs(ctx, tr, raw, etag, modified, p.Format)
}

func (p Policy) transport(ctx context.Context, lookup lookupFunc) (*http.Transport, error) {
	d := &net.Dialer{Timeout: 5 * time.Second}
	dial := d.DialContext
	if p.SOCKS != 0 {
		if p.Host == "" {
			p.Host = "127.0.0.1"
		}
		if p.Host != "127.0.0.1" && p.Host != "::1" {
			return nil, domain.Fail(domain.Invalid, "Invalid loopback proxy host.")
		}
		gateway, err := proxy.SOCKS5("tcp", net.JoinHostPort(p.Host, strconv.Itoa(p.SOCKS)), nil, d)
		dialer, ok := gateway.(proxy.ContextDialer)
		if err != nil || !ok {
			return nil, failed
		}
		dial = dialer.DialContext
	}
	pin, _ := netip.ParseAddr(p.PrivateIP)
	checked := checkedDial(lookup, dial, pin)
	tr := &http.Transport{
		DialContext: func(dialCtx context.Context, network, address string) (net.Conn, error) {
			// net/http detaches in-flight dials from request cancellation.
			attempt, stop := context.WithTimeout(dialCtx, 5*time.Second)
			defer stop()
			unregister := context.AfterFunc(ctx, stop)
			defer unregister()
			return checked(attempt, network, address)
		},
		DisableCompression: true, DisableKeepAlives: true, MaxResponseHeaderBytes: 32768,
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	return tr, nil
}

func Fetch(ctx context.Context, raw, etag, modified string) (Snapshot, error) {
	return Policy{}.Fetch(ctx, raw, etag, modified)
}
