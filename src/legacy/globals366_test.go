package legacy

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
	"github.com/stretchr/testify/require"
)

func setup366(t *testing.T) *server.Server {
	s := setup365(t).s
	setGameFlags(t, 0)
	setTestTypes(t, s, "Wolf", "Glyph")
	t.Cleanup(s.Types.Free)
	newServerObjs(t, s, 32)
	cmemmap(0x5D4594, 2487692, 4).restored(t).set32(0, 0)
	cmemmap(0x5D4594, 2488532, 8).restored(t).set32(0, 999)
	cmemmap(0x587000, 261768, 4).restored(t).setPtr(0, newCstr(t, "Idle"))
	cmemmap(0x587000, 262056, 4).restored(t).set32(0, 0)
	clear(cmemmap(0x587000, 192088, 8).restored(t))
	cmemmap(0x587000, 230072, 4).restored(t).set32(0, 32)
	cvar(ctestvar_dword_587000_66116()).restored(t).set32(0, 0)
	cvar(ctestvar_nox_monsterBin_head_2386924()).restored(t).set32(0, 0)
	solo, read, write := Nox_xxx_gameIsSwitchToSolo_4DB240, Nox_xxx_XFer_ReadShopItem_52A840, Nox_xxx_XFer_WriteShopItem_52A5F0
	t.Cleanup(func() {
		Nox_xxx_gameIsSwitchToSolo_4DB240, Nox_xxx_XFer_ReadShopItem_52A840, Nox_xxx_XFer_WriteShopItem_52A5F0 = solo, read, write
	})
	Nox_xxx_gameIsSwitchToSolo_4DB240 = func() bool { return false }
	Nox_xxx_XFer_ReadShopItem_52A840 = func(p unsafe.Pointer, v int) {
		require.Equal(t, 64, v)
		_, _ = cryptfile.Global().ReadWrite(unsafe.Slice((*byte)(p), 4))
	}
	Nox_xxx_XFer_WriteShopItem_52A5F0 = func(p unsafe.Pointer) { _, _ = cryptfile.Global().ReadWrite(unsafe.Slice((*byte)(p), 4)) }
	return s
}

func unit366(t *testing.T, s *server.Server) (cmem, cmem, cmem, cmem) {
	p := cmemAt(s.NewObjectByTypeID("Wolf").CObj(), 768)
	d, h, shop := newCmem(t, 2400), newCmem(t, 32), newCmem(t, 1800)
	p.set32(8, 2)
	p.set32(44, 123)
	p.setPtr(748, d)
	p.setPtr(556, h)
	p.setPtr(692, shop)
	for off := 1224; off <= 1296; off += 8 {
		d.set32(off+4, ^uint32(0))
	}
	return p, d, h, shop
}

func TestMonster366Records(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   func(int32) int
		ver  byte
	}{{"monster", g366Monster, 64}, {"npc", g366NPC, 62}} {
		t.Run(tc.name, func(t *testing.T) {
			s := setup366(t)
			p, d, h, shop := unit366(t, s)
			p.set32(12, 0x80128)
			p.set32(28, 23)
			p[540] = 4
			p.setPtr(756, newCmem(t, 2048))
			d.set32(1232, 45)
			d.set32(1296, 67)
			d.set32(1304, 555)
			d.set32(1440, 0x20002)
			d.set32(1492, 333)
			d.set32(1500, 444)
			d.set32(2044, 1)
			d.set32(2048, 2)
			d.set32(2052, 3)
			d.set16(1482, 700)
			copy(d[1364:], "alpha")
			for i := 0; i < 18; i++ {
				d[2076+i] = byte(i + 1)
			}
			h.set16(0, 200)
			h.set16(4, 300)
			shop[0] = 1
			shop.set32(4, 876)
			shop.set32(1716, 98)
			shop.set32(1720, 99)
			copy(shop[1684:], "trader")
			raw := save365(t, p, tc.fn)
			// Captured from the C writers before migration.
			want := "e5a586e08ac90136c19529f12dc490a48934167f1ac244c13f03d07a5e47ef29"
			if tc.ver == 62 {
				want = "5719fb74509731e8a559650437449ec8bd5844c20d4ee17b9568f6ba352a98a4"
			}
			require.Equal(t, want, fmt.Sprintf("%x", sha256.Sum256(raw)))
			dst, ud, hp, sh := unit366(t, s)
			dst.set32(12, 0x80028)
			require.Equal(t, 1, load365(t, dst, tc.fn, raw))
			require.Equal(t, uint16(32), dst.u16(124))
			require.Equal(t, uint16(32), dst.u16(126))
			require.Equal(t, byte(4), dst[540])
			require.Equal(t, uint16(200), hp.u16(0))
			require.Equal(t, uint32(555), ud.u32(1308))
			require.Equal(t, "alpha\x00", string(ud[1364:1370]))
			require.Equal(t, d[2076:2094], ud[2076:2094])
			for _, off := range []int{1232, 1296, 1440, 1492, 1500, 2044, 2048, 2052} {
				require.Equal(t, d.u32(off), ud.u32(off), off)
			}
			require.Equal(t, uint16(700), ud.u16(1482))
			if tc.ver == 64 {
				require.Equal(t, uint32(876), sh.u32(4))
				require.Equal(t, shop[1684:1724], sh[1684:1724])
			} else {
				require.Equal(t, uint16(300), hp.u16(4))
				require.Equal(t, uint32(23), dst.u32(28))
			}
			// Truncate at the spell count, first name, first value, glyph spells and action.
			first := bytes.Index(raw, []byte("SPELL_ANCHOR"))
			require.Greater(t, first, 5)
			glyph := bytes.LastIndex(raw, []byte("SPELL_ANCHOR"))
			action := bytes.Index(raw, []byte("Idle"))
			for _, end := range []int{first - 5, first - 1, first + len("SPELL_ANCHOR"), glyph - 1, action - 1} {
				require.Zero(t, load365(t, dst, tc.fn, raw[:end]), end)
			}
			require.Zero(t, load365(t, dst, tc.fn, []byte{tc.ver + 1, 0}))
			require.Zero(t, load365(t, dst, tc.fn, []byte{tc.ver, 0, 65, 0}))
		})
	}
}

func TestMonster366LegacyAI(t *testing.T) {
	s := setup366(t)
	p, d, h, _ := unit366(t, s)
	read := func(ver int16, npc bool, data []byte, fn func(xfer.MonsterRecord)) {
		t.Helper()
		r := XFer().NewMonsterRecord(AsObjectP(p.ptr(0)), d.ptr(0), npc, true, ver)
		load365(t, p, func(int32) int { fn(r); return 1 }, data)
	}
	readAI := func(r xfer.MonsterRecord) { require.True(t, r.AI()) }
	read(2, false, make([]byte, 46), xfer.MonsterRecord.Handlers)
	require.Equal(t, ^uint32(0), d.u32(1236))
	read(31, true, append(make([]byte, 20), 1, 3, 'o', 'l', 'd', 4, 5), readAI)
	for _, npc := range []bool{false, true} {
		clear(d)
		// v32 has a raw spell table, a 16-bit status, and five pairs of byte delays.
		data := []byte{3, 0x34, 0x12}
		data = append(data, make([]byte, 16)...)
		data = append(data, 99, 0, 41, 0, 0, 0, 42, 0, 0, 0, 1, 'X')
		spells := make([]byte, 548)
		spells[4] = 22
		data = append(data, spells...)
		for i := byte(0); i < 5; i++ {
			data = append(data, i, 200+i, 0, 0, 0, 0)
		}
		data = append(data, 18, 0, 0, 0)
		if npc {
			data = append(make([]byte, 18), data...)
		}
		read(32, npc, data, readAI)
		require.Equal(t, uint32(0x1234), d.u32(1440))
		require.Equal(t, uint32(41), d.u32(1308))
		require.Equal(t, uint32(42), d.u32(1360))
		require.Equal(t, uint32(22), d.u32(1492))
		require.Equal(t, uint16(204), d.u16(1482))
		if npc {
			require.Equal(t, uint16(99), h.u16(0))
		} else {
			require.Equal(t, uint32(18), d.u32(1316))
		}
	}
	clear(d)
	// v33 still stores the three glyph spells as numeric IDs.
	raw := make([]byte, 1+2+16+4+4+1+548+10+4+8+2+12)
	raw[len(raw)-4] = 23
	read(33, false, raw, readAI)
	require.Equal(t, uint32(23), d.u32(2052))
	require.Equal(t, byte(1), d[1445])

	p.set32(692, 0)
	read(43, false, []byte{0}, xfer.MonsterRecord.Shop)
	read(41, false, []byte{5, 0}, func(r xfer.MonsterRecord) { require.False(t, r.Extra()) })
}

func TestMonster366Inventory(t *testing.T) {
	s := setup366(t)
	p, d, _, _ := unit366(t, s)
	r := XFer().NewMonsterRecord(AsObjectP(p.ptr(0)), d.ptr(0), false, true, 64)
	p.set32(12, 0x2000)
	p.setf32(56, 12)
	p.setf32(60, 34)
	typ := s.Types.ByID("Glyph")
	typ.InitDataSize = 40
	typ.InitData = newCmem(t, 40).ptr(0)
	defer func() { typ.InitDataSize = 0; typ.InitData = nil }()
	cmemmap(0x5D4594, 2487692, 4).set32(0, uint32(typ.Ind2()))
	require.Equal(t, 1, int(r.Finish(0)))
	require.Zero(t, p.u32(504))
	d.set32(2044, 8)
	d.set32(2048, 10)
	require.Equal(t, 1, int(r.Finish(0)))
	glyph := ldPtr(p.ptr(0), 504)
	require.NotNil(t, glyph)
	data := ldPtr(glyph, 692)
	defer alloc.FreePtr(data)
	require.Equal(t, uint32(8), ldU32(data, 0))
	require.Equal(t, uint32(10), ldU32(data, 4))
	require.Equal(t, byte(2), ldU8(data, 20))
	require.Equal(t, float32(12), ldF32(data, 28))
	require.Equal(t, float32(34), ldF32(data, 32))
	require.Equal(t, 1, int(r.Finish(0)))
	require.Equal(t, glyph, ldPtr(p.ptr(0), 504))
	old := Nox_xxx_objectTOCgetTT
	defer func() { Nox_xxx_objectTOCgetTT = old }()
	Nox_xxx_objectTOCgetTT = func(uint16) int { return 0 }
	p.set32(136, 1)
	require.Zero(t, load365(t, p, func(int32) int { return int(r.Finish(0)) }, []byte{0, 0}))
}

func TestMonster366Host(t *testing.T) {
	s := setup366(t)
	p, d, h, _ := unit366(t, s)
	def := newCmem(t, 248)
	def.set32(240, uint32(p.u16(4)))
	cvar(ctestvar_nox_monsterBin_head_2386924()).setPtr(0, def)
	d[1445] = 1
	d.set32(2044, 1)
	d.set32(2048, 2)
	d.set32(2052, 3)
	h.set16(0, 11)
	h.set16(4, 22)
	raw := save365(t, p, g366NPC)
	setGameFlags(t, 1)
	p.set32(16, 0x8000)
	p.set32(136, 77)
	require.Equal(t, 1, load365(t, p, g366NPC, raw))
	require.Equal(t, uint32(def.addr(0)), d.u32(484))
	require.Zero(t, h.u16(0))
	require.Zero(t, h.u16(4))
	require.NotZero(t, p.u32(16)&0x40)
	require.Equal(t, uint32(77), p.u32(136))
	raw[len(raw)-4] = 3
	require.Zero(t, load365(t, p, g366NPC, raw))
	item, other, skip := newObject(t), newObject(t), newObject(t)
	item.set32(8, 0x1000)
	item.set32(12, 4)
	item.setPtr(692, newCmem(t, 32))
	item.set32(16, 0x100)
	other.set32(16, 0x100)
	skip.setPtr(496, item)
	item.setPtr(496, other)
	p.setPtr(504, skip)
	p.set32(136, 0)
	r := XFer().NewMonsterRecord(AsObjectP(p.ptr(0)), d.ptr(0), true, true, 62)
	require.Equal(t, 1, int(r.Finish(9)))
	require.Equal(t, uint32(item.addr(0)), d.u32(2064))
	require.Zero(t, other.u32(16)&0x100)
	require.Equal(t, uint32(9), p.u32(136))
}
