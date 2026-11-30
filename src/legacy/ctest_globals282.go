package legacy

/*
#include "defs.h"
#include "client__draw__glowdraw.h"
#include "client__gui__guiquit.h"
#include "client__gui__servopts__playrlst.h"
#include "client__gui__tooltip.h"

int nox_xxx_menuGameOnButton_445840(uint32_t* a1, int a2, int* a3, int a4);
void sub_445C40();

int nox_xxx_guiServerPlayersLoad_456270(int a1);
int sub_4567C0(int a1, int a2, int* a3, int a4);
int sub_457010(int a1, wchar2_t* a2);
char* sub_457230(wchar2_t* a1);

wchar2_t* nox_xxx_clientAskInfoMb_4BF050(nox_drawable* a1p);

int sub_4B6770(int* a1, nox_drawable* dr, int a3, int a4);
int nox_thing_magic_sparkle_draw(int* a1, nox_drawable* dr);
int nox_thing_pixie_draw(int* a1, nox_drawable* dr);
int nox_thing_pixie_dust_draw(int* a1, nox_drawable* dr);
int nox_thing_blue_rain_spark_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_rain_orb_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_red_spark_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_blue_spark_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_cyan_spark_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_green_spark_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_yellow_spark_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_violet_spark_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_death_ball_spark_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_white_spark_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_glow_orb_draw(int* a1, nox_drawable* dr);
int nox_thing_glow_orb_move_draw(int* a1, nox_drawable* dr);

extern nox_window* nox_wnd_quitMenu_825760;
extern uint32_t dword_5d4594_1045684;
extern uint32_t dword_5d4594_1045688;
extern uint32_t dword_5d4594_1045692;
*/
import "C"
import "unsafe"

func ctest_nox_xxx_menuGameOnButton_445840(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(C.nox_xxx_menuGameOnButton_445840((*C.uint32_t)(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}
func ctest_sub_445C40() { C.sub_445C40() }

func ctest_nox_xxx_guiServerPlayersLoad_456270(a1 int32) int32 {
	return int32(C.nox_xxx_guiServerPlayersLoad_456270(C.int(a1)))
}
func ctest_sub_4567C0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(C.sub_4567C0(C.int(a1), C.int(a2), (*C.int)(a3), C.int(a4)))
}
func ctest_sub_457010(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(C.sub_457010(C.int(a1), (*C.wchar2_t)(a2)))
}
func ctest_sub_457230(a1 unsafe.Pointer) uintptr {
	return uintptr(unsafe.Pointer(C.sub_457230((*C.wchar2_t)(a1))))
}

func ctest_nox_xxx_clientAskInfoMb_4BF050(dr unsafe.Pointer) string {
	return GoWString(C.nox_xxx_clientAskInfoMb_4BF050((*C.nox_drawable)(dr)))
}

func ctest_sub_4B6770(vp, dr unsafe.Pointer, a3, a4 int32) int32 {
	return int32(C.sub_4B6770((*C.int)(vp), (*C.nox_drawable)(dr), C.int(a3), C.int(a4)))
}
func ctest_nox_thing_magic_sparkle_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_magic_sparkle_draw((*C.int)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_pixie_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_pixie_draw((*C.int)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_pixie_dust_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_pixie_dust_draw((*C.int)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_blue_rain_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_blue_rain_spark_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_rain_orb_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_rain_orb_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_red_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_red_spark_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_blue_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_blue_spark_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_cyan_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_cyan_spark_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_green_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_green_spark_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_yellow_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_yellow_spark_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_violet_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_violet_spark_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_death_ball_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_death_ball_spark_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_white_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_white_spark_draw((*C.uint32_t)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_glow_orb_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_glow_orb_draw((*C.int)(vp), (*C.nox_drawable)(dr)))
}
func ctest_nox_thing_glow_orb_move_draw(vp, dr unsafe.Pointer) int32 {
	return int32(C.nox_thing_glow_orb_move_draw((*C.int)(vp), (*C.nox_drawable)(dr)))
}

func ctestvar_nox_wnd_quitMenu_825760_282() *uint32 {
	return (*uint32)(unsafe.Pointer(&C.nox_wnd_quitMenu_825760))
}
func ctestvar_dword_5d4594_1045684_282() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045684)) }
func ctestvar_dword_5d4594_1045688_282() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045688)) }
func ctestvar_dword_5d4594_1045692_282() *uint32 { return (*uint32)(unsafe.Pointer(&C.dword_5d4594_1045692)) }
