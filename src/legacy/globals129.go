package legacy

/*
#include <stdint.h>
extern uint32_t dword_8531A0_2576;
extern void* dword_5d4594_1123524;
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the messages of the trades, talks, abilities, spells and closes of the clients, and
// the starts of the duration spells of rays, ported to Go. They keep their C names and signatures,
// for the C code that calls them.

// clientFree is whether the player of the client (if any) is of none of the flags 3 at 3680.
func clientFree() bool {
	pi := C.dword_8531A0_2576
	return pi == 0 || uint8(AsPlayerP(intPtr(C.int(pi))).Field3680)&3 == 0
}

//export nox_xxx_clientTrade_42E850
func nox_xxx_clientTrade_42E850(a1p *nox_drawable) {
	// Sends the trade (0xC9, 21) with the drawable a1, unless of a shown trade or quit menu.
	if a1p != nil && clientFree() && sub_47A260() != 1 && nox_gui_xxx_check_446360() != 1 {
		clientList(withCode([]byte{0xC9, 0x15}, uint16(nox_xxx_netGetUnitCodeCli_578B00(C.int(uintptr(unsafe.Pointer(a1p)))))))
	}
}

//export nox_xxx_clientTalk_42E7B0
func nox_xxx_clientTalk_42E7B0(a1p *nox_drawable) {
	// Sends the talk (0xD0, 1) with the drawable a1 (of its net code at 128), unless of a shown
	// window or quit menu.
	if a1p != nil && clientFree() && sub_478030() != 1 && nox_gui_xxx_check_446360() != 1 {
		clientList(withCode([]byte{0xD0, 0x01}, uint16(AsDrawableP(unsafe.Pointer(a1p)).NetCode32)))
	}
}

//export nox_xxx_clientSendAbil_45DAF0
func nox_xxx_clientSendAbil_45DAF0(a1 C.int) C.int {
	// Sends the ability a1, unless of the cursor. Its result is of the cursor, or the send, or 0.
	if res := nox_xxx_guiCursor_477600(); res != 0 {
		return res
	}
	if a1 == 0 {
		return 0
	}
	return clientList([]byte{122, byte(a1)})
}

//export nox_xxx_clientSendSpell_45DB20
func nox_xxx_clientSendSpell_45DB20(a1 *C.char, a2 C.int, a3 C.char) C.int {
	// Sends the spell of the a2 words a1 (of 5, of the zeros after them), unless of the cursor or
	// of no first word. Its result is of the cursor, or the send, or 0.
	res := nox_xxx_guiCursor_477600()
	if res != 0 || *(*uint32)(unsafe.Pointer(a1)) == 0 {
		return res
	}
	var buf [22]byte
	buf[0] = 121
	if a2 > 0 {
		n := min(int(a2), 5)
		words := unsafe.Slice((*uint32)(unsafe.Pointer(a1)), n)
		for i, w := range words {
			binary.LittleEndian.PutUint32(buf[1+4*i:], w)
		}
	}
	buf[21] = byte(a3)
	return clientList(buf[:])
}

//export sub_479950
func sub_479950() C.int {
	// Sends the close (0xD0, 2) of the window (at 1123524), unless of it shown, and resets its mode.
	if wndIsShown_nox_xxx_wndIsShown_46ACC0((*nox_window)(C.dword_5d4594_1123524)) == 1 {
		return 0
	}
	*memmap.PtrUint8(0x5D4594, 1123516) = 0
	clientList([]byte{0xD0, 0x02, 0})
	return 1
}

// sendRaySpell sends the ray (of the op b[1], and the level b[2]) of the caster (at 16) to the
// target (at 48) of the spell p, of the order of the codes of the case 0x23 for swap, and marks them
// on the minimaps of all the players.
func sendRaySpell(p unsafe.Pointer, b *[7]byte, swap bool) *C.char {
	from, to := uint16(nox_xxx_netGetUnitCodeServ_578AC0((*nox_object_t)(unsafe.Pointer(asDurSpell(p).Caster16)))), uint16(nox_xxx_netGetUnitCodeServ_578AC0((*nox_object_t)(unsafe.Pointer(asDurSpell(p).Target48))))
	if swap {
		from, to = to, from
	}
	binary.LittleEndian.PutUint16(b[3:], from)
	binary.LittleEndian.PutUint16(b[5:], to)
	nox_xxx_netSendPacket_4E5030(255, unsafe.Pointer(&b[0]), 7, 0, 1, 1)
	nox_xxx_netMarkMinimapForAll_4174B0(C.int(uint32(uintptr(unsafe.Pointer(asDurSpell(p).Caster16)))), 2)
	return nox_xxx_netMarkMinimapForAll_4174B0(C.int(uint32(uintptr(unsafe.Pointer(asDurSpell(p).Target48)))), 2)
}

//export nox_xxx_netStartDurationRaySpell_4FF130
func nox_xxx_netStartDurationRaySpell_4FF130(a1 C.int) *C.char {
	// Sends the start of the duration spell a1 of a ray (of its sid at 4, level at 8, caster at 16
	// and target at 48), or of its subs (at 108, of the nexts at 116) for 0x2B. Its result is of
	// the last mark, the target, the last sub, or the sid less 7.
	p := intPtr(a1)
	sid := asDurSpell(p).Spell
	res := (*C.char)(intPtr(C.int(sid - 7)))
	b := [7]byte{0: 0x9E}
	switch sid {
	case 7:
		b[1] = 3
	case 9:
		b[1] = 2
	case 0x16:
		b[1] = 5
	case 0x18:
		b[1] = 4
	case 0x23:
		res = (*C.char)(unsafe.Pointer(asDurSpell(p).Target48))
		if uint32(uintptr(unsafe.Pointer(asDurSpell(p).Caster16))) != uint32(uintptr(unsafe.Pointer(asDurSpell(p).Target48))) {
			b[1] = 6
			b[2] = uint8(asDurSpell(p).Level)
			res = sendRaySpell(p, &b, true)
		}
		return res
	case 0x2B:
		for it := asDurSpell(p).Sub108; it != nil; it = it.Next {
			res = nox_xxx_netStartDurationRaySpell_4FF130(C.int(uintptr(unsafe.Pointer(it))))
		}
		return res
	case 0x3B:
		b[1] = 1
		b[2] = uint8(asDurSpell(p).Caster16.Direction1)
	default:
		return res
	}
	if sid != 0x3B {
		b[2] = uint8(asDurSpell(p).Level)
	}
	res = (*C.char)(unsafe.Pointer(asDurSpell(p).Target48))
	if res != nil {
		res = sendRaySpell(p, &b, false)
	}
	return res
}
