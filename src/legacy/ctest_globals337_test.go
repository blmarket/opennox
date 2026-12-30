package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func g337UseLesserFireballStaff(a1, a2 unsafe.Pointer) int32 {
	return int32(nox_xxx_useLesserFireballStaff_53F290(int32(uintptr(a1)), (*uint32)(a2)))
}
func g337WandShot(a1 unsafe.Pointer, a2 int32, a3 *float2, a4 uint32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_wandShot_53F480(int32(uintptr(a1)), int32(a2), a3, (*uint32)(unsafe.Pointer(uintptr(a4)))))
}
func g337UseWandCastSpell(a1, a2 unsafe.Pointer) int32 {
	return int32(nox_xxx_useWandCastSpell_53F4F0(int32(uintptr(a1)), (*uint32)(a2)))
}
func g337UseFireWand(a1 unsafe.Pointer, a2 *server.Object) int32 {
	return int32(nox_xxx_useFireWand_53F670(int32(uintptr(a1)), a2))
}
func g337RespawnPlayerImpl(a1 unsafe.Pointer, a2 int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_respawnPlayerImpl_53FBC0((*float32)(a1), int32(a2)))
}
func g337CastPixies(a1 int32, a2, a3, a4, a5 unsafe.Pointer, a6 int32) int32 {
	return int32(nox_xxx_castPixies_540440(int32(a1), int32(uintptr(a2)), int32(uintptr(a3)), int32(uintptr(a4)), int32(uintptr(a5)), int32(a6)))
}
func g337MobCastInversion(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_mobCastInversion_5408D0(int32(uintptr(a1))))
}
func g337MobCast(a1 int32, a2, a3 unsafe.Pointer) int8 {
	return int8(nox_xxx_mobCast_541300(int32(a1), (*uint32)(a2), int32(uintptr(a3))))
}
func g337MobActionCast(a1 *nox_object_t, a2 int32) int8 {
	return int8(nox_xxx_mobActionCast_5413B0(a1, int32(a2)))
}
