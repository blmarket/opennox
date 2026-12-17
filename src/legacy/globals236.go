package legacy

/*
#include <string.h>
#include "defs.h"
extern uint32_t dword_5d4594_1570272;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the reads and the writes of the sections of the infos and of the ambient colors of
// the maps, and of the quests of the journal, ported to Go. They keep their C names and
// signatures, for the C code that calls them. They read (or write) the crypt file with
// nox_xxx_fileReadWrite_426AC0_file3_fread, of its results ignored as in the C code.

//export nox_server_mapRWMapInfo_42A6E0
func nox_server_mapRWMapInfo_42A6E0() C.int {
	// Reads (or writes) the section of the infos of the map (at 2408 to 3870) of the version 3 (of
	// none past it): of its fields of the versions 1 and more, of the bytes at 3804 and 3805 of the
	// version 2 (else of 2 and 16 of the reads), and of the strings at 3806 and 3838 (of their sizes
	// of a byte, of the high bytes of their lengths kept) of the version 3 (else of the bytes at
	// 741376 and 741380).
	rw := func(p unsafe.Pointer, n C.size_t) {
		nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(p), n, nil, 0)
	}
	vers := C.int(3)
	rw(unsafe.Pointer(&vers), 2)
	if vers > 3 {
		return 0
	}
	if vers >= 1 {
		rw(memmap.PtrOff(0x973F18, 2408), 64)
		rw(memmap.PtrOff(0x973F18, 2472), 512)
		rw(memmap.PtrOff(0x973F18, 2984), 16)
		rw(memmap.PtrOff(0x973F18, 3000), 64)
		rw(memmap.PtrOff(0x973F18, 3064), 64)
		rw(memmap.PtrOff(0x973F18, 3128), 128)
		rw(memmap.PtrOff(0x973F18, 3256), 128)
		rw(memmap.PtrOff(0x973F18, 3384), 256)
		rw(memmap.PtrOff(0x973F18, 3640), 128)
		rw(memmap.PtrOff(0x973F18, 3768), 32)
		rw(memmap.PtrOff(0x973F18, 3800), 4)
		if vers == 2 {
			rw(memmap.PtrOff(0x973F18, 3804), 1)
			rw(memmap.PtrOff(0x973F18, 3805), 1)
		} else if nox_crypt_IsReadOnly() == 1 {
			*memmap.PtrUint8(0x973F18, 3804) = 2
			*memmap.PtrUint8(0x973F18, 3805) = 16
		}
	}
	if vers < 3 {
		*memmap.PtrUint8(0x973F18, 3806) = memmap.Uint8(0x5D4594, 741376)
		*memmap.PtrUint8(0x973F18, 3838) = memmap.Uint8(0x5D4594, 741380)
	} else {
		for _, off := range [2]uintptr{3806, 3838} {
			s := memmap.PtrOff(0x973F18, off)
			v2 := C.int(C.strlen((*C.char)(s)))
			rw(unsafe.Pointer(&v2), 1)
			rw(s, C.size_t(v2))
			buf := unsafe.Slice((*byte)(s), int(v2)+1)
			buf[v2] = 0
		}
	}
	return 1
}

//export nox_server_mapRWAmbientData_429200
func nox_server_mapRWAmbientData_429200() C.int {
	// Reads (or writes) the section of the ambient color (of 3 values) of the version 1 (of none
	// under it): of the reads, it sets it, and the light color of the client of the flags
	// 0x200002.
	rw := func(p unsafe.Pointer, n C.size_t) {
		nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(p), n, nil, 0)
	}
	v2 := C.int(1)
	rw(unsafe.Pointer(&v2), 2)
	if int16(v2) < 1 {
		return 0
	}
	if nox_crypt_IsReadOnly() != 0 {
		if nox_crypt_IsReadOnly() == 1 {
			var v3 [3]C.int
			rw(unsafe.Pointer(&v3[0]), 4)
			rw(unsafe.Pointer(&v3[1]), 4)
			rw(unsafe.Pointer(&v3[2]), 4)
			sub_469B90(&v3[0])
			if nox_common_gameFlags_check_40A5C0(2097154) {
				sub_4349C0((*C.uint)(unsafe.Pointer(&v3[0])))
			}
		}
		return 1
	}
	v1 := unsafe.Slice((*uint32)(unsafe.Pointer(nox_xxx_getAmbientColor_469BB0())), 3)
	rw(unsafe.Pointer(&v1[0]), 4)
	rw(unsafe.Pointer(&v1[1]), 4)
	rw(unsafe.Pointer(&v1[2]), 4)
	return 1
}

//export sub_500A60
func sub_500A60() C.int {
	// Writes (or reads) the section of the quests of the journal of the version 1 (of none past
	// it): of their count, then of each quest of its name (of its size of a byte), its type, and
	// its value of the types 0 and 1, of the flag 0x800; else of a count of 0.
	rw := func(p unsafe.Pointer, n C.size_t) {
		nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(p), n, nil, 0)
	}
	v5 := C.int(1)
	rw(unsafe.Pointer(&v5), 2)
	if int16(v5) > 1 {
		return 0
	}
	var i C.int
	for v1 := (*C.nox_journalQuest_t)(intPtr(C.int(C.dword_5d4594_1570272))); v1 != nil; v1 = v1.next {
		i++
	}
	if !nox_common_gameFlags_check_40A5C0(2048) {
		i = 0
		rw(unsafe.Pointer(&i), 4)
		return 1
	}
	rw(unsafe.Pointer(&i), 4)
	for j := (*C.nox_journalQuest_t)(intPtr(C.int(C.dword_5d4594_1570272))); j != nil; j = j.next {
		v6 := C.uchar(C.strlen(&j.name[0]))
		rw(unsafe.Pointer(&v6), 1)
		rw(unsafe.Pointer(&j.name[0]), C.size_t(v6))
		rw(unsafe.Pointer(&j._type), 4)
		if v3 := j._type; v3 == 0 || v3 == 1 {
			rw(unsafe.Pointer(&j.value), 4)
		}
	}
	return 1
}

//export sub_500B70
func sub_500B70() C.int {
	// Reads the section of the quests of the journal of the version 1 (of none past it), after the
	// deletes of all of them: of their count, then of each quest of its name (of its size of a
	// byte), its type, and its value of the types 0 (of an int) and 1 (of a bool) that it sets.
	rw := func(p unsafe.Pointer, n C.size_t) {
		nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(p), n, nil, 0)
	}
	sub_5007E0(internCStr("*:*"))
	v3 := C.int(1)
	rw(unsafe.Pointer(&v3), 2)
	if int16(v3) > 1 {
		return 0
	}
	// The values of the reads, of the previous ones kept of the reads past the end of the file (of
	// zeroes of none, of stack garbage in the C code).
	var (
		v2     C.uchar
		v4     C.uint
		v5     C.int
		v6, v7 C.int
		v8     [256]C.char
	)
	rw(unsafe.Pointer(&v4), 4)
	for i := C.uint(0); i < v4; i++ {
		rw(unsafe.Pointer(&v2), 1)
		rw(unsafe.Pointer(&v8[0]), C.size_t(v2))
		v8[v2] = 0
		rw(unsafe.Pointer(&v5), 4)
		if v5 == 0 {
			rw(unsafe.Pointer(&v6), 4)
			nox_xxx_journalQuestSet_500540(&v8[0], v6)
		} else if v5 == 1 {
			rw(unsafe.Pointer(&v7), 4)
			nox_xxx_journalQuestSetBool_5006B0(&v8[0], v7)
		}
	}
	return 1
}
