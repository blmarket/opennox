package legacy

/*
#include <string.h>
#include "defs.h"
extern uint32_t dword_5d4594_1570272;
*/
import "C"
import (
	"unsafe"
)

// Functions of the reads and the writes of the sections of the infos and of the ambient colors of
// the maps, and of the quests of the journal, ported to Go. They keep their C names and
// signatures, for the C code that calls them. They read (or write) the crypt file with
// nox_xxx_fileReadWrite_426AC0_file3_fread, of its results ignored as in the C code.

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
