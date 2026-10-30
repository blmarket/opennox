package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// testFlag3592 is the flag 3592 of the test servers.
var testFlag3592 bool

func (s *testServer) GetFlag3592() bool { return testFlag3592 }

// Unit tests of C functions of the settings of the games to the clients, and the winners of the
// teams. The expected values are those of the original C code.

func TestSettingsWinners(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	t.Cleanup(func() { testFlag3592 = false })
	var ticks uint64
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })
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
	// The settings (of 58 bytes, at 371380), the tables of the modes (at 4704), of their limits
	// (at 3488) and minutes (at 3500), the limit of the players (at 3464), the name of the server
	// (at 1324), the sub flags, the limit of the time (at 4660) and its timeout (at 3468).
	gamedata := cmemmap(0x5D4594, 371380, 58).restored(t)
	modes := cmemmap(0x587000, 4704, 4*6).restored(t)
	limits := cmemmap(0x5D4594, 3488, 2*6).restored(t)
	mins := cmemmap(0x5D4594, 3500, 6).restored(t)
	plrs := cmemmap(0x5D4594, 3464, 4).restored(t)
	name := cmemmap(0x5D4594, 1324, 32).restored(t)
	sub := cvar(ctestvar_dword_5d4594_3484()).restored(t)
	limit := cmemmap(0x587000, 4660, 4).restored(t)
	timeout := cmemmap(0x5D4594, 3468, 8).restored(t)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x10, 0x40, 0x1000, 0x400, r.Uint32()}[r.IntN(6)]))
		var ret any
		switch r.IntN(2) {
		case 0:
			ticks = []uint64{0, 1000, r.Uint64()}[r.IntN(3)]
			testFlag3592 = r.IntN(2) == 0
			for i := range gamedata {
				gamedata[i] = uint8(r.Uint32())
			}
			gamedata.set16(52, uint16([]uint32{0x10, 0x20, 0x40, 0x400, 0x1000, r.Uint32()}[r.IntN(6)]))
			for i := 0; i < 6; i++ {
				modes.set32(4*i, []uint32{0x10, 0x20, 0x40, 0x400, 0x1000, r.Uint32() & 0x17F0}[r.IntN(6)])
			}
			for i := range limits {
				limits[i] = uint8(r.Uint32())
			}
			for i := range mins {
				mins[i] = []uint8{0, 0, 1, uint8(r.Uint32())}[r.IntN(4)]
			}
			plrs.set32(0, r.Uint32())
			sub.set32(0, r.Uint32())
			limit.set32(0, []uint32{0, 0, 1, r.Uint32()}[r.IntN(4)])
			timeout.set32(0, r.Uint32())
			timeout.set32(4, r.Uint32())
			// The name (of a zero after it, of up to 20 bytes: past the 16 of its field, the
			// settings after it overwrite it).
			for i := range name {
				name[i] = 0
			}
			for i, n := 0, []int{0, 1, 5, 15, 16, 17, 20}[r.IntN(7)]; i < n; i++ {
				name[i] = uint8('a' + r.IntN(26))
			}
			// (Of the class of the messages full, or not: of the sends failed.)
			if r.IntN(5) == 0 {
				for c := alloc.AsClass(unsafe.Pointer(uintptr(net.cls.u32(0)))); c.NewObject() != nil; {
				}
			}
			ret = ctest_nox_xxx_netGameSettings_4DEF00()
		default:
			// The teams (of their scores at 52 (of the signed compares), their ids at 57), active or
			// not.
			// (Of negative scores only, or not: of none above the start of -1.)
			neg := r.IntN(3) == 0
			negs := [][]uint32{{0xFFFFFFFF, 0xFFFFFFFE, 0x80000000}, {0xFFFFFFFE, 0x80000000}}[r.IntN(2)]
			for i, m := range teams {
				m.set32(52, []uint32{0, 0, 1, 2, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, r.Uint32()}[r.IntN(8)])
				if neg {
					m.set32(52, negs[r.IntN(len(negs))])
				}
				m[57] = uint8(r.IntN(4))
				m[58] = uint8(i)
				m.set32(64, []uint32{0, 1, 1}[r.IntN(3)])
				m.set32(72, 0)
			}
			// (Of a single winner of the flag 64 of the flagballs: the report of the winner reads the
			// team, and crashes of none.)
			if noxflags.HasGame(0x40) {
				for _, m := range teams {
					m.set32(52, uint32(r.IntN(100)))
				}
				w := teams[1+r.IntN(len(teams)-1)]
				w.set32(52, 1000)
				w.set32(64, 1)
			}
			ret = []any{ctest_sub_5099B0(), uint32(noxflags.GetGame())}
		}
		// The messages (of the bytes of the settings past the name of the server (at 1 of the
		// second, of 49 bytes) up to 17 unset by the C code: of none).
		sent := net.sent()
		for i := 0; i+2 < len(sent); i += 9 {
			if b, ok := sent[i+2].([]byte); ok && len(b) == 49 && b[0] == 0xB0 {
				for k := 1; k < 17; k++ {
					if b[k] == 0 {
						for j := k; j < 17; j++ {
							b[j] = 0
						}
						break
					}
				}
			}
		}
		res = append(res, ret, sent)
	}
	require.Equal(t, "edf4ae0c5dec9861f9d2d2856029f0dd206d5c14", hashResults(res...))
}
