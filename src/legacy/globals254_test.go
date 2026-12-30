package legacy

import (
	"bytes"
	"encoding/binary"
	"log/slog"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/log"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the reads of the floors of the things files (of the tiles, and of
// their images for the client), of the edges, of the parses of the conditional animated draws of
// the things, and of the loads of the images of the animated vectors. The expected values are
// those of the original C code.

func TestThingParsesFloorsEdgesVectors(t *testing.T) {
	// The bag of the images of the client (as of globals251_test.go: of 8 indexes, of images of
	// handles of C memory, and of none at 3 and 6).
	rd := &testRender251{bag: &noxrender.RenderSprites{}}
	var imgs []*noxrender.Image
	hnds := map[uintptr]int{}
	for i := 0; i < 8; i++ {
		if i == 3 || i == 6 {
			imgs = append(imgs, nil)
			continue
		}
		h := newCmem(t, 4)
		img := &noxrender.Image{}
		f := reflect.ValueOf(img).Elem().FieldByName("h")
		*(*noxrender.ImageHandle)(unsafe.Pointer(f.UnsafeAddr())) = noxrender.ImageHandle(h.ptr(0))
		imgs = append(imgs, img)
		hnds[uintptr(h.ptr(0))] = i
	}
	bi := reflect.ValueOf(rd.bag).Elem().FieldByName("byIndex")
	*(*[]*noxrender.Image)(unsafe.Pointer(bi.UnsafeAddr())) = imgs
	oldClient := GetClient
	GetClient = func() Client { return &testClient251{r: rd} }
	t.Cleanup(func() { GetClient = oldClient })
	// The loads of the images of the files (of the logs, not printed in the tests).
	var msgs []string
	lh := &testLog251{msgs: &msgs}
	log.AddHandler(lh)
	txt := log.DefaultTextHandler()
	lvl := txt.Level()
	txt.SetLevel(slog.LevelError)
	t.Cleanup(func() {
		log.RemoveHandler(lh)
		txt.SetLevel(lvl)
	})
	// img is the index of the image of a handle, of nil as -1.
	img := func(v uint32) any {
		if v == 0 {
			return -1
		}
		if i, ok := hnds[uintptr(v)]; ok {
			return i
		}
		return "?"
	}
	imgWords := func(p unsafe.Pointer, n int) []any {
		var res []any
		m := cmemAt(p, 4*n)
		for i := 0; i < n; i++ {
			res = append(res, img(m.u32(4*i)))
		}
		return res
	}
	condDraw := ctestfn_nox_thing_cond_animate_draw()
	// drawFn is the draw function at 88 of a thing, of its name for the conditional animated one.
	drawFn := func(v uint32) any {
		if uintptr(v) == uintptr(condDraw) {
			return "cond"
		}
		return v
	}
	// The bytes of the memory map that the reads write to the first bytes of the names (at 251576
	// for the tiles, 830836 for the conditional animated draws, 830844 for the vectors, 1193192
	// for the floors and 1193196 for the edges).
	mmTile := cmemmap(0x5D4594, 251576, 1).restored(t)
	mmCond := cmemmap(0x5D4594, 830836, 1).restored(t)
	mmVec := cmemmap(0x5D4594, 830844, 1).restored(t)
	mmFloor := cmemmap(0x5D4594, 1193192, 1).restored(t)
	mmEdge := cmemmap(0x5D4594, 1193196, 1).restored(t)
	mms := []cmem{mmTile, mmCond, mmVec, mmFloor, mmEdge}
	// The tiles (of 60 bytes, of their names at 0 and their images at 32) and their count, the
	// edges (of 60 bytes too, at 28644 of 0x85B3FC) and their count, and the names of the facades
	// (at 26488 of 0x587000, of up to 5, ending in none: not loaded for the tests).
	tcnt := cvar(ctestvar_nox_tile_def_cnt()).restored(t)
	defs := cvar(ctestvar_nox_tile_defs_arr()).restored(t)
	ecnt := cvar(ctestvar_dword_5d4594_251572()).restored(t)
	edges := cmemmap(0x85B3FC, 28644, 60*64).restored(t)
	facades := cmemmap(0x587000, 26488, 4*6).restored(t)
	fnames := []string{"Wall", "Facade", "BrickFacade", "WoodFacade", ""}
	var fstrs testMems
	for _, s := range fnames {
		fstrs = append(fstrs, newCstr(t, s))
	}
	// The names of the tiles and of the edges, and of the kinds of the animations.
	tnames := []string{"Floor", "Grass", "Dirt", "", "Floo", "FloorX", "BrickFacade", "Wall"}
	kinds := []string{"OneShot", "OneShotRemove", "Loop", "LoopAndFade", "Random", "Slave", "", "Loo", "slave"}
	// The file (of C memory: of the zeroes past its end, for the reads past it), the buffer of
	// the names (of the values of the attributes), the thing, and the vector.
	fbuf := newCmem(t, 1<<19)
	attr := newCmem(t, 300)
	obj := newCmem(t, 128)
	vec := newCmem(t, 48)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		msgs = msgs[:0]
		for _, mm := range mms {
			mm[0] = []uint8{0, 0, 'x', uint8(r.Uint32())}[r.IntN(4)]
		}
		for i := range attr {
			attr[i] = []uint8{0, 'a' + uint8(r.IntN(26)), uint8(r.Uint32())}[r.IntN(3)]
		}
		attr[len(attr)-1] = 0
		// The file: of the safe ends (of the starts of the entries), and of the names read to the
		// buffers of the arguments and to the ones of the stack of the C code (of their starts and
		// lengths), for the cuts of its end.
		var (
			data   []byte
			starts []int
			names  [][2]int
			locals [][2]int
		)
		u8 := func(v uint8) { data = append(data, v) }
		u32 := func(v uint32) { data = binary.LittleEndian.AppendUint32(data, v) }
		rnd := func(n int) {
			for i := 0; i < n; i++ {
				u8(uint8(r.Uint32()))
			}
		}
		// name is a name of a length in a byte (of maxLen at most), of letters, zeroes and random
		// bytes, or of the string of one of strs (of a length of maxLen at most).
		name := func(maxLen int, local bool, strs []string) {
			var s []byte
			if len(strs) != 0 && r.IntN(3) != 0 {
				s = []byte(strs[r.IntN(len(strs))])
			} else {
				n := []int{0, 1, 2, 5, 7, 13, maxLen, r.IntN(maxLen + 1), r.IntN(16), r.IntN(16)}[r.IntN(10)]
				for i := 0; i < n; i++ {
					s = append(s, []uint8{0, 'a' + uint8(r.IntN(26)), 'a' + uint8(r.IntN(26)), uint8(r.Uint32())}[r.IntN(4)])
				}
			}
			u8(uint8(len(s)))
			if local {
				locals = append(locals, [2]int{len(data), len(s)})
			} else {
				names = append(names, [2]int{len(data), len(s)})
			}
			data = append(data, s...)
		}
		// entry is a reference to an image: an index of the bag, or -1, a type and a name.
		entry := func(maxLen int, local bool) {
			starts = append(starts, len(data))
			if r.IntN(3) != 0 {
				u32(uint32(r.IntN(len(imgs))))
				return
			}
			u32(0xFFFFFFFF)
			u8([]uint8{0, 1, 0x80, 0xFF, uint8(r.Uint32())}[r.IntN(5)])
			name(maxLen, local, nil)
		}
		// dims are 3 sizes of bytes, of a product of 400 at most (of a zero last size else).
		dims := func() (int, int, int) {
			d := func() int { return []int{0, 1, 2, 3, r.IntN(5), r.IntN(5), 255}[r.IntN(7)] }
			a, b, c := d(), d(), d()
			if a*b*c > 400 {
				c = 0
			}
			return a, b, c
		}
		// cut is the end of the file: all of it, a safe end, or a place in a name (of the bytes
		// read before it in the C code of the buffers of the arguments). The reads of the names
		// of the C code past the end of a file (of the ends before the lengths of the names, or
		// between them and the words of the entries of -1) read past it, of negative lengths.
		cut := func() int {
			switch r.IntN(4) {
			case 0:
				if len(starts) != 0 {
					return starts[r.IntN(len(starts))]
				}
			case 1:
				all := append(append([][2]int(nil), names...), locals...)
				if len(all) != 0 {
					nm := all[r.IntN(len(all))]
					return nm[0] + r.IntN(nm[1]+1)
				}
			}
			return len(data)
		}
		// fixLocal ends the bytes read of a name read to a buffer of the stack of the C code that
		// end cuts (else the C code reads the stack after them): of a zero in them, or of none
		// read, of a zero of the byte of the memory map mm at the first byte, or of a read zero
		// (for the names of no such byte).
		fixLocal := func(end int, mm cmem) int {
			for _, nm := range locals {
				if end > nm[0] && end < nm[0]+nm[1] {
					data[nm[0]+r.IntN(end-nm[0])] = 0
				} else if end == nm[0] && nm[1] != 0 {
					if mm != nil {
						mm[0] = 0
					} else {
						data[nm[0]] = 0
						end++
					}
				}
			}
			return end
		}
		// at is the byte at pos of the file to its end, of zero past it.
		at := func(end, pos int) int {
			if pos < end {
				return int(data[pos])
			}
			return 0
		}
		// run calls fnc of a memfile of the file to its end (or of no data in some, for nilOK),
		// and returns the offset after.
		run := func(end int, nilOK bool, fnc func(f unsafe.Pointer)) int {
			clear(fbuf[:len(data)+16])
			copy(fbuf, data[:end])
			var f *nox_memfile
			switch {
			case nilOK && r.IntN(16) == 0:
				f = ctestMemfileAt(nil, 0)
			case end == 0:
				f = ctestMemfileAt(fbuf[:1], 0)
				f.end = 0
			default:
				f = ctestMemfileAt(fbuf[:end], 0)
			}
			fnc(unsafe.Pointer(f))
			return ctestMemfileDone(f)
		}
		// setDefs sets the n entries of 60 bytes of m of random bytes, of names of tnames (ended)
		// in some, and of words of their indexes at 32 (of the images: not pointers).
		setDefs := func(m cmem, n int) {
			for i := range m[:60*n] {
				b := uint8(r.Uint32())
				if off := i % 60; off >= 32 && off < 36 {
					continue
				}
				m[i] = b
			}
			for i := 0; i < n; i++ {
				if r.IntN(4) != 0 {
					copy(m[60*i:], tnames[r.IntN(len(tnames))]+"\x00")
				}
				m.set32(60*i+32, 0x1000+uint32(i))
			}
		}
		// changed are the indexes of the entries of m of other words at 32 than the ones of
		// setDefs, of their images (of n words, and the bytes of a block of tail bytes after
		// them, of zeroes), freed after, and the words of setDefs set back.
		changed := func(m cmem, cnt, n, tail int) []any {
			var out []any
			for i := 0; i < cnt; i++ {
				v := m.u32(60*i + 32)
				if v == 0x1000+uint32(i) {
					continue
				}
				p := unsafe.Pointer(uintptr(v))
				out = append(out, i, p != nil)
				if p != nil {
					// (Of the usable size of the memory at least the size: its value depends on
					// the state of the allocator.)
					out = append(out, imgWords(p, n), ctest188Usable(p) >= uint32(4*n+tail))
					out = append(out, bytes.Count(cmemAt(unsafe.Add(p, 4*n), tail), []byte{0}) == tail)
					ctestFree(p)
				}
				m.set32(60*i+32, 0x1000+uint32(i))
			}
			return out
		}
		// The names of the facades.
		nf := r.IntN(6)
		for i := 0; i < 6; i++ {
			if i < nf {
				facades.setPtr(4*i, fstrs[r.IntN(len(fstrs))])
			} else {
				facades.set32(4*i, 0)
			}
		}
		switch r.IntN(5) {
		case 0:
			// The tiles of the things files: of an index (of their count) of 176 at most, of a
			// name of up to 31 bytes (of its buffer of 32 bytes of the stack, GAME1.c:175), of the
			// facades or not, of a color (of -1, 0, -1 of none), of sizes and of images of
			// indexes or -1, of names read to attr.
			ind := []uint32{0, 1, 2, uint32(r.IntN(176)), uint32(r.IntN(176)), 175, 176, 177, 0x80000000, r.Uint32()}[r.IntN(10)]
			tcnt.set32(0, ind)
			lo, hi := 0, 0
			if ind < 176 {
				lo, hi = max(0, 60*(int(ind)-1)), min(len(defs), 60*(int(ind)+2))
				for i := lo; i < hi; i++ {
					b := uint8(r.Uint32())
					if off := i % 60; off >= 32 && off < 36 {
						defs[i] = 0
						continue
					}
					defs[i] = b
				}
			}
			before := defs.clone()
			rnd(4)
			name(31, true, fnames)
			starts = append(starts, len(data)+r.IntN(17))
			for i := 0; i < 3; i++ {
				u8([]uint8{0xFF, 0xFF, 0, uint8(r.Uint32())}[r.IntN(4)])
			}
			u32(r.Uint32())
			u32([]uint32{0, 1, 0xFFFFFFFF, r.Uint32()}[r.IntN(4)])
			rnd(1)
			a, b, c := dims()
			u8(uint8(a))
			u8(uint8(b))
			u8(uint8(c))
			rnd(1)
			for i := 0; i < a*b*c; i++ {
				entry(255, false)
			}
			end := fixLocal(cut(), nil)
			var ret int32
			off := run(end, true, func(f unsafe.Pointer) { ret = ctest_nox_thing_read_FLOR_411540((*nox_memfile)(f), attr.ptr(0)) })
			res = append(res, "tile", ind, end, ret, off, tcnt.u32(0), defs[lo:hi].clone())
			res = append(res, bytes.Equal(before[:lo], defs[:lo]) && bytes.Equal(before[hi:], defs[hi:]))
			res = append(res, attr.clone(), append([]string(nil), msgs...))
		case 1:
			// The images of the floors: of a count of the tiles of 1 to 176, of a name of up to 31
			// bytes (of its buffer of 32 bytes of the stack, GAME2_2.c:3178), of the tiles or not,
			// and of sizes and images of indexes or -1, of types and names read to attr.
			n := []int{1, 2, 3, 1 + r.IntN(176), 1 + r.IntN(176), 176}[r.IntN(6)]
			tcnt.set32(0, uint32(n))
			setDefs(defs, 176)
			before := defs.clone()
			rnd(4)
			name(31, true, tnames)
			starts = append(starts, len(data)+r.IntN(17))
			rnd(12)
			a, b, c := dims()
			pos := len(data)
			u8(uint8(a))
			u8(uint8(b))
			u8(uint8(c))
			rnd(1)
			for i := 0; i < a*b*c; i++ {
				entry(255, false)
			}
			end := fixLocal(cut(), nil)
			// (Of the sizes read: of zeroes past the end.)
			cnt := at(end, pos) * at(end, pos+1) * at(end, pos+2)
			var ret int32
			off := run(end, false, func(f unsafe.Pointer) { ret = ctest_nox_thing_read_floor_485B30((*nox_memfile)(f), attr.ptr(0)) })
			res = append(res, "floor", n, end, ret, off, tcnt.u32(0), changed(defs, 176, cnt, 0))
			res = append(res, bytes.Equal(before, defs), attr.clone(), append([]string(nil), msgs...))
		case 2:
			// The images of the edges: of a count of the edges of 0 to 64, of a name of up to 63
			// bytes (of its buffer of 64 bytes of the stack, GAME2_2.c:3266), of the edges or not,
			// of sizes, of a flag of 1 (of no images) or not, of images of indexes or -1, of
			// types and names read to attr, and of an end ("END ") or not.
			n := []int{0, 1, 2, 3, r.IntN(65), r.IntN(65), 64}[r.IntN(7)]
			ecnt.set32(0, uint32(n))
			setDefs(edges, 64)
			before := edges.clone()
			rnd(4)
			name(63, true, tnames)
			starts = append(starts, len(data)+r.IntN(15))
			rnd(9)
			d := func() int { return []int{0, 1, 2, 3, r.IntN(5), r.IntN(5), 255}[r.IntN(7)] }
			a, b, c := d(), d(), d()
			if 2*a*(b+c) > 1100 {
				a = 1
			}
			flag := []uint8{0, 0, 1, 2, uint8(r.Uint32())}[r.IntN(5)]
			pos := len(data)
			u8(uint8(a))
			rnd(1)
			u8(flag)
			u8(uint8(b))
			u8(uint8(c))
			if flag != 1 {
				for i := 0; i < 2*a*(b+c); i++ {
					entry(255, false)
				}
				starts = append(starts, len(data)+r.IntN(4))
				u32([]uint32{0x454E4420, 0x454E4420, 0x454E4421, 0x20444E45, r.Uint32()}[r.IntN(5)])
			}
			rnd(r.IntN(4))
			end := fixLocal(cut(), nil)
			// (Of the sizes read: of zeroes past the end.)
			cnt := 2 * at(end, pos) * (at(end, pos+3) + at(end, pos+4))
			var ret int32
			off := run(end, false, func(f unsafe.Pointer) { ret = ctest_nox_thing_read_edge_485D40((*nox_memfile)(f), attr.ptr(0)) })
			res = append(res, "edge", n, end, ret, off, ecnt.u32(0), changed(edges, 64, cnt, cnt))
			res = append(res, bytes.Equal(before, edges), attr.clone(), append([]string(nil), msgs...))
		case 3:
			// The conditional animated draws: of a count of the animations of 5 at most (of the
			// arrays of 5 of their data), of counts of the images and durations of the frames of
			// bytes, kinds (of names read to attr), and images of indexes or -1, of types and
			// names read to attr. The files end in the last animation (else the reads of the names
			// of the next ones read past their ends), or at the start.
			for i := range obj {
				obj[i] = uint8(r.Uint32())
			}
			n := []int{0, 1, 2, 3, 4, 5, r.IntN(6)}[r.IntN(7)]
			u8(uint8(n))
			for k := 0; k < n; k++ {
				starts, names = nil, nil
				u8(uint8([]int{0, 1, 2, 3, r.IntN(8), r.IntN(32), 255}[r.IntN(7)]))
				cnt := int(data[len(data)-1])
				u8([]uint8{0, 1, 0x80, 0xFF, uint8(r.Uint32())}[r.IntN(5)])
				name(255, false, kinds)
				for i := 0; i < cnt; i++ {
					entry(255, false)
				}
			}
			starts = append(starts, 0)
			end := cut()
			var ret bool
			off := run(end, true, func(f unsafe.Pointer) {
				ret = ctest_nox_things_cond_animate_draw_parse((*nox_thing)(obj.ptr(0)), (*nox_memfile)(f), attr.ptr(0))
			})
			p := unsafe.Pointer(uintptr(obj.u32(92)))
			dd := cmemAt(p, 56)
			res = append(res, "cond", n, end, ret, off, drawFn(obj.u32(88)), dd.u32(0), dd[24:56].clone())
			for i := 0; i < 5; i++ {
				ip := unsafe.Pointer(uintptr(dd.u32(4 + 4*i)))
				res = append(res, ip != nil)
				if ip != nil {
					res = append(res, imgWords(ip, int(dd[24+i])), ctest188Usable(ip) >= uint32(4*int(dd[24+i])))
					ctestFree(ip)
				}
			}
			ctestFree(p)
			obj.set32(88, 0)
			obj.set32(92, 0)
			res = append(res, obj.clone(), attr.clone(), append([]string(nil), msgs...))
		case 4:
			// The images of the animated vectors: of a signed count (of the allocs that fail, of
			// the negative ones) of 16 bits at 40, of 8 arrays (at 4 to 36, but 20) of images of
			// indexes or -1, of types and names (of up to 127 bytes, of the buffer of 128 bytes of
			// the stack of the C code, client__draw__parse__parse.c:17).
			for i := range vec {
				vec[i] = uint8(r.Uint32())
			}
			cnt := []int{0, 1, 2, 3, r.IntN(8), r.IntN(8), r.IntN(32), 255, -1, -2, -32768, -1 - r.IntN(300)}[r.IntN(12)]
			vec.set16(40, uint16(cnt))
			// (Of words of the arrays that are not pointers before.)
			slots := []int{4, 8, 12, 16, 24, 28, 32, 36}
			old := make([]uint32, len(slots))
			for k, o := range slots {
				old[k] = r.Uint32() & 0xFFFF
				vec.set32(o, old[k])
			}
			for i := 0; i < 8*max(cnt, 0); i++ {
				entry(127, true)
			}
			end := fixLocal(cut(), mmVec)
			var ret int32
			off := run(end, true, func(f unsafe.Pointer) { ret = ctest_nox_xxx_loadVectorAnimated_44BC50(vec.addr(0), (*nox_memfile)(f)) })
			res = append(res, "vector", cnt, end, ret, off)
			for k, o := range slots {
				v := vec.u32(o)
				if v == old[k] {
					res = append(res, "same")
					continue
				}
				p := unsafe.Pointer(uintptr(v))
				res = append(res, p != nil)
				if p != nil {
					res = append(res, imgWords(p, max(cnt, 0)), ctest188Usable(p) >= uint32(4*max(cnt, 0)))
					ctestFree(p)
				}
				vec.set32(o, old[k])
			}
			res = append(res, vec.clone(), append([]string(nil), msgs...))
		}
		res = append(res, []uint8{mmTile[0], mmCond[0], mmVec[0], mmFloor[0], mmEdge[0]})
	}
	// Expected hash reflects keeping nox_tile_defs_arr[i].data_32 nil (GC-scanned pointer field).
	require.Equal(t, "805e16b8c390934a7538e1132a6e6c00a15e2fc7", hashResults(res...))
}
