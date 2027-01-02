package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func TestTilePixelsCircularCopy(t *testing.T) {
	for _, start := range []int{0, 4, 6, 8, 12, -2} {
		buf := make(tilePixels, 8)
		buf.drawRuns(spriteRuns{2, 2, 1, 2, 3, 4}, start, 8, 2, 1)
		want := make([]byte, 8)
		for i := 0; i < 4; i++ {
			want[(start+i+8)%8] = byte(i + 1)
		}
		if !bytes.Equal(buf, want) {
			t.Errorf("at %d got %v want %v", start, buf, want)
		}
	}
	buf := make(tilePixels, 16)
	buf.drawRuns(spriteRuns{1, 1, 0x12, 1, 5, 6, 2, 2, 1, 2, 3, 4}, 0, 8, 2, 2)
	if !bytes.Equal(buf, []byte{0, 0, 5, 6, 0, 0, 0, 0, 1, 2, 3, 4, 0, 0, 0, 0}) {
		t.Fatal(buf)
	}
}

func TestSpriteRunsClipping(t *testing.T) {
	data := spriteRuns{1, 2, 2, 3, 1, 0, 2, 0, 3, 0, 1, 2}
	for left := 0; left < 7; left++ {
		for width := 1; width <= 7-left; width++ {
			runs := data
			dst := make([]uint16, width)
			_, ok := runs.drawEdgeRow(dst, 7, left, func(out, in []uint16, x int) {
				if x != max(2, left) {
					t.Errorf("wrong shading position %d", x)
				}
				copy(out, in)
			})
			if !ok || len(runs) != 0 {
				t.Fatal("did not consume row")
			}
			for i, v := range dst {
				want := []uint16{0, 0, 1, 2, 3, 0, 0}[left+i]
				if v != want {
					t.Fatalf("left %d width %d at %d got %d want %d", left, width, i, v, want)
				}
			}
		}
	}
	for _, r := range []spriteRuns{{1}, {1, 0}, {2, 2, 1}, {1, 8}} {
		if _, ok := r.drawEdgeRow(nil, 7, 0, nil); ok {
			t.Fatalf("accepted malformed run %v", r)
		}
	}
}

func TestSpriteRunsDrawableLayout(t *testing.T) {
	var d client.Drawable
	if unsafe.Offsetof(d.DrawFuncPtr) != 300 || unsafe.Offsetof(d.DrawData) != 304 || unsafe.Offsetof(d.AnimFrameSlave) != 308 || unsafe.Offsetof(d.Field_86) != 344 || unsafe.Offsetof(d.AnimInd) != 276 || unsafe.Offsetof(d.ZVal) != 104 || unsafe.Offsetof(d.ZVal2) != 106 || unsafe.Offsetof(d.ZSizeMin) != 96 || unsafe.Offsetof(d.ZSizeMax) != 100 {
		t.Fatal("drawable layout changed")
	}
	box := unsafe.Offsetof(d.Shape) + unsafe.Offsetof(d.Shape.Box)
	if box+unsafe.Offsetof(d.Shape.Box.LeftBottom2) != 72 || box+unsafe.Offsetof(d.Shape.Box.LeftTop2) != 76 || box+unsafe.Offsetof(d.Shape.Box.RightTop) != 80 || box+unsafe.Offsetof(d.Shape.Box.RightBottom) != 84 {
		t.Fatal("cursor bounds layout changed")
	}
	w, h, x, y := spriteGeometry([]byte{3, 0, 0, 0, 2, 0, 0, 0, 255, 255, 255, 255, 1, 0, 0, 0})
	if w != 3 || h != 2 || x != -1 || y != 1 {
		t.Fatal(w, h, x, y)
	}
}

func TestTileRecordLayout(t *testing.T) {
	var e tileEdgeDef
	var c floorCell
	if unsafe.Sizeof(e) != 60 || unsafe.Offsetof(e.Images) != 32 || unsafe.Offsetof(e.Variants) != 44 || unsafe.Offsetof(e.First) != 46 || unsafe.Offsetof(e.Width) != 52 || unsafe.Offsetof(e.Frames) != 54 || unsafe.Offsetof(e.Field57) != 57 {
		t.Fatal("tile edge layout changed")
	}
	if unsafe.Sizeof(c) != 44 || unsafe.Offsetof(c.First) != 4 || unsafe.Offsetof(c.Second) != 24 || unsafe.Offsetof(c.First.Image) != 4 || unsafe.Offsetof(c.First.Edges) != 16 || unsafe.Sizeof(tileEdgeRef{}) != 16 {
		t.Fatal("floor cell or edge reference layout changed")
	}
}

func TestTexturedRows(t *testing.T) {
	var starts, offsets, sizes [46]uint32
	starts[1], offsets[1], sizes[1], sizes[2] = 1, 1, 3, 1
	buf := make(tilePixels, 12)
	base := []byte{0, 0, 1, 2, 3, 4, 5, 6, 7, 8}
	mask := []byte{1, 2, 1, 1, 2, 1, 9, 10, 3, 1, 3, 1}
	if got := buf.texturedRows(mask, base, 1, 6, 1, &starts, &offsets, &sizes); got != 3 || !bytes.Equal(buf, []byte{10, 7, 8, 0, 0, 0, 0, 0, 0, 0, 0, 9}) {
		t.Fatalf("end %d, pixels %v", got, buf)
	}
	for _, bad := range [][]byte{nil, {1, 46}, {1, 1, 2, 0}, {1, 1, 3, 4}, {1, 1, 2, 1, 9}} {
		if got := buf.texturedRows(bad, base, 1, 6, 1, &starts, &offsets, &sizes); got != 0 {
			t.Errorf("invalid mask %v returned %d", bad, got)
		}
	}
}

func TestSignedEdgeSize(t *testing.T) {
	sine := cmemmap(0x85B3FC, 12260, 16384).restored(t)
	sine.set32(16384-60+52, 0x12340703)
	sine.set32(16384-1800+52, 0x56780204)
	if w, h := edgeSize(-1); w != 3 || h != 7 {
		t.Fatalf("edge -1 dimensions %d x %d", w, h)
	}
	if w, h := edgeSize(-30); w != 4 || h != 2 {
		t.Fatalf("edge -30 dimensions %d x %d", w, h)
	}
	if w, h := edgeSize(-1000); w != 0 || h != 0 {
		t.Fatal("edge outside the mapped tables")
	}
}

func TestClearMissingFloorTiles(t *testing.T) {
	const pitch = 96 * 2
	const size = 92 * pitch
	for _, start := range []int{0, size - 23*pitch - 42} {
		for flags := byte(0); flags <= 3; flags++ {
			buf := tilePixels(bytes.Repeat([]byte{0xab}, size))
			want := bytes.Clone(buf)
			// Use the flat renderer as a reference, then wrap its output.
			flat := bytes.Clone(buf)
			if flags&1 == 0 {
				flatTile(flat[23*2:], nil, pitch, 0)
			}
			if flags&2 == 0 {
				flatTile(flat[23*pitch:], nil, pitch, 0)
			}
			for i, v := range flat {
				want[(start+i)%size] = v
			}
			buf.clearMissingTiles(flags, start, pitch)
			if !bytes.Equal(buf, want) {
				t.Errorf("incorrect floor pixels at start %d, flags %d", start, flags)
			}
		}
	}
}
