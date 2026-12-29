package timers

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"
)

func TestEncodeDecodeVersion1ByteForByte(t *testing.T) {
	records := []Record{
		{Frame: 150, Callback: 7, Arg: 0x11223344, TriggerID: 0, CallerID: 0},
		{Frame: 225, Callback: 12, Arg: 99, TriggerID: 42, CallerID: 88},
	}

	var want bytes.Buffer
	binary.Write(&want, binary.LittleEndian, uint16(1))   // version
	binary.Write(&want, binary.LittleEndian, uint32(100)) // curFrame
	binary.Write(&want, binary.LittleEndian, uint32(2))   // count
	// Record 0 (zero object IDs)
	binary.Write(&want, binary.LittleEndian, uint32(150))
	binary.Write(&want, binary.LittleEndian, uint32(7))
	binary.Write(&want, binary.LittleEndian, uint32(0x11223344))
	binary.Write(&want, binary.LittleEndian, uint32(0))
	binary.Write(&want, binary.LittleEndian, uint32(0))
	// Record 1
	binary.Write(&want, binary.LittleEndian, uint32(225))
	binary.Write(&want, binary.LittleEndian, uint32(12))
	binary.Write(&want, binary.LittleEndian, uint32(99))
	binary.Write(&want, binary.LittleEndian, uint32(42))
	binary.Write(&want, binary.LittleEndian, uint32(88))

	var got bytes.Buffer
	if err := Encode(&got, 100, records); err != nil {
		t.Fatalf("Encode failed: %v", err)
	}
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Fatalf("encoded bytes mismatch:\ngot:  %x\nwant: %x", got.Bytes(), want.Bytes())
	}

	saveFrame, decoded, err := Decode(bytes.NewReader(got.Bytes()))
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	if saveFrame != 100 {
		t.Fatalf("saveFrame = %d, want 100", saveFrame)
	}
	if !reflect.DeepEqual(decoded, records) {
		t.Fatalf("decoded = %+v, want %+v", decoded, records)
	}
}

func TestDecodeUnsupportedVersions(t *testing.T) {
	for _, vers := range []uint16{0, 2, 0xffff} {
		var buf bytes.Buffer
		binary.Write(&buf, binary.LittleEndian, vers)
		binary.Write(&buf, binary.LittleEndian, uint32(10))
		binary.Write(&buf, binary.LittleEndian, uint32(0))
		if _, _, err := Decode(&buf); err == nil {
			t.Errorf("version %d: expected error", vers)
		}
	}
}

func TestDecodeEmptyAndTruncated(t *testing.T) {
	var buf bytes.Buffer
	if err := Encode(&buf, 55, nil); err != nil {
		t.Fatalf("Encode empty failed: %v", err)
	}
	frame, recs, err := Decode(&buf)
	if err != nil {
		t.Fatalf("Decode empty failed: %v", err)
	}
	if frame != 55 || len(recs) != 0 {
		t.Fatalf("Decode empty = (%d, %v), want (55, empty)", frame, recs)
	}

	// Truncated record payload must return error.
	var trunc bytes.Buffer
	binary.Write(&trunc, binary.LittleEndian, uint16(1))
	binary.Write(&trunc, binary.LittleEndian, uint32(10))
	binary.Write(&trunc, binary.LittleEndian, uint32(1))
	trunc.Write([]byte{1, 2, 3, 4})
	if _, _, err := Decode(&trunc); err == nil {
		t.Fatalf("expected error on truncated record")
	}
}

func TestDeadlineRebasingAcrossFrames(t *testing.T) {
	var q Queue[uint32]
	q.Schedule(150, Args[uint32]{Callback: 1, Arg: 10})
	q.Schedule(200, Args[uint32]{Callback: 2, Arg: 20, Trigger: 5, Caller: 6})

	var recs []Record
	q.Each(func(_ uint32, frame uint32, args *Args[uint32]) {
		recs = append(recs, Record{
			Frame:     frame,
			Callback:  uint32(args.Callback),
			Arg:       args.Arg,
			TriggerID: args.Trigger,
			CallerID:  args.Caller,
		})
	})

	var buf bytes.Buffer
	if err := Encode(&buf, 100, recs); err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	saveFrame, decoded, err := Decode(&buf)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Load into a new queue at curFrame=500 -> deadlines become 550 and 600.
	var q2 Queue[uint32]
	const loadFrame uint32 = 500
	for _, r := range decoded {
		q2.Schedule(r.RebaseFrame(saveFrame, loadFrame), Args[uint32]{
			Callback: int(r.Callback),
			Arg:      r.Arg,
			Trigger:  r.TriggerID,
			Caller:   r.CallerID,
		})
	}

	var fired []int
	q2.EachTriggered(549, func(it Args[uint32]) { fired = append(fired, it.Callback) })
	if len(fired) != 0 {
		t.Fatalf("unexpected trigger before frame 550: %v", fired)
	}
	q2.EachTriggered(550, func(it Args[uint32]) { fired = append(fired, it.Callback) })
	if !reflect.DeepEqual(fired, []int{1}) {
		t.Fatalf("triggered at 550 = %v, want [1]", fired)
	}
	q2.EachTriggered(600, func(it Args[uint32]) { fired = append(fired, it.Callback) })
	if !reflect.DeepEqual(fired, []int{1, 2}) {
		t.Fatalf("triggered at 600 = %v, want [1, 2]", fired)
	}
}
