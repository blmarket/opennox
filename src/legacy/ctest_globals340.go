package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME3_3.h"
extern uint32_t dword_5d4594_1565516;
*/
import "C"
import "unsafe"

func g340SwapImportantList(v uint32) uint32 {
	old := uint32(C.dword_5d4594_1565516)
	C.dword_5d4594_1565516 = C.uint32_t(v)
	return old
}

func g340NetImportant(a1 uint8, a2 int32) {
	nox_xxx_netImportant_4E5770(C.uchar(a1), C.int(a2))
}
func g340PlayerRemoveSpawnedStuff(a1 unsafe.Pointer) {
	nox_xxx_playerRemoveSpawnedStuff_4E5AD0((*nox_object_t)(a1))
}
func g340Sub4E5F40(a1 unsafe.Pointer) int32 {
	return int32(sub_4E5F40(C.int(uintptr(a1))))
}
func g340Sub4E5FC0(a1 unsafe.Pointer) {
	sub_4E5FC0(C.int(uintptr(a1)))
}
func g340PlayerLeaveObserver(pl unsafe.Pointer) {
	nox_xxx_playerLeaveObserver_0_4E6AA0((*C.nox_playerInfo)(pl))
}
func g340SpawnSomeBarrel(a1, a2 unsafe.Pointer) {
	nox_xxx_spawnSomeBarrel_4E7470(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g340CollidePlayer(a1, a2 unsafe.Pointer) {
	nox_xxx_collidePlayer_4E8460(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g340CollideDoor(a2, a3 unsafe.Pointer) {
	nox_xxx_collideDoor_4E8AC0(C.int(uintptr(a2)), C.int(uintptr(a3)))
}
func g340Sub4E8E60() int32 {
	return int32(sub_4E8E60())
}
