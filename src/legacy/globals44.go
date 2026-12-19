package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the players (their rates, status, lessons, observers, and journals) that report
// them to players, as important messages, ported to Go. They keep their C names and signatures, for
// the C code that calls them.

//export nox_xxx_rateUpdate_40A6D0
func nox_xxx_rateUpdate_40A6D0(a1 C.int) C.int {
	// Sets the rate (at 4728) to a1, and notifies the change of it (159) for the flag 0x20000. Its
	// result is the old rate, or of the flag or the notify.
	old := memmap.Uint32(0x587000, 4728)
	res := C.int(old)
	if uint32(a1) != old {
		res = C.int(bool2int(bool(nox_common_gameFlags_check_40A5C0(0x20000))))
		if res == 1 {
			res = nox_xxx_netNotifyRate_4D7F10(159)
		}
	}
	*memmap.PtrUint32(0x587000, 4728) = uint32(a1)
	return res
}

//export nox_xxx_playerForceSendLessons_416E50
func nox_xxx_playerForceSendLessons_416E50(a1 C.int) *C.char {
	// Resets the lessons (at 2136 and 2140) of all the players, and reports them (of their units at
	// 2056) for a1. Its result is of the end of the list.
	for it := nox_common_playerInfoGetFirst_416EA0(); it != nil; it = nox_common_playerInfoGetNext_416EE0(it) {
		p := unsafe.Pointer(it)
		AsPlayerP(p).Lessons = int32(0)
		AsPlayerP(p).Field2140 = 0
		if a1 != 0 {
			if u := unsafe.Pointer(AsPlayerP(p).PlayerUnit); u != nil {
				nox_xxx_netReportLesson_4D8EF0((*nox_object_t)(u))
			}
		}
	}
	return nil
}

//export nox_xxx_netNeedTimestampStatus_4174F0
func nox_xxx_netNeedTimestampStatus_4174F0(a1p *nox_playerInfo, a2 C.int) C.int {
	// Sets the flags a2 of the status (at 3680) of the player a1, and reports it for the flag 1 of
	// the game, of the flags 0x423. Its result is of the flag or the report.
	p := unsafe.Pointer(a1p)
	AsPlayerP(p).Field3680 = AsPlayerP(p).Field3680 | uint32(a2)
	res := C.int(bool2int(bool(nox_common_gameFlags_check_40A5C0(1))))
	if res != 0 && a2&0x423 != 0 {
		res = nox_xxx_netReportPlayerStatus_417630(a1p)
	}
	return res
}

//export nox_xxx_sendAllClientStatus_4175C0
func nox_xxx_sendAllClientStatus_4175C0(a1 C.int) *C.char {
	// Sends the status (of the flags 0x423 at 3680, and the net code at 2060) of all the players to
	// the player a1 (of its index at 2064). Its result is of the end of the list.
	for it := nox_common_playerInfoGetFirst_416EA0(); it != nil; it = nox_common_playerInfoGetNext_416EE0(it) {
		p := unsafe.Pointer(it)
		var buf [7]byte
		buf[0] = 106
		binary.LittleEndian.PutUint16(buf[1:], uint16(AsPlayerP(p).NetCodeVal))
		binary.LittleEndian.PutUint32(buf[3:], AsPlayerP(p).Field3680&0x423)
		nox_xxx_netSendPacket_4E5030(C.int(AsPlayerP(intPtr(a1)).PlayerInd), unsafe.Pointer(&buf[0]), 7, 0, 0, 1)
	}
	return nil
}

//export nox_xxx_countObserverPlayers_425BF0
func nox_xxx_countObserverPlayers_425BF0() C.int {
	// The count of the players of the status 1, but of 0x20 and the index 31 (at 2064), for the
	// flag 0x8000 of the game.
	n := C.int(0)
	if !nox_common_gameFlags_check_40A5C0(0x8000) {
		return 0
	}
	for it := nox_common_playerInfoGetFirst_416EA0(); it != nil; it = nox_common_playerInfoGetNext_416EE0(it) {
		p := unsafe.Pointer(it)
		if v := AsPlayerP(p).Field3680; v&1 != 0 && v&0x20 == 0 && AsPlayerP(p).PlayerInd != 31 {
			n++
		}
	}
	return n
}

//export nox_xxx_comJournalEntryUpdate_427720
func nox_xxx_comJournalEntryUpdate_427720(a1 C.int, a2 *C.char, a3 C.short) C.int {
	// Updates the entry a2 (of the flags a3) of the journal of the player of the unit a1 (at 276 of
	// its data), and sends it to the player (of its index at 2064, but 31). Its result is of the
	// update or the send.
	pi := unsafe.Pointer(asPlayerUpdate(AsObjectP(intPtr(a1)).UpdateData).Player)
	res := nox_xxx_journalUpdateEntry_4276B0((*C.nox_playerInfo)(pi), a2, a3)
	if res != 0 && AsPlayerP(pi).PlayerInd != 31 {
		res = nox_xxx_netSendJournalUpdate_4D9500(C.int(AsPlayerP(pi).PlayerInd), res)
	}
	return res
}

//export nox_xxx_comUpdateEntryAll_427770
func nox_xxx_comUpdateEntryAll_427770(a1 *C.char, a2 C.short) C.int {
	// Updates the entry a1 (of the flags a2) of the journals of all the units of players. Its result
	// is of the end of the list.
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		nox_xxx_comJournalEntryUpdate_427720(C.int(uintptr(unsafe.Pointer(u))), a1, a2)
	}
	return 0
}
