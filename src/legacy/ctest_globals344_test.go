package legacy

import "unsafe"

func g344Sub4ED050(a1, a2 unsafe.Pointer) {
	sub_4ED050(int32(uintptr(a1)), int32(uintptr(a2)))
}
func g344Sub4ED0C0(a1, obj unsafe.Pointer) {
	sub_4ED0C0((*nox_object_t)(a1), (*nox_object_t)(obj))
}
func g344DropDefault(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_dropDefault_4ED290((*nox_object_t)(a1), (*nox_object_t)(a2), (*float2)(a3)))
}
func g344GlyphDrop(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_GlyphDrop_4ED500(int32(uintptr(a1)), int32(uintptr(a2)), (*float2)(a3)))
}
func g344DropTrap(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_dropTrap_4ED580(int32(uintptr(a1)), int32(uintptr(a2)), (*float2)(a3)))
}
func g344DropCrown(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_dropCrown_4ED5E0(int32(uintptr(a1)), int32(uintptr(a2)), (*int32)(a3)))
}
func g344DropTreasure(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_dropTreasure_4ED710(int32(uintptr(a1)), int32(uintptr(a2)), (*int32)(a3)))
}
func g344Drop4ED790(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_drop_4ED790((*nox_object_t)(a1), (*nox_object_t)(a2), (*float2)(a3)))
}
func g344Drop4ED810(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_drop_4ED810(int32(uintptr(a1)), int32(uintptr(a2)), (*float32)(a3)))
}
func g344InvForceDropItem(a1, a2 unsafe.Pointer) int32 {
	return int32(nox_xxx_invForceDropItem_4ED930(int32(uintptr(a1)), (*uint32)(a2)))
}
func g344Sub4ED970(r float32, a2, a3 unsafe.Pointer) {
	sub_4ED970(float32(r), (*float2)(a2), (*float2)(a3))
}
func g344DropAllItems(a1 unsafe.Pointer) {
	nox_xxx_dropAllItems_4EDA40((*uint32)(a1))
}
func g344Sub4EDDE0(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(sub_4EDDE0(int32(uintptr(a1)), (*uint32)(a2), (*int32)(a3)))
}
func g344DropFood(a1, a2, a3 unsafe.Pointer) int32 {
	return int32(nox_xxx_dropFood_4EDE50(int32(uintptr(a1)), int32(uintptr(a2)), (*int32)(a3)))
}
