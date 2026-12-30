package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestObjectAndObjectTypeUseDropPickupLayout386(t *testing.T) {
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
	if got := unsafe.Sizeof(obj.Pickup); got != 4 {
		t.Fatalf("Object.Pickup size = %d, want 4", got)
	}
	if got := unsafe.Sizeof(obj.Drop); got != 4 {
		t.Fatalf("Object.Drop size = %d, want 4", got)
	}
	if got := unsafe.Sizeof(obj.Use); got != 4 {
		t.Fatalf("Object.Use size = %d, want 4", got)
	}
	for name, tc := range map[string]struct {
		got  uintptr
		want uintptr
	}{
		"Xfer":        {unsafe.Offsetof(obj.Xfer), 704},
		"Pickup":      {unsafe.Offsetof(obj.Pickup), 708},
		"Drop":        {unsafe.Offsetof(obj.Drop), 712},
		"Damage":      {unsafe.Offsetof(obj.Damage), 716},
		"DamageSound": {unsafe.Offsetof(obj.DamageSound), 720},
		"Death":       {unsafe.Offsetof(obj.Death), 724},
		"DeathData":   {unsafe.Offsetof(obj.DeathData), 728},
		"Use":         {unsafe.Offsetof(obj.Use), 732},
		"UseData":     {unsafe.Offsetof(obj.UseData), 736},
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
	if got := unsafe.Sizeof(typ.Drop); got != 4 {
		t.Fatalf("ObjectType.Drop size = %d, want 4", got)
	}
	if got := unsafe.Sizeof(typ.Pickup); got != 4 {
		t.Fatalf("ObjectType.Pickup size = %d, want 4", got)
	}
	if got := unsafe.Sizeof(typ.Use); got != 4 {
		t.Fatalf("ObjectType.Use size = %d, want 4", got)
	}
	for name, tc := range map[string]struct {
		got  uintptr
		want uintptr
	}{
		"DeathData":      {unsafe.Offsetof(typ.DeathData), 168},
		"Drop":           {unsafe.Offsetof(typ.Drop), 172},
		"Init":           {unsafe.Offsetof(typ.Init), 176},
		"InitData":       {unsafe.Offsetof(typ.InitData), 180},
		"InitDataSize":   {unsafe.Offsetof(typ.InitDataSize), 184},
		"Pickup":         {unsafe.Offsetof(typ.Pickup), 188},
		"Update":         {unsafe.Offsetof(typ.Update), 192},
		"UpdateData":     {unsafe.Offsetof(typ.UpdateData), 196},
		"UpdateDataSize": {unsafe.Offsetof(typ.UpdateDataSize), 200},
		"Use":            {unsafe.Offsetof(typ.Use), 204},
		"UseData":        {unsafe.Offsetof(typ.UseData), 208},
		"UseDataSize":    {unsafe.Offsetof(typ.UseDataSize), 212},
	} {
		if tc.got != tc.want {
			t.Fatalf("ObjectType.%s offset = %d, want %d", name, tc.got, tc.want)
		}
	}
}
