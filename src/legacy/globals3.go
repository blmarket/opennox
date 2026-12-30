package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME2.c that use globals, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

func sub_44D960() { dword_587000_122848 = 0 }

func sub_44D970() int32 {
	if dword_5d4594_831092 != 0 {
		dword_587000_122848 = 1
	}
	return int32(dword_5d4594_831092)
}

func sub_44D990() int32 { return int32(dword_587000_122848) }

// Sounds: a list at 0x5D4594+840612, with a free list (at dword_5d4594_1045436) for their entries.

func sub_451FE0(a1 int32) int32 {
	nox_common_list_remove_425920(intPtr(a1))
	(*soundInstance)(intPtr(a1)).ID = 0
	return sub_4BD300((*uint32)(intPtr(int32(dword_5d4594_1045436))), a1)
}

func sub_452230() *****int32 {
	// Frees the sounds with the flag 1 (at 24).
	if dword_5d4594_1045432 == 0 {
		return nil
	}
	head := memmap.PtrOff(0x5D4594, 840612)
	res := *(*unsafe.Pointer)(head)
	if res != head {
		for {
			next := *(*unsafe.Pointer)(res)
			if (*soundInstance)(res).Flags&1 != 0 {
				sub_451FE0(int32(uintptr(res)))
			}
			res = next
			if next == head {
				break
			}
		}
	}
	return (*****int32)(res)
}

func nox_xxx_draw_452270(a1 int32) *int8 {
	if dword_5d4594_1045432 == 0 || a1 < 0 || a1 >= 1023 {
		return nil
	}
	return (*int8)(unsafe.Pointer(&soundEvents()[a1]))
}

func sub_4522A0(a1 *soundEvent) int32 {
	if dword_5d4594_1045432 == 0 {
		return 0
	}
	return int32(a1.Delay)
}

func sub_453050() { dword_587000_126996 = 0 }

func nox_xxx____setargv_9_453060() { dword_587000_126996 = 1 }

func sub_453070() int32 { return int32(dword_587000_126996) }

func sub_459DA0() int32 { return bool2Cint(dword_5d4594_1046492 != 0) }

func nox_xxx_bookClickSpell_45B1F0() int32 {
	dword_5d4594_1046868 = 0
	dword_5d4594_1046872 = 0
	return 0
}

func nox_xxx_bookClickCreature_45B200() int32 {
	dword_5d4594_1046868 = 1
	dword_5d4594_1046872 = 1
	return 1
}

func sub_45CFC0() int32 {
	// Whether the window is shown (not of the flag 0x10).
	return int32(uint8(^nox_xxx_wndGetFlags_46ADA0((*gui.Window)(unsafe.Pointer(nox_win_unk1)))) >> 4 & 1)
}

func sub_45D9B0() int32 { return int32(dword_5d4594_1047520) }

func nox_xxx_buttonsGetSelectedRow_45E180() int32 {
	return int32((*quickBar)(nox_xxx_aClosewoodengat_587000_133480).Selected)
}
