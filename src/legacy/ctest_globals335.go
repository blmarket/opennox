package legacy

/*
#include "defs.h"
#include "GAME4_3.h"
*/
import "C"
import "unsafe"

func g335UpdateBlackPowderBarrel(a1 unsafe.Pointer) {
	C.nox_xxx_updateBlackPowderBarrel_53C9A0((*C.float)(a1))
}
func g335UpdateMeteorShower(a2 unsafe.Pointer) {
	C.nox_xxx_updateMeteorShower_53D5A0((*C.float)(a2))
}
func g335MeteorExplode(a6 unsafe.Pointer) {
	C.nox_xxx_meteorExplode_53D6E0(C.int(uintptr(a6)))
}
func g335UpdateArachnaphobia(a1 unsafe.Pointer) {
	C.nox_xxx_updateArachnaphobia_53DA60((*C.int)(a1))
}
func g335UpdateChakramInMotion(a1 unsafe.Pointer) {
	C.nox_xxx_updateChakramInMotion_53DCC0(C.int(uintptr(a1)))
}
func g335UpdateGameBall(a3 unsafe.Pointer) {
	C.nox_xxx_updateGameBall_53DF40(C.int(uintptr(a3)))
}
