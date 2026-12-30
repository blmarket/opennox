package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestObjectAndObjectTypeDamageDeathLayout386(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 4 {
		t.Skip("386 layout test")
	}

	// Preserve alloc.ClassT[Object] comparability constraint.
	var _ alloc.ClassT[Object]

	var obj Object
	if got := unsafe.Sizeof(obj); got != 780 {
		t.Fatalf("Object size = %d, want 780", got)
	}
	if got := unsafe.Sizeof(obj.Damage); got != 4 {
		t.Fatalf("Object.Damage size = %d, want 4", got)
	}
	if got := unsafe.Sizeof(obj.DamageSound); got != 4 {
		t.Fatalf("Object.DamageSound size = %d, want 4", got)
	}
	if got := unsafe.Sizeof(obj.Death); got != 4 {
		t.Fatalf("Object.Death size = %d, want 4", got)
	}
	for name, tc := range map[string]struct {
		got  uintptr
		want uintptr
	}{
		"Drop":        {unsafe.Offsetof(obj.Drop), 712},
		"Damage":      {unsafe.Offsetof(obj.Damage), 716},
		"DamageSound": {unsafe.Offsetof(obj.DamageSound), 720},
		"Death":       {unsafe.Offsetof(obj.Death), 724},
		"DeathData":   {unsafe.Offsetof(obj.DeathData), 728},
		"Use":         {unsafe.Offsetof(obj.Use), 732},
	} {
		if tc.got != tc.want {
			t.Fatalf("Object.%s offset = %d, want %d", name, tc.got, tc.want)
		}
	}

	var typ ObjectType
	if got := unsafe.Sizeof(typ); got != 228 {
		t.Fatalf("ObjectType size = %d, want 228", got)
	}
	if got := unsafe.Sizeof(typ.Damage); got != 4 {
		t.Fatalf("ObjectType.Damage size = %d, want 4", got)
	}
	if got := unsafe.Sizeof(typ.DamageSound); got != 4 {
		t.Fatalf("ObjectType.DamageSound size = %d, want 4", got)
	}
	if got := unsafe.Sizeof(typ.Death); got != 4 {
		t.Fatalf("ObjectType.Death size = %d, want 4", got)
	}
	for name, tc := range map[string]struct {
		got  uintptr
		want uintptr
	}{
		"CollideDataSize": {unsafe.Offsetof(typ.CollideDataSize), 152},
		"Damage":          {unsafe.Offsetof(typ.Damage), 156},
		"DamageSound":     {unsafe.Offsetof(typ.DamageSound), 160},
		"Death":           {unsafe.Offsetof(typ.Death), 164},
		"DeathData":       {unsafe.Offsetof(typ.DeathData), 168},
		"Drop":            {unsafe.Offsetof(typ.Drop), 172},
	} {
		if tc.got != tc.want {
			t.Fatalf("ObjectType.%s offset = %d, want %d", name, tc.got, tc.want)
		}
	}
}
