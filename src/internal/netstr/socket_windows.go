//go:build windows

package netstr

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modws2_32       = windows.NewLazySystemDLL("ws2_32.dll")
	procIoctlsocket = modws2_32.NewProc("ioctlsocket")
)

// fionread is Winsock2 FIONREAD: _IOR('f', 127, u_long).
const fionread = 0x4004667f

func netCanRead(fd uintptr) (uint32, syscall.Errno) {
	var n uint32
	r, _, err := procIoctlsocket.Call(fd, fionread, uintptr(unsafe.Pointer(&n)))
	if r != 0 {
		if errno, ok := err.(syscall.Errno); ok && errno != 0 {
			return n, errno
		}
		return n, 12345
	}
	return n, 0
}
