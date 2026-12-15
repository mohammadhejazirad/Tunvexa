// Package anyconnect validates a closed local JSON schema for TLS gateways.
package anyconnect

import (
	"bytes"
	"encoding/json"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"tunvexa/internal/domain"
	"unicode/utf8"
)

type Profile struct {
	Server   string `json:"server"`
	User     string `json:"username"`
	Group    string `json:"authgroup,omitempty"`
	Password string `json:"password"`
}

var label = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_@.-]{0,126}$`)
var invalid = domain.Fail(domain.Invalid, "Invalid AnyConnect profile. Provide an HTTPS gateway with numeric address and port, username, password and optional authgroup.")

func (p Profile) Validate() error {
	u, e := url.Parse(p.Server)
	if e != nil || u.Scheme != "https" || u.User != nil || p.Server != "https://"+u.Host || !label.MatchString(p.User) || p.Group != "" && !label.MatchString(p.Group) || !domain.Text(p.Password) || len(p.Password) == 0 || len(p.Password) > 1024 {
		return invalid
	}
	endpoint, e := netip.ParseAddrPort(u.Host)
	if e != nil || !endpoint.Addr().IsGlobalUnicast() || endpoint.Addr().Is4In6() || endpoint.Addr().Zone() != "" || endpoint.Port() == 0 || strings.Contains(u.Host, "%") {
		return invalid
	}
	return nil
}
func Parse(b []byte) (Profile, error) {
	if len(b) > 8192 || !utf8.Valid(b) {
		return Profile{}, invalid
	}
	d := json.NewDecoder(bytes.NewReader(b))
	if t, e := d.Token(); e != nil || t != json.Delim('{') {
		return Profile{}, invalid
	}
	var p Profile
	fields := map[string]*string{"server": &p.Server, "username": &p.User, "authgroup": &p.Group, "password": &p.Password}
	for d.More() {
		key, e := d.Token()
		name, ok := key.(string)
		if e != nil || !ok || fields[name] == nil {
			return Profile{}, invalid
		}
		t, e := d.Token()
		value, ok := t.(string)
		if !ok || e != nil {
			return Profile{}, invalid
		}
		*fields[name] = value
		delete(fields, name)
	}
	if t, e := d.Token(); e != nil || t != json.Delim('}') || len(bytes.TrimSpace(b[d.InputOffset():])) != 0 || p.Validate() != nil {
		return Profile{}, invalid
	}
	return p, nil
}
