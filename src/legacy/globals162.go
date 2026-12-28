package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the changes of the healths of the client, the limits of the players, and the checks
// of the saves of the games, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

func nox_xxx_cliAddHealthChange_49A650(a1 int32, a2 int16) *nox_health_change_t {
	// Adds a change a2 of the health of the net code a1 (of the sequence of the input) to the head
	// of the list of them (at 1301776). Its result is the old head of the list, or none.
	v3 := (*nox_health_change_t)(alloc.AsClass(nox_alloc_healthChange_1301772).NewObject())
	if v3 == nil {
		return nil
	}
	v3.net_code = uint32(a1)
	v3.delta = int16(a2)
	v3.frame = uint32(nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	old := (*nox_health_change_t)(intPtr(int32(dword_5d4594_1301776)))
	v3.next = old
	v3.prev = nil
	if old != nil {
		old.prev = v3
	}
	dword_5d4594_1301776 = uint32(uintptr(unsafe.Pointer(v3)))
	return old
}

func sub_4947E0(a1 int32) *int8 {
	// Sets the limits (at 2136, or at 2140 for the flag 1024 of the game) of the players (of no flag
	// 1 at 3680) to the limit of the game: of the player a1 to it (or under), of the others under
	// it (or to it). Its result is of none.
	var v2 uint32
	if nox_common_gameFlags_check_40A5C0(1) {
		v2 = uint32(uint16(nox_xxx_servGamedataGet_40A020(int16(nox_common_gameFlags_getVal_40A5B0()))))
	} else {
		v2 = uint32((*server.Settings2)(unsafe.Pointer(nox_xxx_cliGamedataGet_416590(0))).Field54)
	}
	for pl := nox_common_playerInfoGetFirst_416EA0(); pl != nil; pl = nox_common_playerInfoGetNext_416EE0(pl) {
		p := unsafe.Pointer(pl)
		if uint8(AsPlayerP(p).Field3680)&1 != 0 {
			continue
		}
		flag := nox_common_gameFlags_check_40A5C0(1024)
		switch {
		case uintptr(p) == uintptr(a1) && flag:
			if AsPlayerP(p).Field2140 >= v2 {
				AsPlayerP(p).Field2140 = v2 - 1
			}
		case uintptr(p) == uintptr(a1):
			AsPlayerP(p).Lessons = int32(v2)
		case flag:
			if AsPlayerP(p).Field2140 < v2 {
				AsPlayerP(p).Field2140 = v2
			}
		case uint32(AsPlayerP(p).Lessons) >= v2:
			AsPlayerP(p).Lessons = int32(v2 - 1)
		}
	}
	return nil
}

func nox_xxx_game_4DCCB0() int32 {
	// Whether the game can be saved (for the flag 2048 of the game, else 1): of the unit of the
	// player of the index 31, of no saves, 30 frames after the last (at 1563068), of no cursor, and
	// of no flag 0x4000 (at 16) of the unit, as of sub_4DCC10.
	if !nox_common_gameFlags_check_40A5C0(2048) {
		return 1
	}
	pl := unsafe.Pointer(nox_common_playerInfoFromNum_417090(31))
	if pl == nil {
		return 0
	}
	v2 := unsafe.Pointer(AsPlayerP(pl).PlayerUnit)
	if v2 == nil || sub_4DCC90() != 0 || sub_4139B0() != 0 || gameFrame()-memmap.Uint32(0x5D4594, 1563068) < 30 ||
		nox_xxx_guiCursor_477600() != 0 || uint32(AsObjectP(v2).ObjFlags)&0x4000 != 0 {
		return 0
	}
	return bool2Cint(sub_4DCC10((*nox_object_t)(v2)) != 0)
}
