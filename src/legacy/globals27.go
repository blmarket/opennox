package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the votes of players (to reset quests, and kick players), that send them as
// important messages, ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// firstVote is the first vote (at dword_5d4594_1599656).
func firstVote() *nox_vote_t {
	return (*nox_vote_t)(intPtr(int32(dword_5d4594_1599656)))
}

// voterInfo is the player info of the unit, and its bit of the votes.
func voterInfo(unit *server.Object) (unsafe.Pointer, uint32) {
	pi := unsafe.Pointer(asPlayerUpdate(unit.UpdateData).Player)
	return pi, 1 << (uint32(AsPlayerP(pi).PlayerInd) & 31)
}

func nox_xxx_netSendVote_506840(a1 int32) int32 {
	buf := [2]byte{0xEE, 7}
	return nox_xxx_netSendPacket_4E5030(a1, unsafe.Pointer(&buf[0]), 2, 0, 1, 1)
}

func sub_507190(a1 int32, a2 int8) int32 {
	buf := [3]byte{0xEE, 6, byte(a2)}
	return nox_xxx_netSendPacket_4E5030(a1, unsafe.Pointer(&buf[0]), 3, 0, 1, 1)
}

func sub_5067B0(a1 *nox_vote_t) {
	// Removes the vote (sending it to its players, for the kind 2), and frees it.
	if a1 == nil {
		return
	}
	if a1.kind == 2 {
		for i := 0; i < 32; i++ {
			if uint32(a1.players)&(1<<i) != 0 {
				nox_xxx_netSendVote_506840(int32(i))
			}
		}
	}
	sub_506810(a1)
	alloc.AsClass(nox_alloc_vote_1599652).FreeObjectFirst(unsafe.Pointer(a1))
	if dword_5d4594_1599656 == 0 {
		sub_507190(255, 0)
	}
}

func sub_506A20(a1, a2 int32) *nox_vote_t {
	// A new vote of the kind a1, by the player unit a2.
	if a2 == 0 || AsObjectP(intPtr(a2)).ObjClass&4 == 0 {
		return nil
	}
	first := dword_5d4594_1599656 == 0
	v := (*nox_vote_t)(alloc.AsClass(nox_alloc_vote_1599652).NewObject())
	if v == nil {
		return nil
	}
	v.kind = uint32(a1)
	v.frame = uint32(gameFrame())
	v.team = uint32(a2 + 48)
	switch a1 {
	case 0, 1:
		v.needed = uint8(memmap.Uint8(0x587000, 229980))
	case 2, 3:
		v.needed = 6
	default:
		v.needed = uint8(memmap.Uint8(0x587000, 229984))
	}
	nox_xxx_voteAddMB_506AD0(v)
	if first {
		sub_507190(255, 1)
	}
	return v
}

// unvote removes the vote of the bit, and the vote with no more of them.
func unvote(v *nox_vote_t, bit uint32) {
	v.players = uint32(uint32(v.players) &^ bit)
	last := v.count == 1
	v.count--
	if last {
		sub_5067B0(v)
	}
}

func sub_506740(a1 *nox_object_t) int32 {
	// Removes the votes of the player unit (with the votes of none, by then).
	if a1 == nil || AsObjectP(unsafe.Pointer(a1)).ObjClass&4 == 0 {
		return int32(uintptr(unsafe.Pointer(a1)))
	}
	_, bit := voterInfo((*server.Object)(unsafe.Pointer(a1)))
	for v := firstVote(); v != nil; {
		next := v.next
		if uint32(v.players)&bit != 0 {
			v.players = uint32(uint32(v.players) &^ bit)
			v.count--
		}
		if v.count == 0 {
			sub_5067B0(v)
		}
		v = next
	}
	return 0
}

func sub_506DE0(a1 int32) {
	// Removes the vote of the player unit of the first vote of the kind 2.
	if a1 == 0 || AsObjectP(intPtr(a1)).ObjClass&4 == 0 {
		return
	}
	_, bit := voterInfo((*server.Object)(intPtr(a1)))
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
func addVote(kind, unit int32, target uint32, bit uint32) unsafe.Pointer {
	v := firstVote()
	for v != nil && (uint32(v.kind) != uint32(kind) || target != 0 && uint32(v.target) != target) {
		v = v.next
	}
	if v == nil {
		if v = sub_506A20(kind, unit); v == nil {
			return nil
		}
		if target != 0 {
			v.target = uint32(target)
		} else {
			v.field_20 = 0
		}
	}
	if uint32(v.players)&bit == 0 {
		v.count++
		v.players = uint32(uint32(v.players) | bit)
	}
	return unsafe.Pointer(v)
}

func sub_506B00(a1, a2 int32) *uint32 {
	// Adds the vote of the player unit a2 to the vote of the kind a1 (to reset the quest).
	res := intPtr(int32(nox_server_resetQuestMinVotes_229988))
	if nox_server_resetQuestMinVotes_229988 == 0 || a2 == 0 {
		return (*uint32)(res)
	}
	pi, bit := voterInfo((*server.Object)(intPtr(a2)))
	if AsPlayerP(pi).Field4792 == 0 {
		return (*uint32)(pi)
	}
	return (*uint32)(addVote(a1, a2, 0, bit))
}

// namedPlayer is the first player of the name (of 1 at 2092), or nil.
func namedPlayer(name *uint16) unsafe.Pointer {
	for p := nox_common_playerInfoGetFirst_416EA0(); p != nil; p = nox_common_playerInfoGetNext_416EE0(p) {
		if (*nox_playerInfo)(unsafe.Pointer(p)).active == 1 && nox_wcscmp((*uint16)(unsafe.Pointer(&(*server.Player)(unsafe.Pointer(p)).NameFinal[0])), name) == 0 {
			return unsafe.Pointer(p)
		}
	}
	return nil
}

// unvotePlayer removes the vote of the player unit a1 of the kind for the player of the name a2.
func unvotePlayer(kind uint32, a1 int32, a2 *uint16) {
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
	_, bit := voterInfo((*server.Object)(intPtr(a1)))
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

func sub_506D00(a1 int32, a2 *uint16) {
	unvotePlayer(0, a1, a2)
}

func sub_506E50(a1 int32, a2 *uint16) {
	unvotePlayer(3, a1, a2)
}

func sub_506B80(a1, a2 int32, a3 *uint16) *uint32 {
	// Adds the vote of the player unit a2 to the vote of the kind a1 for the player of the name a3
	// (to kick it).
	if nox_server_kickQuestPlayerMinVotes_229992 == 0 {
		return nil
	}
	if a3 == nil {
		return (*uint32)(intPtr(int32(nox_server_kickQuestPlayerMinVotes_229992)))
	}
	if a2 == 0 {
		return nil
	}
	pi, bit := voterInfo((*server.Object)(intPtr(a2)))
	if AsPlayerP(pi).Field4792 == 0 {
		return (*uint32)(pi)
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
		return (*uint32)(intPtr(int32(res)))
	}
	return (*uint32)(addVote(a1, a2, target, bit))
}
