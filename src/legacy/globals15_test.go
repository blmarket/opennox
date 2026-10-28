package legacy

import (
	"sync"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

// Unit tests of C functions that make, empty and free allocation classes (of friends, respawns,
// pending owners, votes, spawns, monster lists, chats, health changes and pixel spans), and add
// objects of them. The expected values are those of the original C code.

var handlesOnce sync.Once

// initHandles initializes the handles (of allocation classes), once for all the tests.
func initHandles() {
	handlesOnce.Do(handles.Init)
}

// newTestClass makes an allocation class of n objects of the size, freed at the end of the test,
// and returns its handle.
func newTestClass(t testing.TB, size, n int) unsafe.Pointer {
	initHandles()
	c := alloc.NewClass("TestClass", uintptr(size), n)
	t.Cleanup(c.Free)
	return c.UPtr()
}

// classInfo is the name of the class of the handle h, and its number of free objects and the
// distance between the first two, which it allocates.
func classInfo(h unsafe.Pointer) (string, int, uintptr) {
	c := alloc.AsClass(h)
	if c == nil {
		return "", 0, 0
	}
	var objs []uintptr
	for {
		p := c.NewObject()
		if p == nil {
			break
		}
		objs = append(objs, uintptr(p))
	}
	var d uintptr
	if len(objs) >= 2 {
		d = objs[1] - objs[0]
	}
	return c.String(), len(objs), d
}

func TestAllocClassesNew(t *testing.T) {
	initHandles()
	friends := cvar(ctestvar_nox_alloc_friendList_1203860()).restored(t)
	respawn := cvar(ctestvar_nox_alloc_respawn_1568020()).restored(t)
	pending := cvar(ctestvar_nox_alloc_pendingOwn_2386916()).restored(t)
	pendingList := cvar(ctestvar_dword_5d4594_2386920()).restored(t)
	vote := cvar(ctestvar_nox_alloc_vote_1599652()).restored(t)
	voteList := cvar(ctestvar_dword_5d4594_1599656()).restored(t)
	spawn := cvar(ctestvar_nox_alloc_spawn_2386216()).restored(t)
	spawnList := cvar(ctestvar_dword_5d4594_2386212()).restored(t)
	monsters := cvar(ctestvar_nox_alloc_monsterList_2386220()).restored(t)
	monsterList := cvar(ctestvar_dword_5d4594_2386224()).restored(t)
	monsterList2 := cvar(ctestvar_dword_5d4594_2386228()).restored(t)
	var res []any
	info := func(g cmem) {
		h := unsafe.Pointer(uintptr(g.u32(0)))
		name, n, d := classInfo(h)
		res = append(res, name, n, d)
		alloc.AsClass(h).Free()
	}
	for _, g := range []cmem{pendingList, voteList, spawnList, monsterList, monsterList2} {
		g.set32(0, 0xEE)
	}
	res = append(res, ctest_nox_xxx_allocClassListFriends_495980())
	info(friends)
	res = append(res, ctest_nox_xxx_allocItemRespawnArray_4ECA60())
	info(respawn)
	res = append(res, ctest_nox_xxx_allocPendingOwnsArray_516EE0(), pendingList.u32(0))
	info(pending)
	res = append(res, ctest_nox_xxx_allocVoteArray_5066D0(), voteList.u32(0))
	info(vote)
	res = append(res, ctest_nox_xxx_allocMonsterRelatedArrays_50D780(), spawnList.u32(0), monsterList.u32(0), monsterList2.u32(0))
	info(spawn)
	info(monsters)
	require.Equal(t, "446fbbaaf32838e38be8f458471d5a10ff317e37", hashResults(res...))
}

func TestAllocClassesFree(t *testing.T) {
	type class struct {
		g    cmem
		size int
	}
	classes := map[string]class{}
	for name, v := range map[string]func() (unsafe.Pointer, int){
		"respawn":  ctestvar_nox_alloc_respawn_1568020,
		"chat":     ctestvar_nox_alloc_chat_1197364,
		"friends":  ctestvar_nox_alloc_friendList_1203860,
		"vote":     ctestvar_nox_alloc_vote_1599652,
		"spawn":    ctestvar_nox_alloc_spawn_2386216,
		"monsters": ctestvar_nox_alloc_monsterList_2386220,
		"pending":  ctestvar_nox_alloc_pendingOwn_2386916,
		"health":   ctestvar_nox_alloc_healthChange_1301772,
		"pixels":   ctestvar_nox_alloc_pixelSpan_1301844,
	} {
		classes[name] = class{g: cvar(v()).restored(t), size: 8}
	}
	var lists []cmem
	for _, v := range []func() (unsafe.Pointer, int){
		ctestvar_dword_5d4594_1203864, ctestvar_dword_5d4594_1599656, ctestvar_dword_5d4594_2386212,
		ctestvar_dword_5d4594_2386224, ctestvar_dword_5d4594_2386228, ctestvar_dword_5d4594_2386920,
		ctestvar_dword_5d4594_1301776, ctestvar_dword_5d4594_1301780,
	} {
		lists = append(lists, cvar(v()).restored(t))
	}
	chatCnt := cmemmap(0x5D4594, 1197368, 4).restored(t)
	buf := cvar(ctestvar_dword_5d4594_1301848()).restored(t)
	var res []any
	reset := func() map[string]unsafe.Pointer {
		hs := map[string]unsafe.Pointer{}
		for name, c := range classes {
			h := newTestClass(t, c.size, 3)
			alloc.AsClass(h).NewObject()
			c.g.set32(0, uint32(uintptr(h)))
			hs[name] = h
		}
		for _, g := range lists {
			g.set32(0, 0xEE)
		}
		chatCnt.set32(0, 0xEE)
		return hs
	}
	state := func(hs map[string]unsafe.Pointer) {
		for _, name := range []string{"respawn", "chat", "friends", "vote", "spawn", "monsters", "pending", "health", "pixels"} {
			g := classes[name].g
			res = append(res, name, g.u32(0) == uint32(uintptr(hs[name])), g.u32(0) == 0, alloc.AsClass(hs[name]) != nil)
		}
		for _, g := range lists {
			res = append(res, g.u32(0))
		}
		res = append(res, chatCnt.u32(0))
	}
	for k, call := range []func(){
		ctest_sub_4ECA90, func() { res = append(res, ctest_sub_48D800()) }, func() { res = append(res, ctest_sub_4959D0()) },
		func() { res = append(res, ctest_sub_506720()) }, ctest_sub_50D820, func() { res = append(res, ctest_sub_516F10()) },
		func() { res = append(res, ctest_sub_49A8C0()) },
	} {
		hs := reset()
		call()
		res = append(res, k)
		state(hs)
	}
	// With no chat class.
	hs := reset()
	classes["chat"].g.set32(0, 0)
	res = append(res, ctest_sub_48D800())
	state(hs)
	// With or without the pixel spans and their buffer.
	for k := 0; k < 4; k++ {
		hs := reset()
		if k&1 != 0 {
			classes["pixels"].g.set32(0, 0)
		}
		buf.set32(0, 0)
		if k&2 != 0 {
			buf.setPtr(0, newOwned(16))
		}
		res = append(res, ctest_sub_49AEA0(), buf.u32(0))
		state(hs)
	}
	require.Equal(t, "c6f8b952301fe820a37bdcf05ca31fc23104e737", hashResults(res...))
}

func TestAllocClassesFreeAll(t *testing.T) {
	var gs []cmem
	for _, v := range []func() (unsafe.Pointer, int){
		ctestvar_nox_alloc_chat_1197364, ctestvar_nox_alloc_friendList_1203860, ctestvar_nox_alloc_healthChange_1301772,
		ctestvar_nox_alloc_pendingOwn_2386916, ctestvar_nox_alloc_respawn_1568020, ctestvar_nox_alloc_spawn_2386216,
		ctestvar_nox_alloc_monsterList_2386220,
	} {
		gs = append(gs, cvar(v()).restored(t))
	}
	var lists []cmem
	for _, v := range []func() (unsafe.Pointer, int){
		ctestvar_dword_5d4594_1203864, ctestvar_dword_5d4594_1301776, ctestvar_dword_5d4594_2386920,
		ctestvar_dword_5d4594_1568024, ctestvar_nox_xxx_respawnAllow_587000_205200, ctestvar_dword_5d4594_2386212,
		ctestvar_dword_5d4594_2386224, ctestvar_dword_5d4594_2386228,
	} {
		lists = append(lists, cvar(v()).restored(t))
	}
	chatCnt := cmemmap(0x5D4594, 1197368, 4).restored(t)
	var res []any
	for k, call := range []func(){
		ctest_sub_48E940, ctest_sub_4959B0, ctest_sub_49A630, ctest_sub_516F30, ctest_sub_4EC5B0, ctest_sub_50D7E0,
	} {
		var hs []unsafe.Pointer
		for _, g := range gs {
			h := newTestClass(t, 8, 4)
			alloc.AsClass(h).NewObject()
			alloc.AsClass(h).NewObject()
			g.set32(0, uint32(uintptr(h)))
			hs = append(hs, h)
		}
		for _, g := range lists {
			g.set32(0, 0xEE)
		}
		chatCnt.set32(0, 0xEE)
		call()
		res = append(res, k)
		for i, h := range hs {
			_, n, _ := classInfo(h)
			res = append(res, n, gs[i].u32(0) == uint32(uintptr(h)))
		}
		for _, g := range lists {
			res = append(res, g.u32(0))
		}
		res = append(res, chatCnt.u32(0))
	}
	require.Equal(t, "b166793982fd29c63d2a65973c25daf17d9e1209", hashResults(res...))
}

func TestAllocClassesAdd(t *testing.T) {
	friends := cvar(ctestvar_nox_alloc_friendList_1203860()).restored(t)
	friendList := cvar(ctestvar_dword_5d4594_1203864()).restored(t)
	pending := cvar(ctestvar_nox_alloc_pendingOwn_2386916()).restored(t)
	pendingList := cvar(ctestvar_dword_5d4594_2386920()).restored(t)
	var res []any
	for _, n := range []int{0, 1, 3} {
		var objs testMems
		friends.set32(0, 0)
		pending.set32(0, 0)
		if n > 0 {
			friends.set32(0, uint32(uintptr(newTestClass(t, 8, n))))
			pending.set32(0, uint32(uintptr(newTestClass(t, 12, n))))
		}
		friendList.set32(0, 0x1234)
		pendingList.set32(0, 0x5678)
		for k := 0; k < 4; k++ {
			p := ctest_nox_xxx_cliAddObjFriend_4959F0(int32(10 + k))
			if p != nil {
				objs = append(objs, cmemAt(p, 8))
			}
			res = append(res, p == nil, objs.ref(friendList.u32(0)))
			p = ctest_sub_516F90(int32(20+k), int32(30+k))
			if p != nil {
				objs = append(objs, cmemAt(p, 12))
			}
			res = append(res, p == nil, objs.ref(pendingList.u32(0)))
		}
		res = append(res, objs.words())
	}
	require.Equal(t, "2e534d2f8e2ec8e821f38ed5a1c8d383c38bc400", hashResults(res...))
}
