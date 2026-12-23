package legacy

/*
#include "defs.h"
extern uint32_t dword_5d4594_1599656;
extern void* nox_alloc_vote_1599652;
extern uint32_t nox_server_resetQuestMinVotes_229988;
extern uint32_t nox_server_kickQuestPlayerMinVotes_229992;
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the votes of players (to reset quests, and kick players), that send them as
// important messages, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// firstVote is the first vote (at dword_5d4594_1599656).
func firstVote() *C.nox_vote_t {
	return (*C.nox_vote_t)(intPtr(C.int(C.dword_5d4594_1599656)))
}

// voterInfo is the player info of the unit, and its bit of the votes.
func voterInfo(unit unsafe.Pointer) (unsafe.Pointer, uint32) {
	pi := unsafe.Pointer(asPlayerUpdate(AsObjectP(unit).UpdateData).Player)
	return pi, 1 << (uint32(AsPlayerP(pi).PlayerInd) & 31)
}

//export nox_xxx_netSendVote_506840
func nox_xxx_netSendVote_506840(a1 C.int) C.int {
	buf := [2]byte{0xEE, 7}
	return nox_xxx_netSendPacket_4E5030(a1, unsafe.Pointer(&buf[0]), 2, 0, 1, 1)
}

//export sub_507190
func sub_507190(a1 C.int, a2 C.char) C.int {
	buf := [3]byte{0xEE, 6, byte(a2)}
	return nox_xxx_netSendPacket_4E5030(a1, unsafe.Pointer(&buf[0]), 3, 0, 1, 1)
}

//export sub_5067B0
func sub_5067B0(a1 *C.nox_vote_t) {
	// Removes the vote (sending it to its players, for the kind 2), and frees it.
	if a1 == nil {
		return
	}
	if a1.kind == 2 {
		for i := 0; i < 32; i++ {
			if uint32(a1.players)&(1<<i) != 0 {
				nox_xxx_netSendVote_506840(C.int(i))
			}
		}
	}
	sub_506810(a1)
	alloc.AsClass(C.nox_alloc_vote_1599652).FreeObjectFirst(unsafe.Pointer(a1))
	if C.dword_5d4594_1599656 == 0 {
		sub_507190(255, 0)
	}
}

//export sub_506A20
func sub_506A20(a1, a2 C.int) *C.nox_vote_t {
	// A new vote of the kind a1, by the player unit a2.
	if a2 == 0 || AsObjectP(intPtr(a2)).ObjClass&4 == 0 {
		return nil
	}
	first := C.dword_5d4594_1599656 == 0
	v := (*C.nox_vote_t)(alloc.AsClass(C.nox_alloc_vote_1599652).NewObject())
	if v == nil {
		return nil
	}
	v.kind = C.uint32_t(a1)
	v.frame = C.uint32_t(gameFrame())
	v.team = C.uint32_t(a2 + 48)
	switch a1 {
	case 0, 1:
		v.needed = C.uint8_t(memmap.Uint8(0x587000, 229980))
	case 2, 3:
		v.needed = 6
	default:
		v.needed = C.uint8_t(memmap.Uint8(0x587000, 229984))
	}
	nox_xxx_voteAddMB_506AD0(v)
	if first {
		sub_507190(255, 1)
	}
	return v
}

// unvote removes the vote of the bit, and the vote with no more of them.
func unvote(v *C.nox_vote_t, bit uint32) {
	v.players = C.uint32_t(uint32(v.players) &^ bit)
	last := v.count == 1
	v.count--
	if last {
		sub_5067B0(v)
	}
}

//export sub_506740
func sub_506740(a1 *C.nox_object_t) C.int {
	// Removes the votes of the player unit (with the votes of none, by then).
	if a1 == nil || AsObjectP(unsafe.Pointer(a1)).ObjClass&4 == 0 {
		return C.int(uintptr(unsafe.Pointer(a1)))
	}
	_, bit := voterInfo(unsafe.Pointer(a1))
	for v := firstVote(); v != nil; {
		next := v.next
		if uint32(v.players)&bit != 0 {
			v.players = C.uint32_t(uint32(v.players) &^ bit)
			v.count--
		}
		if v.count == 0 {
			sub_5067B0(v)
		}
		v = next
	}
	return 0
}

//export sub_506DE0
func sub_506DE0(a1 C.int) {
	// Removes the vote of the player unit of the first vote of the kind 2.
	if a1 == 0 || AsObjectP(intPtr(a1)).ObjClass&4 == 0 {
		return
	}
	_, bit := voterInfo(intPtr(a1))
	v := firstVote()
	if v == nil {
		return
	}
	for v.kind != 2 {
		if v = v.next; v == nil {
			return
		}
	}
	if uint32(v.players)&bit != 0 {
		unvote(v, bit)
	}
}

// addVote adds the vote of the bit to the vote of the kind (and of the target, if any), or a new
// one; or 0 for none.
func addVote(kind, unit C.int, target uint32, bit uint32) unsafe.Pointer {
	v := firstVote()
	for v != nil && (uint32(v.kind) != uint32(kind) || target != 0 && uint32(v.target) != target) {
		v = v.next
	}
	if v == nil {
		if v = sub_506A20(kind, unit); v == nil {
			return nil
		}
		if target != 0 {
			v.target = C.uint32_t(target)
		} else {
			v.field_20 = 0
		}
	}
	if uint32(v.players)&bit == 0 {
		v.count++
		v.players = C.uint32_t(uint32(v.players) | bit)
	}
	return unsafe.Pointer(v)
}

//export sub_506B00
func sub_506B00(a1, a2 C.int) *C.uint32_t {
	// Adds the vote of the player unit a2 to the vote of the kind a1 (to reset the quest).
	res := intPtr(C.int(C.nox_server_resetQuestMinVotes_229988))
	if C.nox_server_resetQuestMinVotes_229988 == 0 || a2 == 0 {
		return (*C.uint32_t)(res)
	}
	pi, bit := voterInfo(intPtr(a2))
	if AsPlayerP(pi).Field4792 == 0 {
		return (*C.uint32_t)(pi)
	}
	return (*C.uint32_t)(addVote(a1, a2, 0, bit))
}

// namedPlayer is the first player of the name (of 1 at 2092), or nil.
func namedPlayer(name *C.wchar2_t) unsafe.Pointer {
	for p := nox_common_playerInfoGetFirst_416EA0(); p != nil; p = nox_common_playerInfoGetNext_416EE0(p) {
		if (*C.nox_playerInfo)(unsafe.Pointer(p)).active == 1 && C.nox_wcscmp((*C.wchar2_t)(unsafe.Pointer(&(*server.Player)(unsafe.Pointer(p)).NameFinal[0])), name) == 0 {
			return unsafe.Pointer(p)
		}
	}
	return nil
}

// unvotePlayer removes the vote of the player unit a1 of the kind for the player of the name a2.
func unvotePlayer(kind uint32, a1 C.int, a2 *C.wchar2_t) {
	if a1 == 0 || a2 == nil || AsObjectP(intPtr(a1)).ObjClass&4 == 0 {
		return
	}
	p := namedPlayer(a2)
	if p == nil || AsPlayerP(p).PlayerInd == 31 {
		return
	}
	target := uint32(uintptr(unsafe.Pointer(AsPlayerP(p).PlayerUnit)))
	if target == 0 {
		return
	}
	v := firstVote()
	_, bit := voterInfo(intPtr(a1))
	if v == nil {
		return
	}
	for uint32(v.kind) != kind || uint32(v.target) != target || uint32(v.players)&bit == 0 {
		if v = v.next; v == nil {
			return
		}
	}
	unvote(v, bit)
}

//export sub_506D00
func sub_506D00(a1 C.int, a2 *C.wchar2_t) {
	unvotePlayer(0, a1, a2)
}

//export sub_506E50
func sub_506E50(a1 C.int, a2 *C.wchar2_t) {
	unvotePlayer(3, a1, a2)
}

//export sub_506B80
func sub_506B80(a1, a2 C.int, a3 *C.wchar2_t) *C.uint32_t {
	// Adds the vote of the player unit a2 to the vote of the kind a1 for the player of the name a3
	// (to kick it).
	if C.nox_server_kickQuestPlayerMinVotes_229992 == 0 {
		return nil
	}
	if a3 == nil {
		return (*C.uint32_t)(intPtr(C.int(C.nox_server_kickQuestPlayerMinVotes_229992)))
	}
	if a2 == 0 {
		return nil
	}
	pi, bit := voterInfo(intPtr(a2))
	if AsPlayerP(pi).Field4792 == 0 {
		return (*C.uint32_t)(pi)
	}
	p := namedPlayer(a3)
	if p == nil {
		return nil
	}
	if AsPlayerP(p).PlayerInd == 31 {
		// (Of the comparison of the names.)
		return nil
	}
	res := AsPlayerP(p).Field4792
	if res == 0 {
		return nil
	}
	target := uint32(uintptr(unsafe.Pointer(AsPlayerP(p).PlayerUnit)))
	if target == 0 || uint32(a2) == target {
		return (*C.uint32_t)(intPtr(C.int(res)))
	}
	return (*C.uint32_t)(addVote(a1, a2, target, bit))
}
