package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions that check the teams of objects, delete the expired objects, clear
// lists, copy names (of the server), and set the statuses of chests. The expected values are those of the original C code.

func TestTeamsExpiresActions(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Chest")
	teams := make([]cmem, len(s.Teams.Arr))
	for i := range teams {
		teams[i] = cmemAt(unsafe.Pointer(&s.Teams.Arr[i]), 80)
	}
	saved := make([][]byte, len(teams))
	for i, m := range teams {
		saved[i] = m.clone()
	}
	t.Cleanup(func() {
		for i, m := range teams {
			copy(m, saved[i])
		}
	})
	vals := []cmem{
		cmemmap(0x5D4594, 534756, 64).restored(t), cmemmap(0x5D4594, 806060, 32).restored(t),
		cmemmap(0x5D4594, 599460, 16).restored(t), cmemmap(0x5D4594, 1548492, 16).restored(t),
		cmemmap(0x5D4594, 1197340, 12).restored(t),
		// (The settings of the game, of 58 bytes, and their index.)
		cmemmap(0x5D4594, 371380, 58*4).restored(t), cmemmap(0x5D4594, 371688, 4).restored(t),
	}
	words := []string{"", "a", "server", "127.0.0.1:18590", "a name of 31 characters, ......", "an address of 23 chars!", "an address of 24 chars!!"}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		s.SetTickRate(uint32([]int{1, 30, 60}[r.IntN(3)]))
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, 128, 129, r.Uint32()}[r.IntN(5)]))
		testDeleted = testDeleted[:0]
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		// (Of the flags of the lists, at 599472 and 1548504.)
		vals[2].set32(12, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
		vals[3].set32(12, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
		vals[6].set32(0, uint32(r.IntN(4)))
		// An object (of a team, at 48, or not), and its update data.
		o := newObject(t)
		o.set32(8, []uint32{0, 1, 2, r.Uint32()}[r.IntN(4)])
		o.set32(16, []uint32{0, 0x1000000, r.Uint32()}[r.IntN(3)])
		o.set32(20, []uint32{0, 2, 4, 8, 0x10, 0x1, r.Uint32()}[r.IntN(7)])
		o.set32(128, s.Frame()-uint32([]int{0, 1, 2, 3, 29, 30, 31, 59, 60, 61}[r.IntN(10)]))
		o.set32(136, s.Frame()+uint32([]int{-1, 0, 1}[r.IntN(3)]))
		if r.IntN(4) == 0 {
			o.set32(128, s.Frame()+uint32([]int{0, 1}[r.IntN(2)]))
		}
		o[52] = uint8(r.IntN(4))
		ud := newCmem(t, 8)
		o.setPtr(748, ud)
		// Teams (of ids at 57), active or not, of members (at 44, of the nexts at 0), of the
		// object or not.
		var members testMems
		for i, n := 0, r.IntN(4); i < n; i++ {
			m := newCmem(t, 8)
			members = append(members, m)
		}
		if r.IntN(2) == 0 {
			members = append(members, cmemAt(o.ptr(48), 8))
		}
		for i, m := range teams {
			m[57] = uint8(r.IntN(4))
			m[58] = uint8(i)
			m.set32(64, []uint32{0, 1}[r.IntN(2)])
			m.set32(44, 0)
			if len(members) > 0 && r.IntN(2) == 0 {
				m.setPtr(44, members[0])
			}
		}
		for i, m := range members {
			m.set32(0, 0)
			if i+1 < len(members) {
				m.setPtr(0, members[i+1])
			}
		}
		// (Of no random words of the addresses of the blocks, by chance: of their refs.)
		nonAddr(append(testMems{o, ud}, members...), o, 20, 128, 136)
		var ret any
		switch r.IntN(12) {
		case 0:
			ret = ctest_sub_4F7CE0((*server.Object)(intPtr(o.addr(0))), int32([]int{0, 1, 2, 3, 0x101, int(r.Uint32())}[r.IntN(6)]))
		case 1:
			var p unsafe.Pointer
			if r.IntN(4) != 0 {
				p = newCstr(t, words[r.IntN(len(words))]).ptr(0)
			}
			ctest_sub_41FA50(p)
		case 2:
			ctest_nox_xxx_updateOneSecondDie_53CB60(o.addr(0))
		case 3:
			ctest_nox_xxx_updateSelfDestruct_53CC90(o.addr(0))
		case 4:
			ctest_nox_xxx_updateExpire_53DB00(o.addr(0))
		case 5:
			vals[5][58*int(vals[6].u32(0))+53] = []uint8{0, 0x7F, 0x80, 0xFF}[r.IntN(4)]
			ret = ctest_sub_40A740()
		case 6:
			ctest_sub_4259C0()
		case 7:
			ctest_sub_4D11A0()
		case 8:
			var p cmem
			if r.IntN(4) != 0 {
				p = newCstr(t, words[r.IntN(len(words))])
			}
			if p == nil {
				ret = ctest_nox_xxx_copyServerIPAndPort_431790(nil) == nil
			} else {
				ret = ctest_nox_xxx_copyServerIPAndPort_431790(p.ptr(0)) == p.ptr(0)
			}
		case 9, 10:
			// (Of the classes that the Go code of the statuses marks without the server, of the
			// objects of the tests.)
			o.set32(8, o.u32(8)|[]uint32{4, 0x400000, 0x20000000}[r.IntN(3)])
			if r.IntN(2) == 0 {
				ret = ctest_nox_xxx_initChest_4F0400(o.addr(0)) == o.ptr(0)
			} else {
				ret = ctest_nox_xxx_breakInit_4F0570(o.addr(0)) == o.ptr(0)
			}
		default:
			// (A list of items, at 1197340, or of none.)
			head := vals[4]
			head.setPtr(0, head)
			head.setPtr(4, head)
			head.setPtr(8, head)
			if r.IntN(2) == 0 {
				it := newCmem(t, 12)
				it.setPtr(0, head)
				it.setPtr(4, head)
				it.setPtr(8, head)
				head.setPtr(0, it)
				head.setPtr(4, it)
			}
			ret = ctest_sub_48D7B0() == nil
			copy(head, make([]byte, 12))
		}
		var deleted []any
		for _, p := range testDeleted {
			deleted = append(deleted, p == uintptr(o.ptr(0)))
		}
		// (The object, its data and the members, and the lists, by their references.)
		all := append(testMems{o, ud}, members...)
		res = append(res, ret, deleted, startWords(all), startWords(testMems{vals[2], vals[3]}))
		for _, m := range []cmem{vals[0], vals[1], vals[5], vals[6]} {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "8b175aee4bc6dff1a5d48e07f1876e743116b04c", hashResults(res...))
}
