//go:build linux

package cfprobe

import "syscall"

// bindToInterfaceControl returns a net.Dialer Control function that binds
// each new socket to the named interface (SO_BINDTODEVICE), so probe
// traffic leaves via that device regardless of policy routing — in
// particular it bypasses a TUN device installed by a local proxy, whose
// locally terminated handshake would otherwise fake a ~1ms latency.
func bindToInterfaceControl(iface string) func(network, address string, c syscall.RawConn) error {
	return func(network, address string, c syscall.RawConn) error {
		var opErr error
		err := c.Control(func(fd uintptr) {
			opErr = syscall.SetsockoptString(int(fd), syscall.SOL_SOCKET, syscall.SO_BINDTODEVICE, iface)
		})
		if err != nil {
			return err
		}
		return opErr
	}
}
