package xfer

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

// Int2 is a 2D int32 vector matching C int2.
type Int2 struct {
	X, Y int32
}

// TransporterLink mirrors server.TransporterUpdateData.
type TransporterLink = server.TransporterUpdateData

// HoleDestination mirrors server.HoleCollideData.
type HoleDestination = server.HoleCollideData

// ExitDestination is the collide data payload for map exits.
type ExitDestination struct {
	Name [80]byte
	Pos  types.Pointf
}

// ReadableText is the use data payload for readable signs/scrolls.
type ReadableText struct {
	Text     [256]byte
	Field256 uint32
}

// SentryUpdate is the update data payload for sentry globes.
type SentryUpdate struct {
	Current, Initial, Field8 uint32
}

// WeaponUse is the use data payload for rechargeable weapons/staves.
type WeaponUse struct {
	_              [108]byte
	Current, Limit byte
	_              [2]byte
	Value          int32
}

// Restore validates and restores charges/value on a weapon use block.
func (w *WeaponUse) Restore(current, limit byte, value int32, restricted bool) {
	if restricted && (current > w.Limit || limit != w.Limit || value < 0 || value > w.Value) {
		w.Current, w.Value = 0, 0
		return
	}
	w.Current, w.Limit, w.Value = current, limit, value
}

// AmmoUse is the use data payload for quiver/ammo stacks.
type AmmoUse struct {
	Field0, Field1, Field2 byte
}

// ItemUpdate is the update data payload for equipment items.
type ItemUpdate struct {
	Field0, Field4 uint32
}

// RewardMarkerInit is the init data payload for quest/map reward markers.
type RewardMarkerInit struct {
	Field0, Field4                                             uint32
	Spells                                                     [137]byte
	Abilities                                                  [6]byte
	Guides                                                     [41]byte
	Field192, Field196, Field200, Field204, Field208, Field212 uint32
	Flags                                                      byte
}

// GeneratorLimits holds monster generator spawn rates, difficulty weights, and cap.
type GeneratorLimits struct {
	Rates      [3]byte
	Difficulty [4]byte
	MaxActive  byte
}

// ShopItemRec mirrors the 28-byte shopkeeper item entry.
type ShopItemRec struct {
	TypeInd uint32
	Count   uint8
	_       [3]byte
	Param   uint32
	Mods    [4]*server.ModifierEff
}

// Kind classifies specialized XFer handlers inspected during prefab/map extent fixup.
type Kind int

const (
	KindOther Kind = iota
	KindElevator
	KindElevatorShaft
	KindTransporter
	KindHole
	KindExit
	KindMover
	KindGlyph
)

// AssignMapExtent saves the old extent in ScriptIDVal and assigns the new extent.
func AssignMapExtent(obj *server.Object, extent uint32) {
	obj.ScriptIDVal = int(obj.Extent)
	obj.Extent = extent
}

// MapTargetExtent returns target.Extent, or 0 if target is nil.
func MapTargetExtent(target *server.Object) uint32 {
	if target == nil {
		return 0
	}
	return target.Extent
}

// TranslatePoint shifts pos by (dx, dy) using the same float64 intermediate rounding as legacy.
func TranslatePoint(pos *types.Pointf, dx, dy int32) {
	pos.X = float32(float64(pos.X) + float64(dx))
	pos.Y = float32(float64(pos.Y) + float64(dy))
}

// SetRewardFlag sets flags[idx] = 1 when idx is within 1..len(flags)-1.
func SetRewardFlag(flags []byte, idx int) bool {
	if idx <= 0 || idx >= len(flags) {
		return false
	}
	flags[idx] = 1
	return true
}

// GeneratorScript returns a pointer to the edit-data handler slot at index, or nil.
func GeneratorScript(data *server.ObjectEditData, index int) *byte {
	if data == nil {
		return nil
	}
	return &data.Handlers[index][0]
}

func cStrLen(p unsafe.Pointer) int {
	if p == nil {
		return 0
	}
	b := (*byte)(p)
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(b), n)) != 0 {
		n++
	}
	return n
}

func cStrLenSlice(buf []byte) int {
	for i, c := range buf {
		if c == 0 {
			return i
		}
	}
	return len(buf)
}

func goStringSlice(buf []byte) string {
	return string(buf[:cStrLenSlice(buf)])
}

func copyZeroSlice(dst []byte, s string) {
	if len(dst) == 0 {
		return
	}
	n := copy(dst[:len(dst)-1], s)
	dst[n] = 0
}
