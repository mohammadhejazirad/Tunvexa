package engine

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	"tunvexa/internal/domain"
)

const XrayVersion = "26.11.9"
const XrayBinary = "tunvexa-xray"

func xrayPath(core string) string { return filepath.Join(filepath.Dir(core), XrayBinary) }

func VerifyXray(path string) error {
	f, err := openXray(path)
	if err == nil {
		f.Close()
	}
	return err
}

func (s Spec) xray() bool { return s.Out.Network() == "xhttp" }
func (s Spec) openWorker() (*os.File, error) {
	if s.xray() {
		return openXray(xrayPath(s.Core))
	}
	return openCore(s.Core)
}
func (s Spec) worker(ctx context.Context, f *os.File, op string) *exec.Cmd {
	cmd := command(ctx, f, op)
	if s.xray() {
		cmd.Args = []string{cmd.Path, "run", "-c", "stdin:"}
		if op == "check" {
			cmd.Args = append(cmd.Args, "-test")
		}
	}
	return cmd
}

// Only the validated, typed endpoint is projected. Never pass a source
// configuration, routing rules, file paths or environment options to Xray.
func (s Spec) xrayConfig() ([]byte, error) {
	o, t := s.Out, s.Out.Transport
	if !s.xray() || o.Validate() != nil {
		return nil, domain.Fail(domain.Unsupported, "Unsupported XHTTP configuration.")
	}
	inbound := func(proto string, port int) map[string]any {
		settings := map[string]any{}
		if s.Auth != nil {
			settings["accounts"] = []map[string]string{{"user": s.Auth.Username, "pass": s.Auth.Password}}
			if proto == "socks" {
				settings["auth"] = "password"
			}
		}
		return map[string]any{"listen": s.Ports.Host(), "port": port, "protocol": proto, "settings": settings}
	}
	listeners := []any{inbound("socks", s.Ports.SOCKS)}
	if !s.Ports.Mixed {
		listeners = append(listeners, inbound("http", s.Ports.HTTP))
	}
	stream := map[string]any{"network": "xhttp", "security": "tls",
		"tlsSettings":   map[string]any{"serverName": o.TLS.SNI, "alpn": []string{"h2"}, "minVersion": "1.2", "useSystemCA": true},
		"xhttpSettings": map[string]string{"mode": t.Mode, "path": t.Path, "host": t.Host}}
	outbound := map[string]any{"protocol": "vless", "settings": map[string]any{"address": o.Server, "port": o.Port, "id": o.UUID, "encryption": "none"}, "streamSettings": stream}
	return json.Marshal(map[string]any{"log": map[string]string{"loglevel": "none"}, "inbounds": listeners, "outbounds": []any{outbound}})
}
