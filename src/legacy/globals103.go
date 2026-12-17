package legacy

/*
static char* nox_go_str_trigger_53B1B0() { return "Trigger"; }
static char* nox_go_str_plate_53B1B0() { return "PressurePlate"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the updates of triggers (of their sounds, frames and script callbacks), and the
// pushes of the attacks of monsters, ported to Go. They keep their C names and signatures, for the
// C code that calls them.

//export nox_xxx_updateTrigger_53B1B0
func nox_xxx_updateTrigger_53B1B0(a1 C.int) C.char {
	// Steps the trigger, when on (of 0x1000000 at 16), of its data at 748: of its state at 8 of 0
	// to 1 when held (of the bit 1 at 0; of the sound at 36, the frame 1, and the callback at 20),
	// and of 1 back when not held, past its delay (of a second, but of the types Trigger and
	// PressurePlate; of the sound at 40, the frame 0, the callback at 28, to 5 for the bit 2). Then
	// marks the held one (of the bit 4) and the update (of 8). Its result is the low byte of the
	// flags.
	p := intPtr(a1)
	obj := (*nox_object_t)(p)
	d := ldPtr(p, 748)
	if memmap.Uint32(0x5D4594, 2488680) == 0 {
		*memmap.PtrUint32(0x5D4594, 2488680) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_trigger_53B1B0()))
		*memmap.PtrUint32(0x5D4594, 2488676) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_plate_53B1B0()))
	}
	delay := gameFPS()
	if typ := uint32(ldU16(p, 4)); typ == memmap.Uint32(0x5D4594, 2488680) || typ == memmap.Uint32(0x5D4594, 2488676) {
		delay = 0
	}
	if ldU32(p, 16)&0x1000000 == 0 {
		v := ldU32(d, 0) &^ 9
		stU32(d, 0, v)
		return C.char(v)
	}
	if ldU8(d, 0)&8 == 0 {
		stU8(d, 8, 0)
		stU32(p, 136, gameFrame())
		nox_xxx_servMarkObjAnimFrame_4E4880(a1, 0)
	}
	switch ldU8(d, 8) {
	case 0:
		if ldU8(d, 0)&1 != 0 {
			nox_xxx_aud_501960(int32(ldU32(d, 36)), obj, 0, 0)
			nox_xxx_servMarkObjAnimFrame_4E4880(a1, 1)
			nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*server.TriggerUpdateData)(d).Second), intPtr(C.int(ldU32(d, 4))), p, 8)
			stU8(d, 8, 1)
			stU32(p, 136, delay+gameFrame())
		}
	case 1:
		if gameFrame() > ldU32(p, 136) && ldU8(d, 0)&1 == 0 {
			nox_xxx_aud_501960(int32(ldU32(d, 40)), obj, 0, 0)
			nox_xxx_servMarkObjAnimFrame_4E4880(a1, 0)
			nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*server.TriggerUpdateData)(d).Third), nil, p, 9)
			st := uint8(0)
			if ldU32(d, 0)&2 != 0 {
				st = 5
			}
			stU8(d, 8, st)
		}
	}
	v := ldU32(d, 0)
	if v&1 != 0 {
		v |= 4
	} else {
		v &^= 4
	}
	v = v&^1 | 8
	stU32(d, 0, v)
	return C.char(v)
}

//export sub_531D50
func sub_531D50(a1, a2 C.int) *C.int {
	// Pushes the attack of the object a2 by the monster a1 (of 60, 45, the attack 17, and 26), and
	// unless of its flag 0x40 (at 1440 of its data) or action 4, its chase (of 47, 49 of its info
	// at 212, 40, and the move (7) to its position).
	p := intPtr(a1)
	t := intPtr(a2)
	ud := ldPtr(p, 748)
	const from = "sub_531D50"
	if v := pushAction(p, 60, from); v != nil {
		stU32(v, 4, uint32(a2))
	}
	if v := pushAction(p, 45, from); v != nil {
		stU32(v, 4, uint32(a2))
	}
	if v := pushAction(p, 17, from); v != nil {
		stU32(v, 4, ldU32(t, 56))
		stU32(v, 8, ldU32(t, 60))
		stU32(v, 12, uint32(a2))
	}
	if v := pushAction(p, 26, from); v != nil {
		stU32(v, 4, uint32(a2))
	}
	if res := sub_534710(a1); res != 0 {
		return (*C.int)(intPtr(res))
	}
	if v := pushAction(p, 47, from); v != nil {
		stU32(v, 4, uint32(a2))
	}
	if v := pushAction(p, 49, from); v != nil {
		stU32(v, 12, uint32(a2))
		stU32(v, 4, ldU32(ldPtr(ud, 484), 212))
	}
	pushAction(p, 40, from)
	res := pushAction(p, 7, from)
	if res != nil {
		stU32(res, 4, ldU32(t, 56))
		stU32(res, 8, ldU32(t, 60))
		stU32(res, 12, uint32(a2))
	}
	return (*C.int)(res)
}
