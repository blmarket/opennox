package legacy

import (
	"math"
	"math/bits"
	"sort"
	"strconv"
	"time"
	"unicode"
	"unsafe"
)

func cBytePtr(s *int8) *byte {
	return (*byte)(unsafe.Pointer(s))
}

func cGoString(s *int8) string {
	if s == nil {
		return ""
	}
	n := cStrlen(s)
	if n == 0 {
		return ""
	}
	return string(unsafe.Slice(cBytePtr(s), int(n)))
}

func cGoBytes(p unsafe.Pointer, n int32) []byte {
	if p == nil || n <= 0 {
		return []byte{}
	}
	out := make([]byte, int(n))
	copy(out, unsafe.Slice((*byte)(p), int(n)))
	return out
}

func cStrlen(s *int8) uint32 {
	if s == nil {
		return 0
	}
	p := unsafe.Pointer(s)
	var n uint32
	for *(*byte)(unsafe.Add(p, uintptr(n))) != 0 {
		n++
	}
	return n
}

func cStrcpy(dst, src *int8) *int8 {
	dp := unsafe.Pointer(dst)
	sp := unsafe.Pointer(src)
	for i := uintptr(0); ; i++ {
		b := *(*byte)(unsafe.Add(sp, i))
		*(*byte)(unsafe.Add(dp, i)) = b
		if b == 0 {
			break
		}
	}
	return dst
}

func cStrncpy(dst, src *int8, n uint32) *int8 {
	dp := unsafe.Pointer(dst)
	sp := unsafe.Pointer(src)
	var i uintptr
	limit := uintptr(n)
	for ; i < limit; i++ {
		b := *(*byte)(unsafe.Add(sp, i))
		*(*byte)(unsafe.Add(dp, i)) = b
		if b == 0 {
			i++
			break
		}
	}
	for ; i < limit; i++ {
		*(*byte)(unsafe.Add(dp, i)) = 0
	}
	return dst
}

func cStrcat(dst, src *int8) *int8 {
	dlen := uintptr(cStrlen(dst))
	cStrcpy((*int8)(unsafe.Add(unsafe.Pointer(dst), dlen)), src)
	return dst
}

func cStrncat(dst, src *int8, n uint32) *int8 {
	dlen := uintptr(cStrlen(dst))
	dp := unsafe.Add(unsafe.Pointer(dst), dlen)
	sp := unsafe.Pointer(src)
	var i uintptr
	limit := uintptr(n)
	for ; i < limit; i++ {
		b := *(*byte)(unsafe.Add(sp, i))
		if b == 0 {
			break
		}
		*(*byte)(unsafe.Add(dp, i)) = b
	}
	*(*byte)(unsafe.Add(dp, i)) = 0
	return dst
}

func cStrcmp(a, b *int8) int32 {
	ap := unsafe.Pointer(a)
	bp := unsafe.Pointer(b)
	for i := uintptr(0); ; i++ {
		ca := *(*byte)(unsafe.Add(ap, i))
		cb := *(*byte)(unsafe.Add(bp, i))
		if ca != cb {
			return int32(ca) - int32(cb)
		}
		if ca == 0 {
			return 0
		}
	}
}

func cStrncmp(a, b *int8, n uint32) int32 {
	ap := unsafe.Pointer(a)
	bp := unsafe.Pointer(b)
	limit := uintptr(n)
	for i := uintptr(0); i < limit; i++ {
		ca := *(*byte)(unsafe.Add(ap, i))
		cb := *(*byte)(unsafe.Add(bp, i))
		if ca != cb {
			return int32(ca) - int32(cb)
		}
		if ca == 0 {
			return 0
		}
	}
	return 0
}

func cStrchr(s *int8, c int32) *int8 {
	if s == nil {
		return nil
	}
	target := byte(c)
	p := unsafe.Pointer(s)
	for i := uintptr(0); ; i++ {
		b := *(*byte)(unsafe.Add(p, i))
		if b == target {
			return (*int8)(unsafe.Add(p, i))
		}
		if b == 0 {
			return nil
		}
	}
}

func cStrrchr(s *int8, c int32) *int8 {
	if s == nil {
		return nil
	}
	target := byte(c)
	p := unsafe.Pointer(s)
	var last *int8
	for i := uintptr(0); ; i++ {
		b := *(*byte)(unsafe.Add(p, i))
		if b == target {
			last = (*int8)(unsafe.Add(p, i))
		}
		if b == 0 {
			return last
		}
	}
}

func cStrstr(haystack, needle *int8) *int8 {
	if haystack == nil || needle == nil {
		return nil
	}
	nlen := uintptr(cStrlen(needle))
	if nlen == 0 {
		return haystack
	}
	hp := unsafe.Pointer(haystack)
	np := unsafe.Pointer(needle)
	n0 := *(*byte)(np)
	for i := uintptr(0); ; i++ {
		b := *(*byte)(unsafe.Add(hp, i))
		if b == 0 {
			return nil
		}
		if b != n0 {
			continue
		}
		match := true
		for j := uintptr(1); j < nlen; j++ {
			hb := *(*byte)(unsafe.Add(hp, i+j))
			nb := *(*byte)(unsafe.Add(np, j))
			if hb != nb {
				match = false
				break
			}
		}
		if match {
			return (*int8)(unsafe.Add(hp, i))
		}
	}
}

func cStrcspn(s, reject *int8) uint32 {
	if s == nil {
		return 0
	}
	var rej [256]bool
	if reject != nil {
		rp := unsafe.Pointer(reject)
		for i := uintptr(0); ; i++ {
			b := *(*byte)(unsafe.Add(rp, i))
			if b == 0 {
				break
			}
			rej[b] = true
		}
	}
	sp := unsafe.Pointer(s)
	var n uint32
	for {
		b := *(*byte)(unsafe.Add(sp, uintptr(n)))
		if b == 0 || rej[b] {
			return n
		}
		n++
	}
}

func cMemset(dst unsafe.Pointer, c int32, n uint32) unsafe.Pointer {
	if dst == nil || n == 0 {
		return dst
	}
	b := byte(c)
	sl := unsafe.Slice((*byte)(dst), int(n))
	if b == 0 {
		clear(sl)
		return dst
	}
	for i := range sl {
		sl[i] = b
	}
	return dst
}

func cMemcpy(dst, src unsafe.Pointer, n uint32) unsafe.Pointer {
	if dst == nil || src == nil || n == 0 {
		return dst
	}
	copy(unsafe.Slice((*byte)(dst), int(n)), unsafe.Slice((*byte)(src), int(n)))
	return dst
}

func cMemcmp(a, b unsafe.Pointer, n uint32) int32 {
	if n == 0 {
		return 0
	}
	sa := unsafe.Slice((*byte)(a), int(n))
	sb := unsafe.Slice((*byte)(b), int(n))
	for i := 0; i < int(n); i++ {
		if sa[i] != sb[i] {
			return int32(sa[i]) - int32(sb[i])
		}
	}
	return 0
}

func isCSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f'
}

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func cStrtol(s *int8, endptr **int8, base int32) int32 {
	if s == nil {
		if endptr != nil {
			*endptr = nil
		}
		return 0
	}
	p := unsafe.Pointer(s)
	i := uintptr(0)
	for isCSpace(*(*byte)(unsafe.Add(p, i))) {
		i++
	}
	neg := false
	switch *(*byte)(unsafe.Add(p, i)) {
	case '-':
		neg = true
		i++
	case '+':
		i++
	}
	b := int(base)
	if b == 0 {
		if *(*byte)(unsafe.Add(p, i)) == '0' {
			next := *(*byte)(unsafe.Add(p, i+1))
			if (next == 'x' || next == 'X') && isHexDigit(*(*byte)(unsafe.Add(p, i+2))) {
				b = 16
				i += 2
			} else {
				b = 8
			}
		} else {
			b = 10
		}
	} else if b == 16 {
		if *(*byte)(unsafe.Add(p, i)) == '0' {
			next := *(*byte)(unsafe.Add(p, i+1))
			if (next == 'x' || next == 'X') && isHexDigit(*(*byte)(unsafe.Add(p, i+2))) {
				i += 2
			}
		}
	}
	if b < 2 || b > 36 {
		if endptr != nil {
			*endptr = s
		}
		return 0
	}
	var acc uint64
	any := false
	overflow := false
	limit := uint64(math.MaxInt32)
	if neg {
		limit = uint64(-math.MinInt32)
	}
	for {
		ch := *(*byte)(unsafe.Add(p, i))
		var d int
		switch {
		case ch >= '0' && ch <= '9':
			d = int(ch - '0')
		case ch >= 'a' && ch <= 'z':
			d = int(ch-'a') + 10
		case ch >= 'A' && ch <= 'Z':
			d = int(ch-'A') + 10
		default:
			d = -1
		}
		if d < 0 || d >= b {
			break
		}
		any = true
		i++
		if !overflow {
			acc = acc*uint64(b) + uint64(d)
			if acc > limit {
				overflow = true
			}
		}
	}
	if !any {
		if endptr != nil {
			*endptr = s
		}
		return 0
	}
	if endptr != nil {
		*endptr = (*int8)(unsafe.Add(p, i))
	}
	if overflow {
		if neg {
			return math.MinInt32
		}
		return math.MaxInt32
	}
	if neg {
		return -int32(acc)
	}
	return int32(acc)
}

func cAtoi(s *int8) int32 {
	return cStrtol(s, nil, 10)
}

func cSscanfInt(s *int8, out *int32) int32 {
	if s == nil {
		return -1
	}
	p := unsafe.Pointer(s)
	i := uintptr(0)
	for isCSpace(*(*byte)(unsafe.Add(p, i))) {
		i++
	}
	if *(*byte)(unsafe.Add(p, i)) == 0 {
		return -1
	}
	var end *int8
	v := cStrtol(s, &end, 10)
	if end == s {
		return 0
	}
	if out != nil {
		*out = v
	}
	return 1
}

// parseCFloat parses a C99 floating-point prefix at s (decimal, hex, inf/infinity, nan[(...)]).
// Returns (rawBits, endOffset, ok) where rawBits holds the exact IEEE-754 bit pattern for bitsize (32 or 64).
func parseCFloat(s *int8, bitsize int) (uint64, uintptr, bool) {
	if s == nil {
		return 0, 0, false
	}
	p := unsafe.Pointer(s)
	at := func(off uintptr) byte { return *(*byte)(unsafe.Add(p, off)) }
	lower := func(b byte) byte {
		if b >= 'A' && b <= 'Z' {
			return b + ('a' - 'A')
		}
		return b
	}
	i := uintptr(0)
	for isCSpace(at(i)) {
		i++
	}
	start := i
	neg := false
	switch at(i) {
	case '-':
		neg = true
		i++
	case '+':
		i++
	}
	// Check INF / INFINITY
	if lower(at(i)) == 'i' && lower(at(i+1)) == 'n' && lower(at(i+2)) == 'f' {
		i += 3
		if lower(at(i)) == 'i' && lower(at(i+1)) == 'n' && lower(at(i+2)) == 'i' && lower(at(i+3)) == 't' && lower(at(i+4)) == 'y' {
			i += 5
		}
		if bitsize == 32 {
			if neg {
				return 0xFF800000, i, true
			}
			return 0x7F800000, i, true
		}
		if neg {
			return math.Float64bits(math.Inf(-1)), i, true
		}
		return math.Float64bits(math.Inf(1)), i, true
	}
	// Check NAN / NAN(...)
	if lower(at(i)) == 'n' && lower(at(i+1)) == 'a' && lower(at(i+2)) == 'n' {
		i += 3
		var payload uint64
		if at(i) == '(' {
			j := i + 1
			for {
				c := at(j)
				if c == ')' {
					inner := string(unsafe.Slice((*byte)(unsafe.Add(p, i+1)), int(j-(i+1))))
					if len(inner) > 0 {
						if u, err := strconv.ParseUint(inner, 0, 64); err == nil {
							payload = u
						}
					}
					i = j + 1
					break
				}
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_') {
					break
				}
				j++
			}
		}
		if bitsize == 32 {
			bits32 := uint32(0x7FC00000) | (uint32(payload) & 0x003FFFFF)
			if neg {
				bits32 |= 0x80000000
			}
			return uint64(bits32), i, true
		}
		bits64 := uint64(0x7FF8000000000000) | (payload & 0x0007FFFFFFFFFFFF)
		if neg {
			bits64 |= 0x8000000000000000
		}
		return bits64, i, true
	}
	// Check hex float 0x...
	if at(i) == '0' && (at(i+1) == 'x' || at(i+1) == 'X') {
		j := i + 2
		isHex := func(c byte) bool {
			return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		}
		digits := 0
		for isHex(at(j)) {
			digits++
			j++
		}
		if at(j) == '.' {
			j++
			for isHex(at(j)) {
				digits++
				j++
			}
		}
		if digits > 0 {
			end := j
			hasP := false
			if at(j) == 'p' || at(j) == 'P' {
				k := j + 1
				if at(k) == '+' || at(k) == '-' {
					k++
				}
				expDigits := 0
				for at(k) >= '0' && at(k) <= '9' {
					expDigits++
					k++
				}
				if expDigits > 0 {
					end = k
					hasP = true
				}
			}
			tok := string(unsafe.Slice((*byte)(unsafe.Add(p, start)), int(end-start)))
			if !hasP {
				tok += "p0"
			}
			v, _ := strconv.ParseFloat(tok, bitsize)
			if bitsize == 32 {
				return uint64(math.Float32bits(float32(v))), end, true
			}
			return math.Float64bits(v), end, true
		}
	}
	// Decimal float
	digits := 0
	for {
		c := at(i)
		if c >= '0' && c <= '9' {
			digits++
			i++
		} else {
			break
		}
	}
	if at(i) == '.' {
		i++
		for {
			c := at(i)
			if c >= '0' && c <= '9' {
				digits++
				i++
			} else {
				break
			}
		}
	}
	if digits == 0 {
		return 0, 0, false
	}
	end := i
	c := at(i)
	if c == 'e' || c == 'E' {
		j := i + 1
		c2 := at(j)
		if c2 == '+' || c2 == '-' {
			j++
		}
		expDigits := 0
		for {
			c3 := at(j)
			if c3 >= '0' && c3 <= '9' {
				expDigits++
				j++
			} else {
				break
			}
		}
		if expDigits > 0 {
			end = j
		}
	}
	tok := string(unsafe.Slice((*byte)(unsafe.Add(p, start)), int(end-start)))
	v, _ := strconv.ParseFloat(tok, bitsize)
	if bitsize == 32 {
		return uint64(math.Float32bits(float32(v))), end, true
	}
	return math.Float64bits(v), end, true
}

func cAtof(s *int8) float64 {
	bits, _, ok := parseCFloat(s, 64)
	if !ok {
		return 0
	}
	return math.Float64frombits(bits)
}

func cStrtof(s *int8, endptr **int8) float32 {
	bits, endOff, ok := parseCFloat(s, 32)
	if !ok {
		if endptr != nil {
			*endptr = s
		}
		return 0
	}
	if endptr != nil {
		*endptr = (*int8)(unsafe.Add(unsafe.Pointer(s), endOff))
	}
	return math.Float32frombits(uint32(bits))
}

func cTime(t *int32) int32 {
	now := int32(time.Now().Unix())
	if t != nil {
		*t = now
	}
	return now
}

func cAbort() {
	panic("legacy abort")
}

func cHtonl(v uint32) uint32 {
	return bits.ReverseBytes32(v)
}

// cInetAddr implements POSIX inet_addr (dotted IPv4 forms a, a.b, a.b.c, a.b.c.d
// with decimal/octal/hex parts), returning network byte order or 0xFFFFFFFF on error.
func cInetAddr(s *int8) uint32 {
	const inaddrNone = ^uint32(0)
	if s == nil {
		return inaddrNone
	}
	str := cGoString(s)
	if str == "" {
		return inaddrNone
	}
	var parts [4]uint32
	nparts := 0
	i := 0
	for {
		if nparts >= 4 || i >= len(str) {
			return inaddrNone
		}
		base := 10
		if str[i] == '0' {
			if i+1 < len(str) && (str[i+1] == 'x' || str[i+1] == 'X') {
				base = 16
				i += 2
			} else {
				base = 8
			}
		}
		var val uint64
		digits := 0
		for i < len(str) {
			c := str[i]
			var d int
			switch {
			case c >= '0' && c <= '9':
				d = int(c - '0')
			case c >= 'a' && c <= 'f':
				d = int(c-'a') + 10
			case c >= 'A' && c <= 'F':
				d = int(c-'A') + 10
			default:
				d = -1
			}
			if d < 0 || d >= base {
				break
			}
			val = val*uint64(base) + uint64(d)
			if val > 0xFFFFFFFF {
				return inaddrNone
			}
			digits++
			i++
		}
		if digits == 0 {
			return inaddrNone
		}
		parts[nparts] = uint32(val)
		nparts++
		if i == len(str) {
			break
		}
		if str[i] != '.' {
			return inaddrNone
		}
		i++
	}
	var host uint32
	switch nparts {
	case 1:
		host = parts[0]
	case 2:
		if parts[0] > 0xFF || parts[1] > 0xFFFFFF {
			return inaddrNone
		}
		host = (parts[0] << 24) | parts[1]
	case 3:
		if parts[0] > 0xFF || parts[1] > 0xFF || parts[2] > 0xFFFF {
			return inaddrNone
		}
		host = (parts[0] << 24) | (parts[1] << 16) | parts[2]
	case 4:
		if parts[0] > 0xFF || parts[1] > 0xFF || parts[2] > 0xFF || parts[3] > 0xFF {
			return inaddrNone
		}
		host = (parts[0] << 24) | (parts[1] << 16) | (parts[2] << 8) | parts[3]
	default:
		return inaddrNone
	}
	return cHtonl(host)
}

func cIswalpha(r uint16) bool {
	return unicode.IsLetter(rune(r))
}

func cIswspace(r uint16) int32 {
	if unicode.IsSpace(rune(r)) {
		return 1
	}
	return 0
}

func cIswdigit(r uint16) int32 {
	if r >= '0' && r <= '9' {
		return 1
	}
	return 0
}

func cIswalnum(r uint16) int32 {
	if unicode.IsLetter(rune(r)) || unicode.IsDigit(rune(r)) {
		return 1
	}
	return 0
}

func cPowf10(a4 int32) float32 {
	return float32(math.Pow(10.0, float64(float32(a4)/50.0-1.0)))
}

func cSinTableVal(v0 int32, c1, c2, scale float64) int64 {
	return int64(math.Sin(float64(v0+192)*c1*c2) * scale)
}

func cBsearch(key, base unsafe.Pointer, num, size uint32, cmp func(a, b unsafe.Pointer) int32) unsafe.Pointer {
	lo, hi := 0, int(num)
	sz := uintptr(size)
	for lo < hi {
		mid := lo + (hi-lo)/2
		elem := unsafe.Add(base, uintptr(mid)*sz)
		c := cmp(key, elem)
		if c == 0 {
			return elem
		}
		if c < 0 {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return nil
}

func cQsort(base unsafe.Pointer, num, size uint32, cmp func(a, b unsafe.Pointer) int32) {
	if num <= 1 || size == 0 {
		return
	}
	n := int(num)
	sz := uintptr(size)
	tmp := make([]byte, int(size))
	// Use sort.Interface over raw memory blocks.
	s := cQsortSlice{base: base, n: n, sz: sz, cmp: cmp, tmp: tmp}
	sort.Sort(&s)
}

type cQsortSlice struct {
	base unsafe.Pointer
	n    int
	sz   uintptr
	cmp  func(a, b unsafe.Pointer) int32
	tmp  []byte
}

func (s *cQsortSlice) Len() int { return s.n }
func (s *cQsortSlice) Less(i, j int) bool {
	return s.cmp(unsafe.Add(s.base, uintptr(i)*s.sz), unsafe.Add(s.base, uintptr(j)*s.sz)) < 0
}
func (s *cQsortSlice) Swap(i, j int) {
	if i == j {
		return
	}
	pi := unsafe.Slice((*byte)(unsafe.Add(s.base, uintptr(i)*s.sz)), int(s.sz))
	pj := unsafe.Slice((*byte)(unsafe.Add(s.base, uintptr(j)*s.sz)), int(s.sz))
	copy(s.tmp, pi)
	copy(pi, pj)
	copy(pj, s.tmp)
}
