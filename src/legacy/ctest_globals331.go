package legacy

/*
#include "defs.h"
#include "GAME4_3.h"

extern uint32_t dword_5d4594_2488620;

static int g331_col_calls = 0;
static void g331_collide_cb(int a1, int a2, float2* a3) {
	(void)a1; (void)a2; (void)a3;
	g331_col_calls++;
}
static void* g331_get_collide_cb(void) { return (void*)g331_collide_cb; }
static void g331_reset_col(void) { g331_col_calls = 0; }
static int g331_get_col_calls(void) { return g331_col_calls; }
*/
import "C"
import "unsafe"

func g331OrderUnit(owner, creature unsafe.Pointer, orderType int32) {
	C.nox_xxx_orderUnit_533900((*C.nox_object_t)(owner), (*C.nox_object_t)(creature), C.int(orderType))
}
func g331EnactUnitOrder(src, unit unsafe.Pointer, orderId int32) {
	C.nox_xxx_enactUnitOrder_5339A0(C.int(uintptr(src)), C.int(uintptr(unit)), C.int(orderId))
}
func g331MobCalcDir(a1, a2 unsafe.Pointer) {
	C.nox_xxx_mobCalcDir_533CC0(C.int(uintptr(a1)), (*C.float)(a2))
}
func g331Sub533EB0(a1, a2 unsafe.Pointer) {
	C.sub_533EB0(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g331Sub537770(a1 unsafe.Pointer) {
	C.sub_537770((*C.nox_object_t)(a1))
}
func g331ProjectileTraceHit(a1, a2, a3 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_projectileTraceHit_537850(C.int(uintptr(a1)), (*C.int)(a2), (*C.float2)(a3)))
}
func g331SMakeScorch(a1 unsafe.Pointer, a2 int32) {
	C.nox_xxx_sMakeScorch_537AF0((*C.float)(a1), C.int(a2))
}

func g331CollideCbPtr() uint32 { return uint32(uintptr(C.g331_get_collide_cb())) }
func g331ResetCol()            { C.g331_reset_col() }
func g331GetColCalls() int32   { return int32(C.g331_get_col_calls()) }
func g331GetWallHit() uint32   { return uint32(C.dword_5d4594_2488620) }
