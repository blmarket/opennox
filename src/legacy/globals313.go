package legacy

/*
#include <math.h>
#include <stdlib.h>
#include "defs.h"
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
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__gui__window.h"
#include "client__gui__guicon.h"
#include "common__crypt.h"
#include "common__strman.h"
#include "operators.h"
#include "nox_wchar.h"

extern uint32_t nox_server_sendMotd_108752;
extern uint32_t dword_5d4594_1309812;
extern uint32_t nox_server_connectionType_3596;
extern uint32_t dword_5d4594_1309820;
extern uint32_t dword_5d4594_1309824;
extern uint32_t dword_5d4594_1309828;
extern uint32_t dword_5d4594_1309832;
extern uint32_t dword_5d4594_1309836;
extern void* dword_587000_127004;
extern void* dword_587000_122852;
extern void* dword_587000_93164;
extern int nox_win_width;
extern uint32_t dword_5d4594_1313532;
extern uint32_t dword_5d4594_1313536;
extern uint32_t dword_5d4594_1313540;
extern uint32_t dword_5d4594_1313564;
extern uint32_t dword_5d4594_1313788;
extern uint64_t qword_581450_9552;

extern void nox_common_writecfgfile(char* a1);
extern void nox_video_setMenuOptions(nox_window* root);
extern int nox_video_getFullScreen();
extern void nox_video_setGammaSlider(int v);
extern void nox_input_setSensitivity(float v);
extern void nox_shape_box_calc(nox_shape* s);
extern void sub_4AA650();
extern uint32_t gameFrame();
extern nox_drawable* nox_new_drawable_for_thing(int i);
extern void sub_445C40();
extern uint32_t nox_color_rgb_4344A0(int r, int g, int b);

static void* g313_fn_4ADF30() { return (void*)&nox_xxx_windowOptionsProc_4ADF30; }
static void* g313_fn_4ADEF0() { return (void*)&sub_4ADEF0; }
static void* g313_fn_4B5010() { return (void*)&sub_4B5010; }
static void* g313_fn_4B5320() { return (void*)&nox_xxx_wndScrollBoxProc_4B5320; }
static void* g313_fn_4B81E0() { return (void*)&nox_xxx_spriteScanForShield_4B81E0; }

static int g313_wnd_call94(int w, int a2, int a3, int a4) {
	return nox_window_call_field_94(w, a2, a3, a4);
}
static void g313_call_fn372(uint32_t win, int a2, int a3, int a4) {
	void (*fn)(uint32_t, int, int, int) = *(void (**)(uint32_t, int, int, int))(win + 372);
	if (fn) {
		fn(win, a2, a3, a4);
	}
}
static int g313_fread(void* p, uint32_t n) {
	return nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)p, n);
}
static float g313_powf10(int a4) {
	return powf(10.0f, a4 / 50.0f - 1.0f);
}
static double g313_qword_9552() {
	return *(double*)&qword_581450_9552;
}
static long long g313_sin_table_val(int v0, double c1, double c2) {
	return (long long)(sin((double)(v0 + 192) * c1 * c2) * g313_qword_9552());
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_cliLoadTeamBase_4ACE00
func nox_xxx_cliLoadTeamBase_4ACE00(a1 C.int) C.int {
	var v6 C.uint32_t = 2
	var v8 int16
	C.g313_fread(unsafe.Pointer(&v8), 2)
	v2 := C.nox_xxx_spriteLoadFromMap_4AC020(a1, C.short(v8), &v6)
	if v2 == 0 {
		C.nox_xxx_spriteLoadError_4356E0()
		return 0
	}
	p := uintptr(uint32(v2))
	*(*uint32)(unsafe.Pointer(p + 288)) = 0
	C.nox_xxx_spriteSetActiveMB_45A990_drawable(v2)
	var v9 [256]C.char
	for i := uintptr(0); i < 16; i += 4 {
		var n uint8
		C.g313_fread(unsafe.Pointer(&n), 1)
		v6++
		C.g313_fread(unsafe.Pointer(&v9[0]), C.uint32_t(n))
		v6 += C.uint32_t(n)
		v9[n] = 0
		v5 := C.nox_xxx_modifGetIdByName_413290(&v9[0])
		*(*uint32)(unsafe.Pointer(p + 432 + i)) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(v5))))
		*(*uint16)(unsafe.Pointer(p + 448)) = 0xFFFF
		*(*uint16)(unsafe.Pointer(p + 450)) = 0xFFFF
	}
	return C.int(v6)
}

//export sub_4ACEF0
func sub_4ACEF0(a1 C.int) C.int {
	var v5 C.uint32_t = 2
	var v7 int16
	C.g313_fread(unsafe.Pointer(&v7), 2)
	v2 := C.nox_xxx_spriteLoadFromMap_4AC020(a1, C.short(v7), &v5)
	if v2 == 0 {
		C.nox_xxx_spriteLoadError_4356E0()
		return 0
	}
	p := uintptr(uint32(v2))
	*(*uint32)(unsafe.Pointer(p + 288)) = 0
	C.nox_xxx_spriteSetActiveMB_45A990_drawable(v2)
	var v6 int32
	C.g313_fread(unsafe.Pointer(&v6), 4)
	*(*float32)(unsafe.Pointer(p + 56)) = float32(float64(v6))
	v5 += 4
	C.g313_fread(unsafe.Pointer(&v6), 4)
	*(*float32)(unsafe.Pointer(p + 60)) = float32(float64(v6))
	v5 += 4
	C.nox_shape_box_calc((*C.nox_shape)(unsafe.Pointer(p + 44)))
	v4 := (*[6]uint8)(unsafe.Pointer(p + 432))
	v4[0] = 90
	v4[1] = 90
	v4[2] = 90
	v4[3] = 10
	v4[4] = 10
	v4[5] = 10
	if v7 >= 41 {
		for i := 0; i < 6; i++ {
			C.g313_fread(unsafe.Pointer(&v4[i]), 1)
			v5++
		}
	}
	return C.int(v5)
}

//export sub_4AD040
func sub_4AD040(a1 C.int) C.int {
	var v3 C.uint32_t = 2
	var v4 int16
	C.g313_fread(unsafe.Pointer(&v4), 2)
	v1 := C.nox_xxx_spriteLoadFromMap_4AC020(a1, C.short(v4), &v3)
	if v1 == 0 {
		C.nox_xxx_spriteLoadError_4356E0()
		return 0
	}
	p := uintptr(uint32(v1))
	if v4 >= 61 {
		var v5 uint32
		var b uint8
		C.g313_fread(unsafe.Pointer(&v5), 4)
		v3 += 4
		C.g313_fread(unsafe.Pointer(&b), 1)
		v3++
		if b == 1 {
			C.sub_459DD0((*C.nox_drawable)(unsafe.Pointer(p)), 1)
		}
	}
	*(*uint32)(unsafe.Pointer(p + 288)) = 0
	C.nox_xxx_spriteSetActiveMB_45A990_drawable(v1)
	return C.int(v3)
}

//export nox_xxx_windowServerOptionsGeneralProc_4AD5D0
func nox_xxx_windowServerOptionsGeneralProc_4AD5D0(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 == 16391 {
		v12 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		switch v12 {
		case 10301:
			if C.nox_server_doPlayersAutoRespawn_40A5F0() != 0 {
				C.nox_xxx_ruleSetNoRespawn_40A5E0(0)
			} else {
				C.nox_xxx_ruleSetNoRespawn_40A5E0(1)
			}
		case 10302:
			C.nox_server_sendMotd_108752 ^= 1
		case 10304:
			if C.sub_4D0D70() != 0 {
				C.sub_4D0D90(0)
			} else {
				C.sub_4D0D90(1)
			}
		case 10305:
			C.sub_409EF0(2)
		case 10306:
			C.sub_409EF0(0x2000)
			if C.sub_409F40(0x2000) == 0 {
				C.sub_4D7EA0()
			}
		case 10316:
			v13 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1309812))), 10317)
			C.nox_window_set_hidden(v13, 0)
			C.nox_xxx_wndShowModalMB_46A8C0(v13)
			C.nox_xxx_wndSetCaptureMain_46ADC0(v13)
		case 10319:
			C.sub_4BDFD0()
		}
		return 0
	}
	if a2 == 16393 {
		C.nox_xxx_rateUpdate_40A6D0(4 - a4)
		return 0
	}
	if a2 != 16400 || C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))) != 10317 {
		return 0
	}
	root := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1309812)))
	v4 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10316)
	v6 := C.g313_wnd_call94(C.int(uintptr(unsafe.Pointer(a3))), 16404, 0, 0)
	sd := uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(a3), 32)))
	if v6 < 0 || int32(v6) >= int32(*(*int16)(unsafe.Pointer(sd + 44))) {
		return 0
	}
	v7 := C.g313_wnd_call94(C.int(uintptr(unsafe.Pointer(a3))), 16406, a4, 0)
	C.g313_wnd_call94(C.int(uintptr(unsafe.Pointer(v4))), 16385, v7, -1)
	C.nox_server_connectionType_3596 = C.uint32_t(v6 + 1)
	v8 := C.sub_40A710(v6 + 1)
	C.nox_xxx_rateUpdate_40A6D0(v8)
	v9 := 4 - C.nox_xxx_rateGet_40A6C0()
	v10 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10312)
	C.g313_wnd_call94(C.int(uintptr(unsafe.Pointer(v10))), 16394, v9, 0)
	C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(a3)), 1)
	C.nox_xxx_wndClearCaptureMain_46ADE0((*C.nox_window)(unsafe.Pointer(a3)))
	return 0
}

//export sub_4AD9B0
func sub_4AD9B0(a1 C.int) C.int {
	w1 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1309820)))
	w2 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1309824)))
	if C.wndIsShown_nox_xxx_wndIsShown_46ACC0(w1) != 0 {
		return 0
	}
	C.sub_413A00(0)
	C.sub_44D8F0()
	if a1 != 0 {
		C.nox_window_set_hidden(w1, 1)
		C.nox_window_set_hidden(w2, 1)
	} else {
		s, freeS := alloc.CString("nox.cfg")
		C.nox_common_writecfgfile((*C.char)(unsafe.Pointer(s)))
		freeS()
		C.nox_window_set_hidden(w1, 1)
		C.nox_window_set_hidden(w2, 1)
		C.sub_445C40()
	}
	return 1
}

//export nox_game_initOptionsInGame_4ADAD0
func nox_game_initOptionsInGame_4ADAD0() C.int {
	s1, free1 := alloc.CString("Options.wnd")
	w := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(s1)), C.g313_fn_4ADF30())
	free1()
	C.dword_5d4594_1309820 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	if w == nil {
		return 0
	}
	if C.nox_client_advVideoOpts_New_4CB590(w) == 0 {
		return 0
	}
	loadSlider := func(id C.int, volPtr unsafe.Pointer) {
		v := C.nox_xxx_wndGetChildByID_46B0C0(w, id)
		d := uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(v), 400)))
		*(*uint32)(unsafe.Pointer(d + 8)) = 24
		*(*uint32)(unsafe.Pointer(d + 12)) = 20
		sl, freeSl := alloc.CString("OptionsVolumeSliderLit")
		sn, freeSn := alloc.CString("OptionsVolumeSlider")
		imgLit1 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sl)))
		imgLit2 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sl)))
		imgNorm := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(sn)))
		freeSl()
		freeSn()
		C.sub_4B5700(v, nil, nil, unsafe.Pointer(imgNorm), unsafe.Pointer(imgLit2), unsafe.Pointer(imgLit1))
		C.g313_wnd_call94(C.int(uintptr(unsafe.Pointer(v))), 16395, 0, 0x4000)
		vol := *(*uint32)(unsafe.Add(volPtr, 4)) >> 16
		C.g313_wnd_call94(C.int(uintptr(unsafe.Pointer(v))), 16394, C.int(vol), 0)
	}
	setCheck := func(dst *C.uint32_t, id C.int, on C.int) {
		ch := C.nox_xxx_wndGetChildByID_46B0C0(w, id)
		*dst = C.uint32_t(uintptr(unsafe.Pointer(ch)))
		f := *(*uint32)(unsafe.Add(unsafe.Pointer(ch), 36))
		if on == 1 {
			f |= 4
		} else {
			f &^= 4
		}
		*(*uint32)(unsafe.Add(unsafe.Pointer(ch), 36)) = f
	}
	loadSlider(351, C.dword_587000_127004)
	setCheck(&C.dword_5d4594_1309828, 361, C.sub_453070())
	loadSlider(352, C.dword_587000_122852)
	setCheck(&C.dword_5d4594_1309836, 362, C.sub_44D990())
	loadSlider(353, C.dword_587000_93164)
	setCheck(&C.dword_5d4594_1309832, 363, C.sub_43DC30())

	C.nox_video_setMenuOptions(w)
	var v17 *C.nox_window
	if C.nox_video_getFullScreen() != 0 {
		v17 = C.nox_xxx_wndGetChildByID_46B0C0(w, 333)
	} else {
		v17 = C.nox_xxx_wndGetChildByID_46B0C0(w, 334)
	}
	C.g313_wnd_call94(C.int(uintptr(unsafe.Pointer(v17))), 16392, 1, 0)
	for i := C.int(320); i <= 332; i++ {
		v19 := C.nox_xxx_wndGetChildByID_46B0C0(w, i)
		if v19 != nil && (*(*uint32)(unsafe.Add(unsafe.Pointer(v19), 36))&4) == 0 {
			C.nox_xxx_wndClearFlag_46AD80(C.int(uintptr(unsafe.Pointer(v19))), 8)
		}
	}
	w2 := C.nox_window_new(nil, 32, 0, 0, 1, 1, nil)
	C.dword_5d4594_1309824 = C.uint32_t(uintptr(unsafe.Pointer(w2)))
	off := uintptr(174072)
	for {
		v20 := *memmap.PtrInt32(0x587000, off)
		if v20 == -1 {
			break
		}
		y := *memmap.PtrInt32(0x587000, off+4)
		ww := *memmap.PtrInt32(0x587000, off+8)
		hh := *memmap.PtrInt32(0x587000, off+12)
		v22 := C.nox_window_new(w2, 0, C.int(v20), C.int(y), C.int(ww), C.int(hh), nil)
		C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(unsafe.Pointer(v22))), (*[0]byte)(C.g313_fn_4ADEF0()))
		off += 16
	}
	v23 := int32(C.nox_win_width) - int32(*(*uint32)(unsafe.Add(unsafe.Pointer(w), 8)))
	C.nox_window_setPos_46A9B0(w, C.int(v23/2), 0)
	C.nox_window_setPos_46A9B0(w2, C.int(v23/2), 0)
	v24 := C.nox_xxx_wndGetChildByID_46B0C0(w, 371)
	C.nox_window_set_hidden(v24, 0)
	C.nox_window_set_hidden(w, 1)
	C.nox_window_set_hidden(w2, 1)
	return 1
}

//export nox_xxx_windowOptionsProc_4ADF30
func nox_xxx_windowOptionsProc_4ADF30(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	switch a2 {
	case 16389:
		C.nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
		return 1
	case 16391:
		switch C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))) {
		case 311:
			C.nox_draw_setCutSize_476700(65, 0)
		case 312:
			C.nox_draw_setCutSize_476700(75, 0)
		case 313:
			C.nox_draw_setCutSize_476700(85, 0)
		case 314:
			C.nox_draw_setCutSize_476700(100, 0)
		case 341:
			sub_4AD9B0(0)
			C.sub_445C40()
			C.sub_4C4260()
		case 361:
			if C.sub_453070() == 1 {
				C.sub_453050()
			} else {
				C.nox_xxx____setargv_9_453060()
			}
		case 362:
			if C.sub_44D990() == 1 {
				C.sub_44D960()
			} else {
				C.sub_44D970()
			}
		case 363:
			if C.sub_43DC30() == 1 {
				C.sub_43DC00()
			} else {
				C.sub_43DC10()
				vol := *(*uint32)(unsafe.Add(C.dword_587000_93164, 4)) >> 16
				C.sub_486320(C.dword_587000_93164, C.int(vol))
			}
		case 371:
			sub_4AD9B0(0)
		}
		C.nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
		return 1
	case 16393:
		v5 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		v6 := C.nox_client_getWin1064916_46C720()
		switch v5 {
		case 351:
			C.sub_486320(C.dword_587000_127004, a4)
			if v6 != nil && *(*uintptr)(unsafe.Add(unsafe.Pointer(v6), 396)) == uintptr(unsafe.Pointer(a3)) {
				return 0
			}
			if a4 != 0 {
				if C.sub_453070() == 0 {
					C.g313_call_fn372(C.dword_5d4594_1309828, 21, 28, 2)
				}
				C.nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
				return 0
			}
			if C.sub_453070() == 1 {
				C.g313_call_fn372(C.dword_5d4594_1309828, 21, 28, 2)
			}
			return 0
		case 352:
			C.sub_486320(C.dword_587000_122852, a4)
			if a4 != 0 {
				if C.sub_44D990() == 0 {
					C.g313_call_fn372(C.dword_5d4594_1309836, 21, 28, 2)
				}
				C.sub_4AA650()
				return 0
			}
			if C.sub_44D990() == 1 {
				C.g313_call_fn372(C.dword_5d4594_1309836, 21, 28, 2)
			}
			return 0
		case 353:
			C.sub_486320(C.dword_587000_93164, a4)
			if a4 != 0 {
				if C.sub_43DC30() == 0 {
					C.g313_call_fn372(C.dword_5d4594_1309832, 21, 28, 2)
				}
			} else if C.sub_43DC30() == 1 {
				C.g313_call_fn372(C.dword_5d4594_1309832, 21, 28, 2)
			}
			return 0
		case 316:
			C.nox_video_setGammaSlider(a4)
			return 0
		case 318:
			C.nox_input_setSensitivity(C.g313_powf10(a4))
			return 0
		default:
			return 0
		}
	case 16396:
		v15 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))) - 351
		if v15 != 0 {
			if v15 != 1 {
				return 0
			}
			C.sub_486320(C.dword_587000_122852, a4)
			if a4 != 0 {
				if C.sub_44D990() == 0 {
					C.g313_call_fn372(C.dword_5d4594_1309836, 21, 28, 2)
				}
				C.sub_4AA650()
				return 0
			}
			if C.sub_44D990() == 1 {
				C.g313_call_fn372(C.dword_5d4594_1309836, 21, 28, 2)
			}
			return 0
		}
		C.sub_486320(C.dword_587000_127004, a4)
		if a4 != 0 {
			if C.sub_453070() == 0 {
				C.g313_call_fn372(C.dword_5d4594_1309828, 21, 28, 2)
			}
			C.nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
			return 0
		}
		if C.sub_453070() == 1 {
			C.g313_call_fn372(C.dword_5d4594_1309828, 21, 28, 2)
		}
		return 0
	default:
		return 0
	}
}

//export sub_4AEE30
func sub_4AEE30() C.longlong {
	c1 := C.double(*memmap.PtrFloat64(0x581450, 9768))
	c2 := C.double(*memmap.PtrFloat64(0x581450, 9760))
	var res C.longlong
	for v0 := 0; v0 < 320; v0++ {
		res = C.g313_sin_table_val(C.int(v0), c1, c2)
		*memmap.PtrUint32(0x5D4594, 1309840+4*uintptr(v0)) = uint32(res)
	}
	return res
}

//export sub_4B4860
func sub_4B4860(a1 C.int, a2 C.int, a3 C.int, a4 C.int) C.int {
	p := uintptr(uint32(a1))
	v4 := (*C.nox_slider_data)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 32)))))
	switch a2 {
	case 5:
		return 1
	case 6, 7:
		v9 := a3
		v10 := int32(uint16(a3))
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(p)), &wx, &wy)
		lim := *(*int32)(unsafe.Pointer(p + 8)) + int32(wx) - 10
		if v10 > lim {
			v10 = lim
		}
		child := (*C.nox_window)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 400)))))
		C.nox_window_setPos_46A9B0(child, C.int(v10-int32(wx)-5), 0)
		C.g313_wnd_call94(a1, 0x4000, 0, v9)
		return 1
	case 8:
		if (*(*uint32)(unsafe.Pointer(p + 44)) & 0x100) != 0 {
			C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 0x4000, a1, 0)
		}
		return 1
	case 17:
		if (*(*uint32)(unsafe.Pointer(p + 44)) & 0x100) == 0 {
			return 1
		}
		C.nox_xxx_wndSetRectColor2MB_46AFE0((*C.nox_window)(unsafe.Pointer(p)), C.int(*(*uint32)(unsafe.Pointer(p + 72))))
		C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16389, a1, 0)
		C.nox_xxx_windowFocus_46B500((*C.nox_window)(unsafe.Pointer(p)))
		return 1
	case 18:
		if (*(*uint32)(unsafe.Pointer(p + 44)) & 0x100) != 0 {
			C.nox_xxx_wndSetRectColor2MB_46AFE0((*C.nox_window)(unsafe.Pointer(p)), C.int(*(*uint32)(unsafe.Pointer(p + 64))))
			C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16390, a1, 0)
		}
		return 1
	case 21:
		switch a3 {
		case 15, 208:
			if a4 == 2 {
				C.nox_xxx_wndRetNULL_46A8A0()
			}
			return 1
		case 200:
			if a4 == 2 {
				C.nox_xxx_wndRetNULL_0_46A8B0()
			}
			return 1
		case 203:
			if a4 != 2 {
				return 1
			}
			v13 := int32(v4.value)
			if v13 >= int32(v4.max)-1 {
				return 1
			}
			v14 := v13 + 2
			v4.value = C.uint32_t(v14)
			C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16393, a1, C.int(v14))
			child := (*C.nox_window)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 400)))))
			C.nox_window_setPos_46A9B0(child, C.int(int64(float64(int32(v4.value-v4.min))*float64(v4.scale))), 0)
			return 1
		case 205:
			if a4 != 2 {
				return 1
			}
			v11 := int32(v4.value)
			if v11 <= int32(v4.min)+1 {
				return 1
			}
			v12 := v11 - 2
			v4.value = C.uint32_t(v12)
			C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16393, a1, C.int(v12))
			child := (*C.nox_window)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 400)))))
			C.nox_window_setPos_46A9B0(child, C.int(int64(float64(int32(v4.value-v4.min))*float64(v4.scale))), 0)
			return 1
		default:
			return 0
		}
	default:
		return 0
	}
}

//export nox_xxx_wndScrollBoxDraw_4B4BA0
func nox_xxx_wndScrollBoxDraw_4B4BA0(a1 C.int, a2 C.int, a3 C.uint, a4 C.int) C.int {
	p := uintptr(uint32(a1))
	v4 := (*C.nox_slider_data)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 32)))))
	switch a2 {
	case 5:
		return 1
	case 6, 7:
		v9 := C.int(a3)
		v10 := int32(a3 >> 16)
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(p)), &wx, &wy)
		lim := *(*int32)(unsafe.Pointer(p + 12)) + int32(wy) - 10
		if v10 > lim {
			v10 = lim
		}
		child := (*C.nox_window)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 400)))))
		C.nox_window_setPos_46A9B0(child, 0, C.int(v10-int32(wy)-5))
		C.g313_wnd_call94(a1, 0x4000, 0, v9)
		return 1
	case 8:
		if (*(*uint32)(unsafe.Pointer(p + 44)) & 0x100) != 0 {
			C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 0x4000, a1, 0)
		}
		return 1
	case 17:
		if (*(*uint32)(unsafe.Pointer(p + 44)) & 0x100) == 0 {
			return 1
		}
		C.nox_xxx_wndSetRectColor2MB_46AFE0((*C.nox_window)(unsafe.Pointer(p)), C.int(*(*uint32)(unsafe.Pointer(p + 72))))
		C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16389, a1, 0)
		C.nox_xxx_windowFocus_46B500((*C.nox_window)(unsafe.Pointer(p)))
		return 1
	case 18:
		if (*(*uint32)(unsafe.Pointer(p + 44)) & 0x100) != 0 {
			C.nox_xxx_wndSetRectColor2MB_46AFE0((*C.nox_window)(unsafe.Pointer(p)), C.int(*(*uint32)(unsafe.Pointer(p + 64))))
			C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16390, a1, 0)
		}
		return 1
	case 21:
		switch a3 {
		case 0xF, 0xCD:
			if a4 == 2 {
				C.nox_xxx_wndRetNULL_46A8A0()
			}
			return 1
		case 0xC8:
			if a4 != 2 {
				return 1
			}
			v11 := int32(v4.value)
			if v11 >= int32(v4.max)-1 {
				return 1
			}
			v12 := v11 + 2
			v4.value = C.uint32_t(v12)
			C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16393, a1, C.int(v12))
			child := (*C.nox_window)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 400)))))
			C.nox_window_setPos_46A9B0(child, 0, C.int(int64(float64(int32(v4.max-v4.value))*float64(v4.scale))))
			return 1
		case 0xCB:
			if a4 == 2 {
				C.nox_xxx_wndRetNULL_0_46A8B0()
			}
			return 1
		case 0xD0:
			if a4 != 2 {
				return 1
			}
			v13 := int32(v4.value)
			if v13 <= int32(v4.min)+1 {
				return 1
			}
			v14 := v13 - 2
			v4.value = C.uint32_t(v14)
			C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16393, a1, C.int(v14))
			child := (*C.nox_window)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 400)))))
			C.nox_window_setPos_46A9B0(child, 0, C.int(int64(float64(int32(v4.max-v4.value))*float64(v4.scale))))
			return 1
		default:
			return 0
		}
	default:
		return 0
	}
}

//export nox_gui_newSlider_4B4EE0
func nox_gui_newSlider_4B4EE0(a1 C.int, a2 C.int, a3 C.int, a4 C.int, a5 C.int, a6 C.int, a7 *C.uint32_t, a8 *C.float) *C.nox_window {
	a7u := (*[8]uint32)(unsafe.Pointer(a7))
	a8d := (*C.nox_slider_data)(unsafe.Pointer(a8))
	v8 := a7u[2]
	var v10 *C.nox_window
	if (v8 & 0x10) != 0 {
		v10 = C.nox_window_new((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), a2|0x100, a3, a4, a5, a6, (*[0]byte)(C.g313_fn_4B5010()))
		C.sub_4B51A0(C.int(uintptr(unsafe.Pointer(v10))))
	} else {
		if (v8 & 8) == 0 {
			return nil
		}
		v10 = C.nox_window_new((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))), a2|0x100, a3, a4, a5, a6, (*[0]byte)(C.g313_fn_4B5320()))
		C.nox_xxx_wndScrollBoxSetAllFn_4B5500(C.int(uintptr(unsafe.Pointer(v10))))
	}
	if v10 != nil {
		if a7u[4] == 0 {
			a7u[4] = uint32(uintptr(unsafe.Pointer(v10)))
		}
		C.nox_gui_windowCopyDrawData_46AF80(v10, unsafe.Pointer(a7))
		C.nox_xxx_wndScrollBoxButtonCreate_4B5640(C.int(uintptr(unsafe.Pointer(v10))), a2|0x100, C.int(uintptr(unsafe.Pointer(a7))))
		v11 := a8d.min
		if a8d.max == v11 {
			a8d.max = v11 + 1
		}
		var v12 float64
		if (a7u[2] & 0x10) != 0 {
			v12 = float64(a5-10) / float64(int32(a8d.max-v11))
		} else {
			v12 = float64(a6-10) / float64(int32(a8d.max-v11))
		}
		a8d.scale = C.float(v12)
		v13 := (*C.nox_slider_data)(C.calloc(1, C.sizeof_nox_slider_data))
		v13.min = a8d.min
		v13.max = a8d.max
		v13.scale = a8d.scale
		v13.value = a8d.value
		*(*uint32)(unsafe.Add(unsafe.Pointer(v10), 32)) = uint32(uintptr(unsafe.Pointer(v13)))
	}
	return v10
}

//export sub_4B5010
func sub_4B5010(a1 C.int, a2 C.uint, a3 C.int, a4 C.int) C.int {
	p := uintptr(uint32(a1))
	v5 := (*C.nox_slider_data)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 32)))))
	child := (*C.nox_window)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 400)))))
	if a2 > 0x4000 {
		if a2 == 16394 {
			if int32(a3) >= int32(v5.min) && int32(a3) <= int32(v5.max) {
				v5.value = C.uint32_t(a3)
				C.nox_window_setPos_46A9B0(child, C.int(int64(float64(a3)*float64(v5.scale))), 0)
			}
		} else if a2 == 16395 {
			v5.min = C.uint32_t(a3)
			v5.max = C.uint32_t(a4)
			v16 := int32(*(*uint32)(unsafe.Pointer(p + 8))) - 10
			v5.value = C.uint32_t(a3)
			v5.scale = C.float(float64(v16) / float64(int32(a4)-int32(a3)))
			C.nox_window_setPos_46A9B0(child, 0, 0)
			return 0
		}
		return 0
	}
	if a2 == 0x4000 {
		v10 := int32(uint16(a4))
		var wx, wy C.uint
		C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(p)), &wx, &wy)
		if v10 < int32(wx) {
			C.nox_window_setPos_46A9B0(child, 0, 0)
			v5.value = v5.min
			C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16393, a1, C.int(v5.value))
			return 0
		}
		v12 := int32(*(*uint32)(unsafe.Pointer(p + 8)))
		if v10 < v12+int32(wx) {
			v13 := int64(float64(v10-int32(wx)) / float64(v5.scale))
			v5.value = C.uint32_t(v13)
			if int32(v13) > int32(v5.max) {
				v5.value = v5.max
				C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16393, a1, C.int(v5.value))
				return 0
			}
		} else {
			cw := int32(*(*uint32)(unsafe.Add(unsafe.Pointer(child), 8)))
			C.nox_window_setPos_46A9B0(child, C.int(v12-cw), 0)
			v5.value = v5.max
		}
		C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16393, a1, C.int(v5.value))
		return 0
	}
	if a2 == 2 {
		C.free(unsafe.Pointer(v5))
		return 0
	}
	if a2 != 23 {
		return 0
	}
	if a3 != 0 {
		*(*uint32)(unsafe.Pointer(p + 36)) |= 2
	} else {
		*(*uint32)(unsafe.Pointer(p + 36)) &^= 2
	}
	v8 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(p)))
	C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16387, a3, v8)
	return 1
}

//export nox_xxx_wndScrollBoxProc_4B5320
func nox_xxx_wndScrollBoxProc_4B5320(a1 C.int, a2 C.uint, a3 C.int, a4 C.uint) C.int {
	p := uintptr(uint32(a1))
	v5 := (*C.nox_slider_data)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 32)))))
	child := (*C.nox_window)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 400)))))
	if a2 > 0x4007 {
		if a2 == 16394 {
			if int32(a3) >= int32(v5.min) && int32(a3) <= int32(v5.max) {
				v19 := int32(v5.max) - int32(a3)
				v5.value = C.uint32_t(a3)
				C.nox_window_setPos_46A9B0(child, 0, C.int(int64(float64(v19)*float64(v5.scale))))
			}
		} else if a2 == 16395 {
			v5.max = C.uint32_t(a4)
			v5.min = C.uint32_t(a3)
			diff := int32(uint32(a4) - uint32(a3))
			v16 := int32(*(*uint32)(unsafe.Pointer(p + 12)))
			v5.value = C.uint32_t(a3)
			v17 := float64(diff)
			v5.scale = C.float(float64(v16-10) / v17)
			C.nox_window_setPos_46A9B0(child, 0, C.int(int64(v17*float64(v5.scale))))
			return 0
		}
		return 0
	}
	switch a2 {
	case 0x4007:
		C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16396, a1, C.int(v5.value))
		return 0
	case 2:
		C.free(unsafe.Pointer(v5))
		return 0
	case 0x17:
		if a3 != 0 {
			*(*uint32)(unsafe.Pointer(p + 36)) |= 2
		} else {
			*(*uint32)(unsafe.Pointer(p + 36)) &^= 2
		}
		v13 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(p)))
		C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16387, a3, v13)
		return 1
	}
	if a2 != 0x4000 {
		return 0
	}
	v6 := int32(a4 >> 16)
	var wx, wy C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(p)), &wx, &wy)
	if v6 >= int32(wy) {
		v7 := int32(*(*uint32)(unsafe.Pointer(p + 12)))
		if v6 < v7+int32(wy) {
			v8 := int64(float64(v6-int32(wy)) / float64(v5.scale))
			v9 := int32(v5.max)
			v5.value = C.uint32_t(v8)
			if int32(v8) > v9 {
				v5.value = C.uint32_t(v9)
			}
			v5.value = C.uint32_t(v9 - int32(v5.value))
		} else {
			ch := int32(*(*uint32)(unsafe.Add(unsafe.Pointer(child), 12)))
			C.nox_window_setPos_46A9B0(child, 0, C.int(v7-ch))
			v5.value = v5.min
		}
	} else {
		C.nox_window_setPos_46A9B0(child, 0, 0)
		v5.value = v5.max
	}
	C.g313_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16393, a1, C.int(v5.value))
	return 0
}

//export sub_4B63B0
func sub_4B63B0(a1 *C.int2, a2 *C.int2) C.int {
	C.nox_client_drawSetColor_434460(C.int(*memmap.PtrInt32(0x5D4594, 1312492)))
	C.nox_client_drawAddPoint_49F500(a1.field_0, a1.field_4)
	C.nox_client_drawAddPoint_49F500(a2.field_0, a2.field_4)
	C.nox_client_drawLineFromPoints_49E4B0()
	v2 := int32(a2.field_0) - int32(a1.field_0)
	v3 := int32(a2.field_4) - int32(a1.field_4)
	C.nox_client_drawSetColor_434460(C.int(*memmap.PtrInt32(0x5D4594, 1312496)))
	if v2 < 0 {
		v2 = -v2
	}
	if v3 < 0 {
		v3 = -v3
	}
	if v2 <= v3 {
		C.nox_client_drawAddPoint_49F500(a1.field_0-1, a1.field_4)
		C.nox_client_drawAddPoint_49F500(a2.field_0-1, a2.field_4)
		C.nox_client_drawLineFromPoints_49E4B0()
		C.nox_client_drawAddPoint_49F500(a1.field_0+1, a1.field_4)
		C.nox_client_drawAddPoint_49F500(a2.field_0+1, a2.field_4)
	} else {
		C.nox_client_drawAddPoint_49F500(a1.field_0, a1.field_4-1)
		C.nox_client_drawAddPoint_49F500(a2.field_0, a2.field_4-1)
		C.nox_client_drawLineFromPoints_49E4B0()
		C.nox_client_drawAddPoint_49F500(a1.field_0, a1.field_4+1)
		C.nox_client_drawAddPoint_49F500(a2.field_0, a2.field_4+1)
	}
	return C.nox_client_drawLineFromPoints_49E4B0()
}

//export sub_4B64C0
func sub_4B64C0() C.int {
	*memmap.PtrUint32(0x5D4594, 1313524) = uint32(C.nox_color_rgb_4344A0(255, 255, 0))
	*memmap.PtrUint32(0x5D4594, 1313528) = uint32(C.nox_color_rgb_4344A0(255, 100, 0))
	C.dword_5d4594_1313532 = C.uint32_t(C.nox_color_rgb_4344A0(255, 255, 0))
	C.dword_5d4594_1313536 = C.uint32_t(C.nox_color_rgb_4344A0(0, 0, 255))
	C.dword_5d4594_1313540 = C.uint32_t(C.nox_color_rgb_4344A0(0, 200, 255))
	*memmap.PtrUint32(0x5D4594, 1313544) = uint32(C.nox_color_rgb_4344A0(0, 200, 200))
	*memmap.PtrUint32(0x5D4594, 1313548) = uint32(C.nox_color_rgb_4344A0(50, 255, 255))
	*memmap.PtrUint32(0x5D4594, 1313552) = uint32(C.nox_color_rgb_4344A0(255, 0, 255))
	*memmap.PtrUint32(0x5D4594, 1313556) = uint32(C.nox_color_rgb_4344A0(255, 200, 255))
	*memmap.PtrUint32(0x5D4594, 1313560) = uint32(C.nox_color_rgb_4344A0(255, 200, 0))
	C.dword_5d4594_1313564 = C.uint32_t(C.nox_color_rgb_4344A0(255, 255, 100))
	*memmap.PtrUint32(0x5D4594, 1313568) = uint32(C.nox_color_rgb_4344A0(100, 255, 50))
	*memmap.PtrUint32(0x5D4594, 1313572) = uint32(C.nox_color_rgb_4344A0(150, 255, 150))
	*memmap.PtrUint32(0x5D4594, 1313576) = uint32(C.nox_color_rgb_4344A0(255, 255, 0))
	*memmap.PtrUint32(0x5D4594, 1313580) = uint32(C.nox_color_rgb_4344A0(0, 220, 0))
	*memmap.PtrUint32(0x5D4594, 1313584) = uint32(C.nox_color_rgb_4344A0(150, 255, 150))
	*memmap.PtrUint32(0x5D4594, 1313588) = uint32(C.nox_color_rgb_4344A0(200, 200, 200))
	*memmap.PtrUint32(0x5D4594, 1313592) = uint32(C.nox_color_rgb_4344A0(255, 255, 255))
	v8 := uint8(0xFF)
	v7 := uint8(0xFF)
	v6 := uint8(0xFF)
	v2 := int32(1085)
	v5 := int32(600)
	v3 := int32(765)
	for v0 := uint8(0); v0 < 16; v0++ {
		if v0 > 3 {
			if v0 > 7 {
				v8 = uint8(v2/9 - 1)
			} else {
				v7 = uint8(v5/4 - 1)
			}
		} else {
			v6 = uint8(v3 / 3)
		}
		*memmap.PtrUint32(0x5D4594, 1313656-4*uintptr(v0)) = uint32(C.nox_color_rgb_4344A0(C.int(v8), C.int(v7), C.int(v6)))
		v3 -= 255
		v2 -= 155
		v5 -= 200
	}
	return C.sub_4B5CD0()
}

//export sub_4B6880
func sub_4B6880(a1 *C.uint32_t, a2 C.int, a3 C.int, a4 C.int) C.int {
	p := uintptr(uint32(a2))
	a1i := (*[6]int32)(unsafe.Pointer(a1))
	v5 := int32(*(*uint32)(unsafe.Pointer(p + 448))) - int32(*(*uint32)(unsafe.Pointer(p + 444)))
	v15 := int32(*(*uint32)(unsafe.Pointer(p + 448))) - int32(C.gameFrame())
	if v15 == v5 {
		v15--
	}
	if v15 > 0 {
		v8 := a1i[0] + *(*int32)(unsafe.Pointer(p + 12)) - a1i[4]
		v9 := *(*int32)(unsafe.Pointer(p + 16)) - int32(*(*int16)(unsafe.Pointer(p + 106))) - int32(*(*int16)(unsafe.Pointer(p + 104))) - a1i[5]
		v10 := a1i[1]
		v11 := v10 + v9
		var xLeft C.int2
		xLeft.field_0 = C.int(v8)
		xLeft.field_4 = C.int(v11)
		if v8-10 >= a1i[0] && v11-10 >= v10 && v8+10 < a1i[2] && v11+10 < a1i[3] {
			v13 := 4 * v15 / v5
			C.sub_4B6720(&xLeft, a4, C.int(2*v13+1), C.char(5*v15/v5))
			C.nox_client_drawSetColor_434460(a3)
			C.nox_xxx_drawPointMB_499B70(xLeft.field_0, xLeft.field_4, C.int(v13))
		}
		return 1
	}
	C.nox_xxx_spriteDeleteStatic_45A4E0_drawable((*C.nox_drawable)(unsafe.Pointer(p)))
	return 0
}

//export sub_4B6970
func sub_4B6970(a1 *C.uint32_t, dr *C.nox_drawable, a3 C.int, a4 C.int) C.int {
	p := uintptr(unsafe.Pointer(dr))
	v4 := *(*int32)(unsafe.Pointer(p + 440))
	idx := uintptr(*(*uint8)(unsafe.Pointer(p + 299)))
	*(*int32)(unsafe.Pointer(p + 432)) += v4 * *memmap.PtrInt32(0x587000, 192088+8*idx)
	v5 := v4*(*memmap.PtrInt32(0x587000, 192092+8*idx)) + *(*int32)(unsafe.Pointer(p + 436))
	*(*int32)(unsafe.Pointer(p + 436)) = v5
	C.nox_xxx_updateSpritePosition_49AA90(dr, C.int(*(*uint32)(unsafe.Pointer(p + 432))>>12), C.int(uint32(v5)>>12))
	C.sub_4B69F0(C.int(p))
	return sub_4B6880(a1, C.int(p), a3, a4)
}

//export sub_4B6B80
func sub_4B6B80(a1 *C.int, dr *C.nox_drawable, a3 C.int) C.int {
	p := uintptr(unsafe.Pointer(dr))
	if *memmap.PtrUint32(0x5D4594, 1313660) == 0 {
		loadTT := func(name string, off uintptr) {
			s, freeS := alloc.CString(name)
			*memmap.PtrUint32(0x5D4594, off) = uint32(C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s))))
			freeS()
		}
		loadTT("DrainManaOrb", 1313660)
		loadTT("HealOrb", 1313664)
		loadTT("CharmOrb", 1313668)
		loadTT("WhiteOrb", 1313672)
		loadTT("ManaBombOrb", 1313676)
		loadTT("WhiteMoveOrb", 1313680)
		loadTT("BlueMoveOrb", 1313684)
	}
	v4 := *(*uint32)(unsafe.Pointer(p + 108))
	var v19, v21 C.int
	if v4 == *memmap.PtrUint32(0x5D4594, 1313660) || v4 == *memmap.PtrUint32(0x5D4594, 1313684) {
		v19 = C.int(C.dword_5d4594_1313540)
		v21 = C.int(C.dword_5d4594_1313536)
	} else if v4 == *memmap.PtrUint32(0x5D4594, 1313668) {
		v19 = C.int(*memmap.PtrUint32(0x5D4594, 1313584))
		v21 = C.int(*memmap.PtrUint32(0x5D4594, 1313580))
	} else if v4 == *memmap.PtrUint32(0x5D4594, 1313672) || v4 == *memmap.PtrUint32(0x5D4594, 1313676) || v4 == *memmap.PtrUint32(0x5D4594, 1313680) {
		v21 = C.int(*memmap.PtrUint32(0x5D4594, 1313588))
		v19 = C.int(*memmap.PtrUint32(0x5D4594, 1313592))
	} else {
		v21 = C.int(*memmap.PtrUint32(0x5D4594, 1313528))
		v19 = C.int(C.dword_5d4594_1313532)
	}
	if a3 != 0 {
		v6 := int32(*(*uint16)(unsafe.Pointer(p + 432))) - *(*int32)(unsafe.Pointer(p + 12))
		v7 := int32(*(*uint16)(unsafe.Pointer(p + 434))) - *(*int32)(unsafe.Pointer(p + 16))
		v8 := int32(C.sub_48C6B0(C.int(v6), C.int(v7)))
		if v8+1 <= 10 {
			C.nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
			return 0
		}
		spd := int32(*(*uint8)(unsafe.Pointer(p + 443)))
		nx := *(*int32)(unsafe.Pointer(p + 12)) + v6*spd/(v8+1)
		ny := *(*int32)(unsafe.Pointer(p + 16)) + v7*spd/(v8+1)
		C.nox_xxx_updateSpritePosition_49AA90(dr, C.int(nx), C.int(ny))
	}
	a1i := (*[6]int32)(unsafe.Pointer(a1))
	v10 := a1i[0]
	v11 := a1i[1]
	var xLeft C.int2
	xLeft.field_0 = C.int(*(*int32)(unsafe.Pointer(p + 12)) + v10 - a1i[4])
	xLeft.field_4 = C.int(*(*int32)(unsafe.Pointer(p + 16)) - a1i[5] + v11 - 22)
	v13 := int32(*(*uint8)(unsafe.Pointer(p + 444)))
	if int32(xLeft.field_0)-v13 < v10 || int32(xLeft.field_4)-v13 < v11 || v13+int32(xLeft.field_0) >= a1i[2] || v13+int32(xLeft.field_4) >= a1i[3] {
		return 1
	}
	C.sub_4B6720(&xLeft, v21, C.int(v13), 5)
	C.nox_client_drawSetColor_434460(v19)
	C.nox_xxx_drawPointMB_499B70(xLeft.field_0, xLeft.field_4, C.int(*(*uint8)(unsafe.Pointer(p + 444))>>1))
	v14 := *(*int32)(unsafe.Pointer(p + 32)) - *(*int32)(unsafe.Pointer(p + 12))
	v15 := *(*int32)(unsafe.Pointer(p + 36)) - *(*int32)(unsafe.Pointer(p + 16))
	C.nox_client_drawSetColor_434460(v19)
	C.nox_client_drawAddPoint_49F500(xLeft.field_0, xLeft.field_4)
	C.nox_xxx_rasterPointRel_49F570(C.int(v14), C.int(v15))
	C.nox_client_drawLineFromPoints_49E4B0()
	v16 := *(*uint8)(unsafe.Pointer(p + 445))
	if v16 == 0 {
		return 1
	}
	v17 := *(*uint8)(unsafe.Pointer(p + 446)) - 1
	*(*uint8)(unsafe.Pointer(p + 446)) = v17
	if v17 != 0 {
		return 1
	}
	*(*uint8)(unsafe.Pointer(p + 446)) = v16
	v18 := *(*uint8)(unsafe.Pointer(p + 444)) - 1
	*(*uint8)(unsafe.Pointer(p + 444)) = v18
	if v18 != 0 {
		return 1
	}
	C.nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
	return 0
}

//export nox_xxx_netHandleSummonPacket_4B7C40
func nox_xxx_netHandleSummonPacket_4B7C40(a1 C.short, a2 *C.ushort, a3 C.ushort, a4 C.uchar, a5 C.short) *C.uint32_t {
	a2s := (*[2]uint16)(unsafe.Pointer(a2))
	s, freeS := alloc.CString("SummonEffect")
	v5 := C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s)))
	freeS()
	v7 := C.nox_xxx_spriteLoadAdd_45A360_drawable(v5, C.int(a2s[0]), C.int(a2s[1]))
	if v7 == nil {
		return nil
	}
	v8 := C.nox_new_drawable_for_thing(C.int(a3))
	if v8 == nil {
		return nil
	}
	p7 := uintptr(unsafe.Pointer(v7))
	p8 := uintptr(unsafe.Pointer(v8))
	*(*uint32)(unsafe.Pointer(p8 + 12)) = uint32(a2s[0])
	*(*uint32)(unsafe.Pointer(p8 + 16)) = uint32(a2s[1])
	*(*uint8)(unsafe.Pointer(p8 + 297)) = uint8(C.nox_xxx_math_509EA0(C.int(a4)))
	v11 := (uint32(uint16(a1)) << 16) | uint32(uint16(a5))
	*(*uint32)(unsafe.Pointer(p8 + 276)) = 8
	*(*uint32)(unsafe.Pointer(p7 + 432)) = uint32(p8)
	*(*uint32)(unsafe.Pointer(p7 + 436)) = v11
	f := C.gameFrame()
	*(*uint32)(unsafe.Pointer(p7 + 316)) = uint32(C.gameFrame())
	return (*C.uint32_t)(unsafe.Pointer(uintptr(f)))
}

//export nox_xxx_fxShield_4B8090
func nox_xxx_fxShield_4B8090(a1 C.uint, a2 C.int) *C.uint32_t {
	if *memmap.PtrUint32(0x5D4594, 1313784) == 0 {
		C.nox_xxx_spriteShieldLoad_4B7F90()
	}
	var name string
	switch a2 {
	case 0, 2:
		name = "SphericalShieldNW"
	case 1:
		name = "ShpericalShieldN"
	case 3:
		name = "SphericalShieldW"
	case 5:
		name = "SphericalShieldE"
	case 6:
		name = "SphericalShieldSW"
	case 7:
		name = "SphericalShieldS"
	case 8:
		name = "SphericalShieldSE"
	}
	if name != "" {
		s, freeS := alloc.CString(name)
		C.nox_xxx_getTTByNameSpriteMB_44CFC0((*C.char)(unsafe.Pointer(s)))
		freeS()
	}
	var v6 *C.nox_drawable
	if C.nox_xxx_netTestHighBit_578B70(a1) != 0 {
		v3 := C.nox_xxx_netClearHighBit_578B30(C.short(a1))
		v6 = C.nox_xxx_netSpriteByCodeStatic_45A720(v3)
	} else {
		v5 := C.nox_xxx_netClearHighBit_578B30(C.short(a1))
		v6 = C.nox_xxx_netSpriteByCodeDynamic_45A6F0(v5)
	}
	if v6 == nil {
		return nil
	}
	p6 := uintptr(unsafe.Pointer(v6))
	x := *(*int32)(unsafe.Pointer(p6 + 12))
	y := *(*int32)(unsafe.Pointer(p6 + 16))
	var v7 C.int4
	v7.field_0 = C.int(x - 10)
	v7.field_4 = C.int(y - 10)
	v7.field_8 = C.int(x + 10)
	v7.field_C = C.int(y + 10)
	C.dword_5d4594_1313788 = 0
	a1p, freeA1 := alloc.New(uint32(a1))
	defer freeA1()
	C.nox_xxx_forEachSprite_49AB00(&v7, C.g313_fn_4B81E0(), C.int(uintptr(unsafe.Pointer(a1p))))
	if C.dword_5d4594_1313788 != 1 {
		res := C.nox_xxx_spriteLoadAdd_45A360_drawable(C.int(*memmap.PtrUint32(0x5D4594, 1313748+4*uintptr(a2))), C.int(x), C.int(y+3))
		if res != nil {
			*(*uint32)(unsafe.Add(unsafe.Pointer(res), 432)) = uint32(a1)
		}
		return (*C.uint32_t)(unsafe.Pointer(res))
	}
	return (*C.uint32_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1313788)))
}
