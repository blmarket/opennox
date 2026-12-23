package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1565616;
static char* nox_go_str_gameball_4E6150() { return "GameBall"; }
*/
import "C"
import "unsafe"

// Functions of the units of players, of the game ball, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

// watchable is whether the unit of a player is one to watch: not of the flag 0x20 (at 16), and of
// a player of no bit 1 (at 3680).
func watchable(u *nox_object_t) bool {
	p := unsafe.Pointer(u)
	pi := unsafe.Pointer(nox_common_playerInfoGetByID_417040(int(AsObjectP(p).NetCode)))
	return uint32(AsObjectP(p).ObjFlags)&0x20 == 0 && uint8(AsPlayerP(pi).Field3680)&1 == 0
}

//export sub_4E6150
func sub_4E6150(a1p *nox_playerInfo) *nox_object_t {
	// The next unit (of a player) to watch, after the one of the player (at 3628), or the game
	// ball.
	if C.dword_5d4594_1565616 == 0 {
		C.dword_5d4594_1565616 = C.uint32_t(nox_xxx_getNameId_4E3AA0(C.nox_go_str_gameball_4E6150()))
	}
	var u *nox_object_t
	found := false
	if cur := (*nox_object_t)(unsafe.Pointer(AsPlayerP(unsafe.Pointer(a1p)).CameraFollowObj)); cur != nil {
		if AsObjectP(unsafe.Pointer(cur)).ObjClass&4 != 0 {
			u, found = nox_xxx_getNextPlayerUnit_4DA7F0(cur), true
		}
	} else if nox_common_gameFlags_check_40A5C0(64) {
		if b := sub_4E6230(); b != 0 {
			u, found = (*nox_object_t)(intPtr(b)), true
		}
	}
	if !found {
		u = nox_xxx_getFirstPlayerUnit_4DA7C0()
	}
	if u != nil {
		if AsObjectP(unsafe.Pointer(u)).ObjClass&4 != 0 {
			for u != nil && !watchable(u) {
				u = nox_xxx_getNextPlayerUnit_4DA7F0(u)
			}
		}
		if u != nil {
			return u
		}
	}
	if b := sub_4E6230(); b != 0 {
		return (*nox_object_t)(intPtr(b))
	}
	u = nox_xxx_getFirstPlayerUnit_4DA7C0()
	for u != nil && !watchable(u) {
		u = nox_xxx_getNextPlayerUnit_4DA7F0(u)
	}
	return u
}
