package legacy

/*
#include <stdbool.h>
#include <stdlib.h>
#include <string.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the parses of the pairs, the loads of the looks of the armors and the weapons, and
// the checks of the strengths of the players, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

var (
	pairSep1 = internCStr(",\t\r\n")
	pairSep2 = internCStr(" \t\r\n")
)

//export sub_4A7C60
func sub_4A7C60(a1 *C.char) C.int {
	// Parses the pair (at 1308732 and 1308736) of the words of a1. Whether both are nonzero.
	if a1 == nil {
		return 0
	}
	*memmap.PtrUint32(0x5D4594, 1308736) = 0
	*memmap.PtrUint32(0x5D4594, 1308732) = 0
	if v := C.strtok(a1, pairSep1); v != nil {
		*memmap.PtrUint32(0x5D4594, 1308732) = uint32(C.atoi(v))
	}
	if v := C.strtok(nil, pairSep2); v != nil {
		*memmap.PtrUint32(0x5D4594, 1308736) = uint32(C.atoi(v))
	}
	if memmap.Uint32(0x5D4594, 1308732) != 0 && memmap.Uint32(0x5D4594, 1308736) != 0 {
		return 1
	}
	return 0
}

// loadLooks loads the texts of the table of the looks (of 12 bytes, of their texts at 0 and names
// at 4) of the names at off, of a name of none at its end, once (of the flag at flag). It is the
// end of the table, or the flag (of a load before).
func loadLooks(off, flag uintptr, file string, line int) **C.char {
	if v := memmap.Uint32(0x5D4594, flag); v != 0 {
		return (**C.char)(intPtr(C.int(v)))
	}
	res := intPtr(C.int(memmap.Uint32(0x587000, off)))
	if res != nil {
		for v1 := off; ; v1 += 12 {
			name := (*C.char)(intPtr(C.int(memmap.Uint32(0x587000, v1))))
			*memmap.PtrUint32(0x587000, v1-4) = uint32(uintptr(unsafe.Pointer(
				nox_strman_loadString_40F1D0(name, nil, internCStr(file), line))))
			res = memmap.PtrOff(0x587000, v1+12)
			if memmap.Uint32(0x587000, v1+12) == 0 {
				break
			}
		}
	}
	*memmap.PtrUint32(0x5D4594, flag) = 1
	return (**C.char)(res)
}

//export nox_xxx_loadLook_415D50
func nox_xxx_loadLook_415D50() **C.char {
	return loadLooks(35500, 371256, "C:\\NoxPost\\src\\common\\Object\\ArmrLook.c", 380)
}

//export nox_xxx_loadModifyers_4158C0
func nox_xxx_loadModifyers_4158C0() **C.char {
	return loadLooks(33396, 371248, "C:\\NoxPost\\src\\common\\Object\\WeapLook.c", 200)
}

//export nox_xxx_playerCheckStrength_4F3180
func nox_xxx_playerCheckStrength_4F3180(a1p, item *nox_object_t) C.bool {
	// Whether the player a1p is strong enough for the item (of the definitions of its type: of the
	// armors of the class 0x2000000, else of the weapons), of all of the cheat.
	if cheatAllowAll != 0 {
		return true
	}
	p, it := unsafe.Pointer(a1p), unsafe.Pointer(item)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return false
	}
	v2 := nox_xxx_unitGetStrength_4F9FD0(C.int(uintptr(p)))
	var v3 unsafe.Pointer
	if uint32(AsObjectP(it).ObjClass)&0x2000000 == 0 {
		v3 = nox_xxx_getProjectileClassById_413250(int32(AsObjectP(it).TypeInd))
	} else {
		v3 = nox_xxx_equipClothFindDefByTT_413270(int32(AsObjectP(it).TypeInd))
	}
	if v3 == nil {
		return false
	}
	return C.bool(int32(v2) >= int32((*server.Modifier)(v3).ReqStrength60))
}
