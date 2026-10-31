package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the objects of the net codes. The expected values are those of the
// original C code.

func TestObjectsOfNetCodes(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(func() {
		s.Objs.List = nil
		s.Objs.Pending = nil
	})
	t.Cleanup(s.Players.ResetAll)
	cache := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	need := cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		// The cache (of none at first: of its init).
		need.set32(0, 1)
		for i := range cache {
			cache[i] = 0
		}
		// Objects (of net codes at 36, and flags at 16, of 0x20 for the destroyed), of the lists of
		// the server (of the objects and the new ones), and their inventories (of the nexts at 496).
		obj := func() cmem {
			o := newObject(t)
			o.set32(16, []uint32{0, 0, 0x20, 0x1000000, r.Uint32()}[r.IntN(5)])
			// (Of the codes of the high words too: of the compares of 32 bits.)
			o.set32(36, uint32(r.IntN(8))|[]uint32{0, 0, 0, 0x10000, 0x80000000}[r.IntN(5)])
			return o
		}
		lists := make([]testMems, 2)
		var all testMems
		for k := range lists {
			for i, n := 0, r.IntN(4); i < n; i++ {
				o := obj()
				lists[k] = append(lists[k], o)
				all = append(all, o)
				var inv testMems
				for j, m := 0, r.IntN(3); j < m; j++ {
					it := obj()
					inv = append(inv, it)
					all = append(all, it)
				}
				for j := 0; j+1 < len(inv); j++ {
					inv[j].setPtr(496, inv[j+1])
				}
				if len(inv) > 0 {
					o.setPtr(504, inv[0])
				}
			}
		}
		heads := make([]*server.Object, 2)
		for k, l := range lists {
			h, _ := linkList(l, ctestObjectNext, -1)
			heads[k] = (*server.Object)(unsafe.Pointer(uintptr(h)))
		}
		s.Objs.List, s.Objs.Pending = heads[0], heads[1]
		// The players (of their units at 2056, of the lists or not, or none).
		s.Players.ResetAll()
		for i, n := 0, r.IntN(4); i < n; i++ {
			pl := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			switch r.IntN(3) {
			case 0:
				pl.set32(2056, 0)
			case 1:
				u := obj()
				all = append(all, u)
				pl.setPtr(2056, u)
			default:
				if len(all) > 0 {
					pl.setPtr(2056, all[r.IntN(len(all))])
				}
			}
		}
		// Lookups (of the cache of the previous ones), of the net codes of the objects or not.
		mems := append(testMems{cache}, all...)
		for k, n := 0, 1+r.IntN(4); k < n; k++ {
			code := int32([]int{0, 1, 2, 3, 5, 7, 8, r.IntN(8)}[r.IntN(8)]) | []int32{0, 0, 0, 0x10000, -0x80000000}[r.IntN(5)]
			if k > 0 && r.IntN(4) == 0 {
				// (Of the objects destroyed since: of the cache, of no check of them.)
				for _, o := range all {
					if o.u32(36) == uint32(code) {
						o.set32(16, o.u32(16)|0x20)
					}
				}
			}
			res = append(res, exactRef(all, uint32(uintptr(ctest_nox_server_getObjectFromNetCode_4ECCB0(code)))))
		}
		res = append(res, netCodeWords(mems), need.u32(0))
	}
	require.Equal(t, "8f8ad28e1c4568b6c4b785a1cf9e73fbb412d207", hashResults(res...))
}

// netCodeWords are the words of the cache and the objects (the mems), with the pointers into them
// as refs, but for the flags (at 16) and the net codes (at 36) of the objects as values: of random
// words, which can be in the blocks by chance.
func netCodeWords(mems testMems) []uint32 {
	var res []uint32
	for i, m := range mems {
		for off := 0; off+4 <= len(m); off += 4 {
			v := m.u32(off)
			if i == 0 || off != 16 && off != 36 {
				v = mems.ref(v)
			}
			res = append(res, v)
		}
	}
	return res
}
