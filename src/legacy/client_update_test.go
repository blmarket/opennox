package legacy

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func TestClientUpdateFields(t *testing.T) {
	b := []byte{0xff, 0, 0x80, 0xff, 0xff, 0xff, 0x7f, 0, 0x80, 0x80, 0x7f}
	r := clientUpdate{data: &b[0]}
	if r.next() != 0xff || r.point(false) != image.Pt(32768, 65535) || r.point(true) != image.Pt(32767, -32768) || r.delta() != image.Pt(-128, 127) || r.used != len(b) {
		t.Fatal(r.used)
	}
	for i, want := range []byte{0, 1, 2, 3, 5, 6, 7, 8} {
		if updateDirection(byte(i<<4)|0x8f) != want {
			t.Fatal(i)
		}
	}
	d := client.Drawable{AnimInd: 3, AnimStart: 11}
	updateAnimation(&d, 3, 21)
	if d.AnimStart != 11 {
		t.Fatal("unchanged animation restarted")
	}
	updateAnimation(&d, 4, 22)
	if d.AnimStart != 22 || d.AnimInd != 4 {
		t.Fatal("animation did not change")
	}
}
func TestClientUpdateQueueLayout(t *testing.T) {
	var q queuedPacket
	var m sequenceMessage
	if unsafe.Offsetof(q.Seq) != 8 || unsafe.Offsetof(q.Ticks) != 16 || unsafe.Offsetof(q.Size) != 24 || unsafe.Offsetof(q.Payload) != 32 || unsafe.Offsetof(m.Seq) != 1 || unsafe.Offsetof(m.Size) != 3 || unsafe.Offsetof(m.Payload) != 4 {
		t.Fatal("sequence queue layout")
	}
}
