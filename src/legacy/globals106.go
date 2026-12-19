package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the tables of the kinds of objects (of 12 bytes, and of lists of ids), ported to
// Go. They keep their C names and signatures, for the C code that calls them.

//export sub_4F2EF0
func sub_4F2EF0(a1 C.int) C.int {
	// Whether the id a1 is in the table at 0x587000+207796 (of 12 bytes, to the id 0) of a flag
	// at 4, or in a list (of a word and ids, to 0) of the table of lists at 207032 (to nil) of the
	// word.
	found := false
	for off := uintptr(207796); memmap.Uint32(0x587000, off) != 0; off += 12 {
		if C.int(memmap.Uint32(0x587000, off)) == a1 && memmap.Uint32(0x587000, off+4) != 0 {
			found = true
			break
		}
	}
	for off := uintptr(207032); ; off += 4 {
		l := memmap.PtrOff(0x587000, off)
		p := *(*unsafe.Pointer)(l)
		if p == nil {
			break
		}
		if *(*uint32)(p) == 0 {
			continue
		}
		for i := 1; ; i++ {
			v := unsafe.Slice((*uint32)(p), int(i)+1)[i]
			if C.int(v) == a1 {
				found = true
				break
			}
			if v == 0 {
				break
			}
		}
	}
	return C.int(bool2int(found))
}
