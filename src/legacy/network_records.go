package legacy

import "encoding/binary"

// The wire format has unaligned words. Byte arrays keep their offsets on 386.
type wireUint16 [2]byte

func (w *wireUint16) set(v uint16) { binary.LittleEndian.PutUint16(w[:], v) }

func (w wireUint16) value() uint16 { return binary.LittleEndian.Uint16(w[:]) }

type pickupReport struct {
	Op           byte
	Unit, TypeID wireUint16
}
type modifiablePickupReport struct {
	pickupReport
	Modifiers [4]byte
}

type deathReport struct {
	Op, Action                    byte
	Killer, Assist, Victim, Cause uint16
	Kind                          byte
	Reserved                      [3]byte
}

type playerNameRequest struct {
	Op, Action byte
	Name       [25]uint16
}

type aliasPacket struct {
	Op, Alias    byte
	Unit, TypeID uint16
	Expiry       [4]byte
}

func makeAliasPacket(alias byte, unit, typ uint16, expires uint32) aliasPacket {
	p := aliasPacket{Op: 0xa5, Alias: alias, Unit: unit, TypeID: typ}
	binary.LittleEndian.PutUint32(p.Expiry[:], expires)
	return p
}

type spriteStatePacket struct {
	Op    byte
	Unit  wireUint16
	State byte
}

type objectUpdatePacket struct {
	Op                 byte
	Unit, TypeID, X, Y wireUint16
	Animation, Frame   byte
}

type playerUpdatePacket struct {
	objectUpdatePacket
	State byte
}

type wireUint32 [4]byte

func (w *wireUint32) set(v uint32) { binary.LittleEndian.PutUint32(w[:], v) }

type scoreEntry struct {
	Unit, Field2, Field4, Field6, Field8 uint16
	Value                                wireUint32
}

type scorePacket struct {
	Op, Action     byte
	Field2, Field4 uint16
	Players        [6]scoreEntry
}

type unitHeightPacket struct {
	Op                  byte
	Unit                wireUint16
	Z, Velocity, Field5 byte
}

type unitPacket struct {
	Op   byte
	Unit wireUint16
}

type choicePacket struct{ Op, Action, Choice byte }
type bytePacket struct{ Op, Value byte }
type framePacket struct {
	Op    byte
	Frame wireUint32
}
type teamNotice struct {
	Op, Kind   byte
	Unit, Team wireUint32
}

type summonRecord struct {
	TypeID    uint16
	Position  [8]byte
	Direction byte
	ID        wireUint16
	Field13   byte
}

type positionPacket struct {
	Op   byte
	X, Y wireUint16
}
