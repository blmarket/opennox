package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

// nativeAlloc allocates a zeroed, pinned Go-heap record released via alloc.FreePinned.
// Like calloc, it returns nil on overflow/failure and keeps a distinct lifetime from alloc.Free.
func nativeAlloc[T any]() *T {
	return alloc.AllocPinnedT[T]()
}
