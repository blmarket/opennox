package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
)

type quickSlot struct {
	Spell     uint32
	Direction byte
	_         [3]byte
}
type quickRow [5]quickSlot
type quickBar struct {
	Rows           [5]quickRow
	Selected       byte
	_              [3]byte
	Current        *quickRow
	Base           uint32
	Buttons, Icons [5]uint32
	Flags          byte
	_              [3]byte
}

func quickBars() *[5]quickBar { return memmap.PtrT[[5]quickBar](0x5D4594, 1048196) }
func trapBar() *quickBar      { return memmap.PtrT[quickBar](0x5D4594, 1047940) }
func (b *quickBar) selectRow(row byte) {
	if int(row) >= len(b.Rows) {
		return
	}
	b.Selected, b.Current = row, &b.Rows[row]
}
func (s *quickSlot) set(spell uint32, direction byte) {
	s.Spell, s.Direction = spell, direction
}

type abilityButton struct {
	ID, Immediate, Field8, Field12, Level, Frame uint32
}

func abilityButtons() *[6]abilityButton { return memmap.PtrT[[6]abilityButton](0x5D4594, 1047764) }
func clearAbilityLevels() {
	for i := 1; i < len(abilityButtons()); i++ {
		abilityButtons()[i].Level = 0
	}
}

// The guide table points at a group of six words, terminated by zero.
func relatedGuides(id uint32) []uint32 {
	group := *memmap.PtrT[*[6]uint32](0x587000, 132124)
	if group == nil || group[0] != id {
		return nil
	}
	end := 1
	for end < len(group) && group[end] != 0 {
		end++
	}
	return group[1:end]
}
