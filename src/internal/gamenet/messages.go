// Package gamenet sends and decodes game messages. Callers supply the transport
// for each route and own the game state used to construct the messages.
package gamenet

import (
	"encoding/binary"
	"net/netip"
	"unicode/utf16"

	"github.com/opennox/libs/binenc"
	"github.com/opennox/libs/noxnet/netmsg"
)

// putName writes into a zeroed field. The original format truncates at the
// field boundary, even when that leaves no space for a terminator.
func putName(dst []byte, s string) {
	for i, u := range utf16.Encode([]rune(s)) {
		if i >= len(dst)/2 {
			break
		}
		binary.LittleEndian.PutUint16(dst[2*i:], u)
	}
}

type Join struct {
	Name           string
	Class, Field55 byte
	Serial         string
	Version, Team  uint32
	Field88        string
	NoSolo         bool
}

// Send transmits a lobby request before a game connection exists.
func (j Join) Send(send func(netip.AddrPort, []byte) (int, error), addr netip.AddrPort) error {
	// The pinned noxnet.MsgServerTryJoin encoder omits bytes 54 and 55.
	var b [100]byte
	b[2] = byte(netmsg.MSG_SERVER_TRY_JOIN)
	putName(b[4:54], j.Name)
	b[54], b[55] = j.Class, j.Field55
	copy(b[56:80], j.Serial)
	binary.LittleEndian.PutUint32(b[80:], j.Version)
	binary.LittleEndian.PutUint32(b[84:], j.Team)
	copy(b[88:98], j.Field88)
	if j.NoSolo {
		b[98] = 1
	}
	_, err := send(addr, b[:])
	return err
}

type Dialog struct {
	Text, Speaker string
	Sound         uint32
	Portrait      string
	Flags         byte
}

const (
	DialogOpen = 3
	DialogSize = 135
)

// Send queues the open-dialog message for one player.
func (d Dialog) Send(queue func(int, []byte, int, int) int, player int) int {
	var b [DialogSize]byte
	b[0], b[1] = byte(netmsg.MSG_DIALOG), DialogOpen
	copy(b[2:34], d.Text)
	putName(b[34:96], d.Speaker) // 96–97 remain zero
	binary.LittleEndian.PutUint32(b[98:], d.Sound)
	if d.Portrait == "" {
		d.Portrait = "ShopKeeperPic"
	}
	copy(b[102:134], d.Portrait)
	b[134] = d.Flags
	return queue(player, b[:], 0, 1)
}

// EncodeAlias encodes a MSG_NEW_ALIAS packet.
func EncodeAlias(alias byte, unit, typ uint16, expires uint32) [10]byte {
	var b [10]byte
	b[0] = byte(netmsg.MSG_NEW_ALIAS)
	b[1] = alias
	binary.LittleEndian.PutUint16(b[2:4], unit)
	binary.LittleEndian.PutUint16(b[4:6], typ)
	binary.LittleEndian.PutUint32(b[6:10], expires)
	return b
}

// EncodeSpriteState encodes a 4-byte sprite state packet (opcode, unit code, state byte).
func EncodeSpriteState(op byte, unit uint16, state byte) [4]byte {
	var b [4]byte
	b[0] = op
	binary.LittleEndian.PutUint16(b[1:3], unit)
	b[3] = state
	return b
}

// EncodeUnitHeight encodes the extended height update for a unit.
func EncodeUnitHeight(unit uint16, z, velocity, field5 byte) [6]byte {
	b := [6]byte{byte(netmsg.MSG_FX_DELTAZ_SPELL_START), 0, 0, z, velocity, field5}
	binary.LittleEndian.PutUint16(b[1:3], unit)
	return b
}

// DecodeDialog reads the first open-dialog message in a packet stream.
func DecodeDialog(b []byte) (Dialog, bool) {
	if len(b) < DialogSize || b[0] != byte(netmsg.MSG_DIALOG) || b[1] != DialogOpen {
		return Dialog{}, false
	}
	return Dialog{
		Text:     binenc.CString(b[2:34]),
		Speaker:  binenc.CString16(b[34:98]),
		Sound:    binary.LittleEndian.Uint32(b[98:]),
		Portrait: binenc.CString(b[102:134]),
		Flags:    b[134],
	}, true
}
