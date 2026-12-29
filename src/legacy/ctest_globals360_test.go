package legacy

import "unsafe"

func g360Point(p unsafe.Pointer) int { return int(nox_xxx_netSendPointFx_522FF0(-2, (*float2)(p))) }
func g360Pair(p unsafe.Pointer) int  { return int(sub_523150(-2, 13, (*float32)(p))) }
func g360Spark(p unsafe.Pointer) int {
	return int(nox_xxx_netSparkExplosionFx_5231B0((*float32)(p), -3))
}
func g360Break(p unsafe.Pointer) { nox_xxx_sendGeneratorBreakFX_523200((*float32)(p), -3) }
func g360Trap(p unsafe.Pointer)  { nox_xxx_sendArrowTrapFX_5238A0((*float32)(p), -3) }
func g360Vamp(p unsafe.Pointer) int {
	return int(nox_xxx_netSendVampFx_523270(17, (*int16)(p), -123))
}
func g360Spawn(p unsafe.Pointer) { nox_xxx_sendGeneratorSpawnFX_523830((*int4)(p), -123) }
func g360Shield(obj, p unsafe.Pointer) int {
	return int(nox_xxx_netSendShieldFx_523670(int32(uintptr(obj)), (*float32)(p)))
}
func g360Update(player, obj unsafe.Pointer) int {
	return int(nox_xxx_netUpdateObjectSpecial_527E50((*nox_object_t)(player), (*nox_object_t)(obj)))
}
