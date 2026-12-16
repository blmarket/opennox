package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "defs.h"
extern void* dword_5d4594_826036;
extern uint32_t dword_5d4594_588120;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the loads of the messages of the day (of motd.txt), of the loads of the sound sets
// of the monsters (of a binfile of the key 5), of the reads and the writes of the voice sets of
// the NPCs (of the crypt file), and of the names of the NPCs (of their strings), ported to Go.
// They keep their C names and signatures, for the C code that calls them.

//export nox_motd_4463E0
func nox_motd_4463E0(a1 C.int) C.int {
	// Loads the message of the day (of motd.txt, of calloc: the one before is not freed) to
	// dword_5d4594_826036, of its size and its zero at 826040+4*a1; or none, of a size of 0.
	C.dword_5d4594_826036 = nil
	sz := memmap.PtrUint32(0x5D4594, uintptr(826040+4*int(a1)))
	*sz = 0
	v2 := nox_fs_open(internCStr("motd.txt"))
	if v2 != nil {
		*sz = uint32(nox_fs_fsize(v2))
		v3 := C.calloc(C.size_t(*sz+1), 1)
		C.dword_5d4594_826036 = v3
		if v3 != nil {
			nox_binfile_fread_raw_40ADD0((*C.char)(v3), C.size_t(*sz), 1, v2)
			v3 = C.dword_5d4594_826036
		}
		*(*uint8)(unsafe.Add(v3, uintptr(*sz))) = 0
		*sz++
		nox_fs_close(v2)
	}
	return 0
}

//export nox_xxx_parseSoundSetBin_424170
func nox_xxx_parseSoundSetBin_424170(a1 *C.char) C.int {
	// Loads the sound sets of the binfile a1 (of the key 5) to the list at dword_5d4594_588120 (of
	// calloc, each before the ones before it): of their names, then of their fields and their
	// sounds (of their names), up to "END" (or the end of the file): 1; or 0 of no file, or of an
	// unknown field (of the file left open).
	v2 := nox_binfile_open_408CC0(a1, 0)
	if v2 == nil {
		return 0
	}
	if nox_binfile_cryptSet_408D40(v2, 5) == 0 {
		return 0
	}
	// The words read (of stack garbage before their reads in the C code, of none used).
	var v6, v7 [256]C.char
	word := func(b *[256]C.char) bool {
		return nox_xxx_parseString_409470(v2, (*C.uint8_t)(unsafe.Pointer(&b[0]))) != 0
	}
	for word(&v6) {
		v3 := (*C.nox_monster_soundset_t)(C.calloc(1, C.sizeof_nox_monster_soundset_t))
		v3.next = (*C.nox_monster_soundset_t)(intPtr(C.int(C.dword_5d4594_588120)))
		v3.field_80 = 0
		C.dword_5d4594_588120 = C.uint32_t(uintptr(unsafe.Pointer(v3)))
		v4 := (*C.char)(C.calloc(C.strlen(&v6[0])+1, 1))
		v3.name = v4
		C.strcpy(v4, &v6[0])
		for word(&v6) && C.strcmp(&v6[0], internCStr("END")) != 0 && word(&v7) {
			v5 := nox_xxx_utilFindSound_40AF50(&v7[0])
			if sub_4240F0(C.int(uintptr(unsafe.Pointer(v3))), &v6[0], C.int(v5)) == 0 {
				return 0
			}
		}
	}
	nox_binfile_close_408D90(v2)
	return 1
}

//export nox_xxx_readNPCVoiceSet_52AD10
func nox_xxx_readNPCVoiceSet_52AD10(a1 C.int) C.size_t {
	// Reads (or writes) the voice set of the NPC a1 of the crypt file: of the size of its name (of
	// a byte, of the low byte of its length) and of its name; of the reads, it sets the one of
	// that name (of the sound sets, or none) to a1 (of the result of its set); of the writes, of
	// a size of 0 of none (of the result of the last write).
	rw := func(p unsafe.Pointer, n C.size_t) C.size_t {
		return nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(p), n, nil, 0)
	}
	// The size (of its low byte only, of stack garbage in the C code past it).
	var v5 C.int
	if nox_crypt_IsReadOnly() != 0 {
		var v6 [256]C.char
		rw(unsafe.Pointer(&v5), 1)
		rw(unsafe.Pointer(&v6[0]), C.size_t(uint8(v5)))
		v6[uint8(v5)] = 0
		v4 := nox_xxx_getDefaultSoundSet_424350(&v6[0])
		return C.size_t(nox_xxx_setNPCVoiceSet_424320(a1, C.int(uintptr(unsafe.Pointer(v4)))))
	}
	v1 := nox_xxx_monsterGetSoundSet_424300((*C.nox_object_t)(intPtr(a1)))
	if v1 != nil {
		*(*uint8)(unsafe.Pointer(&v5)) = uint8(C.strlen(*(**C.char)(v1)))
		rw(unsafe.Pointer(&v5), 1)
		return rw(*(*unsafe.Pointer)(v1), C.size_t(uint8(v5)))
	}
	*(*uint8)(unsafe.Pointer(&v5)) = 0
	return rw(unsafe.Pointer(&v5), 1)
}

//export sub_4E39F0_obj_db
func sub_4E39F0_obj_db(a1p *nox_object_t) *wchar2_t {
	// The string of the name of the NPC a1p: of "NPC:" and of its ID (or else of the ID of its
	// type) past its last ':', of no '_' (of the buffer at 1563460).
	v1 := *(**C.char)(unsafe.Pointer(a1p))
	if v1 == nil {
		v1 = nox_xxx_getUnitName_4E39D0(a1p)
	}
	v3 := unsafe.Pointer(v1)
	if v2 := C.strrchr(v1, 58); v2 != nil {
		v3 = unsafe.Add(unsafe.Pointer(v2), 1)
	}
	buf := memmap.PtrOff(0x5D4594, 1563460)
	C.strcpy((*C.char)(buf), internCStr("NPC:"))
	v6 := unsafe.Add(buf, uintptr(C.strlen((*C.char)(buf))))
	for ; *(*uint8)(v3) != 0; v3 = unsafe.Add(v3, 1) {
		if v5 := *(*uint8)(v3); v5 != 95 {
			*(*uint8)(v6) = v5
			v6 = unsafe.Add(v6, 1)
		}
	}
	*(*uint8)(v6) = 0
	return nox_strman_loadString_40F1D0((*C.char)(buf), nil, internCStr("C:\\NoxPost\\src\\Server\\DBase\\objdb.c"), 1577)
}
