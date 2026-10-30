package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of the roams, the follows and the fights of the monsters, ported to Go. They keep their
// C names and signatures, for the C code that calls them.

//export nox_xxx_scriptMonsterRoam_512930
func nox_xxx_scriptMonsterRoam_512930(obj *nox_object_t) {
	// Makes the monster obj (of no hunt, of 0x8000 at 16) roam: of the wait of 10 (32), and the roam
	// (10) of its place (at 1332 of its data).
	p := unsafe.Pointer(obj)
	if ldU8(p, 8)&2 == 0 || ldU32(p, 16)&0x8000 != 0 {
		return
	}
	ud := ldPtr(p, 748)
	nox_xxx_monsterClearActionStack_50A3A0(obj)
	if v := pushAction(p, 32, "nox_xxx_scriptMonsterRoam_512930"); v != nil {
		stU32(v, 4, 10)
	}
	if v := pushAction(p, 10, "nox_xxx_scriptMonsterRoam_512930"); v != nil {
		stU32(v, 4, 0)
		stU8(v, 12, ldU8(ud, 1332))
	}
}

//export nox_xxx_unitSetFollow_5158C0
func nox_xxx_unitSetFollow_5158C0(obj1, obj2 *nox_object_t) {
	// Makes the monster obj1 (of no hunt, of 0x8000 at 16) follow (3) obj2, of its position.
	a1, a2 := unsafe.Pointer(obj1), unsafe.Pointer(obj2)
	if a1 == nil || a2 == nil || ldU8(a1, 8)&2 == 0 || a1 == a2 || ldU32(a1, 16)&0x8000 != 0 {
		return
	}
	nox_xxx_monsterClearActionStack_50A3A0(obj1)
	if v := pushAction(a1, 3, "nox_xxx_unitSetFollow_5158C0"); v != nil {
		stU32(v, 4, ldU32(a2, 56))
		stU32(v, 8, ldU32(a2, 60))
		stU32(v, 12, uint32(uintptr(a2)))
	}
}

//export nox_xxx_mobSetFightTarg_515D30
func nox_xxx_mobSetFightTarg_515D30(a1p, a2p *nox_object_t) {
	// Makes the monster a1p (of no hunt, of 0x8000 at 16) fight a2p (at 1216 of its data): of the
	// wait of 15 (32), and the move (15) to its position, of the frame. (The C code reads the data
	// of the monster before its check.)
	a1, a2 := unsafe.Pointer(a1p), unsafe.Pointer(a2p)
	ud := ldPtr(a1, 748)
	if a1 == nil || a2 == nil || ldU8(a1, 8)&2 == 0 || a1 == a2 || ldU32(a1, 16)&0x8000 != 0 {
		return
	}
	nox_xxx_monsterClearActionStack_50A3A0(a1p)
	stU32(ud, 1216, uint32(uintptr(a2)))
	nox_xxx_frameCounterSetCopyToNextFrame_5281D0()
	if v := pushAction(a1, 32, "nox_xxx_mobSetFightTarg_515D30"); v != nil {
		stU32(v, 4, 15)
	}
	if v := pushAction(a1, 15, "nox_xxx_mobSetFightTarg_515D30"); v != nil {
		stU32(v, 4, ldU32(a2, 56))
		stU32(v, 8, ldU32(a2, 60))
		stU32(v, 12, gameFrame())
	}
}
