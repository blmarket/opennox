package legacy

/*
#include <stdlib.h>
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
#include "client__drawable__update__fireball.h"
#include "client__shell__inputcfg__inputcfg.h"
#include "client__shell__optsback.h"
#include "client__system__ctrlevnt.h"
#include "client__video__draw_common.h"

extern uint32_t dword_8531A0_2572;
extern uint32_t dword_8531A0_2576;
extern unsigned int nox_player_netCode_85319C;
extern int nox_win_width;
extern int nox_win_height;
extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_blue_2650684;
extern uint32_t dword_5d4594_1321520;
extern uint32_t dword_5d4594_1321800;
extern uint32_t dword_5d4594_1522604;
extern nox_gui_animation* nox_wnd_xxx_1522608;
extern uint32_t dword_5d4594_1522612;
extern nox_window* dword_5d4594_1522616;
extern nox_window* dword_5d4594_1522620;
extern nox_window* dword_5d4594_1522624;
extern nox_window* dword_5d4594_1522628;
extern uint32_t dword_5d4594_1522632;

void nox_common_writecfgfile(char* a1);

static int c300_call94(void* win, int msg, int a3, int a4) {
	return nox_window_call_field_94_fnc((nox_window*)win, msg, a3, a4, "globals300.go", 0);
}
static nox_window* c300_new_progressbar(int a1, int a2, int a3, int a4, int a5, int a6) {
	return nox_window_new((nox_window*)(uintptr_t)a1, a2, a3, a4, a5, a6, sub_4CAF80);
}
static uint32_t c300_new_wnd_inputcfg() {
	return (uint32_t)(uintptr_t)nox_new_window_from_file("InputCfg.wnd", sub_4CBE70);
}
static void c300_setup_inputcfg_procs() {
	nox_xxx_wndSetWindowProc_46B300((nox_window*)(uintptr_t)dword_5d4594_1522604, sub_4A18E0);
}
static void c300_setup_inputcfg_anim() {
	nox_wnd_xxx_1522608->field_12 = sub_4CBB70;
	nox_wnd_xxx_1522608->fnc_done_out = sub_4CBBB0;
}
static void c300_setup_inputcfg_children() {
	nox_xxx_wndSetProc_46B2C0(dword_5d4594_1522616, sub_4CBF60);
	nox_xxx_wndSetWindowProc_46B300(dword_5d4594_1522624, sub_4CC140);
	nox_xxx_wndSetWindowProc_46B300(dword_5d4594_1522628, sub_4CC140);
}
static void c300_setup_inputcfg_980() {
	nox_xxx_wndSetProc_46B2C0((nox_window*)(uintptr_t)dword_5d4594_1522612, sub_4CBE70);
	nox_xxx_wndSetWindowProc_46B300((nox_window*)(uintptr_t)dword_5d4594_1522612, sub_4CC170);
}
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

type progressBarWin300 struct {
	_      [4]byte
	Flags  uint32 // 4
	Width  uint32 // 8
	Height uint32 // 12
	_      [16]byte
	Value  uint32 // 32
}

type drawableFallEffect300 struct {
	Frame  uint32  // 108, 432
	Z      float32 // 109, 436
	VelZ   float32 // 110, 440
	Bounce float32 // 111, 444
}

//export nox_xxx_drawObject_4C4770_draw
func nox_xxx_drawObject_4C4770_draw(vp *C.nox_draw_viewport_t, dr *C.nox_drawable, img unsafe.Pointer) {
	a1 := unsafe.Pointer(vp)
	a2 := unsafe.Pointer(dr)
	v53 := int32(0)
	v54 := int32(0)
	if C.dword_5d4594_1321520 == 0 {
		cs := C.CString("Ghost")
		C.dword_5d4594_1321520 = C.uint32_t(C.nox_xxx_getTTByNameSpriteMB_44CFC0(cs))
		C.free(unsafe.Pointer(cs))
	}
	if uint8(AsDrawableP(a2).ObjClass)&4 != 0 {
		netCode := AsDrawableP(a2).NetCode32
		v4 := unsafe.Pointer(C.nox_common_playerInfoGetByID_417040(C.int(netCode)))
		if uint32(C.nox_player_netCode_85319C) == netCode {
			if v4 != nil && uint8(AsPlayerP(v4).Field3680)&1 != 0 {
				v54 = 1
			}
		} else if v4 != nil && uint8(AsPlayerP(v4).Field3680)&1 != 0 {
			return
		}
		v5 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
		if v5 != nil {
			v6 := C.nox_xxx_objGetTeamByNetCode_418C80(C.int(netCode))
			if v6 != nil {
				if uint32(C.nox_player_netCode_85319C) == netCode ||
					C.nox_xxx_servCompareTeams_419150(C.int(uintptr(unsafe.Pointer(v5))), C.int(uintptr(unsafe.Pointer(v6)))) != 0 {
					v53 = 1
				}
			}
		}
	}
	v7 := int32(AsDrawableP(a2).PosVec.X)
	a3a := C.int(0)
	v8 := int32(asViewportP(a1).Screen.Min.X)
	v9 := v7 - int32(asViewportP(a1).World.Min.X)
	v10 := int32(asViewportP(a1).Screen.Min.Y)
	v11 := int32(int16(AsDrawableP(a2).ZVal2))
	v59a := v9 + v8 - int32(uint8(AsDrawableP(a2).Field_0))
	v12 := int32(AsDrawableP(a2).PosVec.Y)
	v13 := v12 - v11 - int32(uint8(AsDrawableP(a2).Field_0>>8)) - int32(int16(AsDrawableP(a2).ZVal))
	v14 := int32(asViewportP(a1).World.Min.Y)
	v59b := v10 + v13 - v14
	a4 := C.nox_win_width
	var a1a, a2a C.int2
	if memmap.Uint32(0x587000, 80808) != 0 {
		v15 := uint32(AsDrawableP(a2).ObjFlags)
		if v15&0x40000000 == 0 && v15&1 == 0 && uint8(AsDrawableP(a2).ObjClass)&0x80 != 0 {
			v16 := v9 + v8
			a1a.field_0 = C.int(v16)
			v17 := v10 + v12 - v14
			v18 := AsDrawableP(a2).Field_74_4
			a1a.field_4 = C.int(v17)
			v20 := uintptr(8 * uint32(v18))
			v21 := v16 + memmap.Int32(0x587000, 196184+v20)
			v22 := v17 + memmap.Int32(0x587000, 196188+v20)
			a2a.field_0 = C.int(v21)
			a2a.field_4 = C.int(v22)
			if v18 < 0x18 && v18 != 0 && (v18 < 8 || v18 > 0x10) {
				v23 := (v21 + v16) >> 1
				v24 := (v22 + v17) >> 1
				if C.sub_4C5630(C.int(v23-5), C.int(v23-5), C.int(v24)) != 0 {
					a1a.field_0 -= 2
					a2a.field_0 -= 2
				} else if C.sub_4C5630(C.int(v23+5), C.int(v23+5), C.int(v24)) != 0 {
					a1a.field_0 += 2
					a2a.field_0 += 2
				}
			} else {
				v25 := (v22 + v17) >> 1
				v26 := (v21 + v16) >> 1
				if C.sub_4C5630(C.int(v26), C.int(v26), C.int(v25-5)) != 0 {
					a1a.field_4 -= 2
					a2a.field_4 -= 2
				} else if C.sub_4C5630(C.int(v26), C.int(v26), C.int(v25+5)) != 0 {
					a1a.field_4 += 2
					a2a.field_4 += 2
				}
			}
			if C.sub_4C42A0(&a1a, &a2a, &a3a, &a4) == 0 {
				return
			}
		}
	}
	var v28 unsafe.Pointer
	if (uint32(AsDrawableP(a2).ObjClass)&0x80000 != 0 && uint32(AsDrawableP(a2).ObjFlags)&0x1000000 != 0) || uint32(AsDrawableP(a2).ObjFlags)&0x40000000 != 0 {
		v28 = memmap.PtrOff(0x587000, 185472)
	} else {
		v28 = unsafe.Pointer(C.sub_469920((*C.nox_point)(unsafe.Pointer(&asDrawable((*nox_drawable)(a2)).PosVec))))
	}
	v29 := int16(AsDrawableP(a2).ZVal)
	a2b := 0
	var v30 int32
	if v29 < 0 {
		if memmap.Int32(0x5D4594, 1321512) < 0 && a2 == *(*unsafe.Pointer)(memmap.PtrOff(0x5D4594, 1321516)) {
			a2b = 1
		}
		v30 = -int32(v29)
	}
	*memmap.PtrUint32(0x5D4594, 1321516) = uint32(uintptr(a2))
	a1a.field_0 = C.int(v30)
	*memmap.PtrUint32(0x5D4594, 1321512) = uint32(int32(v29))

	if bool(C.nox_client_drawable_testBuff_4356C0(dr, 25)) {
		C.nox_xxx_draw_434600(1)
		C.nox_draw_setColorMultAndIntensity_433E40(C.int(C.nox_color_blue_2650684))
	} else if uint8(AsDrawableP(a2).ObjClass)&2 != 0 && uint32(AsDrawableP(a2).ObjFlags)&0x40000000 != 0 && uint32(AsDrawableP(a2).ObjFlags)&0x8020 == 0 {
		C.nox_xxx_draw_434600(1)
		C.nox_draw_setColorMultAndIntensity_433E40(C.int(C.nox_color_blue_2650684))
	} else {
		C.sub_4345F0(1)
		rgb := (*noxrender.RGB)(v28)
		C.nox_draw_setColorMultAndIntensityRGB_433CD0(C.uchar(rgb.R), C.uchar(rgb.G), C.uchar(rgb.B))
	}

	if AsDrawableP(a2).Field_120 != 0 {
		v36 := float64(gameFrame() - AsDrawableP(a2).Field_85)
		v37 := 1.0 - v36/float64(int32(gameFPS()))
		if v37 < 0.0 {
			v37 = 0.001
		}
		v38 := uint8(int64(v37 * 255.0))
		v63 := v38
		if AsDrawableP(a2).TypeIDVal == uint32(C.dword_5d4594_1321520) {
			v39 := uint8(C.sub_4C4EC0((*C.uint32_t)(a1), C.int(uintptr(a2))))
			if v39 < v38 {
				C.nox_client_drawEnableAlpha_434560(1)
				C.nox_client_drawSetAlpha_434580(C.uchar(v39))
			} else {
				C.nox_client_drawEnableAlpha_434560(1)
				C.nox_client_drawSetAlpha_434580(C.uchar(v63))
			}
		} else {
			if uint32(AsDrawableP(a2).ObjFlags)&0x4000000 != 0 {
				v63 = v38 >> 1
			}
			C.nox_client_drawEnableAlpha_434560(1)
			C.nox_client_drawSetAlpha_434580(C.uchar(v63))
		}
	} else if AsDrawableP(a2).TypeIDVal == uint32(C.dword_5d4594_1321520) {
		v61 := uint8(C.sub_4C4EC0((*C.uint32_t)(a1), C.int(uintptr(a2))))
		C.nox_client_drawEnableAlpha_434560(1)
		C.nox_client_drawSetAlpha_434580(C.uchar(v61))
	} else if uint32(AsDrawableP(a2).ObjFlags)&0x4000000 != 0 {
		C.nox_client_drawEnableAlpha_434560(1)
		C.nox_client_drawSetAlpha_434580(0x80)
	}

	p852978 := (*C.nox_drawable)(u32Ptr(memmap.Uint32(0x852978, 8)))
	condInvis := bool(C.nox_client_drawable_testBuff_4356C0(dr, 0)) ||
		v54 != 0 ||
		(AsDrawableP(a2).TypeIDVal == uint32(C.dword_5d4594_1321520) && p852978 != nil && bool(C.nox_client_drawable_testBuff_4356C0(p852978, 21)))
	if condInvis {
		if C.dword_8531A0_2576 != 0 && uint8(AsPlayerP(u32Ptr(uint32(C.dword_8531A0_2576))).Field3680)&1 != 0 {
			C.nox_client_drawEnableAlpha_434560(1)
			C.nox_client_drawSetAlpha_434580(0x80)
		} else {
			v40 := int32(AsDrawableP(a2).Field_8)
			v41 := int32(AsDrawableP(a2).Field_9)
			v42 := int32(AsDrawableP(a2).PosVec.X) - v40
			v43 := int32(AsDrawableP(a2).PosVec.Y) - v41
			v44 := v42
			if v44 < 0 {
				v44 = -v44
			}
			if v44 < 4 {
				v45 := v43
				if v45 < 0 {
					v45 = -v45
				}
				if v45 < 4 {
					p852978 = (*C.nox_drawable)(u32Ptr(memmap.Uint32(0x852978, 8)))
					if p852978 != nil && !bool(C.nox_client_drawable_testBuff_4356C0(p852978, 21)) && v53 == 0 {
						return
					}
				}
			}
			if v42 != 0 || v43 != 0 {
				v47 := int32(AsDrawableP(a2).Field_5) - int32(AsDrawableP(a2).Field_10)
				if v47 == 0 {
					v47 = 1
				}
				v42 = int32(math.Sqrt(float64(v42*v42+v43*v43))) / v47
				v30 = int32(a1a.field_0)
			}
			p852978 = (*C.nox_drawable)(u32Ptr(memmap.Uint32(0x852978, 8)))
			doneAlpha := false
			skipCompute := false
			var v62 uint8
			if p852978 != nil {
				if v54 != 0 {
					v62 = 0x80
					skipCompute = true
				} else if v53 == 0 && bool(C.nox_client_drawable_testBuff_4356C0(p852978, 21)) {
					C.nox_xxx_draw_434600(1)
					C.nox_draw_setColorMultAndIntensity_433E40(C.int(C.dword_8531A0_2572))
					C.nox_client_drawEnableAlpha_434560(1)
					C.nox_client_drawSetAlpha_434580(0xFF)
					doneAlpha = true
				}
			}
			if !doneAlpha {
				if !skipCompute {
					if v42 < 8 {
						v62 = uint8((v42 << 7) / 8)
						if v62 == 0 {
							v62 = 1
						}
					} else {
						v62 = 0x80
					}
				}
				if v53 != 0 && v62 <= 1 {
					v50 := uint32(AsDrawableP(a2).ObjClass)
					if (v50&2 != 0 && AsDrawableP(a2).AnimInd == 8) || (v50&4 != 0 && AsDrawableP(a2).AnimInd == 0) {
						C.nox_xxx_draw_434600(1)
						C.nox_draw_setColorMultAndIntensity_433E40(C.int(C.dword_8531A0_2572))
						v62 = 0x80
					}
				}
				C.nox_client_drawEnableAlpha_434560(1)
				C.nox_client_drawSetAlpha_434580(C.uchar(v62))
			}
		}
	}

	if uint8(AsDrawableP(a2).ObjClass)&4 == 0 && bool(C.nox_client_drawable_testBuff_4356C0(dr, 23)) && !bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		C.nox_xxx_draw_434600(1)
		if gameFrame()&1 != 0 {
			C.nox_draw_setColorMultAndIntensity_433E40(C.int(C.nox_color_white_2523948))
		} else {
			C.nox_draw_setColorMultAndIntensity_433E40(C.int(C.nox_color_blue_2650684))
		}
	}
	if !bool(C.nox_client_drawable_testBuff_4356C0(dr, 23)) && bool(C.nox_client_drawable_testBuff_4356C0(dr, 11)) {
		C.nox_xxx_draw_434600(1)
		C.nox_draw_setColorMultAndIntensity_433E40(C.int(memmap.Int32(0x85B3FC, 956)))
	}
	if a2b != 0 {
		C.nox_xxx_wndDraw_49F7F0()
		C.sub_49F7C0_def()
	} else {
		C.sub_47D370(C.int(v30))
	}
	C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(img), C.int(v59a), C.int(v59b))
	C.sub_4345F0(0)
	C.nox_client_drawEnableAlpha_434560(0)
	C.nox_xxx_draw_434600(0)
	if a2b != 0 {
		C.sub_49F860()
	}
	dr0 := AsDrawableP(a2)
	dr0.Field_0 = (dr0.Field_0 & 0xFFFF) | (1 << 16)
	dr0.Field_1 = uint32(memmap.Uint16(0x973F18, 88)) | (uint32(memmap.Uint16(0x973F18, 76)) << 16)
	dr0.Field_2 = img
}

//export sub_4C5060
func sub_4C5060(a1p *C.nox_draw_viewport_t) C.int {
	if memmap.Uint32(0x852978, 8) == 0 {
		return 0
	}
	result := int32(C.dword_5d4594_1321800)
	if result <= 0 {
		return C.int(result)
	}
	a1 := unsafe.Pointer(a1p)
	for v10 := int32(0); v10 < int32(C.dword_5d4594_1321800); v10++ {
		off := uintptr(1321540 + 8*v10)
		p0 := int32(memmap.Uint16(0x5D4594, off))
		p1 := int32(memmap.Uint16(0x5D4594, off+2))
		p2 := int32(memmap.Uint16(0x5D4594, off+4))
		p3 := int32(memmap.Uint16(0x5D4594, off+6))
		v3 := *(*int32)(a1) + p0 - int32(asViewportP(a1).World.Min.X)
		v4 := int32(asViewportP(a1).Screen.Min.Y) + p1 - int32(asViewportP(a1).World.Min.Y)
		v5 := int32(C.sub_4992B0(C.int(v3), C.int(v4)))
		v6 := p3 - p1
		if v3 <= 0 || v3 >= int32(asViewportP(a1).Size.X)-1 || v4 <= 0 || v4 >= int32(asViewportP(a1).Size.Y)-1 {
			v5 = 0
		}
		var v12, v14 C.int2
		v14.field_0 = C.int(v3 + p2 - p0)
		v14.field_4 = C.int(v4 + v6)
		v12.field_0 = C.int(v3)
		v12.field_4 = C.int(v4)
		v7 := sub_498C20((*C.nox_point)(unsafe.Pointer(&v12)), (*C.nox_point)(unsafe.Pointer(&v14)), int32(uintptr(a1)))
		if v7 != 0 {
			a1a := v12
			for v8 := int32(0); v8 < v7; v8++ {
				pt := C.sub_499290(C.int(v8))
				a2 := C.int2{field_0: pt.x, field_4: pt.y}
				if v5 != 0 {
					sub_4C51D0(&a1a, &a2)
				}
				a1a = a2
				v5 = 1 - v5
			}
			if v5 != 0 {
				sub_4C51D0(&a1a, &v14)
			}
		} else if v5 != 0 {
			sub_4C51D0(&v12, &v14)
		}
		result = v10 + 1
	}
	return C.int(result)
}

//export sub_4C51D0
func sub_4C51D0(a1 *C.int2, a2 *C.int2) C.int {
	v2 := int32(a1.field_4)
	v3 := int32(a1.field_0)
	v4 := int32(a2.field_0) - v3
	v5 := int32(a2.field_4) - v2
	C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x5D4594, 1321532)))
	C.nox_client_drawEnableAlpha_434560(1)
	C.nox_client_drawAddPoint_49F500(C.int(v3), C.int(v2))
	C.nox_xxx_rasterPointRel_49F570(C.int(v4), C.int(v5))
	C.nox_client_drawLineFromPoints_49E4B0()
	C.nox_client_drawEnableAlpha_434560(0)
	v6 := v2 - 22
	C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x5D4594, 1321536)))
	C.nox_client_drawAddPoint_49F500(C.int(v3), C.int(v6))
	C.nox_xxx_rasterPointRel_49F570(C.int(v4), C.int(v5))
	C.nox_client_drawLineFromPoints_49E4B0()
	C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x5D4594, 1321796)))
	v7 := v4
	if v7 < 0 {
		v7 = -v7
	}
	v8 := v5
	if v8 < 0 {
		v8 = -v8
	}
	if v7 <= v8 {
		C.nox_client_drawAddPoint_49F500(C.int(v3-1), C.int(v6))
		v11 := v6 + v5
		C.nox_client_drawAddPoint_49F500(C.int(v4+v3-1), C.int(v11))
		C.nox_client_drawLineFromPoints_49E4B0()
		C.nox_client_drawAddPoint_49F500(C.int(v3+1), C.int(v6))
		C.nox_client_drawAddPoint_49F500(C.int(v4+v3+1), C.int(v11))
	} else {
		C.nox_client_drawAddPoint_49F500(C.int(v3), C.int(v6-1))
		v9 := v3 + v4
		C.nox_client_drawAddPoint_49F500(C.int(v9), C.int(v6+v5-1))
		C.nox_client_drawLineFromPoints_49E4B0()
		C.nox_client_drawAddPoint_49F500(C.int(v3), C.int(v6+1))
		C.nox_client_drawAddPoint_49F500(C.int(v9), C.int(v6+v5+1))
	}
	return C.nox_client_drawLineFromPoints_49E4B0()
}

//export nox_xxx_sprite_4CA540
func nox_xxx_sprite_4CA540(a1 *C.uint32_t, a2 C.int) C.int {
	v2 := intPtr(a2)
	dr := AsDrawableP(v2)
	v3 := 0.0
	v4 := float64(math.Float32frombits(dr.Field_117))
	v5 := float64(math.Float32frombits(dr.Field_118))
	v6 := 0.0
	drag := float64(math.Float32frombits(dr.Field_119))
	v7 := int32(gameFrame()) - int32(AsDrawableP(v2).AnimStart) + 1
	for {
		v7--
		v13 := float32(-(v5 * drag))
		v4 = v4 - v4*drag
		v5 = v5 + float64(v13)
		v3 += v4
		v6 += v5
		if v7 == 0 {
			break
		}
	}
	v11 := float32(float64(int32(AsDrawableP(v2).Field_81)) + v3)
	v8 := int32(v11)
	v12 := float32(float64(int32(AsDrawableP(v2).Field_82)) + float64(float32(v6)))
	v9 := int32(v12)
	if v8 > 0 && v9 > 0 && v8 < 5888 && v9 < 5888 {
		C.nox_xxx_updateSpritePosition_49AA90((*C.nox_drawable)(v2), C.int(v8), C.int(v9))
		p1 := unsafe.Pointer(a1)
		if C.sub_4992B0(C.int(int32(asViewportP(p1).Screen.Min.X)+int32(AsDrawableP(v2).PosVec.X)-int32(asViewportP(p1).World.Min.X)), C.int(int32(AsDrawableP(v2).PosVec.Y)+int32(asViewportP(p1).Screen.Min.Y)-int32(asViewportP(p1).World.Min.Y))) != 0 {
			return 1
		}
	}
	C.nox_xxx_spriteDeleteStatic_45A4E0_drawable((*C.nox_drawable)(v2))
	return 0
}

//export nox_gui_newProgressBar_4CAF10
func nox_gui_newProgressBar_4CAF10(a1, a2, a3, a4, a5, a6 C.int, a7 *C.uint32_t) *C.nox_window {
	p7 := (*C.nox_window_data)(unsafe.Pointer(a7))
	if p7.style&0x1000 == 0 {
		return nil
	}
	v8 := C.c300_new_progressbar(a1, a2&^8, a3, a4, a5, a6)
	C.sub_4CAFB0(C.int(uintptr(unsafe.Pointer(v8))))
	if v8 != nil {
		if p7.win == nil {
			p7.win = v8
		}
		C.nox_gui_windowCopyDrawData_46AF80(v8, unsafe.Pointer(p7))
	}
	return v8
}

//export sub_4CAFF0
func sub_4CAFF0(a1 *C.uint32_t, a2 *C.uint32_t) C.int {
	p1 := (*progressBarWin300)(unsafe.Pointer(a1))
	p2 := (*C.nox_window_data)(unsafe.Pointer(a2))
	v11 := uint32(p2.text_color)
	v3 := uint32(p2.hl_color)
	v14 := uint32(p2.en_color)
	v4 := uint32(p2.bg_color)
	var xLeft, yTop C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(a1)), &xLeft, &yTop)
	w := p1.Width
	h := p1.Height
	if v4 != 0x80000000 {
		C.nox_client_drawSetColor_434460(C.int(v4))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(xLeft), C.int(yTop), C.int(w), C.int(h))
	}
	if v3 != 0x80000000 {
		v5 := w * p1.Value / 100
		C.nox_client_drawSetColor_434460(C.int(v3))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(xLeft), C.int(yTop), C.int(v5), C.int(h))
	}
	if v11 != 0x80000000 {
		if p1.Flags&0x2000 == 0x2000 {
			C.nox_draw_enableTextSmoothing_43F670(1)
		}
		var v15 [64]C.wchar2_t
		c300_swprintf_pct(&v15[0], C.int(p1.Value))
		var v12, v13 C.int
		font := p2.font
		C.nox_xxx_drawGetStringSize_43F840(font, &v15[0], &v13, &v12, 64)
		v6 := int32(xLeft) + int32(w/2) - int32(v13)/2
		v7 := int32(h/2) - int32(v12)/2 + int32(yTop) + 1
		C.nox_xxx_drawSetTextColor_434390(C.int(v11))
		C.nox_xxx_drawStringWrap_43FAF0(font, &v15[0], C.int(v6), C.int(v7), C.int(w), 0)
		C.nox_draw_enableTextSmoothing_43F670(0)
	}
	if v14 != 0x80000000 {
		C.nox_client_drawSetColor_434460(C.int(v14))
		C.nox_client_drawBorderLines_49CC70(C.int(xLeft), C.int(yTop), C.int(w), C.int(h))
	}
	return 1
}

//export sub_4CB880
func sub_4CB880() C.int {
	C.nox_game_addStateCode_43BDD0(900)
	res := C.c300_new_wnd_inputcfg()
	C.dword_5d4594_1522604 = res
	if res == 0 {
		return 0
	}
	C.c300_setup_inputcfg_procs()
	w604 := (*C.nox_window)(u32Ptr(uint32(res)))
	anim := C.nox_gui_makeAnimation_43C5B0(w604, 0, 0, 0, -480, 0, 20, 0, -40)
	C.nox_wnd_xxx_1522608 = anim
	if anim == nil {
		return 0
	}
	anim.field_0 = 900
	C.c300_setup_inputcfg_anim()
	C.dword_5d4594_1522616 = C.nox_xxx_wndGetChildByID_46B0C0(w604, 910)
	C.dword_5d4594_1522620 = C.nox_xxx_wndGetChildByID_46B0C0(w604, 911)
	C.dword_5d4594_1522624 = C.nox_xxx_wndGetChildByID_46B0C0(w604, 912)
	C.dword_5d4594_1522628 = C.nox_xxx_wndGetChildByID_46B0C0(w604, 913)
	if C.dword_5d4594_1522616 == nil {
		return 0
	}
	v1 := (*C.nox_scrollListBox_data)(C.dword_5d4594_1522616.widget_data)
	(*C.nox_window)(v1.field_7).id = 921
	(*C.nox_window)(v1.field_8).id = 922
	(*C.nox_window)(v1.field_9).id = 920
	C.c300_setup_inputcfg_children()
	C.sub_46B120(C.dword_5d4594_1522620, C.dword_5d4594_1522616)
	C.sub_46B120(C.dword_5d4594_1522624, C.dword_5d4594_1522616)
	C.sub_46B120(C.dword_5d4594_1522628, C.dword_5d4594_1522616)
	v2 := C.nox_xxx_wndGetChildByID_46B0C0(w604, 921)
	C.c300_call94(unsafe.Pointer(C.dword_5d4594_1522620), 16408, C.int(uintptr(unsafe.Pointer(v2))), 0)
	C.c300_call94(unsafe.Pointer(C.dword_5d4594_1522624), 16408, C.int(uintptr(unsafe.Pointer(v2))), 0)
	C.c300_call94(unsafe.Pointer(C.dword_5d4594_1522628), 16408, C.int(uintptr(unsafe.Pointer(v2))), 0)
	v3 := C.nox_xxx_wndGetChildByID_46B0C0(w604, 922)
	C.c300_call94(unsafe.Pointer(C.dword_5d4594_1522620), 16409, C.int(uintptr(unsafe.Pointer(v3))), 0)
	C.c300_call94(unsafe.Pointer(C.dword_5d4594_1522624), 16409, C.int(uintptr(unsafe.Pointer(v3))), 0)
	C.c300_call94(unsafe.Pointer(C.dword_5d4594_1522628), 16409, C.int(uintptr(unsafe.Pointer(v3))), 0)
	C.sub_4CBBF0()
	v5 := int32(C.sub_47DBC0()) + 971
	for v4 := int32(971); v4 < v5; v4++ {
		v6 := C.nox_xxx_wndGetChildByID_46B0C0(w604, C.int(v4))
		C.nox_xxx_wnd_46ABB0(v6, 1)
	}
	v7 := C.nox_client_mousePriKey_430AF0()
	v8 := C.nox_xxx_wndGetChildByID_46B0C0(w604, v7+971)
	C.c300_call94(unsafe.Pointer(v8), 16392, 1, 0)
	w612 := C.nox_xxx_wndGetChildByID_46B0C0(w604, 980)
	C.dword_5d4594_1522612 = C.uint32_t(uintptr(unsafe.Pointer(w612)))
	C.sub_46B120(w612, nil)
	C.c300_setup_inputcfg_980()
	C.nox_window_set_hidden(w612, 1)
	v9 := C.nox_xxx_wndGetChildByID_46B0C0(w612, 981)
	C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v9))), C.int(uintptr(memmap.PtrOff(0x5D4594, 1522636))))
	return 1
}

//export sub_4CBB70
func sub_4CBB70() C.int {
	C.sub_4CBD30()
	cs := C.CString("nox.cfg")
	C.nox_common_writecfgfile(cs)
	C.free(unsafe.Pointer(cs))
	C.nox_wnd_xxx_1522608.state = C.NOX_GUI_ANIM_OUT
	C.sub_43BE40(2)
	C.nox_xxx_clientPlaySoundSpecial_452D80(923, 100)
	return 1
}

//export sub_4CC140
func sub_4CC140(a1 *C.uint32_t, a2 C.uint, a3 C.uint, a4 C.int) C.int {
	if a2 < 0x13 || a2 > 0x14 {
		return C.nox_xxx_wndListboxProcWithoutData10_4A28E0(a1, C.int(a2), a3, a4)
	}
	return 0
}

//export sub_4CC170
func sub_4CC170(a1 C.int, a2 C.int, a3 *C.char, a4 C.int) C.int {
	w612 := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1522612)))
	hide := func() {
		C.nox_xxx_windowFocus_46B500(nil)
		C.nox_xxx_wnd_46C6E0(w612)
		C.nox_window_set_hidden(w612, 1)
	}
	switch a2 {
	case 6, 7:
		sub_4CC3C0(0x10000)
		hide()
		return 1
	case 10, 11:
		sub_4CC3C0(0x10002)
		hide()
		return 1
	case 14, 15:
		sub_4CC3C0(0x10001)
		hide()
		return 1
	case 19:
		sub_4CC3C0(0x10003)
		hide()
		return 1
	case 20:
		sub_4CC3C0(0x10004)
		hide()
		return 1
	case 21:
		if uintptr(unsafe.Pointer(a3)) == 1 {
			if a4 == 2 {
				hide()
				if C.dword_5d4594_1522632 != 0 {
					C.c300_call94(u32Ptr(uint32(C.dword_5d4594_1522632)), 16403, -1, 0)
				}
			}
			return 1
		}
		if a4 == 1 && sub_4CC280(C.uint(uintptr(unsafe.Pointer(a3)))) != 0 {
			sub_4CC3C0(0x10000)
			hide()
			return 1
		}
		return 0
	default:
		return 0
	}
}

//export sub_4CC280
func sub_4CC280(a1 C.uint) C.int {
	v6 := C.nox_xxx_keybind_titleByKeyZero_42EA00(a1)
	if v6 == nil {
		return 0
	}
	if C.dword_5d4594_1522632 == 0 {
		return 1
	}
	w624 := C.dword_5d4594_1522624
	v8 := (*gui.ScrollListBoxData)(w624.widget_data)
	if n := v8.Field_11_0; n > 0 {
		for v7 := 0; v7 < int(int16(n)); v7++ {
			v9 := (*C.wchar2_t)(intPtr(C.c300_call94(unsafe.Pointer(w624), 16406, C.int(v7), 0)))
			if C.nox_wcscmp(v9, v6) == 0 {
				C.c300_call94(unsafe.Pointer(w624), 16407, C.int(uintptr(memmap.PtrOff(0x587000, 187824))), C.int(v7))
			}
		}
	}
	w628 := C.dword_5d4594_1522628
	v11 := (*gui.ScrollListBoxData)(w628.widget_data)
	if n := v11.Field_11_0; n > 0 {
		for v10 := 0; v10 < int(int16(n)); v10++ {
			v12 := (*C.wchar2_t)(intPtr(C.c300_call94(unsafe.Pointer(w628), 16406, C.int(v10), 0)))
			if C.nox_wcscmp(v12, v6) == 0 {
				C.c300_call94(unsafe.Pointer(w628), 16407, C.int(uintptr(memmap.PtrOff(0x587000, 187828))), C.int(v10))
			}
		}
	}
	w632 := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1522632)))
	C.c300_call94(unsafe.Pointer(w632), 16407, C.int(uintptr(unsafe.Pointer(v6))), C.int((*gui.ScrollListBoxData)(w632.widget_data).Field_12))
	C.c300_call94(unsafe.Pointer(w632), 16403, -1, 0)
	C.dword_5d4594_1522632 = 0
	return 1
}

//export sub_4CC3C0
func sub_4CC3C0(a1 C.uint) C.int {
	v1 := (*C.wchar2_t)(unsafe.Pointer(C.nox_xxx_keybind_titleByKey_42EA00(a1)))
	if C.dword_5d4594_1522632 == 0 {
		return 1
	}
	w624 := C.dword_5d4594_1522624
	v3 := (*gui.ScrollListBoxData)(w624.widget_data)
	if n := v3.Field_11_0; n > 0 {
		for v2 := 0; v2 < int(int16(n)); v2++ {
			v4 := (*C.wchar2_t)(intPtr(C.c300_call94(unsafe.Pointer(w624), 16406, C.int(v2), 0)))
			if C.nox_wcscmp(v4, v1) == 0 {
				C.c300_call94(unsafe.Pointer(w624), 16407, C.int(uintptr(memmap.PtrOff(0x587000, 187832))), C.int(v2))
			}
		}
	}
	w628 := C.dword_5d4594_1522628
	v6 := (*gui.ScrollListBoxData)(w628.widget_data)
	if n := v6.Field_11_0; n > 0 {
		for v5 := 0; v5 < int(int16(n)); v5++ {
			v7 := (*C.wchar2_t)(intPtr(C.c300_call94(unsafe.Pointer(w628), 16406, C.int(v5), 0)))
			if C.nox_wcscmp(v7, v1) == 0 {
				C.c300_call94(unsafe.Pointer(w628), 16407, C.int(uintptr(memmap.PtrOff(0x587000, 187836))), C.int(v5))
			}
		}
	}
	w632 := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1522632)))
	C.c300_call94(unsafe.Pointer(w632), 16407, C.int(uintptr(unsafe.Pointer(v1))), C.int((*gui.ScrollListBoxData)(w632.widget_data).Field_12))
	C.c300_call94(unsafe.Pointer(w632), 16403, -1, 0)
	C.dword_5d4594_1522632 = 0
	return 1
}

//export sub_4CCD00
func sub_4CCD00(a1 C.int, a2 C.int) C.int {
	dr := AsDrawableP(intPtr(a2))
	fx := (*drawableFallEffect300)(unsafe.Pointer(&dr.Union))
	for i := fx.Frame; i < gameFrame(); i++ {
		if fx.Z > 0.0 {
			fx.Z = fx.VelZ + fx.Z
			fx.VelZ = fx.VelZ - 1.0
		}
		if fx.Z <= 0.0 {
			fx.Z = 0
			fx.VelZ = 0
		}
	}
	dr.ZVal = uint16(int64(fx.Z))
	dr.VelZ = int8(uint8(int64(fx.VelZ)))
	fx.Frame = gameFrame()
	return 1
}

//export nox_xxx_updDrawFist_4CCDB0
func nox_xxx_updDrawFist_4CCDB0(a1 C.int, a2 C.int) C.int {
	dr := AsDrawableP(intPtr(a2))
	fx := (*drawableFallEffect300)(unsafe.Pointer(&dr.Union))
	for i := fx.Frame; i < gameFrame(); i++ {
		v3 := float64(fx.Z) + float64(fx.VelZ)
		fx.Z = float32(v3)
		if v3 >= 0.0 {
			fx.VelZ = float32(float64(fx.VelZ) - 0.5)
		} else {
			v4 := -float64(fx.VelZ) * float64(fx.Bounce)
			fx.Z = 0
			v5 := v4 * 0.1
			fx.VelZ = float32(v5)
			if v5 < 2.0 {
				fx.Z = 0
				fx.VelZ = 0
			}
		}
	}
	dr.ZVal = uint16(int64(fx.Z))
	dr.VelZ = int8(uint8(int64(fx.VelZ)))
	fx.Frame = gameFrame()
	return 1
}

//export sub_4CCE70
func sub_4CCE70(a1 C.int, a2 *C.uint32_t) C.int {
	if AsDrawableP(unsafe.Pointer(a2)).Field_120 == 0 && C.nox_xxx_checkGameFlagPause_413A50() == 0 {
		C.sub_4CCEA0(a2, 5)
	}
	return 1
}

//export sub_4CD090
func sub_4CD090(a1 C.int, a2 *C.uint32_t) C.int {
	if AsDrawableP(unsafe.Pointer(a2)).Field_120 == 0 && C.nox_xxx_checkGameFlagPause_413A50() == 0 {
		C.sub_4CCEA0(a2, 4)
	}
	return 1
}

//export sub_4CD0C0
func sub_4CD0C0(a1 C.int, a2 *C.uint32_t) C.int {
	if AsDrawableP(unsafe.Pointer(a2)).Field_120 == 0 && C.nox_xxx_checkGameFlagPause_413A50() == 0 {
		C.sub_4CCEA0(a2, 3)
	}
	return 1
}

//export sub_4CD0F0
func sub_4CD0F0(a1 C.int, a2 *C.uint32_t) C.int {
	if AsDrawableP(unsafe.Pointer(a2)).Field_120 == 0 && C.nox_xxx_checkGameFlagPause_413A50() == 0 {
		C.sub_4CCEA0(a2, 2)
	}
	return 1
}

//export sub_4CD120
func sub_4CD120(a1 C.int, a2 *C.uint32_t) C.int {
	if AsDrawableP(unsafe.Pointer(a2)).Field_120 == 0 && C.nox_xxx_checkGameFlagPause_413A50() == 0 {
		C.sub_4CCEA0(a2, 1)
	}
	return 1
}

func c300_swprintf_pct(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%i%%", v)
}
