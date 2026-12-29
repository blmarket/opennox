package legacy

import "unsafe"

func g349Xfer(a1 uint16, a2 unsafe.Pointer, a3 int32) int32 {
	return int32(nox_xxx_xfer_4F3E30(uint16(a1), (*nox_object_t)(a2), int32(a3)))
}

func g349ServMapLoadPlaceObj(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_servMapLoadPlaceObj_4F3F50((*nox_object_t)(a1), int32(a2), a3))
}

func g349ReadObjectOldVer(a1 unsafe.Pointer, a2, a3 int32) int32 {
	return int32(nox_xxx_readObjectOldVer_4F4170(int32(uintptr(a1)), int32(a2), int32(a3)))
}

func g349MapReadWriteObjData(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(nox_xxx_mapReadWriteObjData_4F4530((*nox_object_t)(a1), int32(a2)))
}
