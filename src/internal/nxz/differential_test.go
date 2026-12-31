package nxz

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/stretchr/testify/require"
)

type fakeFileInfo struct {
	size int64
}

func (f fakeFileInfo) Name() string       { return "fake" }
func (f fakeFileInfo) Size() int64        { return f.size }
func (f fakeFileInfo) Mode() fs.FileMode  { return 0644 }
func (f fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (f fakeFileInfo) IsDir() bool        { return false }
func (f fakeFileInfo) Sys() any           { return nil }

type fakeReadFile struct {
	r       io.Reader
	size    int64
	statErr error
}

func (f *fakeReadFile) Read(p []byte) (int, error) { return f.r.Read(p) }
func (f *fakeReadFile) Close() error               { return nil }
func (f *fakeReadFile) Stat() (fs.FileInfo, error) {
	if f.statErr != nil {
		return nil, f.statErr
	}
	return fakeFileInfo{size: f.size}, nil
}

type failOnNthWriter struct {
	failAt int
	writes int
	err    error
}

func (w *failOnNthWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes == w.failAt {
		return 0, w.err
	}
	return len(p), nil
}

func (w *failOnNthWriter) Close() error { return nil }

func TestDifferentialCodecRoundTrip(t *testing.T) {
	for _, c := range codecCases() {
		t.Run(c.name, func(t *testing.T) {
			src := c.data()
			chunk := c.chunk
			if chunk == 0 {
				chunk = 500000
			}
			z := compressStream(t, src, chunk)
			require.Equal(t, c.hash, hashBytes(z))
			got := decompressStream(z, len(src), len(z))
			require.Equal(t, src, got.out)
		})
	}
}

func TestDifferentialEncTable(t *testing.T) {
	shortLast := func() *[274]uint16 {
		var c [274]uint16
		for i := range c {
			c[i] = 3
			if i < 29 {
				c[i] = 300
			}
		}
		return &c
	}
	cases := []struct {
		name   string
		counts func() *[274]uint16
		hash   string
		iters  int
		kind   int
	}{
		{name: "short-last", counts: shortLast, hash: "94b2591ac0b6e29f8bbd98c099b816d92ce2fbc6", iters: 1},
		{name: "zero", counts: func() *[274]uint16 { return new([274]uint16) }, hash: "9e881a6ed7c3eee91aafd73ad5b4fede5f33a87b", iters: 1},
	}
	for kind := 0; kind < 6; kind++ {
		k := kind
		cases = append(cases, struct {
			name   string
			counts func() *[274]uint16
			hash   string
			iters  int
			kind   int
		}{
			name:   "random-" + string(rune('0'+k)),
			counts: func() *[274]uint16 { return encTableCounts(newRand(uint64(100+k)), k) },
			hash:   encTableRandomHashes[k],
			iters:  2000,
			kind:   k,
		})
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHashResult()
			counts := tc.counts()
			r := newRand(1)
			for i := 0; i < tc.iters; i++ {
				if i > 0 {
					counts = encTableCounts(r, tc.kind)
				}
				before := *counts
				groups, codes := encTable(counts)
				for j, v := range before {
					require.Equal(t, v>>1, counts[j])
				}
				h.add(groups, codes, *counts)
			}
			checkHash(t, tc.hash, h)
		})
	}
}

func TestDifferentialDecompressEdgeCases(t *testing.T) {
	t.Run("free_nil", func(t *testing.T) {
		compressor{}.free()
		decompressor{}.free()
	})

	t.Run("empty_input", func(t *testing.T) {
		h := newHashResult()
		decompressCall(h, nil, 10)
		checkHash(t, "6497eb9c7bb1928152cf25ef013f2cbbad7b3962", h)
	})

	t.Run("short_output_buffers", func(t *testing.T) {
		for _, tc := range []struct{ name, hash string }{
			{"short-text", "aacb7067e81d772bd55702c2c52177296bc2929e"},
			{"text-repeat", "7c075a8e2b596ab9a17e1e8587896cc2fdea2c62"},
		} {
			src := findCodecCase(t, tc.name).data()
			z := compressStream(t, src, 500000)
			h := newHashResult()
			for n := 0; n < len(src) && n < 3000; n++ {
				decompressCall(h, z, n)
			}
			checkHash(t, tc.hash, h)
		}
	})

	t.Run("invalid_symbol_index", func(t *testing.T) {
		// Group 15 has base 244 and 5 extra bits; index 31 -> 244+31=275 >= nxzSymbols (274).
		d := newDecompressor()
		defer d.free()
		src := []byte{0xff, 0xff}
		dst := make([]byte, 16)
		dleft, sleft := len(dst), len(src)
		require.False(t, d.decompress(dst, &dleft, src, &sleft))
		require.Equal(t, len(dst), dleft)
		require.Equal(t, len(src), sleft)
	})

	t.Run("bits_eof", func(t *testing.T) {
		d := newDecompressor()
		defer d.free()
		d.s.bit_cnt = 2
		si := int32(0)
		var dummy byte
		require.Equal(t, int32(-1), d.bits(4, unsafe.Pointer(&dummy), &si, 0))
		require.Equal(t, uint32(0), d.s.bit_cnt)
	})

	t.Run("readTable_eof", func(t *testing.T) {
		// Group 15 (1111) + offset 28 (11100) = symbol 272 (table rebuild), followed by 7 zero bits then EOF.
		d := newDecompressor()
		defer d.free()
		src := []byte{0xfe, 0x00}
		dst := make([]byte, 16)
		dleft, sleft := len(dst), len(src)
		require.False(t, d.decompress(dst, &dleft, src, &sleft))
		require.Equal(t, uint32(0), d.s.bit_cnt)
	})

	t.Run("copyMatch_invalid_length_symbol", func(t *testing.T) {
		var d decompressor
		require.False(t, d.copyMatch(int32(len(nxzTable1)), nil, nil, 0, nil, nil, 0, nil))
	})
}

func TestDifferentialFilesAndErrors(t *testing.T) {
	dir := t.TempDir()
	// >500000 bytes exercises multi-chunk compression in CompressFile.
	src := genLZ(newRand(30), 550000, 64, 70000, 300, 0.1)
	mname := filepath.Join(dir, "test.map")
	zname := filepath.Join(dir, "test.nxz")
	oname := filepath.Join(dir, "out.map")
	require.NoError(t, os.WriteFile(mname, src, 0644))

	require.NoError(t, CompressFile(mname, zname))
	require.NoError(t, DecompressFile(zname, oname))
	got, err := os.ReadFile(oname)
	require.NoError(t, err)
	require.True(t, bytes.Equal(src, got))

	// Path validation & open/create errors.
	require.Error(t, CompressFile("", zname))
	require.Error(t, CompressFile(mname, ""))
	require.Error(t, CompressFile(filepath.Join(dir, "missing"), zname))
	require.Error(t, CompressFile(mname, filepath.Join(dir, "nodir", "out.nxz")))

	require.Error(t, DecompressFile("", oname))
	require.Error(t, DecompressFile(zname, ""))
	require.Error(t, DecompressFile(filepath.Join(dir, "missing"), oname))
	require.Error(t, DecompressFile(zname, filepath.Join(dir, "nodir", "out.map")))

	// Truncated header (< 4 bytes) fails ReadFull in DecompressFile.
	shortFile := filepath.Join(dir, "short.nxz")
	require.NoError(t, os.WriteFile(shortFile, []byte{1, 2}, 0644))
	require.Error(t, DecompressFile(shortFile, oname))

	// Valid 4-byte size header + invalid symbol stream exercises !d.decompress break path.
	corruptFile := filepath.Join(dir, "corrupt.nxz")
	corrupt := make([]byte, 6)
	binary.LittleEndian.PutUint32(corrupt[:4], 16)
	corrupt[4], corrupt[5] = 0xff, 0xff
	require.NoError(t, os.WriteFile(corruptFile, corrupt, 0644))
	corruptOut := filepath.Join(dir, "corrupt.map")
	require.NoError(t, DecompressFile(corruptFile, corruptOut))
	corruptGot, err := os.ReadFile(corruptOut)
	require.NoError(t, err)
	require.Len(t, corruptGot, 16)

	// Hooked I/O error paths for Stat, ReadFull, and Write.
	t.Run("io_error_hooks", func(t *testing.T) {
		origOpen, origCreate := openFile, createFile
		t.Cleanup(func() {
			openFile = origOpen
			createFile = origCreate
		})

		statErr := errors.New("stat failed")
		writeErr := errors.New("write failed")

		// DecompressFile: Stat error.
		openFile = func(name string) (nxzReadFile, error) {
			return &fakeReadFile{r: bytes.NewReader(nil), statErr: statErr}, nil
		}
		require.ErrorIs(t, DecompressFile("a", "b"), statErr)

		// DecompressFile: payload ReadFull error (stat says 14 bytes -> 10 byte payload, reader only has 4 header bytes).
		hdr := make([]byte, 4)
		binary.LittleEndian.PutUint32(hdr, 8)
		openFile = func(name string) (nxzReadFile, error) {
			return &fakeReadFile{r: bytes.NewReader(hdr), size: 14}, nil
		}
		require.Error(t, DecompressFile("a", "b"))

		// DecompressFile: output Write error.
		openFile = origOpen
		createFile = func(name string) (io.WriteCloser, error) {
			return &failOnNthWriter{failAt: 1, err: writeErr}, nil
		}
		require.ErrorIs(t, DecompressFile(zname, "b"), writeErr)

		// CompressFile: Stat error.
		createFile = origCreate
		openFile = func(name string) (nxzReadFile, error) {
			return &fakeReadFile{r: bytes.NewReader(nil), statErr: statErr}, nil
		}
		require.ErrorIs(t, CompressFile("a", "b"), statErr)

		// CompressFile: payload ReadFull error (stat says 10 bytes, reader empty).
		openFile = func(name string) (nxzReadFile, error) {
			return &fakeReadFile{r: bytes.NewReader(nil), size: 10}, nil
		}
		require.Error(t, CompressFile("a", "b"))

		// CompressFile: 1st Write (header) fails.
		openFile = func(name string) (nxzReadFile, error) {
			return &fakeReadFile{r: bytes.NewReader([]byte("hello world")), size: 11}, nil
		}
		createFile = func(name string) (io.WriteCloser, error) {
			return &failOnNthWriter{failAt: 1, err: writeErr}, nil
		}
		require.ErrorIs(t, CompressFile("a", "b"), writeErr)

		// CompressFile: 2nd Write (compressed body) fails.
		openFile = func(name string) (nxzReadFile, error) {
			return &fakeReadFile{r: bytes.NewReader([]byte("hello world")), size: 11}, nil
		}
		createFile = func(name string) (io.WriteCloser, error) {
			return &failOnNthWriter{failAt: 2, err: writeErr}, nil
		}
		require.ErrorIs(t, CompressFile("a", "b"), writeErr)
	})
}
