package legacy

/*
#include "defs.h"
*/
import "C"
import (
	"encoding/binary"
	"unsafe"
)

// Functions of the messages of the clients to the host (of the equips, trades, votes, and failures
// of the inventory), ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// clientList adds the message b to the list of the host (of the kind 0).
func clientList(b []byte) C.int {
	return C.int(nox_netlist_addToMsgListCli_40EBC0(31, 0, (*C.uchar)(unsafe.Pointer(&b[0])), len(b)))
}

// clientSend sends the message b to the host (of the flags a5), as nox_xxx_netClientSend2_4E53C0.
func clientSend(b []byte, a5 C.int) C.int {
	return nox_xxx_netClientSend2_4E53C0(31, unsafe.Pointer(&b[0]), C.int(len(b)), 0, a5)
}

// withCode is the message of the op, of the 16-bit value v.
func withCode(op []byte, v uint16) []byte {
	return binary.LittleEndian.AppendUint16(op, v)
}

//export nox_xxx_clientDequip_464B70
func nox_xxx_clientDequip_464B70(a1 C.int) C.int {
	return clientList(withCode([]byte{118}, uint16(nox_xxx_netGetUnitCodeCli_578B00(a1))))
}

//export nox_xxx_clientEquip_4623B0
func nox_xxx_clientEquip_4623B0(a1 C.int) C.int {
	return clientList(withCode([]byte{117}, uint16(nox_xxx_netGetUnitCodeCli_578B00(a1))))
}

//export nox_xxx_send2ServInvenFail_461630
func nox_xxx_send2ServInvenFail_461630(a1 C.short) C.int {
	return clientSend(withCode([]byte{0xF1}, uint16(a1)), 0)
}

//export nox_xxx_clientReportSecondaryWeapon_4BF010
func nox_xxx_clientReportSecondaryWeapon_4BF010(a1 C.int) C.int {
	return clientSend(withCode([]byte{0xE0}, uint16(nox_xxx_netGetUnitCodeCli_578B00(a1))), 1)
}

//export nox_xxx_clientVote_48D3E0
func nox_xxx_clientVote_48D3E0() C.int {
	return clientSend([]byte{0xEE, 5}, 1)
}

//export sub_48D3B0
func sub_48D3B0() C.int {
	return clientSend([]byte{0xEE, 4}, 1)
}

//export nox_xxx_clientTrade_4C0CE0
func nox_xxx_clientTrade_4C0CE0() C.int {
	return clientList([]byte{0xC9, 17})
}

//export nox_xxx_func_4C0610
func nox_xxx_func_4C0610() C.int {
	return clientList([]byte{0xC9, 14})
}

//export nox_xxx_clientTrade_465870
func nox_xxx_clientTrade_465870(a1 C.short) C.int {
	return clientList(withCode([]byte{0xC9, 28}, uint16(a1)))
}

//export nox_xxx_trade_4657B0
func nox_xxx_trade_4657B0(a1 C.short) C.int {
	return clientList(withCode([]byte{0xC9, 30}, uint16(a1)))
}

//export nox_client_tradeXxxSellAccept_4796D0
func nox_client_tradeXxxSellAccept_4796D0(a1 C.short) C.int {
	return clientList(withCode([]byte{0xC9, 24}, uint16(a1)))
}

//export sub_479840
func sub_479840(a1 C.short) C.int {
	return clientList(withCode([]byte{0xC9, 26}, uint16(a1)))
}

//export nox_xxx_clientTrade_0_4C08E0
func nox_xxx_clientTrade_0_4C08E0(a1 C.int) C.int {
	return clientList(withCode([]byte{0xC9, 16}, uint16(nox_xxx_netGetUnitCodeCli_578B00(a1))))
}

//export sub_479700
func sub_479700(a1 C.short, a2 C.char) C.int {
	return clientList(append(withCode([]byte{0xC9, 25}, uint16(a1)), byte(a2)))
}
