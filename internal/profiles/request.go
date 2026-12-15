package profiles

import "encoding/json"

type Request struct {
	SOCKS, HTTP uint16
	Out         Outbound
}

func (r Request) Configuration() ([]byte, error) {
	if r.SOCKS < 1024 || r.HTTP < 1024 || r.HTTP == r.SOCKS {
		return nil, invalid
	}
	if err := r.Out.Validate(); err != nil {
		return nil, err
	}
	listener := func(protocol string, port uint16) map[string]any {
		return map[string]any{"type": protocol, "tag": protocol, "listen": "127.0.0.1", "listen_port": port}
	}
	type tagged struct {
		Tag string `json:"tag"`
		Outbound
	}
	return json.Marshal(map[string]any{
		"log":       map[string]bool{"disabled": true},
		"inbounds":  []any{listener("socks", r.SOCKS), listener("http", r.HTTP)},
		"outbounds": []tagged{{"proxy", r.Out}},
		"route":     map[string]string{"final": "proxy"},
	})
}
