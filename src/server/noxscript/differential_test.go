package noxscript

import (
	"fmt"
	"image"
	"testing"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"
	ns4 "github.com/opennox/noxscript/ns/v4"
	"github.com/opennox/noxscript/ns/v4/class"
	"github.com/opennox/noxscript/ns/v4/enchant"
	"github.com/opennox/noxscript/ns/v4/subclass"
)

func TestDifferentialRegistryAndDispatch(t *testing.T) {
	const testOp asm.Builtin = 0x7fff
	const missingOp asm.Builtin = 0x7ffe

	t.Cleanup(func() {
		delete(builtins, testOp)
	})

	vm, _, _ := newFakeVM(t)

	// Unregistered opcode returns (0, false).
	if ret, ok := CallBuiltin(vm, missingOp); ok || ret != 0 {
		t.Fatalf("CallBuiltin(missing) = (%d, %v), want (0, false)", ret, ok)
	}

	// Register custom builtin and dispatch it.
	Register(testOp, func(s VM) int {
		v := s.PopI32()
		s.PushI32(v * 3)
		return 7
	})
	vm.PushI32(14)
	if ret, ok := CallBuiltin(vm, testOp); !ok || ret != 7 {
		t.Fatalf("CallBuiltin(testOp) = (%d, %v), want (7, true)", ret, ok)
	}
	if got := vm.PopI32(); got != 42 {
		t.Fatalf("custom builtin pushed %d, want 42", got)
	}
	vm.requireEmpty()

	// Re-registering an existing opcode must panic.
	var panicked any
	func() {
		defer func() { panicked = recover() }()
		Register(testOp, func(VM) int { return 0 })
	}()
	if panicked != "already registered" {
		t.Fatalf("duplicate Register panic = %v, want %q", panicked, "already registered")
	}
}

func TestDifferentialAudioBuiltins(t *testing.T) {
	vm, _, log := newFakeVM(t)
	wp := &fakeWaypoint{id: 11, log: log}

	// AudioEvent with non-nil waypoint.
	vm.PushString("FireballCast")
	vm.PushWaypointNS(wp)
	vm.callZero(asm.BuiltinAudioEvent)
	vm.requireEmpty()
	log.require(t, "AudioEvent(FireballCast,wp#11)")

	// AudioEvent with nil waypoint does not emit audio event.
	vm.PushString("FireballCast")
	vm.PushWaypointNS(nil)
	vm.callZero(asm.BuiltinAudioEvent)
	vm.requireEmpty()
	log.require(t)

	// Music pops volume (a2) then track (a1), calls Music(a1, a2).
	vm.PushU32(5)
	vm.PushU32(80)
	vm.callZero(asm.BuiltinMusic)
	vm.requireEmpty()
	log.require(t, "Music(5,80)")

	vm.callZero(asm.BuiltinMusicPushEvent)
	vm.callZero(asm.BuiltinMusicPopEvent)
	vm.callZero(asm.BuiltinMusicEvent)
	vm.requireEmpty()
	log.require(t, "MusicPushEvent()", "MusicPopEvent()", "MusicEvent()")
}

func TestDifferentialScriptBuiltins(t *testing.T) {
	vm, fns, log := newFakeVM(t)
	fns.randInt = 17
	fns.randFloat = 3.25
	fns.charData = map[int]int{4: 99}
	obj := newFakeObj(21, log)
	obj.score = 10

	// StopScript returns 1.
	if ret := vm.call(asm.BuiltinStopScript); ret != 1 {
		t.Fatalf("BuiltinStopScript returned %d, want 1", ret)
	}
	vm.requireEmpty()

	// IntToString.
	for _, tc := range []struct {
		in   int32
		want string
	}{{-42, "-42"}, {0, "0"}, {12345, "12345"}} {
		vm.PushI32(tc.in)
		vm.callZero(asm.BuiltinIntToString)
		if got := vm.PopString(); got != tc.want {
			t.Fatalf("IntToString(%d) = %q, want %q", tc.in, got, tc.want)
		}
		vm.requireEmpty()
	}

	// FloatToString.
	for _, tc := range []struct {
		in   float32
		want string
	}{{3.5, "3.5"}, {-0.25, "-0.25"}, {0, "0"}} {
		vm.PushF32(tc.in)
		vm.callZero(asm.BuiltinFloatToString)
		if got := vm.PopString(); got != tc.want {
			t.Fatalf("FloatToString(%v) = %q, want %q", tc.in, got, tc.want)
		}
		vm.requireEmpty()
	}

	// Random (int) & RandomFloat.
	vm.PushU32(10)
	vm.PushU32(20)
	vm.callZero(asm.BuiltinRandom)
	if got := vm.PopI32(); got != 17 {
		t.Fatalf("Random = %d, want 17", got)
	}
	vm.requireEmpty()
	log.require(t, "Random(10,20)")

	vm.PushF32(1.5)
	vm.PushF32(4.5)
	vm.callZero(asm.BuiltinRandomFloat)
	if got := vm.PopF32(); got != 3.25 {
		t.Fatalf("RandomFloat = %v, want 3.25", got)
	}
	vm.requireEmpty()
	log.require(t, "RandomFloat(1.50,4.50)")

	// Distance (3-4-5 triangle).
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.PushPointf(types.Pointf{X: 4, Y: 6})
	vm.callZero(asm.BuiltinDistance)
	if got := vm.PopF32(); got != 5 {
		t.Fatalf("Distance = %v, want 5", got)
	}
	vm.requireEmpty()

	// EndGame, ImmediateBlind, Blind, UnBlind, WideScreen, AutoSave, DeathScreen, StartupScreen.
	vm.PushI32(2)
	vm.callZero(asm.BuiltinEndGame)
	vm.callZero(asm.BuiltinImmediateBlind)
	vm.callZero(asm.BuiltinBlind)
	vm.callZero(asm.BuiltinUnBlind)
	vm.PushBool(true)
	vm.callZero(asm.BuiltinWideScreen)
	vm.PushBool(false)
	vm.callZero(asm.BuiltinWideScreen)
	vm.callZero(asm.BuiltinAutoSave)
	vm.PushU32(3)
	vm.callZero(asm.BuiltinDeathScreen)
	vm.PushU32(4)
	vm.callZero(asm.BuiltinStartupScreen)
	vm.requireEmpty()
	log.require(t,
		"EndGame(2)",
		"ImmediateBlind()",
		"Blind()",
		"UnBlind()",
		"WideScreen(true)",
		"WideScreen(false)",
		"AutoSave()",
		"DeathScreen(3)",
		"StartupScreen(4)",
	)

	// ChangeScore / GetScore (nil & non-nil).
	vm.PushObjectNS(nil)
	vm.PushU32(5)
	vm.callZero(asm.BuiltinChangeScore)
	vm.requireEmpty()
	log.require(t)

	vm.PushObjectNS(obj)
	vm.PushU32(5)
	vm.callZero(asm.BuiltinChangeScore)
	vm.requireEmpty()
	log.require(t, "obj#21.ChangeScore(5)")

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetScore)
	if got := vm.PopU32(); got != 0 {
		t.Fatalf("GetScore(nil) = %d, want 0", got)
	}
	vm.requireEmpty()

	vm.PushObjectNS(obj)
	vm.callZero(asm.BuiltinGetScore)
	if got := vm.PopI32(); got != 15 {
		t.Fatalf("GetScore(obj) = %d, want 15", got)
	}
	vm.requireEmpty()

	// Print, PrintToAll, JournalEntry, GetCharacterData.
	vm.PushString("hello.str")
	vm.callZero(asm.BuiltinPrint)
	vm.PushString("all.str")
	vm.callZero(asm.BuiltinPrintToAll)
	vm.PushObjectNS(obj)
	vm.PushString("quest.entry")
	vm.PushI32(2)
	vm.callZero(asm.BuiltinJournalEntry)
	vm.PushI32(4)
	vm.callZero(asm.BuiltinGetCharacterData)
	if got := vm.PopI32(); got != 99 {
		t.Fatalf("GetCharacterData(4) = %d, want 99", got)
	}
	vm.requireEmpty()
	log.require(t,
		"Print(hello.str)",
		"PrintToAll(all.str)",
		"JournalEntry(21,quest.entry,2)",
		"GetCharacterData(4)",
	)
}

func TestDifferentialSpellBuiltins(t *testing.T) {
	vm, _, log := newFakeVM(t)
	vm.dposf = types.Pointf{X: 10, Y: -5}
	o1 := newFakeObj(1, log)
	o2 := newFakeObj(2, log)

	// Effect applies DPosf to both positions.
	vm.PushString("SPARK_EXPLOSION")
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.callZero(asm.BuiltinEffect)
	vm.requireEmpty()
	log.require(t, "Effect(SPARK_EXPLOSION,pt(11.00,-3.00),pt(13.00,-1.00))")

	// Enchant / HasEnchant / EnchantOff (nil & non-nil).
	vm.PushObjectNS(nil)
	vm.PushString("ENCHANT_HASTED")
	vm.PushF32(2.5)
	vm.callZero(asm.BuiltinEnchant)
	vm.PushObjectNS(nil)
	vm.PushString("ENCHANT_HASTED")
	vm.callZero(asm.BuiltinHasEnchant)
	if vm.PopBool() {
		t.Fatal("HasEnchant(nil) = true, want false")
	}
	vm.PushObjectNS(nil)
	vm.PushString("ENCHANT_HASTED")
	vm.callZero(asm.BuiltinEnchantOff)
	vm.requireEmpty()
	log.require(t)

	vm.PushObjectNS(o1)
	vm.PushString("ENCHANT_HASTED")
	vm.PushF32(2.5)
	vm.callZero(asm.BuiltinEnchant)
	vm.PushObjectNS(o1)
	vm.PushString("ENCHANT_HASTED")
	vm.callZero(asm.BuiltinHasEnchant)
	if !vm.PopBool() {
		t.Fatal("HasEnchant after Enchant = false, want true")
	}
	vm.PushObjectNS(o1)
	vm.PushString("ENCHANT_HASTED")
	vm.callZero(asm.BuiltinEnchantOff)
	vm.PushObjectNS(o1)
	vm.PushString("ENCHANT_HASTED")
	vm.callZero(asm.BuiltinHasEnchant)
	if vm.PopBool() {
		t.Fatal("HasEnchant after EnchantOff = true, want false")
	}
	vm.requireEmpty()
	log.require(t,
		"obj#1.Enchant(ENCHANT_HASTED,2.5s)",
		"obj#1.HasEnchant(ENCHANT_HASTED)",
		"obj#1.EnchantOff(ENCHANT_HASTED)",
		"obj#1.HasEnchant(ENCHANT_HASTED)",
	)
	if o1.enchants[enchant.HASTED] {
		t.Fatal("enchant map should not retain HASTED")
	}

	// CastSpellObjectObject (all nil/non-nil combinations).
	vm.PushString("SPELL_FIREBALL")
	vm.PushObjectNS(o1)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinCastSpellObjectObject)
	vm.PushString("SPELL_FIREBALL")
	vm.PushObjectNS(nil)
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinCastSpellObjectObject)
	vm.requireEmpty()
	log.require(t,
		"CastSpell(SPELL_FIREBALL,obj#1,obj#2)",
		"CastSpell(SPELL_FIREBALL,<nil>,<nil>)",
	)

	// CastSpellObjectLocation (non-nil & nil caster).
	vm.PushString("SPELL_BLINK")
	vm.PushObjectNS(o1)
	vm.PushPointf(types.Pointf{X: 7, Y: 8})
	vm.callZero(asm.BuiltinCastSpellObjectLocation)
	vm.PushString("SPELL_BLINK")
	vm.PushObjectNS(nil)
	vm.PushPointf(types.Pointf{X: 7, Y: 8})
	vm.callZero(asm.BuiltinCastSpellObjectLocation)
	vm.requireEmpty()
	log.require(t,
		"CastSpell(SPELL_BLINK,obj#1,pt(7.00,8.00))",
		"CastSpell(SPELL_BLINK,<nil>,pt(7.00,8.00))",
	)

	// CastSpellLocationObject (non-nil & nil target).
	vm.PushString("SPELL_LIGHTNING")
	vm.PushPointf(types.Pointf{X: 5, Y: 6})
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinCastSpellLocationObject)
	vm.PushString("SPELL_LIGHTNING")
	vm.PushPointf(types.Pointf{X: 5, Y: 6})
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinCastSpellLocationObject)
	vm.requireEmpty()
	log.require(t,
		"CastSpell(SPELL_LIGHTNING,pt(5.00,6.00),obj#2)",
		"CastSpell(SPELL_LIGHTNING,pt(5.00,6.00),<nil>)",
	)

	// CastSpellLocationLocation.
	vm.PushString("SPELL_METEOR")
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.callZero(asm.BuiltinCastSpellLocationLocation)
	vm.requireEmpty()
	log.require(t, "CastSpell(SPELL_METEOR,pt(1.00,2.00),pt(3.00,4.00))")

	// AwardSpell (nil & non-nil).
	vm.PushObjectNS(nil)
	vm.PushString("SPELL_SHIELD")
	vm.callZero(asm.BuiltinAwardSpell)
	if vm.PopBool() {
		t.Fatal("AwardSpell(nil) = true, want false")
	}
	o1.awardSpellOK = true
	vm.PushObjectNS(o1)
	vm.PushString("SPELL_SHIELD")
	vm.callZero(asm.BuiltinAwardSpell)
	if !vm.PopBool() {
		t.Fatal("AwardSpell(o1) = false, want true")
	}
	vm.requireEmpty()
	log.require(t, "obj#1.AwardSpell(SPELL_SHIELD)")

	// TrapSpells (nil & non-nil).
	vm.PushObjectNS(nil)
	vm.PushString("S1")
	vm.PushString("S2")
	vm.PushString("S3")
	vm.callZero(asm.BuiltinTrapSpells)
	vm.PushObjectNS(o1)
	vm.PushString("S1")
	vm.PushString("S2")
	vm.PushString("S3")
	vm.callZero(asm.BuiltinTrapSpells)
	vm.requireEmpty()
	log.require(t, "obj#1.TrapSpells([S1 S2 S3])")
}

func TestDifferentialUnknownBuiltins(t *testing.T) {
	vm, fns, log := newFakeVM(t)
	fns.unused5e = 77

	vm.PushI32(1)
	vm.callZero(asm.BuiltinUnused1f)
	vm.PushI32(2)
	vm.callZero(asm.BuiltinUnused20)
	vm.callZero(asm.BuiltinUnused50)

	for _, tc := range []struct {
		op asm.Builtin
		a1 int32
		a2 int32
	}{
		{asm.BuiltinUnused58, 10, 20},
		{asm.BuiltinUnused59, 11, 21},
		{asm.BuiltinUnused5a, 12, 22},
		{asm.BuiltinUnused5b, 13, 23},
		{asm.BuiltinUnused5c, 14, 24},
		{asm.BuiltinUnused5d, 15, 25},
		{asm.BuiltinUnused74, 16, 26},
	} {
		vm.PushI32(tc.a1)
		vm.PushI32(tc.a2)
		vm.callZero(tc.op)
	}

	vm.PushString("probe")
	vm.callZero(asm.BuiltinUnused5e)
	if got := vm.PopI32(); got != 77 {
		t.Fatalf("Unused5e = %d, want 77", got)
	}
	vm.callZero(asm.BuiltinUnknownc4)
	vm.requireEmpty()

	log.require(t,
		"Unused1f(1)",
		"Unused20(2)",
		"Unused50()",
		"Unused58(10,20)",
		"Unused59(11,21)",
		"Unused5a(12,22)",
		"Unused5b(13,23)",
		"Unused5c(14,24)",
		"Unused5d(15,25)",
		"Unused74(16,26)",
		"Unused5e(probe)",
		"Unknownc4()",
	)
}

func TestDifferentialWallBuiltins(t *testing.T) {
	vm, fns, log := newFakeVM(t)
	w := &fakeWall{id: 33, log: log}
	wg := &fakeWallGroup{id: 44, log: log}
	fns.walls[image.Pt(5, 7)] = w
	fns.walls[image.Pt(7, 8)] = w
	fns.wallGroups["gates:suf"] = wg

	// Verify gridUnpack bit layout.
	if got := gridUnpack((5 << 16) | 7); got != image.Pt(5, 7) {
		t.Fatalf("gridUnpack = %v, want (5,7)", got)
	}

	// NoWallSound.
	vm.PushBool(true)
	vm.callZero(asm.BuiltinNoWallSound)
	vm.requireEmpty()
	log.require(t, "NoWallSound(true)")

	// GetWall without DPos.
	vm.PushPoint(image.Pt(5, 7))
	vm.callZero(asm.BuiltinWall)
	if got := vm.PopHandleNS(); got != w {
		t.Fatalf("BuiltinWall = %v, want %v", got, w)
	}
	vm.requireEmpty()
	log.require(t, "Wall(5,7)")

	// GetWall with non-zero DPos applies GridStep shift.
	vm.dpos = image.Pt(2*common.GridStep, 1*common.GridStep)
	vm.PushPoint(image.Pt(5, 7))
	vm.callZero(asm.BuiltinWall)
	if got := vm.PopHandleNS(); got != w {
		t.Fatalf("BuiltinWall(dpos) = %v, want %v", got, w)
	}
	vm.requireEmpty()
	log.require(t, "Wall(7,8)")

	// WallGroup appends NameSuff.
	vm.nameSuff = ":suf"
	vm.PushString("gates")
	vm.callZero(asm.BuiltinWallGroup)
	if got := vm.PopHandleNS(); got != wg {
		t.Fatalf("BuiltinWallGroup = %v, want %v", got, wg)
	}
	vm.requireEmpty()
	log.require(t, "WallGroup(gates:suf)")

	// WallOpen / WallClose / WallToggle / WallBreak: nil (missing coords) & non-nil.
	packedHit := int32((5 << 16) | 7)
	packedMiss := int32((9 << 16) | 9)
	for _, op := range []asm.Builtin{
		asm.BuiltinWallOpen,
		asm.BuiltinWallClose,
		asm.BuiltinWallToggle,
		asm.BuiltinWallBreak,
	} {
		vm.PushI32(packedMiss)
		vm.callZero(op)
		vm.PushI32(packedHit)
		vm.callZero(op)
	}
	vm.requireEmpty()
	log.require(t,
		"Wall(9,9)",
		"Wall(5,7)", "wall#33.Enable(false)",
		"Wall(9,9)",
		"Wall(5,7)", "wall#33.Enable(true)",
		"Wall(9,9)",
		"Wall(5,7)", "wall#33.Toggle()",
		"Wall(9,9)",
		"Wall(5,7)", "wall#33.Destroy()",
	)

	// WallGroupOpen / Close / Toggle / Break: nil & non-nil.
	for _, op := range []asm.Builtin{
		asm.BuiltinWallGroupOpen,
		asm.BuiltinWallGroupClose,
		asm.BuiltinWallGroupToggle,
		asm.BuiltinWallGroupBreak,
	} {
		vm.PushWallGroupNS(nil)
		vm.callZero(op)
		vm.PushWallGroupNS(wg)
		vm.callZero(op)
	}
	vm.requireEmpty()
	log.require(t,
		"wg#44.Enable(false)",
		"wg#44.Enable(true)",
		"wg#44.Toggle()",
		"wg#44.Destroy()",
	)
}

func TestDifferentialWaypointBuiltins(t *testing.T) {
	vm, fns, log := newFakeVM(t)
	vm.nameSuff = "_map1"
	vm.dposf = types.Pointf{X: 100, Y: 200}

	wp := &fakeWaypoint{id: 51, log: log, pos: types.Pointf{X: 12.5, Y: 34.5}, enabled: true}
	wpg := &fakeWaypointGroup{id: 52, log: log}
	fns.waypoints["start_map1"] = wp
	fns.wpGroups["patrol_map1"] = wpg

	// Waypoint & WaypointGroup lookups apply NameSuff.
	vm.PushString("start")
	vm.callZero(asm.BuiltinWaypoint)
	if got := vm.PopHandleNS(); got != wp {
		t.Fatalf("BuiltinWaypoint = %v, want %v", got, wp)
	}
	vm.PushString("patrol")
	vm.callZero(asm.BuiltinWaypointGroup)
	if got := vm.PopHandleNS(); got != wpg {
		t.Fatalf("BuiltinWaypointGroup = %v, want %v", got, wpg)
	}
	vm.requireEmpty()
	log.require(t, "Waypoint(start_map1)", "WaypointGroup(patrol_map1)")

	// GetWaypointX / GetWaypointY / IsWaypointOn: nil & non-nil.
	vm.PushWaypointNS(nil)
	vm.callZero(asm.BuiltinGetWaypointX)
	if got := vm.PopF32(); got != 0 {
		t.Fatalf("GetWaypointX(nil) = %v, want 0", got)
	}
	vm.PushWaypointNS(wp)
	vm.callZero(asm.BuiltinGetWaypointX)
	if got := vm.PopF32(); got != 12.5 {
		t.Fatalf("GetWaypointX = %v, want 12.5", got)
	}

	vm.PushWaypointNS(nil)
	vm.callZero(asm.BuiltinGetWaypointY)
	if got := vm.PopF32(); got != 0 {
		t.Fatalf("GetWaypointY(nil) = %v, want 0", got)
	}
	vm.PushWaypointNS(wp)
	vm.callZero(asm.BuiltinGetWaypointY)
	if got := vm.PopF32(); got != 34.5 {
		t.Fatalf("GetWaypointY = %v, want 34.5", got)
	}

	vm.PushWaypointNS(nil)
	vm.callZero(asm.BuiltinIsWaypointOn)
	if vm.PopBool() {
		t.Fatal("IsWaypointOn(nil) = true, want false")
	}
	vm.PushWaypointNS(wp)
	vm.callZero(asm.BuiltinIsWaypointOn)
	if !vm.PopBool() {
		t.Fatal("IsWaypointOn(wp) = false, want true")
	}

	// WaypointOn / Off / Toggle: nil & non-nil.
	for _, op := range []asm.Builtin{
		asm.BuiltinWaypointOn,
		asm.BuiltinWaypointOff,
		asm.BuiltinWaypointToggle,
	} {
		vm.PushWaypointNS(nil)
		vm.callZero(op)
		vm.PushWaypointNS(wp)
		vm.callZero(op)
	}
	vm.requireEmpty()
	log.require(t, "wp#51.Enable(true)", "wp#51.Enable(false)", "wp#51.Toggle()")
	if !wp.enabled {
		t.Fatal("wp should be enabled after Off -> Toggle")
	}

	// MoveWaypoint applies DPosf (nil & non-nil).
	vm.PushWaypointNS(nil)
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.callZero(asm.BuiltinMoveWaypoint)
	vm.PushWaypointNS(wp)
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.callZero(asm.BuiltinMoveWaypoint)
	vm.requireEmpty()
	log.require(t, "wp#51.SetPos(103.00,204.00)")

	// WaypointGroupOn / Off / Toggle: nil & non-nil.
	for _, op := range []asm.Builtin{
		asm.BuiltinWaypointGroupOn,
		asm.BuiltinWaypointGroupOff,
		asm.BuiltinWaypointGroupToggle,
	} {
		vm.PushWpGroupNS(nil)
		vm.callZero(op)
		vm.PushWpGroupNS(wpg)
		vm.callZero(op)
	}
	vm.requireEmpty()
	log.require(t, "wpg#52.Enable(true)", "wpg#52.Enable(false)", "wpg#52.Toggle()")
}

func TestDifferentialObjectGroupBuiltins(t *testing.T) {
	vm, fns, log := newFakeVM(t)
	vm.nameSuff = "_g"
	vm.dposf = types.Pointf{X: 5, Y: 10}

	m1 := newFakeObj(101, log)
	m2 := newFakeObj(102, log)
	owner := newFakeObj(103, log)
	wp := &fakeWaypoint{id: 104, log: log}
	og := &fakeObjGroup{id: 201, log: log, members: []ns4.Obj{m1, m2}, hasOwner: true, hasOwnerIn: true}
	og2 := &fakeObjGroup{id: 202, log: log}
	fns.objGroups["squad_g"] = og

	// ObjectGroup lookup with NameSuff.
	vm.PushString("squad")
	vm.callZero(asm.BuiltinObjectGroup)
	if got := vm.PopHandleNS(); got != og {
		t.Fatalf("BuiltinObjectGroup = %v, want %v", got, og)
	}
	vm.requireEmpty()
	log.require(t, "ObjectGroup(squad_g)")

	// On / Off / Toggle / Idle / Hunt / RaiseZombie / ZombieStayDown (nil & non-nil).
	for _, op := range []asm.Builtin{
		asm.BuiltinObjectGroupOn,
		asm.BuiltinObjectGroupOff,
		asm.BuiltinObjectGroupToggle,
		asm.BuiltinCreatureGroupIdle,
		asm.BuiltinCreatureGroupHunt,
		asm.BuiltinRaiseZombieGroup,
		asm.BuiltinZombieGroupStayDown,
	} {
		vm.PushObjGroupNS(nil)
		vm.callZero(op)
		vm.PushObjGroupNS(og)
		vm.callZero(op)
	}
	vm.requireEmpty()
	log.require(t,
		"og#201.Enable(true)",
		"og#201.Enable(false)",
		"og#201.Toggle()",
		"og#201.Idle()",
		"og#201.Hunt()",
		"og#201.RaiseZombie()",
		"og#201.ZombieStayDown()",
	)

	// GroupSetOwner / GroupSetOwners / GroupIsOwnedBy / GroupIsOwnedByAny.
	vm.PushObjectNS(owner)
	vm.PushObjGroupNS(nil)
	vm.callZero(asm.BuiltinGroupSetOwner)
	vm.PushObjectNS(owner)
	vm.PushObjGroupNS(og)
	vm.callZero(asm.BuiltinGroupSetOwner)

	vm.PushObjGroupNS(og2)
	vm.PushObjGroupNS(nil)
	vm.callZero(asm.BuiltinGroupSetOwners)
	vm.PushObjGroupNS(og2)
	vm.PushObjGroupNS(og)
	vm.callZero(asm.BuiltinGroupSetOwners)

	vm.PushObjectNS(owner)
	vm.PushObjGroupNS(nil)
	vm.callZero(asm.BuiltinGroupIsOwnedBy)
	if vm.PopBool() {
		t.Fatal("GroupIsOwnedBy(nil) = true, want false")
	}
	vm.PushObjectNS(owner)
	vm.PushObjGroupNS(og)
	vm.callZero(asm.BuiltinGroupIsOwnedBy)
	if !vm.PopBool() {
		t.Fatal("GroupIsOwnedBy(og) = false, want true")
	}

	vm.PushObjGroupNS(nil)
	vm.PushObjGroupNS(og2)
	vm.callZero(asm.BuiltinGroupIsOwnedByAny)
	if vm.PopBool() {
		t.Fatal("GroupIsOwnedByAny(nil) = true, want false")
	}
	vm.PushObjGroupNS(og)
	vm.PushObjGroupNS(og2)
	vm.callZero(asm.BuiltinGroupIsOwnedByAny)
	if !vm.PopBool() {
		t.Fatal("GroupIsOwnedByAny(og) = false, want true")
	}
	vm.requireEmpty()
	log.require(t,
		"og#201.SetOwner(103)",
		"og#201.SetOwners(202)",
		"og#201.HasOwner(103)",
		"og#201.HasOwnerIn(202)",
	)

	// GroupDelete & GroupWander iterate recursively via EachObject.
	vm.PushObjGroupNS(nil)
	vm.callZero(asm.BuiltinGroupDelete)
	vm.PushObjGroupNS(og)
	vm.callZero(asm.BuiltinGroupDelete)

	vm.PushObjGroupNS(nil)
	vm.callZero(asm.BuiltinGroupWander)
	vm.PushObjGroupNS(og)
	vm.callZero(asm.BuiltinGroupWander)
	vm.requireEmpty()
	log.require(t,
		"og#201.EachObject(true)",
		"obj#101.Delete()",
		"obj#102.Delete()",
		"og#201.EachObject(true)",
		"obj#101.Wander()",
		"obj#102.Wander()",
	)

	// GroupLookAtDirection / Follow / Walk / Move / CreateMover.
	vm.PushObjGroupNS(nil)
	vm.PushI32(3)
	vm.callZero(asm.BuiltinGroupLookAtDirection)
	vm.PushObjGroupNS(og)
	vm.PushI32(3)
	vm.callZero(asm.BuiltinGroupLookAtDirection)

	vm.PushObjGroupNS(nil)
	vm.PushObjectNS(owner)
	vm.callZero(asm.BuiltinCreatureGroupFollow)
	vm.PushObjGroupNS(og)
	vm.PushObjectNS(owner)
	vm.callZero(asm.BuiltinCreatureGroupFollow)

	vm.PushObjGroupNS(nil)
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.callZero(asm.BuiltinGroupWalk)
	vm.PushObjGroupNS(og)
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.callZero(asm.BuiltinGroupWalk)

	vm.PushObjGroupNS(nil)
	vm.PushWaypointNS(wp)
	vm.callZero(asm.BuiltinGroupMove)
	vm.PushObjGroupNS(og)
	vm.PushWaypointNS(wp)
	vm.callZero(asm.BuiltinGroupMove)

	vm.PushObjGroupNS(nil)
	vm.PushWaypointNS(wp)
	vm.PushF32(6.5)
	vm.callZero(asm.BuiltinGroupCreateMover)
	vm.PushObjGroupNS(og)
	vm.PushWaypointNS(wp)
	vm.PushF32(6.5)
	vm.callZero(asm.BuiltinGroupCreateMover)
	vm.requireEmpty()
	log.require(t,
		"og#201.LookAtDirection(3)",
		"og#201.Follow(obj#103)",
		"og#201.WalkTo(6.00,12.00)",
		"og#201.Move(104)",
		"og#201.CreateMover(104,6.50)",
	)

	// GroupDamage (note: pops g via PopObjectNS!).
	vm.PushObjectNS(nil)
	vm.PushObjectNS(owner)
	vm.PushI32(25)
	vm.PushI32(1)
	vm.callZero(asm.BuiltinGroupDamage)
	vm.PushObjectNS(m1)
	vm.PushObjectNS(owner)
	vm.PushI32(25)
	vm.PushI32(1)
	vm.callZero(asm.BuiltinGroupDamage)

	// GroupEnchant / GroupAwardSpell.
	vm.PushObjGroupNS(nil)
	vm.PushString("ENCHANT_SHOCK")
	vm.PushF32(4.0)
	vm.callZero(asm.BuiltinGroupEnchant)
	vm.PushObjGroupNS(og)
	vm.PushString("ENCHANT_SHOCK")
	vm.PushF32(4.0)
	vm.callZero(asm.BuiltinGroupEnchant)

	vm.PushObjGroupNS(nil)
	vm.PushString("SPELL_BURN")
	vm.callZero(asm.BuiltinGroupAwardSpell)
	vm.PushObjGroupNS(og)
	vm.PushString("SPELL_BURN")
	vm.callZero(asm.BuiltinGroupAwardSpell)
	vm.requireEmpty()
	log.require(t,
		"obj#101.Damage(103,25,1)",
		"og#201.Enchant(ENCHANT_SHOCK,4s)",
		"og#201.AwardSpell(SPELL_BURN)",
	)

	// Aggression / Retreat / Resume / Attack / RunAway / Guard / Pause / HitLocation / HitFarLocation.
	for _, op := range []asm.Builtin{
		asm.BuiltinGroupAggressionLevel,
		asm.BuiltinGroupRetreatLevel,
		asm.BuiltinGroupResumeLevel,
	} {
		vm.PushObjGroupNS(nil)
		vm.PushF32(0.75)
		vm.callZero(op)
		vm.PushObjGroupNS(og)
		vm.PushF32(0.75)
		vm.callZero(op)
	}

	vm.PushObjGroupNS(nil)
	vm.PushObjectNS(owner)
	vm.callZero(asm.BuiltinGroupAttack)
	vm.PushObjGroupNS(og)
	vm.PushObjectNS(owner)
	vm.callZero(asm.BuiltinGroupAttack)

	// RunAway: nil g, nil targ, both non-nil.
	vm.PushObjGroupNS(nil)
	vm.PushObjectNS(owner)
	vm.PushU32(30)
	vm.callZero(asm.BuiltinGroupRunAway)
	vm.PushObjGroupNS(og)
	vm.PushObjectNS(nil)
	vm.PushU32(30)
	vm.callZero(asm.BuiltinGroupRunAway)
	vm.PushObjGroupNS(og)
	vm.PushObjectNS(owner)
	vm.PushU32(30)
	vm.callZero(asm.BuiltinGroupRunAway)

	vm.PushObjGroupNS(nil)
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.PushF32(50)
	vm.callZero(asm.BuiltinCreatureGroupGuard)
	vm.PushObjGroupNS(og)
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.PushF32(50)
	vm.callZero(asm.BuiltinCreatureGroupGuard)

	vm.PushObjGroupNS(nil)
	vm.PushU32(15)
	vm.callZero(asm.BuiltinGroupPauseObject)
	vm.PushObjGroupNS(og)
	vm.PushU32(15)
	vm.callZero(asm.BuiltinGroupPauseObject)

	vm.PushObjGroupNS(nil)
	vm.PushPointf(types.Pointf{X: 7, Y: 8})
	vm.callZero(asm.BuiltinGroupHitLocation)
	vm.PushObjGroupNS(og)
	vm.PushPointf(types.Pointf{X: 7, Y: 8})
	vm.callZero(asm.BuiltinGroupHitLocation)

	vm.PushObjGroupNS(nil)
	vm.PushPointf(types.Pointf{X: 9, Y: 10})
	vm.callZero(asm.BuiltinGroupHitFarLocation)
	vm.PushObjGroupNS(og)
	vm.PushPointf(types.Pointf{X: 9, Y: 10})
	vm.callZero(asm.BuiltinGroupHitFarLocation)
	vm.requireEmpty()

	log.require(t,
		"og#201.AggressionLevel(0.75)",
		"og#201.RetreatLevel(0.75)",
		"og#201.ResumeLevel(0.75)",
		"og#201.Attack(obj#103)",
		"og#201.Flee(obj#103,30f)",
		"og#201.Guard(1.00,2.00,3.00,4.00,50.00)",
		"og#201.Pause(15f)",
		"og#201.HitMelee(7.00,8.00)",
		"og#201.HitRanged(9.00,10.00)",
	)
}

func TestDifferentialObjectBuiltins(t *testing.T) {
	vm, fns, log := newFakeVM(t)
	vm.nameSuff = "_o"
	vm.dposf = types.Pointf{X: 10, Y: 20}

	o1 := newFakeObj(1, log)
	o2 := newFakeObj(2, log)
	item := newFakeObj(3, log)
	mover := newFakeObj(4, log)
	wp := &fakeWaypoint{id: 5, log: log}
	og := &fakeObjGroup{id: 6, log: log}

	o1.pos = types.Pointf{X: 11.5, Y: 22.5}
	o1.z = 7.5
	o1.enabled = true
	o1.classes[class.MONSTER] = true
	o1.subclasses[subclass.UNDEAD] = true
	o1.curHP = 40
	o1.maxHP = 100
	o1.dir = ns4.S
	o1.pickupOK = true
	o1.dropOK = true
	o1.mover = mover
	o1.locked = true
	o1.lastItem = item
	o1.prevItem = o2
	o1.items[item.id] = true
	o1.holder = o2
	o1.elevatorStat = 2
	o1.attackedBy[o2.id] = true
	o1.canSee[o2.id] = true
	o1.gold = 500

	fns.triggerObj = o1
	fns.callerObj = o2
	fns.createdObj = item
	fns.objects["hero_o"] = o1
	fns.gameBalls = map[int]bool{o1.id: true}
	fns.crowns = map[int]bool{o1.id: true}
	fns.summoned = map[int]bool{o1.id: true}
	fns.answers = map[int]ns4.DialogAnswer{o1.id: ns4.AnswerYes}

	// Trigger / Caller / IsTrigger / IsCaller.
	vm.callZero(asm.BuiltinGetTrigger)
	if got := vm.PopHandleNS(); got != o1 {
		t.Fatalf("GetTrigger = %v, want o1", got)
	}
	vm.callZero(asm.BuiltinGetCaller)
	if got := vm.PopHandleNS(); got != o2 {
		t.Fatalf("GetCaller = %v, want o2", got)
	}
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinIsTrigger)
	if vm.PopBool() {
		t.Fatal("IsTrigger(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinIsTrigger)
	if !vm.PopBool() {
		t.Fatal("IsTrigger(o1) = false")
	}
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinIsCaller)
	if vm.PopBool() {
		t.Fatal("IsCaller(nil) = true")
	}
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinIsCaller)
	if !vm.PopBool() {
		t.Fatal("IsCaller(o2) = false")
	}
	vm.requireEmpty()
	log.require(t, "IsTrigger(1)", "IsCaller(2)")

	// Object & CreateObject.
	vm.PushString("hero")
	vm.callZero(asm.BuiltinObject)
	if got := vm.PopHandleNS(); got != o1 {
		t.Fatalf("Object = %v, want o1", got)
	}
	vm.PushString("Apple")
	vm.PushWaypointNS(nil)
	vm.callZero(asm.BuiltinCreateObject)
	if got := vm.PopI32(); got != 0 {
		t.Fatalf("CreateObject(nil wp) = %d, want 0", got)
	}
	vm.PushString("Apple")
	vm.PushWaypointNS(wp)
	vm.callZero(asm.BuiltinCreateObject)
	if got := vm.PopHandleNS(); got != item {
		t.Fatalf("CreateObject = %v, want item", got)
	}
	vm.requireEmpty()
	log.require(t, "Object(hero_o)", "CreateObject(Apple,wp#5)")

	// X / Y / MoveObject / Z / Raise.
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetObjectX)
	if got := vm.PopF32(); got != 0 {
		t.Fatalf("GetObjectX(nil) = %v", got)
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinGetObjectX)
	if got := vm.PopF32(); got != 11.5 {
		t.Fatalf("GetObjectX = %v", got)
	}

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetObjectY)
	if got := vm.PopF32(); got != 0 {
		t.Fatalf("GetObjectY(nil) = %v", got)
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinGetObjectY)
	if got := vm.PopF32(); got != 22.5 {
		t.Fatalf("GetObjectY = %v", got)
	}

	vm.PushObjectNS(nil)
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.callZero(asm.BuiltinMoveObject)
	vm.PushObjectNS(o1)
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.callZero(asm.BuiltinMoveObject)

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetObjectZ)
	if got := vm.PopI32(); got != 0 {
		t.Fatalf("GetObjectZ(nil) = %d", got)
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinGetObjectZ)
	if got := vm.PopF32(); got != 7.5 {
		t.Fatalf("GetObjectZ = %v", got)
	}

	vm.PushObjectNS(nil)
	vm.PushF32(15.5)
	vm.callZero(asm.BuiltinRaise)
	vm.PushObjectNS(o1)
	vm.PushF32(15.5)
	vm.callZero(asm.BuiltinRaise)
	vm.requireEmpty()
	log.require(t, "obj#1.SetPos(11.00,22.00)", "obj#1.SetZ(15.50)")

	// IsObjectOn / On / Off / Toggle.
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinIsObjectOn)
	if vm.PopBool() {
		t.Fatal("IsObjectOn(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinIsObjectOn)
	if !vm.PopBool() {
		t.Fatal("IsObjectOn(o1) = false")
	}
	for _, op := range []asm.Builtin{asm.BuiltinObjectOn, asm.BuiltinObjectOff, asm.BuiltinObjectToggle} {
		vm.PushObjectNS(nil)
		vm.callZero(op)
		vm.PushObjectNS(o1)
		vm.callZero(op)
	}
	vm.requireEmpty()
	log.require(t, "obj#1.Enable(true)", "obj#1.Enable(false)", "obj#1.Toggle()")

	// HasClass / HasSubclass.
	vm.PushObjectNS(nil)
	vm.PushString("MONSTER")
	vm.callZero(asm.BuiltinHasClass)
	if vm.PopBool() {
		t.Fatal("HasClass(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.PushString("MONSTER")
	vm.callZero(asm.BuiltinHasClass)
	if !vm.PopBool() {
		t.Fatal("HasClass(o1) = false")
	}
	vm.PushObjectNS(nil)
	vm.PushString("UNDEAD")
	vm.callZero(asm.BuiltinHasSubclass)
	if vm.PopBool() {
		t.Fatal("HasSubclass(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.PushString("UNDEAD")
	vm.callZero(asm.BuiltinHasSubclass)
	if !vm.PopBool() {
		t.Fatal("HasSubclass(o1) = false")
	}
	vm.requireEmpty()
	log.require(t, "obj#1.HasClass(MONSTER)", "obj#1.HasSubclass(UNDEAD)")

	// Health.
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinCurrentHealth)
	if vm.PopI32() != 0 {
		t.Fatal("CurrentHealth(nil) != 0")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinCurrentHealth)
	if vm.PopI32() != 40 {
		t.Fatal("CurrentHealth(o1) != 40")
	}
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinMaxHealth)
	if vm.PopI32() != 0 {
		t.Fatal("MaxHealth(nil) != 0")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinMaxHealth)
	if vm.PopI32() != 100 {
		t.Fatal("MaxHealth(o1) != 100")
	}
	vm.PushObjectNS(nil)
	vm.PushI32(15)
	vm.callZero(asm.BuiltinRestoreHealth)
	vm.PushObjectNS(o1)
	vm.PushI32(15)
	vm.callZero(asm.BuiltinRestoreHealth)
	vm.requireEmpty()
	log.require(t, "obj#1.RestoreHealth(15)")

	// Direction / Look*.
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetDirection)
	if vm.PopI32() != 0 {
		t.Fatal("GetDirection(nil) != 0")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinGetDirection)
	if vm.PopI32() != int32(ns4.S) {
		t.Fatal("GetDirection(o1) mismatch")
	}

	vm.PushObjectNS(nil)
	vm.PushI32(64)
	vm.callZero(asm.BuiltinLookWithAngle)
	vm.PushObjectNS(o1)
	vm.PushI32(64)
	vm.callZero(asm.BuiltinLookWithAngle)

	vm.PushObjectNS(nil)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinLookAtObject)
	vm.PushObjectNS(o1)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinLookAtObject)

	vm.PushObjectNS(nil)
	vm.PushI32(int32(ns4.N))
	vm.callZero(asm.BuiltinLookAtDirection)
	vm.PushObjectNS(o1)
	vm.PushI32(int32(ns4.N))
	vm.callZero(asm.BuiltinLookAtDirection)
	vm.requireEmpty()
	log.require(t,
		"obj#1.LookWithAngle(64)",
		"obj#1.LookAtObject(obj#2)",
		fmt.Sprintf("obj#1.LookAtDirection(%d)", ns4.N),
	)

	// Delete / DeleteObjectTimer / PushTo / Push / Freeze.
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinDelete)
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinDelete)

	vm.PushObjectNS(nil)
	vm.PushU32(45)
	vm.callZero(asm.BuiltinDeleteObjectTimer)
	vm.PushObjectNS(o1)
	vm.PushU32(45)
	vm.callZero(asm.BuiltinDeleteObjectTimer)

	vm.PushObjectNS(nil)
	vm.PushPointf(types.Pointf{X: 2, Y: 3})
	vm.callZero(asm.BuiltinPushObjectTo)
	vm.PushObjectNS(o1)
	vm.PushPointf(types.Pointf{X: 2, Y: 3})
	vm.callZero(asm.BuiltinPushObjectTo)

	vm.PushObjectNS(nil)
	vm.PushF32(12)
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.callZero(asm.BuiltinPushObject)
	vm.PushObjectNS(o1)
	vm.PushF32(12)
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.callZero(asm.BuiltinPushObject)

	vm.PushObjectNS(nil)
	vm.PushBool(true)
	vm.callZero(asm.BuiltinFrozen)
	vm.PushObjectNS(o1)
	vm.PushBool(true)
	vm.callZero(asm.BuiltinFrozen)
	vm.requireEmpty()
	log.require(t,
		"obj#1.Delete()",
		"obj#1.DeleteAfter(45f)",
		"obj#1.ApplyForce(2.00,3.00)",
		"obj#1.PushTo(pt(13.00,24.00),12.00)",
		"obj#1.Freeze(true)",
	)

	// Pickup / Drop / Owner builtins.
	vm.PushObjectNS(nil)
	vm.PushObjectNS(item)
	vm.callZero(asm.BuiltinPickup)
	if vm.PopBool() {
		t.Fatal("Pickup(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.PushObjectNS(item)
	vm.callZero(asm.BuiltinPickup)
	if !vm.PopBool() {
		t.Fatal("Pickup(o1) = false")
	}

	vm.PushObjectNS(nil)
	vm.PushObjectNS(item)
	vm.callZero(asm.BuiltinDrop)
	if vm.PopBool() {
		t.Fatal("Drop(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.PushObjectNS(item)
	vm.callZero(asm.BuiltinDrop)
	if !vm.PopBool() {
		t.Fatal("Drop(o1) = false")
	}

	vm.PushObjectNS(o2)
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinSetOwner)
	vm.PushObjectNS(o2)
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinSetOwner)

	vm.PushObjectNS(nil)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinIsOwnedBy)
	if vm.PopBool() {
		t.Fatal("IsOwnedBy(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinIsOwnedBy)
	if !vm.PopBool() {
		t.Fatal("IsOwnedBy(o1,o2) = false")
	}

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinClearOwner)
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinClearOwner)

	vm.PushObjGroupNS(og)
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinSetOwners)
	vm.PushObjGroupNS(og)
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinSetOwners)

	vm.PushObjectNS(nil)
	vm.PushObjGroupNS(og)
	vm.callZero(asm.BuiltinIsOwnedByAny)
	if vm.PopBool() {
		t.Fatal("IsOwnedByAny(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.PushObjGroupNS(og)
	vm.callZero(asm.BuiltinIsOwnedByAny)
	if !vm.PopBool() {
		t.Fatal("IsOwnedByAny(o1,og) = false")
	}
	vm.requireEmpty()
	log.require(t,
		"obj#1.Pickup(3)",
		"obj#1.Drop(3)",
		"obj#1.SetOwner(2)",
		"obj#1.HasOwner(2)",
		"obj#1.SetOwner(0)",
		"obj#1.SetOwners(6)",
		"obj#1.HasOwnerIn(6)",
	)

	// AI movement & doors & inventory & zombie & elevator.
	for _, op := range []asm.Builtin{
		asm.BuiltinGoBackHome,
		asm.BuiltinCreatureIdle,
		asm.BuiltinWander,
		asm.BuiltinCreatureHunt,
		asm.BuiltinUnlockDoor,
		asm.BuiltinLockDoor,
		asm.BuiltinRaiseZombie,
		asm.BuiltinZombieStayDown,
	} {
		vm.PushObjectNS(nil)
		vm.callZero(op)
		vm.PushObjectNS(o1)
		vm.callZero(op)
	}
	vm.requireEmpty()
	log.require(t,
		"obj#1.Return()",
		"obj#1.Idle()",
		"obj#1.Wander()",
		"obj#1.Hunt()",
		"obj#1.Lock(false)",
		"obj#1.Lock(true)",
		"obj#1.RaiseZombie()",
		"obj#1.ZombieStayDown()",
	)

	// Follow (nil obj, nil targ, both non-nil).
	vm.PushObjectNS(nil)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinCreatureFollow)
	vm.PushObjectNS(o1)
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinCreatureFollow)
	vm.PushObjectNS(o1)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinCreatureFollow)

	// Walk / CreateMover / Move / IsLocked.
	vm.PushObjectNS(nil)
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.callZero(asm.BuiltinWalk)
	vm.PushObjectNS(o1)
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.callZero(asm.BuiltinWalk)

	vm.PushObjectNS(nil)
	vm.PushWaypointNS(wp)
	vm.PushF32(5.5)
	vm.callZero(asm.BuiltinCreateMover)
	if vm.PopHandleNS() != nil {
		t.Fatal("CreateMover(nil) != nil")
	}
	vm.PushObjectNS(o1)
	vm.PushWaypointNS(wp)
	vm.PushF32(5.5)
	vm.callZero(asm.BuiltinCreateMover)
	if vm.PopHandleNS() != mover {
		t.Fatal("CreateMover(o1) != mover")
	}

	vm.PushObjectNS(nil)
	vm.PushWaypointNS(wp)
	vm.callZero(asm.BuiltinMove)
	vm.PushObjectNS(o1)
	vm.PushWaypointNS(wp)
	vm.callZero(asm.BuiltinMove)

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinIsLocked)
	if vm.PopBool() {
		t.Fatal("IsLocked(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinIsLocked)
	if !vm.PopBool() {
		t.Fatal("IsLocked(o1) = false")
	}
	vm.requireEmpty()
	log.require(t,
		"obj#1.Follow(obj#2)",
		"obj#1.WalkTo(11.00,22.00)",
		"obj#1.CreateMover(5,5.50)",
		"obj#1.Move(5)",
	)

	// Inventory & elevator & damage & host.
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetLastItem)
	if vm.PopHandleNS() != nil {
		t.Fatal("GetLastItem(nil) != nil")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinGetLastItem)
	if vm.PopHandleNS() != item {
		t.Fatal("GetLastItem(o1) != item")
	}

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetPreviousItem)
	if vm.PopHandleNS() != nil {
		t.Fatal("GetPreviousItem(nil) != nil")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinGetPreviousItem)
	if vm.PopHandleNS() != o2 {
		t.Fatal("GetPreviousItem(o1) != o2")
	}

	vm.PushObjectNS(nil)
	vm.PushObjectNS(item)
	vm.callZero(asm.BuiltinHasItem)
	if vm.PopBool() {
		t.Fatal("HasItem(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.PushObjectNS(item)
	vm.callZero(asm.BuiltinHasItem)
	if !vm.PopBool() {
		t.Fatal("HasItem(o1,item) = false")
	}

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetHolder)
	if vm.PopHandleNS() != nil {
		t.Fatal("GetHolder(nil) != nil")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinGetHolder)
	if vm.PopHandleNS() != o2 {
		t.Fatal("GetHolder(o1) != o2")
	}

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetElevatorStatus)
	if got := vm.PopI32(); got != -1 {
		t.Fatalf("GetElevatorStatus(nil) = %d, want -1", got)
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinGetElevatorStatus)
	if got := vm.PopI32(); got != 2 {
		t.Fatalf("GetElevatorStatus(o1) = %d, want 2", got)
	}

	vm.PushObjectNS(nil)
	vm.PushObjectNS(o2)
	vm.PushI32(30)
	vm.PushI32(4)
	vm.callZero(asm.BuiltinDamage)
	vm.PushObjectNS(o1)
	vm.PushObjectNS(o2)
	vm.PushI32(30)
	vm.PushI32(4)
	vm.callZero(asm.BuiltinDamage)

	// GetHost nil & non-nil.
	fns.hostObj = nil
	vm.callZero(asm.BuiltinGetHost)
	if got := vm.PopI32(); got != 0 {
		t.Fatalf("GetHost(nil) = %d, want 0", got)
	}
	fns.hostObj = o1
	vm.callZero(asm.BuiltinGetHost)
	if got := vm.PopI32(); got != 1 {
		t.Fatalf("GetHost = %d, want 1", got)
	}
	vm.requireEmpty()
	log.require(t,
		"obj#1.GetLastItem()",
		"obj#1.GetPreviousItem()",
		"obj#1.HasItem(3)",
		"obj#1.GetHolder()",
		"obj#1.Damage(2,30,4)",
	)

	// Messages / Chat / Visibility / AI levels / Predicates / Gold.
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinClearMessages)
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinClearMessages)

	vm.PushObjectNS(nil)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinIsAttackedBy)
	if vm.PopBool() {
		t.Fatal("IsAttackedBy(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinIsAttackedBy)
	if !vm.PopBool() {
		t.Fatal("IsAttackedBy(o1,o2) = false")
	}

	vm.PushObjectNS(nil)
	vm.PushString("hi")
	vm.callZero(asm.BuiltinChat)
	vm.PushObjectNS(o1)
	vm.PushString("hi")
	vm.callZero(asm.BuiltinChat)

	vm.PushObjectNS(nil)
	vm.PushString("frames")
	vm.PushU32(60)
	vm.callZero(asm.BuiltinChatTimer)
	vm.PushObjectNS(o1)
	vm.PushString("frames")
	vm.PushU32(60)
	vm.callZero(asm.BuiltinChatTimer)

	vm.PushObjectNS(nil)
	vm.PushString("secs")
	vm.PushU32(3)
	vm.callZero(asm.BuiltinChatTimerSeconds)
	vm.PushObjectNS(o1)
	vm.PushString("secs")
	vm.PushU32(3)
	vm.callZero(asm.BuiltinChatTimerSeconds)

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinDestroyChat)
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinDestroyChat)
	vm.callZero(asm.BuiltinDestroyEveryChat)

	vm.PushObjectNS(nil)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinIsVisibleTo)
	if vm.PopBool() {
		t.Fatal("IsVisibleTo(nil) = true")
	}
	vm.PushObjectNS(o1)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinIsVisibleTo)
	if !vm.PopBool() {
		t.Fatal("IsVisibleTo(o1,o2) = false")
	}

	for _, op := range []asm.Builtin{
		asm.BuiltinAggressionLevel,
		asm.BuiltinRetreatLevel,
		asm.BuiltinResumeLevel,
	} {
		vm.PushObjectNS(nil)
		vm.PushF32(0.5)
		vm.callZero(op)
		vm.PushObjectNS(o1)
		vm.PushF32(0.5)
		vm.callZero(op)
	}

	for _, op := range []asm.Builtin{
		asm.BuiltinIsGameBall,
		asm.BuiltinIsCrown,
		asm.BuiltinIsSummoned,
	} {
		vm.PushObjectNS(nil)
		vm.callZero(op)
		if vm.PopBool() {
			t.Fatalf("%v(nil) = true", op)
		}
		vm.PushObjectNS(o1)
		vm.callZero(op)
		if !vm.PopBool() {
			t.Fatalf("%v(o1) = false", op)
		}
	}

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetGold)
	if vm.PopI32() != 0 {
		t.Fatal("GetGold(nil) != 0")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinGetGold)
	if vm.PopI32() != 500 {
		t.Fatal("GetGold(o1) != 500")
	}
	vm.PushObjectNS(nil)
	vm.PushI32(25)
	vm.callZero(asm.BuiltinChangeGold)
	vm.PushObjectNS(o1)
	vm.PushI32(25)
	vm.callZero(asm.BuiltinChangeGold)
	vm.requireEmpty()
	log.require(t,
		"ClearMessages(1)",
		"obj#1.IsAttackedBy(2)",
		"obj#1.Chat(hi)",
		"obj#1.ChatTimer(frames,60f)",
		"obj#1.ChatTimer(secs,3s)",
		"obj#1.DestroyChat()",
		"DestroyEveryChat()",
		"obj#1.CanSee(2)",
		"obj#1.AggressionLevel(0.50)",
		"obj#1.RetreatLevel(0.50)",
		"obj#1.ResumeLevel(0.50)",
		"IsGameBall(1)",
		"IsCrown(1)",
		"IsSummoned(1)",
		"obj#1.ChangeGold(25)",
	)

	// Dialog / Story / Combat / Callback / Shopkeeper.
	vm.PushObjectNS(nil)
	vm.PushString("NORMAL")
	vm.PushI32(10)
	vm.PushI32(20)
	vm.callZero(asm.BuiltinSetDialog)
	vm.PushObjectNS(o1)
	vm.PushString("NORMAL")
	vm.PushI32(10)
	vm.PushI32(20)
	vm.callZero(asm.BuiltinSetDialog)

	vm.PushObjectNS(nil)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinStartDialog)
	vm.PushObjectNS(o1)
	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinStartDialog)
	vm.PushObjectNS(o1)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinStartDialog)

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinGetAnswer)
	if vm.PopI32() != 0 {
		t.Fatal("GetAnswer(nil) != 0")
	}
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinGetAnswer)
	if got := vm.PopI32(); got != int32(ns4.AnswerYes) {
		t.Fatalf("GetAnswer(o1) = %d, want %d", got, ns4.AnswerYes)
	}

	vm.PushObjectNS(nil)
	vm.callZero(asm.BuiltinCancelDialog)
	vm.PushObjectNS(o1)
	vm.callZero(asm.BuiltinCancelDialog)

	vm.PushObjectNS(nil)
	vm.PushString("HeroPic")
	vm.callZero(asm.BuiltinStoryPic)
	vm.PushObjectNS(o1)
	vm.PushString("HeroPic")
	vm.callZero(asm.BuiltinStoryPic)

	vm.PushString("StoryAudio")
	vm.PushString("StoryText")
	vm.callZero(asm.BuiltinTellStory)

	vm.PushObjectNS(nil)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinAttack)
	vm.PushObjectNS(o1)
	vm.PushObjectNS(o2)
	vm.callZero(asm.BuiltinAttack)

	vm.PushObjectNS(nil)
	vm.PushObjectNS(o2)
	vm.PushU32(40)
	vm.callZero(asm.BuiltinRunAway)
	vm.PushObjectNS(o1)
	vm.PushObjectNS(nil)
	vm.PushU32(40)
	vm.callZero(asm.BuiltinRunAway)
	vm.PushObjectNS(o1)
	vm.PushObjectNS(o2)
	vm.PushU32(40)
	vm.callZero(asm.BuiltinRunAway)

	vm.PushObjectNS(nil)
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.PushF32(80)
	vm.callZero(asm.BuiltinCreatureGuard)
	vm.PushObjectNS(o1)
	vm.PushPointf(types.Pointf{X: 1, Y: 2})
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.PushF32(80)
	vm.callZero(asm.BuiltinCreatureGuard)

	vm.PushObjectNS(nil)
	vm.PushU32(12)
	vm.callZero(asm.BuiltinPauseObject)
	vm.PushObjectNS(o1)
	vm.PushU32(12)
	vm.callZero(asm.BuiltinPauseObject)

	vm.PushObjectNS(nil)
	vm.PushU32(5)
	vm.PushU32(77)
	vm.callZero(asm.BuiltinSetCallback)
	vm.PushObjectNS(o1)
	vm.PushU32(5)
	vm.PushU32(77)
	vm.callZero(asm.BuiltinSetCallback)

	vm.PushObjectNS(nil)
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.callZero(asm.BuiltinHitLocation)
	vm.PushObjectNS(o1)
	vm.PushPointf(types.Pointf{X: 3, Y: 4})
	vm.callZero(asm.BuiltinHitLocation)

	vm.PushObjectNS(nil)
	vm.PushPointf(types.Pointf{X: 5, Y: 6})
	vm.callZero(asm.BuiltinHitFarLocation)
	vm.PushObjectNS(o1)
	vm.PushPointf(types.Pointf{X: 5, Y: 6})
	vm.callZero(asm.BuiltinHitFarLocation)

	vm.PushObjectNS(nil)
	vm.PushString("shop.greeting")
	vm.callZero(asm.BuiltinSetShopkeeperText)
	vm.PushObjectNS(o1)
	vm.PushString("shop.greeting")
	vm.callZero(asm.BuiltinSetShopkeeperText)
	vm.requireEmpty()

	log.require(t,
		"SetDialog(1,NORMAL,10,20)",
		"StartDialog(1,2)",
		"GetAnswer(1)",
		"CancelDialog(1)",
		"StoryPic(1,HeroPic)",
		"TellStory(StoryAudio,StoryText)",
		"obj#1.Attack(obj#2)",
		"obj#1.Flee(obj#2,40f)",
		"obj#1.Guard(1.00,2.00,3.00,4.00,80.00)",
		"obj#1.Pause(12f)",
		"obj#1.OnEvent(5,77)",
		"obj#1.HitMelee(3.00,4.00)",
		"obj#1.HitRanged(5.00,6.00)",
		"obj#1.SetShopText(shop.greeting)",
	)
}
