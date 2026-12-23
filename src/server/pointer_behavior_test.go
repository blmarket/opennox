package server

import (
	"testing"
	"unsafe"
)

func TestModifierColorIndexes(t *testing.T) {
	var m Modifier
	m.Effectiveness36 = 11
	m.Material40 = 22
	m.PriEnchant44 = 33
	m.SecEnchant48 = 44

	idx := m.ColorIndexes()
	want := [4]int32{11, 22, 33, 44}
	if *idx != want {
		t.Fatalf("ColorIndexes()=%v want %v", *idx, want)
	}

	// Writes through the returned array pointer must update the struct fields in place.
	idx[0] = 101
	idx[1] = 202
	idx[2] = 303
	idx[3] = 404
	if m.Effectiveness36 != 101 || m.Material40 != 202 || m.PriEnchant44 != 303 || m.SecEnchant48 != 404 {
		t.Fatalf("mutating ColorIndexes did not update Modifier fields: %+v", m)
	}
}

func TestInterfaceAddr(t *testing.T) {
	if got := interfaceAddr(nil); got != 0 {
		t.Fatalf("interfaceAddr(nil)=0x%x want 0", got)
	}
	var nilPtr *Object
	if got := interfaceAddr(nilPtr); got != 0 {
		t.Fatalf("interfaceAddr((*Object)(nil))=0x%x want 0", got)
	}
	var a, b Object
	gotA := interfaceAddr(&a)
	wantA := uintptr(unsafe.Pointer(&a))
	if gotA != wantA {
		t.Fatalf("interfaceAddr(&a)=0x%x want 0x%x", gotA, wantA)
	}
	gotB := interfaceAddr(&b)
	wantB := uintptr(unsafe.Pointer(&b))
	if gotB != wantB || gotA == gotB {
		t.Fatalf("interfaceAddr(&b)=0x%x want 0x%x", gotB, wantB)
	}
}
