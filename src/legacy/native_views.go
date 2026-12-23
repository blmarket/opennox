package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// These views borrow the native update block for the lifetime of its object.
func asPlayerUpdate(p unsafe.Pointer) *server.PlayerUpdateData { return (*server.PlayerUpdateData)(p) }
func asMonsterUpdate(p unsafe.Pointer) *server.MonsterUpdateData {
	return (*server.MonsterUpdateData)(p)
}
func asWaypoint(p unsafe.Pointer) *server.Waypoint { return (*server.Waypoint)(p) }
func asDurSpell(p unsafe.Pointer) *server.DurSpell { return (*server.DurSpell)(p) }

// The pentagram cycles its animation while a teleport is pending.
type pentagramState struct {
	State        byte
	_            [3]byte
	Target       uint32
	Delay, Ticks byte
	_            [2]byte
	Field12      uint32
	_            [4]byte
	Frame        byte
}

func asMonsterDef(p unsafe.Pointer) *server.MonsterDef { return (*server.MonsterDef)(p) }

// Native callbacks also interpret the 552 bytes preceding the action stack
// as 23 entries for signed indices below zero.
func currentMonsterAction(p unsafe.Pointer) *server.AIStackItem {
	ud := asMonsterUpdate(p)
	if ud.AIStackInd < 0 {
		return &unsafe.Slice((*server.AIStackItem)(p), 23)[23+int(ud.AIStackInd)]
	}
	// Native action records may extend beyond the inline stack.
	return &unsafe.Slice(&ud.AIStack[0], int(ud.AIStackInd)+1)[ud.AIStackInd]
}

func monsterWaypoints(p unsafe.Pointer) []uint32 {
	return unsafe.Slice(&asMonsterUpdate(p).Field75, 16)
}
func monsterSpellFlags(p unsafe.Pointer) []uint32 {
	return unsafe.Slice(&asMonsterUpdate(p).Field373, 136)
}
func monsterGlyphs(p unsafe.Pointer) []uint32 {
	return unsafe.Slice(&asMonsterUpdate(p).Field511, 3)
}

type monsterCastTimer struct {
	Min, Max uint16
	Next     uint32
}

func monsterCastTimers(p unsafe.Pointer) []monsterCastTimer {
	return unsafe.Slice((*monsterCastTimer)(unsafe.Pointer(&asMonsterUpdate(p).Field364_0)), 4)
}

// Effects share a 20-byte union. Some animations address individual bytes,
// others use aligned 16-bit coordinates.
func drawableEffectBytes(p unsafe.Pointer) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&AsDrawableP(p).Union)), 20)
}
func drawableEffectWords(p unsafe.Pointer) []uint16 {
	return unsafe.Slice((*uint16)(unsafe.Pointer(&AsDrawableP(p).Union)), 10)
}

type summonSlotRec struct {
	Unit, Type, Active uint32
	X, Y               int32
	Size               byte
	_                  [3]byte
	Index              uint32
	Highlight          uint32
}

// The death message clears each weapon's modifiers and the following
// entry's flag. The last such flag is the first armor flag.
func clearClientEquipment(pl *server.Player) {
	pl.WeaponEquip = 0
	for i := range pl.Weapon {
		if i != 0 {
			pl.Weapon[i].Field0 = 0
		}
		clear(pl.Weapon[i].Field4[:])
	}
	pl.Armor[0].Field0 = 0
	for i := range pl.Armor {
		entry := &pl.Armor[i]
		if entry.Field0&0xc0d == 0 {
			pl.ArmorEquip &^= entry.Field0
			entry.Field0 = 0
			clear(entry.Field4[:])
		}
	}
}

// Summon IDs are relative to BeastScrollLvl. The native lookup also accepts
// IDs in the adjacent spell and briefing tables.
func summonGuideLevel(p *server.Player, index int) uint32 {
	switch {
	case index < 0:
		return p.SpellLvl[len(p.SpellLvl)+index]
	case index >= len(p.BeastScrollLvl):
		return p.Briefings[index-len(p.BeastScrollLvl)]
	default:
		return p.BeastScrollLvl[index]
	}
}
