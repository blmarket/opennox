package legacy

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
)

// Unit tests of C functions of the spawns of the sprites of the effects of the orbs and of the
// arcs, of the points and of the energy bolts, and of the updates of the drawables of the charges
// of the death balls and of the mana bombs. The expected values are those of the original C code.

func TestFxSpriteSpawns(t *testing.T) {
	s := newTestServer(t)
	cl := &client.Client{Server: s}
	// The client of the lists of its drawables.
	objs := reflect.ValueOf(&cl.Objs).Elem()
	fc := objs.FieldByName("c")
	*(**client.Client)(unsafe.Pointer(fc.UnsafeAddr())) = cl
	// head is the head of the list of the drawables of the name.
	head := func(name string) **client.Drawable {
		return (**client.Drawable)(unsafe.Pointer(objs.FieldByName(name).UnsafeAddr()))
	}
	heads := []**client.Drawable{head("list3"), head("List4")}
	t.Cleanup(func() {
		for _, h := range heads {
			*h = nil
		}
	})
	// The types of things of the sprites (of the indexes 1 to 3).
	testThingTypesNamed(t, cl, "CharmOrb", "ManaBombOrb", "VioletSpark")
	// The gamedata of the server of the tests (of the outer radius of the mana bombs, set by
	// reflection), of a fresh server.
	gd := &balance.File{Global: make(balance.Config)}
	bf := reflect.ValueOf(&s.Balance).Elem().FieldByName("file")
	*(**balance.File)(unsafe.Pointer(bf.UnsafeAddr())) = gd
	// The drawable of the updates, the points of the effects (of 4 words), and the blocks of the
	// sprites (of the drawables loaded).
	size := int(unsafe.Sizeof(client.Drawable{}))
	dr := newCmem(t, size)
	pts := newCmem(t, 8)
	mems := testMems{dr, pts}
	var blocks []cmem
	for i := 0; i < 40; i++ {
		b := newCmem(t, size)
		blocks = append(blocks, b)
		mems = append(mems, b)
	}
	// The pointers of the lists of the drawables (of the links of the lists 3 and 4), and the
	// update of the arcs (of sub_4CA720, at 464).
	links := []int{388, 392}
	arc := uint32(uintptr(ctestfn_sub_4CA720()))
	// words are the words of the block, of the links as refs, and of the update as a mark. (The
	// links of the drawable of the updates are random words, which no update sets: as values, for
	// they can be in the blocks by chance.)
	words := func(b cmem) []uint32 {
		var res []uint32
		for off := 0; off+4 <= len(b); off += 4 {
			v := b.u32(off)
			if off == 464 && v == arc {
				v = 0xF0000001
			} else if &b[0] != &dr[0] {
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
	// The types of the sprites (cached: the orbs of the mana bombs in dword_5d4594_1522956, their
	// sparks at 1522960, and the orbs of the death balls at 1523012), and the table of the points
	// of the circles (of pairs of words, from 192088 to 194136).
	orb := cvar(ctestvar_dword_5d4594_1522956()).restored(t)
	spark := cmemmap(0x5D4594, 1522960, 4).restored(t)
	charm := cmemmap(0x5D4594, 1523012, 4).restored(t)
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
	for seed := uint64(0); seed < 3000; seed++ {
		rnd = newTestRand(seed)
		resetTestServer(s)
		s.Rand.Other.Reset(int(seed))
		s.SetFrame([]uint32{0, 1, 2, 9, 50, 51, 52, 255, 256, 0xFFFFFFFF, 0xFFFFFFF0, rnd.Uint32(), uint32(rnd.IntN(10000))}[rnd.IntN(13)])
		calls, next = calls[:0], 0
		for _, h := range heads {
			*h = nil
		}
		// The drawables and the points (of random words, of no links).
		for _, b := range mems {
			for off := 0; off+4 <= len(b); off += 4 {
				b.set32(off, rnd.Uint32())
			}
		}
		for _, b := range mems[2:] {
			for _, l := range links {
				b.set32(l, 0)
			}
		}
		// The table (of small words of the sign, or random ones).
		for i := 0; i < len(table); i += 4 {
			table.set32(i, []uint32{uint32(int32(rnd.IntN(4001)) - 2000), uint32(int32(rnd.IntN(33)) - 16), rnd.Uint32()}[rnd.IntN(3)])
		}
		coord := func() int32 {
			return []int32{0, 1, -1, 0x7FFFFFFF, -0x80000000, 0xFFFFF, 0x80000, 0x7FFFF, -0x80000, int32(rnd.IntN(6000)), int32(rnd.IntN(200)) - 100, int32(rnd.Uint32())}[rnd.IntN(12)]
		}
		word := func() uint16 {
			return []uint16{0, 1, 0xFFFF, 0x8000, 0x7FFF, 0x8001, uint16(rnd.IntN(6000)), uint16(int16(rnd.IntN(200)) - 100), uint16(rnd.Uint32())}[rnd.IntN(9)]
		}
		typ := func() int32 {
			return []int32{0, 1, 2, 3, int32(rnd.IntN(1000)), int32(rnd.Uint32())}[rnd.IntN(6)]
		}
		for i := 0; i < 4; i++ {
			pts.set16(2*i, word())
		}
		dr.set32(12, uint32(coord()))
		dr.set32(16, uint32(coord()))
		a1 := int32(rnd.Uint32())
		var ret any
		k := rnd.IntN(8)
		switch k {
		case 0:
			ctest_sub_499490(typ(), (*orbEndpoints)(pts.ptr(0)), coord(), coord(), int8(rnd.Uint32()), int8(rnd.Uint32()))
		case 1:
			ctest_sub_499520(typ(), (*orbEndpoints)(pts.ptr(0)), int16(word()), int8(rnd.Uint32()), int8(rnd.Uint32()))
		case 2:
			// The counts of the points (of the signed counts), the speeds (of none of 0: the
			// random numbers of the server divide by 0 of a range of 0) and the times (of none of
			// 65, of the same).
			a2 := []int32{0, 1, 2, 3, 5, 50, -1, -0x80000000, int32(rnd.IntN(8))}[rnd.IntN(9)]
			a3 := []int32{1, 2, 25, 500, 1000, -1, -2, 0x7FFFFFFF, -0x80000000, 1 + int32(rnd.IntN(5000))}[rnd.IntN(10)]
			a4 := []int32{0, 25, 30, 63, 64, 66, -1, 0x7FFFFFFF, -0x80000000, int32(rnd.IntN(64))}[rnd.IntN(10)]
			ret = ctest_nox_xxx_makePointFxCli_499610(typ(), a2, a3, a4, coord(), coord())
		case 3:
			ret = ctest_nox_xxx_drawEnergyBolt_499710(coord(), coord(), int16(word()), typ())
		case 4:
			// The type of the orbs: none (to load), or of a random type.
			charm.set32(0, []uint32{0, uint32(1000 + rnd.IntN(1000))}[rnd.IntN(2)])
			ret = ctest_nox_xxx_updDrawDBallCharge_4CE0C0(a1, (*client.Drawable)(intPtr(dr.addr(0))))
		default:
			// The types of the orbs (none, to load them, or of random types), the outer radius
			// (of none of -1 truncated, of the same division by 0 of the random numbers), the
			// position (of words of the sign), and the frame of the start (at 320) of 0 to 11
			// frames before, or of random ones.
			orb.set32(0, []uint32{0, uint32(1000 + rnd.IntN(1000))}[rnd.IntN(2)])
			spark.set32(0, uint32(2000+rnd.IntN(1000)))
			rad := []float64{0, 1, 3, 4, 5, 15, 16, 17, 31, 32, 150, 150.9, 0.5, -0.5, -2, -3, -4, -15, -16, -17, -100.7,
				1000, 100000, 0x7FFFFFFF, -0x80000000, float64(rnd.IntN(400)), -2 - float64(rnd.IntN(400))}[rnd.IntN(27)]
			gd.Global["manabomboutradius"] = balance.Float(rad)
			dr.set16(12, word())
			dr.set16(16, word())
			dr.set32(320, s.Frame()-[]uint32{0, 1, 9, 10, 11, 0xFFFFFFFF, uint32(rnd.IntN(12)), rnd.Uint32()}[rnd.IntN(8)])
			ret = ctest_nox_xxx_updDrawManabombCharge_4CCAC0(a1, (*client.Drawable)(dr.ptr(0)))
		}
		res = append(res, k, ret, append([]any(nil), calls...), words(dr), pts.clone(), orb.u32(0), spark.u32(0), charm.u32(0))
		for _, b := range blocks[:next] {
			res = append(res, words(b))
		}
		for _, h := range heads {
			res = append(res, mems.ref(uint32(uintptr(unsafe.Pointer(*h)))))
		}
		res = append(res, s.Rand.Other.Int(0, 1<<30))
	}
	require.Equal(t, "2d14aa09bd0314582b0244b6ef1ffd93a458fff3", hashResults(res...))
}
