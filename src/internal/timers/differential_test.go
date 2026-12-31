package timers

import (
	"bytes"
	"encoding/binary"
	"errors"
	"reflect"
	"testing"
)

type failAfterWriter struct {
	remaining int
	written   bytes.Buffer
}

func (w *failAfterWriter) Write(p []byte) (int, error) {
	if len(p) > w.remaining {
		return 0, errors.New("simulated write failure")
	}
	w.remaining -= len(p)
	return w.written.Write(p)
}

func TestDifferentialQueueLifecycleAndOrder(t *testing.T) {
	var q Queue[uint32]

	// Empty queue invariants.
	if q.Len() != 0 {
		t.Fatalf("empty Len = %d, want 0", q.Len())
	}
	if q.Cancel(1) {
		t.Fatalf("Cancel on empty queue returned true")
	}
	q.Each(func(id uint32, frame uint32, args *Args[uint32]) {
		t.Fatalf("Each fired on empty queue")
	})
	q.EachTriggered(100, func(it Args[uint32]) {
		t.Fatalf("EachTriggered fired on empty queue")
	})

	// Schedule 4 entries and verify Each order & IDs.
	id1 := q.Schedule(10, Args[uint32]{Callback: 1, Arg: 11, Trigger: 101})
	id2 := q.Schedule(5, Args[uint32]{Callback: 2, Arg: 22, Trigger: 102})
	id3 := q.Schedule(10, Args[uint32]{Callback: 3, Arg: 33, Trigger: 103})
	id4 := q.Schedule(20, Args[uint32]{Callback: 4, Arg: 44, Trigger: 104})
	if id1 != 1 || id2 != 2 || id3 != 3 || id4 != 4 || q.Len() != 4 {
		t.Fatalf("IDs=(%d,%d,%d,%d) Len=%d", id1, id2, id3, id4, q.Len())
	}

	var visited []uint32
	q.Each(func(id uint32, frame uint32, args *Args[uint32]) {
		visited = append(visited, id)
	})
	if !reflect.DeepEqual(visited, []uint32{1, 2, 3, 4}) {
		t.Fatalf("Each order = %v, want [1 2 3 4]", visited)
	}

	// Cancel head (id1), middle (id3), tail (id4), leaving only id2.
	if !q.Cancel(id1) || !q.Cancel(id3) || !q.Cancel(id4) {
		t.Fatalf("expected head/middle/tail cancels to succeed")
	}
	if q.Cancel(id3) || q.Cancel(999) {
		t.Fatalf("expected duplicate/unknown cancels to return false")
	}
	if q.Len() != 1 {
		t.Fatalf("Len after cancels = %d, want 1", q.Len())
	}

	// Add future entry and check triggering at frames 4, 5, 15.
	q.Schedule(15, Args[uint32]{Callback: 5, Arg: 55})

	var fired []int
	q.EachTriggered(4, func(it Args[uint32]) { fired = append(fired, it.Callback) })
	if len(fired) != 0 {
		t.Fatalf("frame 4 fired: %v", fired)
	}
	q.EachTriggered(5, func(it Args[uint32]) { fired = append(fired, it.Callback) })
	if !reflect.DeepEqual(fired, []int{2}) {
		t.Fatalf("frame 5 fired: %v, want [2]", fired)
	}
	if q.Len() != 1 {
		t.Fatalf("Len after frame 5 = %d, want 1", q.Len())
	}

	// CancelAll clears remaining entries.
	q.CancelAll()
	if q.Len() != 0 {
		t.Fatalf("Len after CancelAll = %d, want 0", q.Len())
	}
}

func TestDifferentialQueueIDRolloverAndClearObject(t *testing.T) {
	var q Queue[*int]

	// Verify ID rollover after MaxID.
	for i := 1; i <= MaxID; i++ {
		id := q.Schedule(uint32(i), Args[*int]{Callback: i})
		if id != uint32(i) {
			t.Fatalf("step %d: got id %d", i, id)
		}
		if !q.Cancel(id) {
			t.Fatalf("step %d: Cancel(%d) failed", i, id)
		}
	}
	if got := q.Schedule(1, Args[*int]{Callback: 1}); got != 1 {
		t.Fatalf("rollover ID = %d, want 1", got)
	}
	if got := q.Schedule(2, Args[*int]{Callback: 2}); got != 2 {
		t.Fatalf("post-rollover ID = %d, want 2", got)
	}
	q.CancelAll()

	// ClearObject removes Trigger==obj, zeroes Caller==obj, and preserves unrelated entries.
	a, b := new(int), new(int)
	q.Schedule(10, Args[*int]{Callback: 1, Trigger: a, Caller: b})
	q.Schedule(10, Args[*int]{Callback: 2, Trigger: b, Caller: a})
	q.Schedule(10, Args[*int]{Callback: 3, Trigger: a, Caller: a})
	q.Schedule(10, Args[*int]{Callback: 4, Trigger: b, Caller: b})

	q.ClearObject(a)

	var got []Args[*int]
	q.EachTriggered(10, func(it Args[*int]) { got = append(got, it) })
	want := []Args[*int]{
		{Callback: 2, Trigger: b, Caller: nil},
		{Callback: 4, Trigger: b, Caller: b},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ClearObject result = %+v, want %+v", got, want)
	}
}

func TestDifferentialCodecRoundTripRebaseAndErrors(t *testing.T) {
	// RebaseFrame checks.
	rec := Record{Frame: 250}
	if got := rec.RebaseFrame(100, 500); got != 650 {
		t.Fatalf("RebaseFrame(100, 500) = %d, want 650", got)
	}
	if got := rec.RebaseFrame(250, 250); got != 250 {
		t.Fatalf("RebaseFrame(250, 250) = %d, want 250", got)
	}

	// Empty record list round-trip.
	var emptyBuf bytes.Buffer
	if err := Encode(&emptyBuf, 77, nil); err != nil {
		t.Fatalf("Encode empty failed: %v", err)
	}
	if emptyBuf.Len() != 10 {
		t.Fatalf("empty encoded size = %d, want 10", emptyBuf.Len())
	}
	frame, recs, err := Decode(&emptyBuf)
	if err != nil || frame != 77 || recs != nil {
		t.Fatalf("Decode empty = (%d, %v, %v), want (77, nil, nil)", frame, recs, err)
	}

	// Multi-record encode/decode round-trip.
	input := []Record{
		{Frame: 120, Callback: 3, Arg: 0xdeadbeef, TriggerID: 1, CallerID: 2},
		{Frame: 340, Callback: 9, Arg: 0, TriggerID: 0, CallerID: 99},
	}
	var buf bytes.Buffer
	if err := Encode(&buf, 100, input); err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	if buf.Len() != 10+2*20 {
		t.Fatalf("encoded len = %d, want 50", buf.Len())
	}
	gotFrame, gotRecs, err := Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	if gotFrame != 100 || !reflect.DeepEqual(gotRecs, input) {
		t.Fatalf("Decode = (%d, %+v), want (100, %+v)", gotFrame, gotRecs, input)
	}

	// Encode error on header write.
	if err := Encode(&failAfterWriter{remaining: 0}, 100, input); err == nil {
		t.Fatalf("expected error on header write failure")
	}

	// Encode error on record write (header of 10 bytes succeeds, first record fails).
	if err := Encode(&failAfterWriter{remaining: 10}, 100, input); err == nil {
		t.Fatalf("expected error on record write failure")
	}

	// Decode error on truncated version (< 2 bytes).
	if _, _, err := Decode(bytes.NewReader([]byte{1})); err == nil {
		t.Fatalf("expected error on truncated version")
	}

	// Decode error on unsupported version.
	var badVers bytes.Buffer
	binary.Write(&badVers, binary.LittleEndian, uint16(99))
	if _, _, err := Decode(&badVers); err == nil {
		t.Fatalf("expected error on unsupported version")
	}

	// Decode error on truncated header (version ok, missing frame/count bytes).
	var truncHdr bytes.Buffer
	binary.Write(&truncHdr, binary.LittleEndian, FormatVersion)
	truncHdr.Write([]byte{1, 2, 3})
	if _, _, err := Decode(&truncHdr); err == nil {
		t.Fatalf("expected error on truncated header")
	}

	// Decode error on truncated record body.
	var truncRec bytes.Buffer
	binary.Write(&truncRec, binary.LittleEndian, FormatVersion)
	binary.Write(&truncRec, binary.LittleEndian, uint32(10))
	binary.Write(&truncRec, binary.LittleEndian, uint32(1))
	truncRec.Write([]byte{1, 2, 3, 4, 5})
	if _, _, err := Decode(&truncRec); err == nil {
		t.Fatalf("expected error on truncated record")
	}
}
