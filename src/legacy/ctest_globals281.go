package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func ctest_malloc_281(n int) unsafe.Pointer { return alloc.AllocPinned(1, uintptr(n)) }

func ctest_nox_parse_thing_light_dir(obj, f, attr unsafe.Pointer) bool {
	return bool(nox_parse_thing_light_dir((*nox_thing)(obj), (*nox_memfile)(f), (*int8)(attr)))
}

func ctest_nox_parse_thing_light_penumbra(obj, f, attr unsafe.Pointer) bool {
	return bool(nox_parse_thing_light_penumbra((*nox_thing)(obj), (*nox_memfile)(f), (*int8)(attr)))
}

func ctest_nox_parse_thing_client_update(obj, f, attr unsafe.Pointer) bool {
	return bool(nox_parse_thing_client_update((*nox_thing)(obj), (*nox_memfile)(f), (*int8)(attr)))
}

func ctest_sub_4F0640() int32 {
	return int32(sub_4F0640())
}

func ctest_nox_xxx_draw_44C650_free_kind(p unsafe.Pointer, kind int32) {
	nox_xxx_draw_44C650_free_kind(p, int32(kind))
}

func ctest_sub_478730(a1 unsafe.Pointer) {
	sub_478730((*int32)(a1))
}

func ctest_nox_client_tradeXxxBuyAccept_478880(a1 int32, a2 int16) {
	nox_client_tradeXxxBuyAccept_478880(int32(a1), int16(a2))
}

func ctest_sub_4788F0(a1, a2 int32) {
	sub_4788F0(int32(a1), int32(a2))
}

func ctest_sub_478B10(a1 unsafe.Pointer) uintptr {
	return uintptr(unsafe.Pointer(sub_478B10((*int2)(a1))))
}

func ctest_nox_xxx_cliStartShopDlg_478FD0(a1, a2 unsafe.Pointer, a3 int32) int32 {
	return int32(nox_xxx_cliStartShopDlg_478FD0((*uint16)(a1), (*int8)(a2), int32(a3)))
}

func ctest_sub_479520(a1 int32) {
	sub_479520(int32(a1))
}

func ctest_sub_479740(a1 int32, a2 uint32) {
	sub_479740(int32(a1), uint32(a2))
}

func ctest_nox_xxx_guiSummonCreatureLoad_4C1D80() int32 {
	return int32(nox_xxx_guiSummonCreatureLoad_4C1D80())
}

func ctest_nox_xxx_wndSummonCreateList_4C2560(a1 unsafe.Pointer) {
	nox_xxx_wndSummonCreateList_4C2560((*int2)(a1))
}

func ctest_sub_4C27F0(a1 unsafe.Pointer) int32 {
	return int32(sub_4C27F0((*uint32)(a1)))
}

func ctest_sub_4C2CE0() int32 {
	return int32(sub_4C2CE0())
}

func ctest_sub_4BA230(a1, a2, a3, a4, a5 int32) int32 {
	return int32(sub_4BA230(int32(a1), int32(a2), int32(a3), int32(a4), int32(a5)))
}

func ctest_nox_thing_plasma_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_plasma_draw((*int32)(vp), (*nox_drawable)(dr)))
}

func ctestvar_dword_5d4594_1098576_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1098576)) }
func ctestvar_dword_5d4594_1098580_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1098580)) }
func ctestvar_dword_5d4594_1098592_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1098592)) }
func ctestvar_dword_5d4594_1098596_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1098596)) }
func ctestvar_dword_5d4594_1098604_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1098604)) }
func ctestvar_dword_5d4594_1098620_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1098620)) }
func ctestvar_dword_5d4594_1098624_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1098624)) }
func ctestvar_dword_5d4594_1098628_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1098628)) }
func ctestvar_dword_5d4594_1107036_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1107036)) }
func ctestvar_dword_5d4594_1098456_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1098456)) }
func ctestvar_dword_5d4594_1321032_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1321032)) }
func ctestvar_dword_5d4594_1321036_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1321036)) }
func ctestvar_dword_5d4594_1321040_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1321040)) }
func ctestvar_dword_5d4594_1321044_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1321044)) }
func ctestvar_dword_5d4594_1321204_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1321204)) }
func ctestvar_dword_5d4594_1321208_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1321208)) }
func ctestvar_nox_xxx_screenWidth_587000_184452_281() *uint32 {
	return (*uint32)(unsafe.Pointer(&nox_xxx_screenWidth_587000_184452))
}
func ctestvar_dword_5d4594_1316408_281() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1316408)) }
