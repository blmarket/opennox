package legacy

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
)

// Unit tests of C functions of the updates of the drawables of the wakes of the teleports, the
// trails of the sparkles, the tails of the magic and of the magic missiles, and the sources of the
// vortexes (of the sprites they spawn). The expected values are those of the original C code.

// testClient211 is a test client (of a client of the server, of the types of things of the test)
// that records its loads of sprites, of the blocks of the test (or none).
type testClient211 struct {
	Client
	c    *client.Client
	load func(thingInd int, pos image.Point) *client.Drawable
}

func (c *testClient211) Cli() *client.Client { return c.c }

func (c *testClient211) Nox_xxx_spriteLoadAdd_45A360_drawable(thingInd int, pos image.Point) *client.Drawable {
	return c.load(thingInd, pos)
}

func TestDrawableSparkUpdates(t *testing.T) {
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
	heads := []**client.Drawable{head("list3"), head("List4"), head("list5"), head("List6"), head("DeadlineList")}
	t.Cleanup(func() {
		for _, h := range heads {
			*h = nil
		}
	})
	// The types of things of the sprites (of the indexes 1 to 6).
	testThingTypesNamed(t, cl, "BlueSpark", "WhiteVortexOrb", "MagicTailLink", "Spark", "Puff", "MagicMissileTailLink")
	// The drawable of the updates, and the blocks of the sprites (of the drawables loaded).
	size := int(unsafe.Sizeof(client.Drawable{}))
	dr := newCmem(t, size)
	var blocks []cmem
	mems := testMems{dr}
	for i := 0; i < 12; i++ {
		b := newCmem(t, size)
		blocks = append(blocks, b)
		mems = append(mems, b)
	}
	// The pointers of the lists of the drawables (of the links of the lists 3, 4, 5, 6 and of the
	// decays), and the draws of the sparkles (of the pixie dust and the magic).
	links := []int{332, 336, 348, 352, 376, 380, 388, 392}
	pixie := uint32(uintptr(ctestfn_nox_thing_pixie_dust_draw()))
	sparkle := uint32(uintptr(ctestfn_nox_thing_magic_sparkle_draw()))
	// words are the words of the block, of the links as refs, and of the draws as marks.
	words := func(b cmem) []uint32 {
		var res []uint32
		for off := 0; off+4 <= len(b); off += 4 {
			v := b.u32(off)
			switch {
			case off == 300 && v == pixie:
				v = 0xF0000001
			case off == 300 && v == sparkle:
				v = 0xF0000002
			default:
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
	// The types of the sprites (cached, at 1522944 to 1523008), the count of the sparks of the
	// magic missiles (at 190108 of 0x587000), and the table of the points of the circles (of pairs
	// of words, from 192088 to 194136).
	cache := cmemmap(0x5D4594, 1522944, 64).restored(t)
	cnt := cmemmap(0x587000, 190108, 4).restored(t)
	table := cmemmap(0x587000, 192088, 256*8).restored(t)
	var (
		rnd   = newTestRand(0)
		calls []any
		next  int
		must  = -1
	)
	// The loads of the sprites: of the next block (of its position), or none (but for the types of
	// the cache at must, of the sprites that the C code does not check).
	rc := &testClient211{c: cl, load: func(thingInd int, pos image.Point) *client.Drawable {
		calls = append(calls, "load", thingInd, pos.X, pos.Y)
		if (must < 0 || uint32(thingInd) != cache.u32(must)) && rnd.IntN(4) == 0 {
			calls = append(calls, -1)
			return nil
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
		s.SetFrame([]uint32{0, 1, 0xFFFFFFF0, rnd.Uint32(), uint32(rnd.IntN(10000))}[rnd.IntN(5)])
		s.SetTickRate([]uint32{0, 1, 2, 3, 30, 0xFFFFFFFF, rnd.Uint32(), uint32(rnd.IntN(100))}[rnd.IntN(8)])
		calls, next, must = calls[:0], 0, -1
		for _, h := range heads {
			*h = nil
		}
		// The types of the cache of the tests (but 1522956 to 1522980, of other updates).
		for _, off := range []int{0, 4, 8, 36, 40, 44, 48, 52, 56, 60} {
			cache.set32(off, 0)
		}
		// The drawables (of random words, of no links and no decay).
		for _, b := range mems {
			for off := 0; off < size; off += 4 {
				b.set32(off, rnd.Uint32())
			}
			for _, l := range links {
				b.set32(l, 0)
			}
			b.set32(356, 0)
		}
		coord := func() uint32 {
			return []uint32{0, 1, 0xFFFFFFFF, 0x7FFFFFFF, 0x80000000, uint32(rnd.IntN(6000)), uint32(int32(rnd.IntN(200)) - 100), rnd.Uint32()}[rnd.IntN(8)]
		}
		diff := func() uint32 {
			return []uint32{0, 1, 0xFFFFFFFF, 4, 0xFFFFFFFC, 5, 0xFFFFFFFB, 3, 0xFFFFFFFD, 10, 0xFFFFFFF6, 14, 15, 0xFFFFFFF1, 0x10000,
				uint32(int32(rnd.IntN(41)) - 20), uint32(int32(rnd.IntN(2001)) - 1000), rnd.Uint32()}[rnd.IntN(18)]
		}
		// The position, the previous one (at 32), and that of the tail (at 432).
		dr.set32(12, coord())
		dr.set32(16, coord())
		dr.set32(32, dr.u32(12)-diff())
		dr.set32(36, dr.u32(16)-diff())
		dr.set32(432, dr.u32(12)-diff())
		dr.set32(436, dr.u32(16)-diff())
		if rnd.IntN(3) == 0 {
			// Of a square of the distance to the tail of 196 to 225, or of 201 (of a square of 32
			// bits: 201 is no sum of squares).
			d := [][2]uint32{{10, 10}, {14, 2}, {2, 14}, {14, 0}, {0, 15}, {10, 11}, {0x1CC515DD, 0}, {0, 0xE33AEA23}}[rnd.IntN(8)]
			for i, v := range d {
				if rnd.IntN(2) == 0 {
					v = -v
				}
				dr.set32(432+4*i, dr.u32(12+4*i)-v)
			}
		}
		// slot sets the type of the cache at off: none (to load), or of a random type (of the base).
		slot := func(off int, base int) {
			cache.set32(off, []uint32{0, uint32(base + rnd.IntN(1000))}[rnd.IntN(2)])
		}
		a1 := int32(rnd.Uint32())
		var ret any
		switch rnd.IntN(5) {
		case 0:
			slot(1522980-1522944, 1000)
			ret = ctest_nox_xxx_updDrawTeleportWake_4CD8D0(a1, (*client.Drawable)(intPtr(dr.addr(0))))
		case 1:
			slot(1522996-1522944, 1000)
			ret = ctest_nox_xxx_updDrawSparkleTrail_4CDBF0(a1, (*client.Drawable)(dr.ptr(0)))
		case 2:
			slot(1523000-1522944, 5000)
			slot(1523004-1522944, 1000)
			must = 1523000 - 1522944
			ctest_nox_xxx_updDrawMagic_4CDD80(a1, (*client.Drawable)(dr.ptr(0)))
		case 3:
			slot(1522984-1522944, 1000)
			slot(1522988-1522944, 2000)
			slot(1522992-1522944, 5000)
			must = 1522992 - 1522944
			// The count of the sparks (of the sign: of a spark of the negative ones).
			cnt.set32(0, []uint32{0, 1, 2, 3, 4, 7, 0x80000000, 0xFFFFFFFF, uint32(rnd.IntN(8))}[rnd.IntN(9)])
			ret = ctest_nox_xxx_updDrawMagicMissile_4CD9E0(a1, (*client.Drawable)(dr.ptr(0)))
		default:
			slot(1522952-1522944, 1000)
			cache.set32(0, rnd.Uint32())
			cache.set32(4, rnd.Uint32())
			// The table (of small words of the sign, or random ones).
			for i := 0; i < len(table); i += 4 {
				table.set32(i, []uint32{uint32(int32(rnd.IntN(4001)) - 2000), uint32(int32(rnd.IntN(33)) - 16), rnd.Uint32()}[rnd.IntN(3)])
			}
			ret = ctest_nox_xxx_updDrawVortexSource_4CC950(a1, (*client.Drawable)(intPtr(dr.addr(0))))
		}
		res = append(res, ret, append([]any(nil), calls...), words(dr), cache[:12].clone(), cache[36:].clone())
		for _, b := range blocks[:next] {
			res = append(res, words(b))
		}
		for _, h := range heads {
			res = append(res, mems.ref(uint32(uintptr(unsafe.Pointer(*h)))))
		}
		res = append(res, s.Rand.Other.Int(0, 1<<30))
	}
	require.Equal(t, "80491148b892cf007dba3a62d7128bf32d5d0604", hashResults(res...))
}
