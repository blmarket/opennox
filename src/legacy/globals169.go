package legacy

/*
#include <stdint.h>
extern uint32_t dword_5d4594_2488604;
extern uint32_t dword_5d4594_2488608;
void nox_xxx_collideFist_4EADF0(int a1, int a2);
void nox_xxx_collideUndeadKiller_4EBD40(int a1, int a2, int a3);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the ranks of the scores, the unlinks of the effects, and the lists of the objects
// of collides or updates, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

//export sub_46FF70
func sub_46FF70(a1 C.int) C.char {
	// The rank of the score a1 among the scores (at 0 of the entries of 56 bytes at 1087252, of
	// their count at 1090116): of the higher ones, or of the lower ones of the flag 1024 (of the
	// unsigned compares of the C code).
	v1 := uint8(1)
	low := nox_common_gameFlags_check_40A5C0(1024)
	for i, n := uintptr(0), uintptr(memmap.Uint8(0x5D4594, 1090116)); i < n; i++ {
		v := memmap.Uint32(0x5D4594, 1087252+56*i)
		if (!low && v > uint32(a1)) || (low && v < uint32(a1)) {
			v1++
		}
	}
	return C.char(v1)
}

//export sub_495B50
func sub_495B50(a1p unsafe.Pointer) {
	// Unlinks the effect a1p from its lists: of the previous and next at 72 and 76 (of the head at
	// 1203872), and at 64 and 68 (of the head at 456 of its owner at 60).
	p := a1p
	if p == nil {
		return
	}
	if v2 := ldPtr(p, 72); v2 != nil {
		stU32(v2, 76, ldU32(p, 76))
	}
	if v3 := ldPtr(p, 76); v3 != nil {
		stU32(v3, 72, ldU32(p, 72))
	} else {
		*memmap.PtrUint32(0x5D4594, 1203872) = ldU32(p, 72)
	}
	v4, v5 := ldPtr(p, 64), ldPtr(p, 60)
	if v4 != nil {
		stU32(v4, 68, ldU32(p, 68))
	}
	if v6 := ldPtr(p, 68); v6 != nil {
		stU32(v6, 64, ldU32(p, 64))
	} else {
		stU32(v5, 456, ldU32(p, 64))
	}
}

//export nox_xxx_unitHasCollideOrUpdateFn_537610
func nox_xxx_unitHasCollideOrUpdateFn_537610(a1p *nox_object_t) C.char {
	// Adds the object a1p (of an update at 744, or a collide at 696 of no flag 0x40 at 16) to the
	// list (of its next at 460 and flag 1 at 464, of the first and last at 2488604 and 2488608), of
	// the flag 4 at 16, if not of the class 0x400000 or of the flag 8 at 16, or of the classes
	// 0xE080, of the collides of the fists and the undead killers, or of the spikes; of the classes
	// 0x2008, the paths of the AI are of the objects again. Its result is the low byte of the last
	// value of the C code.
	p := unsafe.Pointer(a1p)
	v1 := ldU32(p, 744)
	if v1 == 0 {
		if v1 = ldU32(p, 696); v1 == 0 || ldU8(p, 16)&0x40 != 0 {
			return C.char(uint8(v1))
		}
	}
	v2 := ldU32(p, 8)
	ok := v2&0x400000 == 0 && ldU8(p, 16)&8 == 0
	if !ok {
		v3 := uint32(nox_xxx_getNameId_4E3AA0(internCStr("Spike")))
		v1 = uint32(nox_xxx_getNameId_4E3AA0(internCStr("PeriodicSpike")))
		v2 = ldU32(p, 8)
		v4 := ldPtr(p, 696)
		v5 := uint32(ldU16(p, 4))
		ok = v2&0xE080 != 0 || v4 == unsafe.Pointer(C.nox_xxx_collideFist_4EADF0) ||
			v4 == unsafe.Pointer(C.nox_xxx_collideUndeadKiller_4EBD40) || v5 == v3 || v5 == v1
	}
	if !ok || ldU8(p, 16)&4 == 0 {
		return C.char(uint8(v1))
	}
	if v2&0x2008 != 0 {
		sub_50B500()
	}
	nullsub_30(C.uint32_t(uintptr(p)))
	b := ldU8(p, 464)
	if b&1 == 0 {
		if last := intPtr(C.int(C.dword_5d4594_2488608)); last != nil {
			stU32(last, 460, uint32(uintptr(p)))
		} else {
			C.dword_5d4594_2488604 = C.uint32_t(uintptr(p))
		}
		C.dword_5d4594_2488608 = C.uint32_t(uintptr(p))
		b |= 1
		stU32(p, 460, 0)
		*(*uint8)(unsafe.Add(p, 464)) = b
	}
	return C.char(b)
}
