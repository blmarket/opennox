package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions that compare the teams of objects, count the players (not eliminated) of teams,
// assign the flags of teams, set the spells to target, and set the angles and kinds of objects,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_teamCompare2_419180
func nox_xxx_teamCompare2_419180(a1 unsafe.Pointer, a2 C.uchar) C.int {
	// Whether the team a1 (of an object) is of the id a2, and in the members of its team.
	if a1 == nil || uint8((*server.ObjectTeam)(a1).ID) != uint8(a2) {
		return 0
	}
	t := nox_xxx_getTeamByID_418AB0(int(a2))
	if t == nil {
		return 0
	}
	v3 := (*C.uint32_t)(intPtr(nox_xxx_teamCheckSmth_418C60(C.int(uintptr(unsafe.Pointer(t))))))
	if v3 == nil {
		return 0
	}
	for unsafe.Pointer(v3) != a1 {
		v3 = sub_418C70(v3)
		if v3 == nil {
			return 0
		}
	}
	return 1
}

//export nox_xxx_countNonEliminatedPlayersInTeam_40A830
func nox_xxx_countNonEliminatedPlayersInTeam_40A830(a1p *nox_team_t) C.int {
	// The count of the units of players of the team a1 (not eliminated, of the flag 1 at 3680), of
	// the observer only when rendering.
	var n C.int
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		p := unsafe.Pointer(u)
		if nox_xxx_teamCompare2_419180(unsafe.Pointer(&AsObjectP(p).TeamVal), C.uchar(uint8(asTeamP(unsafe.Pointer(a1p)).IDVal))) == 0 {
			continue
		}
		pi := unsafe.Pointer(asPlayerUpdate(AsObjectP(p).UpdateData).Player)
		if uint8(AsPlayerP(pi).Field3680)&1 == 0 && (AsPlayerP(pi).PlayerInd != 31 || !noxflags.HasEngine(noxflags.EngineNoRendering)) {
			n++
		}
	}
	return n
}

//export nox_xxx_gamePlayIsAnyPlayers_40A8A0
func nox_xxx_gamePlayIsAnyPlayers_40A8A0() C.int {
	// Whether more than one player (of a unit, not eliminated, of the flags 1 and 0x20 at 3680),
	// or team (of such players), is playing.
	n := 0
	if !bool(nox_xxx_CheckGameplayFlags_417DA0(4)) {
		for pi := nox_common_playerInfoGetFirst_416EA0(); pi != nil; pi = nox_common_playerInfoGetNext_416EE0(pi) {
			p := unsafe.Pointer(pi)
			if AsPlayerP(p).PlayerUnit != nil {
				if v := AsPlayerP(p).Field3680; v&1 == 0 || v&0x20 != 0 {
					n++
				}
			}
		}
		return C.int(bool2int(n > 1))
	}
	for t := nox_server_teamFirst_418B10(); t != nil; t = nox_server_teamNext_418B60(t) {
		id := C.uchar(uint8(asTeamP(unsafe.Pointer(t)).IDVal))
		for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
			p := unsafe.Pointer(u)
			if nox_xxx_teamCompare2_419180(unsafe.Pointer(&AsObjectP(p).TeamVal), id) != 0 {
				if v := asPlayerUpdate(AsObjectP(p).UpdateData).Player.Field3680; v&1 == 0 || v&0x20 != 0 {
					n++
					break
				}
			}
		}
	}
	return C.int(bool2int(n > 1))
}

//export nox_xxx_teamAssignFlags_418640
func nox_xxx_teamAssignFlags_418640() C.int {
	// Sets the flags (of the class 0x10000000) of the teams (of their ids at 52), and their kinds.
	for p := nox_server_getFirstObject_4DA790(); p != nil; p = nox_server_getNextObject_4DA7A0(p) {
		o := unsafe.Pointer(p)
		obj := AsObjectP(o)
		if obj.ObjClass&0x10000000 == 0 {
			continue
		}
		kind := uint8(sub_4ECBD0(C.int(uintptr(o))))
		if t := asTeamP(unsafe.Pointer(nox_xxx_getTeamByID_418AB0(int(obj.TeamVal.ID)))); t != nil {
			t.ColorInd = server.TeamColor(kind)
			t.Field_72 = o
		}
	}
	return 0
}

//export nox_xxx_guiSpell_45DA10
func nox_xxx_guiSpell_45DA10(a1 C.int) C.int {
	// Sets the spell a1 to target (at 1047916), unless there is one.
	if memmap.Uint32(0x5D4594, 1047916) != 0 {
		return 0
	}
	*memmap.PtrUint32(0x5D4594, 1047916) = uint32(a1)
	*memmap.PtrUint8(0x5D4594, 1047920) = 0
	nox_xxx_setKeybTimeout_4160D0(5)
	*memmap.PtrUint32(0x5D4594, 1047924) = 1
	return 1
}

type updateData67 struct {
	_      [12]byte
	TypeID uint32
	Name   [1]byte
}

//export sub_4F0450
func sub_4F0450(a1 C.int) C.int {
	// Sets the angles of the object a1 (of its direction at 692), and the kind of its name (at 16
	// of its data).
	p := intPtr(a1)
	ud := (*updateData67)(AsObjectP(p).UpdateData)
	ang := uint16(nox_xxx_xferDirectionToAngle_509E00((*C.uint32_t)(AsObjectP(p).InitData)))
	AsObjectP(p).Direction2 = server.Dir16(ang)
	AsObjectP(p).Direction1 = server.Dir16(ang)
	res := C.int(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(&ud.Name[0]))))
	ud.TypeID = uint32(res)
	return res
}

//export sub_4E76C0
func sub_4E76C0() C.int {
	// Walks the objects (of their checksums, not used).
	for p := nox_server_getFirstObject_4DA790(); p != nil; p = nox_server_getNextObject_4DA7A0(p) {
		nullsub_25(C.uint32_t(uintptr(unsafe.Pointer(p))))
		sub_4E7700(C.int(uintptr(unsafe.Pointer(p))))
	}
	return 0
}
