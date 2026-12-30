package legacy

import (
	"io"
	"math"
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

// Unit tests of C functions of the opens, the closes and the seeks of the file of the prefabs of
// the mapgen, and the skips of the lines of the files of the monsters and of the mapgen. The
// expected values are those of the original C code.

// testPrefabData is the bytes of a file of the prefabs of the tests: of up to 40 random bytes.
func testPrefabData(r *rand.Rand) []byte {
	b := make([]byte, r.IntN(41))
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

// testLineData is the bytes of a file of lines of the tests: of up to 24 bytes, of new lines,
// carriage returns, slashes, spaces, zeroes, letters, tabs, and random bytes.
func testLineData(r *rand.Rand) []byte {
	b := make([]byte, r.IntN(25))
	for i := range b {
		b[i] = []byte{'\n', '\n', '\r', '/', ' ', 0, 'a', '\t', byte(r.Uint32())}[r.IntN(9)]
	}
	return b
}

func TestMapgenPrefabFileSkipLines(t *testing.T) {
	initHandles()
	dir := t.TempDir()
	// The file of the prefabs (nox_file_8), the count of the prefabs and their index.
	file8 := cvar(ctestvar_nox_file_8()).restored(t)
	count := cvar(ctestvar_dword_5d4594_1599596()).restored(t)
	index := cvar(ctestvar_dword_5d4594_1599576()).restored(t)
	// The count of the lines of the files of the mapgen.
	lines := cmemmap(0x5D4594, 2487520, 4).restored(t)
	// The crypt file of the tests (of none before them), restored after them.
	oldCrypt := cryptfile.Global()
	cryptfile.SetGlobal(nil)
	t.Cleanup(func() {
		cryptfile.Close()
		cryptfile.SetGlobal(oldCrypt)
	})
	// The index of the prefabs (of 76 bytes each) is of the entries 1 to 10 of 12, so that the C
	// code reads those of 0 and 11 of its mutants of the bounds.
	prefabs := newCmem(t, 12*76)
	index.set32(0, uint32(prefabs.addr(76)))
	// The files a and b of the prefabs, and the file c of none.
	names := []string{"a", "b", "c"}
	var paths []string
	var cpaths []cmem
	for _, name := range names {
		p := filepath.Join(dir, name)
		paths = append(paths, p)
		cpaths = append(cpaths, newCstr(t, p))
	}
	pathL := filepath.Join(dir, "l")
	// pos is the offset of the file of the handle h, or -1 of a closed one; with whether its last
	// error is set.
	pos := func(h unsafe.Pointer) (int64, bool) {
		f := fileByHandle((*FILE)(h))
		off, err := f.File.Seek(0, io.SeekCurrent)
		if err != nil {
			return -1, f.Err != nil
		}
		return off, f.Err != nil
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		if seed%2 == 1 {
			// The skips of the lines of a file: plain or of the crypt (of the key of the
			// monsters, of whole blocks of 8 bytes, and of bytes past them in some), after reads
			// of up to 5 bytes, and of a last error set before (of a plain file: its reads clear
			// it; of the crypt, of its bytes buffered: the C code then reads one byte only).
			data := testLineData(r)
			enc := r.IntN(2) == 0
			raw := data
			if enc {
				for len(data)%crypt.Block != 0 {
					data = append(data, []byte{'\n', 'a', byte(r.Uint32())}[r.IntN(3)])
				}
				raw = append([]byte(nil), data...)
				require.NoError(t, crypt.Encode(raw, 23))
				if r.IntN(4) == 0 {
					for k := 1 + r.IntN(7); k > 0; k-- {
						raw = append(raw, byte(r.Uint32()))
					}
				}
			}
			require.NoError(t, os.WriteFile(pathL, raw, 0o644))
			bin, err := binfile.BinfileOpen(pathL, binfile.ReadOnly)
			require.NoError(t, err)
			if enc {
				require.NoError(t, bin.SetKey(23))
			}
			h := unsafe.Pointer(NewFileHandle(bin.File))
			if k := r.IntN(6); k > 0 {
				var pre [5]byte
				n, err := bin.Read(pre[:k])
				if err != nil {
					bin.File.Err = err
				}
				res = append(res, k, n, pre[:n])
			}
			if r.IntN(4) == 0 {
				bin.File.Err = io.ErrUnexpectedEOF
			}
			lines.set32(0, []uint32{0, 0xFFFFFFFF, 0x7FFFFFFF, r.Uint32()}[r.IntN(4)])
			var ret int32
			which := r.IntN(2)
			if which == 0 {
				ret = ctest_sub_517140((*FILE)(h))
			} else {
				ret = ctest_sub_51E630((*FILE)(h))
			}
			res = append(res, enc, len(raw), which, ret, lines.u32(0), bin.File.Err != nil)
			// The bytes after the skip.
			var post [3]byte
			n, err := bin.Read(post[:])
			res = append(res, n, post[:n], err != nil)
			Nox_fs_close((*FILE)(h))
			continue
		}
		// The opens, the closes and the seeks of the file of the prefabs, of the files a, b (of
		// none in some) and c, of the crypt file of none, a or b, and of the file of the prefabs of
		// none, of the crypt file, or of a file of a or b of the tests (at an offset).
		for i, p := range paths {
			if i == 2 {
				_ = os.Remove(p)
				continue
			}
			require.NoError(t, os.WriteFile(p, testPrefabData(r), 0o644))
		}
		// The handles seen, as their indexes, for the results.
		var hs []unsafe.Pointer
		ref := func(p unsafe.Pointer) int {
			if p == nil {
				return -1
			}
			for i, h := range hs {
				if h == p {
					return i
				}
			}
			hs = append(hs, p)
			return len(hs) - 1
		}
		if k := r.IntN(3); k != 0 {
			require.NoError(t, cryptfile.OpenGlobal(paths[k-1], cryptfile.ReadOnly, -1))
		}
		var h8 unsafe.Pointer
		if k := r.IntN(3); k == 1 && cryptfile.Global() != nil {
			h8 = unsafe.Pointer(NewFileHandle(cryptfile.Global().File.File))
		} else if k != 0 {
			bin, err := binfile.BinfileOpen(paths[r.IntN(2)], binfile.ReadOnly)
			require.NoError(t, err)
			h8 = unsafe.Pointer(NewFileHandle(bin.File))
		}
		file8.set32(0, uint32(uintptr(h8)))
		ref(h8)
		if h8 != nil {
			_, err := fileByHandle((*FILE)(h8)).File.Seek(int64(r.IntN(46)), io.SeekStart)
			require.NoError(t, err)
		}
		count.set32(0, []uint32{0x80000000, 0xFFFFFFFF, 0, 1, 2, 5, 9, 10, 11, 0x7FFFFFFF, r.Uint32(),
			uint32(1 + r.IntN(11)), uint32(1 + r.IntN(11)), uint32(1 + r.IntN(11))}[r.IntN(14)])
		for i := 0; i < 12; i++ {
			prefabs.set32(i*76+72, []uint32{0, 1, 2, 7, 20, 40, 41, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF,
				uint32(r.IntN(50)), r.Uint32()}[r.IntN(12)])
		}
		for op := 1 + r.IntN(6); op > 0; op-- {
			switch r.IntN(6) {
			case 0, 1:
				i := r.IntN(3)
				ret := uintptr(ctest_sub_502DA0(cpaths[i].ptr(0)))
				res = append(res, "DA0", i, ret)
			case 2:
				res = append(res, "DF0", ref(ctest_sub_502DF0()))
			default:
				n := int32(count.u32(0))
				a1 := []int32{math.MinInt32, -2, -1, 0, 1, 2, 9, 10, n - 1, n, n + 1, int32(r.Uint32()),
					int32(r.IntN(10)), int32(r.IntN(10)), int32(r.IntN(10)), int32(r.IntN(10))}[r.IntN(16)]
				if a1 >= 10 && a1 < n {
					a1 = int32(r.IntN(10))
				}
				res = append(res, "E10", a1, ref(ctest_sub_502E10(a1)))
			}
			// The file of the prefabs, the crypt file (of its file and its mode), and the offsets
			// of the files of the handles.
			res = append(res, ref(unsafe.Pointer(uintptr(file8.u32(0)))))
			if g := cryptfile.Global(); g != nil {
				res = append(res, filepath.Base(g.File.File.Name()), g.ReadOnly(), ref(g.File.File.Handle))
			} else {
				res = append(res, "none")
			}
			for _, h := range hs {
				off, e := pos(h)
				res = append(res, off, e)
			}
		}
		// The bytes of the crypt file (of no key), its close, and the files.
		if g := cryptfile.Global(); g != nil {
			var buf [8]byte
			n, err := g.File.Read(buf[:])
			res = append(res, n, buf[:n], err != nil)
		}
		cryptfile.Close()
		for _, h := range hs {
			Nox_fs_close((*FILE)(h))
		}
		file8.set32(0, 0)
		for _, p := range paths {
			b, err := os.ReadFile(p)
			res = append(res, b, os.IsNotExist(err))
		}
	}
	require.Equal(t, "e50d245bd3d6eb7480a8f88ab790cc45f18eeb6d", hashResults(res...))
}
