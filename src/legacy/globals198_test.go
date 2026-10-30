package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the buffers of the packets. The expected values are those of the
// original C code.

func TestPacketBuffers(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// The packet (of its size at 0, of no use, its id at 2, its fields at 4, and its word at
		// 8), and its fields (of their ids at 0, types at 4 (of 16 and 32 bits, in the order of the
		// host), sizes at 6 (of their data, of 4 bytes at least for the types of 16 and 32 bits) and
		// data at 8, and nexts at 12).
		pkt := newCmem(t, 12)
		pkt.set32(0, r.Uint32())
		pkt.set32(8, r.Uint32())
		var fields, datas testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			f := newCmem(t, 16)
			for k := 0; k < 4; k++ {
				f[k] = uint8(r.Uint32())
			}
			typ := []uint16{2, 3, 4, 5, 6, 7, 20, 0, uint16(r.Uint32())}[r.IntN(9)]
			f.set16(4, typ)
			// (Of sizes of 16 bits too: past 255.)
			size := []int{0, 1, 2, 3, 4, 5, 7, 8, 13, 16, r.IntN(40), 256, 301, 255 + r.IntN(300)}[r.IntN(14)]
			if typ >= 3 && typ <= 6 && size < 4 {
				size = 4
			}
			f.set16(6, uint16(size))
			d := newCmem(t, size+1)
			for k := range d {
				d[k] = uint8(r.Uint32())
			}
			f.setPtr(8, d)
			if len(fields) > 0 {
				fields[len(fields)-1].setPtr(12, f)
			}
			fields, datas = append(fields, f), append(datas, d)
		}
		if len(fields) > 0 {
			pkt.setPtr(4, fields[0])
		}
		size := newCmem(t, 4)
		size.set32(0, r.Uint32())
		p := ctest_sub_42C480(pkt.ptr(0), size.ptr(0))
		mems := append(append(testMems{pkt}, fields...), datas...)
		// (The buffer, of its size, which the test frees.)
		buf := cmemAt(p, int(size.u32(0))).clone()
		ctestFree(p)
		res = append(res, size.u32(0), buf, mems.words())
		for _, d := range datas {
			res = append(res, d.clone())
		}
	}
	require.Equal(t, "6f8e16cac8fb74e2a7b0c55fca147aba66a5985e", hashResults(res...))
}
