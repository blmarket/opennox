package legacy

import (
	"encoding/binary"
	"github.com/opennox/opennox/v1/client"
	"unsafe"
)

// Functions of the messages of the clients to the host (of the equips, trades, votes, and failures
// of the inventory), ported to Go. They keep their C names and signatures, for the C code that
// calls them.

// clientList adds the message b to the list of the host (of the kind 0).
func clientList(b []byte) int32 {
	return int32(nox_netlist_addToMsgListCli_40EBC0(31, 0, (*uint8)(unsafe.Pointer(&b[0])), len(b)))
}

// clientSend sends the message b to the host (of the flags a5), as nox_xxx_netClientSend2_4E53C0.
func clientSend(b []byte, a5 int32) int32 {
	return nox_xxx_netClientSend2_4E53C0(31, unsafe.Pointer(&b[0]), int32(len(b)), 0, a5)
}

// withCode is the message of the op, of the 16-bit value v.
func withCode(op []byte, v uint16) []byte {
	return binary.LittleEndian.AppendUint16(op, v)
}

func nox_xxx_clientDequip_464B70(a1 *client.Drawable) int32 {
	return clientList(withCode([]byte{118}, uint16(nox_xxx_netGetUnitCodeCli_578B00(a1))))
}

func nox_xxx_clientEquip_4623B0(a1 *client.Drawable) int32 {
	return clientList(withCode([]byte{117}, uint16(nox_xxx_netGetUnitCodeCli_578B00(a1))))
}

func nox_xxx_send2ServInvenFail_461630(a1 int16) int32 {
	return clientSend(withCode([]byte{0xF1}, uint16(a1)), 0)
}

func nox_xxx_clientReportSecondaryWeapon_4BF010(a1 *client.Drawable) int32 {
	return clientSend(withCode([]byte{0xE0}, uint16(nox_xxx_netGetUnitCodeCli_578B00(a1))), 1)
}

func nox_xxx_clientVote_48D3E0() int32 {
	return clientSend([]byte{0xEE, 5}, 1)
}

func sub_48D3B0() int32 {
	return clientSend([]byte{0xEE, 4}, 1)
}

func nox_xxx_clientTrade_4C0CE0() int32 {
	return clientList([]byte{0xC9, 17})
}

func nox_xxx_func_4C0610() int32 {
	return clientList([]byte{0xC9, 14})
}

func nox_xxx_clientTrade_465870(a1 int16) int32 {
	return clientList(withCode([]byte{0xC9, 28}, uint16(a1)))
}

func nox_xxx_trade_4657B0(a1 int16) int32 {
	return clientList(withCode([]byte{0xC9, 30}, uint16(a1)))
}

func nox_client_tradeXxxSellAccept_4796D0(a1 int16) int32 {
	return clientList(withCode([]byte{0xC9, 24}, uint16(a1)))
}

func sub_479840(a1 int16) int32 {
	return clientList(withCode([]byte{0xC9, 26}, uint16(a1)))
}

func nox_xxx_clientTrade_0_4C08E0(a1 *client.Drawable) int32 {
	return clientList(withCode([]byte{0xC9, 16}, uint16(nox_xxx_netGetUnitCodeCli_578B00(a1))))
}

func sub_479700(a1 int16, a2 int8) int32 {
	return clientList(append(withCode([]byte{0xC9, 25}, uint16(a1)), byte(a2)))
}
