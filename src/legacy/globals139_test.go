package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the quick potions of the client, the adds and removes of the items
// of the inventory, the bows of the equipment, the ends of the sounds, and the timeouts of the
// pings. The expected values are those of the original C code.

func TestPotionsInventorySounds(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	tg := newTestGUI(t)
	tg.asClient(t)
	t.Cleanup(func() { testSprites = nil })
	types := testThingTypesNamed(t, GetClient().Cli(), "a", "Bow", "b", "c")
	var ticks uint64
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })
	cursor := cmemmap(0x5D4594, 1096672, 4).restored(t)
	quick := []cmem{cmemmap(0x5D4594, 1090308, 4).restored(t), cmemmap(0x5D4594, 1090844, 4).restored(t), cmemmap(0x5D4594, 1091380, 4).restored(t)}
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	alt := cvar(ctestvar_dword_5d4594_1062480()).restored(t)
	altPrev := cvar(ctestvar_dword_5d4594_1062484()).restored(t)
	equip := cvar(ctestvar_array_5D4594_1049872()).restored(t)
	bow := cmemmap(0x5D4594, 1063640, 4).restored(t)
	ping := cmemmap(0x5D4594, 2523788, 16).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		testSprites = nil
		setGameFlags(t, []noxflags.GameFlag{0, 1, 0x40000, noxflags.GameFlag(r.Uint32())}[r.IntN(4)])
		cursor.set32(0, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
		ticks = []uint64{0, 1, 5000, 0xFFFFFFFF, r.Uint64()}[r.IntN(5)]
		// The classes (at 32) of the types.
		for _, typ := range types {
			typ.set32(32, []uint32{0, 0x4000000, r.Uint32()}[r.IntN(3)])
		}
		// The inventory (of drawables of types at 108, net codes at 128, flags at 112, and nexts
		// at 368, of the values of the cells at 4, the counts at 140, and the flags at 136).
		for i := range grid {
			grid[i] = 0
		}
		var cells []cmem
		ds := testMems{grid}
		for c := 0; c < 84; c++ {
			if r.IntN(4) != 0 {
				continue
			}
			cell := grid[148*c : 148*(c+1)]
			d := newCmem(t, ctestDrawableSize)
			d.set32(108, uint32(r.IntN(6)))
			d.set32(112, []uint32{0, 0x20000000, r.Uint32()}[r.IntN(3)])
			d.set32(128, r.Uint32())
			cell.setPtr(0, d)
			cell.set8(140, []uint8{0, 1, 2, 31, 32, 0xFF}[r.IntN(6)])
			for k := 0; k < 32; k++ {
				cell.set32(4+4*k, uint32(r.IntN(0x10000)))
			}
			cell.set32(136, uint32(r.IntN(2)))
			cells = append(cells, cell)
			ds = append(ds, d)
		}
		var ret any
		switch r.IntN(7) {
		case 0, 1:
			for _, q := range quick {
				q.set32(0, uint32(r.IntN(6)))
			}
			switch r.IntN(3) {
			case 0:
				ctest_nox_client_quickHealthPotion_472220()
			case 1:
				ctest_nox_client_quickManaPotion_472240()
			default:
				ctest_nox_client_quickCurePoisonPotion_472260()
			}
		case 2:
			ret = ds.ref(uint32(uintptr(ctest_sub_461970(int32(r.Uint32()), int32(1+r.IntN(len(types)))))))
		case 3:
			if len(cells) == 0 {
				break
			}
			// The cell (of a count of 1 at least) and its index.
			cell := cells[r.IntN(len(cells))]
			cell.set8(140, uint8(1+r.IntN(32)))
			a1 := newCmem(t, 8)
			a1.setPtr(0, cell)
			a1.set32(4, uint32(r.IntN(int(cell[140]))))
			alt.set32(0, 0)
			if r.IntN(2) == 0 {
				alt.setPtr(0, cells[r.IntN(len(cells))])
			}
			altPrev.set32(0, 0xEE)
			ret = []any{ds.ref(uint32(uintptr(ctest_sub_461E60(a1.ptr(0))))), ds.ref(alt.u32(0)), altPrev.u32(0)}
		case 4:
			// The sound (of its data at 152, of the fields at 24, 28, 284, 296, 568 and 288).
			a1 := newCmem(t, 156)
			v1 := newCmem(t, 576)
			v1.set32(24, r.Uint32())
			v1.set32(28, []uint32{0, 2, 4, r.Uint32()}[r.IntN(4)])
			v1.set32(284, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			v1.set32(296, []uint32{0, 0, 1}[r.IntN(3)])
			v1.set32(568, []uint32{0, 0, 1}[r.IntN(3)])
			a1.setPtr(152, v1)
			ret = []any{ctest_sub_4526F0((*soundHolder139)(intPtr(a1.addr(0)))), v1.clone()}
		case 5:
			for i := range ping {
				ping[i] = 0
			}
			ping.set32(0, []uint32{0, 1, uint32(ticks) - 5001, uint32(ticks) - 5000, r.Uint32()}[r.IntN(5)])
			ping.set32(4, []uint32{0, 0, 1}[r.IntN(3)])
			ping.set32(8, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			ping.set32(12, []uint32{0, 0, 1}[r.IntN(3)])
			ret = ctest_sub_57B140()
		default:
			bow.set32(0, []uint32{0, 0, 2, 3}[r.IntN(4)])
			for i := 0; i < 9; i++ {
				equip.set32(4*i, r.Uint32())
			}
			// The chain (of the nexts at 368, of distinct drawables) of the drawables at 8 of the
			// equipment, or none.
			equip.set32(32, 0)
			perm := r.Perm(len(ds) - 1)
			for i, n := 0, r.IntN(4); i < n && i < len(perm); i++ {
				d := ds[1+perm[i]]
				d.set32(368, equip.u32(32))
				equip.setPtr(32, d)
			}
			v := uint32(ctest_sub_4615C0())
			ret = []any{ds.ref(v), v == equip.u32(28), bow.u32(0)}
			if v == equip.u32(28) {
				// (Of the value at 7, not a pointer.)
				ret = []any{"7", bow.u32(0)}
			}
		}
		// (Of the sprites as their indexes.)
		for i, x := range testSprites {
			if p, ok := x.(uint32); ok {
				testSprites[i] = ds.ref(p)
			}
		}
		// The grid (of small values, and the pointers to the drawables), and the fields of the
		// drawables (of random words, not as refs, but the nexts).
		var drs []any
		for c := 0; c < 84; c++ {
			cell := grid[148*c : 148*(c+1)]
			drs = append(drs, ds.ref(cell.u32(0)))
			for off := 4; off < 148; off += 4 {
				drs = append(drs, cell.u32(off))
			}
		}
		for _, d := range ds[1:] {
			drs = append(drs, d.u32(108), d.u32(112), d.u32(128), ds.ref(d.u32(368)))
		}
		res = append(res, ret, drs, testSprites, nl.take(), net.sent())
	}
	require.Equal(t, "3ee5820a689240fb9498d266d156fe718b90f616", hashResults(res...))
}
