package legacy

import "unsafe"

func g328SpellBlink1(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_spellBlink1_530380((*int32)(a1)))
}

func g328TeleportCreateWake(a1 unsafe.Pointer, a2, a3 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_spellTeleportCreateWake_530560(int32(uintptr(a1)), (*int32)(a2), (*uint32)(a3)))
}

func g328Sub5305D0(a1 unsafe.Pointer) int32 {
	return int32(sub_5305D0((*uint32)(a1)))
}

func g328Sub530650(a1 unsafe.Pointer) int32 {
	return int32(sub_530650((*int32)(a1)))
}

func g328CastTele(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_castTele_530820(int32(uintptr(a1))))
}

func g328Sub530880(a1 unsafe.Pointer) int32 {
	return int32(sub_530880((*int32)(a1)))
}

func g328CastTTT(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_castTTT_530B70((*int32)(a1)))
}

func g328Sub530CA0(a1 unsafe.Pointer) int32 {
	return int32(sub_530CA0(int32(uintptr(a1))))
}

func g328Sub530D30(a1 unsafe.Pointer) int32 {
	return int32(sub_530D30((*int32)(a1)))
}
