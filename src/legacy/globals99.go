package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that unfreeze units (players, of their reports and frozen slaves, and monsters, of
// their pops), ported to Go. They keep their C names and signatures, for the C code that calls
// them.

// lowByte is v of the low byte b.
func lowByte(v uint32, b uint8) uint32 { return v&^0xFF | uint32(b) }

//export nox_xxx_unitUnFreeze_4E7A60
func nox_xxx_unitUnFreeze_4E7A60(obj *nox_object_t, a2 C.int) C.char {
	// Unfreezes the unit (of the bit 2 at 16): a player, unless of the freeze of the players (at
	// 1567712) for a2 of 0, of its report and its frozen slaves (of 0x80 at 1440 of their data),
	// and a monster, of the pop of its action, unless dead. Its result is the last value of the C
	// code (of no use to its callers).
	p := unsafe.Pointer(obj)
	v := uint32(AsObjectP(p).ObjFlags)
	if v&2 == 0 {
		return C.char(v)
	}
	if uint8(AsObjectP(p).ObjClass)&4 != 0 {
		v = lowByte(v, memmap.Uint8(0x5D4594, 1567712))
		if memmap.Uint32(0x5D4594, 1567712) != 0 && a2 == 0 {
			return C.char(v)
		}
		*memmap.PtrUint32(0x5D4594, 1567712) = 0
		AsObjectP(p).ObjFlags = object.Flags(uint32(AsObjectP(p).ObjFlags) & 0xFFFFFFFD)
		v = lowByte(v, uint8(nox_xxx_netReportPlrStatus_4D8270(C.int(uintptr(p)))))
		for i := unsafe.Pointer(AsObjectP(p).Field129); i != nil; i = unsafe.Pointer(AsObjectP(i).Field128) {
			if uint8(AsObjectP(i).ObjClass)&2 == 0 {
				continue
			}
			ud := AsObjectP(i).UpdateData
			v = uint32(uintptr(ud))
			if uint8(asMonsterUpdate(ud).StatusFlags)&0x80 != 0 {
				v = lowByte(v, uint8(nox_xxx_unitUnFreeze_4E7A60((*nox_object_t)(i), a2)))
			}
		}
	} else {
		v = lowByte(v, uint8(v)&0xFD)
		AsObjectP(p).ObjFlags = object.Flags(v)
	}
	if uint8(AsObjectP(p).ObjClass)&2 != 0 {
		v = uint32(AsObjectP(p).ObjFlags)
		if v&0x8000 == 0 {
			v = lowByte(v, uint8(nox_xxx_monsterPopAction_50A160(obj)))
		}
	}
	return C.char(v)
}
