package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "defs.h"
static char* nox_go_str_crown_4CFC30() { return "Crown"; }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type playerListItem63 struct {
	_      C.nox_list_item_t
	Player *server.Player
}

// Functions that send the stages of quests to players, remove players of the list at 1548492,
// remove the crowns of the map (and their respawns), and report the destroyed objects to the
// players, ported to Go. They keep their C names and signatures, for the C code that calls them.

// questStage is the packet (of 69 bytes) of the stage of the quest, of the op and flags, and of
// the names of the quest.
func questStage(op, fl byte) []byte {
	b := make([]byte, 69)
	b[0], b[1] = 0xF0, op
	b[4] = fl
	if sub_51A950() != 0 {
		b[4] |= 2
	}
	stage := uint16(nox_game_getQuestStage_4E3CC0())
	b[2], b[3] = byte(stage), byte(stage>>8)
	nox_server_currentMapGetFilename_409B30()
	copy(b[5:], C.GoBytes(unsafe.Pointer(sub_4D6940()), C.int(C.strlen(sub_4D6940())+1)))
	nox_server_currentMapGetFilename_409B30()
	copy(b[37:], C.GoBytes(unsafe.Pointer(sub_4D6950()), C.int(C.strlen(sub_4D6950())+1)))
	return b
}

//export nox_game_sendQuestStage_4D6960
func nox_game_sendQuestStage_4D6960(a1 C.int) C.int {
	return netSend(a1, questStage(14, 0), 1, true)
}

//export sub_4D6880
func sub_4D6880(a1, a2 C.int) C.int {
	var fl byte
	if a2 != 0 {
		fl = 1
	}
	return netSend(a1, questStage(13, fl), 1, true)
}

//export sub_4D1250
func sub_4D1250(a1 C.int) C.int {
	// Removes (and frees) the item of the player a1 of the list at 1548492, if any.
	l := (*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1548492))
	for it := nox_common_list_getFirstSafe_425890(l); it != nil; it = nox_common_list_getNextSafe_4258A0(it) {
		if C.int((*playerListItem63)(unsafe.Pointer(it)).Player.PlayerInd) == a1 {
			nox_common_list_remove_425920(unsafe.Pointer(it))
			alloc.FreePinned(unsafe.Pointer(it))
			return 1
		}
	}
	return 0
}

//export nox_xxx_mapFindCrown_4CFC30
func nox_xxx_mapFindCrown_4CFC30() {
	// Deletes the crowns of the map, and their respawns.
	id := typeID(1523076, C.nox_go_str_crown_4CFC30())
	for o := nox_server_getFirstObject_4DA790(); o != nil; {
		next := nox_server_getNextObject_4DA7A0(o)
		if uint32(AsObjectP(unsafe.Pointer(o)).TypeInd) == id {
			nox_xxx_delayedDeleteObject_4E5CC0(o)
			sub_4EC6A0(C.int(uintptr(unsafe.Pointer(o))))
		}
		o = next
	}
}

//export nox_xxx_netReportDestroyObject_5289D0
func nox_xxx_netReportDestroyObject_5289D0(a1p *nox_object_t) {
	// Reports the destroyed object to the players that see it (of their bits at 148), and removes
	// it of their friends (for units).
	p := unsafe.Pointer(a1p)
	obj := AsObjectP(p)
	for pi := nox_common_playerInfoGetFirst_416EA0(); pi != nil; pi = nox_common_playerInfoGetNext_416EE0(pi) {
		ind := C.int(AsPlayerP(unsafe.Pointer(pi)).PlayerInd)
		if uint32(1)<<(uint32(ind)&31)&obj.Field37 != 0 {
			netSend(ind, pkt([]byte{uint8(obj.Field5)>>6 | 0x31}, unitCode(p)), 1, false)
		}
		if obj.ObjClass&6 != 0 {
			nox_xxx_netFriendAddRemove_4D97A0(ind, (*C.uint32_t)(p), 0)
		}
	}
}
