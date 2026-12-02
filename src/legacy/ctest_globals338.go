package legacy

/*
#include "defs.h"
#include "GAME4_3.h"

extern uint32_t dword_5d4594_3835356;

static int g338_death_calls = 0;
static void g338_death_cb(uint32_t* a1) {
	(void)a1;
	g338_death_calls++;
}
static void* g338_get_death_cb(void) { return (void*)g338_death_cb; }
static void g338_reset_death(void) { g338_death_calls = 0; }
static int g338_get_death_calls(void) { return g338_death_calls; }
*/
import "C"
import "unsafe"

func g338Sub542BF0(a1, a2, a3 int32) unsafe.Pointer {
	return unsafe.Pointer(C.sub_542BF0(C.int(a1), C.int(a2), C.int(a3)))
}
func g338Sub5435C0(a1 unsafe.Pointer, a2, a3, a4 int32) string {
	return C.GoString(C.sub_5435C0(C.int(uintptr(a1)), C.int(a2), C.int(a3), C.int(a4)))
}
func g338Sub543620(a1 unsafe.Pointer, a2 int32) string {
	return C.GoString(C.sub_543620(C.int(uintptr(a1)), C.int(a2)))
}
func g338Sub543680(a1 unsafe.Pointer) int32 {
	return int32(C.sub_543680((*C.float)(a1)))
}
func g338Sub5437E0(a1, a2 unsafe.Pointer, a3 int32) int32 {
	return int32(C.sub_5437E0((*C.int)(a1), C.int(uintptr(a2)), C.int(a3)))
}
func g338MobActionFlee(a1 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_mobActionFlee_544760(C.int(uintptr(a1))))
}
func g338MobActionDead1(a1 unsafe.Pointer) int8 {
	return int8(C.nox_xxx_mobActionDead1_544D80((*C.uint32_t)(a1)))
}
func g338CreateReleasedSoul(a1 unsafe.Pointer) {
	C.nox_xxx_createReleasedSoul_544E60(C.int(uintptr(a1)))
}

func g338DeathCbPtr() uint32    { return uint32(uintptr(C.g338_get_death_cb())) }
func g338ResetDeath()           { C.g338_reset_death() }
func g338GetDeathCalls() int32  { return int32(C.g338_get_death_calls()) }
func g338Set3835356(v uint32)   { C.dword_5d4594_3835356 = C.uint32_t(v) }
func g338Get3835356() uint32    { return uint32(C.dword_5d4594_3835356) }
