package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
)

func TestObjectScriptVarPtr(t *testing.T) {
	var vars [4]uint32
	obj := Object{ScriptVars: unsafe.Pointer(&vars[0])}

	*obj.ScriptVarPtr(0) = 0x11223344
	*obj.ScriptVarPtr(2) = 0x55667788
	*obj.ScriptVarPtr(3) = 0xdeadbeef

	if vars[0] != 0x11223344 || vars[1] != 0 || vars[2] != 0x55667788 || vars[3] != 0xdeadbeef {
		t.Fatalf("unexpected vars: %#x", vars)
	}
	if (&Object{}).ScriptVarPtr(0) != nil {
		t.Fatalf("expected nil for nil ScriptVars")
	}
	if (*Object)(nil).ScriptVarPtr(0) != nil {
		t.Fatalf("expected nil for nil object")
	}
}

func TestObjectStrengthRoundTrip(t *testing.T) {
	var pl Player
	ud := PlayerUpdateData{Player: &pl}
	obj := Object{
		ObjClass:   object.ClassPlayer,
		UpdateData: unsafe.Pointer(&ud),
	}

	obj.SetStrength(123)
	if got := obj.Strength(); got != 123 {
		t.Fatalf("Strength() = %d, want 123", got)
	}
	if pl.Info().field2239[0] != 123 || pl.Info().field2239[1] != 0 {
		t.Fatalf("unexpected raw strength bytes: %v", pl.Info().field2239[:2])
	}

	// Non-player object returns default strength 30 and ignores SetStrength.
	nonPl := Object{ObjClass: object.ClassMonster}
	nonPl.SetStrength(50)
	if got := nonPl.Strength(); got != 30 {
		t.Fatalf("non-player Strength() = %d, want 30", got)
	}
}

func TestObjectDoorLock(t *testing.T) {
	var ud DoorUpdateData
	door := Object{
		ObjClass:   object.ClassDoor,
		UpdateData: unsafe.Pointer(&ud),
	}

	if door.IsLocked() {
		t.Fatalf("expected unlocked door initially")
	}
	ud.Lock = 5
	if !door.IsLocked() {
		t.Fatalf("expected locked door when Lock=5")
	}
	ud.Lock = 0
	if door.IsLocked() {
		t.Fatalf("expected unlocked door when Lock=0")
	}
	nonDoor := Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(&ud)}
	ud.Lock = 5
	if nonDoor.IsLocked() {
		t.Fatalf("expected non-door IsLocked() = false")
	}
}

func TestAbilitiesCooldownByNetCode(t *testing.T) {
	u := &Object{NetCode: 42, Extent: 100}
	s := &Server{}
	s.Players.list = []Player{{Active: 1, NetCodeVal: 42, PlayerUnit: u}}
	a := serverAbilities{
		s: s,
		ByUnit: map[*Object]*unitAbilities{
			u: {},
		},
	}
	a.SetCooldown(unsafe.Pointer(u), AbilityBerserk, 17)
	if got := a.GetCooldown(unsafe.Pointer(u), AbilityBerserk); got != 17 {
		t.Fatalf("GetCooldown() = %d, want 17", got)
	}
	if got := a.GetCooldown(unsafe.Pointer(&Object{NetCode: 99, Extent: 42}), AbilityBerserk); got != 0 {
		t.Fatalf("GetCooldown(other) = %d, want 0", got)
	}
}
