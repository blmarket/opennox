package server

import (
	"testing"
	"unsafe"
)

func TestScriptHandlerStorage(t *testing.T) {
	var data ObjectEditData
	var buf [330]int32
	obj := Object{Field189: &data, UpdateData: unsafe.Pointer(&buf), CollideData: unsafe.Pointer(&buf)}
	// The C event numbers, editor name slots and compiled word indices are
	// independent. In particular, generator events 17 and 18 swap name slots.
	for _, tc := range []struct {
		event, slot, word int
		class             uint32
	}{
		{0, 4, 4, 512}, {1, 2, 6, 512}, {2, 3, 8, 512},
		{3, 5, 309, 2}, {4, 6, 307, 2}, {5, 7, 317, 2}, {6, 8, 311, 2}, {7, 9, 313, 2}, {8, 10, 315, 2}, {9, 11, 319, 2}, {10, 12, 321, 2}, {11, 13, 323, 2}, {13, 14, 325, 2},
		{12, 1, 1, 2048}, {14, 0, 192, 0}, {15, 15, 13, 131072}, {16, 16, 15, 131072}, {17, 18, 17, 131072}, {18, 17, 19, 131072},
	} {
		*(*uint32)(unsafe.Pointer(&obj.ObjClass)) = tc.class
		name, idx := obj.ScriptHandler(tc.event, true)
		if name != &data.Handlers[tc.slot] || idx != nil {
			t.Errorf("event %d editor slot", tc.event)
		}
		name, idx = obj.ScriptHandler(tc.event, false)
		want := &buf[tc.word]
		if tc.event == 14 {
			want = &(*[193]int32)(unsafe.Pointer(&obj))[192]
		}
		if name != nil || idx != want {
			t.Errorf("event %d compiled index", tc.event)
		}
	}
	if n, i := obj.ScriptHandler(-1, true); n != nil || i != nil {
		t.Fatal("unknown event")
	}
	obj.Field189 = nil
	if n, i := obj.ScriptHandler(14, false); n != nil || i != nil {
		t.Fatal("no editor data")
	}
}
