package legacy

import "unsafe"

// Functions of GAME2.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

func nox_xxx_wndProc_44E6E0(a1, a2, a3, a4 int32) int32 {
	return bool2Cint(a2 == 23)
}

func sub_44E8D0() int32 { return 1 }

func sub_450960(a1, a2 unsafe.Pointer) int32 {
	// Compares for qsort, in decreasing order of the field at 12.
	type sortKey12Game2 struct {
		_   [12]byte
		Key uint32
	}
	v2, v3 := (*sortKey12Game2)(a1).Key, (*sortKey12Game2)(a2).Key
	if v2 == v3 {
		return 0
	}
	if v2 < v3 {
		return 1
	}
	return -1
}

func sub_4526D0(a1 int32) int32 {
	(*soundInstance)(u32Ptr(uint32((*nox_audio_voice_t)(intPtr(a1)).field_152))).State = 4
	return 0
}

func sub_452E90(a1 *uint32, a2 int32) int32 {
	ref := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 3)
	ref[0] = uint32(a2)
	if a2 == 0 {
		return 0
	}
	inst := (*soundInstance)(intPtr(a2))
	ref[1] = inst.ID
	ref[2] = *(*uint32)(unsafe.Pointer(&inst.Event))
	return int32(ref[2])
}

func sub_452EB0(a1 *int32) int32 {
	ref := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 3)
	p := intPtr(int32(ref[0]))
	if p != nil {
		inst := (*soundInstance)(p)
		if ref[2] != *(*uint32)(unsafe.Pointer(&inst.Event)) || ref[1] != inst.ID {
			ref[0] = 0
			return 0
		}
	}
	return int32(ref[0])
}

func sub_452F10(a1, a2 int32) uint32 {
	v := min(max(a2, 0), 100)
	return uint32(uint32(163*v) * ((*soundInstance)(intPtr(a1)).Event.Volume.Current >> 16) >> 14)
}

func sub_452FA0(a1 int32) int32 {
	v := min(max(a1, -50), 50)
	return v*8192/50 + 8192
}

func sub_453620(a1 *uint8, a2 int8, a3 int32) *uint8 {
	if a3 != 0 {
		*a1 |= uint8(a2)
	} else {
		*a1 &^= uint8(a2)
	}
	return a1
}

func sub_453640(a1 *uint32, a2, a3 int32) *uint32 {
	if a3 != 0 {
		*a1 |= uint32(a2)
	} else {
		*a1 &^= uint32(a2)
	}
	return a1
}

// bitArrayWord is the word of the bit a2 in the array at a1: by the low byte of a2/32, as in C.
func bitArrayWord(a1, a2 int32) *uint32 {
	return &unsafe.Slice((*uint32)(intPtr(a1)), 256)[uint8(a2/32)]
}

// bitArrayMask is the mask of the bit a2 in its word. The C code shifts by a2%32, below 0 for a2
// below 0, which x86 takes modulo 32.
func bitArrayMask(a2 int32) uint32 {
	return 1 << (uint32(a2) & 31)
}

func sub_453FA0(a1, a2, a3 int32) int32 {
	w, m := bitArrayWord(a1, a2), bitArrayMask(a2)
	if a3 != 0 {
		*w |= m
		return int32(m)
	}
	*w &= ^m
	return int32(^m)
}

func sub_454000(a1, a2 int32) int32 {
	return bool2Cint(*bitArrayWord(a1, a2)&bitArrayMask(a2) != 0)
}

func sub_459DB0(dr *nox_drawable) int32 {
	p := unsafe.Pointer(dr)
	return bool2Cint(uint32(AsDrawableP(p).ObjClass)&0x400000 != 0 && uint8(AsDrawableP(p).ObjSubClass)&8 != 0)
}

func sub_45A010(dr *nox_drawable) *nox_drawable {
	return dr.field_104
}

func nox_drawable_next_45A070(a1 *nox_drawable) *nox_drawable {
	if a1 == nil {
		return nil
	}
	return (*nox_drawable)(unsafe.Pointer(AsDrawableP(unsafe.Pointer(a1)).NextPtr))
}

func nox_xxx_spriteSetActiveMB_45A990_drawable(a1 int32) int32 {
	AsDrawableP(intPtr(a1)).ObjFlags |= 4
	return a1
}

func nox_xxx_spriteSetFrameMB_45AB80(a1, a2 int32) int32 {
	p := intPtr(a1)
	if uint8(AsDrawableP(p).ObjClass)&2 == 0 || uint32(AsDrawableP(p).ObjSubClass)&0x40000 == 0 || AsDrawableP(p).AnimInd != 8 {
		AsDrawableP(p).Field_78 = AsDrawableP(p).AnimFrameSlave
		AsDrawableP(p).AnimFrameSlave = uint32(a2)
	}
	return a1
}

func nox_xxx_book_45BD30(a1, a2 int32) int32 { return 1 }

func nox_xxx_quickbarButtonBookDraw_45EF30() int32 { return 1 }

func sub_45EF40() int32 { return 0 }

func sub_45F500(a1, a2 int32) int32 {
	// The icon list can extend beyond the five inline slots.
	bar := (*quickBar)(intPtr(a2))
	icons := unsafe.Slice(&bar.Icons[0], int(a1)+1)
	return int32((AsWindowP(u32Ptr(icons[a1])).DrawData().Field0 >> 1) & 1)
}

func nox_xxx_quickbar_45F8D0(a1, a2, a3, a4 int32) int32 {
	return bool2Cint(a2 != 8 && a2 != 12 && a2 != 16)
}
