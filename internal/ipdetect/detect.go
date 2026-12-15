// Package ipdetect asks documented IP APIs through an explicit loopback proxy.
// A failed lookup never falls back to a direct connection.
package ipdetect

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/proxy"
	"tunvexa/internal/domain"
	"tunvexa/internal/subscriptions"
)

// Report is safe to print. It contains no profile secrets.
type Report struct {
	Cached      bool      `json:"cached,omitempty"`
	IPv4        string    `json:"ipv4,omitempty"`
	IPv6        string    `json:"ipv6,omitempty"`
	Country     string    `json:"country,omitempty"`
	CountryCode string    `json:"country_code,omitempty"`
	Provider    string    `json:"provider,omitempty"`
	Checked     time.Time `json:"checked_at"`
	IPv4Status  string    `json:"ipv4_status"`
	IPv6Status  string    `json:"ipv6_status"`
	Summary     string    `json:"summary"`
}

type endpoints struct {
	V4, V6, Geo string
}

var live = endpoints{
	V4:  "https://api.ipify.org?format=json",
	V6:  "https://api6.ipify.org?format=json",
	Geo: "https://api.myip.com/",
}

// ThroughProxy sends every lookup through the given loopback SOCKS port.
// host must be 127.0.0.1 or ::1. The HTTP client does not honor proxy
// environment variables.
func ThroughProxy(ctx context.Context, host string, port int) (Report, error) {
	if host != "127.0.0.1" && host != "::1" || port < 1 || port > 65535 {
		return Report{}, domain.Fail(domain.Policy, "IP checks run only through a loopback proxy. No direct request was sent.")
	}
	dialer, err := proxy.FromURL(&url.URL{Scheme: "socks5", Host: net.JoinHostPort(host, strconv.Itoa(port))}, &net.Dialer{Timeout: 5 * time.Second})
	if err != nil {
		return Report{}, lookupFailed
	}
	ctxDial, ok := dialer.(proxy.ContextDialer)
	if !ok {
		return Report{}, lookupFailed
	}
	client := &http.Client{Timeout: 8 * time.Second, Transport: &http.Transport{
		DialContext:        ctxDial.DialContext,
		DisableCompression: true, MaxResponseHeaderBytes: 16384,
		DisableKeepAlives:     true,
		ForceAttemptHTTP2:     false,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 8 * time.Second,
		MaxIdleConns:          2,
	}}
	report := detect(ctx, client, live)
	if report.IPv4 == "" && report.IPv6 == "" {
		return report, lookupFailed
	}
	return report, nil
}

var lookupFailed = domain.Fail(domain.Connection, "Public IP verification unavailable. No direct request was sent.")

func detect(ctx context.Context, client *http.Client, ep endpoints) Report {
	report := Report{Checked: time.Now().UTC(), IPv4Status: "Not Available", IPv6Status: "Not Available", Provider: "ipify.org, api.myip.com"}
	if ip, ok := one(ctx, client, ep.V4); ok && ip.Is4() {
		report.IPv4, report.IPv4Status = ip.String(), "Available"
	}
	if ip, ok := one(ctx, client, ep.V6); ok && ip.Is6() {
		report.IPv6, report.IPv6Status = ip.String(), "Available"
	}
	if report.IPv4 != "" || report.IPv6 != "" {
		if geo, ok := location(ctx, client, ep.Geo); ok && (geo.IP == report.IPv4 || geo.IP == report.IPv6) {
			report.Country, report.CountryCode = geo.Country, geo.CC
		}
	}
	switch {
	case report.IPv4 == "" && report.IPv6 == "":
		report.Summary = "Public IP: Verification unavailable"
	default:
		report.Summary = "Public IP verified through the selected proxy"
	}
	return report
}

func one(ctx context.Context, client *http.Client, raw string) (netip.Addr, bool) {
	var body struct {
		IP string `json:"ip"`
	}
	if err := getJSON(ctx, client, raw, &body); err != nil {
		return netip.Addr{}, false
	}
	ip, err := netip.ParseAddr(body.IP)
	if err != nil || ip.Is4In6() || !subscriptions.PublicAddress(ip) {
		return netip.Addr{}, false
	}
	return ip, true
}

type geoBody struct {
	IP      string `json:"ip"`
	Country string `json:"country"`
	CC      string `json:"cc"`
}

func location(ctx context.Context, client *http.Client, raw string) (geoBody, bool) {
	var body geoBody
	if err := getJSON(ctx, client, raw, &body); err != nil {
		return geoBody{}, false
	}
	ip, err := netip.ParseAddr(body.IP)
	if err != nil || ip.Is4In6() || !subscriptions.PublicAddress(ip) || body.CC == "XX" || Label(body.CC, "", true) == "Unverified" || !domain.Text(body.Country) || strings.TrimSpace(body.Country) == "" || len(body.Country) > 80 {
		return geoBody{}, false
	}
	body.IP = ip.String()
	return body, true
}

func getJSON(ctx context.Context, client *http.Client, raw string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return err
	}
	if req.URL.Scheme != "https" || req.URL.User != nil || req.URL.Hostname() == "" {
		return lookupFailed
	}
	req.Header.Set("Accept", "application/json")
	secure := *client
	secure.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := secure.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return domain.Fail(domain.Connection, "unavailable")
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 4097))
	if err != nil {
		return err
	}
	if len(b) > 4096 || !utf8.Valid(b) {
		return lookupFailed
	}
	return json.Unmarshal(b, dest)
}

// Label renders an ISO 3166-1 alpha-2 code. ASCII mode keeps the code only.
func Label(cc, country string, ascii bool) string {
	if len(cc) != 2 || cc[0] < 'A' || cc[0] > 'Z' || cc[1] < 'A' || cc[1] > 'Z' {
		return "Unverified"
	}
	name := country
	if name == "" {
		name = cc
	}
	if ascii {
		return cc + " " + name
	}
	a := rune(cc[0]-'A') + 0x1F1E6
	b := rune(cc[1]-'A') + 0x1F1E6
	return string([]rune{a, b}) + " " + name
}

func (r Report) Display(ascii bool) string {
	label := ""
	if r.CountryCode != "" {
		label = Label(r.CountryCode, r.Country, ascii) + " "
	}
	return strings.TrimSpace(label + r.IPv4 + " " + r.IPv6)
}
