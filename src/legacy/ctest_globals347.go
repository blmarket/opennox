package legacy

/*
#include <stdint.h>
#include "defs.h"
#include "GAME3_3.h"
*/
import "C"
import "unsafe"

func g347RewardMakeArmor(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_rewardMakeArmor_4F0E80(C.int(uintptr(a1)), C.uint(a2)))
}

func g347RewardMakeWeapon(a1 unsafe.Pointer, a2 uint32) unsafe.Pointer {
	return unsafe.Pointer(uintptr(C.nox_xxx_rewardMakeWeapon_4F14E0(C.int(uintptr(a1)), C.uint(a2))))
}
