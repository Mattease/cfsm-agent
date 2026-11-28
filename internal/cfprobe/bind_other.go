//go:build !linux

package cfprobe

import "syscall"

// bindToInterfaceControl is a no-op on non-Linux platforms:
// SO_BINDTODEVICE is Linux-only, so PING_BIND_INTERFACE is ignored there.
func bindToInterfaceControl(iface string) func(network, address string, c syscall.RawConn) error {
	return nil
}
