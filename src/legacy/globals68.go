package legacy

/*
#include <stdlib.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that delete the glyphs of traps, get the directions of confused players, find the
// objects tracked by players, check the moves and subtract the stamina of players, remove the
// users (allowed and banned) of lists, and follow the players by cameras, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

//export sub_52F1D0
func sub_52F1D0(a1 C.int) C.int {
	// Deletes the glyph (at 76) of the trap a1, and unsets the flag 4 of the weapon (of the class
	// 0x200000, at 104 of its data) of its owner (at 16, of a player).
	type trapSpell struct {
		_     [16]byte
		Owner uint32
		_     [56]byte
		Glyph *nox_object_t
	}
	type playerWep struct {
		_      [104]byte
		Weapon uint32
	}
	type weaponUseFlags struct {
		_     [96]byte
		Flags uint32
	}
	sp := (*trapSpell)(intPtr(a1))
	if g := sp.Glyph; g != nil {
		nox_xxx_delayedDeleteObject_4E5CC0(g)
	}
	res := sp.Owner
	if res == 0 {
		return 0
	}
	owner := AsObjectP(intPtr(C.int(res)))
	if uint8(owner.ObjClass)&4 == 0 {
		return C.int(res)
	}
	res = (*playerWep)(owner.UpdateData).Weapon
	if res == 0 {
		return 0
	}
	w := AsObjectP(intPtr(C.int(res)))
	if uint32(w.ObjSubClass)&0x200000 == 0 {
		return C.int(res)
	}
	wd := (*weaponUseFlags)(w.UseData.Ptr)
	wd.Flags &^= 4
	return C.int(uintptr(unsafe.Pointer(wd)))
}

//export nox_xxx_playerConfusedGetDirection_4F7A40
func nox_xxx_playerConfusedGetDirection_4F7A40(a1p *nox_object_t) C.int {
	// The direction (of 0 to 255) of the player a1, swaying (of the power of its confusion) over
	// 40 frames.
	obj := AsObjectP(unsafe.Pointer(a1p))
	v1 := int32(int16(obj.Direction2))
	v2 := int32(uint8(nox_xxx_buffGetPower_4FF570(a1p, 3)))
	v3 := (gameFrame() + obj.NetCode) % 40
	if v3 > 20 {
		v3 = 40 - v3
	}
	v4 := (v2+3)*(int32(v3)-10) + v1
	if v4 < 0 {
		v4 += int32(uint32(255-v4) >> 8 << 8)
	}
	if v4 >= 256 {
		v4 += -256 * int32(uint32(v4)>>8)
	}
	return C.int(v4)
}

//export nox_xxx_playerMapTracksObj_4173D0
func nox_xxx_playerMapTracksObj_4173D0(a1 C.int, a2p *nox_object_t) C.int {
	// Whether the player a1 tracks the object a2 (in its list at 4580, of objects at 4 and nexts
	// at 8).
	type trackNode struct {
		_    [4]byte
		Obj  unsafe.Pointer
		Next *trackNode
	}
	type playerTrackHdr struct {
		_    [4580]byte
		Head *trackNode
	}
	if a1 < 0 || a1 >= 32 || a2p == nil {
		return 0
	}
	pl := (*playerTrackHdr)(unsafe.Pointer(nox_common_playerInfoFromNumRaw(int(a1))))
	head := pl.Head
	if head == nil {
		return 0
	}
	for it := head; it.Obj != unsafe.Pointer(a2p); {
		it = it.Next
		if it == head || it == nil {
			return 0
		}
	}
	return 1
}

//export nox_xxx_playerCanMove_4F9BC0
func nox_xxx_playerCanMove_4F9BC0(a1p *nox_object_t) C.int {
	// Whether the player a1 can move: not of the buffs 25 and 5, not of a value at 280 (in a game
	// of the flag 4096), and not of a weapon (at 104, of the class 0x1000000 and the flag 8) in
	// the state 1 (at 88).
	type playerMoveState struct {
		_      [88]byte
		State  uint8
		_      [15]byte
		Weapon unsafe.Pointer
		_      [172]byte
		Trade  uint32
	}
	ud := (*playerMoveState)(AsObjectP(unsafe.Pointer(a1p)).UpdateData)
	if nox_xxx_testUnitBuffs_4FF350(a1p, 25) != 0 || nox_xxx_testUnitBuffs_4FF350(a1p, 5) != 0 {
		return 0
	}
	if nox_common_gameFlags_check_40A5C0(4096) && ud.Trade != 0 {
		return 0
	}
	if ud.State == 1 {
		if w := AsObjectP(ud.Weapon); w != nil && uint32(w.ObjClass)&0x1000000 != 0 && byte(w.ObjSubClass)&8 != 0 {
			return 0
		}
	}
	return 1
}

//export nox_xxx_playerSubStamina_4F7D30
func nox_xxx_playerSubStamina_4F7D30(a1p *nox_object_t, a2 C.int) C.int {
	// Subtracts a2 of the stamina (at 91 of the data of players, reporting it, and at 1128 of
	// monsters), if there is enough.
	type monsterStamina struct {
		_       [1128]byte
		Stamina uint8
	}
	p := unsafe.Pointer(a1p)
	cls := uint32(AsObjectP(p).ObjClass)
	ud := AsObjectP(p).UpdateData
	if cls&4 != 0 {
		if C.int(asPlayerUpdate(ud).Field22_3) >= a2 {
			asPlayerUpdate(ud).Field22_3 = asPlayerUpdate(ud).Field22_3 - uint8(a2)
			nox_xxx_netReportStamina_4D8800(C.int(asPlayerUpdate(ud).Player.PlayerInd), C.int(uintptr(p)))
			return 1
		}
		return 0
	}
	if cls&2 == 0 {
		return 1
	}
	ms := (*monsterStamina)(ud)
	if C.int(ms.Stamina) >= a2 {
		ms.Stamina -= uint8(a2)
		return 1
	}
	return 0
}

//export sub_416820
func sub_416820(a1 C.int) {
	// Removes the banned user a1 (of the list at 371500), and frees it.
	p := sub_416900()
	if p == nil {
		return
	}
	for i := a1; i != 0; i-- {
		p = sub_416910(p)
		if p == nil {
			return
		}
	}
	nox_common_list_remove_425920(unsafe.Pointer(p))
	alloc.FreePinned(unsafe.Pointer(p))
}

//export sub_416860
func sub_416860(a1 C.int) C.int {
	// Removes the allowed user a1 (of the list at 371364), and frees it.
	p := sub_4168E0()
	if p == nil {
		return 0
	}
	for i := a1; i != 0; i-- {
		p = sub_4168F0(p)
		if p == nil {
			return 0
		}
	}
	nox_common_list_remove_425920(unsafe.Pointer(p))
	alloc.FreePinned(unsafe.Pointer(p))
	return 1
}

//export sub_4F9E10
func sub_4F9E10(a1p *nox_object_t) C.int {
	// Makes the camera of the object a1 follow the player of its owner (at 520), unless it is of
	// the flag 0x20, or a monster, or an eliminated player.
	p := unsafe.Pointer(a1p)
	if p == nil || AsObjectP(p).Obj130 == nil {
		return 0
	}
	pl := unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(unsafe.Pointer(AsObjectP(p).Obj130))))
	if uint8(AsObjectP(pl).ObjFlags)&0x20 != 0 {
		return 0
	}
	cls := uint32(AsObjectP(pl).ObjClass)
	if cls&2 != 0 || cls&4 != 0 && uint8(asPlayerUpdate(AsObjectP(pl).UpdateData).Player.Field3680)&1 != 0 {
		return 0
	}
	nox_xxx_playerCameraFollow_4E6060(a1p, (*nox_object_t)(pl))
	return 1
}
