package legacy

/*
#include "defs.h"
#include "GAME4_3.h"
*/
import "C"
import "unsafe"

func g328SpellBlink1(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_spellBlink1_530380((*C.int)(a1)))
}

func g328TeleportCreateWake(a1 unsafe.Pointer, a2, a3 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_spellTeleportCreateWake_530560(C.int(uintptr(a1)), (*C.int)(a2), (*C.uint32_t)(a3)))
}

func g328Sub5305D0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_5305D0((*C.uint32_t)(a1)))
}

func g328Sub530650(a1 unsafe.Pointer) int32 {
	return int32(C.sub_530650((*C.int)(a1)))
}

func g328CastTele(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_castTele_530820(C.int(uintptr(a1))))
}

func g328Sub530880(a1 unsafe.Pointer) int32 {
	return int32(C.sub_530880((*C.int)(a1)))
}

func g328CastTTT(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_castTTT_530B70((*C.int)(a1)))
}

func g328Sub530CA0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_530CA0(C.int(uintptr(a1))))
}

func g328Sub530D30(a1 unsafe.Pointer) int32 {
	return int32(C.sub_530D30((*C.int)(a1)))
}
