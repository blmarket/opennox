package legacy

/*
#include <string.h>
#include "defs.h"
extern int nox_server_gameSettingsUpdated;
extern uint32_t dword_5d4594_2386576;
extern uint32_t dword_587000_230092;
extern uint32_t dword_5d4594_2488604;
extern uint32_t dword_5d4594_2488608;
extern uint32_t dword_5d4594_2516348;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions with globals, or that call ported functions with globals (windows, secret walls,
// decays, the map path and protections), ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export nox_xxx_gameSetMapPath_409D70
func nox_xxx_gameSetMapPath_409D70(a1 *C.char) *C.char {
	// Sets the map path, and the map name (without the 4 bytes of its extension, at 0x85B3FC+36).
	path := (*C.char)(memmap.PtrOff(0x5D4594, 2598188))
	res := C.nox_strcmpi(path, a1)
	if res == 0 {
		return nil
	}
	C.strncpy(path, a1, 0x50)
	*memmap.PtrUint8(0x5D4594, 2598267) = 0
	name := (*C.char)(memmap.PtrOff(0x85B3FC, 36))
	var n C.int
	var ret *C.char
	if v2 := C.strrchr(a1, 92); v2 != nil {
		after := &unsafe.Slice(v2, 2)[1]
		n = C.int(C.strlen(after)) - 4
		ret = C.strncpy(name, after, C.size_t(n))
	} else {
		n = C.int(C.strlen(path)) - 4
		if n < 0 {
			n = 0
		}
		ret = C.strncpy(name, path, C.size_t(n))
	}
	unsafe.Slice((*uint8)(unsafe.Pointer(name)), int(n)+1)[n] = 0
	C.nox_server_gameSettingsUpdated = 1
	return ret
}

//export sub_410550
func sub_410550(a1 C.short) C.int {
	// The wall of the secret wall with the id (at 10 of the wall) a1.
	for v := C.int(uintptr(nox_xxx_wallSecretGetFirstWall_410780())); v != 0; v = nox_xxx_wallSecretNext_410790((*C.int)(intPtr(v))) {
		w := (*C.nox_wall_secret_t)(intPtr(v))
		if C.int((*server.Wall)(intPtr(C.int(w.wall))).Field10) == C.int(a1) {
			return C.int(w.wall)
		}
	}
	return 0
}

//export sub_41B3B0
func sub_41B3B0() C.int {
	var res C.int
	for i := C.int(0); i < 20; i++ {
		for j := C.int(0); j < 4; j++ {
			res += sub_467810(j, i)
		}
	}
	return res
}

//export sub_41F800
func sub_41F800(a1 *C.char) C.int {
	if v := sub_41F790(a1); v != nil {
		return C.int(*v)
	}
	return 0
}

//export nox_xxx_spellBoxPointToWnd_45DE60
func nox_xxx_spellBoxPointToWnd_45DE60(a1, a2, a3 C.int) C.int {
	// The button (of 5, at 212) of the spell box at the point.
	for i := 0; ; i++ {
		if nox_xxx_wndPointInWnd_46AAB0((*C.uint)(u32Ptr((*quickBar)(intPtr(a1)).Buttons[i])), a2, a3) {
			return C.int(i)
		}
		if i+1 >= 5 {
			return -1
		}
	}
}

//export sub_463370
func sub_463370(a1 *C.uint32_t, pos *C.nox_point, a3 *C.uint32_t) C.int {
	// The position relative to the window.
	px, py := C.uint(uintptr(unsafe.Pointer(a1))), C.uint(0)
	nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &px, &py)
	s := unsafe.Slice((*C.uint32_t)(unsafe.Pointer(a3)), 2)
	s[0] = C.uint32_t(pos.x) - C.uint32_t(px)
	res := pos.y - C.int(py)
	s[1] = C.uint32_t(res)
	return res
}

//export nox_xxx_wndPointInWnd_46AAB0
func nox_xxx_wndPointInWnd_46AAB0(a1 *C.uint, a2, a3 C.int) C.bool {
	px, py := C.uint(uintptr(unsafe.Pointer(a1))), C.uint(0)
	var w, h C.int
	nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &px, &py)
	nox_window_get_size((*C.nox_window)(unsafe.Pointer(a1)), &w, &h)
	x, y := C.int(px), C.int(py)
	return C.bool(a2 >= x && a2 <= x+w && a3 >= y && a3 <= y+h)
}

//export sub_479BE0
func sub_479BE0(a1 *C.uint32_t, a2 C.int, a3 C.uint, a4 C.int) C.int {
	switch a2 {
	case 5, 6, 7, 9, 10, 11, 13, 14, 15:
		nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(a1)), C.int(uint16(a3)), C.int(a3>>16))
	}
	return 1
}

//export sub_487360
func sub_487360(a1 C.int, a2 **C.int, a3 *C.int) *C.int {
	// The audio driver of the channel a1 (of all), and the index in it.
	var cur *C.int
	res := sub_4870E0((*C.int)(unsafe.Pointer(&cur)))
	i := a1
	for ; res != nil; res = sub_487100(&cur) {
		n := C.int((*C.nox_audio_driver_t)(unsafe.Pointer(res)).field_20)
		if i < n {
			break
		}
		i -= n
	}
	*a2 = res
	if res == nil {
		*a3 = -1
		return nil
	}
	*a3 = i
	return a3
}

//export nox_xxx_wndScrollBoxDraw_4B5620
func nox_xxx_wndScrollBoxDraw_4B5620(a1 *C.uint32_t, a2 C.int) C.int {
	var px, py C.uint
	nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &px, &py)
	return 1
}

//export nox_xxx_xferIndexedDirection_509E20
func nox_xxx_xferIndexedDirection_509E20(a1 C.int, a2 *C.int2) C.int {
	// The signs (with a dead zone of dword_587000_230092) of the direction a1.
	lim := int32(C.dword_587000_230092)
	sign := func(v int32) C.int {
		if v > lim {
			return 1
		}
		if v >= -lim {
			return 0
		}
		return -1
	}
	a2.field_0 = sign(int32(memmap.Uint32(0x587000, uintptr(uint32(192088+8*a1)))))
	v3 := int32(memmap.Uint32(0x587000, uintptr(uint32(192092+8*a1))))
	a2.field_4 = sign(v3)
	if v3 <= lim {
		return C.int(-lim)
	}
	return C.int(lim)
}

//export nox_xxx_decay_5116F0
func nox_xxx_decay_5116F0(item *C.nox_object_t) C.int {
	// Removes the item (of the flag 0x400000) from the list of decays (by 468).
	p := unsafe.Pointer(item)
	res := C.int(uint32(AsObjectP(p).ObjFlags))
	if res&0x400000 == 0 {
		return res
	}
	AsObjectP(p).ObjFlags = object.Flags(uint32(res) & 0xFFBFFFFF)
	res = C.int(C.dword_5d4594_2386576)
	if res == 0 {
		return 0
	}
	var prev unsafe.Pointer
	for intPtr(res) != p {
		prev = intPtr(res)
		res = C.int(AsObjectP(prev).Field117)
		if res == 0 {
			return 0
		}
	}
	if prev != nil {
		res = C.int(AsObjectP(p).Field117)
		AsObjectP(prev).Field117 = uint32(res)
	} else {
		C.dword_5d4594_2386576 = C.uint32_t(AsObjectP(p).Field117)
	}
	return res
}

//export nox_xxx_decayDestroy_5117B0
func nox_xxx_decayDestroy_5117B0() C.int {
	res := C.int(C.dword_5d4594_2386576)
	for res != 0 {
		next := C.int(AsObjectP(intPtr(res)).Field117)
		nox_xxx_decay_5116F0((*C.nox_object_t)(intPtr(res)))
		res = next
	}
	C.dword_5d4594_2386576 = 0
	return res
}

//export sub_521290
func sub_521290(a1 *C.int2) *C.nox_mapgen_room_t {
	if c := sub_520E60(a1); c != nil {
		return c.room
	}
	return nil
}

//export sub_5375A0
func sub_5375A0(a1 C.int) {
	// Removes the object (of the flag 1 at 464) from the list (by 460).
	p := intPtr(a1)
	obj := AsObjectP(p)
	if obj.Field116&1 == 0 || C.dword_5d4594_2488604 == 0 {
		return
	}
	var prev unsafe.Pointer
	for v := intPtr(C.int(C.dword_5d4594_2488604)); v != p; {
		prev = v
		v = intPtr(C.int(AsObjectP(v).Field115))
		if v == nil {
			return
		}
	}
	if prev != nil {
		AsObjectP(prev).Field115 = obj.Field115
	} else {
		C.dword_5d4594_2488604 = C.uint32_t(obj.Field115)
	}
	if uint32(a1) == uint32(C.dword_5d4594_2488608) {
		C.dword_5d4594_2488608 = C.uint32_t(uintptr(prev))
	}
	obj.Field115 = 0xFFFFFFFF
	obj.Field116 &^= 1
}

//export sub_548860
func sub_548860(a1 C.int, a2 C.short) {
	// Turns the monster by a2, modulo 256. (The C code also adds 256 while the direction is below
	// 0, but it is unsigned.)
	ud := AsObjectP(intPtr(a1)).UpdateData
	d := (*server.DoorUpdateData)(ud)
	v := d.Direction + uint16(a2)
	for v >= 256 {
		v -= 256
	}
	d.Direction = v
	sub_548830(C.int(uintptr(ud)))
}

//export nox_xxx_playerApplyProtectionCRC_56FD50
func nox_xxx_playerApplyProtectionCRC_56FD50(a1 C.int, a2 unsafe.Pointer, a3 C.int) C.int {
	// Whether the bits of the ints at a2 (from the second) are the value of the protection a1.
	if a1 < 657757279 {
		return 0
	}
	if p := sub_56F590(a1); p != nil {
		var v3 C.int
		for v5 := C.int(1); v5 < a3; v5++ {
			v3 |= sub_56FCB0(v5, C.int(unsafe.Slice((*uint32)(a2), a3)[v5]))
		}
		if C.uint32_t(v3)^C.dword_5d4594_2516348 == p.value {
			return 1
		}
	}
	nullsub_31(1)
	return 0
}
