package legacy

/*
#include "defs.h"
#include "GAME3_3.h"

static int g341_dmg_calls = 0;
static int g341_dmg_last = 0;
static int g341_dmg_type = 0;
static void g341_dmg_cb(int a, int b, int c, int d, int e) {
	g341_dmg_calls++;
	g341_dmg_last = d;
	g341_dmg_type = e;
}
static uintptr_t g341_dmg_cb_ptr(void) { return (uintptr_t)g341_dmg_cb; }
static int g341_get_dmg_calls(void) { return g341_dmg_calls; }
static int g341_get_dmg_last(void) { return g341_dmg_last; }
static int g341_get_dmg_type(void) { return g341_dmg_type; }
static void g341_reset_dmg(void) { g341_dmg_calls = 0; g341_dmg_last = 0; g341_dmg_type = 0; }

static int g341_chest_calls = 0;
static void g341_chest_cb(uint32_t* a1) { g341_chest_calls++; }
static uintptr_t g341_chest_cb_ptr(void) { return (uintptr_t)g341_chest_cb; }
static int g341_get_chest_calls(void) { return g341_chest_calls; }
static void g341_reset_chest(void) { g341_chest_calls = 0; }
*/
import "C"
import "unsafe"

func g341DmgCbPtr() uint32   { return uint32(C.g341_dmg_cb_ptr()) }
func g341DmgCalls() int32    { return int32(C.g341_get_dmg_calls()) }
func g341DmgLast() int32     { return int32(C.g341_get_dmg_last()) }
func g341DmgType() int32     { return int32(C.g341_get_dmg_type()) }
func g341ResetDmg()          { C.g341_reset_dmg() }
func g341ChestCbPtr() uint32 { return uint32(C.g341_chest_cb_ptr()) }
func g341ChestCalls() int32  { return int32(C.g341_get_chest_calls()) }
func g341ResetChest()        { C.g341_reset_chest() }

func g341CollideExit(a1, a2 unsafe.Pointer, a3 int32) {
	C.nox_xxx_collideExit_4E9090(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(a3))
}
func g341CollideManadrain(a1, a2 unsafe.Pointer) {
	C.nox_xxx_collideManadrain_4E9490(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g341SpellFlyCollide(a1, a2, a3 unsafe.Pointer) {
	C.nox_xxx_spellFlyCollide_4E9500(C.int(uintptr(a1)), C.int(uintptr(a2)), (*C.float)(a3))
}
func g341CollideBomb(a1, a2 unsafe.Pointer) {
	C.nox_xxx_collideBomb_4E96F0(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g341CollideBoom(a1, a2, a3 unsafe.Pointer) {
	C.nox_xxx_collideBoom_4E9770(C.int(uintptr(a1)), C.int(uintptr(a2)), (*C.float)(a3))
}
func g341FireballCollide(a1, a2 unsafe.Pointer) {
	C.nox_xxx_fireballCollide_4E9AC0(C.int(uintptr(a1)), C.int(uintptr(a2)))
}
func g341CollideChest(a1, a2 unsafe.Pointer) {
	C.nox_xxx_collideChest_4E9C40((*C.uint32_t)(a1), C.int(uintptr(a2)))
}
func g341CollideSulphurShot(a1, a2, a3 unsafe.Pointer) {
	C.nox_xxx_collideSulphurShot_4E9E50(C.int(uintptr(a1)), C.int(uintptr(a2)), C.int(uintptr(a3)))
}
