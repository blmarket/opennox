package legacy

import (
	"math"
	"testing"
	"unsafe"
)

func TestCLibStringAndMemory(t *testing.T) {
	var buf [32]int8
	src := append([]byte("hello"), 0)
	cStrcpy(&buf[0], (*int8)(unsafe.Pointer(&src[0])))
	if got := cGoString(&buf[0]); got != "hello" {
		t.Fatalf("cStrcpy = %q", got)
	}
	if got := cStrlen(&buf[0]); got != 5 {
		t.Fatalf("cStrlen = %d", got)
	}
	tail := append([]byte(" world"), 0)
	cStrcat(&buf[0], (*int8)(unsafe.Pointer(&tail[0])))
	if got := cGoString(&buf[0]); got != "hello world" {
		t.Fatalf("cStrcat = %q", got)
	}
	if p := cStrchr(&buf[0], 'w'); cGoString(p) != "world" {
		t.Fatalf("cStrchr = %q", cGoString(p))
	}
	if p := cStrrchr(&buf[0], 'l'); cGoString(p) != "ld" {
		t.Fatalf("cStrrchr = %q", cGoString(p))
	}
	needle := append([]byte("lo w"), 0)
	if p := cStrstr(&buf[0], (*int8)(unsafe.Pointer(&needle[0]))); cGoString(p) != "lo world" {
		t.Fatalf("cStrstr = %q", cGoString(p))
	}
	rej := append([]byte(" w"), 0)
	if n := cStrcspn(&buf[0], (*int8)(unsafe.Pointer(&rej[0]))); n != 5 {
		t.Fatalf("cStrcspn = %d", n)
	}
}

func TestCLibNumbersAndInetAddr(t *testing.T) {
	makeC := func(s string) []byte { return append([]byte(s), 0) }
	b1 := makeC("  -42xyz")
	var end *int8
	if v := cStrtol((*int8)(unsafe.Pointer(&b1[0])), &end, 10); v != -42 || cGoString(end) != "xyz" {
		t.Fatalf("cStrtol = %d, rest=%q", v, cGoString(end))
	}
	for _, tc := range []struct {
		in   string
		base int32
		want int32
		rest string
	}{
		{"0x", 0, 0, "x"},
		{"0x", 16, 0, "x"},
		{"0xz", 16, 0, "xz"},
		{"0x1a", 0, 26, ""},
		{"-0x10g", 0, -16, "g"},
		{"077", 0, 63, ""},
	} {
		b := makeC(tc.in)
		if v := cStrtol((*int8)(unsafe.Pointer(&b[0])), &end, tc.base); v != tc.want || cGoString(end) != tc.rest {
			t.Fatalf("cStrtol(%q, base=%d) = (%d, %q), want (%d, %q)", tc.in, tc.base, v, cGoString(end), tc.want, tc.rest)
		}
	}
	var out int32
	if n := cSscanfInt((*int8)(unsafe.Pointer(&makeC("")[0])), &out); n != -1 {
		t.Fatalf("cSscanfInt(\"\") = %d, want -1", n)
	}
	if n := cSscanfInt((*int8)(unsafe.Pointer(&makeC("   \t")[0])), &out); n != -1 {
		t.Fatalf("cSscanfInt(spaces) = %d, want -1", n)
	}
	if n := cSscanfInt((*int8)(unsafe.Pointer(&makeC("abc")[0])), &out); n != 0 {
		t.Fatalf("cSscanfInt(\"abc\") = %d, want 0", n)
	}
	if n := cSscanfInt((*int8)(unsafe.Pointer(&makeC("  123x")[0])), &out); n != 1 || out != 123 {
		t.Fatalf("cSscanfInt(\"  123x\") = (%d, %d), want (1, 123)", n, out)
	}
	b2 := makeC("  3.25e1abc")
	if v := cStrtof((*int8)(unsafe.Pointer(&b2[0])), &end); math.Abs(float64(v-32.5)) > 1e-6 || cGoString(end) != "abc" {
		t.Fatalf("cStrtof = %v, rest=%q", v, cGoString(end))
	}
	ip := makeC("127.0.0.1")
	if got := cInetAddr((*int8)(unsafe.Pointer(&ip[0]))); got != 0x0100007F {
		t.Fatalf("cInetAddr(127.0.0.1) = 0x%08x", got)
	}
	bad := makeC("999.0.0.1")
	if got := cInetAddr((*int8)(unsafe.Pointer(&bad[0]))); got != 0xFFFFFFFF {
		t.Fatalf("cInetAddr(bad) = 0x%08x", got)
	}
}

func TestCLibQsortAndBsearch(t *testing.T) {
	arr := []int32{50, 10, 40, 20, 30}
	cmp := func(a, b unsafe.Pointer) int32 {
		return *(*int32)(a) - *(*int32)(b)
	}
	cQsort(unsafe.Pointer(&arr[0]), uint32(len(arr)), 4, cmp)
	for i, want := range []int32{10, 20, 30, 40, 50} {
		if arr[i] != want {
			t.Fatalf("qsort[%d] = %d, want %d", i, arr[i], want)
		}
	}
	key := int32(30)
	found := cBsearch(unsafe.Pointer(&key), unsafe.Pointer(&arr[0]), uint32(len(arr)), 4, cmp)
	if found == nil || *(*int32)(found) != 30 {
		t.Fatalf("bsearch(30) failed: %v", found)
	}
}

func TestCLibStrtofGlibc(t *testing.T) {
	cases := []struct {
		in   string
		bits uint32
		off  int
	}{
		{"nan", 0x7fc00000, 3},
		{"NaN", 0x7fc00000, 3},
		{"-nan", 0xffc00000, 4},
		{"+NAN", 0x7fc00000, 4},
		{"nan(", 0x7fc00000, 3},
		{"nan()", 0x7fc00000, 5},
		{"nan(12)", 0x7fc0000c, 7},
		{"nan(0x7f_Z)", 0x7fc00000, 11},
		{"nan(1 2)", 0x7fc00000, 3},
		{"nan(-1)", 0x7fc00000, 3},
		{"inf", 0x7f800000, 3},
		{"-INF", 0xff800000, 4},
		{"+Inf", 0x7f800000, 4},
		{"infinity", 0x7f800000, 8},
		{"INFINITY", 0x7f800000, 8},
		{"-infinit", 0xff800000, 4},
		{"infin", 0x7f800000, 3},
		{"0x", 0x00000000, 1},
		{"-0x", 0x80000000, 2},
		{"0x1p3", 0x41000000, 5},
		{"0X1P-3", 0x3e000000, 6},
		{"0x.8p1", 0x3f800000, 6},
		{"0x1.8p+1", 0x40400000, 8},
		{"0xAbC.dEfp-2", 0x442bcdef, 12},
		{"0x1p", 0x3f800000, 3},
		{"0x1e3", 0x43f18000, 5},
		{"0x.p1", 0x00000000, 1},
		{"1e40", 0x7f800000, 4},
		{"-1e39", 0xff800000, 5},
		{"1e-50", 0x00000000, 5},
		{"3.4028235e38", 0x7f7fffff, 12},
		{"3.4028236e38", 0x7f800000, 12},
		{"3.40282357e38", 0x7f800000, 13},
		{"1.17549435e-38", 0x00800000, 14},
		{"1.4e-45", 0x00000001, 7},
		{"7e-46", 0x00000000, 5},
		{"0.000000000000000000000000000000000000000000001401298464324817", 0x00000001, 62},
		{"16777217", 0x4b800000, 8},
		{"16777219", 0x4b800002, 8},
		{"-0", 0x80000000, 2},
	}
	for _, tc := range cases {
		b := append([]byte(tc.in), 0)
		p := (*int8)(unsafe.Pointer(&b[0]))
		var end *int8
		got := cStrtof(p, &end)
		gotBits := math.Float32bits(got)
		gotOff := int(uintptr(unsafe.Pointer(end)) - uintptr(unsafe.Pointer(p)))
		if gotBits != tc.bits || gotOff != tc.off {
			t.Errorf("%q: got bits=%08x off=%d, want bits=%08x off=%d", tc.in, gotBits, gotOff, tc.bits, tc.off)
		}
	}
}
