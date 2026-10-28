package legacy

import "syscall"

// The fillers of 32 bits of the tests (as 0xEE bytes), which are not addresses of the memory of
// the tests: the C memory of a long run of the tests can be there, and they would be refs to it.
var ctestFillers = []uintptr{0xEEEEEEEE, 0xAAAAAAAA}

func init() {
	// Reserves the pages of the fillers (with no access), before any memory of the tests.
	const mapFixedNoReplace = 0x100000
	for _, a := range ctestFillers {
		p, _, errno := syscall.Syscall6(syscall.SYS_MMAP2, a&^0xFFF, 0x1000, syscall.PROT_NONE,
			syscall.MAP_PRIVATE|syscall.MAP_ANONYMOUS|mapFixedNoReplace, ^uintptr(0), 0)
		if errno != 0 || p != a&^0xFFF {
			panic("reserve the filler " + errno.Error())
		}
	}
}
