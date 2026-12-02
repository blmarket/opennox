package legacy

/*
#include "defs.h"
#include "GAME4_3.h"

extern uint32_t nox_xxx_lightningOwner_5d4594_2487900;
extern uint32_t nox_xxx_lightningTargetArrayIndex_5d4594_2487904;
extern uint32_t nox_xxx_lightningTarget_5d4594_2487908;
extern uint32_t nox_xxx_lightningClosestTargetDistance_5d4594_2487912;

static int g327_dmg_calls = 0;
static int g327_dmg_sum = 0;
static int g327_dmg_last_type = 0;

static void g327_damage_cb(int target, uint32_t src, uint32_t a3, int dmg, int dtype) {
	(void)target;
	(void)src;
	(void)a3;
	g327_dmg_calls++;
	g327_dmg_sum += dmg;
	g327_dmg_last_type = dtype;
}

static void* g327_get_damage_cb(void) {
	return (void*)g327_damage_cb;
}

static void g327_reset_dmg(void) {
	g327_dmg_calls = 0;
	g327_dmg_sum = 0;
	g327_dmg_last_type = 0;
}

static int g327_get_dmg_calls(void) { return g327_dmg_calls; }
static int g327_get_dmg_sum(void) { return g327_dmg_sum; }
static int g327_get_dmg_last_type(void) { return g327_dmg_last_type; }
*/
import "C"
import (
	"math"
	"unsafe"
)

func g327OnFrameLightning(src unsafe.Pointer) int32 {
	return int32(C.nox_xxx_onFrameLightning_52F8A0(C.float(math.Float32frombits(uint32(uintptr(src))))))
}

func g327LightningCanAttackCheck(target, source unsafe.Pointer) {
	C.nox_xxx_lightningCanAttackCheck_52FF10(C.int(uintptr(target)), C.int(uintptr(source)))
}

func g327LightningSpellTrapEffect(a1, a2 unsafe.Pointer) {
	C.nox_xxx_lightningSpellTrapEffect_530020(C.int(uintptr(a1)), C.int(uintptr(a2)))
}

func g327SpellTagCreature(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_spellTagCreature_530160((*C.uint32_t)(a1)))
}

func g327SpellBlink2(a1 unsafe.Pointer) int32 {
	return int32(C.nox_xxx_spellBlink2_530310((*C.uint32_t)(a1)))
}

func g327DamageCbPtr() uint32   { return uint32(uintptr(C.g327_get_damage_cb())) }
func g327ResetDmg()             { C.g327_reset_dmg() }
func g327DmgStats() (int32, int32, int32) {
	return int32(C.g327_get_dmg_calls()), int32(C.g327_get_dmg_sum()), int32(C.g327_get_dmg_last_type())
}
func g327SetLightningGlobals(owner, idx, target uint32, dist float32) {
	C.nox_xxx_lightningOwner_5d4594_2487900 = C.uint32_t(owner)
	C.nox_xxx_lightningTargetArrayIndex_5d4594_2487904 = C.uint32_t(idx)
	C.nox_xxx_lightningTarget_5d4594_2487908 = C.uint32_t(target)
	C.nox_xxx_lightningClosestTargetDistance_5d4594_2487912 = C.uint32_t(math.Float32bits(dist))
}
func g327GetLightningTarget() (uint32, float32) {
	return uint32(C.nox_xxx_lightningTarget_5d4594_2487908), math.Float32frombits(uint32(C.nox_xxx_lightningClosestTargetDistance_5d4594_2487912))
}
