package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

func init() {
	client.RegisterDraw("StaticDraw", cptr_nox_thing_static_draw, 1, wrapDrawParseC(cptr_nox_things_static_draw_parse))
	client.RegisterDraw("StaticRandomDraw", cptr_nox_thing_static_random_draw, 2, wrapDrawParseC(cptr_nox_things_static_random_draw_parse))
	client.RegisterDraw("DoorDraw", cptr_nox_thing_door_draw, 2, wrapDrawParseC(cptr_nox_things_door_draw_parse))
	client.RegisterDraw("AnimateDraw", cptr_nox_thing_animate_draw, 3, wrapDrawParseC(cptr_nox_things_animate_draw_parse))
	client.RegisterDraw("ConditionalAnimateDraw", cptr_nox_thing_cond_animate_draw, 4, wrapDrawParseC(cptr_nox_things_cond_animate_draw_parse))
	client.RegisterDraw("MonsterGeneratorDraw", cptr_nox_thing_monster_gen_draw, 4, wrapDrawParseC(cptr_nox_things_cond_animate_draw_parse))
	client.RegisterDraw("AnimateStateDraw", cptr_nox_thing_animate_state_draw, 8, wrapDrawParseC(cptr_nox_things_animate_state_draw_parse))
	client.RegisterDraw("SlaveDraw", cptr_nox_thing_slave_draw, 2, wrapDrawParseC(cptr_nox_things_slave_draw_parse))
	client.RegisterDraw("TriggerDraw", cptr_nox_thing_trigger_draw, 0, nil)
	client.RegisterDraw("PressurePlateDraw", cptr_nox_thing_pressure_plate_draw, 0, nil)
	client.RegisterDraw("LightningDraw", cptr_nox_thing_lightning_draw, 0, nil)
	client.RegisterDraw("ChainLightningBoltDraw", cptr_nox_thing_chain_lightning_bolt_draw, 0, nil)
	client.RegisterDraw("EnergyBoltDraw", cptr_nox_thing_energy_bolt_draw, 0, nil)
	client.RegisterDraw("GreenBoltDraw", cptr_nox_thing_green_bolt_draw, 0, nil)
	client.RegisterDraw("PlasmaDraw", cptr_nox_thing_plasma_draw, 0, nil)
	client.RegisterDraw("YellowSparkDraw", cptr_nox_thing_yellow_spark_draw, 0, nil)
	client.RegisterDraw("RedSparkDraw", cptr_nox_thing_red_spark_draw, 0, nil)
	client.RegisterDraw("BlueSparkDraw", cptr_nox_thing_blue_spark_draw, 0, nil)
	client.RegisterDraw("CyanSparkDraw", cptr_nox_thing_cyan_spark_draw, 0, nil)
	client.RegisterDraw("GreenSparkDraw", cptr_nox_thing_green_spark_draw, 0, nil)
	client.RegisterDraw("VioletSparkDraw", cptr_nox_thing_violet_spark_draw, 0, nil)
	client.RegisterDraw("WhiteSparkDraw", cptr_nox_thing_white_spark_draw, 0, nil)
	client.RegisterDraw("BlueRainSparkDraw", cptr_nox_thing_blue_rain_spark_draw, 0, nil)
	client.RegisterDraw("DeathBallSparkDraw", cptr_nox_thing_death_ball_spark_draw, 0, nil)
	client.RegisterDraw("PixieDraw", cptr_nox_thing_pixie_draw, 0, nil)
	client.RegisterDraw("PixieDustDraw", cptr_nox_thing_pixie_dust_draw, 0, nil)
	client.RegisterDraw("ParticleDraw", cptr_nox_thing_particle_draw, 0, nil)
	client.RegisterDraw("BubbleDraw", cptr_nox_thing_bubble_draw, 0, nil)
	client.RegisterDraw("VortexDraw", cptr_nox_thing_vortex_draw, 0, nil)
	client.RegisterDraw("BlackPowderDraw", cptr_nox_thing_black_powder_draw, 0, nil)
	client.RegisterDraw("SpiderSpitDraw", cptr_nox_thing_spider_spit_draw, 0, nil)
	client.RegisterDraw("GlyphDraw", cptr_nox_thing_glyph_draw, 3, wrapDrawParseC(cptr_nox_things_animate_draw_parse))
	client.RegisterDraw("BoulderDraw", cptr_nox_thing_boulder_draw, 2, wrapDrawParseC(cptr_nox_things_slave_draw_parse))
	client.RegisterDraw("DrainManaDraw", cptr_nox_thing_drain_mana_draw, 0, nil)
	client.RegisterDraw("GlowOrbDraw", cptr_nox_thing_glow_orb_draw, 0, nil)
	client.RegisterDraw("GlowOrbMoveDraw", cptr_nox_thing_glow_orb_move_draw, 0, nil)
	client.RegisterDraw("MagicDraw", cptr_nox_thing_magic_draw, 0, nil)
	client.RegisterDraw("MagicMissileDraw", cptr_nox_thing_magic_missle_draw, 0, nil)
	client.RegisterDraw("MagicTailLinkDraw", cptr_nox_thing_magic_tail_link_draw, 0, nil)
	client.RegisterDraw("MagicMissileTailLinkDraw", cptr_nox_thing_magic_missle_tail_link_draw, 0, nil)
	client.RegisterDraw("MagicSparkleDraw", cptr_nox_thing_magic_sparkle_draw, 0, nil)
	client.RegisterDraw("PlayerWaypointDraw", cptr_nox_thing_player_waypoint_draw, 0, nil)
	client.RegisterDraw("WeaponDraw", cptr_nox_thing_weapon_draw, 1, wrapDrawParseC(cptr_nox_things_static_draw_parse))
	client.RegisterDraw("ArmorDraw", cptr_nox_thing_armor_draw, 1, wrapDrawParseC(cptr_nox_things_static_draw_parse))
	client.RegisterDraw("WeaponAnimateDraw", cptr_nox_thing_weapon_animate_draw, 3, wrapDrawParseC(cptr_nox_things_animate_draw_parse))
	client.RegisterDraw("ArmorAnimateDraw", cptr_nox_thing_armor_animate_draw, 3, wrapDrawParseC(cptr_nox_things_animate_draw_parse))
	client.RegisterDraw("FlagDraw", cptr_nox_thing_flag_draw, 3, wrapDrawParseC(cptr_nox_things_animate_draw_parse))
	client.RegisterDraw("BaseDraw", cptr_nox_thing_base_draw, 1, wrapDrawParseC(cptr_nox_things_static_draw_parse))
	client.RegisterDraw("SphericalShieldDraw", cptr_nox_thing_spherical_shield_draw, 3, wrapDrawParseC(cptr_nox_things_animate_draw_parse))
	client.RegisterDraw("SummonEffectDraw", cptr_nox_thing_summon_effect_draw, 3, wrapDrawParseC(cptr_nox_things_animate_draw_parse))
	client.RegisterDraw("UndeadKillerDraw", cptr_nox_thing_undead_killer_draw, 0, nil)
	client.RegisterDraw("ArrowDraw", cptr_nox_thing_arrow_draw, 2, wrapDrawParseC(cptr_nox_things_slave_draw_parse))
	client.RegisterDraw("WeakArrowDraw", cptr_nox_thing_weak_arrow_draw, 2, wrapDrawParseC(cptr_nox_things_slave_draw_parse))
	client.RegisterDraw("ArrowTailLinkDraw", cptr_nox_thing_arrow_tail_link_draw, 0, nil)
	client.RegisterDraw("WeakArrowTailLinkDraw", cptr_nox_thing_weak_arrow_tail_link_draw, 0, nil)
	client.RegisterDraw("BlueRainDraw", cptr_nox_thing_blue_rain_draw, 0, nil)
	client.RegisterDraw("LevelUpDraw", cptr_nox_thing_levelup_draw, 0, nil)
	client.RegisterDraw("OblivionUpDraw", cptr_nox_thing_oblivion_up_draw, 0, nil)
	client.RegisterDraw("RainOrbDraw", cptr_nox_thing_rain_orb_draw, 0, nil)
	client.RegisterDraw("HarpoonDraw", cptr_nox_thing_harpoon_draw, 2, wrapDrawParseC(cptr_nox_things_slave_draw_parse))
	client.RegisterDraw("HarpoonRopeDraw", cptr_nox_thing_harpoon_rope_draw, 0, nil)
}

var (
	Nox_thing_debug_draw          func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_monster_draw        func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_vector_animate_draw func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_animate_state_draw  func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_player_draw         func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_npc_draw            func(vp *noxrender.Viewport, dr *client.Drawable) int
)

func wrapDrawParseC(fnc unsafe.Pointer) client.ThingFieldFunc {
	return func(typ *client.ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		StrNCopyBytes(buf, str)
		ccall.CallVoidPtr3(fnc, typ.C(), f.C(), unsafe.Pointer(&buf[0]))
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

func Get_nox_thing_static_random_draw() unsafe.Pointer {
	return cptr_nox_thing_static_random_draw
}
func Get_nox_thing_red_spark_draw() unsafe.Pointer {
	return cptr_nox_thing_red_spark_draw
}
func Get_nox_thing_blue_spark_draw() unsafe.Pointer {
	return cptr_nox_thing_blue_spark_draw
}
func Get_nox_thing_yellow_spark_draw() unsafe.Pointer {
	return cptr_nox_thing_yellow_spark_draw
}
func Get_nox_thing_green_spark_draw() unsafe.Pointer {
	return cptr_nox_thing_green_spark_draw
}
func Get_nox_thing_cyan_spark_draw() unsafe.Pointer {
	return cptr_nox_thing_cyan_spark_draw
}
func Get_nox_thing_monster_draw() unsafe.Pointer {
	return cptr_nox_thing_monster_draw
}
func Get_nox_thing_maiden_draw() unsafe.Pointer {
	return cptr_nox_thing_maiden_draw
}
func Get_nox_thing_player_draw() unsafe.Pointer {
	return cptr_nox_thing_player_draw
}
func Get_nox_thing_animate_draw() unsafe.Pointer {
	return cptr_nox_thing_animate_draw
}
func Get_nox_thing_vector_animate_draw() unsafe.Pointer {
	return cptr_nox_thing_vector_animate_draw
}
func Get_nox_thing_released_soul_draw() unsafe.Pointer {
	return cptr_nox_thing_released_soul_draw
}
func Get_nox_thing_debug_draw() unsafe.Pointer {
	return cptr_nox_thing_debug_draw
}
func Get_nox_thing_npc_draw() unsafe.Pointer {
	return cptr_nox_thing_npc_draw
}
