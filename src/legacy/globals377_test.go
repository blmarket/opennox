package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of the string functions of noxstring.c. The expected values are those of the original
// C code.

func TestItow377(t *testing.T) {
	for _, c := range []struct {
		v, radix int32
		want     string
	}{
		{0, 10, "0"}, {-123, 10, "-123"}, {2147483647, 10, "2147483647"}, {-2147483648, 10, "-2147483648"},
		{255, 16, "ff"}, {-1, 16, "-1"}, {8, 8, "10"}, {35, 36, "z"},
	} {
		dst := newCmem(t, 64)
		require.Equal(t, dst.ptr(0), ctest377Itow(c.v, dst.ptr(0), c.radix))
		require.Equal(t, c.want, wstr375Read(dst.ptr(0)))
	}
}

func TestWcscatCpyLen377(t *testing.T) {
	dst := newCmem(t, 64)
	require.Equal(t, dst.ptr(0), ctest377Wcscpy(dst.ptr(0), wstr375(t, "ab")))
	require.Equal(t, "ab", wstr375Read(dst.ptr(0)))
	require.Equal(t, dst.ptr(0), ctest377Wcscat(dst.ptr(0), wstr375(t, "cdŁ")))
	require.Equal(t, "abcdŁ", wstr375Read(dst.ptr(0)))
	require.Equal(t, dst.ptr(0), ctest377Wcscat(dst.ptr(0), nil))
	require.Equal(t, "abcdŁ", wstr375Read(dst.ptr(0)))
	require.Equal(t, uint32(5), ctest377Wcslen(dst.ptr(0)))
	require.Equal(t, uint32(0), ctest377Wcslen(wstr375(t, "")))
	require.Equal(t, dst.ptr(0), ctest377Wcscpy(dst.ptr(0), wstr375(t, "")))
	require.Equal(t, uint16(0), dst.u16(0))
	require.Equal(t, uint16('b'), dst.u16(2))
}

func TestWcschrSpn377(t *testing.T) {
	s := wstr375(t, "hello, world")
	require.Equal(t, unsafe.Add(s, 2*4), ctest377Wcschr(s, 'o'))
	require.Nil(t, ctest377Wcschr(s, 'z'))
	require.Nil(t, ctest377Wcschr(s, 0))
	require.Equal(t, uint32(4), ctest377Wcsspn(s, wstr375(t, "lhe")))
	require.Equal(t, uint32(0), ctest377Wcsspn(s, wstr375(t, "")))
	require.Equal(t, uint32(12), ctest377Wcsspn(s, wstr375(t, "helo, wrd")))
}

func TestWcscmp377(t *testing.T) {
	a := wstr375(t, "abc")
	require.Equal(t, int32(0), ctest377Wcscmp(a, a))
	require.Equal(t, int32(0), ctest377Wcscmp(nil, nil))
	require.Equal(t, int32(-1), ctest377Wcscmp(nil, a))
	require.Equal(t, int32(1), ctest377Wcscmp(a, nil))
	require.Equal(t, int32(0), ctest377Wcscmp(a, wstr375(t, "abc")))
	require.Equal(t, int32(-1), ctest377Wcscmp(a, wstr375(t, "abd")))
	require.Equal(t, int32(-99), ctest377Wcscmp(wstr375(t, "ab"), a))
	require.Equal(t, int32(99), ctest377Wcscmp(a, wstr375(t, "ab")))
	hi := newCmem(t, 4)
	hi.set16(0, 0xFFFF)
	require.Equal(t, int32(0xFFFF-'a'), ctest377Wcscmp(hi.ptr(0), a))
}

func TestWcsncpy377(t *testing.T) {
	dst := newCmem(t, 16)
	for i := range dst {
		dst[i] = 0xEE
	}
	require.Equal(t, dst.ptr(0), ctest377Wcsncpy(dst.ptr(0), wstr375(t, "ab"), 5))
	require.Equal(t, []uint16{'a', 'b', 0, 0, 0, 0xEEEE}, []uint16{dst.u16(0), dst.u16(2), dst.u16(4), dst.u16(6), dst.u16(8), dst.u16(10)})
	ctest377Wcsncpy(dst.ptr(0), wstr375(t, "wxyz"), 2)
	require.Equal(t, []uint16{'w', 'x', 0}, []uint16{dst.u16(0), dst.u16(2), dst.u16(4)})
	ctest377Wcsncpy(dst.ptr(0), wstr375(t, "q"), 0)
	require.Equal(t, uint16('w'), dst.u16(0))
}

func TestWcstok377(t *testing.T) {
	s := wstr375(t, "  a,bc,, d ")
	delim := wstr375(t, " ,")
	var toks []any
	for p := ctest377Wcstok(s, delim); p != nil; p = ctest377Wcstok(nil, delim) {
		toks = append(toks, int(uintptr(p)-uintptr(s))/2, wstr375Read(p))
	}
	require.Equal(t, []any{2, "a", 4, "bc", 9, "d"}, toks)
	require.Nil(t, ctest377Wcstok(nil, delim))

	// Of the last token at the end of the string.
	s = wstr375(t, "x y")
	require.Equal(t, s, ctest377Wcstok(s, delim))
	require.Equal(t, unsafe.Add(s, 4), ctest377Wcstok(nil, delim))
	require.Equal(t, "y", wstr375Read(unsafe.Add(s, 4)))
	require.Nil(t, ctest377Wcstok(nil, delim))
	require.Nil(t, ctest377Wcstok(nil, delim))
	require.Nil(t, ctest377Wcstok(wstr375(t, " ,, "), delim))
}

func TestCaseCmp377(t *testing.T) {
	require.Equal(t, int32(0), ctest377Wcsicmp(wstr375(t, "Hello"), wstr375(t, "hELLO")))
	require.Equal(t, int32(-1), ctest377Wcsicmp(wstr375(t, "a"), wstr375(t, "B")))
	require.Equal(t, int32(3), ctest377Wcsicmp(wstr375(t, "Ad"), wstr375(t, "aA")))
	require.Equal(t, int32(-'x'), ctest377Wcsicmp(wstr375(t, "ab"), wstr375(t, "abX")))
	// Of towlower of the C locale, which changes only A-Z.
	require.Equal(t, int32(-1), ctest377Wcsicmp(wstr375(t, "ŁÓDŹ"), wstr375(t, "łódź")))
	require.Equal(t, int32(-32), ctest377Wcsicmp(wstr375(t, "ΣΑ"), wstr375(t, "σα")))
	require.Equal(t, int32(0), ctest377Wcsicmp(wstr375(t, "Łx"), wstr375(t, "ŁX")))

	require.Equal(t, int32(0), ctest377Strcmpi(cstr375(t, "Hello"), cstr375(t, "hELLO")))
	require.Equal(t, int32(-1), ctest377Strcmpi(cstr375(t, "abc"), cstr375(t, "ABD")))
	require.Equal(t, int32(1), ctest377Strcmpi(cstr375(t, "b"), cstr375(t, "A")))
	require.Equal(t, int32(1), ctest377Strcmpi(cstr375(t, "ab"), cstr375(t, "a")))
	require.Equal(t, int32(0), ctest377Strcmpi(cstr375(t, ""), cstr375(t, "")))
	require.Equal(t, int32(-1), ctest377Strcmpi(cstr375(t, "\xC0"), cstr375(t, "\xE0")))
	require.Equal(t, int32(1), ctest377Strcmpi(cstr375(t, "\xC0"), cstr375(t, "a")))

	require.Equal(t, int32(0), ctest377Strnicmp(cstr375(t, "abc"), cstr375(t, "xyz"), 0))
	require.Equal(t, int32(0), ctest377Strnicmp(cstr375(t, "abX"), cstr375(t, "ABY"), 2))
	require.Equal(t, int32(-1), ctest377Strnicmp(cstr375(t, "abX"), cstr375(t, "ABY"), 3))
	require.Equal(t, int32(1), ctest377Strnicmp(cstr375(t, "abc"), cstr375(t, "AB"), 5))
	require.Equal(t, int32(0), ctest377Strnicmp(cstr375(t, "ab"), cstr375(t, "AB"), 5))
	require.Equal(t, int32(0), ctest377Strnicmp(cstr375(t, "abc"), cstr375(t, "abd"), -1+3))
}

func TestWcstol377(t *testing.T) {
	for _, c := range []struct {
		s    string
		base int32
		want int32
		end  int
	}{
		{"123", 10, 123, 3},
		{"  -42xyz", 10, -42, 5},
		{"+7", 10, 7, 2},
		{"\t\n 9", 10, 9, 4},
		{"0x1F", 16, 31, 4},
		{"0x1F", 0, 31, 4},
		{"0x1F", 10, 0, 1},
		{"010", 0, 8, 3},
		{"010", 10, 10, 3},
		{"zz", 36, 1295, 2},
		{"abc", 10, 0, 0},
		{"", 10, 0, 0},
		{" ", 10, 0, 0},
		{"-", 10, 0, 0},
		{"0x", 16, 0, 1},
		{"99999999999", 10, 2147483647, 11},
		{"-99999999999", 10, -2147483648, 12},
		{"2147483648", 10, 2147483647, 10},
		{"-2147483648", 10, -2147483648, 11},
		{"Ł12", 10, 0, 0},
		{"12Ł", 10, 12, 2},
		{"1010", 2, 10, 4},
		{"1012", 2, 5, 3},
	} {
		v, end := ctest377Wcstol(wstr375(t, c.s), c.base)
		require.Equal(t, c.want, v, "%q base %d", c.s, c.base)
		require.Equal(t, c.end, end, "%q base %d", c.s, c.base)
		require.Equal(t, c.want, ctest377WcstolNoEnd(wstr375(t, c.s), c.base))
	}
}
