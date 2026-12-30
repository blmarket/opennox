package opennox

import (
	"bytes"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/legacy"
)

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
			if sub_4280E0(point, (*image.Point)(unsafe.Pointer(&corners))) != want {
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
