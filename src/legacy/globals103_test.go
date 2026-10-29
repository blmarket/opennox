package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the updates of triggers (of their sounds, frames and script
// callbacks), and the pushes of the attacks of monsters. The expected values are those of the
// original C code.

func TestUpdateTrigger(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	vm := newTestScript(t, s)
	names := []string{"Wolf", "Trigger", "PressurePlate"}
	setTestTypes(t, s, names...)
	var inds []uint16
	for _, n := range names {
		inds = append(inds, uint16(s.Types.ByID(n).Ind2()))
	}
	// (The types of the triggers and plates, found once.)
	ids := cmemmap(0x5D4594, 2488676, 8).restored(t)
	sounds := []uint32{0, 5, 236, 874}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame(r.Uint32() & 0xFFFFFF)
		s.SetTickRate(uint32([]int{1, 30, 60}[r.IntN(3)]))
		snd.evs = snd.evs[:0]
		switch r.IntN(4) {
		case 0:
			ids.set32(0, 0)
			ids.set32(4, 0)
		case 1:
			// (Of other types found: of the plates (at 2488676), and the triggers (at 2488680), or
			// none of them.)
			ids.set32(0, []uint32{0, 0x01000000, r.Uint32()}[r.IntN(3)])
			ids.set32(4, []uint32{0, 0, uint32(inds[0]), r.Uint32()}[r.IntN(4)])
		}
		// A trigger (of a type and server, of the classes of the marks), of its flags at 16 (on, of
		// 0x1000000), its frame at 136, and its data at 748: of flags at 0, a value at 4, its state
		// at 8, callbacks at 20 and 28, and sounds at 36 and 40.
		o := newObject(t)
		setObjServer(t, o, s)
		o.set16(4, inds[r.IntN(len(inds))])
		o.set32(8, []uint32{0, 0x400000, 4, r.Uint32()}[r.IntN(4)])
		o.set32(16, []uint32{0, 0x1000000, r.Uint32()}[r.IntN(3)])
		o.set32(132, r.Uint32())
		o.set32(136, s.Frame()+uint32([]int{-1, 0, 1}[r.IntN(3)]))
		o.set32(148, r.Uint32())
		o.set32(152, r.Uint32()&^1)
		for k := 0; k < 32; k++ {
			o.set32(560+4*k, r.Uint32())
		}
		data := newCmem(t, 44)
		data.set32(0, uint32(r.IntN(16))|r.Uint32()&0xFFFFFF00)
		data.set32(4, r.Uint32()&0xFFFFFF)
		data[8] = uint8([]int{0, 1, 3, 5, r.IntN(256)}[r.IntN(5)])
		data.set32(36, sounds[r.IntN(len(sounds))])
		data.set32(40, sounds[r.IntN(len(sounds))])
		o.setPtr(748, data)
		mems := testMems{o, data}
		ret := ctest_nox_xxx_updateTrigger_53B1B0(o.addr(0))
		res = append(res, ret, o.u32(132), o.u32(136), o.u32(152), o[560:692].clone(), data.clone(), ids.clone(), snd.take(mems), vm.refs(mems))
	}
	require.Equal(t, "c5a0f36e720f104db1b94883b9ecf9c93a128b4f", hashResults(res...))
}

func TestMonsterPushAttacks(t *testing.T) {
	s := newTestServer(t)
	acts := []uint32{0, 1, 4, 7, 24, 25, 30, 31, 40, 55}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		// (Words below 16 MB, of no addresses of blocks: the stacks are hashed of their refs.)
		low := func() uint32 { return r.Uint32() & 0xFFFFFF }
		resetTestServer(s)
		s.SetFrame(low())
		obj, ud := newTestMonster(t)
		setObjServer(t, obj, s)
		obj.set32(8, []uint32{2, 2, 2, 0, 4}[r.IntN(5)])
		// The stack of actions (of 24 items of 24 bytes at 552, its index at 544), not started.
		for i := 0; i < 24; i++ {
			ud.set32(552+24*i, acts[r.IntN(len(acts))])
			for k := 1; k < 5; k++ {
				ud.set32(552+24*i+4*k, low())
			}
			ud.set32(552+24*i+20, 0)
		}
		ud[544] = uint8(int8([]int{-1, 0, 0, 1, 2, 5, 16, 17, 18, 19, 20, 21, 22, 23}[r.IntN(14)]))
		ud.set32(528, acts[r.IntN(len(acts))])
		// (Of the flags at 1440, and the info at 484 of the value at 212.)
		ud.set32(1440, []uint32{0, 0x40, low()}[r.IntN(3)])
		info := newCmem(t, 216)
		info.set32(212, low())
		ud.setPtr(484, info)
		// The target (of its position at 56).
		a2 := newObject(t)
		a2.set32(56, low()|uint32(1+r.IntN(7))<<24)
		a2.set32(60, low()|uint32(1+r.IntN(7))<<24)
		mems := testMems{ud, obj, a2, info}
		ret := mems.ref(uint32(uintptr(ctest_sub_531D50(obj.addr(0), a2.addr(0)))))
		var words []any
		for off := 0; off < 1450; off += 4 {
			words = append(words, mems.ref(ud.u32(off)))
		}
		res = append(res, ret, words)
	}
	require.Equal(t, "d6a02f7c71c8ac83936ef8c5f91c7663874f580e", hashResults(res...))
}
