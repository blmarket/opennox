package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_815748;
*/
import "C"
import (
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the averages of the ticks of the frames, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_43CEB0
func sub_43CEB0() {
	// Sets the average (of 8 bytes, at 91880 of 0x587000) of the ticks (of 8 bytes, of their sum
	// of 64 bits) of the frames counted (at 815748, signed, of 60 at most) in the table at 815220,
	// or 33 of 10 frames at most.
	n := min(int32(C.dword_5d4594_815748), 60)
	if n <= 10 {
		*memmap.PtrUint32(0x587000, 91884) = 0
		*memmap.PtrUint32(0x587000, 91880) = 33
		return
	}
	var sum uint64
	for i := int32(0); i < n; i++ {
		sum += memmap.Uint64(0x5D4594, uintptr(815220+8*i))
	}
	*memmap.PtrUint64(0x587000, 91880) = sum / uint64(n)
}
