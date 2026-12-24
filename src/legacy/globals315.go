package legacy

/*
#include <string.h>
#include "GAME1_2.h"
#include "GAME2_2.h"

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


static void g315_call_tile_draw(void* fn, int2* p, uint32_t img, uint32_t id) {
	((void (*)(int2*, uint32_t, uint32_t))fn)(p, img, id);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func g315TileImg(tileIdx int, subIdx uint32) C.uint32_t {
	d := &nox_tile_defs_arr[tileIdx]
	p := (*C.uint32_t)(unsafe.Add(unsafe.Pointer(d.data_32), uintptr(subIdx+uint32(d.field_46))*unsafe.Sizeof(C.uint32_t(0))))
	return *p
}

//export nox_xxx_drawTexEdgesProbably_481900
func nox_xxx_drawTexEdgesProbably_481900(a1 *C.uint32_t, a2 *C.uint32_t) C.char {
	ref := (*tileEdgeRef)(unsafe.Pointer(a2))
	tile := g315TileImg(int(ref.Tile), uint32(ref.Image))
	edge := &tileEdges()[ref.Edge]
	idx := ref.Variant + uint32(edge.First)
	images := unsafe.Slice(edge.Images, int(edge.Frames)*int(edge.Variants))
	if int(idx) >= len(images) {
		return 0
	}
	memmap.PtrT[[64]uint32](0x5D4594, 2523980)[ref.Edge] = 1
	mask := asImage((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(images[idx])))).Pixdata()
	if len(mask) < 2 {
		return 0
	}
	base := asImage((*C.nox_video_bag_image_t)(unsafe.Pointer(uintptr(tile)))).Pixdata()
	if len(base) == 0 {
		return 0
	}
	shift := memmap.Uint8(0x973F18, 7696)
	pitch := int(dword_5d4594_3798804)
	return C.char(currentTilePixels().texturedRows(mask, base, tileStart(a1, shift, pitch), pitch, shift,
		memmap.PtrT[[46]uint32](0x973CE0, 0), memmap.PtrT[[46]uint32](0x973CE0, 192), memmap.PtrT[[46]uint32](0x973CE0, 384)))
}

func tileEdges() *[64]tileEdgeDef {
	return memmap.PtrT[[64]tileEdgeDef](0x85B3FC, 28644)
}

func floorColumn(x int32) []floorCell {
	colPtr := *(*unsafe.Pointer)(unsafe.Add(unsafe.Pointer(ptr_5D4594_2650668), uintptr(x)*unsafe.Sizeof(uintptr(0))))
	return unsafe.Slice((*floorCell)(colPtr), 128)
}

func nox_xxx_tileDrawMB_481C20_A(vp *C.nox_draw_viewport_t, v3 C.int) {
	var v4, j int32
	if int32(v3) >= int32(dword_5d4594_3798820)+23 {
		v71 := int32(nox_getBackbufWidth()) + int32(v3)
		if v71 <= int32(dword_5d4594_3798800)+int32(dword_5d4594_3798820)-46 ||
			int32(dword_5d4594_3798812)+int32(dword_5d4594_3798828)-1 >= 128 {
			return
		}
		if v71 > int32(dword_5d4594_3798800)+int32(dword_5d4594_3798820) {
			nox_xxx_tileDrawImpl_4826A0(vp)
			return
		}
		dword_5d4594_3798828++
		dword_5d4594_3798820 += 46
		j = int32(dword_5d4594_3798812) + int32(dword_5d4594_3798828) - 2
		dword_5d4594_3798836 += 46
		if int32(dword_5d4594_3798836) >= int32(dword_5d4594_3798800) {
			dword_5d4594_3798836 -= dword_5d4594_3798800
			dword_5d4594_3798840++
			if int32(dword_5d4594_3798840) >= int32(dword_5d4594_3798808) {
				dword_5d4594_3798840 -= dword_5d4594_3798808
			}
		}
		v4 = int32(dword_5d4594_3798800) + int32(dword_5d4594_3798820) - 92
	} else {
		if int32(dword_5d4594_3798828) <= 0 {
			return
		}
		if int32(v3) < int32(dword_5d4594_3798820)-23 {
			nox_xxx_tileDrawImpl_4826A0(vp)
			return
		}
		v4 = int32(dword_5d4594_3798820) - 46
		dword_5d4594_3798828--
		j = int32(dword_5d4594_3798828)
		dword_5d4594_3798820 -= 46
		dword_5d4594_3798836 -= 46
		if int32(dword_5d4594_3798836) < 0 {
			dword_5d4594_3798836 += dword_5d4594_3798800
			dword_5d4594_3798840--
			if int32(dword_5d4594_3798840) < 0 {
				dword_5d4594_3798840 += dword_5d4594_3798808
			}
		}
	}
	v76 := v4
	sub_481410()
	v11 := int32(dword_5d4594_3798824)
	startY := int32(dword_5d4594_3798832)
	endY := startY + int32(dword_5d4594_3798816)
	var v68 C.int2
	hi := uint32(uintptr(unsafe.Pointer(ptr_5D4594_2650668)) & 0xFFFF0000)
	for y := startY; y < endY; y++ {
		v14 := &floorColumn(j)[y]
		if (v14.Flags & 2) != 0 {
			v15 := v14.Second.Tile
			v62 := g315TileImg(int(v15), uint32(v14.Second.Image))
			v68.field_0 = C.int(v76)
			v68.field_4 = C.int(v11 + 23)
			C.g315_call_tile_draw(unsafe.Pointer(func_587000_154940), &v68, v62, C.uint32_t(hi|uint32(v15)))
			*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v15)) = 1
			if e := v14.Second.Edges; e != nil {
				nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v68))), C.int(uintptr(unsafe.Pointer(e))))
			}
		}
		if (v14.Flags & 1) != 0 {
			v16 := v14.First.Tile
			v63 := g315TileImg(int(v16), uint32(v14.First.Image))
			v68.field_0 = C.int(v76 + 23)
			v68.field_4 = C.int(v11)
			C.g315_call_tile_draw(unsafe.Pointer(func_587000_154940), &v68, v63, C.uint32_t(hi|uint32(v16)))
			*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v16)) = 1
			if e := v14.First.Edges; e != nil {
				nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v68))), C.int(uintptr(unsafe.Pointer(e))))
			}
		}
		v11 += 46
	}
}

func nox_xxx_tileDrawMB_481C20_B(vp *C.nox_draw_viewport_t, v78 C.int) {
	var v19, v76 int32
	if int32(v78) >= int32(dword_5d4594_3798824)+23 {
		if int32(v78)+int32(nox_getBackbufHeight()) <= int32(dword_5d4594_3798824)+int32(dword_5d4594_3798808) {
			return
		}
		v22 := int32(dword_5d4594_3798832)
		if v22+int32(dword_5d4594_3798816) >= 128 {
			return
		}
		if int32(v78)+int32(nox_getBackbufHeight()) > int32(dword_5d4594_3798824)+int32(dword_5d4594_3798808)+46 {
			nox_xxx_tileDrawImpl_4826A0(vp)
			return
		}
		dword_5d4594_3798832++
		v23 := int32(dword_5d4594_3798824) + 46
		v19 = int32(dword_5d4594_3798816) + v22
		dword_5d4594_3798824 += 46
		dword_5d4594_3798840 += 46
		if int32(dword_5d4594_3798840) >= int32(dword_5d4594_3798808) {
			dword_5d4594_3798840 -= dword_5d4594_3798808
		}
		v76 = v23 + int32(dword_5d4594_3798808) - 46
	} else {
		if int32(dword_5d4594_3798832) <= 0 {
			return
		}
		if int32(v78) < int32(dword_5d4594_3798824)-23 {
			nox_xxx_tileDrawImpl_4826A0(vp)
			return
		}
		v19 = int32(dword_5d4594_3798832) - 1
		v20 := int32(dword_5d4594_3798824) - 46
		dword_5d4594_3798832--
		dword_5d4594_3798824 -= 46
		dword_5d4594_3798840 -= 46
		if int32(dword_5d4594_3798840) < 0 {
			dword_5d4594_3798840 += dword_5d4594_3798808
		}
		v76 = v20
	}
	sub_481410()
	v26 := int32(dword_5d4594_3798820)
	startX := int32(dword_5d4594_3798828)
	endX := int32(dword_5d4594_3798812) + startX - 1
	var v68 C.int2

	for i := startX; i < endX; i++ {
		v30 := &floorColumn(i)[v19]
		if (v30.Flags & 2) != 0 {
			v31 := v30.Second.Tile
			v64 := g315TileImg(int(v31), uint32(v30.Second.Image))
			v68.field_0 = C.int(v26)
			v68.field_4 = C.int(v76 + 23)
			C.g315_call_tile_draw(unsafe.Pointer(func_587000_154940), &v68, v64, C.uint32_t(v31))
			*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v31)) = 1
			if e := v30.Second.Edges; e != nil {
				nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v68))), C.int(uintptr(unsafe.Pointer(e))))
			}
		}
		if (v30.Flags & 1) != 0 {
			v32 := v30.First.Tile
			v65 := g315TileImg(int(v32), uint32(v30.First.Image))
			v68.field_0 = C.int(v26 + 23)
			v68.field_4 = C.int(v76)
			C.g315_call_tile_draw(unsafe.Pointer(func_587000_154940), &v68, v65, C.uint32_t(v32))
			*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v32)) = 1
			if e := v30.First.Edges; e != nil {
				nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v68))), C.int(uintptr(unsafe.Pointer(e))))
			}
		}
		v26 += 46
	}
}

func nox_xxx_tileDrawImpl_4826A0(vp *C.nox_draw_viewport_t) C.int {
	v1 := int32(vp.field_4 - vp.x1)
	v2 := int32(vp.field_5 - vp.y1)
	dword_5d4594_3798836 = 0
	dword_5d4594_3798840 = 0
	sub_481410()
	C.memset(memmap.PtrOff(0x85B3FC, 228), 0, 0x2C0)
	C.memset(memmap.PtrOff(0x5D4594, 2523980), 0, 0x100)
	v25 := (v1 - 11) / 46
	if v25 < 0 {
		v25 = 0
	}
	v20 := int32(dword_5d4594_3798812) + v25 - 1
	if v20 >= 128 {
		v20 = 127
		v25 = 127 - int32(dword_5d4594_3798812)
	}
	res := (v2-11)/46 - 1
	if res < 0 {
		res = 0
	}
	v4 := int32(dword_5d4594_3798816) + res
	if v4 >= 128 {
		v4 = 127
		res = 127 - int32(dword_5d4594_3798816)
	}
	dword_5d4594_3798824 = C.uint32_t(46*res - 11)
	v6 := 46*res - 57
	dword_5d4594_3798828 = C.uint32_t(v25)
	dword_5d4594_3798820 = C.uint32_t(46*v25 - 11)
	dword_5d4594_3798832 = C.uint32_t(res)
	if res < v4 {
		row := res
		v23 := v4 - res
		var v24 C.int2
		hi := uint32(uintptr(unsafe.Pointer(ptr_5D4594_2650668)) & 0xFFFF0000)
		for v23 > 0 {
			v8 := 46*v25 - 57
			v6 += 46
			for v22 := v25; v22 < v20; v22++ {
				v8 += 46
				v13 := &floorColumn(v22)[row]
				v12 := v13.Flags
				if v12 != 0 {
					if (v12 & 2) != 0 {
						v14 := v13.Second.Tile
						v18 := g315TileImg(int(v14), uint32(v13.Second.Image))
						v24.field_0 = C.int(v8)
						v24.field_4 = C.int(v6 + 23)
						C.g315_call_tile_draw(unsafe.Pointer(func_587000_154940), &v24, v18, C.uint32_t(hi|uint32(v14)))
						*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v14)) = 1
						if e := v13.Second.Edges; e != nil {
							nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v24))), C.int(uintptr(unsafe.Pointer(e))))
						}
					}
					if (v13.Flags & 1) != 0 {
						v15 := v13.First.Tile
						v19 := g315TileImg(int(v15), uint32(v13.First.Image))
						v24.field_0 = C.int(v8 + 23)
						v24.field_4 = C.int(v6)
						C.g315_call_tile_draw(unsafe.Pointer(func_587000_154940), &v24, v19, C.uint32_t(hi|uint32(v15)))
						*memmap.PtrUint32(0x85B3FC, 228+4*uintptr(v15)) = 1
						if e := v13.First.Edges; e != nil {
							nox_xxx_tileCallDrawEdges_481BF0(C.int(uintptr(unsafe.Pointer(&v24))), C.int(uintptr(unsafe.Pointer(e))))
						}
					}
				}
			}
			row++
			v23--
			res = v23
		}
	}
	return C.int(res)
}

func sub_4831C0(a1 C.int, a2 C.int) C.short {
	pitch := int(dword_5d4594_3798804)
	src := unsafe.Slice((*uint16)(intPtr(a1)), 1058)
	dst := unsafe.Slice((*byte)(intPtr(a2)), 45*pitch+48)
	flatTile(dst, unsafe.Slice((*byte)(intPtr(a1)), 2116), pitch, 0)
	return C.short(src[1056])
}

func sub_484450(a1 C.int, a2 C.int) C.int {
	pitch := int(dword_5d4594_3798804)
	dst := unsafe.Slice((*byte)(intPtr(a2)), 45*pitch+48)
	flatTile(dst, nil, pitch, uint32(a1))
	return a1
}
