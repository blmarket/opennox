package legacy

/*
#include "defs.h"
#include "GAME3_3.h"
*/
import "C"
import "unsafe"

func g343CollideArrow(a1, a2 unsafe.Pointer) {
	C.nox_xxx_collideArrow_4EB490(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g343CollideBearTrap(a1, a2 unsafe.Pointer) {
	C.nox_xxx_collideBearTrap_4EB890((*C.int)(a1), C.int(uintptr(a2)))
}
func g343CollidePoisonGasTrap(a1, a2 unsafe.Pointer) {
	C.nox_xxx_collidePoisonGasTrap_4EB910((*C.int)(a1), C.int(uintptr(a2)))
}
func g343CollideBall(a1, a2 unsafe.Pointer) {
	C.nox_xxx_collideBall_4EBA00(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g343Sub4EBB50(a1, a2 unsafe.Pointer) int32 {
	return int32(C.sub_4EBB50(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g343CollideHomeBase(a1, a2 unsafe.Pointer) int16 {
	return int16(C.nox_xxx_collideHomeBase_4EBB80(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g343Sub4EBE40(a1, a2 unsafe.Pointer) {
	C.sub_4EBE40(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g343CollideAnkhQuest(a1, a2 unsafe.Pointer) {
	C.nox_xxx_collideAnkhQuest_4EBF40(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
