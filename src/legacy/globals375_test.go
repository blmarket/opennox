package legacy

import (
	"math"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// cstr375 is s as a NUL-terminated C string in C memory.
func cstr375(t *testing.T, s string) unsafe.Pointer {
	m := newCmem(t, len(s)+1)
	copy(m, s)
	return m.ptr(0)
}

// wstr375 is s as a NUL-terminated wchar2_t string in C memory.
func wstr375(t *testing.T, s string) unsafe.Pointer {
	u := utf16.Encode([]rune(s))
	m := newCmem(t, 2*len(u)+2)
	for i, c := range u {
		m.set16(2*i, c)
	}
	return m.ptr(0)
}

// wstr375Read reads the wchar2_t string at p.
func wstr375Read(p unsafe.Pointer) string {
	var u []uint16
	for i := 0; ; i++ {
		c := *(*uint16)(unsafe.Add(p, 2*i))
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}

type printf375Case struct {
	format string
	args   func(t *testing.T) []any
	want   string
}

func printf375Args(args ...any) func(t *testing.T) []any {
	return func(t *testing.T) []any { return args }
}

// printf375Common are the cases with the same results for both formatters (with %s being of their width).
var printf375Common = []printf375Case{
	{"", printf375Args(), ""},
	{"plain text", printf375Args(), "plain text"},
	{"%d", printf375Args(0), "0"},
	{"%d", printf375Args(42), "42"},
	{"%d", printf375Args(-42), "-42"},
	{"%i|%d", printf375Args(-2147483648, 2147483647), "-2147483648|2147483647"},
	{"%5d|", printf375Args(42), "   42|"},
	{"%05d|", printf375Args(42), "00042|"},
	{"%05d|", printf375Args(-42), "00-42|"},
	{"%-5d|", printf375Args(42), "   42|"},
	{"%+d|", printf375Args(42), "42|"},
	{"%.3d|", printf375Args(7), "007|"},
	{"%6.3d|", printf375Args(7), "   007|"},
	{"%06.3d|", printf375Args(7), "000007|"},
	{"%.0d|", printf375Args(7), "7|"},
	{"%2d|", printf375Args(12345), "12345|"},
	{"%u", printf375Args(uint32(3000000000)), "-1294967296"},
	{"%u", printf375Args(uint32(123)), "123"},
	{"%x", printf375Args(uint32(0xbeef)), "beef"},
	{"%X", printf375Args(uint32(0xbeef)), "BEEF"},
	{"%08X", printf375Args(uint32(0xbeef)), "0000BEEF"},
	{"%x", printf375Args(uint32(0xffffffff)), "-1"},
	{"%o", printf375Args(uint32(8)), "10"},
	{"%c%c", printf375Args('a', 'Z'), "aZ"},
	{"100%%", printf375Args(), "100%"},
	{"wow%!", printf375Args(), "wow!"},
	{"%d %d %d %d %d %d", printf375Args(1, 2, 3, 4, 5, 6), "1 2 3 4 5 6"},
}

func TestPrintf375Narrow(t *testing.T) {
	cases := append([]printf375Case{
		{"%s", func(t *testing.T) []any { return []any{cstr375(t, "hello")} }, "hello"},
		{"[%s]", printf375Args(unsafe.Pointer(nil)), "[(null)]"},
		{"[%S]", func(t *testing.T) []any { return []any{wstr375(t, "wide")} }, "[wide]"},
		{"[%S]", printf375Args(unsafe.Pointer(nil)), "[(null)]"},
		{"%s = %s", func(t *testing.T) []any { return []any{cstr375(t, "a"), cstr375(t, "b")} }, "a = b"},
		{"%s:%d", func(t *testing.T) []any { return []any{cstr375(t, "map"), 3} }, "map:3"},
	}, printf375Common...)
	for _, c := range cases {
		t.Run(c.format, func(t *testing.T) {
			dst := newCmem(t, 256)
			for i := range dst {
				dst[i] = 0xAA
			}
			n := ctest375Sprintf(dst.ptr(0), cstr375(t, c.format), c.args(t)...)
			require.Equal(t, len(c.want), n)
			require.Equal(t, c.want, string(dst[:n]))
			require.Equal(t, byte(0), dst[n])
			require.Equal(t, byte(0xAA), dst[n+1])
		})
	}
}

func TestPrintf375NarrowTruncatesWide(t *testing.T) {
	dst := newCmem(t, 64)
	w := newCmem(t, 8)
	w.set16(0, 0x141) // 'Ł'
	w.set16(2, 'x')
	n := ctest375Sprintf(dst.ptr(0), cstr375(t, "%S"), w.ptr(0))
	require.Equal(t, 2, n)
	require.Equal(t, []byte{0x41, 'x', 0}, []byte(dst[:3]))
}

func TestPrintf375Wide(t *testing.T) {
	cases := append([]printf375Case{
		{"%s", func(t *testing.T) []any { return []any{wstr375(t, "hello")} }, "hello"},
		{"[%s]", printf375Args(unsafe.Pointer(nil)), "[(null)]"},
		{"[%S]", func(t *testing.T) []any { return []any{cstr375(t, "narrow")} }, "[narrow]"},
		{"[%S]", printf375Args(unsafe.Pointer(nil)), "[(null)]"},
		{"%s - %d", func(t *testing.T) []any { return []any{wstr375(t, "Łódź"), 5} }, "Łódź - 5"},
		{"%d) %s", func(t *testing.T) []any { return []any{3, wstr375(t, "name")} }, "3) name"},
		{"X:%d\tY:%d", printf375Args(-1, 2), "X:-1\tY:2"},
		{"%f", printf375Args(1.5), "1.50000"},
		{"%.2f", printf375Args(3.14159), "3.14"},
		{"%.0f", printf375Args(2.5), "2.50000"},
		{"%.1f|%.1f", printf375Args(0.25, 0.35), "0.2|0.3"},
		{"%.3f", printf375Args(1e20), "100000000000000000000.000"},
		// The legacy formatter uses a 32-byte temporary buffer per float.
		{"%.32f|%d", printf375Args(1.5, 7), "1.50000000000000000000000000000|7"},
		{"%f|%f|%f", printf375Args(math.Inf(1), math.Inf(-1), math.NaN()), "inf|-inf|nan"},
		{"%f|%d", printf375Args(-0.25, 7), "-0.25000|7"},
		{"Ł%c", printf375Args(0x105), "Łą"},
	}, printf375Common...)
	for _, c := range cases {
		t.Run(c.format, func(t *testing.T) {
			dst := newCmem(t, 512)
			for i := range dst {
				dst[i] = 0xAA
			}
			n := ctest375Swprintf(dst.ptr(0), wstr375(t, c.format), c.args(t)...)
			require.Equal(t, len(utf16.Encode([]rune(c.want))), n)
			require.Equal(t, c.want, wstr375Read(dst.ptr(0)))
			require.Equal(t, uint16(0xAAAA), dst.u16(2*n+2))
		})
	}
}

func TestPrintf375WideHighChars(t *testing.T) {
	dst := newCmem(t, 64)
	s := newCmem(t, 8)
	s.set8(0, 0xE9)
	s.set8(1, 'x')
	n := ctest375Swprintf(dst.ptr(0), wstr375(t, "%S"), s.ptr(0))
	require.Equal(t, 2, n)
	require.Equal(t, uint16(0xE9), dst.u16(0))
	require.Equal(t, uint16('x'), dst.u16(2))
	require.Equal(t, uint16(0), dst.u16(4))
}
