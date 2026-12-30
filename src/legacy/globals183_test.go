package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/interp"
)

// Unit tests of C functions of the voices of the audio: their resets, their callbacks of the next
// buffers, of the ends and of the stops of their samples, and their stops. The expected values are
// those of the original C code.

func TestAudioVoicesCallbacks(t *testing.T) {
	var ticks uint64
	oldTicks := interp.PlatformTicks
	interp.PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { interp.PlatformTicks = oldTicks })
	// The timers of the group of the voices (at 1193340).
	group := cmemmap(0x5D4594, 1193340, 4).restored(t)
	t.Cleanup(func() { ctest183Reset([20]int32{}, 0, 0) })
	// The callbacks (of their ids), and the functions of the voices.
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
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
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
		// The voice, the table of its functions (of the callbacks 0 to 15), its sample (at 288,
		// of its list of buffers at 8), its list of buffers (at 292), and their buffers (of their
		// data at 12 and sizes at 16, the end of the lists of them at 8).
		voice, table, smp, list := newCmem(t, 312), newCmem(t, 64), newCmem(t, 24), newCmem(t, 12)
		items := []cmem{newCmem(t, 24), newCmem(t, 24)}
		mems := testMems{voice, table, smp, list, items[0], items[1]}
		for i := 0; i < 16; i++ {
			table.set32(4*i, cbs[i])
		}
		for off := 0; off < 312; off += 4 {
			voice.set32(off, word())
		}
		// (Of timers of their targets, of no updates of their inits.)
		for i := 0; i < 3; i++ {
			if r.IntN(3) == 0 {
				voice.set32(16+32*i+4, []uint32{0x4000 << 16, 100 << 16, 0x2000 << 16}[i])
			}
		}
		voice.set32(124, []uint32{0, 1, 2, 4, 5, 0xFA, 0xFF, 0x105, 0xFFFFFF00, word()}[r.IntN(10)])
		voice.set32(128, []uint32{0, 0, 1, 2, 0xFFFFFFFF, 0xFFFFFFFE, 0x80000000, word()}[r.IntN(8)])
		for off := 136; off <= 148; off += 4 {
			voice.set32(off, cb())
		}
		voice.setPtr(172, table)
		voice.set32(288, 0)
		if r.IntN(3) != 0 {
			voice.setPtr(288, smp)
		}
		voice.set32(292, 0)
		if r.IntN(3) != 0 {
			voice.setPtr(292, list)
		}
		for _, m := range []cmem{smp, items[0], items[1]} {
			for off := 0; off < 24; off += 4 {
				m.set32(off, word())
			}
		}
		list.set32(0, 0)
		smp.set32(8, 0)
		if r.IntN(4) != 0 {
			smp.setPtr(8, items[0])
		}
		if r.IntN(4) != 0 {
			list.setPtr(0, items[1])
		}
		// (Of the ends of the lists.)
		for _, m := range items {
			if r.IntN(3) == 0 {
				m.setPtr(8, m)
			}
		}
		// The callbacks (of their return values, and the pokes of the voice).
		var rets [20]int32
		for i := range rets {
			rets[i] = int32([]uint32{0, 0, 1, 0xFFFFFFFF, word()}[r.IntN(5)])
		}
		var off, val uint32
		if r.IntN(3) == 0 {
			off = []uint32{288, 288, 148, 124, 128, 292, 300}[r.IntN(7)]
			val = []uint32{0, 1, word(), uint32(smp.addr(0))}[r.IntN(4)]
			if off == 148 {
				val = cb()
			}
		}
		ctest183Reset(rets, off, val)
		ref := func(v uint32) uint32 {
			if id, ok := funcs[v]; ok {
				return id
			}
			return mems.ref(v)
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			ret = ref(uint32(uintptr(ctest_sub_4BD7C0((*nox_audio_voice_t)(voice.ptr(0))))))
		case 1:
			ret = ctest_sub_4BD8C0(voice.addr(0))
		case 2:
			ret = ctest_sub_4BD940(voice.addr(0))
		case 3:
			ret = ctest_sub_4BD9B0((*nox_audio_voice_t)(voice.ptr(0)))
		default:
			ret = ctest_sub_4BDA80(voice.addr(0))
		}
		var words []uint32
		for _, m := range mems {
			for off := 0; off < len(m); off += 4 {
				words = append(words, ref(m.u32(off)))
			}
		}
		n, log := ctest183Log()
		for i := range log {
			for j := range log[i] {
				log[i][j] = ref(log[i][j])
			}
		}
		res = append(res, ret, words, n, log)
	}
	require.Equal(t, "19e99f6adb5cd13fe63457e553cdf46fe61595e7", hashResults(res...))
}
