package legacy

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
)

func TestInventoryCellIDs(t *testing.T) {
	var c nativeInventoryCell
	if unsafe.Sizeof(c) != 148 || unsafe.Offsetof(c.field_0) != 0 || unsafe.Offsetof(c.field_132) != 132 || unsafe.Offsetof(c.field_136) != 136 || unsafe.Offsetof(c.field_140) != 140 {
		t.Fatal("inventory cell layout changed")
	}
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&c)), unsafe.Sizeof(c))
	c.field_132 = 99
	ids := inventoryCellIDs(&c)
	for i := range ids {
		ids[i] = uint32(i + 1)
		if binary.LittleEndian.Uint32(raw[4+i*4:]) != uint32(i+1) {
			t.Fatalf("ID slot %d", i)
		}
	}
	if c.field_132 != 99 || c.field_0 != nil {
		t.Fatal("inventory IDs changed adjacent fields")
	}
}

func TestEquippedItemData(t *testing.T) {
	var src, dst client.Drawable
	a := unsafe.Slice((*byte)(unsafe.Pointer(&src)), unsafe.Sizeof(src))
	b := unsafe.Slice((*byte)(unsafe.Pointer(&dst)), unsafe.Sizeof(dst))
	for i := 432; i < 456; i++ {
		a[i] = byte(i)
	}
	src.Field_73_1, src.Field_73_2 = 10, 11
	dst.ObjFlags = 1
	before := bytes.Clone(b)
	initInventoryDrawable(&dst, &src)
	copy(before[432:456], a[432:456])
	binary.LittleEndian.PutUint16(before[292:], 10)
	binary.LittleEndian.PutUint16(before[294:], 11)
	binary.LittleEndian.PutUint32(before[120:], 0x40000001)
	if !bytes.Equal(b, before) {
		t.Fatal("equipped item copy changed unexpected bytes")
	}
	if unsafe.Offsetof(dst.Weight) != 298 || unsafe.Offsetof(dst.NetCode32) != 128 || unsafe.Offsetof(dst.NextPtr) != 368 || unsafe.Offsetof(dst.PosVec) != 12 || unsafe.Offsetof(dst.TypeIDVal) != 108 || unsafe.Offsetof(dst.ObjClass) != 112 || unsafe.Offsetof(dst.ObjSubClass) != 116 {
		t.Fatal("drawable layout changed")
	}
}

func TestInventoryModifierLayout(t *testing.T) {
	var m server.Modifier
	var e server.ModifierEff
	var p server.Player
	if unsafe.Offsetof(m.Classes62) != 62 || unsafe.Offsetof(m.TypeInd) != 4 || unsafe.Offsetof(m.DamageMin72) != 72 || unsafe.Offsetof(m.DamageCoeffOrArmor64) != 64 || unsafe.Offsetof(e.Attack40) != 40 || unsafe.Offsetof(e.Defend76) != 76 || unsafe.Offsetof(e.IdentDesc16) != 16 || unsafe.Offsetof(p.Field3652) != 3652 {
		t.Fatal("modifier layout changed")
	}
	b := unsafe.Slice((*byte)(unsafe.Pointer(&p)), unsafe.Sizeof(p))
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(b[2235+4*i:], uint32(i+1))
	}
	info := p.Info()
	if info.Field2235() != 1 || info.Field2239() != 2 || info.Field2243() != 3 || info.Field2247() != 4 {
		t.Fatal("player stats layout changed")
	}
}
