package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/interp"
)

// Unit tests of C functions of the allocations of the channels of the audio (of their drivers),
// the removals of the channels of their list with their frees, and the frees of all the drivers of
// the audio. The expected values are those of the original C code.

func TestAudioChannelAllocsRemovalsDriverFrees(t *testing.T) {
	var ticks uint64
	oldTicks := interp.PlatformTicks
	interp.PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { interp.PlatformTicks = oldTicks })
	// The audio (at dword_587000_155144: of its lists of the drivers at 0 and of the channels at
	// 12, and its lock count at 24), and the flag of the drivers (at 1193332).
	audio := cvar(ctestvar_dword_587000_155144()).restored(t)
	drvFlag := cmemmap(0x5D4594, 1193332, 4).restored(t)
	t.Cleanup(func() { ctest226Reset([20]int32{}, 0, 0, 0) })
	// The callbacks of the tests (of the batch 226), and their ids, and the update function of the
	// channels (sub_4873C0).
	funcs := make(map[uint32]uint32)
	cbs := make([]uint32, 20)
	for i := range cbs {
		cbs[i] = uint32(uintptr(ctest226Callback(i)))
		funcs[cbs[i]] = 0xC0000000 | uint32(i)
	}
	funcs[uint32(uintptr(ctestfn_sub_4873C0()))] = 0xC0000100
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
		// channel that sub_4871C0 allocates (at extra, of 264 bytes, freed or not; of the 16 bytes
		// before it too, for the counts of the drivers of its address).
		var mems testMems
		var extra uint32
		ref := func(v uint32) uint32 {
			if id, ok := funcs[v]; ok {
				return id
			}
			if extra != 0 && v-extra+16 < 280 {
				return 0xB0000000 | (v - extra + 16)
			}
			return mems.ref(v)
		}
		allRefs := func(int) bool { return true }
		// The timers of the channels (at 88) are of their values, of no refs.
		chRef := func(off int) bool { return off < 88 || off >= 184 }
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
		// The drivers of the channels: at 16 of blocks of 128 bytes, of their definitions at 12
		// and their counts at 16; and the indexes of the channels in them (of the slots of the
		// drivers in their blocks: -10 to 21).
		count := func() uint32 {
			return []uint32{0, 0, 1, 2, 0x7FFFFFFF, 0x80000000, 0x80000001, 0xFFFFFFFF, word()}[r.IntN(9)]
		}
		idx := func() uint32 {
			return uint32([]int32{0, 1, 15, 16, -1, -2, -3, r.Int32N(16), r.Int32N(32) - 10}[r.IntN(9)])
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			// The allocation of a channel of the driver (the first one), of its index and its
			// format (of none, or of 28 bytes). The definition of the driver is of its functions at
			// 28 (the init of the channel: of a result other than 0, the C code frees the channel,
			// by the function at 32 of the definition of its driver) and 32, and of its table of
			// the functions of the voices at 36. The callbacks poke the channel (of 264 bytes,
			// logged of them): its driver (to the second one), its index, or words.
			def, def2 := newCmem(t, 40), newCmem(t, 40)
			drvs := []cmem{newCmem(t, 128), newCmem(t, 128)}
			format := newCmem(t, 28)
			mems = testMems{drvs[0], drvs[1], def, def2, format, table, table2}
			fill(drvs[0], drvs[1], def, def2, format)
			for _, d := range []cmem{def, def2} {
				d.set32(28, cbs[r.IntN(20)])
				d.set32(32, cbs[r.IntN(20)])
				d.set32(36, []uint32{0, uint32(tbl().addr(0)), word()}[r.IntN(3)])
			}
			drvs[0].setPtr(16+12, def)
			drvs[1].setPtr(16+12, []cmem{def, def2}[r.IntN(2)])
			for _, d := range drvs {
				d.set32(16+16, count())
			}
			i := idx()
			if int32(i) == -3 {
				// The slot -3 is the definition of the driver (at 12): the C code sets it to the
				// channel, and of a free of the channel, it calls the function at 32 of the
				// channel, of none.
				rets[funcs[def.u32(28)]&0xFF] = 0
			}
			fmtPtr := format.ptr(0)
			if r.IntN(3) == 0 {
				fmtPtr = nil
			}
			var off, val uint32
			switch r.IntN(5) {
			case 0:
				off, val = 20, uint32(drvs[1].addr(16))
			case 1:
				off, val = 24, idx()
			case 2:
				off, val = []uint32{12, 16, 60, 192, 212, 216, 256}[r.IntN(7)], word()
			}
			if off == 24 && int32(i) == -2 {
				// The slot -2 is the count of the driver (at 16): the C code sets it to the
				// channel, and of a free of the channel of another index, it uncounts it, of the
				// sign of the address of the channel.
				val = i
			}
			ctest226Reset(rets, 264, off, val)
			p := ctest_sub_4871C0((*nox_audio_driver_t)(drvs[0].ptr(16)), int32(i), fmtPtr)
			n, log := ctest226Log()
			require.NotZero(t, n)
			extra = log[0][1]
			out := []any{p != nil, uint32(uintptr(p)) == extra, fmtPtr != nil}
			if p != nil {
				out = append(out, words(cmemAt(p, 264), chRef))
				ctestFree(p)
			}
			ret = append(out, words(drvs[0], allRefs), words(drvs[1], allRefs), words(def, allRefs), words(def2, allRefs),
				words(format, allRefs), logs(chRef))
		case 1:
			// The frees of all the drivers (of memory the C code frees) of the list of the audio
			// (of up to 4, or of no audio), of their definitions (at 12, of their functions at 24
			// and their flags at 12), and the flag of the drivers. The callbacks poke the drivers
			// (of 88 bytes, logged of them): their definitions (to another one), or words.
			head := newCmem(t, 28)
			def, def2 := newCmem(t, 40), newCmem(t, 40)
			mems = testMems{head, def, def2}
			fill(head, def, def2)
			for _, d := range []cmem{def, def2} {
				d.set32(24, cbs[r.IntN(20)])
				d.set32(12, []uint32{0, 1, 2, 3, 0xFFFFFFFF, 0xFFFFFFFE, word()}[r.IntN(7)])
			}
			ctest_nox_common_list_clear_425760((*nox_list_item_t)(head.ptr(0)))
			var drivers []cmem
			for i := r.IntN(5); i > 0; i-- {
				d := newOwned(88)
				fill(d)
				d.setPtr(12, []cmem{def, def, def2}[r.IntN(3)])
				drivers = append(drivers, d)
				mems = append(mems, d)
			}
			for i := len(drivers) - 1; i >= 0; i-- {
				ctest_sub_425900(head.ptr(0), drivers[i].ptr(0))
			}
			audio.setPtr(0, head)
			if len(drivers) == 0 && r.IntN(2) == 0 {
				audio.set32(0, 0)
			}
			drvFlag.set32(0, []uint32{1, 2, 0xFFFFFFFF, word()}[r.IntN(4)])
			var off, val uint32
			switch r.IntN(3) {
			case 0, 1:
				off, val = 12, uint32(def2.addr(0))
			case 2:
				off, val = []uint32{0, 4, 8, 16, 20, 24}[r.IntN(6)], word()
			}
			ctest226Reset(rets, 88, off, val)
			ctest_sub_4870A0()
			ret = []any{len(drivers), ref(audio.u32(0)), words(head, allRefs), words(def, allRefs), words(def2, allRefs),
				drvFlag.u32(0), logs(allRefs)}
		default:
			// The removal of the channel (of memory the C code frees) of its list (of the channels
			// of the audio at 12, of up to 3 items of the tests; or of its own links), of the lock
			// count of the audio (at 24), and its free: of its voices (of up to 4, of memory the C
			// code frees, in its list), of its driver (at 20, the first one) and its index (at 24).
			// The callbacks poke the voices and the channel: the driver (to the second one) and
			// the index of the channel (after the call of the definition, at 32), the channels of
			// the voices, their tables, their flags, their samples and their functions at 148.
			head := newCmem(t, 28)
			items := []cmem{newCmem(t, 12), newCmem(t, 12), newCmem(t, 12)}
			ch := newOwned(312)
			ch2 := newCmem(t, 264)
			drvs := []cmem{newCmem(t, 128), newCmem(t, 128)}
			def, def2 := newCmem(t, 40), newCmem(t, 40)
			mems = testMems{head, items[0], items[1], items[2], ch, ch2, drvs[0], drvs[1], def, def2, table, table2}
			fill(head, items[0], items[1], items[2], ch, ch2, drvs[0], drvs[1], def, def2)
			for _, d := range []cmem{def, def2} {
				d.set32(32, cbs[r.IntN(20)])
			}
			drvs[0].setPtr(16+12, def)
			drvs[1].setPtr(16+12, []cmem{def, def2}[r.IntN(2)])
			for _, d := range drvs {
				d.set32(16+16, count())
			}
			ch.set32(20, uint32(drvs[0].addr(16)))
			ch.set32(24, idx())
			for _, c := range []cmem{ch, ch2} {
				c.set32(192, []uint32{0, 1, 2, 0x80000000, 0x7FFFFFFF, 0xFFFFFFFF, word()}[r.IntN(7)])
				c.set32(212, []uint32{0, 1, 2, 0x80000000, 0x7FFFFFFF, 0xFFFFFFFF, word()}[r.IntN(7)])
			}
			head.set32(24, []uint32{0, 0, 1, 2, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFF, 0xFFFFFFFE, word()}[r.IntN(9)])
			audio.setPtr(0, head)
			if r.IntN(4) == 0 {
				ctest_nox_common_list_clear_425760((*nox_list_item_t)(ch.ptr(0)))
			} else {
				lst := items[:r.IntN(4)]
				pos := r.IntN(len(lst) + 1)
				lst = append(append(append([]cmem{}, lst[:pos]...), ch), lst[pos:]...)
				ctest_nox_common_list_clear_425760((*nox_list_item_t)(head.ptr(12)))
				for i := len(lst) - 1; i >= 0; i-- {
					ctest_sub_425900(head.ptr(12), lst[i].ptr(0))
				}
			}
			var voices []cmem
			for i := r.IntN(5); i > 0; i-- {
				v := newOwned(312)
				fill(v)
				v.set32(12, []uint32{0, 1, 2, 0xFFFFFFFF, word()}[r.IntN(5)])
				v.set32(124, flags())
				for off := 136; off <= 148; off += 4 {
					v.set32(off, cb())
				}
				v.setPtr(132, ch)
				v.setPtr(172, tbl())
				voices = append(voices, v)
				mems = append(mems, v)
			}
			ctest_nox_common_list_clear_425760((*nox_list_item_t)(ch.ptr(200)))
			for i := len(voices) - 1; i >= 0; i-- {
				ctest_sub_425900(ch.ptr(200), voices[i].ptr(0))
			}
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
			ctest_sub_487680(ch.ptr(0))
			ret = []any{len(voices), words(head, allRefs), words(items[0], allRefs), words(items[1], allRefs),
				words(items[2], allRefs), words(ch2, allRefs), words(drvs[0], allRefs), words(drvs[1], allRefs),
				words(def, allRefs), words(def2, allRefs), logs(allRefs)}
		}
		res = append(res, ret)
	}
	require.Equal(t, "b5c22647a1dd9d9d959150f740a6a156c9dbab13", hashResults(res...))
}
