package legacy

/*
#include <stdlib.h>
#include "GAME1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"

static int g349_call_xfer(void* fn, void* obj, uint32_t a2) {
	return ((int (*)(void*, uint32_t))fn)(obj, a2);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func g349RW(p unsafe.Pointer, n uintptr) {
	nox_xxx_fileReadWrite_426AC0_file3_fread_impl((*C.uchar)(p), C.size_t(n), nil, 0)
}

func g349CStrLen(p unsafe.Pointer) uint8 {
	if p == nil {
		return 0
	}
	return uint8(alloc.Strlen(p))
}

//export nox_xxx_xfer_4F3E30
func nox_xxx_xfer_4F3E30(a1 C.ushort, a2p *C.nox_object_t, a3 C.int) C.int {
	if a3 <= 0 {
		return 1
	}
	a2 := unsafe.Pointer(a2p)
	for v3 := C.int(0); v3 < a3; v3++ {
		var v4 uint16
		if uint16(a1) < 0x3C {
			var v10 uint8
			var v13 [256]byte
			g349RW(unsafe.Pointer(&v10), 1)
			g349RW(unsafe.Pointer(&v13[0]), uintptr(v10))
			v13[v10] = 0
			v4 = uint16(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(&v13[0]))))
			if v4 == 0 {
				return 0
			}
		} else {
			var v11 uint16
			g349RW(unsafe.Pointer(&v11), 2)
			v4 = uint16(nox_xxx_objectTOCgetTT_42C2B0(C.ushort(v11)))
			if v4 == 0 {
				return 0
			}
		}
		var v12 uint32
		nox_xxx_fileCryptReadCrcMB_426C20((*C.uchar)(unsafe.Pointer(&v12)), 4)
		v5 := C.nox_xxx_newObjectWithTypeInd_4E3450(C.int(v4))
		if v5 == nil {
			return 0
		}
		v6 := unsafe.Pointer(v5)
		xferFn := AsObjectP(v6).Xfer
		if C.g349_call_xfer(xferFn, v6, 0) == 0 {
			return 0
		}
		v7 := uint32(uintptr(unsafe.Pointer(AsObjectP(a2).InvFirstItem)))
		AsObjectP(v6).Field125 = nil
		AsObjectP(v6).InvNextItem = AsObjectP(u32Ptr(v7))
		if v7 != 0 {
			AsObjectP(unsafe.Pointer(uintptr(v7))).Field125 = AsObjectP(u32Ptr(uint32(uintptr(v6))))
		}
		AsObjectP(a2).InvFirstItem = AsObjectP(u32Ptr(uint32(uintptr(v6))))
		AsObjectP(v6).InvHolder = AsObjectP(u32Ptr(uint32(uintptr(a2))))
	}
	return 1
}

//export nox_xxx_servMapLoadPlaceObj_4F3F50
func nox_xxx_servMapLoadPlaceObj_4F3F50(a1p *C.nox_object_t, a2 C.int, a3p unsafe.Pointer) C.int {
	a1 := unsafe.Pointer(a1p)
	if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) || C.nox_xxx_getUnitDefDd10_4E3BA0(C.int(AsObjectP(a1).TypeInd)) != 0 {
		if a3p != nil {
			wall := (*C.int2)(unsafe.Pointer(nox_xxx_mapGetWallSize_426A70()))
			off := (*C.int2)(a3p)
			AsObjectP(a1).PosVec.X = float32(float64(AsObjectP(a1).PosVec.X) - float64(int32(23*uint32(wall.field_0))) + float64(int32(off.field_0)) - 11.0)
			AsObjectP(a1).PosVec.Y = float32(float64(AsObjectP(a1).PosVec.Y) - float64(int32(23*uint32(wall.field_4))) + float64(int32(off.field_4)) - 11.0)
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
			nox_xxx_unitAddToList_5048A0(C.int(uintptr(a1)))
			return 1
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) || sub_4E3AD0(int(AsObjectP(a1).TypeInd)) != 0 {
			C.nox_xxx_createAt_4DAA50(a1p, (*C.nox_object_t)(intPtr(a2)), C.float(AsObjectP(a1).PosVec.X), C.float(AsObjectP(a1).PosVec.Y))
			return 1
		}
		v7 := unsafe.Pointer(AsObjectP(a1).InvFirstItem)
		for v7 != nil {
			v8 := unsafe.Pointer(AsObjectP(v7).InvNextItem)
			C.nox_xxx_objectFreeMem_4E38A0((*C.nox_object_t)(v7))
			v7 = v8
		}
		AsObjectP(a1).InvFirstItem = nil
		C.nox_xxx_objectFreeMem_4E38A0(a1p)
		return 0
	}
	v3 := unsafe.Pointer(AsObjectP(a1).InvFirstItem)
	for v3 != nil {
		v4 := unsafe.Pointer(AsObjectP(v3).InvNextItem)
		C.nox_xxx_objectFreeMem_4E38A0((*C.nox_object_t)(v3))
		v3 = v4
	}
	C.nox_xxx_objectFreeMem_4E38A0(a1p)
	return 0
}

//export nox_xxx_readObjectOldVer_4F4170
func nox_xxx_readObjectOldVer_4F4170(a1, a2, a3 C.int) C.int {
	v3 := intPtr(a1)
	if nox_crypt_IsReadOnly() == 1 {
		AsObjectP(v3).Field34 = 0
	}
	g349RW(unsafe.Pointer(&AsObjectP(v3).Extent), 4)
	v4 := uint32(AsObjectP(v3).ObjFlags)
	v21 := v4 & 0x11408162
	g349RW(unsafe.Pointer(&v21), 4)
	v5 := v4 & 0xEEBF7E9D
	if (v4 & 0x40) != 0 {
		v5 |= 0x40
	}
	AsObjectP(v3).ObjFlags = object.Flags(v5 | v21)
	if nox_crypt_IsReadOnly() == 1 {
		if (v21 & 0x1000000) != 0 {
			nox_xxx_objectSetOn_4E75B0((*nox_object_t)(v3))
		} else {
			nox_xxx_objectSetOff_4E7600((*nox_object_t)(v3))
		}
	}
	v8 := int32(a3)
	v9 := int32(a2)
	if nox_crypt_IsReadOnly() != 0 {
		if v8 < 40 || v9 < 4 {
			var v23 [2]int32
			g349RW(unsafe.Pointer(&v23[0]), 8)
			AsObjectP(v3).PosVec.X = float32(float64(v23[0]))
			AsObjectP(v3).PosVec.Y = float32(float64(v23[1]))
		} else {
			g349RW(unsafe.Pointer(&AsObjectP(v3).PosVec.X), 4)
			g349RW(unsafe.Pointer(&AsObjectP(v3).PosVec.Y), 4)
		}
		AsObjectP(v3).NewPos = AsObjectP(v3).PosVec
	} else {
		g349RW(unsafe.Pointer(&AsObjectP(v3).PosVec.X), 4)
		g349RW(unsafe.Pointer(&AsObjectP(v3).PosVec.Y), 4)
	}
	if v8 >= 10 {
		v19 := g349CStrLen(AsObjectP(v3).IDPtr)
		g349RW(unsafe.Pointer(&v19), 1)
		if nox_crypt_IsReadOnly() == 1 && v19 != 0 {
			p := C.calloc(1, C.size_t(v19)+1)
			AsObjectP(v3).IDPtr = p
			if p == nil {
				return 0
			}
		}
		strPtr := AsObjectP(v3).IDPtr
		g349RW(strPtr, uintptr(v19))
		if strPtr != nil {
			unsafe.Slice((*uint8)(strPtr), int(v19)+1)[int(v19)] = 0
		}
	}
	if v8 >= 20 {
		g349RW(unsafe.Pointer(&AsObjectP(v3).TeamVal.ID), 1)
	}
	if v8 >= 30 {
		v20 := uint8(0)
		for v13 := unsafe.Pointer(AsObjectP(v3).InvFirstItem); v13 != nil; v13 = unsafe.Pointer(AsObjectP(v13).InvNextItem) {
			v20++
		}
		g349RW(unsafe.Pointer(&v20), 1)
		if nox_crypt_IsReadOnly() == 1 {
			AsObjectP(v3).Field34 = uint32(v20)
		}
	}
	if v8 >= 40 {
		g349RW(unsafe.Pointer(&AsObjectP(v3).ScriptIDVal), 4)
		if AsObjectP(v3).ScriptIDVal == 0 && nox_crypt_IsReadOnly() == 1 &&
			!bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) &&
			!bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
			AsObjectP(v3).ScriptIDVal = int(nox_server_NextObjectScriptID())
		}
		if v9 >= 2 {
			cnt := uint16(0)
			for v15 := unsafe.Pointer(AsObjectP(v3).Field129); v15 != nil; v15 = unsafe.Pointer(AsObjectP(v15).Field128) {
				if (uint8(AsObjectP(v15).ObjFlags)&0x20) == 0 && sub_4E3B80(int(AsObjectP(v15).TypeInd)) != 0 {
					cnt++
				}
			}
			if v9 < 5 {
				v22 := uint32(cnt)
				g349RW(unsafe.Pointer(&v22), 4)
				cnt = uint16(v22)
			} else {
				g349RW(unsafe.Pointer(&cnt), 2)
			}
			if nox_crypt_IsReadOnly() != 0 {
				for i := uint16(0); i < cnt; i++ {
					var ownedID int32
					g349RW(unsafe.Pointer(&ownedID), 4)
					if !bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) &&
						!bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
						sub_516F90(C.int(int32(AsObjectP(v3).ScriptIDVal)), C.int(ownedID))
					}
				}
			} else {
				for j := unsafe.Pointer(AsObjectP(v3).Field129); j != nil; j = unsafe.Pointer(AsObjectP(j).Field128) {
					if (uint8(AsObjectP(j).ObjFlags)&0x20) == 0 && sub_4E3B80(int(AsObjectP(j).TypeInd)) != 0 {
						g349RW(unsafe.Pointer(&AsObjectP(j).ScriptIDVal), 4)
					}
				}
			}
		}
		if v9 >= 3 {
			xs := AsObjectP(v3).Field5 & 0x5E
			g349RW(unsafe.Pointer(&xs), 4)
			nox_xxx_unitUnsetXStatus_4E4780((*nox_object_t)(v3), 94)
			nox_xxx_unitSetXStatus_4E4800((*nox_object_t)(v3), xs)
		}
	}
	return 1
}

//export nox_xxx_mapReadWriteObjData_4F4530
func nox_xxx_mapReadWriteObjData_4F4530(a1p *C.nox_object_t, a2 C.int) C.int {
	v2 := unsafe.Pointer(a1p)
	v3 := int32(a2)
	v23 := int32(AsObjectP(v2).Field34)
	v5 := int16(0)
	if v3 >= 40 || nox_crypt_IsReadOnly() == 0 {
		v18 := int16(64)
		g349RW(unsafe.Pointer(&v18), 2)
		v5 = v18
		if v5 > 64 {
			return 0
		}
	}
	if v3 < 40 || v5 < 61 {
		return nox_xxx_readObjectOldVer_4F4170(C.int(uintptr(v2)), C.int(v5), C.int(v3))
	}
	if nox_crypt_IsReadOnly() == 1 {
		AsObjectP(v2).Field34 = 0
	}
	g349RW(unsafe.Pointer(&AsObjectP(v2).Extent), 4)
	g349RW(unsafe.Pointer(&AsObjectP(v2).ScriptIDVal), 4)
	if AsObjectP(v2).ScriptIDVal == 0 && nox_crypt_IsReadOnly() == 1 &&
		!bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) &&
		!bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
		AsObjectP(v2).ScriptIDVal = int(nox_server_NextObjectScriptID())
	}
	if nox_crypt_IsReadOnly() != 0 {
		if v5 < 4 {
			var v22 [2]int32
			g349RW(unsafe.Pointer(&v22[0]), 8)
			AsObjectP(v2).PosVec.X = float32(float64(v22[0]))
			AsObjectP(v2).PosVec.Y = float32(float64(v22[1]))
		} else {
			g349RW(unsafe.Pointer(&AsObjectP(v2).PosVec.X), 4)
			g349RW(unsafe.Pointer(&AsObjectP(v2).PosVec.Y), 4)
		}
		AsObjectP(v2).NewPos = AsObjectP(v2).PosVec
	} else {
		g349RW(unsafe.Pointer(&AsObjectP(v2).PosVec.X), 4)
		g349RW(unsafe.Pointer(&AsObjectP(v2).PosVec.Y), 4)
	}
	hasExt := uint8(sub_4F40A0((*nox_object_t)(v2)))
	g349RW(unsafe.Pointer(&hasExt), 1)
	if hasExt == 0 {
		return 1
	}
	v10 := uint32(AsObjectP(v2).ObjFlags)
	v21 := v10 & 0x11408162
	g349RW(unsafe.Pointer(&v21), 4)
	v11 := v10 & 0xEEBF7E9D
	if (v10 & 0x40) != 0 {
		v11 |= 0x40
	}
	AsObjectP(v2).ObjFlags = object.Flags(v11 | v21)
	if nox_crypt_IsReadOnly() == 1 {
		if (v21 & 0x1000000) != 0 {
			nox_xxx_objectSetOn_4E75B0((*nox_object_t)(v2))
		} else {
			nox_xxx_objectSetOff_4E7600((*nox_object_t)(v2))
		}
	}
	slen := g349CStrLen(AsObjectP(v2).IDPtr)
	g349RW(unsafe.Pointer(&slen), 1)
	if nox_crypt_IsReadOnly() == 1 && slen != 0 {
		p := C.calloc(1, C.size_t(slen)+1)
		AsObjectP(v2).IDPtr = p
		if p == nil {
			return 0
		}
	}
	strPtr := AsObjectP(v2).IDPtr
	g349RW(strPtr, uintptr(slen))
	if strPtr != nil {
		unsafe.Slice((*uint8)(strPtr), int(slen)+1)[int(slen)] = 0
	}
	g349RW(unsafe.Pointer(&AsObjectP(v2).TeamVal.ID), 1)
	v19 := uint8(0)
	for v14 := unsafe.Pointer(AsObjectP(v2).InvFirstItem); v14 != nil; v14 = unsafe.Pointer(AsObjectP(v14).InvNextItem) {
		v19++
	}
	g349RW(unsafe.Pointer(&v19), 1)
	if nox_crypt_IsReadOnly() == 1 {
		AsObjectP(v2).Field34 = uint32(v19)
	}
	cnt := uint16(0)
	for v15 := unsafe.Pointer(AsObjectP(v2).Field129); v15 != nil; v15 = unsafe.Pointer(AsObjectP(v15).Field128) {
		if (uint8(AsObjectP(v15).ObjFlags)&0x20) == 0 && sub_4E3B80(int(AsObjectP(v15).TypeInd)) != 0 {
			cnt++
		}
	}
	g349RW(unsafe.Pointer(&cnt), 2)
	if nox_crypt_IsReadOnly() != 0 {
		for j := uint16(0); j < cnt; j++ {
			var ownedID int32
			g349RW(unsafe.Pointer(&ownedID), 4)
			if !bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) &&
				!bool(C.nox_common_gameFlags_check_40A5C0(0x400000)) {
				sub_516F90(C.int(int32(AsObjectP(v2).ScriptIDVal)), C.int(ownedID))
			}
		}
	} else {
		for k := unsafe.Pointer(AsObjectP(v2).Field129); k != nil; k = unsafe.Pointer(AsObjectP(k).Field128) {
			if (uint8(AsObjectP(k).ObjFlags)&0x20) == 0 && sub_4E3B80(int(AsObjectP(k).TypeInd)) != 0 {
				g349RW(unsafe.Pointer(&AsObjectP(k).ScriptIDVal), 4)
			}
		}
	}
	xs := AsObjectP(v2).Field5 & 0x5E
	g349RW(unsafe.Pointer(&xs), 4)
	nox_xxx_unitUnsetXStatus_4E4780((*nox_object_t)(v2), 94)
	nox_xxx_unitSetXStatus_4E4800((*nox_object_t)(v2), xs)
	if v5 >= 63 {
		if res := nox_xxx_xferReadScriptHandler_4F5580(C.int(uintptr(unsafe.Pointer(&AsObjectP(v2).ScriptPickup))), (*C.char)(unsafe.Pointer(AsObjectP(v2).Field189))); res == 0 {
			return res
		}
	}
	if v5 >= 64 {
		delta := v23 - int32(gameFrame())
		g349RW(unsafe.Pointer(&delta), 4)
		if delta > 0 && nox_crypt_IsReadOnly() == 1 && (uint32(AsObjectP(v2).ObjFlags)&0x400000) != 0 {
			AsObjectP(v2).Field32 = uint32(delta)
		}
	}
	return 1
}
