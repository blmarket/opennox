package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

// Functions of GAME2.c, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

//export nox_xxx_wndProc_44E6E0
func nox_xxx_wndProc_44E6E0(a1, a2, a3, a4 C.int) C.int {
	return C.int(bool2int(a2 == 23))
}

//export sub_44E8D0
func sub_44E8D0() C.int { return 1 }

//export sub_450960
func sub_450960(a1, a2 unsafe.Pointer) C.int {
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

//export sub_4526D0
func sub_4526D0(a1 C.int) C.int {
	(*soundInstance)(u32Ptr(uint32((*C.nox_audio_voice_t)(intPtr(a1)).field_152))).State = 4
	return 0
}

//export sub_452E90
func sub_452E90(a1 *C.uint32_t, a2 C.int) C.int {
	ref := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 3)
	ref[0] = uint32(a2)
	if a2 == 0 {
		return 0
	}
	inst := (*soundInstance)(intPtr(a2))
	ref[1] = inst.ID
	ref[2] = *(*uint32)(unsafe.Pointer(&inst.Event))
	return C.int(ref[2])
}

//export sub_452EB0
func sub_452EB0(a1 *C.int) C.int {
	ref := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), 3)
	p := intPtr(C.int(ref[0]))
	if p != nil {
		inst := (*soundInstance)(p)
		if ref[2] != *(*uint32)(unsafe.Pointer(&inst.Event)) || ref[1] != inst.ID {
			ref[0] = 0
			return 0
		}
	}
	return C.int(ref[0])
}

//export sub_452F10
func sub_452F10(a1, a2 C.int) C.uint {
	v := min(max(a2, 0), 100)
	return C.uint(uint32(163*v) * ((*soundInstance)(intPtr(a1)).Event.Volume.Current >> 16) >> 14)
}

//export sub_452FA0
func sub_452FA0(a1 C.int) C.int {
	v := min(max(a1, -50), 50)
	return v*8192/50 + 8192
}

//export sub_453620
func sub_453620(a1 *C.uint8_t, a2 C.char, a3 C.int) *C.uint8_t {
	if a3 != 0 {
		*a1 |= C.uint8_t(a2)
	} else {
		*a1 &^= C.uint8_t(a2)
	}
	return a1
}

//export sub_453640
func sub_453640(a1 *C.uint32_t, a2, a3 C.int) *C.uint32_t {
	if a3 != 0 {
		*a1 |= C.uint32_t(a2)
	} else {
		*a1 &^= C.uint32_t(a2)
	}
	return a1
}

// bitArrayWord is the word of the bit a2 in the array at a1: by the low byte of a2/32, as in C.
func bitArrayWord(a1, a2 C.int) *uint32 {
	return &unsafe.Slice((*uint32)(intPtr(a1)), 256)[uint8(a2/32)]
}

// bitArrayMask is the mask of the bit a2 in its word. The C code shifts by a2%32, below 0 for a2
// below 0, which x86 takes modulo 32.
func bitArrayMask(a2 C.int) uint32 {
	return 1 << (uint32(a2) & 31)
}

//export sub_453FA0
func sub_453FA0(a1, a2, a3 C.int) C.int {
	w, m := bitArrayWord(a1, a2), bitArrayMask(a2)
	if a3 != 0 {
		*w |= m
		return C.int(m)
	}
	*w &= ^m
	return C.int(^m)
}

//export sub_454000
func sub_454000(a1, a2 C.int) C.int {
	return C.int(bool2int(*bitArrayWord(a1, a2)&bitArrayMask(a2) != 0))
}

//export sub_459DB0
func sub_459DB0(dr *C.nox_drawable) C.int {
	p := unsafe.Pointer(dr)
	return C.int(bool2int(uint32(AsDrawableP(p).ObjClass)&0x400000 != 0 && uint8(AsDrawableP(p).ObjSubClass)&8 != 0))
}

//export sub_45A010
func sub_45A010(dr *C.nox_drawable) *C.nox_drawable {
	return dr.field_104
}

//export nox_drawable_next_45A070
func nox_drawable_next_45A070(a1 *C.nox_drawable) *C.nox_drawable {
	if a1 == nil {
		return nil
	}
	return (*C.nox_drawable)(unsafe.Pointer(AsDrawableP(unsafe.Pointer(a1)).NextPtr))
}

//export nox_xxx_spriteSetActiveMB_45A990_drawable
func nox_xxx_spriteSetActiveMB_45A990_drawable(a1 C.int) C.int {
	AsDrawableP(intPtr(a1)).ObjFlags |= 4
	return a1
}

//export nox_xxx_spriteSetFrameMB_45AB80
func nox_xxx_spriteSetFrameMB_45AB80(a1, a2 C.int) C.int {
	p := intPtr(a1)
	if uint8(AsDrawableP(p).ObjClass)&2 == 0 || uint32(AsDrawableP(p).ObjSubClass)&0x40000 == 0 || AsDrawableP(p).AnimInd != 8 {
		AsDrawableP(p).Field_78 = AsDrawableP(p).AnimFrameSlave
		AsDrawableP(p).AnimFrameSlave = uint32(a2)
	}
	return a1
}

//export nox_xxx_book_45BD30
func nox_xxx_book_45BD30(a1, a2 C.int) C.int { return 1 }

//export nox_xxx_quickbarButtonBookDraw_45EF30
func nox_xxx_quickbarButtonBookDraw_45EF30() C.int { return 1 }

//export sub_45EF40
func sub_45EF40() C.int { return 0 }

//export sub_45F500
func sub_45F500(a1, a2 C.int) C.int {
	// The icon list can extend beyond the five inline slots.
	bar := (*quickBar)(intPtr(a2))
	icons := unsafe.Slice(&bar.Icons[0], int(a1)+1)
	return C.int((AsWindowP(u32Ptr(icons[a1])).DrawData().Field0 >> 1) & 1)
}

//export nox_xxx_quickbar_45F8D0
func nox_xxx_quickbar_45F8D0(a1, a2, a3, a4 C.int) C.int {
	return C.int(bool2int(a2 != 8 && a2 != 12 && a2 != 16))
}
