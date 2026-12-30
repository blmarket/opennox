package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the loads of the messages of the day (of motd.txt), of the loads of the sound sets
// of the monsters (of a binfile of the key 5), of the reads and the writes of the voice sets of
// the NPCs (of the crypt file), and of the names of the NPCs (of their strings), ported to Go.
// They keep their C names and signatures, for the C code that calls them.

func nox_motd_4463E0(a1 int32) int32 {
	// Loads the message of the day (of motd.txt, of calloc: the one before is not freed) to
	// dword_5d4594_826036, of its size and its zero at 826040+4*a1; or none, of a size of 0.
	dword_5d4594_826036 = nil
	sz := memmap.PtrUint32(0x5D4594, uintptr(826040+4*int(a1)))
	*sz = 0
	v2 := nox_fs_open(internCStr("motd.txt"))
	if v2 != nil {
		*sz = uint32(nox_fs_fsize(v2))
		v3 := alloc.AllocPinned(uintptr(*sz+1), 1)
		dword_5d4594_826036 = v3
		if v3 != nil {
			nox_binfile_fread_raw_40ADD0((*int8)(v3), uint32(*sz), 1, v2)
			v3 = dword_5d4594_826036
		}
		unsafe.Slice((*uint8)(v3), *sz+1)[*sz] = 0
		*sz++
		nox_fs_close(v2)
	}
	return 0
}

func nox_xxx_parseSoundSetBin_424170(a1 *int8) int32 {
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
	var v6, v7 [256]int8
	word := func(b *[256]int8) bool {
		return nox_xxx_parseString_409470(v2, (*uint8)(unsafe.Pointer(&b[0]))) != 0
	}
	for word(&v6) {
		v3 := nativeAlloc[nox_monster_soundset_t]()
		v3.next = (*nox_monster_soundset_t)(intPtr(int32(dword_5d4594_588120)))
		v3.field_80 = 0
		dword_5d4594_588120 = uint32(uintptr(unsafe.Pointer(v3)))
		v4 := (*int8)(alloc.AllocPinned(uintptr(cStrlen(&v6[0])+1), 1))
		v3.name = v4
		cStrcpy(v4, &v6[0])
		for word(&v6) && cStrcmp(&v6[0], internCStr("END")) != 0 && word(&v7) {
			v5 := nox_xxx_utilFindSound_40AF50(&v7[0])
			if sub_4240F0(int32(uintptr(unsafe.Pointer(v3))), &v6[0], int32(v5)) == 0 {
				return 0
			}
		}
	}
	nox_binfile_close_408D90(v2)
	return 1
}

func nox_xxx_readNPCVoiceSet_52AD10(a1 int32) uint32 {
	// Reads (or writes) the voice set of the NPC a1 of the crypt file: of the size of its name (of
	// a byte, of the low byte of its length) and of its name; of the reads, it sets the one of
	// that name (of the sound sets, or none) to a1 (of the result of its set); of the writes, of
	// a size of 0 of none (of the result of the last write).
	rw := func(p unsafe.Pointer, n uint32) uint32 {
		return nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*uint8)(p), n, nil, 0)
	}
	// The size (of its low byte only, of stack garbage in the C code past it).
	var v5 int32
	if nox_crypt_IsReadOnly() != 0 {
		var v6 [256]int8
		rw(unsafe.Pointer(&v5), 1)
		rw(unsafe.Pointer(&v6[0]), uint32(uint8(v5)))
		v6[uint8(v5)] = 0
		v4 := nox_xxx_getDefaultSoundSet_424350(&v6[0])
		return uint32(nox_xxx_setNPCVoiceSet_424320((*server.Object)(intPtr(a1)), int32(uintptr(unsafe.Pointer(v4)))))
	}
	v1 := nox_xxx_monsterGetSoundSet_424300((*nox_object_t)(intPtr(a1)))
	if v1 != nil {
		*(*uint8)(unsafe.Pointer(&v5)) = uint8(cStrlen(*(**int8)(v1)))
		rw(unsafe.Pointer(&v5), 1)
		return rw(*(*unsafe.Pointer)(v1), uint32(uint8(v5)))
	}
	*(*uint8)(unsafe.Pointer(&v5)) = 0
	return rw(unsafe.Pointer(&v5), 1)
}

func sub_4E39F0_obj_db(a1p *nox_object_t) *wchar2_t {
	// The string of the name of the NPC a1p: of "NPC:" and of its ID (or else of the ID of its
	// type) past its last ':', of no '_' (of the buffer at 1563460).
	v1 := *(**int8)(unsafe.Pointer(a1p))
	if v1 == nil {
		v1 = nox_xxx_getUnitName_4E39D0(a1p)
	}
	s := GoString(v1)
	if idx := len(s) - 1; idx >= 0 {
		for idx >= 0 && s[idx] != ':' {
			idx--
		}
		if idx >= 0 {
			s = s[idx+1:]
		}
	}
	buf := unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1563460)), 256)
	pos := copy(buf, "NPC:")
	for i := 0; i < len(s); i++ {
		if s[i] != '_' {
			buf[pos] = s[i]
			pos++
		}
	}
	buf[pos] = 0
	return nox_strman_loadString_40F1D0((*int8)(unsafe.Pointer(&buf[0])), nil, internCStr("C:\\NoxPost\\src\\Server\\DBase\\objdb.c"), 1577)
}
