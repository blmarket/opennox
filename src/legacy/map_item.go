package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/xfer"
)

type mapWeaponUse = xfer.WeaponUse
type mapAmmoUse = xfer.AmmoUse
type mapItemUpdate = xfer.ItemUpdate
type rewardMarkerInit = xfer.RewardMarkerInit

func setRewardFlag(flags []byte, idx int) bool {
	return xfer.SetRewardFlag(flags, idx)
}

func generatorScript(data *server.ObjectEditData, index int) *byte {
	return xfer.GeneratorScript(data, index)
}
