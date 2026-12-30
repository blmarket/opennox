package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions that use globals (windows, the spell bar, the cache of net codes, tiles and settings),
// ported to Go. They keep their C names and signatures, for the C code that calls them.

func nox_xxx_gameSetServername_40A440(a1 *int8) *int8 {
	name := memmap.PtrOff(0x5D4594, 1324)
	if a1 == nil {
		*(*uint8)(name) = 0
		nox_server_gameSettingsUpdated = 1
		return nil
	}
	var v2 [16]int8
	cStrncpy(&v2[0], a1, 15)
	v2[15] = 0
	if nox_strcmpi((*int8)(name), &v2[0]) == 0 {
		return nil
	}
	res := cStrncpy((*int8)(name), &v2[0], 15)
	*memmap.PtrUint8(0x5D4594, 1339) = 0
	nox_server_gameSettingsUpdated = 1
	return res
}

func sub_445450() *uint16 {
	// Sets the names of 3 entries (of 644 bytes) to the one at 0x5D4594+825740, and clears them.
	type entry445450 struct {
		Name [318]uint16
		Val  uint32
		Flag uint8
		_    [3]byte
	}
	var res *uint16
	entries := memmap.PtrT[[3]entry445450](0x5D4594, 823804)
	for i := range entries {
		res = nox_wcscpy(&entries[i].Name[0], (*uint16)(memmap.PtrOff(0x5D4594, 825740)))
		entries[i].Val = 0
		entries[i].Flag = 0
	}
	dword_5d4594_825736 = 0
	return res
}

func sub_453080(a1 int8) int32 {
	bit := int32(1) << (uint32(a1) & 31)
	if dword_5d4594_1045460 != 0 {
		return sub_453690(bit)
	}
	return sub_453660(bit)
}

func sub_453660(a1 int32) int32 {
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
	return bool2Cint(uint8(v1)&memmap.Uint8(0x5D4594, 1045451+v2) != 0)
}

func sub_453690(a1 int32) int32 {
	return bool2Cint(uint32(a1)&memmap.Uint32(0x5D4594, 1045456) != 0)
}

func sub_45D550(a1 *uint32) *uint32 {
	if a1 == nil {
		return nil
	}
	s := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 2)
	return (*uint32)(intPtr(nox_client_wndGetPosition_46AA60((*nox_window)(intPtr(int32(dword_5d4594_1046952))), &s[0], &s[1])))
}

// The spell bar: 5 rows (of 40 bytes) of 5 spells (of 8 bytes), the current row (at 200), and the
// windows of the buttons (at 212).

func nox_xxx_buttonSetImgMB_461320(a1 int32, a2 *uint32) {
	if a2 == nil || a1 < 0 || a1 >= 5 {
		return
	}
	s := unsafe.Slice((*uint32)(unsafe.Pointer(a2)), 2)
	nox_client_wndGetPosition_46AA60((*nox_window)(u32Ptr((*quickBar)(nox_xxx_aClosewoodengat_587000_133480).Buttons[a1])), &s[0], &s[1])
}

func sub_4612A0() int32 {
	// The first free slot of the current row, or -1.
	type spellBar struct {
		Rows   [5][5][2]uint32
		CurRow uint8
	}
	sb := (*spellBar)(nox_xxx_aClosewoodengat_587000_133480)
	for res := int32(0); res < 5; res++ {
		if sb.Rows[sb.CurRow][res][0] == 0 {
			return res
		}
	}
	return -1
}

func nox_xxx_buttonHaveSpellInBarMB_4612D0(a1 int32) int32 {
	b := nox_xxx_aClosewoodengat_587000_133480
	cur := int((*quickBar)(b).Selected)
	v1 := cur
	for {
		for v2 := 0; v2 < 5; v2++ {
			if int32((*quickBar)(b).Rows[v1][v2].Spell) == a1 {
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

func sub_461400() int32 {
	// Restores the spells of the bar from 0x5D4594+1047564.
	b := nox_xxx_aClosewoodengat_587000_133480
	var res int
	for i := 0; i < 40; i += 8 {
		res = i
		for v2 := 5; v2 > 0; v2-- {
			(*quickBar)(b).Rows[res/40][res%40/8].Spell = memmap.Uint32(0x5D4594, uintptr(1047564+res))
			(*quickBar)(b).Rows[res/40][res%40/8].Direction = memmap.Uint8(0x5D4594, uintptr(1047568+res))
			res += 40
		}
	}
	return int32(res)
}

func nox_client_wndGetPosition_46AA60(win *nox_window, px, py *uint32) int32 {
	if win == nil {
		return -2
	}
	*px = uint32(win.off_x)
	*py = uint32(win.off_y)
	for i := win.parent; i != nil; i = i.parent {
		*px += uint32(i.off_x)
		*py += uint32(i.off_y)
	}
	return 0
}

func sub_48E530(a1, a2 int32) int32 {
	// The area (of 3 by 3) of the screen of the point.
	w, h := nox_win_width, nox_win_height
	var v2 int32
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

func sub_49F860() int32 {
	// Restores the flag and the rectangles of the drawing data, saved by nox_xxx_wndDraw_49F7F0.
	if dword_5d4594_1305748 == 0 {
		return 0
	}
	d := nox_draw_curDrawData_3799572
	ld := func(off uintptr) int32 { return int32(memmap.Uint32(0x5D4594, off)) }
	d.flag_0 = ld(1305772)
	d.clip.min_x, d.clip.min_y, d.clip.max_x, d.clip.max_y = ld(1305756), ld(1305760), ld(1305764), ld(1305768)
	d.rect2.min_x, d.rect2.min_y, d.rect2.max_x, d.rect2.max_y = ld(1305732), ld(1305736), ld(1305740), ld(1305744)
	dword_5d4594_1305748 = 0
	return ld(1305740)
}

func nox_wol_servers_sortBtnHandler_4A0290(id int32) {
	// Sorts by the column of the button, or reverses the sorting.
	if k := id - 10047; k >= 0 && k <= 4 {
		s := uint32(2 * k)
		nox_wol_servers_sorting_166704 = uint32(bool2int(nox_wol_servers_sorting_166704 == s)) + s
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

func netCodeCacheList(used bool) *uint32 {
	if used {
		return (*uint32)(unsafe.Pointer(&netCodeCache.firstUsedObject))
	}
	return (*uint32)(unsafe.Pointer(&netCodeCache.firstFreeObject))
}

func nox_server_netCodeCache_lookupObj_4ECD90(a1 int32) int32 {
	// The used object with the net code a1, moved first.
	if nox_server_needInitNetCodeCache != 0 {
		nox_server_netCodeCache_initArray_4ECE50()
	}
	v := intPtr(int32(netCodeCache.firstUsedObject))
	if v == nil {
		return 0
	}
	for int32(AsObjectP(*(*unsafe.Pointer)(v)).NetCode) != a1 {
		v = intPtr(int32((*netCodeCacheEntry)(v).prev))
		if v == nil {
			return 0
		}
	}
	sub_4ECE10((*legacyChain)(unsafe.Pointer(netCodeCacheList(true))), int32(uintptr(v)))
	sub_4ECDE0((*legacyChain)(unsafe.Pointer(netCodeCacheList(true))), int32(uintptr(v)))
	return int32(*(*uint32)(v))
}

func nox_server_netCodeCache_initArray_4ECE50() int32 {
	c := &netCodeCache
	c.firstUsedObject = 0
	c.lastUsedObject = 0
	c.firstFreeObject = 0
	c.lastFreeObject = 0
	var res int32
	for i := range c.objArray {
		res = sub_4ECDE0((*legacyChain)(unsafe.Pointer(netCodeCacheList(false))), int32(uintptr(unsafe.Pointer(&c.objArray[i]))))
	}
	nox_server_needInitNetCodeCache = 0
	return res
}

func nox_server_netCodeCache_addObj_4ECEA0(a1 int32) int32 {
	// Adds the object first in the used list, in a free entry or in the last used one.
	if v := nox_server_netCodeCache_nextUnused_4ECEF0(); v != 0 {
		*(*uint32)(intPtr(v)) = uint32(a1)
		return sub_4ECDE0((*legacyChain)(unsafe.Pointer(netCodeCacheList(true))), v)
	}
	last := int32(netCodeCache.lastUsedObject)
	*(*uint32)(intPtr(last)) = uint32(a1)
	sub_4ECE10((*legacyChain)(unsafe.Pointer(netCodeCacheList(true))), last)
	return sub_4ECDE0((*legacyChain)(unsafe.Pointer(netCodeCacheList(true))), last)
}

func sub_4ECFA0(a1 *nox_object_t) int32 {
	// Frees the entry of the object.
	if nox_server_needInitNetCodeCache != 0 {
		return int32(nox_server_needInitNetCodeCache)
	}
	v := intPtr(int32(netCodeCache.firstUsedObject))
	if v == nil {
		return 0
	}
	for *(*unsafe.Pointer)(v) != unsafe.Pointer(a1) {
		v = intPtr(int32((*netCodeCacheEntry)(v).prev))
		if v == nil {
			return int32(uintptr(unsafe.Pointer(a1)))
		}
	}
	sub_4ECE10((*legacyChain)(unsafe.Pointer(netCodeCacheList(true))), int32(uintptr(v)))
	return sub_4ECDE0((*legacyChain)(unsafe.Pointer(netCodeCacheList(false))), int32(uintptr(v)))
}

func sub_4ECFE0() int32 {
	// Frees all the used entries.
	if nox_server_needInitNetCodeCache != 0 {
		return int32(nox_server_needInitNetCodeCache)
	}
	var res int32
	for v := intPtr(int32(netCodeCache.firstUsedObject)); v != nil; {
		next := intPtr(int32((*netCodeCacheEntry)(v).prev))
		sub_4ECE10((*legacyChain)(unsafe.Pointer(netCodeCacheList(true))), int32(uintptr(v)))
		res = sub_4ECDE0((*legacyChain)(unsafe.Pointer(netCodeCacheList(false))), int32(uintptr(v)))
		v = next
	}
	return res
}

func nox_xxx_tileGetDefByName_51D4D0(a1 *int8) int32 {
	// Sets the current tile (at 0x973F18+35912) to the last one with the name a1.
	cur := memmap.PtrUint32(0x973F18, 35912)
	found := false
	for i := range nox_tile_defs_arr {
		if nox_strcmpi(&nox_tile_defs_arr[i].name[0], a1) == 0 {
			found = true
			*cur = uint32(i)
		}
	}
	if nox_strcmpi(a1, internCStr("NONE")) == 0 {
		*cur = 255
		return 1
	}
	if found {
		return 1
	}
	*cur = 0
	return 0
}

func sub_544020(a1 *int8) int32 {
	dword_5d4594_2489436 = 0
	if nox_strcmpi(internCStr("NONE"), a1) == 0 {
		dword_5d4594_3835356 = 255
		return 1
	}
	return nox_xxx_tileCheckByte3_544070(sub_543FB0(a1))
}

func nox_xxx_playerAwardSpellProtectionCRC_56FCE0(a1, a2, a3 int32) int32 {
	if a1 < 657757279 {
		return a1
	}
	p := sub_56F590(a1)
	if p == nil {
		nullsub_31(1)
		return a1
	}
	dword_5d4594_2516328 ^= p.value
	res := dword_5d4594_2516348 ^ (dword_5d4594_2516348 ^ p.value | uint32(sub_56FCB0(a2, a3)))
	p.value = res
	dword_5d4594_2516328 ^= res
	return int32(res)
}
