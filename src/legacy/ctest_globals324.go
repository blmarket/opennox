package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME2.h"
#include "client__gui__window.h"
#include "client__gui__guibook.h"
#include "client__gui__guispell.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1046648;
extern uint32_t dword_5d4594_1046956;
extern uint32_t dword_5d4594_1047516;
extern uint32_t dword_5d4594_1047520;
extern uint32_t dword_5d4594_1047932;
extern uint32_t dword_5d4594_1047936;
extern uint32_t dword_5d4594_1049496;
extern uint32_t dword_5d4594_1045432;
extern void* nox_xxx_aClosewoodengat_587000_133480;
*/
import "C"
import "unsafe"

func g324NetSpellReward(a1, a2, a3, a4 int32) {
	C.nox_xxx_netSpellRewardCli_45CFE0(C.int(a1), C.int(a2), C.int(a3), C.int(a4))
}

func g324NetGuideReward(a1, a2 int32) {
	C.nox_xxx_netGuideRewardCli_45D140(C.int(a1), C.int(a2))
}

func g324Sub45D320(a1 int32) int32 {
	return int32(C.sub_45D320(C.int(a1)))
}

func g324Sub45D400(a1 int32) int32 {
	return int32(C.sub_45D400(C.int(a1)))
}

func g324Sub45D7D0(a1, a2 unsafe.Pointer) int32 {
	return int32(C.sub_45D7D0((*C.int)(a1), (*C.int)(a2)))
}

func g324Sub45D810() {
	C.sub_45D810()
}

func g324Book45DBE0(a1 unsafe.Pointer, a2, a3 int32) unsafe.Pointer {
	return C.nox_xxx_book_45DBE0(a1, C.int(a2), C.int(a3))
}

func g324SetCursor(a1 int32, a2 int8) int32 {
	return int32(C.nox_xxx_guiSpellSetCursor_45DF60(C.int(a1), C.char(a2)))
}

func g324Sub45DFC0(a1 int32) int32 {
	return int32(C.sub_45DFC0(C.int(a1)))
}

func g324UpdateButtonRow(a1 int32) int32 {
	return int32(C.nox_xxx_clientUpdateButtonRow_45E110(C.int(a1)))
}

func g324SetGlobals(plr2576, w956, v520, v496 uint32, pack unsafe.Pointer) {
	C.dword_8531A0_2576 = C.uint32_t(plr2576)
	C.dword_5d4594_1046956 = C.uint32_t(w956)
	C.dword_5d4594_1047520 = C.uint32_t(v520)
	C.dword_5d4594_1049496 = C.uint32_t(v496)
	C.nox_xxx_aClosewoodengat_587000_133480 = pack
	C.dword_5d4594_1045432 = 0
}

func g324GetAbilCursor() (uint32, uint32) {
	return uint32(C.dword_5d4594_1047932), uint32(C.dword_5d4594_1047936)
}

func g324Get520() uint32 {
	return uint32(C.dword_5d4594_1047520)
}
