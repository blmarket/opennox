package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/interp"
)

// Unit tests of C functions of the voices of the audio: the releases of the voices of the sounds,
// the takes of the voices of the channel of the sounds, the frees and the allocations of the
// voices, and the starts of their samples. The expected values are those of the original C code.

// voicePtr is whether the word at off of a voice is a pointer (of a ref in the results): its
// links, its timers at 112 and 116, its channel, its functions, its owner, its table, its sample
// and its buffers. The others are values (of no refs: the timers are of random words).
func voicePtr(off int) bool {
	switch off {
	case 0, 4, 8, 112, 116, 132, 136, 140, 144, 148, 152, 172, 272, 276, 280, 284, 288, 292:
		return true
	}
	return false
}

// channelPtr is whether the word at off of a channel is a pointer: its timers at 184, its list of
// voices and its table of the functions of the voices.
func channelPtr(off int) bool {
	return off == 184 || off == 200 || off == 204 || off == 208 || off == 256
}

func TestAudioVoicesTakesStartsFrees(t *testing.T) {
	var ticks uint64
	oldTicks := interp.PlatformTicks
	interp.PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { interp.PlatformTicks = oldTicks })
	// The timers of the group of the voices (at 1193340), the channel of the sounds (at 1045428),
	// and the timers of the sounds (at 127004 of 0x587000).
	group := cmemmap(0x5D4594, 1193340, 4).restored(t)
	sndChannel := cvar(ctestvar_dword_5d4594_1045428()).restored(t)
	sndTimers := cvar(ctestvar_dword_587000_127004()).restored(t)
	t.Cleanup(func() { ctest183Reset([20]int32{}, 0, 0) })
	// The callbacks of the voices (of the tests of the batch 183), and their ids; the functions
	// of the voices that sub_4BD7C0 sets.
	funcs := make(map[uint32]uint32)
	cbs := make([]uint32, 20)
	for i := range cbs {
		cbs[i] = uint32(uintptr(ctest183Callback(i)))
		funcs[cbs[i]] = 0xC0000000 | uint32(i)
	}
	funcs[uint32(uintptr(ctestfn_sub_4BD8C0()))] = 0xD0000001
	funcs[uint32(uintptr(ctestfn_sub_4BD940()))] = 0xD0000002
	funcs[uint32(uintptr(ctestfn_sub_4BD9B0()))] = 0xD0000003
	var res []any
	for seed := uint64(0); seed < 4000; seed++ {
		r := newTestRand(seed)
		// (The seeds from 3000 are of the takes of the voices of sub_452810 only, of the busy
		// voices of sub_487810.)
		focus := seed >= 3000
		ticks = []uint64{0, 1, 1000, r.Uint64()}[r.IntN(4)]
		group.set32(0, []uint32{0, 0xFFFF0000 | r.Uint32(), r.Uint32() & 0xFFFF}[r.IntN(3)])
		word := func() uint32 {
			return []uint32{0, 0, 1, 0xFFFFFFFF, 0x80000000, r.Uint32() & 0xFFFF, 0xFFFF0000 | r.Uint32()}[r.IntN(7)]
		}
		cb := func() uint32 {
			if r.IntN(3) == 0 {
				return 0
			}
			return cbs[10+r.IntN(10)]
		}
		fill := func(ms ...cmem) {
			for _, m := range ms {
				for off := 0; off+4 <= len(m); off += 4 {
					m.set32(off, word())
				}
			}
		}
		flags := func() uint32 {
			return []uint32{0, 1, 2, 4, 5, 0x10, 0x11, 0x14, 0x15, 0x20, 0xFA, 0x100, 0x105, 0xFFFFFF00, 0xFFFFFFFF, word()}[r.IntN(16)]
		}
		// The tables of the functions of the drivers of the voices (of the callbacks 0 to 15, and
		// of the callbacks 4 to 19), and the return values of the callbacks.
		table, table2 := newCmem(t, 64), newCmem(t, 64)
		for i := 0; i < 16; i++ {
			table.set32(4*i, cbs[i])
			table2.set32(4*i, cbs[4+i])
		}
		tbl := func() cmem {
			if r.IntN(4) == 0 {
				return table2
			}
			return table
		}
		var rets [20]int32
		for i := range rets {
			rets[i] = int32([]uint32{0, 0, 1, 0xFFFFFFFF, word()}[r.IntN(5)])
		}
		// The refs of the pointers: of the callbacks, of the memory of the tests, and of the voice
		// that sub_4BD720 allocates (at extra, of 312 bytes, freed or not).
		var mems testMems
		var extra uint32
		ref := func(v uint32) uint32 {
			if id, ok := funcs[v]; ok {
				return id
			}
			if extra != 0 && v-extra < 312 {
				return 0xB0000000 | (v - extra)
			}
			return mems.ref(v)
		}
		words := func(m cmem, ptr func(off int) bool) []uint32 {
			var w []uint32
			for off := 0; off+4 <= len(m); off += 4 {
				v := m.u32(off)
				if ptr(off) {
					v = ref(v)
				}
				w = append(w, v)
			}
			return w
		}
		allPtrs := func(int) bool { return true }
		// The log of the callbacks: their ids, their voices and the words of the voices.
		logs := func() []any {
			n, log := ctest183Log()
			out := []any{n}
			for _, l := range log {
				w := []uint32{l[0], ref(l[1])}
				for j := 2; j < 80; j++ {
					v := l[j]
					if voicePtr(4 * (j - 2)) {
						v = ref(v)
					}
					w = append(w, v)
				}
				out = append(out, w)
			}
			return out
		}
		// newVoice sets the voice: random, of its flags, its functions (at 136 to 148) and its
		// table.
		newVoice := func(v cmem) {
			fill(v)
			v.set32(124, flags())
			for off := 136; off <= 148; off += 4 {
				v.set32(off, cb())
			}
			v.setPtr(172, tbl())
		}
		var ret any
		kind := r.IntN(5)
		if focus {
			kind = 1
		}
		switch kind {
		case 0:
			// The sound (at 312 of its memory, of 184 bytes: its flags at 24 and its voice at 176)
			// after a voice (at 0, of its owner at 152), and another voice (of a memory of the same
			// layout). The callbacks poke the voice of the sound (at 312+176 of their voices) to
			// one of the voices, or poke the voices.
			blk, blk2 := newCmem(t, 496), newCmem(t, 496)
			mems = testMems{blk, blk2, table, table2}
			fill(blk, blk2)
			voice, snd, voice2 := blk[:312], blk[312:], blk2[:312]
			for _, v := range []cmem{voice, voice2} {
				newVoice(v)
				v.set32(152, []uint32{uint32(snd.addr(0)), uint32(snd.addr(0)), uint32(snd.addr(0)), uint32(snd.addr(4)), uint32(snd.addr(0)) - 4, 0, word()}[r.IntN(7)])
			}
			snd.set8(24, []uint8{0, 1, 2, 3, 0xFD, 0xFF, uint8(r.Uint32())}[r.IntN(7)])
			snd.set32(176, []uint32{0, uint32(voice.addr(0)), uint32(voice.addr(0)), uint32(voice.addr(0)), uint32(voice2.addr(0))}[r.IntN(5)])
			var off, val uint32
			switch r.IntN(6) {
			case 0, 1:
				off, val = 312+176, []uint32{uint32(voice2.addr(0)), uint32(voice.addr(0))}[r.IntN(2)]
			case 2:
				off, val = []uint32{124, 152, 112, 140, 144}[r.IntN(5)], word()
			case 3:
				off, val = 148, cb()
			}
			ctest183Reset(rets, off, val)
			v := ctest_sub_452410(snd.addr(0))
			ptrs := func(off int) bool { return (off < 312 && voicePtr(off)) || off == 312+176 }
			ret = []any{ref(uint32(v)), words(blk, ptrs), words(blk2, ptrs), logs()}
		case 1:
			// The channel of the sounds (of none, or of the test: of its voices in its list at
			// 200), its voices (of their kinds at 12, their priorities at 120, their flags at 124
			// and their ages at 180), the timers of the sounds, a1 (the priority) and a2 (of its
			// flag 1 of the loops). The callbacks poke the voices.
			ch := newCmem(t, 264)
			fill(ch)
			mems = testMems{ch, table, table2}
			var voices []cmem
			for i := r.IntN(5); i > 0; i-- {
				v := newCmem(t, 312)
				newVoice(v)
				v.set32(12, []uint32{1, 1, 1, 0, 2, 0xFFFFFFFF}[r.IntN(6)])
				v.set32(120, []uint32{0, 1, 126, 127, 128, 0xFFFFFFFF, 0x80000000, 0x7FFFFFFF, r.Uint32() & 0xFF, word()}[r.IntN(10)])
				v.set32(180, []uint32{0, 0x666, 0x667, 0x1000, 0xFFFFFFFF, word()}[r.IntN(6)])
				if focus {
					// (Of the flag 1 only of the flags 0x15 too: sub_487810 takes the busy
					// voices of the flag 1 of the lowest priorities.)
					v.set32(124, []uint32{1, 1, 0x101, 0x21, 0x15, 0x11, 4, 0}[r.IntN(8)])
				}
				voices = append(voices, v)
				mems = append(mems, v)
			}
			ctest_nox_common_list_clear_425760((*nox_list_item_t)(ch.ptr(200)))
			for i := len(voices) - 1; i >= 0; i-- {
				ctest_sub_425900(ch.ptr(200), voices[i].ptr(0))
			}
			sndChannel.set32(0, 0)
			if r.IntN(8) != 0 {
				sndChannel.setPtr(0, ch)
			}
			sndTimers.set32(0, []uint32{0, word(), uint32(ch.addr(88))}[r.IntN(3)])
			a1 := []int32{-1, 0, 1, 126, 127, 128, 0x7FFFFFFF, -0x80000000, int32(r.Uint32())}[r.IntN(9)]
			if len(voices) > 0 && r.IntN(2) == 0 {
				a1 = int32(voices[r.IntN(len(voices))].u32(120)) + int32(r.IntN(3)) - 1
			}
			a2 := int8([]uint32{0, 1, 2, 3, 0xFF, 0xFE, r.Uint32()}[r.IntN(7)])
			var off, val uint32
			switch r.IntN(4) {
			case 0:
				off, val = []uint32{12, 16, 24, 116, 120, 124, 128}[r.IntN(7)], word()
			case 1:
				off, val = 148, cb()
			}
			ctest183Reset(rets, off, val)
			p := ctest_sub_452810(a1, a2)
			idx := -1
			for i, v := range voices {
				if v.ptr(0) == p {
					idx = i
				}
			}
			if idx < 0 {
				require.Nil(t, p)
			}
			var ws []any
			for _, v := range voices {
				ws = append(ws, words(v, voicePtr))
			}
			ret = []any{a1, a2, idx, ws, logs()}
		case 2:
			// The voice (of memory the C code frees), its channel (at 132) and its list (at 200:
			// of items of the tests and of the voice, or of the voice of its own links), and
			// another channel. The callbacks poke the voice: its channel, its table, its flags,
			// its function at 148 and its sample.
			voice := newOwned(312)
			ch, ch2 := newCmem(t, 264), newCmem(t, 264)
			items := []cmem{newCmem(t, 12), newCmem(t, 12), newCmem(t, 12)}
			mems = testMems{voice, ch, ch2, items[0], items[1], items[2], table, table2}
			newVoice(voice)
			fill(ch, ch2, items[0], items[1], items[2])
			for _, c := range []cmem{ch, ch2} {
				c.set32(192, []uint32{0, 1, 2, 0x80000000, 0x7FFFFFFF, 0xFFFFFFFF, word()}[r.IntN(7)])
				c.set32(212, []uint32{0, 1, 2, 0x80000000, 0x7FFFFFFF, 0xFFFFFFFF, word()}[r.IntN(7)])
			}
			voice.setPtr(132, ch)
			ctest_nox_common_list_clear_425760((*nox_list_item_t)(ch.ptr(200)))
			list := items[:r.IntN(4)]
			if r.IntN(4) == 0 {
				voice.setPtr(0, voice)
				voice.setPtr(4, voice)
			} else {
				pos := r.IntN(len(list) + 1)
				list = append(append(append([]cmem{}, list[:pos]...), voice), list[pos:]...)
			}
			for i := len(list) - 1; i >= 0; i-- {
				ctest_sub_425900(ch.ptr(200), list[i].ptr(0))
			}
			var off, val uint32
			switch r.IntN(6) {
			case 0:
				off, val = 132, uint32(ch2.addr(0))
			case 1:
				off, val = 172, uint32(tbl().addr(0))
			case 2:
				off, val = []uint32{124, 288}[r.IntN(2)], word()
			case 3:
				off, val = 148, cb()
			}
			ctest183Reset(rets, off, val)
			ctest_sub_4BDA60(voice.ptr(0))
			ret = []any{words(ch, channelPtr), words(ch2, channelPtr), words(items[0], allPtrs), words(items[1], allPtrs), words(items[2], allPtrs), logs()}
		case 3:
			// The channel (of its table of the functions of the voices at 256), and the voice that
			// sub_4BD720 allocates (freed by the tests, or by the C code of a result of its
			// function). The callbacks poke the voice: its table, its channel, its flags and its
			// sample.
			ch := newCmem(t, 264)
			fill(ch)
			mems = testMems{ch, table, table2}
			ch.setPtr(256, tbl())
			var off, val uint32
			switch r.IntN(4) {
			case 0:
				off, val = 172, uint32(tbl().addr(0))
			case 1:
				off, val = []uint32{124, 132, 288}[r.IntN(3)], word()
			}
			ctest183Reset(rets, off, val)
			p := ctest_sub_4BD720((*nox_audio_channel_t)(ch.ptr(0)))
			n, log := ctest183Log()
			require.NotZero(t, n)
			extra = log[0][1]
			out := []any{p != nil, uint32(uintptr(p)) == extra}
			if p != nil {
				out = append(out, words(cmemAt(p, 312), voicePtr))
				ctestFree(p)
			}
			ret = append(out, words(ch, channelPtr), logs())
		default:
			// The voice (of its flags at 124 and its sample at 288), its channel (at 132), and
			// the timers (of 3 timers of 32 bytes): of the voice at 16 and 176, at 112 and 116 (of
			// none, of the voice, of the channel, or of the tests, at 2 bytes past their memory
			// too), and of the channel at 88 and 184. The callbacks poke the voice: its flags, its
			// sample, its table and its timers.
			voice, ch := newCmem(t, 312), newCmem(t, 264)
			groups := []cmem{newCmem(t, 104), newCmem(t, 104), newCmem(t, 104)}
			mems = testMems{voice, ch, groups[0], groups[1], groups[2], table, table2}
			newVoice(voice)
			fill(ch, groups[0], groups[1], groups[2])
			timers := func(m cmem, off int) {
				for i := 0; i < 3; i++ {
					p := off + 32*i
					m.set32(p, []uint32{0, 1, 2, 3, 0xFFFFFFFF, 0xFFFFFFFD, word()}[r.IntN(7)])
					scale := []uint32{0x4000, 100, 0x2000}[i]
					m.set32(p+4, []uint32{scale << 16, scale<<16 | r.Uint32()&0xFFFF, 0, 0xFFFF0000, r.Uint32() & 0x3FFFFFFF, r.Uint32(), 0x60000000, 0x10000}[r.IntN(8)])
					m.set32(p+8, []uint32{m.u32(p + 4), scale << 16, word()}[r.IntN(3)])
				}
			}
			timers(voice, 16)
			timers(voice, 176)
			timers(ch, 88)
			for _, g := range groups {
				timers(g, 0)
				timers(g, 2)
			}
			ptr := func() uint32 {
				switch r.IntN(8) {
				case 0, 1:
					return 0
				case 2:
					return uint32(voice.addr(16))
				case 3:
					return uint32(voice.addr(176))
				case 4:
					return uint32(ch.addr(88))
				default:
					return uint32(groups[r.IntN(3)].addr(2 * r.IntN(2)))
				}
			}
			voice.set32(112, ptr())
			voice.set32(116, ptr())
			ch.set32(184, ptr())
			voice.setPtr(132, ch)
			voice.set32(288, []uint32{0, 0, 1, word(), uint32(groups[0].addr(0))}[r.IntN(5)])
			var off, val uint32
			switch r.IntN(5) {
			case 0, 1:
				off, val = []uint32{124, 124, 288, 16, 20}[r.IntN(5)], word()
			case 2:
				off, val = 172, uint32(tbl().addr(0))
			}
			ctest183Reset(rets, off, val)
			v := ctest_sub_4BDB40(voice.addr(0))
			ret = []any{v, words(voice, voicePtr), words(ch, channelPtr), groups[0].clone(), groups[1].clone(), groups[2].clone(), logs()}
		}
		res = append(res, ret)
	}
	require.Equal(t, "de5d9db6a939f3f959b6cc0acdecc8450e740ff7", hashResults(res...))
}
