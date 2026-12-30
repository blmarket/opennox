package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/audio"
	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of lists, rectangles and windows (GAME1.c, GAME1_1.c, GAME1_2.c,
// GAME2_1.c, GAME2_2.c, GAME2_3.c, GAME3_2.c, MixPatch.c and client__gui__window.c). The expected
// values are those of the original C code.

func TestListNext(t *testing.T) {
	l := newTestList(t, 3, true)
	require.Nil(t, ctest_nox_common_list_getNextSafe_4258A0(nil))
	require.Nil(t, ctest_nox_common_list_getFirstSafe_425890(nil))
	for _, next := range []func(unsafe.Pointer) unsafe.Pointer{
		ctest_nox_common_list_getNextSafe_4258A0, ctest_nox_common_list_getFirstSafe_425890,
		ctest_nox_common_list_getNext_425940, ctest_sub_4168F0, ctest_sub_416910, ctest_sub_425A60,
		ctest_sub_425BE0, ctest_nox_common_maplist_next_4D09C0,
	} {
		require.Equal(t, l.items[0].ptr(0), next(l.head.ptr(0)))
		require.Equal(t, l.items[1].ptr(0), next(l.items[0].ptr(0)))
		require.Equal(t, l.items[2].ptr(0), next(l.items[1].ptr(0)))
		require.Nil(t, next(l.items[2].ptr(0)))
	}
	// An item with no next.
	it := newCmem(t, 12)
	require.Nil(t, ctest_nox_common_list_getNext_425940(it.ptr(0)))
	// An item that is its own end.
	it.setPtr(0, l.items[1])
	l.items[1].setPtr(8, l.items[1])
	require.Nil(t, ctest_nox_common_list_getNext_425940(it.ptr(0)))
	require.Equal(t, int32(0), ctest_sub_487C80((*audio.SampleBufHeader)(intPtr(it.addr(0)-8))))
	l.items[1].set32(8, 0)
	require.Equal(t, l.items[1].addr(0), ctest_sub_487C80((*audio.SampleBufHeader)(intPtr(it.addr(0)-8))))

	team := newCmem(t, ctestTeamMembers+12)
	ctest_nox_common_list_clear_425760((*nox_list_item_t)(team.ptr(ctestTeamMembers)))
	require.Nil(t, ctest_sub_425BC0((*nox_player_team_t)(team.ptr(0))))
	m := newCmem(t, 12)
	ctest_sub_425900(team.ptr(ctestTeamMembers), m.ptr(0))
	require.Equal(t, m.ptr(0), ctest_sub_425BC0((*nox_player_team_t)(team.ptr(0))))
}

func TestListCursor(t *testing.T) {
	l := newTestList(t, 2, true)
	cur := newCmem(t, 4)
	for _, next := range []func(unsafe.Pointer) unsafe.Pointer{ctest_sub_487100, ctest_sub_4875D0, ctest_sub_4877F0} {
		cur.setPtr(0, l.head)
		require.Equal(t, l.items[0].ptr(0), next(cur.ptr(0)))
		require.Equal(t, l.items[1].ptr(0), next(cur.ptr(0)))
		require.Nil(t, next(cur.ptr(0)))
		require.Equal(t, uint32(0), cur.u32(0))
		require.Nil(t, next(cur.ptr(0)))
	}
}

// newTestChannel is an audio channel with voices in its list (at 200).
func newTestChannel(t *testing.T, voices []cmem) cmem {
	ch := newCmem(t, 256)
	ctest_nox_common_list_clear_425760((*nox_list_item_t)(ch.ptr(200)))
	for i := len(voices) - 1; i >= 0; i-- {
		ctest_sub_425900(ch.ptr(200), voices[i].ptr(0))
	}
	return ch
}

func TestChannelVoices(t *testing.T) {
	var res []int
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		var voices []cmem
		for i := 0; i < r.IntN(6); i++ {
			v := newCmem(t, 184)
			v.set32(8, uint32(i+1)) // not the end of the list
			v.set32(12, uint32(r.IntN(3)-1))
			v.set32(120, uint32(r.IntN(5)+125))
			v.set32(124, []uint32{0, 1, 4, 0x10, 0x15, 2}[r.IntN(6)])
			v.set32(180, []uint32{0, 0x666, 0x667, 0x1000, 0xFFFFFFFF, 0xFFFFF999, 0xFFFFF9A0}[r.IntN(7)])
			voices = append(voices, v)
		}
		ch := newTestChannel(t, voices)
		out := newCmem(t, 4)
		first := ctest_sub_4877D0((*nox_audio_channel_t)(intPtr(ch.addr(0))), out.ptr(0))
		if len(voices) > 0 {
			require.Equal(t, voices[0].ptr(0), first)
		} else {
			require.Nil(t, first)
		}
		require.Equal(t, uint32(uintptr(first)), out.u32(0))
		p := ctest_sub_487810((*nox_audio_channel_t)(intPtr(ch.addr(0))), int32(r.IntN(3)-1))
		idx := -1
		for i, v := range voices {
			if v.ptr(0) == p {
				idx = i
			}
		}
		if idx < 0 {
			require.Nil(t, p)
		}
		res = append(res, idx)
	}
	require.Equal(t, "0d436a30db6fca1fff831605f12462b7ef1f330f", hashResults(res))

	// No free voices, and voices of the same priorities.
	res = nil
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		var voices []cmem
		for i := 0; i < 1+r.IntN(5); i++ {
			v := newCmem(t, 184)
			v.set32(8, uint32(i+1))
			v.set32(12, 1)
			v.set32(120, uint32(r.IntN(2)+125))
			v.set32(124, []uint32{1, 4, 0x11, 0x14}[r.IntN(4)])
			v.set32(180, uint32(r.IntN(3))*0x1000)
			voices = append(voices, v)
		}
		ch := newTestChannel(t, voices)
		p := ctest_sub_487810((*nox_audio_channel_t)(intPtr(ch.addr(0))), 1)
		idx := -1
		for i, v := range voices {
			if v.ptr(0) == p {
				idx = i
			}
		}
		res = append(res, idx)
	}
	require.Equal(t, "8bd89e097ac4aa015552c3b6c582055d8b220947", hashResults(res))
}

func TestSub486E90(t *testing.T) {
	var res []any
	for _, lock := range []uint32{0, 1, 5, 0xFFFFFFFF, 0x7FFFFFFF} {
		v := newCmem(t, 136)
		ch := newTestChannel(t, []cmem{v})
		v.setPtr(132, ch)
		ch.set32(192, 3)
		ch.set32(212, lock)
		res = append(res, ctest_sub_486E90((*nox_audio_voice_t)(v.ptr(0))), ch.u32(192), ch.u32(212))
		require.Equal(t, uint32(ch.addr(200)), ch.u32(200))
		require.Equal(t, uint32(v.addr(0)), v.u32(0))
	}
	require.Equal(t, "3a3db5c5f1856ca74b09e3f3a271a01e876b88a5", hashResults(res...))
}

func TestSub427C80(t *testing.T) {
	var res []int32
	a, b := newCmem(t, 16), newCmem(t, 16)
	for seed := uint64(0); seed < 20000; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 4; i++ {
			if seed%50 == 0 {
				a.set32(4*i, r.Uint32())
				b.set32(4*i, r.Uint32())
			} else {
				a.set32(4*i, uint32(r.IntN(13)-6))
				b.set32(4*i, uint32(r.IntN(13)-6))
			}
		}
		res = append(res, ctest_sub_427C80((*int4)(a.ptr(0)), (*int4)(b.ptr(0))))
	}
	require.Equal(t, "bdd7ff237d3306afcc0fe04c2fda057b96482988", hashResults(res))
}

func TestSub42C360(t *testing.T) {
	pkt := newCmem(t, 12)
	f1, f2 := newCmem(t, 16), newCmem(t, 16)
	f1.set32(12, 0xEE)
	require.Equal(t, f1.ptr(0), ctest_sub_42C360((*nox_packet_t)(pkt.ptr(0)), (*nox_packet_field_t)(f1.ptr(0))))
	require.Equal(t, f2.ptr(0), ctest_sub_42C360((*nox_packet_t)(pkt.ptr(0)), (*nox_packet_field_t)(f2.ptr(0))))
	require.Equal(t, []uint32{uint32(f2.addr(0)), uint32(f1.addr(0)), 0}, []uint32{pkt.u32(4), f2.u32(12), f1.u32(12)})
}

func TestWindowCopyDrawData(t *testing.T) {
	w := newCmem(t, ctestWindowSize)
	d := newCmem(t, ctestWndDataSize)
	for i := range d {
		d[i] = byte(i + 1)
	}
	require.Equal(t, int32(-2), ctest_nox_gui_windowCopyDrawData_46AF80(nil, d.ptr(0)))
	require.Equal(t, int32(-3), ctest_nox_gui_windowCopyDrawData_46AF80((*nox_window)(w.ptr(0)), nil))
	require.Equal(t, int32(0), ctest_nox_gui_windowCopyDrawData_46AF80((*nox_window)(w.ptr(0)), d.ptr(0)))
	require.Equal(t, []byte(d), []byte(w[36:36+ctestWndDataSize]))
	require.Zero(t, w[35])
	require.Zero(t, w[36+ctestWndDataSize])
}

func TestUtilRect(t *testing.T) {
	var res []any
	out, a, b := newCmem(t, 16), newCmem(t, 16), newCmem(t, 16)
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		for i := 0; i < 4; i++ {
			a.set32(4*i, uint32(r.IntN(13)-6))
			b.set32(4*i, uint32(r.IntN(13)-6))
		}
		out.set32(0, 0xEE)
		p := ctest_nox_xxx_utilRect_49F930((*int4)(out.ptr(0)), (*int4)(a.ptr(0)), (*int4)(b.ptr(0)))
		res = append(res, p != nil, out.clone())
	}
	require.Equal(t, "dd0e9128efec52055f237e3053dc5967df090329", hashResults(res...))
}

func TestSub9805EB(t *testing.T) {
	require.Nil(t, ctest_sub_9805EB(nil))
	var res []int
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		owner := newObject(t)
		objs := testObjects{}
		for i := 0; i < r.IntN(5); i++ {
			it := newObject(t)
			it.set32(8, []uint32{0, 0x2000000, 0x2001000}[r.IntN(3)])
			it.set32(16, []uint32{0, 16, 17}[r.IntN(3)])
			if i == 0 {
				owner.setPtr(504, it)
			} else {
				objs[i-1].setPtr(496, it)
			}
			objs = append(objs, it)
		}
		res = append(res, objs.index(uintptr(ctest_sub_9805EB((*nox_object_t)(owner.ptr(0))))))
	}
	require.Equal(t, "0dab134a89d652bfcaf75e65a080bdd7891f62f1", hashResults(res))
}

func TestWindowIsChild(t *testing.T) {
	var res []int32
	for seed := uint64(0); seed < 30; seed++ {
		tw := newTestWindows(t, seed, 1+int(seed%8))
		for _, a := range tw.w {
			for _, b := range tw.w {
				res = append(res, ctest_nox_window_is_child((*nox_window)(a.ptr(0)), (*nox_window)(b.ptr(0))))
			}
		}
	}
	w := newCmem(t, ctestWindowSize)
	require.Equal(t, int32(0), ctest_nox_window_is_child(nil, (*nox_window)(w.ptr(0))))
	require.Equal(t, int32(0), ctest_nox_window_is_child((*nox_window)(w.ptr(0)), nil))
	require.Equal(t, "9f9562df8264ca63054571f0f26a2729bf7b9dbb", hashResults(res))
}
