package server

import (
	"github.com/opennox/libs/types"

	"testing"
	"unsafe"
)

func TestPathIndexStride(t *testing.T) {
	var offsets [9]types.Pointf
	var paths serverAIPaths
	paths.mapIndexGen = 22
	obj := Object{ObjClass: 8, CollideP1: types.Pointf{X: 23, Y: 46}, CollideP2: types.Pointf{X: 46, Y: 46}}
	obj.Shape.Kind = 2
	obj.Shape.Circle.R2 = 10000
	paths.MapIndex(1, 2).Flags8 = 4
	paths.indexObject(&obj, &offsets)
	if paths.MapIndex(1, 2).Flags8 != 0x304 || paths.MapIndex(1, 3).Flags8 != 0x300 || paths.MapIndex(1, 3).IndexGen4 != 22 || paths.MapIndex(2, 2).Flags8 != 0 {
		t.Fatal("incorrect grid stride or mask")
	}
	obj.ObjFlags = 0x10
	paths.ResetIndex()
	paths.indexObject(&obj, &offsets)
	if paths.MapIndex(1, 2).Flags8 != 0x100 {
		t.Fatal(paths.MapIndex(1, 2))
	}
	obj.ObjClass = 0x2000
	paths.ResetIndex()
	paths.indexObject(&obj, &offsets)
	if paths.MapIndex(1, 2).Flags8 != 0x400 {
		t.Fatal(paths.MapIndex(1, 2))
	}
	obj.ObjClass = 0x10008
	obj.PosVec = types.Pointf{X: 46, Y: 46}
	obj.NewPos = obj.PosVec
	obj.Shape.Circle.R = 2
	obj.Shape.Circle.R2 = 4
	obj.UpdateCollider(obj.PosVec)
	shape, a, b := obj.Shape, obj.CollideP1, obj.CollideP2
	paths.indexObject(&obj, &offsets)
	if obj.Shape != shape || obj.CollideP1 != a || obj.CollideP2 != b {
		t.Fatal("expanded shape leaked")
	}
}

func TestPathStatusByte(t *testing.T) {
	ud := MonsterUpdateData{Field71: 0x123456ff}
	ud.SetPathStatus(1)
	if unsafe.Offsetof(ud.Field71) != 284 || ud.Field71 != 0x12345601 {
		t.Fatal(ud.Field71)
	}
}
