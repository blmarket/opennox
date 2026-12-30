package legacy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// Unit tests of C functions of the protections of the items, the checks of the items of the
// tables of the spells, the guides and the abilities, and the new polygons and waypoints. The
// expected values are those of the original C code.

func TestItemProtectsChecksPolygons(t *testing.T) {
	// (Of the same thread for the allocations: of the blocks freed before the waypoints.)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	s := newTestServer(t)
	setTestTypes(t, s, "Sword", "Bow")
	// The protections (of the list at 2516344, the key at 2516348 and the sum at 2516328).
	head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
	key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
	sum := cvar(ctestvar_dword_5d4594_2516328()).restored(t)
	// Tables (of ids and values, of 12 bytes) at 207108 and 207796, and of the 41 guides at 70500:
	// not loaded for the tests.
	tables := []cmem{cmemmap(0x587000, 207108, 12*16).restored(t), cmemmap(0x587000, 207796, 12*16).restored(t)}
	guides := cmemmap(0x587000, 70500, 4*41).restored(t)
	// The polygons (of 140 bytes, at 552228), their count, and the name (at 60364, and its values
	// at 60464, 60465, 60466 and 60490).
	slots, next := polygonSlots(t, 140)
	name := cmemmap(0x587000, 60364, 128).restored(t)
	base := slots.addr(0)
	var strs testMems
	for _, n := range []string{"Wolf", "Bat", "Imp", "Ogre", "\x01", "\x05", "W", ""} {
		strs = append(strs, newCstr(t, n))
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		setGameFlags(t, noxflags.GameFlag([]uint32{0, 0x200000, 0x200000, r.Uint32()}[r.IntN(4)]))
		var ret any
		switch r.IntN(5) {
		case 0, 1:
			// The protections (of their ids xored with the key, of ones of the minimum, of negative
			// ones, of the signed compares, and of random ones), and their values.
			k := []uint32{0, 0x55, r.Uint32()}[r.IntN(3)]
			key.set32(0, k)
			sum.set32(0, r.Uint32())
			var ps []cmem
			var ids []uint32
			for i, n := 0, r.IntN(5); i < n; i++ {
				id := []uint32{657757279, 657757280, 657757278, 0x80000000, 0xFFFFFFFF, 0x7FFFFFFF, r.Uint32()}[r.IntN(7)]
				p := newCmem(t, 16)
				p.set32(0, id^k)
				p.set32(4, r.Uint32())
				if i > 0 {
					ps[i-1].setPtr(8, p)
				} else {
					head.setPtr(0, p)
				}
				ps = append(ps, p)
				ids = append(ids, id)
			}
			if len(ps) == 0 {
				head.set32(0, 0)
			}
			a1 := []uint32{0, 657757278, 657757279, 657757280, 0x80000000, 0xFFFFFFFF, 0x7FFFFFFF, r.Uint32()}[r.IntN(8)]
			if len(ids) > 0 && r.IntN(2) == 0 {
				a1 = ids[r.IntN(len(ids))]
			}
			// The item (of its net code at 36, its type at 4 and its health at 556), or none.
			item := newObject(t)
			item.set32(36, []uint32{0, 1, 0xFFFF, r.Uint32()}[r.IntN(4)])
			item.set16(4, uint16(1+r.IntN(2)))
			if r.IntN(4) != 0 {
				hp := newCmem(t, 4)
				hp.set32(0, r.Uint32())
				item.setPtr(556, hp)
			}
			p := item.ptr(0)
			if r.IntN(8) == 0 {
				p = nil
			}
			var v int32
			if r.IntN(2) == 0 {
				v = ctest_nox_xxx_protect_56FBF0(int32(a1), (*nox_object_t)(p))
			} else {
				v = ctest_nox_xxx_protect_56FC50(int32(a1), (*nox_object_t)(p))
			}
			var vals []uint32
			for _, p := range ps {
				vals = append(vals, p.u32(0), p.u32(4))
			}
			ret = []any{v, sum.u32(0), vals}
		case 2:
			// The tables (of ids, of their low bytes or not, and of values of 0 or not), up to
			// an id of 0.
			for _, tb := range tables {
				for i := range tb {
					tb[i] = 0
				}
				n := r.IntN(15)
				for i := 0; i < n; i++ {
					tb.set32(12*i, []uint32{1, 5, 6, 'W', 40, 41, 255, 256, 0x105, uint32(1 + r.IntN(45)), r.Uint32() | 1}[r.IntN(11)])
					tb.set32(12*i+4, []uint32{0, 1, 1, 0x1000000, r.Uint32()}[r.IntN(5)])
					tb.set32(12*i+8, r.Uint32())
				}
				// (Of the values of the last, of the id 0, not read.)
				tb.set32(12*n+4, []uint32{0, r.Uint32()}[r.IntN(2)])
				tb.set32(12*n+8, r.Uint32())
			}
			for i := 0; i < 41; i++ {
				guides.setPtr(4*i, strs[r.IntN(len(strs))])
			}
			// The item (of its flags at 12, and its data at 736: of a byte, or the name of a
			// guide).
			item := newObject(t)
			item.set32(12, []uint32{0, 1, 2, 3, 4, 5, 6, 7, 8, 0x10, r.Uint32()}[r.IntN(11)])
			data := newCmem(t, 16)
			if r.IntN(2) == 0 {
				copy(data, strs[r.IntN(len(strs))])
			} else {
				data[0] = []uint8{0, 1, 5, 6, 7, 'W', 255, uint8(r.Uint32())}[r.IntN(8)]
			}
			item.setPtr(736, data)
			ret = ctest_sub_4F2700((*server.Object)(intPtr(item.addr(0))))
		case 3:
			// The polygons (of random bytes, of the flags of their use at 84), their count (of up
			// to 39), and the name (of up to 30 characters).
			for i := range slots {
				slots[i] = uint8(r.Uint32())
			}
			for i := 0; i < 40; i++ {
				slots.set32(140*i+84, []uint32{0, 1, 1, r.Uint32()}[r.IntN(4)])
			}
			next.set32(0, []uint32{0, 1, 2, 10, 39, uint32(r.IntN(40))}[r.IntN(6)])
			for i := range name {
				name[i] = uint8(r.Uint32())
			}
			n := []int{0, 1, 2, 5, 10, 30}[r.IntN(6)]
			for i := 0; i < n; i++ {
				name[i] = uint8('a' + r.IntN(26))
			}
			name[n] = 0
			// Zero the Scripts pointer slot of the polygon that NewPolygon will overwrite
			// so its Go write barrier does not shade random bytes.
			targetIdx := next.u32(0)
			if targetIdx > 1 {
				for i := uint32(1); i < targetIdx && i < 40; i++ {
					if slots.u32(140*int(i)+84) == 0 {
						targetIdx = i
						break
					}
				}
			}
			if targetIdx < 40 {
				slots.set32(140*int(targetIdx), 0)
			}
			p := ctest_sub_421230()
			off := int32(uintptr(p)) - base
			// (Of the names of the scripts, of 256 bytes, the test frees.)
			var scripts []byte
			if off >= 0 && off%140 == 0 && int(off) < len(slots) {
				slot := cmem(slots[off : off+140])
				if sp := unsafe.Pointer(uintptr(slot.u32(0))); sp != nil {
					scripts = cmemAt(sp, 256).clone()
					ctestFree(sp)
					slot.set32(0, 0xEEEEEEEE)
				}
			}
			ret = []any{off, next.u32(0), slots.clone(), scripts}
		default:
			// The waypoint (of 516 bytes), of blocks of random bytes freed before it.
			var olds []unsafe.Pointer
			for i := 0; i < 3; i++ {
				m := cmemAt(ctestCalloc(516), 516)
				for j := range m {
					m[j] = uint8(r.Uint32())
				}
				olds = append(olds, m.ptr(0))
			}
			for _, p := range olds {
				ctestFree(p)
			}
			p := ctest_sub_579E70()
			ret = []any{p != nil, cmemAt(p, 516).clone()}
			ctestFree(p)
		}
		res = append(res, ret)
	}
	require.Equal(t, "1b37831a8daebc2149de2ac2017ba7cc090f1c94", hashResults(res...))
}
