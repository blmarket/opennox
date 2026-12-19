package legacy

/*
#include <stdbool.h>
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Functions that check the warps of quests (of the players ready, of their stages), and count the
// players (not eliminated) or teams of such players, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_server_questMaybeWarp_4E8F60
func nox_server_questMaybeWarp_4E8F60() C.bool {
	// Whether the players (of units, of a value at 4792, one at least) are all ready (at 316 of
	// their data), and one is of the next stage (at 4696), or the default.
	to := uint32(nox_server_questNextStageThreshold_4D74F0(int(uint32(nox_game_getQuestStage_4E3CC0()))))
	n := 0
	allow := bool(nox_server_questAllowDefault())
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		ud := AsObjectP(unsafe.Pointer(u)).UpdateData
		pi := unsafe.Pointer(asPlayerUpdate(ud).Player)
		if playerCounted(pi) && AsPlayerP(pi).Field4792 != 0 {
			n++
			if asPlayerUpdate(ud).Field79 == 0 {
				return false
			}
			if AsPlayerP(pi).Field4696 >= to {
				allow = true
			}
		}
	}
	return C.bool(n != 0 && allow)
}

//export sub_40A770
func sub_40A770() C.int {
	// The count of the players not eliminated (of the flag 1 at 3680, and the observer when
	// rendering), or of the teams (of any such players).
	alive := func(pi unsafe.Pointer) bool {
		return uint8(AsPlayerP(pi).Field3680)&1 == 0 && (AsPlayerP(pi).PlayerInd != 31 || !noxflags.HasEngine(noxflags.EngineNoRendering))
	}
	n := 0
	if !bool(nox_xxx_CheckGameplayFlags_417DA0(4)) {
		for pi := nox_common_playerInfoGetFirst_416EA0(); pi != nil; pi = nox_common_playerInfoGetNext_416EE0(pi) {
			if alive(unsafe.Pointer(pi)) {
				n++
			}
		}
		return C.int(n)
	}
	for t := nox_server_teamFirst_418B10(); t != nil; t = nox_server_teamNext_418B60(t) {
		for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
			if alive(unsafe.Pointer(asPlayerUpdate(AsObjectP(unsafe.Pointer(u)).UpdateData).Player)) {
				n++
				break
			}
		}
	}
	return C.int(n)
}
