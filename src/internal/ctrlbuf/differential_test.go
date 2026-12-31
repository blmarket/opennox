package ctrlbuf

import (
	"reflect"
	"testing"

	"github.com/opennox/libs/player"
)

func diffCollect(b *Buffer) []Event {
	var out []Event
	for ev := b.First(); ev != nil; ev = b.Next() {
		out = append(out, *ev)
	}
	return out
}

func TestDifferentialEventAccessors(t *testing.T) {
	ev := Event{Code: player.CCAction, Data: 0xdeadbeef, Active: true}
	if got := ev.Uint8(); got != 0xef {
		t.Fatalf("Uint8() = 0x%x, want 0xef", got)
	}
	if got := ev.Uint16(); got != 0xbeef {
		t.Fatalf("Uint16() = 0x%x, want 0xbeef", got)
	}
	if got := ev.Uint32(); got != 0xdeadbeef {
		t.Fatalf("Uint32() = 0x%x, want 0xdeadbeef", got)
	}
}

func TestDifferentialCapacityAndEmptyIteration(t *testing.T) {
	var b Buffer
	if !b.IsEmpty() {
		t.Fatalf("fresh buffer must report IsEmpty() == true")
	}
	if b.First() != nil || b.Next() != nil {
		t.Fatalf("empty buffer First/Next must return nil")
	}

	// Single batch of size Cap is rejected (must keep write+len < Cap).
	fullBatch := make([]Event, Cap)
	for i := range fullBatch {
		fullBatch[i] = Event{Code: player.CCAction, Data: uint32(i + 1), Active: true}
	}
	b.Append(fullBatch)
	if !b.IsEmpty() {
		t.Fatalf("Append(Cap) must be rejected")
	}

	// Cap-1 succeeds, and any subsequent non-empty Append is ignored.
	b.Append(fullBatch[:Cap-1])
	if b.IsEmpty() {
		t.Fatalf("Append(Cap-1) should make buffer non-empty")
	}
	b.Append([]Event{{Code: player.CCAction, Data: 9999, Active: true}})
	got := diffCollect(&b)
	if len(got) != Cap-1 || got[0].Data != 1 || got[len(got)-1].Data != Cap-1 {
		t.Fatalf("unexpected events at capacity boundary: len=%d first=%+v last=%+v", len(got), got[0], got[len(got)-1])
	}

	b.Reset()
	if !b.IsEmpty() || b.First() != nil {
		t.Fatalf("Reset did not clear buffer")
	}
}

func TestDifferentialMovementDedupAllDirections(t *testing.T) {
	var b Buffer
	b.Append([]Event{
		{Code: player.CCMoveForward, Data: 1, Active: true},
		{Code: player.CCMoveLeft, Data: 2, Active: true},
		{Code: player.CCMoveRight, Data: 3, Active: true},
		{Code: player.CCAction, Data: 100, Active: true},
		{Code: player.CCMoveForward, Data: 4, Active: true},
		{Code: player.CCMoveLeft, Data: 5, Active: true},
		{Code: player.CCMoveRight, Data: 6, Active: true},
		{Code: player.CCMoveForward, Data: 7, Active: false}, // inactive must not supersede Data:4
		{Code: player.CCMoveLeft, Data: 8, Active: false},    // inactive must not supersede Data:5
		{Code: player.CCMoveRight, Data: 9, Active: false},   // inactive must not supersede Data:6
	})

	// Second append deduplicates across earlier events too.
	b.Append([]Event{
		{Code: player.CCMoveRight, Data: 10, Active: true},
		{Code: player.CCAction, Data: 101, Active: true},
	})

	got := diffCollect(&b)
	want := []Event{
		{Code: player.CCAction, Data: 100, Active: true},
		{Code: player.CCMoveForward, Data: 4, Active: true},
		{Code: player.CCMoveLeft, Data: 5, Active: true},
		{Code: player.CCMoveRight, Data: 10, Active: true},
		{Code: player.CCAction, Data: 101, Active: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("dedup mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestDifferentialInactiveSkippingInFirstAndNext(t *testing.T) {
	var b Buffer

	// All inactive: First scans to write and returns nil.
	b.Append([]Event{
		{Code: player.CCAction, Data: 1, Active: false},
		{Code: player.CCAction, Data: 2, Active: false},
	})
	if b.First() != nil {
		t.Fatalf("First() must return nil when all events are inactive")
	}

	// Leading, middle, and trailing inactive events.
	b.Reset()
	b.Append([]Event{
		{Code: player.CCAction, Data: 1, Active: false},
		{Code: player.CCAction, Data: 2, Active: true},
		{Code: player.CCAction, Data: 3, Active: false},
		{Code: player.CCAction, Data: 4, Active: true},
		{Code: player.CCAction, Data: 5, Active: false},
		{Code: player.CCAction, Data: 6, Active: false},
	})
	got := diffCollect(&b)
	want := []Event{
		{Code: player.CCAction, Data: 2, Active: true},
		{Code: player.CCAction, Data: 4, Active: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("skipping inactive events mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
	if b.Next() != nil {
		t.Fatalf("Next() past end must remain nil")
	}
}
