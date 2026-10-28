package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions that remove chat bubbles, friends and respawns of their lists, count
// inventory slots, rank the player, and check flags. The expected values are those of the
// original C code.

// setGameFlags sets the game flags to f, and restores them at the end of the test.
func setGameFlags(t testing.TB, f noxflags.GameFlag) {
	old := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(old)
	})
	noxflags.UnsetGame(noxflags.GetGame())
	noxflags.SetGame(f)
}

func TestClassListsRemove(t *testing.T) {
	chats := cvar(ctestvar_nox_alloc_chat_1197364()).restored(t)
	chatList := cmemmap(0x5D4594, 1197368, 4).restored(t)
	friends := cvar(ctestvar_nox_alloc_friendList_1203860()).restored(t)
	friendList := cvar(ctestvar_dword_5d4594_1203864()).restored(t)
	respawns := cvar(ctestvar_nox_alloc_respawn_1568020()).restored(t)
	respawnList := cvar(ctestvar_dword_5d4594_1568024()).restored(t)
	var res []any
	for seed := uint64(0); seed < 100; seed++ {
		r := newTestRand(seed)
		n := r.IntN(5)

		h := newTestClass(t, 692, 6)
		chats.set32(0, uint32(uintptr(h)))
		objs := classObjects(h, n, 692)
		for _, m := range objs {
			m.set32(656, uint32(r.IntN(4)))
		}
		h1, _ := linkList(objs, 684, 688)
		chatList.set32(0, h1)
		a1 := int32(r.IntN(5))
		res = append(res, objs.ref(uint32(ctest_nox_xxx_netCode2ChatBubble_48D850(a1))))
		ctest_sub_48E8E0(a1)
		order := listOrder(chatList.u32(0), objs, 684)
		res = append(res, order, freeOrder(h, objs))
		for _, p := range order {
			res = append(res, objs.ref(objs[p>>16&0xFF].u32(688)))
		}

		h = newTestClass(t, 8, 6)
		friends.set32(0, uint32(uintptr(h)))
		objs = classObjects(h, n, 8)
		for _, m := range objs {
			m.set32(0, uint32(r.IntN(4)))
		}
		h1, _ = linkList(objs, 4, -1)
		friendList.set32(0, h1)
		ctest_sub_495A20(int32(r.IntN(5)))
		res = append(res, listOrder(friendList.u32(0), objs, 4), freeOrder(h, objs))

		// (The C code reads the first respawn before its check for none.)
		if n == 0 {
			continue
		}
		h = newTestClass(t, 60, 6)
		respawns.set32(0, uint32(uintptr(h)))
		objs = classObjects(h, n, 60)
		for _, m := range objs {
			m.set32(4, uint32(r.IntN(4)))
		}
		// (Some lists have no links back.)
		prev := 56
		if seed%5 == 0 {
			prev = -1
		}
		h1, _ = linkList(objs, 52, prev)
		respawnList.set32(0, h1)
		ctest_sub_4EC6A0(int32(r.IntN(5)))
		if prev < 0 {
			// (Then the one before a removed one keeps it as its next.)
			res = append(res, objs.ref(respawnList.u32(0)), objs.words(), freeOrder(h, objs))
			continue
		}
		order = listOrder(respawnList.u32(0), objs, 52)
		res = append(res, order, freeOrder(h, objs))
		for _, p := range order {
			res = append(res, objs.ref(objs[p>>16&0xFF].u32(56)))
		}
	}
	require.Equal(t, "fb56411fb802aa640215fc29e8dcf6c424d44a18", hashResults(res...))
}

func TestInventorySlotsFree(t *testing.T) {
	grid := cvar(ctestvar_nox_client_inventory_grid_1050020()).restored(t)
	var res []any
	for seed := uint64(0); seed < 200; seed++ {
		r := newTestRand(seed)
		setGameFlags(t, []noxflags.GameFlag{0, 2048, 4096, 1}[r.IntN(4)])
		for i := range grid {
			grid[i] = 0
		}
		for c := 0; c < 4*21; c++ {
			if r.IntN(3) == 0 {
				continue
			}
			d := newCmem(t, ctestDrawableSize)
			d.set32(108, uint32(r.IntN(3)))
			d.set32(112, []uint32{0, 0x10, 0x4000000, 0x4000010}[r.IntN(4)])
			grid.setPtr(148*c, d)
			grid.set8(148*c+140, uint8([]int{1, 2, 3, 8, 9, 30, 31}[r.IntN(7)]))
		}
		res = append(res, ctest_sub_467B00(int32(r.IntN(3)), int32(r.IntN(3))))
	}
	require.Equal(t, "8b9f3d3bd0a98c8e4626e492af69c90204bb5183", hashResults(res...))
}

func TestPlayerRankAndFlags(t *testing.T) {
	players := cmemmap(0x5D4594, 1084192, 80*32).restored(t)
	cnt := cmemmap(0x5D4594, 1090117, 1).restored(t)
	me := cvar(ctestvar_nox_player_netCode_85319C()).restored(t)
	flags := cvar(ctestvar_dword_5d4594_3484()).restored(t)
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		setGameFlags(t, []noxflags.GameFlag{0, 1024, 32, 1056}[r.IntN(4)])
		n := r.IntN(6)
		cnt.set8(0, uint8(n))
		for i := range players {
			players[i] = 0xEE
		}
		for i := 0; i < 32; i++ {
			players.set32(80*i, uint32(100+r.IntN(8)))
			players.set32(80*i+4, []uint32{0, 1, 5, 9, 0x80000000, 0xFFFFFFFF}[r.IntN(6)])
		}
		me.set32(0, uint32(100+r.IntN(8)))
		res = append(res, ctest_sub_46FEE0())

		flags.set32(0, r.Uint32()&0x2F00)
		a1 := []int32{0x2000, 0x100, 0x400, 0x2100, 0}[r.IntN(5)]
		res = append(res, ctest_sub_409F40(a1))
	}
	require.Equal(t, "e2fc876b92948f75e5d89c216ba21d820efe0c6d", hashResults(res...))
}
