package legacy

/*
static char* nox_go_str_trigger_53B1B0() { return "Trigger"; }
static char* nox_go_str_plate_53B1B0() { return "PressurePlate"; }
*/
import "C"
import (
	"math"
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
	d := (*server.TriggerUpdateData)(AsObjectP(p).UpdateData)
	if memmap.Uint32(0x5D4594, 2488680) == 0 {
		*memmap.PtrUint32(0x5D4594, 2488680) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_trigger_53B1B0()))
		*memmap.PtrUint32(0x5D4594, 2488676) = uint32(nox_xxx_getNameId_4E3AA0(C.nox_go_str_plate_53B1B0()))
	}
	delay := gameFPS()
	if typ := uint32(AsObjectP(p).TypeInd); typ == memmap.Uint32(0x5D4594, 2488680) || typ == memmap.Uint32(0x5D4594, 2488676) {
		delay = 0
	}
	if uint32(AsObjectP(p).ObjFlags)&0x1000000 == 0 {
		v := d.Field0 &^ 9
		d.Field0 = v
		return C.char(v)
	}
	if uint8(d.Field0)&8 == 0 {
		d.Field8 = 0
		AsObjectP(p).Field34 = gameFrame()
		nox_xxx_servMarkObjAnimFrame_4E4880(a1, 0)
	}
	switch d.Field8 {
	case 0:
		if uint8(d.Field0)&1 != 0 {
			nox_xxx_aud_501960(int32(d.PressSound), obj, 0, 0)
			nox_xxx_servMarkObjAnimFrame_4E4880(a1, 1)
			nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&d.Second), intPtr(C.int(d.Field4)), p, 8)
			d.Field8 = 1
			AsObjectP(p).Field34 = delay + gameFrame()
		}
	case 1:
		if gameFrame() > AsObjectP(p).Field34 && uint8(d.Field0)&1 == 0 {
			nox_xxx_aud_501960(int32(d.ReleaseSound), obj, 0, 0)
			nox_xxx_servMarkObjAnimFrame_4E4880(a1, 0)
			nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&d.Third), nil, p, 9)
			st := uint8(0)
			if d.Field0&2 != 0 {
				st = 5
			}
			d.Field8 = st
		}
	}
	v := d.Field0
	if v&1 != 0 {
		v |= 4
	} else {
		v &^= 4
	}
	v = v&^1 | 8
	d.Field0 = v
	return C.char(v)
}

//export sub_531D50
func sub_531D50(a1, a2 C.int) *C.int {
	// Pushes the attack of the object a2 by the monster a1 (of 60, 45, the attack 17, and 26), and
	// unless of its flag 0x40 (at 1440 of its data) or action 4, its chase (of 47, 49 of its info
	// at 212, 40, and the move (7) to its position).
	p := intPtr(a1)
	t := intPtr(a2)
	ud := AsObjectP(p).UpdateData
	const from = "sub_531D50"
	if v := pushAction(p, 60, from); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(uint32(a2))
	}
	if v := pushAction(p, 45, from); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(uint32(a2))
	}
	if v := pushAction(p, 17, from); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(math.Float32bits(AsObjectP(t).PosVec.X))
		(*server.AIStackItem)(v).Args[1] = uintptr(math.Float32bits(AsObjectP(t).PosVec.Y))
		(*server.AIStackItem)(v).Args[2] = uintptr(uint32(a2))
	}
	if v := pushAction(p, 26, from); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(uint32(a2))
	}
	if res := sub_534710(a1); res != 0 {
		return (*C.int)(intPtr(res))
	}
	if v := pushAction(p, 47, from); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(uint32(a2))
	}
	if v := pushAction(p, 49, from); v != nil {
		(*server.AIStackItem)(v).Args[2] = uintptr(uint32(a2))
		(*server.AIStackItem)(v).Args[0] = uintptr(math.Float32bits(asMonsterUpdate(ud).MonsterDef.MissileAttackRange212))
	}
	pushAction(p, 40, from)
	res := pushAction(p, 7, from)
	if res != nil {
		(*server.AIStackItem)(res).Args[0] = uintptr(math.Float32bits(AsObjectP(t).PosVec.X))
		(*server.AIStackItem)(res).Args[1] = uintptr(math.Float32bits(AsObjectP(t).PosVec.Y))
		(*server.AIStackItem)(res).Args[2] = uintptr(uint32(a2))
	}
	return (*C.int)(res)
}
