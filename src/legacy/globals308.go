package legacy

/*
#include <math.h>
#include <stdlib.h>
#include <string.h>
#include "compat.h"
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
#include "client__system__parsecmd.h"
#include "common__log.h"
#include "common__net_list.h"
#include "common__system__team.h"
#include "server__mapgen__generate__populate.h"
#include "server__system__server.h"
#include "client__gui__chathelp.h"
#include "client__gui__conntype.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__window.h"
#include "client__drawable__update__cloud.h"
#include "client__drawable__update__dball.h"
#include "MixPatch.h"
#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__crypt.h"
#include "common__magic__speltree.h"
#include "defs.h"
#include "server__script__builtin.h"

extern uint32_t dword_5d4594_3835368;
extern uint32_t dword_5d4594_3835360;
extern uint32_t dword_5d4594_3835364;
extern uint32_t dword_5d4594_3835372;
extern uint32_t dword_5d4594_1523040;
extern uint32_t dword_5d4594_3835392;
extern uint32_t dword_5d4594_1523048;
extern uint32_t dword_5d4594_1523044;
extern uint32_t dword_5d4594_1523032;
extern uint32_t dword_5d4594_3835312;
extern uint32_t dword_5d4594_3835388;
extern uint32_t dword_5d4594_3835348;
extern uint32_t dword_5d4594_3835352;
extern uint32_t dword_5d4594_1523036;
extern uint32_t dword_5d4594_3835356;
extern uint32_t dword_5d4594_1550916;
extern uint32_t dword_5d4594_2649712;
extern uint32_t dword_5d4594_3835396;
extern uint32_t dword_5d4594_1523024;
extern uint32_t dword_5d4594_1523028;
extern uint32_t dword_5d4594_1548476;
extern nox_list_item_t nox_common_maplist;

extern void* nox_objectTypeGetXfer(char* id);
extern void sub_51A100();
extern void sub_57C490_2(char* a1);

static int g308_wnd_call94(int wnd, int a, int b, int c) {
	return nox_window_call_field_94((nox_window*)wnd, a, b, c);
}





*/
import "C"
import (
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_updDrawColorlight_4CE390
func nox_xxx_updDrawColorlight_4CE390(a1 *C.uint32_t, a2 C.int) C.int {
	p := uintptr(uint32(a2))
	if *(*uint8)(unsafe.Pointer(p + 432)) != 0 || *(*uint8)(unsafe.Pointer(p + 433)) != 0 || *(*uint8)(unsafe.Pointer(p + 434)) != 0 {
		vp := (*[10]int32)(unsafe.Pointer(a1))
		v3 := *(*int32)(unsafe.Pointer(p + 12))
		v4 := vp[4]
		if v3 >= v4-100 && v3 <= vp[8]+v4+100 {
			v5 := vp[5]
			v6 := *(*int32)(unsafe.Pointer(p + 16))
			if v6 >= v5-100 && v6 <= vp[9]+v5+100 && !bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) {
				nox_xxx_colorLightAlterB0ArrayColor_4CE440(a2)
				nox_xxx_colorLightAlterIntensity_4CE610(a2)
				nox_xxx_colorLightAlterRadius_4CE760(a2)
				sub_4CE960(a2)
				sub_4CE8C0(a2)
			}
		}
		return 1
	}
	C.sub_49BCD0((*C.nox_drawable)(unsafe.Pointer(p)))
	return 1
}

//export nox_xxx_colorLightAlterB0ArrayColor_4CE440
func nox_xxx_colorLightAlterB0ArrayColor_4CE440(a1 C.int) {
	v1 := uintptr(uint32(a1))
	v2 := int8(*(*uint8)(unsafe.Pointer(v1 + 432)))
	period := *(*uint16)(unsafe.Pointer(v1 + 258))
	if v2 <= 1 || period == 0 {
		return
	}
	v3 := float64(C.gameFrame()) / float64(int32(period)*int32(v2))
	v4 := int64(v3)
	v5 := v3 - float64(int32(v4))
	v6 := v5 * float64(v2)
	var v15, v7 int8
	if (*(*uint8)(unsafe.Pointer(v1 + 176)) & 1) != 0 {
		v15 = int8(int64(v6))
		v7 = v15 + 1
		if v7 >= v2 {
			v7 = 0
		}
	} else if (v4 & 1) != 0 {
		v8 := int8(int64(v2) - int64(v6) - 1)
		v15 = v8
		v7 = v8 - 1
		if v7 < 0 {
			v7 = 0
		}
	} else {
		v15 = int8(int64(v6))
		v7 = v15 + 1
		if v7 >= v2 {
			v7 = v2 - 1
		}
	}
	v13 := float32(period)
	v9 := int(v7)
	v10 := float64(uint8(int64((v6 - float64(int32(int64(v6)))) * float64(v13))))
	idx15 := int(v15)
	c0r := int(*(*uint8)(unsafe.Pointer(v1 + uintptr(3*idx15+178))))
	c0g := int(*(*uint8)(unsafe.Pointer(v1 + uintptr(3*idx15+179))))
	c0b := int(*(*uint8)(unsafe.Pointer(v1 + uintptr(3*idx15+180))))
	c1r := int(*(*uint8)(unsafe.Pointer(v1 + uintptr(3*v9+178))))
	c1g := int(*(*uint8)(unsafe.Pointer(v1 + uintptr(3*v9+179))))
	c1b := int(*(*uint8)(unsafe.Pointer(v1 + uintptr(3*v9+180))))
	r := C.int(int64(float64(c1r-c0r)/float64(v13)*v10 + float64(c0r)))
	g := C.int(int64(float64(c1g-c0g)/float64(v13)*v10 + float64(c0g)))
	b := C.int(int64(float64(c1b-c0b)/float64(v13)*v10 + float64(c0b)))
	C.nox_xxx_spriteChangeLightColor_484BE0((*C.uint32_t)(unsafe.Pointer(v1+136)), r, g, b)
}

//export nox_xxx_colorLightAlterIntensity_4CE610
func nox_xxx_colorLightAlterIntensity_4CE610(a1 C.int) {
	v1 := uintptr(uint32(a1))
	v9 := int8(*(*uint8)(unsafe.Pointer(v1 + 433)))
	period := *(*uint16)(unsafe.Pointer(v1 + 260))
	if v9 <= 1 || period == 0 {
		return
	}
	v2 := float64(C.gameFrame()) / float64(int32(period)*int32(v9))
	v3 := int64(v2)
	v4 := v2 - float64(int32(v3))
	v5 := v4 * float64(v9)
	var v6, v7 int8
	if (*(*uint8)(unsafe.Pointer(v1 + 176)) & 4) != 0 {
		v6 = int8(int64(v5))
		v7 = int8(int64(v5) + 1)
		if v7 >= v9 {
			v7 = 0
		}
	} else if (v3 & 1) != 0 {
		v6 = int8(int64(v9) - int64(v5) - 1)
		v7 = int8(int64(v9) - int64(v5) - 2)
		if v7 < 0 {
			v7 = 0
		}
	} else {
		v6 = int8(int64(v5))
		v7 = int8(int64(v5) + 1)
		if v7 >= v9 {
			v7 = v9 - 1
		}
	}
	v10 := float32(period)
	c0 := int(*(*uint8)(unsafe.Pointer(v1 + uintptr(int(v6)+226))))
	c1 := int(*(*uint8)(unsafe.Pointer(v1 + uintptr(int(v7)+226))))
	v8 := float32(float64(uint8(int64((v5-float64(int32(int64(v5))))*float64(v10))))*(float64(c1-c0)/float64(v10)) + float64(c0))
	C.nox_xxx_spriteChangeIntensity_484D70_light_intensity(C.int(v1+136), C.float(v8))
}

//export nox_xxx_colorLightAlterRadius_4CE760
func nox_xxx_colorLightAlterRadius_4CE760(a1 C.int) C.int {
	v1 := uintptr(uint32(a1))
	res := *(*int32)(unsafe.Pointer(v1 + 168))
	v3 := int8(*(*uint8)(unsafe.Pointer(v1 + 434)))
	period := *(*uint16)(unsafe.Pointer(v1 + 262))
	if res != 0 || period == 0 || v3 <= 1 {
		return C.int(res)
	}
	v4 := float64(C.gameFrame()) / float64(int32(period)*int32(v3))
	v5 := int64(v4)
	v6 := v4 - float64(int32(v5))
	v7 := v6 * float64(v3)
	var v8, v9 int8
	if (*(*uint8)(unsafe.Pointer(v1 + 176)) & 0x10) != 0 {
		v8 = int8(int64(v7))
		v9 = int8(int64(v7) + 1)
		if v9 >= v3 {
			v9 = 0
		}
	} else if (v5 & 1) != 0 {
		v10 := int8(int64(v3) - int64(v7) - 1)
		v8 = v10
		v9 = v10 - 1
		if v9 < 0 {
			v9 = 0
		}
	} else {
		v8 = int8(int64(v7))
		v9 = int8(int64(v7) + 1)
		if v9 >= v3 {
			v9 = v3 - 1
		}
	}
	v12 := float32(period)
	c0 := int(*(*uint8)(unsafe.Pointer(v1 + uintptr(int(v8)+242))))
	c1 := int(*(*uint8)(unsafe.Pointer(v1 + uintptr(int(v9)+242))))
	sz := C.int(int64(float64(uint8(int64((v7-float64(int32(int64(v7))))*float64(v12))))*(float64(c1-c0)/float64(v12)) + float64(c0)))
	return C.int(C.nox_xxx_spriteChangeLightSize_484C30(C.int(v1+136), sz))
}

//export sub_4CE8C0
func sub_4CE8C0(a1 C.int) {
	p := uintptr(uint32(a1))
	if (*(*uint8)(unsafe.Pointer(p + 176)) & 0x40) == 0 {
		return
	}
	v1 := C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(*(*uint32)(unsafe.Pointer(p + 264))))
	if v1 == nil {
		return
	}
	arr := (*[5]int32)(unsafe.Pointer(v1))
	v2 := arr[4] - *(*int32)(unsafe.Pointer(p + 16))
	v4 := arr[3] - *(*int32)(unsafe.Pointer(p + 12))
	v3 := float64(float32(math.Acos(float64(v4)/math.Sqrt(float64(v4*v4+v2*v2))))) * 57.295776
	if v2 < 0 {
		v3 = 360.0 - v3
	}
	C.sub_484C00(C.int(p+136), C.int(int64(v3)))
}

//export sub_4CE960
func sub_4CE960(a1 C.int) {
	p := uintptr(uint32(a1))
	if *(*uint32)(unsafe.Pointer(p + 168)) == 0 {
		return
	}
	v2 := *(*uint16)(unsafe.Pointer(p + 176))
	if (v2 & 0x80) == 0 {
		return
	}
	v1 := *(*int16)(unsafe.Pointer(p + 270))
	if v1 == 0 {
		return
	}
	var v5 float64
	if (v2 & 0x100) == 256 {
		v5 = float64(int32(*(*uint16)(unsafe.Pointer(p + 272))) - int32(*(*uint16)(unsafe.Pointer(p + 268))))
	} else {
		v5 = 360.0
	}
	v4 := float64(C.gameFPS())
	v3 := float64(v1)
	ratio := float64(C.gameFrame()) / (v5 / v3 * v4)
	v6 := int32((ratio-float64(int32(int64(ratio))))*(v5/v3*v4)*(v3/v4) + float64(*(*uint16)(unsafe.Pointer(p + 268))))
	if v6 >= 0 {
		if v6 >= 360 {
			v6 -= 360
		}
	} else {
		v6 += 360
	}
	C.sub_484C00(C.int(p+136), C.int(v6))
}

//export sub_4CEBA0
func sub_4CEBA0(a1 C.int, a2 *C.char) C.int {
	fn, freeFn := alloc.CString("rulelist.wnd")
	w := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(fn)), unsafe.Pointer(C.sub_4CF060))
	freeFn()
	C.dword_5d4594_1523024 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	C.dword_5d4594_1523028 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 10170))))
	C.dword_5d4594_1523032 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 10171))))
	C.dword_5d4594_1523036 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 10172))))
	C.dword_5d4594_1523040 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 10173))))
	C.dword_5d4594_1523044 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 10174))))
	C.dword_5d4594_1523048 = C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 10175))))
	v2 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10176)
	C.nox_xxx_wndSetDrawFn_46B340(C.int(uintptr(unsafe.Pointer(v2))), (*[0]byte)(C.sub_4CEED0))
	C.sub_46B120(w, (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))))
	v3 := (*[10]uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1523028) + 32)))))
	s1, freeS1 := alloc.CString("UISlider")
	v9 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s1)))
	freeS1()
	s2, freeS2 := alloc.CString("UISliderLit")
	v4 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s2)))
	freeS2()
	v5 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10179)
	v6 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10177)
	v8 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10178)
	v5d := uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(v5), 400)))
	*(*uint32)(unsafe.Pointer(v5d + 8)) = 16
	*(*uint32)(unsafe.Pointer(v5d + 12)) = 10
	C.sub_4B5700(v5, nil, nil, unsafe.Pointer(v9), unsafe.Pointer(v4), unsafe.Pointer(v4))
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v5))), C.int(C.dword_5d4594_1523028))
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v6))), C.int(C.dword_5d4594_1523028))
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v8))), C.int(C.dword_5d4594_1523028))
	v3[9] = uint32(uintptr(unsafe.Pointer(v5)))
	v3[7] = uint32(uintptr(unsafe.Pointer(v6)))
	v3[8] = uint32(uintptr(unsafe.Pointer(v8)))
	sub_4CED40(a2)
	return C.int(C.dword_5d4594_1523024)
}

//export sub_4CED40
func sub_4CED40(a1 *C.char) unsafe.Pointer {
	var findData WIN32_FIND_DATAA
	var fileName [64]C.char
	var v5 [100]C.wchar2_t
	C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16399, 0, 0)
	fmtStr, freeFmt := alloc.CString("maps\\%s\\*.rul")
	g308_sprintf_1(&fileName[0], (*C.char)(unsafe.Pointer(fmtStr)), a1)
	freeFmt()
	v2 := FindFirstFileA((*byte)(unsafe.Pointer(&fileName[0])), &findData)
	if v2 == ^uintptr(0) {
		return unsafe.Pointer(v2)
	}
	a1Go := alloc.GoString((*byte)(unsafe.Pointer(a1)))
	for {
		altLen := alloc.StrLenS(findData.cAlternateFileName[:])
		findData.cFileName[altLen+256] = 0
		altGo := alloc.GoString((*byte)(unsafe.Pointer(&findData.cAlternateFileName[0])))
		if !strings.EqualFold(a1Go, altGo) && !strings.EqualFold("user", altGo) {
			g308_swprintf_S(&v5[0], (*C.char)(unsafe.Pointer(&findData.cAlternateFileName[0])))
			C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16397, C.int(uintptr(unsafe.Pointer(&v5[0]))), -1)
		}
		if FindNextFileA(v2, &findData) == 0 {
			break
		}
	}
	FindClose(v2)
	return unsafe.Pointer(uintptr(1))
}

//export sub_4CF060
func sub_4CF060(a1 C.int, a2 C.uint, a3 *C.int, a4 C.int) C.int {
	if a2 > 0x4007 {
		if a2 == 16400 {
			C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		}
		return 1
	}
	if a2 != 16391 {
		if a2 != 23 && a2 == 16387 {
			v4 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1523024))), a4)
			if v4 == nil {
				return 0
			}
			if uint16(uintptr(unsafe.Pointer(a3))) == 1 {
				return 0
			}
			v7 := uintptr(uint32(C.g308_wnd_call94(C.int(uintptr(unsafe.Pointer(v4))), 16413, 0, 0)))
			if v7 != 0 && *(*byte)(unsafe.Pointer(v7)) != 0 {
				C.atoi((*C.char)(unsafe.Pointer(v7)))
				if a4 == 10171 {
					v8 := C.sub_4165B0()
					s7 := alloc.GoString((*byte)(unsafe.Pointer(v7)))
					s8 := alloc.GoString((*byte)(unsafe.Pointer(v8)))
					if strings.EqualFold(s7, s8) || strings.EqualFold(s7, "user") {
						C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1523036))), 0)
						return 1
					}
				}
			}
		}
		return 1
	}
	v9 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
	C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	var v28 [16]C.char
	switch v9 {
	case 10172:
		C.sub_416580()
		v22 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g308_wnd_call94(C.int(C.dword_5d4594_1523032), 16413, 0, 0)))))
		g308_sprintf_Ss(&v28[0], v22, (*C.char)(memmap.PtrOff(0x587000, 191640)))
		v23 := C.sub_4165B0()
		C.sub_459AA0(unsafe.Pointer(v23))
		v24 := C.sub_4165B0()
		C.sub_57AAA0(&v28[0], v24, nil)
		v26 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1523028) + 32)))
		cnt := *(*int16)(unsafe.Pointer(v26 + 44))
		for v25 := int16(0); v25 < cnt; v25++ {
			v27 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16406, C.int(v25), 0)))))
			if C._nox_wcsicmp(v22, v27) == 0 {
				C.g308_wnd_call94(C.int(C.dword_5d4594_1523032), 16414, C.int(uintptr(memmap.PtrOff(0x5D4594, 1523052))), 0)
				return 1
			}
		}
		C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16397, C.int(uintptr(unsafe.Pointer(v22))), -1)
		C.g308_wnd_call94(C.int(C.dword_5d4594_1523032), 16414, C.int(uintptr(memmap.PtrOff(0x5D4594, 1523056))), 0)
		C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1523036))), 0)
		return 1
	case 10173:
		C.sub_416580()
		v10 := C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16404, 0, 0)
		v11 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16406, v10, 0)))))
		g308_sprintf_Ss(&v28[0], v11, (*C.char)(memmap.PtrOff(0x587000, 191592)))
		v12 := C.sub_4165B0()
		C.sub_459AA0(unsafe.Pointer(v12))
		v13 := C.sub_4165B0()
		C.sub_57AAA0(&v28[0], v13, nil)
		C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16403, -1, 0)
		return 1
	case 10174:
		C.sub_416580()
		v14 := C.sub_4165B0()
		v15 := C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16404, 0, 0)
		v16 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16406, v15, 0)))))
		g308_sprintf_Ss(&v28[0], v16, (*C.char)(memmap.PtrOff(0x587000, 191608)))
		C.sub_57A1E0((*C.int)(unsafe.Pointer(v14)), &v28[0], nil, 7, C.short(*(*uint16)(unsafe.Add(unsafe.Pointer(v14), 52))))
		C.sub_453F70(unsafe.Add(unsafe.Pointer(v14), 24))
		C.sub_4535E0((*C.int)(unsafe.Add(unsafe.Pointer(v14), 44)))
		C.sub_4535F0(C.int(*(*uint32)(unsafe.Add(unsafe.Pointer(v14), 48))))
		v17 := C.sub_4165B0()
		C.sub_459880(C.int(uintptr(unsafe.Pointer(v17))))
		C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16403, -1, 0)
		C.sub_459D50(1)
		return 1
	case 10175:
		v18 := C.sub_4165B0()
		v20 := C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16404, 0, 0)
		v21 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16406, v20, 0)))))
		g308_sprintf_Ss(&v28[0], v21, (*C.char)(memmap.PtrOff(0x587000, 191624)))
		C.sub_57A9F0(v18, &v28[0])
		C.g308_wnd_call94(C.int(C.dword_5d4594_1523028), 16398, v20, 0)
		return 1
	default:
		return 1
	}
}

//export nox_xxx_interesting_xfer_4D0010
func nox_xxx_interesting_xfer_4D0010(a1 *C.uint32_t, a2 C.int) C.int {
	for i := C.nox_server_getFirstObjectUninited_4DA870(); i != nil; i = C.nox_server_getNextObjectUninited_4DA880(i) {
		p := uintptr(unsafe.Pointer(i))
		*(*uint32)(unsafe.Pointer(p + 44)) = *(*uint32)(unsafe.Pointer(p + 40))
		*(*uint32)(unsafe.Pointer(p + 40)) = uint32(a2)
		a2++
	}
	a1s := (*[2]uint32)(unsafe.Pointer(a1))
	for v3 := C.nox_server_getFirstObjectUninited_4DA870(); v3 != nil; v3 = C.nox_server_getNextObjectUninited_4DA880(v3) {
		v3p := (*[200]uint32)(unsafe.Pointer(v3))
		v4 := C.nox_xxx_getUnitName_4E39D0(v3)
		v5 := C.nox_objectTypeGetXfer(v4)
		switch v5 {
		case C.nox_xxx_XFerElevator_4F53D0, C.nox_xxx_XFerElevatorShaft_4F54A0:
			v6 := uintptr(v3p[187])
			v7 := uintptr(unsafe.Pointer(C.sub_4CFFE0(C.int(*(*uint32)(unsafe.Pointer(v6 + 8))))))
			if v7 == 0 {
				*(*uint32)(unsafe.Pointer(v6 + 8)) = 0
				*(*uint32)(unsafe.Pointer(v6 + 4)) = 0
			} else {
				*(*uint32)(unsafe.Pointer(v6 + 4)) = uint32(v7)
				*(*uint32)(unsafe.Pointer(v6 + 8)) = *(*uint32)(unsafe.Pointer(v7 + 40))
			}
		case C.nox_xxx_XFerTransporter_4F5300:
			v11 := uintptr(v3p[187])
			v12 := uintptr(unsafe.Pointer(C.sub_4CFFE0(C.int(*(*uint32)(unsafe.Pointer(v11 + 16))))))
			if v12 == 0 {
				*(*uint32)(unsafe.Pointer(v11 + 16)) = 0
				*(*uint32)(unsafe.Pointer(v11 + 12)) = 0
			} else {
				*(*uint32)(unsafe.Pointer(v11 + 12)) = uint32(v12)
				*(*uint32)(unsafe.Pointer(v11 + 16)) = *(*uint32)(unsafe.Pointer(v12 + 40))
			}
		case C.nox_xxx_XFerHole_4F51D0:
			v14 := uintptr(v3p[175])
			v15 := (*[2]uint32)(unsafe.Pointer(C.nox_xxx_mapGetWallSize_426A70()))
			*(*uint32)(unsafe.Pointer(v14 + 8)) += a1s[0] - 23*v15[0]
			*(*uint32)(unsafe.Pointer(v14 + 12)) += a1s[1] - 23*v15[1]
		case C.nox_xxx_XFerExit_4F4B90:
			v17 := uintptr(v3p[175])
			v18 := (*[2]uint32)(unsafe.Pointer(C.nox_xxx_mapGetWallSize_426A70()))
			*(*float32)(unsafe.Pointer(v17 + 80)) = float32(float64(int32(a1s[0]-23*v18[0])) + float64(*(*float32)(unsafe.Pointer(v17 + 80))))
			*(*float32)(unsafe.Pointer(v17 + 84)) = float32(float64(int32(a1s[1]-23*v18[1])) + float64(*(*float32)(unsafe.Pointer(v17 + 84))))
		case C.nox_xxx_XFerMover_4F5730:
			v19 := uintptr(v3p[187])
			v20 := C.sub_579C60(C.uint(*(*uint32)(unsafe.Pointer(v19 + 8))))
			if v20 != nil {
				*(*uint32)(unsafe.Pointer(v19 + 8)) = *(*uint32)(unsafe.Pointer(v20))
			} else {
				*(*uint32)(unsafe.Pointer(v19 + 8)) = 0
			}
			v21 := uintptr(unsafe.Pointer(C.sub_4CFFE0(C.int(*(*uint32)(unsafe.Pointer(v19 + 32))))))
			if v21 != 0 {
				*(*uint32)(unsafe.Pointer(v19 + 32)) = *(*uint32)(unsafe.Pointer(v21 + 40))
			} else {
				*(*uint32)(unsafe.Pointer(v19 + 32)) = 0
			}
		case C.nox_xxx_XFerGlyph_4F5890:
			v22 := uintptr(v3p[173])
			v23 := (*[2]uint32)(unsafe.Pointer(C.nox_xxx_mapGetWallSize_426A70()))
			*(*float32)(unsafe.Pointer(v22 + 28)) = float32(float64(int32(a1s[0]-23*v23[0])) + float64(*(*float32)(unsafe.Pointer(v22 + 28))))
			*(*float32)(unsafe.Pointer(v22 + 32)) = float32(float64(int32(a1s[1]-23*v23[1])) + float64(*(*float32)(unsafe.Pointer(v22 + 32))))
		}
	}
	return a2
}

//export sub_4D0550
func sub_4D0550(a1 *C.char) C.int {
	if a1 == nil {
		return 0
	}
	var v10 [256]C.char
	v10[0] = 0
	C.strncat(&v10[0], a1, 255)
	ln := C.strlen(&v10[0])
	if ln >= 4 {
		v10[ln-4] = 0
	}
	v2 := uint32(C.strlen(&v10[0])) + 1
	v3 := uint8(v2 - 1)
	if uint8(v2) != 1 {
		v9 := v3
		for v10[v9] != '\\' {
			v3--
			v9 = v3
			if v3 == 0 {
				goto append1
			}
		}
		v10[int(v9)+1] = 0
	}
append1:
	v6 := unsafe.Add(unsafe.Pointer(&v10[0]), uintptr(C.strlen(&v10[0])))
	*(*uint32)(v6) = *memmap.PtrUint32(0x587000, 191748)
	*(*uint32)(unsafe.Add(v6, 4)) = *memmap.PtrUint32(0x587000, 191752)
	*(*uint8)(unsafe.Add(v6, 8)) = *memmap.PtrUint8(0x587000, 191756)
	if sub_4D0670(&v10[0]) == 0 {
		v10[0] = 0
		C.strncat(&v10[0], a1, 255)
		ln2 := C.strlen(&v10[0])
		if ln2 >= 4 {
			v10[ln2-4] = 0
		}
		v7 := unsafe.Add(unsafe.Pointer(&v10[0]), uintptr(C.strlen(&v10[0])))
		*(*uint32)(v7) = *memmap.PtrUint32(0x587000, 191760)
		*(*uint8)(unsafe.Add(v7, 4)) = *memmap.PtrUint8(0x587000, 191764)
		sub_4D0670(&v10[0])
	}
	return 1
}

//export sub_4D0670
func sub_4D0670(a1 *C.char) C.int {
	v1 := C.int(6128)
	v3 := C.nox_fs_open_text(a1)
	if v3 == nil {
		return 0
	}
	var v7 [255]C.char
	var v8 [256]C.wchar2_t
	for !bool(C.nox_fs_feof(v3)) {
		C.memset(unsafe.Pointer(&v7[0]), 0, 255)
		C.nox_fs_fgets(v3, &v7[0], 255)
		if nl := C.strchr(&v7[0], '\n'); nl != nil {
			*nl = 0
		}
		if v7[0] != 0 {
			g308_swprintf_S(&v8[0], &v7[0])
			v5 := C.sub_57AE30(&v7[0])
			if v5 != 0 {
				v1 = v5
			} else if bool(C.nox_common_gameFlags_check_40A5C0(C.uint(v1))) {
				C.nox_server_parseCmdText_443C80(&v8[0], 1)
			}
		}
	}
	C.nox_fs_close(v3)
	return 1
}

//export nox_common_maplist_add_4D0760
func nox_common_maplist_add_4D0760(m *C.nox_map_list_item) {
	it := (*C.nox_map_list_item)(unsafe.Pointer(C.nox_common_list_getFirstSafe_425890(&C.nox_common_maplist)))
	if it == nil {
		nox_common_list_append_4258E0(&C.nox_common_maplist, (*C.nox_list_item_t)(unsafe.Pointer(m)))
		return
	}
	for C.strcmp(&m.name[0], &it.name[0]) > 0 {
		it = (*C.nox_map_list_item)(unsafe.Pointer(C.nox_common_list_getNextSafe_4258A0((*C.nox_list_item_t)(unsafe.Pointer(it)))))
		if it == nil {
			nox_common_list_append_4258E0(&C.nox_common_maplist, (*C.nox_list_item_t)(unsafe.Pointer(m)))
			return
		}
	}
	nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(it)), (*C.nox_list_item_t)(unsafe.Pointer(m)))
}

//export nox_xxx_loadMapCycle_4D0A30
func nox_xxx_loadMapCycle_4D0A30() *C.FILE {
	v0 := 1
	C.memset(memmap.PtrOff(0x5D4594, 1548428), 0, 0x18)
	C.strcpy((*C.char)(memmap.PtrOff(0x5D4594, 1524108)), C.nox_fs_root())
	sfx, freeSfx := alloc.CString("\\mapcycle.txt")
	C.strcat((*C.char)(memmap.PtrOff(0x5D4594, 1524108)), (*C.char)(unsafe.Pointer(sfx)))
	freeSfx()
	f := C.nox_fs_open_text((*C.char)(memmap.PtrOff(0x5D4594, 1524108)))
	if f == nil {
		*memmap.PtrUint32(0x5D4594, 1548484) = 0
		return nil
	}
	var v16 [128]C.char
	if bool(C.nox_fs_fgets(f, &v16[0], 127)) {
		C.sub_4D0CC0(&v16[0])
		v8 := int(C.sub_4D0C80(&v16[0]))
		if v8 < 0 {
			pCnt := memmap.PtrUint32(0x5D4594, 1548432)
			v9 := *pCnt
			C.strcpy((*C.char)(memmap.PtrOff(0x5D4594, 1532428+128*uintptr(v9))), &v16[0])
			*pCnt = v9 + 1
		} else {
			v0 = v8
		}
	}
	for !bool(C.nox_fs_feof(f)) {
		if bool(C.nox_fs_fgets(f, &v16[0], 127)) {
			C.sub_4D0CC0(&v16[0])
			v10 := int(C.sub_4D0C80(&v16[0]))
			if v10 < 0 {
				if *memmap.PtrInt32(0x5D4594, 1548428+4*uintptr(v0)) < 25 && v16[0] != 0 {
					v11 := C.sub_4D0C70(C.int(v0))
					s16 := alloc.GoString((*byte)(unsafe.Pointer(&v16[0])))
					toks := strings.FieldsFunc(s16, func(r rune) bool { return r == '.' || r == '\n' })
					var tok *byte
					var freeTok func()
					if len(toks) > 0 {
						tok, freeTok = alloc.CString(toks[0])
					}
					ok := C.nox_common_checkMapFile_4CFE10((*C.char)(unsafe.Pointer(tok))) != 0
					if freeTok != nil {
						freeTok()
					}
					if ok {
						v13 := C.nox_xxx_mapGetTypeMB_4CFFA0(memmap.PtrOff(0x973F18, 2408))
						if (v13 & v11) != 0 {
							pCnt := memmap.PtrUint32(0x5D4594, 1548428+4*uintptr(v0))
							v14 := *pCnt
							C.strcpy((*C.char)(memmap.PtrOff(0x5D4594, 1529228+128*uintptr(int(v14)+25*v0))), &v16[0])
							*pCnt = v14 + 1
						}
					}
				}
			} else {
				v0 = v10
			}
		}
	}
	C.nox_fs_close(f)
	return nil
}

//export nox_xxx_mapSelectFirst_4D0E00
func nox_xxx_mapSelectFirst_4D0E00() C.int {
	C.dword_5d4594_1548476 = 0
	for i := C.nox_common_maplist_first_4D09B0(); i != nil; i = C.nox_common_maplist_next_4D09C0(i) {
		if *(*uint32)(unsafe.Add(unsafe.Pointer(i), 24)) != 0 {
			if (C.sub_4CFFC0(C.int(uintptr(unsafe.Pointer(i)))) & 0x1000) != 0 {
				if int32(C.dword_5d4594_1548476) < 128 {
					v3 := uintptr(32 * C.dword_5d4594_1548476)
					dst := (*C.char)(memmap.PtrOff(0x5D4594, 1525136+v3))
					C.strcpy(dst, (*C.char)(unsafe.Add(unsafe.Pointer(i), 12)))
					v5 := memmap.PtrOff(0x5D4594, 1525136+v3+uintptr(C.strlen(dst)))
					*(*uint32)(v5) = *memmap.PtrUint32(0x587000, 192000)
					*(*uint8)(unsafe.Add(v5, 4)) = *memmap.PtrUint8(0x587000, 192004)
					*memmap.PtrUint32(0x5D4594, 1525132+v3) = 0
					C.dword_5d4594_1548476++
				}
			}
		}
	}
	result := int32(C.dword_5d4594_1548476)
	v8 := uint32(1)
	if result > 0 {
		v10 := uintptr(memmap.PtrOff(0x5D4594, 1525132))
		for v9 := int32(1); v9-1 < result; v9++ {
			if *(*uint32)(unsafe.Pointer(v10)) == 0 {
				*(*uint32)(unsafe.Pointer(v10)) = v8
				v8++
				s10 := alloc.GoString((*byte)(unsafe.Pointer(v10 + 4)))
				if len(s10) > 6 {
					s10 = s10[:6]
				}
				for v11 := v9; v11 < int32(C.dword_5d4594_1548476); v11++ {
					v12 := v10 + uintptr(32*(v11-v9+1))
					s12 := alloc.GoString((*byte)(unsafe.Pointer(v12 + 4)))
					if len(s12) > 6 {
						s12 = s12[:6]
					}
					if strings.EqualFold(s10, s12) {
						*(*uint32)(unsafe.Pointer(v12)) = *(*uint32)(unsafe.Pointer(v10))
					}
				}
				result = int32(C.dword_5d4594_1548476)
			}
			v10 += 32
		}
	}
	return C.int(result)
}

//export sub_4D1210
func sub_4D1210(a1 C.int) {
	if C.sub_4D12A0(a1) == 0 {
		v2 := C.nox_common_playerInfoFromNum_417090(a1)
		if v2 != nil {
			v3 := (*C.nox_playerInfo_list_item_t)(C.calloc(1, C.sizeof_nox_playerInfo_list_item_t))
			v3.player = v2
			nox_common_list_append_4258E0((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 1548492)), (*C.nox_list_item_t)(unsafe.Pointer(v3)))
		}
	}
}

//export nox_xxx_servResetPlayers_4D23C0
func nox_xxx_servResetPlayers_4D23C0() C.int {
	for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
		p := unsafe.Pointer(i)
		v2 := *(*uint32)(unsafe.Add(p, 514*4))
		if v2 != 0 {
			C.dword_5d4594_2649712 &^= C.uint32_t(1) << *(*uint8)(unsafe.Add(p, 2064))
			*(*uint8)(unsafe.Add(p, 3676)) = 2
			C.nox_xxx_playerMakeDefItems_4EF7D0(C.int(v2), 1, 0)
			*(*uint32)(unsafe.Add(p, 535*4)) = 0
			*(*uint32)(unsafe.Add(p, 534*4)) = 0
		}
	}
	C.sub_51A100()
	C.nox_common_gameFlags_unset_40A540(0x20000)
	C.nox_xxx_netGameSettings_4DEF00()
	C.nox_server_gameUnsetMapLoad_40A690()
	return 1
}

//export sub_4D39F0
func sub_4D39F0(a3 *C.char) C.int {
	*memmap.PtrUint64(0x5D4594, 1549772) = uint64(C.nox_platform_get_ticks())
	C.memset(memmap.PtrOff(0x973F18, 35912), 0, 0x48)
	*memmap.PtrUint32(0x973F18, 35912) = 0
	*memmap.PtrUint32(0x973F18, 35916) = 0
	C.dword_5d4594_3835348 = 0
	C.dword_5d4594_3835356 = 255
	C.dword_5d4594_3835352 = 0
	C.dword_5d4594_3835360 = 0
	C.dword_5d4594_3835364 = 1
	C.dword_5d4594_3835368 = 1
	C.dword_5d4594_3835372 = 1
	*memmap.PtrUint32(0x973F18, 35948) = 0
	*memmap.PtrUint32(0x973F18, 35952) = 0
	*memmap.PtrUint32(0x973F18, 35956) = 0
	C.dword_5d4594_3835388 = 0
	C.dword_5d4594_3835392 = 1
	C.dword_5d4594_3835396 = 0xFFFFFFFF
	*memmap.PtrUint8(0x973F18, 35972) = 2
	*memmap.PtrUint32(0x973F18, 35976) = 0
	*memmap.PtrUint32(0x973F18, 35980) = 0
	C.sub_51D0E0()
	if a3 != nil {
		C.strcpy((*C.char)(memmap.PtrOff(0x973F18, 42152)), a3)
		C.strcpy((*C.char)(memmap.PtrOff(0x973F18, 36008)), a3)
		v7 := memmap.PtrOff(0x973F18, 36008+uintptr(C.strlen((*C.char)(memmap.PtrOff(0x973F18, 36008)))))
		*(*uint32)(v7) = *memmap.PtrUint32(0x587000, 197556)
		*(*uint32)(unsafe.Add(v7, 4)) = *memmap.PtrUint32(0x587000, 197560)
		*(*uint32)(unsafe.Add(v7, 8)) = *memmap.PtrUint32(0x587000, 197564)

		C.strcpy((*C.char)(memmap.PtrOff(0x973F18, 38056)), a3)
		v11 := memmap.PtrOff(0x973F18, 38056+uintptr(C.strlen((*C.char)(memmap.PtrOff(0x973F18, 38056)))))
		*(*uint32)(v11) = *memmap.PtrUint32(0x587000, 197568)
		*(*uint32)(unsafe.Add(v11, 4)) = *memmap.PtrUint32(0x587000, 197572)
		*(*uint16)(unsafe.Add(v11, 8)) = *memmap.PtrUint16(0x587000, 197576)
		*(*uint8)(unsafe.Add(v11, 10)) = *memmap.PtrUint8(0x587000, 197578)

		C.nox_fs_remove((*C.char)(memmap.PtrOff(0x973F18, 36008)))
		C.nox_fs_remove((*C.char)(memmap.PtrOff(0x973F18, 38056)))
	} else {
		*memmap.PtrUint8(0x973F18, 42152) = *memmap.PtrUint8(0x5D4594, 1549780)
		*memmap.PtrUint8(0x973F18, 40104) = *memmap.PtrUint8(0x5D4594, 1549784)
		*memmap.PtrUint8(0x973F18, 36008) = *memmap.PtrUint8(0x5D4594, 1549788)
		*memmap.PtrUint8(0x973F18, 38056) = *memmap.PtrUint8(0x5D4594, 1549792)
	}
	C.nox_xxx_mapReset_5028E0()
	var v18 [2048]C.char
	C.strcpy(&v18[0], a3)
	v15 := unsafe.Add(unsafe.Pointer(&v18[0]), uintptr(C.strlen(&v18[0])))
	*(*uint32)(v15) = *memmap.PtrUint32(0x587000, 197580)
	*(*uint32)(unsafe.Add(v15, 4)) = *memmap.PtrUint32(0x587000, 197584)
	*(*uint32)(unsafe.Add(v15, 8)) = *memmap.PtrUint32(0x587000, 197588)
	*(*uint8)(unsafe.Add(v15, 12)) = *memmap.PtrUint8(0x587000, 197592)
	C.sub_502A50(&v18[0])
	C.sub_502AB0(&v18[0])
	res := C.sub_502B10()
	C.dword_5d4594_3835312 = 0
	*memmap.PtrUint32(0x973F18, 35880) = 0
	*memmap.PtrUint32(0x5D4594, 1599580) = 0
	return res
}

//export nox_xxx_mapGenStart_4D4320
func nox_xxx_mapGenStart_4D4320() C.int {
	v0 := 100
	C.nox_xxx_mapSwitchLevel_4D12E0(1)
	C.nox_xxx_setGameFlags_40A4D0(0x400000)
	*memmap.PtrUint32(0x5D4594, 1550924) = uint32(uintptr(unsafe.Pointer(C.nox_get_and_zero_server_objects_4DA3C0())))
	C.memset(memmap.PtrOff(0x973F18, 2408), 0, 0x5B8)
	for {
		v1 := nox_xxx_mapGenStep_4D44E0()
		if v1 == 1 {
			break
		}
		if v1 != 0 {
			v0--
			if v0 != 0 {
				continue
			}
		}
		return 0
	}
	var pathName [1024]C.char
	var fileName [1024]C.char
	var existingFileName [1024]C.char
	fmt1, free1 := alloc.CString("%s\\nc.obj")
	g308_sprintf_1(&fileName[0], (*C.char)(unsafe.Pointer(fmt1)), C.nox_fs_root())
	free1()
	fmt2, free2 := alloc.CString("%s\\blend.obj")
	g308_sprintf_1(&existingFileName[0], (*C.char)(unsafe.Pointer(fmt2)), C.nox_fs_root())
	free2()
	if C.nox_fs_access(&fileName[0], 0) != -1 {
		if !bool(C.nox_fs_remove(&fileName[0])) {
			return 0
		}
	}
	if C.nox_fs_access(&existingFileName[0], 0) != -1 {
		if !bool(C.nox_fs_move(&existingFileName[0], &fileName[0])) {
			return 0
		}
	}
	for i := C.nox_server_getFirstObject_4DA790(); i != nil; i = C.nox_server_getNextObject_4DA7A0(i) {
		*(*uint32)(unsafe.Add(unsafe.Pointer(i), 44)) = 0
	}
	C.nox_xxx_mapGenMakeInfo_4D5DB0(memmap.PtrOff(0x973F18, 2408))
	fmt3, free3 := alloc.CString("%s\\Maps\\$%s")
	g308_sprintf_2(&pathName[0], (*C.char)(unsafe.Pointer(fmt3)), C.nox_fs_root(), C.nox_xxx_getRandMapName_4D4310())
	free3()
	C.nox_fs_mkdir(&pathName[0])
	fmt4, free4 := alloc.CString("%s\\Maps\\$%s\\$%s.map")
	g308_sprintf_3(&pathName[0], (*C.char)(unsafe.Pointer(fmt4)), C.nox_fs_root(), C.nox_xxx_getRandMapName_4D4310(), C.nox_xxx_getRandMapName_4D4310())
	free4()
	if C.nox_xxx_mapSaveMap_51E010(&pathName[0], 1) == 0 {
		return 0
	}
	C.nox_xxx_mapSwitchLevel_4D12E0(1)
	C.nox_set_server_objects_4DA3E0((*C.nox_object_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1550924)))))
	*memmap.PtrUint32(0x5D4594, 1550924) = 0
	C.nox_common_gameFlags_unset_40A540(0x400000)
	return 1
}

//export nox_xxx_mapGenStep_4D44E0
func nox_xxx_mapGenStep_4D44E0() C.int {
	C.dword_5d4594_1550916 = 0
	sTheme, freeTheme := alloc.CString("theme")
	C.sub_57C490_2((*C.char)(unsafe.Pointer(sTheme)))
	freeTheme()
	C.sub_526C40(0)
	C.sub_51D100(0)
	if C.nox_xxx_mapGenReadTheme_51E260((*C.int)(memmap.PtrOff(0x5D4594, 1549796)), C.int(uintptr(memmap.PtrOff(0x587000, 197860)))) == 0 {
		return 0
	}
	*memmap.PtrUint32(0x5D4594, 1549864) = uint32(int64(float64(*memmap.PtrFloat32(0x5D4594, 1549860)) * 0.030743772))
	C.nox_xxx_mapGenSetRngSeed_526AB0(C.uint(*memmap.PtrUint32(0x5D4594, 1549872)))
	C.sub_526950()
	if C.nox_xxx_mapgenAllocBuffer_5213E0() == 0 {
		return 0
	}
	if C.sub_520EA0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796)))) == 0 {
		return 0
	}
	C.nox_xxx_mapGenMkSmallRoom_4D4F40((*C.uint32_t)(memmap.PtrOff(0x5D4594, 1549796)))
	v2 := C.int(2)
	if C.nox_xxx_mapGen_InPrefab1_525D20(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796)))) != 0 {
		C.sub_4D52F0()
		if C.nox_xxx_mapGen_InPrefab2_5266F0(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796)))) != 0 {
			if C.nox_xxx_mapGenPlacePrefabs_526830(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796)))) == 0 {
				v2 = 0
				goto cleanup
			}
			rPtr := (*C.nox_mapgen_room_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1550916)))
			C.sub_5259F0(rPtr, nil, 0.0)
			C.sub_525AF0(rPtr)
			if *memmap.PtrUint32(0x5D4594, 1549980) != 0 {
				v3 := int32(int64(float64(*memmap.PtrFloat32(0x5D4594, 1549860)) * 0.030743772))
				v4 := C.nox_xxx_mapGenMakeRoomStruct_521940(C.int(2*v3+1), C.int(2*v3+1))
				v5 := C.float(float64(-v3) * 32.526913)
				var a2 C.float2
				a2.field_0 = v5
				a2.field_4 = v5
				C.nox_xxx_mapGenSetRoomPos_521880(v4, &a2)
				for i := C.nox_xxx_mapGenGetTopRoom_521710(); i != nil; i = C.sub_521720(i) {
					C.sub_521BC0(v4, &i.pos, i.size.field_0, i.size.field_4)
				}
				C.sub_524070(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), v4)
				C.nox_xxx_gen_524E00(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), v4)
				C.nox_xxx_mapgen_522340(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), v4)
				C.sub_521A10(v4)
			}
			if C.nox_xxx_mapGenMakeRooms_524310(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796)))) != 0 {
				for j := C.nox_xxx_mapGenGetTopRoom_521710(); j != nil; j = C.sub_521720(j) {
					if C.nox_xxx_mapGenCheckRoomType_5238F0(j) != 0 {
						C.nox_xxx_mapGenSetFlags_5235F0(C.char(int8(156 - 256)))
						C.nox_xxx_gen_524E00(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), j)
					}
				}
				for k := C.nox_xxx_mapGenGetTopRoom_521710(); k != nil; k = C.sub_521720(k) {
					if C.nox_xxx_mapGenCheckRoomType_5238F0(k) == 0 {
						C.nox_xxx_mapGenSetFlags_5235F0(C.char(int8(156 - 256)))
						C.nox_xxx_gen_524E00(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))), k)
					}
				}
				C.sub_522D30(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))))
				C.nox_xxx_mapgen_Doors_4D4790()
				C.nox_xxx_mapGenTryNextRoom_522F40((*C.uint32_t)(memmap.PtrOff(0x5D4594, 1549796)))
				C.nox_xxx_mapGenGetTopRoom_521710()
				C.nox_xxx_mapGenFinishPopulate_5228B0_mapgen_populate(C.int(uintptr(memmap.PtrOff(0x5D4594, 1549796))))
				v2 = 1
			}
		}
	}
cleanup:
	C.nox_xxx_mapGenFreeTopRoom_521A40()
	C.nox_xxx_mapgenFreeBuffer_521400()
	C.sub_520F80()
	C.sub_520D50((*C.uint32_t)(memmap.PtrOff(0x5D4594, 1549796)))
	return v2
}

func g308_sprintf_Ss(dst *C.char, a *C.wchar2_t, b *C.char) {
	noxSprintfG(unsafe.Pointer(dst), "%S%s", a, b)
}

func g308_swprintf_S(dst *C.wchar2_t, s *C.char) {
	noxSwprintfG(unsafe.Pointer(dst), "%S", s)
}

func g308_sprintf_1(dst *C.char, fmt *C.char, a *C.char) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a)
}

func g308_sprintf_2(dst *C.char, fmt *C.char, a *C.char, b *C.char) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a, b)
}

func g308_sprintf_3(dst *C.char, fmt *C.char, a *C.char, b *C.char, c *C.char) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a, b, c)
}
