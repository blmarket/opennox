package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"testing"
	"unsafe"
)

func TestSoundRecordLayout(t *testing.T) {
	var e soundEvent
	var s soundInstance
	if unsafe.Sizeof(e) != 200 || unsafe.Offsetof(e.Volume) != 16 || unsafe.Offsetof(e.Priority) != 48 || unsafe.Offsetof(e.Delay) != 64 || unsafe.Offsetof(e.Name) != 84 || unsafe.Offsetof(e.List) != 88 || unsafe.Offsetof(e.Generation) != 100 || unsafe.Offsetof(e.Link) != 112 || unsafe.Offsetof(e.Samples) != 128 || unsafe.Offsetof(e.Count) != 192 {
		t.Fatal("sound event layout changed")
	}
	if unsafe.Sizeof(s) != 576 || unsafe.Offsetof(s.Flags) != 24 || unsafe.Offsetof(s.Event) != 36 || unsafe.Offsetof(s.Samples) != 40 || unsafe.Offsetof(s.Count) != 168 || unsafe.Offsetof(s.Voice) != 176 || unsafe.Offsetof(s.Timers) != 184 || unsafe.Offsetof(s.ID) != 280 || unsafe.Offsetof(s.Delay) != 284 || unsafe.Offsetof(s.Ready) != 296 || unsafe.Offsetof(s.Priority) != 300 || unsafe.Offsetof(s.Order) != 304 || unsafe.Offsetof(s.Remaining) != 432 || unsafe.Offsetof(s.LoopCount) != 436 || unsafe.Offsetof(s.Pool) != 440 || unsafe.Offsetof(s.Field568) != 568 {
		t.Fatal("sound instance layout changed")
	}
	if unsafe.Offsetof(server.Player{}.Briefings) != 4408 {
		t.Fatal("briefing flags moved")
	}
}
func TestSoundEventSamples(t *testing.T) {
	e := soundEvent{Field196: 123}
	e.addSample(-1)
	if e.Count != 0 || e.Samples[0] != -1 {
		t.Fatal("failed lookup should not advance the count")
	}
	for i := 0; i < 40; i++ {
		e.addSample(int16(i))
	}
	if e.Count != 32 || e.Field196 != 123 {
		t.Fatalf("sample overflow: %+v", e)
	}
	for i, id := range e.Samples {
		if int(id) != i {
			t.Errorf("sample %d = %d", i, id)
		}
	}
}

func TestSoundFromListNode(t *testing.T) {
	var s soundInstance
	if unsafe.Offsetof(s.List) != 12 || soundFromListNode(unsafe.Pointer(&s.List)) != &s {
		t.Fatal("embedded sound list node did not resolve to its owner")
	}
}
