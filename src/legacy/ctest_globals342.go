package legacy

/*
#include "defs.h"
#include "GAME3_3.h"

static int g342_dmg_calls = 0;
static int g342_dmg_last = 0;
static int g342_dmg_type = 0;
static int g342_dmg_cb(int a, int b, int c, int d, int e) {
	g342_dmg_calls++;
	g342_dmg_last = d;
	g342_dmg_type = e;
	return 1;
}
static uintptr_t g342_dmg_cb_ptr(void) { return (uintptr_t)g342_dmg_cb; }
static int g342_get_dmg_calls(void) { return g342_dmg_calls; }
static int g342_get_dmg_last(void) { return g342_dmg_last; }
static int g342_get_dmg_type(void) { return g342_dmg_type; }
static void g342_reset_dmg(void) { g342_dmg_calls = 0; g342_dmg_last = 0; g342_dmg_type = 0; }
*/
import "C"
import "unsafe"

func g342DmgCbPtr() uint32 { return uint32(C.g342_dmg_cb_ptr()) }
func g342DmgCalls() int32  { return int32(C.g342_get_dmg_calls()) }
func g342DmgLast() int32   { return int32(C.g342_get_dmg_last()) }
func g342DmgType() int32   { return int32(C.g342_get_dmg_type()) }
func g342ResetDmg()        { C.g342_reset_dmg() }

func g342CollidePixie(a1, a2, a3 unsafe.Pointer) {
	C.nox_xxx_collidePixie_4EA080(C.int(uintptr(a1)), C.int(uintptr(a2)), (*C.float)(a3))
}
func g342CollideWebbing(a1, a2 unsafe.Pointer) {
	C.nox_xxx_collideWebbing_4EA380(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g342Sub4EA400(a1, a2 unsafe.Pointer) {
	C.sub_4EA400(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g342PickupFlagCtf(a1, a2 unsafe.Pointer) {
	C.nox_xxx_pickupFlagCtf_4EA490(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g342Sub4EA7A0(a1 unsafe.Pointer) int32 {
	return int32(C.sub_4EA7A0(C.int(uintptr(a1))))
}
func g342Sub4EA800(a1, a2 unsafe.Pointer) int16 {
	return int16(C.sub_4EA800(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g342CollideSpellPedestal(a1, a2 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_collideSpellPedestal_4EAD20(C.int(uintptr(a1)), C.int(uintptr(a2))))
}
func g342CollideChakram(a1, a2, a3 unsafe.Pointer) {
	C.nox_xxx_collideChakram_4EAF00(C.int(uintptr(a1)), C.int(uintptr(a2)), (*C.float)(a3))
}
func g342Sub4EB3E0(a1 unsafe.Pointer) {
	C.sub_4EB3E0(C.int(uintptr(a1)))
}
