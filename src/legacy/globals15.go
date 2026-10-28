package legacy

/*
#include "defs.h"
#include <stdlib.h>
extern void* nox_alloc_respawn_1568020;
extern uint32_t dword_5d4594_1568024;
extern uint32_t nox_xxx_respawnAllow_587000_205200;
extern void* nox_alloc_pendingOwn_2386916;
extern uint32_t dword_5d4594_2386920;
extern void* nox_alloc_spawn_2386216;
extern uint32_t dword_5d4594_2386212;
extern void* nox_alloc_monsterList_2386220;
extern uint32_t dword_5d4594_2386224;
extern uint32_t dword_5d4594_2386228;
extern void* nox_alloc_chat_1197364;
extern void* nox_alloc_friendList_1203860;
extern uint32_t dword_5d4594_1203864;
extern void* nox_alloc_vote_1599652;
extern uint32_t dword_5d4594_1599656;
extern void* nox_alloc_healthChange_1301772;
extern uint32_t dword_5d4594_1301776;
extern uint32_t dword_5d4594_1301780;
extern void* nox_alloc_pixelSpan_1301844;
extern uint32_t dword_5d4594_1301848;
*/
import "C"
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

//export nox_xxx_allocClassListFriends_495980
func nox_xxx_allocClassListFriends_495980() C.int {
	C.nox_alloc_friendList_1203860 = newAllocClass("FriendListClass", C.sizeof_nox_friend_list_t, 128)
	return C.int(bool2int(C.nox_alloc_friendList_1203860 != nil))
}

//export nox_xxx_allocItemRespawnArray_4ECA60
func nox_xxx_allocItemRespawnArray_4ECA60() C.int {
	C.nox_alloc_respawn_1568020 = newAllocClass("Respawn", C.sizeof_nox_respawn_t, 384)
	return C.int(bool2int(C.nox_alloc_respawn_1568020 != nil))
}

//export nox_xxx_allocPendingOwnsArray_516EE0
func nox_xxx_allocPendingOwnsArray_516EE0() C.int {
	C.dword_5d4594_2386920 = 0
	C.nox_alloc_pendingOwn_2386916 = newAllocClass("PendingOwn", C.sizeof_nox_pending_own_t, 512)
	return C.int(bool2int(C.nox_alloc_pendingOwn_2386916 != nil))
}

//export nox_xxx_allocVoteArray_5066D0
func nox_xxx_allocVoteArray_5066D0() C.int {
	C.nox_alloc_vote_1599652 = newAllocClass("VoteClass", C.sizeof_nox_vote_t, 64)
	if C.nox_alloc_vote_1599652 == nil {
		return 0
	}
	C.dword_5d4594_1599656 = 0
	return 1
}

//export nox_xxx_allocMonsterRelatedArrays_50D780
func nox_xxx_allocMonsterRelatedArrays_50D780() C.int {
	C.nox_alloc_spawn_2386216 = newAllocClass("SpawnClass", C.sizeof_nox_spawn_t, 96)
	if C.nox_alloc_spawn_2386216 == nil {
		return 0
	}
	C.dword_5d4594_2386212 = 0
	C.nox_alloc_monsterList_2386220 = newAllocClass("MonsterListClass", C.sizeof_nox_monster_list_t, 96)
	if C.nox_alloc_monsterList_2386220 == nil {
		return 0
	}
	C.dword_5d4594_2386224 = 0
	C.dword_5d4594_2386228 = 0
	return 1
}

//export sub_4ECA90
func sub_4ECA90() {
	alloc.AsClass(C.nox_alloc_respawn_1568020).Free()
}

//export sub_48D800
func sub_48D800() C.int {
	if C.nox_alloc_chat_1197364 != nil {
		alloc.AsClass(C.nox_alloc_chat_1197364).Free()
	}
	C.nox_alloc_chat_1197364 = nil
	*memmap.PtrUint32(0x5D4594, 1197368) = 0
	return 1
}

//export sub_4959D0
func sub_4959D0() C.int {
	alloc.AsClass(C.nox_alloc_friendList_1203860).Free()
	C.nox_alloc_friendList_1203860 = nil
	C.dword_5d4594_1203864 = 0
	return 0
}

//export sub_506720
func sub_506720() C.int {
	alloc.AsClass(C.nox_alloc_vote_1599652).Free()
	C.nox_alloc_vote_1599652 = nil
	C.dword_5d4594_1599656 = 0
	return 0
}

//export sub_50D820
func sub_50D820() {
	alloc.AsClass(C.nox_alloc_spawn_2386216).Free()
	C.nox_alloc_spawn_2386216 = nil
	C.dword_5d4594_2386212 = 0
	alloc.AsClass(C.nox_alloc_monsterList_2386220).Free()
	C.nox_alloc_monsterList_2386220 = nil
	C.dword_5d4594_2386224 = 0
	C.dword_5d4594_2386228 = 0
}

//export sub_516F10
func sub_516F10() C.int {
	alloc.AsClass(C.nox_alloc_pendingOwn_2386916).Free()
	C.nox_alloc_pendingOwn_2386916 = nil
	C.dword_5d4594_2386920 = 0
	return 0
}

//export sub_49A8C0
func sub_49A8C0() C.int {
	alloc.AsClass(C.nox_alloc_healthChange_1301772).Free()
	C.nox_alloc_healthChange_1301772 = nil
	C.dword_5d4594_1301776 = 0
	C.dword_5d4594_1301780 = 0
	return 0
}

//export sub_49AEA0
func sub_49AEA0() C.int {
	if C.nox_alloc_pixelSpan_1301844 != nil {
		alloc.AsClass(C.nox_alloc_pixelSpan_1301844).Free()
		C.nox_alloc_pixelSpan_1301844 = nil
	}
	if C.dword_5d4594_1301848 != 0 {
		C.free(intPtr(C.int(C.dword_5d4594_1301848)))
		C.dword_5d4594_1301848 = 0
	}
	return 1
}

//export sub_48E940
func sub_48E940() {
	alloc.AsClass(C.nox_alloc_chat_1197364).FreeAllObjects()
	*memmap.PtrUint32(0x5D4594, 1197368) = 0
}

//export sub_4959B0
func sub_4959B0() {
	alloc.AsClass(C.nox_alloc_friendList_1203860).FreeAllObjects()
	C.dword_5d4594_1203864 = 0
}

//export sub_49A630
func sub_49A630() {
	alloc.AsClass(C.nox_alloc_healthChange_1301772).FreeAllObjects()
	C.dword_5d4594_1301776 = 0
}

//export sub_516F30
func sub_516F30() {
	alloc.AsClass(C.nox_alloc_pendingOwn_2386916).FreeAllObjects()
	C.dword_5d4594_2386920 = 0
}

//export sub_4EC5B0
func sub_4EC5B0() {
	C.dword_5d4594_1568024 = 0
	alloc.AsClass(C.nox_alloc_respawn_1568020).FreeAllObjects()
	C.nox_xxx_respawnAllow_587000_205200 = 1
}

//export sub_50D7E0
func sub_50D7E0() {
	alloc.AsClass(C.nox_alloc_spawn_2386216).FreeAllObjects()
	C.dword_5d4594_2386212 = 0
	alloc.AsClass(C.nox_alloc_monsterList_2386220).FreeAllObjects()
	C.dword_5d4594_2386224 = 0
	C.dword_5d4594_2386228 = 0
}

//export nox_xxx_cliAddObjFriend_4959F0
func nox_xxx_cliAddObjFriend_4959F0(a1 C.int) *C.nox_friend_list_t {
	p := (*C.nox_friend_list_t)(alloc.AsClass(C.nox_alloc_friendList_1203860).NewObject())
	if p != nil {
		p.net_code = C.uint32_t(a1)
		p.next = (*C.nox_friend_list_t)(intPtr(C.int(C.dword_5d4594_1203864)))
		C.dword_5d4594_1203864 = C.uint32_t(uintptr(unsafe.Pointer(p)))
	}
	return p
}

//export sub_516F90
func sub_516F90(a1, a2 C.int) *C.nox_pending_own_t {
	p := (*C.nox_pending_own_t)(alloc.AsClass(C.nox_alloc_pendingOwn_2386916).NewObject())
	if p != nil {
		p.obj_script_id = a1
		p.owner_script_id = a2
		p.next = (*C.nox_pending_own_t)(intPtr(C.int(C.dword_5d4594_2386920)))
		C.dword_5d4594_2386920 = C.uint32_t(uintptr(unsafe.Pointer(p)))
	}
	return p
}
