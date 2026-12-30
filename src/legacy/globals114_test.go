package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the marks of the minimaps of all the players, and the pets of
// players (of their monitors, marks and owners). The expected values are those of the original C
// code.

func TestMinimapMarksPets(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	t.Cleanup(s.Players.ResetAll)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		s.Players.ResetAll()
		var pls []cmem
		for i, n := 0, r.IntN(4); i < n; i++ {
			pls = append(pls, cmemAt(s.Players.NewRaw(100+i).C(), 4800))
		}
		// The objects (of classes, net codes at 36, extents at 40, flags at 12 and 20, and health
		// at 556).
		var objs testMems
		for i := 0; i < 3; i++ {
			o := newObject(t)
			setObjServer(t, o, s)
			o.set16(4, uint16(r.IntN(10)))
			o.set32(8, []uint32{0, 2, 0x400, 0x2000, 1}[r.IntN(5)])
			o.set32(12, []uint32{0, 0x80, 0x7F, r.Uint32()}[r.IntN(4)])
			o.set32(20, []uint32{0, 1, 2, r.Uint32()}[r.IntN(4)])
			o.set32(36, uint32(r.IntN(0x9000)))
			o.set32(40, uint32(r.IntN(0x9000)))
			if r.IntN(2) == 0 {
				h := newCmem(t, 8)
				h.set16(0, uint16(r.IntN(200)))
				h.set16(4, uint16(r.IntN(200)))
				o.setPtr(556, h)
			}
			o.setPtr(748, newCmem(t, 2200))
			objs = append(objs, o)
		}
		for k, n := 0, 1+r.IntN(6); k < n; k++ {
			o := objs[r.IntN(len(objs))]
			var ret any
			switch r.IntN(3) {
			case 0:
				ret = ctest_nox_xxx_netMarkMinimapForAll_4174B0((*nox_object_t)(intPtr(o.addr(0))), int32([]uint32{1, 2, 3}[r.IntN(3)])) != nil
			case 1:
				ret = ctest_nox_xxx_netUnmarkMinimapSpec_417470((*nox_object_t)(intPtr(o.addr(0))), int32([]uint32{1, 2, 3, 0xFFFFFFFF}[r.IntN(4)])) != nil
			default:
				// The pet o of a unit (of the info of a player at 276 of its data, of its index at
				// 2064), or none of them.
				a1 := newObject(t)
				setObjServer(t, a1, s)
				ud := newCmem(t, 280)
				pi := newCmem(t, 2068)
				if len(pls) > 0 && r.IntN(4) != 0 {
					pi = pls[r.IntN(len(pls))]
				} else {
					pi[2064] = uint8([]int{0, 3, 31}[r.IntN(3)])
				}
				ud.setPtr(276, pi)
				a1.setPtr(748, ud)
				objs = append(objs, a1)
				p1, p2 := a1.addr(0), o.addr(0)
				if r.IntN(8) == 0 {
					p1 = 0
				}
				if r.IntN(8) == 0 {
					p2 = 0
				}
				ctest_nox_xxx_unitBecomePet_4E7B00(p1, p2)
			}
			res = append(res, ret)
		}
		// The marks of the players (of rings of 16 bytes: of the flags, objects, nexts and prevs),
		// and the objects.
		for _, pl := range pls {
			var marks []any
			for p, i := pl.u32(4580), 0; p != 0 && i < 20; i++ {
				m := cmemAt(unsafe.Pointer(uintptr(p)), 16)
				marks = append(marks, m.u32(0), objs.ref(m.u32(4)))
				if p = m.u32(8); p == pl.u32(4580) {
					break
				}
			}
			res = append(res, marks)
		}
		for _, o := range objs {
			res = append(res, o.u32(12), o.u32(20), o.u32(140), o.u32(144))
			for _, off := range []int{508, 512, 516} {
				res = append(res, objs.ref(o.u32(off)))
			}
		}
		res = append(res, net.sent(), net.seqs.clone())
		// (The marks, freed: of all the players, as of the pets of the inactive ones.)
		for _, o := range objs {
			for i := 0; i < 32; i++ {
				s.Players.Nox_xxx_netUnmarkMinimapObj_417300(ntype.PlayerInd(i), (*server.Object)(o.ptr(0)), 0xFFFFFFFF)
			}
		}
	}
	require.Equal(t, "0ce5cd75330ce6dc3259b9a048bfd4c2ab4b1b74", hashResults(res...))
}
