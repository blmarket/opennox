package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions that place, show and focus windows (and start the chat), of a GUI
// with no renderer. The expected values are those of the original C code.

func TestWindowsPlaceChat(t *testing.T) {
	tg := newTestGUI(t)
	tg.asClient(t)
	setGameFlags(t, 0)
	g := func(p unsafe.Pointer, n int) cmem { return cvar(p, n).restored(t) }
	cnt := g(ctestvar_nox_wol_server_result_cnt_815088())
	world := g(ctestvar_nox_wol_wnd_world_814980())
	w1309812 := g(ctestvar_dword_5d4594_1309812())
	w1316972 := g(ctestvar_dword_5d4594_1316972())
	w1308088 := g(ctestvar_dword_5d4594_1308088())
	w1319060 := g(ctestvar_dword_5d4594_1319060())
	width := g(ctestvar_nox_win_width())
	height := g(ctestvar_nox_win_height())
	dialog := g(ctestvar_nox_gui_itemAmount_dialog_1319228())
	offX := g(ctestvar_dword_587000_183456())
	offY := g(ctestvar_dword_587000_183460())
	chat := g(ctestvar_dword_5d4594_1064868())
	buf := g(ctestvar_dword_5d4594_1064864())
	chatWin := g(ctestvar_dword_5d4594_1064856())
	chatFocus := g(ctestvar_dword_5d4594_1064860())
	chatArg := cmemmap(0x5D4594, 1064872, 4).restored(t)
	var res []any
	for seed := uint64(0); seed < 600; seed++ {
		r := newTestRand(seed)
		tg.reset()
		for i := 0; i < 1+r.IntN(3); i++ {
			var fnc gui.WindowFunc
			if r.IntN(2) == 0 {
				fnc = focusable
			}
			h := 1 + r.IntN(300)
			if r.IntN(4) == 0 {
				h = -h
			}
			w := tg.g.NewWindowRaw(nil, gui.StatusFlags([]uint32{0, 0x10, 0x8}[r.IntN(3)]), r.IntN(100), r.IntN(100), 1+r.IntN(300), h, fnc)
			tg.wins = append(tg.wins, w)
		}
		if r.IntN(2) == 0 {
			tg.wins[r.IntN(len(tg.wins))].StackPush()
		}
		if r.IntN(2) == 0 {
			tg.g.Focus(tg.wins[r.IntN(len(tg.wins))])
		}
		win := func() uint32 {
			if k := r.IntN(len(tg.wins) + 1); k < len(tg.wins) {
				return uint32(uintptr(tg.wins[k].C()))
			}
			return 0
		}
		width.set32(0, uint32(100+r.IntN(700)))
		height.set32(0, uint32(100+r.IntN(500)))
		var ret any
		switch r.IntN(6) {
		case 0:
			cnt.set32(0, uint32(r.IntN(4)))
			world.set32(0, tg.addTree(r, 10070, 10071, 10072, 10073)*uint32(r.IntN(4)/3^1))
			ctest_sub_4375C0(int32(r.IntN(2)))
		case 1:
			w1309812.set32(0, win())
			w1316972.set32(0, win())
			ret = []any{ctest_sub_4AD820(), tg.ref(w1309812.u32(0)), tg.ref(w1316972.u32(0))}
		case 2:
			// (Not none: it reads its size.)
			w1308088.set32(0, uint32(uintptr(tg.wins[r.IntN(len(tg.wins))].C())))
			ret = ctest_sub_4A7580(int32(r.IntN(300)-50), int32(r.IntN(300)-50))
		case 3:
			w1319060.set32(0, win())
			ret = ctest_sub_4BFBF0()
		case 4:
			dialog.set32(0, win())
			offX.set32(0, uint32(r.IntN(50)))
			offY.set32(0, uint32(r.IntN(50)))
			// (At the edges of the screen, for some.)
			var w, h int32
			if d := tg.win(dialog.u32(0)); d != nil {
				w, h = int32(d.SizeVal.X), int32(d.SizeVal.Y)
			}
			x := int32(offX.u32(0)) + []int32{0, -1, int32(width.u32(0)) - w, int32(width.u32(0)) - w - 1, int32(r.IntN(900) - 50)}[r.IntN(5)]
			y := int32(offY.u32(0)) + []int32{0, -1, int32(height.u32(0)) - h, int32(height.u32(0)) - h - 1, int32(r.IntN(700) - 50)}[r.IntN(5)]
			ret = ctest_sub_4C0560(x, y)
		default:
			noxflags.UnsetGame(noxflags.GetGame())
			noxflags.SetGame([]noxflags.GameFlag{0, 2048, 4096}[r.IntN(3)])
			chat.set32(0, uint32(r.IntN(3)/2))
			b := newCmem(t, 1056)
			for i := range b {
				b[i] = 0xEE
			}
			buf.setPtr(0, b)
			chatWin.set32(0, win())
			chatFocus.set32(0, win())
			chatArg.set32(0, 0xEE)
			ctest_nox_client_chatStart_46A430(int32(r.IntN(100)))
			ret = []any{chat.u32(0), chatArg.u32(0), b.u16(0), b.u16(1052)}
		}
		res = append(res, ret, tg.state(), tg.words())
	}
	require.Equal(t, "590c20eaf064bc8a515348c91083ca4163431b10", hashResults(res...))
}
