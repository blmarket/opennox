package legacy

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the updates of the drawables of the sparks of the death balls, of
// the puffs of the clouds, and of the orbs of the heals, the drains of the mana and the charms (of
// the sprites they spawn). The expected values are those of the original C code.

func TestDrawableOrbUpdates(t *testing.T) {
	s := newTestServer(t)
	cl := &client.Client{Server: s}
	// The client of the lists of its drawables (for the frames of the decays).
	objs := reflect.ValueOf(&cl.Objs).Elem()
	fc := objs.FieldByName("c")
	*(**client.Client)(unsafe.Pointer(fc.UnsafeAddr())) = cl
	// head is the head of the list of the drawables of the name.
	head := func(name string) **client.Drawable {
		return (**client.Drawable)(unsafe.Pointer(objs.FieldByName(name).UnsafeAddr()))
	}
	heads := []**client.Drawable{head("list3"), head("List4"), head("list5"), head("List6"), head("DeadlineList"), head("List1")}
	t.Cleanup(func() {
		for _, h := range heads {
			*h = nil
		}
	})
	// The types of things of the sprites (of the indexes 1 to 5).
	testThingTypesNamed(t, cl, "DeathBallSpark", "GreenPuff", "GreenSmoke", "HealOrb", "DrainManaOrb")
	// The drawable of the updates, the viewport, the drawables of the net codes (of the list 1),
	// and the blocks of the sprites (of the drawables loaded).
	size := int(unsafe.Sizeof(client.Drawable{}))
	dr := newCmem(t, size)
	vp := newCmem(t, 40)
	mems := testMems{dr, vp}
	var nets, blocks []cmem
	for i := 0; i < 4; i++ {
		b := newCmem(t, size)
		nets = append(nets, b)
		mems = append(mems, b)
	}
	for i := 0; i < 12; i++ {
		b := newCmem(t, size)
		blocks = append(blocks, b)
		mems = append(mems, b)
	}
	// The pointers of the lists of the drawables (of the links of the lists 6, of the decays, 1,
	// 5 and 3), and the update of the puffs (of sub_4CE340, at 460).
	links := []int{332, 336, 348, 352, 368, 376, 380, 388, 392}
	puff := uint32(uintptr(ctestfn_sub_4CE340()))
	// words are the words of the block, of the links as refs, and of the update as a mark.
	words := func(b cmem) []uint32 {
		var res []uint32
		for off := 0; off+4 <= len(b); off += 4 {
			v := b.u32(off)
			if off == 460 && v == puff {
				v = 0xF0000001
			} else {
				for _, l := range links {
					if l == off {
						v = mems.ref(v)
					}
				}
			}
			res = append(res, v)
		}
		return res
	}
	// The types of the sprites (cached, at 1522944 to 1523024: of the heals at 1522972, the drains
	// at 1522976, the sparks at 1523008 and the puffs at 1523016 and 1523020), and the table of the
	// points of the circles (of pairs of words, from 192088 to 194136).
	cache := cmemmap(0x5D4594, 1522944, 80).restored(t)
	slots := []int{28, 32, 64, 72, 76}
	table := cmemmap(0x587000, 192088, 256*8).restored(t)
	var (
		rnd   = newTestRand(0)
		calls []any
		next  int
	)
	// The loads of the sprites: of the next block (of its position), of the last one again past
	// them, or none.
	rc := &testClient211{c: cl, load: func(thingInd int, pos image.Point) *client.Drawable {
		calls = append(calls, "load", thingInd, pos.X, pos.Y)
		if rnd.IntN(4) == 0 {
			calls = append(calls, -1)
			return nil
		}
		if next >= len(blocks) {
			calls = append(calls, -2)
			return (*client.Drawable)(blocks[len(blocks)-1].ptr(0))
		}
		b := blocks[next]
		calls = append(calls, next)
		next++
		return (*client.Drawable)(b.ptr(0))
	}}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	var res []any
	for seed := uint64(0); seed < 6000; seed++ {
		rnd = newTestRand(seed)
		resetTestServer(s)
		s.Rand.Other.Reset(int(seed))
		s.SetFrame([]uint32{0, 1, 0xFFFFFFF0, rnd.Uint32(), uint32(rnd.IntN(10000))}[rnd.IntN(5)])
		calls, next = calls[:0], 0
		for _, h := range heads {
			*h = nil
		}
		// The types of the cache of the tests: none (to load), or of a random type.
		for _, off := range slots {
			cache.set32(off, []uint32{0, uint32(1000 + rnd.IntN(1000))}[rnd.IntN(2)])
		}
		// The drawables and the viewport (of random words, of no links and no decay, and of the
		// flags of the list 5 of none, one or random ones).
		for _, b := range mems {
			for off := 0; off+4 <= len(b); off += 4 {
				b.set32(off, rnd.Uint32())
			}
		}
		for i, b := range mems {
			if i == 1 {
				continue
			}
			for _, l := range links {
				b.set32(l, 0)
			}
			b.set32(356, 0)
			b.set32(384, []uint32{0, 0, 1, rnd.Uint32()}[rnd.IntN(4)])
		}
		coord := func() uint32 {
			return []uint32{0, 1, 0xFFFFFFFF, 0x7FFFFFFF, 0x80000000, 0xFFFFF, uint32(rnd.IntN(6000)), uint32(int32(rnd.IntN(200)) - 100), rnd.Uint32()}[rnd.IntN(9)]
		}
		dr.set32(12, coord())
		dr.set32(16, coord())
		dr.set16(104, []uint16{0, 1, 0xFFFF, 0x8000, 0x7FFF, uint16(int16(rnd.IntN(201)) - 100), uint16(rnd.Uint32())}[rnd.IntN(7)])
		// The drawables of the list 1 (of 0 to 4, of the classes of the static ones, of 0x20400000,
		// or not, and of small net codes).
		n := rnd.IntN(5)
		for i, b := range nets[:n] {
			b.set32(12, coord())
			b.set32(16, coord())
			b.set32(112, []uint32{0, 0x400000, 0x20000000, 0x20400000}[rnd.IntN(4)]|rnd.Uint32()&^0x20400000)
			b.set32(128, []uint32{0, 1, 2, 3, 0x7FFF, 0x8001}[rnd.IntN(6)])
			if i+1 < n {
				b.setPtr(368, nets[i+1])
			}
		}
		if n > 0 {
			*heads[5] = (*client.Drawable)(nets[0].ptr(0))
		}
		// The orbs of the net codes (at 432), or of the positions (of words at 437 to 443), and the
		// net codes (of the drawables of the list, or of small codes of the high bit or not, of
		// random high words).
		dr.set8(432, []uint8{0, 0, 1, uint8(rnd.Uint32())}[rnd.IntN(4)])
		code := func() uint32 {
			if n > 0 && rnd.IntN(4) != 0 {
				// Of a drawable of the list (of the high bit of the static ones).
				b := nets[rnd.IntN(n)]
				v := b.u32(128) & 0x7FFF
				if b.u32(112)&0x20400000 != 0 {
					v |= 0x8000
				}
				return v | rnd.Uint32()&0xFFFF0000
			}
			if rnd.IntN(8) == 0 {
				return rnd.Uint32()
			}
			return []uint32{0, 1, 2, 3, 0x7FFF}[rnd.IntN(5)] | uint32(rnd.IntN(2))<<15 | rnd.Uint32()&0xFFFF0000
		}
		*(*uint32)(dr.ptr(437)) = code()
		*(*uint32)(dr.ptr(441)) = code()
		// The viewport (of its position at 0, its size at 8, its offsets at 16 and the size of the
		// screen at 32).
		small := func() uint32 {
			return []uint32{0, 1, 0xFFFFFFFF, 0x7FFFFFFF, 0x80000000, uint32(rnd.IntN(2000)), uint32(int32(rnd.IntN(2001)) - 1000), rnd.Uint32()}[rnd.IntN(8)]
		}
		for i := 0; i < 10; i++ {
			vp.set32(4*i, small())
		}
		// edges sets the viewport of the edges of the orbs (of the positions of their targets, of
		// the words at 441, or at 437 for rev, or of the drawables of the net codes there, and of
		// the random offsets of the C code): of the positions on the screen at -1 to 1, or at the
		// size of the screen and 1 off of it.
		edges := func(rev bool) {
			s.Rand.Other.Reset(int(seed))
			s.Rand.Other.Int(0, 100)
			r1, r2 := int32(s.Rand.Other.Int(-20, 20)), int32(s.Rand.Other.Int(-20, 20))
			s.Rand.Other.Reset(int(seed))
			if rnd.IntN(4) == 0 {
				return
			}
			to := 441
			if rev {
				to = 437
			}
			x, y := uint32(dr.u16(to)), uint32(dr.u16(to+2))
			if dr[432] != 0 {
				d := cl.Objs.ByNetCode(uint16(*(*uint32)(dr.ptr(to))))
				if d == nil {
					return
				}
				x, y = uint32(d.PosVec.X), uint32(d.PosVec.Y)
			}
			px, py := int32(x)+r1, int32(y)+r2
			z := int32(int16(dr.u16(104)))
			edge := func(n uint32) int32 {
				return []int32{-1, 0, 1, int32(n) - 1, int32(n), int32(n) + 1, int32(rnd.IntN(41)) - 20}[rnd.IntN(7)]
			}
			if rnd.IntN(2) == 0 {
				vp.set32(32, []uint32{0, 1, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, uint32(rnd.IntN(2000))}[rnd.IntN(6)])
				vp.set32(36, []uint32{0, 1, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, uint32(rnd.IntN(2000))}[rnd.IntN(6)])
			}
			vp.set32(0, vp.u32(16)+uint32(edge(vp.u32(32))-px))
			vp.set32(4, vp.u32(20)+uint32(z)+uint32(edge(vp.u32(36))-py))
		}
		a1 := int32(rnd.Uint32())
		var ret any
		k := rnd.IntN(12)
		switch k {
		case 0:
			// Of no sparks (of the signed counts), or of counts of 4096 and more (of the last
			// block loaded again): the small counts are of the callers, of no pointers of small
			// ints on the stacks of Go.
			cnt := []uint32{0, 0xFFFFFFFF, 0x80000000, 4096 + uint32(rnd.IntN(4))}[rnd.IntN(4)]
			ret = mems.ref(uint32(uintptr(ctest_nox_xxx_updDrawAddRndSpark_4CDFA0((*client.Drawable)(intPtr(dr.addr(0))), unsafe.Pointer(uintptr(cnt))))))
		case 1:
			ret = ctest_nox_xxx_updDrawDBall_4CDF80(a1, (*client.Drawable)(intPtr(dr.addr(0))))
		case 2:
			ret = ctest_sub_4CE0A0(a1, (*client.Drawable)(intPtr(dr.addr(0))))
		case 3, 4:
			// The counts of the puffs (of the signed counts), and their distances (of none of -1,
			// of the modulo by 0 of the random numbers).
			a3 := []int32{0, 1, 2, 3, 5, -1, -0x80000000, int32(rnd.IntN(8))}[rnd.IntN(8)]
			a4 := []int32{0, 1, 35, 75, -2, -75, int32(rnd.IntN(200)), int32(rnd.Uint32() &^ 1)}[rnd.IntN(8)]
			// The table (of small words of the sign, or random ones).
			for i := 0; i < len(table); i += 4 {
				table.set32(i, []uint32{uint32(int32(rnd.IntN(4001)) - 2000), uint32(int32(rnd.IntN(33)) - 16), rnd.Uint32()}[rnd.IntN(3)])
			}
			ret = ctest_sub_4CE200(a1, (*client.Drawable)(intPtr(dr.addr(0))), a3, a4)
		case 5, 6:
			edges(false)
			ret = ctest_sub_4CD450((*noxrender.Viewport)(vp.ptr(0)), (*client.Drawable)(intPtr(dr.addr(0))))
		case 7, 8:
			edges(false)
			ret = ctest_sub_4CD690((*noxrender.Viewport)(vp.ptr(0)), (*client.Drawable)(intPtr(dr.addr(0))))
		default:
			// Of the orbs from the source to the target for a4, else back.
			a4 := []int32{0, 1, int32(rnd.Uint32())}[rnd.IntN(3)]
			edges(a4 == 0)
			ctest_sub_4CD150([]int32{1, 4, 5, a1}[rnd.IntN(4)], (*noxrender.Viewport)(vp.ptr(0)), (*client.Drawable)(intPtr(dr.addr(0))), a4)
		}
		res = append(res, k, ret, append([]any(nil), calls...), words(dr), words(vp))
		for _, off := range slots {
			res = append(res, cache.u32(off))
		}
		for _, b := range blocks[:next] {
			res = append(res, words(b))
		}
		for _, h := range heads {
			res = append(res, mems.ref(uint32(uintptr(unsafe.Pointer(*h)))))
		}
		res = append(res, s.Rand.Other.Int(0, 1<<30))
	}
	require.Equal(t, "435599af3cc812df3e606163d3237f28477e640d", hashResults(res...))
}
