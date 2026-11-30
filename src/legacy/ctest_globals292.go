package legacy

/*
#include "GAME2_3.h"
#include "client__gui__guivote.h"
#include "client__network__deathmsg.h"
int sub_495430();
extern uint32_t dword_5d4594_1197308;
extern uint32_t dword_5d4594_1197352;
extern uint32_t dword_5d4594_1197356;
extern uint32_t dword_5d4594_1203832;
extern uint32_t dword_5d4594_1203836;
extern uint32_t dword_5d4594_1203840;
extern int nox_win_width;
extern int nox_win_height;
*/
import "C"
import "unsafe"

func ctest_nox_xxx_guiKick_48D0A0(a1, a2 int32, a3 *int32, a4 int32) int32 {
	return int32(C.nox_xxx_guiKick_48D0A0(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}

func ctest_sub_48D5A0(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(C.sub_48D5A0(C.int(a1)))
}

func ctest_sub_48D660() int32 {
	return int32(C.sub_48D660())
}

func ctest_sub_48E000(a1 unsafe.Pointer, a2 *uint32) bool {
	return bool(C.sub_48E000((*C.int4)(a1), (*C.uint32_t)(a2)))
}

func ctest_sub_48E240(a1 int32, a2 unsafe.Pointer) int8 {
	return int8(C.sub_48E240(C.int(a1), (*C.nox_chat_bubble_t)(a2)))
}

func ctest_sub_48E5C0(a1 unsafe.Pointer, a2, a3 int32) int32 {
	return int32(C.sub_48E5C0((*C.nox_chat_bubble_t)(a1), C.int(a2), C.int(a3)))
}

func ctest_nox_xxx_netCliProcUpdateStream_494A60(a1 *byte, a2 int32, a3 *uint32) int32 {
	return int32(C.nox_xxx_netCliProcUpdateStream_494A60((*C.uchar)(a1), C.int(a2), (*C.uint32_t)(a3)))
}

func ctest_nox_xxx_netCliUpdateStream2_494C30(a1 *byte, a2 int32, a3 *int32) int32 {
	return int32(uintptr(unsafe.Pointer(C.nox_xxx_netCliUpdateStream2_494C30((*C.uchar)(a1), C.int(a2), (*C.int)(a3)))))
}

func ctest_sub_495210(a1 int32) int32 {
	return int32(C.sub_495210(C.int(a1)))
}

func ctest_sub_495430() int32 {
	return int32(C.sub_495430())
}

func ctestvar292_1197308() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1197308), 4
}

func ctestvar292_1197352() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1197352), 4
}

func ctestvar292_1197356() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1197356), 4
}

func ctestvar292_1203832() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1203832), 4
}

func ctestvar292_1203836() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1203836), 4
}

func ctestvar292_1203840() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_1203840), 4
}

func ctestvar292_winSize() (*int32, *int32) {
	return (*int32)(unsafe.Pointer(&C.nox_win_width)), (*int32)(unsafe.Pointer(&C.nox_win_height))
}
