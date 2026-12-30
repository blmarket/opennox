package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the rates and sequences of important messages of players, and of
// reports of flags, owners and units to players. The expected values are those of the original C
// code.

func TestNetRatesFlags(t *testing.T) {
	s := newTestServer(t)
	setGameFlags(t, 0)
	net := newTestNet(t)
	rates := cmemmap(0x5D4594, 1565124, 384).restored(t)
	flags := cmemmap(0x5D4594, 1567740, 6*256).restored(t)
	rate := cmemmap(0x587000, 4728, 4).restored(t)
	flag := cvar(ctestvar_dword_5d4594_2650652()).restored(t)
	// (Of the values next to the rates and sequences.)
	guards := []cmem{cmemmap(0x5D4594, 1565120, 4).restored(t), cmemmap(0x5D4594, 1565588, 4).restored(t)}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		s.SetTickRate(uint32([]int{0, 1, 30, 31, 60}[r.IntN(5)]))
		rate.set32(0, uint32(1+r.IntN(4)))
		flag.set32(0, uint32(r.IntN(3)))
		for i := range rates {
			rates[i] = uint8(r.Uint32())
		}
		for i := range net.seqs {
			net.seqs[i] = uint8(r.Uint32())
		}
		for i := range flags {
			flags[i] = uint8(r.Uint32())
		}
		for _, g := range guards {
			g.set32(0, r.Uint32())
		}
		cls := net.cls.u32(0)
		u := testUnit(t, r)
		ud := cmemAt(unsafe.Pointer(uintptr(u.u32(748))), 400)
		a1 := int32(r.IntN(32))
		var ret any
		switch r.IntN(7) {
		case 0:
			ret = ctest_sub_4E8390(u.addr(0))
		case 1:
			ret = ctest_sub_4E82C0(uint8(r.Uint32()), int8(r.Uint32()), int8(r.Uint32()), int16(r.Uint32()))
		case 2:
			// (Of an owner, at 508, of a player or not.)
			owner := testUnit(t, r)
			if r.IntN(4) == 0 {
				owner.set32(8, []uint32{1, r.Uint32()}[r.IntN(2)])
			}
			obj := u
			obj.set32(508, []uint32{0, uint32(owner.addr(0))}[r.IntN(2)])
			p := obj.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			ctest_nox_xxx_mobInformOwnerHP_4EE4C0((*nox_object_t)(p))
		case 3:
			ret = ctest_nox_xxx_playerResetImportantCtr_4E4F40(a1)
		case 4:
			ret = ctest_sub_4E4ED0()
		case 5:
			ret = ctest_sub_4E4F30(a1)
		default:
			ret = ctest_sub_4E4EF0()
		}
		res = append(res, ret, ud[48], rates.clone(), flags.clone(), net.sent(), net.seqs.clone(), net.cls.u32(0) == cls)
		for _, g := range guards {
			res = append(res, g.u32(0))
		}
	}
	require.Equal(t, "eaabb36c3c1d3051b984134968dd7dde7afdbf92", hashResults(res...))
}
