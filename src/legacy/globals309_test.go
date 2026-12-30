package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func TestSmallLegacyFiles309(t *testing.T) {
	h := sha1.New()
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		h.Write(b[:])
	}
	writeI32 := func(v int32) { writeU32(uint32(v)) }

	s := newTestServer(t)
	s.SetTickRate(30)
	s.SetFrame(50)

	// 1. sub_4D66E0 (quest score formula with 64-bit double exponent at 0x581450+10088)
	writeI32(ctest_sub_4D66E0(10, 5, 100, 1))
	writeI32(ctest_sub_4D66E0(25, 12, 500, 3))
	writeI32(ctest_sub_4D66E0(100, 50, 2000, 7))
	writeI32(ctest_sub_4D66E0(0, 0, 0, 1))

	// 2. sub_4D6540
	writeU32(ctest_sub_4D6540(99))

	// 3. mapgen helpers (early/empty paths)
	{
		orig912 := ctest309_get_1550912()
		ctest309_set_1550912(0)
		defer ctest309_set_1550912(orig912)
		ctest_sub_4D52F0()

		if ctest_nox_xxx_mapgen_Doors_4D4790() == nil {
			writeU32(1)
		} else {
			writeU32(0)
		}

		origDepth := *memmap.PtrInt32(0x5D4594, 1549868)
		*memmap.PtrInt32(0x5D4594, 1549868) = 5
		writeI32(ctest_sub_4D5350(nil, 4, 0, 0, 0))
		*memmap.PtrInt32(0x5D4594, 1549868) = origDepth
	}

	// 4. sub_4D7150
	{
		orig144 := ctest309_get_1556144()
		defer ctest309_set_1556144(orig144)

		ctest309_set_1556144(0)
		writeI32(ctest_sub_4D7150())

		ctest309_set_1556144(100)
		s.SetFrame(50)
		writeI32(ctest_sub_4D7150())
		s.SetFrame(150)
		writeI32(ctest_sub_4D7150())
	}

	// 5. sub_4D7480
	{
		ctest_sub_4D7480(nil)
		obj, freeObj := alloc.Make([]byte{}, 1024)
		defer freeObj()
		obj[8] = 0 // not player
		ctest_sub_4D7480((*nox_object_t)(unsafe.Pointer(&obj[0])))
	}

	// 6. sub_4D7520
	{
		orig120 := *memmap.PtrUint32(0x5D4594, 1556120)
		defer func() { *memmap.PtrUint32(0x5D4594, 1556120) = orig120 }()

		*memmap.PtrUint32(0x5D4594, 1556120) = 0
		writeI32(int32(ctest_sub_4D7520(1)))
		writeU32(*memmap.PtrUint32(0x5D4594, 1556120))
		writeI32(int32(ctest_sub_4D7520(1)))
		writeU32(*memmap.PtrUint32(0x5D4594, 1556120))
		writeI32(int32(ctest_sub_4D7520(0)))
		writeU32(*memmap.PtrUint32(0x5D4594, 1556120))
	}

	// 7. nox_server_checkWarpGate_4D7600
	ctest_nox_server_checkWarpGate_4D7600()

	got := hex.EncodeToString(h.Sum(nil))
	const want = "6f5f70009b89008a8639cebf32b51ec430b31c00"
	if got != want {
		t.Fatalf("hash mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}

func TestQuestScoreFormula(t *testing.T) {
	// Nox .rdata at 0x581450+10088 stores float64(float32(1.9)) = 0x3ffe666660000000.
	ptr := memmap.PtrFloat64(0x581450, 10088)
	orig := *ptr
	*ptr = math.Float64frombits(0x3ffe666660000000)
	defer func() { *ptr = orig }()

	cases := []struct {
		a1, a2, a3, stage uint32
		want              int32
	}{
		{10, 5, 100, 1, 285},
		{25, 12, 500, 3, 5805},
		{100, 50, 2000, 7, 118989},
		{0, 0, 0, 1, 0},
	}
	for _, tc := range cases {
		if got := sub_4D66E0(tc.a1, tc.a2, tc.a3, tc.stage); got != tc.want {
			t.Fatalf("sub_4D66E0(%d,%d,%d,%d) = %d, want %d", tc.a1, tc.a2, tc.a3, tc.stage, got, tc.want)
		}
	}
}
