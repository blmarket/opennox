package legacy

import "unsafe"

func g324NetSpellReward(a1, a2, a3, a4 int32) {
	nox_xxx_netSpellRewardCli_45CFE0(int32(a1), int32(a2), int32(a3), int32(a4))
}

func g324NetGuideReward(a1, a2 int32) {
	nox_xxx_netGuideRewardCli_45D140(int32(a1), int32(a2))
}

func g324Sub45D320(a1 int32) int32 {
	return int32(sub_45D320(int32(a1)))
}

func g324Sub45D400(a1 int32) int32 {
	return int32(sub_45D400(int32(a1)))
}

func g324Sub45D7D0(a1, a2 unsafe.Pointer) int32 {
	return int32(sub_45D7D0((*int32)(a1), (*int32)(a2)))
}

func g324Sub45D810() {
	sub_45D810()
}

func g324Book45DBE0(a1 unsafe.Pointer, a2, a3 int32) unsafe.Pointer {
	return nox_xxx_book_45DBE0(a1, int32(a2), int32(a3))
}

func g324SetCursor(a1 int32, a2 int8) int32 {
	return int32(nox_xxx_guiSpellSetCursor_45DF60(int32(a1), int8(a2)))
}

func g324Sub45DFC0(a1 int32) int32 {
	return int32(sub_45DFC0(int32(a1)))
}

func g324UpdateButtonRow(a1 int32) int32 {
	return int32(nox_xxx_clientUpdateButtonRow_45E110(int32(a1)))
}

func g324SetGlobals(plr2576, w956, v520, v496 uint32, pack unsafe.Pointer) {
	dword_8531A0_2576 = uint32(plr2576)
	dword_5d4594_1046956 = uint32(w956)
	dword_5d4594_1047520 = uint32(v520)
	dword_5d4594_1049496 = uint32(v496)
	nox_xxx_aClosewoodengat_587000_133480 = pack
	dword_5d4594_1045432 = 0
}

func g324GetAbilCursor() (uint32, uint32) {
	return uint32(dword_5d4594_1047932), uint32(dword_5d4594_1047936)
}

func g324Get520() uint32 {
	return uint32(dword_5d4594_1047520)
}
