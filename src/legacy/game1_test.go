package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Unit tests of C functions of GAME1.c. The expected values are those of the original C code.

func newTestRand(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, 0x6e6f78))
}

func hashResults(v ...any) string {
	h := sha1.New()
	for _, x := range v {
		fmt.Fprintf(h, "%v;", x)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func TestCliCanTalkMB(t *testing.T) {
	for _, c := range []struct {
		s   []uint16
		exp int
	}{
		{[]uint16{}, 1},
		{[]uint16{'a'}, 1},
		{[]uint16{'a', 'b', 0xff}, 1},
		{[]uint16{0x100}, 0},
		{[]uint16{'a', 0x4e00, 'b'}, 0},
		{[]uint16{'a', 'b', 0x0101}, 0},
	} {
		buf, free := alloc.Make([]uint16{}, len(c.s)+1)
		copy(buf, c.s)
		require.Equal(t, c.exp, ctestCliCanTalkMB(&buf[0]), "%x", c.s)
		free()
	}
}

func TestWallSecretNext(t *testing.T) {
	require.Equal(t, int32(0), ctestWallSecretNext(nil))
	p, free := alloc.New(int32(0))
	defer free()
	*p = 0x12345678
	require.Equal(t, int32(0x12345678), ctestWallSecretNext(p))
}

func TestSub4113A0(t *testing.T) {
	var res []int
	a, free := alloc.New([2]int32{})
	defer free()
	for v2 := int32(-3); v2 <= 50; v2++ {
		for v3 := int32(-3); v3 <= 50; v3++ {
			for a2 := int32(-1); a2 <= 12; a2++ {
				*a = [2]int32{v2, v3}
				res = append(res, ctestSub4113A0(a, a2))
			}
		}
	}
	require.Equal(t, "411fc5c3f3939f8454816820131f3a94fb5ed869", hashResults(res))
}

func TestModifNext(t *testing.T) {
	var m [2]ctestObj412ae0
	p, free := alloc.New(m)
	defer free()
	next := unsafe.Pointer(&p[1])
	p[0].field_34 = (*ctestObj412ae0)(next)
	require.Equal(t, next, ctestModifNext(unsafe.Pointer(&p[0])))
	require.Nil(t, ctestModifNext(unsafe.Pointer(&p[1])))
}

// thingBuf builds data of thing.bin sections.
type thingBuf struct {
	r *rand.Rand
	b []byte
}

func (b *thingBuf) bytes(n int) {
	for i := 0; i < n; i++ {
		b.b = append(b.b, byte(b.r.IntN(256)))
	}
}

func (b *thingBuf) u8(v byte) {
	b.b = append(b.b, v)
}

func (b *thingBuf) i32(v int32) {
	b.b = binary.LittleEndian.AppendUint32(b.b, uint32(v))
}

// str is a string with its length in a byte.
func (b *thingBuf) str() {
	n := b.r.IntN(4) * b.r.IntN(80)
	b.u8(byte(n))
	b.bytes(n)
}

// str16 is a string with its length in 16 bits.
func (b *thingBuf) str16() {
	n := b.r.IntN(3) * b.r.IntN(400)
	b.b = binary.LittleEndian.AppendUint16(b.b, uint16(n))
	b.bytes(n)
}

// image is a reference to an image: an index, or -1, a byte and a name.
func (b *thingBuf) image() {
	if b.r.IntN(2) == 0 {
		b.i32(int32(b.r.IntN(5000)))
		return
	}
	b.i32(-1)
	b.bytes(1)
	b.str()
}

// count is the count of entries: sometimes 0 or below.
func (b *thingBuf) count(max int) int {
	switch b.r.IntN(8) {
	case 0:
		b.i32(0)
		return 0
	case 1:
		b.i32(-int32(b.r.IntN(3)) - 1)
		return 0
	}
	n := 1 + b.r.IntN(max)
	b.i32(int32(n))
	return n
}

func (b *thingBuf) flor() bool {
	b.bytes(4)
	b.str()
	b.bytes(12)
	x, y, z := b.r.IntN(4), b.r.IntN(4), b.r.IntN(4)
	b.u8(byte(x))
	b.u8(byte(y))
	b.u8(byte(z))
	b.bytes(1)
	for i := 0; i < x*y*z; i++ {
		b.image()
	}
	if b.r.IntN(3) == 0 {
		b.i32(int32(b.r.IntN(1 << 30)))
		return false
	}
	b.i32(0x454E4420) // END
	return true
}

func (b *thingBuf) spells() {
	for n := b.count(10); n > 0; n-- {
		b.str()
		b.bytes(3)
		b.str()
		b.image()
		b.image()
		b.bytes(4)
		b.str()
		b.str16()
		b.str()
		b.str()
		b.str()
	}
}

func (b *thingBuf) images() {
	for n := b.count(10); n > 0; n-- {
		b.str()
		frames := 1
		switch kind := b.r.IntN(4); kind {
		case 2:
			frames = b.r.IntN(4)
			b.u8(2)
			b.u8(byte(frames))
			b.bytes(1)
			b.str()
		default:
			b.u8(byte(kind))
		}
		for i := 0; i < frames; i++ {
			b.image()
		}
	}
}

func (b *thingBuf) abilities() {
	for n := b.count(10); n > 0; n-- {
		b.str()
		b.bytes(1)
		b.image()
		b.image()
		b.image()
		b.str()
		b.str16()
		b.str()
		b.str()
		b.str()
	}
}

// testThingReader reads sections made by gen with the reader, which must stop right after them.
func testThingReader(t *testing.T, read func([]byte) (int, int), gen func(b *thingBuf) bool, exp string) {
	var res []int
	for seed := uint64(0); seed < 300; seed++ {
		b := &thingBuf{r: newTestRand(seed)}
		ok := gen(b)
		n := len(b.b)
		// What comes after the section.
		b.bytes(8)
		buf, free := alloc.Make([]byte{}, len(b.b))
		copy(buf, b.b)
		r, off := read(buf)
		free()
		require.Equal(t, n, off, "seed %d", seed)
		require.Equal(t, ok, r != 0, "seed %d", seed)
		res = append(res, r, off)
	}
	require.Equal(t, exp, hashResults(res))
}

func TestThingReadFLOR(t *testing.T) {
	testThingReader(t, ctestThingReadFLOR, (*thingBuf).flor, "70de0806dafceef26b33dbea793f6f9d4e799d7d")
}

func TestThingSkipSpells(t *testing.T) {
	testThingReader(t, ctestThingSkipSpells, func(b *thingBuf) bool { b.spells(); return true }, "ba09cf9c80879963b7cd73265d7fc42e16c9efc5")
}

func TestThingReadImage(t *testing.T) {
	testThingReader(t, ctestThingReadImage, func(b *thingBuf) bool { b.images(); return true }, "799b513265f47146a7ac9dff20d1df1f69965543")
}

func TestThingReadAbility(t *testing.T) {
	testThingReader(t, ctestThingReadAbility, func(b *thingBuf) bool { b.abilities(); return true }, "d920f82cd801fc4db53a984c0e3a038aa8d05905")
}
