package opennox

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// The wire format packs integers on unaligned boundaries.
type dialogPacket struct {
	Op, Action byte
	Text       [32]byte
	Speaker    [62]byte
	_          [2]byte
	Sound      [4]byte
	Portrait   [32]byte
	Flags      byte
}

func (p *dialogPacket) init(text, speaker string, sound uint32, portrait string, flags byte) {
	*p = dialogPacket{Op: byte(netmsg.MSG_DIALOG), Action: 3, Flags: flags}
	copy(p.Text[:], text)
	alloc.StrCopy16B(p.Speaker[:], speaker)
	binary.LittleEndian.PutUint32(p.Sound[:], sound)
	if portrait == "" {
		portrait = "ShopKeeperPic"
	}
	copy(p.Portrait[:], portrait)
}
func (p *dialogPacket) bytes() []byte { return unsafe.Slice(&p.Op, unsafe.Sizeof(*p)) }

type joinPacket struct {
	_                  [2]byte
	Op, Reserved       byte
	Name               [50]byte
	Class, Field55     byte
	Serial             [24]byte
	Version, Field84   [4]byte
	Field88            [10]byte
	NoSolo, Reserved99 byte
}

func (p *joinPacket) bytes() []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(p)), unsafe.Sizeof(*p))
}

type extensionPacket struct {
	Code, Opcode [2]byte
	Player       [4]byte
	Direction    byte
}

func (p *extensionPacket) init(op uint16, player uint32) {
	binary.LittleEndian.PutUint16(p.Code[:], 0xf13a)
	binary.LittleEndian.PutUint16(p.Opcode[:], op)
	binary.LittleEndian.PutUint32(p.Player[:], player)
}
func (p *extensionPacket) bytes() []byte {
	b := unsafe.Slice(&p.Code[0], unsafe.Sizeof(*p))
	if binary.LittleEndian.Uint16(p.Opcode[:]) == 0 {
		return b
	}
	return b[:unsafe.Offsetof(p.Direction)]
}
