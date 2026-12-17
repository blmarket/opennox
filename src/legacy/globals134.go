package legacy

/*
#include <stdint.h>
#include "client__gui__window.h"
extern uint32_t dword_8531A0_2576;
extern void* nox_xxx_aClosewoodengat_587000_133480;
extern uint32_t dword_5d4594_1046864;
extern nox_window* nox_win_unk1;
extern uint32_t dword_5d4594_1062480;
extern uint32_t dword_5d4594_1062484;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"
)

// Functions of the messages of the teams of the client, the slots of the spells, the shows and hides
// of the window of the spells, the inits of the sounds, the texts of windows, the kinds of the types
// of things, the cures of poisons and the weapons of the inventory, ported to Go. They keep their C
// names and signatures, for the C code that calls them.

// sendTeam sends the team op (0xC4) of the team (at 57) of a1 and a3, unless of a1 or a2 of none,
// or of the team (at 4) of a2 the same. Its result is of the low byte of a1, the team, or the send.
func sendTeam(a1, a2 C.int, a3 C.short, op byte) C.char {
	if a1 == 0 || a2 == 0 {
		return C.char(a1)
	}
	team := C.char(ldU8(intPtr(a1), 57))
	// (As the C code: of the team as signed, and the one of a2 as unsigned.)
	if C.int(ldU8(intPtr(a2), 4)) == C.int(team) {
		return team
	}
	// (The bytes 8 and 9 are uninitialized in the C code.)
	var b [10]byte
	b[0], b[1] = 0xC4, op
	binary.LittleEndian.PutUint32(b[2:], uint32(ldU8(intPtr(a1), 57)))
	binary.LittleEndian.PutUint16(b[6:], uint16(a3))
	return C.char(nox_xxx_netClientSend2_4E53C0(31, unsafe.Pointer(&b[0]), 10, 0, 1))
}

//export sub_419900
func sub_419900(a1, a2 C.int, a3 C.short) C.char {
	return sendTeam(a1, a2, a3, 10)
}

//export sub_419960
func sub_419960(a1, a2 C.int, a3 C.short) C.char {
	return sendTeam(a1, a2, a3, 11)
}

//export nox_client_invokeSpellSlot_45DA50
func nox_client_invokeSpellSlot_45DA50(a1 C.int) {
	// Sends the spell (or the ability, by the byte at 2251 of the player of the client) of the slot
	// a1 (of 8 bytes, at 204 of the spell bar), unless of no player or of its animation.
	pi := C.dword_8531A0_2576
	if pi == 0 || nox_xxx_playerAnimCheck_4372B0() != 0 {
		return
	}
	slot := unsafe.Pointer(&(*[1 << 16][2]uint32)(ldPtr(C.nox_xxx_aClosewoodengat_587000_133480, 204))[a1])
	if ldU8(intPtr(C.int(pi)), 2251) != 0 {
		nox_xxx_clientSendSpell_45DB20((*C.char)(slot), 1, C.char(ldU8(slot, 4)&1))
	} else {
		nox_xxx_clientSendAbil_45DAF0(C.int(ldU32(slot, 0)))
	}
	nox_xxx_clientStoreLastButton_45DAD0(a1)
}

//export sub_45D500
func sub_45D500(a1 C.int) C.int {
	// Shows the window of the spells (of the flag at 1046864) for a1, or hides it unless of the
	// trade.
	res := C.int(C.dword_5d4594_1046864)
	if a1 != 0 {
		if res != 0 {
			res = C.int(nox_window_set_hidden(C.nox_win_unk1, 0))
		}
	} else if res != 0 {
		res = sub_47A260()
		if res == 0 {
			res = C.int(nox_window_set_hidden(C.nox_win_unk1, 1))
		}
	}
	return res
}

//export sub_451920
func sub_451920(a2 *C.uint32_t) C.int {
	// Resets the sound a2, and inits its timer (at 16) to 0x4000.
	p := unsafe.Pointer(a2)
	for _, i := range []int{0, 1, 2, 14, 15, 19, 20} {
		stU32(p, 4*i, 0)
	}
	stU32(p, 4*12, 1)
	for _, i := range []int{48, 18, 17, 25, 26} {
		stU32(p, 4*i, 0)
	}
	stU32(p, 4*16, 600)
	return C.int(sub_4862E0(unsafe.Pointer(&(*soundEvent)(p).Volume), 0x4000))
}

//export sub_46AF00
func sub_46AF00(a1 unsafe.Pointer) *wchar2_t {
	// The text of the window a1, of a static text (0x800 of its style at 44) or an entry field
	// (0x80).
	if a1 == nil {
		return nil
	}
	v1 := ldU32(a1, 44)
	if v1&0x800 != 0 {
		return (*wchar2_t)(intPtr(C.int(callField94((*nox_window)(a1), 16386, 0, 0))))
	}
	if v1&0x80 != 0 {
		return (*wchar2_t)(intPtr(C.int(callField94((*nox_window)(a1), 16413, 0, 0))))
	}
	return nil
}

//export sub_4C2EF0
func sub_4C2EF0(a1 C.int) C.int {
	// The kind of the type a1 of things, of its subclass (at 36): 1 for 1, 2 for 2, or 4.
	v1 := ldU32(unsafe.Pointer(nox_get_thing(int(a1))), 36)
	if v1&1 != 0 {
		return 1
	}
	if v1&2 != 0 {
		return 2
	}
	return 4
}

//export nox_xxx_cliUseCurePoison_4674E0
func nox_xxx_cliUseCurePoison_4674E0(a1 C.int) {
	// Uses the first item of the type a1 of the inventory (of its value at 4), unless of the cursor
	// or the pause.
	if nox_xxx_guiCursor_477600() == 1 || nox_xxx_checkGameFlagPause_413A50() != 0 {
		return
	}
	if p := unsafe.Pointer(nox_xxx_cliInventoryFirstItemByTT_467520(a1)); p != nil {
		stU32(ldPtr(p, 0), 128, ldU32(p, 4))
		nox_xxx_clientUse_465C70(C.int(ldU32(p, 0)))
	}
}

//export nox_xxx_clientSetAltWeapon_461550
func nox_xxx_clientSetAltWeapon_461550(a1 C.int) C.int {
	// Sets the cell a1 (if any) of the inventory as the one of the secondary weapon (at 1062480, of
	// the value of the last at 1062484), and reports its item (of its value at 4).
	if prev := C.dword_5d4594_1062480; prev != 0 {
		C.dword_5d4594_1062484 = C.uint32_t(ldU32(intPtr(C.int(prev)), 4))
	} else {
		C.dword_5d4594_1062484 = 0
	}
	C.dword_5d4594_1062480 = C.uint32_t(a1)
	sub_4619F0()
	if C.dword_5d4594_1062480 == 0 {
		return nox_xxx_clientReportSecondaryWeapon_4BF010(0)
	}
	p := intPtr(C.int(C.dword_5d4594_1062480))
	stU32(ldPtr(p, 0), 128, ldU32(intPtr(a1), 4))
	stU32(p, 136, 1)
	return nox_xxx_clientReportSecondaryWeapon_4BF010(C.int(ldU32(p, 0)))
}
