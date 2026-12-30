package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/interp"
)

// Unit tests of C functions of the drivers of the audio (their allocations, and their removals of
// their list with their frees), the frees of the channels, the stops of the voices of the channel
// of the dialogs, and the starts of the samples of the voices of the sounds. The expected values
// are those of the original C code.

// voiceTimer is whether the word at off of a voice is of its timers (at 16 and 176): of random
// values, of no refs.
func voiceTimer(off int) bool {
	return (off >= 16 && off < 112) || (off >= 176 && off < 272)
}

func TestAudioDriversChannelsSoundStarts(t *testing.T) {
	var ticks uint64
	oldTicks := interp.PlatformTicks
	interp.PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { interp.PlatformTicks = oldTicks })
	// The channel of the voices of the dialogs (at 805984), and the flag of the drivers (at
	// 1193332).
	dlgChannel := cvar(ctestvar_dword_5d4594_805984()).restored(t)
	drvFlag := cmemmap(0x5D4594, 1193332, 4).restored(t)
	t.Cleanup(func() { ctest226Reset([20]int32{}, 0, 0, 0) })
	// The callbacks of the tests, and their ids.
	funcs := make(map[uint32]uint32)
	cbs := make([]uint32, 20)
	for i := range cbs {
		cbs[i] = uint32(uintptr(ctest226Callback(i)))
		funcs[cbs[i]] = 0xC0000000 | uint32(i)
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		ticks = []uint64{0, 1, 1000, r.Uint64()}[r.IntN(4)]
		word := func() uint32 {
			return []uint32{0, 0, 1, 0xFFFFFFFF, 0x80000000, r.Uint32() & 0xFFFF, 0xFFFF0000 | r.Uint32()}[r.IntN(7)]
		}
		fill := func(ms ...cmem) {
			for _, m := range ms {
				for off := 0; off+4 <= len(m); off += 4 {
					m.set32(off, word())
				}
			}
		}
		cb := func() uint32 {
			if r.IntN(3) == 0 {
				return 0
			}
			return cbs[10+r.IntN(10)]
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
		// The refs of the pointers: of the callbacks, of the memory of the tests, and of the
		// driver that sub_486FE0 allocates (at extra, of 88 bytes, freed or not).
		var mems testMems
		var extra uint32
		ref := func(v uint32) uint32 {
			if id, ok := funcs[v]; ok {
				return id
			}
			if extra != 0 && v-extra < 88 {
				return 0xB0000000 | (v - extra)
			}
			return mems.ref(v)
		}
		allRefs := func(int) bool { return true }
		words := func(m cmem, isRef func(off int) bool) []uint32 {
			var w []uint32
			for off := 0; off+4 <= len(m); off += 4 {
				v := m.u32(off)
				if isRef(off) {
					v = ref(v)
				}
				w = append(w, v)
			}
			return w
		}
		// The log of the callbacks: their ids, their arguments and the words of the arguments.
		logs := func(isRef func(off int) bool) []any {
			n, log := ctest226Log()
			out := []any{n}
			for _, l := range log {
				w := []uint32{l[0], ref(l[1])}
				for j := 2; j < 80; j++ {
					v := l[j]
					if isRef(4 * (j - 2)) {
						v = ref(v)
					}
					w = append(w, v)
				}
				out = append(out, w)
			}
			return out
		}
		// newVoice sets the voice: random, of its kind, its flags, its functions (at 136 to 148),
		// its channel and its table.
		newVoice := func(v, ch cmem) {
			fill(v)
			v.set32(12, []uint32{0, 1, 2, 0xFFFFFFFF, word()}[r.IntN(5)])
			v.set32(124, flags())
			for off := 136; off <= 148; off += 4 {
				v.set32(off, cb())
			}
			v.setPtr(132, ch)
			v.setPtr(172, tbl())
		}
		// list sets the list of the voices of the channel (at 200).
		list := func(ch cmem, voices []cmem) {
			ctest_nox_common_list_clear_425760((*nox_list_item_t)(ch.ptr(200)))
			for i := len(voices) - 1; i >= 0; i-- {
				ctest_sub_425900(ch.ptr(200), voices[i].ptr(0))
			}
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			// The stops of the voices of the channel of the dialogs (of none, or of the test: of
			// up to 5 voices in its list, of one block of 312 bytes each and 16 bytes after them).
			// The callbacks poke the voices: the words at 8 of the voices after them (at 320, to
			// the second voice), their kinds, their tables, their flags, their samples and their
			// functions at 148.
			ch := newCmem(t, 264)
			stops := newCmem(t, 5*312+16)
			mems = testMems{ch, stops, table, table2}
			fill(ch, stops)
			var voices []cmem
			for i := r.IntN(6); i > 0; i-- {
				v := stops[312*len(voices) : 312*(len(voices)+1)]
				newVoice(v, ch)
				voices = append(voices, v)
			}
			list(ch, voices)
			dlgChannel.set32(0, 0)
			if r.IntN(4) != 0 {
				dlgChannel.setPtr(0, ch)
			}
			var off, val uint32
			switch r.IntN(6) {
			case 0:
				off, val = 320, uint32(stops.addr(312))
			case 1:
				off, val = 172, uint32(tbl().addr(0))
			case 2:
				off, val = []uint32{124, 288, 12}[r.IntN(3)], word()
			case 3:
				off, val = 148, cb()
			}
			ctest226Reset(rets, 312, off, val)
			ctest_sub_431290()
			ret = []any{len(voices), words(stops, allRefs), words(ch, allRefs), ref(dlgChannel.u32(0)), logs(allRefs)}
		case 1:
			// The removal of the driver (of memory the C code frees) of its list (of a head and
			// up to 3 items of the tests, or of its own links), and its free, of its definition
			// (at 12, of its function at 24 and its flags at 12), and the flag of the drivers. The
			// callbacks poke the driver: its definition (to another one), or words.
			drv := newOwned(312)
			def, def2 := newCmem(t, 40), newCmem(t, 40)
			head := newCmem(t, 12)
			items := []cmem{newCmem(t, 12), newCmem(t, 12), newCmem(t, 12)}
			mems = testMems{drv, def, def2, head, items[0], items[1], items[2]}
			fill(drv, def, def2, head, items[0], items[1], items[2])
			for _, d := range []cmem{def, def2} {
				d.set32(24, cbs[r.IntN(20)])
				d.set32(12, []uint32{0, 1, 2, 3, 0xFFFFFFFF, 0xFFFFFFFE, word()}[r.IntN(7)])
			}
			drv.setPtr(12, def)
			if r.IntN(4) == 0 {
				ctest_nox_common_list_clear_425760((*nox_list_item_t)(drv.ptr(0)))
			} else {
				lst := items[:r.IntN(4)]
				pos := r.IntN(len(lst) + 1)
				lst = append(append(append([]cmem{}, lst[:pos]...), drv), lst[pos:]...)
				ctest_nox_common_list_clear_425760((*nox_list_item_t)(head.ptr(0)))
				for i := len(lst) - 1; i >= 0; i-- {
					ctest_sub_425900(head.ptr(0), lst[i].ptr(0))
				}
			}
			drvFlag.set32(0, []uint32{1, 2, 0xFFFFFFFF, word()}[r.IntN(4)])
			var off, val uint32
			switch r.IntN(3) {
			case 0, 1:
				off, val = 12, uint32(def2.addr(0))
			case 2:
				off, val = []uint32{0, 4, 16, 20, 24}[r.IntN(5)], word()
			}
			ctest226Reset(rets, 312, off, val)
			ctest_sub_487070(drv.ptr(0))
			ret = []any{words(head, allRefs), words(items[0], allRefs), words(items[1], allRefs), words(items[2], allRefs),
				words(def, allRefs), words(def2, allRefs), drvFlag.u32(0), logs(allRefs)}
		case 2:
			// The allocation of a driver of the definition (of its functions at 20 and 24, and its
			// flags at 12): freed by the tests, or by the C code of a result of the function at 20.
			// The callbacks poke the driver (of 88 bytes, logged of them): its definition (to
			// another one), or words.
			def, def2 := newCmem(t, 40), newCmem(t, 40)
			mems = testMems{def, def2}
			fill(def, def2)
			for _, d := range []cmem{def, def2} {
				d.set32(20, cbs[r.IntN(20)])
				d.set32(24, cbs[r.IntN(20)])
				d.set32(12, []uint32{0, 1, 2, 3, 0xFFFFFFFF, 0xFFFFFFFE, word()}[r.IntN(7)])
			}
			var off, val uint32
			switch r.IntN(4) {
			case 0, 1:
				off, val = 12, uint32(def2.addr(0))
			case 2:
				off, val = []uint32{0, 4, 8, 16, 20, 24, 84}[r.IntN(7)], word()
			}
			ctest226Reset(rets, 88, off, val)
			p := ctest_sub_486FE0(def.addr(0))
			n, log := ctest226Log()
			require.NotZero(t, n)
			extra = log[0][1]
			out := []any{p != nil, uint32(uintptr(p)) == extra}
			if p != nil {
				out = append(out, words(cmemAt(p, 88), allRefs))
				ctestFree(p)
			}
			ret = append(out, words(def, allRefs), words(def2, allRefs), logs(allRefs))
		case 3:
			// The free of the channel (of memory the C code frees): of its voices (of up to 4, of
			// memory the C code frees, in its list), of its driver (at 20, at 16 of a block of 128
			// bytes, of its definition at 12 and its count at 16) and its index (at 24, of the
			// slots of the drivers in their blocks: -10 to 21). The callbacks poke the voices and
			// the channel: the driver and the index of the channel (after the call of the
			// definition, at 32), the channels of the voices, their tables, their flags, their
			// samples and their functions at 148.
			ch := newOwned(312)
			ch2 := newCmem(t, 264)
			drvs := []cmem{newCmem(t, 128), newCmem(t, 128)}
			def, def2 := newCmem(t, 40), newCmem(t, 40)
			mems = testMems{ch, ch2, drvs[0], drvs[1], def, def2, table, table2}
			fill(ch, ch2, drvs[0], drvs[1], def, def2)
			for _, d := range []cmem{def, def2} {
				d.set32(32, cbs[r.IntN(20)])
			}
			drvs[0].setPtr(16+12, def)
			drvs[1].setPtr(16+12, []cmem{def, def2}[r.IntN(2)])
			for _, d := range drvs {
				d.set32(16+16, []uint32{0, 0, 1, 2, 0x7FFFFFFF, 0x80000000, 0x80000001, 0xFFFFFFFF, word()}[r.IntN(9)])
			}
			idx := func() uint32 {
				return uint32([]int32{0, 1, 15, 16, -1, -2, -3, r.Int32N(16), r.Int32N(32) - 10}[r.IntN(9)])
			}
			ch.set32(20, uint32(drvs[0].addr(16)))
			ch.set32(24, idx())
			for _, c := range []cmem{ch, ch2} {
				c.set32(192, []uint32{0, 1, 2, 0x80000000, 0x7FFFFFFF, 0xFFFFFFFF, word()}[r.IntN(7)])
				c.set32(212, []uint32{0, 1, 2, 0x80000000, 0x7FFFFFFF, 0xFFFFFFFF, word()}[r.IntN(7)])
			}
			var voices []cmem
			for i := r.IntN(5); i > 0; i-- {
				v := newOwned(312)
				newVoice(v, ch)
				voices = append(voices, v)
				mems = append(mems, v)
			}
			list(ch, voices)
			var off, val uint32
			switch r.IntN(7) {
			case 0:
				off, val = 20, uint32(drvs[1].addr(16))
			case 1:
				off, val = 24, idx()
			case 2:
				off, val = 132, uint32(ch2.addr(0))
			case 3:
				off, val = 172, uint32(tbl().addr(0))
			case 4:
				off, val = []uint32{124, 288}[r.IntN(2)], word()
			case 5:
				off, val = 148, cb()
			}
			ctest226Reset(rets, 312, off, val)
			ctest_sub_4872C0((*nox_audio_channel_t)(ch.ptr(0)))
			ret = []any{len(voices), words(ch2, allRefs), words(drvs[0], allRefs), words(drvs[1], allRefs),
				words(def, allRefs), words(def2, allRefs), logs(allRefs)}
		default:
			// The start of the sample of the voice of the sound (at 176: the voice at 0 of a block
			// of 612 bytes, of the sound at 312, of its owner at 152), of the sample of the sound
			// (at 296: of none, of a sample of its link at 8, of none or of an item, or of another
			// voice of the same layout), of its flags at 24 and its state at 28. The voices are of
			// their flags at 124, their tables, their channel at 132, and the timers (of 3 timers
			// of 32 bytes): of the voices at 16 and 176, at 112 and 116 (of none, of the voice, of
			// the channel, or of the tests, at 2 bytes past their memory too), and of the channel
			// at 88 and 184. Of a fifth of the tests, the sound is at 112 of the voice (its voice
			// at 176 is the sample of the voice at 288, which the C code sets to the sample of the
			// sound, the other voice). The callbacks poke the voices: the memory after them (the
			// flags, the state, the voice and the sample of the sound), their flags, their samples
			// and their tables.
			alias := r.IntN(5) == 0
			blk, blk2 := newCmem(t, 612), newCmem(t, 612)
			ch := newCmem(t, 264)
			groups := []cmem{newCmem(t, 104), newCmem(t, 104), newCmem(t, 104)}
			samp, item := newCmem(t, 24), newCmem(t, 24)
			mems = testMems{blk, blk2, ch, groups[0], groups[1], groups[2], samp, item, table, table2}
			fill(blk, blk2, ch, groups[0], groups[1], groups[2], samp, item)
			voice, voice2 := blk[:312], blk2[:312]
			so := 312
			if alias {
				so = 112
			}
			snd := blk[so : so+300]
			timers := func(m cmem, off int) {
				for i := 0; i < 3; i++ {
					p := off + 32*i
					m.set32(p, []uint32{0, 1, 2, 3, 0xFFFFFFFF, 0xFFFFFFFD, word()}[r.IntN(7)])
					scale := []uint32{0x4000, 100, 0x2000}[i]
					m.set32(p+4, []uint32{scale << 16, scale<<16 | r.Uint32()&0xFFFF, 0, 0xFFFF0000, r.Uint32() & 0x3FFFFFFF, r.Uint32(), 0x60000000, 0x10000}[r.IntN(8)])
					m.set32(p+8, []uint32{m.u32(p + 4), scale << 16, word()}[r.IntN(3)])
				}
			}
			ptr := func() uint32 {
				switch r.IntN(8) {
				case 0, 1:
					return 0
				case 2:
					return uint32(voice.addr(16))
				case 3:
					return uint32(voice2.addr(176))
				case 4:
					return uint32(ch.addr(88))
				default:
					return uint32(groups[r.IntN(3)].addr(2 * r.IntN(2)))
				}
			}
			for _, v := range []cmem{voice, voice2} {
				v.set32(124, flags())
				for off := 136; off <= 148; off += 4 {
					v.set32(off, cb())
				}
				v.setPtr(172, tbl())
				timers(v, 16)
				timers(v, 176)
				v.setPtr(132, ch)
			}
			timers(ch, 88)
			for _, g := range groups {
				timers(g, 0)
				timers(g, 2)
			}
			for _, v := range []cmem{voice, voice2} {
				v.set32(112, ptr())
				v.set32(116, ptr())
			}
			ch.set32(184, ptr())
			item.set32(8, []uint32{uint32(item.addr(0)), word()}[r.IntN(2)])
			samp.set32(8, []uint32{0, uint32(item.addr(0)), uint32(item.addr(0))}[r.IntN(3)])
			voice2.set32(8, []uint32{0, uint32(item.addr(0))}[r.IntN(2)])
			snd.set32(24, []uint32{0, 1, 2, 3, 0xFD, 0xFF, 0xFFFFFFFF, word()}[r.IntN(8)])
			snd.set32(28, word())
			snd.setPtr(176, voice)
			voice.set32(152, []uint32{uint32(snd.addr(0)), uint32(snd.addr(0)), uint32(snd.addr(0)), uint32(snd.addr(4)), uint32(snd.addr(0)) - 4, 0, word()}[r.IntN(7)])
			if alias {
				snd.setPtr(296, voice2)
			} else {
				snd.set32(296, []uint32{0, uint32(samp.addr(0)), uint32(samp.addr(0)), uint32(voice2.addr(0))}[r.IntN(4)])
			}
			var off, val uint32
			switch r.IntN(6) {
			case 0, 1:
				off, val = []uint32{312 + 24, 312 + 28, 312 + 176, 312 + 296}[r.IntN(4)], word()
			case 2:
				off, val = []uint32{124, 288}[r.IntN(2)], word()
			case 3:
				off, val = 172, uint32(tbl().addr(0))
			}
			ctest226Reset(rets, 312, off, val)
			v := ctest_sub_452490(snd.ptr(0))
			blkRef := func(off int) bool { return off >= 312 || !voiceTimer(off) }
			chRef := func(off int) bool { return off < 88 || off >= 184 }
			ret = []any{alias, v, words(blk, blkRef), words(blk2, blkRef), words(ch, chRef), groups[0].clone(), groups[1].clone(),
				groups[2].clone(), words(samp, allRefs), words(item, allRefs), logs(func(off int) bool { return !voiceTimer(off) })}
		}
		res = append(res, ret)
	}
	require.Equal(t, "6d8662f5670ded3170103224b15b6466db9c6cee", hashResults(res...))
}
