package legacy

/*
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <wctype.h>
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
#include "client__gui__gadgets__listbox.h"
#include "common__binfile.h"
#include "common/fs/nox_fs.h"
#include "input.h"
#include "common__strman.h"
#include "operators.h"
#include "nox_wchar.h"

extern uint64_t qword_581450_9552;
extern uint64_t qword_581450_9544;
extern void* dword_587000_155144;
extern uint32_t dword_5d4594_1193348;
extern uint32_t dword_5d4594_1193352;
extern uint32_t dword_5d4594_1193380;
extern uint32_t dword_5d4594_1193384;

extern uint32_t nox_color_rgb_4344A0(int r, int g, int b);
extern int nox_strman_get_lang_code();
extern wchar2_t* nox_input_getStringBuffer_57011C();
extern void nox_input_freeStringBuffer_57011C(wchar2_t* p);
extern void nox_input_enableTextEdit_5700CA();
extern void nox_input_disableTextEdit_5700F6();

static void* g316_fn_488710() { return (void*)&nox_xxx_wndEditProcPre_488710; }
static void* g316_fn_489E70() { return (void*)&nox_xxx_windowMplayFilterProc_489E70; }

static double g316_qword_9552() { return *(double*)&qword_581450_9552; }
static double g316_qword_9544() { return *(double*)&qword_581450_9544; }
static int g316_wnd_call94(int w, int a2, int a3, int a4) {
	return nox_window_call_field_94(w, a2, a3, a4);
}
static int g316_iswdigit(wchar2_t c) { return iswdigit(c) ? 1 : 0; }
static int g316_iswalnum(wchar2_t c) { return iswalnum(c) ? 1 : 0; }
static void g316_call_voice_v32(int v12) {
	void (*fn)(int) = *(void (**)(int))(*(uint32_t*)(v12 + 172) + 32);
	fn(v12);
}
static void g316_print_bad_wav(const char* s) {
	printf("error: '%s' is bad - cannot read\n", s);
}
static int g316_fseek_start(FILE* f, long off) { return nox_fs_fseek_start(f, off); }
static int g316_fseek_cur(FILE* f, long off) { return nox_fs_fseek_cur(f, off); }
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_484C00
func sub_484C00(a1 C.int, a2 C.int) C.longlong {
	p := uintptr(uint32(a1))
	res := int64(float64(a2)*0.0027777778*float64(C.g316_qword_9552()) + float64(C.g316_qword_9544()))
	*(*uint16)(unsafe.Pointer(p + 28)) = uint16(res)
	*(*uint32)(unsafe.Pointer(p + 32)) = 0
	return C.longlong(res)
}

//export nox_xxx_spriteChangeLightSize_484C30
func nox_xxx_spriteChangeLightSize_484C30(a1 C.int, a2 C.int) C.longlong {
	p := uintptr(uint32(a1))
	res := int64(float64(a2)*0.0027777778*float64(C.g316_qword_9552()) + float64(C.g316_qword_9544()))
	*(*uint16)(unsafe.Pointer(p + 30)) = uint16(res)
	return C.longlong(res)
}

//export sub_484CE0
func sub_484CE0(a1 C.int, a2 C.float) C.int {
	if a2 > 63.0 {
		a2 = 63.0
	}
	p := uintptr(uint32(a1))
	*(*float32)(unsafe.Pointer(p + 4)) = float32(a2)
	res := C.sub_484C60(a2)
	*(*uint32)(unsafe.Pointer(p + 8)) = uint32(res)
	return res
}

//export nox_xxx_spriteChangeIntensity_484D70_light_intensity
func nox_xxx_spriteChangeIntensity_484D70_light_intensity(a1 C.int, a2 C.float) C.int {
	if a2 > 63.0 {
		a2 = 63.0
	}
	p := uintptr(uint32(a1))
	*(*float32)(unsafe.Pointer(p + 4)) = float32(a2)
	*(*uint32)(unsafe.Pointer(p + 12)) = uint32(int64(float64(a2)*float64(C.g316_qword_9552()) + float64(C.g316_qword_9544())))
	res := C.sub_484C60(a2)
	*(*uint32)(unsafe.Pointer(p + 8)) = uint32(res)
	return res
}

//export sub_486B60
func sub_486B60(a1 C.int, a2 C.int) C.int {
	p1 := uintptr(uint32(a1))
	v12 := C.int(1)
	v2 := uintptr(uint32(C.sub_4866D0((*C.uint32_t)(unsafe.Pointer(p1)), a2)))
	C.sub_486E00(a1)
	v3 := *(**C.FILE)(unsafe.Pointer(p1 + 268))
	*(*uint32)(unsafe.Pointer(p1 + 280)) = uint32(uintptr(unsafe.Pointer(v3)))
	*(*uint32)(unsafe.Pointer(p1 + 284)) = *(*uint32)(unsafe.Pointer(v2 + 20))
	if C.g316_fseek_start(v3, C.long(*(*uint32)(unsafe.Pointer(v2 + 16)))) != 0 {
		v12 = 0
	}
	if *(*uint32)(unsafe.Pointer(v2 + 20)) == 0 {
		v12 = 0
	}
	if *(*uint32)(unsafe.Pointer(p1 + 276)) == 0 {
		return v12
	}
	var v15 [64]C.char
	pathPtr := (*C.char)(unsafe.Pointer(&v15[12]))
	C.strcpy(pathPtr, (*C.char)(unsafe.Pointer(p1+8)))
	C.strcat(pathPtr, (*C.char)(unsafe.Pointer(v2)))
	wavExt, freeWav := alloc.CString(".wav")
	C.strcat(pathPtr, (*C.char)(unsafe.Pointer(wavExt)))
	freeWav()
	v6 := C.nox_fs_open(pathPtr)
	*(*uint32)(unsafe.Pointer(p1 + 272)) = uint32(uintptr(unsafe.Pointer(v6)))
	if v6 == nil {
		return v12
	}
	hdr := (*[3]uint32)(unsafe.Pointer(&v15[0]))
	if C.nox_binfile_fread_raw_40ADD0((*C.char)(unsafe.Pointer(&v15[0])), 0xC, 1, v6) != 1 || hdr[0] != 1179011410 || hdr[2] != 1163280727 {
		C.g316_print_bad_wav(pathPtr)
		if *(*uint32)(unsafe.Pointer(p1 + 272)) != 0 {
			C.nox_fs_close(*(**C.FILE)(unsafe.Pointer(p1 + 272)))
			*(*uint32)(unsafe.Pointer(p1 + 272)) = 0
		}
		return v12
	}
	var v13 [8]byte
	var v14 [16]byte
	v8 := uint32(0)
	for C.nox_binfile_fread_raw_40ADD0((*C.char)(unsafe.Pointer(&v13[0])), 8, 1, v6) == 1 {
		tag := *(*uint32)(unsafe.Pointer(&v13[0]))
		sz := *(*int32)(unsafe.Pointer(&v13[4]))
		if tag == 544501094 {
			C.nox_binfile_fread_raw_40ADD0((*C.char)(unsafe.Pointer(&v14[0])), 0x10, 1, v6)
			C.g316_fseek_cur(v6, C.long(sz-16))
		} else if tag == 1635017060 {
			v8 = uint32(sz)
			break
		} else {
			C.g316_fseek_cur(v6, C.long(sz))
		}
	}
	*(*uint32)(unsafe.Pointer(v2 + 28)) = 2
	ch := int32(*(*uint16)(unsafe.Pointer(&v14[2])))
	blk := int32(*(*uint16)(unsafe.Pointer(&v14[12])))
	if ch != 0 && blk/ch == 2 {
		*(*uint32)(unsafe.Pointer(v2 + 28)) = 6
	}
	if ch == 2 {
		*(*uint32)(unsafe.Pointer(v2 + 28)) |= 1
	}
	*(*uint32)(unsafe.Pointer(v2 + 24)) = *(*uint32)(unsafe.Pointer(&v14[4]))
	*(*uint32)(unsafe.Pointer(p1 + 284)) = v8
	*(*uint32)(unsafe.Pointer(p1 + 280)) = *(*uint32)(unsafe.Pointer(p1 + 272))
	return 1
}

//export sub_486E30
func sub_486E30(a1 *C.nox_audio_channel_t, a2 *C.nox_audio_voice_t) C.int {
	a2.field_132 = a1
	a1.field_192++
	a1.field_212++
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(&a1.field_200[0])), (*C.nox_list_item_t)(unsafe.Pointer(a2)))
	res := int32(a1.field_212) - 1
	a1.field_212 = C.uint32_t(res)
	if res < 0 {
		a1.field_212 = 0
	}
	return C.int(res)
}

//export sub_486FA0
func sub_486FA0(a1 C.int) *C.nox_audio_driver_t {
	v2 := C.sub_486FE0(a1)
	if v2 != nil {
		p := uintptr(uint32(a1))
		*(*uint32)(unsafe.Pointer(p + 12)) |= 1
		sub_487050(v2)
		if (*(*uint8)(unsafe.Pointer(p + 8)) & 2) != 0 {
			*memmap.PtrUint32(0x5D4594, 1193332) = 1
		}
	}
	return v2
}

//export sub_487050
func sub_487050(a1 *C.nox_audio_driver_t) {
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(C.dword_587000_155144), (*C.nox_list_item_t)(unsafe.Pointer(a1)))
}

//export sub_487150
func sub_487150(a1 C.int, a2 unsafe.Pointer) *C.nox_audio_channel_t {
	v2 := a1
	if a1 == -1 {
		v2 = 0
	}
	var drv *C.int
	var v6 C.int
	C.sub_487360(v2, &drv, &v6)
	if drv == nil {
		return nil
	}
	d := (*C.nox_audio_driver_t)(unsafe.Pointer(drv))
	v3 := d.channels[v6]
	if v3 == nil {
		v4 := C.sub_4871C0(d, v6, a2)
		if v4 == nil {
			return nil
		}
		v4.field_188 = C.uint32_t(v2)
		sub_487310((*C.uint32_t)(unsafe.Pointer(v4)))
		v3 = v4
	}
	v3.field_16++
	return v3
}

//export sub_487310
func sub_487310(a1 *C.uint32_t) C.int {
	base := uintptr(C.dword_587000_155144)
	*(*int32)(unsafe.Pointer(base + 24))++
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(base+12)), (*C.nox_list_item_t)(unsafe.Pointer(a1)))
	res := *(*int32)(unsafe.Pointer(base + 24)) - 1
	*(*int32)(unsafe.Pointer(base + 24)) = res
	if res < 0 {
		*(*int32)(unsafe.Pointer(base + 24)) = 0
	}
	return C.int(res)
}

//export sub_4873C0
func sub_4873C0(a3 C.int) C.int {
	p := uintptr(uint32(a3))
	if *(*uint32)(unsafe.Pointer(p + 212)) != 0 {
		return -2146304000
	}
	now := uint64(C.nox_platform_get_ticks())
	prev := *(*uint64)(unsafe.Pointer(p + 248))
	diff := now - prev
	thresh := *(*uint64)(unsafe.Pointer(p + 224))
	if diff >= thresh {
		*(*uint64)(unsafe.Pointer(p + 232)) = diff
		if *(*uint64)(unsafe.Pointer(p + 240)) > 10*thresh {
			*(*uint64)(unsafe.Pointer(p + 240)) = 0
		}
		if diff > *(*uint64)(unsafe.Pointer(p + 240)) {
			*(*uint64)(unsafe.Pointer(p + 240)) = diff
		}
		v11 := unsafe.Pointer(p + 88)
		C.sub_486520(v11)
		p184 := uintptr(*(*uint32)(unsafe.Pointer(p + 184)))
		if p184 != 0 {
			C.sub_486520(unsafe.Pointer(p184))
		}
		var v17 C.int
		if p184 != 0 {
			v17 = C.sub_486550(unsafe.Pointer(p184))
		}
		if v17 == 0 {
			v17 = C.sub_486550(unsafe.Pointer(p + 88))
		}
		*(*uint64)(unsafe.Pointer(p + 248)) = now
		head := p + 200
		for v12 := uintptr(*(*uint32)(unsafe.Pointer(head))); v12 != head; {
			v13 := uintptr(*(*uint32)(unsafe.Pointer(v12)))
			if (*(*uint8)(unsafe.Pointer(v12+124))&1) != 0 && *(*uint32)(unsafe.Pointer(v12+288)) != 0 {
				C.sub_486520(unsafe.Pointer(v12 + 16))
				hit := v17 != 0 || C.sub_486550(unsafe.Pointer(v12+16)) != 0
				if !hit {
					if q := uintptr(*(*uint32)(unsafe.Pointer(v12 + 116))); q != 0 && C.sub_486550(unsafe.Pointer(q)) != 0 {
						hit = true
					}
				}
				if !hit {
					if q := uintptr(*(*uint32)(unsafe.Pointer(v12 + 112))); q != 0 && C.sub_486550(unsafe.Pointer(q)) != 0 {
						hit = true
					}
				}
				if hit {
					C.sub_4BD840((*C.nox_audio_voice_t)(unsafe.Pointer(v12)))
					C.g316_call_voice_v32(C.int(v12))
				}
			}
			v12 = v13
		}
		if v14 := uintptr(*(*uint32)(unsafe.Pointer(p + 184))); v14 != 0 {
			C.sub_486620(unsafe.Pointer(v14))
		}
		C.sub_486620(unsafe.Pointer(p + 88))
	}
	return 0
}

//export sub_487750
func sub_487750(a1 C.int) *C.nox_audio_voice_t {
	ch := (*C.nox_audio_channel_t)(unsafe.Pointer(uintptr(uint32(a1))))
	if int32(ch.field_192) >= int32(ch.field_196) {
		return nil
	}
	v1 := C.sub_4BD720(ch)
	if v1 == nil {
		return nil
	}
	sub_486E30(ch, v1)
	return v1
}

//export sub_487790
func sub_487790(a1 C.int, a2 C.int) C.int {
	v2 := C.int(0)
	if sub_487750(a1) != nil {
		v3 := a2
		for {
			v2++
			v3--
			if v3 == 0 || sub_487750(a1) == nil {
				break
			}
		}
	}
	return v2
}

//export sub_487C50
func sub_487C50(a1 C.int, a2 *C.uint32_t) C.int {
	p := uintptr(uint32(a1))
	a2u := (*[6]uint32)(unsafe.Pointer(a2))
	C.nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(p+8)), (*C.nox_list_item_t)(unsafe.Pointer(a2)))
	res := a2u[4] + *(*uint32)(unsafe.Pointer(p + 4))
	*(*uint32)(unsafe.Pointer(p + 4)) = res
	a2u[5] = uint32(a1)
	return C.int(res)
}

func g316WndEditKey(a1 *C.uint32_t, v4 *C.nox_entryField_data, a3 C.int, a4 C.int) C.int {
	a1u := (*[16]uint32)(unsafe.Pointer(a1))
	switch a3 {
	case 1, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 87, 88, 199, 201, 207, 209:
		return 0
	case 14, 211:
		if a3 != 14 && (C.nox_strman_get_lang_code() == 6 || C.nox_strman_get_lang_code() == 8) {
			break
		}
		if a4 != 2 {
			return 1
		}
		if v4.ime_len == 0 {
			if v4.text_len == 0 {
				return 1
			}
			v7 := uint16(v4.text_len) - 1
			v4.text_len = C.uint16_t(v7)
			v4.text[v7] = 0
			return 1
		}
	case 15, 205, 208:
		if a4 == 2 {
			C.nox_xxx_wndRetNULL_46A8A0()
		}
		return 1
	case 28, 156:
		if a4 != 2 || v4.field_1044 != 0 {
			return 1
		}
		C.g316_wnd_call94(C.int(a1u[13]), 16415, C.int(uintptr(unsafe.Pointer(a1))), 0)
		return 1
	case 200, 203:
		if a4 == 2 {
			C.nox_xxx_wndRetNULL_0_46A8B0()
		}
		return 1
	}
	lang := C.nox_strman_get_lang_code()
	if (lang == 6 || lang == 8) && v4.field_1036 == 0 && v4.field_1032 == 0 && v4.field_1028 == 0 {
		v8 := C.nox_input_getStringBuffer_57011C()
		C.nox_wcscpy(&v4.ime_text[0], v8)
		C.nox_input_freeStringBuffer_57011C(v8)
		v4.ime_len = C.uint16_t(C.nox_wcslen(&v4.ime_text[0]))
		C.nox_window_set_hidden(v4.field_1048, 1)
		return 1
	}
	v9 := uint16(C.nox_input_scanCodeToAlpha_47F950(C.ushort(a3)))
	if v9 == 0 || a4 != 2 {
		return 1
	}
	if v4.field_1028 != 0 {
		if C.g316_iswdigit(C.wchar2_t(v9)) == 0 {
			return 1
		}
	} else if v4.field_1032 != 0 {
		if C.g316_iswalnum(C.wchar2_t(v9)) == 0 {
			return 1
		}
	}
	v11 := uint16(v4.text_len)
	if int32(v11) >= int32(v4.max_len)-1 {
		return 1
	}
	v4.text[v11] = C.wchar2_t(v9)
	v4.text_len++
	v4.text[uint16(v4.text_len)] = 0
	return 1
}

//export nox_xxx_wndEditProc_487D70
func nox_xxx_wndEditProc_487D70(a1p *C.nox_window, a2 C.int, a3 C.int, a4 C.int) C.int {
	a1 := (*C.uint32_t)(unsafe.Pointer(a1p))
	a1u := (*[16]uint32)(unsafe.Pointer(a1p))
	v4 := (*C.nox_entryField_data)(unsafe.Pointer(uintptr(a1u[8])))
	switch a2 {
	case 7:
		a1u[9] |= 2
		C.nox_xxx_windowFocus_46B500(a1p)
		return 1
	case 8:
		if (a1u[11] & 0x100) != 0 {
			C.g316_wnd_call94(C.int(a1u[13]), 0x4000, C.int(uintptr(unsafe.Pointer(a1p))), 0)
		}
		return 1
	case 17:
		if (a1u[11] & 0x100) == 0 {
			return 1
		}
		a1u[9] |= 2
		C.g316_wnd_call94(C.int(a1u[13]), 16389, C.int(uintptr(unsafe.Pointer(a1p))), 0)
		C.nox_xxx_windowFocus_46B500(a1p)
		return 1
	case 18:
		if (a1u[11] & 0x100) != 0 {
			a1u[9] &^= 2
			C.g316_wnd_call94(C.int(a1u[13]), 16390, C.int(uintptr(unsafe.Pointer(a1p))), 0)
		}
		return 1
	case 21:
		return g316WndEditKey(a1, v4, a3, a4)
	default:
		return 0
	}
}

//export nox_xxx_wndEditDrawNoImage_488160
func nox_xxx_wndEditDrawNoImage_488160(a1 C.int, a2 C.int) C.int {
	p1 := uintptr(uint32(a1))
	p2 := uintptr(uint32(a2))
	v30 := *(*uint32)(unsafe.Pointer(p2 + 20))
	v25c := *(*uint32)(unsafe.Pointer(p2 + 28))
	v23 := (*C.nox_entryField_data)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p1 + 32)))))
	var v22, v24 C.int
	v23.field_1044 = 0
	var xLeft, yTop C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(p1)), &xLeft, &yTop)
	v4 := int32(xLeft)
	v21 := int32(*(*uint32)(unsafe.Pointer(p1 + 8)))
	font := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p2 + 200))))
	v29 := int32(C.nox_xxx_guiFontHeightMB_43F320(font))
	v7 := int32(yTop) + int32(*(*uint32)(unsafe.Pointer(p1+12)))/2 - v29/2
	if ((*(*uint32)(unsafe.Pointer(p1+4)) >> 13) & 1) == 1 {
		C.nox_draw_enableTextSmoothing_43F670(1)
	}
	if ((*(*uint32)(unsafe.Pointer(p1+4)) >> 3) & 1) != 0 {
		if (*(*uint8)(unsafe.Pointer(p2)) & 2) != 0 {
			v25c = *(*uint32)(unsafe.Pointer(p2 + 36))
		}
	} else {
		v30 = *(*uint32)(unsafe.Pointer(p2 + 44))
	}
	if *(*uint16)(unsafe.Pointer(p2 + 72)) != 0 {
		C.nox_xxx_drawGetStringSize_43F840(font, (*C.wchar2_t)(unsafe.Pointer(p2+72)), &v22, nil, 0)
		C.nox_xxx_drawSetTextColor_434390(C.int(*(*uint32)(unsafe.Pointer(p2 + 68))))
		C.nox_xxx_drawStringWrap_43FAF0(font, (*C.wchar2_t)(unsafe.Pointer(p2+72)), C.int(v4+2), C.int(v7), C.int(v21), 0)
		v4 += int32(v22) + 6
		v21 += -6 - int32(v22)
	}
	if v9 := int32(v23.field_1042); v9 > 0 && v21 > v9 {
		v21 = v9
		v4 = int32(xLeft) + int32(*(*uint32)(unsafe.Pointer(p1+8))) - v9
	}
	if v30 != 0x80000000 {
		C.nox_client_drawSetColor_434460(C.int(v30))
		C.nox_client_drawRectFilledOpaque_49CE30(C.int(v4+1), C.int(yTop)+1, C.int(v21-2), C.int(*(*uint32)(unsafe.Pointer(p1+12)))-2)
	}
	if v25c != 0x80000000 {
		C.nox_client_drawSetColor_434460(C.int(v25c))
		C.nox_client_drawBorderLines_49CC70(C.int(v4), C.int(yTop), C.int(v21), C.int(*(*uint32)(unsafe.Pointer(p1 + 12))))
	}
	if *(*uint32)(unsafe.Pointer(p2 + 68)) != 0x80000000 {
		var v31 [256]C.wchar2_t
		if v23.password != 0 {
			n := int(C.nox_wcslen(&v23.text[0]))
			for i := 0; i < n; i++ {
				v31[i] = 42
			}
			v31[n] = 0
		} else {
			C.nox_wcscpy(&v31[0], &v23.text[0])
		}
		C.nox_xxx_drawGetStringSize_43F840(font, &v31[0], &v22, nil, 0)
		C.nox_xxx_drawGetStringSize_43F840(font, &v23.ime_text[0], &v24, nil, 0)
		off := 0
		if ((*(*uint32)(unsafe.Pointer(p1+4))>>14)&1) == 1 && int32(v24)+int32(v22) > 0 && v21 >= 10 && int32(v24)+int32(v22)+10 > v21 {
			for int32(v24)+int32(v22)+10 > v21 {
				off++
				C.nox_xxx_drawGetStringSize_43F840(font, &v31[off], &v22, nil, 0)
			}
		}
		if v23.field_1048 != nil {
			C.nox_window_setPos_46A9B0(v23.field_1048, C.int(v4+int32(v22)), C.int(v29+v7))
		}
		C.nox_xxx_drawSetTextColor_434390(C.int(*(*uint32)(unsafe.Pointer(p2 + 68))))
		C.nox_xxx_drawStringWrap_43FAF0(font, &v31[off], C.int(v4+5), C.int(v7), 0, 0)
		v15 := C.nox_color_rgb_4344A0(192, 0, 192)
		C.nox_xxx_drawSetTextColor_434390(C.int(v15))
		C.nox_xxx_drawStringWrap_43FAF0(font, &v23.ime_text[0], C.int(v4+int32(v22)+5), C.int(v7), 0, 0)
		v16 := v4 + int32(v22) + int32(v24) + 5
		if p1 == uintptr(unsafe.Pointer(C.nox_xxx_wndGetFocus_46B4F0())) {
			bp := memmap.PtrUint8(0x5D4594, 1193344)
			old := *bp
			*bp = old + 1
			if (old & 8) != 0 {
				C.nox_client_drawSetColor_434460(C.int(*(*uint32)(unsafe.Pointer(p2 + 68))))
				C.nox_client_drawRectFilledOpaque_49CE30(C.int(v16), C.int(v7), 2, C.int(v29))
			}
		}
	}
	C.nox_draw_enableTextSmoothing_43F670(0)
	return 1
}

//export nox_gui_newEntryField_488500
func nox_gui_newEntryField_488500(a1p *C.nox_window, a2 C.int, a3 C.int, a4 C.int, a5 C.int, a6 C.int, a7 C.int, a8 *C.nox_entryField_data) *C.nox_window {
	p7 := uintptr(uint32(a7))
	if (*(*uint8)(unsafe.Pointer(p7 + 8)) & 0x80) == 0 {
		return nil
	}
	v8 := C.nox_window_new(a1p, a2, a3, a4, a5, a6, (*[0]byte)(C.g316_fn_488710()))
	C.nox_xxx_wndEdit_488830(C.int(uintptr(unsafe.Pointer(v8))))
	if v8 == nil {
		return nil
	}
	if *(*uint32)(unsafe.Pointer(p7 + 16)) == 0 {
		*(*uint32)(unsafe.Pointer(p7 + 16)) = uint32(uintptr(unsafe.Pointer(v8)))
	}
	C.nox_gui_windowCopyDrawData_46AF80(v8, unsafe.Pointer(p7))
	C.memset(unsafe.Pointer(&a8.text[0]), 0, 0x100)
	C.memset(unsafe.Pointer(&a8.ime_text[0]), 0, 0x100)
	a8.text_len = C.uint16_t(C.nox_wcslen(&a8.text[0]))
	a8.ime_len = 0
	a8.field_1044 = 0
	if a8.max_len >= 256 {
		a8.max_len = 256
	}
	v10 := (*C.nox_entryField_data)(C.calloc(1, C.sizeof_nox_entryField_data))
	C.memcpy(unsafe.Pointer(v10), unsafe.Pointer(a8), C.sizeof_nox_entryField_data)
	*(*uint32)(unsafe.Add(unsafe.Pointer(v8), 32)) = uint32(uintptr(unsafe.Pointer(v10)))
	lang := C.nox_strman_get_lang_code()
	if lang != 8 && lang != 6 {
		v10.field_1048 = nil
		return v8
	}
	v14, free14 := alloc.Make([]byte{}, 56)
	defer free14()
	v15, free15 := alloc.Make([]byte{}, 332)
	defer free15()
	p14 := uintptr(unsafe.Pointer(&v14[0]))
	p15 := uintptr(unsafe.Pointer(&v15[0]))
	*(*uint32)(unsafe.Pointer(p15 + 24)) = 0
	c68 := *(*uint32)(unsafe.Pointer(p7 + 68))
	*(*uint32)(unsafe.Pointer(p15 + 28)) = c68
	*(*uint32)(unsafe.Pointer(p15 + 36)) = 0x80000000
	*(*uint32)(unsafe.Pointer(p15 + 52)) = 0x80000000
	*(*uint32)(unsafe.Pointer(p15 + 68)) = c68
	*(*uint32)(unsafe.Pointer(p14 + 8)) = 1
	*(*uint32)(unsafe.Pointer(p14 + 12)) = 1
	*(*uint32)(unsafe.Pointer(p15 + 48)) = 0
	*(*uint16)(unsafe.Pointer(p14 + 2)) = 0x0a
	*(*uint16)(unsafe.Pointer(p14 + 0)) = 0x80
	*(*uint32)(unsafe.Pointer(p14 + 4)) = 0
	*(*uint32)(unsafe.Pointer(p14 + 16)) = 0
	*(*uint16)(unsafe.Pointer(p15 + 72)) = 0
	*(*uint32)(unsafe.Pointer(p15 + 8)) = 288
	v12 := C.nox_gui_newScrollListBox_4A4310(nil, 17584, 0, a6, 110, 119, C.int(p15), (*C.nox_scrollListBox_data)(unsafe.Pointer(p14)))
	v10.field_1048 = v12
	if v12 != nil {
		C.nox_xxx_wndClearFlag_46AD80(C.int(uintptr(unsafe.Pointer(v12))), 128)
		C.nox_xxx_wndListboxInit_4A3C00(C.int(uintptr(unsafe.Pointer(v12))), C.int(uintptr(v12.widget_data)))
		v13 := C.nox_color_rgb_4344A0(0, 0, 0)
		C.nox_xxx_wndSetRectColor2MB_46AFE0(v12, C.int(v13))
		return v8
	}
	return nil
}

//export nox_xxx_wndEditProcPre_488710
func nox_xxx_wndEditProcPre_488710(a1 C.int, a2 C.uint, a3 *C.wchar2_t, a4 C.int) C.int {
	p := uintptr(uint32(a1))
	v3 := (*C.nox_entryField_data)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 32)))))
	if a2 > 0x401D {
		if a2 == 16414 {
			C.nox_wcsncpy(&v3.text[0], a3, 0xFF)
			v3.text[255] = 0
			v3.text_len = C.uint16_t(C.nox_wcslen(&v3.text[0]))
			v3.ime_text[0] = 0
			v3.ime_len = 0
		}
		return 0
	}
	if a2 == 16413 {
		return C.int(*(*uint32)(unsafe.Pointer(p + 32)))
	}
	if a2 == 2 {
		C.nox_xxx_windowDestroyMB_46C4E0(v3.field_1048)
		C.free(unsafe.Pointer(v3))
		return 0
	}
	if a2 != 23 {
		return 0
	}
	if a3 != nil {
		C.dword_5d4594_1193352 = C.uint32_t(a1)
		C.nox_input_enableTextEdit_5700CA()
		*(*uint32)(unsafe.Pointer(p + 36)) |= 6
	} else {
		C.nox_input_disableTextEdit_5700F6()
		C.dword_5d4594_1193352 = 0
		*(*uint32)(unsafe.Pointer(p + 36)) &^= 6
		C.nox_window_set_hidden(v3.field_1048, 1)
		v3.ime_text[0] = 0
		v3.ime_len = 0
	}
	v7 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(p)))
	C.g316_wnd_call94(C.int(*(*uint32)(unsafe.Pointer(p + 52))), 16387, C.int(uintptr(unsafe.Pointer(a3))), v7)
	return 1
}

//export nox_xxx_wndEditDrawWithImage_488870
func nox_xxx_wndEditDrawWithImage_488870(a1 C.int, a2 C.int) C.int {
	p1 := uintptr(uint32(a1))
	p2 := uintptr(uint32(a2))
	v22 := (*C.nox_entryField_data)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p1 + 32)))))
	v22.field_1044 = 0
	var xLeftu, v21u C.uint
	C.nox_client_wndGetPosition_46AA60((*C.nox_window)(unsafe.Pointer(p1)), &xLeftu, &v21u)
	xLeft := int32(xLeftu)
	v21 := int32(v21u)
	v3 := int32(*(*uint32)(unsafe.Pointer(p1 + 8)))
	font := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p2 + 200))))
	v23 := int32(C.nox_xxx_guiFontHeightMB_43F320(font))
	v6 := v21 + int32(*(*uint32)(unsafe.Pointer(p1+12)))/2 - v23/2
	if ((*(*uint32)(unsafe.Pointer(p1+4)) >> 13) & 1) == 1 {
		C.nox_draw_enableTextSmoothing_43F670(1)
	}
	var img uint32
	if ((*(*uint32)(unsafe.Pointer(p1+4)) >> 3) & 1) != 0 {
		img = *(*uint32)(unsafe.Pointer(p2 + 24))
	} else {
		img = *(*uint32)(unsafe.Pointer(p2 + 48))
	}
	if img != 0 {
		C.nox_client_drawImageAt_47D2C0((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(img))), C.int(xLeft), C.int(v21))
	}
	C.nox_xxx_drawSetTextColor_434390(C.int(*(*uint32)(unsafe.Pointer(p2 + 68))))
	var v17, v19 C.int
	if *(*uint16)(unsafe.Pointer(p2 + 72)) != 0 {
		C.nox_xxx_drawGetStringSize_43F840(font, (*C.wchar2_t)(unsafe.Pointer(p2+72)), &v17, nil, 0)
		C.nox_xxx_drawStringWrap_43FAF0(font, (*C.wchar2_t)(unsafe.Pointer(p2+72)), C.int(xLeft+2), C.int(v6), C.int(v3), 0)
		v3 += -6 - int32(v17)
		xLeft += int32(v17) + 6
	}
	if *(*uint32)(unsafe.Pointer(p2 + 68)) != 0x80000000 {
		var v24 [256]C.wchar2_t
		if v22.password != 0 {
			n := int(C.nox_wcslen(&v22.text[0]))
			for i := 0; i < n; i++ {
				v24[i] = 42
			}
			v24[n] = 0
		} else {
			C.nox_wcscpy(&v24[0], &v22.text[0])
		}
		C.nox_xxx_drawGetStringSize_43F840(font, &v24[0], &v17, nil, 0)
		C.nox_xxx_drawGetStringSize_43F840(font, &v22.ime_text[0], &v19, nil, 0)
		off := 0
		if ((*(*uint32)(unsafe.Pointer(p1+4))>>14)&1) == 1 && int32(v17)+int32(v19) > 0 && int32(v17)+int32(v19)+10 > v3 {
			for int32(v19)+int32(v17)+10 > v3 {
				off++
				C.nox_xxx_drawGetStringSize_43F840(font, &v24[off], &v17, nil, 0)
			}
		}
		C.nox_xxx_drawSetTextColor_434390(C.int(*(*uint32)(unsafe.Pointer(p2 + 68))))
		C.nox_xxx_drawStringWrap_43FAF0(font, &v24[off], C.int(xLeft+5), C.int(v6), C.int(v3), 0)
		v12 := C.nox_color_rgb_4344A0(192, 0, 192)
		C.nox_xxx_drawSetTextColor_434390(C.int(v12))
		C.nox_xxx_drawStringWrap_43FAF0(font, &v22.ime_text[0], C.int(int32(v17)+xLeft+5), C.int(v6), C.int(v3), 0)
		xLeft += int32(v17) + int32(v19) + 5
		if p1 == uintptr(unsafe.Pointer(C.nox_xxx_wndGetFocus_46B4F0())) {
			bp := memmap.PtrUint8(0x5D4594, 1193344)
			old := *bp
			*bp = old + 1
			if (old & 8) != 0 {
				C.nox_client_drawSetColor_434460(C.int(*(*uint32)(unsafe.Pointer(p2 + 68))))
				C.nox_client_drawRectFilledOpaque_49CE30(C.int(xLeft), C.int(v6), 2, C.int(v23))
			}
		}
	}
	C.nox_draw_enableTextSmoothing_43F670(0)
	return 1
}

//export nox_xxx_onChar_488BD0
func nox_xxx_onChar_488BD0(a1 C.ushort) {
	if C.dword_5d4594_1193348 == 0 || C.dword_5d4594_1193352 == 0 {
		return
	}
	v2 := (*C.nox_entryField_data)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(uintptr(C.dword_5d4594_1193352) + 32)))))
	lang := C.nox_strman_get_lang_code()
	if (lang != 6 && lang != 8) || v2.field_1036 != 0 || v2.field_1032 != 0 || v2.field_1028 != 0 {
		return
	}
	v2.field_1044 = 1
	switch a1 {
	case 7, 8, 9, 0xB, 0xC:
	case 0xA, 0xD:
		v2.field_1044 = 0
	default:
		v3 := uint16(v2.text_len)
		if int32(v3) < int32(v2.max_len)-1 {
			v2.text[v3] = C.wchar2_t(a1)
			v2.text_len++
			v2.text[uint16(v2.text_len)] = 0
		}
		v4 := C.nox_input_getStringBuffer_57011C()
		C.nox_wcscpy(&v2.ime_text[0], v4)
		C.nox_input_freeStringBuffer_57011C(v4)
		v2.ime_len = C.uint16_t(C.nox_wcslen(&v2.ime_text[0]))
		C.nox_window_set_hidden(v2.field_1048, 1)
	}
}

//export sub_489870
func sub_489870() C.int {
	root := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1193380)))
	if *memmap.PtrUint32(0x5D4594, 1193372) == 2 {
		v1 := memmap.PtrUint32(0x5D4594, 1193388)
		f := (*[11]uint32)(unsafe.Pointer(v1))
		f[0] = (uint32(C.nox_xxx_wndGetChildByID_46B0C0(root, 10028).draw_data.field_0) >> 2) & 1
		v2 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10031)
		v3 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g316_wnd_call94(C.int(uintptr(unsafe.Pointer(v2))), 16413, 0, 0)))))
		f[4] = uint32(C.nox_wcstol(v3, nil, 10))
		f[1] = (uint32(C.nox_xxx_wndGetChildByID_46B0C0(root, 10029).draw_data.field_0) >> 2) & 1
		v4 := uint32(C.nox_xxx_wndGetChildByID_46B0C0(root, 10030).draw_data.field_0)
		f[3] = 0
		f[2] = (v4 >> 2) & 1
		if (C.nox_xxx_wndGetChildByID_46B0C0(root, 10015).draw_data.field_0 & 4) != 0 {
			f[3] |= 0x80
			if (C.nox_xxx_wndGetChildByID_46B0C0(root, 10016).draw_data.field_0 & 4) != 0 {
				f[3] |= 1
			} else {
				f[3] |= 2
			}
		}
		f[5] = (uint32(C.nox_xxx_wndGetChildByID_46B0C0(root, 10014).draw_data.field_0) >> 2) & 1
		f[10] = (uint32(C.nox_xxx_wndGetChildByID_46B0C0(root, 10018).draw_data.field_0) >> 2) & 1
	}
	return C.nox_window_set_hidden(root, 1)
}

//export nox_xxx_checkSomeFlagsOnJoin_4899C0
func nox_xxx_checkSomeFlagsOnJoin_4899C0(srv *C.nox_gui_server_ent_t) C.int {
	p := uintptr(unsafe.Pointer(srv))
	v3 := *memmap.PtrUint32(0x5D4594, 1193372)
	if v3 == 0 {
		return 1
	}
	f := (*[11]uint32)(memmap.PtrOff(0x5D4594, 1193388))
	if v3 == 1 {
		v12 := *(*uint8)(unsafe.Pointer(p + 100))
		if (v12&0x10) != 0 || (v12&0x20) != 0 {
			return 0
		}
		if *(*uint32)(unsafe.Pointer(p + 48)) == uint32(C.NOX_CLIENT_VERS_CODE) {
			return 1
		}
		return 0
	}
	if v3 == 2 {
		if f[0] != 0 {
			v7 := *(*uint32)(unsafe.Pointer(p + 96))
			if v7 > f[4] && v7 != 9999 {
				return 0
			}
		}
		if f[1] != 0 && (*(*uint8)(unsafe.Pointer(p+100))&0x10) != 0 {
			return 0
		}
		if f[2] != 0 && (*(*uint8)(unsafe.Pointer(p+100))&0x20) != 0 {
			return 0
		}
		v9 := *(*int8)(unsafe.Pointer(p + 102))
		if v9 < 0 && f[3] > uint32(v9&0x7F) {
			return 0
		}
		if f[5] != 0 {
			var v13 [15]uint32
			C.strcpy((*C.char)(unsafe.Pointer(&v13[0])), (*C.char)(unsafe.Pointer(p+111)))
			C.sub_57A1E0((*C.int)(unsafe.Pointer(&v13[0])), nil, nil, 5, C.short(*(*uint16)(unsafe.Pointer(p + 163))))
			for i := uintptr(0); i < 5; i++ {
				if v13[6+i] != *(*uint32)(unsafe.Pointer(p + 135 + 4*i)) {
					return 0
				}
			}
			b11 := (*[4]uint8)(unsafe.Pointer(&v13[11]))
			for i := uintptr(0); i < 4; i++ {
				if b11[i] != *(*uint8)(unsafe.Pointer(p + 155 + i)) {
					return 0
				}
			}
			if v13[12] != *(*uint32)(unsafe.Pointer(p + 159)) {
				return 0
			}
		}
		if f[10] != 0 && *(*uint32)(unsafe.Pointer(p+48)) != uint32(C.NOX_CLIENT_VERS_CODE) {
			return 0
		}
	}
	return 1
}

//export sub_489B80
func sub_489B80(a1 C.int) *C.uint32_t {
	s1, free1 := alloc.CString("filter.wnd")
	w := C.nox_new_window_from_file((*C.char)(unsafe.Pointer(s1)), C.g316_fn_489E70())
	free1()
	C.dword_5d4594_1193380 = C.uint32_t(uintptr(unsafe.Pointer(w)))
	if w == nil {
		return nil
	}
	w2 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10012)
	C.dword_5d4594_1193384 = C.uint32_t(uintptr(unsafe.Pointer(w2)))
	f := (*[11]uint32)(memmap.PtrOff(0x5D4594, 1193388))
	C.sub_46B120(w, (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))))
	C.sub_46B120(w2, w)
	C.nox_xxx_wndSetProc_46B2C0(C.int(uintptr(unsafe.Pointer(w2))), (*[0]byte)(C.g316_fn_489E70()))
	setBit4 := func(id C.int) *C.nox_window {
		c := C.nox_xxx_wndGetChildByID_46B0C0(w, id)
		*(*uint32)(unsafe.Add(unsafe.Pointer(c), 36)) |= 4
		return c
	}
	if f[0] != 0 {
		setBit4(10028)
	}
	var v13 [16]C.wchar2_t
	g316_swprintf_d(&v13[0], C.int(f[4]))
	v5 := C.nox_xxx_wndGetChildByID_46B0C0(w, 10031)
	C.g316_wnd_call94(C.int(uintptr(unsafe.Pointer(v5))), 16414, C.int(uintptr(unsafe.Pointer(&v13[0]))), -1)
	if f[1] != 0 {
		setBit4(10029)
	}
	if f[2] != 0 {
		setBit4(10030)
	}
	if f[3] != 0 {
		setBit4(10015)
	}
	var v10 *C.nox_window
	if (uint8(f[3]) & 2) != 0 {
		v10 = setBit4(10017)
	} else {
		v10 = setBit4(10016)
	}
	if f[5] != 0 {
		v10 = setBit4(10014)
	}
	if f[10] != 0 {
		v10 = setBit4(10018)
	}
	switch *memmap.PtrUint32(0x5D4594, 1193372) {
	case 0:
		v10 = C.nox_xxx_wndGetChildByID_46B0C0(w, 10024)
		C.nox_window_set_hidden(w2, 1)
	case 1:
		v10 = C.nox_xxx_wndGetChildByID_46B0C0(w, 10025)
		C.nox_window_set_hidden(w2, 1)
	case 2:
		v10 = C.nox_xxx_wndGetChildByID_46B0C0(w, 10026)
		C.sub_489DC0()
	}
	*(*uint32)(unsafe.Add(unsafe.Pointer(v10), 36)) |= 4
	return (*C.uint32_t)(unsafe.Pointer(w))
}

//export nox_xxx_windowMplayFilterProc_489E70
func nox_xxx_windowMplayFilterProc_489E70(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	if a2 == 23 {
		return 1
	}
	if a2 != 16391 {
		return 0
	}
	v4 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
	C.nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	root := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1193380)))
	w2 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1193384)))
	switch v4 {
	case 10015:
		f9 := *(*uint32)(unsafe.Add(unsafe.Pointer(a3), 36))
		C.sub_46AD20((*C.uint)(unsafe.Pointer(root)), 10016, 10017, C.int((^f9>>2)&1))
	case 10024:
		*memmap.PtrUint32(0x5D4594, 1193372) = 0
		C.nox_window_set_hidden(w2, 1)
	case 10025:
		*memmap.PtrUint32(0x5D4594, 1193372) = 1
		C.nox_window_set_hidden(w2, 1)
	case 10026:
		*memmap.PtrUint32(0x5D4594, 1193372) = 2
		C.sub_489DC0()
	case 10028:
		v6 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10031)
		f9 := *(*uint32)(unsafe.Add(unsafe.Pointer(a3), 36))
		C.nox_xxx_wnd_46ABB0(v6, C.int((^f9>>2)&1))
	}
	return 0
}

//export sub_489FB0
func sub_489FB0() C.int {
	res := C.int(C.dword_5d4594_1193380)
	if res != 0 {
		sub_489870()
		w := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1193380)))
		C.nox_xxx_wndClearCaptureMain_46ADE0(w)
		res = C.nox_xxx_windowDestroyMB_46C4E0(w)
		C.dword_5d4594_1193380 = 0
	}
	return res
}

func g316_swprintf_d(dst *C.wchar2_t, v C.int) {
	noxSwprintfG(unsafe.Pointer(dst), "%d", v)
}
