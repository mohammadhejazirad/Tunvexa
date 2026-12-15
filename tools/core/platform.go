package main

import (
	"context"
	"net/netip"
	"os"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-tun"
	"github.com/sagernet/sing/common/logger"
)

// descriptorPlatform delegates network configuration to the supervisor.
// The worker receives only one pre-opened TUN. It cannot ask the supervisor
// to run commands, resolve owners, change DNS or create another device.
type descriptorPlatform struct{}

func (descriptorPlatform) Initialize(adapter.NetworkManager) error { return nil }
func (descriptorPlatform) UsePlatformInterface() bool              { return true }
func (descriptorPlatform) OpenInterface(o *tun.Options, _ option.TunPlatformOptions) (tun.Tun, error) {
	if o.Name != "tvx0" || o.AutoRoute || o.DNSMode != "disabled" {
		return nil, os.ErrPermission
	}
	opts := *o
	opts.FileDescriptor = 4
	return tun.New(opts)
}
func (descriptorPlatform) ProcessPlatformOptions(option.TunPlatformOptions) error { return nil }
func (descriptorPlatform) UsePlatformAutoDetectInterfaceControl() bool            { return false }
func (descriptorPlatform) AutoDetectInterfaceControl(int) error                   { return os.ErrPermission }
func (descriptorPlatform) UsePlatformDefaultInterfaceMonitor() bool               { return false }
func (descriptorPlatform) CreateDefaultInterfaceMonitor(logger.Logger) tun.DefaultInterfaceMonitor {
	return nil
}
func (descriptorPlatform) UsePlatformNetworkInterfaces() bool { return false }
func (descriptorPlatform) NetworkInterfaces() ([]adapter.NetworkInterface, error) {
	return nil, os.ErrPermission
}
func (descriptorPlatform) UnderNetworkExtension() bool              { return false }
func (descriptorPlatform) UnderAppStore() bool                      { return false }
func (descriptorPlatform) NetworkExtensionIncludeAllNetworks() bool { return false }
func (descriptorPlatform) ClearDNSCache()                           {}
func (descriptorPlatform) RequestPermissionForWIFIState() error     { return os.ErrPermission }
func (descriptorPlatform) ReadWIFIState(context.Context) adapter.WIFIState {
	return adapter.WIFIState{}
}
func (descriptorPlatform) UsePlatformConnectionOwnerFinder() bool { return false }
func (descriptorPlatform) FindConnectionOwner(*adapter.FindConnectionOwnerRequest) (*adapter.ConnectionOwner, error) {
	return nil, os.ErrPermission
}
func (descriptorPlatform) UsePlatformWIFIMonitor() bool                 { return false }
func (descriptorPlatform) UsePlatformNotification() bool                { return false }
func (descriptorPlatform) SendNotification(*adapter.Notification) error { return os.ErrPermission }
func (descriptorPlatform) CancelNotification(string, int32) error       { return os.ErrPermission }
func (descriptorPlatform) MyInterfaceAddress() []netip.Addr             { return nil }
func (descriptorPlatform) UsePlatformNeighborResolver() bool            { return false }
func (descriptorPlatform) StartNeighborMonitor(adapter.NeighborUpdateListener) error {
	return os.ErrPermission
}
func (descriptorPlatform) CloseNeighborMonitor(adapter.NeighborUpdateListener) error {
	return os.ErrPermission
}
func (descriptorPlatform) UsePlatformShell() bool    { return false }
func (descriptorPlatform) CheckPlatformShell() error { return os.ErrPermission }
func (descriptorPlatform) OpenShellSession(*adapter.PlatformUser, string, []string, string, int32, int32) (adapter.ShellSession, error) {
	return nil, os.ErrPermission
}
func (descriptorPlatform) LookupUser(string) (*adapter.PlatformUser, error) {
	return nil, os.ErrPermission
}
func (descriptorPlatform) LookupSFTPServer() (string, error)     { return "", os.ErrPermission }
func (descriptorPlatform) ReadSystemSSHHostKey() ([]byte, error) { return nil, os.ErrPermission }
func (descriptorPlatform) TailscaleHostname() string             { return "" }
func (descriptorPlatform) UsePlatformBridge() bool               { return false }
func (descriptorPlatform) CreateBridge(adapter.BridgeOptions) (adapter.BridgeSession, error) {
	return nil, os.ErrPermission
}
