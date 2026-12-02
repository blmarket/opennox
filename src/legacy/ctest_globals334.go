package legacy

/*
#include "defs.h"
#include "GAME4_3.h"

extern void nullsub_36();
static void* g334_get_nullsub36(void) { return (void*)nullsub_36; }
*/
import "C"
import "unsafe"

func g334UpdateProjTrail(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_updateProjTrail_53AEC0(C.int(uintptr(a1))))
}
func g334SpellFlyUpdate(a1 unsafe.Pointer) {
	C.nox_xxx_spellFlyUpdate_53B940(C.int(uintptr(a1)))
}
func g334UpdateAntiSpellProj(a1 unsafe.Pointer) {
	C.nox_xxx_updateAntiSpellProj_53BB00(C.int(uintptr(a1)))
}
func g334Sub53C240(a1, arg4 unsafe.Pointer) {
	C.sub_53C240((*C.float)(a1), C.int(uintptr(arg4)))
}
func g334UpdateObelisk(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_updateObelisk_53C580(C.int(uintptr(a1))))
}
func g334GetRechargeRate(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_getRechargeRate_53C940((*C.uint32_t)(a1)))
}
func g334Nullsub36Ptr() uint32 { return uint32(uintptr(C.g334_get_nullsub36())) }
