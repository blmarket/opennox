package legacy

import (
	"runtime"
	"testing"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestDamageAndDeathDescriptorsUnique(t *testing.T) {
	dmgs := []*server.DamageFunc{
		damageFuncDefault,
		damageFuncSkeleton,
		damageFuncPlayer,
		damageFuncStone,
		damageFuncMechGolem,
		damageFuncFlammable,
		damageFuncBlackPowder,
		damageFuncArmor,
		damageFuncWeapon,
		damageFuncBall,
		damageFuncMonsterGen,
	}
	if len(dmgs) != 11 {
		t.Fatalf("expected 11 damage descriptors, got %d", len(dmgs))
	}
	seenDmgPtr := make(map[*server.DamageFunc]string, len(dmgs))
	seenDmgName := make(map[string]*server.DamageFunc, len(dmgs))
	for _, d := range dmgs {
		if d == nil || d.Name() == "" {
			t.Fatalf("invalid damage descriptor: %v", d)
		}
		if prev, ok := seenDmgPtr[d]; ok {
			t.Fatalf("duplicate damage descriptor %p for %q and %q", d, prev, d.Name())
		}
		if prev, ok := seenDmgName[d.Name()]; ok {
			t.Fatalf("duplicate damage name %q for %p and %p", d.Name(), prev, d)
		}
		seenDmgPtr[d] = d.Name()
		seenDmgName[d.Name()] = d
	}

	if damageSoundFuncDefault == damageSoundFuncPlayer ||
		server.DefaultDamage != damageFuncDefault ||
		server.DefaultDamageSound != damageSoundFuncDefault {
		t.Fatalf("damage defaults/sound identity mismatch")
	}

	deaths := []*server.DeathFunc{
		deathFuncPlayer,
		deathFuncPotion,
		deathFuncImpEgg,
		deathFuncGlyph,
		deathFuncBarrel,
		deathFuncCreateObject,
		deathFuncSpawnObject,
		deathFuncPolyp,
		deathFuncMarker,
		deathFuncWeapon,
		deathFuncArmor,
		deathFuncBoulder,
		deathFuncGameBall,
		deathFuncMonsterGen,
	}
	if len(deaths) != 14 {
		t.Fatalf("expected 14 death descriptors, got %d", len(deaths))
	}
	seenDeathPtr := make(map[*server.DeathFunc]string, len(deaths))
	seenDeathName := make(map[string]*server.DeathFunc, len(deaths))
	for _, d := range deaths {
		if d == nil || d.Name() == "" {
			t.Fatalf("invalid death descriptor: %v", d)
		}
		if prev, ok := seenDeathPtr[d]; ok {
			t.Fatalf("duplicate death descriptor %p for %q and %q", d, prev, d.Name())
		}
		if prev, ok := seenDeathName[d.Name()]; ok {
			t.Fatalf("duplicate death name %q for %p and %p", d.Name(), prev, d)
		}
		seenDeathPtr[d] = d.Name()
		seenDeathName[d.Name()] = d
	}
}

func TestDamageSoundAndDeathGCSafety(t *testing.T) {
	oldSnd := Nox_xxx_soundPlayerDamageSound_5328B0
	defer func() { Nox_xxx_soundPlayerDamageSound_5328B0 = oldSnd }()

	var sndCalls int
	Nox_xxx_soundPlayerDamageSound_5328B0 = func(a, b *server.Object) int {
		sndCalls++
		return 7
	}

	cls := alloc.NewClassT("test_gc_dmg_obj", server.Object{}, 4)
	defer cls.Free()
	obj := cls.NewObject()
	obj.Damage = damageFuncBall
	obj.DamageSound = damageSoundFuncPlayer
	obj.Death = deathFuncMarker

	runtime.GC()
	runtime.GC()

	if obj.Damage != damageFuncBall || obj.DamageSound != damageSoundFuncPlayer || obj.Death != deathFuncMarker {
		t.Fatalf("descriptors changed after GC")
	}
	if got := obj.CallDamage(nil, nil, 10, object.DamageImpact); got {
		t.Fatalf("BallDamage returned true, want false")
	}
	if got := obj.CallDamageSound(nil); got != 7 || sndCalls != 1 {
		t.Fatalf("CallDamageSound = (%d, calls=%d), want (7, 1)", got, sndCalls)
	}
}
