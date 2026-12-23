package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the checks of the joins of the players, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_40AA70
func sub_40AA70(pl *nox_playerInfo) C.int {
	// Whether the player pl (or none) can join. Of the flag 4096, of fewer than 6 playing. Of the
	// flag 0x100 at 3680, not unless of the flag at 3508. Of the teams (of sub_40A740, or the flag
	// 0x8000): not of no team (at 2068), and of a team of no active team (of its value at 60), not
	// of the count of the teams at the limit (at 52 of the settings at 371516, of 2 at most of the
	// flags 96, or 16 of the gameplay flag 4), or of the flags 96, at the limit at 526276. Then of
	// the flag 1024 (and not 128), not of a player of lives (at 2140, signed) after 20 seconds.
	settings := sub_416640()
	if p := unsafe.Pointer(pl); p != nil {
		if nox_common_gameFlags_check_40A5C0(4096) {
			return C.int(bool2int(sub_40A770() < 6))
		}
		if AsPlayerP(p).Field3680&0x100 != 0 && memmap.Uint32(0x5D4594, 3508) == 0 {
			return 0
		}
		if sub_40A740() != 0 || bool(nox_common_gameFlags_check_40A5C0(0x8000)) {
			team := AsPlayerP(p).Field2068
			if team == 0 {
				return 0
			}
			if nox_server_teamByXxx_418AE0(int(team)) == nil {
				limit := (*server.Settings)(settings).Field52
				if bool(nox_common_gameFlags_check_40A5C0(96) || nox_common_gameFlags_check_40A5C0(16) && nox_xxx_CheckGameplayFlags_417DA0(4)) && limit > 2 {
					limit = 2
				}
				if uint8(sub_417DE0()) >= limit {
					return 0
				}
				if bool(nox_common_gameFlags_check_40A5C0(96)) && int32(uint8(sub_417DE0())) >= int32(sub_417DC0()) {
					return 0
				}
			}
		}
	}
	if nox_common_gameFlags_check_40A5C0(128) || !nox_common_gameFlags_check_40A5C0(1024) {
		return 1
	}
	for it := nox_common_playerInfoGetFirst_416EA0(); it != nil; it = nox_common_playerInfoGetNext_416EE0(it) {
		if int32(AsPlayerP(unsafe.Pointer(it)).Field2140) > 0 {
			return C.int(bool2int(sub_40AA00() == 0))
		}
	}
	return 1
}
