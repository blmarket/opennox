package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/platform"
	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the walls and floors, the shapes, the links and the objects of the
// rooms of the generation of the maps, and the timeouts of the games. The expected values are
// those of the original C code.

func TestMapGenRoomsTimeouts(t *testing.T) {
	s := newTestServer(t)
	net := newTestNet(t)
	nl := newTestNetList(t, s)
	tp := &testPlatform{Platform: platform.Get()}
	platform.Set(tp)
	t.Cleanup(func() { platform.Set(tp.Platform) })
	var ticks uint64
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })
	shapes := cmemmap(0x5D4594, 1549820, 8).restored(t)
	timeout := cmemmap(0x587000, 4660, 4).restored(t)
	timer := cmemmap(0x5D4594, 3468, 8).restored(t)
	// The opposite directions (not loaded for the tests).
	opposite := cmemmap(0x587000, 254952, 16).restored(t)
	var res []any
	for seed := uint64(0); seed < 2000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32())
		net.reset(t, r)
		ncalls := 0
		tp.rand = func() int {
			ncalls++
			return []int{0, 0x7FFF, r.IntN(0x8000), r.IntN(0x8000)}[r.IntN(4)]
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			// The decor (of its walls and floors at 84, and their count at 88: of one at least, of
			// the list at least), of the walls and floors (of the next at 124).
			n := 1 + r.IntN(5)
			var wfs testMems
			for i := 0; i < n; i++ {
				wfs = append(wfs, newCmem(t, 128))
			}
			h, _ := linkList(wfs, 124, -1)
			decor := newCmem(t, 224)
			decor.set32(84, h)
			decor.set32(88, uint32(1+r.IntN(n)))
			p := ctest_sub_5244D0((*nox_mapgen_decor_t)(decor.ptr(0)))
			ret = []any{wfs.ref(uint32(uintptr(p))), ncalls}
		case 1:
			// The room (of its kind at 0, width at 12 and height at 16), and the chances.
			room := newCmem(t, 376)
			room.set32(0, uint32(1+r.IntN(5)))
			room.set32(12, []uint32{0, 1, 5, 0xFFFFFFFF, r.Uint32()}[r.IntN(5)])
			room.set32(16, []uint32{0, 1, 5, 0xFFFFFFFF, r.Uint32()}[r.IntN(5)])
			shapes.set32(0, []uint32{0, 50, 100, 0xFFFFFFFF, uint32(r.IntN(101))}[r.IntN(5)])
			shapes.set32(4, []uint32{0, 50, 100, 0xFFFFFFFF, uint32(r.IntN(101))}[r.IntN(5)])
			ret = []any{ctest_sub_4D5D20((*nox_mapgen_room_t)(room.ptr(0))), ncalls}
		case 2:
			// The rooms (of their links at 88, and counts at 216), and the direction.
			rooms := testMems{newCmem(t, 376), newCmem(t, 376)}
			for _, m := range rooms {
				for i := 88; i < 216; i++ {
					m[i] = 0xEE
				}
				for i := 0; i < 4; i++ {
					m.set8(216+i, uint8([]int{0, 1, 7, 8, r.IntN(9)}[r.IntN(5)]))
				}
			}
			for i, d := range r.Perm(4) {
				opposite.set32(4*i, uint32(d))
			}
			v := ctest_sub_521A70((*nox_mapgen_room_t)(rooms[0].ptr(0)), (*nox_mapgen_room_t)(rooms[1].ptr(0)), int32(r.IntN(4)))
			ret = []any{v, rooms.words()}
		case 3:
			// The room (of its objects at 368), of the objects (of their kinds at 0, and next at 24).
			// (The C code frees those of the kind 1.)
			room := newCmem(t, 376)
			var objs testMems
			var kinds []uint32
			for i, n := 0, r.IntN(6); i < n; i++ {
				k := uint32(r.IntN(3))
				var o cmem
				if k == 1 {
					o = newOwned(28)
				} else {
					o = newCmem(t, 28)
				}
				o.set32(0, k)
				objs = append(objs, o)
				kinds = append(kinds, k)
			}
			if len(objs) != 0 {
				h, _ := linkList(objs, 24, -1)
				room.set32(368, h)
			}
			p := ctest_sub_521C10((*nox_mapgen_room_t)(room.ptr(0)))
			var left []uint32
			for q := room.u32(368); q != 0; q = cmemAt(unsafe.Pointer(uintptr(q)), 28).u32(24) {
				left = append(left, objs.ref(q))
			}
			ret = []any{p == nil, kinds, left}
		default:
			ticks = []uint64{0, 1, r.Uint64()}[r.IntN(3)]
			timer.set32(0, r.Uint32())
			timer.set32(4, r.Uint32())
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 1, r.Uint32()}[r.IntN(3)]))
			ret = []any{ctest_sub_40A1F0(int32(r.Uint32())), timeout.u32(0)}
		}
		res = append(res, ret, nl.take(), net.sent())
	}
	require.Equal(t, "0cfac850051a908eecc810626e8e4d7fa0157f4c", hashResults(res...))
}
