package legacy

import (
	"io"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// Unit tests of C functions of the streams of the audio (the reads of their files and the closes
// of their files of waves), of the lists of the voices of the channels (their frees and their
// stops, of a kind or of all), and the frees of the drivers. The expected values are those of the
// original C code.

// testFileOpen is whether the handle of a file of the C code is open (of a file of the handles).
func testFileOpen(h unsafe.Pointer) bool {
	files.RLock()
	defer files.RUnlock()
	return files.byHandle[h] != nil
}

func TestAudioStreamFilesVoiceListsDrivers(t *testing.T) {
	initHandles()
	dir := t.TempDir()
	path := filepath.Join(dir, "stream.wav")
	t.Cleanup(func() { ctest183Reset([20]int32{}, 0, 0) })
	// The callbacks of the voices and the drivers (of the tests of the batch 183), and their ids.
	funcs := make(map[uint32]uint32)
	cbs := make([]uint32, 20)
	for i := range cbs {
		cbs[i] = uint32(uintptr(ctest183Callback(i)))
		funcs[cbs[i]] = 0xC0000000 | uint32(i)
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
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
		// The refs of the pointers: of the callbacks, of the handles of the files, and of the
		// memory of the tests.
		var (
			mems testMems
			hs   []unsafe.Pointer
		)
		ref := func(v uint32) uint32 {
			if id, ok := funcs[v]; ok {
				return id
			}
			for i, h := range hs {
				if v == uint32(uintptr(h)) {
					return 0xE0000000 | uint32(i)
				}
			}
			return mems.ref(v)
		}
		words := func(m cmem) []uint32 {
			var w []uint32
			for off := 0; off+4 <= len(m); off += 4 {
				w = append(w, ref(m.u32(off)))
			}
			return w
		}
		// The log of the callbacks: their ids, their arguments and the words of the arguments.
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
		var rets [20]int32
		for i := range rets {
			rets[i] = int32([]uint32{0, 0, 1, 0xFFFFFFFF, word()}[r.IntN(5)])
		}
		// The data of the file of the stream (of up to 47 bytes), opened for reads at its start.
		data := make([]byte, r.IntN(48))
		for i := range data {
			data[i] = byte(r.Uint32())
		}
		var ret any
		switch r.IntN(5) {
		case 0:
			// The close of the file of waves of the stream (at 272: of none, or of a file of the
			// handles, of no other words: see the docs), of its file (at 268) and its current file
			// (at 280) of the same file, of another file, or of words.
			s := newCmem(t, 288)
			mems = testMems{s}
			fill(s)
			h, _ := testScriptFile(t, path, data, true)
			h2, _ := testScriptFile(t, filepath.Join(dir, "other.wav"), data, true)
			hs = []unsafe.Pointer{h, h2}
			s.set32(272, []uint32{0, uint32(uintptr(h)), uint32(uintptr(h))}[r.IntN(3)])
			s.set32(268, []uint32{uint32(uintptr(h)), uint32(uintptr(h2)), word()}[r.IntN(3)])
			s.set32(280, []uint32{uint32(uintptr(h)), uint32(uintptr(h2)), word()}[r.IntN(3)])
			p := ctest_sub_486E00((*audioStream212)(intPtr(s.addr(0))))
			ret = []any{ref(uint32(uintptr(p))), words(s), testFileOpen(h), testFileOpen(h2)}
			for _, f := range hs {
				if testFileOpen(f) {
					Nox_fs_close((*FILE)(f))
				}
			}
		case 1:
			// The read of a3 bytes of the current file of the stream (at 280: of none, or of the
			// file, at an offset of up to 2 bytes past its end) into the buffer (at an offset of
			// up to 16 of 64 bytes), of the count of the bytes left (at 284, of the sign): of
			// boundaries, of the bytes of the file left, or random. The counts read (of the least
			// of a3 and the count left) are of 0x10000 at most (see the docs).
			s := newCmem(t, 288)
			buf := newCmem(t, 64)
			mems = testMems{s, buf}
			fill(s)
			for i := range buf {
				buf[i] = byte(r.Uint32())
			}
			h, f := testScriptFile(t, path, data, true)
			hs = []unsafe.Pointer{h}
			pos := int64(r.IntN(len(data) + 3))
			_, err := f.Seek(pos, io.SeekStart)
			require.NoError(t, err)
			s.set32(280, 0)
			if r.IntN(6) != 0 {
				s.set32(280, uint32(uintptr(h)))
			}
			left := int32(len(data)) - int32(pos)
			count := func() int32 {
				return []int32{0, 1, 2, -1, -2, -0x80000000, 0x7FFFFFFF, 0x10000, left, left - 1, left + 1, r.Int32N(64), int32(word())}[r.IntN(13)]
			}
			a3, n := count(), count()
			if r.IntN(4) == 0 {
				a3 = n + int32(r.IntN(3)) - 1
			}
			if min(a3, n) > 0x10000 {
				if r.IntN(2) == 0 {
					a3 = r.Int32N(64)
				} else {
					n = r.Int32N(64)
				}
			}
			s.set32(284, uint32(n))
			v := ctest_sub_486DB0((*audioStream212)(intPtr(s.addr(0))), buf.ptr(r.IntN(17)), a3)
			off, err := f.Seek(0, io.SeekCurrent)
			require.NoError(t, err)
			ret = []any{a3, n, pos, v, words(s), buf.clone(), off}
			Nox_fs_close((*FILE)(h))
		case 2, 3:
			// The frees or the stops (of half of the tests each) of the voices of the channel of
			// the kind a2 (at 12 of the voices, of -1 for all): of up to 5 voices in its list (at
			// 200), of the kinds of a2, of others, or of -1, of the channel (at 132) and a table of
			// the functions of the drivers of the voices (at 172). The voices that the frees free
			// are of memory the C code frees; those of the stops are of one block (of 312 bytes
			// each, and 16 bytes after them). The callbacks poke the voices: of the frees, their
			// channels (to another channel), their tables, their flags, their samples and their
			// functions at 148; of the stops, the words at 8 of the voices after them (at 320, to
			// the second voice: of its stop as the head of a list, after the read of the next voice
			// of the C code before the stop of the first voice), their kinds, their tables, their
			// flags and their functions at 148.
			frees := r.IntN(2) == 0
			ch, ch2 := newCmem(t, 264), newCmem(t, 264)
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
			mems = testMems{ch, ch2, table, table2}
			fill(ch, ch2)
			for _, c := range []cmem{ch, ch2} {
				c.set32(192, []uint32{0, 1, 2, 0x80000000, 0x7FFFFFFF, 0xFFFFFFFF, word()}[r.IntN(7)])
				c.set32(212, []uint32{0, 1, 2, 0x80000000, 0x7FFFFFFF, 0xFFFFFFFF, word()}[r.IntN(7)])
			}
			a2 := int32([]uint32{0xFFFFFFFF, 0xFFFFFFFF, 0, 1, 2, 0xFFFFFFFE, 0x80000000, word()}[r.IntN(8)])
			var voices []cmem
			var kept []cmem
			stops := newCmem(t, 5*312+16)
			for i := r.IntN(6) - 1; i >= 0; i-- {
				kind := []uint32{uint32(a2), uint32(a2), 0, 1, 2, 0xFFFFFFFF, word()}[r.IntN(7)]
				var v cmem
				switch {
				case !frees:
					v = stops[312*len(voices) : 312*(len(voices)+1)]
					kept = append(kept, v)
				case a2 == -1 || int32(kind) == a2:
					v = newOwned(312)
				default:
					v = newCmem(t, 312)
					kept = append(kept, v)
				}
				fill(v)
				v.set32(12, kind)
				v.set32(124, []uint32{0, 1, 2, 4, 5, 0x10, 0xFA, 0xFFFFFFFF, word()}[r.IntN(9)])
				for off := 136; off <= 148; off += 4 {
					v.set32(off, cb())
				}
				v.setPtr(132, ch)
				v.setPtr(172, tbl())
				voices = append(voices, v)
				mems = append(mems, v)
			}
			mems = append(mems, stops)
			ctest_nox_common_list_clear_425760((*nox_list_item_t)(ch.ptr(200)))
			for i := len(voices) - 1; i >= 0; i-- {
				ctest_sub_425900(ch.ptr(200), voices[i].ptr(0))
			}
			var off, val uint32
			switch r.IntN(6) {
			case 0:
				if frees {
					off, val = 132, uint32(ch2.addr(0))
				} else {
					off, val = 320, uint32(stops.addr(312))
				}
			case 1:
				off, val = 172, uint32(tbl().addr(0))
			case 2:
				off, val = []uint32{124, 288, 12}[r.IntN(3)], word()
			case 3:
				off, val = 148, cb()
			}
			ctest183Reset(rets, off, val)
			var v any
			if frees {
				v = ctest_sub_487910((*nox_audio_channel_t)(intPtr(ch.addr(0))), a2)
			} else {
				v = uint32(uintptr(ctest_sub_487970((*nox_audio_channel_t)(intPtr(ch.addr(0))), a2)))
			}
			var ws []any
			for _, k := range kept {
				ws = append(ws, words(k))
			}
			ret = []any{frees, a2, len(voices), v, words(ch), words(ch2), ws, logs()}
		default:
			// The free of the driver (of memory the C code frees), of its definition (at 12, of
			// its function at 24 and its flags at 12). The callbacks poke the driver: its
			// definition (to another one, of the flags of the C code after the call), or words.
			drv := newOwned(312)
			def, def2 := newCmem(t, 40), newCmem(t, 40)
			mems = testMems{drv, def, def2}
			fill(drv, def, def2)
			for _, d := range []cmem{def, def2} {
				d.set32(24, cbs[r.IntN(20)])
				d.set32(12, []uint32{0, 1, 2, 3, 0xFFFFFFFF, 0xFFFFFFFE, word()}[r.IntN(7)])
			}
			drv.setPtr(12, def)
			var off, val uint32
			switch r.IntN(3) {
			case 0, 1:
				off, val = 12, uint32(def2.addr(0))
			case 2:
				off, val = []uint32{16, 20, 24}[r.IntN(3)], word()
			}
			ctest183Reset(rets, off, val)
			ctest_sub_487030((*nox_audio_driver_t)(drv.ptr(0)))
			ret = []any{words(def), words(def2), logs()}
		}
		res = append(res, ret)
	}
	require.Equal(t, "8de995f3324ccdaf81281d99d7d40fccc9b2e5d2", hashResults(res...))
}
