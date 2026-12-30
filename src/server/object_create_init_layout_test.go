package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestObjectAndObjectTypeCreateInitLayout386(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 4 {
		t.Skip("386 layout test")
	}

	// Preserve alloc.ClassT[Object] comparability constraint.
	var _ alloc.ClassT[Object]

	var obj Object
	if got := unsafe.Sizeof(obj); got != 780 {
		t.Fatalf("Object size = %d, want 780", got)
	}
	if got := unsafe.Alignof(obj); got != 4 {
		t.Fatalf("Object align = %d, want 4", got)
	}
	if got := unsafe.Sizeof(obj.Init); got != 4 {
		t.Fatalf("Object.Init size = %d, want 4", got)
	}
	for name, tc := range map[string]struct {
		got  uintptr
		want uintptr
	}{
		"Field140":    {unsafe.Offsetof(obj.Field140), 560},
		"Init":        {unsafe.Offsetof(obj.Init), 688},
		"InitData":    {unsafe.Offsetof(obj.InitData), 692},
		"Collide":     {unsafe.Offsetof(obj.Collide), 696},
		"CollideData": {unsafe.Offsetof(obj.CollideData), 700},
	} {
		if tc.got != tc.want {
			t.Fatalf("Object.%s offset = %d, want %d", name, tc.got, tc.want)
		}
	}

	var typ ObjectType
	if got := unsafe.Sizeof(typ); got != 228 {
		t.Fatalf("ObjectType size = %d, want 228", got)
	}
	if got := unsafe.Alignof(typ); got != 4 {
		t.Fatalf("ObjectType align = %d, want 4", got)
	}
	if got := unsafe.Sizeof(typ.Init); got != 4 {
		t.Fatalf("ObjectType.Init size = %d, want 4", got)
	}
	if got := unsafe.Sizeof(typ.Create); got != 4 {
		t.Fatalf("ObjectType.Create size = %d, want 4", got)
	}
	for name, tc := range map[string]struct {
		got  uintptr
		want uintptr
	}{
		"Drop":         {unsafe.Offsetof(typ.Drop), 172},
		"Init":         {unsafe.Offsetof(typ.Init), 176},
		"InitData":     {unsafe.Offsetof(typ.InitData), 180},
		"InitDataSize": {unsafe.Offsetof(typ.InitDataSize), 184},
		"Pickup":       {unsafe.Offsetof(typ.Pickup), 188},
		"Xfer":         {unsafe.Offsetof(typ.Xfer), 216},
		"Create":       {unsafe.Offsetof(typ.Create), 220},
	} {
		if tc.got != tc.want {
			t.Fatalf("ObjectType.%s offset = %d, want %d", name, tc.got, tc.want)
		}
	}
}
