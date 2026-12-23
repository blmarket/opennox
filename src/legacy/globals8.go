package legacy

/*
#include <string.h>
#include "defs.h"
static char* nox_go_str_NONE() { return "NONE"; }
extern uint32_t dword_5d4594_1046952;
extern uint32_t nox_server_needInitNetCodeCache;
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern uint32_t dword_5d4594_1045460;
extern int nox_win_width;
extern int nox_win_height;
extern uint32_t nox_wol_servers_sorting_166704;
extern uint32_t dword_5d4594_825736;
extern uint32_t dword_5d4594_2516328;
extern void* nox_xxx_aClosewoodengat_587000_133480;
extern int nox_server_gameSettingsUpdated;
extern uint32_t dword_5d4594_2489436;
extern uint32_t dword_5d4594_3835356;
extern uint32_t dword_5d4594_1599576;
extern uint32_t dword_5d4594_1599596;
extern nox_tileDef_t nox_tile_defs_arr[176];
extern nox_render_data_t* nox_draw_curDrawData_3799572;
extern uint32_t dword_5d4594_1305748;
extern uint32_t dword_5d4594_2516348;
extern int ptr_5D4594_2650668_cap;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that use globals (windows, the spell bar, the cache of net codes, tiles and settings),
// ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_xxx_gameSetServername_40A440
func nox_xxx_gameSetServername_40A440(a1 *C.char) *C.char {
	name := memmap.PtrOff(0x5D4594, 1324)
	if a1 == nil {
		*(*uint8)(name) = 0
		C.nox_server_gameSettingsUpdated = 1
		return nil
	}
	var v2 [16]C.char
	C.strncpy(&v2[0], a1, 15)
	v2[15] = 0
	if C.nox_strcmpi((*C.char)(name), &v2[0]) == 0 {
		return nil
	}
	res := C.strncpy((*C.char)(name), &v2[0], 15)
	*memmap.PtrUint8(0x5D4594, 1339) = 0
	C.nox_server_gameSettingsUpdated = 1
	return res
}

//export nox_xxx_tileFreeTile_422200
func nox_xxx_tileFreeTile_422200(a1 C.int) C.int {
	// Frees the subtiles of the tile.
	t := (*C.nox_tile_t)(intPtr(a1))
	res := t.next
	for res != nil {
		next := res.next
		nox_xxx_tileFreeTileOne_4221E0(unsafe.Pointer(res))
		res = next
	}
	t.next = nil
	return C.int(uintptr(unsafe.Pointer(res)))
}

//export sub_445450
func sub_445450() *C.wchar2_t {
	// Sets the names of 3 entries (of 644 bytes) to the one at 0x5D4594+825740, and clears them.
	type entry445450 struct {
		Name [318]C.wchar2_t
		Val  uint32
		Flag uint8
		_    [3]byte
	}
	var res *C.wchar2_t
	entries := memmap.PtrT[[3]entry445450](0x5D4594, 823804)
	for i := range entries {
		res = C.nox_wcscpy(&entries[i].Name[0], (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 825740)))
		entries[i].Val = 0
		entries[i].Flag = 0
	}
	C.dword_5d4594_825736 = 0
	return res
}

//export sub_453080
func sub_453080(a1 C.char) C.int {
	bit := C.int(1) << (uint32(a1) & 31)
	if C.dword_5d4594_1045460 != 0 {
		return sub_453690(bit)
	}
	return sub_453660(bit)
}

//export sub_453660
func sub_453660(a1 C.int) C.int {
	// Whether the bits a1 (of one byte) are set in the bytes at 0x5D4594+1045452.
	v1, v2 := int32(a1), uintptr(0)
	if a1 > 0 {
		for {
			v3 := v1 >> 8
			if v3 > 0 {
				v1 = v3
			}
			v2++
			if v3 <= 0 {
				break
			}
		}
	}
	return C.int(bool2int(uint8(v1)&memmap.Uint8(0x5D4594, 1045451+v2) != 0))
}

//export sub_453690
func sub_453690(a1 C.int) C.int {
	return C.int(bool2int(uint32(a1)&memmap.Uint32(0x5D4594, 1045456) != 0))
}

//export sub_45D550
func sub_45D550(a1 *C.uint32_t) *C.uint32_t {
	if a1 == nil {
		return nil
	}
	s := unsafe.Slice((*C.uint)(unsafe.Pointer(a1)), 2)
	return (*C.uint32_t)(intPtr(nox_client_wndGetPosition_46AA60((*C.nox_window)(intPtr(C.int(C.dword_5d4594_1046952))), &s[0], &s[1])))
}

// The spell bar: 5 rows (of 40 bytes) of 5 spells (of 8 bytes), the current row (at 200), and the
// windows of the buttons (at 212).

//export nox_xxx_buttonSetImgMB_461320
func nox_xxx_buttonSetImgMB_461320(a1 C.int, a2 *C.uint32_t) {
	if a2 == nil || a1 < 0 || a1 >= 5 {
		return
	}
	s := unsafe.Slice((*C.uint)(unsafe.Pointer(a2)), 2)
	nox_client_wndGetPosition_46AA60((*C.nox_window)(u32Ptr((*quickBar)(C.nox_xxx_aClosewoodengat_587000_133480).Buttons[a1])), &s[0], &s[1])
}

//export sub_4612A0
func sub_4612A0() C.int {
	// The first free slot of the current row, or -1.
	type spellBar struct {
		Rows   [5][5][2]uint32
		CurRow uint8
	}
	sb := (*spellBar)(C.nox_xxx_aClosewoodengat_587000_133480)
	for res := C.int(0); res < 5; res++ {
		if sb.Rows[sb.CurRow][res][0] == 0 {
			return res
		}
	}
	return -1
}

//export nox_xxx_buttonHaveSpellInBarMB_4612D0
func nox_xxx_buttonHaveSpellInBarMB_4612D0(a1 C.int) C.int {
	b := C.nox_xxx_aClosewoodengat_587000_133480
	cur := int((*quickBar)(b).Selected)
	v1 := cur
	for {
		for v2 := 0; v2 < 5; v2++ {
			if C.int((*quickBar)(b).Rows[v1][v2].Spell) == a1 {
				return 1
			}
		}
		if v1++; v1 >= 5 {
			v1 = 0
		}
		if v1 == cur {
			return 0
		}
	}
}

//export sub_461400
func sub_461400() C.int {
	// Restores the spells of the bar from 0x5D4594+1047564.
	b := C.nox_xxx_aClosewoodengat_587000_133480
	var res int
	for i := 0; i < 40; i += 8 {
		res = i
		for v2 := 5; v2 > 0; v2-- {
			(*quickBar)(b).Rows[res/40][res%40/8].Spell = memmap.Uint32(0x5D4594, uintptr(1047564+res))
			(*quickBar)(b).Rows[res/40][res%40/8].Direction = memmap.Uint8(0x5D4594, uintptr(1047568+res))
			res += 40
		}
	}
	return C.int(res)
}

//export nox_client_wndGetPosition_46AA60
func nox_client_wndGetPosition_46AA60(win *C.nox_window, px, py *C.uint) C.int {
	if win == nil {
		return -2
	}
	*px = C.uint(win.off_x)
	*py = C.uint(win.off_y)
	for i := win.parent; i != nil; i = i.parent {
		*px += C.uint(i.off_x)
		*py += C.uint(i.off_y)
	}
	return 0
}

//export sub_48E530
func sub_48E530(a1, a2 C.int) C.int {
	// The area (of 3 by 3) of the screen of the point.
	w, h := C.nox_win_width, C.nox_win_height
	var v2 C.int
	if a1 >= w/3 {
		// The C code sets the low byte of (a1 >= 2*w/3) - 1 to its bits 0xE0: 0 or -32.
		v2 = 32
		if a1 >= 2*w/3 {
			v2 = 64
		}
	} else {
		v2 = 16
	}
	if a2 < h/3 {
		return v2 | 1
	}
	if a2 >= 2*h/3 {
		return v2 | 4
	}
	return v2 | 2
}

//export sub_49F860
func sub_49F860() C.int {
	// Restores the flag and the rectangles of the drawing data, saved by nox_xxx_wndDraw_49F7F0.
	if C.dword_5d4594_1305748 == 0 {
		return 0
	}
	d := C.nox_draw_curDrawData_3799572
	ld := func(off uintptr) C.int { return C.int(memmap.Uint32(0x5D4594, off)) }
	d.flag_0 = ld(1305772)
	d.clip.min_x, d.clip.min_y, d.clip.max_x, d.clip.max_y = ld(1305756), ld(1305760), ld(1305764), ld(1305768)
	d.rect2.min_x, d.rect2.min_y, d.rect2.max_x, d.rect2.max_y = ld(1305732), ld(1305736), ld(1305740), ld(1305744)
	C.dword_5d4594_1305748 = 0
	return ld(1305740)
}

//export nox_wol_servers_sortBtnHandler_4A0290
func nox_wol_servers_sortBtnHandler_4A0290(id C.int) {
	// Sorts by the column of the button, or reverses the sorting.
	if k := id - 10047; k >= 0 && k <= 4 {
		s := C.uint32_t(2 * k)
		C.nox_wol_servers_sorting_166704 = C.uint32_t(bool2int(C.nox_wol_servers_sorting_166704 == s)) + s
	}
}

//export nox_xxx_mapSwitchLevel_4D12E0_tileFree
func nox_xxx_mapSwitchLevel_4D12E0_tileFree() {
	n := int(C.ptr_5D4594_2650668_cap)
	rows := unsafe.Slice(C.ptr_5D4594_2650668, n)
	for j := 0; j < n; j++ {
		for k := 0; k < n; k++ {
			row := unsafe.Slice(rows[k], n)
			cell := &row[j]
			cell.field_0 = 0
			cell.field_1 = 255
			cell.field_6 = 255
			nox_xxx_tileFreeTile_422200(C.int(uintptr(unsafe.Pointer(&cell.field_1))))
			nox_xxx_tileFreeTile_422200(C.int(uintptr(unsafe.Pointer(&cell.field_6))))
		}
	}
}

// The cache of net codes: 16 entries (of an object, prev and next) in its free or used list.

type netCodeCacheEntry struct {
	value, next, prev uint32
}

// Addresses are 32-bit words because the legacy list routines read and
// write the links directly, including links into objArray itself.
var netCodeCache struct {
	firstFreeObject, lastFreeObject uint32
	objArray                        [16]netCodeCacheEntry
	firstUsedObject, lastUsedObject uint32
}

func netCodeCacheList(used bool) *C.uint32_t {
	if used {
		return (*C.uint32_t)(unsafe.Pointer(&netCodeCache.firstUsedObject))
	}
	return (*C.uint32_t)(unsafe.Pointer(&netCodeCache.firstFreeObject))
}

//export nox_server_netCodeCache_lookupObj_4ECD90
func nox_server_netCodeCache_lookupObj_4ECD90(a1 C.int) C.int {
	// The used object with the net code a1, moved first.
	if C.nox_server_needInitNetCodeCache != 0 {
		nox_server_netCodeCache_initArray_4ECE50()
	}
	v := intPtr(C.int(netCodeCache.firstUsedObject))
	if v == nil {
		return 0
	}
	for C.int(AsObjectP(*(*unsafe.Pointer)(v)).NetCode) != a1 {
		v = intPtr(C.int((*netCodeCacheEntry)(v).prev))
		if v == nil {
			return 0
		}
	}
	sub_4ECE10(netCodeCacheList(true), C.int(uintptr(v)))
	sub_4ECDE0(netCodeCacheList(true), C.int(uintptr(v)))
	return C.int(*(*uint32)(v))
}

//export nox_server_netCodeCache_initArray_4ECE50
func nox_server_netCodeCache_initArray_4ECE50() C.int {
	c := &netCodeCache
	c.firstUsedObject = 0
	c.lastUsedObject = 0
	c.firstFreeObject = 0
	c.lastFreeObject = 0
	var res C.int
	for i := range c.objArray {
		res = sub_4ECDE0(netCodeCacheList(false), C.int(uintptr(unsafe.Pointer(&c.objArray[i]))))
	}
	C.nox_server_needInitNetCodeCache = 0
	return res
}

//export nox_server_netCodeCache_addObj_4ECEA0
func nox_server_netCodeCache_addObj_4ECEA0(a1 C.int) C.int {
	// Adds the object first in the used list, in a free entry or in the last used one.
	if v := nox_server_netCodeCache_nextUnused_4ECEF0(); v != 0 {
		*(*uint32)(intPtr(v)) = uint32(a1)
		return sub_4ECDE0(netCodeCacheList(true), v)
	}
	last := C.int(netCodeCache.lastUsedObject)
	*(*uint32)(intPtr(last)) = uint32(a1)
	sub_4ECE10(netCodeCacheList(true), last)
	return sub_4ECDE0(netCodeCacheList(true), last)
}

//export sub_4ECFA0
func sub_4ECFA0(a1 *C.nox_object_t) C.int {
	// Frees the entry of the object.
	if C.nox_server_needInitNetCodeCache != 0 {
		return C.int(C.nox_server_needInitNetCodeCache)
	}
	v := intPtr(C.int(netCodeCache.firstUsedObject))
	if v == nil {
		return 0
	}
	for *(*unsafe.Pointer)(v) != unsafe.Pointer(a1) {
		v = intPtr(C.int((*netCodeCacheEntry)(v).prev))
		if v == nil {
			return C.int(uintptr(unsafe.Pointer(a1)))
		}
	}
	sub_4ECE10(netCodeCacheList(true), C.int(uintptr(v)))
	return sub_4ECDE0(netCodeCacheList(false), C.int(uintptr(v)))
}

//export sub_4ECFE0
func sub_4ECFE0() C.int {
	// Frees all the used entries.
	if C.nox_server_needInitNetCodeCache != 0 {
		return C.int(C.nox_server_needInitNetCodeCache)
	}
	var res C.int
	for v := intPtr(C.int(netCodeCache.firstUsedObject)); v != nil; {
		next := intPtr(C.int((*netCodeCacheEntry)(v).prev))
		sub_4ECE10(netCodeCacheList(true), C.int(uintptr(v)))
		res = sub_4ECDE0(netCodeCacheList(false), C.int(uintptr(v)))
		v = next
	}
	return res
}

//export nox_xxx_tileGetDefByName_51D4D0
func nox_xxx_tileGetDefByName_51D4D0(a1 *C.char) C.int {
	// Sets the current tile (at 0x973F18+35912) to the last one with the name a1.
	cur := memmap.PtrUint32(0x973F18, 35912)
	found := false
	for i := range C.nox_tile_defs_arr {
		if C.nox_strcmpi(&C.nox_tile_defs_arr[i].name[0], a1) == 0 {
			found = true
			*cur = uint32(i)
		}
	}
	if C.nox_strcmpi(a1, C.nox_go_str_NONE()) == 0 {
		*cur = 255
		return 1
	}
	if found {
		return 1
	}
	*cur = 0
	return 0
}

//export sub_5029A0
func sub_5029A0(a1 *C.char) C.int {
	// The index of the prefab with the name a1 (case insensitive).
	n := int32(C.dword_5d4594_1599596)
	if n <= 0 {
		return -1
	}
	for v1 := int32(0); ; v1++ {
		if C.nox_strcmpi(a1, &prefabEntries()[v1].name[0]) == 0 {
			return C.int(v1)
		}
		if v1+1 >= n {
			return -1
		}
	}
}

//export sub_544020
func sub_544020(a1 *C.char) C.int {
	C.dword_5d4594_2489436 = 0
	if C.nox_strcmpi(C.nox_go_str_NONE(), a1) == 0 {
		C.dword_5d4594_3835356 = 255
		return 1
	}
	return nox_xxx_tileCheckByte3_544070(sub_543FB0(a1))
}

//export nox_xxx_playerAwardSpellProtectionCRC_56FCE0
func nox_xxx_playerAwardSpellProtectionCRC_56FCE0(a1, a2, a3 C.int) C.int {
	if a1 < 657757279 {
		return a1
	}
	p := sub_56F590(a1)
	if p == nil {
		nullsub_31(1)
		return a1
	}
	C.dword_5d4594_2516328 ^= p.value
	res := C.dword_5d4594_2516348 ^ (C.dword_5d4594_2516348 ^ p.value | C.uint32_t(sub_56FCB0(a2, a3)))
	p.value = res
	C.dword_5d4594_2516328 ^= res
	return C.int(res)
}
