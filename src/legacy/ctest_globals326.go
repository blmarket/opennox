package legacy

/*
#include "defs.h"
*/
import "C"
import "unsafe"

func g326PlayerAttack(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_playerAttack_538960((*C.nox_object_t)(a1)))
}
