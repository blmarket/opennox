package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

func g360Point(p unsafe.Pointer) int { return int(C.nox_xxx_netSendPointFx_522FF0(-2, (*C.float2)(p))) }
func g360Pair(p unsafe.Pointer) int  { return int(C.sub_523150(-2, 13, (*C.float)(p))) }
func g360Spark(p unsafe.Pointer) int {
	return int(C.nox_xxx_netSparkExplosionFx_5231B0((*C.float)(p), -3))
}
func g360Break(p unsafe.Pointer) { C.nox_xxx_sendGeneratorBreakFX_523200((*C.float)(p), -3) }
func g360Trap(p unsafe.Pointer)  { C.nox_xxx_sendArrowTrapFX_5238A0((*C.float)(p), -3) }
func g360Vamp(p unsafe.Pointer) int {
	return int(C.nox_xxx_netSendVampFx_523270(17, (*C.short)(p), -123))
}
func g360Spawn(p unsafe.Pointer) { C.nox_xxx_sendGeneratorSpawnFX_523830((*C.int4)(p), -123) }
func g360Shield(obj, p unsafe.Pointer) int {
	return int(C.nox_xxx_netSendShieldFx_523670(C.int(uintptr(obj)), (*C.float)(p)))
}
func g360Update(player, obj unsafe.Pointer) int {
	return int(C.nox_xxx_netUpdateObjectSpecial_527E50((*C.nox_object_t)(player), (*C.nox_object_t)(obj)))
}
