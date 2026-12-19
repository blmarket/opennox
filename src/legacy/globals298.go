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
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME4.h"
#include "client__draw__plasma.h"
#include "client__drawable__drawable.h"
#include "client__gui__servopts__advserv.h"
#include "client__gui__servopts__objlst.h"
#include "client__gui__servopts__spelllst.h"
#include "client__video__draw_common.h"
#include "common__strman.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_587000_180476;
extern uint32_t dword_587000_180480;
extern uint32_t dword_587000_183456;
extern uint32_t dword_587000_183460;
extern uint32_t dword_5d4594_1313880;
extern uint32_t dword_5d4594_1316408;
extern uint32_t dword_5d4594_1316412;
extern uint32_t dword_5d4594_1316704;
extern uint32_t dword_5d4594_1316708;
extern uint32_t dword_5d4594_1316712;
extern uint32_t dword_5d4594_1316972;
extern uint32_t dword_5d4594_1319056;
extern uint32_t dword_5d4594_1319060;
extern uint32_t dword_5d4594_1319232;
extern uint32_t dword_5d4594_1319236;
extern uint32_t dword_5d4594_1319248;
extern uint32_t dword_5d4594_1319260;
extern uint32_t dword_5d4594_1319264;
extern uint32_t dword_5d4594_1319268;
extern uint32_t nox_color_black_2650656;
extern void* nox_gui_itemAmount_item_1319256;
extern void* nox_gui_itemAmount_dialog_1319228;

static void c298_call_4BEDE0_4BA8B0(int2* a1, int2* a2, int2* a3, int2* a4, int a5, float a6, int a8) {
	sub_4BEDE0(a1, a2, a3, a4, a5, a6, (int)(uintptr_t)sub_4BA8B0, a8);
}
static void c298_call_curve_cb(int fn, int2* p0, int2* p1, int arg) {
	((void (*)(int2*, int2*, int))(uintptr_t)fn)(p0, p1, arg);
}
static uint32_t c298_new_wnd_advanced() {
	return (uint32_t)(uintptr_t)nox_new_window_from_file("advanced.wnd", nox_xxx_windowAdvancedServProc_4BDDB0);
}
static void c298_set_wndproc_4BDDA0(uint32_t w) {
	nox_xxx_wndSetWindowProc_46B300((nox_window*)(uintptr_t)w, sub_4BDDA0);
}
static uint32_t c298_new_wnd_4BE330(const char* name) {
	return (uint32_t)(uintptr_t)nox_new_window_from_file(name, sub_4BE330);
}
static void c298_set_wndproc_4BE320(uint32_t w) {
	nox_xxx_wndSetWindowProc_46B300((nox_window*)(uintptr_t)w, sub_4BE320);
}
static void c298_set_proc_4BE330(void* w) {
	nox_xxx_wndSetProc_46B2C0((nox_window*)w, sub_4BE330);
}
static uint32_t c298_new_wnd_SKey() {
	return (uint32_t)(uintptr_t)nox_new_window_from_file("SKey.wnd", sub_4BFCD0);
}
static int c298_call94(void* win, int msg, int a3, int a4) {
	return nox_window_call_field_94_fnc((nox_window*)win, msg, a3, a4, "globals298.go", 0);
}
static void c298_call_item_cb(uint32_t fn, int2* p, uint32_t a2, uint32_t a3, uint32_t a4, uint32_t a5) {
	((void (*)(int2*, uint32_t, uint32_t, uint32_t, uint32_t))(uintptr_t)fn)(p, a2, a3, a4, a5);
}
*/
import "C"
import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type streamNode298 struct {
	_       [12]byte
	Field3  uint32         // 12
	Field4  uint32         // 16
	Field5  uint32         // 20
	Field6  [5]uint32      // 24..40
	Field11 unsafe.Pointer // 44
	_       uint32         // 48
	Field13 unsafe.Pointer // 52
	Field14 uint32         // 56
}

type streamBuf298 struct {
	_    [24]byte
	Data [1]byte // 24
}

//export sub_4BA670
func sub_4BA670(a1, a2, a3, a4, a5 C.int) {
	v5 := int32(a5)
	v6 := int32(a4) - int32(a2)
	v7 := v5 - int32(a3)
	v8 := int32(C.sub_48C6B0(C.int(v6), C.int(v7)))
	C.dword_5d4594_1316408 = C.uint32_t(v8/40 + 1)
	if v8/40+2 >= 30 {
		C.dword_5d4594_1316408 = 28
	}
	var a1a, a2a, a3a, a4a C.int2
	a1a.field_0 = a2
	v9 := float64(memmap.Float32(0x587000, uintptr(194136+8*int32(a1))))
	v10 := float64(memmap.Float32(0x587000, uintptr(194140+8*int32(a1))))
	v11 := float64(v6)
	v12 := float64(v7)
	a1a.field_4 = a3
	a2a.field_0 = a4
	a2a.field_4 = C.int(v5)
	f1313880 := float32(v12)
	C.dword_5d4594_1313880 = C.uint32_t(math.Float32bits(f1313880))
	v26 := float32(math.Sqrt(v12*float64(f1313880)+v11*v11) + 0.0099999998)
	*memmap.PtrFloat32(0x5D4594, 1313876) = float32(v11 / float64(v26))
	v13 := float64(f1313880) / float64(v26)
	C.dword_5d4594_1313880 = C.uint32_t(math.Float32bits(float32(v13)))
	v14 := v13*v10 + float64(memmap.Float32(0x5D4594, 1313876))*v9
	if v14 < 0.0 {
		v14 *= 0.2
	}
	v15 := (1.0 - v14) * float64(v8) * 2.3
	*memmap.PtrFloat32(0x5D4594, 1313868) = float32(v9 * v15)
	*memmap.PtrFloat32(0x5D4594, 1313872) = float32(v10 * v15)
	a3a.field_0 = C.int(int32(memmap.Float32(0x5D4594, 1313868)))
	a3a.field_4 = C.int(int32(memmap.Float32(0x5D4594, 1313872)))
	a4a.field_0 = C.int(v6)
	a4a.field_4 = C.int(v7)
	var idx C.int
	for idx = 0; idx < 3; idx++ {
		v17 := int32(idx)
		if v17 != 0 {
			p := memmap.PtrFloat32(0x5D4594, uintptr(1313856+4*v17))
			*p = float32(float64(*p) + 0.25)
		} else {
			p := memmap.PtrFloat32(0x5D4594, 1313856)
			*p = float32(float64(*p) + 0.2)
		}
		v18 := int32(C.dword_5d4594_1316408)
		if float64(memmap.Float32(0x5D4594, uintptr(1313856+4*v17))) >= 1.0 {
			v19 := v18 + 1
			if v19 > 0 {
				off := uintptr(1313872 + 28*(v19+30*v17))
				for v19 > 0 {
					pair := memmap.PtrT[[2][7]uint32](0x5D4594, off-8)
					copy(pair[1][:5], pair[0][:5])
					off -= 28
					v19--
				}
			}
			*memmap.PtrUint32(0x5D4594, uintptr(1313856+4*v17)) = 0
			*memmap.PtrUint32(0x5D4594, uintptr(1313908+840*v17)) = 0
		}
		v21 := memmap.Float32(0x5D4594, uintptr(1313856+4*v17))
		C.dword_5d4594_1316412 = 0
		C.c298_call_4BEDE0_4BA8B0(&a1a, &a2a, &a3a, &a4a, C.int(v18), C.float(v21), C.int(uintptr(unsafe.Pointer(&idx))))
	}
}

//export sub_4BD470
func sub_4BD470(a1 *C.nox_audio_sample_cache_t, a2 C.int) *C.uint32_t {
	v3 := C.sub_4BD420(a1, a2)
	if v3 != nil {
		C.nox_common_list_remove_425920(unsafe.Pointer(v3))
		C.sub_425900((*C.uint32_t)(unsafe.Pointer(&a1.list[0])), v3)
		return v3
	}
	if C.sub_486B60(C.int(uintptr(unsafe.Pointer(a1.field_0))), a2) == 0 {
		return nil
	}
	v5 := C.sub_4BD2E0((**C.uint32_t)(unsafe.Pointer(a1.field_8)))
	if v5 == nil {
		C.sub_4BD600(a1)
		v5 = C.sub_4BD2E0((**C.uint32_t)(unsafe.Pointer(a1.field_8)))
		if v5 == nil {
			C.sub_486E00(C.int(uintptr(unsafe.Pointer(a1.field_0))))
			return nil
		}
	}
	p5 := unsafe.Pointer(v5)
	n5 := (*streamNode298)(p5)
	n5.Field4 = uint32(a2)
	n5.Field13 = unsafe.Pointer(a1)
	C.sub_425770(p5)
	n5.Field3 = 0
	C.sub_487C30((*C.uint32_t)(unsafe.Pointer(&n5.Field6[0])))
	n5.Field11 = unsafe.Pointer(&n5.Field14)
	v6 := (*[72]int32)(unsafe.Pointer(a1.field_0))[71]
	v10 := v6
	if v6 == 0 {
		C.sub_486AA0((*C.uint32_t)(unsafe.Pointer(a1.field_0)), C.int(n5.Field4), (*C.uint32_t)(unsafe.Pointer(&n5.Field14)))
		C.sub_425900((*C.uint32_t)(unsafe.Pointer(&a1.list[0])), v5)
		n5.Field5 = 1
		C.sub_486E00(C.int(uintptr(unsafe.Pointer(a1.field_0))))
		return v5
	}
	for {
		v7 := int32(a1.field_24)
		if v7 > v6 {
			v7 = v6
		}
		v8 := unsafe.Pointer(C.sub_4BD2E0((**C.uint32_t)(unsafe.Pointer(a1.field_4))))
		if v8 == nil {
			found := false
			for C.sub_4BD600(a1) != 0 {
				v8 = unsafe.Pointer(C.sub_4BD2E0((**C.uint32_t)(unsafe.Pointer(a1.field_4))))
				if v8 != nil {
					found = true
					break
				}
			}
			if !found {
				C.sub_4BD690(C.int(uintptr(p5)))
				return nil
			}
		}
		b8 := (*streamBuf298)(v8)
		C.sub_487D30((*C.uint32_t)(v8), C.int(uintptr(unsafe.Pointer(&b8.Data[0]))), C.int(v7))
		C.sub_487C50(C.int(uintptr(unsafe.Pointer(&n5.Field6[0]))), (*C.uint32_t)(v8))
		v9 := int32(C.sub_486DB0(C.int(uintptr(unsafe.Pointer(a1.field_0))), (*C.char)(unsafe.Pointer(&b8.Data[0])), C.int(v7)))
		if v9 != v7 {
			C.sub_4BD690(C.int(uintptr(p5)))
			return nil
		}
		v10 -= v9
		if v10 == 0 {
			C.sub_486AA0((*C.uint32_t)(unsafe.Pointer(a1.field_0)), C.int(n5.Field4), (*C.uint32_t)(unsafe.Pointer(&n5.Field14)))
			C.sub_425900((*C.uint32_t)(unsafe.Pointer(&a1.list[0])), v5)
			n5.Field5 = 1
			C.sub_486E00(C.int(uintptr(unsafe.Pointer(a1.field_0))))
			return v5
		}
		v6 = v10
	}
}

//export nox_xxx_loadAdvancedWnd_4BDC10
func nox_xxx_loadAdvancedWnd_4BDC10(a1 *C.int) C.int {
	C.dword_5d4594_1316708 = C.uint32_t(C.c298_new_wnd_advanced())
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1316708)))
	C.sub_46B120(w, nil)
	C.sub_46C690(w)
	C.nox_xxx_wndShowModalMB_46A8C0(w)
	C.c298_set_wndproc_4BDDA0(C.dword_5d4594_1316708)
	C.nox_xxx_windowFocus_46B500(w)
	return sub_4BDC70(a1)
}

//export sub_4BDC70
func sub_4BDC70(a1 *C.int) C.int {
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1316708)))
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		v1 := unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 10167))
		(*[10]uint32)(v1)[9] = (*[10]uint32)(v1)[9] | 4
		C.dword_5d4594_1316704 = 0
	} else {
		v2 := unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 10164))
		(*[10]uint32)(v2)[9] = (*[10]uint32)(v2)[9] | 4
		v3 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10167)
		C.nox_xxx_wnd_46ABB0(v3, 0)
		C.dword_5d4594_1316704 = 1
	}
	s2 := (*server.Settings2)(unsafe.Pointer(a1))
	C.sub_453F70(unsafe.Pointer(&s2.Field24))
	C.sub_4535E0((*C.int)(unsafe.Pointer(&s2.Field44[0])))
	C.sub_4535F0(C.int(s2.Field48))
	return sub_4BDD10()
}

//export sub_4BDD10
func sub_4BDD10() C.int {
	switch C.dword_5d4594_1316704 {
	case 0:
		v2 := C.sub_4165B0()
		C.dword_5d4594_1316712 = C.uint32_t(C.sub_4CEBA0(C.int(C.dword_5d4594_1316708), v2))
	case 1:
		C.dword_5d4594_1316712 = C.uint32_t(C.nox_xxx_guiSpelllistLoad_453850(C.int(C.dword_5d4594_1316708)))
	case 2:
		C.dword_5d4594_1316712 = C.uint32_t(C.nox_xxx_guiObjlistLoad_4530C0(C.int(C.dword_5d4594_1316708), 0x1000000))
	case 3:
		C.dword_5d4594_1316712 = C.uint32_t(C.nox_xxx_guiObjlistLoad_4530C0(C.int(C.dword_5d4594_1316708), 0x2000000))
	}
	return C.nox_xxx_windowFocus_46B500((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1316712))))
}

//export nox_xxx_windowAdvancedServProc_4BDDB0
func nox_xxx_windowAdvancedServProc_4BDDB0(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 == 23 || a2 != 16391 {
		return 1
	}
	v3 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
	C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch v3 {
	case 10148:
		v5 := (*server.Settings2)(unsafe.Pointer(C.sub_4165B0()))
		C.memcpy(unsafe.Pointer(&v5.Field24), unsafe.Pointer(C.sub_453F90()), 0x14)
		*(*uint32)(unsafe.Pointer(&v5.Field44[0])) = *(*uint32)(unsafe.Pointer(C.sub_453600()))
		v5.Field48 = uint32(C.sub_453610())
		C.sub_4BDF30()
		return 1
	case 10164, 10165, 10166, 10167:
		if C.dword_5d4594_1316712 != 0 {
			C.nox_xxx_windowDestroyMB_46C4E0((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1316712))))
			C.dword_5d4594_1316712 = 0
		}
		switch v3 {
		case 10164:
			C.dword_5d4594_1316704 = 1
		case 10165:
			C.dword_5d4594_1316704 = 2
		case 10166:
			C.dword_5d4594_1316704 = 3
		case 10167:
			C.dword_5d4594_1316704 = 0
		}
		sub_4BDD10()
		return 1
	default:
		return 1
	}
}

//export sub_4BDFD0
func sub_4BDFD0() C.int {
	v2 := C.int(uintptr(unsafe.Pointer(C.sub_416640())))
	v1 := int32(C.nox_strman_get_lang_code())
	if C.nox_xxx_guiFontHeightMB_43F320(nil) > 10 {
		v1 = 2
	}
	namePtr := (*C.char)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, uintptr(180048+4*v1))))
	v3 := C.c298_new_wnd_4BE330(namePtr)
	C.dword_5d4594_1316972 = v3
	w := (*C.nox_window)(u32Ptr(uint32(v3)))
	C.sub_46B120(w, nil)
	C.sub_46C690(w)
	C.nox_xxx_wndShowModalMB_46A8C0(w)
	C.nox_xxx_windowFocus_46B500(w)
	C.c298_set_wndproc_4BE320(v3)
	v4 := C.nox_xxx_wndGetChildByID_46B0C0(nil, 10100)
	var v9, v10 C.uint
	C.nox_gui_getWindowOffs_46AA20(v4, &v10, &v9)
	C.nox_window_setPos_46A9B0(w, C.int(v10)+15, C.int(v9)+80)
	v6 := C.nox_xxx_wndGetChildByID_46B0C0(w, 2104)
	C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(v6))), C.int(uintptr(unsafe.Pointer(w))))
	C.c298_set_proc_4BE330(unsafe.Pointer(v6))
	return sub_4BE120(v2)
}

//export sub_4BE120
func sub_4BE120(a1 C.int) C.int {
	p1 := intPtr(a1)
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1316972)))
	v1 := unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 2102))
	if binary.LittleEndian.Uint32((*[62]byte)(p1)[58:]) != 0 {
		(*[10]uint32)(v1)[9] = (*[10]uint32)(v1)[9] | 4
	} else {
		(*[10]uint32)(v1)[9] = (*[10]uint32)(v1)[9] & 0xFFFFFFFB
	}
	v4 := unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 2103))
	if binary.LittleEndian.Uint32((*[66]byte)(p1)[62:]) != 0 {
		(*[10]uint32)(v4)[9] = (*[10]uint32)(v4)[9] | 4
	} else {
		(*[10]uint32)(v4)[9] = (*[10]uint32)(v4)[9] & 0xFFFFFFFB
	}
	v7 := C.nox_xxx_wndGetChildByID_46B0C0(w, 2110)
	var v16 [16]C.wchar2_t
	c298_swprintf_d(&v16[0], C.int(binary.LittleEndian.Uint32((*[74]byte)(p1)[70:])))
	C.c298_call94(unsafe.Pointer(v7), 16414, C.int(uintptr(unsafe.Pointer(&v16[0]))), -1)
	switch binary.LittleEndian.Uint32((*[70]byte)(p1)[66:]) {
	case 0:
		C.nox_xxx_wnd_46ABB0(C.nox_xxx_wndGetChildByID_46B0C0(w, 2110), 0)
		v10 := unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 2106))
		(*[10]uint32)(v10)[9] = (*[10]uint32)(v10)[9] | 4
	case 1:
		C.nox_xxx_wnd_46ABB0(C.nox_xxx_wndGetChildByID_46B0C0(w, 2110), 0)
		v10 := unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 2107))
		(*[10]uint32)(v10)[9] = (*[10]uint32)(v10)[9] | 4
	case 2:
		C.nox_xxx_wnd_46ABB0(C.nox_xxx_wndGetChildByID_46B0C0(w, 2110), 0)
		v10 := unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 2108))
		(*[10]uint32)(v10)[9] = (*[10]uint32)(v10)[9] | 4
	case 3:
		C.nox_xxx_wnd_46ABB0(C.nox_xxx_wndGetChildByID_46B0C0(w, 2110), 1)
		v10 := unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w, 2109))
		(*[10]uint32)(v10)[9] = (*[10]uint32)(v10)[9] | 4
	}
	return 0
}

//export sub_4BE330
func sub_4BE330(a1 C.int, a2 C.uint, a3 *C.int, a4 C.int) C.int {
	if a2 > 0x4007 {
		if a2 == 16393 {
			C.sub_4BE2C0(a4)
			C.nox_xxx_gameSetAudioFadeoutMb_501AC0(a4)
		} else if a2 == 16415 {
			v20 := unsafe.Pointer(C.sub_416640())
			v21 := (*C.wchar2_t)(intPtr(C.c298_call94(unsafe.Pointer(a3), 16413, 0, 0)))
			if v21 != nil && *v21 != 0 {
				v22 := int32(C.nox_wcstol(v21, nil, 10))
				if v22 < 0 {
					v22 = 0
				}
				if C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3))) == 2110 {
					binary.LittleEndian.PutUint32((*[74]byte)(v20)[70:], uint32(v22))
					return 1
				}
			}
		}
		return 1
	}
	if a2 != 16391 {
		if a2 == 16387 {
			w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1316972)))
			v4 := C.nox_xxx_wndGetChildByID_46B0C0(w, a4)
			v5 := unsafe.Pointer(C.sub_416640())
			if v4 == nil {
				return 0
			}
			if uint16(uintptr(unsafe.Pointer(a3))) == 1 {
				return 0
			}
			v7 := (*C.wchar2_t)(intPtr(C.c298_call94(unsafe.Pointer(v4), 16413, 0, 0)))
			if v7 != nil && *v7 != 0 {
				v8 := int32(C.nox_wcstol(v7, nil, 10))
				if v8 < 0 {
					v8 = 0
				}
				if a4 == 2110 {
					binary.LittleEndian.PutUint32((*[74]byte)(v5)[70:], uint32(v8))
					return 1
				}
			}
		}
		return 1
	}
	v9 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
	C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	w := (*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1316972)))
	switch v9 {
	case 2102:
		v10 := unsafe.Pointer(C.sub_416640())
		binary.LittleEndian.PutUint32((*[62]byte)(v10)[58:], binary.LittleEndian.Uint32((*[62]byte)(v10)[58:])^1)
	case 2103:
		v11 := unsafe.Pointer(C.sub_416640())
		binary.LittleEndian.PutUint32((*[66]byte)(v11)[62:], binary.LittleEndian.Uint32((*[66]byte)(v11)[62:])^1)
	case 2106, 2107, 2108, 2109:
		v12 := unsafe.Pointer(C.sub_416640())
		v13 := C.nox_xxx_wndGetChildByID_46B0C0(w, 2110)
		en := C.int(0)
		if v9 == 2109 {
			en = 1
		}
		C.nox_xxx_wnd_46ABB0(v13, en)
		binary.LittleEndian.PutUint32((*[70]byte)(v12)[66:], uint32(v9-2106))
		C.sub_40A6A0(1)
	case 2130:
		C.sub_4BE610()
	}
	return 1
}

//export sub_4BEAD0
func sub_4BEAD0(a1, a2, a3, a4 *C.int2, a5, a6 C.int) {
	v36 := int32(a1.field_0)
	v41 := int32(a1.field_4)
	v34 := int32(a4.field_0)
	v44 := int32(a4.field_4)
	v7 := 1.0 / float64(a5)
	v35 := int32(a2.field_0)
	v39 := int32(a2.field_4)
	v42 := int32(a3.field_0)
	v38 := int32(a3.field_4)

	var v40i [8]int32
	v13 := v36
	for v45 := 0; v45 < 4; v45++ {
		off := uintptr(9876 + v45*16)
		m0 := memmap.Int32(0x581450, off-4)
		m1 := memmap.Int32(0x581450, off)
		m2 := memmap.Int32(0x581450, off+4)
		m3 := memmap.Int32(0x581450, off+8)
		v40i[v45+4] = v36*m0 + v35*m1 + v42*m2 + v34*m3
		v40i[v45] = v41*m0 + v39*m1 + v38*m2 + v44*m3
	}
	*memmap.PtrFloat32(0x587000, 180484) = float32(v7)
	f180480 := float32(v7 * v7)
	f180476 := float32(v7 * v7 * v7)
	C.dword_587000_180480 = C.uint32_t(math.Float32bits(f180480))
	C.dword_587000_180476 = C.uint32_t(math.Float32bits(f180476))
	*memmap.PtrFloat32(0x587000, 180496) = f180480 + f180480
	v18 := float64(f180476) * 6.0
	*memmap.PtrFloat32(0x587000, 180492) = float32(v18)
	*memmap.PtrFloat32(0x587000, 180508) = float32(v18)

	v19 := float64(v40i[7])
	v20 := float64(v40i[6])
	v21 := float64(v40i[5])
	v22 := float64(v40i[4])
	v23 := float64(v40i[3])
	v24 := float64(v40i[2])
	v43 := float32(v40i[1])
	v46 := float32(v40i[0])
	var v40f [8]float32
	for v17 := 0; v17 < 4; v17++ {
		off := uintptr(180468 + v17*16)
		c0 := float64(memmap.Float32(0x587000, off-8))
		c1 := float64(memmap.Float32(0x587000, off-4))
		c2 := float64(memmap.Float32(0x587000, off))
		c3 := float64(memmap.Float32(0x587000, off+4))
		v40f[v17] = float32(v22*c0 + v21*c1 + v20*c2 + v19*c3)
		v40f[v17+4] = float32(float64(v46)*c0 + float64(v43)*c1 + v24*c2 + v23*c3)
	}
	if a5 > 0 {
		for v47 := int32(a5); v47 > 0; v47-- {
			v40f[0] += v40f[1]
			v40f[1] += v40f[2]
			v40f[2] += v40f[3]
			v40f[4] += v40f[5]
			v40f[5] += v40f[6]
			v40f[6] += v40f[7]
			v27 := int32(v40f[0])
			v28 := int32(v40f[4])
			C.nox_client_drawAddPoint_49F500(C.int(v13), C.int(v41))
			C.nox_client_drawAddPoint_49F500(C.int(v27), C.int(v28))
			C.nox_client_drawSetColor_434460(C.int(memmap.Int32(0x5D4594, 1316980)))
			C.nox_client_drawLineFromPoints_49E4B0()
			if a6 != 0 {
				for v48 := 0; v48 < 2; v48++ {
					i := v13 - v28
					v30 := int32(-1)
					if v48 != 0 {
						v30 = 1
					}
					v31 := i
					if i < 0 {
						v31 = v28 - v13
						i = v28 - v13
					}
					if v31 <= i {
						C.nox_client_drawAddPoint_49F500(C.int(v30+v27), C.int(v28))
						C.nox_client_drawAddPoint_49F500(C.int(v13+v30), C.int(v41))
					} else {
						C.nox_client_drawAddPoint_49F500(C.int(v27), C.int(v30+v28))
						C.nox_client_drawAddPoint_49F500(C.int(v13), C.int(v41+v30))
					}
					C.nox_client_drawLineFromPoints_49E4B0()
				}
			}
			if memmap.Uint32(0x5D4594, 1316988) != 0 {
				C.nox_client_drawAddPoint_49F500(C.int(v13), C.int(v41))
				C.nox_client_drawAddPoint_49F500(C.int(v27), C.int(v28))
				C.nox_draw_set54RGB32_434040(C.int(memmap.Int32(0x5D4594, 1316984)))
				C.sub_434080(C.int(memmap.Int32(0x5D4594, 1316992)))
				C.sub_49E4F0(C.int(memmap.Uint8(0x5D4594, 1316996)))
			}
			v13 = v27
			v41 = v28
		}
	}
}

//export sub_4BEDE0
func sub_4BEDE0(a1, a2, a3, a4 *C.int2, a5 C.int, a6 C.float, a7 C.int, a8 C.int) {
	v25 := int32(a1.field_0)
	v33 := int32(a1.field_4)
	v27 := int32(a2.field_0)
	v31 := int32(a2.field_4)
	v23 := int32(a3.field_0)
	v29 := int32(a3.field_4)
	v40 := int32(a4.field_0)
	v42 := int32(a4.field_4)
	v9 := 1.0 / float64(a5)

	var v35 [5]C.int2
	v35[2].field_0 = C.int(v25)
	v35[2].field_4 = C.int(v33)

	var cx [4]int32
	var cy [4]int32
	for i := 0; i < 4; i++ {
		off := uintptr(9876 + i*16)
		m0 := memmap.Int32(0x581450, off-4)
		m1 := memmap.Int32(0x581450, off)
		m2 := memmap.Int32(0x581450, off+4)
		m3 := memmap.Int32(0x581450, off+8)
		cx[i] = v27*m1 + v25*m0 + v23*m2 + v40*m3
		cy[i] = v33*m0 + v31*m1 + v29*m2 + v42*m3
	}
	if a5 > 0 {
		v16 := v9 * float64(a6)
		v41 := float32(v16 + v9)
		v45 := float32(cx[0])
		v43 := float32(cx[1])
		v34 := float32(cx[2])
		v32 := float32(cx[3])
		v28 := float32(cy[0])
		v30 := float32(cy[1])
		v26 := float32(cy[2])
		v24 := float32(cy[3])
		v21 := float32(0.0)
		for v15 := int32(a5); v15 > 0; v15-- {
			v17 := float64(v41) + float64(v21)
			v22 := float32(v17)
			if v17 > 1.0 {
				v22 = 1.0
			}
			v18 := float64(v22) * float64(v22)
			v44 := float32(v18)
			v37 := float32(v18 * float64(v22))
			v19 := v43*v44 + v45*v37 + v34*v22 + v32
			v35[0].field_0 = C.int(int32(v19))
			v20 := v30*v44 + v28*v37 + v26*v22 + v24
			v35[0].field_4 = C.int(int32(v20))
			v39 := float32(v16)
			v21 = v22 - v39
			C.c298_call_curve_cb(a7, &v35[2], &v35[0], a8)
			v35[2].field_0 = v35[0].field_0
			v35[2].field_4 = v35[0].field_4
		}
	}
}

//export sub_4BF7E0
func sub_4BF7E0(a1 *C.uint32_t) C.short {
	p1 := unsafe.Pointer(a1)
	v1 := (*[2]int32)(p1)[1] + 15
	v2 := *(*int32)(p1) + 11
	v13 := v1
	C.nox_client_drawSetColor_434460(C.int(C.nox_color_black_2650656))
	C.nox_client_drawRectFilledOpaque_49CE30(C.int(v2), C.int(v1), 200, 200)
	v3 := int32(memmap.Uint16(0x852978, 8))
	if memmap.Uint32(0x852978, 8) != 0 && C.dword_8531A0_2576 != 0 {
		v4 := u32Ptr(uint32(C.dword_8531A0_2576))
		C.nox_draw_setMaterial_4341D0(1, C.int((*[579]uint32)(v4)[574]))
		C.nox_draw_setMaterial_4341D0(2, C.int((*[579]uint32)(v4)[576]))
		C.nox_draw_setMaterial_4341D0(3, C.int((*[579]uint32)(v4)[578]))
		C.nox_draw_setMaterial_4341D0(4, C.int((*[579]uint32)(v4)[577]))
		C.nox_draw_setMaterial_4341D0(5, C.int((*[579]uint32)(v4)[575]))
		C.nox_draw_setMaterial_4341D0(6, C.int((*[579]uint32)(v4)[573]))
		cls := uintptr((*[2253]uint8)(v4)[2252])
		if (*[579]uint32)(v4)[573] == (*[579]uint32)(v4)[574] {
			C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x973A20, 24+4*cls))), C.int(v2), C.int(v1))
		} else {
			C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x973A20, 16+4*cls))), C.int(v2), C.int(v1))
		}
		v14 := memmap.PtrOff(0x973A20, 32+104*cls)
		for v5 := uint32(0); v5 < 26; v5++ {
			bit := uint32(1) << v5
			if *(*uint32)(v4)&bit != 0 && bit&0x3000000 == 0 {
				v6 := C.sub_415CD0(C.int(bit))
				C.sub_4BF9F0(C.int(bit), v6, C.int(v2), C.int(v13), C.int(uintptr(v14)), C.int(v5), 0)
			}
		}
		if *(*uint8)(v4)&2 != 0 {
			v7 := C.sub_415CD0(2)
			C.sub_4BF9F0(2, v7, C.int(v2), C.int(v13), C.int(uintptr(v14)), 0, 1)
		}
		for v8 := uint32(0); v8 < 26; v8++ {
			bit := uint32(1) << v8
			if *(*uint32)(v4)&bit != 0 && bit&0x3000000 != 0 {
				v9 := C.sub_415CD0(C.int(bit))
				C.sub_4BF9F0(C.int(bit), v9, C.int(v2), C.int(v13), C.int(uintptr(v14)), C.int(v8), 0)
			}
		}
		v15 := memmap.PtrOff(0x973A20, 256+108*cls)
		for v10 := uint32(0); v10 < 27; v10++ {
			v3 = (*[2]int32)(v4)[1]
			bit := uint32(1) << v10
			if uint32(v3)&bit != 0 {
				v11 := C.sub_415840(C.int(bit))
				v3 = int32(C.sub_4BF9F0(C.int(bit), v11, C.int(v2), C.int(v13), C.int(uintptr(v15)), C.int(v10), 0))
			}
		}
	}
	return C.short(v3)
}

//export sub_4BFB70
func sub_4BFB70(a1 C.int) {
	if C.dword_5d4594_1319056 == 0 && a1 == 1 {
		C.nox_xxx_clientPlaySoundSpecial_452D80(1022, 100)
	}
	C.dword_5d4594_1319056 = C.uint32_t(a1)
}

//export sub_4BFBB0
func sub_4BFBB0(a1 *C.uint32_t) {
	if C.dword_5d4594_1319056 != 0 {
		if C.dword_5d4594_1319056 == 1 && a1 == nil {
			C.sub_4BFC70()
			sub_4BFB70(0)
		}
	} else if uintptr(unsafe.Pointer(a1)) == 1 {
		C.sub_4BFBF0()
		sub_4BFB70(1)
	}
}

//export sub_4BFC90
func sub_4BFC90() C.int {
	res := C.c298_new_wnd_SKey()
	C.dword_5d4594_1319060 = res
	if res != 0 {
		sub_4BFB70(0)
		C.sub_4BFC70()
		return 1
	}
	return 0
}

//export sub_4BFCD0
func sub_4BFCD0(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 == 16391 {
		v3 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		if v3 == 10803 {
			C.sub_4BFC70()
		}
	}
	return 0
}

//export sub_4BFD10
func sub_4BFD10() {
	C.nox_xxx_windowDestroyMB_46C4E0((*C.nox_window)(u32Ptr(uint32(C.dword_5d4594_1319060))))
	C.dword_5d4594_1319060 = 0
	sub_4BFB70(0)
}

//export sub_4BFDD0
func sub_4BFDD0(a1 *C.uint32_t, a2 C.int, a3 C.uint) C.int {
	switch a2 {
	case 5, 9, 13:
		if !bool(C.nox_xxx_wndPointInWnd_46AAB0((*C.uint)(unsafe.Pointer(a1)), C.int(uint16(a3)), C.int(a3>>16))) {
			sub_4BFE40()
		}
		return 1
	case 6, 7, 10, 11, 14, 15:
		return 1
	default:
		return 0
	}
}

//export sub_4BFE40
func sub_4BFE40() C.int {
	if C.dword_5d4594_1319268 != 1 {
		return 0
	}
	v0 := (*C.wchar2_t)(unsafe.Pointer(C.sub_46AF00(u32Ptr(uint32(C.dword_5d4594_1319232)))))
	v1 := uint32(C.nox_wcstol(v0, nil, 10))
	if v1 > uint32(C.dword_5d4594_1319248) {
		v1 = uint32(C.dword_5d4594_1319248)
	}
	var v3, v4 C.uint
	C.nox_gui_getWindowOffs_46AA20((*C.nox_window)(C.nox_gui_itemAmount_dialog_1319228), &v3, &v4)
	var v5 C.int2
	v5.field_0 = C.int(v3) + C.int(C.dword_587000_183456)
	v5.field_4 = C.int(v4) + C.int(C.dword_587000_183460)
	if fn := memmap.Uint32(0x5D4594, 1319100); fn != 0 {
		C.c298_call_item_cb(
			C.uint32_t(fn), &v5,
			C.uint32_t(memmap.Uint32(0x5D4594, 1319244)),
			C.uint32_t(memmap.Uint32(0x5D4594, 1319240)),
			C.uint32_t(v1),
			C.uint32_t(memmap.Uint32(0x5D4594, 1319252)),
		)
	}
	C.sub_4BFD40()
	return 1
}

//export sub_4C01C0
func sub_4C01C0(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 != 16391 || C.dword_5d4594_1319268 != 1 {
		return 0
	}
	v3 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
	C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	w232 := u32Ptr(uint32(C.dword_5d4594_1319232))
	w236 := C.int(C.dword_5d4594_1319236)
	switch v3 {
	case 3602:
		v7 := (*C.wchar2_t)(unsafe.Pointer(C.sub_46AF00(w232)))
		v8 := uint32(C.nox_wcstol(v7, nil, 10)) + 1
		if v8 > uint32(C.dword_5d4594_1319248) {
			return 0
		}
		buf164 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319164))
		c298_swprintf_d(buf164, C.int(v8))
		C.sub_46AEE0(C.int(C.dword_5d4594_1319232), C.int(uintptr(unsafe.Pointer(buf164))))
		if C.dword_5d4594_1319264 == 0 {
			return 0
		}
		buf068 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319068))
		c298_swprintf_d(buf068, C.int(uint32(C.dword_5d4594_1319260)*v8))
		C.sub_46AEE0(w236, C.int(uintptr(unsafe.Pointer(buf068))))
		return 0
	case 3603:
		v9 := (*C.wchar2_t)(unsafe.Pointer(C.sub_46AF00(w232)))
		v10 := int32(C.nox_wcstol(v9, nil, 10))
		if v10 > 1 {
			buf164 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319164))
			c298_swprintf_d(buf164, C.int(v10-1))
			C.sub_46AEE0(C.int(C.dword_5d4594_1319232), C.int(uintptr(unsafe.Pointer(buf164))))
			if C.dword_5d4594_1319264 != 0 {
				buf068 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319068))
				c298_swprintf_d(buf068, C.int(int32(C.dword_5d4594_1319260)*(v10-1)))
				C.sub_46AEE0(w236, C.int(uintptr(unsafe.Pointer(buf068))))
			}
		}
		return 0
	case 3604, 3606:
		v5 := (*C.wchar2_t)(unsafe.Pointer(C.sub_46AF00(w232)))
		v6 := uint32(C.nox_wcstol(v5, nil, 10))
		if v6 > uint32(C.dword_5d4594_1319248) {
			v6 = uint32(C.dword_5d4594_1319248)
		}
		var v12, v13 C.uint
		C.nox_gui_getWindowOffs_46AA20((*C.nox_window)(C.nox_gui_itemAmount_dialog_1319228), &v12, &v13)
		var v14 C.int2
		v14.field_0 = C.int(v12) + C.int(C.dword_587000_183456)
		v14.field_4 = C.int(v13) + C.int(C.dword_587000_183460)
		if fn := memmap.Uint32(0x5D4594, 1319160); fn != 0 {
			C.c298_call_item_cb(
				C.uint32_t(fn), &v14,
				C.uint32_t(memmap.Uint32(0x5D4594, 1319244)),
				C.uint32_t(memmap.Uint32(0x5D4594, 1319240)),
				C.uint32_t(v6),
				C.uint32_t(memmap.Uint32(0x5D4594, 1319252)),
			)
		}
		C.sub_4BFD40()
		return 0
	case 3605:
		sub_4BFE40()
		return 0
	default:
		return 0
	}
}

//export nox_gui_itemAmountDialog_4C0430
func nox_gui_itemAmountDialog_4C0430(title *C.wchar2_t, x, y, a4, a5 C.int, a6 unsafe.Pointer, a7, a8 C.int, accept, cancel unsafe.Pointer) C.int {
	v10 := C.nox_xxx_wndGetChildByID_46B0C0((*C.nox_window)(C.nox_gui_itemAmount_dialog_1319228), 3606)
	C.sub_46AEE0(C.int(uintptr(unsafe.Pointer(v10))), C.int(uintptr(unsafe.Pointer(title))))
	item := unsafe.Pointer(C.nox_new_drawable_for_thing(a5))
	C.nox_gui_itemAmount_item_1319256 = item
	(*[31]uint32)(item)[30] = (*[31]uint32)(item)[30] | 0x40000000
	if a6 != nil {
		C.memcpy(unsafe.Pointer(&asDrawable((*nox_drawable)(item)).Union), a6, 0x14)
	}
	*memmap.PtrUint32(0x5D4594, 1319160) = uint32(uintptr(accept))
	*memmap.PtrUint32(0x5D4594, 1319100) = uint32(uintptr(cancel))
	*memmap.PtrUint32(0x5D4594, 1319240) = uint32(a5)
	*memmap.PtrUint32(0x5D4594, 1319244) = uint32(a4)
	C.dword_5d4594_1319248 = C.uint32_t(a7)
	*memmap.PtrUint32(0x5D4594, 1319252) = uint32(a8)
	C.sub_4BFD40()
	C.sub_4C0560(x, y)
	buf164 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319164))
	c298_swprintf_d(buf164, 1)
	C.sub_46AEE0(C.int(C.dword_5d4594_1319232), C.int(uintptr(unsafe.Pointer(buf164))))
	buf068 := (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319068))
	if C.dword_5d4594_1319264 != 0 {
		c298_swprintf_d(buf068, C.int(C.dword_5d4594_1319260))
	} else {
		c298_swprintf_str(buf068, (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1319272)))
	}
	return C.sub_46AEE0(C.int(C.dword_5d4594_1319236), C.int(uintptr(unsafe.Pointer(buf068))))
}

func c298_swprintf_d(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%d", v)
}

func c298_swprintf_str(dst *C.wchar2_t, fmt *C.wchar2_t) {
	noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt))
}
