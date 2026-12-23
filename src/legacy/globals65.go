package legacy

import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that get values of tables (of kinds of maps, of square roots, of allies and summons),
// set the walls and buttons, and pause the game, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_43BDB0
func sub_43BDB0() C.int {
	return C.int(memmap.Uint32(0x5D4594, 815092))
}

//export sub_4D0DE0
func sub_4D0DE0(a1 C.int) C.int {
	// The value (at 1548452) of the first of the kinds of maps of a1.
	return C.int(memmap.Uint32(0x5D4594, uintptr(1548452+4*sub_4D0D50(a1))))
}

//export sub_523960
func sub_523960(a1 C.int) C.int {
	return C.int(memmap.Uint32(0x587000, uintptr(254952+4*a1)))
}

//export sub_4D0D70
func sub_4D0D70() C.int {
	return C.int(bool2int(memmap.Uint32(0x5D4594, 1548484) != 0 || noxflags.HasEngine(noxflags.EngineNoRendering)))
}

//export nox_xxx_mapWall_426A80
func nox_xxx_mapWall_426A80(a1 *C.int) {
	*memmap.PtrUint32(0x5D4594, 739980) = (*mapPoint)(unsafe.Pointer(a1)).X
	*memmap.PtrUint32(0x5D4594, 739984) = (*mapPoint)(unsafe.Pointer(a1)).Y
}

//export nox_xxx_clientStoreLastButton_45DAD0
func nox_xxx_clientStoreLastButton_45DAD0(a1 C.int) {
	*memmap.PtrUint32(0x587000, 133484) = uint32(a1)
	*memmap.PtrUint32(0x5D4594, 1049540) = gameFrame()
}

//export sub_48C730
func sub_48C730(a1 C.uint) C.uint {
	// The square root of a1, of the table (of 256 bytes) at 155956.
	root := func(i C.uint) C.uint { return C.uint(memmap.Uint8(0x587000, uintptr(155956+i))) }
	switch {
	case a1 < 0x4:
		return root(64*a1) >> 7
	case a1 < 0x10:
		return root(16*a1) >> 6
	case a1 < 0x40:
		return root(4*a1) >> 5
	case a1 < 0x100:
		return root(a1) >> 4
	case a1 < 0x400:
		return root(a1>>2) >> 3
	case a1 < 0x1000:
		return root(a1>>4) >> 2
	case a1 < 0x4000:
		return root(a1>>6) >> 1
	case a1 < 0x10000:
		return root(a1 >> 8)
	case a1 < 0x40000:
		return root(a1>>10) << 1
	case a1 < 0x100000:
		return root(a1>>12) << 2
	case a1 < 0x400000:
		return root(a1>>14) << 3
	case a1 < 0x1000000:
		return root(a1>>16) << 4
	case a1 < 0x4000000:
		return root(a1>>18) << 5
	case a1 < 0x10000000:
		return root(a1>>20) << 6
	case a1 < 0x40000000:
		return root(a1>>22) << 7
	}
	return root(a1>>24) << 8
}

//export sub_48C6B0
func sub_48C6B0(a1, a2 C.int) C.uint {
	return sub_48C730(C.uint(a2*a2 + a1*a1))
}

//export sub_48C690
func sub_48C690(a1, a2, a3, a4 C.int) C.uint {
	return sub_48C730(C.uint((a3-a1)*(a3-a1) + (a4-a2)*(a4-a2)))
}

//export nox_xxx_unitSpriteCheckAlly_4951F0
func nox_xxx_unitSpriteCheckAlly_4951F0(a1 C.int) C.int {
	return C.int(bool2int(sub_495020(a1) != nil))
}

//export sub_4C31D0
func sub_4C31D0(a1 C.int) *C.char {
	// The summon (of 4, of 32 bytes, at 1321052) of the id a1, of the ones in use (at 8), or nil.
	for i := 0; i < 4; i++ {
		rec := (*summonSlotRec)(memmap.PtrOff(0x5D4594, uintptr(1321052+32*i)))
		if rec.Active != 0 && rec.Unit == uint32(a1) {
			return (*C.char)(unsafe.Pointer(rec))
		}
	}
	return nil
}

//export nox_xxx_sprite_4C3220
func nox_xxx_sprite_4C3220(a1 *nox_drawable) C.int {
	return C.int(bool2int(sub_4C31D0(C.int(AsDrawableP(unsafe.Pointer(a1)).NetCode32)) != nil))
}

//export sub_4C3260
func sub_4C3260() C.int {
	return C.int(bool2int(sub_4C2D60() != nil))
}

//export sub_431370
func sub_431370() C.int {
	return C.int(bool2int(sub_488B60() != 0))
}

//export sub_4138E0
func sub_4138E0(a1 C.int) {
	*memmap.PtrUint32(0x5D4594, 251740) = uint32(nox_xxx_checkGameFlagPause_413A50())
	sub_413A00(1)
}

//export sub_445BA0
func sub_445BA0() {
	sub_413A00(0)
}
