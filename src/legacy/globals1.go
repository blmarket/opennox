package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_3484;
extern int nox_server_gameSettingsUpdated;
extern uint32_t dword_5d4594_10984;
extern uint32_t dword_5d4594_371692;
extern uint32_t dword_5d4594_526276;
extern unsigned int dword_5d4594_527988;
extern uint32_t dword_5d4594_251744;
extern uint32_t dword_5d4594_251708;
extern uint32_t dword_5d4594_251712;
extern uint32_t dword_5d4594_251716;
extern uint32_t dword_5d4594_251720;
extern uint32_t dword_5d4594_528252;
extern uint32_t dword_5d4594_528256;
extern uint32_t dword_5d4594_528260;
extern uint32_t dword_5d4594_528264;
extern void* dword_5d4594_251560;
extern uint32_t dword_5d4594_588084;
extern uint32_t dword_587000_66116;
extern uint32_t dword_587000_60044;
extern uint32_t nox_xxx_polygonNextAngle_587000_60356;
extern uint32_t nox_xxx_polygonNextIdx_587000_60352;
extern uint32_t dword_5d4594_588068;
extern uint32_t dword_5d4594_531648;
extern uint32_t dword_5d4594_588120;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME1.c and GAME1_1.c that use globals, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export nox_xxx_getServerSubFlags_409E60
func nox_xxx_getServerSubFlags_409E60() C.int { return C.int(C.dword_5d4594_3484) }

//export nox_server_gameSettingsUpdated_40A670
func nox_server_gameSettingsUpdated_40A670() { C.nox_server_gameSettingsUpdated = 1 }

//export nox_server_gameDoSwitchMap_40A680
func nox_server_gameDoSwitchMap_40A680() C.int { return C.nox_server_gameSettingsUpdated }

//export nox_server_gameUnsetMapLoad_40A690
func nox_server_gameUnsetMapLoad_40A690() { C.nox_server_gameSettingsUpdated = 0 }

//export sub_409E40
func sub_409E40(a1 C.int) C.int {
	if C.dword_5d4594_3484 != C.uint32_t(a1) {
		C.dword_5d4594_3484 = C.uint32_t(a1)
		C.nox_server_gameSettingsUpdated = 1
	}
	return a1
}

//export sub_409EC0
func sub_409EC0(a1 C.int) C.int {
	if C.dword_5d4594_3484&C.uint32_t(a1) == 0 {
		return a1
	}
	C.nox_server_gameSettingsUpdated = 1
	C.dword_5d4594_3484 &^= C.uint32_t(a1)
	return ^a1
}

//export nox_xxx_servSetPlrLimit_409F80
func nox_xxx_servSetPlrLimit_409F80(a1 C.int) C.int {
	if p := memmap.PtrUint32(0x5D4594, 3464); *p != uint32(a1) {
		*p = uint32(a1)
		C.nox_server_gameSettingsUpdated = 1
	}
	return a1
}

//export sub_40E090
func sub_40E090() { C.dword_5d4594_10984 = 0 }

//export nox_xxx_wallSecretBlock_410760
func nox_xxx_wallSecretBlock_410760(a1 *C.nox_wall_secret_t) *C.nox_wall_secret_t {
	a1.next = (*C.nox_wall_secret_t)(C.dword_5d4594_251560)
	C.dword_5d4594_251560 = unsafe.Pointer(a1)
	return a1
}

//export nox_xxx_wallSecretGetFirstWall_410780
func nox_xxx_wallSecretGetFirstWall_410780() unsafe.Pointer { return C.dword_5d4594_251560 }

//export sub_4134D0
func sub_4134D0() C.int {
	C.dword_5d4594_251708 = 0
	C.dword_5d4594_251712 = 0
	C.dword_5d4594_251716 = 0
	C.dword_5d4594_251720 = 0
	return 0
}

//export sub_4139B0
func sub_4139B0() C.int { return C.int(bool2int(C.dword_5d4594_251744 != 0)) }

//export sub_4164F0
func sub_4164F0() { C.dword_5d4594_371692 = 0 }

//export sub_417DC0
func sub_417DC0() C.int { return C.int(C.dword_5d4594_526276) }

//export sub_41E2F0
func sub_41E2F0() C.int { return C.int(C.dword_5d4594_527988) }

//export sub_41E370
func sub_41E370() C.int {
	C.dword_5d4594_528252 = 0
	C.dword_5d4594_528256 = 0
	C.dword_5d4594_528260 = 0
	C.dword_5d4594_528264 = 0
	return 0
}

//export sub_41F790
func sub_41F790(a1 *C.char) *C.uint32_t {
	// The entry (of the list at dword_5d4594_531648) with the name a1 (at 36 of its first field).
	if a1 == nil || C.dword_5d4594_531648 == 0 {
		return nil
	}
	for v := intPtr(C.int(C.dword_5d4594_531648)); v != nil; v = ldPtr(v, 20) {
		if cstrEq(unsafe.Add(ldPtr(v, 0), 36), unsafe.Pointer(a1)) {
			return (*C.uint32_t)(v)
		}
	}
	return nil
}

//export sub_41FBE0
func sub_41FBE0(a1, a2 *C.uint32_t) C.int {
	idx := uint32(C.dword_587000_60044)
	if int32(idx) == -1 {
		return 0
	}
	*a1 = C.uint32_t(uintptr(memmap.PtrOff(0x5D4594, uintptr(531660+24*idx))))
	*a2 = C.uint32_t(uintptr(memmap.PtrOff(0x5D4594, uintptr(531670+24*idx))))
	return 1
}

// Slots of polygon angles (of 16 bytes, at 535844) and of polygons (of 140 bytes, at 552228) in
// the memory map: a slot is used if its word at 12 (or 84) is not 0, and the slot 0 is never used.
// Their globals are 1 + the last used slot.

//export nox_xxx_polygon_420CA0
func nox_xxx_polygon_420CA0() *C.char {
	// The first used slot of angles.
	n := uint32(C.nox_xxx_polygonNextAngle_587000_60356)
	if n <= 1 {
		return nil
	}
	v := uint32(1)
	for i := memmap.PtrOff(0x5D4594, 535872); ldU32(i, 0) == 0; i = unsafe.Add(i, 16) {
		v++
		if v >= n {
			return nil
		}
	}
	return (*C.char)(memmap.PtrOff(0x5D4594, uintptr(535844+16*v)))
}

//export nox_xxx_polygon_420CD0
func nox_xxx_polygon_420CD0(a1 *C.uint32_t) *C.char {
	// The next used slot of angles after the one with the index *a1.
	n := uint32(C.nox_xxx_polygonNextAngle_587000_60356)
	v := uint32(*a1) + 1
	if v >= n {
		return nil
	}
	for i := memmap.PtrOff(0x5D4594, uintptr(535856+16*v)); ldU32(i, 0) == 0; i = unsafe.Add(i, 16) {
		v++
		if v >= n {
			return nil
		}
	}
	return (*C.char)(memmap.PtrOff(0x5D4594, uintptr(535844+16*v)))
}

//export sub_420D10
func sub_420D10() C.int {
	// The index of the first free slot of angles, or a new one.
	n := uint32(C.nox_xxx_polygonNextAngle_587000_60356)
	if n > 1 {
		res := uint32(1)
		for i := memmap.PtrOff(0x5D4594, 535872); ldU32(i, 0) != 0; i = unsafe.Add(i, 16) {
			res++
			if res >= n {
				break
			}
		}
		if res < n {
			return C.int(res)
		}
	}
	C.nox_xxx_polygonNextAngle_587000_60356 = C.uint32_t(n + 1)
	return C.int(n)
}

//export sub_421010
func sub_421010() *C.char {
	// Frees all the slots of angles.
	p := memmap.PtrOff(0x5D4594, 535872)
	end := memmap.PtrOff(0x5D4594, 552240)
	for {
		stU32(p, 0, 0)
		p = unsafe.Add(p, 16)
		if int32(uintptr(p)) >= int32(uintptr(end)) {
			break
		}
	}
	C.nox_xxx_polygonNextAngle_587000_60356 = 1
	return (*C.char)(p)
}

//export sub_421040
func sub_421040(a1 C.int) {
	// Changes the point indexes of the polygon from the ones of the map file to the ones of the
	// remaps (of the list at dword_5d4594_588068).
	p := intPtr(a1)
	remaps := (*C.nox_polygon_point_remap_t)(intPtr(C.int(C.dword_5d4594_588068)))
	for i := 0; i < int(ldU16(p, 128)); i++ {
		if remaps == nil {
			continue
		}
		pt := unsafe.Add(ldPtr(p, 108), 4*i)
		ind := ldU32(pt, 0)
		for r := remaps; r != nil; r = r.next {
			if uint32(r.file_ind) == ind {
				stU32(pt, 0, uint32(r.ind))
				remaps = (*C.nox_polygon_point_remap_t)(intPtr(C.int(C.dword_5d4594_588068)))
				break
			}
		}
	}
}

//export nox_xxx_polygonGetNext_4210A0
func nox_xxx_polygonGetNext_4210A0() *C.char {
	// The first used slot of polygons.
	n := uint32(C.nox_xxx_polygonNextIdx_587000_60352)
	if n <= 1 {
		return nil
	}
	v := uint32(1)
	for i := memmap.PtrOff(0x5D4594, 552452); ldU32(i, 0) == 0; i = unsafe.Add(i, 140) {
		v++
		if v >= n {
			return nil
		}
	}
	return (*C.char)(memmap.PtrOff(0x5D4594, uintptr(552228+140*v)))
}

//export sub_4210E0
func sub_4210E0(a1 C.int) *C.char {
	// The next used slot of polygons after the polygon a1 (with its index at 80).
	n := uint32(C.nox_xxx_polygonNextIdx_587000_60352)
	v := ldU32(intPtr(a1), 80) + 1
	if v >= n {
		return nil
	}
	for i := memmap.PtrOff(0x5D4594, uintptr(552312+140*v)); ldU32(i, 0) == 0; i = unsafe.Add(i, 140) {
		v++
		if v >= n {
			return nil
		}
	}
	return (*C.char)(memmap.PtrOff(0x5D4594, uintptr(552228+140*v)))
}

//export sub_421130
func sub_421130() C.int {
	// The index of the first free slot of polygons, or a new one.
	n := uint32(C.nox_xxx_polygonNextIdx_587000_60352)
	if n > 1 {
		res := uint32(1)
		for i := memmap.PtrOff(0x5D4594, 552452); ldU32(i, 0) != 0; i = unsafe.Add(i, 140) {
			res++
			if res >= n {
				break
			}
		}
		if res < n {
			return C.int(res)
		}
	}
	C.nox_xxx_polygonNextIdx_587000_60352 = C.uint32_t(n + 1)
	return C.int(n)
}

//export nox_xxx_tileFreeTileOne_4221E0
func nox_xxx_tileFreeTileOne_4221E0(a1 unsafe.Pointer) C.int {
	stU32(a1, 16, uint32(C.dword_5d4594_588084))
	C.dword_5d4594_588084 = C.uint32_t(uintptr(a1))
	return C.int(uintptr(a1))
}

//export nox_xxx_getDefaultSoundSet_424350
func nox_xxx_getDefaultSoundSet_424350(a1 *C.char) **C.char {
	if a1 == nil || C.dword_5d4594_588120 == 0 {
		return nil
	}
	for v := (*C.nox_monster_soundset_t)(intPtr(C.int(C.dword_5d4594_588120))); v != nil; v = v.next {
		if cstrEq(unsafe.Pointer(v.name), unsafe.Pointer(a1)) {
			return (**C.char)(unsafe.Pointer(v))
		}
	}
	return nil
}

// Spell pairs: dword_587000_66116 ints at 0x587000+66000.

//export sub_424CB0
func sub_424CB0(a1 C.int) C.char {
	// The number of the spells (of the pairs) of the buffs of the unit.
	n := int32(C.dword_587000_66116)
	tbl := memmap.PtrOff(0x587000, 66000)
	var res int8
	for i := int32(0); i < n; i++ {
		if nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(intPtr(a1)), C.char(int8(ldU32(tbl, 4*int(i))))) != 0 {
			res++
		}
	}
	return C.char(res)
}

//export sub_424D00
func sub_424D00() C.int {
	if int32(C.dword_587000_66116) <= 0 {
		return -1
	}
	return C.int(memmap.Uint32(0x587000, 66000))
}

//export sub_424D20
func sub_424D20(a1 C.int) C.int {
	// The int after the first a1 (but the last) of the pairs.
	n := int32(C.dword_587000_66116)
	if n <= 0 {
		return -1
	}
	tbl := memmap.PtrOff(0x587000, 66000)
	v := int32(0)
	for int32(ldU32(tbl, 4*int(v))) != int32(a1) || v >= n-1 {
		v++
		if v >= n {
			return -1
		}
	}
	return C.int(ldU32(tbl, 4+4*int(v)))
}
