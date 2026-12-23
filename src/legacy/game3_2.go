package legacy

/*
#include "defs.h"
static void nox_call_defendEffect_go(void (*fnc)(int, uint32_t*, int, int, int, int2*), int a1, uint32_t* a2, int a3, int a4, int a5, int2* a6) { fnc(a1, a2, a3, a4, a5, a6); }
*/
import "C"
import (
	"bytes"
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions of GAME3_2.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// cstrchr is strchr of C.
func cstrchr(s unsafe.Pointer, c byte) unsafe.Pointer {
	b := unsafe.Slice((*byte)(s), alloc.StrLen((*byte)(s))+1)
	if i := bytes.IndexByte(b, c); i >= 0 {
		return unsafe.Pointer(&b[i])
	}
	return nil
}

// cstrEq is whether the C strings are equal.
func cstrEq(a, b unsafe.Pointer) bool { return cStrcmp((*C.char)(a), (*C.char)(b)) == 0 }

// cstrlen is strlen of C.
func cstrlen(s unsafe.Pointer) int { return alloc.StrLen((*byte)(s)) }

//export sub_4CE340
func sub_4CE340(a1, a2 C.int) C.int {
	type accRec struct {
		_     [104]byte
		Sum   uint16
		_     [326]byte
		Delta uint8
	}
	p := (*accRec)(intPtr(a2))
	p.Sum += uint16(p.Delta)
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

// Each quest event increments its counters and marks them for reporting.
func playerStat(a1 C.int, flag uint32) C.int {
	obj := AsObjectP(intPtr(a1))
	if obj.ObjFlags&0x20 != 0 {
		return a1
	}
	pl := asPlayerUpdate(obj.UpdateData).Player
	switch flag {
	case 2:
		pl.Field4660++
	case 4:
		pl.Field4664++
	case 8:
		pl.Field4668++
	case 0x10:
		pl.Field4672++
		pl.Field4676++
	}
	pl.Field4692 |= flag
	return C.int(uintptr(unsafe.Pointer(pl)))
}

//export sub_4D60E0
func sub_4D60E0(a1 C.int) *C.uint32_t {
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjFlags)&0x20 == 0x20 {
		return (*C.uint32_t)(p)
	}
	ud := AsObjectP(p).UpdateData
	pl := asPlayerUpdate(ud).Player
	if pl.Field4792 == 1 {
		pl.Field4652++
		pl.Field4692 |= 1
	}
	return (*C.uint32_t)(unsafe.Pointer(pl))
}

//export sub_4D6130
func sub_4D6130(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return playerStat(a1, 2)
}

//export sub_4D6170
func sub_4D6170(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return playerStat(a1, 4)
}

//export sub_4D61B0
func sub_4D61B0(a1 C.int) {
	if a1 != 0 {
		playerStat(a1, 8)
	}
}

//export sub_4D61F0
func sub_4D61F0(a1 C.int) C.int {
	if a1 == 0 {
		return 0
	}
	return playerStat(a1, 0x10)
}

//export nox_xxx_changeScore_4D8E90
func nox_xxx_changeScore_4D8E90(a1, a2 C.int) C.int {
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return a1
	}
	pl := unsafe.Pointer(asPlayerUpdate(AsObjectP(p).UpdateData).Player)
	AsPlayerP(pl).Lessons = int32(uint32(AsPlayerP(pl).Lessons) + uint32(a2))
	return C.int(uintptr(pl))
}

//export nox_xxx_playerSubLessons_4D8EC0
func nox_xxx_playerSubLessons_4D8EC0(a1, a2 C.int) C.int {
	p := intPtr(a1)
	if uint8(AsObjectP(p).ObjClass)&4 == 0 {
		return a1
	}
	pl := unsafe.Pointer(asPlayerUpdate(AsObjectP(p).UpdateData).Player)
	AsPlayerP(pl).Lessons = int32(uint32(AsPlayerP(pl).Lessons) - uint32(a2))
	return C.int(uintptr(pl))
}

//export sub_4DA5C0
func sub_4DA5C0(a1 C.int, a2 *C.char) C.int {
	// The object or the first of its inventory with the name.
	p := intPtr(a1)
	if name := AsObjectP(p).IDPtr; name != nil && cstrEq(name, unsafe.Pointer(a2)) {
		return a1
	}
	for it := unsafe.Pointer(AsObjectP(p).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
		if name := AsObjectP(it).IDPtr; name != nil && cstrEq(name, unsafe.Pointer(a2)) {
			return C.int(uintptr(it))
		}
	}
	return 0
}

// nameAfterColon is the name past its first colon, if any.
func nameAfterColon(name unsafe.Pointer) unsafe.Pointer {
	if c := cstrchr(name, ':'); c != nil {
		return unsafe.Pointer(&unsafe.Slice((*byte)(c), 2)[1])
	}
	return name
}

//export sub_4DA660
func sub_4DA660(a1 C.int, a2 *C.char) C.int {
	// As sub_4DA5C0, with the names past their colon.
	p := intPtr(a1)
	if name := AsObjectP(p).IDPtr; name != nil && cstrEq(nameAfterColon(name), unsafe.Pointer(a2)) {
		return a1
	}
	for it := unsafe.Pointer(AsObjectP(p).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
		if name := AsObjectP(it).IDPtr; name != nil && cstrEq(nameAfterColon(name), unsafe.Pointer(a2)) {
			return C.int(uintptr(it))
		}
	}
	return 0
}

//export nox_xxx_netNewPlayerMakePacket_4DDA90
func nox_xxx_netNewPlayerMakePacket_4DDA90(buf *C.uchar, pl *C.nox_playerInfo) {
	type newPlayerPacket struct {
		Opcode    byte
		NetCode   [2]byte
		Info      [97]byte
		Lessons   uint16
		Field2140 uint16
		Field0    uint32
		Field4    uint32
		Field3680 uint32
		Field2152 byte
		Field2156 byte
		IsGhost   byte
		Name      [137]byte
	}
	pkt := (*newPlayerPacket)(unsafe.Pointer(buf))
	pkt.Opcode = 45 // MSG_NEW_PLAYER
	binary.LittleEndian.PutUint16(pkt.NetCode[:], uint16(pl.netCode))
	pkt.Lessons = uint16(pl.lessons)
	pkt.Field2140 = uint16(pl.field_2140)
	pkt.Field0 = uint32(pl.field_0)
	pkt.Field4 = uint32(pl.field_4)
	pkt.Field2152 = byte(pl.field_2152)
	pkt.Field2156 = byte(pl.field_2156)
	pkt.IsGhost = byte(bool2int(pl.field_3676 == 3))
	pkt.Field3680 = uint32(pl.field_3680) & 0x423
	name := unsafe.Pointer(&pl.field_2096[0])
	copy(pkt.Name[:], unsafe.Slice((*byte)(name), cstrlen(name)+1))
	// The info, at 2185: cgo has no field for it, as it is not aligned.
	copy(pkt.Info[:], unsafe.Slice((*byte)(unsafe.Pointer(AsPlayerP(unsafe.Pointer(pl)).Info())), len(pkt.Info)))
}

type spellEffectArg struct {
	_       [96]byte
	Charges uint32
}

//export nox_xxx_inversionEffect_4E03D0
func nox_xxx_inversionEffect_4E03D0(a1, a2, a3, a4, a5 C.int, a6 *C.int) C.int {
	*a6 = C.int(bool2int((*spellEffectArg)(intPtr(a1)).Charges >= 1))
	return *a6
}

//export nox_xxx_gripEffect_4E0480
func nox_xxx_gripEffect_4E0480(a1, a2, a3, a4, a5 C.int, a6 *C.int) C.int {
	*a6 = C.int(bool2int((*spellEffectArg)(intPtr(a1)).Charges < 1))
	return *a6
}

//export sub_4E1400
func sub_4E1400(a1 C.int, a2 *C.uint32_t) C.int {
	if a2 == nil {
		obj1 := AsObjectP(intPtr(a1))
		v2 := uint32(obj1.ObjClass)
		if v2&4 != 0 {
			return 1
		}
		return C.int(bool2int(v2&2 != 0 && byte(obj1.ObjSubClass)&0x10 != 0))
	}
	obj2 := AsObjectP(unsafe.Pointer(a2))
	v4 := uint32(obj2.ObjClass)
	if v4&0x1000 != 0 {
		if uint32(obj2.ObjSubClass)&0x47F0000 == 0 {
			return 1
		}
		type staffFlagsUse struct {
			_     [96]byte
			Flags uint8
		}
		if (*staffFlagsUse)(obj2.UseData.Ptr).Flags&2 != 0 {
			return 1
		}
	} else if v4&0x1000000 != 0 && uint32(obj2.ObjSubClass)&0x47F00FE == 0 {
		return 1
	}
	return C.int((uint8(v4) >> 1) & 1)
}

//export sub_4E1470
func sub_4E1470(a1 C.int) C.int {
	p := intPtr(a1)
	if p == nil {
		return 0
	}
	obj := AsObjectP(p)
	return C.int(bool2int(uint32(obj.ObjClass)&0x1000000 != 0 && uint32(obj.ObjSubClass)&0x4000 != 0))
}

//export sub_4E14A0
func sub_4E14A0() C.int { return 0 }

//export nox_xxx_itemApplyDefendEffect2_4E1320
func nox_xxx_itemApplyDefendEffect2_4E1320(a1, a2, a3 C.int, a4 *C.int, a5 C.int) C.int {
	// Calls the defend effects of the 2 modifiers (at 8 of the init data) of the items with the
	// flag 0x100 of the unit a1, which change the damage at a4.
	type itemModInit struct {
		_    [8]byte
		Mods [2]unsafe.Pointer
	}
	type modDefendEff struct {
		_        [76]byte
		DefendFn unsafe.Pointer
	}
	res := a1
	for it := unsafe.Pointer(AsObjectP(intPtr(a1)).InvFirstItem); it != nil; it = unsafe.Pointer(AsObjectP(it).InvNextItem) {
		res = C.int(uint32(AsObjectP(it).ObjFlags))
		if res&0x100 == 0 {
			continue
		}
		mods := (*itemModInit)(AsObjectP(it).InitData)
		for k := 0; k < 2; k++ {
			m := mods.Mods[k]
			if m == nil {
				continue
			}
			if fnc := (*modDefendEff)(m).DefendFn; fnc != nil {
				v := C.int2{field_0: *a4, field_4: a5}
				C.nox_call_defendEffect_go((*[0]byte)(fnc), C.int(uintptr(m)), (*C.uint32_t)(it), a1, a3, a2, &v)
				*a4 = v.field_0
			}
		}
		res = 0
	}
	return res
}
