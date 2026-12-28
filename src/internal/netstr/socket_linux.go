//go:build linux

package netstr

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

func netCanRead(fd uintptr) (uint32, syscall.Errno) {
	var n uint32
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(unix.TIOCINQ), uintptr(unsafe.Pointer(&n)))
	return n, err
}
