package legacy

import "unsafe"

func g322Sub456D00(a1 int32, out unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_456D00(int32(a1), (*uint16)(out)))
}

func g322Sub456EA0(a1 unsafe.Pointer) int32 {
	return int32(sub_456EA0((*uint16)(a1)))
}

func g322Sub456F10(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(sub_456F10((*uint16)(a1), int32(a2)))
}

func g322Sub456FA0() int32 {
	return int32(sub_456FA0())
}

func g322Sub457140(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_457140(int32(a1), (*uint16)(a2)))
}

func g322Sub4573A0() int32 {
	return int32(sub_4573A0())
}

func g322Sub457460(a1 unsafe.Pointer) int32 {
	return int32(sub_457460(int32(uintptr(a1))))
}

func g322TryHide() int32 {
	return int32(nox_xxx_guiServerOptionsTryHide_4574D0())
}

func g322ServOptsProc(a1, a2, a3, a4 int32) int32 {
	return int32(nox_xxx_guiServerOptionsProc_458590(int32(a1), int32(a2), int32(a3), int32(a4)))
}

func g322Sub459A40(a1 unsafe.Pointer) int32 {
	return int32(sub_459A40((*int8)(a1)))
}

func g322Sub459AA0(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_459AA0(a1))
}

func g322Sub459C30() int32 {
	return int32(sub_459C30())
}

func g322NextMinimapObj(a1 unsafe.Pointer) int32 {
	return int32(nox_xxx_cliNextMinimapObj_459EC0(int32(uintptr(a1))))
}

func g322SetPlayrlstWins(w684, w688, w692 uint32) {
	dword_5d4594_1045684 = uint32(w684)
	dword_5d4594_1045688 = uint32(w688)
	dword_5d4594_1045692 = uint32(w692)
}

func g322SetServOptWins(w492, w496 uint32, w512 unsafe.Pointer, w516, w520 uint32) {
	dword_5d4594_1046492 = uint32(w492)
	dword_5d4594_1046496 = uint32(w496)
	dword_5d4594_1046512 = (*nox_window)(w512)
	dword_5d4594_1046516 = uint32(w516)
	dword_5d4594_1046520 = uint32(w520)
}

func g322InitList(p unsafe.Pointer) {
	nox_common_list_clear_425760((*nox_list_item_t)(p))
}
