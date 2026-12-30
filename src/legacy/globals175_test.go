package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that add the fields of bytes, words and dwords to the packets, their
// fields of strings, and their fields of data. The expected values are those of the original C
// code.

func TestPacketFieldsAdd(t *testing.T) {
	// (The id of the fields reset, of up to 15 bytes: the C code copies it over the field.)
	name := cmemmap(0x5D4594, 741688, 16).restored(t)
	ids := []string{"", "a", "ab", "SEQ", "ENDF", "LONGNAME"}
	var idStrs testMems
	for _, s := range ids {
		idStrs = append(idStrs, newCstr(t, s))
	}
	strs := []string{"", "a", "a scenario name", "x\xff\x80y"}
	var strStrs testMems
	for _, s := range strs {
		strStrs = append(strStrs, newCstr(t, s))
	}
	vals := []int8{0, 1, -1, 127, -128, 0x55, -0x56}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		w := []string{"", "a", "Pkt", "id of a packet"}[r.IntN(4)]
		copy(name, w)
		name[len(w)] = 0
		// A packet of random bytes, of a head of none, of a field of the test (unchanged), or of a
		// random word (not read).
		p := newCmem(t, 12)
		for i := range p {
			p[i] = uint8(r.Uint32())
		}
		head := newCmem(t, 16)
		for i := range head {
			head[i] = uint8(r.Uint32())
		}
		headOld := head.clone()
		switch r.IntN(3) {
		case 0:
			p.setPtr(4, nil)
		case 1:
			p.setPtr(4, head)
		default:
			p.set32(4, r.Uint32()&0xFFFF|1)
		}
		fields := testMems{head}
		for i, m := 0, 1+r.IntN(4); i < m; i++ {
			k := r.IntN(5)
			id := idStrs[r.IntN(len(idStrs))].ptr(0)
			a3 := vals[r.IntN(len(vals))]
			if r.IntN(2) == 0 {
				a3 = int8(r.Uint32())
			}
			str := strStrs[r.IntN(len(strStrs))].ptr(0)
			data := newCmem(t, 24)
			for i := range data {
				data[i] = uint8(r.Uint32())
			}
			n := uint16(r.IntN(25))
			var ret unsafe.Pointer
			switch k {
			case 0:
				ret = ctest_sub_42BCE0((*nox_packet_t)(p.ptr(0)), id, a3)
			case 1:
				ret = ctest_sub_42BD50((*nox_packet_t)(p.ptr(0)), id, a3)
			case 2:
				ret = ctest_sub_42BDC0((*nox_packet_t)(p.ptr(0)), id, a3)
			case 3:
				ret = ctest_sub_42BE30((*nox_packet_t)(p.ptr(0)), id, str)
			default:
				ret = ctest_sub_42BEA0((*nox_packet_t)(p.ptr(0)), id, data.ptr(0), n)
			}
			require.NotNil(t, ret)
			// (The result is the new head of the packet, of the previous head next: a field of
			// the test or of the loop, or the random word.)
			f := cmemAt(ret, 16)
			out := []any{k, uintptr(ret) == uintptr(p.u32(4)), exactRef(fields, f.u32(12)), f[:8].clone(), f.u32(8) != 0}
			if d := unsafe.Pointer(uintptr(f.u32(8))); d != nil {
				out = append(out, cmemAt(d, int(f.u16(6))).clone())
			}
			res = append(res, out, p[:4].clone(), p[8:].clone())
			fields = append(fields, f)
		}
		res = append(res, string(head) == string(headOld))
		// (The fields and their data, of the C code, freed.)
		for _, f := range fields[1:] {
			ctestFree(unsafe.Pointer(uintptr(f.u32(8))))
			ctestFree(unsafe.Pointer(&f[0]))
		}
	}
	require.Equal(t, "419d38093b93df7437c4f50f49ff350604ad2805", hashResults(res...))
}
