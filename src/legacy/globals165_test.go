package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the parses of the pairs, the loads of the looks of the armors and
// the weapons, and the checks of the strengths of the players. The expected values are those of
// the original C code.

func TestPairsLooksStrengths(t *testing.T) {
	s := newTestServer(t)
	t.Cleanup(s.Players.ResetAll)
	setTestTypes(t, s, "Longsword", "Bow", "SteelShield", "LeatherArmor")
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipArmor_415AB0()
	s.Nox_xxx_equipWeapon_4157C0()
	t.Cleanup(func() { s.Modif.Dword_5d4594_251600, s.Modif.Dword_5d4594_251608 = nil, nil })
	types := []uint16{0, uint16(s.Types.IndByID("Longsword")), uint16(s.Types.IndByID("Bow")),
		uint16(s.Types.IndByID("SteelShield")), uint16(s.Types.IndByID("LeatherArmor"))}
	allow := cvar(ctestvar_nox_cheat_allowall()).restored(t)
	pair := cmemmap(0x5D4594, 1308732, 8).restored(t)
	// The tables of the looks (of 12 bytes, of their texts at 0 and names at 4, of a name of none
	// at their ends), of their flags of loads.
	type looks struct {
		tbl, flag cmem
		base      uintptr
		n         int
		load      func() unsafe.Pointer
	}
	newLooks := func(off, flag uintptr, load func() unsafe.Pointer) *looks {
		// (Of 5 entries at most: the tables are not loaded for the tests.)
		n := 5
		return &looks{
			tbl:  cmemmap(0x587000, off-4, 12*(n+1)).restored(t),
			flag: cmemmap(0x5D4594, flag, 4).restored(t),
			base: off - 4, n: n, load: load,
		}
	}
	tables := []*looks{
		newLooks(35500, 371256, ctest_nox_xxx_loadLook_415D50),
		newLooks(33396, 371248, ctest_nox_xxx_loadModifyers_4158C0),
	}
	// The names (of C strings).
	var names testMems
	for i := 0; i < 6; i++ {
		n := newCmem(t, 4)
		n[0], n[1] = 'L', uint8('0'+i)
		names = append(names, n)
	}
	toks := []string{"", "0", "1", "12", "-3", "a", "7x", " ", ",", "\t", "\r", "\n", "2147483647", "99999999999"}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		var ret any
		switch r.IntN(3) {
		case 0:
			// The string (of tokens and separators), or none.
			var str string
			for i, n := 0, r.IntN(6); i < n; i++ {
				str += toks[r.IntN(len(toks))]
			}
			buf := newCmem(t, len(str)+1)
			copy(buf, str)
			pair.set32(0, r.Uint32())
			pair.set32(4, r.Uint32())
			p := buf.ptr(0)
			if r.IntN(10) == 0 {
				p = nil
			}
			ret = []any{ctest_sub_4A7C60(p), pair.u32(0), pair.u32(4), buf.clone()}
		case 1:
			lk := tables[r.IntN(len(tables))]
			// (Of small words: of no addresses of Go for the results.)
			lk.flag.set32(0, []uint32{0, 0, 0, 1, r.Uint32() & 0xFFFF}[r.IntN(5)])
			for i := range lk.tbl {
				lk.tbl[i] = 0
			}
			n := r.IntN(lk.n + 1)
			for i := 0; i < n; i++ {
				lk.tbl.setPtr(12*i+4, names[r.IntN(len(names))])
			}
			// (And the words after the names, of the ends too.)
			for i := 0; i <= lk.n; i++ {
				lk.tbl.set32(12*i+8, []uint32{0, r.Uint32() & 0xFFFF}[r.IntN(2)])
			}
			p := lk.load()
			// (Of the result as its offset in the table, or its value.)
			var v any = uint32(uintptr(p))
			if o := uintptr(p) - uintptr(memmap.PtrOff(0x587000, lk.base)); uintptr(p) != 0 && o < uintptr(len(lk.tbl)) {
				v = []any{"tbl", o}
			}
			var texts []any
			for i := 0; i <= lk.n; i++ {
				if w := lk.tbl.u32(12 * i); w != 0 {
					texts = append(texts, GoWStringP(unsafe.Pointer(uintptr(w))))
				} else {
					texts = append(texts, nil)
				}
				texts = append(texts, lk.tbl.u32(12*i+8))
			}
			ret = []any{v, lk.flag.u32(0), texts}
		default:
			allow.set32(0, []uint32{0, 0, 0, 1}[r.IntN(4)])
			// The definitions of the weapons and the armors (of their types, and the strengths
			// required), of some of the types: not loaded for the tests.
			lists := []**server.Modifier{&s.Modif.Dword_5d4594_251600, &s.Modif.Dword_5d4594_251608}
			for _, head := range lists {
				*head = nil
				for _, typ := range types[1:] {
					if r.IntN(3) == 0 {
						continue
					}
					m := (*server.Modifier)(newCmem(t, int(unsafe.Sizeof(server.Modifier{}))).ptr(0))
					m.TypeInd = uint32(typ)
					m.ReqStrength60 = uint16([]int{0, 10, 30, 59, 60, 0xFFFF, r.IntN(70)}[r.IntN(7)])
					m.Next80 = *head
					*head = m
				}
			}
			// The unit (of its class at 8, of its player of its strength at 2239), and the item (of
			// its type at 4 and its class at 8).
			unit, ud, pl := newObject(t), newCmem(t, 300), newCmem(t, 4800)
			unit.set32(8, []uint32{4, 4, 4, 2, 0, r.Uint32() &^ 2}[r.IntN(6)])
			unit.setPtr(748, ud)
			ud.setPtr(276, pl)
			pl.set32(2239, uint32([]int{0, 10, 30, 59, 60, r.IntN(70)}[r.IntN(6)]))
			item := newObject(t)
			item.set16(4, types[r.IntN(len(types))])
			item.set32(8, []uint32{0, 0x1000000, 0x2000000, 0x3000000, r.Uint32()}[r.IntN(5)])
			ret = ctest_nox_xxx_playerCheckStrength_4F3180((*nox_object_t)(unit.ptr(0)), (*nox_object_t)(item.ptr(0)))
		}
		res = append(res, ret)
	}
	require.Equal(t, "d0feb05aac3536d060f413e9e8d5295703eceddf", hashResults(res...))
}
