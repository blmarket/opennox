package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that test the enchantments of the items of inventories (of a table of modifiers),
// disengage effects (and play their sounds), and play the sounds of materials, ported to Go. They
// keep their C names and signatures, for the C code that calls them.

//export nox_xxx_enchantItemTestInventory_4DFBB0
func nox_xxx_enchantItemTestInventory_4DFBB0(a1 C.int, a2 C.char) C.int {
	// Whether an item (of the flag 0x100 at 16, and the classes 0x13001000) of the inventory of a1
	// (at 504, of nexts at 496) has a modifier (of the 4 at 692, of values at 112) of the
	// enchantment a2 (of the table, of 20 bytes, at 200160).
	if a1 == 0 || a2 == 0 {
		return 0
	}
	for it := unsafe.Pointer(AsObjectP(intPtr(a1)).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
		if uint32(AsObjectP(it).ObjFlags)&0x100 == 0 || uint32(AsObjectP(it).ObjClass)&0x13001000 == 0 {
			continue
		}
		mods := (*server.ModifierInitData)(AsObjectP(it).InitData)
		for _, m := range mods.Modifiers {
			if m == nil {
				continue
			}
			for off := uintptr(200160); off < 200280; off += 20 {
				if uint32(uintptr(m.Engage112)) == memmap.Uint32(0x587000, off) && C.int(a2) == C.int(memmap.Uint8(0x587000, off+4)) {
					return 1
				}
			}
		}
	}
	return 0
}

// disengage clears the effect (at 440) of the object a2, unless an item of its inventory has the
// enchantment of it, and plays its sound.
func disengage(a2 C.int, flag uint8, snd int32) {
	if nox_xxx_enchantItemTestInventory_4DFBB0(a2, C.char(flag)) == 0 {
		AsObjectP(intPtr(a2)).Field110 &^= uint32(flag)
	}
	nox_xxx_aud_501960(snd, (*nox_object_t)(intPtr(a2)), 0, 0)
}

//export sub_4DFB80
func sub_4DFB80(a1, a2 C.int) { disengage(a2, 8, 76) }

//export nox_xxx_modifFireProtection_4DFD40
func nox_xxx_modifFireProtection_4DFD40(a1, a2, a3 C.int) {
	if a2 != 0 && a3 != 0 {
		disengage(a2, 1, 103)
	}
}

//export sub_4DFDB0
func sub_4DFDB0(a1, a2 C.int) { disengage(a2, 4, 107) }

//export sub_4DFE10
func sub_4DFE10(a1, a2 C.int) { disengage(a2, 2, 111) }

//export sub_4E0170
func sub_4E0170(a1, a2 C.int) {
	if a2 != 0 && uint8(AsObjectP(intPtr(a2)).ObjClass)&4 != 0 {
		disengage(a2, 32, 124)
	}
}

//export sub_53EAE0
func sub_53EAE0(a1 C.int) {
	// Plays the sound of the material (at 24) of the object a1.
	if a1 == 0 {
		return
	}
	p := intPtr(a1)
	var snd int32
	switch m := AsObjectP(p).Material; {
	case m&0x10 != 0:
		snd = 805
	case m&8 != 0:
		snd = 811
	case m&4 != 0:
		snd = 808
	case m&2 != 0:
		snd = 814
		if uint8(AsObjectP(p).ObjSubClass)&0x20 != 0 {
			snd = 817
		}
	default:
		return
	}
	nox_xxx_aud_501960(snd, (*nox_object_t)(p), 0, 0)
}
