package legacy

/*
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME3_2.h"
#include "GAME4.h"
#include "GAME5_2.h"
#include "client__gui__guijourn.h"
#include "common__crypt.h"

extern uint32_t dword_5d4594_739392;
extern uint32_t dword_5d4594_600116;
extern uint32_t dword_5d4594_608316;
*/
import "C"
import (
	"github.com/opennox/opennox/v1/server"
	"math"
	"math/bits"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export set_bitmask_flags_from_plus_separated_names_423930
func set_bitmask_flags_from_plus_separated_names_423930(input *C.char, bitmask *C.uint32_t, allowed_names **C.char) {
	s := alloc.GoString((*byte)(unsafe.Pointer(input)))
	if strings.HasPrefix(s, "NULL") {
		return
	}
	for _, tok := range strings.FieldsFunc(s, func(r rune) bool { return r == '+' }) {
		cs, freeCS := alloc.CString(tok)
		C.set_one_bitmask_flag_by_name_4239C0((*C.char)(unsafe.Pointer(cs)), bitmask, allowed_names)
		freeCS()
	}
}

//export sub_425790
func sub_425790(a1 *C.int, a2 *C.uint32_t) C.int {
	var v2 C.int
	v3 := (*rankedListItem)(unsafe.Pointer(a2)).Rank
	v4 := C.nox_common_list_getNext_425940((*C.nox_list_item_t)(unsafe.Pointer(a1)))
	if v4 == nil {
		nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(a1)), (*C.nox_list_item_t)(unsafe.Pointer(a2)))
		return v2
	}
	for v3 > (*rankedListItem)(unsafe.Pointer(v4)).Rank {
		v2++
		v4 = C.nox_common_list_getNext_425940(v4)
		if v4 == nil {
			nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(a1)), (*C.nox_list_item_t)(unsafe.Pointer(a2)))
			return v2
		}
	}
	nox_common_list_append_4258E0(v4, (*C.nox_list_item_t)(unsafe.Pointer(a2)))
	return v2
}

//export sub_4257F0
func sub_4257F0(a1 *C.int, a2 *C.uint32_t) {
	v2 := (*rankedListItem)(unsafe.Pointer(a2)).Rank
	v3 := C.nox_common_list_getNext_425940((*C.nox_list_item_t)(unsafe.Pointer(a1)))
	if v3 == nil {
		nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(a1)), (*C.nox_list_item_t)(unsafe.Pointer(a2)))
		return
	}
	for (*rankedListItem)(unsafe.Pointer(v3)).Rank > v2 {
		v3 = C.nox_common_list_getNext_425940(v3)
		if v3 == nil {
			nox_common_list_append_4258E0((*C.nox_list_item_t)(unsafe.Pointer(a1)), (*C.nox_list_item_t)(unsafe.Pointer(a2)))
			return
		}
	}
	nox_common_list_append_4258E0(v3, (*C.nox_list_item_t)(unsafe.Pointer(a2)))
}

//export nox_common_list_append_4258E0
func nox_common_list_append_4258E0(list *C.nox_list_item_t, cur *C.nox_list_item_t) {
	if list == nil || cur == nil {
		C.abort()
	}
	it := list.field_1
	cur.field_0 = list
	cur.field_1 = it
	list.field_1 = cur
	if it != nil {
		it.field_0 = cur
	}
}

//export sub_425AD0
func sub_425AD0(a1 C.int, a2 *C.wchar2_t) *C.nox_player_team_t {
	if C.sub_425AA0(a1) != 0 {
		return nil
	}
	v2 := nativeAlloc[C.nox_player_team_t]()
	v2.id = a1
	C.nox_wcscpy(&v2.name[0], a2)
	v2.team = 0
	C.sub_425770(unsafe.Pointer(v2))
	C.nox_common_list_clear_425760(&v2.members)
	nox_common_list_append_4258E0((*C.nox_list_item_t)(memmap.PtrOff(0x5D4594, 599460)), &v2.list)
	return v2
}

//export sub_425B30
func sub_425B30(a1 *C.nox_player_team_t, a2 C.int) {
	v2 := nativeAlloc[C.nox_player_team_member_t]()
	v2.player_ind = a2
	C.sub_425770(unsafe.Pointer(v2))
	nox_common_list_append_4258E0(&a1.members, &v2.list)
}

//export sub_425CA0
func sub_425CA0(a1 C.int, a2 C.int) *C.char {
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		return nil
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return (*C.char)(unsafe.Pointer(uintptr(1)))
	}
	if a1 == 0 {
		return nil
	}
	p1, p2 := AsPlayerP(intPtr(a1)), AsPlayerP(intPtr(a2))
	rows := matchPlayers()
	if p1.Field4648 == -1 {
		row := newMatchPlayer(p1)
		if row == nil {
			return nil
		}
		row.setName(p1)
		row.IP = matchIP(p1, p2.Index() == 31)
	}
	if uint32(p1.Field4648) >= uint32(len(rows)) {
		return nil
	}
	first := &rows[p1.Field4648]
	other := byte(255)
	if p2 != nil {
		if p2.Field4648 == -1 {
			row := newMatchPlayer(p2)
			if row == nil {
				return nil
			}
			// The original report stores the second name and the host's address
			// in the first row, even when the players have different indices.
			first.setName(p2)
			if p2.Index() == 31 {
				first.IP = matchIP(p2, true)
			} else {
				row.IP = matchIP(p2, false)
			}
		}
		other = byte(p2.Field4648)
	}
	pairs := matchPairs()
	if i := uint32(C.dword_5d4594_739392); i < uint32(len(pairs)) {
		pairs[i] = [2]byte{byte(p1.Field4648), other}
		C.dword_5d4594_739392++
	}
	if uint32(C.dword_5d4594_608316) >= 255 || uint32(C.dword_5d4594_739392) >= uint32(len(pairs)) {
		return nox_xxx_net_4263C0()
	}
	return (*C.char)(unsafe.Pointer(uintptr(C.dword_5d4594_608316)))
}

func matchPlayers() *[256]matchPlayer { return memmap.PtrT[[256]matchPlayer](0x5D4594, 600124) }
func matchPairs() *[65536][2]byte     { return memmap.PtrT[[65536][2]byte](0x5D4594, 608320) }
func matchIP(pl *server.Player, host bool) uint32 {
	slot := pl.Index() + 1
	if host {
		slot = 0
	}
	return bits.ReverseBytes32(uint32(C.nox_xxx_net_getIP_554200(C.int(slot))))
}
func newMatchPlayer(p *server.Player) *matchPlayer {
	i := uint32(C.dword_5d4594_608316)
	if i >= uint32(len(matchPlayers())) {
		return nil
	}
	C.dword_5d4594_608316++
	p.Field4648 = int32(i)
	row := &matchPlayers()[i]
	row.Team = p.Field2068
	row.Class = byte(p.PlayerClass())
	return row
}

//export sub_425F10
func sub_425F10(pl *C.nox_playerInfo) {
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) || bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return
	}
	p := AsPlayerP(unsafe.Pointer(pl))
	if p == nil || p.Field4648 != -1 {
		return
	}
	row := newMatchPlayer(p)
	if row == nil {
		return
	}
	row.setName(p)
	host := p.Index() == 31
	row.IP = matchIP(p, host)
	row.Active = 1
	if host && bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) || p.Field3680&1 != 0 && p.Field3680&0x20 == 0 {
		row.Active = 0
	}
	row.Timestamp = uint32(C.time(nil))
	row.Joined = 1
}

//export nox_xxx_net_4263C0
func nox_xxx_net_4263C0() *C.char {
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		return nil
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return (*C.char)(unsafe.Pointer(uintptr(1)))
	}
	C.sub_4282F0(C.int(uintptr(memmap.PtrOff(0x5D4594, 599476))), C.int(uintptr(memmap.PtrOff(0x5D4594, 600124))), C.size_t(C.dword_5d4594_608316))
	C.sub_428540(C.int(uintptr(memmap.PtrOff(0x5D4594, 599476))), (*C.char)(memmap.PtrOff(0x5D4594, 608320)), C.int(C.dword_5d4594_739392))
	*memmap.PtrUint32(0x5D4594, 599504) = uint32(C.time(nil)) - uint32(C.dword_5d4594_600116)
	C.sub_428810(C.int(uintptr(memmap.PtrOff(0x5D4594, 599476))), 1)
	clear(matchPlayers()[:])
	clear(matchPairs()[:])
	C.dword_5d4594_608316 = 0
	C.dword_5d4594_739392 = 0
	for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
		AsPlayerP(unsafe.Pointer(i)).Field4648 = -1
	}
	v2 := C.nox_common_playerInfoFromNum_417090(31)
	if v2 != nil {
		sub_425F10(v2)
	}
	for pl := C.nox_common_playerInfoGetFirst_416EA0(); pl != nil; pl = C.nox_common_playerInfoGetNext_416EE0(pl) {
		if AsPlayerP(unsafe.Pointer(pl)).Index() != 31 {
			sub_425F10(pl)
		}
	}
	return nil
}

//export sub_4264D0
func sub_4264D0() C.int {
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) || bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			*memmap.PtrUint32(0x5D4594, 739416) = uint32(C.time(nil)) - uint32(C.dword_5d4594_600116)
		}
	} else {
		for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
			C.sub_425E90(unsafe.Pointer(i), 1)
		}
		*memmap.PtrUint32(0x5D4594, 599504) = uint32(C.time(nil)) - uint32(C.dword_5d4594_600116)
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return C.sub_428810(C.int(uintptr(memmap.PtrOff(0x5D4594, 599476))), 2)
	}
	C.sub_4285C0((*C.int16_t)(memmap.PtrOff(0x5D4594, 739396)))
	return C.sub_428890((*C.int16_t)(memmap.PtrOff(0x5D4594, 739396)))
}

//export nox_xxx_comJournalEntryAdd_427500
func nox_xxx_comJournalEntryAdd_427500(a1p *C.nox_object_t, a2 *C.char, a3 C.short) {
	v3 := (*server.PlayerUpdateData)(asObjectS(a1p).UpdateData).Player
	v4 := C.nox_xxx_journalEntryAdd_427490((*C.nox_playerInfo)(unsafe.Pointer(v3)), a2, a3)
	if v4 != nil {
		if v3.Index() == 31 {
			C.nox_xxx_cliBuildJournalString_469BC0()
		} else {
			C.nox_xxx_netSendJournalAdd_4D9440(C.int(v3.Index()), v4)
		}
	}
}

//export nox_xxx_comJournalEntryRemove_427630
func nox_xxx_comJournalEntryRemove_427630(a1 C.int, a2 *C.char) {
	v2 := (*server.PlayerUpdateData)(AsObjectP(intPtr(a1)).UpdateData).Player
	if C.nox_xxx_journalEntryRemove_427590((*C.nox_playerInfo)(unsafe.Pointer(v2)), a2) != 0 {
		if v2.Index() == 31 {
			C.nox_xxx_cliBuildJournalString_469BC0()
		} else {
			C.nox_xxx_netSendJournalRemove_4D94A0(C.int(v2.Index()), a2)
		}
	}
}

//export nox_xxx_comRemoveEntryAll_427680
func nox_xxx_comRemoveEntryAll_427680(a1 *C.char) C.int {
	for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		nox_xxx_comJournalEntryRemove_427630(C.int(uintptr(unsafe.Pointer(i))), a1)
	}
	return 0
}

//export sub_427DF0
func sub_427DF0(a1 C.int, a2 *C.int, a3 C.float) C.int {
	seg := (*C.int4)(unsafe.Pointer(a2))
	pt := (*C.int2)(unsafe.Pointer(uintptr(uint32(a1))))
	v16 := float32(int32(seg.field_0))
	v17 := float32(int32(seg.field_4))
	v8 := float32(float64(int32(seg.field_8)) - float64(v16))
	v3 := float64(int32(seg.field_C)) - float64(v17)
	v11 := float32(v3)
	v7 := float32(math.Sqrt(v3*float64(v11) + float64(v8)*float64(v8)))
	v14 := v8 / v7
	v4 := float64(v11) / float64(v7)
	v15 := float32(v4)
	v9 := float32(float64(int32(pt.field_0)) - float64(v16))
	v12 := float32(float64(int32(pt.field_4)) - float64(v17))
	if float32(math.Abs(float64(v9)*(-v4)+float64(v12)*float64(v14))) > float32(a3) {
		return 0
	}
	v6 := float64(v12)*float64(v15) + float64(v9)*float64(v14)
	v18 := float32(v6)
	if v6 > float64(v7) {
		return 0
	}
	if v18 < 0.0 {
		return 0
	}
	v10 := v18*v14 + v16
	v13 := v18*v15 + v17
	pt.field_0 = C.int(int32(v10))
	pt.field_4 = C.int(int32(v13))
	return 1
}
