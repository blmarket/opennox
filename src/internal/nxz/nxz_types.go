package nxz

import "unsafe"

// Keep the original 386 layout while describing each C allocation by its element type.
type nxzCounts [nxzSymbols]uint16
type nxzHistory [nxzWindow]byte
type nxzHashes [nxzWindow / 2]uint16
type nxzCode struct{ length, bits uint16 }
type nxzCodes [nxzSymbols]nxzCode
type nxzSymbolsByCode [nxzSymbols]uint16

type uint32Vec2 struct {
	v1 uint32
	v2 uint32
}

type uint32Vec3 struct {
	v1 uint32
	v2 uint32
	v3 uint32
}

// nxzEncTable holds the Huffman encoder tables (sub_57DF00).
type nxzEncTable struct {
	counts    *nxzCounts // 0, 0; uint16_t[274] symbol counts (sub57DD90)
	countdown uint32     // 1, 4
	table     *nxzCodes  // 2, 8; copy of nxz_table_6
}

// nxzCompress holds the compressor state.
type nxzCompress struct {
	window *nxzHistory // 0, 0; 0x10000 bytes
	pos    uint32      // 1, 4
	enc    nxzEncTable // 2, 8
	hash   *nxzHashes  // 5, 20; 0x10000 bytes, uint16_t entries
}

// nxzDecLen describes a Huffman decode group's bit length and base symbol offset.
type nxzDecLen struct {
	bits uint32 // 0, 0
	base uint32 // 1, 4
}

// nxzDecTable holds the Huffman decoder tables (sub57E8A0).
type nxzDecTable struct {
	counts *nxzCounts        // 0, 0; uint16_t[274] symbol counts (sub57DD90)
	lens   [16]nxzDecLen     // 1, 4; copy of nxz_table_4
	table  *nxzSymbolsByCode // 33, 132; copy of nxz_table_3
}

// nxzDecompress holds the decompressor state.
type nxzDecompress struct {
	window  *nxzHistory // 0, 0; 0x10000 bytes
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
