package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions that set objects off (of their sounds and marks), and push the flees of monsters from
// objects, ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_objectSetOff_4E7600
func nox_xxx_objectSetOff_4E7600(obj *nox_object_t) C.int {
	// Sets the object off (of its sound 236 for the class 0x4000, if on), and marks it (of 0x40 at
	// 16) for the classes 0x10042000. Its result is its class, or its flags.
	p := unsafe.Pointer(obj)
	if ldU32(p, 16)&0x1000000 != 0 && ldU32(p, 8)&0x4000 != 0 {
		nox_xxx_aud_501960(236, obj, 0, 0)
	}
	nox_xxx_unitSetOnOff_4E4670(C.int(uintptr(p)), 0)
	res := ldU32(p, 8)
	if res&0x10042000 != 0 {
		res = ldU32(p, 16) | 0x40
		stU32(p, 16, res)
	}
	return C.int(res)
}

//export nox_server_scriptFleeFrom_515F70
func nox_server_scriptFleeFrom_515F70(a1 *nox_object_t, a2 unsafe.Pointer) {
	// Pushes the flee (24) of the monster from the object (at 0 of a2) for its frames (at 4), of the
	// condition 32 (of 24) and the wait 41, unless dead (of 0x8000 at 16) or fleeing.
	p := unsafe.Pointer(a1)
	if p == nil || ldU8(p, 8)&2 == 0 || ldU32(p, 16)&0x8000 != 0 || nox_xxx_checkMobAction_50A0D0(a1, 24) != 0 {
		return
	}
	if v := pushAction(p, 32, "nox_server_scriptFleeFrom_515F70"); v != nil {
		stU32(v, 4, 24)
	}
	if v := pushAction(p, 41, "nox_server_scriptFleeFrom_515F70"); v != nil {
		stU32(v, 4, gameFrame()+ldU32(a2, 4))
	}
	if v := pushAction(p, 24, "nox_server_scriptFleeFrom_515F70"); v != nil {
		from := ldPtr(a2, 0)
		stU32(v, 4, ldU32(from, 56))
		stU32(v, 8, ldU32(from, 60))
		stU32(v, 12, 0)
	}
}
