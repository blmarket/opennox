package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestSaveRecordLayout(t *testing.T) {
	var d directoryEntry
	var p server.Player
	var j server.PlayerJournal
	var o server.Object
	if unsafe.Offsetof(d.Next) != 20 || unsafe.Offsetof(d.Name) != 24 || unsafe.Offsetof(d.Kind) != 95 || unsafe.Offsetof(d.Address) != 100 {
		t.Fatal("directory layout changed")
	}
	if unsafe.Offsetof(p.Field2096Buf) != 2096 || unsafe.Offsetof(p.Journal) != 3644 || unsafe.Offsetof(p.SaveNameBuf) != 4760 || unsafe.Offsetof(p.Field4792) != 4792 || unsafe.Offsetof(j.Next) != 64 || unsafe.Offsetof(j.Prev) != 68 || unsafe.Offsetof(j.Field3) != 72 || unsafe.Offsetof(o.BuffsDur) != 344 {
		t.Fatal("player save layout changed")
	}
}

func TestSaveMapNameWire(t *testing.T) {
	for n := uint16(0); n <= 32; n++ {
		p := server.Player{Field4792: 123}
		copy(p.SaveNameBuf[:], "abc")
		b := saveMapNameWire(&p, n)
		if n == 32 {
			if b != nil {
				t.Fatal("accepted unterminated name")
			}
			continue
		}
		if len(b) != int(n)*2 || !bytes.Equal(b[:min(len(b), 32)], p.SaveNameBuf[:min(len(b), 32)]) {
			t.Fatalf("name length %d", n)
		}
		for i := range b {
			b[i] = byte(i)
		}
		copy(p.SaveNameBuf[:], b)
		if p.Field4792 != 123 {
			t.Fatalf("adjacent field changed for length %d", n)
		}
	}
}

func TestSaveSectionPayload(t *testing.T) {
	for _, span := range []int{4, 5, 8, 11} {
		b := bytes.Repeat([]byte{0xaa}, span+7)
		payload := saveSectionPayload(b, span, 5)
		copy(payload, []byte{7, 8, 9})
		want := bytes.Repeat([]byte{0xaa}, len(b))
		copy(want, []byte{5, 0, 0, 0})
		copy(want[span-4:], []byte{3, 0, 0, 0})
		copy(want[span+4:], []byte{7, 8, 9})
		if !bytes.Equal(b, want) {
			t.Errorf("span %d got %x want %x", span, b, want)
		}
	}
}

func TestSavedPlayerInfo(t *testing.T) {
	var p server.Player
	info := (*savedPlayerInfo)(p.Info().C())
	if unsafe.Sizeof(*info) != 89 || unsafe.Alignof(*info) != 1 || unsafe.Offsetof(info.Values) != 50 || unsafe.Offsetof(info.Class) != 66 || unsafe.Offsetof(info.Female) != 67 || unsafe.Offsetof(info.Colors) != 68 || unsafe.Offsetof(info.Field2273) != 88 {
		t.Fatal("packed player info layout")
	}
	info.Class = 2
	info.Colors.Shoes2 = 7
	info.Field2273 = 9
	if p.Info().PlayerClass() != 2 || p.Info().Colors.Shoes2 != 7 || p.Info().Field2273 != 9 {
		t.Fatal("player information fields disagree")
	}
	if unsafe.Offsetof(p.SpellLvl) != 3696 || unsafe.Offsetof(p.Field4696) != 4696 || unsafe.Offsetof(p.NameFinal) != 4704 || unsafe.Offsetof(server.PlayerUpdateData{}.CurTraps) != 244 {
		t.Fatal("player save layout")
	}
}
