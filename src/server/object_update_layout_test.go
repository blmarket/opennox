package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestObjectAndObjectTypeUpdateLayout386(t *testing.T) {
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
	if got := unsafe.Sizeof(obj.Update); got != 4 {
		t.Fatalf("Object.Update size = %d, want 4", got)
	}
	for name, tc := range map[string]struct {
		got  uintptr
		want uintptr
	}{
		"Use":          {unsafe.Offsetof(obj.Use), 732},
		"UseData":      {unsafe.Offsetof(obj.UseData), 736},
		"Field185":     {unsafe.Offsetof(obj.Field185), 740},
		"Update":       {unsafe.Offsetof(obj.Update), 744},
		"UpdateData":   {unsafe.Offsetof(obj.UpdateData), 748},
		"Field188":     {unsafe.Offsetof(obj.Field188), 752},
		"Field189":     {unsafe.Offsetof(obj.Field189), 756},
		"ScriptVars":   {unsafe.Offsetof(obj.ScriptVars), 760},
		"ScriptPickup": {unsafe.Offsetof(obj.ScriptPickup), 764},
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
	if got := unsafe.Sizeof(typ.Update); got != 4 {
		t.Fatalf("ObjectType.Update size = %d, want 4", got)
	}
	for name, tc := range map[string]struct {
		got  uintptr
		want uintptr
	}{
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
		"Xfer":           {unsafe.Offsetof(typ.Xfer), 216},
		"Create":         {unsafe.Offsetof(typ.Create), 220},
	} {
		if tc.got != tc.want {
			t.Fatalf("ObjectType.%s offset = %d, want %d", name, tc.got, tc.want)
		}
	}
}
