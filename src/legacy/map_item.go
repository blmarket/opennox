package legacy

import "github.com/opennox/opennox/v1/server"

type mapWeaponUse struct {
	_              [108]byte
	Current, Limit byte
	_              [2]byte
	Value          int32
}

func (w *mapWeaponUse) restore(current, limit byte, value int32, restricted bool) {
	if restricted && (current > w.Limit || limit != w.Limit || value < 0 || value > w.Value) {
		w.Current, w.Value = 0, 0
		return
	}
	w.Current, w.Limit, w.Value = current, limit, value
}

type mapAmmoUse struct{ Field0, Field1, Field2 byte }
type mapItemUpdate struct{ Field0, Field4 uint32 }
type rewardMarkerInit struct {
	Field0, Field4                                             uint32
	Spells                                                     [137]byte
	Abilities                                                  [6]byte
	Guides                                                     [41]byte
	Field192, Field196, Field200, Field204, Field208, Field212 uint32
	Flags                                                      byte
}

func setRewardFlag(flags []byte, idx int) bool {
	if idx <= 0 || idx >= len(flags) {
		return false
	}
	flags[idx] = 1
	return true
}
func generatorScript(data *server.ObjectEditData, index int) *byte {
	if data == nil {
		return nil
	}
	return &data.Handlers[index][0]
}
