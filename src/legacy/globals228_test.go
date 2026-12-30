package legacy

import (
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	crypt "github.com/opennox/noxcrypt"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

// Unit tests of C functions of the reads of the words of the files of the monsters, of the mapgen
// and of the binfiles (of their comments), and the sets of the path of the file of the prefabs of
// the mapgen. The expected values are those of the original C code.

// testWordData is the bytes of a file of words of the tests: of up to 40 bytes, of the spaces of
// the C locale (and the bytes next to them), slashes, letters, zeroes, bytes of 128 and above, and
// random bytes.
func testWordData(r *rand.Rand) []byte {
	b := make([]byte, r.IntN(41))
	for i := range b {
		b[i] = []byte{' ', '\t', '\n', '\n', '\v', '\f', '\r', '/', '/', '/', 'a', 'Z', 0, 8, 14, 31, 33,
			0x80, 0x85, 0xA0, 0xFF, byte(r.Uint32())}[r.IntN(22)]
	}
	return b
}

func TestBinfileWordReadsPrefabPaths(t *testing.T) {
	initHandles()
	dir := t.TempDir()
	// The file of the prefabs (nox_file_8), and the path of the file of the prefabs (of its
	// buffer, at dword_5d4594_1599588), with its empty string (at 1599608).
	file8 := cvar(ctestvar_nox_file_8()).restored(t)
	pathp := cvar(ctestvar_dword_5d4594_1599588()).restored(t)
	empty := cmemmap(0x5D4594, 1599608, 1).restored(t)
	// The count of the lines of the files of the mapgen.
	lines := cmemmap(0x5D4594, 2487520, 4).restored(t)
	// The crypt file of the tests (of none before them), restored after them.
	oldCrypt := cryptfile.Global()
	cryptfile.SetGlobal(nil)
	t.Cleanup(func() {
		cryptfile.Close()
		cryptfile.SetGlobal(oldCrypt)
	})
	pathW := filepath.Join(dir, "w")
	pathC := filepath.Join(dir, "c")
	require.NoError(t, os.WriteFile(pathC, []byte("prefabs"), 0o644))
	// The buffer of the words read (past the 41 bytes of the longest), the buffer of the path (past
	// its 0x7FF bytes), and the source of the path (of up to 0x900 bytes and its zero).
	word := newCmem(t, 64)
	path := newCmem(t, 0x820)
	src := newCmem(t, 0xA00)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		if seed%4 == 3 {
			// The sets of the path: of the file of the prefabs open or not (of a value of the tests,
			// of C memory or 1: its close only closes the crypt file, and its result, a pointer, is
			// checked by cgo), of the crypt file open or not, and of a source of none or of a string
			// of up to 0x900 bytes (of the bounds of 0x7FF), with random bytes past its zero.
			f8 := []uint32{0, 0, 1, uint32(word.addr(0))}[r.IntN(4)]
			file8.set32(0, f8)
			if r.IntN(2) == 0 {
				require.NoError(t, cryptfile.OpenGlobal(pathC, cryptfile.ReadOnly, -1))
			}
			for i := range path {
				path[i] = byte(r.Uint32())
			}
			pathp.set32(0, uint32(path.addr(0)))
			empty.set8(0, []byte{0, byte(r.Uint32())}[r.IntN(2)])
			var a1 unsafe.Pointer
			n := -1
			if r.IntN(5) != 0 {
				n = []int{0, 1, 2, 0x7FE, 0x7FF, 0x800, 0x801, 0x900, r.IntN(40), r.IntN(0x901)}[r.IntN(10)]
				for i := range src {
					src[i] = byte(1 + r.IntN(255))
				}
				src.set8(n, 0)
				if n+1 < len(src) && r.IntN(2) == 0 {
					src.set8(n+1, 0)
				}
				a1 = src.ptr(0)
			}
			ret := ctest_sub_502A50(a1)
			res = append(res, "A50", n, ret, file8.u32(0) != 0, cryptfile.Global() != nil, path.clone(),
				pathp.u32(0) == uint32(path.addr(0)), empty[0])
			cryptfile.Close()
			file8.set32(0, 0)
			continue
		}
		// The reads of the words of a file: plain or of the crypt (of whole blocks of 8 bytes, and
		// of bytes past them in some), after reads of up to 5 bytes, and of a last error set before
		// (of a plain file: its reads clear it; of the crypt, of its bytes buffered: the C code
		// then reads one byte only), of up to 4 reads of a function.
		data := testWordData(r)
		enc := r.IntN(2) == 0
		key := []int{23, 13, 1}[r.IntN(3)]
		raw := data
		if enc {
			for len(data)%crypt.Block != 0 {
				data = append(data, []byte{'\n', ' ', 'a', '/', byte(r.Uint32())}[r.IntN(5)])
			}
			raw = append([]byte(nil), data...)
			require.NoError(t, crypt.Encode(raw, key))
			if r.IntN(4) == 0 {
				for k := 1 + r.IntN(7); k > 0; k-- {
					raw = append(raw, byte(r.Uint32()))
				}
			}
		}
		require.NoError(t, os.WriteFile(pathW, raw, 0o644))
		bin, err := binfile.BinfileOpen(pathW, binfile.ReadOnly)
		require.NoError(t, err)
		if enc {
			require.NoError(t, bin.SetKey(key))
		}
		h := unsafe.Pointer(NewFileHandle(bin.File))
		if k := r.IntN(6); k > 0 && r.IntN(2) == 0 {
			var pre [5]byte
			n, err := bin.Read(pre[:k])
			if err != nil {
				bin.File.Err = err
			}
			res = append(res, k, n, pre[:n])
		}
		if r.IntN(5) == 0 {
			bin.File.Err = io.ErrUnexpectedEOF
		}
		lines.set32(0, []uint32{0, 0xFFFFFFFF, 0x7FFFFFFF, r.Uint32()}[r.IntN(4)])
		which := r.IntN(3)
		res = append(res, enc, key, data, len(raw), which)
		for op := 1 + r.IntN(4); op > 0; op-- {
			fill := byte(r.Uint32())
			for i := range word {
				word[i] = fill
			}
			var ret int32
			switch which {
			case 0:
				ret = ctest_nox_xxx_readStr_517090((*FILE)(h), word.ptr(0))
			case 1:
				ret = ctest_sub_51E570((*FILE)(h), word.ptr(0))
			default:
				ret = ctest_nox_xxx_parseString_409470((*FILE)(h), word.ptr(0))
			}
			res = append(res, ret, word.clone(), lines.u32(0), bin.File.Err != nil)
		}
		// The bytes after the reads.
		var post [3]byte
		n, err := bin.Read(post[:])
		res = append(res, n, post[:n], err != nil)
		Nox_fs_close((*FILE)(h))
	}
	require.Equal(t, "071154c382f9e2b9ee7b0b020bc4d9d205150239", hashResults(res...))
}
