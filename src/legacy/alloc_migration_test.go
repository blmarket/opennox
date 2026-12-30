package legacy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/internal/alloc"
)

type allocSnapshot struct {
	trackedCnt, legacyCnt     int
	trackedBytes, legacyBytes uintptr
}

func snapshotAlloc() allocSnapshot {
	tc, tb, lc, lb := alloc.LiveStats()
	return allocSnapshot{trackedCnt: tc, trackedBytes: tb, legacyCnt: lc, legacyBytes: lb}
}

func TestAllocSteadyState_AudioCacheAndFreeList(t *testing.T) {
	before := snapshotAlloc()

	// Success path: allocate sample cache, pop/push entries across GCs, tear down.
	cache := ctest_sub_4BD340(7, 4096, 8, 128)
	require.NotNil(t, cache)
	runtime.GC()

	fl := *(*unsafe.Pointer)(unsafe.Add(cache, 4))
	p1 := ctest_sub_4BD2E0(fl)
	p2 := ctest_sub_4BD2E0(fl)
	require.NotNil(t, p1)
	require.NotNil(t, p2)
	runtime.GC()

	ctest_sub_4BD3C0((*nox_audio_sample_cache_t)(cache))
	runtime.GC()

	// Failure path: negative sample count triggers rollback of partial allocations.
	failed := ctest_sub_4BD340(7, 4096, -1, 128)
	require.Nil(t, failed)
	runtime.GC()

	require.Equal(t, before, snapshotAlloc())
}

func TestAllocSteadyState_Tiles(t *testing.T) {
	before := snapshotAlloc()

	g319SetMapgenState(0, 0, 0, 5, nil, nil, nil, nil)
	p1 := g319TileAlloc(1, 2, 0)
	p2 := g319TileAlloc(3, 4, 0)
	require.NotNil(t, p1)
	require.NotNil(t, p2)
	runtime.GC()

	require.Equal(t, p2, g319GetTileListHead())
	g319CFree(*(*unsafe.Pointer)(unsafe.Add(p1, 0)))
	g319CFree(p1)
	g319CFree(*(*unsafe.Pointer)(unsafe.Add(p2, 0)))
	g319CFree(p2)
	g319SetMapgenState(0, 0, 0, 5, nil, nil, nil, nil)
	runtime.GC()

	require.Equal(t, before, snapshotAlloc())
}

func TestAllocSteadyState_StringsAndStrtok(t *testing.T) {
	before := snapshotAlloc()

	cs := CString("alpha, beta\tgamma")
	require.NotNil(t, cs)
	runtime.GC()

	var st *byte
	t1 := cStrtok(cs, ", \t", &st)
	require.NotNil(t, t1)
	require.Equal(t, "alpha", GoString(t1))
	t2 := cStrtok(nil, ", \t", &st)
	require.NotNil(t, t2)
	require.Equal(t, "beta", GoString(t2))
	t3 := cStrtok(nil, ", \t", &st)
	require.NotNil(t, t3)
	require.Equal(t, "gamma", GoString(t3))
	require.Nil(t, cStrtok(nil, ", \t", &st))
	StrFree(cs)

	// Empty and delimiter-only strings return nil token without error.
	empty := CString("   ")
	var st2 *byte
	require.Nil(t, cStrtok(empty, " ", &st2))
	StrFree(empty)

	// CBytes empty and non-empty round-trip.
	cb0 := CBytes(nil)
	require.NotNil(t, cb0)
	alloc.FreePtr(cb0)

	cb := CBytes([]byte{1, 2, 3, 4})
	require.NotNil(t, cb)
	runtime.GC()
	require.Equal(t, []byte{1, 2, 3, 4}, unsafe.Slice((*byte)(cb), 4))
	alloc.FreePtr(cb)

	// CWString + StrFree (matches input_c.go) and CWStrSlice + cleanup.
	ws, _ := CWString("hello nox")
	runtime.GC()
	require.Equal(t, "hello nox", GoWString(ws))
	StrFree(ws)

	arr, freeArr := CWStrSlice([]string{"one", "two", ""})
	runtime.GC()
	require.Len(t, arr, 3)
	require.Equal(t, "one", GoWString(arr[0]))
	require.Equal(t, "two", GoWString(arr[1]))
	require.Equal(t, "", GoWString(arr[2]))
	freeArr()
	runtime.GC()

	require.Equal(t, before, snapshotAlloc())
}
