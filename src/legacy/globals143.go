package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the names of the logs, the copies of words, the types of the missiles, the uses of
// the glyphs, and the closes of the window of the sanctuaries, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

func sub_413890() *int8 {
	// Clears the name of the log (at 251636). (The C code then tests it, and so returns none.)
	*memmap.PtrUint8(0x5D4594, 251636) = 0
	*memmap.PtrUint8(0x5D4594, 251637) = 0
	return nil
}

func sub_476D70(a1 *uint32, a2 *int32, a3 uint32) int16 {
	// Copies the a3/4 words of a2 to a1, and a half word for the rest. Its result is of the low half
	// of the last word, or of the half word (of none for nothing to copy, uninitialized in the C
	// code).
	dst, src := unsafe.Pointer(a1), unsafe.Pointer(a2)
	n := int(a3 >> 2)
	var v6 uint32
	for i := 0; i < n; i++ {
		v6 = unsafe.Slice((*uint32)(src), n)[i]
		unsafe.Slice((*uint32)(dst), n)[i] = v6
	}
	if a3&3 != 0 {
		w := unsafe.Slice((*uint16)(src), int(2*n)+1)[2*n]
		unsafe.Slice((*uint16)(dst), int(2*n)+1)[2*n] = w
		v6 = v6&0xFFFF0000 | uint32(w)
	}
	return int16(int16(v6))
}

func sub_4958F0() int32 {
	// Resets the counts (at 1203840 and 1203836), the types of the missiles and the bows (at 1203844,
	// if none), and the icon of the spell 15 (at 1203828).
	dword_5d4594_1203840 = 0
	dword_5d4594_1203836 = 0
	for i, name := range []string{"ArcherBolt", "ArcherArrow", "Bow", "CrossBow"} {
		if p := memmap.PtrUint32(0x5D4594, uintptr(1203844+4*i)); *p == 0 {
			*p = thingTypeIndByIDC(internCStr(name))
		}
	}
	res := nox_xxx_spellIcon_424A90(15)
	*memmap.PtrUint32(0x5D4594, 1203828) = uint32(uintptr(res))
	return int32(uintptr(res))
}

func sub_57B450(a1p *nox_drawable) int32 {
	// Whether the drawable a1p (of its type at 108, class at 112 and subclass at 116) is of a use for
	// the class (at 2251) of the player of the client: not of a glyph but for 1.
	v1 := memmap.Uint32(0x5D4594, 2523880)
	if v1 == 0 {
		v1 = thingTypeIndByIDC(internCStr("Glyph"))
		*memmap.PtrUint32(0x5D4594, 2523880) = v1
	}
	p := unsafe.Pointer(a1p)
	pi := dword_8531A0_2576
	if p == nil || memmap.Uint32(0x852978, 8) == 0 || pi == 0 || AsDrawableP(p).TypeIDVal == v1 && uint8(AsPlayerP(intPtr(int32(pi))).PlayerClass()) != 1 {
		return 0
	}
	if cheatAllowAll != 0 {
		return 1
	}
	v2 := uint8(1 << uint8(AsPlayerP(intPtr(int32(pi))).PlayerClass()))
	return bool2Cint(v2&sub_57B370(int32(uint32(AsDrawableP(p).ObjClass)), int32(uint32(AsDrawableP(p).ObjSubClass)), int32(AsDrawableP(p).TypeIDVal)) != 0)
}

func sub_49C7A0() int32 {
	// Closes the window of the sanctuaries (at 1305680), of its help (of the flag 4 of the child 4104,
	// off). Its result is of the hide of the window at 1046492, for the flag 1 of the game.
	if dword_5d4594_1305680 == 0 {
		return 0
	}
	w := winAt((*nox_window)(intPtr(int32(dword_5d4594_1305680))))
	child := nox_xxx_wndGetChildByID_46B0C0(w, 4104)
	nox_server_sanctuaryHelp_54276 = uint32(^uint32(child.draw_data.field_0) >> 2 & 1)
	nox_xxx_wnd_46C6E0(w)
	nox_xxx_wndClearCaptureMain_46ADE0(w)
	nox_xxx_windowDestroyMB_46C4E0(w)
	dword_5d4594_1305680 = 0
	nox_xxx_windowFocus_46B500(nil)
	if !nox_common_gameFlags_check_40A5C0(1) {
		return 0
	}
	return sub_459D80(0)
}
