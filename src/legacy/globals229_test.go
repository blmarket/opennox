package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the teams of the objects (of the server) or of the drawables (of
// the client) of the net codes, and of the sends of the teams (and of the units of the players of
// them) to the players. The expected values are those of the original C code.

func TestTeamsByNetCodesSends(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	setGameFlags(t, noxflags.GameHost)
	t.Cleanup(func() {
		s.Objs.List = nil
		s.Objs.Pending = nil
	})
	t.Cleanup(s.Players.ResetAll)
	// The client (of the list 1 of its drawables).
	cl := &client.Client{}
	rc := &testClient{c: cl}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() {
		GetClient = oldClient
		cl.Objs.List1 = nil
	})
	drSize := int(unsafe.Sizeof(client.Drawable{}))
	// The cache of the net codes.
	cache := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	need := cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t)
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
	// The class of the messages (of more of them than the one of the net of the tests: the sends
	// do not fill it).
	msgs := alloc.NewClass("TestMessages", 416, 32)
	t.Cleanup(msgs.Free)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		net.reset(t, r)
		msgs.FreeAllObjects()
		net.cls.set32(0, uint32(uintptr(msgs.UPtr())))
		s.Objs.List, s.Objs.Pending = nil, nil
		cl.Objs.List1 = nil
		s.Players.ResetAll()
		need.set32(0, 1)
		for i := range cache {
			cache[i] = 0
		}
		// The players (of their active flags at 2092 and indexes at 2064), of units (at 2056) or
		// not: of their classes at 8 (of players of 4, or not), their flags at 16 (of 0x20), their
		// net codes at 36, their types at 4 and their teams at 48 (of the ids at 52), and their
		// player infos (at 276 of their data at 748).
		var units testMems
		for i, n := 0, r.IntN(4); i < n; i++ {
			pi := cmemAt(s.Players.NewRaw(100+i).C(), 4800)
			pi.set8(2092, []uint8{0, 1, 1, 1}[r.IntN(4)])
			pi.set8(2064, uint8(i))
			pi.set32(2056, 0)
			if r.IntN(5) == 0 {
				continue
			}
			u := newObject(t)
			u.set16(4, uint16(r.Uint32()))
			u.set32(8, []uint32{4, 4, 4, 0x804, 0, 0x800}[r.IntN(6)])
			u.set32(16, []uint32{0, 0, 0x20, 0x1000000, r.Uint32()}[r.IntN(5)])
			u.set32(36, uint32(r.IntN(6))|[]uint32{0, 0, 0, 0x10000, 0x80000000}[r.IntN(5)])
			u.set32(48, r.Uint32())
			u[52] = []uint8{0, 1, 2, 2, uint8(r.Uint32())}[r.IntN(5)]
			ud := newCmem(t, 600)
			ud.setPtr(276, pi)
			u.setPtr(748, ud)
			pi.setPtr(2056, u)
			units = append(units, u)
		}
		// The objects of the server (of their net codes at 36, types at 4 and flags at 16).
		var objs testMems
		for i, n := 0, r.IntN(4); i < n; i++ {
			o := newObject(t)
			o.set16(4, uint16(r.Uint32()))
			o.set32(16, []uint32{0, 0, 0x20, r.Uint32()}[r.IntN(4)])
			o.set32(36, uint32(r.IntN(6))|[]uint32{0, 0, 0, 0x10000, 0x80000000}[r.IntN(5)])
			objs = append(objs, o)
		}
		h, _ := linkList(objs, ctestObjectNext, -1)
		s.Objs.List = (*server.Object)(unsafe.Pointer(uintptr(h)))
		var ret any
		switch r.IntN(3) {
		case 0:
			// The flags of the game (of the host or not), and the drawables of the client (of their
			// net codes at 128 and their classes at 112, of the bits 0x20400000).
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 0, 1, 1, 0x10, 0x11, 0x200, 0x201, 0xFFFFFFFE, r.Uint32()}[r.IntN(10)]))
			var drs testMems
			var prev cmem
			for i, n := 0, r.IntN(4); i < n; i++ {
				d := newCmem(t, drSize)
				d.set32(128, uint32(r.IntN(6))|[]uint32{0, 0, 0, 0x10000, 0x80000000}[r.IntN(5)])
				d.set32(112, []uint32{0, 0, 0x20000000, 0x400000, 0x20400000, r.Uint32()}[r.IntN(6)])
				if prev == nil {
					cl.Objs.List1 = (*client.Drawable)(d.ptr(0))
				} else {
					prev.setPtr(368, d)
				}
				prev = d
				drs = append(drs, d)
			}
			// The net code (of the objects, the units, the drawables, or others).
			a1 := int32(r.IntN(6)) | []int32{0, 0, 0, 0x10000, -0x80000000, -1}[r.IntN(6)]
			all := append(append(append(testMems{}, objs...), units...), drs...)
			if len(all) > 0 && r.IntN(2) == 0 {
				m := all[r.IntN(len(all))]
				a1 = int32(m.u32(36))
				if r.IntN(2) == 0 {
					a1 = int32(m.u32(128))
				}
			}
			v := ctest_nox_xxx_objGetTeamByNetCode_418C80(a1)
			ret = []any{all.ref(uint32(uintptr(v))), v == nil}
			cl.Objs.List1 = nil
		default:
			// The flags of the game (of the flag 512), the teams (of their names, of their ids at
			// 57, indexes at 58, activities at 64 (a few, of the first one too), and of members at
			// 44, of the nexts at 0: of the teams of the units, and others), and the player.
			setGameFlags(t, noxflags.GameFlag([]uint32{1, 1, 0x201, 0x200, 0, r.Uint32()}[r.IntN(6)]))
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
				m[57] = []uint8{0, 1, 2, 2, uint8(r.Uint32())}[r.IntN(5)]
				m[58] = uint8(i)
				m.set32(64, 0)
				m.set32(44, 0)
				// (Not of random words: the team at 72 is a pointer of the Go code.)
				m.set32(72, 0)
			}
			for k, n := 0, r.IntN(5); k < n; k++ {
				teams[r.IntN(len(teams))].set32(64, []uint32{1, 1, 0x100, r.Uint32() | 1}[r.IntN(4)])
			}
			var members testMems
			for _, u := range units {
				if r.IntN(4) != 0 {
					members = append(members, cmemAt(u.ptr(48), 8))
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
			a1 := int32([]int{0, 1, 2, 3, 30, 31, 31, 0x80, 0x81, 0x9F, 255, r.IntN(32)}[r.IntN(12)])
			ctest_sub_4DF2E0(a1)
			ret = []any{net.sent(), net.seqs.clone()}
		}
		res = append(res, ret)
	}
	require.Equal(t, "f2d07cc98395445bc28266ddbbbf1403a5ca33d3", hashResults(res...))
}
