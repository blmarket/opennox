package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the counts of the players of the teams, of the checks of the drawables seen of the
// player (of their teams), and of the shows of the window of the ball (as modal, of the sizes of
// the screen), ported to Go. They keep their C names and signatures, for the C code that calls
// them.

func sub_418BC0(a1 *server.Team) int32 {
	// The count of the players whose objects (of their net codes at 2060) are of the team a1 (of
	// its id at 57, read for each of them), and in its members; 0 of no team.
	v1 := int32(0)
	if a1 == nil {
		return 0
	}
	for i := nox_common_playerInfoGetFirst_416EA0(); i != nil; i = nox_common_playerInfoGetNext_416EE0(i) {
		if v4 := nox_xxx_objGetTeamByNetCode_418C80(int32(AsPlayerP(unsafe.Pointer(i)).NetCodeVal)); v4 != nil {
			if nox_xxx_teamCompare2_419180(unsafe.Pointer(v4), uint8(uint8(a1.IDVal))) != 0 {
				v1++
			}
		}
	}
	return v1
}

func sub_474B40(dr *nox_drawable) int32 {
	// Whether the player sees the drawable dr: of the net code of the player and of a team, the
	// drawable of it (of its net code at 128, of a team) or of the same team, else the drawable of
	// the player (at 8 of 0x852978), or of the buff 21 of it. Looks up the player of the net code
	// of a drawable of the class 4 (but the one of the player), for nothing.
	a1 := unsafe.Pointer(dr)
	if v1 := nox_xxx_objGetTeamByNetCode_418C80(int32(nox_player_netCode_85319C)); v1 != nil {
		if v2 := nox_xxx_objGetTeamByNetCode_418C80(int32(AsDrawableP(a1).NetCode32)); v2 != nil {
			if uint32(nox_player_netCode_85319C) == AsDrawableP(a1).NetCode32 ||
				nox_xxx_servCompareTeams_419150((*server.ObjectTeam)(unsafe.Pointer(v1)), (*server.ObjectTeam)(unsafe.Pointer(v2))) != 0 {
				return 1
			}
		}
	}
	v3 := memmap.Uint32(0x852978, 8)
	if uint32(uintptr(a1)) == memmap.Uint32(0x852978, 8) {
		return 1
	}
	if memmap.Uint32(0x852978, 8) != 0 {
		if nox_client_drawable_testBuff_4356C0((*nox_drawable)(intPtr(int32(memmap.Uint32(0x852978, 8)))), 21) {
			return 1
		}
		v3 = memmap.Uint32(0x852978, 8)
	}
	if uint8(AsDrawableP(a1).ObjClass)&4 != 0 {
		if uint32(uintptr(a1)) != v3 {
			nox_common_playerInfoGetByID_417040(int(AsDrawableP(a1).NetCode32))
		}
	}
	return 0
}

func sub_455F60() int32 {
	// Shows the window of the ball (at 1045636; of its init, else returns 0) as modal: of the team
	// of the net code of the player (looked up for nothing), at the right (of a third of its width
	// at 8, unsigned, and 91) and the bottom (of 120) of the mode of the video (of its maximum
	// size), of its ends of its sizes; sets its flag as modal (at 1045640) and clears the byte at
	// 1045644. Returns the show.
	nox_xxx_objGetTeamByNetCode_418C80(int32(nox_player_netCode_85319C))
	if dword_5d4594_1045636 == 0 {
		if result := sub_456070(); result == 0 {
			return result
		}
	}
	var v3, v2, v6 int
	nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode(&v3, &v2, &v6)
	var v4, v5 int32
	nox_xxx_screenGetSize_430C50_get_video_max(&v4, &v5)
	v1 := int32(v3)
	if int32(v3) > v4 {
		v1 = v4
	}
	if int32(v2) > v5 {
		v2 = int(v5)
	}
	dword_5d4594_1045640 = 1
	win := unsafe.Pointer(winAt((*nox_window)(intPtr(int32(dword_5d4594_1045636)))))
	AsWindowP(win).Off.X = int(uint32(v1) - uint32(AsWindowP(win).SizeVal.X)/3 - 91)
	AsWindowP(win).EndPos.X = int(uint32(AsWindowP(win).SizeVal.X) + uint32(AsWindowP(win).Off.X))
	AsWindowP(win).Off.Y = int(uint32(int32(v2)) - 120)
	AsWindowP(win).EndPos.Y = int(uint32(AsWindowP(win).SizeVal.Y) + uint32(AsWindowP(win).Off.Y))
	*memmap.PtrUint8(0x5D4594, 1045644) = 0
	return int32(nox_xxx_wndShowModalMB_46A8C0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1045636))))))
}
