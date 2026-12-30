package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions with globals: the inventory, the spell bar, journals, tiles and
// clipping. The expected values are those of the original C code.

func TestDirectionsAndUnits(t *testing.T) {
	lim := cvar(ctestvar_dword_587000_230092()).restored(t)
	dirs := cmemmap(0x587000, 192088, 8*8).restored(t)
	vals := []int32{-100, -2, -1, 0, 1, 2, 100, 7}
	for i, v := range vals {
		dirs.set32(8*i, uint32(v))
		dirs.set32(8*i+4, uint32(vals[(i+3)%8]))
	}
	lim.set32(0, 1)
	var res []any
	for a := int32(0); a < 8; a++ {
		res = append(res, ctest_nox_xxx_math_509EA0(a))
	}

	first := cvar(ctestvar_dword_5d4594_2488604()).restored(t)
	last := cvar(ctestvar_dword_5d4594_2488608()).restored(t)
	for _, cls := range []uint8{0, 1} {
		for _, f := range []uint8{0, 1} {
			o := newObject(t)
			o.set8(8, cls)
			o.set8(464, f)
			o.set32(460, 0)
			first.setPtr(0, o)
			last.setPtr(0, o)
			ctest_nox_xxx_unit_511810((*nox_object_t)(o.ptr(0)))
			res = append(res, first.u32(0) == uint32(o.addr(0)), last.u32(0) == uint32(o.addr(0)), o.u32(460), o[464])
		}
	}
	require.Equal(t, "f42b09af020bbcbbeee98c1ad7bd2680f20fdba6", hashResults(res...))
}

func TestInventoryLists(t *testing.T) {
	arr := cvar(ctestvar_array_5D4594_1049872()).restored(t)
	rects := cmemmap(0x587000, 136192, 16*9).restored(t)
	for i := 0; i < 9; i++ {
		rects.set32(16*i, uint32(10*i))
		rects.set32(16*i+4, 0)
		rects.set32(16*i+8, uint32(10*i+5))
		rects.set32(16*i+12, 5)
	}
	var res []any
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		var ds testMems
		for k := 0; k < 9; k++ {
			arr.set32(4*k, 0)
			var prev cmem
			for i := 0; i < r.IntN(3); i++ {
				d := newCmem(t, ctestDrawableSize)
				d.set32(108, uint32(r.IntN(6)))
				d.set32(112, []uint32{0, 0x1000, 0x1000000, 0x2000000, 0x2000001}[r.IntN(5)])
				d.set8(116, uint8(r.IntN(4)))
				if prev == nil {
					arr.setPtr(4*k, d)
				} else {
					prev.setPtr(368, d)
				}
				prev = d
				ds = append(ds, d)
			}
		}
		a := newCmem(t, 8)
		a.set32(0, uint32(11+r.IntN(90)))
		a.set32(4, uint32(15+r.IntN(8)-1))
		res = append(res, ds.ref(uint32(ctest_sub_461600(int32(r.IntN(6))))), ctest_sub_461930(), ctest_sub_465990(a.ptr(0)))
	}
	require.Equal(t, "a6c331da2fb993e2b4179f762cade124818002da", hashResults(res...))
}

func TestInventoryGridItems(t *testing.T) {
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	cur := cmemmap(0x5D4594, 1049788, 8).restored(t)
	var res []any
	for seed := uint64(0); seed < 50; seed++ {
		r := newTestRand(seed)
		for i := range grid {
			grid[i] = 0
		}
		var ds testMems
		for c := 0; c < 84; c++ {
			if r.IntN(3) != 0 {
				continue
			}
			cell := grid[148*c:]
			d := newCmem(t, ctestDrawableSize)
			d.set32(108, uint32(r.IntN(10)))
			cell.setPtr(0, d)
			n := r.IntN(4)
			cell.set8(140, uint8(n))
			for k := 0; k < n; k++ {
				cell.set32(4+4*k, uint32(100+r.IntN(20)))
			}
			cell.set32(136, 0xEE)
			ds = append(ds, d)
		}
		all := append(testMems{grid}, ds...)
		for _, a := range []int32{int32(r.IntN(10)), int32(r.IntN(10))} {
			res = append(res, all.ref(uint32(uintptr(ctest_nox_xxx_cliInventoryFirstItemByTT_467520(a)))))
		}
		// (Without the value, the C code reads a cell past the grid: only values of the grid.)
		var vals []int32
		for c := 0; c < 84; c++ {
			for k := 0; k < int(grid[148*c+140]); k++ {
				vals = append(vals, int32(grid.u32(148*c+4+4*k)))
			}
		}
		for k := 0; k < 3 && len(vals) > 0; k++ {
			cur.set32(0, 0x77)
			cur.set32(4, 0x88)
			p := ctest_sub_461EF0(vals[r.IntN(len(vals))])
			res = append(res, p == cur.ptr(0), all.ref(cur.u32(0)), cur.u32(4))
		}
		cur.set32(0, 0x77)
		require.Nil(t, ctest_sub_461EF0(0x5EADBEEF))
		// (Its result is past the grid.)
		res = append(res, int32(uintptr(ctest_sub_4619F0()))-grid.addr(0), all.words())
	}
	require.Equal(t, "c70e3e26657225a4f88a4b9cfa4d338c75b95ee6", hashResults(res...))
}

func TestSpellBarRemove(t *testing.T) {
	bar := cvar(ctestvar_nox_xxx_aClosewoodengat_587000_133480()).restored(t)
	b := newCmem(t, 240)
	bar.setPtr(0, b)
	var res []any
	for seed := uint64(0); seed < 50; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 25; i++ {
			b.set32(8*i, uint32(r.IntN(4)))
			b.set32(8*i+4, 0xEE)
		}
		b.set8(200, uint8(r.IntN(5)))
		res = append(res, ctest_sub_461360(int32(r.IntN(4))), b.clone())
	}
	require.Equal(t, "d28a43e6b12c5654a94473d464d06b5497a70fd3", hashResults(res...))
}

func TestTradeGridClick(t *testing.T) {
	rect := cmemmap(0x5D4594, 1098380, 16).restored(t)
	scroll := cvar(ctestvar_dword_5d4594_1107036()).restored(t)
	grid := cmemmap(0x5D4594, 1098636, 140*60).restored(t)
	rect.set32(0, 100)
	rect.set32(4, 50)
	rect.set32(8, 400)
	rect.set32(12, 650)
	for i := range grid {
		grid[i] = 0
	}
	var ds testMems
	for k := 0; k < 60; k++ {
		if k%3 == 0 {
			continue
		}
		d := newCmem(t, 132)
		grid.setPtr(140*k, d)
		grid.set32(140*k+4, 1)
		grid.set32(140*k+8, uint32(1000+k))
		ds = append(ds, d)
	}
	pt := newCmem(t, 8)
	var res []any
	for _, s := range []uint32{0, 25, 0xFFFFFFE0} {
		scroll.set32(0, s)
		for _, x := range []int32{99, 100, 149, 150, 399, 400, 401} {
			for _, y := range []int32{49, 50, 99, 100, 549, 600, 650, 651} {
				pt.set32(0, uint32(x))
				pt.set32(4, uint32(y))
				res = append(res, ds.ref(uint32(ctest_sub_4798A0((*int2)(pt.ptr(0))))))
			}
		}
	}
	res = append(res, ds.words())
	require.Equal(t, "9c40259f75c0475969982887e41ae4fad359bc16", hashResults(res...))
}

func TestTileTables(t *testing.T) {
	cnt := cvar(ctestvar_dword_5d4594_3804684()).restored(t)
	tbl := cmemmap(0x973F18, 6088, 16*40).restored(t)
	var res []any
	for seed := uint64(0); seed < 40; seed++ {
		r := newTestRand(seed)
		cnt.set32(0, 0)
		for k := 0; k < 1+r.IntN(30); k++ {
			a := newCmem(t, 4*27)
			for _, i := range []int{2, 3, 21, 26} {
				a.set32(4*i, uint32(r.IntN(2)))
			}
			res = append(res, ctest_sub_47FCE0(a.ptr(0), 0), cnt.u32(0))
		}
		res = append(res, tbl.clone())
	}

	// Edges of walls to fix.
	n := cvar(ctestvar_dword_5d4594_2487248()).restored(t)
	stack := cmemmap(0x973F18, 16200, 22204-16200).restored(t)
	full := stack[22200-16200:]
	gridp := cvar(ctestvar_ptr_5D4594_2650668()).restored(t)
	rows := newCmem(t, 4*128)
	var cells []cmem
	for i := 0; i < 128; i++ {
		row := newCmem(t, 44*128)
		rows.setPtr(4*i, row)
		cells = append(cells, row)
	}
	gridp.setPtr(0, rows)
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		for i := range stack {
			stack[i] = 0
		}
		for _, row := range cells[:9] {
			for x := 0; x < 9; x++ {
				row.set32(44*x+4, uint32(r.IntN(3)))
				row.set32(44*x+24, uint32(r.IntN(3)))
			}
		}
		n.set32(0, []uint32{0, 0, 0, 498, 500}[r.IntN(5)])
		for k := 0; k < 20; k++ {
			x, y := int32(r.IntN(9)), int32(r.IntN(9))
			if r.IntN(10) == 0 {
				x = []int32{-1, 127, 128, 0x7FFFFFFF}[r.IntN(4)]
			}
			ctest_sub_51DD50(x, y, int32(r.IntN(4)), int32(r.IntN(3)))
		}
		res = append(res, n.u32(0), full.u32(0), stack[:12*40].clone())
	}
	require.Equal(t, "28245ba3b0e314f4636190a3d68057116724a4e6", hashResults(res...))
}

func TestScriptGetJournal(t *testing.T) {
	quests := cvar(ctestvar_dword_5d4594_1570272()).restored(t)
	buf := cmemmap(0x5D4594, 1570140, 132).restored(t)
	prefix := cmemmap(0x5D4594, 1570008, 132).restored(t)
	sep := cmemmap(0x587000, 217952, 2).restored(t)
	for i := range prefix {
		prefix[i] = 0
	}
	copy(prefix, "Map01")
	sep.set8(0, ':')
	sep.set8(1, 0)
	var qs testMems
	for i, name := range []string{"Map01:Quest", "map02:a", "MAP01:abc", "x:y"} {
		q := newCmem(t, 148)
		copy(q, name)
		if i > 0 {
			qs[i-1].setPtr(140, q)
		} else {
			quests.setPtr(0, q)
		}
		qs = append(qs, q)
	}
	var res []any
	for _, s := range []string{"quest", "ABC", "map02:A", "x:y", "nope", "", "a:", "abcdefg"} {
		for i := range buf {
			buf[i] = 0xEE
		}
		res = append(res, qs.ref(uint32(uintptr(ctest_nox_xxx_scriptGetJournal_5005E0(newCstr(t, s).ptr(0))))), buf.clone())
	}
	require.Equal(t, "94cefa7496de01ced53f6096a47bb7e8af54143f", hashResults(res...))
}

func TestClipSpan(t *testing.T) {
	curd := cvar(ctestvar_nox_draw_curDrawData_3799572()).restored(t)
	flag := cvar(ctestvar_dword_5d4594_3799452()).restored(t)
	out := cmemmap(0x973F18, 12, 44).restored(t)
	d := newCmem(t, 1056)
	curd.setPtr(0, d)
	d.set32(4, 10)
	d.set32(12, 100)
	var res []any
	for _, a := range []int32{-5, 0, 9, 10, 11, 50, 99, 100, 101, 200} {
		for _, b := range []int32{-5, 0, 9, 10, 11, 50, 99, 100, 101, 200} {
			flag.set32(0, 0)
			out.set32(0, 0xEE)
			out.set32(40, 0xEE)
			res = append(res, ctest_sub_47D380(a, b), flag.u32(0), out.u32(0), out.u32(40))
		}
	}
	require.Equal(t, "ad7e50fe8f53d7ac96aa5906e1f1f3e279fe3e8c", hashResults(res...))
}

func TestSub4D10F0(t *testing.T) {
	cnt := cvar(ctestvar_dword_5d4594_1548476()).restored(t)
	now := cvar(ctestvar_dword_5d4594_1548480()).restored(t)
	tbl := cmemmap(0x5D4594, 1525132, 32*5).restored(t)
	sel := cmemmap(0x587000, 191880, 4).restored(t)
	var res []any
	// (A count above 0x7FFFFFFF is a positive one for the check, and a negative one after it.)
	for _, c := range []uint32{0, 3, 5, 0x80000000} {
		for _, s := range []string{"one", "TWO", "three", "four"} {
			for i := range tbl {
				tbl[i] = 0
			}
			for i, name := range []string{"one", "two", "Three", "four", "five"} {
				tbl.set32(32*i, uint32(i%2))
				copy(tbl[32*i+4:], name)
				tbl.set32(32*i+24, uint32(i))
				tbl.set32(32*i+28, 0xEE)
			}
			cnt.set32(0, c)
			now.set32(0, 1000)
			sel.set32(0, 0xEE)
			ctest_sub_4D10F0(newCstr(t, s).ptr(0))
			res = append(res, now.u32(0), sel.u32(0), tbl.clone())
		}
	}
	ctest_sub_4D10F0(nil)
	require.Equal(t, "9b37c12e469ecdfa2aab3b5969dc67d830b2c712", hashResults(res...))
}
