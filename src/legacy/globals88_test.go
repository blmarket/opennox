package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

// testSounds are the audio events of a server, as they are made.
type testSounds struct {
	evs []testSound
}

type testSound struct {
	id   sound.ID
	obj  uintptr
	pos  *types.Pointf
	kind int
	code uint32
}

// traceSounds records the audio events of the server, until the end of the test.
func traceSounds(t testing.TB, s *server.Server) *testSounds {
	ts := &testSounds{}
	old := s.Audio.Trace
	s.Audio.Trace = func(id sound.ID, obj *server.Object, pos *types.Pointf, kind int, code uint32) {
		ts.evs = append(ts.evs, testSound{id: id, obj: uintptr(unsafe.Pointer(obj)), pos: pos, kind: kind, code: code})
	}
	t.Cleanup(func() { s.Audio.Trace = old })
	return ts
}

// take is the sounds since the last take (of their ids, objects as refs of the blocks, positions,
// kinds and codes).
func (ts *testSounds) take(refs testMems) []any {
	var res []any
	for _, e := range ts.evs {
		var pos any = "nopos"
		if e.pos != nil {
			pos = *e.pos
		}
		res = append(res, int(e.id), exactRef(refs, uint32(e.obj)), pos, e.kind, e.code)
	}
	ts.evs = ts.evs[:0]
	return res
}

// Unit tests of C functions that play sounds: of engaging modifiers, the deaths of potions and imp
// eggs, the hits of objects, the pickups of foods, and the materials of items. The expected values
// are those of the original C code.

func TestSoundsOfEffectsDeaths(t *testing.T) {
	s := newTestServer(t)
	snd := traceSounds(t, s)
	var res []any
	for seed := uint64(0); seed < 1500; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.SetFrame([]uint32{0, 3, 4, 30, 31, 100, r.Uint32()}[r.IntN(7)])
		testDeleted = testDeleted[:0]
		snd.evs = snd.evs[:0]
		a1, a2 := newObject(t), newObject(t)
		for _, o := range []cmem{a1, a2} {
			for i := 0; i < 8; i++ {
				o[16+i] = uint8(r.Uint32())
			}
			o.set32(8, []uint32{0, 1, 4, 0x1000, 5, 0x1004, r.Uint32()}[r.IntN(7)])
			o.set16(24, []uint16{0, 8, 0x10, 0x18, 0x4, uint16(r.Uint32())}[r.IntN(6)])
			o[440] = uint8(r.Uint32())
		}
		// (Of the frames before, around those of the hits.)
		a1.set32(136, s.Frame()-[]uint32{0, 3, 4, 30, 31, r.Uint32()}[r.IntN(6)])
		// (Of a table of sounds at 700, and data at 748.)
		sounds, ud := newCmem(t, 4), newCmem(t, 400)
		sounds.set32(0, uint32(r.IntN(1000)))
		a1.setPtr(700, sounds)
		ud.set32(320, r.Uint32())
		a1.setPtr(748, ud)
		refs := testMems{a1, a2}
		p2 := a2.addr(0)
		if r.IntN(8) == 0 {
			p2 = 0
		}
		var ret any
		switch r.IntN(14) {
		case 0:
			ctest_sub_4DFB50(a1.addr(0), a2.addr(0))
		case 1:
			ctest_sub_4DFD10(a1.addr(0), a2.addr(0))
		case 2:
			ctest_nox_xxx_buff_4DFD80(a1.addr(0), a2.addr(0))
		case 3:
			ctest_nox_xxx_checkPoisonProtectEnch_4DFDE0(a1.addr(0), a2.addr(0))
		case 4:
			ctest_sub_4E0140(a1.addr(0), a2.addr(0))
		case 5:
			ctest_nox_xxx_diePotion_54CBB0((*nox_object_t)(intPtr(a1.addr(0))))
		case 6:
			ret = ctest_nox_xxx_dieImpEgg_54CAE0(a1.addr(0))
		case 7:
			ctest_sub_4EAAA0(a1.addr(0))
		case 8:
			ctest_sub_4EAAD0(a1.addr(0), (*server.Object)(intPtr(p2)))
		case 9:
			ret = ctest_sub_4F3DD0(a1.addr(0), (*nox_object_t)(intPtr(a2.addr(0))))
		case 10, 11:
			p1 := a1.addr(0)
			if r.IntN(8) == 0 {
				p1 = 0
			}
			ctest_sub_53A6C0((*nox_object_t)(intPtr(p1)), (*nox_object_t)(unsafe.Pointer(uintptr(p2))))
		default:
			p1 := a1.addr(0)
			if r.IntN(8) == 0 {
				p1 = 0
			}
			ctest_sub_53AAB0((*nox_object_t)(intPtr(p1)))
		}
		var dels []any
		for _, p := range testDeleted {
			dels = append(dels, exactRef(refs, uint32(uintptr(p))))
		}
		res = append(res, ret, snd.take(refs), dels, a1[:24].clone(), a2[:24].clone(), a1[440], a2[440], a1.u32(136), ud.u32(320))
	}
	require.Equal(t, "e4249711868f44e7fceb690608e309649383d604", hashResults(res...))
}
