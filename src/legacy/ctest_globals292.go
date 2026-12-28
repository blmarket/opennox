package legacy

import "unsafe"

func ctest_nox_xxx_guiKick_48D0A0(a1, a2 int32, a3 *int32, a4 int32) int32 {
	return int32(nox_xxx_guiKick_48D0A0(int32(a1), int32(a2), (*int32)(a3), int32(a4)))
}

func ctest_sub_48D5A0(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(sub_48D5A0(int32(a1)))
}

func ctest_sub_48D660() int32 {
	return int32(sub_48D660())
}

func ctest_sub_48E000(a1 unsafe.Pointer, a2 *uint32) bool {
	return bool(sub_48E000((*int4)(a1), (*uint32)(a2)))
}

func ctest_sub_48E240(a1 int32, a2 unsafe.Pointer) int8 {
	return int8(sub_48E240(int32(a1), (*nox_chat_bubble_t)(a2)))
}

func ctest_sub_48E5C0(a1 unsafe.Pointer, a2, a3 int32) int32 {
	return int32(sub_48E5C0((*nox_chat_bubble_t)(a1), int32(a2), int32(a3)))
}

func ctest_nox_xxx_netCliProcUpdateStream_494A60(a1 *byte, a2 int32, a3 *uint32) int32 {
	return int32(nox_xxx_netCliProcUpdateStream_494A60((*uint8)(a1), int32(a2), (*uint32)(a3)))
}

func ctest_nox_xxx_netCliUpdateStream2_494C30(a1 *byte, a2 int32, a3 *int32) int32 {
	return int32(uintptr(unsafe.Pointer(nox_xxx_netCliUpdateStream2_494C30((*uint8)(a1), int32(a2), (*int32)(a3)))))
}

func ctest_sub_495210(a1 int32) int32 {
	return int32(sub_495210(int32(a1)))
}

func ctest_sub_495430() int32 {
	return int32(sub_495430())
}

func ctestvar292_1197308() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1197308), 4
}

func ctestvar292_1197352() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1197352), 4
}

func ctestvar292_1197356() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1197356), 4
}

func ctestvar292_1203832() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1203832), 4
}

func ctestvar292_1203836() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1203836), 4
}

func ctestvar292_1203840() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1203840), 4
}

func ctestvar292_winSize() (*int32, *int32) {
	return (*int32)(unsafe.Pointer(&nox_win_width)), (*int32)(unsafe.Pointer(&nox_win_height))
}
func ctest_nox_xxx_createTextBubble_48D880(pkt, text unsafe.Pointer) {
	nox_xxx_createTextBubble_48D880(pkt, (*uint16)(text))
}
func ctest_sub_48DCF0(vp unsafe.Pointer) {
	sub_48DCF0((*uint32)(vp))
}
func ctest_sub_48D990(vp unsafe.Pointer) {
	sub_48D990((*nox_draw_viewport_t)(vp))
}
func ctestvar292_allocChat() (unsafe.Pointer, int) {
	return unsafe.Pointer(&nox_alloc_chat_1197364), 4
}
func ctestvar292_chatTail() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1197372), 4
}
