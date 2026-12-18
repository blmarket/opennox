package legacy

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func TestMapSpriteLayout(t *testing.T) {
	var d client.Drawable
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&d)), unsafe.Sizeof(d))
	for _, test := range []struct {
		off int
		ptr unsafe.Pointer
	}{
		{12, unsafe.Pointer(&d.PosVec.X)}, {16, unsafe.Pointer(&d.PosVec.Y)},
		{24, unsafe.Pointer(&d.TeamVal)}, {28, unsafe.Pointer(&d.TeamVal.ID)},
		{44, unsafe.Pointer(&d.Shape)}, {56, unsafe.Pointer(&d.Shape.Box.W)}, {60, unsafe.Pointer(&d.Shape.Box.H)},
		{108, unsafe.Pointer(&d.TypeIDVal)}, {112, unsafe.Pointer(&d.ObjClass)},
		{120, unsafe.Pointer(&d.ObjFlags)}, {128, unsafe.Pointer(&d.NetCode32)},
		{280, unsafe.Pointer(&d.Flags70Val)}, {299, unsafe.Pointer(&d.Field_74_4)},
		{432, unsafe.Pointer(&d.UnionDoor().Field_108_0)}, {433, unsafe.Pointer(&d.UnionDoor().Field_108_1)},
		{432, unsafe.Pointer(pressurePlateData(&d))}, {437, unsafe.Pointer(&pressurePlateData(&d)[5])},
		{432, unsafe.Pointer(teamBaseData(&d))}, {444, unsafe.Pointer(&teamBaseData(&d).Modifiers[3])},
		{448, unsafe.Pointer(&teamBaseData(&d).Field448)}, {450, unsafe.Pointer(&teamBaseData(&d).Field450)},
		{268, unsafe.Pointer(&lightAnimation(&d).Direction)},
	} {
		if test.ptr != unsafe.Pointer(&raw[test.off]) {
			t.Errorf("wrong field at %d", test.off)
		}
	}
	for i := 284; i < 296; i++ {
		raw[i] = 0xa5
	}
	prepareMapSprite(&d)
	if !bytes.Equal(raw[284:296], []byte{165, 165, 165, 165, 0, 0, 0, 0, 165, 165, 165, 165}) {
		t.Fatal(raw[284:296])
	}
	for bit := 0; bit < 32; bit++ {
		mask := uint32(1) << bit
		binary.LittleEndian.PutUint32(raw[120:], mask)
		d.Flags70Val = mask
		setMapAnimationFlags(&d, 0)
		setMapObjectFlags(&d, 0)
		if uint32(d.ObjFlags) != mask&0xEEBF7E9D || d.Flags70Val != mask&0xFFFFFFA1 {
			t.Fatal(bit)
		}
		setMapAnimationFlags(&d, mask)
		setMapObjectFlags(&d, mask)
		if uint32(d.ObjFlags) != mask || d.Flags70Val != mask {
			t.Fatal(bit)
		}
	}
}

func TestMapColorLightVersions(t *testing.T) {
	for _, v := range []int16{-1, 1, 2, 40, 41, 42, 61} {
		var d client.Drawable
		raw := unsafe.Slice((*byte)(unsafe.Pointer(&d)), unsafe.Sizeof(d))
		for i := 136; i < 276; i++ {
			raw[i] = 0xa5
		}
		want := bytes.Clone(raw)
		fields := [][2]int{{136, 4}, {140, 4}, {144, 4}, {148, 4}, {152, 12}, {164, 2}, {166, 2}, {168, 4}}
		if v >= 2 {
			fields = append(fields, [][2]int{{176, 2}, {178, 48}, {226, 16}, {242, 16}, {258, 2}, {260, 2}, {262, 2}, {264, 4}, {270, 2}, {272, 2}, {274, 1}}...)
			if v >= 42 {
				fields = append(fields, [2]int{172, 4})
			} else if v == 41 {
				fields = append(fields, [2]int{172, 1})
				clear(want[173:176])
			}
		} else {
			clear(want[176:178])
			clear(want[258:268])
			clear(want[270:272])
			want[274] = 0x80
		}
		next := byte(1)
		readColorLight(&d, v, func(p unsafe.Pointer, n uint32) {
			if len(fields) == 0 || fields[0][1] != int(n) {
				t.Fatalf("version %d unexpected read length %d", v, n)
			}
			off := fields[0][0]
			fields = fields[1:]
			b := unsafe.Slice((*byte)(p), n)
			for i := range b {
				b[i] = next
				want[off+i] = next
				next++
			}
		})
		if len(fields) != 0 || !bytes.Equal(want, raw) {
			t.Fatalf("version %d changed map layout", v)
		}
	}
}
func TestMapLightCounts(t *testing.T) {
	var d client.Drawable
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&d)), unsafe.Sizeof(d))
	for _, off := range []int{178, 179, 180, 184, 225, 226, 241, 257} {
		raw[off] = 1
	}
	if got := lightAnimation(&d).counts(); got != [3]byte{3, 2, 1} {
		t.Fatal(got)
	}
}
