package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that set values of maps and quests (and of their frames), and get angles of
// directions, times of moves of monsters, and values of the server, ported to Go. They keep their
// C names and signatures, for the C code that calls them.

func nox_xxx_mathDirection4ToAngle_509E90(a1 int32) int32 {
	return int32(memmap.Uint32(0x587000, uintptr(230056+4*(a1%9))))
}

func nox_xxx_getQuestStage_51A930() int32 {
	return int32(memmap.Uint32(0x5D4594, 2388660))
}

func sub_51A950() int32 {
	return int32(memmap.Uint32(0x5D4594, 2388656))
}

func nox_xxx_mobGetMoveAttemptTime_534810(a1 *nox_object_t) int32 {
	// Whether the monster moved (of the frame at 508 of its data) for less than 3 seconds.
	ud := AsObjectP(unsafe.Pointer(a1)).UpdateData
	return bool2Cint(gameFrame()-asMonsterUpdate(ud).Field127 < 3*gameFPS())
}

func nox_xxx_mapLoadRequired_4DCC80() int32 {
	return int32(memmap.Uint32(0x5D4594, 1563072))
}

func nox_xxx_mapLoadOrSaveMB_4DCC70(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1563072) = uint32(a1)
	return a1
}

func sub_4CFDF0(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1523072) = uint32(a1)
	return a1
}

func sub_4D0D90(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1548484) = uint32(a1)
	return a1
}

func sub_4D0D50(a1 int32) int32 {
	// The index of the first of the kinds of maps (of 6, of flags, at 191836) of a1, or 0.
	for i := 0; i < 6; i++ {
		if uint32(a1)&memmap.Uint32(0x587000, uintptr(191836+8*i)) != 0 {
			return int32(i)
		}
	}
	return 0
}

func sub_4D0DC0(a1, a2 int32) int32 {
	res := sub_4D0D50(a1)
	*memmap.PtrUint32(0x5D4594, uintptr(1548452+4*res)) = uint32(a2)
	return res
}

func sub_4D0DA0() {
	clear(memmap.Slice(0x5D4594, 1548452)[:24])
	clear(memmap.Slice(0x5D4594, 1548428)[:24])
}

func nox_xxx_setQuest_4D6F60(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1556160) = uint32(a1)
	return a1
}

func sub_4D6F80(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1556164) = uint32(a1)
	return a1
}

func sub_4D7440(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1556116) = uint32(a1)
	return a1
}

func sub_4D75F0(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1556108) = uint32(a1)
	return a1
}

func sub_4D76E0(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1556124) = uint32(a1)
	return a1
}

func sub_4D79A0(a1 int8) int32 {
	// Clears the bit a1 (of the shift of x86) at 1556300.
	res := ^(uint32(1) << (uint32(a1) & 31))
	*memmap.PtrUint32(0x5D4594, 1556300) &= res
	return int32(res)
}

func sub_4D7A60(a1 int32) int32 {
	*memmap.PtrUint32(0x5D4594, uintptr(1556172+4*a1)) = gameFrame()
	return a1
}

func sub_4D7B40() int32 {
	clear(memmap.Slice(0x5D4594, 1556172)[:128])
	return 0
}
