package legacy

/*
#include "defs.h"
#include "GAME3_3.h"
*/
import "C"
import "unsafe"

func g344Sub4ED050(a1, a2 unsafe.Pointer) {
	C.sub_4ED050(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g344Sub4ED0C0(a1, obj unsafe.Pointer) {
	C.sub_4ED0C0((*C.nox_object_t)(a1), (*C.nox_object_t)(obj))
}
func g344DropDefault(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_dropDefault_4ED290((*C.nox_object_t)(a1), (*C.nox_object_t)(a2), (*C.float2)(a3)))
}
func g344GlyphDrop(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_GlyphDrop_4ED500(C.int(uintptr(a1)), C.int(uintptr(a2)), (*C.float2)(a3)))
}
func g344DropTrap(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_dropTrap_4ED580(C.int(uintptr(a1)), C.int(uintptr(a2)), (*C.float2)(a3)))
}
func g344DropCrown(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_dropCrown_4ED5E0(C.int(uintptr(a1)), C.int(uintptr(a2)), (*C.int)(a3)))
}
func g344DropTreasure(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_dropTreasure_4ED710(C.int(uintptr(a1)), C.int(uintptr(a2)), (*C.int)(a3)))
}
func g344Drop4ED790(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_drop_4ED790((*C.nox_object_t)(a1), (*C.nox_object_t)(a2), (*C.float2)(a3)))
}
func g344Drop4ED810(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_drop_4ED810(C.int(uintptr(a1)), C.int(uintptr(a2)), (*C.float)(a3)))
}
func g344InvForceDropItem(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_invForceDropItem_4ED930(C.int(uintptr(a1)), (*C.uint32_t)(a2)))
}
func g344Sub4ED970(r float32, a2, a3 unsafe.Pointer) {
	C.sub_4ED970(C.float(r), (*C.float2)(a2), (*C.float2)(a3))
}
func g344DropAllItems(a1 unsafe.Pointer) {
	C.nox_xxx_dropAllItems_4EDA40((*C.uint32_t)(a1))
}
func g344Sub4EDDE0(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.sub_4EDDE0(C.int(uintptr(a1)), (*C.uint32_t)(a2), (*C.int)(a3)))
}
func g344DropFood(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_dropFood_4EDE50(C.int(uintptr(a1)), C.int(uintptr(a2)), (*C.int)(a3)))
}
