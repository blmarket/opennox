package legacy

/*
#include "defs.h"
#include "GAME4_3.h"

extern uint32_t dword_5d4594_2487932;

static int g329_dmg_calls = 0;
static int g329_dmg_sum = 0;
static int g329_dmg_last_type = 0;

static void g329_damage_cb(int target, uint32_t src, uint32_t a3, int dmg, int dtype) {
	(void)target; (void)src; (void)a3;
	g329_dmg_calls++;
	g329_dmg_sum += dmg;
	g329_dmg_last_type = dtype;
}

static void* g329_get_damage_cb(void) { return (void*)g329_damage_cb; }
static void g329_reset_dmg(void) { g329_dmg_calls = 0; g329_dmg_sum = 0; g329_dmg_last_type = 0; }
static int g329_get_dmg_calls(void) { return g329_dmg_calls; }
static int g329_get_dmg_sum(void) { return g329_dmg_sum; }
static int g329_get_dmg_last_type(void) { return g329_dmg_last_type; }
*/
import "C"
import "unsafe"

func g329ManaBomb(a1 unsafe.Pointer) int32 { return int32(C.nox_xxx_manaBomb_530F90((*C.uint32_t)(a1))) }
func g329ManaBombBoom(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_manaBombBoom_5310C0((*C.int)(a1)))
}
func g329Sub531290(a1 unsafe.Pointer) int32 { return int32(C.sub_531290(C.int(uintptr(a1)))) }
func g329TurnUndeadCreate(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_spellTurnUndeadCreate_531310((*C.uint32_t)(a1)))
}
func g329Sub531490(a1 unsafe.Pointer) int32 { return int32(C.sub_531490((*C.uint32_t)(a1))) }
func g329Sub5314F0(a1 unsafe.Pointer) int32 { return int32(C.sub_5314F0(C.int(uintptr(a1)))) }
func g329Sub531560(a1 unsafe.Pointer) int32 { return int32(C.sub_531560(C.int(uintptr(a1)))) }
func g329PlasmaSmth(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_plasmaSmth_531580(C.int(uintptr(a1))))
}
func g329PlasmaShot(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_plasmaShot_531600(C.int(uintptr(a1))))
}
func g329Sub531920(a1, a2 unsafe.Pointer) {
	C.sub_531920(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g329CreateMoonglow(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_spellCreateMoonglow_531A00((*C.uint32_t)(a1)))
}
func g329Sub531AF0(a1 unsafe.Pointer) int32 { return int32(C.sub_531AF0(C.int(uintptr(a1)))) }

func g329DamageCbPtr() uint32 { return uint32(uintptr(C.g329_get_damage_cb())) }
func g329ResetDmg()           { C.g329_reset_dmg() }
func g329DmgStats() (int32, int32, int32) {
	return int32(C.g329_get_dmg_calls()), int32(C.g329_get_dmg_sum()), int32(C.g329_get_dmg_last_type())
}
func g329SetPlasmaTgt(v uint32) { C.dword_5d4594_2487932 = C.uint32_t(v) }
func g329GetPlasmaTgt() uint32  { return uint32(C.dword_5d4594_2487932) }
