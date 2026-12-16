package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"testing"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

type monster365Server struct {
	*testServer
	levels []int
}

func (s *monster365Server) Nox_xxx_spellAccept4FD400(id spell.ID, a, b, c *server.Object, arg *server.SpellAcceptArg, level int) bool {
	if a == b && b == c && arg.Obj == a && arg.Pos == a.Pos() {
		s.levels = append(s.levels, level)
	}
	return true
}

func setup365(t *testing.T) *monster365Server {
	s := newTestServer(t)
	ts := &monster365Server{testServer: &testServer{s: s}}
	GetServer = func() Server { return ts }
	setGameFlags(t, 1)
	old := cryptfile.Global()
	cryptfile.SetGlobal(nil)
	t.Cleanup(func() { cryptfile.Close(); cryptfile.SetGlobal(old) })
	return ts
}

func save365(t *testing.T, obj cmem, fn func(int32) int) []byte {
	t.Helper()
	path := t.TempDir() + "/monster.bin"
	require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.WriteOnly, -1))
	require.Equal(t, 1, fn(obj.addr(0)))
	require.NoError(t, cryptfile.Close())
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	return raw
}

func load365(t *testing.T, obj cmem, fn func(int32) int, raw []byte) int {
	t.Helper()
	path := t.TempDir() + "/monster.bin"
	require.NoError(t, os.WriteFile(path, raw, 0600))
	require.NoError(t, cryptfile.OpenGlobal(path, cryptfile.ReadOnly, -1))
	result := fn(obj.addr(0))
	require.NoError(t, cryptfile.Close())
	return result
}

func TestMonster365Spawn(t *testing.T) {
	setup365(t)
	def, obj, hp, d := newCmem(t, 248), newObject(t), newCmem(t, 8), newCmem(t, 2400)
	cvar(ctestvar_nox_monsterBin_head_2386924()).restored(t).setPtr(0, def)
	def.set32(240, 42)
	def.set16(68, 400)
	def.set32(80, 123)
	def.set32(84, 456)
	def.set32(92, 0x1820)
	obj.setPtr(748, d)
	obj.setPtr(556, hp)
	g365Spawn(0)
	g365Spawn(obj.addr(0))
	require.Zero(t, hp.u16(0))
	obj.set16(4, 42)
	d[1444], d[1340], d[1348], d[2036] = 1, 1, 1, 1
	ids := cmemmap(0x5D4594, 2491624, 36).restored(t)
	ids.set32(16, 100)
	ids.set32(4, 42)
	g365Spawn(obj.addr(0))
	for _, off := range []int{0, 2, 4} {
		require.Equal(t, uint16(400), hp.u16(off))
	}
	require.Equal(t, uint32(0x1820), d.u32(1440))
	require.Equal(t, uint32(123), d.u32(1336))
	require.Equal(t, uint32(456), d.u32(1344))
	require.Equal(t, uint32(3), d.u32(2040))
	hp.set16(0, 7)
	d[1444], d[1445], d[2036] = 0, 1, 0
	d.set32(1440, 0x80001841)
	def.set32(92, 2)
	g365Spawn(obj.addr(0))
	require.Equal(t, uint16(7), hp.u16(0))
	require.Equal(t, uint32(0x80000042), d.u32(1440))
}

func TestMonster365Actions(t *testing.T) {
	s := setup365(t).s
	s.Types.Free()
	t.Cleanup(s.Types.Free)
	require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "NewPlayer"}))
	cmemmap(0x5D4594, 2487688, 4).restored(t).set32(0, 0)
	cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t).set32(0, 1)
	cmemmap(0x587000, 261768, 4).restored(t).setPtr(0, newCstr(t, "Idle"))
	cmemmap(0x587000, 255604, 4).restored(t).set32(0, 0)
	obj, d, enemy := newObject(t), newCmem(t, 2400), newObject(t)
	obj.setPtr(748, d)
	enemy.set32(36, 55)
	enemy.set32(44, 987)
	s.Objs.List = (*server.Object)(enemy.ptr(0))
	wp := newCmem(t, 512)
	wp.set32(0, 77)
	s.WPs.Pending = (*server.Waypoint)(wp.ptr(0))
	s.SetFrame(100)
	d.set32(8, 1)
	d.set32(12, 1234)
	d.set32(296, 1)
	d.setPtr(300, wp)
	d.set32(388, 1)
	d.set32(572, 334)
	d[1129] = 1
	for _, off := range []int{1132, 1196, 1216} {
		d.setPtr(off, enemy)
	}
	for _, off := range []int{392, 1200, 2140} {
		d.set32(off, 55)
	}
	d[2172] = 2
	copy(d[2106:], "guard")
	timers := []int{280, 404, 496, 536, 540, 1204, 508, 512, 516, 520, 528, 532, 548, 1208, 1212}
	for _, off := range timers {
		d.set32(off, uint32(off))
	}
	raw := save365(t, obj, g365Actions)
	// Captured from the C serializer with the same object and waypoint.
	require.Equal(t, "ceb2ae512d5432372d3c7b393509570c73b117fc09fcc944ae03c383209ba4f3", fmt.Sprintf("%x", sha256.Sum256(raw)))
	clear(d)
	s.SetFrame(150)
	require.Equal(t, 1, load365(t, obj, g365Actions, raw))
	require.Equal(t, uint32(1234), d.u32(12))
	require.Equal(t, uint32(wp.addr(0)), d.u32(300))
	require.Equal(t, uint32(1), d.u32(388))
	require.Equal(t, uint32(334), d.u32(572))
	require.Equal(t, "guard\x00", string(d[2106:2112]))
	for _, off := range timers {
		require.Equal(t, uint32(off+50), d.u32(off), off)
	}
	for _, off := range []int{392, 1132, 1196, 1200, 1216, 2140} {
		require.Equal(t, uint32(987), d.u32(off), off)
	}
	require.Zero(t, d.u32(2144))
}

func TestMonster365Versions(t *testing.T) {
	setup365(t)
	obj, d := newObject(t), newCmem(t, 2400)
	obj.setPtr(748, d)
	require.Zero(t, load365(t, obj, g365Actions, []byte{5, 0}))
	setGameFlags(t, 0)
	require.Equal(t, []byte{4, 0, 0}, save365(t, obj, g365Actions))
	require.Equal(t, 1, load365(t, obj, g365Actions, []byte{2, 0, 0}))
	setGameFlags(t, 1)
	d[544] = 255
	d.set32(496, 123)
	d.set32(4, 999)
	raw := save365(t, obj, g365Actions)
	// Old saves have an extra word after the three status bytes.
	pos := 2 + 1 + 8 + 4 + 17 + 4 + 24
	pos += 1 + int(raw[pos]) + 12 + 3
	for _, ver := range []byte{1, 2, 3} {
		data := []byte{ver, 0}
		if ver >= 2 {
			data = append(data, 1)
		}
		data = append(data, raw[3:pos]...)
		if ver < 3 {
			data = append(data, 0, 0, 0, 0)
		}
		data = append(data, raw[pos:]...)
		clear(d)
		require.Equal(t, 1, load365(t, obj, g365Actions, data))
		require.Equal(t, uint32(123), d.u32(496))
		require.Zero(t, d.u32(4))
	}
}

func TestMonster365Buffs(t *testing.T) {
	ts := setup365(t)
	count := cvar(ctestvar_dword_587000_66116()).restored(t)
	table := cmemmap(0x587000, 66000, 12).restored(t)
	count.set32(0, 0)
	obj := newObject(t)
	require.Equal(t, []byte{2, 0, 0}, save365(t, obj, g365Buffs))
	require.Equal(t, 1, load365(t, obj, g365Buffs, []byte{2, 0, 0}))
	for _, data := range [][]byte{{0, 0}, {3, 0}, {1, 0, 1, 3, 'b', 'a', 'd'}} {
		require.Zero(t, load365(t, obj, g365Buffs, data))
	}
	count.set32(0, 3)
	table.set32(0, 1)
	table.set32(4, 2)
	table.set32(8, 26)
	obj.set32(340, 1<<1|1<<26)
	obj.setf32(56, 23)
	obj[409], obj[434] = 3, 5
	obj.set16(346, 600)
	obj.set16(396, 701)
	raw := save365(t, obj, g365Buffs)
	require.Equal(t, uint32(100), binary.LittleEndian.Uint32(raw[len(raw)-4:]))
	shield := newCmem(t, 256)
	shield.set32(4, 51)
	shield.setPtr(48, obj)
	shield.set32(72, 321)
	ts.s.Spells.Dur.List = (*server.DurSpell)(shield.ptr(0))
	raw = save365(t, obj, g365Buffs)
	require.Equal(t, uint32(321), binary.LittleEndian.Uint32(raw[len(raw)-4:]))
	shield.set32(72, 0)
	clear(obj[344:440])
	require.Equal(t, 1, load365(t, obj, g365Buffs, raw))
	require.Equal(t, []int{3, 5}, ts.levels)
	require.Equal(t, uint16(600), obj.u16(346))
	require.Equal(t, uint16(701), obj.u16(396))
	require.Equal(t, uint32(321), shield.u32(72))
	raw[0] = 1
	shield.set32(72, 13)
	require.Equal(t, 1, load365(t, obj, g365Buffs, raw[:len(raw)-4]))
	require.Equal(t, uint32(13), shield.u32(72))
}

func TestMonster365RecordLimits(t *testing.T) {
	setup365(t)
	obj, d := newObject(t), newCmem(t, 2400)
	obj.setPtr(748, d)
	d[544] = 255
	raw := save365(t, obj, g365Actions)
	// Offsets of the variable-size fields in a record with all lists empty.
	soundPos := 2 + 1 + 8 + 4 + 17 + 4 + 24
	top := soundPos + 1 + int(raw[soundPos]) + 12 + 3 + 12 + 4 + 8
	for _, tc := range []struct {
		off   int
		value byte
	}{
		{11, 33}, {32, 17}, {top, 24}, {top + 1, 17}, {top + 20, 30}, {len(raw) - 1, 9},
	} {
		data := append([]byte(nil), raw...)
		data[tc.off] = tc.value
		clear(d)
		require.Zero(t, load365(t, obj, g365Actions, data), tc)
	}
}
