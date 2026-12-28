package timers

import (
	"reflect"
	"testing"
)

func TestCallbackOrderAndCancellation(t *testing.T) {
	var q Queue[*int]

	id1 := q.Schedule(10, Args[*int]{Callback: 1, Arg: 100})
	id2 := q.Schedule(5, Args[*int]{Callback: 2, Arg: 200})
	id3 := q.Schedule(10, Args[*int]{Callback: 3, Arg: 300})
	id4 := q.Schedule(15, Args[*int]{Callback: 4, Arg: 400})

	if id1 != 1 || id2 != 2 || id3 != 3 || id4 != 4 {
		t.Fatalf("unexpected timer IDs: %d %d %d %d", id1, id2, id3, id4)
	}
	if q.Len() != 4 {
		t.Fatalf("Len: got %d, want 4", q.Len())
	}

	// Cancel middle entry and verify non-existent cancellation returns false.
	if !q.Cancel(id3) {
		t.Fatalf("expected Cancel(%d) to succeed", id3)
	}
	if q.Cancel(id3) {
		t.Fatalf("expected second Cancel(%d) to return false", id3)
	}
	if q.Cancel(999) {
		t.Fatalf("expected Cancel(999) to return false")
	}

	// At frame 4, nothing triggers.
	var fired []int
	q.EachTriggered(4, func(it Args[*int]) {
		fired = append(fired, it.Callback)
	})
	if len(fired) != 0 {
		t.Fatalf("frame 4 fired unexpectedly: %v", fired)
	}

	// At frame 10, both id1 (deadline 10) and id2 (deadline 5) trigger in insertion order.
	q.EachTriggered(10, func(it Args[*int]) {
		fired = append(fired, it.Callback)
	})
	if !reflect.DeepEqual(fired, []int{1, 2}) {
		t.Fatalf("frame 10 order: got %v, want [1 2]", fired)
	}
	if q.Len() != 1 {
		t.Fatalf("Len after frame 10: got %d, want 1", q.Len())
	}

	// Remaining entry fires at frame 15.
	fired = nil
	q.EachTriggered(15, func(it Args[*int]) {
		fired = append(fired, it.Callback)
	})
	if !reflect.DeepEqual(fired, []int{4}) {
		t.Fatalf("frame 15 order: got %v, want [4]", fired)
	}
	if q.Len() != 0 {
		t.Fatalf("Len after frame 15: got %d, want 0", q.Len())
	}

	// CancelAll clears all pending entries.
	q.Schedule(20, Args[*int]{Callback: 5})
	q.Schedule(25, Args[*int]{Callback: 6})
	q.CancelAll()
	if q.Len() != 0 {
		t.Fatalf("Len after CancelAll: got %d, want 0", q.Len())
	}
}

func TestIDRollover(t *testing.T) {
	var q Queue[*int]

	var last uint32
	for i := 1; i <= MaxID; i++ {
		last = q.Schedule(uint32(i), Args[*int]{Callback: i})
		if last != uint32(i) {
			t.Fatalf("step %d: got ID %d, want %d", i, last, i)
		}
		q.Cancel(last)
	}

	// Next ID after MaxID rolls over to 1, then 2.
	if got := q.Schedule(1, Args[*int]{Callback: 1}); got != 1 {
		t.Fatalf("after MaxID rollover: got %d, want 1", got)
	}
	if got := q.Schedule(2, Args[*int]{Callback: 2}); got != 2 {
		t.Fatalf("second ID after rollover: got %d, want 2", got)
	}
}

func TestClearObjectCleanup(t *testing.T) {
	type dummyObj struct{ name string }
	objA := &dummyObj{name: "A"}
	objB := &dummyObj{name: "B"}

	var q Queue[*dummyObj]
	// Entry 1: objA is Trigger -> must be removed completely.
	q.Schedule(10, Args[*dummyObj]{Callback: 1, Trigger: objA, Caller: objB})
	// Entry 2: objA is Caller, objB is Trigger -> must remain with Caller cleared to nil.
	q.Schedule(10, Args[*dummyObj]{Callback: 2, Trigger: objB, Caller: objA})
	// Entry 3: objA is both Trigger and Caller -> must be removed completely.
	q.Schedule(10, Args[*dummyObj]{Callback: 3, Trigger: objA, Caller: objA})
	// Entry 4: unrelated objects -> must remain untouched.
	q.Schedule(10, Args[*dummyObj]{Callback: 4, Trigger: objB, Caller: objB})

	q.ClearObject(objA)

	var got []Args[*dummyObj]
	q.EachTriggered(10, func(it Args[*dummyObj]) {
		got = append(got, it)
	})

	want := []Args[*dummyObj]{
		{Callback: 2, Trigger: objB, Caller: nil},
		{Callback: 4, Trigger: objB, Caller: objB},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("after ClearObject(objA):\ngot:  %+v\nwant: %+v", got, want)
	}
}
