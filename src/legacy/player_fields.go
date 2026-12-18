package legacy

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

type chakramUpdateData struct {
	Field0  uint32
	Bounces uint8
	_       [3]byte
	Target  *server.Object
	LastHit *server.Object
	HomePos types.Pointf
	State   uint8
}

type fanChakramCollideData struct {
	Field0 uint32
	Owner  *server.Object
}

type attackUseData struct {
	_                  [96]byte
	Flags              uint32
	_                  [8]byte
	Field108, Field109 byte
}

// The queued variant pops from the end and leaves the inactive slot intact.
// Both variants update only the low byte of the count after the cast callback.
func removeScheduledSpell(ud *server.PlayerUpdateData, count byte, fromFront bool) {
	if fromFront {
		spells := ud.TrapSpells[:count]
		copy(spells, spells[1:])
		spells[count-1] = 0
	}
	ud.TrapSpellsCnt = ud.TrapSpellsCnt&0xffffff00 | uint32(count-1)
}

type ballStatus struct {
	State byte
	_     byte
	Unit  uint16
}
type flagStatus struct {
	Team, Field1, State byte
	_                   byte
	Unit                uint16
}

func playerProtectionFields(p *server.Player) [16]*uint32 {
	return [16]*uint32{&p.ProtUnitHPCur, &p.ProtUnitHPMax, &p.ProtUnitManaCur, &p.ProtUnitManaMax,
		&p.ProtUnitExperience, &p.ProtUnitMass, &p.ProtUnitBuffs, &p.ProtPlayerClass,
		&p.ProtPlayerField2235, &p.ProtPlayerField2239, &p.ProtPlayerOrigName, &p.Prot4632,
		&p.Prot4636, &p.ProtPlayerGold, &p.Prot4640, &p.ProtPlayerLevel}
}
func clearPlayerReports(ud *server.PlayerUpdateData, i int) {
	ud.LastReported80[i] = 0
	ud.LastReport[i] = 0
	ud.SentSilverKey[i] = 0
	ud.SentGoldKey[i] = 0
}

func appendTrapSpell(ud *server.PlayerUpdateData, spell uint32) {
	idx := byte(ud.TrapSpellsCnt)
	if int(idx) >= len(ud.TrapSpells) {
		return
	}
	ud.TrapSpells[idx] = spell
	ud.TrapSpellsCnt = ud.TrapSpellsCnt&0xffffff00 | uint32(idx+1)
}

func hasBeastScroll(pl *server.Player, idx int) bool {
	return idx >= 0 && idx < len(pl.BeastScrollLvl) && pl.BeastScrollLvl[idx] != 0
}
