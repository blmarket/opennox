package opennox

import (
	"bytes"
	"image"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestDialogPacket(t *testing.T) {
	var p dialogPacket
	p.init("abc", "Ω", 0x12345678, "", 7)
	want := [135]byte{byte(netmsg.MSG_DIALOG), 3, 'a', 'b', 'c', 34: 0xa9, 3, 98: 0x78, 0x56, 0x34, 0x12, 134: 7}
	copy(want[102:], "ShopKeeperPic")
	if !bytes.Equal(p.bytes(), want[:]) {
		t.Fatalf("dialog bytes %x", p.bytes())
	}
	p.init(strings.Repeat("x", 40), strings.Repeat("y", 40), 1, "npc", 2)
	b := p.bytes()
	if b[33] != 'x' || b[94] != 'y' || b[96] != 0 || b[97] != 0 || b[98] != 1 || string(b[102:106]) != "npc\x00" {
		t.Fatalf("dialog truncation %x", b)
	}
}

func TestJoinPacket(t *testing.T) {
	p := joinPacket{Op: 14, Class: 1, Field55: 2, NoSolo: 1}
	p.Name[49], p.Serial[23], p.Version[0], p.Field84[0], p.Field88[9] = 3, 4, 5, 6, 7
	want := [100]byte{2: 14, 53: 3, 54: 1, 55: 2, 79: 4, 80: 5, 84: 6, 97: 7, 98: 1}
	if !bytes.Equal(p.bytes(), want[:]) {
		t.Fatalf("join bytes %x", p.bytes())
	}
}

func TestExtensionPacket(t *testing.T) {
	var p extensionPacket
	p.init(9, 0x11223344)
	if !bytes.Equal(p.bytes(), []byte{0x3a, 0xf1, 9, 0, 0x44, 0x33, 0x22, 0x11}) {
		t.Fatalf("extension %x", p.bytes())
	}
	p.init(0, 1)
	p.Direction = 0x11
	if !bytes.Equal(p.bytes(), []byte{0x3a, 0xf1, 0, 0, 1, 0, 0, 0, 0x11}) {
		t.Fatalf("direction %x", p.bytes())
	}
}

func TestServerFilter(t *testing.T) {
	var f serverFilter
	if unsafe.Sizeof(f) != 48 || unsafe.Offsetof(f.Data) != 4 {
		t.Fatal("filter layout")
	}
	if err := f.parse("-1,1,2,3,4,5,6,7,8,9,10,11"); err != nil || f.Value != -1 || f.Data[10] != 11 {
		t.Fatalf("%+v %v", f, err)
	}
	if err := f.parse("5,3"); err != nil || f.Data != [11]int32{3} {
		t.Fatalf("%+v %v", f, err)
	}
	for _, v := range []string{"", "1,b", "1,2,3,4,5,6,7,8,9,10,11,12,13"} {
		if f.parse(v) == nil {
			t.Errorf("accepted %q", v)
		}
	}
}

func TestThingsBuffer(t *testing.T) {
	b, free := newThingsBuffer()
	defer free()
	if len(b) != 256*1024 || !bytes.Equal(b, make([]byte, len(b))) {
		t.Fatal("invalid scratch buffer")
	}
	b[len(b)-1] = 1
}

func TestTileLights(t *testing.T) {
	p := newTileLights()
	defer alloc.Free(p)
	p.Interpolated = [3]uint32{1, 2, 3}
	if got := p.fallback(); len(got) != 6 || [6]uint32(got) != [6]uint32{255, 255, 255, 1, 2, 3} {
		t.Fatal(got)
	}
}

func TestMapBounds(t *testing.T) {
	corners := [4]image.Point{{X: 0, Y: -4}, {X: -4, Y: 0}, {X: 4, Y: 0}, {X: 0, Y: 4}}
	if unsafe.Sizeof(corners) != 32 || unsafe.Sizeof(image.Rectangle{}) != 16 {
		t.Fatal("map layout")
	}
	for x := -5; x <= 5; x++ {
		for y := -5; y <= 5; y++ {
			point := image.Pt(x, y)
			want := x+y >= -4 && x+y <= 4 && x-y >= -4 && x-y <= 4
			if sub_4280E0(point, unsafe.Pointer(&corners)) != want {
				t.Errorf("wrong inclusion for %v", point)
			}
		}
	}
}

func TestSampleBuffers(t *testing.T) {
	var s legacy.AudioSample
	initSampleBuffers(&s)
	defer alloc.Free(s.Data1)
	defer alloc.Free(s.Data2)
	a, b := unsafe.Slice(s.Data1, 16384), unsafe.Slice(s.Data2, 16384)
	if a[0] != 0 || b[0] != 0 || a[16383] != 0 || b[16383] != 0 {
		t.Fatal("new buffers must be silent")
	}
	a[16383] = 17
	if b[16383] != 0 {
		t.Fatal("sample buffers overlap")
	}
}

func TestCoopSaveSlots(t *testing.T) {
	slots := newCoopSaveSlots()
	defer alloc.FreeSlice(slots)
	if len(slots) != 14 || slots[13].Flags != 0 {
		t.Fatal("save slot count or initialization")
	}
	slots[13].Flags = 0x1234
	if slots[0].Flags != 0 || uintptr(unsafe.Pointer(&slots[1]))-uintptr(unsafe.Pointer(&slots[0])) != 1280 {
		t.Fatal("save slot stride")
	}
}

func TestPointArgument(t *testing.T) {
	p := ntype.Point32{X: -30, Y: 42}
	if unsafe.Sizeof(p) != 8 || *(*[2]int32)(unsafe.Pointer(&p)) != [2]int32{-30, 42} {
		t.Fatal("point layout")
	}
}
