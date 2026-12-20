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
	type monsterGenType struct {
		_ [27]byte
		A uint8
		_ [4]byte
		B uint8
	}
	type monsterGenRec struct {
		_     [304]byte
		Type  *monsterGenType
		_     [124]byte
		Value uint32
	}
	r := (*monsterGenRec)(intPtr(a1))
	typ := r.Type
	r.Value = uint32(typ.A) * (uint32(typ.B) + 1)
	return C.int(uintptr(unsafe.Pointer(typ)))
}

//export nox_xxx_updDrawMonsterGen_4BC920
func nox_xxx_updDrawMonsterGen_4BC920() C.int { return 1 }

//export sub_4BD2E0
func sub_4BD2E0(a1 **C.uint32_t) *C.uint32_t {
	// Takes the first chunk of the free list; the data is after the link.
	res := *a1
	if res != nil {
		*a1 = (*C.uint32_t)(*(*unsafe.Pointer)(unsafe.Pointer(res)))
		res = &unsafe.Slice(res, 2)[1]
	}
	return res
}

//export sub_4BD300
func sub_4BD300(a1 *C.uint32_t, a2 C.int) C.int {
	// Puts the chunk with the data at a2 back into the free list.
	res := a2 - 4
	*(*uint32)(intPtr(res)) = uint32(*a1)
	*a1 = C.uint32_t(res)
	return res
}

//export sub_4BD420
func sub_4BD420(a1 *C.nox_audio_sample_cache_t, a2 C.int) *C.uint32_t {
	type audioCacheEntry struct {
		_      [16]byte
		ID     uint32
		Active uint32
	}
	list := unsafe.Pointer(&a1.list)
	for it := *(*unsafe.Pointer)(list); it != list; it = *(*unsafe.Pointer)(it) {
		e := (*audioCacheEntry)(it)
		if e.ID == uint32(a2) && e.Active != 0 {
			return (*C.uint32_t)(it)
		}
	}
	return nil
}

type refCountRec struct {
	_     [12]byte
	Count int32
}

//export sub_4BD650
func sub_4BD650(a1 C.int) C.int {
	(*refCountRec)(intPtr(a1)).Count++
	return a1
}

//export sub_4BD660
func sub_4BD660(a1 C.int) C.int {
	r := (*refCountRec)(intPtr(a1))
	res := r.Count - 1
	r.Count = res
	if res < 0 {
		r.Count = 0
	}
	return C.int(res)
}

//export sub_4BD680
func sub_4BD680(a1 C.int) C.int {
	return C.int((*refCountRec)(intPtr(a1)).Count)
}

//export sub_4BD710
func sub_4BD710(a1 C.int) C.int {
	return a1 + 24
}

//export sub_4BDB20
func sub_4BDB20(a1 C.int) C.int {
	(*C.nox_audio_voice_t)(intPtr(a1)).field_124 |= 0x10
	return a1
}

//export sub_4BDB30
func sub_4BDB30(a1 C.int) C.int {
	(*C.nox_audio_voice_t)(intPtr(a1)).field_124 &^= 0x10
	return a1
}

//export sub_4BDC00
func sub_4BDC00(a1 C.int) C.int {
	type voiceRangeRec struct {
		_    uint32
		A, B uint32
	}
	r := (*voiceRangeRec)(intPtr(a1))
	r.B = 0
	r.A = 0
	return a1
}

//export sub_4BDDA0
func sub_4BDDA0() C.int { return 1 }

//export sub_4BE320
func sub_4BE320() C.int { return 1 }

// tradeIndex is the index of a2 in the 32 items at a1+8, or 32.
func tradeIndex(a1, a2 C.int) int {
	entry := (*shopGridSlot281)(intPtr(a1))
	for i := 0; i < 32; i++ {
		if entry.Items[i] == uint32(a2) {
			return i
		}
	}
	return 32
}

//export sub_4C1710
func sub_4C1710(a1, a2 C.int) C.int {
	entry := (*shopGridSlot281)(intPtr(a1))
	i := tradeIndex(a1, a2)
	if i == 32 {
		return 32
	}
	res := C.int(i)
	// Removes the item: moves the ones after it down. It returns the last one moved.
	for ; i < 31; i++ {
		res = C.int(entry.Items[i+1])
		entry.Items[i] = uint32(res)
	}
	entry.Items[31] = 0
	return res
}

//export sub_4C1760
func sub_4C1760(a1, a2 C.int) C.int {
	if (*shopGridSlot281)(intPtr(a1)).Count == 0 {
		return 0
	}
	return C.int(bool2int(tradeIndex(a1, a2) < 32))
}

//export sub_4C18E0
func sub_4C18E0(a1 C.int, a2 *C.uint32_t) C.int {
	type shopItemSlot struct {
		Draw   unsafe.Pointer
		Active uint32
	}
	slot := (*shopItemSlot)(unsafe.Pointer(a2))
	if slot.Active == 0 {
		return 1
	}
	obj := slot.Draw
	if AsDrawableP(obj).TypeIDVal != uint32(a1) || uint32(AsDrawableP(obj).ObjClass)&0x13001000 != 0 {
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
	type slotClearRec struct {
		_      [8]byte
		Field8 uint32
	}
	(*slotClearRec)(intPtr(a1)).Field8 = 0
	return a1
}

//export sub_4CAF80
func sub_4CAF80(a1, a2, a3, a4 C.int) C.int {
	type sliderRec struct {
		_     [32]byte
		Value uint32
	}
	if a2 == 16416 && a3 >= 0 && a3 <= 100 {
		(*sliderRec)(intPtr(a1)).Value = uint32(a3)
	}
	return 0
}

//export nox_xxx_updDrawUndeadKiller_4CCCF0
func nox_xxx_updDrawUndeadKiller_4CCCF0() C.int { return 1 }
