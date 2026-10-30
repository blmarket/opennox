package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of the codes of the dynamic units of the packets, and the dialogs of the scripts,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_packetDynamicUnitCode_578B40
func nox_xxx_packetDynamicUnitCode_578B40(a1 C.int) C.int {
	// The code (at 36) of the unit of the extent a1 (of the flag 0x8000, off), or none, else a1.
	if a1&0x8000 == 0 {
		return a1
	}
	p := intPtr(nox_xxx_netGetUnitByExtent_4ED020(a1 &^ 0x8000))
	if p == nil {
		return 0
	}
	return C.int(ldU32(p, 36))
}

//export nox_xxx_script_forcedialog_548CD0
func nox_xxx_script_forcedialog_548CD0(a1p, a2p *nox_object_t) {
	// Calls the script of the start of the dialog (at 2096 of the data) of the monster a2p (of the
	// flag 0x10 at 20), of the player a1p (of no flags 0x8020), if of a script of its end (at 2100).
	a1, a2 := unsafe.Pointer(a1p), unsafe.Pointer(a2p)
	if a1 == nil || a2 == nil || ldU8(a1, 8)&4 == 0 || ldU8(a2, 8)&2 == 0 || ldU32(a1, 16)&0x8020 != 0 {
		return
	}
	ud := ldPtr(a2, 748)
	if ldU8(a2, 20)&0x10 == 0 {
		return
	}
	if v3 := int32(ldU32(ud, 2096)); v3 != -1 && int32(ldU32(ud, 2100)) != -1 {
		nox_script_callByIndex_507310(int(v3), a1, a2)
	}
}

//export nox_xxx_scriptDialog_548D30
func nox_xxx_scriptDialog_548D30(a1p *nox_object_t, a2 C.char) {
	// Unfreezes the unit a1p, and ends its dialog with its partner (at 284 of its data): of the
	// close (1232) to its player, and the answer a2 (at 2105 of the data of the partner, for the
	// kind 1 at 2104, else none), of the call of the script of its end (at 2100).
	a1 := unsafe.Pointer(a1p)
	ud := ldPtr(a1, 748)
	nox_xxx_unitUnFreeze_4E7A60(a1p, 0)
	v5 := ldPtr(ud, 284)
	if v5 == nil {
		return
	}
	pd := ldPtr(v5, 748)
	if int32(ldU32(pd, 2096)) == -1 || int32(ldU32(pd, 2100)) == -1 {
		return
	}
	b := [2]byte{0xD0, 0x04}
	nox_xxx_netSendPacket0_4E5420(C.int(ldU8(ldPtr(ud, 276), 2064)), unsafe.Pointer(&b[0]), 2, 0, 1)
	stU32(ud, 284, 0)
	if ldU8(pd, 2104) == 1 {
		stU8(pd, 2105, uint8(a2))
	} else {
		stU8(pd, 2105, 0)
	}
	nox_script_callByIndex_507310(int(ldU32(pd, 2100)), a1, v5)
}
