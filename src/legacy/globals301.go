package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME5_2.h"
#include "client__drawable__drawable.h"
#include "client__gui__guiinv.h"
#include "client__gui__guijourn.h"
#include "client__gui__guimeter.h"
#include "client__gui__guispell.h"
#include "common__magic__speltree.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_587000_136184;
extern uint64_t qword_581450_9544;
extern uint32_t dword_5d4594_1049484;
extern uint32_t dword_5d4594_1049500;
extern uint32_t dword_5d4594_1049512;
extern uint32_t dword_5d4594_1049796_inventory_click_column_index;
extern uint32_t dword_5d4594_1049800_inventory_click_row_index;
extern uint32_t dword_5d4594_1049844;
extern uint32_t dword_5d4594_1049856;
extern uint32_t dword_5d4594_1049864;
extern uint32_t array_5D4594_1049872[9];
extern uint32_t dword_5d4594_1049976;
extern uint32_t dword_5d4594_1049992;
extern uint32_t dword_5d4594_1049996;
extern uint32_t dword_5d4594_1050008;
extern nox_window* dword_5d4594_1062452;
extern uint32_t dword_5d4594_1062456;
extern uint32_t dword_5d4594_1062468;
extern uint32_t dword_5d4594_1062480;
extern uint32_t dword_5d4594_1062488;
extern uint32_t dword_5d4594_1062492;
extern uint32_t dword_5d4594_1062508;
extern uint32_t dword_5d4594_1062512;
extern uint32_t dword_5d4594_1062516;
extern uint32_t dword_5d4594_1062520;
extern uint32_t dword_5d4594_1062524;
extern uint32_t dword_5d4594_1062528;
extern uint32_t dword_5d4594_1062552;
extern uint32_t dword_5d4594_1062556;
extern uint32_t dword_5d4594_1062560;
extern uint32_t dword_5d4594_1062564;
extern uint32_t dword_5d4594_1063636;
extern nox_window* nox_win_unk5;
extern void* nox_xxx_aClosewoodengat_587000_133480;
extern int nox_win_width;
extern int nox_win_height;
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_blue_2650684;
extern uint32_t nox_color_yellow_2589772;
extern nox_inventory_cell_t nox_client_inventory_grid_1050020[NOX_INVENTORY_CELLS_MAX];

static int c301_call94(void* win, int msg, int a3, int a4) {
	return nox_window_call_field_94_fnc((nox_window*)win, msg, a3, a4, "globals301.go", 0);
}
static int c301_is_lightng(uint32_t fn) {
	return (void*)(uintptr_t)fn == (void*)nox_xxx_lightngEffect_4E06F0;
}
static int c301_is_fire(uint32_t fn) {
	return (void*)(uintptr_t)fn == (void*)nox_xxx_fireEffect_4E0550;
}
static int c301_is_4E0380(uint32_t fn) {
	return (void*)(uintptr_t)fn == (void*)sub_4E0380;
}
static void c301_call_draw_300(uint32_t dr, void* vp) {
	void (*fn)(void*, uint32_t) = (void (*)(void*, uint32_t))((nox_drawable*)(uintptr_t)dr)->draw_func;
	fn(vp, dr);
}
static void c301_setup_inv_windows() {
	nox_window_set_all_funcs(dword_5d4594_1062452, 0, nox_xxx_movEax1Sub_4661C0, 0);
	nox_window* v0 = nox_window_new(dword_5d4594_1062452, 8, 0, 224, nox_win_width, 40, 0);
	nox_window_set_all_funcs(v0, nox_xxx_XorEaxEaxSub_464BA0, nox_xxx_movEax1Sub_4661C0, nox_xxx_inventroryOnHovewerSub_4667E0);
	nox_window* w456 = nox_window_new(dword_5d4594_1062452, 40, 0, 0, 563, 224, sub_466220);
	dword_5d4594_1062456 = (uint32_t)(uintptr_t)w456;
	nox_window_set_all_funcs(w456, sub_464BD0, nox_xxx_inventoryDrawAllMB_463430, sub_466620);
	w456->draw_data.style |= 0x100;
	nox_window* w472 = nox_window_new(dword_5d4594_1062452, 40, 0, 0, 1, 1, 0);
	*getMemU32Ptr(0x5D4594, 1062472) = (uint32_t)(uintptr_t)w472;
	nox_window_set_all_funcs(w472, sub_464BD0, nox_xxx_movEax1Sub_4661C0, 0);
	nox_window* w468 = nox_window_new(w456, 40, 173, 174, 50, 50, 0);
	dword_5d4594_1062468 = (uint32_t)(uintptr_t)w468;
	nox_window_set_all_funcs(w468, sub_464770, sub_4625D0, sub_4661D0);
	w468->draw_data.style |= 0x100;
}
static void c301_setup_unk5_funcs() {
	nox_window_set_all_funcs(nox_win_unk5, nox_xxx_inventoryWndProc_464BB0, nox_xxx_inventoryDrawProc_466580, 0);
}
static void c301_setup_inv_toggle_btn() {
	nox_window* v5 = nox_window_new(nox_win_unk5, 8, 5, 11, 28, 29, 0);
	nox_window_set_all_funcs(v5, sub_466550, nox_xxx_movEax1Sub_4661C0, sub_466160);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_cliPrepareGameplay1_460E60
func nox_xxx_cliPrepareGameplay1_460E60() C.int {
	if C.sub_460D40() != 0 {
		C.sub_460D50()
	}
	res := C.nox_xxx_quickBarCreate_45E190()
	if res != 0 {
		sub_460EA0(C.nox_client_getRenderGUI())
		return 1
	}
	return 0
}

//export sub_460EA0
func sub_460EA0(a1 C.int) C.int {
	return C.sub_460B90(a1)
}

//export sub_461010
func sub_461010() {
	if C.dword_5d4594_1049484 == 0 {
		return
	}
	C.nox_window_set_hidden((*C.nox_window)(u32Ptr(memmap.Uint32(0x5D4594, 1048148))), 1)
	C.nox_window_set_hidden((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1049512))), 0)
	C.sub_46AE10(C.int(C.dword_5d4594_1049500), 0)
	C.nox_xxx_clientPlaySoundSpecial_452D80(797, 100)
	C.dword_5d4594_1049484 = 0
}

//export sub_461060
func sub_461060() {
	if C.dword_5d4594_1049484 == 1 {
		sub_461010()
		return
	}
	if memmap.Uint32(0x5D4594, 1049476) == 1 {
		C.nox_xxx_quickBarClose_4606B0()
	}
	C.nox_window_set_hidden((*C.nox_window)(u32Ptr(memmap.Uint32(0x5D4594, 1048148))), 0)
	C.nox_window_set_hidden((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1049512))), 1)
	C.sub_46AE10(C.int(C.dword_5d4594_1049500), 1)
	C.nox_xxx_clientPlaySoundSpecial_452D80(796, 100)
	C.dword_5d4594_1049484 = 1
}

//export nox_xxx_netAbilityRewardCli_4611E0
func nox_xxx_netAbilityRewardCli_4611E0(a1 C.int, a2 C.int, a3 *C.char) {
	if a1 >= 1 && a1 < 6 {
		for i := 1; i < len(abilityButtons()); i++ {
			button := &abilityButtons()[i]
			if button.ID == uint32(a1) && button.Level != uint32(a2) {
				if bool(C.nox_common_gameFlags_check_40A5C0(2)) && C.dword_8531A0_2576 != 0 {
					AsPlayerP(unsafe.Pointer(uintptr(C.dword_8531A0_2576))).SpellLvl[a1] = uint32(a2)
				}
				button.Level = uint32(a2)
				if a2 != 0 {
					C.nox_xxx_abilityReward_45D290(a1, a3, C.int(uintptr(unsafe.Pointer(a3))))
				}
			}
		}
	}
}

//export nox_xxx_buttonFindFirstEmptySlot_461250
func nox_xxx_buttonFindFirstEmptySlot_461250() C.int {
	base := (*quickBar)(C.nox_xxx_aClosewoodengat_587000_133480)
	start := int32(base.Selected)
	v0 := start
	for {
		for v1 := int32(0); v1 < 5; v1++ {
			if base.Rows[v0][v1].Spell == 0 {
				C.nox_xxx_clientUpdateButtonRow_45E110(C.int(v0))
				return C.int(v1)
			}
		}
		v0++
		if v0 >= 5 {
			v0 = 0
		}
		if v0 == start {
			break
		}
	}
	return -1
}

//export sub_461B50
func sub_461B50() *C.uchar {
	const rowCnt = int(C.NOX_INVENTORY_ROW_COUNT)
	grid := &C.nox_client_inventory_grid_1050020
	for v0 := 0; v0 < rowCnt-1; v0++ {
		for v2 := 0; v2 < 4; v2++ {
			dstIdx := v0 + rowCnt*v2
			if grid[dstIdx].field_140 == 0 {
				// Find next non-empty cell starting from (v0, v2)
				v3 := v0
				v4 := v2
				found := false
				for v3 < 20 {
					if v3 != v0 {
						v4 = 0
					}
					for v4 < 4 {
						if grid[v3+rowCnt*v4].field_140 != 0 {
							found = true
							break
						}
						v4++
					}
					if found {
						break
					}
					v3++
				}
				if !found {
					var last *C.uchar
					for j := v0; j < rowCnt-1; j++ {
						startCol := 0
						if j == v0 {
							startCol = v2
						}
						for c := startCol; c < 4; c++ {
							idx := j + rowCnt*c
							grid[idx].field_132 = 0
							grid[idx].field_136 = 0
							last = (*C.uchar)(unsafe.Pointer(&grid[idx].field_136))
						}
					}
					return last
				}
				v5 := v3 + rowCnt*v4
				v7 := unsafe.Pointer(grid[v5].field_0)
				v30 := AsDrawableP(v7).TypeIDVal
				mergedAll := false
				if uint32(AsDrawableP(v7).ObjClass)&0x4000000 == 0 {
					for v23 := 0; v23 < rowCnt-1; v23++ {
						v10 := 0
						for v10 < 4 {
							candIdx := v23 + rowCnt*v10
							if grid[candIdx].field_140 != 0 && grid[candIdx].field_140 != 32 &&
								AsDrawableP(unsafe.Pointer(grid[candIdx].field_0)).TypeIDVal == v30 &&
								!(v10 == v4 && v23 == v3) {
								break
							}
							v10++
						}
						if v10 < 4 {
							v11 := v23 + rowCnt*v10
							v12 := int(grid[v11].field_140)
							i := int(grid[v5].field_140)
							dstItems := unsafe.Slice((*uint32)(unsafe.Pointer(&grid[v11].field_4)), 33)
							srcItems := unsafe.Slice((*uint32)(unsafe.Pointer(&grid[v5].field_4)), 33)
							for i > 0 && v12 != 32 {
								i--
								dstItems[v12] = srcItems[i]
								v12++
							}
							grid[v11].field_140 = C.uint8_t(v12)
							if i <= 0 {
								grid[v5].field_140 = 0
								C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(unsafe.Pointer(grid[v5].field_0)))
								grid[v5].field_0 = nil
								v2--
								mergedAll = true
								break
							}
							grid[v5].field_140 = C.uint8_t(i)
						}
					}
				}
				if !mergedAll {
					grid[dstIdx] = grid[v5]
					if grid[dstIdx].field_136 != 0 {
						C.dword_5d4594_1062480 = C.uint32_t(uintptr(unsafe.Pointer(&grid[dstIdx])))
					}
					grid[v5].field_140 = 0
					grid[v5].field_0 = nil
					grid[v5].field_132 = 0
				}
			}
		}
	}
	return (*C.uchar)(unsafe.Pointer(&grid[rowCnt-1].field_136))
}

//export sub_4626C0
func sub_4626C0(a1 C.int) C.double {
	if a1 == 0 {
		return 0.0
	}
	dr := AsDrawableP(intPtr(a1))
	if uint32(dr.ObjClass)&0x13001000 == 0 {
		return 0.0
	}
	u := dr.UnionEffect()
	for _, p := range [2]uint32{u.Field_110, u.Field_111} {
		if p != 0 {
			mod := (*server.ModifierEff)(u32Ptr(p))
			if C.c301_is_lightng(C.uint32_t(uintptr(mod.AttackPreHit52.Fnc))) != 0 {
				return C.double(mod.AttackPreHit52.Valf)
			}
		}
	}
	return 0.0
}

//export sub_462700
func sub_462700(a1 C.int) C.double {
	if a1 == 0 {
		return 0.0
	}
	dr := AsDrawableP(intPtr(a1))
	if uint32(dr.ObjClass)&0x13001000 == 0 {
		return 0.0
	}
	u := dr.UnionEffect()
	for _, p := range [2]uint32{u.Field_110, u.Field_111} {
		if p != 0 {
			mod := (*server.ModifierEff)(u32Ptr(p))
			if C.c301_is_fire(C.uint32_t(uintptr(mod.AttackPreHit52.Fnc))) != 0 {
				return C.double(mod.AttackPreHit52.Valf)
			}
		}
	}
	return 0.0
}

//export sub_4633B0
func sub_4633B0(a1 C.int, a2 *C.float, a3 *C.float) C.int {
	dr := AsDrawableP(intPtr(a1))
	res := a1
	*a2 = C.float(dr.Field_73_1)
	*a3 = C.float(dr.Field_73_2)
	if uint32(dr.ObjClass)&0x13001000 != 0 {
		if p := dr.UnionEffect().Field_109; p != 0 {
			mod := (*server.ModifierEff)(u32Ptr(p))
			if C.c301_is_4E0380(C.uint32_t(uintptr(mod.Defend76.Fnc))) != 0 {
				scale := float64(mod.Defend76.Valf)
				v5 := float32(float64(*a2) * scale)
				*a2 = C.float(int32(v5))
				v6 := float32(float64(*a3) * scale)
				res = C.int(int32(v6))
				*a3 = C.float(res)
			}
		}
	}
	return res
}

//export nox_xxx_inventoryDrawAllMB_463430
func nox_xxx_inventoryDrawAllMB_463430(a1 C.int) C.int {
	p1 := intPtr(a1)
	C.nox_window_setPos_46A9B0((*C.nox_window)(p1).parent, 0, C.int(C.dword_587000_136184))
	var vx, vy C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(p1), &vx, &vy)
	v16 := C.int2{field_0: C.int(vx), field_4: C.int(vy)}
	C.nox_xxx_guiFontHeightMB_43F320(nil)

	v3 := int32(v16.field_0) + 10
	v4 := int32(v16.field_4) + 234
	mask := memmap.Uint32(0x5D4594, 1062540)
	for v2 := uint32(0); v2 < 32; v2++ {
		if mask&(1<<v2) != 0 && v2 != 31 && v2 != 30 {
			v5 := C.nox_xxx_getEnchantSpell_424920(C.int(v2))
			v6 := C.nox_xxx_spellIcon_424A90(v5)
			C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(v6), C.int(v3), C.int(v4))
			v3 += 35
		}
	}
	bmask := memmap.Uint8(0x5D4594, 1062536)
	for v7 := uint32(0); v7 < 6; v7++ {
		if bmask&(1<<v7) != 0 {
			v8 := C.sub_413420(C.char(1 << v7))
			C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(intPtr(v8)), C.int(v3), C.int(v4))
			v3 += 35
		}
	}
	var v17 [16]C.wchar2_t
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && C.dword_5d4594_1050008 != 0 {
		v4 += 5
		v3 += 6
		anim := (*ImageRefAnim)(AsImageRefP(u32Ptr(uint32(C.dword_5d4594_1050008))).Field_24)
		cnt := uint32(anim.ImagesSz)
		img := anim.Images()[gameFrame()%cnt]
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(img)), C.int(v3-58), C.int(v4-53))
		c301_swprintf_xd(&v17[0], C.int(memmap.Uint32(0x5D4594, 1050012)))
		C.nox_xxx_drawSetTextColor_434390(C.int(memmap.Int32(0x852978, 0)))
		C.nox_xxx_drawString_43F6E0(u32Ptr(uint32(C.dword_5d4594_1063636)), &v17[0], C.int(v3+20), C.int(v4+9))
		*memmap.PtrUint32(0x5D4594, 1049812) = uint32(v3 - 30)
		*memmap.PtrUint32(0x5D4594, 1049816) = uint32(v4 - 20)
		*memmap.PtrUint32(0x5D4594, 1049820) = uint32(v3 + 30)
		*memmap.PtrUint32(0x5D4594, 1049824) = uint32(v4 + 20)
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && C.sub_4BFD30() != 0 {
		v9 := v4 + 5
		v10 := v3 + 66
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1050004))), C.int(v10-64), C.int(v9-58))
		*memmap.PtrUint32(0x5D4594, 1049828) = uint32(v10 - 30)
		*memmap.PtrUint32(0x5D4594, 1049832) = uint32(v9 - 20)
		*memmap.PtrUint32(0x5D4594, 1049836) = uint32(v10 + 30)
		*memmap.PtrUint32(0x5D4594, 1049840) = uint32(v9 + 20)
	}
	if memmap.Uint8(0x5D4594, 1049868) != 0 {
		v11 := int32(v16.field_4) + 13
		v12 := int32(v16.field_0) + 254
		if int32(v16.field_4)+163 > 0 {
			C.nox_xxx_wndDraw_49F7F0()
			C.nox_client_copyRect_49F6F0(C.int(v12), C.int(v11), 260, 150)
			if b := memmap.Uint8(0x5D4594, 1049869); b != 0 {
				if b == 1 {
					C.nox_xxx_guiDrawJournal_469D40(C.int(v12), C.int(v11), C.int(C.dword_5d4594_1062512))
				}
			} else {
				nox_xxx_guiDrawInventoryTray_4643B0(C.int(v12), C.int(v11))
			}
			C.sub_49F860()
		}
		if C.dword_5d4594_1049864 == 5 {
			C.sub_4627F0((*C.uint32_t)(unsafe.Pointer(&v16)))
			C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049912))), v16.field_0, v16.field_4)
		} else {
			if b := memmap.Uint8(0x5D4594, 1049870); b != 0 {
				if b == 1 {
					C.nox_client_makePlayerStatsDlg_463880(&v16.field_0)
					C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049912))), v16.field_0, v16.field_4)
				}
			} else {
				C.sub_4BF7E0((*C.uint32_t)(unsafe.Pointer(&v16)))
				C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049908))), v16.field_0, v16.field_4)
			}
			C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
			C.nox_xxx_drawStringWrap_43FAF0(nil, (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1062588)), v16.field_0+13, v16.field_4+17, 196, 0)
		}
	}
	if memmap.Uint8(0x5D4594, 1049868) == 1 {
		v14 := int32(C.dword_587000_136184) + 64
		if v14 > 0 {
			v14 = 0
			*memmap.PtrUint8(0x5D4594, 1049868) = 2
		}
		C.dword_587000_136184 = C.uint32_t(v14)
	} else if memmap.Uint8(0x5D4594, 1049868) == 3 {
		v13 := int32(C.dword_587000_136184) - 32
		if v13 <= -225 {
			v13 = -225
			*memmap.PtrUint8(0x5D4594, 1049868) = 0
			if b := memmap.Uint8(0x5D4594, 1049869); b != 0 {
				if b == 1 {
					C.dword_5d4594_1062520 = C.dword_5d4594_1062512
				}
			} else {
				C.dword_5d4594_1062516 = C.dword_5d4594_1062512
			}
			*memmap.PtrUint8(0x5D4594, 1049869) = 0
			C.dword_5d4594_1062512 = C.dword_5d4594_1062516
			w508 := u32Ptr(uint32(C.dword_5d4594_1062508))
			C.c301_call94(w508, 16395, 0, 850)
			sliderMax := (*gui.SliderData)((*C.nox_window)(w508).widget_data).Max
			C.c301_call94(w508, 16394, C.int(sliderMax-uint32(C.dword_5d4594_1062512)), 0)
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1062528), 0)
			C.sub_46AEC0(C.int(C.dword_5d4594_1062528), C.int(C.dword_5d4594_1049976))
			C.nox_xxx_wndSetID_46B080((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1062528))), 9105)
			*memmap.PtrUint8(0x5D4594, 1049870) = 0
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1062524), C.int(C.dword_5d4594_1049992))
			C.sub_46AEC0(C.int(C.dword_5d4594_1062524), C.int(C.dword_5d4594_1049996))
			C.nox_xxx_wndSetID_46B080((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1062524))), 9107)
			C.nox_window_set_hidden((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1062468))), 0)
		}
		C.dword_587000_136184 = C.uint32_t(v13)
	}
	if C.sub_467C80() != 0 && C.nox_xxx_playerAnimCheck_4372B0() != 0 {
		C.sub_467C10()
	}
	return 1
}

//export nox_xxx_guiDrawInventoryTray_4643B0
func nox_xxx_guiDrawInventoryTray_4643B0(a1 C.int, a2 C.int) C.int {
	const rowCnt = int(C.NOX_INVENTORY_ROW_COUNT)
	font := u32Ptr(uint32(C.dword_5d4594_1063636))
	var wideStr [16]C.wchar2_t
	var v24, v26 C.int
	C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049928))), a1, a2)
	C.nox_itow(C.int(C.dword_5d4594_1062552), &wideStr[0], 10)
	C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_yellow_2589772))
	C.nox_xxx_drawGetStringSize_43F840(font, &wideStr[0], &v24, nil, 0)
	C.nox_xxx_drawString_43F6E0(font, &wideStr[0], a1-v24+43, a2+36)
	if C.dword_5d4594_1049864 == 5 {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049932))), a1, a2+50)
	}
	if C.sub_473670() != 0 {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049936))), a1, a2+100)
	}

	grid := &C.nox_client_inventory_grid_1050020
	v3 := int32(a1) + 60
	v5 := int32(a2) - int32(C.dword_5d4594_1062512)
	q9544 := math.Float64frombits(uint64(C.qword_581450_9544))
	result := int32(a2) + 150
	for v20 := 0; v20 < rowCnt-1; v20++ {
		if v5 > int32(a2)-50 {
			v6 := v3
			C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, uintptr(1049916+4*(v20%3))))), C.int(v3), C.int(v5))
			for col := 0; col < 4; col++ {
				cell := &grid[v20+rowCnt*col]
				if cell.field_140 != 0 && cell.field_0 != nil {
					v7 := unsafe.Pointer(cell.field_0)
					v21 := 0
					C.nox_client_drawEnableAlpha_434560(1)
					C.nox_client_drawSetAlpha_434580(0x40)
					v8 := float64(AsDrawableP(v7).Field_73_1)
					v9 := float64(AsDrawableP(v7).Field_73_2)
					var v10 uint32 = 0x80000000
					if v8 < v9*memmap.Float64(0x581450, 9608) {
						v10 = memmap.Uint32(0x85B3FC, 940)
					} else if v8 < v9*q9544 {
						v10 = uint32(C.nox_color_yellow_2589772)
					}
					if v10 != 0x80000000 {
						C.nox_client_drawSetColor_434460(C.int(v10))
						C.nox_client_drawRectFilledOpaque_49CE30(C.int(v6), C.int(v5), 50, 50)
					}
					C.nox_client_drawSetAlpha_434580(0x80)
					if cell.field_132 != 0 {
						C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049964))), C.int(v6), C.int(v5))
					} else if cell.field_136 != 0 {
						C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049968))), C.int(v6), C.int(v5))
					} else if uint32(cell.field_4) == uint32(C.dword_5d4594_1062488) && C.dword_5d4594_1062480 != 0 {
						v12 := *(*unsafe.Pointer)(u32Ptr(uint32(C.dword_5d4594_1062480)))
						if v12 != nil && uint32(AsDrawableP(v12).ObjClass)&0x1000000 != 0 && uint8(AsDrawableP(v12).ObjSubClass)&0xC != 0 {
							C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049968))), C.int(v6), C.int(v5))
						}
					}
					C.nox_client_drawEnableAlpha_434560(0)
					AsDrawableP(v7).PosVec.Y = int(uint32(v5 + 25))
					AsDrawableP(v7).PosVec.X = int(uint32(v6 + 25))
					C.c301_call_draw_300(C.uint32_t(uintptr(v7)), memmap.PtrOff(0x5D4594, 1049732))
					if C.dword_5d4594_1049864 == 6 {
						if uint32(AsDrawableP(v7).ObjClass)&0x13001000 != 0 && uint32(AsDrawableP(v7).ObjClass)&0x1000 == 4096 {
							v13 := int16(drawableEffectWords(v7)[9])
							if int16(drawableEffectWords(v7)[8]) < v13 && v13 != 0 {
								v21 = 1
							}
						}
						v14 := int16(AsDrawableP(v7).Field_73_2)
						if (int16(AsDrawableP(v7).Field_73_1) == v14 || v14 == 0) && v21 == 0 {
							C.nox_client_drawRectFilledAlpha_49CF10(C.int(v6), C.int(v5), 50, 50)
						}
					}
					if cell.field_140 > 1 {
						c301_swprintf_d(&wideStr[0], C.int(cell.field_140))
						C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_white_2523948))
						C.nox_xxx_drawString_43F6E0(font, &wideStr[0], C.int(v6+6), C.int(v5+6))
					}
					if uint32(AsDrawableP(v7).ObjClass)&0x13001000 != 0 {
						v15 := int16(drawableEffectWords(v7)[8])
						if v15 >= 0 {
							c301_swprintf_d(&wideStr[0], C.int(v15))
							C.nox_xxx_drawSetTextColor_434390(C.int(C.nox_color_blue_2650684))
							C.nox_xxx_drawGetStringSize_43F840(font, &wideStr[0], &v26, nil, 0)
							C.nox_xxx_drawString_43F6E0(font, &wideStr[0], C.int(v6-int32(v26)+44), C.int(v5+6))
						}
					}
				}
				v6 += 50
			}
		}
		v5 += 50
		result = int32(a2) + 150
		if v5 > result {
			break
		}
	}
	return C.int(result)
}

//export sub_464770
func sub_464770(a1 C.int, a2 C.int, a3 C.uint) C.int {
	if C.dword_5d4594_1049864 == 6 {
		return 1
	}
	switch a2 {
	case 5, 8:
		return 1
	case 6:
		w456 := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1062456)))
		dragged := memmap.Uint32(0x5D4594, 1049848)
		if dragged != 0 {
			if bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(w456)), C.int(uint16(a3)), C.int(a3>>16))) {
				col := C.int(C.dword_5d4594_1049796_inventory_click_column_index)
				row := C.int(C.dword_5d4594_1049800_inventory_click_row_index)
				dragPtr := u32Ptr(dragged)
				if C.dword_5d4594_1049856 != 0 {
					if uint32(AsDrawableP(dragPtr).ObjClass)&0x1001000 != 0 {
						if C.dword_5d4594_1062480 != 0 {
							C.nox_client_invAlterWeapon_4672C0()
						} else {
							C.dword_5d4594_1062492 = C.uint32_t(dragged)
							C.nox_xxx_clientDequip_464B70(C.int(dragged))
						}
					}
				} else {
					cell := &C.nox_client_inventory_grid_1050020[int(row)+int(C.NOX_INVENTORY_ROW_COUNT)*int(col)]
					if uint32(AsDrawableP(dragPtr).ObjClass)&0x1001000 == 0 || cell.field_132 != 0 {
						C.sub_4649B0(C.int(dragged), col, row)
					} else {
						if C.nox_xxx_ammoCheck_415880(C.int(AsDrawableP(dragPtr).TypeIDVal)) == 2 {
							v4 := C.sub_461600(C.sub_415840(4))
							v6 := C.sub_461600(C.sub_415840(8))
							if v4 == 0 && v6 == 0 {
								C.sub_4649B0(C.int(dragged), col, row)
								C.nox_xxx_cursorResetDraggedItem_4776A0()
								if C.dword_5d4594_1049856 == 0 {
									C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(u32Ptr(memmap.Uint32(0x5D4594, 1049848))))
								}
								*memmap.PtrUint32(0x5D4594, 1049848) = 0
								C.dword_5d4594_1049856 = 0
								return 1
							}
						}
						if C.dword_5d4594_1062480 != 0 {
							(*C.nox_inventory_cell_t)(u32Ptr(uint32(C.dword_5d4594_1062480))).field_136 = 0
						}
						C.sub_4649B0(C.int(dragged), col, row)
						C.nox_xxx_clientSetAltWeapon_461550(C.int(uintptr(unsafe.Pointer(cell))))
						(*C.nox_inventory_cell_t)(u32Ptr(uint32(C.dword_5d4594_1062480))).field_136 = 1
					}
				}
			}
			C.nox_xxx_cursorResetDraggedItem_4776A0()
			if C.dword_5d4594_1049856 == 0 {
				C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(u32Ptr(memmap.Uint32(0x5D4594, 1049848))))
			}
			*memmap.PtrUint32(0x5D4594, 1049848) = 0
			C.dword_5d4594_1049856 = 0
		}
		C.nox_xxx_wndClearCaptureMain_46ADE0(w456)
		return 1
	case 7:
		if C.dword_5d4594_1062480 != 0 {
			C.nox_client_invAlterWeapon_4672C0()
		}
		return 1
	default:
		return 0
	}
}

//export nox_xxx_clientTradeMB_4657E0
func nox_xxx_clientTradeMB_4657E0(a1 *C.uint32_t) C.char {
	pt := (*C.int2)(unsafe.Pointer(a1))
	v1 := C.nox_xxx_pointInRect_4281F0(pt, (*C.int4)(memmap.PtrOff(0x587000, 136352)))
	if v1 == 0 {
		return 0
	}
	i := (int32(pt.field_4)+int32(C.dword_5d4594_1062512)-13)/50 + int32(C.NOX_INVENTORY_ROW_COUNT)*((int32(pt.field_0)-314)/50)
	cell := &C.nox_client_inventory_grid_1050020[i]
	n := cell.field_140
	if n == 0 {
		return 0
	}
	items := unsafe.Slice((*uint32)(unsafe.Pointer(&cell.field_4)), int(n))
	return C.char(C.nox_xxx_clientTrade_465870(C.short(items[n-1])))
}

//export sub_4658A0
func sub_4658A0(a1 C.int, a2 *C.int2) {
	if memmap.Uint8(0x5D4594, 1049868) != 2 {
		return
	}
	if C.nox_xxx_pointInRect_4281F0(a2, (*C.int4)(memmap.PtrOff(0x587000, 136336))) != 0 {
		*memmap.PtrUint32(0x5D4594, 1049848) = uint32(C.array_5D4594_1049872[C.sub_465990((*C.uint32_t)(unsafe.Pointer(a2)))])
		C.dword_5d4594_1049856 = 1
	} else {
		C.dword_5d4594_1049856 = 0
		if C.nox_xxx_pointInRect_4281F0(a2, (*C.int4)(memmap.PtrOff(0x587000, 136368))) != 0 {
			if (int32(a2.field_4)-13)/50 == 2 {
				C.nox_client_toggleMap_473610()
			}
		} else if C.nox_xxx_pointInRect_4281F0(a2, (*C.int4)(memmap.PtrOff(0x587000, 136352))) != 0 {
			col := (int32(a2.field_0) - 314) / 50
			row := (int32(a2.field_4) + int32(C.dword_5d4594_1062512) - 13) / 50
			C.dword_5d4594_1049796_inventory_click_column_index = C.uint32_t(col)
			C.dword_5d4594_1049800_inventory_click_row_index = C.uint32_t(row)
			if C.sub_464B40(C.int(col), C.int(row)) != 0 {
				C.nox_xxx_cliInventorySpriteUpd_465A30()
			}
		}
	}
}

//export nox_xxx_clientKeyEquip_465C30
func nox_xxx_clientKeyEquip_465C30(a1 C.int, a2 C.int) C.int {
	C.dword_5d4594_1049796_inventory_click_column_index = C.uint32_t(a1)
	C.dword_5d4594_1049800_inventory_click_row_index = C.uint32_t(a2)
	C.nox_xxx_cliInventorySpriteUpd_465A30()
	C.nox_xxx_clientEquip_4623B0(C.int(memmap.Int32(0x5D4594, 1049848)))
	return C.sub_4649B0(C.int(memmap.Int32(0x5D4594, 1049848)), a1, a2)
}

//export sub_465CD0
func sub_465CD0(a1 *C.uint32_t, a2 C.int, a3 C.int, a4 C.int) {
	if a4 == 0 {
		return
	}
	var v7 C.int2
	C.sub_473970((*C.int2)(unsafe.Pointer(a1)), &v7)
	v5 := unsafe.Pointer(C.sub_461EF0(a2))
	if v5 == nil {
		return
	}
	v6 := 4
	for v4 := int32(a4); v4 != 0; v4-- {
		cell := *(**C.nox_inventory_cell_t)(v5)
		p := unsafe.Pointer(cell)
		*memmap.PtrUint32(0x5D4594, 1049848) = uint32(uintptr(p))
		cell.field_128 = C.uint32_t(unsafe.Slice((*uint32)(p), int(a4)+1)[v6/4])
		if C.sub_4C12C0() == 0 {
			C.nox_xxx_clientDrop_465BE0(&v7)
		}
		v6 += 4
		*memmap.PtrUint32(0x5D4594, 1049848) = 0
	}
}

//export sub_465DE0
func sub_465DE0(a1 C.int) C.int {
	C.dword_5d4594_1049844 = C.uint32_t(a1)
	return C.nox_xxx_j_inventoryNameSignInit_467460()
}

//export nox_xxx_wndCreateInventoryMB_465E00
func nox_xxx_wndCreateInventoryMB_465E00() C.int {
	C.nox_xxx_inventoryLoadImages_467050()
	C.nox_xxx_inventoryNameSignInit_4671E0()
	csSmall := C.CString("small")
	C.dword_5d4594_1063636 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_guiFontPtrByName_43F360(csSmall))))
	C.free(unsafe.Pointer(csSmall))
	*memmap.PtrUint32(0x5D4594, 1049732) = 0
	*memmap.PtrUint32(0x5D4594, 1049736) = 0
	*memmap.PtrUint32(0x5D4594, 1049740) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1049744) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1049764) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1049768) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1049748) = 0
	*memmap.PtrUint32(0x5D4594, 1049752) = 0
	C.dword_5d4594_1062452 = C.nox_window_new(nil, 552, 0, 0, 563, 264, nil)
	C.c301_setup_inv_windows()
	if C.sub_466950(C.int(C.dword_5d4594_1062456)) == 0 {
		return 0
	}
	if C.sub_466C40(C.int(C.dword_5d4594_1062456)) == 0 {
		return 0
	}
	if C.sub_466ED0(C.int(C.dword_5d4594_1062456)) == 0 {
		return 0
	}
	C.nox_win_unk5 = C.nox_window_new(nil, 0x408|C.NOX_WIN_LAYER_BACK, -1, C.nox_win_height-127, 111, 127, nil)
	if C.nox_win_unk5 == nil {
		return 0
	}
	C.c301_setup_unk5_funcs()
	csCW := C.CString("CurrentWeapon")
	v3 := C.nox_xxx_gLoadImg_42F970(csCW)
	C.free(unsafe.Pointer(csCW))
	C.nox_xxx_wndSetIcon_46AE60(C.int(uintptr(unsafe.Pointer(C.nox_win_unk5))), C.int(uintptr(unsafe.Pointer(v3))))
	csCWL := C.CString("CurrentWeaponLit")
	v4 := C.nox_xxx_gLoadImg_42F970(csCWL)
	C.free(unsafe.Pointer(csCWL))
	C.nox_xxx_wndSetIconLit_46AEA0(C.int(uintptr(unsafe.Pointer(C.nox_win_unk5))), C.int(uintptr(unsafe.Pointer(v4))))
	C.nox_xxx_wndSetOffsetMB_46AE40(C.int(uintptr(unsafe.Pointer(C.nox_win_unk5))), -1, 0)
	C.nox_win_init_cur_weapon(C.nox_win_unk5, 24, 51, 53, 53)
	C.sub_471160(C.int(uintptr(unsafe.Pointer(C.nox_win_unk5))), 79, 40, 20, 127)
	C.sub_470D70()
	C.c301_setup_inv_toggle_btn()
	C.memset(unsafe.Pointer(&C.nox_client_inventory_grid_1050020[0]), 0, C.sizeof_nox_inventory_cell_t*C.NOX_INVENTORY_CELLS_MAX)

	lookupTT := func(name string) C.int {
		cs := C.CString(name)
		r := C.nox_xxx_getTTByNameSpriteMB_44CFC0(cs)
		C.free(unsafe.Pointer(cs))
		return r
	}
	if C.dword_5d4594_1062560 == 0 {
		C.dword_5d4594_1062560 = C.uint32_t(lookupTT("Gold"))
		*memmap.PtrUint32(0x5D4594, 1049728) = uint32(lookupTT("QuestGoldPile"))
		*memmap.PtrUint32(0x5D4594, 1049724) = uint32(lookupTT("QuestGoldChest"))
	}
	const rowCnt = int(C.NOX_INVENTORY_ROW_COUNT)
	grid := &C.nox_client_inventory_grid_1050020
	grid[1*rowCnt-1].field_0 = C.nox_new_drawable_for_thing(C.int(C.dword_5d4594_1062560))
	if grid[rowCnt-1].field_0 != nil {
		grid[rowCnt-1].field_140 = 1
	}
	if C.dword_5d4594_1062564 == 0 {
		C.dword_5d4594_1062564 = C.uint32_t(lookupTT("Identify"))
	}
	grid[2*rowCnt-1].field_0 = C.nox_new_drawable_for_thing(C.int(C.dword_5d4594_1062564))
	if grid[2*rowCnt-1].field_0 != nil {
		grid[2*rowCnt-1].field_140 = 1
	}
	if C.dword_5d4594_1062556 == 0 {
		C.dword_5d4594_1062556 = C.uint32_t(lookupTT("AutoMap"))
	}
	grid[3*rowCnt-1].field_0 = C.nox_new_drawable_for_thing(C.int(C.dword_5d4594_1062556))
	if grid[3*rowCnt-1].field_0 != nil {
		grid[3*rowCnt-1].field_140 = 1
	}
	return C.int(C.dword_5d4594_1062456)
}

//export sub_466220
func sub_466220(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	w508 := u32Ptr(uint32(C.dword_5d4594_1062508))
	sliderMax := func() uint32 {
		return (*gui.SliderData)((*C.nox_window)(w508).widget_data).Max
	}
	if a2 == 16391 {
		switch C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))) {
		case 9102:
			v5 := int32(0)
			if d := int32(C.dword_5d4594_1062512) - 25; d >= 0 {
				v5 = d - d%50
			}
			C.dword_5d4594_1062512 = C.uint32_t(v5)
			C.c301_call94(w508, 16394, C.int(int32(sliderMax())-v5), 0)
			C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
			return 0
		case 9103:
			v6 := int32(C.dword_5d4594_1062512) + 50
			maxv := int32(sliderMax())
			var v7 int32
			if v6 <= maxv {
				v7 = v6 - v6%50
			} else {
				v7 = maxv
			}
			C.dword_5d4594_1062512 = C.uint32_t(v7)
			C.c301_call94(w508, 16394, C.int(maxv-v7), 0)
			C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
			return 0
		case 9105:
			v8 := int32(C.sub_469FA0()) - 150
			if C.dword_5d4594_1049864 == 5 {
				return 0
			}
			if v8 < 0 {
				v8 = 0
			}
			*memmap.PtrUint8(0x5D4594, 1049869) = 1
			C.dword_5d4594_1062516 = C.dword_5d4594_1062512
			C.dword_5d4594_1062512 = C.dword_5d4594_1062520
			C.c301_call94(w508, 16395, 0, C.int(v8))
			C.c301_call94(w508, 16394, C.int(sliderMax()-uint32(C.dword_5d4594_1062512)), 0)
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1062528), C.int(memmap.Int32(0x5D4594, 1049980)))
			C.sub_46AEC0(C.int(C.dword_5d4594_1062528), C.int(memmap.Int32(0x5D4594, 1049984)))
			C.nox_xxx_wndSetID_46B080((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1062528))), 9106)
			return 0
		case 9106:
			*memmap.PtrUint8(0x5D4594, 1049869) = 0
			C.dword_5d4594_1062520 = C.dword_5d4594_1062512
			C.dword_5d4594_1062512 = C.dword_5d4594_1062516
			C.c301_call94(w508, 16395, 0, 850)
			C.c301_call94(w508, 16394, C.int(sliderMax()-uint32(C.dword_5d4594_1062512)), 0)
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1062528), 0)
			C.sub_46AEC0(C.int(C.dword_5d4594_1062528), C.int(C.dword_5d4594_1049976))
			C.nox_xxx_wndSetID_46B080((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1062528))), 9105)
			return 0
		case 9107:
			if C.dword_5d4594_1049864 == 5 {
				return 0
			}
			*memmap.PtrUint8(0x5D4594, 1049870) = 1
			C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1062524), 0)
			C.sub_46AEC0(C.int(C.dword_5d4594_1062524), C.int(memmap.Int32(0x5D4594, 1049988)))
			C.nox_xxx_wndSetID_46B080((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1062524))), 9108)
			C.nox_window_set_hidden((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1062468))), 1)
			return 0
		case 9108:
			if C.dword_5d4594_1049864 != 5 {
				*memmap.PtrUint8(0x5D4594, 1049870) = 0
				C.nox_xxx_wndSetIcon_46AE60(C.int(C.dword_5d4594_1062524), C.int(C.dword_5d4594_1049992))
				C.sub_46AEC0(C.int(C.dword_5d4594_1062524), C.int(C.dword_5d4594_1049996))
				C.nox_xxx_wndSetID_46B080((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1062524))), 9107)
				C.nox_window_set_hidden((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1062468))), 0)
			}
			return 0
		case 9111:
			C.sub_467C10()
			return 0
		default:
			return 0
		}
	} else if a2 == 16393 {
		C.dword_5d4594_1062512 = C.uint32_t(sliderMax() - uint32(a4))
		return 0
	}
	return 0
}

//export sub_466550
func sub_466550(a1 C.int, a2 C.uint) C.int {
	if a2 >= 5 {
		if a2 <= 6 {
			return 1
		}
		if a2 == 7 {
			C.nox_client_toggleInventory_467C60()
			return 1
		}
	}
	return 0
}

//export sub_466620
func sub_466620(a1 C.int, a2 C.int, a3 C.uint) C.int {
	var a2a C.int2
	a2a.field_4 = C.int(a3 >> 16)
	a2a.field_0 = C.int(uint16(a3))
	v3 := C.sub_466660(a1, &a2a)
	C.nox_xxx_cursorSetTooltip_4776B0(v3)
	return 1
}

func c301_swprintf_xd(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "X %d", v)
}

func c301_swprintf_d(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%d", v)
}
