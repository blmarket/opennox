package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Unit tests of the C functions of memfile.c. The expected values are those of the original C code.

func testMemfileData(n int) ([]byte, func()) {
	data, free := alloc.Make([]byte{}, n)
	for i := range data {
		data[i] = byte(0x80 + i*7)
	}
	return data, free
}

func TestMemfileReadInts(t *testing.T) {
	data, free := testMemfileData(32)
	defer free()
	v, o := ctestMemfileReadInts(data, 3)
	require.Equal(t, [6]int64{-107, 156, -21853, 47281, -724711745, 4041859803}, v)
	require.Equal(t, [6]int{4, 5, 7, 9, 13, 17}, o)
	// No data: nothing is read.
	v, o = ctestMemfileReadInts(nil, 0)
	require.Equal(t, [6]int64{}, v)
	require.Equal(t, [6]int{}, o)
}

func TestMemfileSkip(t *testing.T) {
	data, free := testMemfileData(32)
	defer free()
	require.Equal(t, 13, ctestMemfileSkip(data, 3, 10))
	require.Equal(t, 8, ctestMemfileSkip(data, 13, -5))
	require.Equal(t, 0, ctestMemfileSkip(nil, 0, 10))
}

func TestMemfileRead(t *testing.T) {
	data, free := testMemfileData(40)
	defer free()
	dst, dfree := alloc.Make([]byte{}, 64)
	defer dfree()
	var res []any
	for _, c := range []struct {
		sz  uint32
		cnt int32
		off int
	}{
		{1, 10, 0}, {4, 3, 5}, {3, 4, 30}, {8, 5, 38}, {2, 1, 40}, {1, 0, 7}, {5, 2, 31},
	} {
		clear(dst)
		r, off := ctestMemfileRead(dst, c.sz, c.cnt, data, c.off)
		res = append(res, r, off, dst)
	}
	require.Equal(t, "c2ea87cca161d793db81e42694b3b4c886d1adee", hashResults(res...))
}

func TestMemfileRead64Align(t *testing.T) {
	data, free := testMemfileData(40)
	defer free()
	dst, dfree := alloc.Make([]byte{}, 16)
	defer dfree()
	var res []any
	for off := 0; off <= 40; off++ {
		for _, c := range [][2]int32{{1, 1}, {2, 4}, {4, 1}} {
			clear(dst)
			r, o := ctestMemfileRead64Align(dst, c[0], c[1], data, off)
			res = append(res, r, o, dst)
		}
	}
	require.Equal(t, "03e92e33e382dc36b7faf3229240484a579dbf4c", hashResults(res...))
}
