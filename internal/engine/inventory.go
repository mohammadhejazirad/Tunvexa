package engine

import "context"

const WGVersion = "1.0.20250521"

type Component struct {
	Engine     string `json:"engine"`
	Pin        string `json:"pinned_version,omitempty"`
	Verified   bool   `json:"verified"`
	Capability string `json:"capability"`
}

func Inventory(ctx context.Context, core string) []Component {
	return []Component{
		{"sing-box", Version, Verify(core) == nil, "Loopback proxy worker"},
		{"wireguard-tools", WGVersion, VerifyWireGuard(ctx, "/usr/bin/wg") == nil, "Linux network lab only"},
		{"Xray-core", XrayVersion, VerifyXray(xrayPath(core)) == nil, "VLESS XHTTP packet-up with TLS and HTTP/2"},
		{"OpenVPN", "2.7.0-1ubuntu1.4", verifyOpenVPN(), "Linux network lab only"},
		{"OpenConnect", "9.12-3.3", verifyOpenConnect(), "AnyConnect TLS lab only"},
	}
}
