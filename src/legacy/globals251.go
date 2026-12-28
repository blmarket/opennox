package legacy

/*
#include <stdlib.h>
#include "client__draw__animdraw.h"
#include "client__draw__staticdraw.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions of the parses of the pretty images of the things, of their static and animated
// draws, of the static random draws, and of the images of the animations of the states (of the
// things files), ported to Go. They keep their C names and signatures, for the C code (and the
// tables of the parses) that calls them.
//
// The images are of an index of the bag (a word), or of -1, a type (a byte) and a name (of its
// length in a byte). The names of the buffers of the stack of the C code (of 128 bytes) are of
// buffers of 256 bytes, of zeroes before their reads, for the lengths of a byte.

// setImageAt sets the image img at the index i of the array of images p.
func setImageAt(p unsafe.Pointer, i int, img *nox_video_bag_image_t) {
	unsafe.Slice((**nox_video_bag_image_t)(p), i+1)[i] = img
}

// endCStr ends the C string at p at its length n.
func endCStr(p *C.char, n int) {
	unsafe.Slice(p, n+1)[n] = 0
}

//export nox_parse_thing_pretty_image
func nox_parse_thing_pretty_image(obj *nox_thing, f *nox_memfile, attr_value *C.char) C.bool {
	// The pretty image of the thing obj (at 112). The name of -1 is not ended (the C code reads
	// the bytes of its buffer of the stack after it), nor read for an index. Its result is 1.
	var v10 [256]C.char
	knownIdx := nox_memfile_read_u32(f)
	if knownIdx != 0xFFFFFFFF {
		obj.pretty_image = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_readImgMB_42FAA0(C.int(knownIdx), 0, &v10[0]))))
		return true
	}
	v8 := nox_memfile_read_u8(f)
	n := nox_memfile_read_u8(f)
	nox_memfile_read(unsafe.Pointer(&v10[0]), 1, C.int(n), f)
	obj.pretty_image = C.uint32_t(uintptr(unsafe.Pointer(nox_xxx_readImgMB_42FAA0(C.int(knownIdx), C.char(v8), &v10[0]))))
	return true
}

// Native thing records may contain uninitialized bytes in both slots.
// Store the C addresses as words so the Go write barrier never interprets
// the previous contents as heap pointers. Both addresses must be C-owned.
func setNativeThingDraw(obj *nox_thing, fn, data unsafe.Pointer) {
	*(*uintptr)(unsafe.Pointer(&obj.draw_func)) = uintptr(fn)
	*(*uintptr)(unsafe.Pointer(&obj.field_5c)) = uintptr(data)
}

//export nox_things_static_draw_parse
func nox_things_static_draw_parse(obj *nox_thing, f *nox_memfile, attr_value *C.char) C.bool {
	// The static draw of the thing obj (of its data at 92, of its image), of an image of its name
	// read to attr_value (of the byte at 830856 of 0x5D4594 at its first byte before). Its result
	// is 1, or 0 of no data allocated.
	data := nativeAlloc[C.nox_thing_static_draw_t]()
	if data == nil {
		return false
	}
	data.size = 8
	v8 := nox_memfile_read_u32(f)
	*attr_value = C.char(memmap.Uint8(0x5D4594, 830856))
	// (The type of an index is the low byte of attr_value, of the C code: the bags do not read it.)
	typ := C.char(uintptr(unsafe.Pointer(attr_value)))
	if v8 == 0xFFFFFFFF {
		typ = C.char(nox_memfile_read_u8(f))
		v11 := nox_memfile_read_u8(f)
		nox_memfile_read(unsafe.Pointer(attr_value), 1, C.int(v11), f)
		endCStr(attr_value, int(v11))
	}
	data.img = nox_xxx_readImgMB_42FAA0(C.int(v8), typ, attr_value)
	setNativeThingDraw(obj, unsafe.Pointer(C.nox_thing_static_draw), unsafe.Pointer(data))
	return true
}

//export sub_44BE90
func sub_44BE90(a1 C.int, f *nox_memfile) C.int {
	// The images of the animation of a state a1 (at 4, of its signed count of 16 bits at 40), of
	// their names read to a buffer (of the byte at 830848 of 0x5D4594 at its first byte before
	// each). Its result is 1, or 0 of no images allocated (of the negative counts), of 0 at 4.
	ani := (*client.AnimationVector)(intPtr(a1))
	// This native frame slot can also contain uninitialized bytes.
	*(*uintptr)(unsafe.Pointer(&ani.Frames[0])) = uintptr(alloc.AllocPinned(uintptr(uint32(int32(int16(ani.Cnt40)))), unsafe.Sizeof(*ani.Frames[0])))
	if ani.Frames[0] == nil {
		return 0
	}
	// (The type and the buffer keep their values of the images before, as the variables of the
	// stack of the C code, of zeroes before.)
	var (
		typ C.char
		v12 [256]C.char
	)
	frames := ani.FramesSlice(0)
	for v4 := range frames {
		v6 := nox_memfile_read_i32(f)
		v12[0] = C.char(memmap.Uint8(0x5D4594, 830848))
		if v6 == -1 {
			typ = C.char(nox_memfile_read_u8(f))
			v10 := nox_memfile_read_u8(f)
			nox_memfile_read(unsafe.Pointer(&v12[0]), 1, C.int(v10), f)
			v12[v10] = 0
		}
		frames[v4] = noxrender.ImageHandle(unsafe.Pointer(nox_xxx_readImgMB_42FAA0(C.int(v6), typ, &v12[0])))
	}
	return 1
}

//export nox_xxx_spriteLoadStaticRandomData_44C000
func nox_xxx_spriteLoadStaticRandomData_44C000(attr_value *C.char, f *nox_memfile) unsafe.Pointer {
	// The data of a static random draw (of its count of a byte and its images), of the names of
	// the images read to attr_value (of the byte at 830852 of 0x5D4594 at its first byte before
	// each). Its result is the data, or nil of no images allocated.
	v4 := nativeAlloc[C.nox_thing_static_random_draw_t]()
	v4.size = 12
	v15 := nox_memfile_read_u8(f)
	v4.count = v15
	result := alloc.AllocPinned(uintptr(v15), 4)
	v4.images = (**nox_video_bag_image_t)(result)
	if result == nil {
		return nil
	}
	// (The type keeps its value of the images before, as the variable of the stack of the C code.)
	var typ C.char
	if v4.count != 0 {
		for v7 := 0; ; {
			v10 := nox_memfile_read_i32(f)
			*attr_value = C.char(memmap.Uint8(0x5D4594, 830852))
			if v10 == -1 {
				typ = C.char(nox_memfile_read_i8(f))
				v14 := uint8(nox_memfile_read_i8(f))
				nox_memfile_read(unsafe.Pointer(attr_value), 1, C.int(v14), f)
				endCStr(attr_value, int(v14))
			}
			setImageAt(unsafe.Pointer(v4.images), v7, nox_xxx_readImgMB_42FAA0(C.int(v10), typ, attr_value))
			v7++
			if v7 >= int(v4.count) {
				break
			}
		}
	}
	return unsafe.Pointer(v4)
}

//export nox_things_animate_draw_parse
func nox_things_animate_draw_parse(obj *nox_thing, f *nox_memfile, attr_value *C.char) C.bool {
	// The animated draw of the thing obj (of its data at 92: of its count of the frames and their
	// duration of bytes, its kind of a name read to attr_value, and its images, of their names
	// read to attr_value too, of the byte at 830832 of 0x5D4594 at its first byte before each).
	// Its result is 1, or 0 of no images allocated.
	v5 := nativeAlloc[C.nox_thing_animate_draw_t]()
	v5.size = 16
	v5.count = nox_memfile_read_u8(f)
	v5.frame_dur = nox_memfile_read_u8(f)
	v20 := nox_memfile_read_u8(f)
	nox_memfile_read(unsafe.Pointer(attr_value), 1, C.int(v20), f)
	endCStr(attr_value, int(v20))
	v5.kind = C.uint32_t(get_animation_kind_id_44B4C0(attr_value))
	result := alloc.AllocPinned(uintptr(v5.count), 4)
	v5.images = (**nox_video_bag_image_t)(result)
	if result == nil {
		return false
	}
	// (The type keeps its value of the images before, as the variable of the stack of the C code.)
	var typ C.char
	if v5.count != 0 {
		for v13 := 0; ; {
			v15 := nox_memfile_read_u32(f)
			*attr_value = C.char(memmap.Uint8(0x5D4594, 830832))
			if v15 == 0xFFFFFFFF {
				typ = C.char(nox_memfile_read_u8(f))
				v21 := nox_memfile_read_u8(f)
				nox_memfile_read(unsafe.Pointer(attr_value), 1, C.int(v21), f)
				endCStr(attr_value, int(v21))
			}
			setImageAt(unsafe.Pointer(v5.images), v13, nox_xxx_readImgMB_42FAA0(C.int(v15), typ, attr_value))
			v13++
			if v13 >= int(v5.count) {
				break
			}
		}
	}
	setNativeThingDraw(obj, unsafe.Pointer(C.nox_thing_animate_draw), unsafe.Pointer(v5))
	return true
}
