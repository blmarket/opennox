package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import (
	"math"
	"unsafe"
)

func healStart373(p unsafe.Pointer) int { return int(C.sub_52F220((*C.int)(p))) }
func heal373(p int32) int               { return int(C.sub_52F2E0(C.float(math.Float32frombits(uint32(p))))) }
func channel373(p int32) int            { return int(C.sub_52F460(C.float(math.Float32frombits(uint32(p))))) }
func shield373(p unsafe.Pointer) int    { return int(C.nox_xxx_castShield1_52F5A0((*C.uint32_t)(p))) }
func end373(p int32) int                { return int(C.sub_52F670(C.int(p))) }
func hit373(p int32, n int)             { C.nox_xxx_unitShield_52F690(C.int(p), C.int(n)) }
func reduce373(p int32, n int, src int32) int {
	v := C.int(n)
	C.nox_xxx_unitShieldReduceDamage_52F710(C.int(p), &v, 77, C.int(src))
	return int(v)
}
func lightning373(p int32) int { return int(C.nox_xxx_onStartLightning_52F820(C.int(p))) }
