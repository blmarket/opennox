package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions that take spells and guides (at random, of tables of them) from players, and send them,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

// takeRandom clears a random one of the n values (at off, of 4 bytes) of the player pi that ok
// accepts, and sends it (of the code typ) to the player.
func takeRandom(pi unsafe.Pointer, off, n int, typ uint16, ok func(i int) bool) {
	cnt := 0
	for i := 0; i < n; i++ {
		if ok(i) {
			cnt++
		}
	}
	k := nox_common_randomInt_415FA0(0, cnt-1)
	j := 0
	for i := 0; i < n; i++ {
		if !ok(i) {
			continue
		}
		if j == k {
			stU32(pi, off+4*i, 0)
			var buf [4]byte
			p := unsafe.Pointer(&buf[0])
			stU16(p, 0, typ)
			stU16(p, 2, uint16(i))
			nox_xxx_netSendPacket0_4E5420(C.int(ldU8(pi, 2064)), p, 4, 0, 1)
			return
		}
		j++
	}
}

//export sub_54CE00
func sub_54CE00(a1 C.int) {
	// Takes a random spell (at 3696, of the table at 207108) from the player (of the class 1 or 2)
	// of the unit a1.
	pi := ldPtr(ldPtr(intPtr(a1), 748), 276)
	if cls := ldU8(pi, 2251); cls != 2 && cls != 1 {
		return
	}
	takeRandom(pi, 3696, 137, 4592, func(i int) bool {
		return ldU32(pi, 3696+4*i) != 0 && sub_4F24E0(C.int(i)) != 0
	})
}

//export sub_54CEE0
func sub_54CEE0(a1 C.int) {
	// Takes a random guide (at 4244, of the table at 207796) from the player (of the class 2) of the
	// unit a1.
	pi := ldPtr(ldPtr(intPtr(a1), 748), 276)
	if ldU8(pi, 2251) != 2 {
		return
	}
	takeRandom(pi, 4244, 41, 5104, func(i int) bool {
		return ldU32(pi, 4244+4*i) == 1 && sub_4F2530(C.int(i)) != 0
	})
}
