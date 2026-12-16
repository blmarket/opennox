package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
)

// Team IDs start at byte two on the wire.
type teamCommand struct {
	Op, Action byte
	ID         [4]byte
}

func makeTeamCommand(action byte, id uint32) teamCommand {
	p := teamCommand{Op: byte(netmsg.MSG_TEAM_MSG), Action: action}
	binary.LittleEndian.PutUint32(p.ID[:], id)
	return p
}

type teamRenamePacket struct {
	teamCommand
	Name [20]uint16
}

type teamMemberPacket struct {
	teamCommand
	Member uint16
	TypeID uint16
}

// These records hold scratch values for the individual save file transfers.
// Only the addressed field is transferred. Keep the original slot spacing.
type saveSectionHeader struct {
	ID   uint32
	Size int32
}

type playerInfoTransfer struct {
	Version     int16
	_           [2]byte
	ModeOrLives uint32
	NameLen     byte
	_           [3]byte
	Value       uint32
}

type playerStatsTransfer struct {
	Version  int16
	_        [2]byte
	Enabled  byte
	_        [3]byte
	MaxValue uint16
	_        [2]byte
	Poison   byte
	_        [3]byte
}

type inventoryTransfer struct {
	Version  int16
	_        [2]byte
	Enabled  byte
	_        [3]byte
	Gold     uint32
	Count    uint32
	NameLen  byte
	_        [3]byte
	Equipped byte
	_        [3]byte
	ObjectID uint32
	_        [4]byte
}

type bookTransfer struct {
	Version int16
	_       [2]byte
	Enabled byte
	_       [3]byte
	Count   byte
	_       [3]byte
	NameLen byte
	_       [3]byte
}

type spellbookTransfer struct {
	bookTransfer
	Level int32
}
