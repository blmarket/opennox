package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func ctestvar_dword_587000_292488() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_587000_292488), int(unsafe.Sizeof(dword_587000_292488))
}

func ctestvar_dword_587000_292492() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_587000_292492), int(unsafe.Sizeof(dword_587000_292492))
}

func ctestvar_dword_5d4594_2491588() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_2491588), int(unsafe.Sizeof(dword_5d4594_2491588))
}

func ctestvar_dword_5d4594_2491676() (unsafe.Pointer, int) {
	return unsafe.Pointer(&dword_5d4594_2491676), int(unsafe.Sizeof(dword_5d4594_2491676))
}

func ctest_sub_545210(a1 int32) int8 {
	return int8(sub_545210(int32(a1)))
}

func ctest_sub_545300(a1 int32) int8 {
	return int8(sub_545300(int32(a1)))
}

func ctest_sub_5504B0(a2 int32) {
	sub_5504B0(int32(a2))
}

func ctest_sub_5481C0(a1 int32) {
	sub_5481C0(int32(a1))
}

func ctest_sub_548220(a1, a2 unsafe.Pointer) {
	sub_548220((*int32)(a1), (*float32)(a2))
}

func ctest_sub_5488B0(a1, a2 unsafe.Pointer, a3 int32) {
	sub_5488B0((*int32)(a1), (*float32)(a2), int32(a3))
}

func ctest_sub_549E90(a1 int32) int32 {
	return int32(sub_549E90(int32(a1)))
}

func ctest_sub_54A310(a1 int32) int32 {
	return int32(sub_54A310(int32(a1)))
}

func ctest_sub_54A390(a1 *server.Object, a2, a3, a4, a5, a6 unsafe.Pointer, a7 int32) {
	sub_54A390(a1, (*int8)(a2), (*int8)(a3), (*int8)(a4), (*int8)(a5), (*int8)(a6), int32(a7))
}

func ctest_sub_54A750(a1 int32) int32 {
	return int32(sub_54A750(int32(a1)))
}

func ctest_sub_54A7D0(a1 *server.Object) int32 {
	return int32(sub_54A7D0(a1))
}

func ctest_sub_54A890(a1 *server.Object) int32 {
	return int32(sub_54A890(a1))
}

func ctest_sub_54AD50(a1, a2, a3 int32) {
	sub_54AD50(int32(a1), int32(a2), int32(a3))
}

func ctest_nox_xxx_monsterAutoSpells_54C0C0(a1 *nox_object_t) int16 {
	return int16(nox_xxx_monsterAutoSpells_54C0C0(a1))
}

func ctest_sub_54CBD0(a1 int32) {
	sub_54CBD0(int32(a1))
}

func ctest_sub_54D080(a1 *server.Object) {
	sub_54D080(a1)
}

func ctest_sub_54C950(a1 *server.Object) unsafe.Pointer {
	return unsafe.Pointer(sub_54C950(a1))
}

func ctest_nox_xxx_dieCreateObject_54E010(a1 int32) {
	nox_xxx_dieCreateObject_54E010(int32(a1))
}

func ctest_nox_xxx_dieSpawnObject_54E070(a1 int32) int16 {
	return int16(nox_xxx_dieSpawnObject_54E070(int32(a1)))
}

func ctest_nox_xxx_updateShootingTrap_54F9A0(a1 int32) int32 {
	return int32(nox_xxx_updateShootingTrap_54F9A0(int32(a1)))
}

func ctest_nox_xxx_dieMonsterGen_54E630(a1 int32) {
	nox_xxx_dieMonsterGen_54E630(int32(a1))
}

func ctest_sub_54E850(a1, a2 int32) {
	sub_54E850(int32(a1), int32(a2))
}

func ctest_sub_54EF60(a1 unsafe.Pointer, a2 *float2) {
	sub_54EF60((*float32)(a1), a2)
}

func ctest_sub_54EF90(a1 float32, a2 *types.Pointf, a3 *types.Pointf, a4 *server.Object) int32 {
	return int32(sub_54EF90(float32(a1), a2, a3, a4))
}

func ctest_sub_54FBB0(a1 int32) {
	sub_54FBB0(int32(a1))
}

func ctest_nox_xxx_unitIsAttackReachable_54FC50(a1, a2 int32) {
	nox_xxx_unitIsAttackReachable_54FC50(int32(a1), int32(a2))
}

func ctest_nox_xxx_collideTrigger_54FCD0(a1, a2 int32) {
	nox_xxx_collideTrigger_54FCD0(int32(a1), int32(a2))
}

func ctest_nox_xxx_createSpark_54FD80(a1, a2 float32, a3, a4 int32, a5, a6, a7 float32, a8 *nox_object_t) unsafe.Pointer {
	return unsafe.Pointer(nox_xxx_createSpark_54FD80(float32(a1), float32(a2), int32(a3), int32(a4), float32(a5), float32(a6), float32(a7), a8))
}

func ctest_sub_54FEF0(a2 int32) {
	sub_54FEF0(int32(a2))
}

func ctest_sub_550380(a1, a2 int32, a3 *float2) int32 {
	return int32(sub_550380(int32(a1), int32(a2), a3))
}
