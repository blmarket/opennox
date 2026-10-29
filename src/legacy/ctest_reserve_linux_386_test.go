package legacy

import "syscall"

// The fillers of 32 bits of the tests (as 0xEE bytes), which are not addresses of the memory of
// the tests: the C memory of a long run of the tests can be there, and they would be refs to it.
var ctestFillers = []uintptr{0xEEEEEEEE, 0xAAAAAAAA}

func init() {
	// Reserves the pages of the fillers (with no access), before any memory of the tests.
	const mapFixedNoReplace = 0x100000
	reserve := func(a, n uintptr) syscall.Errno {
		p, _, errno := syscall.Syscall6(syscall.SYS_MMAP2, a, n, syscall.PROT_NONE,
			syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS|mapFixedNoReplace, ^uintptr(0), 0)
		if errno == 0 && p != a {
			return syscall.EEXIST
		}
		return errno
	}
	for _, a := range ctestFillers {
		if errno := reserve(a&^0xFFF, 0x1000); errno != 0 {
			panic("reserve the filler " + errno.Error())
		}
	}
	// And of the words of their high bytes (as of the codes 0xEE of packets, in data of words), as
	// far as they are free: of 64 KB, the ones of the fillers being taken.
	for _, a := range ctestFillers {
		for p := a &^ 0xFFFFFF; p < a&^0xFFFFFF+0x1000000; p += 0x10000 {
			reserve(p, 0x10000)
		}
	}
}
