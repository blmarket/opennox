package legacy

/*
#include <stdint.h>
int nox_xxx_gripEffect_4E0480(int a1, int a2, int a3, int a4, int a5, int* a6);
int nox_xxx_inversionEffect_4E03D0(int a1, int a2, int a3, int a4, int a5, int* a6);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the adds of the units around the moving walls to the list of the collides or
// updates, the equips of the objects of the libraries (of the classes of the players), the checks
// of the grip and the inversion effects, and the losses of the equipped items at the ends of the
// lives of the quests, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_51B860
func sub_51B860(a1 C.int) C.char {
	// Adds the unit a1 (of the rect around a moving wall) to the list of the collides or updates.
	return nox_xxx_unitHasCollideOrUpdateFn_537610((*nox_object_t)(intPtr(a1)))
}

//export OnLibraryNotice_420
func OnLibraryNotice_420(arg1, arg2, arg3, arg4 C.uint32_t) {
	// Places the item arg2 into the inventory of the unit arg1, but of the items of 17 at the byte
	// 10 (of their class), of the low bytes of their types 0x6A (of the classes of the players
	// other than 1), or 0x6B and 0x6D (of the classes other than 0): of those, it sends the message
	// of the fails of the equips of the classes (at 215732) to the player, and plays the sound 925.
	u, it := intPtr(C.int(arg1)), intPtr(C.int(arg2))
	cl := uint8(getPlayerClassFromObjPtr(C.int(arg1)))
	place := func() {
		nox_xxx_inventoryServPlace_4F36F0((*nox_object_t)(u), (*nox_object_t)(it), 1, 1)
	}
	if uint8(AsObjectP(it).ObjClass>>16) != 17 {
		place()
		return
	}
	if v17 := uint8(AsObjectP(it).TypeInd); v17 != 0x6A {
		if (v17 != 0x6B && v17 != 0x6D) || cl == 0 {
			place()
			return
		}
	} else if cl == 1 {
		place()
		return
	}
	nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(u), (*C.char)(memmap.PtrOff(0x587000, 215732)), 0)
	nox_xxx_aud_501960(925, (*nox_object_t)(u), 2, int32(AsObjectP(u).NetCode))
}

//export nox_xxx_unusedCheckGripEffect_4E03F0
func nox_xxx_unusedCheckGripEffect_4E03F0(a1, a2, a3, a4 C.int) C.int {
	// Whether the holder a3 (of the classes 0x3001000) has a grip effect that holds (of its
	// modifiers 2 and 3 at 692, of a value at 96), by the others.
	p := intPtr(a3)
	if p == nil || uint32(AsObjectP(p).ObjClass)&0x3001000 == 0 {
		return 0
	}
	v5 := a4
	mods := (*server.ModifierInitData)(AsObjectP(p).InitData)
	for _, m := range mods.Modifiers[2:4] {
		if m != nil && m.DefendCollide88.Fnc == unsafe.Pointer(C.nox_xxx_gripEffect_4E0480) {
			nox_xxx_gripEffect_4E0480(C.int(uintptr(unsafe.Pointer(m))), a3, a2, v5, a1, &a4)
			if a4 == 0 {
				return 1
			}
		}
	}
	return 0
}

//export nox_xxx_checkInversionEffect_4FA4F0
func nox_xxx_checkInversionEffect_4FA4F0(a1, a2 C.int) C.int {
	// Whether an item of the inventory of the unit a1, equipped (of 0x100 at 16) of the classes
	// 0x13001000, has an inversion effect that holds (of its modifiers 2 and 3 at 692, of a value
	// at 96), against a2 (of the player of the chain of its owners).
	for it := unsafe.Pointer(AsObjectP(intPtr(a1)).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
		if uint32(AsObjectP(it).ObjFlags)&0x100 == 0 || uint32(AsObjectP(it).ObjClass)&0x13001000 == 0 {
			continue
		}
		mods := (*server.ModifierInitData)(AsObjectP(it).InitData)
		for _, m := range mods.Modifiers[2:4] {
			var v10 C.int
			if m != nil && m.DefendCollide88.Fnc == unsafe.Pointer(C.nox_xxx_inversionEffect_4E03D0) {
				v8 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(intPtr(a2)))
				nox_xxx_inversionEffect_4E03D0(C.int(uintptr(unsafe.Pointer(m))), C.int(uintptr(it)), a1, a2, C.int(uintptr(unsafe.Pointer(v8))), &v10)
				if v10 == 1 {
					return 1
				}
			}
		}
	}
	return 0
}

//export sub_54CC40
func sub_54CC40(a1 C.int) {
	// Deletes the first item equipped (of 0x100 at 16) of the classes 0x1001000 of the inventory of
	// the unit a1, of no subclass 2 (of the byte at 12): of no subclass 0x10000, nor the subclasses
	// 0x104 of no modifiers (of the 4 at 692), if an item of those classes, not equipped, can be
	// used by the class of the player (at 2251, of the player at 276 of the data at 748).
	v1 := AsObjectP(intPtr(a1)).UpdateData
	v2 := nox_xxx_inventoryGetFirst_4E7980(a1)
	for ; v2 != 0; v2 = nox_xxx_inventoryGetNext_4E7990(v2) {
		p := intPtr(v2)
		if uint32(AsObjectP(p).ObjFlags)&0x100 != 0 && uint32(AsObjectP(p).ObjClass)&0x1001000 != 0 && uint8(AsObjectP(p).ObjSubClass)&2 == 0 {
			break
		}
	}
	if v2 == 0 {
		return
	}
	it := intPtr(v2)
	v4 := uint32(AsObjectP(it).ObjSubClass)
	if v4&0x10000 != 0 {
		return
	}
	if v4&0x104 != 0 {
		none := true
		mods := (*server.ModifierInitData)(AsObjectP(it).InitData)
		for _, m := range mods.Modifiers {
			if m != nil {
				none = false
			}
		}
		if none {
			return
		}
	}
	v8 := false
	for v9 := nox_xxx_inventoryGetFirst_4E7980(a1); v9 != 0; v9 = nox_xxx_inventoryGetNext_4E7990(v9) {
		p := intPtr(v9)
		if uint32(AsObjectP(p).ObjClass)&0x1001000 != 0 && uint32(AsObjectP(p).ObjFlags)&0x100 == 0 &&
			nox_xxx_playerClassCanUseItem_57B3D0((*nox_object_t)(p), int8(uint8(asPlayerUpdate(v1).Player.PlayerClass()))) != 0 {
			v8 = true
		}
	}
	if v8 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(it))
	}
}
