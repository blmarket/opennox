package legacy

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the scans of the data of the updates, the collides and the deaths of
// the types of the objects. The expected values are those of the original C code.

func TestScanParses(t *testing.T) {
	words := []string{"0", "12", "-7", "+5", "-", "+", "-0", "007", "0x1F", "12abc", "2147483647", "2147483648",
		"99999999999", "-99999999999", "abc", "AnchorCast", "AnchorOn", "NULL", "Bogus", "3"}
	var res []any
	for seed := uint64(0); seed < 4000; seed++ {
		r := newTestRand(seed)
		// A text of the words (of one at least), of the spaces of any kind.
		n := 1 + r.IntN(4)
		var sb strings.Builder
		sb.WriteString([]string{"", "", " ", "\t", " \n"}[r.IntN(5)])
		for i := 0; i < n; i++ {
			if i != 0 {
				sb.WriteString([]string{" ", " ", "  ", "\t", "\r\n", "\v\f"}[r.IntN(6)])
			}
			sb.WriteString(words[r.IntN(len(words))])
		}
		sb.WriteString([]string{"", "", " ", "\t\n"}[r.IntN(4)])
		text := sb.String()
		blank := r.IntN(10) == 0
		if blank {
			text = []string{"", " ", "\t \n"}[r.IntN(3)]
		}
		// (The text at an address of the low byte of 0xAB: of the result of a failed scan of
		// sub_536DE0.)
		mem := newCmem(t, 256+len(text)+1)
		off := int(uint8(0xAB - uint8(mem.addr(0))))
		copy(mem[off:], text)
		s := mem[off : off+len(text)+1]
		buf := newCmem(t, 16+256)
		for i := range buf {
			buf[i] = uint8(r.Uint32())
		}
		var v int32
		k := r.IntN(7)
		switch {
		case k == 0:
			v = ctest_sub_536580(s.ptr(0), buf.addr(0))
		case k == 1:
			v = ctest_sub_536600(s.ptr(0), buf.addr(0))
		case k == 2:
			v = ctest_sub_536D80(s.ptr(0), buf.addr(0))
		case k == 3:
			v = ctest_sub_536DE0(s.ptr(0), buf.ptr(0))
		case blank:
			// (The others scan to an uninitialized buffer for no words.)
			continue
		case k == 4 && n >= 2:
			// (Of two words at least, of the same.)
			v = ctest_sub_536B40(s.ptr(0), buf.addr(0))
		case k == 5:
			v = ctest_sub_536DA0(s.ptr(0), buf.ptr(0))
		case k == 6:
			v = ctest_sub_5364E0(s.ptr(0), buf.addr(0))
		default:
			continue
		}
		res = append(res, k, v, buf.clone(), s.clone())
	}
	require.Equal(t, "58501ea7909fa5a9bd07980ad0d8b41e42c7e5ca", hashResults(res...))
}
