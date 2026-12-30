package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that set the fields of packets (of bytes, words, dwords, strings and
// data), and free their lists. The expected values are those of the original C code.

func TestPacketFieldsSet(t *testing.T) {
	name := cmemmap(0x5D4594, 741688, 16).restored(t)
	ids := []string{"", "ab", "CLGM", "LONGNAME"}
	var idStrs testMems
	for _, s := range ids {
		idStrs = append(idStrs, newCstr(t, s))
	}
	strs := []string{"", "a", "a scenario name"}
	var strStrs testMems
	for _, s := range strs {
		strStrs = append(strStrs, newCstr(t, s))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		w := []string{"", "a", "Pkt", "id of a packet"}[r.IntN(4)]
		copy(name, w)
		name[len(w)] = 0
		// A field (of data for the C code to free, or of none), or of random data for the ones that
		// clear it first.
		f := newCmem(t, 16)
		for i := range f {
			f[i] = uint8(r.Uint32())
		}
		k := r.IntN(12)
		if k < 6 {
			f.setPtr(8, nil)
			if r.IntN(4) != 0 {
				f.setPtr(8, newOwned(8))
			}
		}
		id := idStrs[r.IntN(len(idStrs))].ptr(0)
		a3 := int8(r.Uint32())
		str := strStrs[r.IntN(len(strStrs))].ptr(0)
		data := newCmem(t, 8)
		for i := range data {
			data[i] = uint8(r.Uint32())
		}
		n := uint16(r.IntN(9))
		var ret unsafe.Pointer
		switch k {
		case 0:
			ret = ctest_sub_42C9A0((*nox_packet_field_t)(f.ptr(0)), id, a3)
		case 1:
			ret = ctest_sub_42CA00((*nox_packet_field_t)(f.ptr(0)), id, a3)
		case 2:
			ret = ctest_sub_42CB20((*nox_packet_field_t)(f.ptr(0)), id, a3)
		case 3:
			ret = ctest_sub_42CB80((*nox_packet_field_t)(f.ptr(0)), id, str)
		case 4:
			ret = ctest_sub_42CBF0((*nox_packet_field_t)(f.ptr(0)), id, data.ptr(0), n)
		case 5:
			ret = unsafe.Pointer(uintptr(ctest_sub_42CC50((*nox_packet_field_t)(f.ptr(0)))))
		case 6:
			ret = ctest_sub_42C7F0((*nox_packet_field_t)(f.ptr(0)), id, a3)
		case 7:
			ret = ctest_sub_42C820((*nox_packet_field_t)(f.ptr(0)), id, a3)
		case 8:
			ret = ctest_sub_42C8B0((*nox_packet_field_t)(f.ptr(0)), id, a3)
		case 9:
			ret = ctest_sub_42C8E0((*nox_packet_field_t)(f.ptr(0)), id, str)
		case 10:
			ret = ctest_sub_42C910((*nox_packet_field_t)(f.ptr(0)), id, data.ptr(0), n)
		default:
			// A packet (of a list of fields, of data or not, for the C code to free).
			p := newCmem(t, 12)
			for i := range p {
				p[i] = uint8(r.Uint32())
			}
			p.setPtr(4, nil)
			var fs testMems
			for i, m := 0, r.IntN(4); i < m; i++ {
				fi := newOwned(16)
				fi.setPtr(8, nil)
				if r.IntN(3) != 0 {
					fi.setPtr(8, newOwned(4))
				}
				fi.setPtr(12, nil)
				if i > 0 {
					fs[i-1].setPtr(12, fi)
				}
				fs = append(fs, fi)
			}
			if len(fs) > 0 {
				p.setPtr(4, fs[0])
			}
			ctest_sub_42C330((*nox_packet_t)(p.ptr(0)))
			res = append(res, p[:4].clone(), exactRef(fs, p.u32(4)))
			continue
		}
		// (Its result is the field, or its data, or 0.)
		var out []any
		switch uintptr(ret) {
		case 0:
			out = append(out, "nil")
		case uintptr(f.addr(0)):
			out = append(out, "field")
		case uintptr(f.u32(8)):
			out = append(out, "data")
		default:
			out = append(out, uintptr(ret))
		}
		if f.u32(8) == 0 {
			out = append(out, f[:8].clone(), f.u32(8) == 0, f.u32(12))
		} else {
			// (The data set, of its size at 6, freed.)
			d := unsafe.Pointer(uintptr(f.u32(8)))
			out = append(out, f[:8].clone(), cmemAt(d, int(f.u16(6))).clone(), f.u32(12))
			ctestFree(d)
		}
		res = append(res, k, out)
	}
	require.Equal(t, "4f2f9bf282f477fdcfa6a8a45bea7c086438f23e", hashResults(res...))
}
