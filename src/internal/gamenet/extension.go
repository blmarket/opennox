package gamenet

import (
	"encoding/binary"

	"github.com/opennox/libs/binenc"
)

type ExtensionOp uint16

const (
	extensionCode = 0xf13a
	keyboardFlag  = 0x10

	WeaponRoll       ExtensionOp = 0
	WeaponSound      ExtensionOp = 2
	PlayerInfo       ExtensionOp = 4
	Notification     ExtensionOp = 5
	ServerName       ExtensionOp = 6
	Message          ExtensionOp = 7
	PlayerInfoUpdate ExtensionOp = 8
	DropTrap         ExtensionOp = 9
)

func IsExtension(b []byte) bool {
	return len(b) >= 2 && binary.LittleEndian.Uint16(b) == extensionCode
}

func putHeader(b []byte, op ExtensionOp) {
	binary.LittleEndian.PutUint16(b, extensionCode)
	binary.LittleEndian.PutUint16(b[2:], uint16(op))
}

// SendRaw sends one extension datagram to a peer.
type SendRaw func([]byte) int

func (send SendRaw) DropTrap(player uint32) int {
	var b [8]byte
	putHeader(b[:], DropTrap)
	binary.LittleEndian.PutUint32(b[4:], player)
	return send(b[:])
}

func (send SendRaw) WeaponRoll(player uint32, direction byte, keyboard bool) int {
	var b [9]byte
	putHeader(b[:], WeaponRoll)
	binary.LittleEndian.PutUint32(b[4:], player)
	b[8] = direction
	if keyboard {
		b[8] |= keyboardFlag
	}
	return send(b[:])
}

func (send SendRaw) WeaponSound() int {
	var b [4]byte
	putHeader(b[:], WeaponSound)
	return send(b[:])
}

func (send SendRaw) ServerName(name string) int {
	var b [22]byte
	putHeader(b[:], ServerName)
	copy(b[4:], name)
	return send(b[:])
}

type Extension struct {
	Op        ExtensionOp
	Player    uint32
	Direction byte
	Keyboard  bool
	Text      string
}

// DecodeExtension rejects incomplete or unknown datagrams before dispatch.
func DecodeExtension(b []byte) (Extension, bool) {
	if len(b) < 4 || !IsExtension(b) {
		return Extension{}, false
	}
	m := Extension{Op: ExtensionOp(binary.LittleEndian.Uint16(b[2:]))}
	switch m.Op {
	case WeaponRoll, DropTrap:
		if len(b) < 8 {
			return Extension{}, false
		}
		m.Player = binary.LittleEndian.Uint32(b[4:])
		if m.Op == WeaponRoll {
			if len(b) < 9 {
				return Extension{}, false
			}
			m.Direction = b[8] &^ keyboardFlag
			m.Keyboard = b[8]&keyboardFlag != 0
		}
	case WeaponSound:
	case PlayerInfo, Notification, ServerName, Message, PlayerInfoUpdate:
		m.Text = binenc.CString(b[4:])
	default:
		return Extension{}, false
	}
	return m, true
}
