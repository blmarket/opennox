package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/stretchr/testify/require"
)

// Unit tests of the C functions that read sections of thing.bin (GAME1.c, GAME2.c and
// client__draw__parse__parse.c). The expected values are those of the original C code.

// memfileCall calls fnc with a memfile of data (copied to C memory), and returns its result and
// the offset after.
func memfileCall(t *testing.T, data []byte, fnc func(f unsafe.Pointer) int32) (int32, int) {
	m := newCmem(t, len(data))
	copy(m, data)
	f := ctestMemfileAt(m, 0)
	r := fnc(unsafe.Pointer(f))
	return r, ctestMemfileDone(f)
}

// strs is strings with their length in a byte, ending with a 0.
func (b *thingBuf) strs() {
	for i := 0; i < b.r.IntN(4); i++ {
		n := 1 + b.r.IntN(30)
		b.u8(byte(n))
		b.bytes(n)
	}
	b.u8(0)
}

// align64 is a byte at the next multiple of 8, in 8 bytes.
func (b *thingBuf) align64(v byte) {
	for len(b.b)%8 != 0 {
		b.bytes(1)
	}
	b.u8(v)
	b.bytes(7)
}

// end is the end of a section, sometimes wrong.
func (b *thingBuf) end() bool {
	if b.r.IntN(4) == 0 {
		b.i32(int32(b.r.IntN(1 << 30)))
		return false
	}
	b.i32(0x454E4420) // END
	return true
}

func TestThingSkipAUD(t *testing.T) {
	var res []int
	for seed := uint64(0); seed < 300; seed++ {
		b := &thingBuf{r: newTestRand(seed)}
		for n := b.count(6); n > 0; n-- {
			b.str()
			b.bytes(9)
			b.strs()
		}
		n := len(b.b)
		b.bytes(8)
		r, off := memfileCall(t, b.b, ctest_nox_thing_skip_AUD_414D40)
		require.Equal(t, int32(1), r)
		require.Equal(t, n, off, "seed %d", seed)
		res = append(res, off)
	}
	require.Equal(t, "cc0715c87a3ad66a00664aba0097427b3909b58f", hashResults(res))
}

func TestThingReadEDGE(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		b := &thingBuf{r: newTestRand(seed)}
		b.bytes(4)
		b.str()
		b.bytes(9)
		v19 := byte(b.r.IntN(4))
		b.u8(v19)
		b.bytes(1)
		ok := false
		if b.r.IntN(5) == 0 {
			b.u8(1)
		} else {
			b.u8(byte(b.r.IntN(3) * 2))
			v9, v21 := byte(b.r.IntN(3)), byte(b.r.IntN(3))
			b.u8(v9)
			b.u8(v21)
			for i := 0; i < 2*int(v19)*int(v9+v21); i++ {
				b.image()
			}
			ok = b.end()
		}
		n := len(b.b)
		b.bytes(8)
		buf := newCmem(t, 256)
		r, off := memfileCall(t, b.b, func(f unsafe.Pointer) int32 { return ctest_nox_thing_read_EDGE_414E70((*nox_memfile)(f), buf.ptr(0)) })
		require.Equal(t, ok, r != 0, "seed %d", seed)
		require.Equal(t, n, off, "seed %d", seed)
		res = append(res, r, off, buf.clone())
	}
	require.Equal(t, "66ade1b1fab0fc91e353340bd7e1de5a6e6c8d1f", hashResults(res...))
}

func TestThingReadWALL(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		b := &thingBuf{r: newTestRand(seed)}
		b.bytes(4)
		b.str()
		b.bytes(14)
		cnt := b.r.IntN(11)
		b.align64(byte(cnt))
		ok := true
		for i := 0; i < cnt && i < 8; i++ {
			b.str()
		}
		if cnt > 8 {
			ok = false
		} else {
			b.str()
			b.str()
			b.str()
			b.bytes(1)
			for i := 0; i < 15; i++ {
				k := b.r.IntN(3)
				b.align64(byte(k))
				for j := 0; j < 4*k; j++ {
					b.bytes(8)
					b.image()
				}
			}
			ok = b.end()
		}
		n := len(b.b)
		b.bytes(8)
		buf := newCmem(t, 256)
		r, off := memfileCall(t, b.b, func(f unsafe.Pointer) int32 { return ctest_nox_thing_read_WALL_414F60((*nox_memfile)(f), buf.ptr(0)) })
		require.Equal(t, ok, r != 0, "seed %d", seed)
		require.Equal(t, n, off, "seed %d", seed)
		res = append(res, r, off, buf.clone())
	}
	require.Equal(t, "e5f420ffe0f3b3e7e1fb59f255f01edbcc369c3d", hashResults(res...))
}

// avnt is the data of an AVNT section, with no name: operations of 1 byte, and their data.
func (b *thingBuf) avnt() bool {
	for {
		op := b.r.IntN(12)
		if b.r.IntN(30) == 0 {
			op = 0xF0
		}
		b.u8(byte(op))
		switch op {
		case 0:
			return true
		case 1, 2, 3, 4, 5:
			b.bytes(1)
		case 6, 9, 10:
			b.bytes(2)
		case 7:
			b.strs()
		case 8:
			b.bytes(8)
		default:
			return false
		}
	}
}

func TestThingSkipAVNT(t *testing.T) {
	var res []int
	for seed := uint64(0); seed < 300; seed++ {
		b := &thingBuf{r: newTestRand(seed)}
		inner := seed%3 == 0
		if !inner {
			b.str()
		}
		ok := b.avnt()
		n := len(b.b)
		b.bytes(8)
		fnc := ctest_nox_thing_skip_AVNT_452B00
		if inner {
			fnc = ctest_nox_thing_skip_AVNT_inner_452B30
		}
		r, off := memfileCall(t, b.b, fnc)
		require.Equal(t, ok, r != 0, "seed %d", seed)
		require.Equal(t, n, off, "seed %d", seed)
		res = append(res, int(r), off)
	}
	require.Equal(t, "7377c606e13df7277bbf66fd8c97770d02804877", hashResults(res))
}

func TestLoadVectorAnimated(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 40; seed++ {
		b := &thingBuf{r: newTestRand(seed)}
		b.bytes(2)
		name := []string{"OneShot", "OneShotRemove", "Loop", "LoopAndFade", "Random", "Slave", "", "Bad"}[seed%8]
		b.u8(byte(len(name)))
		b.b = append(b.b, name...)
		n := len(b.b)
		b.bytes(8)
		a := newCmem(t, 48)
		for i := range a {
			a[i] = 0xEE
		}
		r, off := memfileCall(t, b.b, func(f unsafe.Pointer) int32 {
			return ctest_nox_xxx_loadVectorAnimated_44B8B0((*client.AnimationVector)(intPtr(a.addr(0))), (*nox_memfile)(f))
		})
		require.Equal(t, int32(1), r)
		require.Equal(t, n, off)
		res = append(res, a.clone())
	}
	require.Equal(t, "cdec4797e44077bbf6fab5b7bd367b31a3909027", hashResults(res...))
}
