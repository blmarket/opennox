package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
)

func drawVpPtr(vp *noxrender.Viewport) *nox_draw_viewport_t {
	return (*nox_draw_viewport_t)(vp.C())
}

func drawDrPtr(dr *client.Drawable) *nox_drawable {
	return (*nox_drawable)(dr.C())
}

func drawVpI32(vp *noxrender.Viewport) int32 {
	return int32(uintptr(vp.C()))
}

func drawDrI32(dr *client.Drawable) int32 {
	return int32(uintptr(dr.C()))
}

func callDrawableDraw(vp unsafe.Pointer, dr *client.Drawable) int32 {
	if dr == nil {
		return 0
	}
	return int32(dr.CallDraw((*noxrender.Viewport)(vp)))
}

// Raw-word stores for uninitialized/legacy-backed Drawable slots (avoids Go write barrier
// inspecting garbage bytes in raw byte buffers; descriptors are permanent package globals).
func setDrawableDrawFuncRaw(dr *client.Drawable, fn *client.DrawFunc) {
	*(*uintptr)(unsafe.Pointer(&dr.DrawFuncPtr)) = uintptr(unsafe.Pointer(fn))
}

func setDrawableField115Raw(dr *client.Drawable, fn *client.ClientUpdateFunc) {
	*(*uintptr)(unsafe.Pointer(&dr.Field_115)) = uintptr(unsafe.Pointer(fn))
}

func setDrawableClientUpdateRaw(dr *client.Drawable, fn *client.ClientUpdateFunc) {
	*(*uintptr)(unsafe.Pointer(&dr.ClientUpdateFuncPtr)) = uintptr(unsafe.Pointer(fn))
}

// Canonical permanent descriptors for client.Drawable DrawFuncPtr / ObjectType.DrawFunc callbacks.
var (
	drawFuncStatic = client.NewDrawFunc("nox_thing_static_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_static_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncStaticRandom = client.NewDrawFunc("nox_thing_static_random_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_static_random_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncDoor = client.NewDrawFunc("nox_thing_door_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_door_draw((*uint32)(vp.C()), drawDrPtr(dr)))
	})
	drawFuncAnimate = client.NewDrawFunc("nox_thing_animate_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_animate_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncCondAnimate = client.NewDrawFunc("nox_thing_cond_animate_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_cond_animate_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncMonsterGen = client.NewDrawFunc("nox_thing_monster_gen_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_monster_gen_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncAnimateState = client.NewDrawFunc("nox_thing_animate_state_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return nox_thing_animate_state_draw(drawVpPtr(vp), drawDrPtr(dr))
	})
	drawFuncSlave = client.NewDrawFunc("nox_thing_slave_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_slave_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncTrigger = client.NewDrawFunc("nox_thing_trigger_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_trigger_draw(vp, drawDrPtr(dr)))
	})
	drawFuncPressurePlate = client.NewDrawFunc("nox_thing_pressure_plate_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_pressure_plate_draw(vp, drawDrPtr(dr)))
	})
	drawFuncLightning = client.NewDrawFunc("nox_thing_lightning_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_lightning_draw(vp, drawDrPtr(dr)))
	})
	drawFuncChainLightningBolt = client.NewDrawFunc("nox_thing_chain_lightning_bolt_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_chain_lightning_bolt_draw(vp, drawDrPtr(dr)))
	})
	drawFuncEnergyBolt = client.NewDrawFunc("nox_thing_energy_bolt_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_energy_bolt_draw(vp, drawDrPtr(dr)))
	})
	drawFuncGreenBolt = client.NewDrawFunc("nox_thing_green_bolt_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_green_bolt_draw(vp, drawDrPtr(dr)))
	})
	drawFuncPlasma = client.NewDrawFunc("nox_thing_plasma_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_plasma_draw((*int32)(vp.C()), drawDrPtr(dr)))
	})
	drawFuncYellowSpark = client.NewDrawFunc("nox_thing_yellow_spark_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_yellow_spark_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncRedSpark = client.NewDrawFunc("nox_thing_red_spark_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_red_spark_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncBlueSpark = client.NewDrawFunc("nox_thing_blue_spark_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_blue_spark_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncCyanSpark = client.NewDrawFunc("nox_thing_cyan_spark_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_cyan_spark_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncGreenSpark = client.NewDrawFunc("nox_thing_green_spark_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_green_spark_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncVioletSpark = client.NewDrawFunc("nox_thing_violet_spark_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_violet_spark_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncWhiteSpark = client.NewDrawFunc("nox_thing_white_spark_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_white_spark_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncBlueRainSpark = client.NewDrawFunc("nox_thing_blue_rain_spark_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_blue_rain_spark_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncDeathBallSpark = client.NewDrawFunc("nox_thing_death_ball_spark_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_death_ball_spark_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncPixie = client.NewDrawFunc("nox_thing_pixie_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_pixie_draw(vp, drawDrPtr(dr)))
	})
	drawFuncPixieDust = client.NewDrawFunc("nox_thing_pixie_dust_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_pixie_dust_draw(vp, drawDrPtr(dr)))
	})
	drawFuncParticle = client.NewDrawFunc("nox_thing_particle_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_particle_draw(drawVpI32(vp), drawDrPtr(dr)))
	})
	drawFuncBubble = client.NewDrawFunc("nox_thing_bubble_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_bubble_draw(vp, drawDrPtr(dr)))
	})
	drawFuncVortex = client.NewDrawFunc("nox_thing_vortex_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_vortex_draw((*int32)(vp.C()), drawDrPtr(dr)))
	})
	drawFuncBlackPowder = client.NewDrawFunc("nox_thing_black_powder_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_black_powder_draw((*uint32)(vp.C()), drawDrPtr(dr)))
	})
	drawFuncSpiderSpit = client.NewDrawFunc("nox_thing_spider_spit_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_spider_spit_draw((*uint32)(vp.C()), drawDrPtr(dr)))
	})
	drawFuncGlyph = client.NewDrawFunc("nox_thing_glyph_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_glyph_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncBoulder = client.NewDrawFunc("nox_thing_boulder_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_boulder_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncDrainMana = client.NewDrawFunc("nox_thing_drain_mana_draw", func(_ *noxrender.Viewport, _ *client.Drawable) int {
		return int(nox_thing_drain_mana_draw())
	})
	drawFuncGlowOrb = client.NewDrawFunc("nox_thing_glow_orb_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_glow_orb_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncGlowOrbMove = client.NewDrawFunc("nox_thing_glow_orb_move_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_glow_orb_move_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncMagic = client.NewDrawFunc("nox_thing_magic_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_magic_draw(vp, drawDrPtr(dr)))
	})
	drawFuncMagicMissile = client.NewDrawFunc("nox_thing_magic_missle_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_magic_missle_draw(vp, drawDrPtr(dr)))
	})
	drawFuncMagicTailLink = client.NewDrawFunc("nox_thing_magic_tail_link_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_magic_tail_link_draw(vp, drawDrPtr(dr)))
	})
	drawFuncMagicMissileTailLink = client.NewDrawFunc("nox_thing_magic_missle_tail_link_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_magic_missle_tail_link_draw(vp, drawDrPtr(dr)))
	})
	drawFuncMagicSparkle = client.NewDrawFunc("nox_thing_magic_sparkle_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_magic_sparkle_draw(vp, drawDrPtr(dr)))
	})
	drawFuncPlayerWaypoint = client.NewDrawFunc("nox_thing_player_waypoint_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_player_waypoint_draw(drawVpI32(vp), drawDrPtr(dr)))
	})
	drawFuncWeapon = client.NewDrawFunc("nox_thing_weapon_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_weapon_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncArmor = client.NewDrawFunc("nox_thing_armor_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_armor_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncWeaponAnimate = client.NewDrawFunc("nox_thing_weapon_animate_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_weapon_animate_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncArmorAnimate = client.NewDrawFunc("nox_thing_armor_animate_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_armor_animate_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncFlag = client.NewDrawFunc("nox_thing_flag_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_flag_draw((*int32)(vp.C()), drawDrPtr(dr)))
	})
	drawFuncBase = client.NewDrawFunc("nox_thing_base_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_base_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncSphericalShield = client.NewDrawFunc("nox_thing_spherical_shield_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_spherical_shield_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncSummonEffect = client.NewDrawFunc("nox_thing_summon_effect_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_summon_effect_draw((*int32)(vp.C()), drawDrPtr(dr)))
	})
	drawFuncUndeadKiller = client.NewDrawFunc("nox_thing_undead_killer_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_undead_killer_draw(vp, drawDrPtr(dr)))
	})
	drawFuncArrow = client.NewDrawFunc("nox_thing_arrow_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_arrow_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncWeakArrow = client.NewDrawFunc("nox_thing_weak_arrow_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_weak_arrow_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncArrowTailLink = client.NewDrawFunc("nox_thing_arrow_tail_link_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_arrow_tail_link_draw((*uint32)(vp.C()), drawDrPtr(dr)))
	})
	drawFuncWeakArrowTailLink = client.NewDrawFunc("nox_thing_weak_arrow_tail_link_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_weak_arrow_tail_link_draw((*uint32)(vp.C()), drawDrPtr(dr)))
	})
	drawFuncBlueRain = client.NewDrawFunc("nox_thing_blue_rain_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_blue_rain_draw(vp, drawDrPtr(dr)))
	})
	drawFuncLevelUp = client.NewDrawFunc("nox_thing_levelup_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_levelup_draw(vp, drawDrPtr(dr)))
	})
	drawFuncOblivionUp = client.NewDrawFunc("nox_thing_oblivion_up_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_oblivion_up_draw(vp, drawDrPtr(dr)))
	})
	drawFuncRainOrb = client.NewDrawFunc("nox_thing_rain_orb_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_rain_orb_draw(vp, drawDrPtr(dr)))
	})
	drawFuncHarpoon = client.NewDrawFunc("nox_thing_harpoon_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_harpoon_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncHarpoonRope = client.NewDrawFunc("nox_thing_harpoon_rope_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_harpoon_rope_draw(vp, drawDrPtr(dr)))
	})
	drawFuncMonster = client.NewDrawFunc("nox_thing_monster_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return nox_thing_monster_draw(drawVpPtr(vp), drawDrPtr(dr))
	})
	drawFuncMaiden = client.NewDrawFunc("nox_thing_maiden_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_thing_maiden_draw(drawVpPtr(vp), drawDrPtr(dr)))
	})
	drawFuncPlayer = client.NewDrawFunc("nox_thing_player_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return nox_thing_player_draw(drawVpPtr(vp), drawDrPtr(dr))
	})
	drawFuncVectorAnimate = client.NewDrawFunc("nox_thing_vector_animate_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return nox_thing_vector_animate_draw(drawVpPtr(vp), drawDrPtr(dr))
	})
	drawFuncReleasedSoul = client.NewDrawFunc("nox_thing_released_soul_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return nox_thing_released_soul_draw(drawVpPtr(vp), drawDrPtr(dr))
	})
	drawFuncDebug = client.NewDrawFunc("nox_thing_debug_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return nox_thing_debug_draw(drawVpPtr(vp), drawDrPtr(dr))
	})
	drawFuncNPC = client.NewDrawFunc("nox_thing_npc_draw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return nox_thing_npc_draw(drawVpPtr(vp), drawDrPtr(dr))
	})
)

// Canonical permanent descriptors for client.Drawable ClientUpdateFuncPtr / Field_115 callbacks.
var (
	clientUpdateFuncColorlight = client.NewClientUpdateFunc("nox_xxx_updDrawColorlight_4CE390", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_updDrawColorlight_4CE390(vp, drawDrI32(dr)))
	})
	clientUpdateFuncCloud = client.NewClientUpdateFunc("nox_xxx_updDrawCloud_4CE1D0", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_updDrawCloud_4CE1D0(drawVpI32(vp), dr))
	})
	clientUpdateFuncSub4CE360 = client.NewClientUpdateFunc("sub_4CE360", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CE360(drawVpI32(vp), dr))
	})
	clientUpdateFuncDBall = client.NewClientUpdateFunc("nox_xxx_updDrawDBall_4CDF80", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_updDrawDBall_4CDF80(drawVpI32(vp), dr))
	})
	clientUpdateFuncSub4CE0A0 = client.NewClientUpdateFunc("sub_4CE0A0", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CE0A0(drawVpI32(vp), dr))
	})
	clientUpdateFuncDBallCharge = client.NewClientUpdateFunc("nox_xxx_updDrawDBallCharge_4CE0C0", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_updDrawDBallCharge_4CE0C0(drawVpI32(vp), dr))
	})
	clientUpdateFuncMagic = client.NewClientUpdateFunc("nox_xxx_updDrawMagic_4CDD80", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		nox_xxx_updDrawMagic_4CDD80(drawVpI32(vp), dr)
		return 0
	})
	clientUpdateFuncSparkleTrail = client.NewClientUpdateFunc("nox_xxx_updDrawSparkleTrail_4CDBF0", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_updDrawSparkleTrail_4CDBF0(drawVpI32(vp), dr))
	})
	clientUpdateFuncMagicMissile = client.NewClientUpdateFunc("nox_xxx_updDrawMagicMissile_4CD9E0", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_updDrawMagicMissile_4CD9E0(drawVpI32(vp), dr))
	})
	clientUpdateFuncTeleportWake = client.NewClientUpdateFunc("nox_xxx_updDrawTeleportWake_4CD8D0", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_updDrawTeleportWake_4CD8D0(drawVpI32(vp), dr))
	})
	clientUpdateFuncSub4CD690 = client.NewClientUpdateFunc("sub_4CD690", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CD690(vp, dr))
	})
	clientUpdateFuncSub4CD450 = client.NewClientUpdateFunc("sub_4CD450", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CD450(vp, dr))
	})
	clientUpdateFuncSub4CD400 = client.NewClientUpdateFunc("sub_4CD400", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CD400(vp, dr))
	})
	clientUpdateFuncSub4CCE70 = client.NewClientUpdateFunc("sub_4CCE70", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CCE70(drawVpI32(vp), (*uint32)(dr.C())))
	})
	clientUpdateFuncSub4CD090 = client.NewClientUpdateFunc("sub_4CD090", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CD090(drawVpI32(vp), (*uint32)(dr.C())))
	})
	clientUpdateFuncSub4CD0C0 = client.NewClientUpdateFunc("sub_4CD0C0", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CD0C0(drawVpI32(vp), (*uint32)(dr.C())))
	})
	clientUpdateFuncSub4CD0F0 = client.NewClientUpdateFunc("sub_4CD0F0", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CD0F0(drawVpI32(vp), (*uint32)(dr.C())))
	})
	clientUpdateFuncSub4CD120 = client.NewClientUpdateFunc("sub_4CD120", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CD120(drawVpI32(vp), (*uint32)(dr.C())))
	})
	clientUpdateFuncFist = client.NewClientUpdateFunc("nox_xxx_updDrawFist_4CCDB0", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_updDrawFist_4CCDB0(drawVpI32(vp), dr))
	})
	clientUpdateFuncSub4CCD00 = client.NewClientUpdateFunc("sub_4CCD00", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CCD00(drawVpI32(vp), dr))
	})
	clientUpdateFuncUndeadKiller = client.NewClientUpdateFunc("nox_xxx_updDrawUndeadKiller_4CCCF0", func(_ *noxrender.Viewport, _ *client.Drawable) int {
		return int(nox_xxx_updDrawUndeadKiller_4CCCF0())
	})
	clientUpdateFuncManabombCharge = client.NewClientUpdateFunc("nox_xxx_updDrawManabombCharge_4CCAC0", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_updDrawManabombCharge_4CCAC0(drawVpI32(vp), dr))
	})
	clientUpdateFuncVortexSource = client.NewClientUpdateFunc("nox_xxx_updDrawVortexSource_4CC950", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_updDrawVortexSource_4CC950(drawVpI32(vp), dr))
	})
	clientUpdateFuncSub4CA650 = client.NewClientUpdateFunc("sub_4CA650", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CA650(drawVpI32(vp), drawDrI32(dr)))
	})
	clientUpdateFuncMonsterGen = client.NewClientUpdateFunc("nox_xxx_updDrawMonsterGen_4BC920", func(_ *noxrender.Viewport, _ *client.Drawable) int {
		return int(nox_xxx_updDrawMonsterGen_4BC920())
	})
	clientUpdateFuncSub4CA720 = client.NewClientUpdateFunc("sub_4CA720", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CA720(drawVpI32(vp), drawDrI32(dr)))
	})
	clientUpdateFuncSub4CE340 = client.NewClientUpdateFunc("sub_4CE340", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(sub_4CE340(drawVpI32(vp), drawDrI32(dr)))
	})
	clientUpdateFuncSprite4CA540 = client.NewClientUpdateFunc("nox_xxx_sprite_4CA540", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return int(nox_xxx_sprite_4CA540(vp, drawDrI32(dr)))
	})
)

func init() {
	client.RegisterDraw("StaticDraw", drawFuncStatic, 1, wrapDrawParse(nox_things_static_draw_parse))
	client.RegisterDraw("StaticRandomDraw", drawFuncStaticRandom, 2, wrapDrawParse(nox_things_static_random_draw_parse))
	client.RegisterDraw("DoorDraw", drawFuncDoor, 2, wrapDrawParse(nox_things_door_draw_parse))
	client.RegisterDraw("AnimateDraw", drawFuncAnimate, 3, wrapDrawParse(nox_things_animate_draw_parse))
	client.RegisterDraw("ConditionalAnimateDraw", drawFuncCondAnimate, 4, wrapDrawParse(nox_things_cond_animate_draw_parse))
	client.RegisterDraw("MonsterGeneratorDraw", drawFuncMonsterGen, 4, wrapDrawParse(nox_things_cond_animate_draw_parse))
	client.RegisterDraw("AnimateStateDraw", drawFuncAnimateState, 8, wrapDrawParse(nox_things_animate_state_draw_parse))
	client.RegisterDraw("SlaveDraw", drawFuncSlave, 2, wrapDrawParse(nox_things_slave_draw_parse))
	client.RegisterDraw("TriggerDraw", drawFuncTrigger, 0, nil)
	client.RegisterDraw("PressurePlateDraw", drawFuncPressurePlate, 0, nil)
	client.RegisterDraw("LightningDraw", drawFuncLightning, 0, nil)
	client.RegisterDraw("ChainLightningBoltDraw", drawFuncChainLightningBolt, 0, nil)
	client.RegisterDraw("EnergyBoltDraw", drawFuncEnergyBolt, 0, nil)
	client.RegisterDraw("GreenBoltDraw", drawFuncGreenBolt, 0, nil)
	client.RegisterDraw("PlasmaDraw", drawFuncPlasma, 0, nil)
	client.RegisterDraw("YellowSparkDraw", drawFuncYellowSpark, 0, nil)
	client.RegisterDraw("RedSparkDraw", drawFuncRedSpark, 0, nil)
	client.RegisterDraw("BlueSparkDraw", drawFuncBlueSpark, 0, nil)
	client.RegisterDraw("CyanSparkDraw", drawFuncCyanSpark, 0, nil)
	client.RegisterDraw("GreenSparkDraw", drawFuncGreenSpark, 0, nil)
	client.RegisterDraw("VioletSparkDraw", drawFuncVioletSpark, 0, nil)
	client.RegisterDraw("WhiteSparkDraw", drawFuncWhiteSpark, 0, nil)
	client.RegisterDraw("BlueRainSparkDraw", drawFuncBlueRainSpark, 0, nil)
	client.RegisterDraw("DeathBallSparkDraw", drawFuncDeathBallSpark, 0, nil)
	client.RegisterDraw("PixieDraw", drawFuncPixie, 0, nil)
	client.RegisterDraw("PixieDustDraw", drawFuncPixieDust, 0, nil)
	client.RegisterDraw("ParticleDraw", drawFuncParticle, 0, nil)
	client.RegisterDraw("BubbleDraw", drawFuncBubble, 0, nil)
	client.RegisterDraw("VortexDraw", drawFuncVortex, 0, nil)
	client.RegisterDraw("BlackPowderDraw", drawFuncBlackPowder, 0, nil)
	client.RegisterDraw("SpiderSpitDraw", drawFuncSpiderSpit, 0, nil)
	client.RegisterDraw("GlyphDraw", drawFuncGlyph, 3, wrapDrawParse(nox_things_animate_draw_parse))
	client.RegisterDraw("BoulderDraw", drawFuncBoulder, 2, wrapDrawParse(nox_things_slave_draw_parse))
	client.RegisterDraw("DrainManaDraw", drawFuncDrainMana, 0, nil)
	client.RegisterDraw("GlowOrbDraw", drawFuncGlowOrb, 0, nil)
	client.RegisterDraw("GlowOrbMoveDraw", drawFuncGlowOrbMove, 0, nil)
	client.RegisterDraw("MagicDraw", drawFuncMagic, 0, nil)
	client.RegisterDraw("MagicMissileDraw", drawFuncMagicMissile, 0, nil)
	client.RegisterDraw("MagicTailLinkDraw", drawFuncMagicTailLink, 0, nil)
	client.RegisterDraw("MagicMissileTailLinkDraw", drawFuncMagicMissileTailLink, 0, nil)
	client.RegisterDraw("MagicSparkleDraw", drawFuncMagicSparkle, 0, nil)
	client.RegisterDraw("PlayerWaypointDraw", drawFuncPlayerWaypoint, 0, nil)
	client.RegisterDraw("WeaponDraw", drawFuncWeapon, 1, wrapDrawParse(nox_things_static_draw_parse))
	client.RegisterDraw("ArmorDraw", drawFuncArmor, 1, wrapDrawParse(nox_things_static_draw_parse))
	client.RegisterDraw("WeaponAnimateDraw", drawFuncWeaponAnimate, 3, wrapDrawParse(nox_things_animate_draw_parse))
	client.RegisterDraw("ArmorAnimateDraw", drawFuncArmorAnimate, 3, wrapDrawParse(nox_things_animate_draw_parse))
	client.RegisterDraw("FlagDraw", drawFuncFlag, 3, wrapDrawParse(nox_things_animate_draw_parse))
	client.RegisterDraw("BaseDraw", drawFuncBase, 1, wrapDrawParse(nox_things_static_draw_parse))
	client.RegisterDraw("SphericalShieldDraw", drawFuncSphericalShield, 3, wrapDrawParse(nox_things_animate_draw_parse))
	client.RegisterDraw("SummonEffectDraw", drawFuncSummonEffect, 3, wrapDrawParse(nox_things_animate_draw_parse))
	client.RegisterDraw("UndeadKillerDraw", drawFuncUndeadKiller, 0, nil)
	client.RegisterDraw("ArrowDraw", drawFuncArrow, 2, wrapDrawParse(nox_things_slave_draw_parse))
	client.RegisterDraw("WeakArrowDraw", drawFuncWeakArrow, 2, wrapDrawParse(nox_things_slave_draw_parse))
	client.RegisterDraw("ArrowTailLinkDraw", drawFuncArrowTailLink, 0, nil)
	client.RegisterDraw("WeakArrowTailLinkDraw", drawFuncWeakArrowTailLink, 0, nil)
	client.RegisterDraw("BlueRainDraw", drawFuncBlueRain, 0, nil)
	client.RegisterDraw("LevelUpDraw", drawFuncLevelUp, 0, nil)
	client.RegisterDraw("OblivionUpDraw", drawFuncOblivionUp, 0, nil)
	client.RegisterDraw("RainOrbDraw", drawFuncRainOrb, 0, nil)
	client.RegisterDraw("HarpoonDraw", drawFuncHarpoon, 2, wrapDrawParse(nox_things_slave_draw_parse))
	client.RegisterDraw("HarpoonRopeDraw", drawFuncHarpoonRope, 0, nil)
}

var (
	Nox_thing_debug_draw          func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_monster_draw        func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_vector_animate_draw func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_animate_state_draw  func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_player_draw         func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_npc_draw            func(vp *noxrender.Viewport, dr *client.Drawable) int
)

func wrapDrawParse(fnc func(obj *nox_thing, f *nox_memfile, attr *int8) bool) client.ThingFieldFunc {
	return func(typ *client.ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		StrNCopyBytes(buf, str)
		_ = fnc((*nox_thing)(typ.C()), (*nox_memfile)(f.C()), (*int8)(unsafe.Pointer(&buf[0])))
		return nil
	}
}

func nox_thing_debug_draw(cvp *nox_draw_viewport_t, cdr *nox_drawable) int {
	return Nox_thing_debug_draw(asViewport(cvp), asDrawable(cdr))
}

func nox_thing_monster_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int {
	return Nox_thing_monster_draw(asViewport(vp), asDrawable(dr))
}

func nox_thing_vector_animate_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int {
	return Nox_thing_vector_animate_draw(asViewport(vp), asDrawable(dr))
}

func nox_thing_released_soul_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int {
	return Nox_thing_vector_animate_draw(asViewport(vp), asDrawable(dr))
}

func nox_thing_animate_state_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int {
	return Nox_thing_animate_state_draw(asViewport(vp), asDrawable(dr))
}

func nox_thing_player_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int {
	return Nox_thing_player_draw(asViewport(vp), asDrawable(dr))
}

func nox_thing_npc_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int {
	return Nox_thing_npc_draw(asViewport(vp), asDrawable(dr))
}

func Nox_xxx_drawObject_4C4770_draw(vp *noxrender.Viewport, dr *client.Drawable, img noxrender.ImageHandle) {
	nox_xxx_drawObject_4C4770_draw((*nox_draw_viewport_t)(vp.C()), (*nox_drawable)(dr.C()), unsafe.Pointer(img))
}
func Sub_495180(id int) (cur, max int, alt, ok bool) {
	var (
		curV, maxV uint16
		altV       uint8
	)
	ok = sub_495180(int32(id), &curV, &maxV, &altV) != 0
	return int(curV), int(maxV), altV != 0, ok
}

func Get_nox_thing_static_random_draw() *client.DrawFunc {
	return drawFuncStaticRandom
}
func Get_nox_thing_red_spark_draw() *client.DrawFunc {
	return drawFuncRedSpark
}
func Get_nox_thing_blue_spark_draw() *client.DrawFunc {
	return drawFuncBlueSpark
}
func Get_nox_thing_yellow_spark_draw() *client.DrawFunc {
	return drawFuncYellowSpark
}
func Get_nox_thing_green_spark_draw() *client.DrawFunc {
	return drawFuncGreenSpark
}
func Get_nox_thing_cyan_spark_draw() *client.DrawFunc {
	return drawFuncCyanSpark
}
func Get_nox_thing_monster_draw() *client.DrawFunc {
	return drawFuncMonster
}
func Get_nox_thing_maiden_draw() *client.DrawFunc {
	return drawFuncMaiden
}
func Get_nox_thing_player_draw() *client.DrawFunc {
	return drawFuncPlayer
}
func Get_nox_thing_animate_draw() *client.DrawFunc {
	return drawFuncAnimate
}
func Get_nox_thing_vector_animate_draw() *client.DrawFunc {
	return drawFuncVectorAnimate
}
func Get_nox_thing_released_soul_draw() *client.DrawFunc {
	return drawFuncReleasedSoul
}
func Get_nox_thing_debug_draw() *client.DrawFunc {
	return drawFuncDebug
}
func Get_nox_thing_npc_draw() *client.DrawFunc {
	return drawFuncNPC
}
