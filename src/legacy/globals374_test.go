package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/stretchr/testify/require"
)

func wideString374(t *testing.T, s string) *wide374 {
	p, free := alloc.CString16(s)
	t.Cleanup(free)
	return (*wide374)(unsafe.Pointer(p))
}
func TestStrings374Copy(t *testing.T) {
	d := (*wide374)(newCmem(t, 128).ptr(0))
	a, b := wideString374(t, "A💡"), wideString374(t, "β")
	require.Equal(t, 3, len374(a))
	require.Same(t, d, copy374(d, a))
	require.Same(t, d, cat374(d, nil))
	require.Same(t, d, cat374(d, b))
	require.Zero(t, cmp374(d, wideString374(t, "A💡β")))
	require.Same(t, &unsafe.Slice(d, 5)[3], chr374(d, 'β'))
	require.Nil(t, chr374(d, 0))
	require.Nil(t, chr374(d, 'a'))
	require.Equal(t, 1, span374(d, wideString374(t, "AB")))
	require.Same(t, d, bounded374(d, b, 4))
	require.Equal(t, []wide374{'β', 0, 0, 0}, unsafe.Slice(d, 4))
	*d = 9
	bounded374(d, a, 0)
	require.Equal(t, wide374(9), *d)
	copy374(d, a)
	bounded374(d, b, 1)
	require.Equal(t, 3, len374(d))
	require.Same(t, d, itow374(-255, d, 16))
	require.Zero(t, cmp374(d, wideString374(t, "-ff")))
}
func TestStrings374Compare(t *testing.T) {
	a, b := wideString374(t, "Apple"), wideString374(t, "apple")
	require.Zero(t, cmp374(a, a))
	require.Equal(t, -1, cmp374(nil, b))
	require.Equal(t, 1, cmp374(a, nil))
	require.Equal(t, -32, cmp374(a, b))
	require.Zero(t, fold374(a, b))
	require.Equal(t, -25, fold374(a, wideString374(t, "Z")))
	for _, tc := range []struct {
		a, b    string
		n, want int
	}{{"Alice", "aLICE", -1, 0}, {"A", "z", -1, -1}, {"Z", "a", -1, 1}, {"a", "ab", -1, -1}, {"ab", "ax", 0, 0}, {"ab", "Ax", 1, 0}, {"ab", "Ax", 2, -1}, {"ax", "a", 4, 1}} {
		x, fx := alloc.CString(tc.a)
		y, fy := alloc.CString(tc.b)
		require.Equal(t, tc.want, narrow374(x, y, tc.n))
		fx()
		fy()
	}
}
func TestStrings374Tokens(t *testing.T) {
	d := wideString374(t, ",;")
	s := wideString374(t, ",;foo,,bar")
	require.Zero(t, cmp374(tok374(s, d), wideString374(t, "foo")))
	require.Zero(t, cmp374(tok374(nil, d), wideString374(t, "bar")))
	require.Nil(t, tok374(nil, d))
	require.Nil(t, tok374(nil, d))
	require.Nil(t, tok374(wideString374(t, ",,"), d))
}
func TestStrings374Numbers(t *testing.T) {
	for _, tc := range []struct {
		s          string
		base, v, n int
	}{{" -0x1F!", 0, -31, 6}, {"077β", 0, 63, 3}, {"xyz", 10, 0, 0}, {"2147483648", 10, 2147483647, 10}, {"-2147483650", 10, -2147483648, 11}, {"z", 36, 35, 1}} {
		p := wideString374(t, tc.s)
		v, n := parse374(p, tc.base, true)
		require.Equal(t, tc.v, v)
		require.Equal(t, tc.n, n)
		v, _ = parse374(p, tc.base, false)
		require.Equal(t, tc.v, v)
	}
}
