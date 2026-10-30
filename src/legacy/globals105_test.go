package legacy

import (
	"testing"

	"github.com/stretchr/testify/require"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// Unit tests of C functions of the flags of the weapons and armor of respawns (of the types
// allowed). The expected values are those of the original C code.

func TestRespawnWeaponFlags(t *testing.T) {
	s := newTestServer(t)
	// (The types of the bits of the flags, in the tables of the weapons and armor of the host.)
	names := []string{"StreetShirt", "StreetPants", "StreetSneakers", "StaffWooden", "WizardRobe", "Sword", "Longsword", "WoodenShield"}
	setTestTypes(t, s, names...)
	setGameFlags(t, noxflags.GameHost)
	s.Nox_xxx_equipWeapon_4157C0()
	s.Nox_xxx_equipArmor_415AB0()
	var res []any
	for seed := uint64(0); seed < 300; seed++ {
		r := newTestRand(seed)
		for _, n := range names {
			s.Types.ByID(n).SetAllowed(r.IntN(2) == 0)
		}
		res = append(res, ctest_nox_xxx_getRespawnWeaponFlags_4EF580())
	}
	require.Equal(t, "84f97382f7231f11f989f3128cca1c729a84eaa0", hashResults(res...))
}
