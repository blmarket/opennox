package legacy

import (
	"context"
	"encoding/binary"
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/log"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// Unit tests of C functions of the parses of the pretty images of the things, of their static
// and animated draws, of the static random draws, and of the images of the animations of the
// states. The expected values are those of the original C code.

// testRender251 is a renderer of the test client of a bag of images.
type testRender251 struct {
	Render2
	bag *noxrender.RenderSprites
}

func (r *testRender251) GetBag() *noxrender.RenderSprites { return r.bag }

// testClient251 is a test client of the renderer.
type testClient251 struct {
	Client
	r *testRender251
}

func (c *testClient251) R2() Render2 { return c.r }

// testLog251 is a handler of the logs that records the messages of the loads of the images of
// the files (of ImageRef of the bags: of their types and names), of the images of the index -1.
type testLog251 struct{ msgs *[]string }

func (h *testLog251) Enabled(context.Context, slog.Level) bool { return true }

func (h *testLog251) Handle(_ context.Context, r slog.Record) error {
	if strings.HasPrefix(r.Message, "ImageRef(") {
		*h.msgs = append(*h.msgs, r.Message)
	}
	return nil
}

func TestThingDrawParsesImages(t *testing.T) {
	// The bag of the images of the client (of 8 indexes: of images of handles of C memory, and of
	// none at 3 and 6).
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
	staticDraw, _ := ctestStaticDraws()
	animDraw := ctestfn_nox_thing_animate_draw()
	// drawFn is the draw function at 88 of a thing, of its name for the static and animated ones.
	drawFn := func(v uint32) any {
		switch uintptr(v) {
		case uintptr(staticDraw):
			return "static"
		case uintptr(animDraw):
			return "animate"
		}
		return v
	}
	// The bytes of the memory map that the parses write to the first bytes of the names (at
	// 830832 for the animated draws, 830848 for the animations of the states, 830852 for the
	// static random draws and 830856 for the static draws).
	mm := cmemmap(0x5D4594, 830832, 28).restored(t)
	// The file (of C memory: of the zeroes past its end, for the reads past it), the buffer of
	// the values of the attributes, the thing, and the animation of a state.
	fbuf := newCmem(t, 1<<17)
	attr := newCmem(t, 300)
	obj := newCmem(t, 128)
	anim := newCmem(t, 48)
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		r := newTestRand(seed)
		msgs = msgs[:0]
		for i := range mm {
			mm[i] = []uint8{0, 0, 'x', uint8(r.Uint32())}[r.IntN(4)]
		}
		for i := range obj {
			obj[i] = uint8(r.Uint32())
		}
		// The values of the attributes: of random bytes, of a string in some.
		for i := range attr {
			attr[i] = []uint8{0, 'a' + uint8(r.IntN(26)), uint8(r.Uint32())}[r.IntN(3)]
		}
		if r.IntN(2) == 0 {
			copy(attr, []string{"Loop\x00", "OneShot\x00", "Slave\x00", "Img\x00", "\x00"}[r.IntN(5)])
		}
		attr[len(attr)-1] = 0
		// The file: of the entries (of their starts) and the names (of their starts and lengths)
		// read, for the cuts of its end.
		var (
			data   []byte
			starts []int
			names  [][2]int
		)
		u8 := func(v uint8) { data = append(data, v) }
		u32 := func(v uint32) { data = binary.LittleEndian.AppendUint32(data, v) }
		// name is a name of a length in a byte (of 255 at most, or of maxLen), of letters, zeroes
		// and random bytes.
		name := func(maxLen int) {
			n := []int{0, 1, 2, 5, 7, 13, maxLen, r.IntN(maxLen + 1), r.IntN(16), r.IntN(16)}[r.IntN(10)]
			u8(uint8(n))
			names = append(names, [2]int{len(data), n})
			for i := 0; i < n; i++ {
				u8([]uint8{0, 'a' + uint8(r.IntN(26)), 'a' + uint8(r.IntN(26)), uint8(r.Uint32())}[r.IntN(4)])
			}
		}
		// entry is a reference to an image: an index of the bag, or -1, a type and a name.
		entry := func(maxLen int) {
			starts = append(starts, len(data))
			if r.IntN(3) != 0 {
				u32(uint32(r.IntN(len(imgs))))
				return
			}
			u32(0xFFFFFFFF)
			u8([]uint8{0, 1, 0x80, 0xFF, uint8(r.Uint32())}[r.IntN(5)])
			name(maxLen)
		}
		// run calls fnc of a memfile of the file to its end (or of no data in some), and returns
		// the offset after.
		run := func(end int, fnc func(f unsafe.Pointer)) int {
			clear(fbuf[:len(data)+16])
			copy(fbuf, data[:end])
			var f *nox_memfile
			switch {
			case r.IntN(16) == 0:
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
		// trailing appends n random bytes (of the attributes after the parsed one) to the file.
		trailing := func(n int) {
			for i := 0; i < n; i++ {
				u8(uint8(r.Uint32()))
			}
		}
		// cut is the end of the file: of all of it, of a start of an entry, or of a place in a
		// name (of the bytes read before it in the C code of the buffers of the attributes).
		cut := func() int {
			switch r.IntN(4) {
			case 0:
				if len(starts) != 0 {
					return starts[r.IntN(len(starts))]
				}
			case 1:
				if len(names) != 0 {
					nm := names[r.IntN(len(names))]
					return nm[0] + r.IntN(nm[1]+1)
				}
			}
			return len(data)
		}
		// cutLocal is the end of the file for the names read to the buffers of the stack of the
		// C code: of a zero in the bytes read before a cut in a name (else the C code reads the
		// stack after them), or of none read and of a zero of the memory map at the first byte
		// (at mm0).
		cutLocal := func(mm0 int) int {
			end := cut()
			for _, nm := range names {
				if end > nm[0] && end < nm[0]+nm[1] {
					data[nm[0]+r.IntN(end-nm[0])] = 0
				} else if end == nm[0] && nm[1] != 0 {
					mm[mm0] = 0
				}
			}
			return end
		}
		switch r.IntN(5) {
		case 0:
			// The pretty images: of an index or -1, of a type and a name (of a zero in it: the C
			// code does not end it, of its buffer of the stack of 128 bytes).
			if r.IntN(3) != 0 {
				starts = append(starts, 0)
				u32(uint32(r.IntN(len(imgs))))
			} else {
				starts = append(starts, 0)
				u32(0xFFFFFFFF)
				u8(uint8(r.Uint32()))
				n := 1 + r.IntN(127)
				u8(uint8(n))
				names = append(names, [2]int{len(data), n})
				for i := 0; i < n; i++ {
					u8([]uint8{'a' + uint8(r.IntN(26)), uint8(r.Uint32())}[r.IntN(2)])
				}
				data[names[0][0]+r.IntN(n)] = 0
			}
			trailing(r.IntN(4))
			end := len(data)
			switch r.IntN(3) {
			case 0:
				end = 0
			case 1:
				if len(names) != 0 {
					nm := names[0]
					z := strings.IndexByte(string(data[nm[0]:nm[0]+nm[1]]), 0)
					end = nm[0] + z + 1 + r.IntN(nm[1]-z)
				}
			}
			var ret bool
			off := run(end, func(f unsafe.Pointer) {
				ret = ctest_nox_parse_thing_pretty_image((*nox_thing)(obj.ptr(0)), (*nox_memfile)(f), attr.ptr(0))
			})
			pimg := img(obj.u32(112))
			obj.set32(112, 0)
			res = append(res, "pretty", end, ret, off, pimg, obj.clone(), attr.clone(), append([]string(nil), msgs...))
		case 1:
			// The static draws: of an image of an index or -1, of a type and a name.
			entry(255)
			trailing(r.IntN(4))
			end := cut()
			var ret bool
			off := run(end, func(f unsafe.Pointer) {
				ret = ctest_nox_things_static_draw_parse((*nox_thing)(obj.ptr(0)), (*nox_memfile)(f), attr.ptr(0))
			})
			p := unsafe.Pointer(uintptr(obj.u32(92)))
			dd := cmemAt(p, 8)
			fn := drawFn(obj.u32(88))
			res = append(res, "static", end, ret, off, fn, dd.u32(0), img(dd.u32(4)))
			ctestFree(p)
			obj.set32(88, 0)
			obj.set32(92, 0)
			res = append(res, obj.clone(), attr.clone(), append([]string(nil), msgs...))
		case 2:
			// The images of the animations of the states: of a signed count (of the allocs that
			// fail, of the negative ones) of 16 bits at 40, of images of indexes or -1, of types
			// and names (of up to 127 bytes, of the buffer of 128 bytes of the stack of the C
			// code).
			for i := range anim {
				anim[i] = uint8(r.Uint32())
			}
			cnt := []int{0, 1, 2, 3, r.IntN(8), r.IntN(8), r.IntN(32), 255, 256, 300, -1, -2, -32768, -1 - r.IntN(300)}[r.IntN(14)]
			anim.set16(40, uint16(cnt))
			for i := 0; i < cnt; i++ {
				entry(127)
			}
			end := cutLocal(830848 - 830832)
			var ret int32
			off := run(end, func(f unsafe.Pointer) {
				ret = ctest_sub_44BE90((*client.AnimationVector)(intPtr(anim.addr(0))), (*nox_memfile)(f))
			})
			p := unsafe.Pointer(uintptr(anim.u32(4)))
			res = append(res, "state", cnt, end, ret, off, p != nil)
			if p != nil {
				res = append(res, imgWords(p, max(cnt, 0)))
				ctestFree(p)
			}
			anim.set32(4, 0)
			res = append(res, anim.clone(), append([]string(nil), msgs...))
		case 3:
			// The static random draws: of a count of a byte, of images of indexes or -1, of types
			// and names.
			cnt := []int{0, 1, 2, 3, r.IntN(8), r.IntN(32), 255}[r.IntN(7)]
			u8(uint8(cnt))
			for i := 0; i < cnt; i++ {
				entry(255)
			}
			end := cut()
			var p unsafe.Pointer
			off := run(end, func(f unsafe.Pointer) {
				p = ctest_nox_xxx_spriteLoadStaticRandomData_44C000(attr.ptr(0), (*nox_memfile)(f))
			})
			res = append(res, "random", cnt, end, off, p != nil)
			if p != nil {
				dd := cmemAt(p, 12)
				ip := unsafe.Pointer(uintptr(dd.u32(4)))
				res = append(res, dd.u32(0), dd[8:].clone(), ip != nil)
				if ip != nil {
					res = append(res, imgWords(ip, int(dd[8])))
					ctestFree(ip)
				}
				ctestFree(p)
			}
			res = append(res, attr.clone(), append([]string(nil), msgs...))
		case 4:
			// The animated draws: of a count and a duration of the frames of bytes, a kind (of
			// a name of a length of a byte), and images of indexes or -1, of types and names.
			cnt := []int{0, 1, 2, 3, r.IntN(8), r.IntN(32), 255}[r.IntN(7)]
			u8(uint8(cnt))
			u8([]uint8{0, 1, 0x80, 0xFF, uint8(r.Uint32())}[r.IntN(5)])
			if r.IntN(3) != 0 {
				kind := []string{"OneShot", "OneShotRemove", "Loop", "LoopAndFade", "Random", "Slave",
					"", "Loo", "LoopAndFadeX", "slave"}[r.IntN(10)]
				u8(uint8(len(kind)))
				names = append(names, [2]int{len(data), len(kind)})
				data = append(data, kind...)
			} else {
				name(255)
			}
			for i := 0; i < cnt; i++ {
				entry(255)
			}
			end := cut()
			var ret bool
			off := run(end, func(f unsafe.Pointer) {
				ret = ctest_nox_things_animate_draw_parse((*nox_thing)(obj.ptr(0)), (*nox_memfile)(f), attr.ptr(0))
			})
			p := unsafe.Pointer(uintptr(obj.u32(92)))
			dd := cmemAt(p, 16)
			ip := unsafe.Pointer(uintptr(dd.u32(4)))
			fn := drawFn(obj.u32(88))
			res = append(res, "animate", cnt, end, ret, off, fn, dd.u32(0), dd[8:12].clone(), dd.u32(12), ip != nil)
			if ip != nil {
				res = append(res, imgWords(ip, int(dd[8])))
				ctestFree(ip)
			}
			ctestFree(p)
			obj.set32(88, 0)
			obj.set32(92, 0)
			res = append(res, obj.clone(), attr.clone(), append([]string(nil), msgs...))
		}
	}
	require.Equal(t, "ea5cd962d0b7b6ac32ff251f762b6b70c3ee8ab0", hashResults(res...))
}
