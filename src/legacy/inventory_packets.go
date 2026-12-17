package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// The wire format places the unit code and final word at odd offsets.
type chatPacket struct {
	Op     byte
	Unit   [2]byte
	Flags  byte
	X, Y   [2]byte
	Length byte
	Field9 [2]byte
	Text   [509]byte
}

func (p *chatPacket) init(unit, x, y, field9 uint16, length byte, narrow bool) {
	p.Op = byte(netmsg.MSG_TEXT_MESSAGE)
	binary.LittleEndian.PutUint16(p.Unit[:], unit)
	p.Flags = 4
	if narrow {
		p.Flags = 2
	}
	p.setPosition(x, y)
	p.Length = length
	binary.LittleEndian.PutUint16(p.Field9[:], field9)
}

func (p *chatPacket) setPosition(x, y uint16) {
	binary.LittleEndian.PutUint16(p.X[:], x)
	binary.LittleEndian.PutUint16(p.Y[:], y)
}

func (p *chatPacket) size() int {
	width := 1
	if p.Flags&4 != 0 {
		width = 2
	}
	return int(unsafe.Offsetof(p.Text)) + width*int(p.Length)
}

func newPickupData() (*server.ModifierInitData, func()) {
	data, free := alloc.New(server.ModifierInitData{})
	data.Field16 = 0xffffffff
	return data, free
}

func setPickupData(d *client.Drawable, data *server.ModifierInitData) {
	*pickupData(d) = *data
}

func emptyModifierIDs() (*[4]byte, func()) {
	ids, free := alloc.New([4]byte{})
	*ids = [4]byte{0xff, 0xff, 0xff, 0xff}
	return ids, free
}

func newTimerRequest() (*byte, func()) {
	op, free := alloc.New(byte(0))
	*op = byte(netmsg.MSG_REQUEST_TIMER_STATUS)
	return op, free
}

type tradeRequest struct {
	Op, Action byte
	Item       uint16
}

type tradeQuantity struct {
	tradeRequest
	Quantity byte
}

type guideRequest struct {
	Op   byte
	Unit [2]byte
	Kind byte
}

func (p *guideRequest) setUnit(unit uint16) {
	p.Op = 0xe2
	binary.LittleEndian.PutUint16(p.Unit[:], unit)
}

type tradePlayerPacket struct {
	Op, Action byte
	Unit       uint16
	Name       [25]uint16
	Account    [32]byte
}

type tradeNamePacket struct {
	Op, Action byte
	Name       [25]uint16
}

type tradeCostPacket struct {
	tradeRequest
	Cost uint32
}

type inventorySelection struct {
	Cell  unsafe.Pointer
	Index int32
}

type serverPasswordPacket struct {
	Header   [4]byte
	Password [9]uint16
}

func pickupData(d *client.Drawable) *server.ModifierInitData {
	return (*server.ModifierInitData)(unsafe.Pointer(&d.Union))
}

func copyEquippedItemData(dst, src *client.Drawable) {
	// The native copy includes the word immediately after the 20-byte union.
	dst.Union, dst.Field_113 = src.Union, src.Field_113
}

func initInventoryDrawable(dst, src *client.Drawable) {
	dst.ObjFlags |= 0x40000000
	copyEquippedItemData(dst, src)
	dst.Field_73_1, dst.Field_73_2 = src.Field_73_1, src.Field_73_2
}
