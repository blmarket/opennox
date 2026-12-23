package legacy

/*
#include "GAME4_1.h"
extern uint32_t dword_5d4594_2386564;

static int c295_hit_count = 0;
static int c295_last_arg = 0;
static void c295_hit_cb(int obj, uint32_t arg) {
	c295_hit_count++;
	c295_last_arg = (int)arg;
}
static uint32_t c295_cb_addr() {
	return (uint32_t)(uintptr_t)&c295_hit_cb;
}
static void c295_reset_hits() {
	c295_hit_count = 0;
	c295_last_arg = 0;
}
static int c295_get_hits() { return c295_hit_count; }
static int c295_get_last_arg() { return c295_last_arg; }
*/
import "C"
import "unsafe"

func ctest_nox_xxx_updateSentryGlobe_510E60(a1 int32) int32 {
	return int32(nox_xxx_updateSentryGlobe_510E60(C.int(a1)))
}

func ctest_nox_xxx_monsterWalkTo_514110(obj unsafe.Pointer, x, y float32) {
	nox_xxx_monsterWalkTo_514110((*C.nox_object_t)(obj), C.float(x), C.float(y))
}

func ctest_nox_xxx_monsterGoPatrol_515680(obj, pt unsafe.Pointer) {
	nox_xxx_monsterGoPatrol_515680((*C.nox_object_t)(obj), pt)
}

func ctest_sub_516D00(obj unsafe.Pointer) uint32 {
	return uint32(sub_516D00((*C.nox_object_t)(obj)))
}

func ctest_sub_5180B0(a1, a2 int32) {
	sub_5180B0(C.int(a1), C.int(a2))
}

func ctest_nox_xxx_netSpriteUpdate_518AE0(a1, a2 int32, a3 *uint32) int32 {
	return int32(nox_xxx_netSpriteUpdate_518AE0(C.int(a1), C.int(a2), (*C.uint32_t)(a3)))
}

func ctest_nox_xxx_netPlayerObjSend_518C30(a1, a2 unsafe.Pointer, a3, a4 int32) int32 {
	return int32(nox_xxx_netPlayerObjSend_518C30((*C.nox_object_t)(a1), (*C.nox_object_t)(a2), C.int(a3), C.int(a4)))
}

func ctest_nox_xxx_spawnHecubahQuest_51A5A0(pos unsafe.Pointer) {
	nox_xxx_spawnHecubahQuest_51A5A0((*C.int)(pos))
}

func ctest_nox_xxx_spawnNecroQuest_51A7A0(pos unsafe.Pointer) {
	nox_xxx_spawnNecroQuest_51A7A0((*C.int)(pos))
}

func ctest_nox_xxx_updateFallLogic_51B870(obj unsafe.Pointer) {
	nox_xxx_updateFallLogic_51B870((*C.nox_object_t)(obj))
}

func ctest_sub_51D3F0(a1, a2 unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer(sub_51D3F0((*C.float2)(a1), (*C.float2)(a2)))
}

func ctest_sub_51D5E0(a1 *float32) unsafe.Pointer {
	return unsafe.Pointer(sub_51D5E0((*C.float)(a1)))
}

func ctestvar295_2386564() (unsafe.Pointer, int) {
	return unsafe.Pointer(&C.dword_5d4594_2386564), 4
}

func ctest295_cbAddr() uint32   { return uint32(C.c295_cb_addr()) }
func ctest295_resetHits()       { C.c295_reset_hits() }
func ctest295_getHits() int32   { return int32(C.c295_get_hits()) }
func ctest295_getLastArg() int32 { return int32(C.c295_get_last_arg()) }
