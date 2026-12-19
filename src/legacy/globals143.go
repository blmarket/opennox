package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_1203840;
extern uint32_t dword_5d4594_1203836;
extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1305680;
extern uint32_t nox_server_sanctuaryHelp_54276;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the names of the logs, the copies of words, the types of the missiles, the uses of
// the glyphs, and the closes of the window of the sanctuaries, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

//export sub_413890
func sub_413890() *C.char {
	// Clears the name of the log (at 251636). (The C code then tests it, and so returns none.)
	*memmap.PtrUint8(0x5D4594, 251636) = 0
	*memmap.PtrUint8(0x5D4594, 251637) = 0
	return nil
}

//export sub_476D70
func sub_476D70(a1 *C.uint32_t, a2 *C.int, a3 C.uint) C.short {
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
	return C.short(int16(v6))
}

//export sub_4958F0
func sub_4958F0() C.int {
	// Resets the counts (at 1203840 and 1203836), the types of the missiles and the bows (at 1203844,
	// if none), and the icon of the spell 15 (at 1203828).
	C.dword_5d4594_1203840 = 0
	C.dword_5d4594_1203836 = 0
	for i, name := range []string{"ArcherBolt", "ArcherArrow", "Bow", "CrossBow"} {
		if p := memmap.PtrUint32(0x5D4594, uintptr(1203844+4*i)); *p == 0 {
			*p = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr(name)))
		}
	}
	res := nox_xxx_spellIcon_424A90(15)
	*memmap.PtrUint32(0x5D4594, 1203828) = uint32(uintptr(res))
	return C.int(uintptr(res))
}

//export sub_57B450
func sub_57B450(a1p *nox_drawable) C.int {
	// Whether the drawable a1p (of its type at 108, class at 112 and subclass at 116) is of a use for
	// the class (at 2251) of the player of the client: not of a glyph but for 1.
	v1 := memmap.Uint32(0x5D4594, 2523880)
	if v1 == 0 {
		v1 = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("Glyph")))
		*memmap.PtrUint32(0x5D4594, 2523880) = v1
	}
	p := unsafe.Pointer(a1p)
	pi := C.dword_8531A0_2576
	if p == nil || memmap.Uint32(0x852978, 8) == 0 || pi == 0 || AsDrawableP(p).TypeIDVal == v1 && uint8(AsPlayerP(intPtr(C.int(pi))).PlayerClass()) != 1 {
		return 0
	}
	if cheatAllowAll != 0 {
		return 1
	}
	v2 := uint8(1 << uint8(AsPlayerP(intPtr(C.int(pi))).PlayerClass()))
	return C.int(bool2int(v2&sub_57B370(int32(uint32(AsDrawableP(p).ObjClass)), int32(uint32(AsDrawableP(p).ObjSubClass)), int32(AsDrawableP(p).TypeIDVal)) != 0))
}

//export sub_49C7A0
func sub_49C7A0() C.int {
	// Closes the window of the sanctuaries (at 1305680), of its help (of the flag 4 of the child 4104,
	// off). Its result is of the hide of the window at 1046492, for the flag 1 of the game.
	if C.dword_5d4594_1305680 == 0 {
		return 0
	}
	w := winAt(C.dword_5d4594_1305680)
	child := unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(w, 4104))
	C.nox_server_sanctuaryHelp_54276 = C.uint32_t(^(*[10]uint32)(child)[9] >> 2 & 1)
	nox_xxx_wnd_46C6E0(w)
	nox_xxx_wndClearCaptureMain_46ADE0(w)
	nox_xxx_windowDestroyMB_46C4E0(w)
	C.dword_5d4594_1305680 = 0
	nox_xxx_windowFocus_46B500(nil)
	if !nox_common_gameFlags_check_40A5C0(1) {
		return 0
	}
	return sub_459D80(0)
}
