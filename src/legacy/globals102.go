package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the updates of toggles (of their sounds, frames and script callbacks), and the
// sounds of elevators, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export nox_xxx_updateToggle_53B060
func nox_xxx_updateToggle_53B060(a1 *C.uint32_t) C.char {
	// Steps the toggle, when on (of 0x1000000 at 16), of its data at 748: of its state at 8 of 0
	// (off) to 3 (of the sound at 36, the frame 1, and the callback at 20), of 3 to 1 when not held
	// (of the bit 1 at 0), and of 1 back (of the sound at 40, the frame 0, the callback at 28, to 5
	// for the bit 2), a second from the last one (at 136). Then marks the held one (of the bit 4)
	// and the update (of 8). Its result is the low byte of the flags.
	p := unsafe.Pointer(a1)
	obj := (*nox_object_t)(p)
	d := (*server.TriggerUpdateData)(AsObjectP(p).UpdateData)
	if uint32(AsObjectP(p).ObjFlags)&0x1000000 == 0 {
		v := d.Field0 &^ 9
		d.Field0 = v
		return C.char(v)
	}
	if uint8(d.Field0)&8 == 0 {
		d.Field8 = 0
		AsObjectP(p).Field34 = gameFrame()
		nox_xxx_servMarkObjAnimFrame_4E4880(C.int(uintptr(p)), 0)
	}
	switch d.Field8 {
	case 0:
		if gameFrame() > AsObjectP(p).Field34 && uint8(d.Field0)&1 != 0 {
			nox_xxx_aud_501960(int32(d.PressSound), obj, 0, 0)
			nox_xxx_servMarkObjAnimFrame_4E4880(C.int(uintptr(p)), 1)
			nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&d.Second), intPtr(C.int(d.Field4)), p, 10)
			d.Field8 = 3
			AsObjectP(p).Field34 = gameFrame() + gameFPS()
		}
	case 1:
		if gameFrame() > AsObjectP(p).Field34 && uint8(d.Field0)&1 != 0 {
			nox_xxx_aud_501960(int32(d.ReleaseSound), obj, 0, 0)
			nox_xxx_servMarkObjAnimFrame_4E4880(C.int(uintptr(p)), 0)
			nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&d.Third), nil, p, 11)
			st := uint8(0)
			if d.Field0&2 != 0 {
				st = 5
			}
			d.Field8 = st
			AsObjectP(p).Field34 = gameFrame() + gameFPS()
		}
	case 3:
		if gameFrame() > AsObjectP(p).Field34 && uint8(d.Field0)&1 == 0 {
			d.Field8 = 1
		}
	}
	v := d.Field0
	if v&1 != 0 {
		v |= 4
	} else {
		v &^= 4
	}
	d.Field0 = v&^1 | 8
	return C.char(v)
}

//export nox_xxx_elevatorAud_53B490
func nox_xxx_elevatorAud_53B490(a1, a2 C.int) {
	// Plays the sound of the elevator a1 (of its kind at 24, and its flags at 12): of its start,
	// for a2, or else of its stop (of the next sound).
	p := intPtr(a1)
	var snd int32
	switch AsObjectP(p).Material {
	case 8:
		snd = 257
	case 16:
		switch f := uint32(AsObjectP(p).ObjSubClass); {
		case f&0x20 != 0:
			snd = 253
		case f&0x40 != 0:
			snd = 259
		default:
			snd = 251
		}
	case 32:
		snd = 249
		if uint8(AsObjectP(p).ObjSubClass)&2 != 0 {
			snd = 255
		}
	default:
		return
	}
	if a2 == 0 {
		snd++
	}
	nox_xxx_aud_501960(snd, (*nox_object_t)(p), 0, 0)
}
