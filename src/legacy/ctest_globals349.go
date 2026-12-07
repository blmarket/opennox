package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME3_3.h"
*/
import "C"
import "unsafe"

func g349Xfer(a1 uint16, a2 unsafe.Pointer, a3 int32) int32 {
	return int32(C.nox_xxx_xfer_4F3E30(C.ushort(a1), (*C.nox_object_t)(a2), C.int(a3)))
}

func g349ServMapLoadPlaceObj(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_servMapLoadPlaceObj_4F3F50((*C.nox_object_t)(a1), C.int(a2), a3))
}

func g349ReadObjectOldVer(a1 unsafe.Pointer, a2, a3 int32) int32 {
	return int32(C.nox_xxx_readObjectOldVer_4F4170(C.int(uintptr(a1)), C.int(a2), C.int(a3)))
}

func g349MapReadWriteObjData(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(a1), C.int(a2)))
}
