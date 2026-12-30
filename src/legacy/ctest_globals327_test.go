package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

var (
	g327DmgCalls    int32
	g327DmgSum      int32
	g327DmgLastType int32
)

var g327DamageCb = server.NewDamage("g327_damage_cb", func(_, _, _ *server.Object, dmg int, typ object.DamageType) int {
	g327DmgCalls++
	g327DmgSum += int32(dmg)
	g327DmgLastType = int32(typ)
	return 0
})

func g327OnFrameLightning(src unsafe.Pointer) int32 {
	return nox_xxx_onFrameLightning_52F8A0(src)
}

func g327LightningCanAttackCheck(target, source unsafe.Pointer) {
	nox_xxx_lightningCanAttackCheck_52FF10(int32(uintptr(target)), int32(uintptr(source)))
}

func g327LightningSpellTrapEffect(a1, a2 unsafe.Pointer) {
	nox_xxx_lightningSpellTrapEffect_530020(int32(uintptr(a1)), int32(uintptr(a2)))
}

func g327SpellTagCreature(a1 *server.DurSpell) int32 {
	return nox_xxx_spellTagCreature_530160(a1)
}

func g327SpellBlink2(a1 *server.DurSpell) int32 {
	return nox_xxx_spellBlink2_530310(a1)
}

func g327DamageCbPtr() uint32 { return uint32(uintptr(unsafe.Pointer(g327DamageCb))) }
func g327ResetDmg() {
	g327DmgCalls = 0
	g327DmgSum = 0
	g327DmgLastType = 0
}
func g327DmgStats() (int32, int32, int32) {
	return g327DmgCalls, g327DmgSum, g327DmgLastType
}
func g327SetLightningGlobals(owner, idx, target uint32, dist float32) {
	nox_xxx_lightningOwner_5d4594_2487900 = owner
	nox_xxx_lightningTargetArrayIndex_5d4594_2487904 = idx
	nox_xxx_lightningTarget_5d4594_2487908 = target
	nox_xxx_lightningClosestTargetDistance_5d4594_2487912 = math.Float32bits(dist)
}
func g327GetLightningTarget() (uint32, float32) {
	return nox_xxx_lightningTarget_5d4594_2487908, math.Float32frombits(nox_xxx_lightningClosestTargetDistance_5d4594_2487912)
}
