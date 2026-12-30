package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions that copy names of the client, find names of abilities and of fields
// (in tables of names, ending in none), and delete the objects of a player. The expected values
// are those of the original C code.

func TestNamesFieldsObjects(t *testing.T) {
	s := newTestServer(t)
	vals := []cmem{
		cmemmap(0x5D4594, 1308644, 64).restored(t), cmemmap(0x5D4594, 1308172, 64).restored(t),
		cmemmap(0x5D4594, 1308352, 64).restored(t),
	}
	// Tables (of names of abilities, and of names and offsets of fields) at 69736 and 64704: not
	// loaded for the tests.
	abilities := cmemmap(0x587000, 69736, 4*8).restored(t)
	fields := cmemmap(0x587000, 64704, 8*8).restored(t)
	words := []string{"", "a", "Berserker", "Warcry", "Harpoon", "eye", "a longer name of a field"}
	var strs testMems
	for _, w := range words {
		strs = append(strs, newCstr(t, w))
	}
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		for _, m := range vals {
			for i := range m {
				m[i] = uint8(r.Uint32())
			}
		}
		// (Names of the tables, ending in none.)
		n := r.IntN(8)
		for i := 0; i < 8; i++ {
			abilities.set32(4*i, 0)
			fields.set32(8*i, 0)
			fields.set32(8*i+4, uint32(r.IntN(16)))
			if i < n {
				abilities.setPtr(4*i, strs[r.IntN(len(strs))])
				fields.setPtr(8*i, strs[r.IntN(len(strs))])
			}
		}
		name := strs[r.IntN(len(strs))]
		if r.IntN(4) == 0 {
			name = newCstr(t, "Unknown")
		}
		var ret any
		switch r.IntN(6) {
		case 0, 1, 2:
			var p unsafe.Pointer
			if r.IntN(4) != 0 {
				p = name.ptr(0)
			}
			f := []func(unsafe.Pointer) int32{ctest_sub_4A7A80, ctest_sub_4A7AC0, ctest_sub_4A7B00}
			ret = f[r.IntN(3)](p)
		case 3:
			ret = ctest_nox_xxx_abilityNameToN_424D80(name.ptr(0))
		case 4:
			obj := newCmem(t, 64)
			for i := range obj {
				obj[i] = uint8(r.Uint32())
			}
			ret = []any{ctest_sub_4240F0(obj.addr(0), name.ptr(0), int32(r.Uint32())), obj.clone()}
		default:
			// A unit of a player, of objects (at 168, of 3), or not.
			unit := newObject(t)
			ud := newCmem(t, 200)
			for i := range ud {
				ud[i] = uint8(r.Uint32())
			}
			var objs testMems
			for i := 0; i < 3; i++ {
				ud.set32(168+4*i, 0)
				if r.IntN(2) == 0 {
					o := newObject(t)
					ud.setPtr(168+4*i, o)
					objs = append(objs, o)
				}
			}
			unit.setPtr(748, ud)
			testDeleted = testDeleted[:0]
			ctest_sub_4F7950((*nox_object_t)(unit.ptr(0)))
			var deleted []any
			for _, p := range testDeleted {
				deleted = append(deleted, objs.ref(uint32(uintptr(p))))
			}
			ret = []any{deleted, ud[160:200].clone()}
		}
		res = append(res, ret)
		for _, m := range vals {
			res = append(res, m.clone())
		}
	}
	require.Equal(t, "0aaa2777af36012636cd5c7ad85493686242e787", hashResults(res...))
}
