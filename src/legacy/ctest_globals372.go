package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "unsafe"

func fire372(p unsafe.Pointer) int { return int(C.nox_xxx_firewalkTick_52ED40((*C.float)(p))) }
func charge372(p int32) int        { return int(C.sub_52EF30(C.int(p))) }
func launch372(p int32) int        { return int(C.sub_52EFD0(C.int(p))) }
