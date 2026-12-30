package legacy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func TestDrawableFuncptrDescriptors(t *testing.T) {
	var dr client.Drawable
	if got := unsafe.Offsetof(dr.DrawFuncPtr); got != 300 {
		t.Fatalf("Drawable.DrawFuncPtr offset = %d, want 300", got)
	}
	if got := unsafe.Offsetof(dr.Field_115); got != 460 {
		t.Fatalf("Drawable.Field_115 offset = %d, want 460", got)
	}
	if got := unsafe.Offsetof(dr.ClientUpdateFuncPtr); got != 464 {
		t.Fatalf("Drawable.ClientUpdateFuncPtr offset = %d, want 464", got)
	}
	var typ client.ObjectType
	if got := unsafe.Offsetof(typ.DrawFunc); got != 88 {
		t.Fatalf("client.ObjectType.DrawFunc offset = %d, want 88", got)
	}
	if got := unsafe.Offsetof(typ.ClientUpdate); got != 100 {
		t.Fatalf("client.ObjectType.ClientUpdate offset = %d, want 100", got)
	}

	draws := []*client.DrawFunc{
		drawFuncStatic, drawFuncStaticRandom, drawFuncDoor, drawFuncAnimate,
		drawFuncCondAnimate, drawFuncMonsterGen, drawFuncAnimateState, drawFuncSlave,
		drawFuncTrigger, drawFuncPressurePlate, drawFuncLightning, drawFuncChainLightningBolt,
		drawFuncEnergyBolt, drawFuncGreenBolt, drawFuncPlasma, drawFuncYellowSpark,
		drawFuncRedSpark, drawFuncBlueSpark, drawFuncCyanSpark, drawFuncGreenSpark,
		drawFuncVioletSpark, drawFuncWhiteSpark, drawFuncBlueRainSpark, drawFuncDeathBallSpark,
		drawFuncPixie, drawFuncPixieDust, drawFuncParticle, drawFuncBubble,
		drawFuncVortex, drawFuncBlackPowder, drawFuncSpiderSpit, drawFuncGlyph,
		drawFuncBoulder, drawFuncDrainMana, drawFuncGlowOrb, drawFuncGlowOrbMove,
		drawFuncMagic, drawFuncMagicMissile, drawFuncMagicTailLink, drawFuncMagicMissileTailLink,
		drawFuncMagicSparkle, drawFuncPlayerWaypoint, drawFuncWeapon, drawFuncArmor,
		drawFuncWeaponAnimate, drawFuncArmorAnimate, drawFuncFlag, drawFuncBase,
		drawFuncSphericalShield, drawFuncSummonEffect, drawFuncUndeadKiller, drawFuncArrow,
		drawFuncWeakArrow, drawFuncArrowTailLink, drawFuncWeakArrowTailLink, drawFuncBlueRain,
		drawFuncLevelUp, drawFuncOblivionUp, drawFuncRainOrb, drawFuncHarpoon,
		drawFuncHarpoonRope, drawFuncMonster, drawFuncMaiden, drawFuncPlayer,
		drawFuncVectorAnimate, drawFuncReleasedSoul, drawFuncDebug, drawFuncNPC,
	}
	updates := []*client.ClientUpdateFunc{
		clientUpdateFuncColorlight, clientUpdateFuncCloud, clientUpdateFuncSub4CE360,
		clientUpdateFuncDBall, clientUpdateFuncSub4CE0A0, clientUpdateFuncDBallCharge,
		clientUpdateFuncMagic, clientUpdateFuncSparkleTrail, clientUpdateFuncMagicMissile,
		clientUpdateFuncTeleportWake, clientUpdateFuncSub4CD690, clientUpdateFuncSub4CD450,
		clientUpdateFuncSub4CD400, clientUpdateFuncSub4CCE70, clientUpdateFuncSub4CD090,
		clientUpdateFuncSub4CD0C0, clientUpdateFuncSub4CD0F0, clientUpdateFuncSub4CD120,
		clientUpdateFuncFist, clientUpdateFuncSub4CCD00, clientUpdateFuncUndeadKiller,
		clientUpdateFuncManabombCharge, clientUpdateFuncVortexSource, clientUpdateFuncSub4CA650,
		clientUpdateFuncMonsterGen, clientUpdateFuncSub4CA720, clientUpdateFuncSub4CE340,
		clientUpdateFuncSprite4CA540,
	}

	seen := make(map[unsafe.Pointer]string)
	for _, d := range draws {
		p := unsafe.Pointer(d)
		if p == nil {
			t.Fatal("nil DrawFunc descriptor")
		}
		if prev, ok := seen[p]; ok {
			t.Fatalf("duplicate descriptor %p for %s and %s", p, prev, d.Name())
		}
		seen[p] = d.Name()
	}
	for _, u := range updates {
		p := unsafe.Pointer(u)
		if p == nil {
			t.Fatal("nil ClientUpdateFunc descriptor")
		}
		if prev, ok := seen[p]; ok {
			t.Fatalf("duplicate descriptor %p for %s and %s", p, prev, u.Name())
		}
		seen[p] = u.Name()
	}
	if len(seen) != 96 {
		t.Fatalf("expected 96 unique drawable descriptors, got %d", len(seen))
	}

	dr.DrawFuncPtr = drawFuncStatic
	dr.Field_115 = clientUpdateFuncSprite4CA540
	dr.ClientUpdateFuncPtr = clientUpdateFuncSub4CA720
	runtime.GC()
	if dr.DrawFuncPtr != drawFuncStatic || dr.Field_115 != clientUpdateFuncSprite4CA540 || dr.ClientUpdateFuncPtr != clientUpdateFuncSub4CA720 {
		t.Fatal("Drawable descriptor identity lost across GC")
	}
}
