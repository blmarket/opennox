package legacy

/*
#include "defs.h"
#include "GAME4_3.h"

extern uint32_t dword_587000_261388;
extern uint32_t dword_5d4594_2487948;

static int g330_melee_calls = 0;
static int g330_melee_ret = 1;

static int g330_melee_cb(int a1) {
	(void)a1;
	g330_melee_calls++;
	return g330_melee_ret;
}

static void* g330_get_melee_cb(void) { return (void*)g330_melee_cb; }
static void g330_set_melee_ret(int r) { g330_melee_ret = r; }
static int g330_get_melee_calls(void) { return g330_melee_calls; }
static void g330_reset_melee_calls(void) { g330_melee_calls = 0; }
*/
import "C"
import (
	"math"
	"unsafe"
)

func g330CallingMeleeAttack(a1, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_TODOsomeCallingMeleeAttack_531B40(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g330MonsterAction(a1, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_monsterAction_531C60(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g330MobActionFightStart(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_mobActionFightStart_531E20(C.uint32_t(uintptr(a1))))
}
func g330MobActionFight(a1 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_mobActionFight_531EC0(C.int(uintptr(a1))))
}
func g330MobActionMelee1(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_mobActionMelee1_532130(C.int(uintptr(a1))))
}
func g330Sub532390(a1, a2 unsafe.Pointer) {
	C.sub_532390(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g330MobActionMeleeAtt(a1 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_mobActionMeleeAtt_532440(C.int(uintptr(a1))))
}
func g330Sub532540(a1 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(C.sub_532540(C.int(uintptr(a1))))
}
func g330MobActionMissileAtt(a1 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_mobActionMissileAtt_532610(C.int(uintptr(a1))))
}

func g330MeleeCbPtr() uint32      { return uint32(uintptr(C.g330_get_melee_cb())) }
func g330SetMeleeRet(r int32)     { C.g330_set_melee_ret(C.int(r)) }
func g330GetMeleeCalls() int32    { return int32(C.g330_get_melee_calls()) }
func g330ResetMeleeCalls()        { C.g330_reset_melee_calls() }
func g330SetRadius(r float32)     { C.dword_587000_261388 = C.uint32_t(math.Float32bits(r)) }
func g330GetRadius() float32      { return math.Float32frombits(uint32(C.dword_587000_261388)) }
func g330GetFound532390() uint32  { return uint32(C.dword_5d4594_2487948) }
func g330SetFound532390(v uint32) { C.dword_5d4594_2487948 = C.uint32_t(v) }
