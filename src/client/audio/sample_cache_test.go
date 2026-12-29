package audio

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/internal/alloc"
)

type testBuf []byte

func newTestBuf(t testing.TB, size int) testBuf {
	t.Helper()
	b, free := alloc.Make([]byte{}, size)
	t.Cleanup(free)
	return testBuf(b)
}

func (m testBuf) ptr(off int) unsafe.Pointer { return unsafe.Pointer(&m[off]) }
func (m testBuf) addr(off int) uint32        { return uint32(uintptr(m.ptr(off))) }
func (m testBuf) set32(off int, v uint32)    { binary.LittleEndian.PutUint32(m[off:], v) }
func (m testBuf) u32(off int) uint32         { return binary.LittleEndian.Uint32(m[off:]) }
func (m testBuf) setPtr(off int, o testBuf)  { m.set32(off, o.addr(0)) }

type testBufs []testBuf

func (ms testBufs) ref(a uint32) uint32 {
	for i, m := range ms {
		base := m.addr(0)
		if a >= base && a < base+uint32(len(m)) {
			return 0xA0000000 | uint32(i)<<16 | (a - base)
		}
	}
	return a
}

func (ms testBufs) words() []uint32 {
	var out []uint32
	for _, m := range ms {
		for off := 0; off+4 <= len(m); off += 4 {
			out = append(out, ms.ref(m.u32(off)))
		}
	}
	return out
}

func hashAudioResults(vals ...any) string {
	h := sha1.New()
	for _, v := range vals {
		fmt.Fprintf(h, "%v;", v)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func listClear(head unsafe.Pointer) {
	n := (*ListItem)(head)
	self := uintptr(head)
	n.Next = self
	n.Prev = self
	n.List = self
}

func listPushFront(head, item unsafe.Pointer) {
	h := (*ListItem)(head)
	it := (*ListItem)(item)
	it.Prev = uintptr(head)
	it.Next = h.Next
	h.Next = uintptr(item)
	(*ListItem)(unsafe.Pointer(it.Next)).Prev = uintptr(item)
}

func newTestSampleCache(t *testing.T, r *rand.Rand) (mems testBufs, entries []testBuf) {
	cache, free4, free8 := newTestBuf(t, 28), newTestBuf(t, 4), newTestBuf(t, 4)
	cache.setPtr(4, free4)
	cache.setPtr(8, free8)
	free4.set32(0, 0xEE)
	listClear(cache.ptr(12))
	mems = testBufs{cache, free4, free8}
	for i := 0; i < r.IntN(4); i++ {
		e := newTestBuf(t, 88)
		e.set32(4+8, uint32(i+1))
		if r.IntN(5) == 0 {
			e.set32(4+8, e.addr(4))
		}
		e.set32(4+12, uint32(r.IntN(2)))
		e.setPtr(4+52, cache)
		listClear(e.ptr(4 + 32))
		mems = append(mems, e)
		for j := 0; j < r.IntN(3); j++ {
			c := newTestBuf(t, 28)
			c.set32(4+8, uint32(j+1))
			c.set32(4+20, 0xEE)
			listPushFront(e.ptr(4+32), c.ptr(4))
			mems = append(mems, c)
		}
		if r.IntN(4) != 0 {
			listPushFront(cache.ptr(12), e.ptr(4))
		} else {
			listClear(e.ptr(4))
		}
		entries = append(entries, e)
	}
	return mems, entries
}

func TestSampleCacheEvictAndFree(t *testing.T) {
	// Empty cache returns false.
	cacheBuf := newTestBuf(t, 28)
	chunkFree := newTestBuf(t, 4)
	entryFree := newTestBuf(t, 4)
	cache := (*SampleCache)(cacheBuf.ptr(0))
	cache.ChunkFree = (*uint32)(chunkFree.ptr(0))
	cache.EntryFree = (*uint32)(entryFree.ptr(0))
	listClear(unsafe.Pointer(&cache.List))
	require.False(t, cache.EvictUnused())

	// Push two entries: older (tail) is referenced, newer (head) is unreferenced with one chunk.
	oldBuf := newTestBuf(t, 88)
	oldEntry := (*SampleEntry)(oldBuf.ptr(4))
	oldEntry.RefCount = 1
	oldEntry.Cache = cache
	listClear(unsafe.Pointer(&oldEntry.Chunks))
	listPushFront(unsafe.Pointer(&cache.List), unsafe.Pointer(&oldEntry.Node))

	newBuf := newTestBuf(t, 88)
	newEntry := (*SampleEntry)(newBuf.ptr(4))
	newEntry.RefCount = 0
	newEntry.Cache = cache
	listClear(unsafe.Pointer(&newEntry.Chunks))
	chunkBuf := newTestBuf(t, 28)
	chunk := (*SampleChunk)(chunkBuf.ptr(4))
	chunk.BytesPerSecond = 22050
	listPushFront(unsafe.Pointer(&newEntry.Chunks), unsafe.Pointer(&chunk.Node))
	listPushFront(unsafe.Pointer(&cache.List), unsafe.Pointer(&newEntry.Node))

	// EvictUnused skips referenced tail entry and evicts the unreferenced one.
	require.True(t, cache.EvictUnused())
	require.EqualValues(t, 0, chunk.BytesPerSecond)
	require.Equal(t, chunkBuf.addr(0), *cache.ChunkFree)
	require.Equal(t, newBuf.addr(0), *cache.EntryFree)
	// Referenced entry remains linked; a second evict finds nothing unused.
	require.False(t, cache.EvictUnused())
	require.Equal(t, uintptr(unsafe.Pointer(&oldEntry.Node)), cache.List.Next)
	require.Equal(t, uintptr(unsafe.Pointer(&oldEntry.Node)), cache.List.Prev)

	// Freeing the remaining entry unlinks it and returns it to the entry free list.
	slot := oldEntry.Free()
	require.Equal(t, uintptr(oldBuf.addr(0)), slot)
	require.Equal(t, oldBuf.addr(0), *cache.EntryFree)
	require.Equal(t, uintptr(unsafe.Pointer(&cache.List)), cache.List.Next)
	require.Equal(t, uintptr(unsafe.Pointer(&cache.List)), cache.List.Prev)
}

func TestSampleCacheFreeGolden(t *testing.T) {
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := rand.New(rand.NewPCG(seed, 0x6e6f78))
		mems, entries := newTestSampleCache(t, r)
		evicted := int32(0)
		if (*SampleCache)(mems[0].ptr(0)).EvictUnused() {
			evicted = 1
		}
		res = append(res, evicted, mems.words())
		if len(entries) > 0 {
			e := entries[r.IntN(len(entries))]
			slot := (*SampleEntry)(e.ptr(4)).Free()
			res = append(res, mems.ref(uint32(slot)), mems.words())
		}
	}
	require.Equal(t, "c4f5d172b8f8587332599f3c9465563d3531724a", hashAudioResults(res...))
}

func TestVoiceSetSample(t *testing.T) {
	vBuf := newTestBuf(t, 312)
	v := (*Voice)(vBuf.ptr(0))

	// Nil sample clears Sample pointer and leaves other bytes untouched.
	v.SetSample(nil)
	require.Equal(t, make([]byte, 312), []byte(vBuf))

	// Flat sample (no chunks): uses SampleBufHeader.Data and Size.
	hdrBuf := newTestBuf(t, 24)
	hdr := (*SampleBufHeader)(hdrBuf.ptr(0))
	hdr.Data = 0x1111
	hdr.Size = 0x2222
	listClear(unsafe.Pointer(&hdr.Chunks))
	v.SetSample(hdr)
	require.Equal(t, uintptr(hdrBuf.addr(0)), v.Sample)
	require.Equal(t, uintptr(0), v.Chunk)
	require.EqualValues(t, 0x1111, v.Data)
	require.EqualValues(t, 0x2222, v.Remaining)
	require.EqualValues(t, 0x2222, v.Size)
	require.EqualValues(t, 0x1111, hdr.Data)

	// Chunked sample: uses first chunk's Data/Size and clears hdr.Data.
	chunkBuf := newTestBuf(t, 24)
	ch := (*SampleChunk)(chunkBuf.ptr(0))
	ch.Data = 0x3333
	ch.Size = 0x4444
	listPushFront(unsafe.Pointer(&hdr.Chunks), unsafe.Pointer(&ch.Node))
	v.SetSample(hdr)
	require.Equal(t, uintptr(hdrBuf.addr(0)), v.Sample)
	require.Equal(t, uintptr(chunkBuf.addr(0)), v.Chunk)
	require.EqualValues(t, 0x3333, v.Data)
	require.EqualValues(t, 0x4444, v.Remaining)
	require.EqualValues(t, 0x4444, v.Size)
	require.EqualValues(t, 0, hdr.Data)
}

func TestVoiceSetSampleGolden(t *testing.T) {
	var res []any
	v := newTestBuf(t, 312)
	(*Voice)(v.ptr(0)).SetSample(nil)
	require.Equal(t, make([]byte, 312), []byte(v))
	for k := 0; k < 4; k++ {
		for i := range v {
			v[i] = byte(i)
		}
		a2, it := newTestBuf(t, 24), newTestBuf(t, 24)
		a2.set32(0, 0x11)
		a2.set32(4, 0x22)
		it.set32(12, 0x33)
		it.set32(16, 0x44)
		switch k {
		case 1:
			a2.setPtr(8, it)
			it.setPtr(8, it)
		case 2:
			a2.setPtr(8, it)
			it.set32(8, 5)
		case 3:
			a2.setPtr(8, it)
			it.set32(16, 0xFFFFFFFF)
		}
		(*Voice)(v.ptr(0)).SetSample((*SampleBufHeader)(a2.ptr(0)))
		mems := testBufs{v, a2, it}
		res = append(res, mems.words())
	}
	require.Equal(t, "aaf45b6e9c92a0b66f1dba7a22579885105e0f27", hashAudioResults(res...))
}
