package legacy

/*
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "client__drawable__drawable.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__guiinput.h"
#include "client__gui__servopts__spelllst.h"
#include "client__system__ctrlevnt.h"
#include "client__video__draw_common.h"
#include "common__magic__speltree.h"
#include "server__gamemech__explevel.h"
#include "server__script__internal.h"

extern uint32_t dword_5d4594_1313804;
extern uint32_t nox_color_white_2523948;
extern int dword_5d4594_2386848;
extern unsigned int dword_5d4594_2386852;
extern uint32_t dword_5d4594_1320964;
extern uint32_t dword_5d4594_1320940;
extern int nox_win_width;
extern int nox_win_height;
extern nox_window* dword_5d4594_1321236;
extern nox_window* dword_5d4594_1321240;
extern nox_window* dword_5d4594_1321244;
extern nox_window* dword_5d4594_1321248;
extern uint32_t dword_5d4594_1321252;
extern uint32_t dword_5d4594_1321232;
extern uint32_t dword_5d4594_1321228;
extern uint32_t dword_5d4594_1045508;
extern uint32_t dword_5d4594_1045480;
extern uint32_t dword_5d4594_1045484;
extern unsigned int dword_5d4594_2650652;

static int nox_go_window_call_94_280(int w, int a1, int a2, int a3) {
	return nox_window_call_field_94(w, a1, a2, a3);
}
static nox_window* nox_go_new_wnd_280(const char* name, void* fn) {
	return nox_new_window_from_file((char*)name, fn);
}
static void nox_go_wnd_set_all_funcs_280(nox_window* w, void* f1, void* f2, void* f3) {
	nox_window_set_all_funcs(w, f1, f2, f3);
}
static void nox_go_wnd_set_proc_280(int w, void* f) {
	nox_xxx_wndSetProc_46B2C0(w, f);
}
static void nox_go_wnd_set_wproc_280(int w, void* f) {
	nox_xxx_wndSetWindowProc_46B300(w, f);
}
static void nox_go_wnd_set_draw_280(int w, void* f) {
	nox_xxx_wndSetDrawFn_46B340(w, f);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type playerInfoLookup280 struct {
	Class byte
	Team  byte
	Name  [1]C.char
}

// ============================================================================
// 1. GameEx.c
// ============================================================================

//export nox_CharToOemW
func nox_CharToOemW(pSrc *C.wchar2_t, pDst *C.char) C.int {
	return nox_go_sprintf_oem_280(pDst, pSrc)
}

//export playerInfoStructParser_0
func playerInfoStructParser_0(a1p unsafe.Pointer) C.char {
	if int32(uintptr(a1p)) == -2 {
		return 0
	}
	info := (*playerInfoLookup280)(a1p)
	v1 := C.nox_common_playerInfoGetFirst_416EA0()
	if v1 == nil {
		return 0
	}
	pDst, freeDst := alloc.New([64]C.char{})
	defer freeDst()
	for {
		nox_CharToOemW((*C.wchar2_t)(unsafe.Pointer(&asPlayerS(v1).NameFinal[0])), &pDst[0])
		if C.strcmp(&pDst[0], &info.Name[0]) == 0 {
			break
		}
		v1 = C.nox_common_playerInfoGetNext_416EE0(v1)
		if v1 == nil {
			return 0
		}
	}
	pl := asPlayerS(v1)
	team := (*server.ObjectTeam)(unsafe.Pointer(C.nox_xxx_objGetTeamByNetCode_418C80(C.int(pl.NetCodeVal))))
	info.Team = byte(team.ID)
	info.Class = byte(pl.PlayerClass())
	return 1
}

//export playerInfoStructParser_1
func playerInfoStructParser_1(a1p unsafe.Pointer, a3 *C.int) C.char {
	if int32(uintptr(a1p)) == -2 {
		return 0
	}
	info := (*playerInfoLookup280)(a1p)
	v3 := C.nox_common_playerInfoGetFirst_416EA0()
	if v3 == nil {
		return 0
	}
	pDst, freeDst := alloc.New([64]C.char{})
	defer freeDst()
	for {
		nox_CharToOemW((*C.wchar2_t)(unsafe.Pointer(&asPlayerS(v3).NameFinal[0])), &pDst[0])
		if C.strcmp(&pDst[0], &info.Name[0]) == 0 {
			break
		}
		v3 = C.nox_common_playerInfoGetNext_416EE0(v3)
		if v3 == nil {
			return 0
		}
	}
	pl := asPlayerS(v3)
	v6 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(pl.NetCodeVal))
	*a3 = C.int(uintptr(unsafe.Pointer(v6)))
	info.Team = byte((*server.ObjectTeam)(unsafe.Pointer(v6)).ID)
	info.Class = byte(pl.PlayerClass())
	return 1
}

//export mix_MouseKeyboardWeaponRoll
func mix_MouseKeyboardWeaponRoll(playerObjP *C.nox_object_t, a2 C.char) C.char {
	obj := asObjectS(playerObjP)
	v16 := C.char(0)
	ud := (*server.PlayerUpdateData)(obj.UpdateData)
	if (ud.Player.Field3680&3) == 0 && byte(ud.State) != 1 {
		cur := AsObjectP(unsafe.Pointer(uintptr(ud.Field26)))
		if cur != nil {
			next := cur
			for {
				if a2 == 0 {
					next = next.Field125
				} else {
					next = next.InvNextItem
				}
				if next == nil {
					break
				}
				weapFlags := C.nox_xxx_weaponInventoryEquipFlags_415820(asObjectC(next))
				if weapFlags != 0 && weapFlags != 2 {
					pCls := byte((*server.PlayerUpdateData)(obj.UpdateData).Player.PlayerClass())
					if C.nox_xxx_playerClassCanUseItem_57B3D0(asObjectC(next), C.int8_t(pCls)) != 0 {
						if bool(C.nox_xxx_playerCheckStrength_4F3180(playerObjP, asObjectC(next))) {
							if C.nox_xxx_playerTryDequip_4F2FB0(playerObjP, asObjectC(cur)) != 0 &&
								C.nox_xxx_playerTryEquip_4F2F70(playerObjP, asObjectC(next)) != 0 {
								v16 = 1
							}
							return v16
						}
					}
				}
			}
		} else {
			for i := obj.InvFirstItem; i != nil; i = i.InvNextItem {
				v6 := C.nox_xxx_weaponInventoryEquipFlags_415820(asObjectC(i))
				if v6 != 0 && v6 != 2 {
					pCls := byte((*server.PlayerUpdateData)(obj.UpdateData).Player.PlayerClass())
					if C.nox_xxx_playerClassCanUseItem_57B3D0(asObjectC(i), C.int8_t(pCls)) != 0 {
						if bool(C.nox_xxx_playerCheckStrength_4F3180(playerObjP, asObjectC(i))) {
							if C.nox_xxx_playerTryEquip_4F2F70(playerObjP, asObjectC(i)) != 0 {
								v16 = 1
							}
							return v16
						}
					}
				}
			}
		}
	}
	return v16
}

//export playerDropATrap
func playerDropATrap(playerObj C.int) C.char {
	if playerObj == 0 {
		return 0
	}
	obj := AsObjectP(unsafe.Pointer(uintptr(uint32(playerObj))))
	ud := (*server.PlayerUpdateData)(obj.UpdateData)
	v2 := ud.Player
	pos, freePos := alloc.New(C.float2{})
	defer freePos()
	pos.field_0 = C.float(v2.Pos3632Vec.X)
	pos.field_4 = C.float(v2.Pos3632Vec.Y)
	if (v2.Field3680&3) == 0 && byte(ud.State) != 1 {
		for i := obj.InvFirstItem; i != nil; i = i.InvNextItem {
			if byte(uint32(i.ObjClass)>>16) == 17 {
				C.nox_xxx_drop_4ED810(playerObj, C.int(uintptr(unsafe.Pointer(i))), (*C.float)(unsafe.Pointer(pos)))
				return 1
			}
		}
	}
	return 0
}

// ============================================================================
// 2. client__draw__magicdrw.c
// ============================================================================

//export nox_thing_magic_draw
func nox_thing_magic_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	vp := asViewportP(unsafe.Pointer(a1))
	d := asDrawable(dr)
	if C.dword_5d4594_1313804 == 0 {
		*memmap.PtrUint32(0x5D4594, 1313808) = uint32(C.nox_color_rgb_4344A0(0, 200, 255))
		*memmap.PtrUint32(0x5D4594, 1313812) = uint32(C.nox_color_rgb_4344A0(255, 255, 50))
		C.dword_5d4594_1313804 = 1
	}
	v2 := int32(vp.Screen.Min.X)
	v3 := int32(vp.Screen.Min.Y)
	v4 := v2 + int32(d.PosVec.X) - int32(vp.World.Min.X)
	v5 := int32(d.PosVec.Y) - int32(int16(d.ZVal2)) - int32(int16(d.ZVal)) - int32(vp.World.Min.Y)
	v6 := v3 + v5
	if v4-10 >= v2 && v6-10 >= v3 && v4+10 < int32(vp.Screen.Max.X) && v6+10 < int32(vp.Screen.Max.Y) {
		v10, freeV10 := alloc.New(C.int2{field_0: C.int(v4), field_4: C.int(v6)})
		v7 := int32(nox_common_randomIntMinMax_415FF0(1, 4, nil, 48))
		C.sub_4B6720(v10, C.int(*memmap.PtrUint32(0x5D4594, 1313808)), C.int(2*v7+1), C.char((v7>>1)+3))
		C.nox_client_drawSetColor_434460(C.int(C.nox_color_white_2523948))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(v4-(v7>>1)), C.int(v6-(v7>>1)), C.int(v7), C.int(v7))
		freeV10()
		C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(&d.LightFlags)), 200, 200, 255)
		v9 := nox_common_randomFloatXxx_416090(0.0, 100.0)
		C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(unsafe.Pointer(&d.LightFlags))), C.float(v9))
	}
	return 1
}

//export nox_thing_magic_missle_draw
func nox_thing_magic_missle_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	vp := asViewportP(unsafe.Pointer(a1))
	d := asDrawable(dr)
	if C.dword_5d4594_1313804 == 0 {
		*memmap.PtrUint32(0x5D4594, 1313808) = uint32(C.nox_color_rgb_4344A0(0, 200, 255))
		*memmap.PtrUint32(0x5D4594, 1313812) = uint32(C.nox_color_rgb_4344A0(255, 255, 50))
		C.dword_5d4594_1313804 = 1
	}
	v2 := int32(vp.Screen.Min.X)
	v3 := int32(vp.Screen.Min.Y)
	v4 := v2 + int32(d.PosVec.X) - int32(vp.World.Min.X)
	v5 := int32(d.PosVec.Y) - int32(int16(d.ZVal2)) - int32(int16(d.ZVal)) - int32(vp.World.Min.Y)
	v6 := v3 + v5
	if v4-10 >= v2 && v6-10 >= v3 && v4+10 < int32(vp.Screen.Max.X) && v6+10 < int32(vp.Screen.Max.Y) {
		v10, freeV10 := alloc.New(C.int2{field_0: C.int(v4), field_4: C.int(v6)})
		v7 := int32(nox_common_randomIntMinMax_415FF0(1, 4, nil, 91))
		C.sub_4B6720(v10, C.int(*memmap.PtrUint32(0x5D4594, 1313812)), C.int(2*v7+1), C.char((v7>>1)+3))
		C.nox_client_drawSetColor_434460(C.int(C.nox_color_white_2523948))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(v4-(v7>>1)), C.int(v6-(v7>>1)), C.int(v7), C.int(v7))
		freeV10()
		C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(&d.LightFlags)), 255, 180, 50)
		v9 := nox_common_randomFloatXxx_416090(0.0, 100.0)
		C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(unsafe.Pointer(&d.LightFlags))), C.float(v9))
	}
	return 1
}

//export nox_thing_magic_missle_tail_link_draw
func nox_thing_magic_missle_tail_link_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	vp := asViewportP(unsafe.Pointer(a1))
	d := asDrawable(dr)
	u := d.UnionEffect()
	v3 := int32(d.PosVec.X) + int32(vp.Screen.Min.X) - int32(vp.World.Min.X)
	v4 := int32(d.PosVec.Y) + int32(vp.Screen.Min.Y) - int32(int16(d.ZVal2)) - int32(int16(d.ZVal)) - int32(vp.World.Min.Y)
	v12 := int32(vp.Screen.Min.Y) - int32(int16(d.ZVal2)) - int32(int16(d.ZVal)) - int32(vp.World.Min.Y) + int32(u.Field_109)
	v5 := int32(d.Deadline) - int32(C.gameFrame())
	v11 := int32(vp.Screen.Min.X) - int32(vp.World.Min.X) + int32(u.Field_108)
	if v5 > 0 {
		v13 := int32(uint32(C.gameFPS()) / 3)
		v6 := (v5 << 6) / v13
		if v6 >= 64 {
			v6 = 63
		}
		v7 := *memmap.PtrUint32(0x5D4594, 1312756+4*uintptr(v6))
		C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(&d.LightFlags)), 255, 128, 50)
		v10 := float32(float64(v5) * 20.0 / float64(v13))
		C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(unsafe.Pointer(&d.LightFlags))), C.float(v10))
		C.nox_client_drawSetColor_434460(C.int(v7))
		C.nox_client_drawEnableAlpha_434560(1)
		C.nox_client_drawSetAlpha_434580(0x80)
		C.nox_client_drawAddPoint_49F500(C.int(v3), C.int(v4))
		C.nox_client_drawAddPoint_49F500(C.int(v11), C.int(v12))
		C.nox_client_drawLineFromPoints_49E4B0()
		C.nox_client_drawEnableAlpha_434560(0)
	}
	return 1
}

//export nox_thing_magic_tail_link_draw
func nox_thing_magic_tail_link_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	vp := asViewportP(unsafe.Pointer(a1))
	d := asDrawable(dr)
	u := d.UnionEffect()
	v3 := int32(d.PosVec.X) + int32(vp.Screen.Min.X) - int32(vp.World.Min.X)
	v4 := int32(d.PosVec.Y) + int32(vp.Screen.Min.Y) - int32(int16(d.ZVal2)) - int32(int16(d.ZVal)) - int32(vp.World.Min.Y)
	v13 := int32(vp.Screen.Min.X) - int32(vp.World.Min.X) + int32(u.Field_108)
	v5 := int32(d.Deadline) - int32(C.gameFrame())
	v14 := int32(vp.Screen.Min.Y) - int32(int16(d.ZVal2)) - int32(int16(d.ZVal)) - int32(vp.World.Min.Y) + int32(u.Field_109)
	if v5 > 0 {
		fps := uint32(C.gameFPS())
		v7 := int32(uint32(v5<<6) / fps)
		if v7 >= 64 {
			v7 = 63
		}
		v9 := *memmap.PtrUint32(0x5D4594, 1312500+4*uintptr(v7))
		C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(&d.LightFlags)), 128, 128, 255)
		v12 := float32(float64(v5) * 20.0 / float64(int32(fps)))
		C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(uintptr(unsafe.Pointer(&d.LightFlags))), C.float(v12))
		C.nox_client_drawSetColor_434460(C.int(v9))
		C.nox_client_drawEnableAlpha_434560(1)
		C.nox_client_drawSetAlpha_434580(0x80)
		C.nox_client_drawAddPoint_49F500(C.int(v3), C.int(v4))
		C.nox_client_drawAddPoint_49F500(C.int(v13), C.int(v14))
		C.nox_client_drawLineFromPoints_49E4B0()
		C.nox_client_drawEnableAlpha_434560(0)
	}
	return 1
}

// ============================================================================
// 3. server__script__builtin.c
// ============================================================================

//export nox_xxx_playerCanCarryItem_513B00
func nox_xxx_playerCanCarryItem_513B00(a1p, a2p *C.nox_object_t) {
	a1 := uintptr(unsafe.Pointer(a1p))
	a2 := uintptr(unsafe.Pointer(a2p))
	if *memmap.PtrUint32(0x5D4594, 2386856) == 0 {
		k, freeK := alloc.CString("Glyph")
		*memmap.PtrUint32(0x5D4594, 2386856) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(k))))
		freeK()
	}
	a1obj := asObjectS(a1p)
	a2obj := AsObjectP(unsafe.Pointer(a2))
	if int32(C.sub_467B00(C.int(a2obj.TypeInd), 1))-int32(C.dword_5d4594_2386848) <= 0 {
		var v2 *server.Object
		v3 := int32(999999)
		v4 := AsObjectP(unsafe.Pointer(uintptr(uint32(C.nox_xxx_inventoryGetFirst_4E7980(C.int(a1))))))
		if v4 != nil {
			for v4 != nil {
				if (uint32(v4.ObjClass) & 0x10) == 0 {
					if (uint32(v4.ObjFlags)&0x100) == 0 && uint32(v4.TypeInd) != *memmap.PtrUint32(0x5D4594, 2386856) &&
						C.nox_xxx_ItemIsDroppable_53EBF0(C.int(uintptr(unsafe.Pointer(v4)))) == 0 {
						v6 := int32(C.nox_xxx_shopGetItemCost_50E3D0(1, nil, C.float(math.Float32frombits(uint32(uintptr(unsafe.Pointer(v4)))))))
						if v6 < v3 {
							v3 = v6
							v2 = v4
						}
					}
				}
				v4 = AsObjectP(unsafe.Pointer(uintptr(uint32(C.nox_xxx_inventoryGetNext_4E7990(C.int(uintptr(unsafe.Pointer(v4))))))))
			}
			if v2 != nil {
				v7, freeV7 := alloc.New(C.float2{})
				sub_4ED970(50.0, (*C.float2)(unsafe.Pointer(&a1obj.PosVec)), v7)
				C.nox_xxx_drop_4ED790(a1p, asObjectC(v2), v7)
				freeV7()
				if C.dword_5d4594_2386852 == 0 {
					k, freeK := alloc.CString("pickup.c:CarryingTooMuch")
					C.nox_xxx_netPriMsgToPlayer_4DA2C0(a1p, (*C.char)(unsafe.Pointer(k)), 0)
					freeK()
					C.dword_5d4594_2386852 = 1
				}
			}
		}
	}
}

//export nox_server_gotoHome
func nox_server_gotoHome(obj *C.nox_object_t) {
	v2 := asObjectS(obj)
	if !v2.Class().Has(object.ClassMonster) {
		return
	}
	if (uint32(v2.ObjFlags) & 0x8000) != 0 {
		return
	}
	v4 := v2.UpdateDataMonster()
	C.nox_xxx_monsterClearActionStack_50A3A0(obj)
	v5 := (*server.AIStackItem)(C.nox_xxx_monsterPushAction_50A260_impl(obj, 32, nil, 100))
	if v5 != nil {
		v5.Args[0] = 37
	}
	v6 := (*server.AIStackItem)(C.nox_xxx_monsterPushAction_50A260_impl(obj, 25, nil, 104))
	if v6 != nil {
		dirIdx := uintptr(v4.Direction94)
		v6.Args[0] = uintptr(math.Float32bits(*memmap.PtrFloat32(0x587000, 194136+8*dirIdx)*10.0 + v2.PosVec.X))
		v6.Args[1] = uintptr(math.Float32bits(*memmap.PtrFloat32(0x587000, 194140+8*dirIdx)*10.0 + v2.PosVec.Y))
	}
	v7 := (*server.AIStackItem)(C.nox_xxx_monsterPushAction_50A260_impl(obj, 37, nil, 109))
	if v7 != nil {
		v7.Args[0] = uintptr(math.Float32bits(v4.Pos95.X))
		v7.Args[1] = uintptr(math.Float32bits(v4.Pos95.Y))
		v7.Args[2] = 0
	}
}

//export nox_script_JournalDelete_515550
func nox_script_JournalDelete_515550() C.int {
	v0 := C.nox_script_pop()
	v1 := C.nox_script_pop()
	if v1 != 0 {
		v2 := C.nox_server_scriptValToObjectPtr_511B60(v1)
		if v2 != nil {
			C.nox_xxx_comJournalEntryRemove_427630(C.int(uintptr(unsafe.Pointer(v2))), C.nox_script_getString_512E40(v0))
			return 0
		}
	} else {
		C.nox_xxx_comRemoveEntryAll_427680(C.nox_script_getString_512E40(v0))
	}
	return 0
}

//export nox_script_GiveExp_516190
func nox_script_GiveExp_516190() C.int {
	v0 := C.nox_script_pop()
	v1 := C.nox_script_pop()
	v2 := C.nox_server_scriptValToObjectPtr_511B60(v1)
	if v2 != nil {
		C.nox_xxx_plyrGiveExp_4EF3A0_exp_level(C.int(uintptr(unsafe.Pointer(v2))), C.float(math.Float32frombits(uint32(v0))))
	}
	return 0
}

//export nox_script_OblivionGive_516890
func nox_script_OblivionGive_516890() C.int {
	v0 := asPlayerS(C.nox_common_playerInfoFromNum_417090(31)).PlayerUnit
	v1 := uint32(0)
	v2 := int32(C.nox_script_pop())
	for v3 := v0.InvFirstItem; v3 != nil; v3 = v3.InvNextItem {
		if (uint32(v3.ObjClass)&0x1000000) != 0 && (uint32(v3.ObjSubClass)&0x7800000) != 0 {
			v1 = (uint32(v3.ObjFlags) >> 8) & 1
			C.nox_xxx_delayedDeleteObject_4E5CC0(asObjectC(v3))
			break
		}
	}
	namePtr := *(*(*C.char))(memmap.PtrOff(0x587000, 247336+4*uintptr(v2)))
	v4 := C.nox_xxx_playerRespawnItem_4EF750(asObjectC(v0), namePtr, nil, 1, 1)
	if v1 != 0 {
		C.nox_xxx_playerTryEquip_4F2F70(asObjectC(v0), v4)
	}
	return 0
}

// ============================================================================
// 4. client__gui__guitrade.c
// ============================================================================

//export sub_4C09D0
func sub_4C09D0() C.int {
	fn, freeFn := alloc.CString("Trade.wnd")
	v0 := C.nox_go_new_wnd_280((*C.char)(unsafe.Pointer(fn)), C.sub_4C0C90)
	freeFn()
	C.dword_5d4594_1320940 = C.uint32_t(uintptr(unsafe.Pointer(v0)))
	if v0 == nil {
		return 0
	}
	C.nox_go_wnd_set_all_funcs_280(v0, C.sub_4C0630, C.sub_4C0D00, nil)

	setTip := func(w *C.nox_window, key string, line int) {
		k, freeK := alloc.CString(key)
		s := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, line)
		freeK()
		C.nox_xxx_wndWddSetTooltip_46B000(&w.draw_data, s)
	}
	setTip(v0, "TradeMain", 692)
	setTip(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3702), "TradePlayerName", 695)
	setTip(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3703), "TradeVendorName", 698)
	C.nox_gui_winSetFunc96_46B070(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3704), C.sub_4C1120)
	C.nox_gui_winSetFunc96_46B070(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3705), C.sub_4C1120)
	setTip(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3708), "TradePlayerAccept", 709)
	setTip(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3709), "TradeVendorAccept", 712)
	setTip(C.nox_xxx_wndGetChildByID_46B0C0(v0, 3710), "TradeCancel", 715)
	C.nox_window_set_hidden(v0, 1)
	C.nox_xxx_wnd_46ABB0(v0, 0)

	for base := uintptr(1319288); base < 1319568; base += 140 {
		for k := uintptr(0); k < 2; k++ {
			off := base + k*280
			*memmap.PtrUint32(0x5D4594, off-4) = 0
			*memmap.PtrUint32(0x5D4594, off) = 0
		}
	}
	for base := uintptr(1320312); base < 1320592; base += 140 {
		for k := uintptr(0); k < 2; k++ {
			off := base + k*280
			*memmap.PtrUint32(0x5D4594, off-4) = 0
			*memmap.PtrUint32(0x5D4594, off) = 0
		}
	}
	k, freeK := alloc.CString("TotalValueLabel")
	v21 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 749)
	freeK()
	C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319972)), v21)
	*memmap.PtrUint32(0x5D4594, 1320188) = 0
	*memmap.PtrUint32(0x5D4594, 1320192) = 0
	*memmap.PtrUint32(0x5D4594, 1320196) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1320200) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1320220) = uint32(C.nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1320224) = uint32(C.nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1320204) = 0
	*memmap.PtrUint32(0x5D4594, 1320208) = 0
	loadImg := func(name string) uint32 {
		s, freeS := alloc.CString(name)
		defer freeS()
		return uint32(uintptr(unsafe.Pointer(C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s))))))
	}
	*memmap.PtrUint32(0x5D4594, 1320164) = loadImg("TradeBase")
	*memmap.PtrUint32(0x5D4594, 1320168) = loadImg("TradeLeftAcceptPushed")
	*memmap.PtrUint32(0x5D4594, 1320172) = loadImg("TradeLeftAcceptLit")
	*memmap.PtrUint32(0x5D4594, 1320176) = loadImg("TradeRightAcceptLit")
	*memmap.PtrUint32(0x5D4594, 1320180) = loadImg("TradeCancelLit")
	*memmap.PtrUint32(0x5D4594, 1320184) = loadImg("TradeGold")
	return 1
}

//export sub_4C15D0
func sub_4C15D0(a1 C.int) C.int {
	if C.dword_5d4594_1320964 == 0 {
		return 0
	}
	itemID := C.int((*tradeRequest)(unsafe.Pointer(uintptr(uint32(a1)))).Item)
	var v6 *shopGridSlot281
	found := false
	left := memmap.PtrT[[4]shopGridSlot281](0x5D4594, 1319284)
	for v2 := uintptr(0); v2 < 2 && !found; v2++ {
		for v4 := uintptr(0); v4 < 2; v4++ {
			slot := &left[v2+2*v4]
			if C.sub_4C1760(C.int(uintptr(unsafe.Pointer(slot))), itemID) != 0 {
				v6 = slot
				found = true
				break
			}
		}
	}
	if !found {
		right := memmap.PtrT[[4]shopGridSlot281](0x5D4594, 1320308)
		for v7 := uintptr(0); v7 < 2 && !found; v7++ {
			for v9 := uintptr(0); v9 < 2; v9++ {
				slot := &right[v7+2*v9]
				if C.sub_4C1760(C.int(uintptr(unsafe.Pointer(slot))), itemID) != 0 {
					v6 = slot
					found = true
					break
				}
			}
		}
		if !found {
			k, freeK := alloc.CString("TradeGUIItemNotFound")
			v11 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 1141)
			freeK()
			nox_xxx_printCentered_445490(v11)
		}
	}
	cnt := v6.Count
	v6.Cost -= v6.Cost / cnt
	C.sub_4C1710(C.int(uintptr(unsafe.Pointer(v6))), itemID)
	res := int32(v6.Count) - 1
	v6.Count = uint32(res)
	if res == 0 {
		res = int32(C.nox_xxx_spriteDelete_45A4B0((*C.nox_drawable)(unsafe.Pointer(v6.Drawable))))
		v6.Drawable = nil
	}
	return C.int(res)
}

// ============================================================================
// 5. client__gui__guiinput.c
// ============================================================================

//export sub_4C3620
func sub_4C3620() *C.char {
	w40 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321240)))
	w44 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321244)))
	w48 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321248)))
	v0 := (*listBoxState)(C.dword_5d4594_1321240.widget_data)
	C.sub_42CD90()
	v12, freeV12 := alloc.New([256]C.char{})
	defer freeV12()
	for i := int32(0); i < int32(v0.Used); i++ {
		v2 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_280(w40, 16406, C.int(i), 0)))))
		v3 := C.nox_xxx_bindevent_bindNameByTitle_42EA40(v2)
		v4 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_280(w44, 16406, C.int(i), 0)))))
		v5 := C.nox_xxx_keybind_nameByTitle_42E960(v4)
		v6 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_280(w48, 16406, C.int(i), 0)))))
		v7 := C.nox_xxx_keybind_nameByTitle_42E960(v6)
		if v7 != nil {
			nox_go_sprintf_bind_280(&v12[0], v7, v3)
			C.nox_client_parseConfigHotkeysLine_42CF50(&v12[0])
		}
		if v5 != nil {
			nox_go_sprintf_bind_280(&v12[0], v5, v3)
			C.nox_client_parseConfigHotkeysLine_42CF50(&v12[0])
		}
	}
	k1, free1 := alloc.CString("bindevent:ToggleQuitMenu")
	v8 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k1)), nil, nil, 191)
	free1()
	v9 := C.nox_xxx_bindevent_bindNameByTitle_42EA40(v8)
	k2, free2 := alloc.CString("keybind:Esc")
	v10 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k2)), nil, nil, 192)
	free2()
	res := C.nox_xxx_keybind_nameByTitle_42E960(v10)
	if res != nil {
		nox_go_sprintf_bind_280(&v12[0], res, v9)
		return (*C.char)(unsafe.Pointer(uintptr(uint32(C.nox_client_parseConfigHotkeysLine_42CF50(&v12[0])))))
	}
	return res
}

//export sub_4C3760
func sub_4C3760() C.int {
	fn, freeFn := alloc.CString("InputCfg.wnd")
	w := C.nox_go_new_wnd_280((*C.char)(unsafe.Pointer(fn)), C.sub_4C3A90)
	freeFn()
	C.dword_5d4594_1321228 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	if w == nil {
		return 0
	}
	C.dword_5d4594_1321236 = C.nox_xxx_wndGetChildByID_46B0C0(w, 910)
	C.dword_5d4594_1321240 = C.nox_xxx_wndGetChildByID_46B0C0(w, 911)
	C.dword_5d4594_1321244 = C.nox_xxx_wndGetChildByID_46B0C0(w, 912)
	C.dword_5d4594_1321248 = C.nox_xxx_wndGetChildByID_46B0C0(w, 913)
	if C.dword_5d4594_1321236 == nil {
		return 0
	}
	w36 := uintptr(unsafe.Pointer(C.dword_5d4594_1321236))
	v1 := (*listBoxState)(C.dword_5d4594_1321236.widget_data)
	(*C.nox_window)(unsafe.Pointer(uintptr(v1.Up))).id = 921
	(*C.nox_window)(unsafe.Pointer(uintptr(v1.Down))).id = 922
	(*C.nox_window)(unsafe.Pointer(uintptr(v1.Slider))).id = 920
	C.nox_go_wnd_set_proc_280(C.int(w36), C.sub_4C3CD0)
	C.sub_46B120(C.dword_5d4594_1321240, C.dword_5d4594_1321236)
	C.sub_46B120(C.dword_5d4594_1321244, C.dword_5d4594_1321236)
	C.sub_46B120(C.dword_5d4594_1321248, C.dword_5d4594_1321236)
	w40 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321240)))
	w44 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321244)))
	w48 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321248)))
	C.nox_go_wnd_set_wproc_280(w44, C.sub_4C3A60)
	C.nox_go_wnd_set_wproc_280(w48, C.sub_4C3A60)
	v2 := C.int(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 921))))
	C.nox_go_window_call_94_280(w40, 16408, v2, 0)
	C.nox_go_window_call_94_280(w44, 16408, v2, 0)
	C.nox_go_window_call_94_280(w48, 16408, v2, 0)
	v3 := C.int(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 922))))
	C.nox_go_window_call_94_280(w40, 16409, v3, 0)
	C.nox_go_window_call_94_280(w44, 16409, v3, 0)
	C.nox_go_window_call_94_280(w48, 16409, v3, 0)
	v5 := int32(C.sub_47DBC0()) + 971
	for v4 := int32(971); v4 < v5; v4++ {
		v6 := C.nox_xxx_wndGetChildByID_46B0C0(w, C.int(v4))
		C.nox_xxx_wnd_46ABB0(v6, 1)
	}
	v7 := C.nox_client_mousePriKey_430AF0()
	v8 := C.nox_xxx_wndGetChildByID_46B0C0(w, v7+971)
	C.nox_go_window_call_94_280(C.int(uintptr(unsafe.Pointer(v8))), 16392, 1, 0)
	C.nox_window_setPos_46A9B0(w, C.int((int32(C.nox_win_width)-int32(w.width))/2), 0)
	w32 := C.nox_xxx_wndGetChildByID_46B0C0(w, 980)
	w32p := uintptr(unsafe.Pointer(w32))
	C.dword_5d4594_1321232 = C.uint32_t(w32p)
	C.sub_46B120(w32, nil)
	C.nox_go_wnd_set_proc_280(C.int(w32p), C.sub_4C3A90)
	C.nox_go_wnd_set_wproc_280(C.int(w32p), C.sub_4C3EB0)
	C.nox_window_set_hidden(w32, 1)
	C.nox_window_setPos_46A9B0(w32, C.int((int32(C.nox_win_width)-int32(w32.width))/2), w32.off_y)
	v9 := C.nox_xxx_wndGetChildByID_46B0C0(w32, 981)
	C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v9))), C.int(uintptr(memmap.PtrOff(0x5D4594, 1321256))))
	v10 := C.nox_xxx_wndGetChildByID_46B0C0(w, 932)
	C.nox_xxx_wnd_46ABB0(v10, 1)
	C.nox_window_set_hidden(w, 1)
	return 1
}

//export sub_4C3CD0
func sub_4C3CD0(a1 C.int, a2 C.uint, a3, a4 C.int) C.int {
	w40 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321240)))
	w44 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321244)))
	w48 := C.int(uintptr(unsafe.Pointer(C.dword_5d4594_1321248)))
	if uint32(a2) > 0x4007 {
		if uint32(a2) == 16393 {
			w1 := (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1))))
			v7 := C.int(uintptr(w1.widget_data))
			C.nox_xxx_wndListboxProcPre_4A30D0(w1, 0x4009, C.uint32_t(a3), a4)
			v8 := C.sub_4A4800(v7)
			C.nox_go_window_call_94_280(w40, 16412, v8, 0)
			C.nox_go_window_call_94_280(w44, 16412, v8, 0)
			C.nox_go_window_call_94_280(w48, 16412, v8, 0)
		} else if uint32(a2) == 16400 {
			v5 := (*listBoxState)((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a3)))).widget_data)
			sel := v5.Selection
			if sel >= 0 {
				C.dword_5d4594_1321252 = C.uint32_t(a3)
				v9 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.nox_go_window_call_94_280(w40, 16406, C.int(sel), 0)))))
				k, freeK := alloc.CString("InputCfg.wnd:PressKey")
				v6 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 436)
				freeK()
				nox_go_swprintf_presskey_280((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1321256)), v6, v9)
				w32 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1321232)))
				C.nox_xxx_wndShowModalMB_46A8C0(w32)
				C.nox_xxx_windowFocus_46B500(w32)
				C.sub_46C690(w32)
				return C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), 0x4010, C.uint32_t(a3), a4)
			}
		}
	} else {
		if uint32(a2) != 16391 {
			if uint32(a2) == 23 {
				return 1
			}
			if uint32(a2) != 0x4000 {
				return C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), a2, C.uint32_t(a3), a4)
			}
		}
		w28 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1321228)))
		c921 := uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w28, 921)))
		c922 := uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w28, 922)))
		if uintptr(uint32(a3)) == c921 || uintptr(uint32(a3)) == c922 {
			C.nox_go_window_call_94_280(w40, C.int(a2), a3, 0)
			C.nox_go_window_call_94_280(w44, C.int(a2), a3, 0)
			C.nox_go_window_call_94_280(w48, C.int(a2), a3, 0)
			return C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), a2, C.uint32_t(a3), a4)
		}
	}
	return C.nox_xxx_wndListboxProcPre_4A30D0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), a2, C.uint32_t(a3), a4)
}

// ============================================================================
// 6. client__gui__servopts__spelllst.c
// ============================================================================

//export nox_xxx_guiSpelllistLoad_453850
func nox_xxx_guiSpelllistLoad_453850(a1 C.int) C.int {
	fn, freeFn := alloc.CString("spelllst.wnd")
	w := C.nox_go_new_wnd_280((*C.char)(unsafe.Pointer(fn)), C.sub_453C00)
	freeFn()
	C.dword_5d4594_1045484 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	C.nox_go_wnd_set_draw_280(C.int(C.dword_5d4594_1045484), C.sub_453B80)
	C.sub_46B120(w, (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))))
	C.nox_xxx_wnd_46B280(C.int(C.dword_5d4594_1045484), a1)
	C.dword_5d4594_1045480 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 1110))))
	C.dword_5d4594_1045508 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 1112))))
	C.sub_453B00()
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 16399, 0, 0)
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 16399, 0, 0)
	wbuf, freeWbuf := alloc.New([64]C.wchar2_t{})
	defer freeWbuf()
	for i := C.int(1); i < 137; i++ {
		if !bool(C.nox_xxx_spellIsValid_424B50(i)) {
			continue
		}
		flags := uint32(C.nox_xxx_spellFlags_424A70(i))
		if (flags & 0x15000) != 0 {
			continue
		}
		if (flags&0x1000000) != 0 || ((flags&0x2000000) != 0 && (flags&0x4000000) != 0) {
			k, freeK := alloc.CString("Common")
			v7 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 307)
			freeK()
			C.nox_wcscpy(&wbuf[0], v7)
		} else {
			if (flags & 0x6000000) == 0 {
				continue
			}
			wbuf[0] = 0
			if (flags & 0x2000000) != 0 {
				k, freeK := alloc.CString("SpellWizard")
				v5 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 314)
				freeK()
				C.nox_wcscat(&wbuf[0], v5)
			}
			if (flags & 0x4000000) != 0 {
				k, freeK := alloc.CString("SpellConjurer")
				v6 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k)), nil, nil, 318)
				freeK()
				C.nox_wcscat(&wbuf[0], v6)
			}
		}
		C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 16397, C.int(uintptr(unsafe.Pointer(wbuf))), -1)
		title := C.nox_xxx_spellTitle_424930(i)
		C.nox_wcsncpy(&wbuf[0], title, 63)
		C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 16397, C.int(uintptr(unsafe.Pointer(wbuf))), -1)
	}
	v9 := C.int(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 1113))))
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 16408, v9, 0)
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 16408, v9, 0)
	v10 := C.int(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 1114))))
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 16409, v10, 0)
	C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 16409, v10, 0)
	C.sub_454040((*C.uint32_t)(memmap.PtrOff(0x5D4594, 1045488)))
	C.sub_454120()
	if !bool(C.nox_common_gameFlags_check_40A5C0(1)) || bool(C.nox_common_gameFlags_check_40A5C0(49152)) {
		C.sub_46AD20((*C.uint)(unsafe.Pointer(w)), 1115, 1133, 0)
	}
	return C.int(C.dword_5d4594_1045484)
}

//export sub_453C00
func sub_453C00(a1, a2 C.int, a3 *C.int, a4 C.int) C.int {
	wRoot := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045484)))
	if a2 == 0x4000 {
		if unsafe.Pointer(a3) == unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 1113)) ||
			unsafe.Pointer(a3) == unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(wRoot, 1114)) {
			C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 0x4000, C.int(uintptr(unsafe.Pointer(a3))), 0)
			C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 0x4000, C.int(uintptr(unsafe.Pointer(a3))), 0)
			C.sub_454120()
		}
		return 0
	}
	if a2 != 16391 {
		return 0
	}
	v3p := uintptr(unsafe.Pointer(a3))
	v4 := int32(C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))))
	switch v4 {
	case 1113, 1114:
		C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045480), 0x4000, C.int(v3p), 0)
		C.nox_go_window_call_94_280(C.int(C.dword_5d4594_1045508), 0x4000, C.int(v3p), 0)
		C.sub_454120()
		return 0
	case 1115, 1116:
		v5 := (*listBoxState)((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045480))).widget_data)
		v20 := (*server.Settings2)(unsafe.Pointer(C.sub_4165B0()))
		n := int32(int16(v5.Capacity))
		if n > 0 {
			rows := v5.rows()
			for v6 := int32(0); v6 < n; v6++ {
				if int32(uintptr(unsafe.Pointer(&rows[v6]))) != -4 {
					v8 := int32(C.nox_xxx_spellByTitle_424960((*C.wchar2_t)(unsafe.Pointer(&rows[v6].Text[0]))))
					if v8 != 0 {
						if v4 == 1115 {
							if (!bool(C.nox_common_gameFlags_check_40A5C0(64)) && (v20.Field52&0x40) == 0) || v8 != 132 {
								C.sub_453FA0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1045488))), C.int(v8), 1)
							}
						} else {
							C.sub_453FA0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1045488))), C.int(v8), 0)
						}
					}
				}
			}
		}
		if C.dword_5d4594_2650652 != 0 {
			rules, freeV19 := alloc.New(server.Settings2{})
			C.sub_57A1E0((*C.int)(unsafe.Pointer(rules)), nil, nil, 4, 6128)
			for i := uintptr(0); i < 5; i++ {
				*memmap.PtrUint32(0x5D4594, 1045488+i*4) &= rules.Field24.Vals[i]
			}
			freeV19()
		}
		C.sub_454120()
		C.sub_459D50(1)
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		return 0
	case 1120, 1121, 1122, 1123, 1124, 1125, 1126, 1127, 1128, 1129, 1130, 1131, 1132, 1133:
		v11 := (*listBoxState)((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045480))).widget_data)
		idx := int32(C.sub_4A4800(C.int(uintptr(unsafe.Pointer(v11))))) + v4 - 1120
		rows := v11.rows()
		v12 := (*C.wchar2_t)(unsafe.Pointer(&rows[idx].Text[0]))
		if v12 == nil {
			C.sub_459D50(1)
			C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
			return 0
		}
		v13 := int32(C.nox_xxx_spellByTitle_424960(v12))
		if v13 == 0 {
			C.sub_459D50(1)
			C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
			return 0
		}
		allowed := true
		if C.dword_5d4594_2650652 != 0 {
			rules, freeV19 := alloc.New(server.Settings2{})
			C.sub_57A1E0((*C.int)(unsafe.Pointer(rules)), nil, nil, 4, 6128)
			allowed = C.sub_454000(C.int(uintptr(unsafe.Pointer(&rules.Field24))), C.int(v13)) != 0
			freeV19()
		}
		a3w := (*C.nox_window)(unsafe.Pointer(a3))
		if allowed {
			v15 := (*server.Settings2)(unsafe.Pointer(C.sub_4165B0()))
			if (bool(C.nox_common_gameFlags_check_40A5C0(64)) || (v15.Field52&0x40) != 0) && v13 == 132 {
				a3w.draw_data.field_0 ^= 4
				k1, free1 := alloc.CString("plyrspel.c:Illegal")
				v18 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k1)), nil, nil, 226)
				free1()
				k2, free2 := alloc.CString("Notice")
				v16 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k2)), nil, nil, 225)
				free2()
				C.nox_xxx_dialogMsgBoxCreate_449A10(wRoot, v16, v18, 33, nil, nil)
				C.sub_44A360(1)
			} else {
				if (a3w.draw_data.field_0 & 4) != 0 {
					C.sub_453FA0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1045488))), C.int(v13), 0)
				} else {
					C.sub_453FA0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1045488))), C.int(v13), 1)
				}
				C.sub_459D50(1)
				C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
				return 0
			}
		} else {
			a3w.draw_data.field_0 ^= 4
			k1, free1 := alloc.CString("NotInternet")
			v17 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k1)), nil, nil, 211)
			free1()
			k2, free2 := alloc.CString("Notice")
			v14 := nox_strman_loadString_40F1D0((*C.char)(unsafe.Pointer(k2)), nil, nil, 210)
			free2()
			C.nox_xxx_dialogMsgBoxCreate_449A10(wRoot, v14, v17, 33, nil, nil)
			C.sub_44A360(1)
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		return 0
	default:
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		return 0
	}
}

func nox_go_sprintf_oem_280(dst *C.char, src *C.wchar2_t) C.int {
	return C.int(noxSprintfG(unsafe.Pointer(dst), "%S", src))
}

func nox_go_sprintf_bind_280(dst *C.char, a *C.char, b *C.char) {
	noxSprintfG(unsafe.Pointer(dst), "%s = %s", a, b)
}

func nox_go_swprintf_presskey_280(dst *C.wchar2_t, a *C.wchar2_t, b *C.wchar2_t) {
	noxSwprintfG(unsafe.Pointer(dst), "%s\n'%s'", a, b)
}
