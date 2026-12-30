package legacy

import (
	"image"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the counts of the players of the teams, the checks of the drawables
// seen of the players (of their teams), and the shows of the window of the ball (as modal, of the
// sizes of the screen). The expected values are those of the original C code.

func TestTeamCountsSeenDrawablesBallWindow(t *testing.T) {
	s := newTestServer(t)
	setGameFlags(t, noxflags.GameHost)
	t.Cleanup(func() {
		s.Objs.List = nil
		s.Objs.Pending = nil
	})
	t.Cleanup(s.Players.ResetAll)
	// The client (of the list 1 of its drawables, and of the GUI of the test).
	tg := newTestGUI(t)
	cl := &client.Client{GUI: tg.g}
	rc := &testClient{c: cl}
	drSize := int(unsafe.Sizeof(client.Drawable{}))
	// The window of the files (of none, or of the test), the images (of none), the mode of the
	// video and its maximum size, of their calls.
	var (
		calls   []any
		winFile *gui.Window
		mode    image.Point
		maxSize image.Point
	)
	oldClient, oldFile, oldImg := GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg
	oldMode, oldMax := Nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode, VideoGetMaxSize
	GetClient = func() Client { return rc }
	Nox_new_window_from_file = func(name string, fnc gui.WindowFunc) *gui.Window {
		calls = append(calls, "file", name, fnc != nil)
		return winFile
	}
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		calls = append(calls, "load", name)
		return nil
	}
	Nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode = func(w, h, d *int) {
		calls = append(calls, "mode")
		*w, *h, *d = mode.X, mode.Y, 16
	}
	VideoGetMaxSize = func() image.Point {
		calls = append(calls, "max")
		return maxSize
	}
	t.Cleanup(func() {
		GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg = oldClient, oldFile, oldImg
		Nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode, VideoGetMaxSize = oldMode, oldMax
		cl.Objs.List1 = nil
	})
	// The cache of the net codes.
	cache := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	need := cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t)
	// The net code of the player, and its drawable (at 8 of 0x852978).
	code := cvar(ctestvar_nox_player_netCode_85319C()).restored(t)
	player := cmemmap(0x852978, 8, 4).restored(t)
	// The window of the ball (at 1045636), its flag as modal (at 1045640), the byte at 1045644, and
	// the image of the selected ones (at 1045648).
	ball := cvar(ctestvar_dword_5d4594_1045636()).restored(t)
	ballModal := cvar(ctestvar_dword_5d4594_1045640()).restored(t)
	ballByte := cmemmap(0x5D4594, 1045644, 4).restored(t)
	sel := cmemmap(0x5D4594, 1045648, 4).restored(t)
	// The teams (of 80 bytes).
	teams := make([]cmem, len(s.Teams.Arr))
	saved := make([][]byte, len(teams))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
		saved[i] = teams[i].clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, saved[i])
		}
	})
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.Objs.List, s.Objs.Pending = nil, nil
		cl.Objs.List1 = nil
		s.Players.ResetAll()
		tg.reset()
		tg.g.ValXXX = r.IntN(2)
		calls, winFile = nil, nil
		need.set32(0, 1)
		for i := range cache {
			cache[i] = 0
		}
		netCode := func() uint32 {
			return uint32(r.IntN(6)) | []uint32{0, 0, 0, 0x10000, 0x80000000}[r.IntN(5)]
		}
		teamID := func() uint8 {
			return []uint8{0, 1, 2, 2, 3, uint8(r.Uint32())}[r.IntN(6)]
		}
		// The flags of the game (of the host or not).
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, 1, 1, 0x10, 0x11, 0x200, 0x201, 0xFFFFFFFE, r.Uint32()}[r.IntN(10)]))
		// The objects of the server (of their flags at 16, their net codes at 36, and their teams at
		// 48, of the ids at 52).
		var objs testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			o := newObject(t)
			o.set32(16, []uint32{0, 0, 0, 0x20, r.Uint32() &^ 0x20, r.Uint32()}[r.IntN(6)])
			o.set32(36, netCode())
			o.set32(48, r.Uint32()&0xFFFF)
			o[52] = teamID()
			objs = append(objs, o)
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		// The players (of their active flags at 2092 and net codes at 2060), of units (at 2056) or
		// not: of the objects of the server, or others (of their net codes, flags and teams too).
		var units testMems
		for i, n := 0, r.IntN(5); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pi.set32(2060, netCode())
			if len(objs) > 0 && r.IntN(2) == 0 {
				pi.set32(2060, objs[r.IntN(len(objs))].u32(36))
			}
			pi.set32(2056, 0)
			switch r.IntN(4) {
			case 0:
				u := newObject(t)
				u.set32(16, []uint32{0, 0, 0x20, r.Uint32()}[r.IntN(4)])
				u.set32(36, pi.u32(2060))
				if r.IntN(3) == 0 {
					u.set32(36, netCode())
				}
				u.set32(48, r.Uint32()&0xFFFF)
				u[52] = teamID()
				pi.setPtr(2056, u)
				units = append(units, u)
			case 1:
				if len(objs) > 0 {
					pi.setPtr(2056, objs[r.IntN(len(objs))])
				}
			}
			pi.set8(2092, []uint8{0, 1, 1, 1}[r.IntN(4)])
		}
		// The drawables of the client (of their net codes at 128, their classes at 112 (of the bits
		// 0x20400000 and 4), their buffs at 124 (of the bit 21), and their teams at 24, of the ids at
		// 28), in the list 1 or not.
		var drs testMems
		var prev cmem
		for i, n := 0, r.IntN(5); i < n; i++ {
			d := newCmem(t, drSize)
			d.set32(128, netCode())
			d.set32(112, []uint32{0, 0, 4, 4, 0x20000000, 0x400004, 0x20400000, r.Uint32()}[r.IntN(8)])
			d.set32(124, []uint32{0, 0, 1 << 21, 1 << 21, ^uint32(1 << 21), r.Uint32()}[r.IntN(6)])
			d.set32(24, r.Uint32()&0xFFFF)
			d[28] = teamID()
			drs = append(drs, d)
			if r.IntN(5) == 0 {
				continue
			}
			if prev == nil {
				cl.Objs.List1 = (*client.Drawable)(d.ptr(0))
			} else {
				prev.setPtr(368, d)
			}
			prev = d
		}
		// The teams (of their names, of their ids at 57, indexes at 58, activities at 64 (a few, of
		// the first one too), and of members at 44, of the nexts at 0: of the teams of the objects,
		// the units and the drawables, and others).
		for i, m := range teams {
			for j := range m {
				b := uint8(r.Uint32())
				if j >= 72 && j < 76 {
					m[j] = 0
					continue
				}
				m[j] = b
			}
			n := r.IntN(22)
			for k := 0; k < 22; k++ {
				if k >= n {
					m.set16(2*k, 0)
				} else if m.u16(2*k) == 0 {
					m.set16(2*k, 'a')
				}
			}
			m[57] = teamID()
			m[58] = uint8(i)
			m.set32(64, 0)
			m.set32(44, 0)
			// (Not of random words: the team at 72 is a pointer of the Go code.)
			m.set32(72, 0)
		}
		for k, n := 0, r.IntN(6); k < n; k++ {
			teams[r.IntN(len(teams))].set32(64, []uint32{1, 1, 0x100, r.Uint32() | 1}[r.IntN(4)])
		}
		var members testMems
		for _, o := range objs {
			if r.IntN(4) != 0 {
				members = append(members, cmemAt(o.ptr(48), 8))
			}
		}
		for _, u := range units {
			if r.IntN(4) != 0 {
				members = append(members, cmemAt(u.ptr(48), 8))
			}
		}
		for _, d := range drs {
			if r.IntN(4) != 0 {
				members = append(members, cmemAt(d.ptr(24), 8))
			}
		}
		for i, n := 0, r.IntN(3); i < n; i++ {
			members = append(members, newCmem(t, 8))
		}
		for i := len(members) - 1; i > 0; i-- {
			j := r.IntN(i + 1)
			members[i], members[j] = members[j], members[i]
		}
		for i, m := range members {
			m.set32(0, 0)
			if i+1 < len(members) {
				m.setPtr(0, members[i+1])
			}
		}
		if len(members) > 0 {
			for _, m := range teams {
				if r.IntN(4) != 0 {
					m.setPtr(44, members[[]int{0, 0, r.IntN(len(members))}[r.IntN(3)]])
				}
			}
		}
		// The net code of the player (of the objects, the units, the drawables, or others).
		all := append(append(append(testMems{}, objs...), units...), drs...)
		code.set32(0, netCode())
		if len(all) > 0 && r.IntN(3) != 0 {
			m := all[r.IntN(len(all))]
			code.set32(0, m.u32(36))
			if r.IntN(2) == 0 {
				code.set32(0, m.u32(128))
			}
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			// The team (none, of the teams, or another one of an id at 57).
			var a1 int32
			switch r.IntN(4) {
			case 0:
			case 1:
				t2 := newCmem(t, 80)
				t2[57] = teamID()
				a1 = t2.addr(0)
			default:
				a1 = teams[r.IntN(len(teams))].addr(0)
			}
			ret = ctest_sub_418BC0((*server.Team)(intPtr(a1)))
		case 1:
			// The drawable (of the drawables, or another one of a net code and a class), and the
			// drawable of the player (none, the drawable, or another one of buffs).
			var dr cmem
			if len(drs) > 0 && r.IntN(4) != 0 {
				dr = drs[r.IntN(len(drs))]
			} else {
				dr = newCmem(t, drSize)
				dr.set32(128, netCode())
				dr.set32(112, []uint32{0, 4, r.Uint32()}[r.IntN(3)])
			}
			if r.IntN(3) == 0 {
				dr.set32(128, code.u32(0))
			}
			switch r.IntN(4) {
			case 0:
				player.set32(0, 0)
			case 1:
				player.setPtr(0, dr)
			default:
				p := newCmem(t, drSize)
				if len(drs) > 0 && r.IntN(2) == 0 {
					p = drs[r.IntN(len(drs))]
				}
				p.set32(124, []uint32{0, 1 << 21, ^uint32(1 << 21), 0xFFFFFFFF, r.Uint32()}[r.IntN(5)])
				player.setPtr(0, p)
			}
			ret = []any{ctest_sub_474B40((*nox_drawable)(dr.ptr(0))), append(testMems{dr}, drs...).ref(player.u32(0)) == player.u32(0)}
		default:
			// The windows (of children, of random sizes and offsets at 8 to 31; some destroyed), the
			// window of the ball (none, of the window of the file of none or of one of them, or one of
			// them), its flag as modal, the byte at 1045644, the image of the selected ones, the mode
			// of the video and its maximum size.
			coord := func() uint32 {
				return []uint32{0, 1, 2, 3, 10, 300, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, r.Uint32() & 0xFFFF, r.Uint32()}[r.IntN(11)]
			}
			n := 1 + r.IntN(3)
			for i := 0; i < n; i++ {
				tg.add(nil, uint(r.IntN(3)), []uint32{0, 0x10, 0x8, 0x18, 0x1}[r.IntN(5)])
			}
			for i, k := 0, r.IntN(3); i < k; i++ {
				tg.add(tg.wins[r.IntN(len(tg.wins))], uint(r.IntN(3)), []uint32{0, 0x10, 0x8}[r.IntN(3)])
			}
			for _, w := range tg.wins {
				m := cmemAt(w.C(), 32)
				for off := 8; off < 32; off += 4 {
					m.set32(off, coord())
				}
			}
			for k, n := 0, r.IntN(3); k < n; k++ {
				tg.wins[r.IntN(len(tg.wins))].StackPush()
			}
			if r.IntN(8) == 0 {
				tg.wins[r.IntN(len(tg.wins))].Destroy()
			}
			ball.set32(0, 0)
			if r.IntN(3) != 0 {
				ball.set32(0, uint32(uintptr(tg.wins[r.IntN(len(tg.wins))].C())))
			} else if r.IntN(4) != 0 {
				winFile = tg.wins[r.IntN(len(tg.wins))]
			}
			ballModal.set32(0, []uint32{0, 1, r.Uint32()}[r.IntN(3)])
			ballByte.set32(0, r.Uint32())
			sel.set32(0, r.Uint32()|1)
			size := func() int {
				return []int{0, 1, 91, 120, 640, 800, 1024, -1, -0x80000000, 0x7FFFFFFF, r.IntN(2000), int(int32(r.Uint32()))}[r.IntN(12)]
			}
			mode = image.Point{X: size(), Y: size()}
			maxSize = image.Point{X: size(), Y: size()}
			if r.IntN(3) == 0 {
				maxSize = mode
			}
			v := ctest_sub_455F60()
			var words []any
			for _, w := range tg.wins {
				words = append(words, cmemAt(w.C(), 32)[8:].clone())
			}
			ret = []any{v, calls, tg.ref(ball.u32(0)), ballModal.u32(0), ballByte.u32(0), sel.u32(0), words, tg.state()}
		}
		res = append(res, ret, append(testMems{cache}, all...).words()[:len(cache)/4], need.u32(0))
	}
	require.Equal(t, "4e4490e9695e61ad86d0567b707ffbb6c17794ea", hashResults(res...))
}
