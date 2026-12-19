package legacy

/*
#include <stdint.h>
#include <stddef.h>
#include <string.h>
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the reads and the writes (of the crypt file) of the handlers of the scripts, of the
// tables of the spells and of the abilities, of the arguments of the actions, and of the tiles,
// ported to Go. They keep their C names and signatures, for the C code that calls them. They read
// (or write) the crypt file with nox_xxx_fileReadWrite_426AC0_file3_fread, of its results ignored
// as in the C code (but of the ones they return).

// rw255 reads (or writes) the n bytes at p of the crypt file: 1, or 0 of a fail.
func rw255(p unsafe.Pointer, n C.size_t) C.size_t {
	return nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(p), n, nil, 0)
}

//export nox_xxx_xferReadScriptHandler_4F5580
func nox_xxx_xferReadScriptHandler_4F5580(a1 C.int, a2 *C.char) C.int {
	// Reads (or writes) the handler of a script at a1, of the version 1 (0 of the versions past
	// it): of the reads, of the size of its name (0 of 1024 and more) and of its name (of none of
	// a size of 0), copied to a2 of the flags 0x600000, else of its index (of the scripts, -1 of
	// none) set at 4 of a1; of the writes, of the name a2 of the flags 0x600000, else of the name
	// of the index at 4 of a1 (of a size of 0 of none of them, or of -1); then of the word at a1.
	v6 := C.int(1)
	rw255(unsafe.Pointer(&v6), 2)
	if int16(v6) > 1 {
		return 0
	}
	// The size (of 0 before the reads: of stack garbage in the C code, of no reads that fail of
	// the tests).
	var v5 C.size_t
	if nox_crypt_IsReadOnly() == 1 {
		rw255(unsafe.Pointer(&v5), 4)
		if v5 >= 0x400 {
			return 0
		}
		// The name (zeroed: of its terminator past the bytes read).
		var v7 [1024]C.char
		rw255(unsafe.Pointer(&v7[0]), v5)
		if v5 != 0 {
			if nox_common_gameFlags_check_40A5C0(0x600000) {
				C.strcpy(a2, &v7[0])
			} else {
				(*[2]uint32)(intPtr(a1))[1] = uint32(nox_script_indexByEvent(&v7[0]))
			}
		}
	} else {
		done := false
		if nox_common_gameFlags_check_40A5C0(0x600000) {
			if a2 != nil {
				v5 = C.strlen(a2)
				rw255(unsafe.Pointer(&v5), 4)
				rw255(unsafe.Pointer(a2), v5)
				done = true
			}
		} else if v4 := C.int((*[2]uint32)(intPtr(a1))[1]); v4 != -1 {
			// (The names of the scripts are never of none.)
			if name := nox_script_callbackName(int(v4)); name != nil {
				v5 = C.strlen(name)
				rw255(unsafe.Pointer(&v5), 4)
				rw255(unsafe.Pointer(name), v5)
				done = true
			}
		}
		if !done {
			v5 = 0
			rw255(unsafe.Pointer(&v5), 4)
		}
	}
	rw255(intPtr(a1), 4)
	return 1
}

//export sub_460A10
func sub_460A10(a1, a2, a3 C.int, a4 C.char) C.int {
	// Reads (or writes) the table a1 of a2 rows (of 40 bytes) of a3 entries (of 8 bytes) of the
	// ids of the spells (a4 of none of 0) or of the abilities: of the reads, of the sizes of their
	// names (a byte) and of their names, of their ids (0 of none) set at 0 of the entries; of the
	// writes, of the names of their ids (of the sizes of the low bytes of their lengths); then of
	// the bytes at 4 of the entries. Its result is 1.
	// The size (of its low byte only) and the name of the reads, of the ones of the entry before
	// of the reads that fail (of stack garbage in the C code before the first: of no reads that
	// fail of the tests of the first name).
	type spellSlot255 struct {
		ID   uint32
		Flag byte
		_    [3]byte
	}
	type spellRow255 struct {
		Slots [5]spellSlot255
	}
	var v10 C.int
	var v13 [256]C.char
	if a2 <= 0 || a3 <= 0 {
		return 1
	}
	rows := unsafe.Slice((*spellRow255)(intPtr(a1)), int(a2))
	for rIdx := range rows {
		slots := unsafe.Slice(&rows[rIdx].Slots[0], int(a3))
		for cIdx := range slots {
			sl := &slots[cIdx]
			if nox_crypt_IsReadOnly() == 1 {
				rw255(unsafe.Pointer(&v10), 1)
				rw255(unsafe.Pointer(&v13[0]), C.size_t(uint8(v10)))
				v13[uint8(v10)] = 0
				if a4 != 0 {
					sl.ID = uint32(nox_xxx_spellNameToN_4243F0(&v13[0]))
				} else {
					sl.ID = uint32(nox_xxx_abilityNameToN_424D80(&v13[0]))
				}
			} else {
				var v6 *C.char
				var v9 C.size_t
				if a4 != 0 {
					*(*uint8)(unsafe.Pointer(&v10)) = uint8(C.strlen(nox_xxx_spellNameByN_424870(int(int32(sl.ID)))))
					rw255(unsafe.Pointer(&v10), 1)
					v9 = C.size_t(uint8(v10))
					v6 = nox_xxx_spellNameByN_424870(int(int32(sl.ID)))
				} else {
					*(*uint8)(unsafe.Pointer(&v10)) = uint8(C.strlen(nox_xxx_abilityGetName_425250(int(int32(sl.ID)))))
					rw255(unsafe.Pointer(&v10), 1)
					v9 = C.size_t(uint8(v10))
					v6 = nox_xxx_abilityGetName_425250(int(int32(sl.ID)))
				}
				rw255(unsafe.Pointer(v6), v9)
			}
			rw255(unsafe.Pointer(&sl.Flag), 1)
		}
	}
	return 1
}

//export sub_52A440
func sub_52A440(a1, a2, a3 C.int) C.int {
	// Reads (or writes) the action a2 of the crypt file: of the size of its name (a byte, of the
	// low byte of the length of the name of its id, of the table at 261768) and of its name, of
	// its id set (of the name, 0 of none); of the count of its arguments (a byte, of the table at
	// 255604, of 16 bytes per action: the counts, and the kinds of the arguments) and of its
	// arguments (of 8 bytes, at 4 of a2) of their kinds: of 8 bytes (0), of the script ids of the
	// objects (1, at 44 of them) or of the indexes of the waypoints (2, at 0 of them) of the
	// writes (0 of none), else of 4 bytes (1 to 6; 5 of the reads added to a3, of 1 at least), of
	// a byte (7); of the other kinds, its result is the kind; then of the word at 20 of a2 (of its
	// result). a1 is not used.
	p := intPtr(a2)
	act := (*server.AIStackItem)(p)
	var v11 [256]C.char
	C.strcpy(&v11[0], sub_534650(C.int(*(*uint32)(p))))
	// The size and the count (of their low bytes only).
	var v10, v8 C.int
	*(*uint8)(unsafe.Pointer(&v10)) = uint8(C.strlen(&v11[0]))
	rw255(unsafe.Pointer(&v10), 1)
	rw255(unsafe.Pointer(&v11[0]), C.size_t(uint8(v10)))
	v11[uint8(v10)] = 0
	v3 := nox_xxx_actionByName_534670(&v11[0])
	*(*uint32)(p) = uint32(v3)
	*(*uint8)(unsafe.Pointer(&v8)) = memmap.Uint8(0x587000, uintptr(255604+16*v3))
	rw255(unsafe.Pointer(&v8), 1)
	words := (*[1 << 12]uint32)(p)
	for v4 := C.int(0); v4 < C.int(uint8(v8)); v4++ {
		v5 := unsafe.Pointer(&words[1+2*v4])
		result := memmap.Uint32(0x587000, uintptr(255608+4*(uint32(v4)+4**(*uint32)(p))))
		switch result {
		case 0:
			rw255(v5, 8)
		case 1:
			if nox_crypt_IsReadOnly() != 0 {
				rw255(v5, 4)
			} else if v := *(*uint32)(v5); v != 0 {
				rw255(unsafe.Pointer(&AsObjectP(intPtr(C.int(v))).ScriptIDVal), 4)
			} else {
				v9 := C.int(0)
				rw255(unsafe.Pointer(&v9), 4)
			}
		case 2:
			if nox_crypt_IsReadOnly() != 0 {
				rw255(v5, 4)
			} else if v := *(*uint32)(v5); v != 0 {
				rw255(intPtr(C.int(v)), 4)
			} else {
				v9 := C.int(0)
				rw255(unsafe.Pointer(&v9), 4)
			}
		case 3, 4, 6:
			rw255(v5, 4)
		case 5:
			rw255(v5, 4)
			if nox_crypt_IsReadOnly() == 1 {
				nox_xxx_AssignIfGreater_52A420((*C.int)(v5), a3)
			}
		case 7:
			rw255(v5, 1)
		default:
			return C.int(result)
		}
	}
	return C.int(rw255(unsafe.Pointer(&act.Field5), 4))
}

//export nox_xxx_tileReadOne_422A40
func nox_xxx_tileReadOne_422A40(a1 C.int, a2 *C.uint8_t) C.uchar {
	// Reads (or writes) the tile a2 of the crypt file: of its image (a byte), its variation (a
	// short, sign extended), its fields at 8 and 12 (bytes), and of the count of its subtiles (a
	// byte, of the low byte of their count); of the reads, of the subtiles of that count (of the
	// free list) of their fields, in place of its list (the subtiles before are not freed); of
	// the writes, of the fields of its subtiles. Its result is the low byte of the last result of
	// the reads (or the writes) of the subtiles, or 0 of none (of a count read of 0). a1 is not
	// used.
	v2 := unsafe.Pointer(a2)
	// The byte and the short of the reads (of the ones before of the reads that fail).
	b := *(*uint8)(v2)
	rw255(unsafe.Pointer(&b), 1)
	w := (*[3]uint16)(v2)[2]
	*(*uint32)(v2) = uint32(b)
	rw255(unsafe.Pointer(&w), 2)
	b8 := (*[13]uint8)(v2)[8]
	(*[5]uint32)(v2)[1] = uint32(int32(int16(w)))
	b = b8
	rw255(unsafe.Pointer(&b), 1)
	b12 := (*[13]uint8)(v2)[12]
	(*[5]uint32)(v2)[2] = uint32(b)
	b = b12
	rw255(unsafe.Pointer(&b), 1)
	v6 := (*[5]unsafe.Pointer)(v2)[4]
	(*[5]uint32)(v2)[3] = uint32(b)
	var v15 uint8
	for ; v6 != nil; v6 = (*[5]unsafe.Pointer)(v6)[4] {
		v15++
	}
	rw255(unsafe.Pointer(&v15), 1)
	var result C.uchar
	if nox_crypt_IsReadOnly() != 0 {
		(*[5]uint32)(v2)[4] = 0
		v12 := v2
		for v10 := 0; v10 < int(v15); v10++ {
			v13 := nox_xxx_tileListAddNewSubtile_422160(0, 0, 0, 0)
			rw255(unsafe.Pointer(&b), 1)
			v13.image = C.uint32_t(b)
			rw255(unsafe.Pointer(&w), 2)
			v13.variation = C.uint32_t(int32(int16(w)))
			rw255(unsafe.Pointer(&b), 1)
			v13.field_8 = C.uint32_t(b)
			result = C.uchar(rw255(unsafe.Pointer(&b), 1))
			v13.field_12 = C.uint32_t(b)
			(*[5]uint32)(v12)[4] = uint32(uintptr(unsafe.Pointer(v13)))
			v12 = unsafe.Pointer(v13)
		}
	} else {
		for i := (*[5]unsafe.Pointer)(v2)[4]; i != nil; i = (*[5]unsafe.Pointer)(i)[4] {
			b = *(*uint8)(i)
			rw255(unsafe.Pointer(&b), 1)
			w = (*[3]uint16)(i)[2]
			rw255(unsafe.Pointer(&w), 2)
			b = (*[13]uint8)(i)[8]
			rw255(unsafe.Pointer(&b), 1)
			b = (*[13]uint8)(i)[12]
			result = C.uchar(rw255(unsafe.Pointer(&b), 1))
		}
	}
	return result
}
