package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME2.h"
#include "client__gui__window.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__servopts__playrlst.h"

extern uint32_t dword_5d4594_1045684;
extern uint32_t dword_5d4594_1045688;
extern uint32_t dword_5d4594_1045692;
extern unsigned int dword_5d4594_1046492;
extern uint32_t dword_5d4594_1046496;
extern nox_window* dword_5d4594_1046512;
extern uint32_t dword_5d4594_1046516;
extern uint32_t dword_5d4594_1046520;
extern uint32_t dword_5d4594_1045432;
*/
import "C"
import "unsafe"

func g322Sub456D00(a1 int32, out unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_456D00(C.int(a1), (*C.wchar2_t)(out)))
}

func g322Sub456EA0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_456EA0((*C.wchar2_t)(a1)))
}

func g322Sub456F10(a1 unsafe.Pointer, a2 int32) int32 {
	return int32(C.sub_456F10((*C.wchar2_t)(a1), C.int(a2)))
}

func g322Sub456FA0() int32 {
	return int32(C.sub_456FA0())
}

func g322Sub457140(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(C.sub_457140(C.int(a1), (*C.wchar2_t)(a2)))
}

func g322Sub4573A0() int32 {
	return int32(C.sub_4573A0())
}

func g322Sub457460(a1 unsafe.Pointer) int32 {
	return int32(C.sub_457460(C.int(uintptr(a1))))
}

func g322TryHide() int32 {
	return int32(C.nox_xxx_guiServerOptionsTryHide_4574D0())
}

func g322ServOptsProc(a1, a2, a3, a4 int32) int32 {
	return int32(C.nox_xxx_guiServerOptionsProc_458590(C.int(a1), C.int(a2), C.int(a3), C.int(a4)))
}

func g322Sub459A40(a1 unsafe.Pointer) int32 {
	return int32(C.sub_459A40((*C.char)(a1)))
}

func g322Sub459AA0(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_459AA0(a1))
}

func g322Sub459C30() int32 {
	return int32(C.sub_459C30())
}

func g322NextMinimapObj(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_cliNextMinimapObj_459EC0(C.int(uintptr(a1))))
}

func g322SetPlayrlstWins(w684, w688, w692 uint32) {
	C.dword_5d4594_1045684 = C.uint32_t(w684)
	C.dword_5d4594_1045688 = C.uint32_t(w688)
	C.dword_5d4594_1045692 = C.uint32_t(w692)
}

func g322SetServOptWins(w492, w496 uint32, w512 unsafe.Pointer, w516, w520 uint32) {
	C.dword_5d4594_1046492 = C.uint(w492)
	C.dword_5d4594_1046496 = C.uint32_t(w496)
	C.dword_5d4594_1046512 = (*C.nox_window)(w512)
	C.dword_5d4594_1046516 = C.uint32_t(w516)
	C.dword_5d4594_1046520 = C.uint32_t(w520)
}

func g322InitList(p unsafe.Pointer) {
	C.nox_common_list_clear_425760((*C.nox_list_item_t)(p))
}
