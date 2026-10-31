package legacy

/*
#include "defs.h"
extern FILE* nox_file_8;
extern uint32_t dword_5d4594_1599576;
extern uint32_t dword_5d4594_1599596;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the opens, the closes and the seeks of the file of the prefabs of the mapgen, and
// the skips of the lines of the files of the monsters and of the mapgen, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

// seekSet is SEEK_SET of the C code (of stdio.h, which defs.h does not include), for nox_fs_fseek.
const seekSet = 0

//export sub_502DA0
func sub_502DA0(a1 *C.char) *C.FILE {
	// Opens the file of the prefabs of the mapgen (nox_file_8) of the crypt file of the path a1
	// (read only, of no key), unless it is open, and seeks it to its start: 1, or none of a
	// failed open (or of no file of the crypt file).
	result := C.nox_file_8
	if result == nil {
		if nox_xxx_cryptOpen_426910(a1, 1, -1) == 0 {
			return nil
		}
		result = nox_xxx_mapgenGetSomeFile_426A60()
		C.nox_file_8 = result
		if result == nil {
			return nil
		}
	}
	nox_fs_fseek(result, 0, seekSet)
	return (*C.FILE)(intPtr(1))
}

//export sub_502DF0
func sub_502DF0() *C.FILE {
	// Closes the file of the prefabs of the mapgen (of the crypt file), if open, and returns it
	// (none of none).
	result := C.nox_file_8
	if C.nox_file_8 != nil {
		nox_xxx_cryptClose_4269F0()
		C.nox_file_8 = nil
	}
	return result
}

//export sub_502E10
func sub_502E10(a1 C.int) *C.FILE {
	// Seeks the file of the prefabs of the mapgen to the prefab a1 (of its offset in the index of
	// dword_5d4594_1599576, of the signed count of dword_5d4594_1599596) and returns it, or none
	// of none or of a1 out of the count.
	if C.nox_file_8 == nil || a1 < 0 || int32(a1) >= int32(C.dword_5d4594_1599596) {
		return nil
	}
	p := (*C.nox_mapgen_prefabIndex_t)(unsafe.Add(unsafe.Pointer(uintptr(C.dword_5d4594_1599576)),
		int(a1)*int(unsafe.Sizeof(C.nox_mapgen_prefabIndex_t{}))))
	// The offset of 32 bits unsigned, as a long (of 32 bits, signed).
	nox_fs_fseek(C.nox_file_8, C.long(p.fileOffset), seekSet)
	return C.nox_file_8
}

//export sub_517140
func sub_517140(a1 *C.FILE) C.int {
	// Skips the bytes of the file a1 up to a new line (of 0: the last error) or a last error set
	// (-1), of the reads of one byte (of 0 of a failed read).
	var result int
	for {
		var b C.char
		nox_binfile_fread_408E40(&b, 1, 1, a1)
		result = nox_binfile_lastErr_409370(a1)
		if result == -1 || uint8(b) == 10 {
			break
		}
	}
	return C.int(result)
}

//export sub_51E630
func sub_51E630(a1 *C.FILE) C.int {
	// Skips the bytes of the file a1 up to a new line (counted at 2487520 of the lines of the
	// mapgen; of 0: the last error) or a last error set (-1), of the reads of one byte (of 0 of a
	// failed read).
	for {
		var b C.char
		nox_binfile_fread_408E40(&b, 1, 1, a1)
		result := nox_binfile_lastErr_409370(a1)
		if result == -1 {
			return C.int(result)
		}
		if uint8(b) == 10 {
			*memmap.PtrUint32(0x5D4594, 2487520)++
			return C.int(result)
		}
	}
}
