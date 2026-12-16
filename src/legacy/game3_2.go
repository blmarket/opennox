package legacy

/*
#include "defs.h"
static void nox_call_defendEffect_go(void (*fnc)(int, uint32_t*, int, int, int, int2*), int a1, uint32_t* a2, int a3, int a4, int a5, int2* a6) { fnc(a1, a2, a3, a4, a5, a6); }
*/
import "C"
import "unsafe"

// Functions of GAME3_2.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// cstrchr is strchr of C.
func cstrchr(s unsafe.Pointer, c byte) unsafe.Pointer {
	for ; ; s = unsafe.Add(s, 1) {
		b := *(*byte)(s)
		if b == c {
			return s
		}
		if b == 0 {
			return nil
		}
	}
}

// cstrEq is whether the C strings are equal.
func cstrEq(a, b unsafe.Pointer) bool {
	for i := 0; ; i++ {
		c := ldU8(a, i)
		if c != ldU8(b, i) {
			return false
		}
		if c == 0 {
			return true
		}
	}
}

// cstrlen is strlen of C.
func cstrlen(s unsafe.Pointer) int {
	n := 0
	for ldU8(s, n) != 0 {
		n++
	}
	return n
}

//export sub_4CE340
func sub_4CE340(a1, a2 C.int) C.int {
	p := intPtr(a2)
	stU16(p, 104, ldU16(p, 104)+uint16(ldU8(p, 432)))
	return 1
}

//export sub_4D0CC0
func sub_4D0CC0(a1 *C.char) {
	// Cuts the line at the end of line.
	if a1 == nil {
		return
	}
	s := unsafe.Pointer(a1)
	if p := cstrchr(s, '\r'); p != nil {
		*(*byte)(p) = 0
	}
	if p := cstrchr(s, '\n'); p != nil {
		*(*byte)(p) = 0
	}
}

//export sub_4D3C80
func sub_4D3C80(a1 *C.uint32_t) *C.uint32_t {
	// Sorts the 4 points by their extremes. As in C, a comparison of a field (uint32_t) with a
	// local (int) is unsigned, and of two locals is signed.
	a := (*mapCorners)(unsafe.Pointer(a1))
	v2 := int32(a[1].Y)
	v10, v3, v11 := a[0].X, int32(a[0].Y), a[0].Y
	if v2 < v3 {
		v3, v10, v11 = int32(a[1].Y), a[1].X, a[1].Y
	}
	if a[2].Y < uint32(v3) {
		v10, v3, v11 = a[2].X, int32(a[2].Y), a[2].Y
	}
	if a[3].Y < uint32(v3) {
		v10, v11 = a[3].X, a[3].Y
	}
	v4, v12 := int32(a[1].X), a[1].Y
	if a[0].X < uint32(v4) {
		v4, v12 = int32(a[0].X), a[0].Y
	}
	if a[2].X < uint32(v4) {
		v4, v12 = int32(a[2].X), a[2].Y
	}
	v5 := int32(a[3].X)
	if v5 < v4 {
		v4, v12 = int32(a[3].X), a[3].Y
	}
	v6, v7 := int32(a[2].X), a[2].Y
	if a[0].X > uint32(v6) {
		v6, v7 = int32(a[0].X), a[0].Y
	}
	if a[1].X > uint32(v6) {
		v7, v6 = a[1].Y, int32(a[1].X)
	}
	if v5 > v6 {
		v6, v7 = int32(a[3].X), a[3].Y
	}
	v8, v9 := int32(a[3].Y), a[3].X
	if a[0].Y > uint32(v8) {
		v9, v8 = a[0].X, int32(a[0].Y)
	}
	if v2 > v8 {
		v9, v8 = a[1].X, int32(a[1].Y)
	}
	if a[2].Y > uint32(v8) {
		v9, v8 = a[2].X, int32(a[2].Y)
	}
	a[3].X = v9
	a[0].X = v10
	a[1].X = uint32(v4)
	a[3].Y = uint32(v8)
	a[0].Y = v11
	a[2].X = uint32(v6)
	a[2].Y = v7
	a[1].Y = v12
	return a1
}

//export sub_4D3FF0
func sub_4D3FF0(a1 C.int) C.int {
	switch a1 {
	case 0:
		return 3
	case 1:
		return 0
	case 2:
		return 1
	case 3:
		return 6
	case 5:
		return 2
	case 6:
		return 7
	case 7:
		return 8
	case 8:
		return 5
	}
	return -1
}

// playerStat counts a stat of the player of the unit (not for units with the flag 0x20): it adds 1
// to the counters at offs, sets the flag at 4692, and returns the player.
func playerStat(a1 C.int, flag uint32, offs ...int) C.int {
	p := intPtr(a1)
	if ldU8(p, 16)&0x20 == 0x20 {
		return a1
	}
	ud := ldPtr(p, 748)
	for _, off := range offs {
		pl := ldPtr(ud, 276)
		stU32(pl, off, ldU32(pl, off)+1)
	}
	pl := ldPtr(ud, 276)
	stU32(pl, 4692, ldU32(pl, 4692)|flag)
	return C.int(uintptr(pl))
}

//export sub_4D60E0
func sub_4D60E0(a1 C.int) *C.uint32_t {
	p := intPtr(a1)
	if ldU8(p, 16)&0x20 == 0x20 {
		return (*C.uint32_t)(p)
	}
	ud := ldPtr(p, 748)
	pl := ldPtr(ud, 276)
	if ldU32(pl, 4792) == 1 {
		stU32(pl, 4652, ldU32(pl, 4652)+1)
		pl = ldPtr(ud, 276)
		stU32(pl, 4692, ldU32(pl, 4692)|1)
	}
	return (*C.uint32_t)(pl)
}

//export sub_4D6130
func sub_4D6130(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return playerStat(a1, 2, 4660)
}

//export sub_4D6170
func sub_4D6170(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return playerStat(a1, 4, 4664)
}

//export sub_4D61B0
func sub_4D61B0(a1 C.int) {
	if a1 != 0 {
		playerStat(a1, 8, 4668)
	}
}

//export sub_4D61F0
func sub_4D61F0(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return playerStat(a1, 0x10, 4672, 4676)
}

//export nox_xxx_changeScore_4D8E90
func nox_xxx_changeScore_4D8E90(a1, a2 C.int) C.int {
	p := intPtr(a1)
	if ldU8(p, 8)&4 == 0 {
		return a1
	}
	pl := ldPtr(ldPtr(p, 748), 276)
	stU32(pl, 2136, ldU32(pl, 2136)+uint32(a2))
	return C.int(uintptr(pl))
}

//export nox_xxx_playerSubLessons_4D8EC0
func nox_xxx_playerSubLessons_4D8EC0(a1, a2 C.int) C.int {
	p := intPtr(a1)
	if ldU8(p, 8)&4 == 0 {
		return a1
	}
	pl := ldPtr(ldPtr(p, 748), 276)
	stU32(pl, 2136, ldU32(pl, 2136)-uint32(a2))
	return C.int(uintptr(pl))
}

//export sub_4DA5C0
func sub_4DA5C0(a1 C.int, a2 *C.char) C.int {
	// The object or the first of its inventory with the name.
	p := intPtr(a1)
	if name := ldPtr(p, 0); name != nil && cstrEq(name, unsafe.Pointer(a2)) {
		return a1
	}
	for it := ldPtr(p, 504); it != nil; it = ldPtr(it, 496) {
		if name := ldPtr(it, 0); name != nil && cstrEq(name, unsafe.Pointer(a2)) {
			return C.int(uintptr(it))
		}
	}
	return 0
}

// nameAfterColon is the name past its first colon, if any.
func nameAfterColon(name unsafe.Pointer) unsafe.Pointer {
	if c := cstrchr(name, ':'); c != nil {
		return unsafe.Add(c, 1)
	}
	return name
}

//export sub_4DA660
func sub_4DA660(a1 C.int, a2 *C.char) C.int {
	// As sub_4DA5C0, with the names past their colon.
	p := intPtr(a1)
	if name := ldPtr(p, 0); name != nil && cstrEq(nameAfterColon(name), unsafe.Pointer(a2)) {
		return a1
	}
	for it := ldPtr(p, 504); it != nil; it = ldPtr(it, 496) {
		if name := ldPtr(it, 0); name != nil && cstrEq(nameAfterColon(name), unsafe.Pointer(a2)) {
			return C.int(uintptr(it))
		}
	}
	return 0
}

//export nox_xxx_netNewPlayerMakePacket_4DDA90
func nox_xxx_netNewPlayerMakePacket_4DDA90(buf *C.uchar, pl *C.nox_playerInfo) {
	b := unsafe.Pointer(buf)
	*(*byte)(b) = 45 // MSG_NEW_PLAYER
	stU16(b, 1, uint16(pl.netCode))
	stU16(b, 100, uint16(pl.lessons))
	stU16(b, 102, uint16(pl.field_2140))
	stU32(b, 104, uint32(pl.field_0))
	stU32(b, 108, uint32(pl.field_4))
	*(*byte)(unsafe.Add(b, 116)) = byte(pl.field_2152)
	*(*byte)(unsafe.Add(b, 117)) = byte(pl.field_2156)
	*(*byte)(unsafe.Add(b, 118)) = byte(bool2int(pl.field_3676 == 3))
	stU32(b, 112, uint32(pl.field_3680)&0x423)
	name := unsafe.Pointer(&pl.field_2096[0])
	copy(unsafe.Slice((*byte)(unsafe.Add(b, 119)), cstrlen(name)+1), unsafe.Slice((*byte)(name), cstrlen(name)+1))
	// The info, at 2185: cgo has no field for it, as it is not aligned.
	copy(unsafe.Slice((*byte)(unsafe.Add(b, 3)), 97), unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(pl), 2185)), 97))
}

//export nox_xxx_inversionEffect_4E03D0
func nox_xxx_inversionEffect_4E03D0(a1, a2, a3, a4, a5 C.int, a6 *C.int) C.int {
	*a6 = C.int(bool2int(ldU32(intPtr(a1), 96) >= 1))
	return *a6
}

//export nox_xxx_gripEffect_4E0480
func nox_xxx_gripEffect_4E0480(a1, a2, a3, a4, a5 C.int, a6 *C.int) C.int {
	*a6 = C.int(bool2int(ldU32(intPtr(a1), 96) < 1))
	return *a6
}

//export sub_4E1400
func sub_4E1400(a1 C.int, a2 *C.uint32_t) C.int {
	if a2 == nil {
		v2 := ldU32(intPtr(a1), 8)
		if v2&4 != 0 {
			return 1
		}
		return C.int(bool2int(v2&2 != 0 && ldU8(intPtr(a1), 12)&0x10 != 0))
	}
	p := unsafe.Pointer(a2)
	v4 := ldU32(p, 8)
	if v4&0x1000 != 0 {
		if ldU32(p, 12)&0x47F0000 == 0 {
			return 1
		}
		if ldU8(ldPtr(p, 736), 96)&2 != 0 {
			return 1
		}
	} else if v4&0x1000000 != 0 && ldU32(p, 12)&0x47F00FE == 0 {
		return 1
	}
	return C.int((uint8(v4) >> 1) & 1)
}

//export sub_4E1470
func sub_4E1470(a1 C.int) C.int {
	p := intPtr(a1)
	return C.int(bool2int(p != nil && ldU32(p, 8)&0x1000000 != 0 && ldU32(p, 12)&0x4000 != 0))
}

//export sub_4E14A0
func sub_4E14A0() C.int { return 0 }

//export nox_xxx_itemApplyDefendEffect2_4E1320
func nox_xxx_itemApplyDefendEffect2_4E1320(a1, a2, a3 C.int, a4 *C.int, a5 C.int) C.int {
	// Calls the defend effects of the 2 modifiers (at 8 of the init data) of the items with the
	// flag 0x100 of the unit a1, which change the damage at a4.
	res := a1
	for it := ldPtr(intPtr(a1), 504); it != nil; it = ldPtr(it, 496) {
		res = C.int(ldU32(it, 16))
		if res&0x100 == 0 {
			continue
		}
		mods := ldPtr(it, 692)
		for k := 0; k < 2; k++ {
			m := ldPtr(mods, 8+4*k)
			if m == nil {
				continue
			}
			if fnc := ldPtr(m, 76); fnc != nil {
				v := C.int2{field_0: *a4, field_4: a5}
				C.nox_call_defendEffect_go((*[0]byte)(fnc), C.int(uintptr(m)), (*C.uint32_t)(it), a1, a3, a2, &v)
				*a4 = v.field_0
			}
		}
		res = 0
	}
	return res
}
