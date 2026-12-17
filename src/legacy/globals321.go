package legacy

/*
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_2.h"
#include "client__gui__gui_ctf.h"
#include "client__gui__servopts__access.h"
#include "client__gui__servopts__playrlst.h"
#include "common__strman.h"

extern uint32_t dword_5d4594_1045460;
extern uint32_t dword_5d4594_1045464;
extern uint32_t dword_5d4594_1045468;
extern uint32_t dword_5d4594_1045516;
extern uint32_t dword_5d4594_1045520;
extern uint32_t dword_5d4594_1045528;
extern uint32_t dword_5d4594_1045532;
extern uint32_t dword_5d4594_1045536;
extern uint32_t dword_5d4594_1045540;
extern uint32_t dword_5d4594_1045544;
extern uint32_t dword_5d4594_1045548;
extern uint32_t dword_5d4594_1045552;
extern uint32_t dword_5d4594_1045556;
extern uint32_t dword_5d4594_1045576;
extern uint32_t dword_5d4594_1045580;
extern uint32_t dword_5d4594_1045584;
extern uint32_t dword_5d4594_1045588;
extern uint32_t dword_5d4594_1045596;
extern uint32_t dword_5d4594_1045604;
extern uint32_t dword_5d4594_1045684;
extern uint32_t dword_5d4594_1045688;
extern uint32_t dword_5d4594_1045692;
extern unsigned int nox_player_netCode_85319C;

static inline int g321_call_field_94(nox_window* win, int a2, uintptr_t a3, uintptr_t a4) {
	return nox_window_call_field_94(win, a2, (int)a3, (int)a4);
}
static inline nox_window* g321_new_access_win(const char* name) {
	return nox_new_window_from_file(name, (int(*)(nox_window*, int, int, int))nox_xxx_windowAccessProc_454BA0);
}
static inline void g321_set_draw_454A90(int win) {
	nox_xxx_wndSetDrawFn_46B340(win, sub_454A90);
}
*/
import "C"
import (
	"encoding/binary"
	"github.com/opennox/opennox/v1/server"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_4533D0
func sub_4533D0(a1, a2, a3, a4 C.int) C.int {
	if a2 == 0x4000 {
		w468 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045468)))
		c1 := uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w468, 1513)))
		c2 := uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(w468, 1514)))
		if uintptr(uint32(a3)) == c1 || uintptr(uint32(a3)) == c2 {
			C.g321_call_field_94((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045464))), 0x4000, C.uintptr_t(uint32(a3)), 0)
			C.sub_453750()
		}
		return 0
	}
	if a2 != 16391 {
		return 0
	}
	v3 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(uintptr(uint32(a3)))))
	switch v3 {
	case 1513, 1514:
		C.g321_call_field_94((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045464))), 0x4000, C.uintptr_t(uint32(a3)), 0)
		C.sub_453750()
		return 0
	case 1515:
		if C.dword_5d4594_1045460 != 0 {
			*memmap.PtrInt32(0x5D4594, 1045456) = -1
		} else {
			*memmap.PtrInt32(0x5D4594, 1045452) = -1
		}
		C.sub_453750()
		C.sub_459D50(1)
	case 1516:
		if C.dword_5d4594_1045460 != 0 {
			*memmap.PtrUint32(0x5D4594, 1045456) = 0
		} else {
			*memmap.PtrUint32(0x5D4594, 1045452) = 0
		}
		C.sub_453750()
		C.sub_459D50(1)
	case 1520, 1521, 1522, 1523, 1524, 1525, 1526, 1527, 1528, 1529, 1530, 1531, 1532, 1533:
		w464 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045464)))
		v5 := C.sub_4A4800(C.int(uintptr(w464.widget_data)))
		v11 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g321_call_field_94(w464, 16406, C.uintptr_t(int32(v5)+int32(v3)-1520), 0)))))
		var v6 int32
		if C.dword_5d4594_1045460 != 0 {
			v6 = int32(C.sub_415DA0(v11))
		} else {
			v6 = int32(C.sub_415960(v11))
		}
		if ((*C.nox_window)(intPtr(a3)).draw_data.field_0 & 4) != 0 {
			if C.dword_5d4594_1045460 != 0 {
				C.sub_453640((*C.uint32_t)(memmap.PtrOff(0x5D4594, 1045456)), C.int(v6), 0)
			} else {
				v7 := int32(0)
				if v6 > 0 {
					for {
						v8 := v6 >> 8
						if v8 > 0 {
							v6 >>= 8
						}
						v7++
						if v8 <= 0 {
							break
						}
					}
				}
				C.sub_453620((*C.uchar)(memmap.PtrOff(0x5D4594, uintptr(1045451+v7))), C.char(v6), 0)
			}
		} else if C.dword_5d4594_1045460 != 0 {
			C.sub_453640((*C.uint32_t)(memmap.PtrOff(0x5D4594, 1045456)), C.int(v6), 1)
		} else {
			v9 := int32(0)
			if v6 > 0 {
				for {
					v10 := v6 >> 8
					if v10 > 0 {
						v6 >>= 8
					}
					v9++
					if v10 <= 0 {
						break
					}
				}
			}
			C.sub_453620((*C.uchar)(memmap.PtrOff(0x5D4594, uintptr(1045451+v9))), C.char(v6), 1)
		}
		C.sub_459D50(1)
	}
	nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	return 0
}

//export nox_xxx_guiServerAccessLoad_4541D0
func nox_xxx_guiServerAccessLoad_4541D0(a1 C.int) C.int {
	if C.dword_5d4594_1045516 != 0 {
		return 0
	}
	v2 := int32(C.nox_strman_get_lang_code())
	if C.nox_xxx_guiFontHeightMB_43F320(nil) > 10 {
		v2 = 2
	}
	fname := *(**C.char)(memmap.PtrOff(0x587000, uintptr(127824+4*v2)))
	root := C.g321_new_access_win(fname)
	C.dword_5d4594_1045516 = C.uint32_t(uintptr(unsafe.Pointer(root)))
	C.nox_draw_setTabWidth_43FE20(100)
	C.sub_46B120(root, (*C.nox_window)(unsafe.Pointer(uintptr(uint32(a1)))))

	childU32 := func(id C.int) C.uint32_t {
		return C.uint32_t(uintptr(unsafe.Pointer(C.nox_xxx_wndGetChildByID_46B0C0(root, id))))
	}
	C.dword_5d4594_1045520 = childU32(10102)
	*memmap.PtrUint32(0x5D4594, 1045524) = uint32(childU32(10103))
	C.dword_5d4594_1045532 = childU32(10109)
	C.dword_5d4594_1045528 = childU32(10105)
	C.dword_5d4594_1045536 = childU32(10200)
	C.dword_5d4594_1045540 = childU32(10111)
	C.dword_5d4594_1045544 = childU32(10112)
	C.dword_5d4594_1045548 = childU32(10113)
	C.dword_5d4594_1045556 = childU32(10104)
	*memmap.PtrUint32(0x5D4594, 1045560) = uint32(childU32(10125))
	*memmap.PtrUint32(0x5D4594, 1045564) = uint32(childU32(10127))
	*memmap.PtrUint32(0x5D4594, 1045568) = uint32(childU32(10129))
	*memmap.PtrUint32(0x5D4594, 1045572) = uint32(childU32(10131))
	C.dword_5d4594_1045576 = childU32(10126)
	C.dword_5d4594_1045580 = childU32(10128)
	C.dword_5d4594_1045584 = childU32(10130)
	C.dword_5d4594_1045588 = childU32(10132)
	C.dword_5d4594_1045552 = childU32(10123)
	*memmap.PtrUint32(0x5D4594, 1045592) = uint32(childU32(10133))

	s1, freeS1 := alloc.CString("UISlider")
	v4 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s1)))
	freeS1()
	s2, freeS2 := alloc.CString("UISliderLit")
	v5 := C.nox_xxx_gLoadImg_42F970((*C.char)(unsafe.Pointer(s2)))
	freeS2()

	attachScroll := func(listWin C.uint32_t, sliderID, upID, downID C.int) {
		ld := (*listBoxState)((*C.nox_window)(unsafe.Pointer(uintptr(listWin))).widget_data)
		wSlider := C.nox_xxx_wndGetChildByID_46B0C0(root, sliderID)
		wUp := C.nox_xxx_wndGetChildByID_46B0C0(root, upID)
		wDown := C.nox_xxx_wndGetChildByID_46B0C0(root, downID)
		ch := wSlider.field_100
		ch.width, ch.height = 16, 10
		C.sub_4B5700(wSlider, nil, nil, unsafe.Pointer(v4), unsafe.Pointer(v5), unsafe.Pointer(v5))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(wSlider))), C.int(listWin))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(wUp))), C.int(listWin))
		C.nox_xxx_wnd_46B280(C.int(uintptr(unsafe.Pointer(wDown))), C.int(listWin))
		ld.Slider = uint32(uintptr(unsafe.Pointer(wSlider)))
		ld.Up = uint32(uintptr(unsafe.Pointer(wUp)))
		ld.Down = uint32(uintptr(unsafe.Pointer(wDown)))
	}
	attachScroll(C.dword_5d4594_1045532, 10190, 10188, 10189)
	attachScroll(C.dword_5d4594_1045528, 10187, 10185, 10186)
	attachScroll(C.dword_5d4594_1045536, 10203, 10201, 10202)

	C.sub_454740()
	C.sub_454640()
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		C.g321_set_draw_454A90(C.int(C.dword_5d4594_1045516))
	}
	C.nox_xxx_wndRetNULL_46A8A0()
	return C.int(C.dword_5d4594_1045516)
}

func g321ApplyEditField(win *C.nox_window, id int32) C.int {
	settings := (*server.Settings)(sub_416640())
	v45 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g321_call_field_94(win, 16413, 0, 0)))))
	var v47 int32
	if v45 == nil || *v45 == 0 {
		v47 = 0
	} else {
		v47 = int32(C.nox_wcstol(v45, nil, 10))
		if v47 < 0 {
			v47 = 0
		}
	}
	wideBuf, freeWide := alloc.New([8]C.wchar2_t{})
	defer freeWide()
	switch id {
	case 10104:
		if v45 != nil {
			alloc.StrCopyZero16P(settings.ServerPass78[:], (*uint16)(unsafe.Pointer(v45)))
		} else {
			settings.ServerPass78[0] = 0
		}
		return 0
	case 10126:
		if v47 > 14 {
			v47 = (v47 &^ 0xFF) | 14
			C.nox_itow(14, &wideBuf[0], 10)
			C.g321_call_field_94(win, 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), ^C.uintptr_t(0))
		}
		settings.Field101 = uint8(v47) | (settings.Field101 & 0xF0)
		return 0
	case 10128:
		if v47 > 14 {
			v47 = (v47 &^ 0xFF) | 14
			C.nox_itow(14, &wideBuf[0], 10)
			C.g321_call_field_94(win, 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), ^C.uintptr_t(0))
		}
		settings.Field101 = uint8(16*v47) | (settings.Field101 & 0xF)
		return 0
	case 10130:
		binary.LittleEndian.PutUint16(settings.RestrictedPingMind105[:], uint16(v47))
		return 0
	case 10132:
		binary.LittleEndian.PutUint16(settings.RestrictedPingMax107[:], uint16(v47))
		return 0
	case 10133:
		if v47 <= 32 {
			if v47 < 1 {
				v47 = 1
				C.nox_itow(1, &wideBuf[0], 10)
				C.g321_call_field_94(win, 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), ^C.uintptr_t(0))
			}
		} else {
			v47 = 32
			C.nox_itow(32, &wideBuf[0], 10)
			C.g321_call_field_94(win, 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), ^C.uintptr_t(0))
		}
		C.nox_xxx_servSetPlrLimit_409F80(C.int(v47))
		settings.MaxPlayers104 = uint8(v47)
		return 0
	case 10136:
		C.nox_xxx_sysopSetPass_40A610(v45)
		return 0
	default:
		return 0
	}
}

//export nox_xxx_windowAccessProc_454BA0
func nox_xxx_windowAccessProc_454BA0(a1 C.int, a2 C.int, a3 *C.int, a4 C.int) C.int {
	root := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045516)))
	rootU := (*C.uint)(unsafe.Pointer(uintptr(C.dword_5d4594_1045516)))
	switch a2 {
	case 16387:
		v44 := C.nox_xxx_wndGetChildByID_46B0C0(root, a4)
		if v44 == nil || uint16(uintptr(unsafe.Pointer(a3))) == 1 {
			return 0
		}
		return g321ApplyEditField(v44, int32(a4))
	case 16391:
		v7 := C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))
		nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		switch v7 {
		case 10102:
			v16 := &(*server.Settings)(sub_416640()).Flags100
			v17 := *v16 ^ 0x10
			*v16 = v17
			if (v17 & 0x10) != 0 {
				v20 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10206)
				C.nox_xxx_wnd_46ABB0(v20, 1)
			} else {
				v18 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10206)
				C.nox_xxx_wnd_46ABB0(v18, 0)
				v18.draw_data.field_0 &^= 4
				v19 := C.nox_xxx_wndGetChildByID_46B0C0(root, 10207)
				v19.draw_data.field_0 |= 4
				C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045532))), 1)
				C.sub_46ACE0(rootU, 10188, 10190, 1)
				C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045528))), 0)
				C.sub_46ACE0(rootU, 10185, 10187, 0)
			}
			return 0
		case 10103:
			v21 := &(*server.Settings)(sub_416640()).Flags100
			flag := (*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1045524)))).draw_data.field_0
			C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045556))), C.int((^flag>>2)&1))
			*v21 ^= 0x20
			return 0
		case 10112:
			w540 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045540)))
			v22 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g321_call_field_94(w540, 16413, 0, 0)))))
			if C.wndIsShown_nox_xxx_wndIsShown_46ACC0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045528)))) != 0 {
				C.sub_4168A0(v22)
			} else {
				C.sub_416770(0, v22, nil)
			}
			C.g321_call_field_94(w540, 16414, C.uintptr_t(uintptr(memmap.PtrOff(0x5D4594, 1045600))), 0)
			return 0
		case 10113:
			if ((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045520))).draw_data.field_0 & 4) != 0 {
				w532 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045532)))
				v23 := C.g321_call_field_94(w532, 16404, 0, 0)
				C.g321_call_field_94(w532, 16398, C.uintptr_t(uint32(v23)), 0)
				C.sub_416860(v23)
			} else {
				w528 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045528)))
				v24 := C.g321_call_field_94(w528, 16404, 0, 0)
				C.g321_call_field_94(w528, 16398, C.uintptr_t(uint32(v24)), 0)
				C.sub_416820(v24)
			}
			return 0
		case 10124:
			v25 := (*server.Settings)(sub_416640())
			v25.Flags102 ^= 0x80
			return 0
		case 10125:
			v8 := (*server.Settings)(sub_416640())
			w576 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045576)))
			if ((*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1045560)))).draw_data.field_0 & 4) != 0 {
				C.nox_xxx_wnd_46ABB0(w576, 0)
				v8.Field101 |= 0xF
				return 0
			}
			C.nox_xxx_wnd_46ABB0(w576, 1)
			v9 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g321_call_field_94(w576, 16413, 0, 0)))))
			if *v9 == 0 {
				return 0
			}
			v8.Field101 = (v8.Field101 & 0xF0) | uint8(C.nox_wcstol(v9, nil, 10))
			return 0
		case 10127:
			v10 := (*server.Settings)(sub_416640())
			w580 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045580)))
			if ((*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1045564)))).draw_data.field_0 & 4) != 0 {
				C.nox_xxx_wnd_46ABB0(w580, 0)
				v10.Field101 |= 0xF0
				return 0
			}
			C.nox_xxx_wnd_46ABB0(w580, 1)
			v11 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g321_call_field_94(w580, 16413, 0, 0)))))
			if *v11 == 0 {
				return 0
			}
			v10.Field101 = (v10.Field101 & 0xF) | uint8(C.nox_wcstol(v11, nil, 10))
			return 0
		case 10129:
			settings := (*server.Settings)(sub_416640())
			w584 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045584)))
			if ((*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1045568)))).draw_data.field_0 & 4) != 0 {
				C.nox_xxx_wnd_46ABB0(w584, 0)
				binary.LittleEndian.PutUint16(settings.RestrictedPingMind105[:], 0xFFFF)
				return 0
			}
			C.nox_xxx_wnd_46ABB0(w584, 1)
			v13 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g321_call_field_94(w584, 16413, 0, 0)))))
			if *v13 == 0 {
				return 0
			}
			binary.LittleEndian.PutUint16(settings.RestrictedPingMind105[:], uint16(C.nox_wcstol(v13, nil, 10)))
			return 0
		case 10131:
			settings := (*server.Settings)(sub_416640())
			w588 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045588)))
			if ((*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1045572)))).draw_data.field_0 & 4) != 0 {
				C.nox_xxx_wnd_46ABB0(w588, 0)
				binary.LittleEndian.PutUint16(settings.RestrictedPingMax107[:], 0xFFFF)
				return 0
			}
			C.nox_xxx_wnd_46ABB0(w588, 1)
			v15 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g321_call_field_94(w588, 16413, 0, 0)))))
			if *v15 == 0 {
				return 0
			}
			binary.LittleEndian.PutUint16(settings.RestrictedPingMax107[:], uint16(C.nox_wcstol(v15, nil, 10)))
			return 0
		case 10191, 10192:
			w := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045536)))
			for _, idx := range selectedPlayers(w) {
				name := (*C.wchar2_t)(intPtr(C.g321_call_field_94(w, 16406, C.uintptr_t(idx), 0)))
				pl := AsPlayerP(unsafe.Pointer(C.nox_xxx_playerByName_4170D0(name)))
				if pl == nil || pl.Index() == 31 {
					continue
				}
				if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
					C.sub_4DCFB0((*C.nox_object_t)(unsafe.Pointer(pl.PlayerUnit)))
				} else if v7 == 10191 {
					C.nox_xxx_playerCallDisconnect_4DEAB0(C.int(pl.Index()), 4)
				} else {
					C.nox_xxx_playerDisconnByPlrID_4DEB00(C.int(pl.Index()))
				}
				if v7 == 10192 {
					C.sub_416770(0, name, (*C.char)(unsafe.Pointer(&pl.SerialBuf[0])))
				}
			}
			return 0
		case 10206:
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045532))), 0)
			C.sub_46ACE0(rootU, 10188, 10190, 0)
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045528))), 1)
			C.sub_46ACE0(rootU, 10185, 10187, 1)
			C.dword_5d4594_1045596 = C.dword_5d4594_1045532
			return 0
		case 10207:
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045532))), 1)
			C.sub_46ACE0(rootU, 10188, 10190, 1)
			C.nox_window_set_hidden((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045528))), 0)
			C.sub_46ACE0(rootU, 10185, 10187, 0)
			C.dword_5d4594_1045596 = C.dword_5d4594_1045528
			return 0
		default:
			return 0
		}
	case 16400:
		v4 := int32(C.nox_xxx_wndGetID_46B0A0((*C.nox_window)(unsafe.Pointer(a3)))) - 10123
		if v4 != 0 {
			if v4 != 77 {
				return 0
			}
			if sub_455770() != 0 {
				C.sub_46AD20(rootU, 10191, 10192, 1)
			} else {
				C.sub_46AD20(rootU, 10191, 10192, 0)
			}
			return 0
		}
		v6 := (*[128]uint8)(unsafe.Pointer(C.sub_416640()))
		v6[100] ^= 1 << uint(a4)
		return 0
	case 16415:
		win := (*C.nox_window)(unsafe.Pointer(a3))
		return g321ApplyEditField(win, int32(C.nox_xxx_wndGetID_46B0A0(win)))
	default:
		return 0
	}
}

func selectedPlayers(w *C.nox_window) []int32 {
	ptr := (*int32)(intPtr(C.g321_call_field_94(w, 16404, 0, 0)))
	if ptr == nil {
		return nil
	}
	limit := 32
	if data := (*listBoxState)(w.widget_data); data != nil && data.Capacity > 0 {
		limit = min(limit, int(data.Capacity))
	}
	for i := 0; i < limit; i++ {
		if unsafe.Slice(ptr, i+1)[i] < 0 {
			return unsafe.Slice(ptr, i)
		}
	}
	return unsafe.Slice(ptr, limit)
}

//export sub_455770
func sub_455770() C.int {
	w := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045536)))
	for _, idx := range selectedPlayers(w) {
		name := (*C.wchar2_t)(intPtr(C.g321_call_field_94(w, 16406, C.uintptr_t(idx), 0)))
		if pl := AsPlayerP(unsafe.Pointer(C.nox_xxx_playerByName_4170D0(name))); pl != nil && pl.Index() != 31 {
			return 1
		}
	}
	return 0
}

//export sub_455800
func sub_455800() *C.int {
	result := (*C.int)(unsafe.Pointer(uintptr(C.dword_5d4594_1045516)))
	if C.dword_5d4594_1045516 != 0 {
		v1 := C.nox_xxx_servGetPlrLimit_409FA0()
		wideBuf, freeWide := alloc.New([10]C.wchar2_t{})
		defer freeWide()
		v5, freeV5 := alloc.New([26]C.wchar2_t{})
		defer freeV5()
		C.nox_itow(v1, &wideBuf[0], 10)
		C.g321_call_field_94((*C.nox_window)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1045592)))), 16414, C.uintptr_t(uintptr(unsafe.Pointer(&wideBuf[0]))), 0)
		if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
			w528 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045528)))
			w532 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045532)))
			C.g321_call_field_94(w528, 16399, 0, 0)
			C.g321_call_field_94(w532, 16399, 0, 0)
			for i := C.sub_4168E0(); i != nil; i = C.sub_4168F0(i) {
				C.g321_call_field_94(w532, 16397, C.uintptr_t(uintptr(unsafe.Pointer(&i.name[0]))), ^C.uintptr_t(0))
			}
			for j := C.sub_416900(); j != nil; j = C.sub_416910(j) {
				if j.serial[0] != 0 {
					C.g321_call_field_94(w528, 16397, C.uintptr_t(uintptr(unsafe.Pointer(&j.name[0]))), ^C.uintptr_t(0))
				} else {
					g321_swprintf_star(&v5[0], &j.name[0])
					C.g321_call_field_94(w528, 16397, C.uintptr_t(uintptr(unsafe.Pointer(&v5[0]))), ^C.uintptr_t(0))
				}
			}
			result = nil
		} else {
			result = nil
		}
	}
	return result
}

//export sub_455950
func sub_455950(a1 *C.wchar2_t) {
	if C.dword_5d4594_1045516 != 0 {
		v1 := sub_4559B0(a1)
		if v1 != -1 {
			C.g321_call_field_94((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045536))), 16398, C.uintptr_t(uint32(v1)), 0)
			if sub_455770() == 0 {
				C.sub_46AD20((*C.uint)(unsafe.Pointer(uintptr(C.dword_5d4594_1045516))), 10191, 10192, 0)
			}
		}
	}
}

//export sub_4559B0
func sub_4559B0(a1 *C.wchar2_t) C.int {
	w536 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045536)))
	cnt := int32((*listBoxState)(w536.widget_data).Used)
	if cnt <= 0 {
		return -1
	}
	for v1 := int32(0); v1 < cnt; v1++ {
		v3 := (*C.wchar2_t)(unsafe.Pointer(uintptr(uint32(C.g321_call_field_94(w536, 16406, C.uintptr_t(v1), 0)))))
		if C.nox_wcscmp(v3, a1) == 0 {
			return C.int(v1)
		}
	}
	return -1
}

//export sub_455A50
func sub_455A50(a1 C.char) C.char {
	var v1 *C.nox_window
	C.nox_xxx_objGetTeamByNetCode_418C80(C.int(C.nox_player_netCode_85319C))
	if C.dword_5d4594_1045604 == 0 {
		v2 := C.sub_455C30()
		if v2 == 0 {
			return C.char(v2)
		}
	}
	var curW, curH, curD C.int
	C.nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode(&curW, &curH, &curD)
	var maxW, maxH C.int
	C.nox_xxx_screenGetSize_430C50_get_video_max(&maxW, &maxH)
	if curW > maxW {
		curW = maxW
	}
	if curH > maxH {
		curH = maxH
	}
	*memmap.PtrUint32(0x5D4594, 1045612) = 0
	*memmap.PtrUint32(0x5D4594, 1045616) = 0
	*memmap.PtrUint32(0x5D4594, 1045620) = 0
	*memmap.PtrUint32(0x5D4594, 1045608) = 1
	*memmap.PtrUint32(0x5D4594, 1045624) = 0
	w604 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045604)))
	C.sub_46ACE0((*C.uint)(unsafe.Pointer(w604)), 8811, 8826, 1)
	*memmap.PtrUint8(0x5D4594, 1045628) = uint8(a1)
	if a1 != 0 {
		for v3 := int32(0); v3 < int32(*memmap.PtrUint8(0x5D4594, 1045628)); v3++ {
			v1 = C.nox_xxx_wndGetChildByID_46B0C0(w604, C.int(v3+8811))
			C.nox_window_set_hidden(v1, 0)
		}
	}
	w := asWindow(w604)
	cnt := *memmap.PtrUint8(0x5D4594, 1045628)
	var v4 int32
	if cnt <= 4 {
		v4 = int32(curW) - int32(uint32(w.SizeVal.X)/2)
	} else {
		v4 = int32(curW) - int32(uint32(w.SizeVal.X))
	}
	w.Off.X = int(v4) - 91
	w.EndPos.X = w.SizeVal.X + w.Off.X
	if cnt <= 8 {
		if cnt <= 4 {
			if v1 == nil {
				*memmap.PtrUint32(0x5D4594, 1045608) = 0
				return C.char(cnt)
			}
			w.Off.Y = int(curH) - 40*int(cnt)
		} else {
			w.Off.Y = int(curH) - w.SizeVal.Y/2
		}
	} else {
		w.Off.Y = int(curH) - w.SizeVal.Y
	}
	w.EndPos.Y = w.SizeVal.Y + w.Off.Y
	return C.char(C.nox_xxx_wndShowModalMB_46A8C0(w604))
}

//export sub_456500
func sub_456500() C.int {
	w684 := (*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045684)))
	v0 := C.nox_xxx_wndGetChildByID_46B0C0(w684, 10501)
	v1 := C.nox_xxx_wndGetChildByID_46B0C0(w684, 10502)
	C.g321_call_field_94(v0, 16399, 0, 0)
	C.g321_call_field_94(v1, 16399, 0, 0)
	C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045688))), 0)
	C.nox_xxx_wnd_46ABB0((*C.nox_window)(unsafe.Pointer(uintptr(C.dword_5d4594_1045692))), 0)
	for i := C.nox_server_teamFirst_418B10(); i != nil; i = C.nox_server_teamNext_418B60(i) {
		C.sub_457230((*C.wchar2_t)(unsafe.Pointer(i)))
	}
	for j := C.nox_common_playerInfoGetFirst_416EA0(); j != nil; j = C.nox_common_playerInfoGetNext_416EE0(j) {
		jp := AsPlayerP(unsafe.Pointer(j))
		if jp.Index() != 31 || !bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
			nc := C.int(jp.NetCodeVal)
			C.sub_457140(nc, (*C.wchar2_t)(unsafe.Pointer(&jp.NameFinal[0])))
			v4 := C.nox_xxx_objGetTeamByNetCode_418C80(nc)
			if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(v4)))) != 0 {
				C.sub_4571A0(nc, C.int((*server.ObjectTeam)(unsafe.Pointer(v4)).ID))
			}
		}
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		C.nox_xxx_wnd_46ABB0(v0, 0)
		return C.nox_xxx_wnd_46ABB0(v1, 0)
	}
	C.nox_xxx_wnd_46ABB0(v0, 1)
	return C.nox_xxx_wnd_46ABB0(v1, 1)
}

func g321_swprintf_star(dst *C.wchar2_t, src *C.wchar2_t) {
	noxSwprintfG(unsafe.Pointer(dst), "*%s", src)
}
