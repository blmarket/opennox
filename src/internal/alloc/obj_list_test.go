package alloc

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

func TestClassStatic(t *testing.T) {
	const cnt = 3
	al := NewClass("Test", 4, cnt)
	require.Equal(t, cnt, al.static.Count())
	require.Equal(t, 0, al.active.Count())
	require.Equal(t, 0, al.dynamic.Count())

	var ptrs []unsafe.Pointer
	for i := 1; i <= cnt; i++ {
		p := al.NewObject()
		require.NotNil(t, p)
		ptrs = append(ptrs, p)
		require.Equal(t, cnt-i, al.static.Count())
		require.Equal(t, i, al.active.Count())
		require.Equal(t, 0, al.dynamic.Count())
	}

	p := al.NewObject()
	require.Zero(t, p)
	require.Equal(t, 0, al.static.Count())
	require.Equal(t, cnt, al.active.Count())
	require.Equal(t, 0, al.dynamic.Count())

	al.FreeObjectFirst(ptrs[len(ptrs)-1])
	ptrs = ptrs[:len(ptrs)-1]
	require.Equal(t, 1, al.static.Count())
	require.Equal(t, cnt-1, al.active.Count())
	require.Equal(t, 0, al.dynamic.Count())

	al.FreeAllObjects()
	require.Equal(t, cnt, al.static.Count())
	require.Equal(t, 0, al.active.Count())
	require.Equal(t, 0, al.dynamic.Count())
	ptrs = nil

	for i := 1; i <= cnt; i++ {
		p := al.NewObject()
		require.NotNil(t, p)
		ptrs = append(ptrs, p)
		require.Equal(t, cnt-i, al.static.Count())
		require.Equal(t, i, al.active.Count())
		require.Equal(t, 0, al.dynamic.Count())
	}

	for i := range ptrs {
		if i%2 == 0 {
			al.FreeObjectFirst(ptrs[i])
		} else {
			al.FreeObjectLast(ptrs[i])
		}
		require.Equal(t, i+1, al.static.Count())
		require.Equal(t, cnt-(i+1), al.active.Count())
		require.Equal(t, 0, al.dynamic.Count())
	}
	ptrs = nil
	al.Free()
}

func TestClassKeepReuseAndSteadyStateGC(t *testing.T) {
	btCnt, btBytes, blCnt, blBytes := LiveStats()

	type pooledObj struct {
		A   uint32
		B   uint32
		Ptr unsafe.Pointer
		Tag uint32
	}
	cls := NewDynamicClassT("TestGCClass", pooledObj{}, 2)
	cls.Keep(unsafe.Offsetof(pooledObj{}.Tag))

	p1 := cls.NewObject()
	p2 := cls.NewObject()
	p3 := cls.NewObject() // dynamic allocation
	require.NotNil(t, p1)
	require.NotNil(t, p2)
	require.NotNil(t, p3)

	p1.A, p1.Tag = 0x11, 0xCAFEBABE
	p2.A, p2.Tag = 0x22, 0xDEADBEEF
	p3.A, p3.Tag = 0x33, 0x12345678
	runtime.GC()

	// FreeObjectFirst -> LIFO reuse; FreeObjectLast -> FIFO reuse.
	cls.FreeObjectFirst(p1)
	require.Equal(t, uint32(DeadWord), p1.A)
	require.Equal(t, uint32(0xCAFEBABE), p1.Tag)
	cls.FreeObjectLast(p2)
	require.Equal(t, uint32(DeadWord), p2.A)
	require.Equal(t, uint32(0xDEADBEEF), p2.Tag)
	runtime.GC()

	r1 := cls.NewObject()
	require.Equal(t, p1, r1)
	require.Equal(t, uint32(0), r1.A)
	require.Nil(t, r1.Ptr)
	require.Equal(t, uint32(0xCAFEBABE), r1.Tag)

	r2 := cls.NewObject()
	require.Equal(t, p2, r2)
	require.Equal(t, uint32(0), r2.A)
	require.Equal(t, uint32(0xDEADBEEF), r2.Tag)

	cls.FreeObjectFirst(p3)
	runtime.GC()
	cls.Free()
	runtime.GC()

	atCnt, atBytes, alCnt, alBytes := LiveStats()
	require.Equal(t, btCnt, atCnt)
	require.Equal(t, btBytes, atBytes)
	require.Equal(t, blCnt, alCnt)
	require.Equal(t, blBytes, alBytes)
}
