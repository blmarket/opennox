package legacy

import (
	"math"
	"unsafe"
)

// Functions of the reads and the writes of the ints and the floats of the files of the scripts,
// and the copies of the strings of two files of scripts and of the ints of a section of their code,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

func nox_script_readInt_542B70(f *FILE) int32 {
	// Reads an int (of 4 bytes) of the file: of the bytes read over 0, of a read past its end.
	var v int32
	nox_fs_fread(f, unsafe.Pointer(&v), 4)
	return v
}

func nox_script_readFloat_542B90(f *FILE) float64 {
	// Reads a float (of 4 bytes) of the file, as a double: of the bytes read over 0, of a read past
	// its end. The NaNs keep their signs and payloads, and are quiet, as of the loads of the x87
	// FPU of the C code (the soft floats of Go make them the default NaN).
	var v uint32
	nox_fs_fread(f, unsafe.Pointer(&v), 4)
	if v&0x7F800000 == 0x7F800000 && v&0x7FFFFF != 0 {
		return float64(math.Float64frombits(uint64(v&0x80000000)<<32 | 0x7FF8000000000000 | uint64(v&0x7FFFFF)<<29))
	}
	return float64(math.Float32frombits(v))
}

func nox_script_writeFloat_542BD0(v float32, f *FILE) int32 {
	// Writes the float (of 4 bytes) to the file: 1 of the 4 bytes written, 0 of fewer. (The export
	// of cgo makes signaling NaNs quiet: the C code writes the floats of
	// nox_script_readFloat_542B90, quiet.)
	return int32(nox_fs_fwrite(f, unsafe.Pointer(&v), 4) / 4)
}

func nox_script_writeInt_542BB0(v int32, f *FILE) int32 {
	// Writes the int (of 4 bytes) to the file: 1 of the 4 bytes written, 0 of fewer.
	return int32(nox_fs_fwrite(f, unsafe.Pointer(&v), 4) / 4)
}

func nox_script_readWriteJjj_5418C0(a1, a2, a3 *FILE) int32 {
	// Copies the strings of the scripts of the files a1 and a2 to a3: the tags (of 4 bytes, read
	// of both, of that of a2 written), the counts (of their sum written, of that of a1 kept at
	// 2489424), then the strings of a1 and of a2 (of their lengths, of 4 bytes, and their bytes,
	// of fewer than 4096). The bytes of the lengths and of the buffer (of a 0 past each string) not
	// read (past the ends) are those read before, or of the tag "STRG" (of the length 4), or 0
	// (of the stack in the C code). It returns the count of a2.
	var v10 [4096]byte
	copy(v10[:], "STRG")
	v6 := uint32(4)
	nox_fs_fread(a1, unsafe.Pointer(&v10[0]), int(v6))
	nox_fs_fread(a2, unsafe.Pointer(&v10[0]), int(v6))
	nox_fs_fwrite(a3, unsafe.Pointer(&v10[0]), int(v6))
	var v7, v8 int32
	nox_fs_fread(a1, unsafe.Pointer(&v8), 4)
	nox_fs_fread(a2, unsafe.Pointer(&v7), 4)
	dword_5d4594_2489424 = uint32(v8)
	v9 := v8 + v7
	nox_fs_fwrite(a3, unsafe.Pointer(&v9), 4)
	for i := int32(0); i < v8; i++ {
		nox_fs_fread(a1, unsafe.Pointer(&v6), 4)
		nox_fs_fread(a1, unsafe.Pointer(&v10[0]), int(v6))
		v10[v6] = 0
		nox_fs_fwrite(a3, unsafe.Pointer(&v6), 4)
		nox_fs_fwrite(a3, unsafe.Pointer(&v10[0]), int(v6))
	}
	for j := int32(0); j < v7; j++ {
		nox_fs_fread(a2, unsafe.Pointer(&v6), 4)
		nox_fs_fread(a2, unsafe.Pointer(&v10[0]), int(v6))
		v10[v6] = 0
		nox_fs_fwrite(a3, unsafe.Pointer(&v6), 4)
		nox_fs_fwrite(a3, unsafe.Pointer(&v10[0]), int(v6))
	}
	return v7
}

func nox_script_readWriteIii_541D80(a1, a2 *FILE) int32 {
	// Copies the ints of a section of the code of the file a1 to a2: the first int, the count of
	// the ints and the int after, then the ints, of a count above 0. The bytes of the ints not read
	// (past the end) are those of the int read before (0 of none: of the stack in the C code). It
	// returns the count.
	var v4, v5, v6, v7 int32
	nox_fs_fread(a1, unsafe.Pointer(&v7), 4)
	nox_fs_fwrite(a2, unsafe.Pointer(&v7), 4)
	nox_fs_fread(a1, unsafe.Pointer(&v4), 4)
	nox_fs_fwrite(a2, unsafe.Pointer(&v4), 4)
	nox_fs_fread(a1, unsafe.Pointer(&v5), 4)
	nox_fs_fwrite(a2, unsafe.Pointer(&v5), 4)
	for v2 := int32(0); v2 < v4; v2++ {
		nox_fs_fread(a1, unsafe.Pointer(&v6), 4)
		nox_fs_fwrite(a2, unsafe.Pointer(&v6), 4)
	}
	return v4
}
