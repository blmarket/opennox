package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "client__draw__canidraw.h"
extern uint32_t nox_tile_def_cnt;
extern nox_tileDef_t nox_tile_defs_arr[176];
extern uint32_t dword_5d4594_251572;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

type tileDefRaw254 struct {
	_      [32]byte
	Data32 uint32
}

var _ = [1]struct{}{}[unsafe.Offsetof(C.nox_tileDef_t{}.data_32)-unsafe.Offsetof(tileDefRaw254{}.Data32)]

// Functions of the reads of the floors of the things files (of the tiles, and of their images for
// the client), of the edges, of the parses of the conditional animated draws of the things, and
// of the loads of the images of the animated vectors, ported to Go. They keep their C names and
// signatures, for the C code (and the tables of the parses) that calls them.
//
// The images are of an index of the bag (a word), or of -1, a type (a byte) and a name (of its
// length in a byte), as of globals251.go. The names of the buffers of the stack of the C code (of
// 32, 64 and 128 bytes) are of buffers of 256 bytes, of zeroes before their reads, for the lengths
// of a byte.

//export nox_thing_read_FLOR_411540
func nox_thing_read_FLOR_411540(f *nox_memfile, a2 *C.uint8_t) C.int {
	// Reads a tile (of 60 bytes, of nox_tile_defs_arr) of the up to 176: its name (of 31 bytes at
	// 0), its color (at 48, of 0x80000000 for -1, 0, -1), whether it is of the facades (the bit 1
	// at 58), and its sizes, and skips its images (of their names read to a2, of the byte at 251576
	// of 0x5D4594 at its first byte before each). Its result is 1, or 0 of 176 tiles.
	if C.nox_tile_def_cnt >= 176 {
		return 0
	}
	p := &C.nox_tile_defs_arr[C.nox_tile_def_cnt]
	nox_memfile_skip(f, 4)
	sz := nox_memfile_read_u8(f)
	var buf [256]C.char
	nox_memfile_read(unsafe.Pointer(&buf[0]), 1, C.int(sz), f)
	buf[sz] = 0
	C.strncpy(&p.name[0], &buf[0], 31)
	v7 := uint8(nox_memfile_read_i8(f))
	v8 := uint8(nox_memfile_read_i8(f))
	v9 := uint8(nox_memfile_read_i8(f))
	// (The C code passes words of the bytes and the ones of its stack after them: of their low
	// bytes only.)
	if v7 != 0xFF || v8 != 0 || v9 != 0xFF {
		p.color_48 = nox_color_rgb_4344A0(int(v7), int(v8), int(v9))
	} else {
		p.color_48 = 0x80000000
	}
	p.field_58 = 0
	if nox_xxx_checkFacade_4117E0(p) == 1 {
		p.field_58 |= 1
	}
	p.field_36 = C.int(nox_memfile_read_i32(f))
	p.field_40 = C.int(nox_memfile_read_i32(f))
	p.field_57 = C.uint8_t(nox_memfile_read_u8(f))
	p.field_53 = C.uint8_t(nox_memfile_read_u8(f))
	p.field_52 = C.uint8_t(nox_memfile_read_u8(f))
	p.field_54 = C.uint8_t(nox_memfile_read_u8(f))
	p.field_46 = 0
	v14 := C.uint8_t(nox_memfile_read_u8(f))
	p.field_55 = v14
	p.field_56 = v14
	p.field_44 = C.uint16_t(int(p.field_52) * int(p.field_53))
	n := int(p.field_52) * (int(p.field_53) * int(p.field_54))
	(*tileDefRaw254)(unsafe.Pointer(p)).Data32 = 0
	for i := 0; i < n; i++ {
		v26 := nox_memfile_read_i32(f)
		*a2 = C.uint8_t(memmap.Uint8(0x5D4594, 251576))
		if v26 == -1 {
			nox_memfile_skip(f, 1)
			v33 := nox_memfile_read_u8(f)
			nox_memfile_read(unsafe.Pointer(a2), 1, C.int(v33), f)
			unsafe.Slice(a2, int(v33)+1)[v33] = 0
		}
	}
	C.nox_tile_def_cnt++
	return 1
}

//export nox_thing_read_floor_485B30
func nox_thing_read_floor_485B30(f *nox_memfile, a2 *C.char) C.int {
	// The images of a floor (at 32 of the first tile of its name of nox_tile_defs_arr, of 31 bytes
	// at most), of their count of the product of 3 sizes of bytes, and of their names read to a2
	// (of the byte at 1193192 of 0x5D4594 at its first byte before each). The reads (but the ones
	// of the names) do not check the end of the file, nor its data. Its result is 1, or 0 of no
	// tile of the name.
	memfileAdvance(f, 4)
	n := *(*uint8)(memfileAdvance(f, 1))
	var name [256]C.char
	nox_memfile_read(unsafe.Pointer(&name[0]), 1, C.int(n), f)
	name[n] = 0
	count := int(C.nox_tile_def_cnt)
	if count <= 0 || count > len(C.nox_tile_defs_arr) {
		return 0
	}
	v7 := 0
	for v7 < count && C.strcmp(&C.nox_tile_defs_arr[v7].name[0], &name[0]) != 0 {
		v7++
	}
	if v7 == count {
		return 0
	}
	type floorDims254 struct {
		A, B, C uint8
	}
	memfileAdvance(f, 12)
	dims := (*floorDims254)(memfileAdvance(f, 4))
	// (The type of the indexes is the first size, or the one of the image of -1 before: the bags
	// do not read it.)
	typ := C.char(dims.A)
	cnt := int(dims.A) * int(dims.B) * int(dims.C)
	data := C.calloc(C.size_t(cnt), 4)
	(*tileDefRaw254)(unsafe.Pointer(&C.nox_tile_defs_arr[v7])).Data32 = uint32(uintptr(data))
	if data == nil && cnt != 0 {
		return 0
	}
	images := unsafe.Slice((*uint32)(data), cnt)
	for i := 0; i < cnt; i++ {
		v13 := *(*int32)(memfileAdvance(f, 4))
		*a2 = C.char(memmap.Uint8(0x5D4594, 1193192))
		if v13 == -1 {
			typ = *(*C.char)(memfileAdvance(f, 1))
			v23 := *(*uint8)(memfileAdvance(f, 1))
			nox_memfile_read(unsafe.Pointer(a2), 1, C.int(v23), f)
			endCStr(a2, int(v23))
		}
		images[i] = uint32(uintptr(unsafe.Pointer(nox_xxx_readImgMB_42FAA0(C.int(v13), typ, a2))))
	}
	return 1
}

//export nox_thing_read_edge_485D40
func nox_thing_read_edge_485D40(f *nox_memfile, a2 *C.char) C.int {
	// The images of an edge (at 32 of the first edge of its name, of 63 bytes at most, of the
	// dword_5d4594_251572 edges of 60 bytes at 28644 of 0x85B3FC), of none for a flag of 1, of
	// their count of 2 * a * (b + c) of sizes of bytes (of an array of 5 bytes per image), and of
	// their names read to a2 (of the byte at 1193196 of 0x5D4594 at its first byte before each).
	// The reads (but the ones of the names) do not check the end of the file, nor its data. Its
	// result is whether the images end in "END ", or 0 of no edge of the name or of the flag.
	memfileAdvance(f, 4)
	n := *(*uint8)(memfileAdvance(f, 1))
	var name [256]C.char
	nox_memfile_read(unsafe.Pointer(&name[0]), 1, C.int(n), f)
	name[n] = 0
	count := int(C.dword_5d4594_251572)
	if count <= 0 || count > len(tileEdges()) {
		return 0
	}
	v7 := 0
	for v7 < count && C.strcmp((*C.char)(unsafe.Pointer(&tileEdges()[v7].Name[0])), &name[0]) != 0 {
		v7++
	}
	if v7 == count {
		return 0
	}
	type edgeHeader254 struct {
		Count uint8
		_     uint8
		Flag  uint8
		DimA  uint8
		DimB  uint8
	}
	memfileAdvance(f, 9)
	hdr := (*edgeHeader254)(memfileAdvance(f, 3))
	v25 := uint32(hdr.Count)
	if hdr.Flag == 1 {
		return 0
	}
	memfileAdvance(f, 2)
	v14 := int32(2 * v25 * uint32(int32(hdr.DimA)+int32(hdr.DimB)))
	result := C.calloc(C.size_t(v14), 5)

	tileEdges()[v7].Images = (*uint32)(result)
	if result == nil {
		return 0
	}
	// (The type of the indexes is the first size, or the one of the image of -1 before: the bags
	// do not read it.)
	images := unsafe.Slice((*uint32)(result), v14)
	typ := C.char(v25)
	for i := int32(0); i < v14; i++ {
		v17 := *(*int32)(memfileAdvance(f, 4))
		*a2 = C.char(memmap.Uint8(0x5D4594, 1193196))
		if v17 == -1 {
			typ = *(*C.char)(memfileAdvance(f, 1))
			v27 := *(*uint8)(memfileAdvance(f, 1))
			nox_memfile_read(unsafe.Pointer(a2), 1, C.int(v27), f)
			endCStr(a2, int(v27))
		}
		images[i] = uint32(uintptr(unsafe.Pointer(nox_xxx_readImgMB_42FAA0(C.int(v17), typ, a2))))
	}
	return C.int(bool2int(*(*int32)(memfileAdvance(f, 4)) == 0x454E4420)) // "END "
}

//export nox_things_cond_animate_draw_parse
func nox_things_cond_animate_draw_parse(obj *nox_thing, f *nox_memfile, attr_value *C.char) C.bool {
	// Each animation owns a separate image table.
	v23 := int(nox_memfile_read_u8(f))
	if v23 > len(C.nox_thing_cond_animate_draw_t{}.images) {
		return false
	}
	p := nativeAlloc[C.nox_thing_cond_animate_draw_t]()
	p.size = 16
	// (The type keeps its value of the images before, as the variable of the stack of the C code.)
	var typ C.char
	for i := 0; i < v23; i++ {
		p.count[i] = nox_memfile_read_u8(f)
		p.frame_dur[i] = nox_memfile_read_u8(f)
		v26 := nox_memfile_read_u8(f)
		nox_memfile_read(unsafe.Pointer(attr_value), 1, C.int(v26), f)
		endCStr(attr_value, int(v26))
		p.kind[i] = C.uint32_t(get_animation_kind_id_44B4C0(attr_value))
		p.images[i] = (**C.nox_video_bag_image_t)(C.calloc(C.size_t(p.count[i]), C.size_t(unsafe.Sizeof(*p.images[i]))))
		if p.images[i] == nil {
			for _, images := range p.images[:i] {
				C.free(unsafe.Pointer(images)) //pointeraudit:ignore This is the allocation returned by calloc, selected from an array of pointers.
			}
			C.free(unsafe.Pointer(p))
			return false
		}
		images := unsafe.Slice(p.images[i], p.count[i])
		for v28 := range images {
			v16 := nox_memfile_read_u32(f)
			*attr_value = C.char(memmap.Uint8(0x5D4594, 830836))
			if v16 == 0xFFFFFFFF {
				typ = C.char(nox_memfile_read_u8(f))
				v27 := nox_memfile_read_u8(f)
				nox_memfile_read(unsafe.Pointer(attr_value), 1, C.int(v27), f)
				endCStr(attr_value, int(v27))
			}
			images[v28] = nox_xxx_readImgMB_42FAA0(C.int(v16), typ, attr_value)
		}
	}
	obj.field_5c = unsafe.Pointer(p)
	obj.draw_func = (*[0]byte)(C.nox_thing_cond_animate_draw)
	obj.field_60 = 0
	return true
}

//export nox_xxx_loadVectorAnimated_44BC50
func nox_xxx_loadVectorAnimated_44BC50(a1 C.int, f *nox_memfile) C.int {
	// The images of the animated vector a1 (of 8 arrays at 4 to 36, but 20, of its signed count of
	// 16 bits at 40), of their names read to a buffer (of the byte at 830844 of 0x5D4594 at its
	// first byte before each). Its result is 1, or 0 of an array not allocated (of the negative
	// counts), of 0 at 4.
	type animVectorRaw254 struct {
		Size   uint32
		Frames [9]uint32
		Cnt40  uint16
	}
	anim := (*animVectorRaw254)(intPtr(a1))
	var typ C.char
	var v16 [256]C.char
	if int16(anim.Cnt40) < 0 {
		anim.Frames[0] = 0
		return 0
	}
	for dir := range anim.Frames {
		if dir == 4 {
			continue
		}
		p := C.calloc(C.size_t(anim.Cnt40), 4)
		anim.Frames[dir] = uint32(uintptr(p))
		if p == nil {
			return 0
		}
		images := unsafe.Slice((*uint32)(p), anim.Cnt40)
		for i := range images {
			v7 := nox_memfile_read_i32(f)
			v16[0] = C.char(memmap.Uint8(0x5D4594, 830844))
			if v7 == -1 {
				typ = C.char(nox_memfile_read_i8(f))
				v11 := nox_memfile_read_u8(f)
				nox_memfile_read(unsafe.Pointer(&v16[0]), 1, C.int(v11), f)
				v16[v11] = 0
			}
			images[i] = uint32(uintptr(unsafe.Pointer(nox_xxx_readImgMB_42FAA0(C.int(v7), typ, &v16[0]))))
		}
	}
	return 1
}
