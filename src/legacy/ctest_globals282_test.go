package legacy

import "unsafe"

func ctest_nox_xxx_menuGameOnButton_445840(a1 unsafe.Pointer, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(nox_xxx_menuGameOnButton_445840((*uint32)(a1), int32(a2), (*int32)(a3), int32(a4)))
}
func ctest_sub_445C40() { sub_445C40() }

func ctest_nox_xxx_guiServerPlayersLoad_456270(a1 int32) int32 {
	return int32(nox_xxx_guiServerPlayersLoad_456270(int32(a1)))
}
func ctest_sub_4567C0(a1, a2 int32, a3 unsafe.Pointer, a4 int32) int32 {
	return int32(sub_4567C0(int32(a1), int32(a2), (*int32)(a3), int32(a4)))
}
func ctest_sub_457010(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_457010(int32(a1), (*uint16)(a2)))
}
func ctest_sub_457230(a1 unsafe.Pointer) uintptr {
	return uintptr(unsafe.Pointer(sub_457230((*uint16)(a1))))
}

func ctest_nox_xxx_clientAskInfoMb_4BF050(dr unsafe.Pointer) string {
	return GoWString(nox_xxx_clientAskInfoMb_4BF050((*nox_drawable)(dr)))
}

func ctest_sub_4B6770(vp, dr unsafe.Pointer, a3, a4 int32) int32 {
	return int32(sub_4B6770((*int32)(vp), (*nox_drawable)(dr), int32(a3), int32(a4)))
}
func ctest_nox_thing_magic_sparkle_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_magic_sparkle_draw((*int32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_pixie_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_pixie_draw((*int32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_pixie_dust_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_pixie_dust_draw((*int32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_blue_rain_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_blue_rain_spark_draw((*uint32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_rain_orb_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_rain_orb_draw((*uint32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_red_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_red_spark_draw((*uint32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_blue_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_blue_spark_draw((*uint32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_cyan_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_cyan_spark_draw((*uint32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_green_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_green_spark_draw((*uint32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_yellow_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_yellow_spark_draw((*uint32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_violet_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_violet_spark_draw((*uint32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_death_ball_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_death_ball_spark_draw((*uint32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_white_spark_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_white_spark_draw((*uint32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_glow_orb_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_glow_orb_draw((*int32)(vp), (*nox_drawable)(dr)))
}
func ctest_nox_thing_glow_orb_move_draw(vp, dr unsafe.Pointer) int32 {
	return int32(nox_thing_glow_orb_move_draw((*int32)(vp), (*nox_drawable)(dr)))
}

func ctestvar_nox_wnd_quitMenu_825760_282() *uint32 {
	return (*uint32)(unsafe.Pointer(&nox_wnd_quitMenu_825760))
}
func ctestvar_dword_5d4594_1045684_282() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1045684)) }
func ctestvar_dword_5d4594_1045688_282() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1045688)) }
func ctestvar_dword_5d4594_1045692_282() *uint32 { return (*uint32)(unsafe.Pointer(&dword_5d4594_1045692)) }
