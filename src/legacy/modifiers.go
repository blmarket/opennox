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

func init() {
	server.RegisterModifDamageEffect("DamageMultiplierEffect", cptr_nox_xxx_effectDamageMultiplier_4E04C0, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("StunEffect", cptr_nox_xxx_stunEffect_4E04D0, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("FireEffect", cptr_nox_xxx_fireEffect_4E0550, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("FireRingEffect", cptr_nox_xxx_fireRingEffect_4E05B0, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("BlueFireRingEffect", cptr_nox_xxx_blueFREffect_4E05F0, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("FrostEffect", cptr_nullsub_38, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("RecoilEffect", cptr_nox_xxx_recoilEffect_4E0640, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("ConfuseEffect", cptr_nox_xxx_confuseEffect_4E0670, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("LightningEffect", cptr_nox_xxx_lightngEffect_4E06F0, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("DrainManaEffect", cptr_nox_xxx_drainMEffect_4E0740, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("VampirismEffect", cptr_nox_xxx_vampirismEffect_4E07C0, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("PoisonEffect", cptr_nox_xxx_poisonEffect_4E0850, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("PanicEffect", cptr_nullsub_39, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("SympathyEffect", cptr_nox_xxx_sympathyEffect_4E08E0, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("ReadinessEffect", cptr_nullsub_22, server.ModEffectParseInt)
	server.RegisterModifDamageEffect("ProjectileSpeedEffect", cptr_nox_xxx_effectProjectileSpeed_4E09B0, server.ModEffectParseFloat)
	server.RegisterModifDamageEffect("ReplenishmentEffect", cptr_nullsub_36, server.ModEffectParseInt)

	server.RegisterModifDefendEffect("ArmorMultiplierEffect", cptr_sub_4E0370, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("DurabilityMultiplierEffect", cptr_sub_4E0380, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("ResilienceEffect", cptr_nullsub_40, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("InversionEffect", cptr_nox_xxx_inversionEffect_4E03D0, server.ModEffectParseInt)
	server.RegisterModifDefendEffect("GripEffect", cptr_nox_xxx_gripEffect_4E0480, server.ModEffectParseInt)
	server.RegisterModifDefendEffect("BreakingEffect", cptr_nullsub_41, server.ModEffectParseFloat)
	server.RegisterModifDefendEffect("PunctureProneEffect", cptr_nullsub_42, server.ModEffectParseFloat)

	server.RegisterModifUpdateEffect("RegenerationUpdate", cptr_nox_xxx_effectRegeneration_4E01D0, server.ModEffectParseInt)
	server.RegisterModifUpdateEffect("ParasiteUpdate", cptr_nullsub_43, server.ModEffectParseInt)
	server.RegisterModifUpdateEffect("AttractionUpdate", cptr_nullsub_44, server.ModEffectParseInt)
	server.RegisterModifUpdateEffect("ContinualReplenishmentUpdate", cptr_nox_xxx_attribContinualReplen_4E02C0, server.ModEffectParseInt)

	server.RegisterModifEngageEffect("BrillianceEngage", cptr_sub_4DFB50, server.ModEffectParseInt)
	server.RegisterModifEngageEffect("BrillianceDisengage", cptr_sub_4DFB80, server.ModEffectParseInt)
	server.RegisterModifEngageEffect("SpeedEngage", cptr_nox_xxx_effectSpeedEngage_4DFC30, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("SpeedDisengage", cptr_nox_xxx_effectSpeedDisengage_4DFCA0, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("FireProtectEngage", cptr_sub_4DFD10, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("FireProtectDisengage", cptr_nox_xxx_modifFireProtection_4DFD40, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("LightningProtectEngage", cptr_nox_xxx_buff_4DFD80, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("LightningProtectDisengage", cptr_sub_4DFDB0, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("PoisonProtectEngage", cptr_nox_xxx_checkPoisonProtectEnch_4DFDE0, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("PoisonProtectDisengage", cptr_sub_4DFE10, server.ModEffectParseFloat)
	server.RegisterModifEngageEffect("RegenerationEngage", cptr_sub_4E0140, nil)
	server.RegisterModifEngageEffect("RegenerationDisengage", cptr_sub_4E0170, nil)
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
