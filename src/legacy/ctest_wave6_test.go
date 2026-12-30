package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

var (
	ctestW6DrawCalls    int32
	ctestW6BottleDrawCb = client.NewDrawFunc("ctest_w6_bottle_draw_cb", func(_ *noxrender.Viewport, _ *client.Drawable) int {
		ctestW6DrawCalls++
		return 0
	})
)

func ctest_w6_sub_416640() unsafe.Pointer { return sub_416640() }
func ctest_w6_sub_4165B0() unsafe.Pointer { return unsafe.Pointer(sub_4165B0()) }

func ctestvar_nox_game_createOrJoin_815048_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&nox_game_createOrJoin_815048), 4
}
func ctestvar_dword_5d4594_815052_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_815052), 4
}
func ctestvar_dword_5d4594_3484_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_3484), 4
}
func ctestvar_dword_5d4594_1090120_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1090120), 4
}
func ctestvar_dword_587000_145672_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_587000_145672), 4
}
func ctestvar_dword_587000_145664_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_587000_145664), 4
}
func ctestvar_dword_5d4594_1062528_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062528), 4
}
func ctestvar_dword_5d4594_1062524_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062524), 4
}
func ctestvar_dword_5d4594_1062468_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062468), 4
}
func ctestvar_dword_5d4594_1062516_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062516), 4
}
func ctestvar_dword_5d4594_1062520_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062520), 4
}
func ctestvar_dword_5d4594_1062488_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062488), 4
}
func ctestvar_dword_5d4594_1062492_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062492), 4
}
func ctestvar_dword_5d4594_1062496_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062496), 4
}
func ctestvar_dword_5d4594_1062552_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1062552), 4
}
func ctestvar_dword_587000_136184_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_587000_136184), 4
}
func ctestvar_dword_5d4594_1064864_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1064864), 4
}
func ctestvar_array_5D4594_1049872_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&array_5D4594_1049872[0]), 9 * 4
}
func ctestvar_qword_581450_9544_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&qword_581450_9544), 8
}
func ctestvar_dword_5d4594_1320940_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1320940), 4
}
func ctestvar_dword_5d4594_1320944_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1320944), 4
}
func ctestvar_dword_5d4594_1320948_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1320948), 4
}
func ctestvar_dword_5d4594_1321032_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1321032), 4
}
func ctestvar_dword_5d4594_1321044_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1321044), 4
}
func ctestvar_dword_5d4594_1320988_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1320988), 4
}
func ctestvar_dword_5d4594_1320992_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1320992), 4
}
func ctestvar_dword_5d4594_2386552_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_2386552), 4
}
func ctestvar_dword_5d4594_1567960_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1567960), 4
}
func ctestvar_dword_5d4594_1548476_w6() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_1548476), 4
}

func ctest_w6_bottle_draw_cb_ptr() unsafe.Pointer { return unsafe.Pointer(ctestW6BottleDrawCb) }
func ctest_w6_reset_draw_calls()                  { ctestW6DrawCalls = 0 }
func ctest_w6_get_draw_calls() int32              { return ctestW6DrawCalls }

func ctest_w6_sub_46DCC0() unsafe.Pointer { return unsafe.Pointer(sub_46DCC0()) }
func ctest_w6_sub_46E4E0() unsafe.Pointer { return unsafe.Pointer(sub_46E4E0()) }
func ctest_w6_sub_46FFD0() uint8          { return sub_46FFD0() }
func ctest_w6_sub_470F40_draw(w *nox_window) int32 {
	return sub_470F40_draw(w)
}
func ctest_w6_sub_467980() int32 { return sub_467980() }
func ctest_w6_sub_4C0D00() int32 { return sub_4C0D00() }
func ctest_w6_nox_xxx_guiDrawSummonBox_4C1FE0(w unsafe.Pointer) int32 {
	return nox_xxx_guiDrawSummonBox_4C1FE0((*uint32)(w))
}
func ctest_w6_nox_xxx_guiHideSummonWindow_4C2470() int32 {
	return nox_xxx_guiHideSummonWindow_4C2470()
}
func ctest_w6_nox_xxx_collideChakram_4EAF00(a1, a2 int32, a3 unsafe.Pointer) {
	nox_xxx_collideChakram_4EAF00(a1, a2, (*float32)(a3))
}
func ctest_w6_nox_xxx_pickupFlagCtf_4EA490(a1, a2 int32) {
	nox_xxx_pickupFlagCtf_4EA490(a1, a2)
}
func ctest_w6_nox_xxx_collideExit_4E9090(a1, a2, a3 int32) {
	nox_xxx_collideExit_4E9090(a1, a2, a3)
}
func ctest_w6_sub_53A720(a1 int32, item *nox_object_t, a3, a4 int32) int32 {
	return sub_53A720(a1, item, a3, a4)
}
func ctest_w6_nox_xxx_sendMsgOblivionPickup_53A9C0(a1 int32, item *nox_object_t, a3, a4 int32) int32 {
	return nox_xxx_sendMsgOblivionPickup_53A9C0(a1, item, a3, a4)
}
func ctest_w6_nox_xxx_dropAllItems_4EDA40(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_dropAllItems_4EDA40((*uint32)(a1)))
}
