package legacy

import (
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
	"github.com/opennox/opennox/v1/server"
)

func TestColorSelectorWidget(t *testing.T) {
	raw, free := alloc.Make([]byte{}, 404)
	defer free()
	for i := range raw {
		raw[i] = 0xaa
	}
	for _, value := range []uint32{0x20002, 0x90001, 0x80000000, 0xffff0000, 0} {
		setSelectorValue((*nox_window)(unsafe.Pointer(&raw[0])), value)
		if binary.LittleEndian.Uint32(raw[32:]) != value || raw[31] != 0xaa || raw[36] != 0xaa {
			t.Fatalf("packed widget value %x", value)
		}
	}
	var info server.PlayerInfo
	b := unsafe.Slice((*byte)(info.C()), unsafe.Sizeof(info))
	for i := range b {
		b[i] = byte(i)
	}
	c := &info.Colors
	if info.PlayerClass() != 66 || unsafe.Pointer(&c.Hair) != unsafe.Pointer(&b[68]) || unsafe.Pointer(&c.Skin) != unsafe.Pointer(&b[71]) || unsafe.Pointer(&c.Mustache) != unsafe.Pointer(&b[74]) || unsafe.Pointer(&c.Goatee) != unsafe.Pointer(&b[77]) || unsafe.Pointer(&c.Beard) != unsafe.Pointer(&b[80]) || [5]byte{c.Pants, c.Shirt1, c.Shirt2, c.Shoes1, c.Shoes2} != [5]byte{83, 84, 85, 86, 87} {
		t.Fatal("selector color layout")
	}
	var vol timer.Timer
	if unsafe.Offsetof(vol.Current) != 4 {
		t.Fatal("volume timer offset")
	}
}

func TestDrawableEffectFields(t *testing.T) {
	var d client.Drawable
	b := unsafe.Slice((*byte)(unsafe.Pointer(&d)), unsafe.Sizeof(d))
	for i := 432; i < 452; i++ {
		b[i] = byte(i)
	}
	b[104], b[105], b[106], b[107], b[297] = 1, 2, 3, 4, 5
	orb := (*orbAnimation)(unsafe.Pointer(&d.Union))
	if orb.TargetX != binary.LittleEndian.Uint16(b[432:]) || orb.TargetY != binary.LittleEndian.Uint16(b[434:]) || orb.Speed != b[443] || orb.Radius != b[444] || orb.Period != b[445] || orb.Remaining != b[446] {
		t.Fatal("orb union layout")
	}
	fx := d.UnionEffect()
	for off, p := range map[int]*uint32{32: &d.Field_8, 36: &d.Field_9, 276: &d.AnimInd, 316: &d.AnimStart, 432: &fx.Field_108, 436: &fx.Field_109, 440: &fx.Field_110, 444: &fx.Field_111, 448: &fx.Field_112} {
		if unsafe.Pointer(p) != unsafe.Pointer(&b[off]) {
			t.Fatalf("effect field offset %d", off)
		}
	}
	if d.AnimDir != b[297] || d.ZVal != binary.LittleEndian.Uint16(b[104:]) || d.ZVal2 != binary.LittleEndian.Uint16(b[106:]) {
		t.Fatal("drawable position layout")
	}
}
