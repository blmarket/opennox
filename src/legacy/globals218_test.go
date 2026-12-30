package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the stops of the sounds of the audio events: the stops of the
// sounds, of all the sounds, of the sounds of the first event of the table of the events, of the
// last sounds of the events over their limits, and the steps of the states of the sounds. The
// expected values are those of the original C code.

func TestAudioSoundsStops(t *testing.T) {
	s := newTestServer(t)
	var ticks uint64
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })
	// The flag of the sounds on (at 1045432), the free list of the sounds (at 1045436), the flag
	// of the sounds enabled (at 126996 of 0x587000), the channel of the sounds (at 1045428), the
	// timers of the sounds (at 127004 of 0x587000), the list of the sounds (at 840612, of the
	// memory after its head as a sound: of the loops on the head of the lists empty), and the
	// table of the lists of the events (at 839892: 6 rows of 10 lists of 12 bytes).
	on := cvar(ctestvar_dword_5d4594_1045432()).restored(t)
	free := cvar(ctestvar_dword_5d4594_1045436()).restored(t)
	enabled := cvar(ctestvar_dword_587000_126996()).restored(t)
	sndChannel := cvar(ctestvar_dword_5d4594_1045428()).restored(t)
	sndTimers := cvar(ctestvar_dword_587000_127004()).restored(t)
	sndHead := cmemmap(0x5D4594, 840612, 576).restored(t)
	head := sndHead[:12]
	table := cmemmap(0x5D4594, 839892, 720).restored(t)
	t.Cleanup(func() { ctest183Reset([20]int32{}, 0, 0) })
	// The callbacks of the voices (of the tests of the batch 183), and the functions of the voices
	// that sub_452580 sets, of their ids.
	funcs := make(map[uint32]uint32)
	cbs := make([]uint32, 20)
	for i := range cbs {
		cbs[i] = uint32(uintptr(ctest183Callback(i)))
		funcs[cbs[i]] = 0xC0000000 | uint32(i)
	}
	funcs[uint32(uintptr(ctestfn_sub_452770()))] = 0xD0000001
	funcs[uint32(uintptr(ctestfn_sub_4526F0()))] = 0xD0000002
	funcs[uint32(uintptr(ctestfn_sub_4526D0()))] = 0xD0000003
	// A block is of a voice (at 0, of 312 bytes), the link of the free list of its sound (at 312),
	// and its sound (at 316, of 576 bytes).
	const so = 316
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		resetTestServer(s)
		s.Rand.Other.Reset(r.IntN(1 << 12))
		ticks = []uint64{0, 1, 1000, uint64(r.Uint32()), r.Uint64()}[r.IntN(5)]
		word := func() uint32 {
			return []uint32{0, 0, 1, 0xFFFFFFFF, r.Uint32() & 0xFFFF, 0xFFFF0000 | r.Uint32()}[r.IntN(6)]
		}
		fill := func(ms ...cmem) {
			for _, m := range ms {
				for off := 0; off+4 <= len(m); off += 4 {
					m.set32(off, word())
				}
			}
		}
		flags := func() uint32 {
			return []uint32{0, 1, 2, 4, 5, 0x10, 0x11, 0x14, 0x15, 0xFFFFFFFF, word()}[r.IntN(11)]
		}
		cb := func() uint32 {
			if r.IntN(3) == 0 {
				return 0
			}
			return cbs[10+r.IntN(10)]
		}
		// The tables of the functions of the drivers of the voices (of the callbacks 0 to 15, and
		// of the callbacks 4 to 19), and the return values of the callbacks.
		table1, table2 := newCmem(t, 64), newCmem(t, 64)
		for i := 0; i < 16; i++ {
			table1.set32(4*i, cbs[i])
			table2.set32(4*i, cbs[4+i])
		}
		tbl := func() cmem {
			if r.IntN(4) == 0 {
				return table2
			}
			return table1
		}
		var rets [20]int32
		for i := range rets {
			rets[i] = int32(word())
		}
		// The samples (of their counts at 12): of a pool, or in the voices, the sounds and the
		// events (of their counts over words of them).
		pool := newCmem(t, 64)
		for off := 0; off < 64; off += 4 {
			pool.set32(off, []uint32{0, 1, 2, 3, 0x80000000, r.Uint32() & 0xFF}[r.IntN(6)])
		}
		fh := newCmem(t, 4)
		fh.set32(0, word())
		free.setPtr(0, fh)
		ctest_nox_common_list_clear_425760((*nox_list_item_t)(head.ptr(0)))
		sndHead.set32(24, 1|word())
		for k := 0; k < 60; k++ {
			ctest_nox_common_list_clear_425760((*nox_list_item_t)(table.ptr(12 * k)))
		}
		mems := testMems{head, table, fh, pool, table1, table2}
		// The events (of their flags at 4, volumes at 20, priorities at 48, counts at 52 and
		// limits at 56 of their sounds, the list of their sounds at 88, their items of the table
		// at 112, and the ranges of the random values at 68 to 80 and the flag at 192 of the starts
		// of their sounds).
		evs := []cmem{newCmem(t, 200), newCmem(t, 200), newCmem(t, 200)}
		for _, ev := range evs {
			fill(ev)
			mems = append(mems, ev)
		}
		sndHead.setPtr(36, evs[r.IntN(3)])
		n := 1 + r.IntN(5)
		blks := make([]cmem, n)
		for i := range blks {
			blks[i] = newCmem(t, so+576)
			fill(blks[i])
			mems = append(mems, blks[i])
		}
		sample := func(b cmem) uint32 {
			switch r.IntN(8) {
			case 0:
				return uint32(blks[r.IntN(n)].addr([]int{20, 40, 60, 168, 188, 240}[r.IntN(6)]))
			case 1:
				return uint32(b.addr(so + []int{12, 16, 268}[r.IntN(3)]))
			case 2:
				return uint32(evs[r.IntN(3)].addr(40))
			default:
				return uint32(pool.addr(4 * r.IntN(13)))
			}
		}
		for _, b := range blks {
			snd, other := b[so:], blks[r.IntN(n)]
			b.set32(124, flags())
			for off := 136; off <= 148; off += 4 {
				b.set32(off, cb())
			}
			b.setPtr(172, tbl())
			b.set32(152, []uint32{uint32(snd.addr(0)), uint32(snd.addr(0)), uint32(snd.addr(0)), uint32(other.addr(so)), 0, word()}[r.IntN(6)])
			snd.set32(24, []uint32{0, 0, 1, 2, 2, 3, 0xFD, 0xFE, 0xFF, 0xFFFFFFFF, word()}[r.IntN(11)])
			snd.set32(28, []uint32{0, 1, 2, 3, 4, word()}[r.IntN(6)])
			snd.setPtr(36, evs[r.IntN(3)])
			for k := 0; k < 32; k++ {
				snd.set32(40+4*k, sample(b))
			}
			snd.set32(168, []uint32{0, 1, 2, 3, 0xFFFFFFFF, 0x80000000, 32, uint32(r.IntN(33))}[r.IntN(8)])
			snd.set32(176, []uint32{0, uint32(b.addr(0)), uint32(b.addr(0)), uint32(b.addr(0)), uint32(other.addr(0))}[r.IntN(5)])
		}
		ref := func(v uint32) uint32 {
			if id, ok := funcs[v]; ok {
				return id
			}
			return mems.ref(v)
		}
		// The words of the memory (of the pointers as refs).
		words := func() []uint32 {
			var w []uint32
			for _, m := range mems {
				for off := 0; off+4 <= len(m); off += 4 {
					w = append(w, ref(m.u32(off)))
				}
			}
			return w
		}
		// The log of the callbacks: their ids, and their voices and the words of the voices (as
		// refs).
		logs := func() []any {
			n, log := ctest183Log()
			out := []any{n}
			for _, l := range log {
				w := []uint32{l[0]}
				for j := 1; j < 80; j++ {
					w = append(w, ref(l[j]))
				}
				out = append(out, w)
			}
			return out
		}
		// The callbacks poke the sounds after their voices: their links (of the list of the sounds
		// and of the events), flags, states, counts of samples and ids.
		poke := func() {
			var off, val uint32
			switch r.IntN(8) {
			case 0:
				off, val = so+24, word()
			case 1:
				off, val = so+28, word()
			case 2:
				off, val = so+280, word()
			case 3:
				off, val = so+168, []uint32{0, 1, 2, 32}[r.IntN(4)]
			case 4:
				off, val = so, uint32(head.addr(0))
			case 5:
				off, val = so+12, word()
			}
			ctest183Reset(rets, off, val)
		}
		// insert puts the items at off of the blocks in the list.
		insert := func(list unsafe.Pointer, items []cmem, off int) {
			for i := len(items) - 1; i >= 0; i-- {
				ctest_sub_425900(list, items[i].ptr(off))
			}
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			// A sound.
			poke()
			ret = ctest_sub_4523D0(blks[r.IntN(n)].ptr(so))
		case 1:
			// The sounds of the list (of the sounds on or not), back to the free list.
			on.set32(0, []uint32{0, 1, 1, 1, word()}[r.IntN(5)])
			var list []cmem
			for _, i := range r.Perm(n)[:r.IntN(n+1)] {
				list = append(list, blks[i])
			}
			insert(head.ptr(0), list, so)
			poke()
			ret = ref(uint32(ctest_sub_4521F0()))
		case 2:
			// The events in the lists of the table (of the rows of their priorities, or not), the
			// sounds of the list (of the events), and a1 (a sound of the rows of the search: its
			// priority at 300 plus the one of its event).
			for _, ev := range evs {
				ev.set32(48, []uint32{0, 1, 2, word()}[r.IntN(4)])
				if r.IntN(4) != 0 {
					ctest_sub_425900(table.ptr(120*r.IntN(6)+12*r.IntN(10)), ev.ptr(112))
				}
			}
			var list []cmem
			for _, i := range r.Perm(n)[:r.IntN(n+1)] {
				list = append(list, blks[i])
			}
			insert(head.ptr(0), list, so)
			a, ev := blks[r.IntN(n)][so:], evs[r.IntN(3)]
			a.setPtr(36, ev)
			rows := []uint32{0xFFFFFFFF, 0, 1, 2, 3, 4, 5, 6, 6, 6, 0x80000000}[r.IntN(11)]
			a.set32(300, rows-ev.u32(48))
			poke()
			ret = uintptr(ctest_sub_452120((*soundInstance)(intPtr(a.addr(0)))))
		case 3:
			// The sounds of the event (in its list at 88, of their timers at 188 and states at
			// 28), of the flag 0x10 of the event (at 4) of the order of their states, its volume
			// (at 20: a tenth of it is the distance of the timers to the timer of a1), its count of
			// sounds (at 52) and its limit (at 56); a1 (a sound of the event, of its timer).
			a := blks[0][so:]
			ev := evs[r.IntN(3)]
			a.setPtr(36, ev)
			ctest_nox_common_list_clear_425760((*nox_list_item_t)(ev.ptr(88)))
			items := blks[1 : 1+r.IntN(n)]
			insert(ev.ptr(88), items, so+12)
			thr := []uint32{0, 1, 2, 5, 100, r.Uint32() & 0xFFF}[r.IntN(6)]
			ev.set32(20, (thr*10+uint32(r.IntN(10)))<<16|r.Uint32()&0xFFFF)
			v3 := r.Uint32() & 0xFFFF
			a.set32(188, v3<<16|r.Uint32()&0xFFFF)
			for _, it := range items {
				d := []int32{0, 1, -1, int32(thr), -int32(thr), int32(thr) - 1, 1 - int32(thr), int32(thr) + 1, -1 - int32(thr), int32(r.Uint32())}[r.IntN(10)]
				it.set32(so+188, (uint32(int32(v3)+d)&0xFFFF)<<16|r.Uint32()&0xFFFF)
				it.set32(so+28, []uint32{0, 0, 1, 2, 4, word()}[r.IntN(6)])
			}
			ev.set8(4, []uint8{0, 0x10, 0xFF, 0xEF, 8, 0x18, uint8(r.Uint32())}[r.IntN(7)])
			cnt := []uint32{0, 1, 2, 3, uint32(len(items)), 0xFFFFFFFF, 0x7FFFFFFF, 0x80000000, word()}[r.IntN(9)]
			ev.set32(52, cnt)
			ev.set32(56, []uint32{0, 0, cnt, cnt + 1, cnt + 2, cnt - 1, 1, 0xFFFFFFFF, 0x80000000, word()}[r.IntN(10)])
			poke()
			ret = ctest_sub_451BE0((*soundInstance)(intPtr(a.addr(0))))
		default:
			// The sound (of its state at 28, its next state at 32, of 2 never: of a loop of the
			// state 2 of its time passed, and its time at 288), of the sounds enabled or not, and
			// the starts of the sounds (sub_452580): of the flag of its event (at 192), the channel
			// of the sounds (of its voices at 200, of their kinds at 12, priorities at 120 and
			// flags at 124), the priorities (at 48 of the event and at 300 of the sound), the
			// ranges of its random values (at 68 to 80) and its flag 8 (at 4).
			b := blks[r.IntN(n)]
			a := b[so:]
			ev := evs[r.IntN(3)]
			a.setPtr(36, ev)
			enabled.set32(0, []uint32{0, 1, 1, 1, word()}[r.IntN(5)])
			a.set32(28, []uint32{0, 0, 1, 2, 2, 2, 3, 4, 4, 5, 0xFFFFFFFF, word()}[r.IntN(12)])
			a.set32(32, []uint32{0, 0, 1, 3, 4, 4, 5, 0xFFFFFFFF, 0xFFFFFFFE}[r.IntN(9)])
			t32 := uint64(uint32(ticks))
			ts := []uint64{t32 - 1, t32, t32 + 1, ticks, ticks - 1, ticks + 1, 1<<32 | (t32 - 1), 0, 0xFFFFFFFFFFFFFFFF}[r.IntN(9)]
			*(*uint64)(a.ptr(288)) = ts
			ev.set32(192, []uint32{0, 1, 1, word()}[r.IntN(4)])
			ev.set32(48, []uint32{0, 1, 100, word()}[r.IntN(4)])
			a.set32(300, []uint32{0, 1, 27, word()}[r.IntN(4)])
			lo := uint32(r.IntN(1000))
			ev.set32(76, lo)
			ev.set32(80, lo+uint32(r.IntN(100)))
			lo2 := []uint32{0, 32, 33, 34, uint32(r.IntN(1000))}[r.IntN(5)]
			ev.set32(68, lo2)
			ev.set32(72, lo2+[]uint32{0, 0, 1, 2, 100}[r.IntN(5)])
			ev.set8(4, []uint8{0, 8, 8, 0xFF, 0xF7, uint8(r.Uint32())}[r.IntN(6)])
			ch := newCmem(t, 264)
			fill(ch)
			mems = append(mems, ch)
			ctest_nox_common_list_clear_425760((*nox_list_item_t)(ch.ptr(200)))
			var voices []cmem
			for i := r.IntN(3); i > 0; i-- {
				// (Of the size of the blocks: the callbacks poke them past their voices.)
				v := newCmem(t, so+576)
				fill(v)
				v.set32(12, []uint32{1, 1, 1, 0}[r.IntN(4)])
				v.set32(120, []uint32{0, 1, 127, 0xFFFFFFFF, word()}[r.IntN(5)])
				v.set32(124, []uint32{0, 0, 1, 0x15, 4, 0x10}[r.IntN(6)])
				for off := 136; off <= 148; off += 4 {
					v.set32(off, cb())
				}
				v.setPtr(172, tbl())
				voices = append(voices, v)
				mems = append(mems, v)
			}
			insert(ch.ptr(200), voices, 0)
			sndChannel.set32(0, 0)
			if r.IntN(4) != 0 {
				sndChannel.setPtr(0, ch)
			}
			sndTimers.set32(0, []uint32{0, word(), uint32(ch.addr(88))}[r.IntN(3)])
			poke()
			ctest_sub_452510(a.addr(0))
			ret = s.Rand.Other.Index()
		}
		res = append(res, ret, ref(free.u32(0)), words(), logs())
	}
	require.Equal(t, "d59d91b24035da177e15b581f75c8f02e3e6c799", hashResults(res...))
}
