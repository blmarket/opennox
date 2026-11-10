package legacy

/*
#include "defs.h"
#include "GAME5.h"
extern uint32_t dword_587000_292488;
extern uint32_t dword_587000_292492;
extern uint32_t dword_5d4594_2491588;
extern uint32_t dword_5d4594_2491676;
*/
import "C"
import "unsafe"

func ctestvar_dword_587000_292488() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_587000_292488), int(unsafe.Sizeof(C.dword_587000_292488))
}

func ctestvar_dword_587000_292492() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_587000_292492), int(unsafe.Sizeof(C.dword_587000_292492))
}

func ctestvar_dword_5d4594_2491588() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_2491588), int(unsafe.Sizeof(C.dword_5d4594_2491588))
}

func ctestvar_dword_5d4594_2491676() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_2491676), int(unsafe.Sizeof(C.dword_5d4594_2491676))
}

func ctest_sub_545210(a1 int32) int8 {
	return int8(C.sub_545210(C.int(a1)))
}

func ctest_sub_545300(a1 int32) int8 {
	return int8(C.sub_545300(C.int(a1)))
}

func ctest_sub_5504B0(a2 int32) {
	C.sub_5504B0(C.int(a2))
}

func ctest_sub_5481C0(a1 int32) {
	C.sub_5481C0(C.int(a1))
}

func ctest_sub_548220(a1, a2 unsafe.Pointer) {
	C.sub_548220((*C.int)(a1), (*C.float)(a2))
}

func ctest_sub_5488B0(a1, a2 unsafe.Pointer, a3 int32) {
	C.sub_5488B0((*C.int)(a1), (*C.float)(a2), C.int(a3))
}

func ctest_sub_549E90(a1 int32) int32 {
	return int32(C.sub_549E90(C.int(a1)))
}

func ctest_sub_54A310(a1 int32) int32 {
	return int32(C.sub_54A310(C.int(a1)))
}

func ctest_sub_54A390(a1 int32, a2, a3, a4, a5, a6 unsafe.Pointer, a7 int32) {
	C.sub_54A390(C.int(a1), (*C.char)(a2), (*C.char)(a3), (*C.char)(a4), (*C.char)(a5), (*C.char)(a6), C.int(a7))
}

func ctest_sub_54A750(a1 int32) int32 {
	return int32(C.sub_54A750(C.int(a1)))
}

func ctest_sub_54A7D0(a1 int32) int32 {
	return int32(C.sub_54A7D0(C.int(a1)))
}

func ctest_sub_54A890(a1 int32) int32 {
	return int32(C.sub_54A890(C.int(a1)))
}

func ctest_sub_54AD50(a1, a2, a3 int32) {
	C.sub_54AD50(C.int(a1), C.int(a2), C.int(a3))
}

func ctest_nox_xxx_monsterAutoSpells_54C0C0(a1 unsafe.Pointer) int16 {
	return int16(C.nox_xxx_monsterAutoSpells_54C0C0((*C.nox_object_t)(a1)))
}

func ctest_sub_54CBD0(a1 int32) {
	C.sub_54CBD0(C.int(a1))
}

func ctest_sub_54D080(a1 int32) {
	C.sub_54D080(C.int(a1))
}

func ctest_sub_54C950(a1 int32) unsafe.Pointer {
	return unsafe.Pointer(C.sub_54C950(C.int(a1)))
}

func ctest_nox_xxx_dieCreateObject_54E010(a1 int32) {
	C.nox_xxx_dieCreateObject_54E010(C.int(a1))
}

func ctest_nox_xxx_dieSpawnObject_54E070(a1 int32) int16 {
	return int16(C.nox_xxx_dieSpawnObject_54E070(C.int(a1)))
}

func ctest_nox_xxx_updateShootingTrap_54F9A0(a1 int32) int32 {
	return int32(C.nox_xxx_updateShootingTrap_54F9A0(C.int(a1)))
}

func ctest_nox_xxx_dieMonsterGen_54E630(a1 int32) {
	C.nox_xxx_dieMonsterGen_54E630(C.int(a1))
}

func ctest_sub_54E850(a1, a2 int32) {
	C.sub_54E850(C.int(a1), C.int(a2))
}

func ctest_sub_54EF60(a1 unsafe.Pointer, a2 int32) {
	C.sub_54EF60((*C.float)(a1), C.int(a2))
}

func ctest_sub_54EF90(a1 float32, a2, a3, a4 int32) int32 {
	return int32(C.sub_54EF90(C.float(a1), C.int(a2), C.int(a3), C.int(a4)))
}

func ctest_sub_54FBB0(a1 int32) {
	C.sub_54FBB0(C.int(a1))
}

func ctest_nox_xxx_unitIsAttackReachable_54FC50(a1, a2 int32) {
	C.nox_xxx_unitIsAttackReachable_54FC50(C.int(a1), C.int(a2))
}

func ctest_nox_xxx_collideTrigger_54FCD0(a1, a2 int32) {
	C.nox_xxx_collideTrigger_54FCD0(C.int(a1), C.int(a2))
}

func ctest_nox_xxx_createSpark_54FD80(a1, a2 float32, a3, a4 int32, a5, a6, a7 float32, a8 int32) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_createSpark_54FD80(C.float(a1), C.float(a2), C.int(a3), C.int(a4), C.float(a5), C.float(a6), C.float(a7), C.int(a8)))
}

func ctest_sub_54FEF0(a2 int32) {
	C.sub_54FEF0(C.int(a2))
}

func ctest_sub_550380(a1, a2 int32, a3 unsafe.Pointer) int32 {
	return int32(C.sub_550380(C.int(a1), C.int(a2), (*C.float2)(a3)))
}
