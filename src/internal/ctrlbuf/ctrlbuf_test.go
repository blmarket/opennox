package ctrlbuf

import (
	"reflect"
	"testing"

	"github.com/opennox/libs/player"
)

func collect(b *Buffer) []Event {
	var out []Event
	for ev := b.First(); ev != nil; ev = b.Next() {
		out = append(out, *ev)
	}
	return out
}

func TestCapacityBoundary(t *testing.T) {
	var b Buffer
	if !b.IsEmpty() {
		t.Fatalf("new buffer should be empty")
	}

	// Exact Cap (128) in a single Append is rejected because write+len >= Cap.
	tooMany := make([]Event, Cap)
	for i := range tooMany {
		tooMany[i] = Event{Code: player.CCAction, Data: uint32(i), Active: true}
	}
	b.Append(tooMany)
	if !b.IsEmpty() {
		t.Fatalf("buffer should reject batch of size Cap (%d)", Cap)
	}

	// Cap-1 (127) succeeds.
	b.Append(tooMany[:Cap-1])
	if b.IsEmpty() {
		t.Fatalf("buffer should accept Cap-1 events")
	}
	got := collect(&b)
	if len(got) != Cap-1 {
		t.Fatalf("got %d events, want %d", len(got), Cap-1)
	}

	// Appending 1 more hits Cap and is ignored without altering existing items.
	b.Append([]Event{{Code: player.CCAction, Data: 999, Active: true}})
	got = collect(&b)
	if len(got) != Cap-1 || got[len(got)-1].Data != Cap-2 {
		t.Fatalf("overflow append modified buffer: len=%d last=%+v", len(got), got[len(got)-1])
	}

	b.Reset()
	if !b.IsEmpty() || b.First() != nil {
		t.Fatalf("Reset did not empty buffer")
	}
}

func TestInactiveEventSkipping(t *testing.T) {
	var b Buffer
	b.Append([]Event{
		{Code: player.CCAction, Data: 1, Active: false},
		{Code: player.CCAction, Data: 2, Active: false},
	})
	if b.IsEmpty() {
		t.Fatalf("IsEmpty tracks write count, expected false")
	}
	if b.First() != nil {
		t.Fatalf("expected nil from First when all events are inactive")
	}

	b.Reset()
	b.Append([]Event{
		{Code: player.CCAction, Data: 1, Active: false},
		{Code: player.CCAction, Data: 2, Active: true},
		{Code: player.CCAction, Data: 3, Active: false},
		{Code: player.CCAction, Data: 4, Active: true},
		{Code: player.CCAction, Data: 5, Active: false},
	})
	got := collect(&b)
	want := []Event{
		{Code: player.CCAction, Data: 2, Active: true},
		{Code: player.CCAction, Data: 4, Active: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	// Calling Next past the end continues returning nil.
	if b.Next() != nil {
		t.Fatalf("expected nil after iteration end")
	}
}

func TestNewestActiveMovementDedup(t *testing.T) {
	var b Buffer
	b.Append([]Event{
		{Code: player.CCMoveForward, Data: 1, Active: true},
		{Code: player.CCMoveLeft, Data: 2, Active: true},
		{Code: player.CCMoveRight, Data: 3, Active: true},
		{Code: player.CCAction, Data: 10, Active: true},
		{Code: player.CCMoveForward, Data: 4, Active: true},
		{Code: player.CCMoveForward, Data: 5, Active: false}, // inactive must not shadow Data:4
		{Code: player.CCAction, Data: 11, Active: true},
	})

	// Second append deduplicates across earlier buffered events as well.
	b.Append([]Event{
		{Code: player.CCMoveLeft, Data: 6, Active: true},
		{Code: player.CCMoveRight, Data: 7, Active: false}, // inactive must not shadow Data:3
	})

	got := collect(&b)
	want := []Event{
		{Code: player.CCMoveRight, Data: 3, Active: true},
		{Code: player.CCAction, Data: 10, Active: true},
		{Code: player.CCMoveForward, Data: 4, Active: true},
		{Code: player.CCAction, Data: 11, Active: true},
		{Code: player.CCMoveLeft, Data: 6, Active: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("dedup mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestEventDataAccessors(t *testing.T) {
	ev := Event{Data: 0x12345678}
	if ev.Uint8() != 0x78 {
		t.Fatalf("Uint8: got 0x%x, want 0x78", ev.Uint8())
	}
	if ev.Uint16() != 0x5678 {
		t.Fatalf("Uint16: got 0x%x, want 0x5678", ev.Uint16())
	}
	if ev.Uint32() != 0x12345678 {
		t.Fatalf("Uint32: got 0x%x, want 0x12345678", ev.Uint32())
	}
}
