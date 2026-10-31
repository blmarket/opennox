package legacy

import (
	"math"
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Unit tests of C functions of the clears of the grid of the sprites of the scrolls, the moves of
// the sprites of the effects of the spirals and of the lines to their targets, and the removes of
// the items of the lists of the inventory. The expected values are those of the original C code.

// testClient233 is a test client (of a client of the server, registered for the indexes of its
// drawables) that records its deletes of the sprites and of the static sprites.
type testClient233 struct {
	Client
	c      *client.Client
	del    func(dr *client.Drawable)
	static func(dr *client.Drawable)
}

func (c *testClient233) Cli() *client.Client { return c.c }

func (c *testClient233) Nox_xxx_spriteDelete_45A4B0(dr *client.Drawable) int {
	c.del(dr)
	return 7
}

func (c *testClient233) Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr *client.Drawable) {
	c.static(dr)
}

func TestSpriteGridFxMovesInventoryUnlinks(t *testing.T) {
	s := newTestServer(t)
	// The types of the weapons (of the host: of the table of the weapons, of their bits; of the
	// quivers (of the bit 2) and the fan chakrams (of the bit 0x80), of others, and of none for
	// the other weapons, of the bit of the first one, the crossbows, for the type 0).
	setGameFlags(t, noxflags.GameHost)
	weapons := []string{"Quiver", "FanChakram", "Bow", "RoundChakram", "Sword", "Flag"}
	setTestTypes(t, s, weapons...)
	t.Cleanup(s.FreeObjectTypes)
	s.Nox_xxx_equipWeapon_4157C0()
	types := []uint32{0, 0}
	for _, n := range weapons {
		types = append(types, uint32(s.Types.IndByID(n)))
	}
	// The client of the drawables (registered, of their 2D index and their lists 3 and 4, for the
	// updates of their positions), and the GUI of the windows.
	cl := client.NewClient(nil, nil, s)
	cl.Objs.Init(1)
	t.Cleanup(cl.Objs.Free)
	objs := reflect.ValueOf(&cl.Objs).Elem()
	list3 := (**client.Drawable)(unsafe.Pointer(objs.FieldByName("list3").UnsafeAddr()))
	t.Cleanup(func() { *list3, cl.Objs.List4 = nil, nil })
	tg := newTestGUI(t)
	// The drawables (of the client, of its handle after their C fields), of the effects (dr) and
	// of the lists of the inventory.
	size := int(unsafe.Sizeof(client.Drawable{}))
	hf, ok := reflect.TypeOf(client.Drawable{}).FieldByName("clientHandle")
	require.True(t, ok)
	require.LessOrEqual(t, int(hf.Offset)+4, size)
	handle := uint32(reflect.ValueOf(cl).Elem().FieldByName("handle").Uint())
	var mems testMems
	for i := 0; i < 10; i++ {
		mems = append(mems, newCmem(t, size))
	}
	dr := mems[0]
	var calls []any
	rc := &testClient233{c: cl,
		del:    func(d *client.Drawable) { calls = append(calls, "delete", mems.ref(uint32(uintptr(d.C())))) },
		static: func(d *client.Drawable) { calls = append(calls, "static", mems.ref(uint32(uintptr(d.C())))) },
	}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The grid of the sprites of the scrolls (of 6 rows of 10 cells of 140 bytes at 1098636, and
	// the words around it) and its scroll (at dword_5d4594_1107036), the table of the points of
	// the circles (of pairs of words, from 192088 to 194136, and the pairs before and after it),
	// the table of the square roots (of 256 bytes at 155956: not loaded for the tests), the lists
	// of the inventory (at array_5D4594_1049872, of the drawables by 368 and 372), and the windows
	// (of nox_windows_arr_1093036, of 7, of 20 bytes).
	grid := cmemmap(0x5D4594, 1098632, 8400+8).restored(t)
	scroll := cvar(ctestvar_dword_5d4594_1107036()).restored(t)
	table := cmemmap(0x587000, 192080, 258*8).restored(t)
	roots := cmemmap(0x587000, 155956, 256).restored(t)
	lists := cvar(ctestvar_array_5D4594_1049872()).restored(t)
	arr := cvar(ctestvar_nox_windows_arr_1093036()).restored(t)
	// moved is the state of the drawable dr: of its words (of the links of its lists and its 2D
	// index as refs), of its cells of the 2D index, and of the heads of the lists 3 and 4.
	links := []int{388, 392, 400, 404}
	moved := func() []any {
		var res []any
		for off := 0; off < int(hf.Offset); off += 4 {
			v := dr.u32(off)
			for _, l := range links {
				if l == off {
					v = mems.ref(v)
				}
			}
			res = append(res, v)
		}
		for x, col := range cl.Objs.Index2D {
			for y, p := range col {
				if p != nil {
					res = append(res, "index", x, y, mems.ref(uint32(uintptr(p.C()))))
				}
			}
		}
		return append(res, mems.ref(uint32(uintptr((*list3).C()))), mems.ref(uint32(uintptr(cl.Objs.List4.C()))))
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		calls = calls[:0]
		// The drawables (of random words, of the client, of no cells of the 2D index), and the 2D
		// index and the lists 3 and 4 (empty).
		for _, m := range mems {
			for off := 0; off < size; off += 4 {
				m.set32(off, r.Uint32())
			}
			m.set32(int(hf.Offset), handle)
			if e := (*client.Drawable)(m.ptr(0)).GetExt(); e != nil {
				e.Field99 = nil
			}
		}
		// (Of small words for the links, recorded as refs.)
		for _, off := range links {
			dr.set32(off, r.Uint32()&0xFFFF)
		}
		for _, col := range cl.Objs.Index2D {
			for y := range col {
				col[y] = nil
			}
		}
		*list3, cl.Objs.List4 = nil, nil
		var ret any
		switch r.IntN(4) {
		case 0:
			// The cells (of none, of a drawable, or of a small word: of 4096 and up, the Go runtime
			// rejecting pointers of small ints in the frames of the stacks it copies, of the deletes
			// of the sprites) and the scroll.
			for i := range grid {
				grid[i] = uint8(r.Uint32())
			}
			for c := 0; c < 60; c++ {
				off := 4 + 140*c
				switch r.IntN(4) {
				case 0:
					grid.set32(off, 0)
				case 1:
					grid.setPtr(off, mems[r.IntN(len(mems))])
				default:
					grid.set32(off, r.Uint32()&0xFFFF|0x1000)
				}
			}
			scroll.set32(0, r.Uint32())
			p := ctest_sub_478F10()
			ret = []any{int64(uintptr(p)) - int64(uintptr(memmap.PtrOff(0x5D4594, 1098636))), grid.clone(), scroll.u32(0)}
		case 1:
			// The frame and the start of the effect (of 60 frames: of times of it, before it, or
			// random), the center of the spiral (at 432, of the positions of the map or random),
			// the position (at 12, of the distances to the center of 10 of the checks, of the
			// sign, or random), the radius (at 440, signed), the angle (at 442, random, or of the
			// turns of the bounds of the table: of -1, 0, 255 and 256, and of the turns around
			// them), its direction (at 443), and the table (of small words, of the sign, or
			// random).
			f := []uint32{0, 1, 0xFFFFFFF0, r.Uint32(), uint32(r.IntN(10000))}[r.IntN(5)]
			s.SetFrame(f)
			dt := []uint32{0, 1, 30, 59, 60, 61, 0xFFFFFFFF, 0xFFFFFFC4, uint32(r.IntN(60)), uint32(r.IntN(60)), uint32(r.IntN(60)), 0x80000000, r.Uint32()}[r.IntN(13)]
			dr.set32(316, f-dt)
			for i := 0; i < 2; i++ {
				c := []uint16{0, 1, 0xFFFF, uint16(r.IntN(5888)), uint16(r.IntN(5888)), uint16(r.IntN(5888)), uint16(r.Uint32())}[r.IntN(7)]
				dr.set16(432+2*i, c)
				d := []uint32{0, 1, 9, 10, 11, 0xFFFFFFFF, 0xFFFFFFF7, 0xFFFFFFF6, 0xFFFFFFF5, uint32(int32(r.IntN(41)) - 20),
					uint32(int32(r.IntN(601)) - 300), 0x80000000, 0x7FFFFFFF, r.Uint32()}[r.IntN(14)]
				dr.set32(12+4*i, uint32(c)+d)
			}
			dr.set16(440, []uint16{0, 1, 0xFFFF, 16, 60, 120, 0x7FFF, 0x8000, uint16(r.IntN(500)), uint16(r.IntN(500)), uint16(r.Uint32())}[r.IntN(11)])
			dr.set8(442, uint8(r.Uint32()))
			dr.set8(443, []uint8{0, 0, 1, 0x80, uint8(r.Uint32())}[r.IntN(5)])
			if r.IntN(3) == 0 {
				v5 := (int32(f-dr.u32(316)) << 8) / 120
				k := []int32{-1, 0, 255, 256, -257, -256, 511, 512}[r.IntN(8)]
				if dr[443] != 0 {
					dr[442] = uint8(k - v5)
				} else {
					dr[442] = uint8(v5 + k)
				}
			}
			mode := r.IntN(3)
			for i := 0; i < len(table); i += 4 {
				table.set32(i, []uint32{uint32(int32(r.IntN(33)) - 16), uint32(int32(r.IntN(4001)) - 2000), r.Uint32()}[mode])
			}
			v := ctest_sub_4CA720(int32(r.Uint32()), dr.addr(0))
			ret = []any{v, moved()}
		case 2:
			// The position (at 12, of the map, or random), the target (at 432, of small distances
			// to it, of the map, or random), and the speed (at 443, of the distance and around it,
			// or random), and the table of the square roots (of the game: of 16 times the roots,
			// or random). And of the products of the check of the overshoot of the target of
			// overflows of -1 (of the distances of the sign, the speed and the root found for them,
			// of the band of 2^22 to 2^24 of the square of the distance, at 255).
			s.SetFrame(r.Uint32())
			rand := r.IntN(4) == 0
			for i := range roots {
				roots[i] = uint8(math.Sqrt(float64(256 * i)))
				if rand {
					roots[i] = uint8(r.Uint32())
				}
			}
			var d2 float64
			for i := 0; i < 2; i++ {
				p := []uint32{uint32(r.IntN(5888)), uint32(r.IntN(5888)), uint32(r.IntN(6000)), 0, 0xFFFFFFFF, r.Uint32()}[r.IntN(6)]
				dr.set32(12+4*i, p)
				var c uint16
				switch r.IntN(4) {
				case 0, 1:
					c = uint16(p + uint32(int32(r.IntN(31))-15))
				case 2:
					c = uint16(r.IntN(5888))
				default:
					c = uint16(r.Uint32())
				}
				dr.set16(432+2*i, c)
				dd := float64(int32(uint32(c) - p))
				d2 += dd * dd
			}
			dist := int(math.Sqrt(d2))
			dr.set8(443, []uint8{0, 1, 0xFF, uint8(dist - 1), uint8(dist), uint8(dist + 1), uint8(dist + 2), uint8(r.Uint32())}[r.IntN(8)])
			if r.IntN(8) == 0 {
				c := [][4]int32{{65447, 5328, 1, 16}, {49820, 42775, 2, 32}}[r.IntN(2)]
				for i := 0; i < 2; i++ {
					d := c[i]
					if r.IntN(2) == 0 {
						d = -d
					}
					var p uint32
					if d < 0 {
						p = uint32(-d)
					}
					dr.set32(12+4*i, p)
					dr.set16(432+2*i, uint16(int32(p)+d))
				}
				dr.set8(443, uint8(c[2]+int32(r.IntN(3))/2))
				roots[255] = uint8(c[3])
			}
			v := ctest_sub_4CA650(int32(r.Uint32()), dr.addr(0))
			ret = []any{v, moved()}
		default:
			// The lists (of 0 to 3 drawables each, of their ids at 128 (of few ones, of
			// duplicates), their flags at 112 (of the bit 0x1000 or not), their types at 108 (of
			// the weapons, none, or others), their links at 368 and 372 (of the previous ones, or
			// of a head of a previous one sometimes)), the id, and the windows (of the bars 5 and
			// 6, of flags, or none).
			tg.reset()
			tg.g.ValXXX = r.IntN(2)
			for i := 0; i < 3; i++ {
				tg.add(nil, 0, []uint32{0, 0x10, 0x10, 0x8, 0x18}[r.IntN(5)])
			}
			win := func() uint32 {
				if k := r.IntN(4); k < len(tg.wins) {
					return uint32(uintptr(tg.wins[k].C()))
				}
				return 0
			}
			for i := 0; i < 7; i++ {
				arr.set32(20*i, win())
			}
			for _, m := range mems[1:] {
				m.set32(368, 0)
				m.set32(372, 0)
			}
			next := 1
			for k := 0; k < 9; k++ {
				lists.set32(4*k, 0)
				var prev cmem
				for i := r.IntN(4); i > 0 && next < len(mems); i-- {
					d := mems[next]
					next++
					d.set32(128, []uint32{1, 2, 3, 4, 5, r.Uint32()}[r.IntN(6)])
					d.set32(112, []uint32{0, 0x1000, 0xFFFFEFFF, r.Uint32()}[r.IntN(4)])
					d.set32(108, []uint32{types[r.IntN(len(types))], types[r.IntN(len(types))], uint32(r.IntN(100)), r.Uint32()}[r.IntN(4)])
					if prev == nil {
						lists.setPtr(4*k, d)
						if r.IntN(5) == 0 {
							d.setPtr(372, mems[1+r.IntN(len(mems)-1)])
						}
					} else {
						prev.setPtr(368, d)
						d.setPtr(372, prev)
					}
					prev = d
				}
			}
			a1 := []int32{1, 2, 3, 4, 5, 6, int32(r.Uint32())}[r.IntN(7)]
			v := ctest_sub_461F90(a1)
			var ls []any
			for k := 0; k < 9; k++ {
				ls = append(ls, mems.ref(lists.u32(4*k)))
			}
			for _, m := range mems[1:] {
				ls = append(ls, mems.ref(m.u32(368)), mems.ref(m.u32(372)))
			}
			ret = []any{mems.ref(uint32(v)), ls, tg.state()}
		}
		res = append(res, ret, append([]any(nil), calls...))
	}
	require.Equal(t, "3e1ca5ea95a8e4078696e1aa1e677446df0ec9a1", hashResults(res...))
}
