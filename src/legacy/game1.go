package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions of GAME1.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export nox_xxx_cliCanTalkMB_4100F0
func nox_xxx_cliCanTalkMB_4100F0(a1 *C.short) C.int {
	// Whether the wide string has no character above 0xFF.
	p := (*uint16)(unsafe.Pointer(a1))
	for _, c := range unsafe.Slice(p, alloc.StrLen(p)) {
		if c>>8 != 0 {
			return 0
		}
	}
	return 1
}

//export nox_xxx_wallSecretNext_410790
func nox_xxx_wallSecretNext_410790(a1 *C.int) C.int {
	if a1 == nil {
		return 0
	}
	return *a1
}

//export sub_4113A0
func sub_4113A0(a1 *C.int, a2 C.int) C.int {
	p := unsafe.Slice(a1, 2)
	x, y := int32(p[0]), int32(p[1])
	ge, le := x >= y, x <= y
	ge46, le46 := x >= 46-y, x <= 46-y
	var res bool
	switch a2 {
	case 0:
		res = le && ge46
	case 1:
		res = le
	case 2:
		res = le && le46
	case 3:
		res = ge46
	case 4:
		res = le46
	case 5:
		res = ge46 && ge
	case 6:
		res = ge
	case 7:
		res = ge && le46
	case 8:
		res = le || ge46
	case 9:
		res = le || le46
	case 10:
		res = ge || le46
	case 11:
		res = ge || ge46
	}
	return bool2Cint(res)
}

//export nox_xxx_modifNext_4133C0
func nox_xxx_modifNext_4133C0(a1 *C.obj_412ae0_t) *C.obj_412ae0_t {
	return a1.field_34
}

// thingCursor reads a section of thing.bin using a bounded byte offset into the file buffer.
type thingCursor struct {
	data []byte
	off  int
}

func newThingCursor(f *C.nox_memfile) thingCursor {
	var data []byte
	if f.data != nil && f.end > 0 {
		data = unsafe.Slice((*byte)(unsafe.Pointer(f.data)), int(f.end))
	}
	return thingCursor{data: data, off: int(f.cur)}
}

func (c *thingCursor) u8() byte {
	if c.off < 0 || c.off >= len(c.data) {
		return 0
	}
	return c.data[c.off]
}

func (c *thingCursor) skip(n int) {
	c.off += n
}

func (c *thingCursor) i32() int32 {
	off := c.off
	c.off += 4
	if off < 0 || off+4 > len(c.data) {
		return 0
	}
	return int32(uint32(c.data[off]) | uint32(c.data[off+1])<<8 | uint32(c.data[off+2])<<16 | uint32(c.data[off+3])<<24)
}

// str skips a string with its length in a byte, and n more bytes.
func (c *thingCursor) str(n int) {
	c.skip(int(c.u8()) + 1 + n)
}

// str16 skips a string with its (signed) length in 16 bits.
func (c *thingCursor) str16() {
	var v int16
	if c.off >= 0 && c.off+2 <= len(c.data) {
		v = int16(uint16(c.data[c.off]) | uint16(c.data[c.off+1])<<8)
	}
	c.skip(int(v) + 2)
}

// image skips a reference to an image: an index, or -1, a byte and a name.
func (c *thingCursor) image() {
	if c.i32() == -1 {
		c.skip(1)
		c.str(0)
	}
}

//export nox_thing_read_FLOR_414DB0
func nox_thing_read_FLOR_414DB0(f *C.nox_memfile) C.int {
	c := newThingCursor(f)
	c.skip(4)
	c.str(12)
	n := int32(c.u8())
	c.skip(1)
	n *= int32(c.u8())
	c.skip(1)
	n *= int32(c.u8())
	c.skip(2)
	for ; n > 0; n-- {
		c.image()
	}
	end := c.i32()
	f.cur = C.int32_t(c.off)
	return bool2Cint(end == 0x454E4420) // END
}

//export nox_thing_skip_spells_415100
func nox_thing_skip_spells_415100(f *C.nox_memfile) C.int {
	c := newThingCursor(f)
	for n := c.i32(); n > 0; n-- {
		c.str(3)
		c.str(0)
		c.image()
		c.image()
		c.skip(4)
		c.str(0)
		c.str16()
		c.str(0)
		c.str(0)
		c.str(0)
	}
	f.cur = C.int32_t(c.off)
	return 1
}

//export nox_thing_read_image_415240
func nox_thing_read_image_415240(f *C.nox_memfile) C.int {
	c := newThingCursor(f)
	for n := c.i32(); n > 0; n-- {
		c.str(0)
		kind := c.u8()
		c.skip(1)
		frames := 1
		if kind == 2 {
			frames = int(c.u8())
			c.skip(2)
			c.str(0)
		}
		for ; frames > 0; frames-- {
			c.image()
		}
	}
	f.cur = C.int32_t(c.off)
	return 1
}

//export nox_thing_read_ability_415320
func nox_thing_read_ability_415320(f *C.nox_memfile) C.int {
	c := newThingCursor(f)
	for n := c.i32(); n > 0; n-- {
		c.str(1)
		c.image()
		c.image()
		c.image()
		c.str(0)
		c.str16()
		c.str(0)
		c.str(0)
		c.str(0)
	}
	f.cur = C.int32_t(c.off)
	return 1
}
