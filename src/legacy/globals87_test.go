package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that remove the entries of lists of listboxes. The expected values are
// those of the original C code.

func TestListboxEntriesRemove(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		// A list (of a count, and entries of 4 bytes at 48, and the one past them), of an entry to
		// remove (or of none).
		n := 1 + r.IntN(40)
		a1, arr := newCmem(t, 52), newCmem(t, 4*(n+2))
		for i := range arr {
			arr[i] = uint8(r.Uint32())
		}
		a1.set16(0, uint16(n))
		a1.setPtr(48, arr)
		a2 := []int{0, n - 1, n, r.IntN(n + 1)}[r.IntN(4)]
		ret := exactRef(testMems{a1}, uint32(uintptr(ctest_sub_4A3090(a1.ptr(0), int32(a2)))))
		res = append(res, ret, a1[:48].clone(), arr.clone())
	}
	require.Equal(t, "9f6c578378ec565fa24ef1359de2de7d2fd5383e", hashResults(res...))
}
