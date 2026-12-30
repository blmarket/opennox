package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
	"unsafe"
)

func ctestvar_dword_5d4594_2490504() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_2490504), int(unsafe.Sizeof(dword_5d4594_2490504))
}

func ctestvar_dword_5d4594_2491616() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_2491616), int(unsafe.Sizeof(dword_5d4594_2491616))
}

func ctest_nox_xxx_mobActionRoam_5457E0(a1 unsafe.Pointer) int8 {
	return int8(nox_xxx_mobActionRoam_5457E0((*int32)(a1)))
}

func ctest_nox_xxx_monsterRoamDeadEnd_545BB0(a1, a2 int32) int32 {
	return int32(nox_xxx_monsterRoamDeadEnd_545BB0(int32(a1), int32(a2)))
}

func ctest_nox_xxx_monsterMainAIFn_547210(a1 *nox_object_t) {
	nox_xxx_monsterMainAIFn_547210(a1)
}

func ctest_sub_547F20(a1 int32, a2 unsafe.Pointer) int32 {
	return int32(sub_547F20(int32(a1), (*float32)(a2)))
}

func ctest_sub_548100(a1 *int2, a2 *server.Object) {
	sub_548100(a1, a2)
}

func ctest_sub_5494C0(a1 unsafe.Pointer, a2 int32) {
	sub_5494C0((*float32)(a1), int32(a2))
}

func ctest_sub_54B2D0(a1 *mapgen.Prefab, a2 int32, a3 *mapgen.Room) int32 {
	return int32(sub_54B2D0(a1, int32(a2), a3))
}

func ctest_sub_54B810(a1 *mapgen.Room, a2 *mapgen.Room, a3 *mapgen.Int2, a4 *int2, a5 int32) int32 {
	return int32(sub_54B810(a1, a2, a3, a4, int32(a5)))
}

func ctest_sub_54BB20(a1 *mapgen.Room, a2 *mapgen.Room, a3 *mapgen.Int2, a4 *mapgen.Int2, a5 int32) int32 {
	return int32(sub_54BB20(a1, a2, a3, a4, int32(a5)))
}

func ctest_sub_54BD90(a1 *mapgen.Room, a2 *mapgen.Room, a3 *mapgen.Int2, a4 *mapgen.Int2, a5 int32) int32 {
	return int32(sub_54BD90(a1, a2, a3, a4, int32(a5)))
}

func ctest_sub_54BF20(a1 *mapgen.Room, a2 *mapgen.Room, a3 *mapgen.Int2, a4 *mapgen.Int2, a5 int32) int32 {
	return int32(sub_54BF20(a1, a2, a3, a4, int32(a5)))
}

func ctest_nox_xxx_createWeapon_54C710(a1 *server.Object) int32 {
	return int32(nox_xxx_createWeapon_54C710(a1))
}

func ctest_nox_xxx_playerHandleElimDeath_54D7A0(a1, a2 int32) {
	nox_xxx_playerHandleElimDeath_54D7A0(int32(a1), int32(a2))
}
