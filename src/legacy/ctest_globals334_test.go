package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func g334UpdateProjTrail(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_updateProjTrail_53AEC0(int32(uintptr(a1))))
}
func g334SpellFlyUpdate(a1 unsafe.Pointer) {
	nox_xxx_spellFlyUpdate_53B940(int32(uintptr(a1)))
}
func g334UpdateAntiSpellProj(a1 unsafe.Pointer) {
	nox_xxx_updateAntiSpellProj_53BB00(int32(uintptr(a1)))
}
func g334Sub53C240(a1, arg4 unsafe.Pointer) {
	sub_53C240((*float32)(a1), int32(uintptr(arg4)))
}
func g334UpdateObelisk(a1 unsafe.Pointer) int32 {
	return nox_xxx_updateObelisk_53C580(int32(uintptr(a1)))
}
func g334GetRechargeRate(a1 *server.Object) int32 {
	return nox_xxx_getRechargeRate_53C940(a1)
}
func g334Nullsub36Ptr() uint32 {
	return uint32(uintptr(unsafe.Pointer(modifDamageFuncReplenishment)))
}
