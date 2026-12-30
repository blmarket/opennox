package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var (
	Sub_4A5E90_A                  func()
	Nox_xxx_fireRingEffect_4E05B0 func(a1 unsafe.Pointer, a2p, a3p, a4p *server.Object)
	Nox_xxx_blueFREffect_4E05F0   func(a1 unsafe.Pointer, a2p, a3p, a4p *server.Object)
)

var _ = [1]struct{}{}[88-unsafe.Sizeof(server.Modifier{})]

var _ = [1]struct{}{}[144-unsafe.Sizeof(server.ModifierEff{})]

var (
	_ = nox_xxx_fireEffect_4E0550
	_ = nox_xxx_fireRingEffect_4E05B0
	_ = nox_xxx_blueFREffect_4E05F0
)

// Canonical permanent descriptors for server.ModifierEff callbacks.
var (
	modifDamageFuncDamageMultiplier = server.NewModifDamage("nox_xxx_effectDamageMultiplier_4E04C0", func(m *server.ModifierEff, a2, a3, a4, a5 uintptr) {
		_ = nox_xxx_effectDamageMultiplier_4E04C0(m, int32(a2), int32(a3), int32(a4), (*float32)(unsafe.Pointer(a5)))
	})
	modifDamageFuncStun = server.NewModifDamage("nox_xxx_stunEffect_4E04D0", func(m *server.ModifierEff, a2, a3, a4, _ uintptr) {
		nox_xxx_stunEffect_4E04D0(m, int32(a2), int32(a3), int32(a4))
	})
	modifDamageFuncFire = server.NewModifDamage("nox_xxx_fireEffect_4E0550", func(m *server.ModifierEff, a2, a3, a4, _ uintptr) {
		nox_xxx_fireEffect_4E0550(m.C(), (*nox_object_t)(unsafe.Pointer(a2)), (*nox_object_t)(unsafe.Pointer(a3)), (*nox_object_t)(unsafe.Pointer(a4)))
	})
	modifDamageFuncFireRing = server.NewModifDamage("nox_xxx_fireRingEffect_4E05B0", func(m *server.ModifierEff, a2, a3, a4, _ uintptr) {
		nox_xxx_fireRingEffect_4E05B0(m.C(), (*nox_object_t)(unsafe.Pointer(a2)), (*nox_object_t)(unsafe.Pointer(a3)), (*nox_object_t)(unsafe.Pointer(a4)))
	})
	modifDamageFuncBlueFireRing = server.NewModifDamage("nox_xxx_blueFREffect_4E05F0", func(m *server.ModifierEff, a2, a3, a4, _ uintptr) {
		nox_xxx_blueFREffect_4E05F0(m.C(), (*nox_object_t)(unsafe.Pointer(a2)), (*nox_object_t)(unsafe.Pointer(a3)), (*nox_object_t)(unsafe.Pointer(a4)))
	})
	modifDamageFuncFrost = server.NewModifDamage("nullsub_38", func(_ *server.ModifierEff, _, _, _, _ uintptr) {
		nullsub_38()
	})
	modifDamageFuncRecoil = server.NewModifDamage("nox_xxx_recoilEffect_4E0640", func(m *server.ModifierEff, a2, a3, a4, _ uintptr) {
		nox_xxx_recoilEffect_4E0640(m, (*server.Object)(unsafe.Pointer(a2)), int32(a3), (*nox_object_t)(unsafe.Pointer(a4)))
	})
	modifDamageFuncConfuse = server.NewModifDamage("nox_xxx_confuseEffect_4E0670", func(m *server.ModifierEff, a2, a3, a4, _ uintptr) {
		nox_xxx_confuseEffect_4E0670(m, int32(a2), int32(a3), int32(a4))
	})
	modifDamageFuncLightning = server.NewModifDamage("nox_xxx_lightngEffect_4E06F0", func(m *server.ModifierEff, a2, a3, a4, _ uintptr) {
		nox_xxx_lightngEffect_4E06F0(m, int32(a2), int32(a3), int32(a4))
	})
	modifDamageFuncDrainMana = server.NewModifDamage("nox_xxx_drainMEffect_4E0740", func(m *server.ModifierEff, a2, a3, a4, a5 uintptr) {
		nox_xxx_drainMEffect_4E0740(m, int32(a2), (*nox_object_t)(unsafe.Pointer(a3)), int32(a4), (*int32)(unsafe.Pointer(a5)))
	})
	modifDamageFuncVampirism = server.NewModifDamage("nox_xxx_vampirismEffect_4E07C0", func(m *server.ModifierEff, a2, a3, a4, a5 uintptr) {
		nox_xxx_vampirismEffect_4E07C0(m, int32(a2), (*nox_object_t)(unsafe.Pointer(a3)), (*server.Object)(unsafe.Pointer(a4)), (*int32)(unsafe.Pointer(a5)))
	})
	modifDamageFuncPoison = server.NewModifDamage("nox_xxx_poisonEffect_4E0850", func(m *server.ModifierEff, a2, a3, a4, _ uintptr) {
		nox_xxx_poisonEffect_4E0850(m, int32(a2), (*server.Object)(unsafe.Pointer(a3)), int32(a4))
	})
	modifDamageFuncPanic = server.NewModifDamage("nullsub_39", func(_ *server.ModifierEff, _, _, _, _ uintptr) {
		nullsub_39()
	})
	modifDamageFuncSympathy = server.NewModifDamage("nox_xxx_sympathyEffect_4E08E0", func(m *server.ModifierEff, a2, a3, a4, a5 uintptr) {
		nox_xxx_sympathyEffect_4E08E0(m, int32(a2), (*nox_object_t)(unsafe.Pointer(a3)), int32(a4), (*int32)(unsafe.Pointer(a5)))
	})
	modifDamageFuncReadiness = server.NewModifDamage("nullsub_22", func(_ *server.ModifierEff, _, _, _, _ uintptr) {
		nullsub_22()
	})
	modifDamageFuncProjectileSpeed = server.NewModifDamage("nox_xxx_effectProjectileSpeed_4E09B0", func(m *server.ModifierEff, a2, a3, a4, a5 uintptr) {
		_ = nox_xxx_effectProjectileSpeed_4E09B0(m, int32(a2), int32(a3), int32(a4), int32(a5))
	})
	modifDamageFuncReplenishment = server.NewModifDamage("nullsub_36", func(_ *server.ModifierEff, _, _, _, _ uintptr) {
		nullsub_36()
	})

	modifDefendFuncArmorMultiplier = server.NewModifDefend("sub_4E0370", func(m *server.ModifierEff, a2, a3, a4, a5 uintptr, a6 unsafe.Pointer) {
		_ = sub_4E0370(m, int32(a2), int32(a3), int32(a4), int32(a5), (*float32)(a6))
	})
	modifDefendFuncDurabilityMultiplier = server.NewModifDefend("sub_4E0380", func(m *server.ModifierEff, a2, a3, a4, a5 uintptr, a6 unsafe.Pointer) {
		_ = sub_4E0380(m, int32(a2), int32(a3), int32(a4), int32(a5), (*float32)(a6))
	})
	modifDefendFuncResilience = server.NewModifDefend("nullsub_40", func(_ *server.ModifierEff, _, _, _, _ uintptr, _ unsafe.Pointer) {
		nullsub_40()
	})
	modifDefendFuncInversion = server.NewModifDefend("nox_xxx_inversionEffect_4E03D0", func(m *server.ModifierEff, a2, a3, a4, a5 uintptr, a6 unsafe.Pointer) {
		_ = nox_xxx_inversionEffect_4E03D0((*spellEffectArg)(m.C()), int32(a2), int32(a3), int32(a4), int32(a5), (*int32)(a6))
	})
	modifDefendFuncGrip = server.NewModifDefend("nox_xxx_gripEffect_4E0480", func(m *server.ModifierEff, a2, a3, a4, a5 uintptr, a6 unsafe.Pointer) {
		_ = nox_xxx_gripEffect_4E0480((*spellEffectArg)(m.C()), int32(a2), int32(a3), int32(a4), int32(a5), (*int32)(a6))
	})
	modifDefendFuncBreaking = server.NewModifDefend("nullsub_41", func(_ *server.ModifierEff, _, _, _, _ uintptr, _ unsafe.Pointer) {
		nullsub_41()
	})
	modifDefendFuncPunctureProne = server.NewModifDefend("nullsub_42", func(_ *server.ModifierEff, _, _, _, _ uintptr, _ unsafe.Pointer) {
		nullsub_42()
	})

	modifUpdateFuncRegeneration = server.NewModifUpdate("nox_xxx_effectRegeneration_4E01D0", func(m *server.ModifierEff, obj *server.Object, _ unsafe.Pointer) {
		nox_xxx_effectRegeneration_4E01D0(m, obj)
	})
	modifUpdateFuncParasite = server.NewModifUpdate("nullsub_43", func(_ *server.ModifierEff, _ *server.Object, _ unsafe.Pointer) {
		nullsub_43()
	})
	modifUpdateFuncAttraction = server.NewModifUpdate("nullsub_44", func(_ *server.ModifierEff, _ *server.Object, _ unsafe.Pointer) {
		nullsub_44()
	})
	modifUpdateFuncContinualReplen = server.NewModifUpdate("nox_xxx_attribContinualReplen_4E02C0", func(m *server.ModifierEff, obj *server.Object, _ unsafe.Pointer) {
		nox_xxx_attribContinualReplen_4E02C0(m, (*uint32)(obj.CObj()))
	})

	modifEngageFuncBrilliance = server.NewModifEngage("sub_4DFB50", func(m *server.ModifierEff, a2, _ uintptr) int {
		sub_4DFB50(int32(uintptr(m.C())), int32(a2))
		return 0
	})
	modifEngageFuncBrillianceDis = server.NewModifEngage("sub_4DFB80", func(m *server.ModifierEff, a2, _ uintptr) int {
		sub_4DFB80(int32(uintptr(m.C())), int32(a2))
		return 0
	})
	modifEngageFuncSpeed = server.NewModifEngage("nox_xxx_effectSpeedEngage_4DFC30", func(m *server.ModifierEff, a2, _ uintptr) int {
		nox_xxx_effectSpeedEngage_4DFC30(m, int32(a2))
		return 0
	})
	modifEngageFuncSpeedDis = server.NewModifEngage("nox_xxx_effectSpeedDisengage_4DFCA0", func(m *server.ModifierEff, a2, _ uintptr) int {
		nox_xxx_effectSpeedDisengage_4DFCA0(m, int32(a2))
		return 0
	})
	modifEngageFuncFireProtect = server.NewModifEngage("sub_4DFD10", func(m *server.ModifierEff, a2, _ uintptr) int {
		sub_4DFD10(int32(uintptr(m.C())), int32(a2))
		return 0
	})
	modifEngageFuncFireProtectDis = server.NewModifEngage("nox_xxx_modifFireProtection_4DFD40", func(m *server.ModifierEff, a2, item uintptr) int {
		nox_xxx_modifFireProtection_4DFD40(int32(uintptr(m.C())), int32(a2), int32(item))
		return 0
	})
	modifEngageFuncLightningProtect = server.NewModifEngage("nox_xxx_buff_4DFD80", func(m *server.ModifierEff, a2, _ uintptr) int {
		nox_xxx_buff_4DFD80(int32(uintptr(m.C())), int32(a2))
		return 0
	})
	modifEngageFuncLightningProtectDis = server.NewModifEngage("sub_4DFDB0", func(m *server.ModifierEff, a2, _ uintptr) int {
		sub_4DFDB0(int32(uintptr(m.C())), int32(a2))
		return 0
	})
	modifEngageFuncPoisonProtect = server.NewModifEngage("nox_xxx_checkPoisonProtectEnch_4DFDE0", func(m *server.ModifierEff, a2, _ uintptr) int {
		nox_xxx_checkPoisonProtectEnch_4DFDE0(int32(uintptr(m.C())), int32(a2))
		return 0
	})
	modifEngageFuncPoisonProtectDis = server.NewModifEngage("sub_4DFE10", func(m *server.ModifierEff, a2, _ uintptr) int {
		sub_4DFE10(int32(uintptr(m.C())), int32(a2))
		return 0
	})
	modifEngageFuncRegeneration = server.NewModifEngage("sub_4E0140", func(m *server.ModifierEff, a2, _ uintptr) int {
		sub_4E0140(int32(uintptr(m.C())), int32(a2))
		return 0
	})
	modifEngageFuncRegenerationDis = server.NewModifEngage("sub_4E0170", func(m *server.ModifierEff, a2, _ uintptr) int {
		sub_4E0170(int32(uintptr(m.C())), int32(a2))
		return 0
	})
)

func init() {
	server.RegisterModifDamageEffect("DamageMultiplierEffect", modifDamageFuncDamageMultiplier, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("StunEffect", modifDamageFuncStun, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("FireEffect", modifDamageFuncFire, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("FireRingEffect", modifDamageFuncFireRing, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("BlueFireRingEffect", modifDamageFuncBlueFireRing, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("FrostEffect", modifDamageFuncFrost, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("RecoilEffect", modifDamageFuncRecoil, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("ConfuseEffect", modifDamageFuncConfuse, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("LightningEffect", modifDamageFuncLightning, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("DrainManaEffect", modifDamageFuncDrainMana, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("VampirismEffect", modifDamageFuncVampirism, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("PoisonEffect", modifDamageFuncPoison, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("PanicEffect", modifDamageFuncPanic, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("SympathyEffect", modifDamageFuncSympathy, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("ReadinessEffect", modifDamageFuncReadiness, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("ProjectileSpeedEffect", modifDamageFuncProjectileSpeed, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("ReplenishmentEffect", modifDamageFuncReplenishment, server.ModEffectParseInt)

	server.RegisterModifDefendEffect("ArmorMultiplierEffect", modifDefendFuncArmorMultiplier, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("DurabilityMultiplierEffect", modifDefendFuncDurabilityMultiplier, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("ResilienceEffect", modifDefendFuncResilience, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("InversionEffect", modifDefendFuncInversion, server.ModEffectParseInt)
	server.RegisterModifDefendEffect("GripEffect", modifDefendFuncGrip, server.ModEffectParseInt)
	server.RegisterModifDefendEffect("BreakingEffect", modifDefendFuncBreaking, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("PunctureProneEffect", modifDefendFuncPunctureProne, server.ModEffectParseFloat)

	server.RegisterModifUpdateEffect("RegenerationUpdate", modifUpdateFuncRegeneration, server.ModEffectParseInt)
	server.RegisterModifUpdateEffect("ParasiteUpdate", modifUpdateFuncParasite, server.ModEffectParseInt)
	server.RegisterModifUpdateEffect("AttractionUpdate", modifUpdateFuncAttraction, server.ModEffectParseInt)
	server.RegisterModifUpdateEffect("ContinualReplenishmentUpdate", modifUpdateFuncContinualReplen, server.ModEffectParseInt)

	server.RegisterModifEngageEffect("BrillianceEngage", modifEngageFuncBrilliance, server.ModEffectParseInt)
	server.RegisterModifEngageEffect("BrillianceDisengage", modifEngageFuncBrillianceDis, server.ModEffectParseInt)
	server.RegisterModifEngageEffect("SpeedEngage", modifEngageFuncSpeed, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("SpeedDisengage", modifEngageFuncSpeedDis, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("FireProtectEngage", modifEngageFuncFireProtect, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("FireProtectDisengage", modifEngageFuncFireProtectDis, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("LightningProtectEngage", modifEngageFuncLightningProtect, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("LightningProtectDisengage", modifEngageFuncLightningProtectDis, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("PoisonProtectEngage", modifEngageFuncPoisonProtect, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("PoisonProtectDisengage", modifEngageFuncPoisonProtectDis, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("RegenerationEngage", modifEngageFuncRegeneration, nil)
	server.RegisterModifEngageEffect("RegenerationDisengage", modifEngageFuncRegenerationDis, nil)
}

func modifGetDescById(a1 int32) *server.ModifierEff {
	return GetServer().S().Modif.Nox_xxx_modifGetDescById413330(int(a1))
}

func nox_xxx_modifGetDescById_413330(a1 int32) unsafe.Pointer {
	return modifGetDescById(a1).C()
}

func nox_xxx_modifGetIdByName_413290(name *int8) int32 {
	return int32(GetServer().S().Modif.Nox_xxx_modifGetIdByName413290(GoString(name)))
}

func nox_xxx_getProjectileClassById_413250(a1 int32) unsafe.Pointer {
	return GetServer().S().Modif.Nox_xxx_getProjectileClassById413250(int(a1)).C()
}

func nox_xxx_equipClothFindDefByTT_413270(a1 int32) unsafe.Pointer {
	return GetServer().S().Modif.Nox_xxx_equipClothFindDefByTT413270(int(a1)).C()
}

func sub_4A5E90_A() { Sub_4A5E90_A() }

func nox_xxx_fireEffect_4E0550(a1 unsafe.Pointer, a2p, a3p, a4p *nox_object_t) {
	GetServer().S().Nox_xxx_fireEffect_4E0550((*server.ModifierEff)(a1), asObjectS(a2p), asObjectS(a3p), asObjectS(a4p))
}

func nox_xxx_fireRingEffect_4E05B0(a1 unsafe.Pointer, a2p, a3p, a4p *nox_object_t) {
	Nox_xxx_fireRingEffect_4E05B0(a1, asObjectS(a2p), asObjectS(a3p), asObjectS(a4p))
}

func nox_xxx_blueFREffect_4E05F0(a1 unsafe.Pointer, a2p, a3p, a4p *nox_object_t) {
	Nox_xxx_blueFREffect_4E05F0(a1, asObjectS(a2p), asObjectS(a3p), asObjectS(a4p))
}
