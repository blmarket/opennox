package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of GAME3_1.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export sub_4BC720
func sub_4BC720(a1 C.int) C.int {
	p := intPtr(a1)
	typ := ldPtr(p, 304)
	stU32(p, 432, uint32(ldU8(typ, 27))*(uint32(ldU8(typ, 32))+1))
	return C.int(uintptr(typ))
}

//export nox_xxx_updDrawMonsterGen_4BC920
func nox_xxx_updDrawMonsterGen_4BC920() C.int { return 1 }

//export sub_4BD2E0
func sub_4BD2E0(a1 **C.uint32_t) *C.uint32_t {
	// Takes the first chunk of the free list; the data is after the link.
	res := *a1
	if res != nil {
		*a1 = (*C.uint32_t)(ldPtr(unsafe.Pointer(res), 0))
		res = (*C.uint32_t)(unsafe.Add(unsafe.Pointer(res), 4))
	}
	return res
}

//export sub_4BD300
func sub_4BD300(a1 *C.uint32_t, a2 C.int) C.int {
	// Puts the chunk with the data at a2 back into the free list.
	res := a2 - 4
	stU32(intPtr(res), 0, uint32(*a1))
	*a1 = C.uint32_t(res)
	return res
}

//export sub_4BD420
func sub_4BD420(a1 *C.nox_audio_sample_cache_t, a2 C.int) *C.uint32_t {
	list := unsafe.Pointer(&a1.list)
	for it := ldPtr(list, 0); it != list; it = ldPtr(it, 0) {
		if ldU32(it, 16) == uint32(a2) && ldU32(it, 20) != 0 {
			return (*C.uint32_t)(it)
		}
	}
	return nil
}

//export sub_4BD650
func sub_4BD650(a1 C.int) C.int {
	p := intPtr(a1)
	stU32(p, 12, ldU32(p, 12)+1)
	return a1
}

//export sub_4BD660
func sub_4BD660(a1 C.int) C.int {
	p := intPtr(a1)
	res := C.int(ldU32(p, 12) - 1)
	stU32(p, 12, uint32(res))
	if res < 0 {
		stU32(p, 12, 0)
	}
	return res
}

//export sub_4BD680
func sub_4BD680(a1 C.int) C.int {
	return C.int(ldU32(intPtr(a1), 12))
}

//export sub_4BD710
func sub_4BD710(a1 C.int) C.int {
	return a1 + 24
}

//export sub_4BDB20
func sub_4BDB20(a1 C.int) C.int {
	p := intPtr(a1)
	stU32(p, 124, ldU32(p, 124)|0x10)
	return a1
}

//export sub_4BDB30
func sub_4BDB30(a1 C.int) C.int {
	p := intPtr(a1)
	stU32(p, 124, ldU32(p, 124)&0xFFFFFFEF)
	return a1
}

//export sub_4BDC00
func sub_4BDC00(a1 C.int) C.int {
	p := intPtr(a1)
	stU32(p, 8, 0)
	stU32(p, 4, 0)
	return a1
}

//export sub_4BDDA0
func sub_4BDDA0() C.int { return 1 }

//export sub_4BE320
func sub_4BE320() C.int { return 1 }

// tradeIndex is the index of a2 in the 32 items at a1+8, or 32.
func tradeIndex(a1, a2 C.int) int {
	p := intPtr(a1)
	for i := 0; i < 32; i++ {
		if ldU32(p, 8+4*i) == uint32(a2) {
			return i
		}
	}
	return 32
}

//export sub_4C1710
func sub_4C1710(a1, a2 C.int) C.int {
	p := intPtr(a1)
	i := tradeIndex(a1, a2)
	if i == 32 {
		return 32
	}
	res := C.int(i)
	// Removes the item: moves the ones after it down. It returns the last one moved.
	for ; i < 31; i++ {
		res = C.int(ldU32(p, 8+4*(i+1)))
		stU32(p, 8+4*i, uint32(res))
	}
	stU32(p, 132, 0)
	return res
}

//export sub_4C1760
func sub_4C1760(a1, a2 C.int) C.int {
	if ldU32(intPtr(a1), 4) == 0 {
		return 0
	}
	return C.int(bool2int(tradeIndex(a1, a2) < 32))
}

//export sub_4C18E0
func sub_4C18E0(a1 C.int, a2 *C.uint32_t) C.int {
	p := unsafe.Pointer(a2)
	if ldU32(p, 4) == 0 {
		return 1
	}
	obj := ldPtr(p, 0)
	if ldU32(obj, 108) != uint32(a1) || ldU32(obj, 112)&0x13001000 != 0 {
		return 0
	}
	return 1
}

//export sub_4C24A0
func sub_4C24A0() C.int { return 1 }

//export sub_4C2BD0
func sub_4C2BD0() C.int { return 0 }

//export sub_4C2BE0
func sub_4C2BE0() C.int { return 1 }

//export sub_4C3210
func sub_4C3210(a1 C.int) C.int {
	stU32(intPtr(a1), 8, 0)
	return a1
}

//export sub_4CAF80
func sub_4CAF80(a1, a2, a3, a4 C.int) C.int {
	if a2 == 16416 && a3 >= 0 && a3 <= 100 {
		stU32(intPtr(a1), 32, uint32(a3))
	}
	return 0
}

//export nox_xxx_updDrawUndeadKiller_4CCCF0
func nox_xxx_updDrawUndeadKiller_4CCCF0() C.int { return 1 }
