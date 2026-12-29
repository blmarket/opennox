package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/stretchr/testify/require"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the draws of the points of the ranks, of the free teams, of the
// settings of the advanced servers, and of the draws of the edges of the tiles. The expected
// values are those of the original C code.

// testPrinter219 records the prints of the console (of their colors).
type testPrinter219 struct{ calls *[]any }

func (p testPrinter219) Print(cl console.Color, str string) {
	*p.calls = append(*p.calls, "print", int(cl), str)
}

func (p testPrinter219) Printf(cl console.Color, format string, args ...any) {
	*p.calls = append(*p.calls, "printf", int(cl), format, args)
}

func TestRankPointFreeTeamEdges(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender201{calls: &calls, bag: &noxrender.RenderSprites{}}
	rc := &testClient201{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	setGameFlags(t, 0)
	// The teams (of 80 bytes), their count, and the printer of the teams (not exported), of the
	// prints of the creates of the teams; the hooks of the creates.
	teams := make([]cmem, len(s.Teams.Arr))
	saved := make([][]byte, len(teams))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
		saved[i] = teams[i].clone()
	}
	oldCnt := s.Teams.ActiveCnt
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, saved[i])
		}
		s.Teams.ActiveCnt = oldCnt
	})
	prf := reflect.ValueOf(&s.Teams).Elem().FieldByName("pr")
	prPtr := (*console.Printer)(unsafe.Pointer(prf.UnsafeAddr()))
	oldPr := *prPtr
	*prPtr = testPrinter219{calls: &calls}
	t.Cleanup(func() { *prPtr = oldPr })
	s.Teams.OnCreateOrRemove(func() { calls = append(calls, "hook") })
	// The windows of the headings of the ranks (at 1090060, of 12 here) and the index of the
	// current one (at 1088996), the row of the point (at 145672 of 0x587000), and the yellow color.
	rankWins := cmemmap(0x5D4594, 1090060, 48).restored(t)
	rankIdx := cmemmap(0x5D4594, 1088996, 4).restored(t)
	row := cvar(ctestvar_dword_587000_145672()).restored(t)
	yellow := cvar(ctestvar_nox_color_yellow_2589772()).restored(t)
	// The window of the advanced servers (at 1316708), the settings (the bytes at 1045452 and the
	// word at 1045456 of the flags of the objects, and the flags of the spells at 1045488), the
	// table of the functions of the settings (at 180016 of 0x587000, of 6 entries here) and its
	// index (at 1316704); the settings of the servers (of 52 bytes) to set.
	advWin := cvar(ctestvar_dword_5d4594_1316708()).restored(t)
	settings := cmemmap(0x5D4594, 1045440, 80).restored(t)
	table := cmemmap(0x587000, 180016, 24).restored(t)
	tableIdx := cvar(ctestvar_dword_5d4594_1316704()).restored(t)
	arg := newCmem(t, 52)
	// The function of the draws of the edges, and the edges (of 8, of 24 bytes: of the actions of
	// the functions of the tests at 0, their nexts at 16 and their other nexts at 20).
	edgeFn := cvar(ctestvar_func_587000_154944()).restored(t)
	edges := newCmem(t, 8*24)
	mems := testMems{edges}
	cbs := []uint32{uint32(uintptr(ctest219Cb(0))), uint32(uintptr(ctest219Cb(1)))}
	ctest219Log()
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		tg.reset()
		calls = calls[:0]
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		var ret any
		switch rnd.IntN(4) {
		case 0:
			// The windows of the headings (of their offsets at 16 and 20, of parents or not, and of
			// their data at 32 of their heights at 2, signed), the index, the row (unsigned) and
			// the color.
			coord := func() uint32 {
				return []uint32{0, 1, 0xFFFFFFFF, 0x7FFFFFFF, 0x80000000, uint32(rnd.IntN(2000)) - 1000, rnd.Uint32()}[rnd.IntN(7)]
			}
			setOff := func(p uint32) {
				w := cmemAt(tg.win(p).C(), 404)
				w.set32(16, coord())
				w.set32(20, coord())
			}
			p0 := tg.add(nil, 1, 0)
			setOff(p0)
			p1 := tg.add(tg.win(p0), 2, 0)
			setOff(p1)
			parents := []uint32{0, 0, p0, p1}
			for i := 0; i < 12; i++ {
				w := tg.add(tg.win(parents[rnd.IntN(len(parents))]), uint(10+i), 0)
				setOff(w)
				wd := newCmem(t, 4)
				wd.set16(0, uint16(rnd.Uint32()))
				wd.set16(2, []uint16{0, 1, 2, 3, 0xFFFF, 0xFFFD, 0x7FFF, 0x8000, 0x8001, uint16(rnd.IntN(64)), uint16(rnd.Uint32())}[rnd.IntN(11)])
				cmemAt(tg.win(w).C(), 404).setPtr(32, wd)
				rankWins.set32(4*i, w)
			}
			rankIdx.set32(0, uint32(rnd.IntN(12)))
			row.set32(0, []uint32{0, 1, 2, 4, 0xFFFFFFFF, 0x80000000, uint32(rnd.IntN(16)), rnd.Uint32()}[rnd.IntN(8)])
			yellow.set32(0, rnd.Uint32())
			ctest_sub_46FAE0()
		case 1:
			// The teams (of the first one too: of their activities at 64 and their words at 60, of
			// none, all of words or not, of their indexes at 58 and no objects at 72), their count (of the actives, of more, of the max) and the
			// flags of the game (of the coop teams or not).
			mode := rnd.IntN(4)
			active := 0
			for i, m := range teams {
				for j := range m {
					b := uint8(rnd.Uint32())
					if j >= 72 && j < 76 {
						m[j] = 0
						continue
					}
					m[j] = b
				}
				m.set32(72, 0)
				m[58] = uint8(i)
				m.set32(64, []uint32{0, 1, 1, 0x100, rnd.Uint32()}[rnd.IntN(5)])
				if mode == 0 || (mode == 1 && rnd.IntN(2) == 0) {
					m.set32(64, 0)
				}
				m.set32(60, []uint32{0, 1, 0x80000000, rnd.Uint32()}[rnd.IntN(4)])
				if mode == 2 && m.u32(60) == 0 {
					m.set32(60, 1<<rnd.IntN(32))
				}
				if i > 0 && m.u32(64) != 0 {
					active++
				}
			}
			cnt := active + []int{0, 0, 1, 16 - active, rnd.IntN(17 - active)}[rnd.IntN(5)]
			if active == 16 {
				cnt = 16 + rnd.IntN(2)
			}
			s.Teams.ActiveCnt = cnt
			noxflags.UnsetGame(noxflags.GetGame())
			noxflags.SetGame([]noxflags.GameFlag{0, noxflags.GameModeCoopTeam, noxflags.GameModeCoopTeam | 1}[rnd.IntN(3)])
			v := ctest_sub_418A10()
			ind := -1
			for i := range s.Teams.Arr {
				if v == unsafe.Pointer(&s.Teams.Arr[i]) {
					ind = i
				}
			}
			if v != nil && ind < 0 {
				ind = -2
			}
			var tms []any
			for _, m := range teams {
				tms = append(tms, m.clone())
			}
			ret = []any{ind, tms, s.Teams.ActiveCnt}
		case 2:
			// The window (of none or not), the settings, the settings before, and the table of the
			// functions (of none, or of the tests, of their results) and its index.
			advWin.set32(0, []uint32{0, 0, 1, 0x80000000, rnd.Uint32()}[rnd.IntN(5)])
			for i := range arg {
				arg[i] = uint8(rnd.Uint32())
			}
			for i := range settings {
				settings[i] = uint8(rnd.Uint32())
			}
			ctest187Reset()
			for i := 0; i < 6; i++ {
				if rnd.IntN(3) == 0 {
					table.set32(4*i, 0)
				} else {
					table.set32(4*i, uint32(uintptr(ctest187Cb(i))))
				}
				ctest187SetRet(i, []int32{0, 1, -1, int32(rnd.Uint32())}[rnd.IntN(4)])
			}
			tableIdx.set32(0, uint32(rnd.IntN(6)))
			v := ctest_sub_4BDF70(arg.ptr(0))
			ret = []any{v, ctest187Log(), settings.clone(), arg.clone()}
		default:
			// The edges (of their actions, of their nexts and other nexts of the later ones or of
			// none), the first one (of none or not), the arg and the function (of the tests).
			n := 1 + rnd.IntN(8)
			later := func(k int) uint32 {
				if k+1 >= n || rnd.IntN(4) == 0 {
					return 0
				}
				return uint32(edges.addr(24 * (k + 1 + rnd.IntN(n-k-1))))
			}
			for k := 0; k < 8; k++ {
				for off := 0; off < 24; off += 4 {
					edges.set32(24*k+off, rnd.Uint32()&0xFFFF)
				}
				edges.set32(24*k, []uint32{0, 0, 1, 2, 3}[rnd.IntN(5)])
				edges.set32(24*k+16, later(k))
				edges.set32(24*k+20, later(k))
			}
			var first int32
			if rnd.IntN(8) != 0 {
				first = edges.addr(24 * rnd.IntN(n))
			}
			edgeFn.set32(0, cbs[rnd.IntN(2)])
			a1 := []int32{0, 1, -1, int32(rnd.Uint32())}[rnd.IntN(4)]
			ctest_nox_xxx_tileCallDrawEdges_481BF0(a1, first)
			log, cnt := ctest219Log()
			var lg []any
			for _, e := range log {
				lg = append(lg, e[0], e[1], mems.ref(e[2]))
			}
			ret = []any{cnt, lg, mems.words(), edgeFn.u32(0) == cbs[0], edgeFn.u32(0) == cbs[1]}
		}
		res = append(res, ret, append([]any(nil), calls...), r.data.Color2())
	}
	require.Equal(t, "e0f183a811016a501db15f95c141cc9125989fae", hashResults(res...))
}
