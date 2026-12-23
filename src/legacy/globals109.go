package legacy

import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the collides of monsters and their generators (of their script callbacks), and the
// messages of the respawns of players, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export nox_xxx_collideMonsterEventProc_4E83B0
func nox_xxx_collideMonsterEventProc_4E83B0(a1, a2 C.int) *C.uchar {
	// Calls the script callback of the collides (at 1272 of its data) of the monster a1, by a2.
	ud := AsObjectP(intPtr(a1)).UpdateData
	return (*C.uchar)(nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*server.MonsterUpdateData)(ud).ScriptCollision), intPtr(a2), intPtr(a1), 22))
}

//export nox_xxx_collideMonsterGen_4EBE10
func nox_xxx_collideMonsterGen_4EBE10(a1, a2 C.int) {
	// Calls the script callback of the collides (at 72 of its data) of the generator a1, by the
	// player a2.
	if a2 == 0 || uint8(AsObjectP(intPtr(a2)).ObjClass)&4 == 0 {
		return
	}
	ud := AsObjectP(intPtr(a1)).UpdateData
	nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&(*struct {
		_      [72]byte
		Script server.ScriptCallback
	})(ud).Script), intPtr(a2), intPtr(a1), 19)
}

//export nox_xxx_netSendPlayerRespawn_4EFC30
func nox_xxx_netSendPlayerRespawn_4EFC30(a1 C.int, a2 C.char) C.int {
	// Sends the respawn of the unit a1 to all (of its net code, the frame, the flags of the
	// weapons and armor of respawns, and a2).
	var buf [9]byte
	buf[0] = 0xE9
	binary.LittleEndian.PutUint16(buf[1:], uint16(AsObjectP(intPtr(a1)).NetCode))
	binary.LittleEndian.PutUint32(buf[3:], gameFrame())
	buf[7] = byte(nox_xxx_getRespawnWeaponFlags_4EF580())
	buf[8] = byte(a2)
	return nox_xxx_netSendPacket_4E5030(255, unsafe.Pointer(&buf[0]), 9, 0, 0, 1)
}
