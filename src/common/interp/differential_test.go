package interp

import (
	"testing"
	"unsafe"
)

func installMockTicks(t *testing.T, initial uint64) *uint64 {
	t.Helper()
	old := PlatformTicks
	now := initial
	PlatformTicks = func() uint64 { return now }
	t.Cleanup(func() { PlatformTicks = old })
	return &now
}

func TestDifferentialTimerCore(t *testing.T) {
	now := installMockTicks(t, 100)

	var tm Timer
	if tm.C() != unsafe.Pointer(&tm) {
		t.Fatalf("Timer.C() = %p, want %p", tm.C(), unsafe.Pointer(&tm))
	}

	// Init with zero target returns false because Target == Current == 0.
	if tm.Init(0) {
		t.Fatalf("Init(0) = true, want false")
	}
	if tm.Flags != 1 || tm.LastUpdated != 100 || tm.MaxTickDelta != 0x3E8 {
		t.Fatalf("unexpected Timer after Init(0): %+v", tm)
	}

	// Init with non-zero target snaps immediately in raw mode.
	*now = 150
	if !tm.Init(10) {
		t.Fatalf("Init(10) = false, want true")
	}
	if tm.Flags != 3 || tm.Current != 10<<16 || tm.Target != 10<<16 || tm.LastUpdated != 150 {
		t.Fatalf("unexpected Timer after Init(10): %+v", tm)
	}

	// Update when diff == 0 returns false and does not change LastUpdated.
	*now = 200
	if tm.Update() {
		t.Fatalf("Update() with diff == 0 returned true")
	}
	if tm.LastUpdated != 150 {
		t.Fatalf("LastUpdated = %d, want 150", tm.LastUpdated)
	}

	// Raw update changes Current directly to Target and sets bit 2.
	tm.Flags &^= 2
	tm.SetRaw(20)
	if !tm.Update() {
		t.Fatalf("Update() in raw mode returned false")
	}
	if tm.Current != 20<<16 || tm.Flags != 3 {
		t.Fatalf("unexpected Timer after raw Update: %+v", tm)
	}

	// SetParams + SetInterp upward partial step, clamped MaxTickDelta, and overshoot clamp.
	tm.SetParams(10, 10) // DeltaPerTick = 0x10000, MaxTickDelta = 10
	*now = 300
	tm.SetInterp(50) // Current == Target, so LastUpdated updates to 300
	if tm.Flags&1 != 0 || tm.LastUpdated != 300 || tm.Target != 50<<16 {
		t.Fatalf("unexpected Timer after SetInterp(50): %+v", tm)
	}

	// Advance 3 ticks -> +3*0x10000.
	*now = 303
	if !tm.Update() {
		t.Fatalf("Update() upward step returned false")
	}
	if tm.Current != 23<<16 || tm.LastUpdated != 303 {
		t.Fatalf("after 3 ticks: Current=0x%X LastUpdated=%d", tm.Current, tm.LastUpdated)
	}

	// SetInterp while Current != Target should NOT reset LastUpdated.
	*now = 305
	tm.SetInterp(40)
	if tm.LastUpdated != 303 || tm.Target != 40<<16 {
		t.Fatalf("SetInterp while in progress mutated LastUpdated: %+v", tm)
	}

	// Advance 100 ticks -> tickDelta clamped to MaxTickDelta (10) -> +10*0x10000.
	*now = 403
	if !tm.Update() {
		t.Fatalf("Update() clamped tickDelta returned false")
	}
	if tm.Current != 33<<16 || tm.LastUpdated != 403 {
		t.Fatalf("after clamped tickDelta: Current=0x%X LastUpdated=%d", tm.Current, tm.LastUpdated)
	}

	// Advance 10 ticks -> valueDelta (10<<16) >= diff (7<<16) -> clamps to target 40<<16.
	*now = 413
	if !tm.Update() {
		t.Fatalf("Update() upward clamp returned false")
	}
	if tm.Current != 40<<16 {
		t.Fatalf("after upward clamp: Current=0x%X, want 0x%X", tm.Current, 40<<16)
	}

	// Interpolate downward: partial step then overshoot clamp.
	*now = 500
	tm.SetInterp(32) // Current == Target -> LastUpdated = 500
	*now = 505
	if !tm.Update() {
		t.Fatalf("Update() downward partial step returned false")
	}
	if tm.Current != 35<<16 {
		t.Fatalf("after downward 5 ticks: Current=0x%X, want 0x%X", tm.Current, 35<<16)
	}

	// Exact downward clamp (valueDelta > -diff: 10 > 3).
	*now = 515
	if !tm.Update() {
		t.Fatalf("Update() downward clamp returned false")
	}
	if tm.Current != 32<<16 {
		t.Fatalf("after downward clamp: Current=0x%X, want 0x%X", tm.Current, 32<<16)
	}
}

func TestDifferentialTimerGroupAndMix(t *testing.T) {
	now := installMockTicks(t, 1000)

	var g TimerGroup
	if g.C() != unsafe.Pointer(&g) {
		t.Fatalf("TimerGroup.C() = %p, want %p", g.C(), unsafe.Pointer(&g))
	}

	g.Init()
	if g.Timers[0].Current != 0x4000<<16 || g.Timers[1].Current != 100<<16 || g.Timers[2].Current != 0x2000<<16 {
		t.Fatalf("unexpected TimerGroup currents after Init: %+v", g)
	}
	if !g.IsUpdated() {
		t.Fatalf("IsUpdated() = false after Init, want true")
	}

	TimerGroupClearUpdated(&g)
	if g.IsUpdated() {
		t.Fatalf("IsUpdated() = true after TimerGroupClearUpdated, want false")
	}

	// Verify IsUpdated checks each of the 3 timers individually.
	for i := range g.Timers {
		g.Timers[i].Flags |= 2
		if !g.IsUpdated() {
			t.Fatalf("IsUpdated() = false when Timers[%d] updated", i)
		}
		g.ClearUpdated()
		if g.IsUpdated() {
			t.Fatalf("IsUpdated() = true after ClearUpdated for Timers[%d]", i)
		}
	}

	// TimerGroup.Update exercises UpdateAt on all 3 timers.
	g.Timers[1].SetInterp(50)
	*now = 1500
	g.Update()
	if g.Timers[1].Current >= 100<<16 {
		t.Fatalf("Timers[1].Current did not interpolate down: 0x%X", g.Timers[1].Current)
	}

	// Mix branch 1: other.Timers[2].Current>>16 == 0x2000 (early return).
	var a, b TimerGroup
	a.Init()
	b.Init()
	a.Timers[0].SetRaw(0x2000)
	a.Timers[1].SetRaw(50)
	a.Timers[2].SetRaw(0x1800)
	a.Update()
	b.Timers[0].SetRaw(0x2000)
	b.Timers[1].SetRaw(40)
	b.Timers[2].SetRaw(0x2000)
	b.Update()

	a.Mix(&b)
	if got := a.Timers[0].Current >> 16; got != 0x1000 {
		t.Fatalf("Mix Timers[0] = 0x%X, want 0x1000", got)
	}
	if got := a.Timers[1].Current >> 16; got != 20 {
		t.Fatalf("Mix Timers[1] = %d, want 20", got)
	}
	if got := a.Timers[2].Current >> 16; got != 0x1800 {
		t.Fatalf("Mix Timers[2] (neutral other) = 0x%X, want 0x1800", got)
	}

	// Mix branch 2: v2 in [0, 0x4000] (no clamp).
	a.Timers[2].SetRaw(0x2000)
	a.Update()
	b.Timers[2].SetRaw(0x2500)
	b.Update()
	a.Mix(&b)
	if got := a.Timers[2].Current >> 16; got != 0x2500 {
		t.Fatalf("Mix Timers[2] (in-range) = 0x%X, want 0x2500", got)
	}

	// Mix branch 3: v2 > 0x4000 -> clamped to 0x4000.
	a.Timers[2].SetRaw(0x3800)
	a.Update()
	b.Timers[2].SetRaw(0x3800)
	b.Update()
	a.Mix(&b)
	if got := a.Timers[2].Current >> 16; got != 0x4000 {
		t.Fatalf("Mix Timers[2] (upper clamp) = 0x%X, want 0x4000", got)
	}

	// Mix branch 4: v2 < 0 -> clamped to 0.
	a.Timers[2].SetRaw(0x0500)
	a.Update()
	b.Timers[2].SetRaw(0x0500)
	b.Update()
	a.Mix(&b)
	if got := a.Timers[2].Current >> 16; got != 0 {
		t.Fatalf("Mix Timers[2] (lower clamp) = 0x%X, want 0", got)
	}
}
