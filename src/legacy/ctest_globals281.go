package legacy

/*
#include <stdlib.h>
#include "defs.h"
#include "client__draw__plasma.h"
#include "client__drawable__drawable.h"
#include "client__gui__guishop.h"
#include "client__gui__guisumn.h"
#include "GAME2.h"
#include "GAME3_1.h"

bool nox_parse_thing_light_dir(nox_thing* obj, nox_memfile* f, char* attr_value);
bool nox_parse_thing_light_penumbra(nox_thing* obj, nox_memfile* f, char* attr_value);
bool nox_parse_thing_client_update(nox_thing* obj, nox_memfile* f, char* attr_value);
int sub_4F0640();
void nox_xxx_draw_44C650_free_kind(void* lpMem, int kind);

void sub_478730(int* a1);
void nox_client_tradeXxxBuyAccept_478880(int a1, short a2);
void sub_4788F0(int a1, int a2);
wchar2_t* sub_478B10(int2* a1);
int nox_xxx_cliStartShopDlg_478FD0(const wchar2_t* a1, char* a2, int a3);
void sub_479520(int a1);
void sub_479740(int a1, unsigned int a2);

int nox_xxx_guiSummonCreatureLoad_4C1D80();
void nox_xxx_wndSummonCreateList_4C2560(int2* a1);
int sub_4C27F0(uint32_t* a1);
int sub_4C2CE0();

int sub_4BA230(int a1, int a2, int a3, int a4, int a5);
int nox_thing_plasma_draw(int* a1, nox_drawable* dr);

extern uint32_t dword_5d4594_1098576;
extern uint32_t dword_5d4594_1098580;
extern uint32_t dword_5d4594_1098592;
extern uint32_t dword_5d4594_1098596;
extern uint32_t dword_5d4594_1098604;
extern uint32_t dword_5d4594_1098620;
extern uint32_t dword_5d4594_1098624;
extern uint32_t dword_5d4594_1098628;
extern uint32_t dword_5d4594_1107036;
extern uint32_t dword_5d4594_1098456;
extern uint32_t dword_5d4594_1321032;
extern uint32_t dword_5d4594_1321036;
extern uint32_t dword_5d4594_1321040;
extern uint32_t dword_5d4594_1321044;
extern uint32_t dword_5d4594_1321204;
extern uint32_t dword_5d4594_1321208;
extern uint32_t nox_xxx_screenWidth_587000_184452;
extern uint32_t dword_5d4594_1316408;
*/
import "C"
import "unsafe"

func ctest_malloc_281(n int) unsafe.Pointer { return C.calloc(1, C.size_t(n)) }

func ctest_nox_parse_thing_light_dir(obj, f, attr unsafe.Pointer) bool {
	return bool(C.nox_parse_thing_light_dir((*C.nox_thing)(obj), (*C.nox_memfile)(f), (*C.char)(attr)))
}

func ctest_nox_parse_thing_light_penumbra(obj, f, attr unsafe.Pointer) bool {
	return bool(C.nox_parse_thing_light_penumbra((*C.nox_thing)(obj), (*C.nox_memfile)(f), (*C.char)(attr)))
}

func ctest_nox_parse_thing_client_update(obj, f, attr unsafe.Pointer) bool {
	return bool(C.nox_parse_thing_client_update((*C.nox_thing)(obj), (*C.nox_memfile)(f), (*C.char)(attr)))
}

func ctest_sub_4F0640() int32 {
	return int32(C.sub_4F0640())
}

func ctest_nox_xxx_draw_44C650_free_kind(p unsafe.Pointer, kind int32) {
	C.nox_xxx_draw_44C650_free_kind(p, C.int(kind))
}

func ctest_sub_478730(a1 unsafe.Pointer) {
	C.sub_478730((*C.int)(a1))
}

func ctest_nox_client_tradeXxxBuyAccept_478880(a1 int32, a2 int16) {
	C.nox_client_tradeXxxBuyAccept_478880(C.int(a1), C.short(a2))
}

func ctest_sub_4788F0(a1, a2 int32) {
	C.sub_4788F0(C.int(a1), C.int(a2))
}

func ctest_sub_478B10(a1 unsafe.Pointer) uintptr {
	return uintptr(unsafe.Pointer(C.sub_478B10((*C.int2)(a1))))
}

func ctest_nox_xxx_cliStartShopDlg_478FD0(a1, a2 unsafe.Pointer, a3 int32) int32 {
	return int32(C.nox_xxx_cliStartShopDlg_478FD0((*C.wchar2_t)(a1), (*C.char)(a2), C.int(a3)))
}

func ctest_sub_479520(a1 int32) {
	C.sub_479520(C.int(a1))
}

func ctest_sub_479740(a1 int32, a2 uint32) {
	C.sub_479740(C.int(a1), C.uint(a2))
}

func ctest_nox_xxx_guiSummonCreatureLoad_4C1D80() int32 {
	return int32(C.nox_xxx_guiSummonCreatureLoad_4C1D80())
}

func ctest_nox_xxx_wndSummonCreateList_4C2560(a1 unsafe.Pointer) {
	C.nox_xxx_wndSummonCreateList_4C2560((*C.int2)(a1))
}

func ctest_sub_4C27F0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_4C27F0((*C.uint32_t)(a1)))
}

func ctest_sub_4C2CE0() int32 {
	return int32(C.sub_4C2CE0())
}

func ctest_sub_4BA230(a1, a2, a3, a4, a5 int32) int32 {
	return int32(C.sub_4BA230(C.int(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5)))
}

func ctest_nox_thing_plasma_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_plasma_draw((*C.int)(vp), (*C.nox_drawable)(dr)))
}

func ctestvar_dword_5d4594_1098576_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1098576)) }
func ctestvar_dword_5d4594_1098580_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1098580)) }
func ctestvar_dword_5d4594_1098592_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1098592)) }
func ctestvar_dword_5d4594_1098596_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1098596)) }
func ctestvar_dword_5d4594_1098604_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1098604)) }
func ctestvar_dword_5d4594_1098620_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1098620)) }
func ctestvar_dword_5d4594_1098624_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1098624)) }
func ctestvar_dword_5d4594_1098628_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1098628)) }
func ctestvar_dword_5d4594_1107036_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1107036)) }
func ctestvar_dword_5d4594_1098456_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1098456)) }
func ctestvar_dword_5d4594_1321032_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321032)) }
func ctestvar_dword_5d4594_1321036_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321036)) }
func ctestvar_dword_5d4594_1321040_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321040)) }
func ctestvar_dword_5d4594_1321044_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321044)) }
func ctestvar_dword_5d4594_1321204_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321204)) }
func ctestvar_dword_5d4594_1321208_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1321208)) }
func ctestvar_nox_xxx_screenWidth_587000_184452_281() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.nox_xxx_screenWidth_587000_184452))
}
func ctestvar_dword_5d4594_1316408_281() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1316408)) }
