package legacy

import (
	"encoding/binary"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/internal/binfile"
)

// Unit tests of C functions of the reads and the writes of the ints and the floats of the files of
// the scripts, and the copies of the strings of two files of scripts and of the ints of a section
// of their code. The expected values are those of the original C code.

// testScriptFile writes the data to the file of the path, and opens it (for reads and writes, or for
// reads only: of the writes that fail) as a handle of the C code, at its start.
func testScriptFile(t testing.TB, path string, data []byte, readOnly bool) (unsafe.Pointer, *os.File) {
	require.NoError(t, os.WriteFile(path, data, 0o644))
	var (
		f   *os.File
		err error
	)
	if readOnly {
		f, err = os.Open(path)
	} else {
		f, err = os.OpenFile(path, os.O_RDWR, 0)
	}
	require.NoError(t, err)
	return unsafe.Pointer(NewFileHandle(binfile.NewFile(f))), f
}

// testScriptWord is a word of the tests: of the boundaries, small, or random.
func testScriptWord(r *rand.Rand) uint32 {
	switch r.IntN(3) {
	case 0:
		return []uint32{0, 1, 2, 4, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, 0xFFFFFFFE}[r.IntN(8)]
	case 1:
		return uint32(r.IntN(256))
	}
	return r.Uint32()
}

// testScriptFloat is the bits of a float of the tests: of zeroes of both signs, ones, infinities,
// NaNs (quiet or signaling, of both signs, of payloads), denormals, the largest, or random.
func testScriptFloat(r *rand.Rand) uint32 {
	return []uint32{0, 0x80000000, 0x3F800000, 0xBF800000, 0x7F800000, 0xFF800000, 0x7FC00000, 0xFFC00000,
		0xFFC00001, 0x7FC12345, 0x7F800001, 0xFF800001, 0x7FBFFFFF, 1, 0x807FFFFF, 0x7F7FFFFF, r.Uint32(),
		r.Uint32()}[r.IntN(18)]
}

// testScriptQuiet is the bits b of a float, of a signaling NaN made quiet (of its bit 22 set). The
// floats that the C code writes by nox_script_writeFloat_542BD0 are of the doubles of
// nox_script_readFloat_542B90 (quiet); the exports of cgo (of their copies of the floats by the
// x87 FPU) make signaling NaNs quiet.
func testScriptQuiet(b uint32) uint32 {
	if b&0x7F800000 == 0x7F800000 && b&0x7FFFFF != 0 {
		b |= 0x400000
	}
	return b
}

// testScriptAppend appends the word v (of 4 bytes, little endian) to b.
func testScriptAppend(b []byte, v uint32) []byte {
	return binary.LittleEndian.AppendUint32(b, v)
}

// testScriptStrings makes the section of the strings of a file of scripts: the tag (of 4 bytes),
// the count n, and the strings (of their lengths, of 4 bytes, and their bytes), of n of them for a
// positive one (of up to 8). The lengths are of fewer than 4096 bytes: the C code writes a 0 at the
// length into its buffer of 4096 bytes.
func testScriptStrings(r *rand.Rand) []byte {
	tag := []uint32{0x47525453, r.Uint32()}[r.IntN(2)] // "STRG"
	b := testScriptAppend(nil, tag)
	n := []int32{math.MinInt32, -3, -1, 0, 1, 2, 3, 4, 8, int32(r.IntN(6))}[r.IntN(10)]
	b = testScriptAppend(b, uint32(n))
	for i := int32(0); i < n; i++ {
		var sz int
		switch r.IntN(8) {
		case 0:
			sz = []int{0, 255, 256, 4095}[r.IntN(4)]
		case 1:
			sz = r.IntN(4096)
		default:
			sz = r.IntN(24)
		}
		b = testScriptAppend(b, uint32(sz))
		for k := 0; k < sz; k++ {
			b = append(b, byte(r.Uint32()))
		}
	}
	return b
}

// testScriptStringsSafe reports whether the reads of the strings of the files a1 and a2 by
// nox_script_readWriteJjj_5418C0 (of their ends too) leave none of its words and the bytes of its
// buffer that it writes uninitialized: the C code writes them of the stack. The counts are read in
// full, and the lengths (of their bytes read, over the last length) are of fewer than 4096 bytes,
// and of the bytes of the buffer known: of the tag (of 4 bytes and the 0 after), the bytes read and
// the 0 after each length.
func testScriptStringsSafe(a1, a2 []byte) bool {
	read := func(b *[]byte, n int) []byte {
		k := min(n, len(*b))
		out := (*b)[:k]
		*b = (*b)[k:]
		return out
	}
	known, v6 := 5, uint32(4)
	read(&a1, 4)
	read(&a2, 4)
	var counts []int32
	for _, b := range []*[]byte{&a1, &a2} {
		w := read(b, 4)
		if len(w) < 4 {
			return false
		}
		counts = append(counts, int32(binary.LittleEndian.Uint32(w)))
	}
	for k, b := range []*[]byte{&a1, &a2} {
		for i := int32(0); i < counts[k]; i++ {
			var w [4]byte
			binary.LittleEndian.PutUint32(w[:], v6)
			copy(w[:], read(b, 4))
			v6 = binary.LittleEndian.Uint32(w[:])
			if v6 >= 4096 {
				return false
			}
			known = max(known, len(read(b, int(v6))))
			if known < int(v6) {
				return false
			}
			known = max(known, int(v6)+1)
		}
	}
	return true
}

func TestScriptFileWordsStrings(t *testing.T) {
	initHandles()
	dir := t.TempDir()
	path1, path2, path3 := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "c")
	// The count of the strings of the first file (of the last copy).
	count := cvar(ctestvar_dword_5d4594_2489424()).restored(t)
	// pos is the offset of the file f.
	pos := func(f *os.File) int64 {
		off, err := f.Seek(0, io.SeekCurrent)
		require.NoError(t, err)
		return off
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		switch seed % 3 {
		case 0:
			// The reads and the writes of the ints and the floats of a file: of words and floats of
			// the tests, of up to 23 bytes (of the reads past its end, of 1 to 3 bytes too), for
			// reads and writes (of the writes over its bytes and past its end) or reads only.
			var data []byte
			for n := r.IntN(6); n > 0; n-- {
				data = testScriptAppend(data, []uint32{testScriptWord(r), testScriptFloat(r)}[r.IntN(2)])
			}
			for n := r.IntN(4); n > 0; n-- {
				data = append(data, byte(r.Uint32()))
			}
			h, f := testScriptFile(t, path1, data, r.IntN(4) == 0)
			for n := 1 + r.IntN(8); n > 0; n-- {
				var ret any
				switch r.IntN(4) {
				case 0:
					ret = ctest_nox_script_readInt_542B70((*FILE)(h))
				case 1:
					ret = math.Float64bits(ctest_nox_script_readFloat_542B90((*FILE)(h)))
				case 2:
					ret = ctest_nox_script_writeInt_542BB0(int32(testScriptWord(r)), (*FILE)(h))
				default:
					ret = ctest_nox_script_writeFloat_542BD0(math.Float32frombits(testScriptQuiet(testScriptFloat(r))), (*FILE)(h))
				}
				res = append(res, ret, pos(f))
			}
			Nox_fs_close((*FILE)(h))
		case 1:
			// The copies of the ints of a section of the code: of the first int, the count of the
			// ints (of the sign too; of up to 8 of them), and the int after, then the ints, and
			// bytes after them. The C code writes the words of the stack read past the end of the
			// file: of the first int of the copies only (of the bytes of the last int read for the
			// others), so the file ends past it, of a count above 0 (or past the three ints).
			n := []int32{math.MinInt32, -2, -1, 0, 1, 2, 3, 8, int32(r.IntN(8))}[r.IntN(9)]
			data := testScriptAppend(nil, testScriptWord(r))
			data = testScriptAppend(data, uint32(n))
			data = testScriptAppend(data, testScriptWord(r))
			for i := int32(0); i < n; i++ {
				data = testScriptAppend(data, testScriptWord(r))
			}
			for k := r.IntN(10); k > 0; k-- {
				data = append(data, byte(r.Uint32()))
			}
			if n > 0 && r.IntN(3) == 0 {
				data = data[:16+r.IntN(len(data)-15)]
			}
			h1, f1 := testScriptFile(t, path1, data, r.IntN(2) == 0)
			// The output, of bytes before (of its offset after them), or of reads only.
			var pre []byte
			for k := r.IntN(3) * 3; k > 0; k-- {
				pre = append(pre, byte(r.Uint32()))
			}
			h2, f2 := testScriptFile(t, path2, pre, r.IntN(6) == 0)
			_, err := f2.Seek(0, io.SeekEnd)
			require.NoError(t, err)
			ret := ctest_nox_script_readWriteIii_541D80((*FILE)(h1), (*FILE)(h2))
			res = append(res, n, ret, pos(f1), pos(f2))
			Nox_fs_close((*FILE)(h1))
			Nox_fs_close((*FILE)(h2))
			out, err := os.ReadFile(path2)
			require.NoError(t, err)
			res = append(res, out)
		default:
			// The copies of the strings of two files (of their ends in the strings or past them,
			// and of bytes after them) to a third one.
			a1, a2 := testScriptStrings(r), testScriptStrings(r)
			for k := r.IntN(3) * 3; k > 0; k-- {
				a1 = append(a1, byte(r.Uint32()))
			}
			for k := r.IntN(3) * 3; k > 0; k-- {
				a2 = append(a2, byte(r.Uint32()))
			}
			// Of the ends of the files in the strings (of the reads that the C code makes of the
			// stack, of the bytes of its buffer read before, and of its words).
			if r.IntN(2) == 0 {
				b1, b2 := a1, a2
				if k := r.IntN(3); k != 1 && len(a1) > 8 {
					b1 = a1[:8+r.IntN(len(a1)-8)]
				}
				if k := r.IntN(3); k != 1 && len(a2) > 8 {
					b2 = a2[:8+r.IntN(len(a2)-8)]
				}
				if testScriptStringsSafe(b1, b2) {
					a1, a2 = b1, b2
				}
			}
			require.True(t, testScriptStringsSafe(a1, a2))
			count.set32(0, r.Uint32())
			h1, f1 := testScriptFile(t, path1, a1, r.IntN(2) == 0)
			h2, f2 := testScriptFile(t, path2, a2, r.IntN(2) == 0)
			h3, f3 := testScriptFile(t, path3, nil, r.IntN(8) == 0)
			ret := ctest_nox_script_readWriteJjj_5418C0((*FILE)(h1), (*FILE)(h2), (*FILE)(h3))
			res = append(res, ret, count.u32(0), pos(f1), pos(f2), pos(f3))
			Nox_fs_close((*FILE)(h1))
			Nox_fs_close((*FILE)(h2))
			Nox_fs_close((*FILE)(h3))
		}
		out, err := os.ReadFile(path1)
		require.NoError(t, err)
		res = append(res, out)
		if seed%3 == 2 {
			out, err := os.ReadFile(path3)
			require.NoError(t, err)
			res = append(res, out)
		}
	}
	require.Equal(t, "3636b51b29e4e830c6ee11d87554b1e5e3d3a79e", hashResults(res...))
}
