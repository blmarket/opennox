package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the frees of the subs of the duration spells (of their lists at 104
// and 108, and the flag 4 of the data of their objects at 72). The expected values are those of the
// original C code.

func TestDurSpellFreeSubs(t *testing.T) {
	s := newTestServer(t)
	s.Spells.Dur.Init()
	t.Cleanup(s.Spells.Dur.Free)
	var res []any
	for seed := uint64(0); seed < 1000; seed++ {
		r := newTestRand(seed)
		// The spell, of its lists of subs (at 104 and 108, of the nexts at 116, of subs of their
		// own), and its object at 72 (of its data at 736, of the flags at 96), or none.
		var all []*server.DurSpell
		newSpell := func() *server.DurSpell {
			d := s.Spells.Dur.NewRaw()
			all = append(all, d)
			return d
		}
		a1 := newSpell()
		var list func(depth int) *server.DurSpell
		list = func(depth int) *server.DurSpell {
			var head, last *server.DurSpell
			for i, n := 0, r.IntN(3); i < n; i++ {
				d := newSpell()
				if depth < 1 && r.IntN(3) == 0 {
					d.Sub108 = list(depth + 1)
				}
				if last == nil {
					head = d
				} else {
					last.Next = d
				}
				last = d
			}
			return head
		}
		a1.Sub104 = list(0)
		a1.Sub108 = list(0)
		o := newObject(t)
		data := newCmem(t, 100)
		data.set32(96, []uint32{0, 4, 0xFF, r.Uint32()}[r.IntN(4)])
		o.setPtr(736, data)
		if r.IntN(4) != 0 {
			a1.Field72 = int32(o.addr(0))
		}
		ret := ctest_sub_530100(unsafe.Pointer(a1))
		// (The frees of the subs, of the order of the next news.)
		ids := map[*server.DurSpell]int{}
		for i, d := range all {
			ids[d] = i
		}
		var news []any
		for range all[1:] {
			d := s.Spells.Dur.NewRaw()
			i, ok := ids[d]
			news = append(news, i, ok)
		}
		res = append(res, ret, data.u32(96), a1.Sub104 == nil, a1.Sub108 == nil, news)
		s.Spells.Dur.Free()
		s.Spells.Dur.Init()
	}
	require.Equal(t, "2333c991b82728a0d34171a5700b248f82afd4fb", hashResults(res...))
}
