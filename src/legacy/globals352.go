package legacy

/*
#include <stdlib.h>
#include "GAME1_1.h"
#include "GAME4_2.h"
#include "common__magic__speltree.h"
*/
import "C"
import (
	"fmt"
	"strings"
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_51DED0
func sub_51DED0() C.int {
	v0 := sub_45A060()
	if v0 == nil {
		return 1
	}
	for v0 != nil {
		p := unsafe.Pointer(v0)
		thingType := int(ldU32(p, 27*4))
		if sub_4E3AD0(thingType) == 0 && sub_4E3B80(thingType) != 0 {
			v1 := nox_get_thing_name(thingType)
			v3 := nox_xxx_newObjectByTypeID_4E3810(v1)
			v3p := unsafe.Pointer(v3)
			v4 := ldU32(v3p, 36)
			stF32(v3p, 56, float32(float64(int32(ldU32(p, 12)))+0.5))
			stF32(v3p, 60, float32(float64(int32(ldU32(p, 16)))+0.5))
			v5 := ldU32(p, 32*4)
			stU32(v3p, 40, v5)
			stU32(v3p, 44, v5)
			stU32(v3p, 36, v5)
			stU32(v3p, 16, ldU32(p, 30*4))
			stU32(v3p, 20, ldU32(p, 70*4))
			nox_xxx_xfer_saveObj_51DF90(v3)
			stU32(v3p, 36, v4)
			nox_xxx_objectFreeMem_4E38A0(v3)
		}
		v0 = (*nox_drawable)(unsafe.Pointer(nox_drawable_next_45A070((*C.nox_drawable)(unsafe.Pointer(v0)))))
	}
	return 1
}

//export nox_xxx_mapSaveMap_51E010
func nox_xxx_mapSaveMap_51E010(a1 *C.char, a2 C.int) C.int {
	var v7 int32 = -86050098
	s := GoString(a1)
	var mem [1024]byte
	copy(mem[:], s)
	var v8 [1024]byte
	n := len(s)
	if n > 1023 {
		n = 1023
	}
	copy(v8[:], s[:n])
	if n >= 4 {
		n -= 4
		v8[n] = 0
	}
	ext := unsafe.Slice((*byte)(memmap.PtrOff(0x587000, 253112)), 5)
	copy(v8[n:], ext)

	cMem := (*C.char)(unsafe.Pointer(&mem[0]))
	cV8 := (*C.char)(unsafe.Pointer(&v8[0]))
	result := nox_xxx_cryptOpen_426910(cMem, 0, 19)
	if result != 0 {
		nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(unsafe.Pointer(&v7)), 4, nil, 0)
		v5 := nox_xxx_cryptFlush_4268E0()
		if nox_xxx_map_51E140() != 0 {
			sub_4268F0(v5)
			nox_xxx_cryptClose_4269F0()
			if a2 == 0 || nox_xxx_nxzCompressFile_57BDD0(cMem, cV8) != 0 {
				result = 1
			} else {
				result = 0
			}
		} else {
			nox_xxx_cryptClose_4269F0()
			result = 0
		}
	}
	return C.int(result)
}

//export nox_xxx_map_51E140
func nox_xxx_map_51E140() C.int {
	*memmap.PtrUint32(0x5D4594, 2487252) = 256
	*memmap.PtrUint32(0x5D4594, 2487256) = 256
	nox_xxx_wallForeachFn_410640(C.nox_xxx_mapCountWallsMB_51DEA0, nil)
	nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(memmap.PtrOff(0x5D4594, 2487252)), 4, nil, 0)
	nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(memmap.PtrOff(0x5D4594, 2487256)), 4, nil, 0)
	C.nox_xxx_mapWall_426A80((*C.int)(memmap.PtrOff(0x5D4594, 2487252)))
	nox_xxx_mapSetWallInGlobalDir0pr1_5004D0()
	if nox_xxx_mapWriteSectionsMB_426E20(nil) != 0 {
		nox_xxx_map_5004F0()
		var v2 byte
		nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(unsafe.Pointer(&v2)), 1, nil, 0)
		return 1
	}
	nox_xxx_cryptClose_4269F0()
	return 0
}

//export nox_xxx_mapGenSpellIdByName_51E1D0
func nox_xxx_mapGenSpellIdByName_51E1D0(a1 *C.char) C.int {
	s := strings.ToUpper(GoString(a1))
	cstr := CString("SPELL_" + s)
	defer StrFree(cstr)
	return C.nox_xxx_spellNameToN_4243F0(cstr)
}

//export nox_xxx_mapGenReadTheme_51E260
func nox_xxx_mapGenReadTheme_51E260(a1 *C.int, a2 C.int) C.int {
	dst := unsafe.Pointer(a1)
	clear(unsafe.Slice((*byte)(dst), 0x45C))
	name := GoString((*C.char)(intPtr(a2)))
	path := fmt.Sprintf("mapgen/%s.thm", name)

	stU32(dst, 3*4, 3)
	stU32(dst, 5*4, 3)
	stU32(dst, 1*4, 5)
	stU32(dst, 2*4, 2)
	stU32(dst, 4*4, 1)
	stU32(dst, 6*4, 40)
	stU32(dst, 7*4, 20)
	stU32(dst, 8*4, 10)
	stU32(dst, 9*4, 5)
	stU32(dst, 10*4, 20)
	stU32(dst, 16*4, 1157234688)
	stU32(dst, 18*4, 100)
	stU32(dst, 19*4, uint32(time.Now().Unix()))
	stU32(dst, 14*4, 1)
	stU32(dst, 22*4, 0)
	stU32(dst, 11*4, 0)
	stU32(dst, 12*4, 100)
	stU32(dst, 13*4, 100)
	stU32(dst, 30*4, 0)
	stU32(dst, 38*4, 0)
	stU32(dst, 46*4, 0)
	*memmap.PtrUint32(0x5D4594, 2487520) = 0

	cpath := CString(path)
	v3 := nox_binfile_open_408CC0(cpath, 0)
	StrFree(cpath)
	if v3 == nil || nox_binfile_cryptSet_408D40(v3, 1) == 0 {
		return 0
	}

	linePtr := memmap.PtrOff(0x5D4594, 2487264)
	v5 := C.int(1)
	for nox_xxx_mapGenReadLine_51E540(v3, (*C.uint8_t)(linePtr)) != 0 {
		tok := GoString((*C.char)(linePtr))
		var v4 C.int
		switch {
		case strings.EqualFold(tok, "ALGORITHM_DATA"):
			v4 = nox_xxx_genReadAlgData_51EBB0(C.int(uintptr(dst)), v3)
		case strings.EqualFold(tok, "EXIT"):
			v4 = C.nox_xxx_genReadExit_51F800(C.int(uintptr(dst)), v3)
		case strings.EqualFold(tok, "PREFAB"):
			v4 = nox_xxx_genReadPrefab_520BF0(C.int(uintptr(dst)), v3)
		case strings.EqualFold(tok, "AMBIENT_LIGHT"):
			if nox_xxx_mapGenReadLine_51E540(v3, (*C.uint8_t)(linePtr)) == 0 {
				v5 = 0
				goto done
			}
			stU32(dst, 134*4, uint32(C.atoi((*C.char)(linePtr))))
			if nox_xxx_mapGenReadLine_51E540(v3, (*C.uint8_t)(linePtr)) == 0 {
				v5 = 0
				goto done
			}
			stU32(dst, 135*4, uint32(C.atoi((*C.char)(linePtr))))
			if nox_xxx_mapGenReadLine_51E540(v3, (*C.uint8_t)(linePtr)) == 0 {
				v5 = 0
				goto done
			}
			stU32(dst, 136*4, uint32(C.atoi((*C.char)(linePtr))))
			continue
		case strings.EqualFold(tok, "SPELL_SET"):
			v4 = C.nox_xxx_genReadSpellSet_51EFB0(C.int(uintptr(dst)), v3)
		case strings.EqualFold(tok, "ARMOR_SET"):
			v4 = C.nox_xxx_genReadArmorSet_51F640(C.int(uintptr(dst)), v3)
		case strings.EqualFold(tok, "WEAPON_SET"):
			v4 = C.nox_xxx_genReadWeaponSet_51F030(C.int(uintptr(dst)), v3)
		case strings.EqualFold(tok, "DECOR"):
			v4 = C.nox_xxx_genReadDecor_51F9F0((*C.uint32_t)(dst), v3)
		default:
			v5 = 0
			goto done
		}
		v5 = v4
		if v4 == 0 {
			goto done
		}
	}
	v5 = 1
done:
	nox_binfile_close_408D90(v3)
	type mapgenSettings352 struct {
		_       [88]byte
		Field88 C.int // 22*4
		_       [28]byte
		Field120 C.int // 30*4
		_       [60]byte
		Field184 C.int // 46*4
	}
	ms := (*mapgenSettings352)(dst)
	if v5 != 1 ||
		(nox_xxx_mapgenCheckSettings_520AD0(&ms.Field88) != 0 &&
			nox_xxx_mapgenCheckSettings_520AD0(&ms.Field120) != 0 &&
			(ms.Field184 == 0 || nox_xxx_mapgenCheckSettings_520AD0(&ms.Field184) != 0)) {
		return v5
	}
	return 0
}

//export nox_xxx_mapGenReadLine_51E540
func nox_xxx_mapGenReadLine_51E540(a1 *C.FILE, a2 *C.uint8_t) C.int {
	result := sub_51E570(a1, a2)
	if result != 0 {
		if sub_51E670(a1) != 0 {
			return 1
		}
		return 0
	}
	return 0
}

//export sub_51E670
func sub_51E670(a1 *C.FILE) C.int {
	linePtr := memmap.PtrOff(0x5D4594, 2487264)
	tok := GoString((*C.char)(linePtr))
	if !strings.EqualFold(tok, "IF") {
		if !strings.EqualFold(tok, "ELSE") {
			if !strings.EqualFold(tok, "ENDIF") {
				return 1
			}
		} else {
			result := sub_51E720(a1)
			if result == 0 {
				return 0
			}
		}
		if nox_xxx_mapGenReadLine_51E540(a1, (*C.uint8_t)(linePtr)) != 0 {
			return 1
		}
		return 0
	}
	var v2 C.uint32_t
	result := sub_51E800(C.int(uintptr(unsafe.Pointer(a1))), &v2)
	if result != 0 {
		if v2 != 0 {
			if nox_xxx_mapGenReadLine_51E540(a1, (*C.uint8_t)(linePtr)) != 0 {
				return 1
			}
			return 0
		}
		result = sub_51E780(a1)
		if result != 0 {
			if nox_xxx_mapGenReadLine_51E540(a1, (*C.uint8_t)(linePtr)) != 0 {
				return 1
			}
			return 0
		}
	}
	return result
}

//export sub_51E720
func sub_51E720(a1 *C.FILE) C.int {
	linePtr := memmap.PtrOff(0x5D4594, 2487264)
	for {
		for {
			if sub_51E570(a1, (*C.uint8_t)(linePtr)) == 0 {
				return 0
			}
			if !strings.EqualFold(GoString((*C.char)(linePtr)), "IF") {
				break
			}
			if sub_51E720(a1) == 0 {
				return 0
			}
		}
		if strings.EqualFold(GoString((*C.char)(linePtr)), "ENDIF") {
			return 1
		}
	}
}

//export sub_51E780
func sub_51E780(a1 *C.FILE) C.int {
	linePtr := memmap.PtrOff(0x5D4594, 2487264)
	for {
		for {
			if sub_51E570(a1, (*C.uint8_t)(linePtr)) == 0 {
				return 0
			}
			if !strings.EqualFold(GoString((*C.char)(linePtr)), "IF") {
				break
			}
			if sub_51E720(a1) == 0 {
				return 0
			}
		}
		tok := GoString((*C.char)(linePtr))
		if strings.EqualFold(tok, "ENDIF") || strings.EqualFold(tok, "ELSE") {
			return 1
		}
	}
}

//export sub_51E800
func sub_51E800(a1 C.int, a2 *C.uint32_t) C.int {
	v2 := (*C.FILE)(intPtr(a1))
	linePtr := memmap.PtrOff(0x5D4594, 2487264)
	if nox_xxx_mapGenReadLine_51E540(v2, (*C.uint8_t)(linePtr)) == 0 {
		return 0
	}
	tok := GoString((*C.char)(linePtr))
	if strings.EqualFold(tok, "WIZARD") {
		*a2 = 0
		for p := nox_common_playerInfoGetFirst_416EA0(); p != nil; p = nox_common_playerInfoGetNext_416EE0(p) {
			if ldU8(unsafe.Pointer(p), 2251) == 1 {
				*a2 = 1
				return 1
			}
		}
		return 1
	}
	if strings.EqualFold(tok, "CONJURER") {
		*a2 = 0
		for p := nox_common_playerInfoGetFirst_416EA0(); p != nil; p = nox_common_playerInfoGetNext_416EE0(p) {
			if ldU8(unsafe.Pointer(p), 2251) == 2 {
				*a2 = 1
				return 1
			}
		}
		return 1
	}
	if strings.EqualFold(tok, "WARRIOR") {
		*a2 = 0
		for p := nox_common_playerInfoGetFirst_416EA0(); p != nil; p = nox_common_playerInfoGetNext_416EE0(p) {
			if ldU8(unsafe.Pointer(p), 2251) == 0 {
				*a2 = 1
				return 1
			}
		}
		return 1
	}
	if strings.EqualFold(tok, "EXPERIENCE_LEVEL") {
		var op C.uint32_t
		if sub_51EAF0(C.int(uintptr(unsafe.Pointer(v2))), &op) != 0 &&
			nox_xxx_mapGenReadLine_51E540(v2, (*C.uint8_t)(linePtr)) != 0 {
			v8 := int32(C.atoi((*C.char)(linePtr)))
			switch op {
			case 0:
				*a2 = C.uint32_t(bool2int(v8 > 3))
			case 1:
				*a2 = C.uint32_t(bool2int(v8 < 3))
			case 2:
				*a2 = C.uint32_t(bool2int(v8 == 3))
			case 3:
				*a2 = C.uint32_t(bool2int(v8 != 3))
			}
			return 1
		}
		return 0
	}
	if !strings.EqualFold(tok, "NUMPLAYERS") {
		if strings.IndexByte(tok, '%') >= 0 {
			v11 := int32(C.atoi((*C.char)(linePtr)))
			*a2 = C.uint32_t(bool2int(int32(nox_xxx_mapGenRandFunc_526AC0(1, 100)) <= v11))
			return 1
		}
		return 0
	}
	v9 := int32(nox_common_playerInfoCount_416F40())
	var op C.uint32_t
	if sub_51EAF0(C.int(uintptr(unsafe.Pointer(v2))), &op) == 0 ||
		nox_xxx_mapGenReadLine_51E540(v2, (*C.uint8_t)(linePtr)) == 0 {
		return 0
	}
	v10 := int32(C.atoi((*C.char)(linePtr)))
	switch op {
	case 0:
		*a2 = C.uint32_t(bool2int(v9 < v10))
	case 1:
		*a2 = C.uint32_t(bool2int(v9 > v10))
	case 2:
		*a2 = C.uint32_t(bool2int(v9 == v10))
	case 3:
		*a2 = C.uint32_t(bool2int(v9 != v10))
	}
	return 1
}

//export sub_51EAF0
func sub_51EAF0(a1 C.int, a2 *C.uint32_t) C.int {
	linePtr := memmap.PtrOff(0x5D4594, 2487264)
	if nox_xxx_mapGenReadLine_51E540((*C.FILE)(intPtr(a1)), (*C.uint8_t)(linePtr)) == 0 {
		return 0
	}
	tok := GoString((*C.char)(linePtr))
	switch {
	case strings.EqualFold(tok, "<"):
		*a2 = 0
		return 1
	case strings.EqualFold(tok, ">"):
		*a2 = 1
		return 1
	case strings.EqualFold(tok, "=="):
		*a2 = 2
		return 1
	case strings.EqualFold(tok, "!="):
		*a2 = 3
		return 1
	default:
		return 0
	}
}

//export nox_xxx_genReadAlgData_51EBB0
func nox_xxx_genReadAlgData_51EBB0(a1 C.int, a2 *C.FILE) C.int {
	dst := intPtr(a1)
	linePtr := memmap.PtrOff(0x5D4594, 2487264)
	var v7 [60]byte
	for nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(linePtr)) != 0 {
		key := GoString((*C.char)(linePtr))
		if strings.EqualFold(key, "END") {
			return 1
		}
		if nox_xxx_mapGenReadLine_51E540(a2, (*C.uint8_t)(unsafe.Pointer(&v7[0]))) == 0 {
			break
		}
		valC := (*C.char)(unsafe.Pointer(&v7[0]))
		val := GoString(valC)
		switch {
		case strings.EqualFold(key, "midHallLength"):
			stU32(dst, 4, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "hallLengthVariance"):
			stU32(dst, 8, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "midHallWidth"):
			stU32(dst, 12, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "hallWidthVariance"):
			stU32(dst, 16, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "hallLimit"):
			stU32(dst, 20, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "hallBranchRate"):
			stU32(dst, 24, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "hallRoomRate"):
			stU32(dst, 28, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "midRoomSize"):
			stU32(dst, 32, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "roomVariance"):
			stU32(dst, 36, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "irregularRoomRate"):
			stU32(dst, 40, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "mapSize"):
			stF32(dst, 64, float32(C.atof(valC)))
		case strings.EqualFold(key, "recursionLimit"):
			stU32(dst, 72, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "seed"):
			stU32(dst, 76, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "emptyRoomRate"):
			stU32(dst, 44, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "mergeRate"):
			stU32(dst, 48, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "useDoors"):
			if strings.EqualFold(val, "true") {
				stU32(dst, 56, 1)
			} else {
				stU32(dst, 56, 0)
			}
		case strings.EqualFold(key, "debug"):
			if strings.EqualFold(val, "true") {
				stU32(dst, 60, 1)
			} else {
				stU32(dst, 60, 0)
			}
		case strings.EqualFold(key, "adjacentPortalRate"):
			stU32(dst, 52, uint32(C.atoi(valC)))
		case strings.EqualFold(key, "skeleton"):
			v2 := uint32(0)
			for {
				p := *memmap.PtrPtr(0x587000, uintptr(253244+4*v2))
				if p == nil {
					break
				}
				if strings.EqualFold(GoString((*C.char)(p)), val) {
					break
				}
				v2++
			}
			if *memmap.PtrPtr(0x587000, uintptr(253244+4*v2)) != nil {
				stU32(dst, 0, v2)
			} else {
				stU32(dst, 0, 0)
			}
		}
	}
	return 0
}
