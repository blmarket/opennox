package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of GAME2_1.c that use globals, ported to Go. They keep their C names and signatures,
// for the C code that calls them.

func sub_460D40() int32 { return bool2Cint(dword_5d4594_1049508 != 0) }

func sub_4611A0() int32 { return int32(dword_5d4594_1047932) }

func sub_467490(a1 int32) int32 {
	dword_5d4594_1062552 = uint32(a1)
	return a1
}

func sub_4674A0() int32 { return int32(dword_5d4594_1062552) }

func sub_467590() int32 {
	pl := intPtr(int32(dword_8531A0_2576))
	if pl == nil {
		return 1
	}
	return int32(int8(AsPlayerP(pl).Level))
}

func sub_4675B0() int32 { return int32(dword_5d4594_1049864) }

func sub_467680() {
	if dword_5d4594_1049864 == 6 {
		dword_5d4594_1049864 = 0
	}
}

func nox_xxx_wndGetHandle_4676A0() uint32 {
	return uint32(uintptr(unsafe.Pointer(dword_5d4594_1062452)))
}

func sub_467740(a1 int32) int32 {
	dword_5d4594_1062488 = uint32(a1)
	return a1
}

func sub_467810(a1, a2 int32) int32 {
	if a1 < 0 || a2 < 0 || a1 >= 4 || a2 >= 20 {
		return 0
	}
	return int32(nox_client_inventory_grid_1050020[a2+NOX_INVENTORY_ROW_COUNT*a1].field_140)
}

func sub_467870(a1, a2 int32) *int8 {
	if a1 < 0 || a2 < 0 || a1 >= 4 || a2 >= 20 {
		return nil
	}
	return (*int8)(unsafe.Pointer(&nox_client_inventory_grid_1050020[a2+NOX_INVENTORY_ROW_COUNT*a1].field_4))
}

type playerStats4 struct {
	_         [2243]byte
	MaxMana   [4]byte
	MaxHealth [4]byte
}

func sub_4678B0() int32 {
	if dword_5d4594_1062480 == 0 {
		return 0
	}
	return int32((*nox_inventory_cell_t)(intPtr(int32(dword_5d4594_1062480))).field_4)
}

func sub_4678C0() int32 { return int32(dword_5d4594_1062488) }

func sub_46A4A0() int32 { return int32(dword_5d4594_1064868) }

func sub_4706A0() int32 {
	return bool2Cint(dword_5d4594_1090048 != nil && dword_5d4594_1090120 != 0)
}

func nox_xxx_playerGet_470A90() int32 { return int32(dword_5d4594_1096252) }

// The health (0) and mana (1) meters, at nox_windows_arr_1093036.

func sub_470C40(a1 int32) int32 {
	dword_5d4594_1096264 = uint32(a1)
	m := &nox_windows_arr_1093036[0]
	if a1 != 0 {
		res := memmap.Uint32(0x5D4594, 1091964)
		m.color_1 = uint32(res)
		m.color_2 = uint32(memmap.Uint32(0x5D4594, 1092992))
		return int32(res)
	}
	m.color_1 = dword_5d4594_1090284
	m.color_2 = dword_5d4594_1090280
	return int32(dword_5d4594_1090280)
}

func nox_xxx_cliSetTotalHealth_470C80(a1, a2 int32) int32 {
	if pl := intPtr(int32(dword_8531A0_2576)); pl != nil {
		binary.LittleEndian.PutUint32((*playerStats4)(pl).MaxHealth[:], uint32(a2))
	}
	nox_windows_arr_1093036[0].field_2 = uint32(a2)
	nox_windows_arr_1093036[0].field_1 = uint32(a1)
	dword_5d4594_1096260 = 32
	return a1
}

func sub_470CB0(a1 int32) int32 {
	nox_windows_arr_1093036[0].field_1 = uint32(a1)
	return a1
}

func sub_470CC0() int32 { return int32(nox_windows_arr_1093036[0].field_1) }

func sub_470CD0() int32 { return int32(nox_windows_arr_1093036[0].field_2) }

func nox_xxx_cliSetManaAndMax_470CE0(a1, a2 int32) int32 {
	if pl := intPtr(int32(dword_8531A0_2576)); pl != nil {
		binary.LittleEndian.PutUint32((*playerStats4)(pl).MaxMana[:], uint32(a2))
	}
	nox_windows_arr_1093036[1].field_2 = uint32(a2)
	nox_windows_arr_1093036[1].field_1 = uint32(a1)
	dword_5d4594_1096260 = 32
	return a1
}

func nox_xxx_cliSetMana_470D10(a1 int32) int32 {
	nox_windows_arr_1093036[1].field_1 = uint32(a1)
	return a1
}

func nox_xxx_cliGetMana_470DD0() int32 { return int32(nox_windows_arr_1093036[1].field_1) }

func nox_client_mapZoomIn_4724E0() {
	nox_xxx_minimap_587000_149232 -= 10
	if int32(nox_xxx_minimap_587000_149232) < 500 {
		nox_xxx_minimap_587000_149232 = 500
	}
}

func nox_client_mapZoomOut_472500() {
	nox_xxx_minimap_587000_149232 += 10
	if nox_xxx_minimap_587000_149232 > 4000 {
		nox_xxx_minimap_587000_149232 = 4000
	}
}

func nox_xxx_cliSetMinimapZoom_472520(a1 int32) int32 {
	nox_xxx_minimap_587000_149232 = uint32(a1)
	return a1
}
