package legacy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestModifierEffFuncptrDescriptors(t *testing.T) {
	if got := unsafe.Sizeof(server.ModifierEff{}); got != 144 {
		t.Fatalf("ModifierEff size = %d, want 144", got)
	}

	damageDescs := []*server.ModifDamageFunc{
		modifDamageFuncDamageMultiplier,
		modifDamageFuncStun,
		modifDamageFuncFire,
		modifDamageFuncFireRing,
		modifDamageFuncBlueFireRing,
		modifDamageFuncFrost,
		modifDamageFuncRecoil,
		modifDamageFuncConfuse,
		modifDamageFuncLightning,
		modifDamageFuncDrainMana,
		modifDamageFuncVampirism,
		modifDamageFuncPoison,
		modifDamageFuncPanic,
		modifDamageFuncSympathy,
		modifDamageFuncReadiness,
		modifDamageFuncProjectileSpeed,
		modifDamageFuncReplenishment,
	}
	defendDescs := []*server.ModifDefendFunc{
		modifDefendFuncArmorMultiplier,
		modifDefendFuncDurabilityMultiplier,
		modifDefendFuncResilience,
		modifDefendFuncInversion,
		modifDefendFuncGrip,
		modifDefendFuncBreaking,
		modifDefendFuncPunctureProne,
	}
	updateDescs := []*server.ModifUpdateFunc{
		modifUpdateFuncRegeneration,
		modifUpdateFuncParasite,
		modifUpdateFuncAttraction,
		modifUpdateFuncContinualReplen,
	}
	engageDescs := []*server.ModifEngageFunc{
		modifEngageFuncBrilliance,
		modifEngageFuncBrillianceDis,
		modifEngageFuncSpeed,
		modifEngageFuncSpeedDis,
		modifEngageFuncFireProtect,
		modifEngageFuncFireProtectDis,
		modifEngageFuncLightningProtect,
		modifEngageFuncLightningProtectDis,
		modifEngageFuncPoisonProtect,
		modifEngageFuncPoisonProtectDis,
		modifEngageFuncRegeneration,
		modifEngageFuncRegenerationDis,
	}

	seen := make(map[unsafe.Pointer]string)
	check := func(p unsafe.Pointer, name string) {
		if p == nil {
			t.Fatalf("nil descriptor for %s", name)
		}
		if prev, ok := seen[p]; ok {
			t.Fatalf("duplicate descriptor address %p for %s and %s", p, prev, name)
		}
		seen[p] = name
	}
	for _, d := range damageDescs {
		check(unsafe.Pointer(d), d.Name())
	}
	for _, d := range defendDescs {
		check(unsafe.Pointer(d), d.Name())
	}
	for _, d := range updateDescs {
		check(unsafe.Pointer(d), d.Name())
	}
	for _, d := range engageDescs {
		check(unsafe.Pointer(d), d.Name())
	}
	if len(seen) != 40 {
		t.Fatalf("expected 40 unique modifier descriptors, got %d", len(seen))
	}

	var eff server.ModifierEff
	eff.Attack40.Fnc = modifDamageFuncReadiness
	eff.Defend76.Fnc = modifDefendFuncResilience
	eff.Update100.Fnc = modifUpdateFuncParasite
	eff.Engage112 = modifEngageFuncBrilliance
	eff.Disengage116 = modifEngageFuncBrillianceDis

	runtime.GC()

	if eff.Attack40.Fnc != modifDamageFuncReadiness || eff.Defend76.Fnc != modifDefendFuncResilience ||
		eff.Update100.Fnc != modifUpdateFuncParasite || eff.Engage112 != modifEngageFuncBrilliance ||
		eff.Disengage116 != modifEngageFuncBrillianceDis {
		t.Fatal("ModifierEff descriptor identity lost across GC")
	}
}
