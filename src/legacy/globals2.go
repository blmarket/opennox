package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_805820;
extern uint32_t nox_xxx_useAudio_587000_80772;
extern uint32_t dword_5d4594_815052;
extern uint32_t nox_game_createOrJoin_815048;
extern unsigned int dword_5d4594_814548;
extern uint32_t dword_5d4594_815044;
extern uint32_t dword_5d4594_816368;
extern uint32_t dword_587000_93156;
extern uint32_t dword_5d4594_816376;
extern uint32_t nox_client_connError_814552;
extern uint32_t dword_5d4594_811904;
extern uint32_t dword_5d4594_3807140;
extern uint32_t dword_5d4594_3807136;
extern uint32_t dword_5d4594_3807116;
extern uint32_t dword_5d4594_3807152;
extern uint32_t dword_5d4594_815056;
extern void* dword_5d4594_814624;
extern uint32_t dword_5d4594_816372;
extern uint32_t dword_8531A0_2576;
extern int dword_587000_87412;
extern uint32_t dword_587000_87408;
extern uint32_t dword_5d4594_741356;
extern uint32_t dword_5d4594_741364;
extern nox_screenParticle* nox_screenParticles_head;
extern nox_screenParticle* dword_5d4594_806052;
extern uint32_t dword_5d4594_826028;
extern nox_window* nox_wnd_quitMenu_825760;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of GAME1_2.c and GAME1_3.c that use globals, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

//export sub_42A0F0
func sub_42A0F0(a1 C.int) C.int {
	// Extends the bounds (min at the memory map, max at the globals) with the bytes at 5 and 6.
	w := (*server.Wall)(intPtr(a1))
	x, y := int32(w.X5), int32(w.Y6)
	if p := memmap.PtrInt32(0x5D4594, 741360); x < *p {
		*p = x
	}
	if x > int32(C.dword_5d4594_741356) {
		C.dword_5d4594_741356 = C.uint32_t(x)
	}
	if p := memmap.PtrInt32(0x5D4594, 741368); y < *p {
		*p = y
	}
	if y > int32(C.dword_5d4594_741364) {
		C.dword_5d4594_741364 = C.uint32_t(y)
	}
	return C.int(y)
}

//export sub_430AA0
func sub_430AA0(a1 C.int) C.int {
	switch a1 {
	case 1:
		C.dword_5d4594_805820 = 1
		C.nox_xxx_useAudio_587000_80772 = 9
		return 0
	case 2:
		C.dword_5d4594_805820 = 2
		C.nox_xxx_useAudio_587000_80772 = 13
		return 0
	}
	C.dword_5d4594_805820 = 0
	C.nox_xxx_useAudio_587000_80772 = 5
	return a1 - 2
}

//export nox_client_mousePriKey_430AF0
func nox_client_mousePriKey_430AF0() C.int { return C.int(C.dword_5d4594_805820) }

//export nox_xxx_cursor_430B00
func nox_xxx_cursor_430B00() C.int { return C.int(C.nox_xxx_useAudio_587000_80772) }

//export sub_430B50
func sub_430B50(a1, a2, a3, a4 C.int) C.int {
	C.dword_5d4594_3807140 = C.uint32_t(a1)
	C.dword_5d4594_3807136 = C.uint32_t(a2)
	C.dword_5d4594_3807116 = C.uint32_t(a3)
	C.dword_5d4594_3807152 = C.uint32_t(a4)
	return a4
}

//export nox_client_addScreenParticle_431680
func nox_client_addScreenParticle_431680(p *C.nox_screenParticle) {
	// Inserts p first in the list (at nox_screenParticles_head, with the last at dword_5d4594_806052).
	p.field_44 = C.nox_screenParticles_head
	p.field_48 = nil
	if C.nox_screenParticles_head != nil {
		C.nox_screenParticles_head.field_48 = p
	} else {
		C.dword_5d4594_806052 = p
	}
	C.nox_screenParticles_head = p
}

//export sub_4316C0
func sub_4316C0(p *C.nox_screenParticle) {
	// Removes p from the list.
	if p == C.dword_5d4594_806052 {
		C.dword_5d4594_806052 = p.field_48
	}
	if v2 := p.field_44; v2 != nil {
		v2.field_48 = p.field_48
	}
	if v3 := p.field_48; v3 != nil {
		v3.field_44 = p.field_44
	} else {
		C.nox_screenParticles_head = p.field_44
	}
}

//export sub_435F60
func sub_435F60() C.int {
	C.dword_5d4594_811904 = 1 - C.dword_5d4594_811904
	return C.int(C.dword_5d4594_811904)
}

//export nox_xxx_clientIsObserver_4372E0
func nox_xxx_clientIsObserver_4372E0() C.int {
	pl := intPtr(C.int(C.dword_8531A0_2576))
	if pl == nil || (*C.nox_playerInfo)(pl).active != 1 {
		return 0
	}
	return C.int(bool2int(AsPlayerP(pl).Field3680&3 != 0))
}

//export sub_437320
func sub_437320(a1 C.int) C.int {
	// Sets the colors of the drawing data (at 28) of the window a1 for its value at 96, from the
	// limits at 0x587000+87484.
	type wndColorEntry2 struct {
		_   [28]byte
		Dst unsafe.Pointer
		_   [64]byte
		Val uint32
	}
	type wndDrawImg2 struct {
		_        [60]byte
		BgImage  uint32
		_        [12]byte
		HlImage  uint32
		_        [4]byte
		DisImage uint32
	}
	e := (*wndColorEntry2)(intPtr(a1))
	v1 := 0
	limits := memmap.PtrT[[3]uint32](0x587000, 87484)
	for v1 < len(limits) && e.Val > limits[v1] {
		v1++
	}
	if v1 > 2 {
		v1 = 2
	}
	d := (*wndDrawImg2)(e.Dst)
	off := uintptr(16 * v1)
	var res uint32
	if C.dword_587000_87412 == -1 {
		d.HlImage = memmap.Uint32(0x5D4594, 814568+off)
		d.BgImage = memmap.Uint32(0x5D4594, 814564+off)
		res = memmap.Uint32(0x5D4594, 814564+off)
	} else {
		d.HlImage = memmap.Uint32(0x5D4594, 814560+off)
		d.BgImage = memmap.Uint32(0x5D4594, 814556+off)
		res = memmap.Uint32(0x5D4594, 814556+off)
	}
	d.DisImage = res
	return C.int(res)
}

//export sub_438DD0
func sub_438DD0(a1, a2 C.uint) C.int {
	if C.dword_587000_87412 == -1 {
		if a1 > 0xD8 && a1 < 0x258 && a2 > 0x1B && a2 < 0x1C3 {
			return 1
		}
	} else if a1 > 0xE2 && a1 < 0x24E && a2 > 0x25 && a2 < 0x1B9 {
		return 1
	}
	return 0
}

//export sub_439450
func sub_439450(a1, a2 C.int, a3 *C.uint32_t) *C.uint32_t {
	// The position of a popup at (a1, a2), in the bounds of the menu.
	s := unsafe.Slice((*uint32)(unsafe.Pointer(a3)), 2)
	s[0] = uint32(a1 - 65)
	s[1] = uint32(a2 - 20)
	if a1-65+130 > 600 {
		s[0] = 470
	}
	if a2-20+120 > 451 {
		s[1] = 331
	}
	minY := uint32(27)
	if C.dword_587000_87408 == 1 {
		minY = 55
	}
	if s[1] < minY {
		s[1] = minY
	}
	if int32(s[0]) < 216 {
		s[0] = 216
	}
	return a3
}

//export sub_43AF30
func sub_43AF30() C.int { return C.int(C.dword_5d4594_815052) }

//export sub_43AF40
func sub_43AF40() C.int { return C.int(C.nox_game_createOrJoin_815048) }

//export sub_43AF80
func sub_43AF80() C.int { return C.int(C.dword_5d4594_814548) }

//export sub_43AF90
func sub_43AF90(a1 C.int) C.int {
	C.dword_5d4594_814548 = C.uint(a1)
	return a1
}

//export nox_client_setConnError_43AFA0
func nox_client_setConnError_43AFA0(a1 C.int) {
	C.nox_client_connError_814552 = C.uint32_t(a1)
	sub_43AF90(2)
}

//export nox_client_getServerPort_43B320
func nox_client_getServerPort_43B320() C.int {
	if C.dword_5d4594_815056 == 0 {
		return 0
	}
	return C.int(memmap.Uint32(0x5D4594, 814604))
}

//export sub_43B340
func sub_43B340() C.int {
	if C.dword_5d4594_815056 == 0 {
		return 0
	}
	type serverInfo2 struct {
		_    [163]byte
		Port [2]byte
	}
	return C.int(binary.LittleEndian.Uint16((*serverInfo2)(C.dword_5d4594_814624).Port[:]))
}

//export sub_43B6D0
func sub_43B6D0() C.int { return C.int(C.dword_5d4594_815044) }

//export sub_43DB20
func sub_43DB20() C.int { return C.int(C.dword_5d4594_816368) }

//export sub_43DB30
func sub_43DB30(a1 C.int) C.int {
	C.dword_5d4594_816368 = C.uint32_t(a1)
	return a1
}

//export sub_43DB40
func sub_43DB40(a1 C.int) *C.char {
	return (*C.char)(memmap.PtrOff(0x5D4594, uintptr(uint32(815772+16*(int32(a1)+6*int32(C.dword_5d4594_816372))))))
}

//export sub_43DC00
func sub_43DC00() { C.dword_587000_93156 = 0 }

//export sub_43DC10
func sub_43DC10() C.int {
	if C.dword_5d4594_816376 != 0 {
		C.dword_587000_93156 = 1
	}
	return C.int(C.dword_5d4594_816376)
}

//export sub_43DC30
func sub_43DC30() C.int { return C.int(C.dword_587000_93156) }

//export nox_gui_xxx_check_446360
func nox_gui_xxx_check_446360() C.uint {
	// Whether the quit menu is shown (not of the flag 0x10).
	if C.nox_wnd_quitMenu_825760 == nil {
		return 0
	}
	return C.uint(^uint32(nox_xxx_wndGetFlags_46ADA0(C.int(uintptr(unsafe.Pointer(C.nox_wnd_quitMenu_825760))))) >> 4 & 1)
}

//export sub_446950
func sub_446950() C.int {
	w := C.dword_5d4594_826028
	return C.int(bool2int(w != 0 && nox_xxx_wndGetFlags_46ADA0(C.int(w))&0x10 == 0))
}
