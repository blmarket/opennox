package legacy

/*
#include <string.h>
#include "common__savegame.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

// Functions of the writes of the files of the players (of the sections of their table), of the
// reads of the infos of the files of the players, of the reads and the writes of the sections of
// the musics, and of the checks of the files of the maps, ported to Go. They keep their C names
// and signatures, for the C code that calls them. They read (or write) the crypt file with
// nox_xxx_fileReadWrite_426AC0_file3_fread, of its results ignored as in the C code.

// rw250 reads (or writes) the n bytes at p of the crypt file.
func rw250(p unsafe.Pointer, n C.size_t) {
	nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(p), n, nil, 0)
}

//export sub_41CEE0
func sub_41CEE0(a1p unsafe.Pointer, a2 C.int) C.int {
	// Writes the file of the player of the infos a1p (copied to 10980 of 0x85B3FC first, of the
	// path at 10984 of them, of the key 27): of the sections of the table at 55936 of 0x587000 (of
	// 12 bytes each, of their names, ids and functions, up to a name of none), all of them of a2,
	// else of the id 1 only: of their ids, then of the writes of their functions (of 0) of the
	// sections of the crypt file; then of an id of 0. 0 of no file, or of a function of 0 (of the
	// file closed).
	C.memcpy(memmap.PtrOff(0x85B3FC, 10980), a1p, C.sizeof_nox_savegame_xxx)
	if nox_xxx_cryptOpen_426910((*C.char)(memmap.PtrOff(0x85B3FC, 10984)), 0, 27) == 0 {
		return 0
	}
	type saveSec250 struct {
		Name unsafe.Pointer // 0 (55936)
		ID   uint32         // 4 (55940)
		Fn   unsafe.Pointer // 8 (55944)
	}
	secs := unsafe.Slice((*saveSec250)(memmap.PtrOff(0x587000, 55936)), 64)
	for idx := range secs {
		if secs[idx].Name == nil {
			break
		}
		if a2 != 0 || secs[idx].ID == 1 {
			rw250(unsafe.Pointer(&secs[idx].ID), 4)
			nox_xxx_crypt_426C90()
			v6 := ccall.CallIntInt(secs[idx].Fn, 0)
			nox_xxx_crypt_426D40()
			if v6 == 0 {
				nox_xxx_cryptClose_4269F0()
				return 0
			}
		}
	}
	a1 := C.int(0)
	rw250(unsafe.Pointer(&a1), 4)
	nox_xxx_cryptClose_4269F0()
	return 1
}

//export sub_41A000
func sub_41A000(a1 *C.char, sv *C.nox_savegame_xxx) C.int {
	// Reads the infos of the file of the player a1 (of the key 27) to sv: of its sections (of their
	// ids, up to an id of 0, and of the sizes of their skips), of the ones of the id 1 of the
	// function of the infos of the table (at 55956 of 0x587000, of names at its indexes 0 and 1),
	// which reads them to 10980 of 0x85B3FC, copied to sv (of the infos there before restored),
	// and of the others skipped; then of the path a1 copied to sv. The field_1028 of sv is of the
	// byte at 527728 first. 0 of no file, or of a function of 0 (of the file closed).
	sv.field_1028[0] = C.uint8_t(memmap.Uint8(0x5D4594, 527728))
	if nox_xxx_cryptOpen_426910(a1, 1, 27) == 0 {
		return 0
	}
	info := memmap.PtrOff(0x85B3FC, 10980)
	// The size of the skip (of the value of before of the reads that fail, of 0 before any: of
	// stack garbage in the C code, of no reads of the tests).
	var v11 C.int
	for {
		v10 := C.int(0)
		rw250(unsafe.Pointer(&v10), 4)
		if v10 == 0 {
			break
		}
		nox_xxx_fileCryptReadCrcMB_426C20((*C.uchar)(unsafe.Pointer(&v11)), 4)
		if v10 != 1 {
			nox_xxx_cryptSeekCur_40E0A0(int(v11))
			continue
		}
		var v12 [1276]byte
		copy(v12[:], unsafe.Slice((*byte)(info), len(v12)))
		v13 := memmap.Uint16(0x85B3FC, 12256)
		if memmap.Uint32(0x587000, 55936) != 0 && memmap.Uint32(0x587000, 55948) != 0 {
			if ccall.CallIntInt(*memmap.PtrPtr(0x587000, 55956), 0) == 0 {
				nox_xxx_cryptClose_4269F0()
				return 0
			}
		}
		C.memcpy(unsafe.Pointer(sv), info, C.sizeof_nox_savegame_xxx)
		copy(unsafe.Slice((*byte)(info), len(v12)), v12[:])
		*memmap.PtrUint16(0x85B3FC, 12256) = v13
	}
	nox_xxx_cryptClose_4269F0()
	C.memcpy(unsafe.Pointer(&sv.path[0]), unsafe.Pointer(a1), C.strlen(a1)+1)
	return 1
}

//export sub_41C780
func sub_41C780(a1 C.int) C.int {
	// Reads (or writes) the section of the musics of the version 11 (of none past it): of a flag
	// of the version 11 (of the writes, of no flag 0x2000; of none, of the rest skipped), of the
	// current music and of the depth of the stacks of the musics (of zeroes of the reads before
	// them), and of the entries of the stacks (of 16 bytes each, of the level of the stacks; of
	// zeroes of the reads before them); of the reads of no flag 0x2000, it sets the music and the
	// depth. a1 is not used.
	v5 := C.int(11)
	rw250(unsafe.Pointer(&v5), 2)
	if int16(v5) > 11 {
		return 0
	}
	if int16(v5) >= 11 {
		v3 := uint8(bool2int(!bool(nox_common_gameFlags_check_40A5C0(0x2000))))
		rw250(unsafe.Pointer(&v3), 1)
		if v3 == 0 {
			return 1
		}
	}
	// The music (of its index, volume, position and D) and the depth (of 0 before the reads: of
	// stack garbage in the C code, of no reads of the tests that fail).
	var v6 [4]uint32
	var v4 C.int
	if nox_crypt_IsReadOnly() == 0 {
		sub_43DD10(unsafe.Pointer(&v6))
		v4 = sub_43DB20()
	}
	rw250(unsafe.Pointer(&v6[3]), 4)
	rw250(unsafe.Pointer(&v6[2]), 4)
	rw250(unsafe.Pointer(&v6[0]), 4)
	rw250(unsafe.Pointer(&v6[1]), 4)
	rw250(unsafe.Pointer(&v4), 4)
	for i := C.int(0); i < v4; i++ {
		v2 := unsafe.Slice((*uint32)(unsafe.Pointer(sub_43DB40(i))), 4)
		if nox_crypt_IsReadOnly() == 1 {
			v2[0], v2[1], v2[2], v2[3] = 0, 0, 0, 0
		}
		rw250(unsafe.Pointer(&v2[3]), 4)
		rw250(unsafe.Pointer(&v2[2]), 4)
		rw250(unsafe.Pointer(&v2[0]), 4)
		rw250(unsafe.Pointer(&v2[1]), 4)
	}
	if nox_crypt_IsReadOnly() == 1 && !bool(nox_common_gameFlags_check_40A5C0(0x2000)) {
		sub_43D9E0(unsafe.Pointer(&v6))
		sub_43DB30(v4)
	}
	return 1
}

//export nox_xxx_mapValidateMB_4CF470
func nox_xxx_mapValidateMB_4CF470(a1 *C.char, a2 C.int) C.int {
	// Checks the file of the map a1 of the CRC a2: of the path a1 of a '\', or else of
	// "maps\<a1 but its last 4 bytes><the 2 bytes at 191672 of 0x587000 over its zero>" and a1;
	// of the bit 2 of the opens of the file (of the key 19), and 4 of its magic (0xFADEFACE) and of
	// its CRC (of the block after it) of a2 (and 1 of no writes to it, of none of the Go
	// nox_fs_access, of no modes); 6 of a CRC of 0, 0 of no file or of a1 of none.
	v2 := C.int(0)
	if a2 == 0 {
		return 6
	}
	if a1 == nil {
		return v2
	}
	var fileName [1024]C.char
	fn := &fileName[0]
	if C.strchr(a1, '\\') != nil {
		C.strcpy(fn, a1)
	} else {
		C.strcpy(fn, internCStr("maps\\"))
		C.strncat(fn, a1, 1024-6)
		fileName[C.strlen(fn)-4] = 0
		*(*uint16)(unsafe.Pointer(&fileName[C.strlen(fn)])) = memmap.Uint16(0x587000, 191672)
		C.strcat(fn, a1)
	}
	if nox_fs_access(fn, 0) == -1 {
		return v2
	}
	v4 := C.int(0)
	if nox_fs_access(fn, 2) == -1 {
		v2 = 1
	}
	if nox_xxx_cryptOpen_426910(fn, 1, 19) != 0 {
		v2 |= 2
		// The magic (of 0 of the reads that fail: of stack garbage in the C code, of no reads of
		// the tests that fail).
		var v5 C.int
		rw250(unsafe.Pointer(&v5), 4)
		if v5 == -86050098 {
			nox_xxx_fileCryptReadCrcMB_426C20((*C.uchar)(unsafe.Pointer(&v4)), 4)
			if v4 == a2 {
				v2 |= 4
			}
		}
		nox_xxx_cryptClose_4269F0()
	}
	return v2
}
