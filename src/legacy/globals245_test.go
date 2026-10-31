package legacy

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the frees of the sounds (of their stops, of their sample cache and
// of their free list), of the news of the audio sample caches (of their free lists of the data
// chunks and of the sample entries), and of the frees of the tables of the images of the draws of
// the records of the drawables. The expected values are those of the original C code.

func TestSoundsFreesCachesDrawRecords(t *testing.T) {
	// The flag of the sounds on (at 1045432), the free list of the sounds (at 1045436), the sample
	// cache of the sounds (at 1045424), and the list of the sounds (at 840612, of the memory after
	// its head as a sound).
	on := cvar(ctestvar_dword_5d4594_1045432()).restored(t)
	free := cvar(ctestvar_dword_5d4594_1045436()).restored(t)
	cacheVar := cvar(ctestvar_dword_5d4594_1045424()).restored(t)
	sndHead := cmemmap(0x5D4594, 840612, 576).restored(t)
	head := sndHead[:12]
	t.Cleanup(func() { ctest183Reset([20]int32{}, 0, 0) })
	// The callbacks of the voices (of the tests of the batch 183), and their ids.
	funcs := make(map[uint32]uint32)
	cbs := make([]uint32, 20)
	for i := range cbs {
		cbs[i] = uint32(uintptr(ctest183Callback(i)))
		funcs[cbs[i]] = 0xC0000000 | uint32(i)
	}
	// A pointer that free rejects (odd, into memory of the tests), for the pointers that the C code
	// does not free: of an abort of the tests if it does.
	pad := newCmem(t, 64)
	bad := uint32(pad.addr(33))
	// A block is of a voice (at 0, of 312 bytes), the link of the free list of its sound (at 312),
	// and its sound (at 316, of 576 bytes).
	const so = 316
	// The slots of the images of the record of the drawable of sub_44C7B0: 55 rows of 66 words at
	// 52, of their words 0 to 53.
	var slots []int
	for b := 0; b < 55; b++ {
		for w := 0; w < 54; w++ {
			slots = append(slots, 52+264*b+4*w)
		}
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		word := func() uint32 {
			return []uint32{0, 0, 1, 0xFFFFFFFF, r.Uint32() & 0xFFFF, 0xFFFF0000 | r.Uint32()}[r.IntN(6)]
		}
		small := func() uint32 {
			return []uint32{0, 1, 0xFFFF, r.Uint32() & 0xFFFF}[r.IntN(4)]
		}
		fill := func(ms ...cmem) {
			for _, m := range ms {
				for off := 0; off+4 <= len(m); off += 4 {
					m.set32(off, word())
				}
			}
		}
		var ret any
		switch r.IntN(3) {
		case 0:
			// The flag of the sounds on, and the free list of the sounds (of memory the C code
			// frees, of its head of a word), or none (of no sounds freed: the C code puts them in
			// it).
			on.set32(0, []uint32{0, 1, 1, 1, word()}[r.IntN(5)])
			var freed testMems
			var fl cmem
			if r.IntN(4) != 0 {
				fl = newOwned(4)
				fl.set32(0, small())
				freed = append(freed, fl)
			}
			free.setPtr(0, fl)
			ctest_nox_common_list_clear_425760(head.ptr(0))
			sndHead.set32(24, word())
			// The extra sound (of a block too), out of the list, of its links to the head: the
			// callbacks of the voices link it to the list (of the next of their sounds), for the
			// free of the sounds of the flag 1 after the stops.
			extra := newCmem(t, so+576)
			fill(extra)
			extra.setPtr(so, head)
			extra.setPtr(so+4, head)
			extra.set32(so+24, []uint32{0, 1, 1, 3, word()}[r.IntN(5)])
			// The samples of the sounds (of their counts at 12), of a pool.
			pool := newCmem(t, 64)
			for off := 0; off < 64; off += 4 {
				pool.set32(off, []uint32{0, 1, 2, 3, 0x80000000, r.Uint32() & 0xFF}[r.IntN(6)])
			}
			// The table of the functions of the drivers of the voices (of the callbacks 0 to 15).
			table := newCmem(t, 64)
			for i := 0; i < 16; i++ {
				table.set32(4*i, cbs[i])
			}
			live := testMems{head, extra, pool, table}
			n := r.IntN(5)
			if fl == nil && on.u32(0) != 0 {
				n = 0
			}
			blks := make([]cmem, n)
			for i := range blks {
				b := newCmem(t, so+576)
				fill(b)
				snd := b[so:]
				// The voice (of its flags at 124, its function at 148, its table at 172 and its
				// owner at 152: the sound of its block, or not).
				b.set32(124, []uint32{0, 1, 4, 5, 0x10, 0x15, word()}[r.IntN(7)])
				b.set32(148, []uint32{0, cbs[16+r.IntN(4)]}[r.IntN(2)])
				b.setPtr(172, table)
				b.set32(152, []uint32{uint32(snd.addr(0)), uint32(snd.addr(0)), uint32(snd.addr(0)), 0, word()}[r.IntN(5)])
				// The sound (of its flags at 24, state at 28, samples at 40 and their count at
				// 168, and its voice at 176: of its block, or none).
				snd.set32(24, []uint32{0, 0, 1, 2, 2, 3, 0xFE, 0xFF, word()}[r.IntN(9)])
				snd.set32(28, []uint32{0, 1, 2, 3, 4, word()}[r.IntN(6)])
				for k := 0; k < 32; k++ {
					snd.set32(40+4*k, uint32(pool.addr(4*r.IntN(13))))
				}
				snd.set32(168, []uint32{0, 0, 1, 2, 3, 32, 0xFFFFFFFF, 0x80000000}[r.IntN(8)])
				snd.set32(176, []uint32{uint32(b.addr(0)), uint32(b.addr(0)), uint32(b.addr(0)), 0}[r.IntN(4)])
				blks[i] = b
				live = append(live, b)
			}
			// The list of the sounds (most of them, in an order).
			for _, i := range r.Perm(n) {
				if r.IntN(5) != 0 {
					ctest_sub_425900(head.ptr(0), blks[i].ptr(so))
				}
			}
			// The pokes of the callbacks into their voices: of the next of their sounds (to the
			// extra sound), their flags, ids and counts of the samples.
			var off, val uint32
			switch r.IntN(6) {
			case 0, 1:
				off, val = so, uint32(extra.addr(so))
			case 2:
				off, val = so+24, word()
			case 3:
				off, val = so+280, word()
			case 4:
				off, val = so+168, []uint32{0, 1, 2}[r.IntN(3)]
			}
			ctest183Reset([20]int32{}, off, val)
			// The cache (of memory the C code frees), or none: of its free lists of the chunks (at
			// 4) and of the entries (at 8) of memory the C code frees, or none, and of its entries
			// (after a word of their free lists, of their data chunks after a word too) in its
			// list, of their caches at 52 (of the cache, of free lists of the kinds of them, or
			// another one of the tests).
			other, o4, o8 := newCmem(t, 28), newCmem(t, 4), newCmem(t, 4)
			other.setPtr(4, o4)
			other.setPtr(8, o8)
			o4.set32(0, 0xE4)
			o8.set32(0, 0xE8)
			live = append(live, other, o4, o8)
			var cc cmem
			if r.IntN(4) != 0 {
				cc = newOwned(28)
				freed = append(freed, cc)
				var f4, f8 cmem
				if r.IntN(4) != 0 {
					f4 = newOwned(4)
					f4.set32(0, 0xF4)
					freed = append(freed, f4)
				}
				if r.IntN(4) != 0 {
					f8 = newOwned(4)
					f8.set32(0, 0xF8)
					freed = append(freed, f8)
				}
				cc.set32(0, small())
				cc.setPtr(4, f4)
				cc.setPtr(8, f8)
				cc.set32(24, small())
				ctest_nox_common_list_clear_425760(cc.ptr(12))
				for i, ne := 0, r.IntN(4); i < ne; i++ {
					e := newCmem(t, 88)
					e.set32(4+8, uint32(i+1))
					e.set32(4+12, uint32(r.IntN(2)))
					ctest_nox_common_list_clear_425760(e.ptr(4 + 32))
					live = append(live, e)
					nc := r.IntN(3)
					for j := 0; j < nc; j++ {
						c := newCmem(t, 28)
						c.set32(4+8, uint32(j+1))
						c.set32(4+20, 0xEE)
						ctest_sub_425900(e.ptr(4+32), c.ptr(4))
						live = append(live, c)
					}
					e.setPtr(4+52, other)
					if f8 != nil && (f4 != nil || nc == 0) && r.IntN(3) != 0 {
						e.setPtr(4+52, cc)
					}
					ctest_sub_425900(cc.ptr(12), e.ptr(4))
				}
			}
			cacheVar.setPtr(0, cc)
			ctest_sub_451970()
			// The globals, the log of the callbacks (their ids, their voices and the words of the
			// voices), and the words of the memory of the tests (of the refs of the memory freed
			// too, of the ids of the callbacks).
			all := append(freed, live...)
			ref := func(v uint32) uint32 {
				if id, ok := funcs[v]; ok {
					return id
				}
				return all.ref(v)
			}
			nl, log := ctest183Log()
			logs := []any{nl}
			for _, l := range log {
				w := []uint32{l[0]}
				for j := 1; j < 80; j++ {
					w = append(w, ref(l[j]))
				}
				logs = append(logs, w)
			}
			var words []uint32
			for _, m := range live {
				for off := 0; off+4 <= len(m); off += 4 {
					words = append(words, ref(m.u32(off)))
				}
			}
			ret = []any{len(freed), ref(on.u32(0)), ref(free.u32(0)), ref(cacheVar.u32(0)), logs, words}
		case 1:
			// The cache of the sounds: of a1 (at 0) and a4 (at 24), and of its free lists of the
			// chunks of a4+24 bytes (a2 divided by them, signed, of 1 chunk at least: see the docs)
			// and of a3 entries of 84 bytes. Their calloc fails of sizes of 32 bits too large (of
			// the sign too: of the counts of -1).
			a1 := int32(word())
			a4 := []int32{0, 1, 4, 8, 0x2000, -20, -4, r.Int32N(5000)}[r.IntN(8)]
			chunk := a4 + 24
			a2 := []int32{1, 1, 2, 3, 7, 127, 1 + r.Int32N(50)}[r.IntN(7)]*chunk + []int32{0, chunk - 1, r.Int32N(chunk)}[r.IntN(3)]
			a3 := []int32{1, 1, 2, 3, 200, 1 + r.Int32N(300)}[r.IntN(6)]
			fail4 := func() {
				switch r.IntN(3) {
				case 0:
					a2, a4 = 0x7FFFFFF8, 0x7FFFFFE0
				case 1:
					a2, a4 = 0x7FFFFFFF, 0
				default:
					a2 = -chunk - r.Int32N(chunk)
				}
			}
			fail8 := func() {
				a3 = []int32{0x7FFFFFFF, 24403224, -1}[r.IntN(3)]
			}
			switch r.IntN(8) {
			case 0:
				// Of the cache of the sounds of GAME2.c.
				a2, a3, a4 = 0x100000, 200, 0x2000
			case 1:
				fail4()
			case 2:
				fail8()
			case 3:
				fail4()
				fail8()
			}
			chunk = a4 + 24
			p := ctest_sub_4BD340(a1, a2, a3, a4)
			ret = []any{a1, a2, a3, a4, p != nil}
			if p != nil {
				// The cache (of the refs of its list), and its free lists: the offsets of their
				// entries (from their heads at 0, to their ends of 0), and whether the usable sizes
				// of their memory are of the sizes of their counts at least (their values depend on
				// the state of the allocator).
				cache := cmemAt(p, 28)
				mems := testMems{cache, cmemAt(ldPtr(p, 4), 4), cmemAt(ldPtr(p, 8), 4)}
				list := func(q unsafe.Pointer, n, size int32) []any {
					if q == nil {
						return nil
					}
					m := cmemAt(q, int(size))
					base := uint32(uintptr(q))
					var offs []uint32
					for off, k := 0, int32(0); k <= n+1; k++ {
						v := m.u32(off)
						if v == 0 {
							break
						}
						rel := v - base
						offs = append(offs, rel)
						if rel+4 > uint32(size) {
							break
						}
						off = int(rel)
					}
					return []any{hashResults(offs), ctest188Usable(q) >= uint32(size)}
				}
				n4 := a2 / chunk
				var words []uint32
				for off := 0; off < 28; off += 4 {
					words = append(words, mems.ref(cache.u32(off)))
				}
				ret = append(ret.([]any), words, ctest188Usable(p) >= 28,
					list(ldPtr(p, 4), n4, n4*(chunk+4)+4), list(ldPtr(p, 8), a3, a3*88+4))
				ctest_sub_4BD3C0(p)
			}
		default:
			// The record of the drawable: its images (of memory the C code frees) in the slots of
			// its rows (at 52, of 66 words: of their words 0 to 53), some of them, of their tables
			// at 4 (of the images at 4 to 16 and 24 to 36 of memory the C code frees, or none), and
			// bad pointers (or none) in the other words of the slots, the rows and the record.
			d := newCmem(t, 52+55*264+12)
			for off := 0; off < len(d); off += 4 {
				d.set32(off, []uint32{0, bad}[r.IntN(2)])
			}
			for _, off := range slots {
				d.set32(off, 0)
			}
			ptrs := make(map[uint32]int)
			pick := func(i int) {
				if d.u32(slots[i]) != 0 {
					return
				}
				e := newOwned(40 + 4*r.IntN(4))
				for off := 0; off < len(e); off += 4 {
					e.set32(off, []uint32{0, bad}[r.IntN(2)])
				}
				for _, off := range []int{4, 8, 12, 16, 24, 28, 32, 36} {
					if r.IntN(3) == 0 {
						e.set32(off, 0)
					} else {
						e.setPtr(off, newOwned([]int{4, 16, 60, 1 + r.IntN(200)}[r.IntN(4)]))
					}
				}
				d.setPtr(slots[i], e)
				ptrs[uint32(e.addr(0))] = i
			}
			for j, k := 0, r.IntN(40); j < k; j++ {
				pick(r.IntN(len(slots)))
			}
			for _, i := range []int{len(slots) - 1, len(slots) - 2, len(slots) - 27} {
				if r.IntN(2) == 0 {
					pick(i)
				}
			}
			p := ctest_sub_44C7B0(d.addr(0))
			// The slot of the image of the result (freed), -1 for none.
			slot := -2
			if p == nil {
				slot = -1
			} else if i, ok := ptrs[uint32(uintptr(p))]; ok {
				slot = i
			}
			ret = []any{slot, len(ptrs)}
		}
		res = append(res, ret)
	}
	require.Equal(t, "5883954c4478310adfc464cb9479831343b20c90", hashResults(res...))
}
