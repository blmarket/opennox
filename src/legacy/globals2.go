package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME1_2.c and GAME1_3.c that use globals, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

func sub_430AA0(a1 int32) int32 {
	switch a1 {
	case 1:
		dword_5d4594_805820 = 1
		nox_xxx_useAudio_587000_80772 = 9
		return 0
	case 2:
		dword_5d4594_805820 = 2
		nox_xxx_useAudio_587000_80772 = 13
		return 0
	}
	dword_5d4594_805820 = 0
	nox_xxx_useAudio_587000_80772 = 5
	return a1 - 2
}

func nox_client_mousePriKey_430AF0() int32 { return int32(dword_5d4594_805820) }

func nox_xxx_cursor_430B00() int32 { return int32(nox_xxx_useAudio_587000_80772) }

func sub_430B50(a1, a2, a3, a4 int32) int32 {
	dword_5d4594_3807140 = uint32(a1)
	dword_5d4594_3807136 = uint32(a2)
	dword_5d4594_3807116 = uint32(a3)
	dword_5d4594_3807152 = uint32(a4)
	return a4
}

func nox_client_addScreenParticle_431680(p *nox_screenParticle) {
	// Inserts p first in the list (at nox_screenParticles_head, with the last at dword_5d4594_806052).
	p.field_44 = nox_screenParticles_head
	p.field_48 = nil
	if nox_screenParticles_head != nil {
		nox_screenParticles_head.field_48 = p
	} else {
		dword_5d4594_806052 = p
	}
	nox_screenParticles_head = p
}

func sub_4316C0(p *nox_screenParticle) {
	// Removes p from the list.
	if p == dword_5d4594_806052 {
		dword_5d4594_806052 = p.field_48
	}
	if v2 := p.field_44; v2 != nil {
		v2.field_48 = p.field_48
	}
	if v3 := p.field_48; v3 != nil {
		v3.field_44 = p.field_44
	} else {
		nox_screenParticles_head = p.field_44
	}
}

func sub_435F60() int32 {
	dword_5d4594_811904 = 1 - dword_5d4594_811904
	return int32(dword_5d4594_811904)
}

func nox_xxx_clientIsObserver_4372E0() int32 {
	pl := intPtr(int32(dword_8531A0_2576))
	if pl == nil || (*nox_playerInfo)(pl).active != 1 {
		return 0
	}
	return bool2Cint(AsPlayerP(pl).Field3680&3 != 0)
}

func sub_437320(a1 int32) int32 {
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
	if dword_587000_87412 == -1 {
		d.HlImage = memmap.Uint32(0x5D4594, 814568+off)
		d.BgImage = memmap.Uint32(0x5D4594, 814564+off)
		res = memmap.Uint32(0x5D4594, 814564+off)
	} else {
		d.HlImage = memmap.Uint32(0x5D4594, 814560+off)
		d.BgImage = memmap.Uint32(0x5D4594, 814556+off)
		res = memmap.Uint32(0x5D4594, 814556+off)
	}
	d.DisImage = res
	return int32(res)
}

func sub_438DD0(a1, a2 uint32) int32 {
	if dword_587000_87412 == -1 {
		if a1 > 0xD8 && a1 < 0x258 && a2 > 0x1B && a2 < 0x1C3 {
			return 1
		}
	} else if a1 > 0xE2 && a1 < 0x24E && a2 > 0x25 && a2 < 0x1B9 {
		return 1
	}
	return 0
}

func sub_439450(a1, a2 int32, a3 *uint32) *uint32 {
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
	if dword_587000_87408 == 1 {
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

func sub_43AF30() int32 { return int32(dword_5d4594_815052) }

func sub_43AF40() int32 { return int32(nox_game_createOrJoin_815048) }

func sub_43AF80() int32 { return int32(dword_5d4594_814548) }

func sub_43AF90(a1 int32) int32 {
	dword_5d4594_814548 = uint32(a1)
	return a1
}

func nox_client_setConnError_43AFA0(a1 int32) {
	nox_client_connError_814552 = uint32(a1)
	sub_43AF90(2)
}

func nox_client_getServerPort_43B320() int32 {
	if dword_5d4594_815056 == 0 {
		return 0
	}
	return int32(memmap.Uint32(0x5D4594, 814604))
}

func sub_43B340() int32 {
	if dword_5d4594_815056 == 0 {
		return 0
	}
	type serverInfo2 struct {
		_    [163]byte
		Port [2]byte
	}
	return int32(binary.LittleEndian.Uint16((*serverInfo2)(dword_5d4594_814624).Port[:]))
}

func sub_43B6D0() int32 { return int32(dword_5d4594_815044) }

func sub_43DB20() int32 { return int32(dword_5d4594_816368) }

func sub_43DB30(a1 int32) int32 {
	dword_5d4594_816368 = uint32(a1)
	return a1
}

func sub_43DB40(a1 int32) *int8 {
	return (*int8)(memmap.PtrOff(0x5D4594, uintptr(uint32(815772+16*(int32(a1)+6*int32(dword_5d4594_816372))))))
}

func sub_43DC00() { dword_587000_93156 = 0 }

func sub_43DC10() int32 {
	if dword_5d4594_816376 != 0 {
		dword_587000_93156 = 1
	}
	return int32(dword_5d4594_816376)
}

func sub_43DC30() int32 { return int32(dword_587000_93156) }

func nox_gui_xxx_check_446360() uint32 {
	// Whether the quit menu is shown (not of the flag 0x10).
	if nox_wnd_quitMenu_825760 == nil {
		return 0
	}
	return uint32(^uint32(nox_xxx_wndGetFlags_46ADA0((*gui.Window)(unsafe.Pointer(nox_wnd_quitMenu_825760)))) >> 4 & 1)
}

func sub_446950() int32 {
	w := dword_5d4594_826028
	return bool2Cint(w != 0 && nox_xxx_wndGetFlags_46ADA0((*gui.Window)(intPtr(int32(w))))&0x10 == 0)
}
