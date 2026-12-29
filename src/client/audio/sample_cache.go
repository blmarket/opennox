package audio

import "unsafe"

// ListItem is the intrusive circular doubly-linked list node shared by audio
// sample caches, entries, and data chunks.
type ListItem struct {
	Next uintptr // 0
	Prev uintptr // 4
	List uintptr // 8
}

// SampleCache tracks cached audio sample entries and their entry/chunk free lists.
// Layout matches nox_audio_sample_cache_t.
type SampleCache struct {
	Bag       unsafe.Pointer // 0
	ChunkFree *uint32        // 4
	EntryFree *uint32        // 8
	List      ListItem       // 12
	ChunkSize uint32         // 24
}

// SampleEntry is a cached sample header stored in SampleCache.List.
type SampleEntry struct {
	Node     ListItem     // 0
	RefCount int32        // 12
	_        [16]byte     // 16
	Chunks   ListItem     // 32
	_        [8]byte      // 44
	Cache    *SampleCache // 52
}

// SampleChunk is one buffered audio chunk linked into a sample's chunk list.
type SampleChunk struct {
	Node           ListItem // 0
	Data           uint32   // 12
	Size           uint32   // 16
	BytesPerSecond uint32   // 20
}

// SampleBufHeader describes the inline sample buffer and optional chunk list
// bound to a Voice.
type SampleBufHeader struct {
	Data   uint32   // 0
	Size   uint32   // 4
	Chunks ListItem // 8
}

// Voice holds the active sample binding and playback cursor fields of an audio voice.
// Layout matches nox_audio_voice_t (312 bytes on 386).
type Voice struct {
	_         [288]byte
	// Sample and Chunk are stored as raw words so writing into uninitialized C voice
	// memory does not trigger Go write barriers on arbitrary prior bytes.
	Sample    uintptr // 288
	Chunk     uintptr // 292
	Data      uint32  // 296
	Remaining uint32  // 300
	Size      uint32  // 304
	Field308  uint32  // 308
}

var (
	_ = [1]struct{}{}[12-unsafe.Sizeof(ListItem{})]
	_ = [1]struct{}{}[28-unsafe.Sizeof(SampleCache{})]
	_ = [1]struct{}{}[56-unsafe.Sizeof(SampleEntry{})]
	_ = [1]struct{}{}[24-unsafe.Sizeof(SampleChunk{})]
	_ = [1]struct{}{}[20-unsafe.Sizeof(SampleBufHeader{})]
	_ = [1]struct{}{}[312-unsafe.Sizeof(Voice{})]
)

func listNext(n *ListItem) *ListItem {
	it := (*ListItem)(unsafe.Pointer(n.Next))
	if it != nil && it.List == n.Next {
		return nil
	}
	return it
}

func listPrev(n *ListItem) *ListItem {
	last := (*ListItem)(unsafe.Pointer(n.Prev))
	if last.List != n.Prev {
		return last
	}
	return nil
}

func listRemove(n *ListItem) {
	self := uintptr(unsafe.Pointer(n))
	(*ListItem)(unsafe.Pointer(n.Prev)).Next = n.Next
	(*ListItem)(unsafe.Pointer(n.Next)).Prev = n.Prev
	n.Next = self
	n.Prev = self
}

func pushFreeList(head *uint32, item unsafe.Pointer) uintptr {
	slot := uintptr(item) - 4
	*(*uint32)(unsafe.Pointer(slot)) = *head
	*head = uint32(slot)
	return slot
}

// EvictUnused frees the oldest sample entry in the cache that has a zero reference count.
// Returns true if an entry was evicted.
func (c *SampleCache) EvictUnused() bool {
	for it := listPrev(&c.List); it != nil; it = listPrev(it) {
		e := (*SampleEntry)(unsafe.Pointer(it))
		if e.RefCount == 0 {
			e.Free()
			return true
		}
	}
	return false
}

// Free unlinks the sample entry (if linked), returns all of its data chunks to
// the cache's chunk free list, and returns the entry to the cache's entry free list.
func (e *SampleEntry) Free() uintptr {
	if e.Node.Prev != uintptr(unsafe.Pointer(e)) {
		listRemove(&e.Node)
	}
	for it := listNext(&e.Chunks); it != nil; it = listNext(&e.Chunks) {
		listRemove(it)
		ch := (*SampleChunk)(unsafe.Pointer(it))
		ch.BytesPerSecond = 0
		pushFreeList(e.Cache.ChunkFree, unsafe.Pointer(ch))
	}
	return pushFreeList(e.Cache.EntryFree, unsafe.Pointer(e))
}

// FirstChunk returns the first buffered chunk attached to h, or nil if none.
func (h *SampleBufHeader) FirstChunk() *SampleChunk {
	return (*SampleChunk)(unsafe.Pointer(listNext(&h.Chunks)))
}

// SetSample binds sample to the voice and initializes its current playback chunk,
// data pointer, remaining length, and total size. Passing nil detaches the sample.
func (v *Voice) SetSample(sample *SampleBufHeader) {
	v.Sample = uintptr(unsafe.Pointer(sample))
	if sample == nil {
		return
	}
	ch := sample.FirstChunk()
	v.Chunk = uintptr(unsafe.Pointer(ch))
	if ch != nil {
		v.Data = ch.Data
		v.Remaining = ch.Size
		v.Size = ch.Size
		sample.Data = 0
		return
	}
	v.Data = sample.Data
	v.Remaining = sample.Size
	v.Size = sample.Size
}
