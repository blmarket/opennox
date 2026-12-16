package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
	"testing"
)

func mana370(t *testing.T, s *server.Server, kind uint32, x float32) (cmem, cmem, cmem) {
	obj := s.NewObjectByTypeID("Wolf")
	p := cmemAt(obj.CObj(), 768)
	d, pl := newCmem(t, 2400), newCmem(t, 4800)
	p.setPtr(748, d)
	p.set32(8, kind)
	p.set32(16, uint32(object.FlagActive))
	p.setf32(56, x)
	p.setf32(60, 500)
	p.set32(172, 1)
	obj.NewPos = obj.Pos()
	d.setPtr(276, pl)
	d.set16(8, 100)
	if kind == 0x400000 {
		p.set32(12, 8)
	}
	return p, d, pl
}

func TestSpells370Transfer(t *testing.T) {
	s, _, _ := setup367(t)
	p, d, pl := mana370(t, s, 4, 500)
	q, qd, _ := mana370(t, s, 4, 510)
	stone, sd, _ := mana370(t, s, 0x400000, 520)
	mob, md, _ := mana370(t, s, 2, 530)
	give := func(src cmem, amount, ok int, want uint16) {
		t.Helper()
		require.Equal(t, ok, transfer370(p.addr(0), src.addr(0), amount))
		require.Equal(t, want, d.u16(4))
	}
	d.set16(4, 100)
	give(q, 10, 0, 100)
	d.set16(4, 0)
	qd.set16(4, 13)
	give(q, 5, 1, 5)
	require.Equal(t, uint16(8), qd.u16(4))
	give(q, 20, 1, 13)
	require.Zero(t, qd.u16(4))
	give(q, 2, 0, 13)
	sd.set32(0, 15)
	stone[52] = 3
	give(stone, 4, 0, 13)
	p[52] = 3
	give(stone, 5, 1, 18)
	require.Equal(t, uint32(10), sd.u32(0))
	give(stone, 12, 1, 28)
	require.Zero(t, sd.u32(0))
	give(stone, 12, 0, 28)
	md.set32(1440, 32)
	give(mob, 50, 1, 29)
	setGameFlags(t, 4096)
	s.Players.Mult.Warrior.Mana = 0.5
	s.Players.Mult.Wizard.Mana = 2
	s.Players.Mult.Conjurer.Mana = 1.5
	sd.set32(0, 10)
	for i, want := range []uint16{5, 20, 15, 10} {
		pl[2251] = byte(i)
		d.set16(4, 0)
		give(stone, 12, 1, want)
		require.Equal(t, uint32(10), sd.u32(0))
	}
}

func TestSpells370Priority(t *testing.T) {
	s, _, _ := setup367(t)
	state := cmemmap(0x5D4594, 2487828, 52).restored(t)
	clear(state)
	state.setf32(8, 500)
	state.setf32(12, 500)
	state.setf32(48, 100000000)
	mob, md, _ := mana370(t, s, 2, 530)
	md.set32(1440, 32)
	player, pd, pl := mana370(t, s, 4, 540)
	pd.set16(4, 50)
	stone, sd, _ := mana370(t, s, 0x400000, 520)
	sd.set32(0, 80)
	select370(mob.addr(0), mob.addr(0))
	mob.set32(12, 8)
	select370(mob.addr(0), player.addr(0))
	mob.set32(12, 0)
	require.Zero(t, state.u32(0))
	select370(mob.addr(0), 0)
	require.Equal(t, uint32(mob.addr(0)), state.u32(0))
	pl[3680] = 1
	select370(player.addr(0), 0)
	require.Equal(t, uint32(mob.addr(0)), state.u32(0))
	pl[3680] = 0
	select370(player.addr(0), 0)
	require.Equal(t, uint32(player.addr(0)), state.u32(0))
	require.Equal(t, float32(800), ldF32(state.ptr(0), 48))
	select370(stone.addr(0), 0)
	require.Equal(t, uint32(stone.addr(0)), state.u32(0))
	select370(mob.addr(0), 0)
	require.Equal(t, uint32(stone.addr(0)), state.u32(0))
}

func TestSpells370Drain(t *testing.T) {
	s, _, _ := setup367(t)
	cmemmap(0x5D4594, 2487828, 52).restored(t)
	net := newTestNet(t)
	net.reset(t, newTestRand(17))
	stops := 0
	s.NetSendPacketXxx = func(_ int, b []byte, _, _, _ int) int { require.Equal(t, byte(12), b[1]); stops++; return 1 }
	p, d, _ := mana370(t, s, 4, 500)
	stone, sd, _ := mana370(t, s, 0x400000, 520)
	sd.set32(0, 10)
	s.Map.AddObjectToIndex((*server.Object)(stone.ptr(0)))
	sp := newCmem(t, 160)
	sp.set32(4, uint32(spell.SPELL_DRAIN_MANA))
	sp.set32(8, 1)
	sp.setf32(28, 500)
	sp.setf32(32, 500)
	tick := func(want int) { t.Helper(); require.Equal(t, want, drain370(sp.addr(0))) }
	tick(1)
	sp.setPtr(16, p)
	p.set32(340, 1<<8)
	tick(1)
	p.set32(340, 0)
	d.set16(4, 100)
	tick(1)
	d.set16(4, 0)
	p.set32(8, 2)
	sp.setf32(28, 505)
	tick(1)
	p.set32(8, 4)
	tick(1)
	sp.setf32(28, 500)
	s.SetFrame(105)
	tick(0)
	require.Equal(t, uint32(stone.addr(0)), sp.u32(48))
	require.Equal(t, sp.u32(48), sp.u32(36))
	require.Equal(t, float32(0.75), ldF32(sp.ptr(0), 72))
	require.Equal(t, uint16(1), d.u16(4))
	require.NotEmpty(t, net.sent())
	tick(0)
	require.Equal(t, float32(0.5), ldF32(sp.ptr(0), 72))
	require.Equal(t, uint16(3), d.u16(4))
	require.Equal(t, uint32(7), sd.u32(0))
	sp.setPtr(36, p)
	tick(0)
	require.Equal(t, 1, stops)
	sd.set32(0, 0)
	tick(1)
	require.Zero(t, sp.u32(48))
	require.Equal(t, 2, stops)
}

func TestSpells370Trap(t *testing.T) {
	s, _, _ := setup367(t)
	require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "FishSmall"}))
	cmemmap(0x5D4594, 2487828, 52).restored(t)
	p, _, _ := mana370(t, s, 2, 500)
	p.set16(4, uint16(s.Types.FishSmallID()))
	q, d, _ := mana370(t, s, 4, 520)
	d.set16(4, 80)
	s.Map.AddObjectToIndex((*server.Object)(q.ptr(0)))
	sp := newCmem(t, 160)
	sp.set32(20, 1)
	sp.setf32(28, 500)
	sp.setf32(32, 500)
	require.Equal(t, 1, drain370(sp.addr(0)))
	require.Equal(t, uint16(30), d.u16(4))
	sp.setPtr(16, p)
	p[52], q[52] = 1, 1
	require.Equal(t, 1, drain370(sp.addr(0)))
	require.Equal(t, uint16(30), d.u16(4))
	q[52] = 2
	require.Equal(t, 1, drain370(sp.addr(0)))
	require.Zero(t, d.u16(4))
}
