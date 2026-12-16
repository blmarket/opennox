package cnxz

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// tableHash is the SHA-256 of the memory of n elements of size sz at p.
func tableHash(p unsafe.Pointer, n int, sz uintptr) string {
	h := sha256.Sum256(unsafe.Slice((*byte)(p), n*int(sz)))
	return hex.EncodeToString(h[:])
}

// TestTables checks the codec tables against the hashes of the contents of the C tables (nxz_comp.c,
// nxz_decomp.c) they were ported from.
func TestTables(t *testing.T) {
	for _, c := range []struct {
		name string
		n    int
		size uintptr
		p    unsafe.Pointer
		hash string
	}{
		{"nxz_table_1", len(nxzTable1), unsafe.Sizeof(nxzTable1[0]), unsafe.Pointer(&nxzTable1[0]),
			"f32b296104d46308edbdc5e9885e20f1041693e25b4e2791334a8f7cebc81fc7"},
		{"nxz_table_2", len(nxzTable2), unsafe.Sizeof(nxzTable2[0]), unsafe.Pointer(&nxzTable2[0]),
			"47cbc7ba076987c832a84acd9f8649675db601ef66afd9c155d4fb2200444819"},
		{"nxz_table_3", len(nxzTable3), unsafe.Sizeof(nxzTable3[0]), unsafe.Pointer(&nxzTable3[0]),
			"f6b234a3988c203193cd3d1a7325443910f54a52fecece7e0f3ae44b91cc6b12"},
		{"nxz_table_4", len(nxzTable4), unsafe.Sizeof(nxzTable4[0]), unsafe.Pointer(&nxzTable4[0]),
			"327f36b200cc89cf55f3e339ba2b674397cda49b4585af8e7eb37ab8e1a13be4"},
		{"nxz_table_5", len(nxzTable5), unsafe.Sizeof(nxzTable5[0]), unsafe.Pointer(&nxzTable5[0]),
			"cb4128ed5a91cbf52e300d63b65e0b0e7333007c523b85de2c8e06efa2e7ba38"},
		{"nxz_table_6", len(nxzTable6), unsafe.Sizeof(nxzTable6[0]), unsafe.Pointer(&nxzTable6[0]),
			"07f60ffc8786c3aaf003be4ce98c0ca2ffe23628213d0971bfcbd167583f3bce"},
		{"nxz_table_7", len(nxzTable7), unsafe.Sizeof(nxzTable7[0]), unsafe.Pointer(&nxzTable7[0]),
			"1a224aba82d2bad42ca57237e4fcd8f3e602edcd3ac4a7e3d93273419423bf41"},
	} {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.hash, tableHash(c.p, c.n, c.size))
		})
	}
}

// TestTableValues spot-checks some entries of the tables.
func TestTableValues(t *testing.T) {
	require.EqualValues(t, 0x8, nxzTable2[0].v1)
	require.EqualValues(t, 0x106, nxzTable2[0].v2)
	require.EqualValues(t, 0x1d70009, nxzTable1[0].v1)
	require.EqualValues(t, 0x1d80009, nxzTable1[0].v2)
	require.EqualValues(t, 0x7, nxzTable1[270].v1)
	require.EqualValues(t, 0x86, nxzTable1[270].v2)
	require.EqualValues(t, 0xfd, nxzTable3[540])
	require.EqualValues(t, 244, nxzTable4[31])
	require.EqualValues(t, 0x3, nxzTable5[0].v1)
	require.EqualValues(t, 0x140007, nxzTable6[0])
	require.EqualValues(t, 0x1fd0009, nxzTable6[273])
	require.EqualValues(t, 0x10b, nxzTable7[14].v1)
	require.EqualValues(t, 0x4, nxzTable7[14].v2)
	require.EqualValues(t, 0xe, nxzTable7[14].v3)
}

// TestStructLayouts checks the sizes and the field offsets of the codec structures (nxz.h).
func TestStructLayouts(t *testing.T) {
	require.EqualValues(t, 8, unsafe.Sizeof(uint32Vec2{}))
	require.EqualValues(t, 12, unsafe.Sizeof(uint32Vec3{}))
	require.EqualValues(t, 4, unsafe.Offsetof(uint32Vec3{}.v2))
	require.EqualValues(t, 8, unsafe.Offsetof(uint32Vec3{}.v3))

	require.EqualValues(t, 12, unsafe.Sizeof(nxzEncTable{}))
	require.EqualValues(t, 0, unsafe.Offsetof(nxzEncTable{}.counts))
	require.EqualValues(t, 4, unsafe.Offsetof(nxzEncTable{}.countdown))
	require.EqualValues(t, 8, unsafe.Offsetof(nxzEncTable{}.table))

	require.EqualValues(t, 24, unsafe.Sizeof(nxzCompress{}))
	require.EqualValues(t, 0, unsafe.Offsetof(nxzCompress{}.window))
	require.EqualValues(t, 4, unsafe.Offsetof(nxzCompress{}.pos))
	require.EqualValues(t, 8, unsafe.Offsetof(nxzCompress{}.enc))
	require.EqualValues(t, 20, unsafe.Offsetof(nxzCompress{}.hash))

	require.EqualValues(t, 8, unsafe.Sizeof(nxzDecLen{}))
	require.EqualValues(t, 0, unsafe.Offsetof(nxzDecLen{}.bits))
	require.EqualValues(t, 4, unsafe.Offsetof(nxzDecLen{}.base))

	require.EqualValues(t, 136, unsafe.Sizeof(nxzDecTable{}))
	require.EqualValues(t, 0, unsafe.Offsetof(nxzDecTable{}.counts))
	require.EqualValues(t, 4, unsafe.Offsetof(nxzDecTable{}.lens))
	require.EqualValues(t, 132, unsafe.Offsetof(nxzDecTable{}.table))

	require.EqualValues(t, 152, unsafe.Sizeof(nxzDecompress{}))
	require.EqualValues(t, 0, unsafe.Offsetof(nxzDecompress{}.window))
	require.EqualValues(t, 4, unsafe.Offsetof(nxzDecompress{}.pos))
	require.EqualValues(t, 8, unsafe.Offsetof(nxzDecompress{}.dec))
	require.EqualValues(t, 144, unsafe.Offsetof(nxzDecompress{}.bit_buf))
	require.EqualValues(t, 148, unsafe.Offsetof(nxzDecompress{}.bit_cnt))
}

func TestCodecAllocationLayout(t *testing.T) {
	c := newCompressor()
	defer c.free()
	d := newDecompressor()
	defer d.free()
	require.EqualValues(t, 65536, unsafe.Sizeof(*c.s.window))
	require.EqualValues(t, 65536, unsafe.Sizeof(*c.s.hash))
	require.EqualValues(t, 548, unsafe.Sizeof(*c.s.enc.counts))
	require.EqualValues(t, 548, unsafe.Sizeof(*d.s.dec.counts))
	require.EqualValues(t, unsafe.Sizeof(nxzTable6), unsafe.Sizeof(*c.s.enc.table))
	require.EqualValues(t, unsafe.Sizeof(nxzTable3), unsafe.Sizeof(*d.s.dec.table))
	require.Equal(t, nxzTable6, *(*[274]uint32)(unsafe.Pointer(c.s.enc.table)))
	require.Equal(t, nxzTable3, *(*[548]byte)(unsafe.Pointer(d.s.dec.table)))
	require.Equal(t, nxzTable4, *(*[32]uint32)(unsafe.Pointer(&d.s.dec.lens)))
	require.Zero(t, *c.s.enc.counts)
	require.Zero(t, *d.s.dec.counts)
	for i, h := range c.s.hash {
		if h != 0xffff {
			t.Fatalf("hash %d = %d", i, h)
		}
	}
	src := [4]byte{1, 2, 3, 4}
	copyToWindow(c.s.window, 65534, unsafe.Pointer(&src[0]), 4)
	require.Equal(t, src[:2], c.s.window[65534:])
	require.Equal(t, src[2:], c.s.window[:2])
	require.Zero(t, *d.s.window)
}
