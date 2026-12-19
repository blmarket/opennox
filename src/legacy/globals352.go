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
		thingType := int(AsDrawableP(p).TypeIDVal)
		if sub_4E3AD0(thingType) == 0 && sub_4E3B80(thingType) != 0 {
			v1 := nox_get_thing_name(thingType)
			v3 := nox_xxx_newObjectByTypeID_4E3810(v1)
			v3p := unsafe.Pointer(v3)
			v4 := (*[12]uint32)(v3p)[9]
			(*[16]float32)(v3p)[14] = float32(float64(int32(uint32(AsDrawableP(p).PosVec.X))) + 0.5)
			(*[16]float32)(v3p)[15] = float32(float64(int32(uint32(AsDrawableP(p).PosVec.Y))) + 0.5)
			v5 := AsDrawableP(p).NetCode32
			(*[12]uint32)(v3p)[10] = v5
			(*[12]uint32)(v3p)[11] = v5
			(*[12]uint32)(v3p)[9] = v5
			(*[12]uint32)(v3p)[4] = uint32(AsDrawableP(p).ObjFlags)
			(*[12]uint32)(v3p)[5] = AsDrawableP(p).Flags70Val
			nox_xxx_xfer_saveObj_51DF90(v3)
			(*[12]uint32)(v3p)[9] = v4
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

type themeDecorGroup struct {
	Head  C.int
	Count uint32
	_     [24]byte
}

type themeSettings struct {
	Skeleton                                                           uint32
	MidHallLength, HallLengthVariance, MidHallWidth, HallWidthVariance uint32
	HallLimit, HallBranchRate, HallRoomRate, MidRoomSize, RoomVariance uint32
	IrregularRoomRate, EmptyRoomRate, MergeRate, AdjacentPortalRate    uint32
	UseDoors, Debug                                                    uint32
	MapSize                                                            float32
	_                                                                  uint32
	RecursionLimit, Seed                                               uint32
	_                                                                  [8]byte
	Decor                                                              [4]themeDecorGroup
	Exits                                                              [4]struct {
		Name      [60]byte
		Direction uint32
	}
	ExitCount    uint32
	_            [60]byte
	AmbientLight [3]uint32
	Spells       [137]uint32
	SpellCount   uint32
	ItemSets     [2]struct{ Head, Count uint32 }
}

//export nox_xxx_mapGenReadTheme_51E260
func nox_xxx_mapGenReadTheme_51E260(a1 *C.int, a2 C.int) C.int {
	dst := unsafe.Pointer(a1)
	ms := (*themeSettings)(dst)
	name := GoString((*C.char)(intPtr(a2)))
	path := fmt.Sprintf("mapgen/%s.thm", name)
	*ms = themeSettings{
		MidHallLength: 5, HallLengthVariance: 2, MidHallWidth: 3, HallWidthVariance: 1,
		HallLimit: 3, HallBranchRate: 40, HallRoomRate: 20, MidRoomSize: 10, RoomVariance: 5,
		IrregularRoomRate: 20, MergeRate: 100, AdjacentPortalRate: 100, UseDoors: 1,
		MapSize: 2000, RecursionLimit: 100, Seed: uint32(time.Now().Unix()),
	}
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
			ms.AmbientLight[0] = uint32(C.atoi((*C.char)(linePtr)))
			if nox_xxx_mapGenReadLine_51E540(v3, (*C.uint8_t)(linePtr)) == 0 {
				v5 = 0
				goto done
			}
			ms.AmbientLight[1] = uint32(C.atoi((*C.char)(linePtr)))
			if nox_xxx_mapGenReadLine_51E540(v3, (*C.uint8_t)(linePtr)) == 0 {
				v5 = 0
				goto done
			}
			ms.AmbientLight[2] = uint32(C.atoi((*C.char)(linePtr)))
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
	if v5 != 1 ||
		(nox_xxx_mapgenCheckSettings_520AD0(&ms.Decor[0].Head) != 0 &&
			nox_xxx_mapgenCheckSettings_520AD0(&ms.Decor[1].Head) != 0 &&
			(ms.Decor[3].Head == 0 || nox_xxx_mapgenCheckSettings_520AD0(&ms.Decor[3].Head) != 0)) {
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
			if uint8(AsPlayerP(unsafe.Pointer(p)).PlayerClass()) == 1 {
				*a2 = 1
				return 1
			}
		}
		return 1
	}
	if strings.EqualFold(tok, "CONJURER") {
		*a2 = 0
		for p := nox_common_playerInfoGetFirst_416EA0(); p != nil; p = nox_common_playerInfoGetNext_416EE0(p) {
			if uint8(AsPlayerP(unsafe.Pointer(p)).PlayerClass()) == 2 {
				*a2 = 1
				return 1
			}
		}
		return 1
	}
	if strings.EqualFold(tok, "WARRIOR") {
		*a2 = 0
		for p := nox_common_playerInfoGetFirst_416EA0(); p != nil; p = nox_common_playerInfoGetNext_416EE0(p) {
			if uint8(AsPlayerP(unsafe.Pointer(p)).PlayerClass()) == 0 {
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
	settings := (*themeSettings)(intPtr(a1))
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
			settings.MidHallLength = uint32(C.atoi(valC))
		case strings.EqualFold(key, "hallLengthVariance"):
			settings.HallLengthVariance = uint32(C.atoi(valC))
		case strings.EqualFold(key, "midHallWidth"):
			settings.MidHallWidth = uint32(C.atoi(valC))
		case strings.EqualFold(key, "hallWidthVariance"):
			settings.HallWidthVariance = uint32(C.atoi(valC))
		case strings.EqualFold(key, "hallLimit"):
			settings.HallLimit = uint32(C.atoi(valC))
		case strings.EqualFold(key, "hallBranchRate"):
			settings.HallBranchRate = uint32(C.atoi(valC))
		case strings.EqualFold(key, "hallRoomRate"):
			settings.HallRoomRate = uint32(C.atoi(valC))
		case strings.EqualFold(key, "midRoomSize"):
			settings.MidRoomSize = uint32(C.atoi(valC))
		case strings.EqualFold(key, "roomVariance"):
			settings.RoomVariance = uint32(C.atoi(valC))
		case strings.EqualFold(key, "irregularRoomRate"):
			settings.IrregularRoomRate = uint32(C.atoi(valC))
		case strings.EqualFold(key, "mapSize"):
			settings.MapSize = float32(C.atof(valC))
		case strings.EqualFold(key, "recursionLimit"):
			settings.RecursionLimit = uint32(C.atoi(valC))
		case strings.EqualFold(key, "seed"):
			settings.Seed = uint32(C.atoi(valC))
		case strings.EqualFold(key, "emptyRoomRate"):
			settings.EmptyRoomRate = uint32(C.atoi(valC))
		case strings.EqualFold(key, "mergeRate"):
			settings.MergeRate = uint32(C.atoi(valC))
		case strings.EqualFold(key, "useDoors"):
			if strings.EqualFold(val, "true") {
				settings.UseDoors = 1
			} else {
				settings.UseDoors = 0
			}
		case strings.EqualFold(key, "debug"):
			if strings.EqualFold(val, "true") {
				settings.Debug = 1
			} else {
				settings.Debug = 0
			}
		case strings.EqualFold(key, "adjacentPortalRate"):
			settings.AdjacentPortalRate = uint32(C.atoi(valC))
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
				settings.Skeleton = v2
			} else {
				settings.Skeleton = 0
			}
		}
	}
	return 0
}
