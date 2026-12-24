package legacy

/*
#include <stdint.h>
#include <stddef.h>
#include <string.h>
#include "defs.h"
*/
import "C"
import (
	"unsafe"
)

// rw255 reads (or writes) the n bytes at p of the crypt file: 1, or 0 of a fail.
func rw255(p unsafe.Pointer, n C.size_t) C.size_t {
	return nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(p), n, nil, 0)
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
