package noxflags

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestDifferentialEngineFlags(t *testing.T) {
	origEngine := engine
	t.Cleanup(func() {
		engine = origEngine
	})

	// All 32 defined single-bit EngineFlags: String, GoString, ParseEngineFlag round-trip.
	for i := 0; i < 32; i++ {
		f := EngineFlag(1 << i)
		s := f.String()
		gs := f.GoString()
		if s == "" || !strings.HasPrefix(gs, "noxflags.Engine") {
			t.Fatalf("bit %d: unexpected String=%q GoString=%q", i, s, gs)
		}
		if got, err := ParseEngineFlag(s); err != nil || got != f {
			t.Fatalf("ParseEngineFlag(%q) = (%v, %v), want (%v, nil)", s, got, err, f)
		}
		prefixed := strings.TrimPrefix(gs, "noxflags.")
		if got, err := ParseEngineFlag(prefixed); err != nil || got != f {
			t.Fatalf("ParseEngineFlag(%q) = (%v, %v), want (%v, nil)", prefixed, got, err, f)
		}
		if got := f.Split(); !reflect.DeepEqual(got, []EngineFlag{f}) {
			t.Fatalf("bit %d: Split() = %v", i, got)
		}
		if got := f.SplitString(); !reflect.DeepEqual(got, []string{s}) {
			t.Fatalf("bit %d: SplitString() = %v", i, got)
		}
		if got := f.SplitGoString(); !reflect.DeepEqual(got, []string{gs}) {
			t.Fatalf("bit %d: SplitGoString() = %v", i, got)
		}
	}

	// Multi-bit and zero formatting.
	combo := EngineWindowed | EngineAdmin | EnginePause
	if got := combo.String(); got != "Admin | Windowed | Pause" {
		t.Fatalf("combo.String() = %q", got)
	}
	if got := combo.GoString(); got != "noxflags.EngineAdmin | noxflags.EngineWindowed | noxflags.EnginePause" {
		t.Fatalf("combo.GoString() = %q", got)
	}
	if got := EngineFlag(0).String(); got != "" {
		t.Fatalf("zero String() = %q", got)
	}
	if got := EngineFlag(0).GoString(); got != "" {
		t.Fatalf("zero GoString() = %q", got)
	}

	// ParseEngineFlag: comma, pipe, hex/decimal, and error cases.
	if got, err := ParseEngineFlag("Admin,EngineWindowed,0x80000000"); err != nil || got != combo {
		t.Fatalf("comma parse = (%v, %v), want (%v, nil)", got, err, combo)
	}
	if got, err := ParseEngineFlag("Admin|EngineWindowed|Pause"); err != nil || got != combo {
		t.Fatalf("pipe parse = (%v, %v), want (%v, nil)", got, err, combo)
	}
	if _, err := ParseEngineFlag("Admin,NoSuchFlag"); err == nil {
		t.Fatal("expected error for invalid comma flag")
	}
	if _, err := ParseEngineFlag("Admin|NoSuchFlag"); err == nil {
		t.Fatal("expected error for invalid pipe flag")
	}
	if _, err := ParseEngineFlag("NoSuchFlag"); err == nil {
		t.Fatal("expected error for unknown flag")
	}

	// JSON marshal/unmarshal round-trip, numeric unmarshal, and error paths.
	data, err := json.Marshal(combo)
	if err != nil {
		t.Fatalf("MarshalJSON failed: %v", err)
	}
	var decoded EngineFlag
	if err := json.Unmarshal(data, &decoded); err != nil || decoded != combo {
		t.Fatalf("UnmarshalJSON(%s) = (%v, %v), want %v", data, decoded, err, combo)
	}
	var numDecoded EngineFlag
	if err := json.Unmarshal([]byte(fmt.Sprintf("%d", uint32(combo))), &numDecoded); err != nil || numDecoded != combo {
		t.Fatalf("UnmarshalJSON numeric = (%v, %v), want %v", numDecoded, err, combo)
	}
	if err := json.Unmarshal([]byte(`["BadFlag"]`), &decoded); err == nil {
		t.Fatal("expected error unmarshaling invalid flag name")
	}
	if err := json.Unmarshal([]byte(`{"bad":true}`), &decoded); err == nil {
		t.Fatal("expected error unmarshaling object into EngineFlag")
	}

	// Has / HasAll.
	if !combo.Has(EngineAdmin) || !combo.Has(EngineAdmin|EngineGodMode) || combo.Has(EngineGodMode) {
		t.Fatal("EngineFlag.Has mismatch")
	}
	if !combo.HasAll(EngineAdmin|EngineWindowed) || combo.HasAll(EngineAdmin|EngineGodMode) {
		t.Fatal("EngineFlag.HasAll mismatch")
	}

	// Global engine state mutations.
	ResetEngine()
	if GetEngine() != 0 || HasEngine(EngineAdmin) {
		t.Fatalf("expected 0 after ResetEngine, got %v", GetEngine())
	}
	SetEngine(EngineAdmin | EngineWindowed)
	SetEngine(EngineAdmin) // already set fast path
	if GetEngine() != EngineAdmin|EngineWindowed || !HasEngine(EngineWindowed) {
		t.Fatalf("unexpected engine flags: %v", GetEngine())
	}
	UnsetEngine(EngineGodMode) // already unset fast path
	UnsetEngine(EngineAdmin)
	if GetEngine() != EngineWindowed {
		t.Fatalf("expected EngineWindowed, got %v", GetEngine())
	}
	ToggleEngine(EngineWindowed | EngineGodMode)
	if GetEngine() != EngineGodMode {
		t.Fatalf("expected EngineGodMode after toggle, got %v", GetEngine())
	}
	ToggleEngine(EngineGodMode)
	if GetEngine() != 0 {
		t.Fatalf("expected 0 after second toggle, got %v", GetEngine())
	}
}

func TestDifferentialGameFlags(t *testing.T) {
	origGame := game
	origChange := gameChange
	origSet := gameSet
	origUnset := gameUnset
	t.Cleanup(func() {
		game = origGame
		gameChange = origChange
		gameSet = origSet
		gameUnset = origUnset
	})

	// All 32 defined single-bit GameFlags: String, GoString, ParseGameFlag round-trip.
	for i := 0; i < 32; i++ {
		f := GameFlag(1 << i)
		s := f.String()
		gs := f.GoString()
		if s == "" || !strings.HasPrefix(gs, "noxflags.Game") {
			t.Fatalf("bit %d: unexpected String=%q GoString=%q", i, s, gs)
		}
		if got, err := ParseGameFlag(s); err != nil || got != f {
			t.Fatalf("ParseGameFlag(%q) = (%v, %v), want (%v, nil)", s, got, err, f)
		}
		prefixed := "Game" + s
		if got, err := ParseGameFlag(prefixed); err != nil || got != f {
			t.Fatalf("ParseGameFlag(%q) = (%v, %v), want (%v, nil)", prefixed, got, err, f)
		}
		if got := f.Split(); !reflect.DeepEqual(got, []GameFlag{f}) {
			t.Fatalf("bit %d: Split() = %v", i, got)
		}
		if got := f.SplitString(); !reflect.DeepEqual(got, []string{s}) {
			t.Fatalf("bit %d: SplitString() = %v", i, got)
		}
		if got := f.SplitGoString(); !reflect.DeepEqual(got, []string{gs}) {
			t.Fatalf("bit %d: SplitGoString() = %v", i, got)
		}
	}

	// Multi-bit and zero formatting.
	combo := GameHost | GameModeCTF | GameOnline
	if got := combo.String(); got != "Host | CTF | Online" {
		t.Fatalf("combo.String() = %q", got)
	}
	if got := combo.GoString(); got != "noxflags.GameHost | noxflags.GameModeCTF | noxflags.GameOnline" {
		t.Fatalf("combo.GoString() = %q", got)
	}
	if got := GameFlag(0).String(); got != "" {
		t.Fatalf("zero String() = %q", got)
	}
	if got := GameFlag(0).GoString(); got != "" {
		t.Fatalf("zero GoString() = %q", got)
	}

	// Mode & ModeString across all modes and custom fallback.
	if got := combo.Mode(); got != GameModeCTF {
		t.Fatalf("combo.Mode() = %v, want GameModeCTF", got)
	}
	modeCases := []struct {
		flag GameFlag
		want string
	}{
		{GameModeKOTR, "kotr"},
		{GameModeCTF, "ctf"},
		{GameModeFlagBall, "flagball"},
		{GameModeChat, "chat"},
		{GameModeArena, "arena"},
		{GameModeElimination, "elimination"},
		{GameModeQuest, "quest"},
		{GameHost | GameOnline, "custom"},
		{0, "custom"},
	}
	for _, tc := range modeCases {
		if got := tc.flag.ModeString(); got != tc.want {
			t.Fatalf("(%v).ModeString() = %q, want %q", tc.flag, got, tc.want)
		}
	}

	// ParseGameFlag: comma, pipe, hex/numeric, errors.
	if got, err := ParseGameFlag("Host,CTF,0x2000"); err != nil || got != combo {
		t.Fatalf("comma parse = (%v, %v), want %v", got, err, combo)
	}
	if got, err := ParseGameFlag("GameHost|CTF|GameOnline"); err != nil || got != combo {
		t.Fatalf("pipe parse = (%v, %v), want %v", got, err, combo)
	}
	if _, err := ParseGameFlag("Host,InvalidFlag"); err == nil {
		t.Fatal("expected error for invalid comma flag")
	}
	if _, err := ParseGameFlag("Host|InvalidFlag"); err == nil {
		t.Fatal("expected error for invalid pipe flag")
	}
	if _, err := ParseGameFlag("InvalidFlag"); err == nil {
		t.Fatal("expected error for unknown flag")
	}

	// JSON marshal/unmarshal round-trip, numeric unmarshal, and error paths.
	data, err := json.Marshal(combo)
	if err != nil {
		t.Fatalf("MarshalJSON failed: %v", err)
	}
	var decoded GameFlag
	if err := json.Unmarshal(data, &decoded); err != nil || decoded != combo {
		t.Fatalf("UnmarshalJSON(%s) = (%v, %v), want %v", data, decoded, err, combo)
	}
	var numDecoded GameFlag
	if err := json.Unmarshal([]byte(fmt.Sprintf("%d", uint32(combo))), &numDecoded); err != nil || numDecoded != combo {
		t.Fatalf("UnmarshalJSON numeric = (%v, %v), want %v", numDecoded, err, combo)
	}
	if err := json.Unmarshal([]byte(`["BadFlag"]`), &decoded); err == nil {
		t.Fatal("expected error unmarshaling invalid flag name")
	}
	if err := json.Unmarshal([]byte(`{"bad":true}`), &decoded); err == nil {
		t.Fatal("expected error unmarshaling object into GameFlag")
	}

	// Has / HasAll.
	if !combo.Has(GameHost) || !combo.Has(GameHost|GameClient) || combo.Has(GameClient) {
		t.Fatal("GameFlag.Has mismatch")
	}
	if !combo.HasAll(GameHost|GameOnline) || combo.HasAll(GameHost|GameClient) {
		t.Fatal("GameFlag.HasAll mismatch")
	}

	// Global state + hooks.
	gameChange = nil
	gameSet = nil
	gameUnset = nil
	ResetGame()
	if GetGame() != 0 || HasGame(GameHost) {
		t.Fatalf("expected 0 after ResetGame, got %v", GetGame())
	}

	var changes, sets, unsets []GameFlag
	OnGameChange(func(f GameFlag) { changes = append(changes, f) })
	OnGameSet(func(f GameFlag) { sets = append(sets, f) })
	OnGameUnset(func(f GameFlag) { unsets = append(unsets, f) })

	SetGame(GameHost | GameOnline)
	SetGame(GameHost) // already set: no hooks fired
	if GetGame() != GameHost|GameOnline || !HasGame(GameHost) {
		t.Fatalf("unexpected game flags: %v", GetGame())
	}
	UnsetGame(GameClient) // already unset: no hooks fired
	UnsetGame(GameOnline)
	if GetGame() != GameHost {
		t.Fatalf("expected GameHost, got %v", GetGame())
	}
	if !reflect.DeepEqual(changes, []GameFlag{GameHost | GameOnline, GameOnline}) {
		t.Fatalf("changes = %v", changes)
	}
	if !reflect.DeepEqual(sets, []GameFlag{GameHost | GameOnline}) {
		t.Fatalf("sets = %v", sets)
	}
	if !reflect.DeepEqual(unsets, []GameFlag{GameOnline}) {
		t.Fatalf("unsets = %v", unsets)
	}
}

func TestDifferentialGameplayFlags(t *testing.T) {
	orig := gameplay
	t.Cleanup(func() {
		gameplay = orig
	})

	gameplay = 0
	if GetGamePlay() != 0 || HasGamePlay(GameplayFlag1) {
		t.Fatalf("expected 0 gameplay flags, got %v", GetGamePlay())
	}
	SetGamePlay(GameplayFlag1 | GameplayFlag4)
	if GetGamePlay() != GameplayFlag1|GameplayFlag4 || !HasGamePlay(GameplayFlag1) || HasGamePlay(GameplayFlag2) {
		t.Fatalf("unexpected gameplay flags: %v", GetGamePlay())
	}
	UnsetGamePlay(GameplayFlag1)
	if GetGamePlay() != GameplayFlag4 || HasGamePlay(GameplayFlag1) || !HasGamePlay(GameplayFlag4) {
		t.Fatalf("unexpected gameplay flags after unset: %v", GetGamePlay())
	}
}
