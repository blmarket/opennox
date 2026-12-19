package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

// Readers of sections of thing.bin of GAME1.c, GAME2.c and client__draw__parse__parse.c, ported to
// Go. They keep their C names and signatures, for the C code that calls them. As the C code, they
// move in the file with no bounds checks, except for nox_memfile_read.

// memfileCursor is a thingCursor at the position of f; done puts f at its position.
func memfileCursor(f *nox_memfile) thingCursor {
	return thingCursor{p: unsafe.Pointer(f.cur)}
}

func (c *thingCursor) done(f *nox_memfile) {
	f.cur = (*C.char)(c.p)
}

// readStr reads a string with its length in a byte to dst, with a 0 after it.
func readStr(f *nox_memfile, dst unsafe.Pointer) {
	c := memfileCursor(f)
	n := c.u8()
	c.skip(1)
	c.done(f)
	nox_memfile_read(dst, 1, C.int(n), f)
	unsafe.Slice((*uint8)(dst), int(n)+1)[int(n)] = 0
}

//export nox_thing_skip_AUD_414D40
func nox_thing_skip_AUD_414D40(f *nox_memfile) C.int {
	n := int32(nox_memfile_read_i32(f))
	for ; n > 0; n-- {
		v := nox_memfile_read_u8(f)
		nox_memfile_skip(f, C.int(v)+9)
		for {
			v = nox_memfile_read_u8(f)
			if v == 0 {
				break
			}
			nox_memfile_skip(f, C.int(v))
		}
	}
	return 1
}

//export nox_thing_read_EDGE_414E70
func nox_thing_read_EDGE_414E70(f *nox_memfile, a2 unsafe.Pointer) C.int {
	c := memfileCursor(f)
	c.skip(4)
	n := c.u8()
	c.skip(1)
	c.done(f)
	nox_memfile_read(a2, 1, C.int(n), f)
	c = memfileCursor(f)
	c.skip(9)
	v19 := c.u8()
	c.skip(2)
	v6 := c.u8()
	c.skip(1)
	if v6 == 1 {
		c.done(f)
		return 0
	}
	v9 := c.u8()
	c.skip(1)
	v21 := c.u8()
	c.skip(1)
	for k := 2 * int32(v19) * (int32(v9) + int32(v21)); k > 0; k-- {
		c.image()
	}
	end := c.i32()
	c.done(f)
	return C.int(bool2int(end == 0x454E4420)) // END
}

//export nox_thing_read_WALL_414F60
func nox_thing_read_WALL_414F60(f *nox_memfile, a2 unsafe.Pointer) C.int {
	c := memfileCursor(f)
	c.skip(4)
	c.done(f)
	readStr(f, a2)
	c = memfileCursor(f)
	c.skip(14)
	c.done(f)
	// The C code reads the count into the low byte of a2 (the pointer), which it keeps if it
	// reads nothing.
	cnt := uint8(uintptr(a2))
	nox_memfile_read64align_40AD60((*C.char)(unsafe.Pointer(&cnt)), 1, 1, f)
	if cnt != 0 {
		for i := 0; ; {
			if i >= 8 {
				return 0
			}
			readStr(f, a2)
			if i++; i >= int(cnt) {
				break
			}
		}
	}
	readStr(f, a2)
	readStr(f, a2)
	readStr(f, a2)
	c = memfileCursor(f)
	c.skip(1)
	c.done(f)
	for i := 0; i < 15; i++ {
		var k uint8
		nox_memfile_read64align_40AD60((*C.char)(unsafe.Pointer(&k)), 1, 1, f)
		c = memfileCursor(f)
		for j := 0; j < 4*int(k); j++ {
			c.skip(8)
			c.image()
		}
		c.done(f)
	}
	c = memfileCursor(f)
	end := c.i32()
	c.done(f)
	return C.int(bool2int(end == 0x454E4420)) // END
}

//export nox_thing_skip_AVNT_452B00
func nox_thing_skip_AVNT_452B00(f *nox_memfile) C.int {
	nox_memfile_skip(f, C.int(nox_memfile_read_u8(f)))
	return nox_thing_skip_AVNT_inner_452B30(f)
}

//export nox_thing_skip_AVNT_inner_452B30
func nox_thing_skip_AVNT_inner_452B30(f *nox_memfile) C.int {
	for {
		switch op := int8(nox_memfile_read_i8(f)); op {
		case 0:
			return 1
		case 1, 2, 3, 4, 5:
			nox_memfile_skip(f, 1)
		case 6, 9, 10:
			nox_memfile_skip(f, 2)
		case 7:
			for {
				v := nox_memfile_read_u8(f)
				if v == 0 {
					break
				}
				nox_memfile_skip(f, C.int(v))
			}
		case 8:
			nox_memfile_skip(f, 8)
		default:
			return 0
		}
	}
}

//export nox_xxx_loadVectorAnimated_44B8B0
func nox_xxx_loadVectorAnimated_44B8B0(a1 C.int, f *nox_memfile) C.int {
	ani := (*client.AnimationVector)(intPtr(a1))
	ani.Cnt40 = uint16(nox_memfile_read_u8(f))
	ani.Val42 = uint16(nox_memfile_read_u8(f))
	n := nox_memfile_read_u8(f)
	var kind [256]byte
	nox_memfile_read(unsafe.Pointer(&kind[0]), 1, C.int(n), f)
	kind[n] = 0
	ani.Kind = client.AnimKind(get_animation_kind_id_44B4C0((*C.char)(unsafe.Pointer(&kind[0]))))
	return 1
}
