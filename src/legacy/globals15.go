package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Functions that make, empty and free allocation classes (of friends, respawns, pending owners,
// votes, spawns, monster lists, chats, health changes and pixel spans), and add objects of them,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

// newAllocClass makes an allocation class, as nox_new_alloc_class.
func newAllocClass(name string, size uintptr, cnt int) unsafe.Pointer {
	return alloc.NewClass(name, size, cnt).UPtr()
}

func nox_xxx_allocClassListFriends_495980() int32 {
	nox_alloc_friendList_1203860 = newAllocClass("FriendListClass", sizeof_nox_friend_list_t, 128)
	return bool2Cint(nox_alloc_friendList_1203860 != nil)
}

func nox_xxx_allocItemRespawnArray_4ECA60() int32 {
	nox_alloc_respawn_1568020 = newAllocClass("Respawn", sizeof_nox_respawn_t, 384)
	return bool2Cint(nox_alloc_respawn_1568020 != nil)
}

func nox_xxx_allocPendingOwnsArray_516EE0() int32 {
	dword_5d4594_2386920 = 0
	nox_alloc_pendingOwn_2386916 = newAllocClass("PendingOwn", sizeof_nox_pending_own_t, 512)
	return bool2Cint(nox_alloc_pendingOwn_2386916 != nil)
}

func nox_xxx_allocVoteArray_5066D0() int32 {
	nox_alloc_vote_1599652 = newAllocClass("VoteClass", sizeof_nox_vote_t, 64)
	if nox_alloc_vote_1599652 == nil {
		return 0
	}
	dword_5d4594_1599656 = 0
	return 1
}

func nox_xxx_allocMonsterRelatedArrays_50D780() int32 {
	nox_alloc_spawn_2386216 = newAllocClass("SpawnClass", sizeof_nox_spawn_t, 96)
	if nox_alloc_spawn_2386216 == nil {
		return 0
	}
	dword_5d4594_2386212 = 0
	nox_alloc_monsterList_2386220 = newAllocClass("MonsterListClass", sizeof_nox_monster_list_t, 96)
	if nox_alloc_monsterList_2386220 == nil {
		return 0
	}
	dword_5d4594_2386224 = 0
	dword_5d4594_2386228 = 0
	return 1
}

func sub_4ECA90() {
	alloc.AsClass(nox_alloc_respawn_1568020).Free()
}

func sub_48D800() int32 {
	if nox_alloc_chat_1197364 != nil {
		alloc.AsClass(nox_alloc_chat_1197364).Free()
	}
	nox_alloc_chat_1197364 = nil
	*memmap.PtrUint32(0x5D4594, 1197368) = 0
	return 1
}

func sub_4959D0() int32 {
	alloc.AsClass(nox_alloc_friendList_1203860).Free()
	nox_alloc_friendList_1203860 = nil
	dword_5d4594_1203864 = 0
	return 0
}

func sub_506720() int32 {
	alloc.AsClass(nox_alloc_vote_1599652).Free()
	nox_alloc_vote_1599652 = nil
	dword_5d4594_1599656 = 0
	return 0
}

func sub_50D820() {
	alloc.AsClass(nox_alloc_spawn_2386216).Free()
	nox_alloc_spawn_2386216 = nil
	dword_5d4594_2386212 = 0
	alloc.AsClass(nox_alloc_monsterList_2386220).Free()
	nox_alloc_monsterList_2386220 = nil
	dword_5d4594_2386224 = 0
	dword_5d4594_2386228 = 0
}

func sub_516F10() int32 {
	alloc.AsClass(nox_alloc_pendingOwn_2386916).Free()
	nox_alloc_pendingOwn_2386916 = nil
	dword_5d4594_2386920 = 0
	return 0
}

func sub_49A8C0() int32 {
	alloc.AsClass(nox_alloc_healthChange_1301772).Free()
	nox_alloc_healthChange_1301772 = nil
	dword_5d4594_1301776 = 0
	dword_5d4594_1301780 = 0
	return 0
}

func sub_49AEA0() int32 {
	if nox_alloc_pixelSpan_1301844 != nil {
		alloc.AsClass(nox_alloc_pixelSpan_1301844).Free()
		nox_alloc_pixelSpan_1301844 = nil
	}
	if dword_5d4594_1301848 != 0 {
		alloc.FreePinned(intPtr(int32(dword_5d4594_1301848)))
		dword_5d4594_1301848 = 0
	}
	return 1
}

func sub_48E940() {
	alloc.AsClass(nox_alloc_chat_1197364).FreeAllObjects()
	*memmap.PtrUint32(0x5D4594, 1197368) = 0
}

func sub_4959B0() {
	alloc.AsClass(nox_alloc_friendList_1203860).FreeAllObjects()
	dword_5d4594_1203864 = 0
}

func sub_49A630() {
	alloc.AsClass(nox_alloc_healthChange_1301772).FreeAllObjects()
	dword_5d4594_1301776 = 0
}

func sub_516F30() {
	alloc.AsClass(nox_alloc_pendingOwn_2386916).FreeAllObjects()
	dword_5d4594_2386920 = 0
}

func sub_4EC5B0() {
	dword_5d4594_1568024 = 0
	alloc.AsClass(nox_alloc_respawn_1568020).FreeAllObjects()
	nox_xxx_respawnAllow_587000_205200 = 1
}

func sub_50D7E0() {
	alloc.AsClass(nox_alloc_spawn_2386216).FreeAllObjects()
	dword_5d4594_2386212 = 0
	alloc.AsClass(nox_alloc_monsterList_2386220).FreeAllObjects()
	dword_5d4594_2386224 = 0
	dword_5d4594_2386228 = 0
}

func nox_xxx_cliAddObjFriend_4959F0(a1 int32) *nox_friend_list_t {
	p := (*nox_friend_list_t)(alloc.AsClass(nox_alloc_friendList_1203860).NewObject())
	if p != nil {
		p.net_code = uint32(a1)
		p.next = (*nox_friend_list_t)(intPtr(int32(dword_5d4594_1203864)))
		dword_5d4594_1203864 = uint32(uintptr(unsafe.Pointer(p)))
	}
	return p
}

func sub_516F90(a1, a2 int32) *nox_pending_own_t {
	p := (*nox_pending_own_t)(alloc.AsClass(nox_alloc_pendingOwn_2386916).NewObject())
	if p != nil {
		p.obj_script_id = a1
		p.owner_script_id = a2
		p.next = (*nox_pending_own_t)(intPtr(int32(dword_5d4594_2386920)))
		dword_5d4594_2386920 = uint32(uintptr(unsafe.Pointer(p)))
	}
	return p
}
