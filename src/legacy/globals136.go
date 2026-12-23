package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern nox_window* nox_wol_wnd_world_814980;
extern uint32_t dword_5d4594_815044;
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the timeouts of the modes of games, the ends of the bans of users, the values of the
// names of drawables, the shows of the window of the world, and the command of the console of the
// cancels of the abilities, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

//export sub_40A250
func sub_40A250() C.longlong {
	// Sets the timeout (at 3468) to the minutes (of the table at 3500) of the mode of the game from
	// now. Its result is of the time.
	v1 := sub_409A70(C.short(nox_common_gameFlags_getVal_40A5B0()))
	res := int64(60000 * int32(memmap.Uint8(0x5D4594, uintptr(3500+v1))))
	*memmap.PtrUint64(0x5D4594, 3468) = uint64(res) + uint64(nox_platform_get_ticks())
	return C.longlong(res)
}

//export sub_416720
func sub_416720() {
	// Removes the banned users (of the list at 371500) of the ends of their bans past. (As the C
	// code: by their indexes of the list before the removes.)
	v0 := C.int(0)
	for v2 := sub_416900(); v2 != nil; {
		v3 := sub_416910(v2)
		if v2.until != 0 && uint64(nox_platform_get_ticks()) > uint64(v2.until) {
			sub_416820(v0)
		}
		v0++
		v2 = v3
	}
}

//export sub_4B94E0
func sub_4B94E0(dr *nox_drawable) C.int {
	// The value of the name (at 436) of the drawable dr of the flag 0x10000000 (at 112), or 0.
	d := AsDrawableP(unsafe.Pointer(dr))
	if uint32(d.ObjClass)&0x10000000 == 0 {
		return 0
	}
	return sub_4B9470((**C.char)(intPtr(C.int(d.UnionEffect().Field_109))))
}

//export sub_43A920
func sub_43A920() C.int {
	// Focuses the window of the world, and shows the selection of the characters unless of the
	// flags.
	nox_xxx_windowFocus_46B500(C.nox_wol_wnd_world_814980)
	if sub_43BE30() == 0 || memmap.Uint32(0x5D4594, 815084) == 0 {
		sub_44A400()
	}
	res := sub_43AF90(0)
	C.dword_5d4594_815044 = 0
	return res
}

//export nox_cmd_cheat_ability
func nox_cmd_cheat_ability(tokInd, tokCnt C.int, tokens **wchar2_t) C.int {
	if !noxflags.HasGame(0x2000) {
		for it := nox_common_playerInfoGetFirst_416EA0(); it != nil; it = nox_common_playerInfoGetNext_416EE0(it) {
			if u := uint32(uintptr(unsafe.Pointer(AsPlayerP(unsafe.Pointer(it)).PlayerUnit))); u != 0 {
				nox_xxx_playerCancelAbils_4FC180((*nox_object_t)(intPtr(C.int(u))))
			}
		}
	}
	return 1
}
