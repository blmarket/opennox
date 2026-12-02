package legacy

/*
#include "defs.h"
#include "GAME4_3.h"

extern uint32_t dword_5d4594_2488652;
extern uint32_t dword_5d4594_2488656;
extern uint32_t dword_5d4594_2488660;

static int g332_dmg_calls = 0;
static int g332_dmg_sum = 0;
static void g332_damage_cb(int target, uint32_t src, uint32_t weap, uint32_t dmg, uint32_t dtype) {
	(void)target; (void)src; (void)weap; (void)dtype;
	g332_dmg_calls++;
	g332_dmg_sum += (int)dmg;
}
static void* g332_get_damage_cb(void) { return (void*)g332_damage_cb; }
static void g332_reset_dmg(void) { g332_dmg_calls = 0; g332_dmg_sum = 0; }
static int g332_get_dmg_calls(void) { return g332_dmg_calls; }
static int g332_get_dmg_sum(void) { return g332_dmg_sum; }
*/
import "C"
import (
	"math"
	"unsafe"
)

func g332PlayerTraceAttack(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_playerTraceAttack_538330(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g332Sub538510(a1, a2 unsafe.Pointer) {
	C.sub_538510(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g332Sub5386A0(a3, a2 unsafe.Pointer) {
	C.sub_5386A0(C.int(uintptr(a3)), C.int(uintptr(a2)))
}
func g332WarcryStun(a1, a2 unsafe.Pointer) int16 {
	return int16(C.nox_xxx_warcryStunMonsters_539B90(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g332ShootBow1(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_shootBowCrossbow1_539BD0(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g332ShootBow2(a1, a2, a3 unsafe.Pointer, a4 uintptr) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_shootBowCrossbow2_539D80(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(uintptr(a3)), (*C.char)(unsafe.Pointer(a4))))
}
func g332Sub539FB0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_539FB0((*C.uint32_t)(a1)))
}
func g332TryReloadQuiver(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_playerTryReloadQuiver_539FF0((*C.uint32_t)(a1)))
}

func g332DamageCbPtr() uint32 { return uint32(uintptr(C.g332_get_damage_cb())) }
func g332ResetDmg()           { C.g332_reset_dmg() }
func g332DmgStats() (int32, int32) {
	return int32(C.g332_get_dmg_calls()), int32(C.g332_get_dmg_sum())
}
func g332SetTraceGlobals(dist float32, hit, tgt uint32) {
	C.dword_5d4594_2488652 = C.uint32_t(math.Float32bits(dist))
	C.dword_5d4594_2488656 = C.uint32_t(hit)
	C.dword_5d4594_2488660 = C.uint32_t(tgt)
}
func g332GetTraceGlobals() (float32, uint32, uint32) {
	return math.Float32frombits(uint32(C.dword_5d4594_2488652)), uint32(C.dword_5d4594_2488656), uint32(C.dword_5d4594_2488660)
}
