package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/ccall"
	"github.com/opennox/opennox/v1/server"
)

var (
	ctest_277_dummy_draw_calls int32
	ctest_277_dummy_draw_fn    = ccall.Register("ctest_277_dummy_draw", func(a *ccall.Args) ccall.Ret {
		ctest_277_dummy_draw_calls++
		return ccall.RetInt32(1)
	})
)

func ctest_sub_530A30_spell_execdur(a1 uintptr) int32 {
	return sub_530A30_spell_execdur(int32(a1))
}

func ctest_nox_thing_undead_killer_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	return nox_thing_undead_killer_draw(a1, dr)
}

func ctest_nox_xxx_loadGuides_427070() int32 {
	return nox_xxx_loadGuides_427070()
}

func ctest_sub_4CCEA0(a1 *client.Drawable, a2 int32) {
	sub_4CCEA0(a1, a2)
}

func ctest_nox_thing_pressure_plate_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	return nox_thing_pressure_plate_draw(a1, dr)
}

func ctest_nox_xxx_cliShowHelpGui_49C560() uintptr {
	return uintptr(unsafe.Pointer(nox_xxx_cliShowHelpGui_49C560()))
}

func ctest_nox_thing_harpoon_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return nox_thing_harpoon_draw(a1, dr)
}

func ctest_nox_thing_harpoon_rope_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	return nox_thing_harpoon_rope_draw(a1, dr)
}

func ctest_nox_xxx_guiObjlistLoad_4530C0(a1, a2 int32) int32 {
	return nox_xxx_guiObjlistLoad_4530C0(a1, a2)
}

func ctest_nox_xxx_unitGiveXP_4EF270(a1 uintptr, a2 float32) float64 {
	return nox_xxx_unitGiveXP_4EF270(int32(a1), a2)
}

func ctest_nox_xxx_soloMonsterKillReward_4EE500_obj_health(a1 *server.Object) {
	nox_xxx_soloMonsterKillReward_4EE500_obj_health(a1)
}

func ctest_sub_57AF30(a1 uintptr, a2 int32) {
	sub_57AF30(int32(a1), a2)
}

func ctest_nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(a1 uintptr, a2, a3 int32) int32 {
	return nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(int32(a1), a2, a3)
}

func ctest_nox_thing_vortex_draw(a1 unsafe.Pointer, dr *nox_drawable) int32 {
	return nox_thing_vortex_draw((*int32)(a1), dr)
}

func ctest_nox_thing_summon_effect_draw(a1 unsafe.Pointer, dr *nox_drawable) int32 {
	return nox_thing_summon_effect_draw((*int32)(a1), dr)
}

func ctest_sub_49C820() int32 {
	return sub_49C820()
}

func ctest_sub_49C910() uintptr {
	return uintptr(unsafe.Pointer(sub_49C910()))
}

func ctest_sub_49B4B0(a1 unsafe.Pointer) int32 {
	return sub_49B4B0((*uint16)(a1))
}

func ctest_sub_49B6E0() int32 {
	return sub_49B6E0()
}

func ctest_277_dummy_draw_ptr() uintptr {
	return uintptr(ctest_277_dummy_draw_fn)
}

func ctest_277_dummy_draw_calls_get() int32 {
	return ctest_277_dummy_draw_calls
}

func ctest_277_dummy_draw_calls_reset() {
	ctest_277_dummy_draw_calls = 0
}

func ctestvar_dword_5d4594_1305680_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1305680))
}

func ctestvar_dword_5d4594_1305684_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1305684))
}

func ctestvar_dword_5d4594_1303452_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1303452))
}

func ctestvar_dword_5d4594_1045460_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045460))
}

func ctestvar_dword_5d4594_1045464_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045464))
}

func ctestvar_dword_5d4594_1045468_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1045468))
}

func ctestvar_dword_5d4594_1313740_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1313740))
}

func ctestvar_dword_5d4594_1313816_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_1313816))
}

func ctestvar_dword_5d4594_2523776_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_2523776))
}

func ctestvar_dword_5d4594_2523780_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_2523780))
}

func ctestvar_dword_5d4594_2523804_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_5d4594_2523804))
}

func ctestvar_dword_8531A0_2576_277() *uint32 {
	return (*uint32)(unsafe.Pointer(&dword_8531A0_2576))
}

func ctestvar_nox_win_width_277() *int32 {
	return (*int32)(unsafe.Pointer(&nox_win_width))
}

func ctestvar_nox_win_height_277() *int32 {
	return (*int32)(unsafe.Pointer(&nox_win_height))
}
