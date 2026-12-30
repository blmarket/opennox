package legacy

import (
	"testing"

	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the readinesses of the items, and the spellbooks and the exits of
// the maps generated. The expected values are those of the original C code.

func TestReadinessSpellbooksExits(t *testing.T) {
	s := newTestServer(t)
	s.FreeObjectTypes()
	t.Cleanup(s.FreeObjectTypes)
	// The types (of the xfers of the rewards of the spells and of the exits, or the default).
	for _, th := range []things.Thing{
		{Name: "SpellBook", OnXfer: &things.ProcFunc{Name: "SpellRewardXfer"}},
		{Name: "Exit", OnXfer: &things.ProcFunc{Name: "ExitXfer"}},
		{Name: "Rock"},
	} {
		require.NoError(t, s.Types.ReadObjectType(&th))
	}
	types := []uint16{uint16(s.Types.IndByID("SpellBook")), uint16(s.Types.IndByID("Exit")), uint16(s.Types.IndByID("Rock"))}
	nullsub := uint32(uintptr(ctestfn_nullsub_22()))
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		var ret any
		switch r.IntN(3) {
		case 0:
			// The item (of its class at 8, and the modifiers of its data at 692, of their functions
			// at 40 and values at 48), or none. (The C code reads the data of the item before its
			// check: of none, it crashes.)
			// (Of a fifth word after the modifiers, of a modifier too.)
			item, data := newObject(t), newCmem(t, 20)
			item.set32(8, []uint32{0, 0x1000, 0x1000000, 0x10000000, 0x2000000, 0x13001000, r.Uint32()}[r.IntN(7)])
			item.setPtr(692, data)
			for i := 0; i < 5; i++ {
				if r.IntN(4) == 0 {
					continue
				}
				m := newCmem(t, 52)
				m.set32(40, []uint32{nullsub, nullsub, 0, r.Uint32() & 0xFFFF}[r.IntN(4)])
				m.set32(48, r.Uint32())
				data.setPtr(4*i, m)
			}
			ret = ctest_nox_xxx_itemCheckReadinessEffect_4E0960((*server.Object)(intPtr(item.addr(0))))
		case 1:
			// The object (of its type, and its data at 736), or none.
			obj, ud := newObject(t), newCmem(t, 4)
			obj.set16(4, types[r.IntN(len(types))])
			obj.setPtr(736, ud)
			ud[0] = uint8(r.Uint32())
			var a1 int32
			if r.IntN(6) != 0 {
				a1 = obj.addr(0)
			}
			ret = []any{ctest_nox_xxx_mapGenFinishSpellbook_527DB0((*server.Object)(intPtr(a1)), int8(r.Uint32())), ud[0]}
		default:
			// The object (of its type, and its name at 700 of 0x60 bytes), or none, and the name (of
			// a zero after it, of up to 0x58 bytes), or none.
			obj, name := newObject(t), newCmem(t, 0x60)
			obj.set16(4, types[r.IntN(len(types))])
			obj.setPtr(700, name)
			for i := range name {
				name[i] = 0xEE
			}
			var a1 int32
			if r.IntN(6) != 0 {
				a1 = obj.addr(0)
			}
			str := newCmem(t, 0x59)
			for i, n := 0, []int{0, 1, 10, 0x4F, 0x50, 0x51, 0x58}[r.IntN(7)]; i < n; i++ {
				str[i] = uint8('a' + r.IntN(26))
			}
			a2 := str.ptr(0)
			if r.IntN(6) == 0 {
				a2 = nil
			}
			ret = []any{ctest_sub_527D50((*server.Object)(intPtr(a1)), a2), name.clone()}
		}
		res = append(res, ret)
	}
	require.Equal(t, "23e4c2f8144058009f89ad2fda5085ea9700f1ac", hashResults(res...))
}
