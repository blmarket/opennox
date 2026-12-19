package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the actions of monsters (their pops of attacks, chases, waits, retreats and looks),
// by the pushes and pops of the Go code of the server, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_xxx_monsterPopAttackActions_5471B0
func nox_xxx_monsterPopAttackActions_5471B0(a1 C.int) {
	// Pops the actions of the attacks (16 to 20, and 25 to 28) of the top of the monster.
	p := intPtr(a1)
	ud := AsObjectP(p).UpdateData
	for {
		switch currentMonsterAction(ud).Action {
		case 0x10, 0x11, 0x12, 0x13, 0x14, 0x19, 0x1A, 0x1B, 0x1C:
			nox_xxx_monsterPopAction_50A160((*nox_object_t)(p))
		default:
			return
		}
	}
}

//export sub_531C10
func sub_531C10(a1, a2 C.int) *C.int {
	// Pushes the chase of the object a2 by the monster a1 (of 60 and 42 of it, and the move (7) to
	// its position).
	p := intPtr(a1)
	if v := pushAction(p, 60, "sub_531C10"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(uint32(a2))
	}
	if v := pushAction(p, 42, "sub_531C10"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(uint32(a2))
	}
	res := pushAction(p, 7, "sub_531C10")
	if res != nil {
		(*server.AIStackItem)(res).Args[0] = uintptr(math.Float32bits(AsObjectP(intPtr(a2)).PosVec.X))
		(*server.AIStackItem)(res).Args[1] = uintptr(math.Float32bits(AsObjectP(intPtr(a2)).PosVec.Y))
		(*server.AIStackItem)(res).Args[2] = uintptr(uint32(a2))
	}
	return (*C.int)(res)
}

//export sub_545DA0
func sub_545DA0(a1 C.int) C.int {
	// Pushes the retreat of the monster (of its flag at 388, for 3 seconds from the frame at 404):
	// of 59, 56, a wait (1) of 1 to 2 seconds, and the look (25) at the position at 396.
	p := intPtr(a1)
	ud := AsObjectP(p).UpdateData
	if (*[102]uint32)(ud)[97] == 0 || gameFrame()-(*[102]uint32)(ud)[101] >= 3*gameFPS() {
		return 0
	}
	pushAction(p, 59, "sub_545DA0")
	pushAction(p, 56, "sub_545DA0")
	if v := pushAction(p, 1, "sub_545DA0"); v != nil {
		fps := int(gameFPS())
		(*server.AIStackItem)(v).Args[0] = uintptr(gameFrame() + uint32(nox_common_randomInt_415FA0(fps, 2*fps)))
	}
	if v := pushAction(p, 25, "sub_545DA0"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr((*[102]uint32)(ud)[99])
		(*server.AIStackItem)(v).Args[1] = uintptr((*[102]uint32)(ud)[100])
	}
	(*[102]uint32)(ud)[97] = 0
	return 1
}

//export sub_516090
func sub_516090(a1 *nox_object_t, a2 C.uint32_t) {
	// Pushes the wait (1) of the monster for a2 frames, of the condition 32 (of 1), unless dead (of
	// 0x8000 at 16).
	p := unsafe.Pointer(a1)
	if p == nil || uint8(AsObjectP(p).ObjClass)&2 == 0 || uint32(AsObjectP(p).ObjFlags)&0x8000 != 0 {
		return
	}
	if v := pushAction(p, 32, "sub_516090"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(1)
	}
	if v := pushAction(p, 1, "sub_516090"); v != nil {
		(*server.AIStackItem)(v).Args[0] = uintptr(gameFrame() + uint32(a2))
	}
}
