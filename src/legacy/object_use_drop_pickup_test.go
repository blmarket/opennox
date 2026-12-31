package legacy

import (
	"runtime"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestUseDropPickupDescriptorsUnique(t *testing.T) {
	uses := []*server.UseFunc{
		useFuncConsume,
		useFuncConsumeConfuse,
		useFuncCast,
		useFuncEnchant,
		useFuncMushroom,
		useFuncPotion,
		useFuncFireWand,
		useFuncRead,
		useFuncWarpRead,
		useFuncWand,
		useFuncWandCast,
		useFuncSpellReward,
		useFuncAbilityReward,
		useFuncFieldGuide,
	}
	if len(uses) != 14 {
		t.Fatalf("expected 14 use descriptors, got %d", len(uses))
	}
	seenUsePtr := make(map[*server.UseFunc]string, len(uses))
	seenUseName := make(map[string]*server.UseFunc, len(uses))
	for _, d := range uses {
		if d == nil || d.Name() == "" {
			t.Fatalf("invalid use descriptor: %v", d)
		}
		if prev, ok := seenUsePtr[d]; ok {
			t.Fatalf("duplicate use descriptor pointer %p for %q and %q", d, prev, d.Name())
		}
		if prev, ok := seenUseName[d.Name()]; ok {
			t.Fatalf("duplicate use descriptor name %q for %p and %p", d.Name(), prev, d)
		}
		seenUsePtr[d] = d.Name()
		seenUseName[d.Name()] = d
	}

	drops := []*server.DropFunc{
		dropFuncDefault,
		dropFuncArmor,
		dropFuncWeapon,
		dropFuncTreasure,
		dropFuncGlyph,
		dropFuncPotion,
		dropFuncTrap,
		dropFuncFood,
		dropFuncCrown,
		dropFuncAudEvent,
		dropFuncAnkhTradable,
	}
	if len(drops) != 11 {
		t.Fatalf("expected 11 drop descriptors, got %d", len(drops))
	}
	seenDropPtr := make(map[*server.DropFunc]string, len(drops))
	seenDropName := make(map[string]*server.DropFunc, len(drops))
	for _, d := range drops {
		if d == nil || d.Name() == "" {
			t.Fatalf("invalid drop descriptor: %v", d)
		}
		if prev, ok := seenDropPtr[d]; ok {
			t.Fatalf("duplicate drop descriptor pointer %p for %q and %q", d, prev, d.Name())
		}
		if prev, ok := seenDropName[d.Name()]; ok {
			t.Fatalf("duplicate drop descriptor name %q for %p and %p", d.Name(), prev, d)
		}
		seenDropPtr[d] = d.Name()
		seenDropName[d.Name()] = d
	}

	pickups := []*server.PickupFunc{
		pickupFuncDefault,
		pickupFuncFood,
		pickupFuncUse,
		pickupFuncArmor,
		pickupFuncWeapon,
		pickupFuncOblivion,
		pickupFuncTreasure,
		pickupFuncTrap,
		pickupFuncPotion,
		pickupFuncGold,
		pickupFuncAmmo,
		pickupFuncSpellBook,
		pickupFuncAbilityBook,
		pickupFuncCrown,
		pickupFuncAudEvent,
		pickupFuncAnkhTradable,
	}
	if len(pickups) != 16 {
		t.Fatalf("expected 16 pickup descriptors, got %d", len(pickups))
	}
	seenPickupPtr := make(map[*server.PickupFunc]string, len(pickups))
	seenPickupName := make(map[string]*server.PickupFunc, len(pickups))
	for _, d := range pickups {
		if d == nil || d.Name() == "" {
			t.Fatalf("invalid pickup descriptor: %v", d)
		}
		if prev, ok := seenPickupPtr[d]; ok {
			t.Fatalf("duplicate pickup descriptor pointer %p for %q and %q", d, prev, d.Name())
		}
		if prev, ok := seenPickupName[d.Name()]; ok {
			t.Fatalf("duplicate pickup descriptor name %q for %p and %p", d.Name(), prev, d)
		}
		seenPickupPtr[d] = d.Name()
		seenPickupName[d.Name()] = d
	}

	if Get_nox_xxx_usePotion_53EF70() != useFuncPotion ||
		Get_nox_xxx_useSpellReward_53F9E0() != useFuncSpellReward ||
		Get_nox_xxx_useAbilityReward_53FAE0() != useFuncAbilityReward ||
		Get_nox_xxx_useEnchant_53ED60() != useFuncEnchant ||
		Get_nox_xxx_useCast_53ED90() != useFuncCast ||
		Get_sub_53F930() != useFuncFieldGuide ||
		Get_nox_objectDropAudEvent_4EE2F0() != dropFuncAudEvent {
		t.Fatalf("getter identity mismatch")
	}
}

func TestUseDropPickupLateBoundAndGCSafety(t *testing.T) {
	oldUse := Nox_xxx_usePotion_53EF70
	oldDrop := Nox_objectDropAudEvent_4EE2F0
	oldPickup := Nox_objectPickupAudEvent_4F3D50
	defer func() {
		Nox_xxx_usePotion_53EF70 = oldUse
		Nox_objectDropAudEvent_4EE2F0 = oldDrop
		Nox_objectPickupAudEvent_4F3D50 = oldPickup
	}()

	var useCalls, dropCalls, pickupCalls int
	var gotPos types.Pointf
	var gotA3, gotA4 int

	Nox_xxx_usePotion_53EF70 = func(a, b *server.Object) bool {
		useCalls++
		return a != nil && b != nil
	}
	Nox_objectDropAudEvent_4EE2F0 = func(a, b *server.Object, pos types.Pointf) bool {
		dropCalls++
		gotPos = pos
		return a != nil && b != nil
	}
	Nox_objectPickupAudEvent_4F3D50 = func(who, it *server.Object, a3, a4 int) bool {
		pickupCalls++
		gotA3, gotA4 = a3, a4
		return who != nil && it != nil
	}

	cls := alloc.NewClassT("test_gc_udp_obj", server.Object{}, 4)
	defer cls.Free()
	who := cls.NewObject()
	item := cls.NewObject()
	item.Use = useFuncPotion
	item.Drop = dropFuncAudEvent
	item.Pickup = pickupFuncAudEvent

	runtime.GC()
	runtime.GC()

	if item.Use != useFuncPotion || item.Drop != dropFuncAudEvent || item.Pickup != pickupFuncAudEvent {
		t.Fatalf("descriptors changed after GC")
	}
	if !item.CallUse(who) || useCalls != 1 {
		t.Fatalf("CallUse after GC failed: calls=%d", useCalls)
	}
	wantPos := types.Ptf(42, 84)
	if !who.CallDrop(item, wantPos) || dropCalls != 1 || gotPos != wantPos {
		t.Fatalf("CallDrop after GC failed: calls=%d pos=%v", dropCalls, gotPos)
	}
	if !item.CallPickup(who, 3, 5) || pickupCalls != 1 || gotA3 != 3 || gotA4 != 5 {
		t.Fatalf("CallPickup after GC failed: calls=%d a3=%d a4=%d", pickupCalls, gotA3, gotA4)
	}
}

func benchUseCallback(a, b *server.Object) bool {
	b.Field34++
	return true
}

var benchNewUseDesc = server.NewUse("bench_use_callback", benchUseCallback)

func BenchmarkObjectUseDispatch(b *testing.B) {
	b.Run("typed_descriptor", func(b *testing.B) {
		var who, item server.Object
		item.Use = benchNewUseDesc
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = item.CallUse(&who)
		}
	})
}
