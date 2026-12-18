package legacy

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/server"
)

type memorySummary struct {
	Name [80]byte
	Size uint32
}
type memoryAllocation struct {
	_    uint32
	Next *memoryAllocation
	_    [8]byte
	Size uint32
	Name byte
}

type flagBallUpdate struct {
	_             [8]byte
	Start         uint64
	_             uint32
	Duration      uint32
	ResetVelocity float32
}

func resetPlayerEquipment(p *server.Player, keepMasks bool) {
	if !keepMasks {
		p.WeaponEquip, p.ArmorEquip = 0, 0
	}
	for _, items := range [][]server.EquipmentData{p.Weapon[:], p.Armor[:]} {
		for i := range items {
			items[i] = server.EquipmentData{Field20: items[i].Field20}
		}
	}
}

func teamCreatePacket(t *server.Team, name []uint16, special bool) []byte {
	b := make([]byte, 18+2*len(name))
	b[0] = 196
	binary.LittleEndian.PutUint32(b[2:], uint32(t.IDVal))
	binary.LittleEndian.PutUint32(b[6:], uint32(t.Ind60()))
	binary.LittleEndian.PutUint32(b[10:], uint32(t.Lessons))
	if special {
		b[14] = 1
	}
	b[15] = byte(len(name))
	b[16] = byte(t.ColorInd)
	b[17] = byte(t.Field68)
	for i, c := range name {
		binary.LittleEndian.PutUint16(b[18+2*i:], c)
	}
	return b
}

type rankedListItem struct {
	Next, Prev *rankedListItem
	Rank       int32
}

type matchPlayer struct {
	Name          [12]byte
	IP, Team      uint32
	Class, Joined byte
	_             [2]byte
	Timestamp     uint32
	Active        byte
	_             [3]byte
}

func (r *matchPlayer) setName(p *server.Player) {
	n := copy(r.Name[:], p.Field2096())
	if n < len(r.Name) {
		r.Name[n] = 0
	}
}
