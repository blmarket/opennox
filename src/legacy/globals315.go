package legacy

/*
#include <string.h>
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
#include "operators.h"

extern uint32_t dword_5d4594_3798800;
extern uint32_t dword_5d4594_3798804;
extern uint32_t dword_5d4594_3798808;
extern uint32_t dword_5d4594_3798812;
extern uint32_t dword_5d4594_3798816;
extern uint32_t dword_5d4594_3798820;
extern uint32_t dword_5d4594_3798824;
extern uint32_t dword_5d4594_3798828;
extern uint32_t dword_5d4594_3798832;
extern uint32_t dword_5d4594_3798836;
extern uint32_t dword_5d4594_3798840;
extern void* nox_video_tileBuf_ptr_3798796;
extern void* nox_video_tileBuf_end_3798844;
extern nox_tileDef_t nox_tile_defs_arr[176];
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern void (*func_587000_154940)(int2*, uint32_t, uint32_t);

extern int nox_getBackbufWidth();
extern int nox_getBackbufHeight();

static void g315_memcpy(uintptr_t dst, uintptr_t src, uint32_t n) {
	memcpy((void*)dst, (const void*)src, n);
}
static void g315_call_tile_draw(int2* p, uint32_t img, uint32_t id) {
	func_587000_154940(p, img, id);
}
static uintptr_t g315_grid_col(int idx) {
	return (uintptr_t)(ptr_5D4594_2650668[idx]);
}
static uintptr_t g315_grid_hiword() {
	return ((uintptr_t)ptr_5D4594_2650668) & 0xFFFF0000u;
}
static uint32_t g315_tile_img(int tileIdx, uint32_t subIdx) {
	return nox_tile_defs_arr[tileIdx].data_32[subIdx + nox_tile_defs_arr[tileIdx].field_46];
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_drawTexEdgesProbably_481900
func nox_xxx_drawTexEdgesProbably_481900(a1 *C.uint32_t, a2 *C.uint32_t) C.char {
	a1u := (*[2]uint32)(unsafe.Pointer(a1))
	a2u := (*[4]uint32)(unsafe.Pointer(a2))
	v3 := C.g315_tile_img(C.int(a2u[0]), C.uint32_t(a2u[1]))
	v4 := uintptr(a2u[2])
	addrBase := uintptr(*memmap.PtrUint32(0x85B3FC, 28676+60*v4))
	addrOff := uintptr(a2u[3] + uint32(*memmap.PtrUint16(0x85B3FC, 28690+60*v4)))
	v6 := *(*uint32)(unsafe.Pointer(addrBase + 4*addrOff))
	*memmap.PtrUint32(0x5D4594, 2523980+4*v4) = 1
	sh := memmap.Uint8(0x973F18, 7696)
	tilePtr := uint32(uintptr(C.nox_video_tileBuf_ptr_3798796))
	tileEnd := uint32(uintptr(C.nox_video_tileBuf_end_3798844))
	v8 := uint32(C.dword_5d4594_3798804)*(uint32(C.dword_5d4594_3798840)+a1u[1]-uint32(C.dword_5d4594_3798824)) + tilePtr +
		((uint32(C.dword_5d4594_3798836) + a1u[0] - uint32(C.dword_5d4594_3798820)) << sh)
	p9 := C.nox_video_getImagePixdata_42FB30((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(v6))))
	if p9 == nil {
		return 0
	}
	v32 := *(*uint8)(p9)
	v25 := *(*uint8)(unsafe.Add(p9, 1))
	v10 := uintptr(p9) + 2
	p11 := C.nox_video_getImagePixdata_42FB30((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(v3))))
	if p11 == nil {
		return 0
	}
	v11 := uintptr(p11)
	v12 := tileEnd
	v9 := int32(v32)
	v13 := uint32(C.dword_5d4594_3798804)*uint32(v32) + v8
	v14 := uintptr(*memmap.PtrUint32(0x973CE0, 4*uintptr(v32))<<memmap.Uint8(0x973F18, 7696)) + v11
	v27 := v14
	if v13 >= tileEnd {
		v13 += tilePtr - tileEnd
	}
	v31 := v13
	v30 := int32(v25)
	if v9 <= v30 {
		for v9 <= v30 {
			v24 := int32(*memmap.PtrUint32(0x973CE0, 384+4*uintptr(v9)))
			v26 := v14
			v15 := v13 + (*memmap.PtrUint32(0x973CE0, 192+4*uintptr(v9)) << memmap.Uint8(0x973F18, 7696))
			if v24 > 0 {
				for v24 > 0 {
					op := *(*uint8)(unsafe.Pointer(v10))
					v29 := uint32(*(*uint8)(unsafe.Pointer(v10 + 1)))
					v33 := v10 + 2
					v16 := v29 << memmap.Uint8(0x973F18, 7696)
					switch op {
					case 2:
						if v15+v16 < v12 {
							C.g315_memcpy(C.uintptr_t(v15), C.uintptr_t(v33), C.uint32_t(v16))
						} else {
							first := v12 - v15
							C.g315_memcpy(C.uintptr_t(v15), C.uintptr_t(v33), C.uint32_t(first))
							C.g315_memcpy(C.uintptr_t(tilePtr), C.uintptr_t(v33+uintptr(first)), C.uint32_t(v16-first))
						}
						v12 = uint32(uintptr(C.nox_video_tileBuf_end_3798844))
						v13 = v31
						v33 += uintptr(v16)
					case 3:
						if v15+v16 < v12 {
							C.g315_memcpy(C.uintptr_t(v15), C.uintptr_t(v14), C.uint32_t(v16))
						} else {
							v20 := v12 - v15
							C.g315_memcpy(C.uintptr_t(v15), C.uintptr_t(v14), C.uint32_t(v20))
							v14 = v26
							C.g315_memcpy(C.uintptr_t(tilePtr), C.uintptr_t(v26+uintptr(v20)), C.uint32_t(v16-v20))
						}
						v12 = uint32(uintptr(C.nox_video_tileBuf_end_3798844))
						v13 = v31
					case 1:
					default:
						return C.char(op)
					}
					v15 += v16
					v24 -= int32(v29)
					v14 += uintptr(v16)
					v26 = v14
					if v15 >= v12 {
						v15 += tilePtr - v12
					}
					v10 = v33
				}
			}
			rowBytes := uintptr(*memmap.PtrUint32(0x973CE0, 384+4*uintptr(v9)) << memmap.Uint8(0x973F18, 7696))
			v14 = v27 + rowBytes
			v27 = v14
			v13 += uint32(C.dword_5d4594_3798804)
			if v13 >= v12 {
				v13 += tilePtr - v12
			}
			v31 = v13
			v9++
		}
	}
	return C.char(v9)
}

//export nox_xxx_tileDrawMB_481C20_A
func nox_xxx_tileDrawMB_481C20_A(vp *C.nox_draw_viewport_t, v3 C.int) {
	var v4, j int32
	if int32(v3) >= int32(C.dword_5d4594_3798820)+23 {
		v71 := int32(C.nox_getBackbufWidth()) + int32(v3)
		if v71 <= int32(C.dword_5d4594_3798800)+int32(C.dword_5d4594_3798820)-46 ||
			int32(C.dword_5d4594_3798812)+int32(C.dword_5d4594_3798828)-1 >= 128 {
			return
		}
		if v71 > int32(C.dword_5d4594_3798800)+int32(C.dword_5d4594_3798820) {
			nox_xxx_tileDrawImpl_4826A0(vp)
			return
		}
		C.dword_5d4594_3798828++
		C.dword_5d4594_3798820 += 46
		j = int32(C.dword_5d4594_3798812) + int32(C.dword_5d4594_3798828) - 2
		C.dword_5d4594_3798836 += 46
		if int32(C.dword_5d4594_3798836) >= int32(C.dword_5d4594_3798800) {
			C.dword_5d4594_3798836 -= C.dword_5d4594_3798800
			C.dword_5d4594_3798840++
			if int32(C.dword_5d4594_3798840) >= int32(C.dword_5d4594_3798808) {
				C.dword_5d4594_3798840 -= C.dword_5d4594_3798808
			}
		}
		v4 = int32(C.dword_5d4594_3798800) + int32(C.dword_5d4594_3798820) - 92
	} else {
		if int32(C.dword_5d4594_3798828) <= 0 {
			return
		}
		if int32(v3) < int32(C.dword_5d4594_3798820)-23 {
			nox_xxx_tileDrawImpl_4826A0(vp)
			return
		}
		v4 = int32(C.dword_5d4594_3798820) - 46
		C.dword_5d4594_3798828--
		j = int32(C.dword_5d4594_3798828)
		C.dword_5d4594_3798820 -= 46
		C.dword_5d4594_3798836 -= 46
		if int32(C.dword_5d4594_3798836) < 0 {
			C.dword_5d4594_3798836 += C.dword_5d4594_3798800
			C.dword_5d4594_3798840--
			if int32(C.dword_5d4594_3798840) < 0 {
				C.dword_5d4594_3798840 += C.dword_5d4594_3798808
			}
		}
	}
	v76 := v4
	C.sub_481410()
	v11 := int32(C.dword_5d4594_3798824)
	startY := int32(C.dword_5d4594_3798832)
	endY := startY + int32(C.dword_5d4594_3798816)
	var v68 C.int2
	hi := uint32(C.g315_grid_hiword())
	for y := startY; y < endY; y++ {
		v14 := uintptr(C.g315_grid_col(C.int(j))) + uintptr(44*y)
		if (*(*uint8)(unsafe.Pointer(v14)) & 2) != 0 {
			v15 := *(*uint16)(unsafe.Pointer(v14 + 24))
			v62 := C.g315_tile_img(C.int(v15), C.uint32_t(*(*uint32)(unsafe.Pointer(v14 + 28))))
			v68.field_0 = C.int(v76)
			v68.field_4 = C.int(v11 + 23)
			C.g315_call_tile_draw(&v68, v62, C.uint32_t(hi|uint32(v15)))
			*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v15)) = 1
			if e := *(*uint32)(unsafe.Pointer(v14 + 40)); e != 0 {
				C.nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v68))), C.int(e))
			}
		}
		if (*(*uint8)(unsafe.Pointer(v14)) & 1) != 0 {
			v16 := *(*uint16)(unsafe.Pointer(v14 + 4))
			v63 := C.g315_tile_img(C.int(v16), C.uint32_t(*(*uint32)(unsafe.Pointer(v14 + 8))))
			v68.field_0 = C.int(v76 + 23)
			v68.field_4 = C.int(v11)
			C.g315_call_tile_draw(&v68, v63, C.uint32_t(hi|uint32(v16)))
			*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v16)) = 1
			if e := *(*uint32)(unsafe.Pointer(v14 + 20)); e != 0 {
				C.nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v68))), C.int(e))
			}
		}
		v11 += 46
	}
}

//export nox_xxx_tileDrawMB_481C20_B
func nox_xxx_tileDrawMB_481C20_B(vp *C.nox_draw_viewport_t, v78 C.int) {
	var v19, v76 int32
	if int32(v78) >= int32(C.dword_5d4594_3798824)+23 {
		if int32(v78)+int32(C.nox_getBackbufHeight()) <= int32(C.dword_5d4594_3798824)+int32(C.dword_5d4594_3798808) {
			return
		}
		v22 := int32(C.dword_5d4594_3798832)
		if v22+int32(C.dword_5d4594_3798816) >= 128 {
			return
		}
		if int32(v78)+int32(C.nox_getBackbufHeight()) > int32(C.dword_5d4594_3798824)+int32(C.dword_5d4594_3798808)+46 {
			nox_xxx_tileDrawImpl_4826A0(vp)
			return
		}
		C.dword_5d4594_3798832++
		v23 := int32(C.dword_5d4594_3798824) + 46
		v19 = int32(C.dword_5d4594_3798816) + v22
		C.dword_5d4594_3798824 += 46
		C.dword_5d4594_3798840 += 46
		if int32(C.dword_5d4594_3798840) >= int32(C.dword_5d4594_3798808) {
			C.dword_5d4594_3798840 -= C.dword_5d4594_3798808
		}
		v76 = v23 + int32(C.dword_5d4594_3798808) - 46
	} else {
		if int32(C.dword_5d4594_3798832) <= 0 {
			return
		}
		if int32(v78) < int32(C.dword_5d4594_3798824)-23 {
			nox_xxx_tileDrawImpl_4826A0(vp)
			return
		}
		v19 = int32(C.dword_5d4594_3798832) - 1
		v20 := int32(C.dword_5d4594_3798824) - 46
		C.dword_5d4594_3798832--
		C.dword_5d4594_3798824 -= 46
		C.dword_5d4594_3798840 -= 46
		if int32(C.dword_5d4594_3798840) < 0 {
			C.dword_5d4594_3798840 += C.dword_5d4594_3798808
		}
		v76 = v20
	}
	C.sub_481410()
	v26 := int32(C.dword_5d4594_3798820)
	startX := int32(C.dword_5d4594_3798828)
	endX := int32(C.dword_5d4594_3798812) + startX - 1
	var v68 C.int2
	v71 := uintptr(44 * v19)
	for i := startX; i < endX; i++ {
		v30 := uintptr(C.g315_grid_col(C.int(i))) + v71
		if (*(*uint8)(unsafe.Pointer(v30)) & 2) != 0 {
			v31 := *(*uint16)(unsafe.Pointer(v30 + 24))
			v64 := C.g315_tile_img(C.int(v31), C.uint32_t(*(*uint32)(unsafe.Pointer(v30 + 28))))
			v68.field_0 = C.int(v26)
			v68.field_4 = C.int(v76 + 23)
			C.g315_call_tile_draw(&v68, v64, C.uint32_t(v31))
			*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v31)) = 1
			if e := *(*uint32)(unsafe.Pointer(v30 + 40)); e != 0 {
				C.nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v68))), C.int(e))
			}
		}
		if (*(*uint8)(unsafe.Pointer(v30)) & 1) != 0 {
			v32 := *(*uint16)(unsafe.Pointer(v30 + 4))
			v65 := C.g315_tile_img(C.int(v32), C.uint32_t(*(*uint32)(unsafe.Pointer(v30 + 8))))
			v68.field_0 = C.int(v26 + 23)
			v68.field_4 = C.int(v76)
			C.g315_call_tile_draw(&v68, v65, C.uint32_t(v32))
			*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v32)) = 1
			if e := *(*uint32)(unsafe.Pointer(v30 + 20)); e != 0 {
				C.nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v68))), C.int(e))
			}
		}
		v26 += 46
	}
}

//export nox_xxx_tileDrawImpl_4826A0
func nox_xxx_tileDrawImpl_4826A0(vp *C.nox_draw_viewport_t) C.int {
	a1 := (*[6]int32)(unsafe.Pointer(vp))
	v1 := a1[4] - a1[0]
	v2 := a1[5] - a1[1]
	C.dword_5d4594_3798836 = 0
	C.dword_5d4594_3798840 = 0
	C.sub_481410()
	C.memset(memmap.PtrOff(0x85B3FC, 228), 0, 0x2C0)
	C.memset(memmap.PtrOff(0x5D4594, 2523980), 0, 0x100)
	v25 := (v1 - 11) / 46
	if v25 < 0 {
		v25 = 0
	}
	v20 := int32(C.dword_5d4594_3798812) + v25 - 1
	if v20 >= 128 {
		v20 = 127
		v25 = 127 - int32(C.dword_5d4594_3798812)
	}
	res := (v2-11)/46 - 1
	if res < 0 {
		res = 0
	}
	v4 := int32(C.dword_5d4594_3798816) + res
	if v4 >= 128 {
		v4 = 127
		res = 127 - int32(C.dword_5d4594_3798816)
	}
	C.dword_5d4594_3798824 = C.uint32_t(46*res - 11)
	v6 := 46*res - 57
	C.dword_5d4594_3798828 = C.uint32_t(v25)
	C.dword_5d4594_3798820 = C.uint32_t(46*v25 - 11)
	C.dword_5d4594_3798832 = C.uint32_t(res)
	if res < v4 {
		v21 := uintptr(44 * res)
		v23 := v4 - res
		var v24 C.int2
		hi := uint32(C.g315_grid_hiword())
		for v23 > 0 {
			v8 := 46*v25 - 57
			v6 += 46
			for v22 := v25; v22 < v20; v22++ {
				v8 += 46
				v13 := uintptr(C.g315_grid_col(C.int(v22))) + v21
				v12 := *(*uint8)(unsafe.Pointer(v13))
				if v12 != 0 {
					if (v12 & 2) != 0 {
						v14 := *(*uint16)(unsafe.Pointer(v13 + 24))
						v18 := C.g315_tile_img(C.int(v14), C.uint32_t(*(*uint32)(unsafe.Pointer(v13 + 28))))
						v24.field_0 = C.int(v8)
						v24.field_4 = C.int(v6 + 23)
						C.g315_call_tile_draw(&v24, v18, C.uint32_t(hi|uint32(v14)))
						*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v14)) = 1
						if e := *(*uint32)(unsafe.Pointer(v13 + 40)); e != 0 {
							C.nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v24))), C.int(e))
						}
					}
					if (*(*uint8)(unsafe.Pointer(v13)) & 1) != 0 {
						v15 := *(*uint16)(unsafe.Pointer(v13 + 4))
						v19 := C.g315_tile_img(C.int(v15), C.uint32_t(*(*uint32)(unsafe.Pointer(v13 + 8))))
						v24.field_0 = C.int(v8 + 23)
						v24.field_4 = C.int(v6)
						C.g315_call_tile_draw(&v24, v19, C.uint32_t(hi|uint32(v15)))
						*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v15)) = 1
						if e := *(*uint32)(unsafe.Pointer(v13 + 20)); e != 0 {
							C.nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v24))), C.int(e))
						}
					}
				}
			}
			v21 += 44
			v23--
			res = v23
		}
	}
	return C.int(res)
}

//export sub_4831C0
func sub_4831C0(a1 C.int, a2 C.int) C.short {
	pitch := uintptr(C.dword_5d4594_3798804)
	src := uintptr(uint32(a1))
	row := uintptr(uint32(a2))
	srcOff := uintptr(0)
	for r := 0; r < 46; r++ {
		k := r
		if r > 22 {
			k = 45 - r
		}
		start := uintptr(46 - 2*k)
		n := uintptr(2 * (2*k + 1))
		C.g315_memcpy(C.uintptr_t(row+start), C.uintptr_t(src+srcOff), C.uint32_t(n))
		srcOff += n
		row += pitch
	}
	return C.short(*(*int16)(unsafe.Pointer(src + 2112)))
}

//export sub_484450
func sub_484450(a1 C.int, a2 C.int) C.int {
	pitch := uintptr(C.dword_5d4594_3798804)
	row := uintptr(uint32(a2))
	v32 := uint32(a1)
	v16 := uint16(a1)
	for r := 0; r < 46; r++ {
		k := r
		if r > 22 {
			k = 45 - r
		}
		off := uintptr(46 - 2*k)
		end := off + uintptr(2*(2*k+1))
		if (off & 2) != 0 {
			*(*uint16)(unsafe.Pointer(row + off)) = v16
			off += 2
		}
		for off+4 <= end {
			*(*uint32)(unsafe.Pointer(row + off)) = v32
			off += 4
		}
		if off < end {
			*(*uint16)(unsafe.Pointer(row + off)) = v16
		}
		row += pitch
	}
	return a1
}
