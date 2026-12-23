package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"encoding/binary"
	"unsafe"
)

// Functions that play the hurt sounds of monsters (of their sound sets, at random frames), and
// cancel summons (of their sounds and effects), ported to Go. They keep their C names and
// signatures, for the C code that calls them.

type summonCancel90 struct {
	_         [74]byte
	Pos       [8]byte
	_         byte
	Code      [2]byte
	Cancelled uint8
}

//export nox_xxx_monsterPlayHurtSound_532800
func nox_xxx_monsterPlayHurtSound_532800(a1p *nox_object_t) C.char {
	// Plays the hurt sound (of the sound set) of the monster, if due (at 532 of its data), and sets
	// the frame of the next one, at random. Its result is the low byte of the sound set, or of the
	// frame or the class.
	p := unsafe.Pointer(a1p)
	mu := asMonsterUpdate(AsObjectP(p).UpdateData)
	cls := uint8(AsObjectP(p).ObjClass)
	if cls&2 == 0 {
		return C.char(cls)
	}
	frame := gameFrame()
	if frame < mu.Field133 {
		return C.char(uint8(frame))
	}
	fps := int(gameFPS())
	mu.Field133 = frame + uint32(nox_common_randomInt_415FA0(2*fps, 4*fps))
	set := nox_xxx_monsterGetSoundSet_424300(a1p)
	if set != nil {
		nox_xxx_aud_501960(int32((*monsterSoundSet)(set).taunt_sound), a1p, 0, 0)
	}
	return C.char(uint8(uintptr(set)))
}

//export nox_xxx_summonCancel_5011C0
func nox_xxx_summonCancel_5011C0(a1 C.int) {
	// Unless cancelled (at 85), sends the effect of the cancel (of the code at 83), and plays its
	// sound (at the position at 74).
	s := (*summonCancel90)(intPtr(a1))
	if s.Cancelled == 0 {
		nox_xxx_sendSummonCancelFX_523760(C.short(binary.LittleEndian.Uint16(s.Code[:])))
		nox_xxx_audCreate_501A30(900, (*C.float2)(unsafe.Pointer(&s.Pos[0])), 0, 0)
	}
}
