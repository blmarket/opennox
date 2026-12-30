package legacy

import (
	"math"
	"testing"

	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func TestSpells372Firewalk(t *testing.T) {
	s, p, _ := setup367(t)
	for _, name := range []string{"SmallFlame", "Flame"} {
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: name}))
	}
	cvar(ctestvar_dword_5d4594_2386576()).restored(t).set32(0, 0)
	ids := cmemmap(0x5D4594, 2487888, 12).restored(t)
	clear(ids)
	sp := newCmem(t, 160)
	tick := func(n int) { t.Helper(); require.Equal(t, n, fire372(sp.ptr(0))) }
	tick(1)
	sp.setPtr(48, p)
	p.set32(16, 32)
	tick(1)
	p.set32(16, 0)
	tick(0)
	require.Equal(t, uint32(1), sp.u32(64))
	for i, name := range []string{"SmallFlame", "MediumFlame", "Flame"} {
		require.Equal(t, uint32(s.Types.IndByID(name)), ids.u32(i*4))
	}
	p.setf32(176, 5)
	p.setf32(56, 520)
	tick(0)
	require.Empty(t, testCreatedAt)
	for i, level := range []uint32{1, 2, 4} {
		sp.set32(8, level)
		p.setf32(56, 530+float32(30*i))
		p.setf32(60, 530+float32(30*i))
		tick(0)
		require.Len(t, testCreatedAt, 8*(i+1))
		for j := 0; j < 2; j++ {
			n := 8*i + 4*j
			obj := u32Ptr(testCreatedAt[n].(uint32))
			require.Equal(t, uint32(850), ldU32(obj, 136))
			want := float32(500 + 30*i)
			if i > 0 && j == 1 {
				want -= 15
			}
			require.Equal(t, math.Float32bits(want), testCreatedAt[n+2])
			require.Equal(t, testCreatedAt[n+2], testCreatedAt[n+3])
		}
	}
}
func TestSpells372Force(t *testing.T) {
	s, p, _ := setup367(t)
	for _, name := range []string{"ForceOfNatureCharge", "DeathBall"} {
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: name}))
	}
	s.Types.ByID("DeathBall").Speed = 7
	old, del := Nox_xxx_playerSetState_4FA020, testDeleted
	defer func() { Nox_xxx_playerSetState_4FA020, testDeleted = old, del }()
	testDeleted = nil
	states := 0
	Nox_xxx_playerSetState_4FA020 = func(u *server.Object, st server.PlayerState) bool {
		require.Equal(t, server.PlayerState(10), st)
		states++
		return true
	}
	dir := cmemmap(0x587000, 194136+8*3, 8).restored(t)
	dir.setf32(0, 1)
	dir.setf32(4, 0)
	sp := newCmem(t, 160)
	sp.setPtr(16, p)
	p.set32(8, 4)
	p.set16(124, 3)
	item, info := newCmem(t, 768), newCmem(t, 128)
	cmemAt(ldPtr(p.ptr(0), 748), 2400).setPtr(104, item)
	item.set32(12, 0x200000)
	item.setPtr(736, info)
	info[96] = 4
	require.Zero(t, charge372((*server.DurSpell)(intPtr(sp.addr(0)))))
	require.Equal(t, byte(2), sp[88])
	require.Equal(t, uint16(3), sp.u16(72))
	require.Equal(t, testCreatedAt[0], sp.u32(76))
	sp.set32(68, 107)
	p.set32(340, 1<<8)
	require.Equal(t, 1, launch372(sp.addr(0)))
	p.set32(340, 0)
	require.Zero(t, launch372(sp.addr(0)))
	require.Zero(t, sp.u32(76))
	require.Len(t, testDeleted, 1)
	require.Equal(t, 1, states)
	sp.set32(68, 101)
	p.setf32(176, 8)
	for _, tc := range []struct {
		shape         uint32
		x, w, h, want float32
	}{{0, 500, 0, 0, 524}, {1, 500, 0, 0, 504}, {2, 500, 0, 0, 512}, {3, 500, 5, 9, 513}, {3, 500, 10, 2, 514}, {1, -100, 0, 0, -100}} {
		p.set32(172, tc.shape)
		p.setf32(56, tc.x)
		p.setf32(184, tc.w)
		p.setf32(188, tc.h)
		testCreatedAt = nil
		require.Equal(t, 1, launch372(sp.addr(0)))
		require.Len(t, testCreatedAt, 4)
		require.Equal(t, math.Float32bits(tc.want), testCreatedAt[2])
		require.Equal(t, uint32(p.addr(0)), testCreatedAt[1])
		obj := u32Ptr(testCreatedAt[0].(uint32))
		require.Equal(t, uint16(3), ldU16(obj, 126))
		require.Equal(t, float32(7), ldF32(obj, 80))
	}
	sp.setPtr(24, p)
	sp.set32(20, 1)
	sp.setf32(28, 450)
	sp.setf32(32, 480)
	sp.set16(72, 0)
	require.Zero(t, charge372((*server.DurSpell)(intPtr(sp.addr(0)))))
	require.Equal(t, uint16(3), sp.u16(72))
	testCreatedAt = nil
	require.Equal(t, 1, launch372(sp.addr(0)))
	require.Equal(t, math.Float32bits(450), testCreatedAt[2])
	require.Zero(t, ldF32(u32Ptr(testCreatedAt[0].(uint32)), 80))
}
