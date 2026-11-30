package legacy

/*
#include "defs.h"
#include "client__gui__guimeter.h"
#include "client__network__inform.h"
#include "client__shell__selcolor.h"

int nox_game_showSelColor_4A5D00();
wchar2_t* sub_4A68C0();
int sub_4A75C0();

int nox_client_handlePacketInform_4C9BF0(int a1);

int sub_4710B0();
int sub_471160(int a1, int a2, int a3, int a4, int a5);
int nox_xxx_guiHealthManaInit_4714E0();
int nox_xxx_guiHealthManaTubeDraw_471D10(int xLeft);

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1307784;
extern uint32_t dword_5d4594_1308096;
extern uint32_t dword_5d4594_1308100;
extern uint32_t dword_5d4594_1308104;
extern uint32_t dword_5d4594_1308108;
extern uint32_t dword_5d4594_1308112;
extern uint32_t dword_5d4594_1308116;
extern uint32_t dword_5d4594_1308120;
extern uint32_t dword_5d4594_1308124;
extern uint32_t dword_5d4594_1308128;
extern uint32_t dword_5d4594_1308132;
extern uint32_t dword_5d4594_1308136;
extern uint32_t dword_5d4594_1308140;
extern uint32_t dword_5d4594_1308144;
extern uint32_t dword_5d4594_1308148;
extern uint32_t dword_5d4594_1308152;
extern uint32_t nox_client_renderBubbles_80844;
extern uint32_t dword_5d4594_1096264;
extern uint32_t dword_5d4594_1096260;
extern uint32_t dword_5d4594_1096256;
extern uint32_t dword_5d4594_1096252;
extern nox_window_yyy nox_windows_arr_1093036[7];
*/
import "C"
import "unsafe"

func ctest_nox_game_showSelColor_4A5D00() int32 { return int32(C.nox_game_showSelColor_4A5D00()) }
func ctest_sub_4A68C0() uintptr                 { return uintptr(unsafe.Pointer(C.sub_4A68C0())) }
func ctest_sub_4A75C0() int32                   { return int32(C.sub_4A75C0()) }

func ctest_nox_client_handlePacketInform_4C9BF0(a1 int32) int32 {
	return int32(C.nox_client_handlePacketInform_4C9BF0(C.int(a1)))
}

func ctest_sub_4710B0() int32 { return int32(C.sub_4710B0()) }
func ctest_sub_471160(a1, a2, a3, a4, a5 int32) uintptr {
	return uintptr(uint32(C.sub_471160(C.int(a1), C.int(a2), C.int(a3), C.int(a4), C.int(a5))))
}
func ctest_nox_xxx_guiHealthManaInit_4714E0() int32 { return int32(C.nox_xxx_guiHealthManaInit_4714E0()) }
func ctest_nox_xxx_guiHealthManaTubeDraw_471D10(x int32) int32 {
	return int32(C.nox_xxx_guiHealthManaTubeDraw_471D10(C.int(x)))
}

func ctestvar_dword_8531A0_2576_283() *uint32    { return (*uint32)(unsafe.Pointer(&C.dword_8531A0_2576)) }
func ctestvar_dword_5d4594_1307784_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1307784)) }
func ctestvar_dword_5d4594_1308096_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308096)) }
func ctestvar_dword_5d4594_1308100_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308100)) }
func ctestvar_dword_5d4594_1308104_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308104)) }
func ctestvar_dword_5d4594_1308108_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308108)) }
func ctestvar_dword_5d4594_1308112_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308112)) }
func ctestvar_dword_5d4594_1308116_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308116)) }
func ctestvar_dword_5d4594_1308120_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308120)) }
func ctestvar_dword_5d4594_1308124_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308124)) }
func ctestvar_dword_5d4594_1308128_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308128)) }
func ctestvar_dword_5d4594_1308132_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308132)) }
func ctestvar_dword_5d4594_1308136_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308136)) }
func ctestvar_dword_5d4594_1308140_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308140)) }
func ctestvar_dword_5d4594_1308144_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308144)) }
func ctestvar_dword_5d4594_1308148_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308148)) }
func ctestvar_dword_5d4594_1308152_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1308152)) }
func ctestvar_nox_client_renderBubbles_80844_283() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.nox_client_renderBubbles_80844))
}
func ctestvar_dword_5d4594_1096264_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1096264)) }
func ctestvar_dword_5d4594_1096260_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1096260)) }
func ctestvar_dword_5d4594_1096256_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1096256)) }
func ctestvar_dword_5d4594_1096252_283() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1096252)) }
func ctestvar_nox_windows_arr_1093036_283(idx int) unsafe.Pointer {
	return unsafe.Pointer(&C.nox_windows_arr_1093036[idx])
}
