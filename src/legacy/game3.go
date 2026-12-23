package legacy

/*
#include <stdint.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions of GAME3.c, GAME2_3.c, GameEx.c, GAME1.c, client__draw__magicdrw.c,
// client__draw__parse__parse.c and server__system__server.c, ported to Go. They keep their C names
// and signatures, for the C code that calls them.

//export sub_4A2830
func sub_4A2830(a1, a2 C.int, a3 *C.uint32_t) *C.uint32_t {
	// A position of a window of 200x200 on the screen. a3[1] is compared unsigned, as in C.
	a := unsafe.Slice((*uint32)(unsafe.Pointer(a3)), 2)
	x, y := int32(a1)-100, int32(a2)-20
	a[0], a[1] = uint32(x), uint32(y)
	if x+200 > 600 {
		a[0] = 400
	}
	if y+200 > 451 {
		a[1] = 251
	}
	if a[1] < 27 {
		a[1] = 27
	}
	if int32(a[0]) < 216 {
		a[0] = 216
	}
	return a3
}

//export sub_4A4800
func sub_4A4800(a1 C.int) C.int {
	// The index of the first item (of 524 bytes) after the first one with a value above the
	// one at 54, or 0. The first value is compared unsigned, as in C.
	list := (*gui.ScrollListBoxData)(intPtr(a1))
	v := int32(int16(list.Field_13_1))
	if list.Items.Field_0 > uint32(v) {
		return 0
	}
	n := int32(int16(list.Field_11_0))
	items := unsafe.Slice(list.Items, max(1, n+1))
	for res := int32(1); res <= n; res++ {
		if int32(items[res].Field_0) > v {
			return C.int(res)
		}
	}
	return 0
}

//export sub_48D4F0
func sub_48D4F0(a1, a2 C.ushort) C.int {
	// Whether a2 is before a1 by up to 10000, with the 16-bit wrap.
	v2 := uint16(10000)
	if int32(a1)-10000 < 0 {
		if int32(a2) >= 0xFFFF-int32(uint16(10000-int32(a1))) {
			return 1
		}
		v2 = uint16(a1)
	}
	return C.int(bool2int(a2 < a1 && int32(a2) >= int32(a1)-int32(v2)))
}

//export sub_49E3C0
func sub_49E3C0(a1 *C.uint32_t, a2 C.int, a3 C.uint) {
	if int32(a3) <= 0 {
		return
	}
	n32 := uint32(a3) >> 2
	s32 := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), n32)
	for i := range s32 {
		s32[i] = uint32(a2)
	}
	if int32(a3&3) >= 2 {
		s16 := unsafe.Slice((*uint16)(unsafe.Pointer(a1)), n32*2+1)
		s16[n32*2] = uint16(a2)
	}
}

//export getPlayerClassFromObjPtr
func getPlayerClassFromObjPtr(a1 C.int) C.char {
	return C.char(int8(uint8(AsPlayerP(playerOf(intPtr(a1))).PlayerClass())))
}

//export getFlagValueFromFlagIndex
func getFlagValueFromFlagIndex(a1 C.int) C.int {
	// 2 to the power a1, with 32-bit wraps; for a1 below 0, 1 divided by it (which fails as in C
	// for 0).
	base, e := int32(2), uint32(a1)
	if a1 < 0 {
		e = uint32(-int32(a1))
	}
	res := int32(1)
	for {
		if e&1 != 0 {
			res *= base
		}
		e >>= 1
		if e == 0 {
			break
		}
		base *= base
	}
	if a1 >= 0 {
		return C.int(res)
	}
	return C.int(1 / res)
}

//export sub_413F60
func sub_413F60(a1, a2 unsafe.Pointer) C.int {
	// Compares for qsort, by the field at 80.
	type sortKey80Game3 struct {
		_   [80]byte
		Key uint32
	}
	return C.int((*sortKey80Game3)(a1).Key - (*sortKey80Game3)(a2).Key)
}

//export nox_thing_drain_mana_draw
func nox_thing_drain_mana_draw() C.int { return 1 }

//export get_animation_kind_id_44B4C0
func get_animation_kind_id_44B4C0(a1 *C.char) C.int {
	s := unsafe.Pointer(a1)
	for i, name := range []string{"OneShot", "OneShotRemove", "Loop", "LoopAndFade", "Random", "Slave"} {
		if cstrEqStr(s, name) {
			return C.int(i)
		}
	}
	return 0
}

// cstrEqStr is whether the C string is s.
func cstrEqStr(p unsafe.Pointer, s string) bool { return alloc.GoString((*byte)(p)) == s }

//export nullsub_25
func nullsub_25(a1 C.uint32_t) {}
