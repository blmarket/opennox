package legacy

import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the roams, the follows and the fights of the monsters, ported to Go. They keep their
// C names and signatures, for the C code that calls them.

//export nox_xxx_scriptMonsterRoam_512930
func nox_xxx_scriptMonsterRoam_512930(obj *nox_object_t) {
	// Makes the monster obj (of no hunt, of 0x8000 at 16) roam: of the wait of 10 (32), and the roam
	// (10) of its place (at 1332 of its data).
	p := unsafe.Pointer(obj)
	if uint8(AsObjectP(p).ObjClass)&2 == 0 || uint32(AsObjectP(p).ObjFlags)&0x8000 != 0 {
		return
	}
	ud := AsObjectP(p).UpdateData
	nox_xxx_monsterClearActionStack_50A3A0(obj)
	if v := pushAction(p, 32, "nox_xxx_scriptMonsterRoam_512930"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(10)
	}
	if v := pushAction(p, 10, "nox_xxx_scriptMonsterRoam_512930"); v != nil {
		item := (*server.AIStackItem)(v)
		item.Args[0] = uintptr(0)
		item.Args[2] = item.Args[2]&^0xFF | uintptr(uint8(asMonsterUpdate(ud).Field333))
	}
}

//export nox_xxx_unitSetFollow_5158C0
func nox_xxx_unitSetFollow_5158C0(obj1, obj2 *nox_object_t) {
	// Makes the monster obj1 (of no hunt, of 0x8000 at 16) follow (3) obj2, of its position.
	a1, a2 := unsafe.Pointer(obj1), unsafe.Pointer(obj2)
	if a1 == nil || a2 == nil || uint8(AsObjectP(a1).ObjClass)&2 == 0 || a1 == a2 || uint32(AsObjectP(a1).ObjFlags)&0x8000 != 0 {
		return
	}
	nox_xxx_monsterClearActionStack_50A3A0(obj1)
	if v := pushAction(a1, 3, "nox_xxx_unitSetFollow_5158C0"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(math.Float32bits(AsObjectP(a2).PosVec.X))
		(*server.AIStackItem)(v).Args[1] = uintptr(math.Float32bits(AsObjectP(a2).PosVec.Y))
		(*server.AIStackItem)(v).Args[2] = uintptr(uint32(uintptr(a2)))
	}
}

//export nox_xxx_mobSetFightTarg_515D30
func nox_xxx_mobSetFightTarg_515D30(a1p, a2p *nox_object_t) {
	// Makes the monster a1p (of no hunt, of 0x8000 at 16) fight a2p (at 1216 of its data): of the
	// wait of 15 (32), and the move (15) to its position, of the frame. (The C code reads the data
	// of the monster before its check.)
	a1, a2 := unsafe.Pointer(a1p), unsafe.Pointer(a2p)
	ud := AsObjectP(a1).UpdateData
	if a1 == nil || a2 == nil || uint8(AsObjectP(a1).ObjClass)&2 == 0 || a1 == a2 || uint32(AsObjectP(a1).ObjFlags)&0x8000 != 0 {
		return
	}
	nox_xxx_monsterClearActionStack_50A3A0(a1p)
	asMonsterUpdate(ud).Field304 = uint32(uintptr(a2))
	nox_xxx_frameCounterSetCopyToNextFrame_5281D0()
	if v := pushAction(a1, 32, "nox_xxx_mobSetFightTarg_515D30"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(15)
	}
	if v := pushAction(a1, 15, "nox_xxx_mobSetFightTarg_515D30"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(math.Float32bits(AsObjectP(a2).PosVec.X))
		(*server.AIStackItem)(v).Args[1] = uintptr(math.Float32bits(AsObjectP(a2).PosVec.Y))
		(*server.AIStackItem)(v).Args[2] = uintptr(gameFrame())
	}
}
