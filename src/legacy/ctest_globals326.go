package legacy

/*
#include "defs.h"
#include "GAME4_3.h"
*/
import "C"
import "unsafe"

func g326PlayerAttack(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_playerAttack_538960((*C.nox_object_t)(a1)))
}
