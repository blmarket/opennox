package legacy

import "unsafe"

func g320Sub44E110() unsafe.Pointer {
	return unsafe.Pointer(sub_44E110())
}

func g320Sub44E8B0() float64 {
	return float64(sub_44E8B0())
}

func g320WndQuestBriefProc(a1, a2, a3, a4 int32) int32 {
	return int32(nox_client_wndQuestBriefProc_44E630(int32(a1), int32(a2), int32(a3), int32(a4)))
}

func g320Sub451850(a2 int32, a3 unsafe.Pointer) int32 {
	return int32(sub_451850(int32(a2), a3))
}

func g320Sub4519C0() {
	sub_4519C0()
}

func g320Sub451CA0(a1 unsafe.Pointer) int32 {
	return int32(sub_451CA0((*uint32)(a1)))
}

func g320Sub452050(a1 unsafe.Pointer) {
	sub_452050((*uint32)(a1))
}

func g320Draw452300(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_draw_452300((*uint32)(a1)))
}

func g320ReadAVNT(mf unsafe.Pointer, buf unsafe.Pointer) int32 {
	return int32(nox_thing_read_AVNT_452890((*nox_memfile)(mf), buf))
}

func g320Sub452BD0(mf unsafe.Pointer, buf unsafe.Pointer) int32 {
	return int32(sub_452BD0(int32(uintptr(mf)), (*int8)(buf)))
}

func g320PlaySoundSpecial(a1, a2 int32) {
	nox_xxx_clientPlaySoundSpecial_452D80(int32(a1), int32(a2))
}

func g320Sub452DC0(a1, a2, a3 int32) {
	sub_452DC0(int32(a1), int32(a2), int32(a3))
}

func g320Sub452E10(a1, a2, a3 int32) {
	sub_452E10(int32(a1), int32(a2), int32(a3))
}

func g320Set44E110Ptrs(font uint32, ptrs [12]uint32) {
	dword_5d4594_832484 = uint32(font)
	dword_5d4594_832496 = uint32(ptrs[0])
	dword_5d4594_832492 = uint32(ptrs[1])
	dword_5d4594_832500 = uint32(ptrs[2])
	dword_5d4594_832504 = uint32(ptrs[3])
	dword_5d4594_832508 = uint32(ptrs[4])
	dword_5d4594_832512 = uint32(ptrs[5])
	dword_5d4594_832516 = uint32(ptrs[6])
	dword_5d4594_832520 = uint32(ptrs[7])
	dword_5d4594_832524 = uint32(ptrs[8])
	dword_5d4594_832528 = uint32(ptrs[9])
	dword_5d4594_832532 = uint32(ptrs[10])
	dword_5d4594_832536 = uint32(ptrs[11])
}

func g320Set831220(v uint32) {
	dword_5d4594_831220 = uint32(v)
}

func g320SetAudioFlags(v432, v126996, v420, v424, v428, v436 uint32) {
	dword_5d4594_1045432 = uint32(v432)
	dword_587000_126996 = uint32(v126996)
	dword_5d4594_1045420 = uint32(v420)
	dword_5d4594_1045424 = uint32(v424)
	dword_5d4594_1045428 = uint32(v428)
	dword_5d4594_1045436 = uint32(v436)
}

func g320GetSndName(id int32) string {
	p := nox_xxx_getSndName_40AF80(int(id))
	if p == nil {
		return ""
	}
	return GoString(p)
}

func g320GetSoundEntry(id int32) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_draw_452270(int32(id)))
}

func g320InitCommonList(p unsafe.Pointer) {
	nox_common_list_clear_425760((*nox_list_item_t)(p))
}
