package cnxz

import "unsafe"

// The codec structures, with the layout of the original C structures. They are allocated in the C
// heap (alloc.New), and the 32-bit fields keep pointers to C memory, as in C.

type uint32Vec2 struct {
	v1 uint32
	v2 uint32
}

type uint32Vec3 struct {
	v1 uint32
	v2 uint32
	v3 uint32
}

// nxzEncTable is the Huffman encoder tables (sub_57DF00), nxz_enc_table_t.
type nxzEncTable struct {
	counts    uint32 // 0, 0; uint16_t[274] symbol counts (sub57DD90)
	countdown uint32 // 1, 4
	table     uint32 // 2, 8; copy of nxz_table_6
}

// nxzCompress is the compressor state (nxz_compress_new), nxz_compress_t.
type nxzCompress struct {
	window unsafe.Pointer // 0, 0; 0x10000 bytes
	pos    unsafe.Pointer // 1, 4
	enc    nxzEncTable    // 2, 8
	hash   unsafe.Pointer // 5, 20; 0x10000 bytes, uint16_t entries
}

// nxzDecLen is nxz_dec_len_t.
type nxzDecLen struct {
	bits uint32 // 0, 0
	base uint32 // 1, 4
}

// nxzDecTable is the Huffman decoder tables (sub57E8A0), nxz_dec_table_t.
type nxzDecTable struct {
	counts uint32        // 0, 0; uint16_t[274] symbol counts (sub57DD90)
	lens   [16]nxzDecLen // 1, 4; copy of nxz_table_4
	table  uint32        // 33, 132; copy of nxz_table_3
}

// nxzDecompress is the decompressor state (nxz_decompress_new), nxz_decompress_t.
type nxzDecompress struct {
	window  uint32      // 0, 0; 0x10000 bytes
	pos     uint32      // 1, 4
	dec     nxzDecTable // 2, 8
	bit_buf uint32      // 36, 144
	bit_cnt uint32      // 37, 148
}

// Compile-time checks of the sizes of the structures (32-bit only, as the C code).
var (
	_ = [1]struct{}{}[8-unsafe.Sizeof(uint32Vec2{})]
	_ = [1]struct{}{}[12-unsafe.Sizeof(uint32Vec3{})]
	_ = [1]struct{}{}[12-unsafe.Sizeof(nxzEncTable{})]
	_ = [1]struct{}{}[24-unsafe.Sizeof(nxzCompress{})]
	_ = [1]struct{}{}[8-unsafe.Sizeof(nxzDecLen{})]
	_ = [1]struct{}{}[136-unsafe.Sizeof(nxzDecTable{})]
	_ = [1]struct{}{}[152-unsafe.Sizeof(nxzDecompress{})]
)
