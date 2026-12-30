package legacy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestDurSpellFuncptrDescriptors(t *testing.T) {
	var sp server.DurSpell
	if got := unsafe.Sizeof(sp); got != 120 {
		t.Fatalf("DurSpell size = %d, want 120", got)
	}
	if got := unsafe.Offsetof(sp.Create); got != 92 {
		t.Fatalf("DurSpell.Create offset = %d, want 92", got)
	}
	if got := unsafe.Offsetof(sp.Update); got != 96 {
		t.Fatalf("DurSpell.Update offset = %d, want 96", got)
	}
	if got := unsafe.Offsetof(sp.Destroy); got != 100 {
		t.Fatalf("DurSpell.Destroy offset = %d, want 100", got)
	}

	funcs := []*server.DurSpellFunc{
		Get_nox_xxx_spellBlink2_530310(),
		Get_nox_xxx_spellBlink1_530380(),
		Get_sub_52F460(),
		Get_nox_xxx_charmCreature1_5011F0(),
		Get_nox_xxx_charmCreatureFinish_5013E0(),
		Get_nox_xxx_spellTurnUndeadCreate_531310(),
		Get_nox_xxx_spellTurnUndeadUpdate_531410(),
		Get_nox_xxx_spellDrainMana_52E210(),
		Get_nox_xxx_spellEnergyBoltStop_52E820(),
		Get_nox_xxx_spellEnergyBoltTick_52E850(),
		Get_nox_xxx_firewalkTick_52ED40(),
		Get_sub_52EF30(),
		Get_sub_52EFD0(),
		Get_sub_52F220(),
		Get_sub_52F2E0(),
		Get_nox_xxx_onStartLightning_52F820(),
		Get_nox_xxx_onFrameLightning_52F8A0(),
		Get_nox_xxx_castShield1_52F5A0(),
		Get_sub_52F650(),
		Get_nox_xxx_spellCreateMoonglow_531A00(),
		Get_nox_xxx_manaBomb_530F90(),
		Get_nox_xxx_manaBombBoom_5310C0(),
		Get_nox_xxx_plasmaSmth_531580(),
		Get_nox_xxx_plasmaShot_531600(),
		Get_sub_531490(),
		Get_sub_5314F0(),
		Get_nox_xxx_summonStart_500DA0(),
		Get_nox_xxx_summonFinish_5010D0(),
		Get_sub_530CA0(),
		Get_sub_530D30(),
		Get_nox_xxx_spellTagCreature_530160(),
		Get_sub_530250(),
		Get_sub_5305D0(),
		Get_sub_530650(),
		Get_nox_xxx_castTele_530820(),
		Get_sub_530880(),
		Get_sub_530A30_spell_execdur(),
		Get_nox_xxx_castTTT_530B70(),
		Get_nox_xxx_spellWallCreate_4FFA90(),
		Get_nox_xxx_spellWallUpdate_500070(),
	}
	destroys := []*server.DurSpellDestroyFunc{
		Get_nox_xxx_charmCreature2_501690(),
		Get_nox_xxx_spellTurnUndeadDelete_531420(),
		Get_nullsub_29(),
		Get_sub_52F1D0(),
		Get_sub_530100(),
		Get_sub_52F670(),
		Get_sub_531AF0(),
		Get_sub_531290(),
		Get_sub_5319E0(),
		Get_sub_531560(),
		Get_nox_xxx_summonCancel_5011C0(),
		Get_sub_530270(),
		Get_nox_xxx_spellWallDestroy_500080(),
	}

	seen := make(map[unsafe.Pointer]string)
	for _, d := range funcs {
		p := unsafe.Pointer(d)
		if p == nil {
			t.Fatal("nil DurSpellFunc descriptor")
		}
		if prev, ok := seen[p]; ok {
			t.Fatalf("duplicate descriptor address %p for %s and %s", p, prev, d.Name())
		}
		seen[p] = d.Name()
	}
	for _, d := range destroys {
		p := unsafe.Pointer(d)
		if p == nil {
			t.Fatal("nil DurSpellDestroyFunc descriptor")
		}
		if prev, ok := seen[p]; ok {
			t.Fatalf("duplicate descriptor address %p for %s and %s", p, prev, d.Name())
		}
		seen[p] = d.Name()
	}
	if len(seen) != 53 {
		t.Fatalf("expected 53 unique dur spell descriptors, got %d", len(seen))
	}

	sp.Create = Get_nox_xxx_spellWallCreate_4FFA90()
	sp.Update = Get_nox_xxx_spellWallUpdate_500070()
	sp.Destroy = Get_nox_xxx_spellWallDestroy_500080()
	runtime.GC()
	if sp.Create != durSpellFuncWallCreate || sp.Update != durSpellFuncWallUpdate || sp.Destroy != durSpellDestroyWallDestroy {
		t.Fatal("DurSpell descriptor identity lost across GC")
	}
}
