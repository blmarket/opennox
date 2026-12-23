package legacy

/*
#include <stdlib.h>
#include "GAME1_1.h"
#include "GAME4_2.h"
#include "common__magic__speltree.h"
*/
import "C"
import (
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
			dr := AsDrawableP(p)
			v1 := nox_get_thing_name(thingType)
			v3 := nox_xxx_newObjectByTypeID_4E3810(v1)
			obj := asObjectS(v3)
			v4 := obj.NetCode
			obj.PosVec.X = float32(float64(int32(uint32(dr.PosVec.X))) + 0.5)
			obj.PosVec.Y = float32(float64(int32(uint32(dr.PosVec.Y))) + 0.5)
			v5 := dr.NetCode32
			obj.Extent = v5
			obj.ScriptIDVal = int(int32(v5))
			obj.NetCode = v5
			obj.ObjFlags = dr.ObjFlags
			obj.Field5 = dr.Flags70Val
			nox_xxx_xfer_saveObj_51DF90(v3)
			obj.NetCode = v4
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

