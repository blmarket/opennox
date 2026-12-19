package legacy

import "C"

import "github.com/opennox/opennox/v1/common/memmap"

// Functions of the draws of the options of the servers, the bounces of the drawables, and the
// entries of the trades of the types, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export sub_4AD570
func sub_4AD570() C.int {
	// The draw of the window of the options of the server (at 1309812): of none. (The C code reads
	// the mouse, for a hide of its child 10317 in dead code.)
	nox_client_getMousePos_4309F0()
	return 1
}

//export sub_4B69F0
func sub_4B69F0(a1 C.int) C.short {
	// Bounces the drawable a1: of its height (at 104) by its speed (at 296), slowed every other
	// frame, and of the bounce off the ground of 9/10 of the speed, but under 2. Its result is the
	// height, or of the speed (as the C code).
	p := intPtr(a1)
	v1 := int8((*[297]uint8)(p)[296])
	(*[53]uint16)(p)[52] = (*[53]uint16)(p)[52] + uint16(int16(v1))
	res := int16((*[53]uint16)(p)[52])
	if res >= 0 {
		if uint8(gameFrame())&1 != 0 {
			(*[297]uint8)(p)[296] = uint8(v1 - 1)
		}
		return C.short(res)
	}
	(*[53]uint16)(p)[52] = uint16(-res)
	v3 := -9 * int32(v1) / 10
	(*[297]uint8)(p)[296] = uint8(v3)
	if int8(v3) < 2 {
		(*[53]uint16)(p)[52] = 0
		(*[297]uint8)(p)[296] = 0
	}
	return C.short(int16(26209 * int32(v1)))
}

//export sub_4793C0
func sub_4793C0(a1 C.int) *C.char {
	// The first entry of the trade (of the 6 rows of 10 entries of 140 bytes at 1098636, by its
	// columns) of a sprite of the type a1 (at 108, of no flag 0x4000000 at 112), else the first
	// free one.
	for v1 := uintptr(0); v1 < 10; v1++ {
		for v3 := uintptr(0); v3 < 6; v3++ {
			off := 1098636 + 140*v1 + 1400*v3
			if memmap.Uint32(0x5D4594, off+4) == 0 {
				continue
			}
			d := intPtr(C.int(memmap.Uint32(0x5D4594, off)))
			if AsDrawableP(d).TypeIDVal == uint32(a1) && uint32(AsDrawableP(d).ObjClass)&0x4000000 == 0 {
				return (*C.char)(memmap.PtrOff(0x5D4594, 1098636+140*(v1+10*v3)))
			}
		}
	}
	return sub_479430()
}
