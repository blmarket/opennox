package blobdata

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func saveAndRestoreBlobs(t *testing.T, addrs ...uintptr) {
	t.Helper()
	type savedBlob struct {
		blob    *memmap.Blob
		data    []byte
		initial []byte
		size    uintptr
	}
	saved := make([]savedBlob, 0, len(addrs))
	for _, addr := range addrs {
		b := memmap.BlobByAddr(addr)
		if b == nil {
			t.Fatalf("blob 0x%X not registered", addr)
		}
		saved = append(saved, savedBlob{
			blob:    b,
			data:    b.Data,
			initial: b.Initial,
			size:    b.Size,
		})
	}
	t.Cleanup(func() {
		for _, s := range saved {
			s.blob.Data = s.data
			s.blob.Initial = s.initial
			s.blob.Size = s.size
		}
	})
}

func assertPanicString(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic %q, got none", want)
		}
		if r != want {
			t.Fatalf("panic = %v, want %q", r, want)
		}
	}()
	fn()
}

func TestDifferentialInitData(t *testing.T) {
	saveAndRestoreBlobs(t, 0x581450, 0x587000)

	b581450 := memmap.BlobByAddr(0x581450)
	b587000 := memmap.BlobByAddr(0x587000)

	// Happy path: both embedded blobs copy verbatim.
	b581450.Data = make([]byte, len(data581450))
	b587000.Data = make([]byte, len(data587000))
	InitData()

	if !bytes.Equal(b581450.Data, data581450) {
		t.Fatalf("blob 0x581450 data mismatch after InitData")
	}
	if !bytes.Equal(b587000.Data, data587000) {
		t.Fatalf("blob 0x587000 data mismatch after InitData")
	}

	// Error path 1: 0x581450 backing slice is too short.
	b581450.Data = make([]byte, len(data581450)-1)
	b587000.Data = make([]byte, len(data587000))
	assertPanicString(t, "cannot init blob", InitData)

	// Error path 2: 0x581450 is valid, 0x587000 backing slice is too short.
	b581450.Data = make([]byte, len(data581450))
	b587000.Data = make([]byte, len(data587000)-1)
	assertPanicString(t, "cannot init blob", InitData)
}

func TestDifferentialInit(t *testing.T) {
	saveAndRestoreBlobs(t, 0x581450, 0x587000, 0x5D4594)

	b581450 := memmap.BlobByAddr(0x581450)
	b587000 := memmap.BlobByAddr(0x587000)
	b5D4594 := memmap.BlobByAddr(0x5D4594)

	b581450.Data = make([]byte, b581450.Size)
	b587000.Data = make([]byte, b587000.Size)
	b5D4594.Data = make([]byte, b5D4594.Size)

	var (
		outCloseWoodenGate unsafe.Pointer
		out155144          unsafe.Pointer
		out127004          unsafe.Pointer
		out93164           unsafe.Pointer
		out122852          unsafe.Pointer
		out81128           unsafe.Pointer
	)
	var sentinels [4]uint32

	ptrs := &Ptrs{
		Ptr_nox_xxx_aClosewoodengat_587000_133480: &outCloseWoodenGate,
		Ptr_dword_587000_155144:                   &out155144,
		Ptr_dword_587000_127004:                   &out127004,
		Ptr_dword_587000_93164:                    &out93164,
		Ptr_dword_587000_122852:                   &out122852,
		Ptr_dword_587000_81128:                    &out81128,
		Ptr_nox_xxx_strikeOgre_549220:             unsafe.Pointer(&sentinels[0]),
		Ptr_nox_xxx_strikeMonsterDefault_549380:   unsafe.Pointer(&sentinels[1]),
		Ptr_nox_bomberDead_54A150:                 unsafe.Pointer(&sentinels[2]),
		Ptr_sub_54A950:                            unsafe.Pointer(&sentinels[3]),
	}

	Init(ptrs)

	// Verify representative pointer relocations in 0x581450.
	if got, want := *memmap.PtrPtr(0x581450, 7220), memmap.PtrOff(0x587000, 54416); got != want {
		t.Fatalf("0x581450+7220 = %p, want %p", got, want)
	}
	if got, want := *memmap.PtrPtr(0x581450, 10912), memmap.PtrOff(0x5D4594, 1127371); got != want {
		t.Fatalf("0x581450+10912 = %p, want %p", got, want)
	}
	if got, want := *memmap.PtrPtr(0x581450, 11976), memmap.PtrOff(0x581450, 11944); got != want {
		t.Fatalf("0x581450+11976 = %p, want %p", got, want)
	}

	// Verify representative pointer relocations and callback injections in 0x587000.
	if got, want := *memmap.PtrPtr(0x587000, 3208), memmap.PtrOff(0x581450, 1288); got != want {
		t.Fatalf("0x587000+3208 = %p, want %p", got, want)
	}
	if got := *memmap.PtrPtr(0x587000, 287100); got != ptrs.Ptr_nox_xxx_strikeOgre_549220 {
		t.Fatalf("0x587000+287100 = %p, want %p", got, ptrs.Ptr_nox_xxx_strikeOgre_549220)
	}
	if got := *memmap.PtrPtr(0x587000, 287180); got != ptrs.Ptr_nox_xxx_strikeMonsterDefault_549380 {
		t.Fatalf("0x587000+287180 = %p, want %p", got, ptrs.Ptr_nox_xxx_strikeMonsterDefault_549380)
	}
	if got := *memmap.PtrPtr(0x587000, 287236); got != ptrs.Ptr_nox_bomberDead_54A150 {
		t.Fatalf("0x587000+287236 = %p, want %p", got, ptrs.Ptr_nox_bomberDead_54A150)
	}
	if got := *memmap.PtrPtr(0x587000, 287316); got != ptrs.Ptr_sub_54A950 {
		t.Fatalf("0x587000+287316 = %p, want %p", got, ptrs.Ptr_sub_54A950)
	}

	// Verify 0xDEADBEEF sentinels written at end of Init.
	for _, off := range []uintptr{309560, 309564, 309568, 309632, 309636, 316808} {
		if got := *memmap.PtrUint32(0x587000, off); got != 0xDEADBEEF {
			t.Fatalf("0x587000+%d = 0x%X, want 0xDEADBEEF", off, got)
		}
	}

	// Verify all 6 output pointer targets populated from 0x5D4594.
	checks := []struct {
		name string
		got  unsafe.Pointer
		off  uintptr
	}{
		{"aClosewoodengat", outCloseWoodenGate, 1049220},
		{"dword_155144", out155144, 1193204},
		{"dword_127004", out127004, 1045324},
		{"dword_93164", out93164, 816244},
		{"dword_122852", out122852, 830980},
		{"dword_81128", out81128, 805884},
	}
	for _, c := range checks {
		want := memmap.PtrOff(0x5D4594, c.off)
		if c.got != want {
			t.Fatalf("%s = %p, want %p", c.name, c.got, want)
		}
	}
}
