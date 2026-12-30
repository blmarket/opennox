package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the sprites of the walls (of their variations), the items of the
// first weapons of the players in the cells of the inventory, the marks of the teams of the
// players (of the flags and the balls), and the overlaps of the chat bubbles. The expected values
// are those of the original C code.

// testRender225 is a renderer of the test client of its height of the fonts (of its calls).
type testRender225 struct {
	Render2
	calls  *[]any
	fonts  *noxrender.RenderFonts
	height int
}

func (r *testRender225) GetFonts() *noxrender.RenderFonts { return r.fonts }

func (r *testRender225) FontHeight(fnt font.Face) int {
	*r.calls = append(*r.calls, "font", fnt != nil)
	return r.height
}

// testClient225 is a test client of the drawables of a client, and of the renderer.
type testClient225 struct {
	Client
	c *client.Client
	r *testRender225
}

func (c *testClient225) Cli() *client.Client { return c.c }

func (c *testClient225) R2() Render2 { return c.r }

func TestClientWallsWeaponsTeamsBubbles(t *testing.T) {
	s := newTestServer(t)
	// The types of the weapons (of the host: of the table of the weapons, of their bits; of none
	// for the bits 0x10 and 0x20, and for the weapons of no type of the test).
	setGameFlags(t, noxflags.GameHost)
	weapons := []string{"Flag", "Quiver", "Bow", "CrossBow", "Sword", "Longsword", "RoundChakram", "LesserFireballWand", "DemonsBreathWand", "ForceWand", "OblivionHeart", "OblivionOrb"}
	setTestTypes(t, s, weapons...)
	s.Nox_xxx_equipWeapon_4157C0()
	types := []uint32{0, 0}
	for _, n := range weapons {
		types = append(types, uint32(s.Types.IndByID(n)))
	}
	// The definitions of the walls (of their count, not exported: of 3), of the sprites (of the
	// block sp, by 4 for each of the definitions, the flags, the directions and the variations).
	defs := reflect.ValueOf(&s.Walls).Elem().FieldByName("defsCnt")
	defsPtr := (*int)(unsafe.Pointer(defs.UnsafeAddr()))
	*defsPtr = 3
	t.Cleanup(func() { *defsPtr = 0 })
	sp := newCmem(t, 4*3*4*15*16)
	// The client (of the list 1 of its drawables) and the renderer (of the heights of the fonts).
	var calls []any
	cl := &client.Client{}
	rc := &testClient225{c: cl, r: &testRender225{calls: &calls, fonts: &noxrender.RenderFonts{}}}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	drSize := int(unsafe.Sizeof(client.Drawable{}))
	// The player (at dword_8531A0_2576, of its weapons at 4), the lists of the inventory (at
	// array_5D4594_1049872, of the drawables by 368), its grid (of 84 cells), and its cell (at
	// 1049788) and index of the stack (at 1049792) of the last item found.
	pinfo := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	lists := cvar(ctestvar_array_5D4594_1049872()).restored(t)
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	cur := cmemmap(0x5D4594, 1049788, 8).restored(t)
	// The codes of the teams (of the flags at 1090128 and 1090130, of the balls at 1090132).
	codes := cmemmap(0x5D4594, 1090128, 6).restored(t)
	pl := newCmem(t, 8)
	info := newCmem(t, 2064)
	b1, b2 := newCmem(t, 692), newCmem(t, 692)
	wl := newCmem(t, 8)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		calls = calls[:0]
		var ret any
		switch r.IntN(4) {
		case 0:
			// The wall (of its direction (of the definitions of the test: of less than 15), its
			// definition, its variation, its flags (of the bit 8) and its position x (of the
			// variations of the directions 0 and 1)), and the sprites of its definition and
			// direction (of none, or of the block).
			for i := range wl {
				wl[i] = uint8(r.Uint32())
			}
			wl[0] = []uint8{0, 0, 1, 1, 2, uint8(r.IntN(15))}[r.IntN(6)]
			wl[1] = uint8(r.IntN(3))
			def := s.Walls.DefByInd(int(wl[1]))
			for a4 := 0; a4 < 4; a4++ {
				for v := 0; v < 16; v++ {
					var p unsafe.Pointer
					if r.IntN(4) != 0 {
						p = sp.ptr(4 * (((int(wl[1])*4+a4)*15+int(wl[0]))*16 + v))
					}
					def.Sprite8432[a4][wl[0]][v] = p
				}
			}
			ret = []any{testMems{sp}.ref(uint32(ctest_sub_42A650((*server.Wall)(wl.ptr(0))))), wl.clone()}
		case 1:
			// The player (of no player, of its weapons: of the bits 0 and 1 (not checked), 27 and
			// over (not checked), of none, or of random ones).
			pinfo.set32(0, 0)
			if r.IntN(8) != 0 {
				pinfo.setPtr(0, pl)
			}
			var bits uint32
			switch r.IntN(4) {
			case 0:
				bits = r.Uint32()
			case 1:
				bits = []uint32{0, 1, 2, 3, 0x8000000, 0xF8000000, 0xFFFFFFFF}[r.IntN(7)]
			default:
				for k := r.IntN(4); k >= 0; k-- {
					bits |= 1 << r.IntN(32)
				}
			}
			pl.set32(4, bits)
			// The lists (of 0 to 2 drawables each, of their types at 108 (of the weapons, none, or
			// others) and their items at 128).
			var mems testMems
			for k := 0; k < 9; k++ {
				lists.set32(4*k, 0)
				var prev cmem
				for i := r.IntN(3); i > 0; i-- {
					d := newCmem(t, ctestDrawableSize)
					d.set32(108, []uint32{types[r.IntN(len(types))], types[r.IntN(len(types))], uint32(r.IntN(100)), r.Uint32()}[r.IntN(4)])
					d.set32(128, 0x7A000000+uint32(r.IntN(12)))
					if prev == nil {
						lists.setPtr(4*k, d)
					} else {
						prev.setPtr(368, d)
					}
					prev = d
					mems = append(mems, d)
				}
			}
			// The grid (of the cells of items: of their words at 0, their counts at 140, and
			// their items at 4).
			for i := range grid {
				grid[i] = 0
			}
			fill := []int{0, 3, 20, 60}[r.IntN(4)]
			for c := 0; c < 84; c++ {
				if r.IntN(64) >= fill {
					continue
				}
				cell := grid[148*c:]
				// Keep non-dereferenced sentinel < minLegalPointer (4096) so GC root scanning ignores field_0.
				cell.set32(0, r.Uint32()&0xFFF)
				n := r.IntN(4)
				cell.set8(140, uint8(n))
				for k := 0; k < n; k++ {
					cell.set32(4+4*k, 0x7A000000+uint32(r.IntN(12)))
				}
			}
			cur.set32(0, 0x77)
			cur.set32(4, 0x88)
			ret = []any{ctest_sub_4678D0(), append(testMems{grid}, mems...).ref(cur.u32(0)), cur.u32(4)}
		case 2:
			// The flags of the game (of the flags 0x20, 0x40 and 0x10), the codes of the teams,
			// the player (of its code at 2060: of the codes, of the drawables, or random ones), and
			// the drawables (of their codes at 128 (of the same low 16 bits), their classes at 112
			// (of the bits 0x20400000) and their buffs at 124 (of the bit 30)).
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x10, 0x10, 0x10, 0x20, 0x40, 0x30, 0x50, 0x60, 0x70, 0x1, r.Uint32()}[r.IntN(12)]))
			for i := 0; i < 3; i++ {
				codes.set16(2*i, []uint16{0, 1, 2, 3, 0xFFFF, uint16(r.Uint32())}[r.IntN(6)])
			}
			cl.Objs.List1 = nil
			var prev cmem
			var nets []uint32
			for i := r.IntN(4); i > 0; i-- {
				d := newCmem(t, drSize)
				net := []uint32{1, 2, 3, uint32(r.IntN(8)), 0x10001, 0x10002, 0xFFFF0003, r.Uint32()}[r.IntN(8)]
				d.set32(128, net)
				d.set32(112, []uint32{0, 0, 0x20000000, 0x400000, 0x20400000, r.Uint32()}[r.IntN(6)])
				d.set32(124, []uint32{0, 1 << 30, 1 << 31, 1 << 29, 0xFFFFFFFF, r.Uint32()}[r.IntN(6)])
				if prev == nil {
					cl.Objs.List1 = (*client.Drawable)(d.ptr(0))
				} else {
					prev.setPtr(368, d)
				}
				prev = d
				nets = append(nets, net)
			}
			v := []uint32{uint32(codes.u16(0)), uint32(codes.u16(2)), uint32(codes.u16(4)), uint32(codes.u16(r.IntN(3)*2)) | 0x10000, 1, r.Uint32()}[r.IntN(6)]
			if len(nets) > 0 && r.IntN(3) != 0 {
				v = nets[r.IntN(len(nets))]
			}
			info.set32(2060, v)
			ret = ctest_sub_46E080((*server.Player)(intPtr(info.addr(0))))
			cl.Objs.List1 = nil
		default:
			// The bubbles (of their positions at 648 and 652 and their sizes at 672 and 676: large
			// ones (of the compares of the unsigned words, of the signed ones), small ones, or ones
			// of the edges of the overlaps), and the height of the font (of none, signed).
			rc.r.height = []int{0, 0, 1, 2, 5, -1, -2, -5, 0x7FFFFFFF, -0x80000000, int(int32(r.Uint32())), r.IntN(21) - 10}[r.IntN(12)]
			switch r.IntN(3) {
			case 0:
				for _, b := range []cmem{b1, b2} {
					for _, off := range []int{648, 652, 672, 676} {
						switch r.IntN(4) {
						case 0:
							b.set32(off, r.Uint32())
						case 1:
							b.set32(off, []uint32{0, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, 0x7FFFFFF0, 0x80000010}[r.IntN(6)])
						default:
							b.set32(off, uint32(int32(r.IntN(41)-20)))
						}
					}
				}
			case 1:
				for _, off := range []int{648, 652, 672, 676} {
					b1.set32(off, uint32(int32(r.IntN(41)-20)))
					b2.set32(off, uint32(int32(r.IntN(41)-20)))
				}
			default:
				// (Of a small height, and of each axis of a2 at an edge (of 1 before or after it, or
				// on it) of a1 widened by twice the height, or inside it.)
				h := r.IntN(13) - 2
				rc.r.height = h
				for _, off := range []int{648, 652} {
					p1, s1, s2 := 50+r.IntN(50), r.IntN(30), r.IntN(30)
					d := r.IntN(3) - 1
					p2 := []int{p1 - 2*h + d - s2, p1 + s1 + 2*h + d, p1 + r.IntN(s1+1)}[r.IntN(3)]
					b1.set32(off, uint32(p1))
					b1.set32(off+24, uint32(s1))
					b2.set32(off, uint32(int32(p2)))
					b2.set32(off+24, uint32(s2))
				}
			}
			ret = ctest_sub_48E480((*nox_chat_bubble_t)(b1.ptr(0)), (*nox_chat_bubble_t)(b2.ptr(0)))
		}
		res = append(res, ret, calls)
	}
	// Expected hash reflects masking inventory grid field_0 sentinel to < 4096 (GC-scanned pointer field).
	require.Equal(t, "f3ab5000437b88c4f26168e556c6c94943861080", hashResults(res...))
}
