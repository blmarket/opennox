package legacy

/*
#include "defs.h"
#include "GAME4_3.h"
*/
import "C"
import "unsafe"

func g337UseLesserFireballStaff(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_useLesserFireballStaff_53F290(C.int(uintptr(a1)), (*C.uint32_t)(a2)))
}
func g337WandShot(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer, a4 uint32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_wandShot_53F480(C.int(uintptr(a1)), C.int(a2), (*C.int)(a3), (*C.uint32_t)(unsafe.Pointer(uintptr(a4)))))
}
func g337UseWandCastSpell(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_useWandCastSpell_53F4F0(C.int(uintptr(a1)), (*C.uint32_t)(a2)))
}
func g337UseFireWand(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_useFireWand_53F670(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g337RespawnPlayerImpl(a1 unsafe.Pointer, a2 int32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_respawnPlayerImpl_53FBC0((*C.float)(a1), C.int(a2)))
}
func g337CastPixies(a1 int32, a2, a3, a4, a5 unsafe.Pointer, a6 int32) int32 {
	return int32(C.nox_xxx_castPixies_540440(C.int(a1), C.int(uintptr(a2)), C.int(uintptr(a3)), C.int(uintptr(a4)), C.int(uintptr(a5)), C.int(a6)))
}
func g337MobCastInversion(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_mobCastInversion_5408D0(C.int(uintptr(a1))))
}
func g337MobCast(a1 int32, a2, a3 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_mobCast_541300(C.int(a1), (*C.uint32_t)(a2), C.int(uintptr(a3))))
}
func g337MobActionCast(a1 unsafe.Pointer, a2 int32) int8 {
	return int8(C.nox_xxx_mobActionCast_5413B0((*C.nox_object_t)(a1), C.int(a2)))
}
