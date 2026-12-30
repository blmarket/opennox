package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestCollideDescriptorsUnique(t *testing.T) {
	collides := []*server.CollideFunc{
		collideFuncDefault,
		collideFuncMonster,
		collideFuncPlayer,
		collideFuncProjectile,
		collideFuncProjectileSpark,
		collideFuncDoor,
		collideFuncPickup,
		collideFuncExit,
		collideFuncDamage,
		collideFuncManaDrain,
		collideFuncBomb,
		collideFuncSparkExplosion,
		collideFuncChest,
		collideFuncWallReflect,
		collideFuncWallReflectSpark,
		collideFuncPixie,
		collideFuncOwn,
		collideFuncSpark,
		collideFuncBarrel,
		collideFuncAudioEvent,
		collideFuncTrigger,
		collideFuncTeleport,
		collideFuncAwardSpell,
		collideFuncDie,
		collideFuncGlyph,
		collideFuncSpellProjectile,
		collideFuncBoom,
		collideFuncSign,
		collideFuncPentagram,
		collideFuncSpiderSpit,
		collideFuncDeathBall,
		collideFuncDeathBallFragment,
		collideFuncFist,
		collideFuncTeleportWake,
		collideFuncFlag,
		collideFuncChakramInMotion,
		collideFuncArrow,
		collideFuncMonsterArrow,
		collideFuncBearTrap,
		collideFuncPoisonGasTrap,
		collideFuncTrapDoor,
		collideFuncBall,
		collideFuncHomeBase,
		collideFuncCrown,
		collideFuncUndeadKiller,
		collideFuncYellowStarShot,
		collideFuncMimic,
		collideFuncHarpoon,
		collideFuncMonsterGen,
		collideFuncSoulGate,
		collideFuncAnkh,
	}
	if len(collides) != 51 {
		t.Fatalf("expected 51 collide descriptors, got %d", len(collides))
	}
	seenPtr := make(map[*server.CollideFunc]string, len(collides))
	seenName := make(map[string]*server.CollideFunc, len(collides))
	for _, d := range collides {
		if d == nil || d.Name() == "" {
			t.Fatalf("invalid collide descriptor: %v", d)
		}
		if prev, ok := seenPtr[d]; ok {
			t.Fatalf("duplicate collide descriptor %p for %q and %q", d, prev, d.Name())
		}
		if prev, ok := seenName[d.Name()]; ok {
			t.Fatalf("duplicate collide name %q for %p and %p", d.Name(), prev, d)
		}
		seenPtr[d] = d.Name()
		seenName[d.Name()] = d
	}
}
