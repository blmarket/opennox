package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestXferDescriptorsUnique(t *testing.T) {
	xfers := []*server.XferFunc{
		xferFuncDefault,
		xferFuncSpellPagePedestal,
		xferFuncSpellReward,
		xferFuncAbilityReward,
		xferFuncFieldGuide,
		xferFuncReadable,
		xferFuncExit,
		xferFuncDoor,
		xferFuncTrigger,
		xferFuncMonster,
		xferFuncHole,
		xferFuncTransporter,
		xferFuncElevator,
		xferFuncElevatorShaft,
		xferFuncMover,
		xferFuncGlyph,
		xferFuncInvLight,
		xferFuncSentry,
		xferFuncWeapon,
		xferFuncArmor,
		xferFuncTeam,
		xferFuncGold,
		xferFuncAmmo,
		xferFuncNPC,
		xferFuncObelisk,
		xferFuncToxicCloud,
		xferFuncMonsterGen,
		xferFuncRewardMarker,
	}
	if len(xfers) != 28 {
		t.Fatalf("expected 28 xfer descriptors, got %d", len(xfers))
	}
	seenPtr := make(map[*server.XferFunc]string, len(xfers))
	seenName := make(map[string]*server.XferFunc, len(xfers))
	for _, d := range xfers {
		if d == nil || d.Name() == "" {
			t.Fatalf("invalid xfer descriptor: %v", d)
		}
		if prev, ok := seenPtr[d]; ok {
			t.Fatalf("duplicate xfer descriptor %p for %q and %q", d, prev, d.Name())
		}
		if prev, ok := seenName[d.Name()]; ok {
			t.Fatalf("duplicate xfer name %q for %p and %p", d.Name(), prev, d)
		}
		seenPtr[d] = d.Name()
		seenName[d.Name()] = d
	}
	if server.DefaultXfer != xferFuncDefault ||
		Get_nox_xxx_XFerDefault_4F49A0() != xferFuncDefault ||
		Get_nox_xxx_XFerInvLight_4F5AA0() != xferFuncInvLight ||
		Get_nox_xxx_XFerFieldGuide_4F6390() != xferFuncFieldGuide ||
		Get_nox_xxx_XFerAbilityReward_4F6240() != xferFuncAbilityReward {
		t.Fatalf("xfer getter/default identity mismatch")
	}
}
