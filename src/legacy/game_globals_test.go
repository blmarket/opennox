package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheatEquipAll(t *testing.T) {
	flag := cvar(ctestvar_nox_cheat_allowall()).restored(t)
	require.Len(t, flag, 4)
	flag.set32(0, 0xffffffff)
	for _, enabled := range []bool{false, true, true, false} {
		CheatEquipAll(enabled)
		if enabled {
			require.Equal(t, uint32(1), flag.u32(0))
		} else {
			require.Zero(t, flag.u32(0))
		}
	}
}

func TestNetCodeCacheEviction(t *testing.T) {
	cache := cvar(ctestvar_nox_server_netCodeCache()).restored(t)
	need := cvar(ctestvar_nox_server_needInitNetCodeCache()).restored(t)
	require.Len(t, cache, 208)
	clear(cache)
	need.set32(0, 1)
	lookup := ctest_nox_server_netCodeCache_lookupObj_4ECD90
	add := ctest_nox_server_netCodeCache_addObj_4ECEA0
	require.Zero(t, lookup(1))
	require.Zero(t, need.u32(0))
	entry := func(i int) int32 { return cache.addr(8 + 12*i) }
	require.Equal(t, uint32(entry(15)), cache.u32(0))
	require.Equal(t, uint32(entry(0)), cache.u32(4))

	var objs testMems
	for i := 0; i < 17; i++ {
		obj := newObject(t)
		obj.set32(36, uint32(i+1))
		objs = append(objs, obj)
		if i < 16 {
			require.Equal(t, entry(15-i), add(obj.addr(0)))
		}
	}
	require.Zero(t, cache.u32(0))
	require.Equal(t, uint32(entry(0)), cache.u32(200))
	require.Equal(t, uint32(entry(15)), cache.u32(204))

	// Promote the oldest object so the second oldest is evicted instead.
	require.Equal(t, objs[0].addr(0), lookup(1))
	require.Equal(t, entry(14), add(objs[16].addr(0)))
	require.Zero(t, lookup(2))
	require.Equal(t, objs[16].addr(0), lookup(17))
	require.Equal(t, objs[0].addr(0), lookup(1))

	ctest_sub_4ECFA0((*nox_object_t)(objs[16].ptr(0)))
	require.Zero(t, lookup(17))
	require.Equal(t, entry(14), add(objs[1].addr(0)))
	require.Equal(t, objs[1].addr(0), lookup(2))
}
