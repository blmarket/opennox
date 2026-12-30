package legacy

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/interp"
)

// Unit tests of C functions of the free lists of the audio (their allocations and frees), the
// frees of the voices, and the mixes of the timers of the voices. The expected values are those of
// the original C code.

func TestAudioFreeListsVoicesMixes(t *testing.T) {
	var ticks uint64
	oldTicks := interp.PlatformTicks
	interp.PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { interp.PlatformTicks = oldTicks })
	t.Cleanup(func() { ctest183Reset([20]int32{}, 0, 0) })
	// The callbacks of the voices (of the tests of the batch 183), and their ids.
	funcs := make(map[uint32]uint32)
	cbs := make([]uint32, 20)
	for i := range cbs {
		cbs[i] = uint32(uintptr(ctest183Callback(i)))
		funcs[cbs[i]] = 0xC0000000 | uint32(i)
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		ticks = []uint64{0, 1, 1000, r.Uint64()}[r.IntN(4)]
		word := func() uint32 {
			return []uint32{0, 0, 1, 0xFFFFFFFF, 0x80000000, r.Uint32() & 0xFFFF, 0xFFFF0000 | r.Uint32()}[r.IntN(7)]
		}
		switch r.IntN(4) {
		case 0:
			// The free list of a1 entries of a2+4 bytes (of 1 entry at least, of 0 bytes at least:
			// see the docs), or of a size of 32 bits too large, of the sign (calloc fails).
			a1 := []int32{1, 1, 2, 3, 4, 7, 200, 1 + r.Int32N(20)}[r.IntN(8)]
			a2 := []int32{0, 1, 2, 3, 4, 5, 20, 84, 576, r.Int32N(100), r.Int32N(1000)}[r.IntN(11)]
			if r.IntN(8) == 0 {
				fail := [][2]int32{{1, 0x7FFFFFFC}, {2, 0x7FFFFFF0}, {0x10000, 0x7FFC}, {0x8000, 0xFFFC}, {-1, -0x80000000}}[r.IntN(5)]
				a1, a2 = fail[0], fail[1]
			}
			p := ctest_sub_4BD280(a1, a2)
			ret := []any{a1, a2, p != nil}
			if p != nil {
				// The list (of the offsets of its entries, from its head at 0, to its end of 0), and
				// the bytes of the memory (of the offsets for the pointers), of the size allocated.
				size := int(a1*(a2+4) + 4)
				blk := cmemAt(p, size).clone()
				base := uint32(uintptr(p))
				var list []uint32
				for off, n := 0, 0; n <= int(a1)+1; n++ {
					v := binary.LittleEndian.Uint32(blk[off:])
					if v == 0 {
						break
					}
					rel := v - base
					list = append(list, rel)
					binary.LittleEndian.PutUint32(blk[off:], rel)
					if rel+4 > uint32(size) {
						break
					}
					off = int(rel)
				}
				// (Of the usable size of the memory at least the size: its value depends on the
				// state of the allocator.)
				ret = append(ret, ctest188Usable(p) >= uint32(size), hashResults(list, blk))
			}
			// The free of the list (of none too).
			ctest_sub_4BD2D0(p)
			res = append(res, ret)
		case 1:
			// The voice (of memory the C code frees), and the table of its functions (of the
			// callbacks 0 to 15) at 172.
			voice, table := newOwned(312), newCmem(t, 64)
			mems := testMems{voice, table}
			for off := 0; off < 312; off += 4 {
				voice.set32(off, word())
			}
			for i := 0; i < 16; i++ {
				table.set32(4*i, cbs[i])
			}
			voice.setPtr(172, table)
			// The callbacks (of their return values, and the pokes of the voice).
			var rets [20]int32
			for i := range rets {
				rets[i] = int32(word())
			}
			var off, val uint32
			if r.IntN(2) == 0 {
				off, val = 4*uint32(r.IntN(78)), word()
			}
			ctest183Reset(rets, off, val)
			ctest_sub_4BD7A0((*nox_audio_voice_t)(voice.ptr(0)))
			n, log := ctest183Log()
			for i := range log {
				for j := range log[i] {
					if id, ok := funcs[log[i][j]]; ok {
						log[i][j] = id
					} else {
						log[i][j] = mems.ref(log[i][j])
					}
				}
			}
			res = append(res, n, log)
		default:
			// The voice, its channel (at 132), and the timers (of 3 timers of 32 bytes, at 2 bytes
			// past their memory too).
			voice, channel := newCmem(t, 312), newCmem(t, 264)
			groups := []cmem{newCmem(t, 104), newCmem(t, 104), newCmem(t, 104)}
			mems := testMems{voice, channel, groups[0], groups[1], groups[2]}
			for _, m := range mems {
				for off := 0; off < len(m); off += 4 {
					m.set32(off, word())
				}
			}
			// The timers: their flags (of the flag 2 of the updates, cleared or not), their current
			// values (of the high 16 bits, of their scales and the middle of 0x2000 of the third),
			// and their targets.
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
			timers(channel, 88)
			for _, g := range groups {
				timers(g, 0)
				timers(g, 2)
			}
			// The timers of the voice at 112 and 116, and of the channel at 184: of none, of the
			// tests, of the voice and the channel (of the clear of their flags 2, at 116 for the
			// timers at 112: the C code reads the pointer at 116 after it).
			ptr := func() uint32 {
				switch r.IntN(8) {
				case 0, 1:
					return 0
				case 2:
					return uint32(voice.addr(16))
				case 3:
					return uint32(voice.addr(176))
				case 4:
					return uint32(channel.addr(88))
				default:
					return uint32(groups[r.IntN(3)].addr(2 * r.IntN(2)))
				}
			}
			voice.set32(112, ptr())
			voice.set32(116, ptr())
			channel.set32(184, ptr())
			if r.IntN(6) == 0 {
				voice.set32(112, uint32(voice.addr(116)))
				voice.set32(116, uint32(groups[r.IntN(3)].addr(2)))
			}
			voice.setPtr(132, channel)
			ctest_sub_4BD840((*nox_audio_voice_t)(voice.ptr(0)))
			// (Of the pointers as refs, of the timers as values.)
			var words []uint32
			for i, m := range mems {
				for off := 0; off < len(m); off += 4 {
					v := m.u32(off)
					if (i == 0 && (off == 112 || off == 116 || off == 132)) || (i == 1 && off == 184) {
						v = mems.ref(v)
					}
					words = append(words, v)
				}
			}
			res = append(res, words)
		}
	}
	require.Equal(t, "a5dc26d068991461a913d2bc1de412bde0499f3c", hashResults(res...))
}
