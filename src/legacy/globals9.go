package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions with globals, or that call ported functions with globals (windows, secret walls,
// decays, the map path and protections), ported to Go. They keep their C names and signatures, for
// the C code that calls them.

func nox_xxx_gameSetMapPath_409D70(a1 *int8) *int8 {
	// Sets the map path, and the map name (without the 4 bytes of its extension, at 0x85B3FC+36).
	path := (*int8)(memmap.PtrOff(0x5D4594, 2598188))
	res := nox_strcmpi(path, a1)
	if res == 0 {
		return nil
	}
	cStrncpy(path, a1, 0x50)
	*memmap.PtrUint8(0x5D4594, 2598267) = 0
	name := (*int8)(memmap.PtrOff(0x85B3FC, 36))
	var n int32
	var ret *int8
	if v2 := cStrrchr(a1, 92); v2 != nil {
		after := &unsafe.Slice(v2, 2)[1]
		n = int32(cStrlen(after)) - 4
		ret = cStrncpy(name, after, uint32(n))
	} else {
		n = int32(cStrlen(path)) - 4
		if n < 0 {
			n = 0
		}
		ret = cStrncpy(name, path, uint32(n))
	}
	unsafe.Slice((*uint8)(unsafe.Pointer(name)), int(n)+1)[n] = 0
	nox_server_gameSettingsUpdated = 1
	return ret
}

func sub_410550(a1 int16) int32 {
	// The wall of the secret wall with the id (at 10 of the wall) a1.
	for v := int32(uintptr(nox_xxx_wallSecretGetFirstWall_410780())); v != 0; v = nox_xxx_wallSecretNext_410790((*int32)(intPtr(v))) {
		w := (*nox_wall_secret_t)(intPtr(v))
		if int32((*server.Wall)(intPtr(int32(w.wall))).Field10) == int32(a1) {
			return int32(w.wall)
		}
	}
	return 0
}

func sub_41B3B0() int32 {
	var res int32
	for i := int32(0); i < 20; i++ {
		for j := int32(0); j < 4; j++ {
			res += sub_467810(j, i)
		}
	}
	return res
}

func sub_41F800(a1 *int8) int32 {
	if v := sub_41F790(a1); v != nil {
		return int32(*v)
	}
	return 0
}

func nox_xxx_spellBoxPointToWnd_45DE60(a1, a2, a3 int32) int32 {
	// The button (of 5, at 212) of the spell box at the point.
	for i := 0; ; i++ {
		if nox_xxx_wndPointInWnd_46AAB0((*uint32)(u32Ptr((*quickBar)(intPtr(a1)).Buttons[i])), a2, a3) {
			return int32(i)
		}
		if i+1 >= 5 {
			return -1
		}
	}
}

func sub_463370(a1 *uint32, pos *nox_point, a3 *uint32) int32 {
	// The position relative to the window.
	px, py := uint32(uintptr(unsafe.Pointer(a1))), uint32(0)
	nox_client_wndGetPosition_46AA60((*nox_window)(unsafe.Pointer(a1)), &px, &py)
	s := unsafe.Slice((*uint32)(unsafe.Pointer(a3)), 2)
	s[0] = uint32(pos.x) - uint32(px)
	res := pos.y - int32(py)
	s[1] = uint32(res)
	return res
}

func nox_xxx_wndPointInWnd_46AAB0(a1 *uint32, a2, a3 int32) bool {
	px, py := uint32(uintptr(unsafe.Pointer(a1))), uint32(0)
	var w, h int32
	nox_client_wndGetPosition_46AA60((*nox_window)(unsafe.Pointer(a1)), &px, &py)
	nox_window_get_size((*nox_window)(unsafe.Pointer(a1)), &w, &h)
	x, y := int32(px), int32(py)
	return bool(a2 >= x && a2 <= x+w && a3 >= y && a3 <= y+h)
}

func sub_479BE0(a1 *uint32, a2 int32, a3 uint32, a4 int32) int32 {
	switch a2 {
	case 5, 6, 7, 9, 10, 11, 13, 14, 15:
		nox_xxx_wndPointInWnd_46AAB0((*uint32)(unsafe.Pointer(a1)), int32(uint16(a3)), int32(a3>>16))
	}
	return 1
}

func sub_487360(a1 int32, a2 **int32, a3 *int32) *int32 {
	// The audio driver of the channel a1 (of all), and the index in it.
	var cur *int32
	res := sub_4870E0((*int32)(unsafe.Pointer(&cur)))
	i := a1
	for ; res != nil; res = sub_487100(&cur) {
		n := int32((*nox_audio_driver_t)(unsafe.Pointer(res)).field_20)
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

func nox_xxx_wndScrollBoxDraw_4B5620(a1 *uint32, a2 int32) int32 {
	var px, py uint32
	nox_client_wndGetPosition_46AA60((*nox_window)(unsafe.Pointer(a1)), &px, &py)
	return 1
}

func nox_xxx_decay_5116F0(item *nox_object_t) int32 {
	// Removes the item (of the flag 0x400000) from the list of decays (by 468).
	p := unsafe.Pointer(item)
	res := int32(uint32(AsObjectP(p).ObjFlags))
	if res&0x400000 == 0 {
		return res
	}
	AsObjectP(p).ObjFlags = object.Flags(uint32(res) & 0xFFBFFFFF)
	res = int32(dword_5d4594_2386576)
	if res == 0 {
		return 0
	}
	var prev unsafe.Pointer
	for intPtr(res) != p {
		prev = intPtr(res)
		res = int32(AsObjectP(prev).Field117)
		if res == 0 {
			return 0
		}
	}
	if prev != nil {
		res = int32(AsObjectP(p).Field117)
		AsObjectP(prev).Field117 = uint32(res)
	} else {
		dword_5d4594_2386576 = uint32(AsObjectP(p).Field117)
	}
	return res
}

func nox_xxx_decayDestroy_5117B0() int32 {
	res := int32(dword_5d4594_2386576)
	for res != 0 {
		next := int32(AsObjectP(intPtr(res)).Field117)
		nox_xxx_decay_5116F0((*nox_object_t)(intPtr(res)))
		res = next
	}
	dword_5d4594_2386576 = 0
	return res
}

func sub_5375A0(a1 int32) {
	// Removes the object (of the flag 1 at 464) from the list (by 460).
	p := intPtr(a1)
	obj := AsObjectP(p)
	if obj.Field116&1 == 0 || dword_5d4594_2488604 == 0 {
		return
	}
	var prev unsafe.Pointer
	for v := intPtr(int32(dword_5d4594_2488604)); v != p; {
		prev = v
		v = intPtr(int32(AsObjectP(v).Field115))
		if v == nil {
			return
		}
	}
	if prev != nil {
		AsObjectP(prev).Field115 = obj.Field115
	} else {
		dword_5d4594_2488604 = uint32(obj.Field115)
	}
	if uint32(a1) == uint32(dword_5d4594_2488608) {
		dword_5d4594_2488608 = uint32(uintptr(prev))
	}
	obj.Field115 = 0xFFFFFFFF
	obj.Field116 &^= 1
}

func sub_548860(a1 int32, a2 int16) {
	// Turns the monster by a2, modulo 256. (The C code also adds 256 while the direction is below
	// 0, but it is unsigned.)
	ud := AsObjectP(intPtr(a1)).UpdateData
	d := (*server.DoorUpdateData)(ud)
	v := d.Direction + uint16(a2)
	for v >= 256 {
		v -= 256
	}
	d.Direction = v
	sub_548830(int32(uintptr(ud)))
}

func nox_xxx_playerApplyProtectionCRC_56FD50(a1 int32, a2 unsafe.Pointer, a3 int32) int32 {
	// Whether the bits of the ints at a2 (from the second) are the value of the protection a1.
	if a1 < 657757279 {
		return 0
	}
	if p := sub_56F590(a1); p != nil {
		var v3 int32
		for v5 := int32(1); v5 < a3; v5++ {
			v3 |= sub_56FCB0(v5, int32(unsafe.Slice((*uint32)(a2), a3)[v5]))
		}
		if uint32(v3)^dword_5d4594_2516348 == p.value {
			return 1
		}
	}
	nullsub_31(1)
	return 0
}
