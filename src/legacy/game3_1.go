package legacy

import "unsafe"

// Functions of GAME3_1.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func sub_4BC720(a1 int32) int32 {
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
	return int32(uintptr(unsafe.Pointer(typ)))
}

func nox_xxx_updDrawMonsterGen_4BC920() int32 { return 1 }

func sub_4BD2E0(a1 **uint32) *uint32 {
	// Takes the first chunk of the free list; the data is after the link.
	res := *a1
	if res != nil {
		*a1 = (*uint32)(*(*unsafe.Pointer)(unsafe.Pointer(res)))
		res = &unsafe.Slice(res, 2)[1]
	}
	return res
}

func sub_4BD300(a1 *uint32, a2 int32) int32 {
	// Puts the chunk with the data at a2 back into the free list.
	res := a2 - 4
	*(*uint32)(intPtr(res)) = uint32(*a1)
	*a1 = uint32(res)
	return res
}

func sub_4BD420(a1 *nox_audio_sample_cache_t, a2 int32) *uint32 {
	type audioCacheEntry struct {
		_      [16]byte
		ID     uint32
		Active uint32
	}
	list := unsafe.Pointer(&a1.list)
	for it := *(*unsafe.Pointer)(list); it != list; it = *(*unsafe.Pointer)(it) {
		e := (*audioCacheEntry)(it)
		if e.ID == uint32(a2) && e.Active != 0 {
			return (*uint32)(it)
		}
	}
	return nil
}

type refCountRec struct {
	_     [12]byte
	Count int32
}

func sub_4BD650(a1 int32) int32 {
	(*refCountRec)(intPtr(a1)).Count++
	return a1
}

func sub_4BD660(a1 int32) int32 {
	r := (*refCountRec)(intPtr(a1))
	res := r.Count - 1
	r.Count = res
	if res < 0 {
		r.Count = 0
	}
	return int32(res)
}

func sub_4BD680(a1 int32) int32 {
	return int32((*refCountRec)(intPtr(a1)).Count)
}

func sub_4BD710(a1 int32) int32 {
	return a1 + 24
}

func sub_4BDB20(a1 int32) int32 {
	(*nox_audio_voice_t)(intPtr(a1)).field_124 |= 0x10
	return a1
}

func sub_4BDB30(a1 int32) int32 {
	(*nox_audio_voice_t)(intPtr(a1)).field_124 &^= 0x10
	return a1
}

func sub_4BDC00(a1 int32) int32 {
	type voiceRangeRec struct {
		_    uint32
		A, B uint32
	}
	r := (*voiceRangeRec)(intPtr(a1))
	r.B = 0
	r.A = 0
	return a1
}

func sub_4BDDA0() int32 { return 1 }

func sub_4BE320() int32 { return 1 }

// tradeIndex is the index of a2 in the 32 items at a1+8, or 32.
func tradeIndex(a1, a2 int32) int {
	entry := (*shopGridSlot281)(intPtr(a1))
	for i := 0; i < 32; i++ {
		if entry.Items[i] == uint32(a2) {
			return i
		}
	}
	return 32
}

func sub_4C1710(a1, a2 int32) int32 {
	entry := (*shopGridSlot281)(intPtr(a1))
	i := tradeIndex(a1, a2)
	if i == 32 {
		return 32
	}
	res := int32(i)
	// Removes the item: moves the ones after it down. It returns the last one moved.
	for ; i < 31; i++ {
		res = int32(entry.Items[i+1])
		entry.Items[i] = uint32(res)
	}
	entry.Items[31] = 0
	return res
}

func sub_4C1760(a1, a2 int32) int32 {
	if (*shopGridSlot281)(intPtr(a1)).Count == 0 {
		return 0
	}
	return bool2Cint(tradeIndex(a1, a2) < 32)
}

func sub_4C18E0(a1 int32, a2 *uint32) int32 {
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

func sub_4C24A0() int32 { return 1 }

func sub_4C2BD0() int32 { return 0 }

func sub_4C2BE0() int32 { return 1 }

func sub_4C3210(a1 int32) int32 {
	type slotClearRec struct {
		_      [8]byte
		Field8 uint32
	}
	(*slotClearRec)(intPtr(a1)).Field8 = 0
	return a1
}

func sub_4CAF80(a1, a2, a3, a4 int32) int32 {
	type sliderRec struct {
		_     [32]byte
		Value uint32
	}
	if a2 == 16416 && a3 >= 0 && a3 <= 100 {
		(*sliderRec)(intPtr(a1)).Value = uint32(a3)
	}
	return 0
}

func nox_xxx_updDrawUndeadKiller_4CCCF0() int32 { return 1 }
