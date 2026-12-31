package memmap

import (
	"math"
	"sync/atomic"
	"testing"
	"unsafe"
)

func isolateMemmap(t *testing.T) {
	t.Helper()
	origBlobs := blobs
	origVars := variables
	origSorted := varsSorted
	origCheck := atomic.LoadUint32(&runtimeCheck)

	blobs = nil
	variables = nil
	varsSorted = false
	atomic.StoreUint32(&runtimeCheck, 0)

	t.Cleanup(func() {
		blobs = origBlobs
		variables = origVars
		varsSorted = origSorted
		atomic.StoreUint32(&runtimeCheck, origCheck)
	})
}

func mustPanic(t *testing.T, name string, fn func()) (recovered any) {
	t.Helper()
	defer func() {
		recovered = recover()
		if recovered == nil {
			t.Fatalf("%s: expected panic, got none", name)
		}
	}()
	fn()
	return nil
}

func TestDifferentialBlobsRegistrationAndLookup(t *testing.T) {
	isolateMemmap(t)

	// Register out of order; duplicate RegisterBlob is ignored.
	RegisterBlob(0x2000, "b2", 16)
	RegisterBlob(0x1000, "b1", 8)
	RegisterBlob(0x1000, "b1_dup", 32)

	gotBlobs := Blobs()
	if len(gotBlobs) != 2 || gotBlobs[0].Addr != 0x1000 || gotBlobs[0].Name != "b1" || gotBlobs[1].Addr != 0x2000 {
		t.Fatalf("unexpected Blobs() = %+v", gotBlobs)
	}

	// Blob.Contains boundary checks (including zero-size blob).
	zeroBlob := &Blob{Addr: 0x3000, Size: 0}
	if zeroBlob.Contains(0x2fff) || !zeroBlob.Contains(0x3000) || zeroBlob.Contains(0x3001) {
		t.Fatalf("zeroBlob.Contains boundary mismatch")
	}
	b1 := BlobByAddr(0x1000)
	if b1 == nil || b1.Contains(0x0fff) || !b1.Contains(0x1000) || !b1.Contains(0x1007) || b1.Contains(0x1008) {
		t.Fatalf("b1.Contains boundary mismatch")
	}
	if BlobByAddr(0x9999) != nil {
		t.Fatalf("expected nil BlobByAddr for unmapped addr")
	}

	// ContainsPtr on blob without Data returns (0, false).
	backing := make([]byte, 64)
	if off, ok := b1.ContainsPtr(unsafe.Pointer(&backing[16])); ok || off != 0 {
		t.Fatalf("empty-Data ContainsPtr = (%d, %v), want (0, false)", off, ok)
	}

	// RegisterBlobData: replace existing 0x2000 and add new 0x0800 out of order.
	data2000 := backing[16:32]
	data2000[0] = 0x42
	RegisterBlobData(0x2000, "b2_data", data2000)
	data0800 := make([]byte, 16)
	RegisterBlobData(0x0800, "b0_data", data0800)

	gotBlobs = Blobs()
	if len(gotBlobs) != 3 || gotBlobs[0].Addr != 0x0800 || gotBlobs[1].Addr != 0x1000 || gotBlobs[2].Addr != 0x2000 {
		t.Fatalf("Blobs() after RegisterBlobData = %+v", gotBlobs)
	}
	if gotBlobs[2].Name != "b2_data" || gotBlobs[2].Initial[0] != 0x42 {
		t.Fatalf("RegisterBlobData did not replace or snapshot Initial: %+v", gotBlobs[2])
	}

	// ContainsPtr and BlobByPtr: before, inside, and after data slice.
	b2 := BlobByAddr(0x2000)
	if off, ok := b2.ContainsPtr(unsafe.Pointer(&backing[0])); ok || off != 0 {
		t.Fatalf("ptr before slice = (%d, %v), want (0, false)", off, ok)
	}
	if off, ok := b2.ContainsPtr(unsafe.Pointer(&backing[32])); ok || off != 0 {
		t.Fatalf("ptr past slice = (%d, %v), want (0, false)", off, ok)
	}
	if gotB, off := BlobByPtr(unsafe.Pointer(&backing[21])); gotB != b2 || off != 5 {
		t.Fatalf("BlobByPtr(inside) = (%v, %d), want (b2, 5)", gotB, off)
	}
	if gotB, off := BlobByPtr(unsafe.Pointer(&backing[0])); gotB != nil || off != 0 {
		t.Fatalf("BlobByPtr(outside) = (%v, %d), want (nil, 0)", gotB, off)
	}

	// RelativeAddr inside and outside blobs.
	if base, off := RelativeAddr(0x2005); base != 0x2000 || off != 5 {
		t.Fatalf("RelativeAddr(0x2005) = (0x%X, %d), want (0x2000, 5)", base, off)
	}
	if base, off := RelativeAddr(0x9999); base != 0x9999 || off != 0 {
		t.Fatalf("RelativeAddr(0x9999) = (0x%X, %d), want (0x9999, 0)", base, off)
	}
}

func TestDifferentialVariablesRegistrationAndLookup(t *testing.T) {
	isolateMemmap(t)

	RegisterBlobData(0x1000, "main", make([]byte, 64))

	// Register out of order using both RegisterVariable and RegisterVariableOff.
	RegisterVariableOff(0x1000, 32, 8, "v_hi", nil)
	RegisterVariable(0x1008, 4, "v_lo", nil)

	vars := Variables()
	if len(vars) != 2 || vars[0].Name != "v_lo" || vars[1].Name != "v_hi" {
		t.Fatalf("Variables() = %+v", vars)
	}
	// Second call hits varsSorted == true fast path.
	vars2 := Variables()
	if len(vars2) != 2 || vars2[0].Addr != 0x1008 {
		t.Fatalf("cached Variables() = %+v", vars2)
	}

	// Variable.Contains and Variable.Blob.
	v := &vars[0]
	if v.Contains(0x1007) || !v.Contains(0x1008) || !v.Contains(0x100b) || v.Contains(0x100c) {
		t.Fatalf("Variable.Contains boundary mismatch for %+v", v)
	}
	if v.Blob() == nil || v.Blob().Addr != 0x1000 {
		t.Fatalf("Variable.Blob() = %v, want 0x1000", v.Blob())
	}

	// VariableByAddr: before first, exact, inside, gap, past last.
	if VariableByAddr(0x1000) != nil {
		t.Fatalf("expected nil before first variable")
	}
	if got := VariableByAddr(0x1008); got == nil || got.Name != "v_lo" {
		t.Fatalf("VariableByAddr(0x1008) = %+v, want v_lo", got)
	}
	if got := VariableByAddr(0x100a); got == nil || got.Name != "v_lo" {
		t.Fatalf("VariableByAddr(0x100a) = %+v, want v_lo", got)
	}
	if VariableByAddr(0x1010) != nil {
		t.Fatalf("expected nil in gap between variables")
	}
	if got := VariableByAddr(0x1027); got == nil || got.Name != "v_hi" {
		t.Fatalf("VariableByAddr(0x1027) = %+v, want v_hi", got)
	}
	if VariableByAddr(0x1028) != nil {
		t.Fatalf("expected nil past last variable")
	}
}

func TestDifferentialPtrSliceTypedAccessAndString(t *testing.T) {
	isolateMemmap(t)

	// Panics when no blobs are defined.
	mustPanic(t, "Ptr(empty)", func() { Ptr(0x1000) })
	mustPanic(t, "Slice(empty)", func() { Slice(0x1000, 0) })

	const base = uintptr(0x4000)
	buf := make([]byte, 128)
	RegisterBlobData(base, "typed", buf)

	// Panics for unmatched blob address and out-of-bounds offset.
	mustPanic(t, "Ptr(unmatched)", func() { Ptr(0x9000) })
	mustPanic(t, "Slice(unmatched)", func() { Slice(0x9000, 0) })
	mustPanic(t, "Slice(oob)", func() { Slice(base, 128) })

	// Direct Ptr / PtrSize / PtrOff / PtrSizeOff consistency.
	if Ptr(base+8) != PtrSize(base+8, 4) || PtrOff(base, 8) != Ptr(base+8) {
		t.Fatalf("Ptr / PtrSize / PtrOff mismatch")
	}

	// Write via Ptr* helpers and read back via value helpers.
	targetVal := 123
	*PtrPtr(base, 0) = unsafe.Pointer(&targetVal)
	if *PtrPtr(base, 0) != unsafe.Pointer(&targetVal) {
		t.Fatalf("PtrPtr round-trip failed")
	}

	*PtrT[uint32](base, 16) = 0x11223344
	if Uint32(base, 16) != 0x11223344 {
		t.Fatalf("PtrT/Uint32 = 0x%X", Uint32(base, 16))
	}

	*PtrUint8(base, 20) = 0xfe
	if Uint8(base, 20) != 0xfe {
		t.Fatalf("Uint8 = 0x%X", Uint8(base, 20))
	}
	*PtrInt8(base, 21) = -17
	if Int8(base, 21) != -17 {
		t.Fatalf("Int8 = %d", Int8(base, 21))
	}
	*PtrUint16(base, 22) = 0xabcd
	if Uint16(base, 22) != 0xabcd {
		t.Fatalf("Uint16 = 0x%X", Uint16(base, 22))
	}
	*PtrInt16(base, 24) = -12345
	if Int16(base, 24) != -12345 {
		t.Fatalf("Int16 = %d", Int16(base, 24))
	}
	*PtrUint32(base, 28) = 0xdeadbeef
	if Uint32(base, 28) != 0xdeadbeef {
		t.Fatalf("Uint32 = 0x%X", Uint32(base, 28))
	}
	*PtrInt32(base, 32) = -123456789
	if Int32(base, 32) != -123456789 {
		t.Fatalf("Int32 = %d", Int32(base, 32))
	}
	*PtrUint64(base, 40) = 0x0102030405060708
	if Uint64(base, 40) != 0x0102030405060708 {
		t.Fatalf("Uint64 = 0x%X", Uint64(base, 40))
	}
	*PtrInt64(base, 48) = -98765432101234
	if Int64(base, 48) != -98765432101234 {
		t.Fatalf("Int64 = %d", Int64(base, 48))
	}
	*PtrFloat32(base, 56) = 3.25
	if Float32(base, 56) != 3.25 {
		t.Fatalf("Float32 = %v", Float32(base, 56))
	}
	*PtrFloat64(base, 64) = math.Pi
	if Float64(base, 64) != math.Pi {
		t.Fatalf("Float64 = %v", Float64(base, 64))
	}

	// String: valid zero-terminated string and panic on non-terminated buffer.
	copy(buf[80:], []byte("opennox\x00trailing"))
	if got := String(base, 80); got != "opennox" {
		t.Fatalf("String = %q, want %q", got, "opennox")
	}

	noZero := []byte{'a', 'b', 'c', 'd'}
	RegisterBlobData(0x5000, "nozero", noZero)
	mustPanic(t, "String(non-zero-terminated)", func() {
		_ = String(0x5000, 0)
	})
}

func TestDifferentialRuntimeChecksAndValidateZeros(t *testing.T) {
	isolateMemmap(t)

	const base = uintptr(0x6000)
	data := make([]byte, 32)
	RegisterBlobData(base, "checked", data)
	RegisterVariableOff(base, 8, 4, "extracted_var", nil)

	// ValidateZeros succeeds while data matches Initial.
	ValidateZeros()

	// Runtime checks enabled: non-variable addr succeeds, variable addr panics in both Ptr and Slice.
	SetRuntimeChecks(true)
	if Ptr(base+0) == nil || len(Slice(base, 0)) != 32 {
		t.Fatalf("non-variable access failed with runtime checks enabled")
	}
	mustPanic(t, "Ptr(intersecting)", func() { Ptr(base + 10) })
	mustPanic(t, "Slice(intersecting)", func() { Slice(base, 8) })

	// Disabling runtime checks allows access again.
	SetRuntimeChecks(false)
	*PtrUint32(base, 8) = 0xCAFEBABE

	// Now ValidateZeros detects the modified variable bytes and panics.
	mustPanic(t, "ValidateZeros(dirty)", func() {
		ValidateZeros()
	})
}
