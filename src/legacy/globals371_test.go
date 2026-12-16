package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
	"testing"
)

func setup371(t *testing.T) (*server.Server, cmem, cmem, cmem, cmem, cmem) {
	s, _, _ := setup367(t)
	cmemmap(0x5D4594, 2487828, 52).restored(t)
	t.Cleanup(restore371())
	newTestNet(t).reset(t, newTestRand(17))
	require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "Polyp"}))
	p, d, _ := mana370(t, s, 4, 500)
	q, out, _ := mana370(t, s, 2, 520)
	q.set16(4, uint16(s.Types.PolypID()))
	p[52], q[52] = 1, 2
	q.set32(716, quakeAddr369())
	sp := newCmem(t, 160)
	sp.set32(4, 24)
	sp.set32(8, 1)
	sp.setf32(28, 500)
	sp.setf32(32, 500)
	return s, sp, p, d, q, out
}
func TestSpells371Glyph(t *testing.T) {
	s, sp, p, _, q, out := setup371(t)
	require.Equal(t, 0, stop371(sp.addr(0)))
	require.Equal(t, 1, bolt371(sp.addr(0)))
	sp.set32(20, 1)
	sp.setPtr(12, p)
	require.Equal(t, 1, bolt371(sp.addr(0)))
	s.Map.AddObjectToIndex((*server.Object)(q.ptr(0)))
	q.set32(12, 0x8000)
	require.Equal(t, 1, bolt371(sp.addr(0)))
	require.Zero(t, out.u32(0))
	q.set32(12, 0)
	require.Equal(t, 1, bolt371(sp.addr(0)))
	require.Equal(t, uint32(1), out.u32(0))
	require.Equal(t, uint32(p.addr(0)), out.u32(4))
	require.Equal(t, uint32(25), out.u32(12))
	require.Equal(t, uint32(17), out.u32(16))
	sp.setPtr(16, p)
	require.Equal(t, 0, stop371(sp.addr(0)))
}
func TestSpells371Bolt(t *testing.T) {
	s, sp, p, d, q, out := setup371(t)
	dir := cmemmap(0x587000, 202504, 4*9*16).restored(t)
	for i := 0; i < len(dir); i += 4 {
		dir.set32(i, 1)
	}
	old := Nox_xxx_playerSetState_4FA020
	defer func() { Nox_xxx_playerSetState_4FA020 = old }()
	states, stops := 0, 0
	Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool {
		require.Equal(t, server.PlayerState(10), st)
		states++
		return true
	}
	s.NetSendPacketXxx = func(_ int, b []byte, _, _, _ int) int { stops++; return 1 }
	tick := func(n int) { t.Helper(); require.Equal(t, n, bolt371(sp.addr(0))) }
	sp.setPtr(16, p)
	p.set32(340, 1<<8)
	tick(1)
	p.set32(340, 0)
	p.set32(8, 2)
	sp.setf32(28, 510)
	tick(1)
	p.set32(8, 4)
	p.setPtr(556, newCmem(t, 32))
	p.set32(536, 100)
	tick(1)
	p.set32(536, 0)
	sp.setPtr(36, q)
	sp.setPtr(48, q)
	q.set32(16, 0x20)
	tick(0)
	require.Zero(t, sp.u32(36))
	require.Zero(t, sp.u32(48))
	require.Equal(t, 1, stops)
	q.set32(16, 0x8000)
	d.setPtr(288, q)
	d.set16(4, 3)
	sp.setPtr(36, p)
	tick(0)
	require.Equal(t, uint32(q.addr(0)), sp.u32(36))
	require.Equal(t, uint32(101), sp.u32(68))
	require.Equal(t, uint32(2), out.u32(12))
	require.Equal(t, float32(.75), ldF32(sp.ptr(0), 72))
	require.Equal(t, 2, stops)
	q.set32(16, uint32(object.FlagActive))
	d.set32(288, 0)
	s.Map.AddObjectToIndex((*server.Object)(q.ptr(0)))
	tick(0)
	require.Equal(t, uint32(115), sp.u32(68))
	require.Equal(t, uint32(3), out.u32(12))
	clear(dir)
	tick(0)
	require.Zero(t, sp.u32(48))
	for i := 0; i < len(dir); i += 4 {
		dir.set32(i, 1)
	}
	sp.set32(48, 0)
	tick(1)
	require.Equal(t, 6, states)
	require.Zero(t, d.u16(4))
	require.Equal(t, uint32(3), out.u32(0))
}
