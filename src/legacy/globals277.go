package legacy

/*
#include <string.h>
#include "GAME1.h"
#include "GAME2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_2.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME5_2.h"
#include "client__draw__animdraw.h"
#include "client__draw__fx.h"
#include "client__gui__servopts__guiserv.h"
#include "server__magic__plyrgide.h"

extern uint32_t dword_5d4594_1305680;
extern uint32_t dword_5d4594_1305684;
extern uint32_t dword_5d4594_1303452;
extern uint32_t dword_5d4594_1045460;
extern uint32_t dword_5d4594_1045464;
extern uint32_t dword_5d4594_1045468;
extern uint32_t dword_5d4594_1313740;
extern uint32_t dword_5d4594_1313816;
extern uint32_t dword_5d4594_2523776;
extern uint32_t dword_5d4594_2523780;
extern uint32_t dword_5d4594_2523804;
extern uint32_t dword_8531A0_2576;
extern int nox_win_width;
extern int nox_win_height;

static void* nox_go_ptr_wnd_49C760() { return (void*)&nox_xxx_wnd_49C760; }
static void* nox_go_ptr_sub_4533D0() { return (void*)&sub_4533D0; }
static void* nox_go_ptr_sub_453350() { return (void*)&sub_453350; }
static void nox_go_wndSetDrawFn_277(void* w, void* fn) {
	nox_xxx_wndSetDrawFn_46B340((int)w, (int (*)(uint32_t*, int))fn);
}
static void* nox_go_ptr_sub_49CA60() { return (void*)&sub_49CA60; }
static int nox_go_window_call_94_277(int w, int a1, int a2, int a3) {
	return nox_window_call_field_94(w, a1, a2, a3);
}
static void nox_go_call_draw_fn_277(void* fn, int* a1, uint32_t dr) {
	((void (*)(int*, uint32_t))fn)(a1, dr);
}
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type guideEntry277 struct {
	Title   *C.wchar2_t    // 0 (i-4)
	TypeID  uint32         // 4 (i+0)
	Desc    *C.wchar2_t    // 8 (i+4)
	Img1    unsafe.Pointer // 12 (i+8)
	Img2    unsafe.Pointer // 16 (i+12)
	Field20 uint32         // 20 (i+16)
	Flags   uint8          // 24 (i+20)
	_       [3]byte        // 25..27
}

type summonOff277 struct {
	X, Y int32
	_    [72]byte
}

//export sub_530A30_spell_execdur
func sub_530A30_spell_execdur(a1 C.int) C.int {
	v1 := intPtr(a1)
	var v2 unsafe.Pointer
	if asDurSpell(v1).Target48 == nil {
		asDurSpell(v1).Target48 = asDurSpell(v1).Caster16
	}
	v3 := unsafe.Pointer(asDurSpell(v1).Caster16)
	if uint8(AsObjectP(v3).ObjClass)&4 != 0 {
		v2 = AsObjectP(v3).UpdateData
	}
	if nox_xxx_mapTileAllowTeleport_411A90((*C.float2)(unsafe.Pointer(&(*server.DurSpell)(v1).Pos2))) != 0 {
		v4 := nox_strman_loadString_40F1D0(internCStr("UnseenTarget"), nil,
			internCStr("C:\\NoxPost\\src\\Server\\Magic\\Spell\\ExecDur.c"), 2912)
		nox_go_netSendLineMessage_277_0(C.int(uint32(uintptr(unsafe.Pointer(asDurSpell(v1).Target48)))), v4)
		nox_xxx_aud_501960(231, (*nox_object_t)(unsafe.Pointer(asDurSpell(v1).Target48)), 0, 0)
		return 1
	}
	v6 := unsafe.Pointer(asDurSpell(v1).Target48)
	v12, freeV12 := alloc.New(C.float4{})
	defer freeV12()
	v12.field_0 = C.float(AsObjectP(v6).PosVec.X)
	v12.field_4 = C.float(AsObjectP(v6).PosVec.Y)
	v12.field_8 = C.float(asDurSpell(v1).Pos2.X)
	v12.field_C = C.float(asDurSpell(v1).Pos2.Y)
	v9 := uint32(uintptr(unsafe.Pointer(asDurSpell(v1).Caster16)))
	if v9 == 0 || uint8(nox_xxx_traceRay_5374B0(v12)) != 0 {
		if noxflags.HasGame(noxflags.GameFlag(2048)) {
			v11 := nox_xxx_gamedataGetFloatTable_419D70(internCStr("TeleportDelay"), int(int32(asDurSpell(v1).Level)-1))
			asDurSpell(v1).Frame68 = gameFrame() + uint32(nox_float2int(C.float(v11)))
		} else {
			asDurSpell(v1).Frame68 = gameFrame() + 1
		}
		return 0
	}
	if v2 != nil {
		v10 := unsafe.Pointer(asPlayerUpdate(v2).Player)
		msgBuf, freeMsg := alloc.New(C.int(0))
		defer freeMsg()
		*msgBuf = 2
		C.nox_xxx_netInformTextMsg_4DA0F0(C.int(AsPlayerP(v10).PlayerInd), 0, msgBuf)
	}
	return 1
}

//export nox_thing_undead_killer_draw
func nox_thing_undead_killer_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(dr)
	if *memmap.PtrUint32(0x5D4594, 1313728) == 0 {
		*memmap.PtrUint32(0x5D4594, 1313736) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("WhiteOrb")))
		*memmap.PtrUint32(0x5D4594, 1313732) = uint32(nox_color_rgb_4344A0(100, 100, 255))
		*memmap.PtrUint32(0x5D4594, 1313728) = 1
	}
	if gameFrame()-AsDrawableP(p2).AnimStart <= 0x46 {
		if nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\client\\Draw\\UDedDraw.c"), 54) > 85 {
			points, freeV14 := alloc.New(orbEndpoints{})
			defer freeV14()
			points.TargetX = uint16(AsDrawableP(p2).Field_81)
			points.TargetY = uint16(AsDrawableP(p2).Field_82)
			r1 := nox_common_randomIntMinMax_415FF0(-5, 5, internCStr("C:\\NoxPost\\src\\client\\Draw\\UDedDraw.c"), 60)
			points.X = uint16(int16(uint16(AsDrawableP(p2).PosVec.X)) + int16(r1))
			r2 := nox_common_randomIntMinMax_415FF0(-5, 5, internCStr("C:\\NoxPost\\src\\client\\Draw\\UDedDraw.c"), 61)
			points.Y = uint16(int16(uint16(AsDrawableP(p2).PosVec.Y)) + int16(r2))
			v13 := int8(nox_common_randomIntMinMax_415FF0(6, 10, internCStr("C:\\NoxPost\\src\\client\\Draw\\UDedDraw.c"), 66))
			v4 := nox_common_randomIntMinMax_415FF0(-5, 5, internCStr("C:\\NoxPost\\src\\client\\Draw\\UDedDraw.c"), 65)
			C.sub_499490(C.int(*memmap.PtrInt32(0x5D4594, 1313736)), (*C.uint16_t)(unsafe.Pointer(points)), 0, C.int(v4), C.char(v13), 0)
		}
		v5 := int32(uint32(AsDrawableP(p2).PosVec.X))
		v6 := int32(uint32(asViewportP(p1).Screen.Min.Y)) - int32(int16(AsDrawableP(p2).ZVal2)) - int32(int16(AsDrawableP(p2).ZVal))
		v7 := int32(uint32(asViewportP(p1).World.Min.Y))
		v8 := int32(AsDrawableP(p2).Field_82)
		v15, freeV15 := alloc.New(C.int2{})
		defer freeV15()
		v15.field_0 = C.int(v5 + int32(uint32(asViewportP(p1).Screen.Min.X)) - int32(uint32(asViewportP(p1).World.Min.X)))
		v12 := int32(AsDrawableP(p2).Field_81)
		v11 := int32(uint32(AsDrawableP(p2).PosVec.Y))
		v15.field_4 = C.int(v11 + v6 - v7)
		v9 := int32(C.sub_48C690(C.int(v5), C.int(v11), C.int(v12), C.int(v8)))
		v10 := 8 - v9/40
		if v10 < 0 {
			v10 = 1
		}
		C.sub_4B6720(v15, C.int(*memmap.PtrInt32(0x5D4594, 1313732)), C.int(v10), 12)
		return 1
	}
	nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
	return 0
}

//export nox_xxx_loadGuides_427070
func nox_xxx_loadGuides_427070() C.int {
	v13Buf, freeV13 := alloc.New([256]byte{})
	defer freeV13()
	v13 := (*C.char)(unsafe.Pointer(&v13Buf[0]))

	names := memmap.PtrT[[40]*C.char](0x587000, 70504)
	guides := memmap.PtrT[[40]guideEntry277](0x5D4594, 740104)
	for idx, namePtr := range names {
		g := &guides[idx]
		v2 := C.sub_44D330(namePtr)
		if v2 == nil {
			return 0
		}
		nox_go_sprintf_277_s(v13, internCStr("creature:%s"), namePtr)
		s1 := nox_strman_loadString_40F1D0(v13, nil, internCStr("C:\\NoxPost\\src\\common\\Magic\\ComGuide.c"), 57)
		g.Title = s1
		if C.strcmp(v2.name, internCStr("Bomber")) == 0 {
			g.TypeID = 0
		} else {
			g.TypeID = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(namePtr))
		}
		nox_go_sprintf_277_s(v13, internCStr("creature_desc:%s"), namePtr)
		v3 := nox_strman_loadString_40F1D0(v13, nil, internCStr("C:\\NoxPost\\src\\common\\Magic\\ComGuide.c"), 65)
		g.Desc = v3

		v4 := *memmap.PtrUint32(0x587000, 71248)
		v5 := *memmap.PtrUint32(0x587000, 71252)
		binary.LittleEndian.PutUint32(v13Buf[0:], v4)
		C.strcpy((*C.char)(unsafe.Pointer(&v13Buf[8])), internCStr("Cage"))
		binary.LittleEndian.PutUint32(v13Buf[4:], v5)
		C.strcat(v13, namePtr)
		v7 := nox_xxx_gLoadImg_42F970(v13)
		g.Img1 = unsafe.Pointer(v7)

		v8 := *memmap.PtrUint32(0x587000, 71264)
		v9 := *memmap.PtrUint32(0x587000, 71268)
		binary.LittleEndian.PutUint32(v13Buf[0:], v8)
		C.strcpy((*C.char)(unsafe.Pointer(&v13Buf[8])), internCStr("k"))
		binary.LittleEndian.PutUint32(v13Buf[4:], v9)
		C.strcat(v13, namePtr)
		vImg2 := nox_xxx_gLoadImg_42F970(v13)
		g.Img2 = unsafe.Pointer(vImg2)
		g.Field20 = 0

		v11 := uint32(v2.sub_class)
		if v11&1 != 0 {
			g.Flags = 1
		} else if v11&2 != 0 {
			g.Flags = 2
		} else {
			g.Flags = 4
		}
	}
	return 1
}

//export sub_4CCEA0
func sub_4CCEA0(a1 *C.uint32_t, a2 C.int) {
	if *memmap.PtrUint32(0x5D4594, 1522964) == 0 {
		*memmap.PtrUint32(0x5D4594, 1522964) = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("Spark")))
	}
	v2 := unsafe.Pointer(a1)
	v3 := int32(uint32(AsDrawableP(v2).PosVec.Y)) - int32(AsDrawableP(v2).Field_9)
	v4 := int32(uint32(AsDrawableP(v2).PosVec.X)) - int32(AsDrawableP(v2).Field_8)
	v18 := v4
	v15 := v3
	absI32 := func(x int32) int32 {
		if x < 0 {
			return -x
		}
		return x
	}
	v6 := absI32(v4) + absI32(v3)
	if v6/7 > 0 {
		v17, freeV17 := alloc.New(C.float2{})
		defer freeV17()
		for v16 := v6 / 7; v16 > 0; v16-- {
			v8 := int32(nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\client\\Drawable\\Update\\Fireball.c"), 46))
			v9 := int32(AsDrawableP(v2).Field_8) + v18*v8/100
			v11 := int32(AsDrawableP(v2).Field_9) + (v15*v8)/100
			v12 := nox_xxx_spriteLoadAdd_45A360_drawable(int(*memmap.PtrInt32(0x5D4594, 1522964)), int(v9), int(v11))
			if v12 != nil {
				p12 := unsafe.Pointer(v12)
				AsDrawableP(p12).UnionEffect().Field_108 = uint32(v9 << 12)
				AsDrawableP(p12).UnionEffect().Field_109 = uint32(v11 << 12)
				v17.field_0 = C.float(float64(-v18))
				v17.field_4 = C.float(float64(-v15))
				v13 := int32(nox_common_randomIntMinMax_415FF0(-25, 25, internCStr("C:\\NoxPost\\src\\client\\Drawable\\Update\\Fireball.c"), 63))
				v14 := int32(C.nox_xxx_math_509ED0(v17)) + v13
				if v14 < 0 {
					v14 += int32((uint32(255-v14) >> 8) << 8)
				}
				AsDrawableP(p12).Field_74_4 = uint8(v14)
				rSpd := int32(nox_common_randomIntMinMax_415FF0(100, 300, internCStr("C:\\NoxPost\\src\\client\\Drawable\\Update\\Fireball.c"), 74))
				AsDrawableP(p12).UnionEffect().Field_110 = uint32(int32(a2) * rSpd)
				rDur := uint32(nox_common_randomIntMinMax_415FF0(30, 45, internCStr("C:\\NoxPost\\src\\client\\Drawable\\Update\\Fireball.c"), 77))
				AsDrawableP(p12).UnionEffect().Field_112 = gameFrame() + rDur
				AsDrawableP(p12).UnionEffect().Field_111 = gameFrame()
				AsDrawableP(p12).ZVal = 28
				AsDrawableP(p12).ZVal2 = 0
				r296 := nox_common_randomIntMinMax_415FF0(-2, 4, internCStr("C:\\NoxPost\\src\\client\\Drawable\\Update\\Fireball.c"), 84)
				AsDrawableP(p12).VelZ = int8(uint8(r296))
				nox_xxx_sprite_45A110_drawable(v12)
			}
		}
	}
}

//export nox_thing_pressure_plate_draw
func nox_thing_pressure_plate_draw(a1 *C.uint32_t, dr *C.nox_drawable) C.int {
	p1 := unsafe.Pointer(a1)
	v2 := unsafe.Pointer(dr)
	if drawableEffectBytes(v2)[0] == 0 && drawableEffectBytes(v2)[1] == 0 && drawableEffectBytes(v2)[2] == 0 &&
		drawableEffectBytes(v2)[3] == 0 && drawableEffectBytes(v2)[4] == 0 && drawableEffectBytes(v2)[5] == 0 {
		return 1
	}
	v4 := int32(uint32(asViewportP(p1).Screen.Min.Y)) - int32(uint32(asViewportP(p1).World.Min.Y))
	v5 := int32(uint32(asViewportP(p1).Screen.Min.X)) - int32(uint32(asViewportP(p1).World.Min.X))
	v20 := v4
	v18 := int32(uint32(AsDrawableP(v2).PosVec.X)) + v5 + int32(nox_float2int(C.float(AsDrawableP(v2).Shape.Box.LeftTop)))
	v6 := int32(uint32(AsDrawableP(v2).PosVec.Y)) + v4 + int32(nox_float2int(C.float(AsDrawableP(v2).Shape.Box.LeftBottom)))
	v19 := int32(uint32(AsDrawableP(v2).PosVec.X)) + v5 + int32(nox_float2int(C.float(AsDrawableP(v2).Shape.Box.RightBottom2)))
	v7 := int32(uint32(AsDrawableP(v2).PosVec.Y)) + v20 + int32(nox_float2int(C.float(AsDrawableP(v2).Shape.Box.RightTop2)))
	v16 := int32(uint32(AsDrawableP(v2).PosVec.X)) + v5 + int32(nox_float2int(C.float(AsDrawableP(v2).Shape.Box.LeftBottom2)))
	v17 := int32(uint32(AsDrawableP(v2).PosVec.Y)) + v20 + int32(nox_float2int(C.float(AsDrawableP(v2).Shape.Box.LeftTop2)))
	v14 := int32(uint32(AsDrawableP(v2).PosVec.X)) + v5 + int32(nox_float2int(C.float(AsDrawableP(v2).Shape.Box.RightTop)))
	v8 := int32(nox_float2int(C.float(AsDrawableP(v2).Shape.Box.RightBottom)))
	v15 := int32(uint32(AsDrawableP(v2).PosVec.Y)) + v20 + v8
	for v12 := int32(0); v12 < 2; v12++ {
		var r, g, b byte
		if v12 != 0 {
			r = drawableEffectBytes(v2)[3]
			g = drawableEffectBytes(v2)[4]
			b = drawableEffectBytes(v2)[5]
		} else {
			r = drawableEffectBytes(v2)[0]
			g = drawableEffectBytes(v2)[1]
			b = drawableEffectBytes(v2)[2]
		}
		nox_set_color_rgb_434430(int(r), int(g), int(b))
		nox_client_drawAddPoint_49F500(int(v12+v18), int(v6))
		nox_client_drawAddPoint_49F500(int(v12+v14), int(v15))
		nox_client_drawLineFromPoints_49E4B0()
		nox_client_drawAddPoint_49F500(int(v12+v19), int(v7))
		nox_client_drawAddPoint_49F500(int(v12+v14), int(v15))
		nox_client_drawLineFromPoints_49E4B0()
		nox_client_drawAddPoint_49F500(int(v12+v18), int(v6))
		nox_client_drawAddPoint_49F500(int(v12+v16), int(v17))
		nox_client_drawLineFromPoints_49E4B0()
		nox_client_drawAddPoint_49F500(int(v12+v19), int(v7))
		nox_client_drawAddPoint_49F500(int(v12+v16), int(v17))
		nox_client_drawLineFromPoints_49E4B0()
	}
	return 1
}

//export nox_xxx_cliShowHelpGui_49C560
func nox_xxx_cliShowHelpGui_49C560() *C.uint32_t {
	v0 := nox_strman_get_lang_code()
	if nox_xxx_guiFontHeightMB_43F320(nil) > 10 {
		v0 = 2
	}
	fname := (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, uintptr(164512+4*v0))))
	res := nox_new_window_from_file(fname, C.nox_go_ptr_wnd_49C760())
	C.dword_5d4594_1305680 = C.uint32_t(uintptr(unsafe.Pointer(res)))
	result := (*C.uint32_t)(unsafe.Pointer(res))
	if res != nil {
		sub_46B120(res, nil)
		nox_xxx_wndShowModalMB_46A8C0(res)
		C.sub_46C690((*C.nox_window)(unsafe.Pointer(res)))
		nox_xxx_windowFocus_46B500(res)
		wPtr := intPtr(C.int(C.dword_5d4594_1305680))
		nox_window_setPos_46A9B0(res,
			(int(C.nox_win_width)-int(int32(uint32(AsWindowP(wPtr).SizeVal.X))))/2,
			(int(C.nox_win_height)-int(int32(uint32(AsWindowP(wPtr).SizeVal.Y))))/2)
		buf1 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1304656))
		buf2 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1304400))
		var v2 *nox_window
		var v4 *C.wchar2_t
		var v7 *C.wchar2_t
		if noxflags.HasGame(noxflags.GameFlag(1)) {
			v2 = nox_xxx_wndGetChildByID_46B0C0(res, 4102)
			v6 := sub_42E8E0(45, 1)
			v3 := nox_strman_loadString_40F1D0(internCStr("Sanchlp.wnd:Help"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\chathelp.c"), 85)
			nox_go_swprintf_277_p(buf1, v3, unsafe.Pointer(v6))
			C.nox_wcscat(buf1, internWStr(" "))
			v7 = sub_42E8E0(8, 1)
			v4 = nox_strman_loadString_40F1D0(internCStr("cdecode.c:KeyToChat"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\chathelp.c"), 87)
		} else {
			v2 = nox_xxx_wndGetChildByID_46B0C0(res, 4102)
			v8 := sub_42E8E0(45, 1)
			v5 := nox_strman_loadString_40F1D0(internCStr("Sanchlp.wnd:ClientHelp"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\chathelp.c"), 94)
			nox_go_swprintf_277_p(buf1, v5, unsafe.Pointer(v8))
			C.nox_wcscat(buf1, internWStr(" "))
			v7 = sub_42E8E0(8, 1)
			v4 = nox_strman_loadString_40F1D0(internCStr("cdecode.c:KeyToChat"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\chathelp.c"), 96)
		}
		nox_go_swprintf_277_p(buf2, v4, unsafe.Pointer(v7))
		C.nox_wcscat(buf1, buf2)
		C.nox_go_window_call_94_277(C.int(uintptr(unsafe.Pointer(v2))), 16385, C.int(uintptr(unsafe.Pointer(buf1))), 0)
		if noxflags.HasGame(noxflags.GameFlag(1)) {
			if sub_459DA0() == 0 {
				C.nox_xxx_guiServerOptsLoad_457500()
			}
			sub_459D80(1)
		}
		if noxflags.HasGame(noxflags.GameFlag(4096)) {
			result = (*C.uint32_t)(intPtr(sub_49C7A0()))
		} else {
			result = (*C.uint32_t)(intPtr(C.int(nox_xxx_isQuest_4D6F50())))
			if result != nil {
				result = (*C.uint32_t)(intPtr(sub_49C7A0()))
			}
		}
	}
	return result
}

//export nox_thing_harpoon_draw
func nox_thing_harpoon_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	return nox_thing_slave_draw(a1, dr)
}

//export nox_thing_harpoon_rope_draw
func nox_thing_harpoon_rope_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(dr)
	ptsBuf, freePts := alloc.New([2]C.int2{})
	defer freePts()
	a1a := &ptsBuf[0]
	a2a := &ptsBuf[1]

	if drawableEffectBytes(p2)[0] == 0 {
		v2 := int32(uint32(asViewportP(p1).World.Min.X))
		v3 := int32(uint32(asViewportP(p1).Screen.Min.X))
		v4 := int32(binary.LittleEndian.Uint16(drawableEffectBytes(p2)[7:]))
		a1a.field_0 = C.int(v3 + int32(binary.LittleEndian.Uint16(drawableEffectBytes(p2)[5:])) - v2)
		v5 := int32(uint32(asViewportP(p1).World.Min.Y))
		v6 := int32(uint32(asViewportP(p1).Screen.Min.Y))
		a1a.field_4 = C.int(v4 - v5 + v6 - 20)
		v7 := int32(binary.LittleEndian.Uint16(drawableEffectBytes(p2)[9:])) - v2
		v8 := int32(binary.LittleEndian.Uint16(drawableEffectBytes(p2)[11:])) - v5
		a2a.field_0 = C.int(v3 + v7)
		a2a.field_4 = C.int(v8 + v6 - 20)
		*memmap.PtrUint32(0x5D4594, 1312492) = uint32(nox_color_rgb_4344A0(144, 104, 64))
		*memmap.PtrUint32(0x5D4594, 1312496) = uint32(nox_color_rgb_4344A0(24, 16, 0))
		C.sub_4B63B0(a1a, a2a)
		return 1
	}
	code1 := int(binary.LittleEndian.Uint32(drawableEffectBytes(p2)[5:]))
	var v10 unsafe.Pointer
	if nox_xxx_netTestHighBit_578B70(C.uint(code1)) != 0 {
		v10 = unsafe.Pointer(nox_xxx_netSpriteByCodeStatic_45A720(code1))
	} else {
		v10 = unsafe.Pointer(nox_xxx_netSpriteByCodeDynamic_45A6F0(code1))
	}
	code2 := int(binary.LittleEndian.Uint32(drawableEffectBytes(p2)[9:]))
	var v11 unsafe.Pointer
	if nox_xxx_netTestHighBit_578B70(C.uint(code2)) != 0 {
		v11 = unsafe.Pointer(nox_xxx_netSpriteByCodeStatic_45A720(code2))
	} else {
		v11 = unsafe.Pointer(nox_xxx_netSpriteByCodeDynamic_45A6F0(code2))
	}
	if v10 != nil && v11 != nil {
		v12 := int32(uint32(asViewportP(p1).World.Min.X))
		v13 := int32(uint32(asViewportP(p1).Screen.Min.X))
		v14 := int32(uint32(asViewportP(p1).Screen.Min.Y))
		v18 := int32(uint32(asViewportP(p1).World.Min.Y))
		a1a.field_0 = C.int(v13 + int32(uint32(AsDrawableP(v10).PosVec.X)) - v12)
		a1a.field_4 = C.int(v14 + int32(uint32(AsDrawableP(v10).PosVec.Y)) - v18)
		a2a.field_0 = C.int(v13 + int32(uint32(AsDrawableP(v11).PosVec.X)) - v12)
		a2a.field_4 = C.int(v14 + int32(uint32(AsDrawableP(v11).PosVec.Y)) - int32(int16(AsDrawableP(v11).ZVal2)) - int32(int16(AsDrawableP(v11).ZVal)) - v18)
		dir := uintptr(AsDrawableP(v10).AnimDir)
		a1a.field_0 += C.int(*memmap.PtrInt32(0x587000, 175864+8*dir))
		a1a.field_4 += C.int(*memmap.PtrInt32(0x587000, 175868+8*dir))
		a2a.field_4 -= 8
		*memmap.PtrUint32(0x5D4594, 1312492) = uint32(nox_color_rgb_4344A0(144, 104, 64))
		*memmap.PtrUint32(0x5D4594, 1312496) = uint32(nox_color_rgb_4344A0(24, 16, 0))
		C.sub_4B63B0(a1a, a2a)
	}
	return 1
}

//export nox_xxx_guiObjlistLoad_4530C0
func nox_xxx_guiObjlistLoad_4530C0(a1 C.int, a2 C.int) C.int {
	v14Buf, freeV14 := alloc.New([66]C.wchar2_t{})
	defer freeV14()
	v14 := &v14Buf[0]

	v2 := uint32(0)
	w := nox_new_window_from_file(internCStr("objlst.wnd"), C.nox_go_ptr_sub_4533D0())
	C.dword_5d4594_1045468 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	C.nox_go_wndSetDrawFn_277(unsafe.Pointer(w), C.nox_go_ptr_sub_453350())
	sub_46B120(w, (*nox_window)(intPtr(a1)))
	nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(w))), a1)
	lb := nox_xxx_wndGetChildByID_46B0C0(w, 1510)
	C.dword_5d4594_1045464 = C.uint32_t(uintptr(unsafe.Pointer(lb)))
	sub_4532E0()
	lbInt := C.int(uintptr(unsafe.Pointer(lb)))
	C.nox_go_window_call_94_277(lbInt, 16399, 0, 0)
	if a2 == 0x1000000 {
		C.dword_5d4594_1045460 = 0
		v7 := nox_strman_loadString_40F1D0(internCStr("Weapons"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\objlst.c"), 321)
		C.nox_wcscpy(v14, v7)
		v8 := int32(4)
		for v9 := 25; v9 > 0; v9-- {
			v10 := C.sub_4159F0(C.int(v8))
			if v10 != 0 {
				C.nox_go_window_call_94_277(lbInt, 16397, v10, -1)
				v2++
			}
			v8 *= 2
		}
	} else if a2 == 0x2000000 {
		C.dword_5d4594_1045460 = 1
		v3 := nox_strman_loadString_40F1D0(internCStr("servopts.wnd:Armor"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\objlst.c"), 308)
		C.nox_wcscpy(v14, v3)
		v4 := int32(1)
		for v5 := 26; v5 > 0; v5-- {
			v6 := C.sub_415E80(C.int(v4))
			if v6 != 0 {
				C.nox_go_window_call_94_277(lbInt, 16397, v6, -1)
				v2++
			}
			v4 *= 2
		}
	}
	C.nox_go_window_call_94_277(lbInt, 16385, C.int(uintptr(unsafe.Pointer(v14Buf))), 0)
	v11 := nox_xxx_wndGetChildByID_46B0C0(w, 1513)
	C.nox_go_window_call_94_277(lbInt, 16408, C.int(uintptr(unsafe.Pointer(v11))), 0)
	v12 := nox_xxx_wndGetChildByID_46B0C0(w, 1514)
	C.nox_go_window_call_94_277(lbInt, 16409, C.int(uintptr(unsafe.Pointer(v12))), 0)
	*memmap.PtrUint32(0x5D4594, uintptr(1045472+4*uint32(C.dword_5d4594_1045460))) = v2
	sub_453750()
	if !noxflags.HasGame(noxflags.GameFlag(1)) || noxflags.HasGame(noxflags.GameFlag(49152)) {
		sub_46AD20((*C.uint)(unsafe.Pointer(w)), 1515, 1533, 0)
	}
	return C.int(C.dword_5d4594_1045468)
}

//export nox_xxx_unitGiveXP_4EF270
func nox_xxx_unitGiveXP_4EF270(a1 C.int, a2 C.float) C.double {
	p1 := intPtr(a1)
	if float64(AsObjectP(p1).Experience) >= float64(a2) {
		return 0.0
	}
	v3 := AsObjectP(p1).UpdateData
	v4 := float64(float32(a2)-AsObjectP(p1).Experience)*float64(memmap.Float32(0x587000, 206148)) + 1.0
	v5 := float32(v4)
	AsObjectP(p1).Experience = float32(v4 + float64(AsObjectP(p1).Experience))
	C.sub_56FA40(C.int(asPlayerUpdate(v3).Player.ProtUnitExperience), C.float(v5))
	C.sub_4D81A0(a1)
	sub_4EF2E0_exp_level(a1)
	return C.double(v5)
}

//export nox_xxx_soloMonsterKillReward_4EE500_obj_health
func nox_xxx_soloMonsterKillReward_4EE500_obj_health(a1 C.int) {
	if a1 == 0 {
		return
	}
	if !noxflags.HasGame(noxflags.GameFlag(2048)) {
		return
	}
	p1 := intPtr(a1)
	v2 := unsafe.Pointer(AsObjectP(p1).Obj130)
	if v2 == nil {
		return
	}
	v3 := C.int(1)
	v4Obj := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(v2))
	v4 := unsafe.Pointer(v4Obj)
	if uint8(AsObjectP(v4).ObjClass)&4 == 0 {
		return
	}
	v5 := 0
	if v2 != v4 {
		for v2 != v4 {
			if v5 != 0 {
				break
			}
			if uint8(AsObjectP(v2).ObjClass)&2 != 0 {
				v3 = C.nox_xxx_creatureIsMonitored_500CC0((*C.nox_object_t)(v4), (*C.nox_object_t)(v2))
				v5 = 1
			}
			v2 = unsafe.Pointer(AsObjectP(v2).ObjOwner)
		}
		if v3 == 0 {
			return
		}
	}
	v6 := nox_xxx_unitGiveXP_4EF270(C.int(uintptr(v4)), C.float(AsObjectP(p1).Experience))
	if float64(v6) > 0.0 {
		v7 := nox_strman_loadString_40F1D0(internCStr("gainpoints"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\health.c"), 172)
		nox_go_netSendLineMessage_277_u(C.int(uintptr(v4)), v7, C.uint(uint32(int64(v6))))
	}
}

//export sub_57AF30
func sub_57AF30(a1 C.int, a2 C.int) {
	if !(C.dword_5d4594_2523804 != 1 && nox_xxx_checkGameFlagPause_413A50() == 0) {
		return
	}
	v2 := uint32(a1)
	if a1 != 0 {
		C.dword_5d4594_2523780 = C.uint32_t(a1)
	} else {
		v2 = uint32(C.dword_5d4594_2523780)
	}
	var v3 unsafe.Pointer
	if a2 != 0 {
		if a2 != 1 {
			v3 = intPtr(C.int(C.dword_5d4594_2523776))
		} else {
			v3 = unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(internCStr("OblivionUp")))
			v2 = uint32(C.dword_5d4594_2523780)
			C.dword_5d4594_2523776 = C.uint32_t(uintptr(v3))
		}
	} else {
		v3 = unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(internCStr("LevelUp")))
		v2 = uint32(C.dword_5d4594_2523780)
		C.dword_5d4594_2523776 = C.uint32_t(uintptr(v3))
	}
	if v3 != nil {
		if v2 != 0 {
			p2 := intPtr(C.int(v2))
			nox_xxx_createAt_4DAA50((*nox_object_t)(v3), nil, C.float(AsObjectP(p2).PosVec.X), C.float(AsObjectP(p2).PosVec.Y))
		} else {
			nox_xxx_objectFreeMem_4E38A0((*nox_object_t)(v3))
			C.dword_5d4594_2523776 = 0
		}
		v2 = uint32(C.dword_5d4594_2523780)
	}
	if (a2 == 0 || a2 == 1) && v2 != 0 {
		p2 := intPtr(C.int(v2))
		C.nox_xxx_netSendPointFx_522FF0(C.char(-102), (*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)))
		v2 = uint32(C.dword_5d4594_2523780)
	}
	set5000 := false
	if a2 == 0 {
		if v2 == 0 {
			set5000 = true
		} else {
			p2 := intPtr(C.int(v2))
			nox_xxx_aud_501960(902, (*nox_object_t)(p2), 2, int32(AsObjectP(p2).NetCode))
			v4 := nox_strman_loadString_40F1D0(internCStr("expLevel.c:LevelUP"), nil, internCStr("C:\\NoxPost\\src\\common\\GameMech\\PauseFX.c"), 109)
			nox_go_netSendLineMessage_277_0(C.int(C.dword_5d4594_2523780), v4)
			v2 = uint32(C.dword_5d4594_2523780)
		}
	}
	if !set5000 {
		if v2 != 0 {
			p2 := intPtr(C.int(v2))
			v5 := AsObjectP(p2).UpdateData
			if C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p2), 30) == 1 {
				asPlayerUpdate(v5).Field59_0 = 4
			}
		}
		if a2 != 0 {
			*memmap.PtrUint32(0x5D4594, 2523796) = 0
			if a2 == 1 {
				set5000 = true
			}
		} else {
			set5000 = true
		}
	}
	if set5000 {
		*memmap.PtrUint32(0x5D4594, 2523796) = 5000
	}
	*memmap.PtrUint32(0x5D4594, 2523800) = 0
	*memmap.PtrUint32(0x5D4594, 2523772) = uint32(a2)
	C.dword_5d4594_2523804 = 1
	sub_413A00(1)
	*memmap.PtrUint64(0x5D4594, 2523788) = uint64(nox_platform_get_ticks())
}

//export nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide
func nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(a1 C.int, a2 C.int, a3 C.int) C.int {
	v3 := intPtr(a1)
	if uint8(AsObjectP(v3).ObjClass)&4 == 0 {
		return 0
	}
	if a2 <= 0 || a2 >= 41 {
		v16 := nox_strman_loadString_40F1D0(internCStr("AwardGuideError"), nil, internCStr("C:\\NoxPost\\src\\Server\\Magic\\PlyrGide.c"), 39)
		nox_go_netSendLineMessage_277_0(a1, v16)
		return 0
	}
	v4 := AsObjectP(v3).UpdateData
	v5 := unsafe.Pointer(asPlayerUpdate(v4).Player)

	if AsPlayerP(v5).BeastScrollLvl[a2] != 0 {
		return 0
	}
	AsPlayerP(v5).BeastScrollLvl[a2] = 1
	pInfo := unsafe.Pointer(asPlayerUpdate(v4).Player)
	C.nox_xxx_playerAwardSpellProtectionCRC_56FCE0(C.int(AsPlayerP(pInfo).Prot4640), a2, C.int(AsPlayerP(pInfo).BeastScrollLvl[a2]))
	if a3 != 0 {
		nox_xxx_aud_501960(227, (*nox_object_t)(v3), 0, 0)
		C.nox_xxx_netSendRewardNotify_4FAD50(a1, 1, a1, C.char(a2))
	}
	groups := unsafe.Slice((**uint32)(memmap.PtrOff(0x587000, 216292)), 64)
	for _, v9 := range groups {
		if v9 == nil {
			break
		}
		row := unsafe.Slice(v9, 64)
		if uint32(a2) == row[0] {
			for _, v10 := range row[1:] {
				if v10 == 0 {
					break
				}
				pi := unsafe.Pointer(asPlayerUpdate(v4).Player)

				AsPlayerP(pi).BeastScrollLvl[v10] = 1
				C.nox_xxx_playerAwardSpellProtectionCRC_56FCE0(C.int(AsPlayerP(pi).Prot4640), C.int(v10), C.int(AsPlayerP(pi).BeastScrollLvl[v10]))
			}
		}
	}
	if a3 != 0 {
		for i := nox_common_playerInfoGetFirst_416EA0(); i != nil; i = nox_common_playerInfoGetNext_416EE0(i) {
			v14 := uint32(uintptr(unsafe.Pointer(AsPlayerP(unsafe.Pointer(i)).PlayerUnit)))
			if v14 != uint32(a1) && v14 != 0 {
				C.nox_xxx_netSendRewardNotify_4FAD50(C.int(v14), 1, a1, C.char(a2))
			}
		}
	}
	C.nox_xxx_netReportGuideAward_4D8000(a1, C.char(a2), C.char(a3), 0)
	return 1
}

//export nox_thing_vortex_draw
func nox_thing_vortex_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(dr)
	if *memmap.PtrUint32(0x5D4594, 1313820) == 0 {
		C.dword_5d4594_1313816 = C.uint32_t(nox_color_rgb_4344A0(170, 170, 170))
		*memmap.PtrUint32(0x5D4594, 1313820) = 1
	}
	ptsBuf, freePts := alloc.New([3]C.int2{})
	defer freePts()
	xLeft := &ptsBuf[0]
	a2a := &ptsBuf[1]
	a3 := &ptsBuf[2]

	v2 := uintptr(8 * uint32(drawableEffectBytes(p2)[16]))
	v3 := int32(drawableEffectBytes(p2)[18])
	a2a.field_0 = C.int(int32(AsDrawableP(p2).UnionEffect().Field_110) + v3*(*memmap.PtrInt32(0x587000, 192088+v2))/16)
	a2a.field_4 = C.int(int32(AsDrawableP(p2).UnionEffect().Field_111) + v3*(*memmap.PtrInt32(0x587000, 192092+v2))/16)
	sub_4739E0((*C.uint32_t)(unsafe.Pointer(a1)), a2a, xLeft)
	xLeft.field_4 -= C.int(int16(AsDrawableP(p2).ZVal))
	v4 := int32(xLeft.field_4)
	vp := asViewportP(p1)
	if int32(xLeft.field_0) <= int32(vp.Screen.Min.X) || int32(xLeft.field_0) >= int32(vp.Screen.Max.X) ||
		v4 <= int32(vp.Screen.Min.Y) || v4 >= int32(vp.Screen.Max.Y) {
		nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
		return 0
	}
	if int32(a2a.field_4) >= int32(AsDrawableP(p2).UnionEffect().Field_111) {
		C.sub_4B6720(xLeft, C.int(AsDrawableP(p2).UnionEffect().Field_108), 3, 5)
		nox_client_drawSetColor_434460(int(AsDrawableP(p2).UnionEffect().Field_109))
		nox_xxx_drawPointMB_499B70(int(xLeft.field_0), int(xLeft.field_4), 3)
	} else {
		C.sub_4B6720(xLeft, C.int(C.dword_5d4594_1313816), 2, 4)
		nox_client_drawSetColor_434460(int(C.dword_5d4594_1313816))
		nox_xxx_drawPointMB_499B70(int(xLeft.field_0), int(xLeft.field_4), 2)
	}
	nox_client_drawAddPoint_49F500(int(xLeft.field_0), int(xLeft.field_4))
	v6 := int8(drawableEffectBytes(p2)[17])
	v7 := int32(drawableEffectBytes(p2)[16]) - 2*int32(v6)
	if v6 > 0 {
		if v7 < 0 {
			v7 += 0x100
		}
	} else if v7 >= 256 {
		v7 -= 256
	}
	v8 := int32(drawableEffectBytes(p2)[18])
	a2a.field_0 = C.int(int32(AsDrawableP(p2).UnionEffect().Field_110) + int32(uint32(v8)*(*memmap.PtrUint32(0x587000, uintptr(192088+8*v7)))/16))
	a2a.field_4 = C.int(int32(AsDrawableP(p2).UnionEffect().Field_111) + int32(uint32(v8)*(*memmap.PtrUint32(0x587000, uintptr(192092+8*v7)))/16))
	sub_4739E0((*C.uint32_t)(unsafe.Pointer(a1)), a2a, xLeft)
	xLeft.field_4 -= C.int(int16(AsDrawableP(p2).ZVal))
	nox_client_drawAddPoint_49F500(int(xLeft.field_0), int(xLeft.field_4))
	if int32(a2a.field_4) >= int32(AsDrawableP(p2).UnionEffect().Field_111) {
		nox_client_drawSetColor_434460(int(AsDrawableP(p2).UnionEffect().Field_109))
	} else {
		nox_client_drawSetColor_434460(int(C.dword_5d4594_1313816))
	}
	nox_client_drawLineFromPoints_49E4B0()
	drawableEffectBytes(p2)[16] = drawableEffectBytes(p2)[16] + drawableEffectBytes(p2)[17]
	AsDrawableP(p2).ZVal = AsDrawableP(p2).ZVal + uint16(drawableEffectBytes(p2)[19])
	sub_4739E0((*C.uint32_t)(unsafe.Pointer(a1)), (*C.int2)(unsafe.Pointer(&asDrawable(dr).PosVec)), a3)
	v11 := float32(float64(int16(AsDrawableP(p2).ZVal)) * 0.0024999999 * 50.0)
	v9 := int32(nox_float2int(C.float(v11)))
	if 50-v9 <= 0 {
		nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
		return 0
	}
	drawableEffectBytes(p2)[18] = uint8(50 - v9)
	return 1
}

//export nox_thing_summon_effect_draw
func nox_thing_summon_effect_draw(a1 *C.int, dr *C.nox_drawable) C.int {
	v2 := unsafe.Pointer(dr)
	v15 := int32(uint32(AsDrawableP(v2).PosVec.X))
	v17 := int32(uint32(AsDrawableP(v2).PosVec.Y))
	v5 := (*C.nox_thing_animate_draw_t)(AsDrawableP(v2).DrawData)
	v18 := AsDrawableP(v2).AnimFrameSlave
	v6 := C.dword_5d4594_1313740
	if v6 == 0 {
		v6 = C.uint32_t(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("BlueSpark")))
		C.dword_5d4594_1313740 = v6
	}
	v7 := gameFrame() - AsDrawableP(v2).AnimStart
	v8 := uint32(drawableEffectWords(v2)[2])
	if v7 < v8 {
		if int32(v7) >= int32(v8)-1 {
			C.nox_xxx_makePointFxCli_499610(C.int(v6), 50, 1000, 30, C.int(uint32(AsDrawableP(v2).PosVec.X)), C.int(uint32(AsDrawableP(v2).PosVec.Y)))
		}
		C.nox_thing_animate_draw((*C.uint)(unsafe.Pointer(a1)), dr)
		v10 := uint32(0)
		pts := memmap.PtrT[[26]summonOff277](0x587000, 192088)
		for k := range pts {
			cnt := uint32(v5.count)
			if v10 >= cnt {
				v10 = 0
			}
			v12 := (v10 + gameFrame() + AsDrawableP(v2).NetCode32) / (uint32(v5.frame_dur) + 1)
			AsDrawableP(v2).AnimFrameSlave = v12
			if v12 >= cnt {
				AsDrawableP(v2).AnimFrameSlave = v12 % cnt
			}
			v5.kind = 5
			v13 := v15 + 2*pts[k].X
			AsDrawableP(v2).PosVec.X = int(uint32(v13))
			v14 := v17 + 2*pts[k].Y
			AsDrawableP(v2).PosVec.Y = int(uint32(v14))
			if v13 >= 0 && v13 < 5888 && v14 >= 0 && v14 < 5888 {
				C.nox_thing_animate_draw((*C.uint)(unsafe.Pointer(a1)), dr)
			}
			v10++
		}
		AsDrawableP(v2).PosVec.X = int(uint32(v15))
		AsDrawableP(v2).PosVec.Y = int(uint32(v17))
		AsDrawableP(v2).AnimFrameSlave = v18
		v5.kind = 2
		nox_client_drawEnableAlpha_434560(1)
		v16 := int64(AsDrawableP(v2).AnimStart)
		alpha := int64((float64(gameFrame()) - float64(v16)) / float64(drawableEffectWords(v2)[2]) * 255.0)
		nox_client_drawSetAlpha_434580(C.uchar(alpha))
		subDr := AsDrawableP(v2).UnionEffect().Field_108
		fnPtr := AsDrawableP(intPtr(C.int(subDr))).DrawFuncPtr
		C.nox_go_call_draw_fn_277(fnPtr, a1, C.uint32_t(subDr))
		nox_client_drawEnableAlpha_434560(0)
		return 1
	}
	nox_xxx_spriteDelete_45A4B0((*nox_drawable)(intPtr(C.int(AsDrawableP(v2).UnionEffect().Field_108))))
	nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
	return 0
}

//export sub_49C820
func sub_49C820() C.int {
	w := nox_new_window_from_file(internCStr("conntype.wnd"), C.nox_go_ptr_sub_49CA60())
	C.dword_5d4594_1305684 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	sub_46B120(w, nil)
	nox_xxx_wndShowModalMB_46A8C0(w)
	C.sub_46C690((*C.nox_window)(unsafe.Pointer(w)))
	nox_xxx_windowFocus_46B500(w)
	sub_49C910()
	wPtr := unsafe.Pointer(w)
	nox_window_setPos_46A9B0(w,
		int(C.nox_win_width)/2-int(int32(uint32(AsWindowP(wPtr).SizeVal.X)))/2,
		int(C.nox_win_height)/2-int(int32(uint32(AsWindowP(wPtr).SizeVal.Y)))/2)
	C.nox_xxx_guiServerOptsLoad_457500()
	sub_459D80(1)
	v0 := nox_xxx_wndGetChildByID_46B0C0(w, 10352)
	v0Int := C.int(uintptr(unsafe.Pointer(v0)))
	connNames := memmap.PtrT[[4]*C.char](0x587000, 164928)
	for _, cname := range connNames {
		v2 := nox_strman_loadString_40F1D0(cname, nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\conntype.c"), 158)
		C.nox_go_window_call_94_277(v0Int, 16397, C.int(uintptr(unsafe.Pointer(v2))), -1)
	}
	return C.nox_go_window_call_94_277(v0Int, 16403, 0, 0)
}

//export sub_49C910
func sub_49C910() *C.uint32_t {
	w := (*nox_window)(intPtr(C.int(C.dword_5d4594_1305684)))
	v0 := nox_xxx_wndGetChildByID_46B0C0(w, 10352)
	v1 := unsafe.Pointer(v0)
	connNames := memmap.PtrT[[4]*C.char](0x587000, 164928)
	fnt := AsWindowP(v1).DrawData().FontPtr
	v3 := int32(5 * (nox_xxx_guiFontHeightMB_43F320(fnt) + 1))
	AsWindowP(v1).EndPos.Y = int(uint32(int32(uint32(AsWindowP(v1).Off.Y)) + v3 + 2))
	AsWindowP(v1).SizeVal.Y = int(uint32(v3 + 2))
	szBuf, freeSz := alloc.New(C.int2{})
	defer freeSz()
	v11 := &szBuf.field_0
	v12 := &szBuf.field_4
	v4 := int32(0)
	for _, cname := range connNames {
		v5 := nox_strman_loadString_40F1D0(cname, nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\conntype.c"), 53)
		nox_xxx_drawGetStringSize_43F840(fnt, v5, v11, nil, 0)
		if int32(*v11) > v4 {
			v4 = int32(*v11)
		}
	}
	v6 := v4 + 7
	nox_xxx_drawGetStringSize_43F840(fnt, &(*C.nox_window)(v1).draw_data.text[0], v12, nil, 0)
	if v6 <= int32(*v12) {
		v6 = int32(*v12)
	}
	v7 := int32(uint32(AsWindowP(v1).Off.X))
	AsWindowP(v1).SizeVal.X = int(uint32(v6))
	AsWindowP(v1).EndPos.X = int(uint32(v7 + v6))
	wPtr := unsafe.Pointer(w)
	AsWindowP(wPtr).Off.X = int(uint32(v7 - 40))
	AsWindowP(wPtr).Off.Y = int(uint32(int32(uint32(AsWindowP(v1).Off.Y)) - 40))
	AsWindowP(wPtr).EndPos.X = int(uint32(int32(uint32(AsWindowP(v1).EndPos.X)) + 40))
	AsWindowP(wPtr).EndPos.Y = int(uint32(int32(uint32(AsWindowP(v1).EndPos.Y)) + 40))
	AsWindowP(wPtr).SizeVal.X = int(uint32(int32(uint32(AsWindowP(v1).SizeVal.X)) + 80))
	AsWindowP(wPtr).SizeVal.Y = int(uint32(int32(uint32(AsWindowP(v1).SizeVal.Y)) + 80))
	res := nox_xxx_wndGetChildByID_46B0C0(w, 10353)
	rp := unsafe.Pointer(res)
	AsWindowP(rp).Off.Y = int(uint32(int32(uint32(AsWindowP(v1).EndPos.Y)) + 10))
	v9 := int32(uint32(AsWindowP(rp).SizeVal.X))
	v10 := int32(uint32(AsWindowP(rp).Off.Y))
	AsWindowP(rp).Off.X = int(uint32(int32(uint32(AsWindowP(v1).EndPos.X)) - v9))
	AsWindowP(rp).EndPos.Y = int(uint32(v10 + int32(uint32(AsWindowP(rp).SizeVal.Y))))
	AsWindowP(rp).EndPos.X = int(uint32(v9 + int32(uint32(AsWindowP(rp).Off.X))))
	return (*C.uint32_t)(rp)
}

//export sub_49B4B0
func sub_49B4B0(a1 *C.ushort) C.int {
	type gameOverStats277 struct {
		_          uint16
		Generators uint16
		Secrets    uint16
		Kills      uint16
	}
	stats := (*gameOverStats277)(unsafe.Pointer(a1))
	w := (*nox_window)(intPtr(C.int(C.dword_5d4594_1303452)))
	nox_window_set_hidden(w, 0)
	nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(w)), 1)
	C.nox_xxx_clientPlaySoundSpecial_452D80(1007, 100)
	szBuf, freeSz := alloc.New(C.int2{})
	defer freeSz()
	v15 := &szBuf.field_0
	v14 := &szBuf.field_4
	nox_window_get_size((*C.nox_window)(unsafe.Pointer(w)), v15, v14)
	nox_window_setPos_46A9B0(w, int(C.nox_win_width)/2-int(*v15)/2, int(C.nox_win_height)/2-int(*v14)/2)

	v1 := nox_strman_loadString_40F1D0(internCStr("GGOver.wnd:GeneratorsDestroyed"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\GUIGGOvr.c"), 178)
	nox_go_swprintf_277_i((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1302172)), v1, C.int(stats.Generators))
	v2 := nox_strman_loadString_40F1D0(internCStr("GGOver.wnd:NumSecretsFound"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\GUIGGOvr.c"), 181)
	nox_go_swprintf_277_i((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1301916)), v2, C.int(stats.Secrets))
	v3 := nox_strman_loadString_40F1D0(internCStr("GGOver.wnd:Kills"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\GUIGGOvr.c"), 183)
	nox_go_swprintf_277_i((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1302428)), v3, C.int(stats.Kills))
	nox_go_swprintf_277_0((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1303196)), (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1303460)))

	v4 := nox_xxx_wndGetChildByID_46B0C0(w, 10710)
	sub_46AEE0(C.int(uintptr(unsafe.Pointer(v4))), C.int(uintptr(memmap.PtrOff(0x5D4594, 1302172))))
	v5 := nox_xxx_wndGetChildByID_46B0C0(w, 10705)
	sub_46AEE0(C.int(uintptr(unsafe.Pointer(v5))), C.int(uintptr(memmap.PtrOff(0x5D4594, 1302940))))
	v6 := nox_xxx_wndGetChildByID_46B0C0(w, 10706)
	sub_46AEE0(C.int(uintptr(unsafe.Pointer(v6))), C.int(uintptr(memmap.PtrOff(0x5D4594, 1302684))))
	v7 := nox_xxx_wndGetChildByID_46B0C0(w, 10707)
	sub_46AEE0(C.int(uintptr(unsafe.Pointer(v7))), C.int(uintptr(memmap.PtrOff(0x5D4594, 1301916))))
	v8 := nox_xxx_wndGetChildByID_46B0C0(w, 10708)
	sub_46AEE0(C.int(uintptr(unsafe.Pointer(v8))), C.int(uintptr(memmap.PtrOff(0x5D4594, 1302428))))
	v9 := nox_xxx_wndGetChildByID_46B0C0(w, 10711)
	sub_46AEE0(C.int(uintptr(unsafe.Pointer(v9))), C.int(uintptr(memmap.PtrOff(0x5D4594, 1303196))))
	res := gameFrame()
	*memmap.PtrUint32(0x5D4594, 1303456) = gameFrame()
	return C.int(res)
}

//export sub_49B6E0
func sub_49B6E0() C.int {
	result := C.int(C.dword_5d4594_1303452)
	if C.dword_5d4594_1303452 != 0 {
		w := (*nox_window)(intPtr(C.int(C.dword_5d4594_1303452)))
		result = C.int(wndIsShown_nox_xxx_wndIsShown_46ACC0(w))
		if result == 0 {
			v1 := int32(*memmap.PtrUint32(0x5D4594, 1303456) + 30*gameFPS() - gameFrame())
			if v1 < 0 {
				v1 = 0
			}
			if C.dword_8531A0_2576 != 0 && AsPlayerP(intPtr(C.int(C.dword_8531A0_2576))).PlayerInd == 31 {
				C.nox_wcscpy((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1301852)), (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1303464)))
			} else {
				v4 := uint32(v1) / gameFPS()
				v2 := nox_strman_loadString_40F1D0(internCStr("Rules.c:Time"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\GUIGGOvr.c"), 265)
				nox_go_swprintf_277_time((*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1301852)), v2, C.int(v4))
			}
			v3 := nox_xxx_wndGetChildByID_46B0C0(w, 10712)
			result = sub_46AEE0(C.int(uintptr(unsafe.Pointer(v3))), C.int(uintptr(memmap.PtrOff(0x5D4594, 1301852))))
		}
	}
	return result
}

func nox_go_sprintf_277_s(dst *C.char, fmt *C.char, s *C.char) C.int {
	return C.int(noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), s))
}

func nox_go_swprintf_277_0(dst *C.wchar2_t, fmt *C.wchar2_t) C.int {
	return C.int(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt)))
}

func nox_go_swprintf_277_i(dst *C.wchar2_t, fmt *C.wchar2_t, v C.int) C.int {
	return C.int(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), v))
}

func nox_go_swprintf_277_p(dst *C.wchar2_t, fmt *C.wchar2_t, p unsafe.Pointer) C.int {
	return C.int(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), p))
}

func nox_go_swprintf_277_time(dst *C.wchar2_t, s *C.wchar2_t, v C.int) C.int {
	return C.int(noxSwprintfG(unsafe.Pointer(dst), "%s - %d", s, v))
}

func nox_go_netSendLineMessage_277_0(a1 C.int, fmt *C.wchar2_t) C.int {
	return C.int(nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(uintptr(a1)), fmt))
}

func nox_go_netSendLineMessage_277_u(a1 C.int, fmt *C.wchar2_t, v C.uint) C.int {
	return C.int(nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(uintptr(a1)), fmt, v))
}
