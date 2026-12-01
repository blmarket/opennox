package legacy

/*
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME2.h"
#include "GAME2_2.h"
#include "client__audio__audevent.h"

extern uint32_t dword_5d4594_832484;
extern uint32_t dword_5d4594_832492;
extern uint32_t dword_5d4594_832496;
extern uint32_t dword_5d4594_832500;
extern uint32_t dword_5d4594_832504;
extern uint32_t dword_5d4594_832508;
extern uint32_t dword_5d4594_832512;
extern uint32_t dword_5d4594_832516;
extern uint32_t dword_5d4594_832520;
extern uint32_t dword_5d4594_832524;
extern uint32_t dword_5d4594_832528;
extern uint32_t dword_5d4594_832532;
extern uint32_t dword_5d4594_832536;

extern uint32_t dword_5d4594_831220;
extern uint32_t dword_5d4594_831236;
extern uint32_t dword_5d4594_831244;
extern uint32_t dword_5d4594_831256;
extern uint32_t dword_5d4594_831276;

extern uint32_t dword_5d4594_1045420;
extern uint32_t dword_5d4594_1045424;
extern uint32_t dword_5d4594_1045428;
extern uint32_t dword_5d4594_1045432;
extern uint32_t dword_5d4594_1045436;
extern uint32_t dword_587000_126996;
extern void* dword_587000_127004;

int sub_451850(int a2, void* a3p);
void sub_4519C0();
*/
import "C"
import "unsafe"

func g320Sub44E110() unsafe.Pointer {
	return unsafe.Pointer(C.sub_44E110())
}

func g320Sub44E8B0() float64 {
	return float64(C.sub_44E8B0())
}

func g320WndQuestBriefProc(a1, a2, a3, a4 int32) int32 {
	return int32(C.nox_client_wndQuestBriefProc_44E630(C.int(a1), C.int(a2), C.int(a3), C.int(a4)))
}

func g320Sub451850(a2 int32, a3 unsafe.Pointer) int32 {
	return int32(C.sub_451850(C.int(a2), a3))
}

func g320Sub4519C0() {
	C.sub_4519C0()
}

func g320Sub451CA0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_451CA0((*C.uint32_t)(a1)))
}

func g320Sub452050(a1 unsafe.Pointer) {
	C.sub_452050((*C.uint32_t)(a1))
}

func g320Draw452300(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_draw_452300((*C.uint32_t)(a1)))
}

func g320ReadAVNT(mf unsafe.Pointer, buf unsafe.Pointer) int32 {
	return int32(C.nox_thing_read_AVNT_452890((*C.nox_memfile)(mf), buf))
}

func g320Sub452BD0(mf unsafe.Pointer, buf unsafe.Pointer) int32 {
	return int32(C.sub_452BD0(C.int(uintptr(mf)), (*C.char)(buf)))
}

func g320PlaySoundSpecial(a1, a2 int32) {
	C.nox_xxx_clientPlaySoundSpecial_452D80(C.int(a1), C.int(a2))
}

func g320Sub452DC0(a1, a2, a3 int32) {
	C.sub_452DC0(C.int(a1), C.int(a2), C.int(a3))
}

func g320Sub452E10(a1, a2, a3 int32) {
	C.sub_452E10(C.int(a1), C.int(a2), C.int(a3))
}

func g320Set44E110Ptrs(font uint32, ptrs [12]uint32) {
	C.dword_5d4594_832484 = C.uint32_t(font)
	C.dword_5d4594_832496 = C.uint32_t(ptrs[0])
	C.dword_5d4594_832492 = C.uint32_t(ptrs[1])
	C.dword_5d4594_832500 = C.uint32_t(ptrs[2])
	C.dword_5d4594_832504 = C.uint32_t(ptrs[3])
	C.dword_5d4594_832508 = C.uint32_t(ptrs[4])
	C.dword_5d4594_832512 = C.uint32_t(ptrs[5])
	C.dword_5d4594_832516 = C.uint32_t(ptrs[6])
	C.dword_5d4594_832520 = C.uint32_t(ptrs[7])
	C.dword_5d4594_832524 = C.uint32_t(ptrs[8])
	C.dword_5d4594_832528 = C.uint32_t(ptrs[9])
	C.dword_5d4594_832532 = C.uint32_t(ptrs[10])
	C.dword_5d4594_832536 = C.uint32_t(ptrs[11])
}

func g320Set831220(v uint32) {
	C.dword_5d4594_831220 = C.uint32_t(v)
}

func g320SetAudioFlags(v432, v126996, v420, v424, v428, v436 uint32) {
	C.dword_5d4594_1045432 = C.uint32_t(v432)
	C.dword_587000_126996 = C.uint32_t(v126996)
	C.dword_5d4594_1045420 = C.uint32_t(v420)
	C.dword_5d4594_1045424 = C.uint32_t(v424)
	C.dword_5d4594_1045428 = C.uint32_t(v428)
	C.dword_5d4594_1045436 = C.uint32_t(v436)
}

func g320GetSndName(id int32) string {
	p := C.nox_xxx_getSndName_40AF80(C.int(id))
	if p == nil {
		return ""
	}
	return C.GoString(p)
}

func g320GetSoundEntry(id int32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_draw_452270(C.int(id)))
}

func g320InitCommonList(p unsafe.Pointer) {
	C.nox_common_list_clear_425760((*C.nox_list_item_t)(p))
}
