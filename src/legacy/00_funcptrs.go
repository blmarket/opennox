// Code generated for pure-Go indirect function-pointer dispatch.
package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/ccall"
	"github.com/opennox/opennox/v1/server"
)

var (
	_ = unsafe.Pointer(nil)
)

var (
	cptr_nox_GlyphDrop_4ED500                          unsafe.Pointer
	cptr_nox_ai_action_pop_532100                      unsafe.Pointer
	cptr_nox_bomberDead_54A150                         unsafe.Pointer
	cptr_nox_client_drawGeneralCallback_4A2200         unsafe.Pointer
	cptr_nox_client_mapSpecialRWObjectData_4AC610      unsafe.Pointer
	cptr_nox_client_screenParticleDraw_489700          unsafe.Pointer
	cptr_nox_client_wndQuestBriefProc_44E630           unsafe.Pointer
	cptr_nox_game_showGameSel_4379F0                   unsafe.Pointer
	cptr_nox_game_showMainMenu_4A1C00                  unsafe.Pointer
	cptr_nox_game_showOptions_4AA6B0                   unsafe.Pointer
	cptr_nox_game_showSelChar_4A4DB0                   unsafe.Pointer
	cptr_nox_game_showSelClass_4A4840                  unsafe.Pointer
	cptr_nox_game_showSelColor_4A5D00                  unsafe.Pointer
	cptr_nox_game_switchStates_43C0A0                  unsafe.Pointer
	cptr_nox_input_reset_430140                        unsafe.Pointer
	cptr_nox_objectCollideDefault                      unsafe.Pointer
	cptr_nox_objectDropAudEvent_4EE2F0                 unsafe.Pointer
	cptr_nox_objectPickupAudEvent_4F3D50               unsafe.Pointer
	cptr_nox_parse_thing_client_update                 unsafe.Pointer
	cptr_nox_parse_thing_light_dir                     unsafe.Pointer
	cptr_nox_parse_thing_light_penumbra                unsafe.Pointer
	cptr_nox_parse_thing_pretty_image                  unsafe.Pointer
	cptr_nox_script_BecomeEnemy_516810                 unsafe.Pointer
	cptr_nox_script_BecomePet_5167D0                   unsafe.Pointer
	cptr_nox_script_GetQuestFloat_514C60               unsafe.Pointer
	cptr_nox_script_GetQuestInt_514C40                 unsafe.Pointer
	cptr_nox_script_GiveExp_516190                     unsafe.Pointer
	cptr_nox_script_JournalDelete_515550               unsafe.Pointer
	cptr_nox_script_JournalEdit_5155A0                 unsafe.Pointer
	cptr_nox_script_OblivionGive_516890                unsafe.Pointer
	cptr_nox_script_ResetQuestStatus_514C90            unsafe.Pointer
	cptr_nox_script_SetQuestFloat_514C10               unsafe.Pointer
	cptr_nox_script_SetQuestInt_514BE0                 unsafe.Pointer
	cptr_nox_script_SetRoamFlagGroup_515CB0            unsafe.Pointer
	cptr_nox_script_SetRoamFlag_515C40                 unsafe.Pointer
	cptr_nox_script_builtin_516790                     unsafe.Pointer
	cptr_nox_script_builtin_516850                     unsafe.Pointer
	cptr_nox_server_handler_PlayerDamage_4E17B0        unsafe.Pointer
	cptr_nox_strcmpi                                   unsafe.Pointer
	cptr_nox_thing_animate_draw                        unsafe.Pointer
	cptr_nox_thing_animate_state_draw                  unsafe.Pointer
	cptr_nox_thing_armor_animate_draw                  unsafe.Pointer
	cptr_nox_thing_armor_draw                          unsafe.Pointer
	cptr_nox_thing_arrow_draw                          unsafe.Pointer
	cptr_nox_thing_arrow_tail_link_draw                unsafe.Pointer
	cptr_nox_thing_base_draw                           unsafe.Pointer
	cptr_nox_thing_black_powder_draw                   unsafe.Pointer
	cptr_nox_thing_blue_rain_draw                      unsafe.Pointer
	cptr_nox_thing_blue_rain_spark_draw                unsafe.Pointer
	cptr_nox_thing_blue_spark_draw                     unsafe.Pointer
	cptr_nox_thing_boulder_draw                        unsafe.Pointer
	cptr_nox_thing_bubble_draw                         unsafe.Pointer
	cptr_nox_thing_chain_lightning_bolt_draw           unsafe.Pointer
	cptr_nox_thing_cond_animate_draw                   unsafe.Pointer
	cptr_nox_thing_cyan_spark_draw                     unsafe.Pointer
	cptr_nox_thing_death_ball_spark_draw               unsafe.Pointer
	cptr_nox_thing_debug_draw                          unsafe.Pointer
	cptr_nox_thing_door_draw                           unsafe.Pointer
	cptr_nox_thing_drain_mana_draw                     unsafe.Pointer
	cptr_nox_thing_energy_bolt_draw                    unsafe.Pointer
	cptr_nox_thing_flag_draw                           unsafe.Pointer
	cptr_nox_thing_glow_orb_draw                       unsafe.Pointer
	cptr_nox_thing_glow_orb_move_draw                  unsafe.Pointer
	cptr_nox_thing_glyph_draw                          unsafe.Pointer
	cptr_nox_thing_green_bolt_draw                     unsafe.Pointer
	cptr_nox_thing_green_spark_draw                    unsafe.Pointer
	cptr_nox_thing_harpoon_draw                        unsafe.Pointer
	cptr_nox_thing_harpoon_rope_draw                   unsafe.Pointer
	cptr_nox_thing_levelup_draw                        unsafe.Pointer
	cptr_nox_thing_lightning_draw                      unsafe.Pointer
	cptr_nox_thing_magic_draw                          unsafe.Pointer
	cptr_nox_thing_magic_missle_draw                   unsafe.Pointer
	cptr_nox_thing_magic_missle_tail_link_draw         unsafe.Pointer
	cptr_nox_thing_magic_sparkle_draw                  unsafe.Pointer
	cptr_nox_thing_magic_tail_link_draw                unsafe.Pointer
	cptr_nox_thing_maiden_draw                         unsafe.Pointer
	cptr_nox_thing_monster_draw                        unsafe.Pointer
	cptr_nox_thing_monster_gen_draw                    unsafe.Pointer
	cptr_nox_thing_npc_draw                            unsafe.Pointer
	cptr_nox_thing_oblivion_up_draw                    unsafe.Pointer
	cptr_nox_thing_particle_draw                       unsafe.Pointer
	cptr_nox_thing_pixie_draw                          unsafe.Pointer
	cptr_nox_thing_pixie_dust_draw                     unsafe.Pointer
	cptr_nox_thing_plasma_draw                         unsafe.Pointer
	cptr_nox_thing_player_draw                         unsafe.Pointer
	cptr_nox_thing_player_waypoint_draw                unsafe.Pointer
	cptr_nox_thing_pressure_plate_draw                 unsafe.Pointer
	cptr_nox_thing_rain_orb_draw                       unsafe.Pointer
	cptr_nox_thing_red_spark_draw                      unsafe.Pointer
	cptr_nox_thing_released_soul_draw                  unsafe.Pointer
	cptr_nox_thing_slave_draw                          unsafe.Pointer
	cptr_nox_thing_spherical_shield_draw               unsafe.Pointer
	cptr_nox_thing_spider_spit_draw                    unsafe.Pointer
	cptr_nox_thing_static_draw                         unsafe.Pointer
	cptr_nox_thing_static_random_draw                  unsafe.Pointer
	cptr_nox_thing_summon_effect_draw                  unsafe.Pointer
	cptr_nox_thing_trigger_draw                        unsafe.Pointer
	cptr_nox_thing_undead_killer_draw                  unsafe.Pointer
	cptr_nox_thing_vector_animate_draw                 unsafe.Pointer
	cptr_nox_thing_violet_spark_draw                   unsafe.Pointer
	cptr_nox_thing_vortex_draw                         unsafe.Pointer
	cptr_nox_thing_weak_arrow_draw                     unsafe.Pointer
	cptr_nox_thing_weak_arrow_tail_link_draw           unsafe.Pointer
	cptr_nox_thing_weapon_animate_draw                 unsafe.Pointer
	cptr_nox_thing_weapon_draw                         unsafe.Pointer
	cptr_nox_thing_white_spark_draw                    unsafe.Pointer
	cptr_nox_thing_yellow_spark_draw                   unsafe.Pointer
	cptr_nox_things_animate_draw_parse                 unsafe.Pointer
	cptr_nox_things_animate_state_draw_parse           unsafe.Pointer
	cptr_nox_things_cond_animate_draw_parse            unsafe.Pointer
	cptr_nox_things_door_draw_parse                    unsafe.Pointer
	cptr_nox_things_slave_draw_parse                   unsafe.Pointer
	cptr_nox_things_static_draw_parse                  unsafe.Pointer
	cptr_nox_things_static_random_draw_parse           unsafe.Pointer
	cptr_nox_xxx_Proc_46F070                           unsafe.Pointer
	cptr_nox_xxx_XFerAbilityReward_4F6240              unsafe.Pointer
	cptr_nox_xxx_XFerAmmo_4F6B20                       unsafe.Pointer
	cptr_nox_xxx_XFerArmor_4F6860                      unsafe.Pointer
	cptr_nox_xxx_XFerDefault_4F49A0                    unsafe.Pointer
	cptr_nox_xxx_XFerDoor_4F4CB0                       unsafe.Pointer
	cptr_nox_xxx_XFerElevatorShaft_4F54A0              unsafe.Pointer
	cptr_nox_xxx_XFerElevator_4F53D0                   unsafe.Pointer
	cptr_nox_xxx_XFerExit_4F4B90                       unsafe.Pointer
	cptr_nox_xxx_XFerFieldGuide_4F6390                 unsafe.Pointer
	cptr_nox_xxx_XFerGlyph_4F5890                      unsafe.Pointer
	cptr_nox_xxx_XFerGold_4F6EC0                       unsafe.Pointer
	cptr_nox_xxx_XFerHole_4F51D0                       unsafe.Pointer
	cptr_nox_xxx_XFerInvLight_4F5AA0                   unsafe.Pointer
	cptr_nox_xxx_XFerMonsterGen_4F7130                 unsafe.Pointer
	cptr_nox_xxx_XFerMonster_528DB0                    unsafe.Pointer
	cptr_nox_xxx_XFerMover_4F5730                      unsafe.Pointer
	cptr_nox_xxx_XFerNPC_52ADE0                        unsafe.Pointer
	cptr_nox_xxx_XFerObelisk_4F6F60                    unsafe.Pointer
	cptr_nox_xxx_XFerReadable_4F4AB0                   unsafe.Pointer
	cptr_nox_xxx_XFerRewardMarker_4F74D0               unsafe.Pointer
	cptr_nox_xxx_XFerSentry_4F5E50                     unsafe.Pointer
	cptr_nox_xxx_XFerSpellPagePedistal_4F4A20          unsafe.Pointer
	cptr_nox_xxx_XFerSpellReward_4F5F30                unsafe.Pointer
	cptr_nox_xxx_XFerTeam_4F6D20                       unsafe.Pointer
	cptr_nox_xxx_XFerToxicCloud_4F70A0                 unsafe.Pointer
	cptr_nox_xxx_XFerTransporter_4F5300                unsafe.Pointer
	cptr_nox_xxx_XFerWeapon_4F64A0                     unsafe.Pointer
	cptr_nox_xxx_XorEaxEaxSub_464BA0                   unsafe.Pointer
	cptr_nox_xxx___mkgmtime_538280                     unsafe.Pointer
	cptr_nox_xxx_attribContinualReplen_4E02C0          unsafe.Pointer
	cptr_nox_xxx_blueFREffect_4E05F0                   unsafe.Pointer
	cptr_nox_xxx_bookChildWndProcMB_45B360             unsafe.Pointer
	cptr_nox_xxx_bookClickCreature_45B200              unsafe.Pointer
	cptr_nox_xxx_bookClickSpell_45B1F0                 unsafe.Pointer
	cptr_nox_xxx_bookDrawFn_45C7D0                     unsafe.Pointer
	cptr_nox_xxx_bookDrawIconFn_45CB30                 unsafe.Pointer
	cptr_nox_xxx_bookDrawList_45BD40                   unsafe.Pointer
	cptr_nox_xxx_bookListWndProc_45B5F0                unsafe.Pointer
	cptr_nox_xxx_bookWndFn_45CC10                      unsafe.Pointer
	cptr_nox_xxx_bookWndProc_45B070                    unsafe.Pointer
	cptr_nox_xxx_book_45B210                           unsafe.Pointer
	cptr_nox_xxx_book_45BD30                           unsafe.Pointer
	cptr_nox_xxx_book_45CF00                           unsafe.Pointer
	cptr_nox_xxx_breakInit_4F0570                      unsafe.Pointer
	cptr_nox_xxx_buff_4DFD80                           unsafe.Pointer
	cptr_nox_xxx_castBurn_52C3E0                       unsafe.Pointer
	cptr_nox_xxx_castConfuse_52C1E0                    unsafe.Pointer
	cptr_nox_xxx_castCurePoison_52CDB0                 unsafe.Pointer
	cptr_nox_xxx_castEquake_52DE40                     unsafe.Pointer
	cptr_nox_xxx_castFireball_52C790                   unsafe.Pointer
	cptr_nox_xxx_castFist_52D3C0                       unsafe.Pointer
	cptr_nox_xxx_castFumble_52C060                     unsafe.Pointer
	cptr_nox_xxx_castLock_52CE90                       unsafe.Pointer
	cptr_nox_xxx_castMeteorShower_52D8A0               unsafe.Pointer
	cptr_nox_xxx_castMeteor_52D9D0                     unsafe.Pointer
	cptr_nox_xxx_castPixies_540440                     unsafe.Pointer
	cptr_nox_xxx_castPoison_52C720                     unsafe.Pointer
	cptr_nox_xxx_castPull_52BFA0                       unsafe.Pointer
	cptr_nox_xxx_castPush_52C000                       unsafe.Pointer
	cptr_nox_xxx_castShield1_52F5A0                    unsafe.Pointer
	cptr_nox_xxx_castSpellByUser_4FDD20                unsafe.Pointer
	cptr_nox_xxx_castSpellWinkORrestoreHealth_52BF20   unsafe.Pointer
	cptr_nox_xxx_castStun_52C2C0                       unsafe.Pointer
	cptr_nox_xxx_castTTT_530B70                        unsafe.Pointer
	cptr_nox_xxx_castTele_530820                       unsafe.Pointer
	cptr_nox_xxx_castTelekinesis_52D330                unsafe.Pointer
	cptr_nox_xxx_castToxicCloud_52DB60                 unsafe.Pointer
	cptr_nox_xxx_changeOwner_52BE40                    unsafe.Pointer
	cptr_nox_xxx_charmCreature1_5011F0                 unsafe.Pointer
	cptr_nox_xxx_charmCreature2_501690                 unsafe.Pointer
	cptr_nox_xxx_charmCreatureFinish_5013E0            unsafe.Pointer
	cptr_nox_xxx_checkPoisonProtectEnch_4DFDE0         unsafe.Pointer
	cptr_nox_xxx_cliDrawConnectedLoop_43B360           unsafe.Pointer
	cptr_nox_xxx_clientOnCursorHover_477050            unsafe.Pointer
	cptr_nox_xxx_clientOrderCreature_4C2A60            unsafe.Pointer
	cptr_nox_xxx_collideAnkhQuest_4EBF40               unsafe.Pointer
	cptr_nox_xxx_collideArrow_4EB490                   unsafe.Pointer
	cptr_nox_xxx_collideBall_4EBA00                    unsafe.Pointer
	cptr_nox_xxx_collideBearTrap_4EB890                unsafe.Pointer
	cptr_nox_xxx_collideBomb_4E96F0                    unsafe.Pointer
	cptr_nox_xxx_collideBoom_4E9770                    unsafe.Pointer
	cptr_nox_xxx_collideChakram_4EAF00                 unsafe.Pointer
	cptr_nox_xxx_collideChest_4E9C40                   unsafe.Pointer
	cptr_nox_xxx_collideDamageLoad_536E10              unsafe.Pointer
	cptr_nox_xxx_collideDamage_4E9430                  unsafe.Pointer
	cptr_nox_xxx_collideDeathBallFragment_4E9FE0       unsafe.Pointer
	cptr_nox_xxx_collideDeathBall_4E9E90               unsafe.Pointer
	cptr_nox_xxx_collideDie_4E99B0                     unsafe.Pointer
	cptr_nox_xxx_collideDoor_4E8AC0                    unsafe.Pointer
	cptr_nox_xxx_collideExit_4E9090                    unsafe.Pointer
	cptr_nox_xxx_collideFist_4EADF0                    unsafe.Pointer
	cptr_nox_xxx_collideGlyph_4E9A00                   unsafe.Pointer
	cptr_nox_xxx_collideHarpoon_4EB6A0                 unsafe.Pointer
	cptr_nox_xxx_collideHomeBase_4EBB80                unsafe.Pointer
	cptr_nox_xxx_collideManadrain_4E9490               unsafe.Pointer
	cptr_nox_xxx_collideMimic_4E83D0                   unsafe.Pointer
	cptr_nox_xxx_collideMonsterArrow_4EB800            unsafe.Pointer
	cptr_nox_xxx_collideMonsterEventProc_4E83B0        unsafe.Pointer
	cptr_nox_xxx_collideMonsterGen_4EBE10              unsafe.Pointer
	cptr_nox_xxx_collidePentagram_4EAB20               unsafe.Pointer
	cptr_nox_xxx_collidePickup_4E8DF0                  unsafe.Pointer
	cptr_nox_xxx_collidePixie_4EA080                   unsafe.Pointer
	cptr_nox_xxx_collidePlayer_4E8460                  unsafe.Pointer
	cptr_nox_xxx_collidePoisonGasTrap_4EB910           unsafe.Pointer
	cptr_nox_xxx_collideProjectileGeneric_4E87B0       unsafe.Pointer
	cptr_nox_xxx_collideProjectileSpark_4E8880         unsafe.Pointer
	cptr_nox_xxx_collideSign_4EAB40                    unsafe.Pointer
	cptr_nox_xxx_collideSpark_4EA300                   unsafe.Pointer
	cptr_nox_xxx_collideSpellPedestal_4EAD20           unsafe.Pointer
	cptr_nox_xxx_collideSulphurShot2_4E9D80            unsafe.Pointer
	cptr_nox_xxx_collideSulphurShot_4E9E50             unsafe.Pointer
	cptr_nox_xxx_collideTeleportWake_4EAE30            unsafe.Pointer
	cptr_nox_xxx_collideTrapDoor_4EAB60                unsafe.Pointer
	cptr_nox_xxx_collideTrigger_54FCD0                 unsafe.Pointer
	cptr_nox_xxx_collideUndeadKiller_4EBD40            unsafe.Pointer
	cptr_nox_xxx_collideWallReflectSpark_4EA200        unsafe.Pointer
	cptr_nox_xxx_collideWebbing_4EA380                 unsafe.Pointer
	cptr_nox_xxx_confuseEffect_4E0670                  unsafe.Pointer
	cptr_nox_xxx_createFnAnim_54CA50                   unsafe.Pointer
	cptr_nox_xxx_createFnObelisk_54CA10                unsafe.Pointer
	cptr_nox_xxx_createMonsterGen_54CA90               unsafe.Pointer
	cptr_nox_xxx_createRewardMarker_54CAC0             unsafe.Pointer
	cptr_nox_xxx_createTrigger_54CA60                  unsafe.Pointer
	cptr_nox_xxx_createWeapon_54C710                   unsafe.Pointer
	cptr_nox_xxx_damageArmor_4E1500                    unsafe.Pointer
	cptr_nox_xxx_damageBlackPowder_4E2560              unsafe.Pointer
	cptr_nox_xxx_damageDefaultProc_4E0B30              unsafe.Pointer
	cptr_nox_xxx_damageFlammable_4E2520                unsafe.Pointer
	cptr_nox_xxx_damageMonsterGen_4E27D0               unsafe.Pointer
	cptr_nox_xxx_dieArmor_54E170_obj_die               unsafe.Pointer
	cptr_nox_xxx_dieBarrel_54DFA0                      unsafe.Pointer
	cptr_nox_xxx_dieBoulder_54E4B0                     unsafe.Pointer
	cptr_nox_xxx_dieCreateObject_54E010                unsafe.Pointer
	cptr_nox_xxx_dieGameBall_54E620                    unsafe.Pointer
	cptr_nox_xxx_dieGlyph_54DF30                       unsafe.Pointer
	cptr_nox_xxx_dieImpEgg_54CAE0                      unsafe.Pointer
	cptr_nox_xxx_dieMarker_54E460                      unsafe.Pointer
	cptr_nox_xxx_dieMonsterGen_54E630                  unsafe.Pointer
	cptr_nox_xxx_diePlayer_54D2B0                      unsafe.Pointer
	cptr_nox_xxx_diePolyp_54CB10                       unsafe.Pointer
	cptr_nox_xxx_diePotion_54CBB0                      unsafe.Pointer
	cptr_nox_xxx_dieSpawnObject_54E070                 unsafe.Pointer
	cptr_nox_xxx_dieWeapon_54E370_obj_die              unsafe.Pointer
	cptr_nox_xxx_drainMEffect_4E0740                   unsafe.Pointer
	cptr_nox_xxx_drawHealthManaBar_471C00              unsafe.Pointer
	cptr_nox_xxx_drawTexEdgesProbably_481900           unsafe.Pointer
	cptr_nox_xxx_dropAnkhTradable_4EE370               unsafe.Pointer
	cptr_nox_xxx_dropArmor_53EB70                      unsafe.Pointer
	cptr_nox_xxx_dropCrown_4ED5E0                      unsafe.Pointer
	cptr_nox_xxx_dropDefault_4ED290                    unsafe.Pointer
	cptr_nox_xxx_dropFood_4EDE50                       unsafe.Pointer
	cptr_nox_xxx_dropTrap_4ED580                       unsafe.Pointer
	cptr_nox_xxx_dropTreasure_4ED710                   unsafe.Pointer
	cptr_nox_xxx_dropWeapon_53AB10                     unsafe.Pointer
	cptr_nox_xxx_effectDamageMultiplier_4E04C0         unsafe.Pointer
	cptr_nox_xxx_effectProjectileSpeed_4E09B0          unsafe.Pointer
	cptr_nox_xxx_effectRegeneration_4E01D0             unsafe.Pointer
	cptr_nox_xxx_effectSpeedDisengage_4DFCA0           unsafe.Pointer
	cptr_nox_xxx_effectSpeedEngage_4DFC30              unsafe.Pointer
	cptr_nox_xxx_elevatorFn_53B750                     unsafe.Pointer
	cptr_nox_xxx_fireEffect_4E0550                     unsafe.Pointer
	cptr_nox_xxx_fireRingEffect_4E05B0                 unsafe.Pointer
	cptr_nox_xxx_fireballCollide_4E9AC0                unsafe.Pointer
	cptr_nox_xxx_firewalkTick_52ED40                   unsafe.Pointer
	cptr_nox_xxx_fnElevatorShaft_53B410                unsafe.Pointer
	cptr_nox_xxx_fnFindCloseDoors_4E8340               unsafe.Pointer
	cptr_nox_xxx_fnPentagramTeleport_53C060            unsafe.Pointer
	cptr_nox_xxx_gripEffect_4E0480                     unsafe.Pointer
	cptr_nox_xxx_guiBottleSlotDrawFn_471A80            unsafe.Pointer
	cptr_nox_xxx_guiBottleSlotProc_471B90              unsafe.Pointer
	cptr_nox_xxx_guiChatMode_4456E0                    unsafe.Pointer
	cptr_nox_xxx_guiDialog_479B00                      unsafe.Pointer
	cptr_nox_xxx_guiDrawSummonBox_4C1FE0               unsafe.Pointer
	cptr_nox_xxx_guiHealthManaTubeDraw_471D10          unsafe.Pointer
	cptr_nox_xxx_guiHealthManaTubeProc_472100          unsafe.Pointer
	cptr_nox_xxx_guiKick_48D0A0                        unsafe.Pointer
	cptr_nox_xxx_guiServerOptionsProcPre_4585D0        unsafe.Pointer
	cptr_nox_xxx_guiServerOptionsProc_458590           unsafe.Pointer
	cptr_nox_xxx_initChest_4F0400                      unsafe.Pointer
	cptr_nox_xxx_initFrog_4F03B0                       unsafe.Pointer
	cptr_nox_xxx_inventoryDrawAllMB_463430             unsafe.Pointer
	cptr_nox_xxx_inventoryDrawProc_466580              unsafe.Pointer
	cptr_nox_xxx_inventoryWndProc_464BB0               unsafe.Pointer
	cptr_nox_xxx_inventroryOnHovewerSub_4667E0         unsafe.Pointer
	cptr_nox_xxx_inversionEffect_4E03D0                unsafe.Pointer
	cptr_nox_xxx_lightngEffect_4E06F0                  unsafe.Pointer
	cptr_nox_xxx_lightningCanAttackCheck_52FF10        unsafe.Pointer
	cptr_nox_xxx_lightningSpellTrapEffect_530020       unsafe.Pointer
	cptr_nox_xxx_manaBombBoom_5310C0                   unsafe.Pointer
	cptr_nox_xxx_manaBomb_530F90                       unsafe.Pointer
	cptr_nox_xxx_menuGameOnButton_445840               unsafe.Pointer
	cptr_nox_xxx_meteorExplode_53D6E0                  unsafe.Pointer
	cptr_nox_xxx_mobActionConfuse_545140               unsafe.Pointer
	cptr_nox_xxx_mobActionDead1_544D80                 unsafe.Pointer
	cptr_nox_xxx_mobActionDead2_544EC0                 unsafe.Pointer
	cptr_nox_xxx_mobActionDodge_544640                 unsafe.Pointer
	cptr_nox_xxx_mobActionEscort_546430                unsafe.Pointer
	cptr_nox_xxx_mobActionFightStart_531E20            unsafe.Pointer
	cptr_nox_xxx_mobActionFight_531EC0                 unsafe.Pointer
	cptr_nox_xxx_mobActionFlee_544760                  unsafe.Pointer
	cptr_nox_xxx_mobActionGetUp_534A90                 unsafe.Pointer
	cptr_nox_xxx_mobActionGuard_546010                 unsafe.Pointer
	cptr_nox_xxx_mobActionHunt_5449D0                  unsafe.Pointer
	cptr_nox_xxx_mobActionMelee1_532130                unsafe.Pointer
	cptr_nox_xxx_mobActionMeleeAtt_532440              unsafe.Pointer
	cptr_nox_xxx_mobActionMissileAtt_532610            unsafe.Pointer
	cptr_nox_xxx_mobActionMoveToFar_5445C0             unsafe.Pointer
	cptr_nox_xxx_mobActionMoveTo_5443F0                unsafe.Pointer
	cptr_nox_xxx_mobActionPickupObject_544B90          unsafe.Pointer
	cptr_nox_xxx_mobActionRandomWalk_545020            unsafe.Pointer
	cptr_nox_xxx_mobActionRetreat_545440               unsafe.Pointer
	cptr_nox_xxx_mobActionReturnToHome_544920          unsafe.Pointer
	cptr_nox_xxx_mobActionRoam_5457E0                  unsafe.Pointer
	cptr_nox_xxx_mobGenericDeath_544C40                unsafe.Pointer
	cptr_nox_xxx_mobMayHealThis_5412A0                 unsafe.Pointer
	cptr_nox_xxx_mobSearchEdible2_544A40               unsafe.Pointer
	cptr_nox_xxx_modifFireProtection_4DFD40            unsafe.Pointer
	cptr_nox_xxx_monsterAttackAreaDamage_549860        unsafe.Pointer
	cptr_nox_xxx_monsterCreateFn_54C480                unsafe.Pointer
	cptr_nox_xxx_monsterDeadTroll_54A270               unsafe.Pointer
	cptr_nox_xxx_monsterShieldBlockStart_532070        unsafe.Pointer
	cptr_nox_xxx_monsterShieldBlockStop_5320E0         unsafe.Pointer
	cptr_nox_xxx_movEax1Sub_4661C0                     unsafe.Pointer
	cptr_nox_xxx_onFrameLightning_52F8A0               unsafe.Pointer
	cptr_nox_xxx_onStartLightning_52F820               unsafe.Pointer
	cptr_nox_xxx_options_457AA0                        unsafe.Pointer
	cptr_nox_xxx_options_457B00                        unsafe.Pointer
	cptr_nox_xxx_parseFileInfoData_41C3B0              unsafe.Pointer
	cptr_nox_xxx_pickupAbilitybook_4F3CE0              unsafe.Pointer
	cptr_nox_xxx_pickupAmmo_4F3B00                     unsafe.Pointer
	cptr_nox_xxx_pickupArmor_53E7F0                    unsafe.Pointer
	cptr_nox_xxx_pickupDefault_4F31E0                  unsafe.Pointer
	cptr_nox_xxx_pickupFood_4F3350                     unsafe.Pointer
	cptr_nox_xxx_pickupGold_4F3A60_obj_pickup          unsafe.Pointer
	cptr_nox_xxx_pickupPotion_4F37D0                   unsafe.Pointer
	cptr_nox_xxx_pickupSpellbook_4F3C60                unsafe.Pointer
	cptr_nox_xxx_pickupTrap_4F3510                     unsafe.Pointer
	cptr_nox_xxx_pickupTreasure_4F3580                 unsafe.Pointer
	cptr_nox_xxx_pickupUse_4F34D0                      unsafe.Pointer
	cptr_nox_xxx_plasmaShot_531600                     unsafe.Pointer
	cptr_nox_xxx_plasmaSmth_531580                     unsafe.Pointer
	cptr_nox_xxx_playGMCAPsmth_44E3E0                  unsafe.Pointer
	cptr_nox_xxx_playerCursorScanFn_54AFB0             unsafe.Pointer
	cptr_nox_xxx_poisonEffect_4E0850                   unsafe.Pointer
	cptr_nox_xxx_quickBarDrawFn_45FBD0                 unsafe.Pointer
	cptr_nox_xxx_quickBarWarriorDraw_45FDE0            unsafe.Pointer
	cptr_nox_xxx_quickBarWnd_45EF50                    unsafe.Pointer
	cptr_nox_xxx_quickbarButtonBookDraw_45EF30         unsafe.Pointer
	cptr_nox_xxx_quickbarButtonBookWnd_45F450          unsafe.Pointer
	cptr_nox_xxx_quickbarButtonBook_45F3F0             unsafe.Pointer
	cptr_nox_xxx_quickbarDrawFn_460000                 unsafe.Pointer
	cptr_nox_xxx_quickbarDraw_45FAC0                   unsafe.Pointer
	cptr_nox_xxx_quickbarTrapButtonProc_45F7A0         unsafe.Pointer
	cptr_nox_xxx_quickbarTrapProc_45FB90               unsafe.Pointer
	cptr_nox_xxx_quickbarTrapUpDownDraw_45F6F0         unsafe.Pointer
	cptr_nox_xxx_quickbarTrapUpDownProc_45F630         unsafe.Pointer
	cptr_nox_xxx_quickbar_45F8D0                       unsafe.Pointer
	cptr_nox_xxx_quitDialogNo_445B30                   unsafe.Pointer
	cptr_nox_xxx_quitDialogYes_445B20                  unsafe.Pointer
	cptr_nox_xxx_recoilEffect_4E0640                   unsafe.Pointer
	cptr_nox_xxx_sendMsgOblivionPickup_53A9C0          unsafe.Pointer
	cptr_nox_xxx_sentry_511020                         unsafe.Pointer
	cptr_nox_xxx_soundDefaultDamageSound_532E20        unsafe.Pointer
	cptr_nox_xxx_soundPlayerDamageSound_5328B0         unsafe.Pointer
	cptr_nox_xxx_spellArachna_52DC80                   unsafe.Pointer
	cptr_nox_xxx_spellBlink1_530380                    unsafe.Pointer
	cptr_nox_xxx_spellBlink2_530310                    unsafe.Pointer
	cptr_nox_xxx_spellCastCleansingFlame_52D5C0        unsafe.Pointer
	cptr_nox_xxx_spellCreateMoonglow_531A00            unsafe.Pointer
	cptr_nox_xxx_spellDrainMana_52E210                 unsafe.Pointer
	cptr_nox_xxx_spellEnergyBoltStop_52E820            unsafe.Pointer
	cptr_nox_xxx_spellEnergyBoltTick_52E850            unsafe.Pointer
	cptr_nox_xxx_spellFlyCollide_4E9500                unsafe.Pointer
	cptr_nox_xxx_spellFlyUpdate_53B940                 unsafe.Pointer
	cptr_nox_xxx_spellTagCreature_530160               unsafe.Pointer
	cptr_nox_xxx_spellTurnUndeadCreate_531310          unsafe.Pointer
	cptr_nox_xxx_spellTurnUndeadDelete_531420          unsafe.Pointer
	cptr_nox_xxx_spellTurnUndeadUpdate_531410          unsafe.Pointer
	cptr_nox_xxx_spellWallCreate_4FFA90                unsafe.Pointer
	cptr_nox_xxx_spellWallDestroy_500080               unsafe.Pointer
	cptr_nox_xxx_spellWallUpdate_500070                unsafe.Pointer
	cptr_nox_xxx_spriteScanForShield_4B81E0            unsafe.Pointer
	cptr_nox_xxx_sprite_4CA540                         unsafe.Pointer
	cptr_nox_xxx_strikeBomber_549BB0                   unsafe.Pointer
	cptr_nox_xxx_strikeGhost_549A60                    unsafe.Pointer
	cptr_nox_xxx_strikeMechGolem_549960                unsafe.Pointer
	cptr_nox_xxx_strikeMonsterDefault_549380           unsafe.Pointer
	cptr_nox_xxx_strikeOgre_549220                     unsafe.Pointer
	cptr_nox_xxx_strikeScorpion_5495B0                 unsafe.Pointer
	cptr_nox_xxx_strikeSpider_549BC0                   unsafe.Pointer
	cptr_nox_xxx_strikeSpittingSpider_549CA0           unsafe.Pointer
	cptr_nox_xxx_strikeStoneGolem_5497E0               unsafe.Pointer
	cptr_nox_xxx_strikeVileZombie_549700               unsafe.Pointer
	cptr_nox_xxx_strikeWasp_549980                     unsafe.Pointer
	cptr_nox_xxx_stunEffect_4E04D0                     unsafe.Pointer
	cptr_nox_xxx_summonCancel_5011C0                   unsafe.Pointer
	cptr_nox_xxx_summonFinish_5010D0                   unsafe.Pointer
	cptr_nox_xxx_summonStart_500DA0                    unsafe.Pointer
	cptr_nox_xxx_sympathyEffect_4E08E0                 unsafe.Pointer
	cptr_nox_xxx_tileDraw_4815E0                       unsafe.Pointer
	cptr_nox_xxx_toxicCloudPoison_53D9D0               unsafe.Pointer
	cptr_nox_xxx_unitBoulderInit_4F0420                unsafe.Pointer
	cptr_nox_xxx_unitInitGenerator_4F0590              unsafe.Pointer
	cptr_nox_xxx_unitInitGold_4F04B0                   unsafe.Pointer
	cptr_nox_xxx_unitInitPlayer_4EFE80                 unsafe.Pointer
	cptr_nox_xxx_unitIsAttackReachable_54FC50          unsafe.Pointer
	cptr_nox_xxx_unitIsMagicMissile_540B60             unsafe.Pointer
	cptr_nox_xxx_unitMonsterInit_4F0040                unsafe.Pointer
	cptr_nox_xxx_unitNeedSync_4E44F0                   unsafe.Pointer
	cptr_nox_xxx_unitSparkInit_4F0390                  unsafe.Pointer
	cptr_nox_xxx_unitTriggerXfer_4F4E50                unsafe.Pointer
	cptr_nox_xxx_unitUpdateMonster_50A5C0              unsafe.Pointer
	cptr_nox_xxx_unitUpdateMover_54F740                unsafe.Pointer
	cptr_nox_xxx_unitsHaveSameTeam_4EC520              unsafe.Pointer
	cptr_nox_xxx_updDrawCloud_4CE1D0                   unsafe.Pointer
	cptr_nox_xxx_updDrawColorlight_4CE390              unsafe.Pointer
	cptr_nox_xxx_updDrawDBallCharge_4CE0C0             unsafe.Pointer
	cptr_nox_xxx_updDrawDBall_4CDF80                   unsafe.Pointer
	cptr_nox_xxx_updDrawFist_4CCDB0                    unsafe.Pointer
	cptr_nox_xxx_updDrawMagicMissile_4CD9E0            unsafe.Pointer
	cptr_nox_xxx_updDrawMagic_4CDD80                   unsafe.Pointer
	cptr_nox_xxx_updDrawManabombCharge_4CCAC0          unsafe.Pointer
	cptr_nox_xxx_updDrawMonsterGen_4BC920              unsafe.Pointer
	cptr_nox_xxx_updDrawSparkleTrail_4CDBF0            unsafe.Pointer
	cptr_nox_xxx_updDrawTeleportWake_4CD8D0            unsafe.Pointer
	cptr_nox_xxx_updDrawUndeadKiller_4CCCF0            unsafe.Pointer
	cptr_nox_xxx_updDrawVortexSource_4CC950            unsafe.Pointer
	cptr_nox_xxx_updateAntiSpellProj_53BB00            unsafe.Pointer
	cptr_nox_xxx_updateArachnaphobia_53DA60            unsafe.Pointer
	cptr_nox_xxx_updateBlackPowderBarrel_53C9A0        unsafe.Pointer
	cptr_nox_xxx_updateBlackPowderBurn_53CCB0          unsafe.Pointer
	cptr_nox_xxx_updateBlow_53C160                     unsafe.Pointer
	cptr_nox_xxx_updateBreakAndRemove_53DC30           unsafe.Pointer
	cptr_nox_xxx_updateBreak_53DB30                    unsafe.Pointer
	cptr_nox_xxx_updateChakramInMotion_53DCC0          unsafe.Pointer
	cptr_nox_xxx_updateCrown_53E1D0                    unsafe.Pointer
	cptr_nox_xxx_updateDeathBallFragment_53D220        unsafe.Pointer
	cptr_nox_xxx_updateDeathBall_53D080                unsafe.Pointer
	cptr_nox_xxx_updateDoor_53AC50                     unsafe.Pointer
	cptr_nox_xxx_updateElevatorShaft_53B380            unsafe.Pointer
	cptr_nox_xxx_updateElevator_53B5D0                 unsafe.Pointer
	cptr_nox_xxx_updateExpire_53DB00                   unsafe.Pointer
	cptr_nox_xxx_updateFist_53D400                     unsafe.Pointer
	cptr_nox_xxx_updateFlag_53DDF0                     unsafe.Pointer
	cptr_nox_xxx_updateFlameCleanse_53D510             unsafe.Pointer
	cptr_nox_xxx_updateGameBall_53DF40                 unsafe.Pointer
	cptr_nox_xxx_updateHarpoon_54F380                  unsafe.Pointer
	cptr_nox_xxx_updateInvisiblePentagram_53C0C0       unsafe.Pointer
	cptr_nox_xxx_updateLifetime_53B8F0                 unsafe.Pointer
	cptr_nox_xxx_updateMagicMissile_53BDA0             unsafe.Pointer
	cptr_nox_xxx_updateMeteorShower_53D5A0             unsafe.Pointer
	cptr_nox_xxx_updateMonsterGenerator_54E930         unsafe.Pointer
	cptr_nox_xxx_updateMoonglow_53D270                 unsafe.Pointer
	cptr_nox_xxx_updateObelisk_53C580                  unsafe.Pointer
	cptr_nox_xxx_updateOneSecondDie_53CB60             unsafe.Pointer
	cptr_nox_xxx_updateOpen_53DBB0                     unsafe.Pointer
	cptr_nox_xxx_updatePhantomPlayer_53B860            unsafe.Pointer
	cptr_nox_xxx_updatePixie_53CD20                    unsafe.Pointer
	cptr_nox_xxx_updatePlayerMonsterBot_4FAB20         unsafe.Pointer
	cptr_nox_xxx_updatePlayerObserver_4E62F0           unsafe.Pointer
	cptr_nox_xxx_updatePlayer_4F8100                   unsafe.Pointer
	cptr_nox_xxx_updateProjTrail_53AEC0                unsafe.Pointer
	cptr_nox_xxx_updateProjectile_53AC10               unsafe.Pointer
	cptr_nox_xxx_updatePush_53B030                     unsafe.Pointer
	cptr_nox_xxx_updateSelfDestruct_53CC90             unsafe.Pointer
	cptr_nox_xxx_updateSentryGlobe_510E60              unsafe.Pointer
	cptr_nox_xxx_updateShootingTrap_54F9A0             unsafe.Pointer
	cptr_nox_xxx_updateSmallToxicCloud_53D960          unsafe.Pointer
	cptr_nox_xxx_updateSpark_53ADC0                    unsafe.Pointer
	cptr_nox_xxx_updateSwitch_53B320                   unsafe.Pointer
	cptr_nox_xxx_updateTelekinesis_53D330              unsafe.Pointer
	cptr_nox_xxx_updateTeleportPentagram_53BEF0        unsafe.Pointer
	cptr_nox_xxx_updateToggle_53B060                   unsafe.Pointer
	cptr_nox_xxx_updateToxicCloud_53D850               unsafe.Pointer
	cptr_nox_xxx_updateTrapDoor_53DE80                 unsafe.Pointer
	cptr_nox_xxx_updateTrigger_53B1B0                  unsafe.Pointer
	cptr_nox_xxx_updateUndeadKiller_53E190             unsafe.Pointer
	cptr_nox_xxx_updateWaterBarrel_53CB90              unsafe.Pointer
	cptr_nox_xxx_useAbilityReward_53FAE0               unsafe.Pointer
	cptr_nox_xxx_useCast_53ED90                        unsafe.Pointer
	cptr_nox_xxx_useCiderConfuse_53EF00                unsafe.Pointer
	cptr_nox_xxx_useConsume_53EE10                     unsafe.Pointer
	cptr_nox_xxx_useEnchant_53ED60                     unsafe.Pointer
	cptr_nox_xxx_useFireWand_53F670                    unsafe.Pointer
	cptr_nox_xxx_useLesserFireballStaff_53F290         unsafe.Pointer
	cptr_nox_xxx_useMushroom_53ECE0                    unsafe.Pointer
	cptr_nox_xxx_usePotion_53EF70                      unsafe.Pointer
	cptr_nox_xxx_useRead_53F7C0                        unsafe.Pointer
	cptr_nox_xxx_useShock_52C5A0                       unsafe.Pointer
	cptr_nox_xxx_useSpellReward_53F9E0                 unsafe.Pointer
	cptr_nox_xxx_useWandCastSpell_53F4F0               unsafe.Pointer
	cptr_nox_xxx_vampirismEffect_4E07C0                unsafe.Pointer
	cptr_nox_xxx_warcryStunMonsters_539B90             unsafe.Pointer
	cptr_nox_xxx_waterBarrel_53CC30                    unsafe.Pointer
	cptr_nox_xxx_windowAccessProc_454BA0               unsafe.Pointer
	cptr_nox_xxx_windowAdvancedServProc_4BDDB0         unsafe.Pointer
	cptr_nox_xxx_windowMplayFilterProc_489E70          unsafe.Pointer
	cptr_nox_xxx_windowMultiplayerSub_439E70           unsafe.Pointer
	cptr_nox_xxx_windowOptionsProc_4ADF30              unsafe.Pointer
	cptr_nox_xxx_windowServerOptionsDrawProc_458500    unsafe.Pointer
	cptr_nox_xxx_windowServerOptionsGeneralProc_4AD5D0 unsafe.Pointer
	cptr_nox_xxx_wndEditDrawNoImage_488160             unsafe.Pointer
	cptr_nox_xxx_wndEditDrawWithImage_488870           unsafe.Pointer
	cptr_nox_xxx_wndEditProcPre_488710                 unsafe.Pointer
	cptr_nox_xxx_wndEditProc_487D70                    unsafe.Pointer
	cptr_nox_xxx_wndListboxDrawNoImage_4A3C50          unsafe.Pointer
	cptr_nox_xxx_wndListboxDrawWithImage_4A3FC0        unsafe.Pointer
	cptr_nox_xxx_wndListboxProcPre_4A30D0              unsafe.Pointer
	cptr_nox_xxx_wndListboxProcWithData10_4A2DE0       unsafe.Pointer
	cptr_nox_xxx_wndListboxProcWithoutData10_4A28E0    unsafe.Pointer
	cptr_nox_xxx_wndProc_44E6E0                        unsafe.Pointer
	cptr_nox_xxx_wndRadioButtonDrawNoImg_4A8820        unsafe.Pointer
	cptr_nox_xxx_wndRadioButtonDraw_4A8A20             unsafe.Pointer
	cptr_nox_xxx_wndRadioButtonProcPre_4A93C0          unsafe.Pointer
	cptr_nox_xxx_wndRadioButtonProc_4A84E0             unsafe.Pointer
	cptr_nox_xxx_wndScrollBoxDraw_4B4BA0               unsafe.Pointer
	cptr_nox_xxx_wndScrollBoxDraw_4B5540               unsafe.Pointer
	cptr_nox_xxx_wndScrollBoxDraw_4B5620               unsafe.Pointer
	cptr_nox_xxx_wndScrollBoxProc_4B5320               unsafe.Pointer
	cptr_nox_xxx_wndSummonBigButtonProc_4C24B0         unsafe.Pointer
	cptr_nox_xxx_wndSummonProc_4C2B10                  unsafe.Pointer
	cptr_nox_xxx_wnd_49C760                            unsafe.Pointer
	cptr_nox_xxx_zombieBurnDeleteCheck_544CA0          unsafe.Pointer
	cptr_nullsub_22                                    unsafe.Pointer
	cptr_nullsub_29                                    unsafe.Pointer
	cptr_nullsub_36                                    unsafe.Pointer
	cptr_nullsub_38                                    unsafe.Pointer
	cptr_nullsub_39                                    unsafe.Pointer
	cptr_nullsub_40                                    unsafe.Pointer
	cptr_nullsub_41                                    unsafe.Pointer
	cptr_nullsub_42                                    unsafe.Pointer
	cptr_nullsub_43                                    unsafe.Pointer
	cptr_nullsub_44                                    unsafe.Pointer
	cptr_nullsub_8                                     unsafe.Pointer
	cptr_sub_4138E0                                    unsafe.Pointer
	cptr_sub_413900                                    unsafe.Pointer
	cptr_sub_41C280                                    unsafe.Pointer
	cptr_sub_41C780                                    unsafe.Pointer
	cptr_sub_438330                                    unsafe.Pointer
	cptr_sub_438370                                    unsafe.Pointer
	cptr_sub_438770                                    unsafe.Pointer
	cptr_sub_438C80                                    unsafe.Pointer
	cptr_sub_438E30                                    unsafe.Pointer
	cptr_sub_438EF0                                    unsafe.Pointer
	cptr_sub_439050                                    unsafe.Pointer
	cptr_sub_439D00                                    unsafe.Pointer
	cptr_sub_43B490                                    unsafe.Pointer
	cptr_sub_43E8E0                                    unsafe.Pointer
	cptr_sub_43E910                                    unsafe.Pointer
	cptr_sub_43E940                                    unsafe.Pointer
	cptr_sub_43E9F0                                    unsafe.Pointer
	cptr_sub_43EA20                                    unsafe.Pointer
	cptr_sub_43EC10                                    unsafe.Pointer
	cptr_sub_43EC30                                    unsafe.Pointer
	cptr_sub_43ECB0                                    unsafe.Pointer
	cptr_sub_43ED00                                    unsafe.Pointer
	cptr_sub_43EFD0                                    unsafe.Pointer
	cptr_sub_43F010                                    unsafe.Pointer
	cptr_sub_43F030                                    unsafe.Pointer
	cptr_sub_43F050                                    unsafe.Pointer
	cptr_sub_43F060                                    unsafe.Pointer
	cptr_sub_43F0D0                                    unsafe.Pointer
	cptr_sub_445B40                                    unsafe.Pointer
	cptr_sub_445BA0                                    unsafe.Pointer
	cptr_sub_4466C0                                    unsafe.Pointer
	cptr_sub_44E320                                    unsafe.Pointer
	cptr_sub_44E6F0                                    unsafe.Pointer
	cptr_sub_44E8D0                                    unsafe.Pointer
	cptr_sub_4526D0                                    unsafe.Pointer
	cptr_sub_4526F0                                    unsafe.Pointer
	cptr_sub_452770                                    unsafe.Pointer
	cptr_sub_453350                                    unsafe.Pointer
	cptr_sub_4533D0                                    unsafe.Pointer
	cptr_sub_453750                                    unsafe.Pointer
	cptr_sub_453B80                                    unsafe.Pointer
	cptr_sub_453C00                                    unsafe.Pointer
	cptr_sub_454120                                    unsafe.Pointer
	cptr_sub_454A90                                    unsafe.Pointer
	cptr_sub_455CD0                                    unsafe.Pointer
	cptr_sub_4560D0                                    unsafe.Pointer
	cptr_sub_456640                                    unsafe.Pointer
	cptr_sub_4567C0                                    unsafe.Pointer
	cptr_sub_459150                                    unsafe.Pointer
	cptr_sub_45D7D0                                    unsafe.Pointer
	cptr_sub_45EF40                                    unsafe.Pointer
	cptr_sub_45F480                                    unsafe.Pointer
	cptr_sub_45F520                                    unsafe.Pointer
	cptr_sub_45F5D0                                    unsafe.Pointer
	cptr_sub_45F8F0                                    unsafe.Pointer
	cptr_sub_45F9B0                                    unsafe.Pointer
	cptr_sub_4625D0                                    unsafe.Pointer
	cptr_sub_464770                                    unsafe.Pointer
	cptr_sub_464BD0                                    unsafe.Pointer
	cptr_sub_465CD0                                    unsafe.Pointer
	cptr_sub_466160                                    unsafe.Pointer
	cptr_sub_4661D0                                    unsafe.Pointer
	cptr_sub_466220                                    unsafe.Pointer
	cptr_sub_466550                                    unsafe.Pointer
	cptr_sub_466620                                    unsafe.Pointer
	cptr_sub_466BA0                                    unsafe.Pointer
	cptr_sub_466BF0                                    unsafe.Pointer
	cptr_sub_466E20                                    unsafe.Pointer
	cptr_sub_466F50                                    unsafe.Pointer
	cptr_sub_46A5D0                                    unsafe.Pointer
	cptr_sub_46A7E0                                    unsafe.Pointer
	cptr_sub_46A820                                    unsafe.Pointer
	cptr_sub_46F060                                    unsafe.Pointer
	cptr_sub_46F080                                    unsafe.Pointer
	cptr_sub_470E90                                    unsafe.Pointer
	cptr_sub_470F40_draw                               unsafe.Pointer
	cptr_sub_4710B0                                    unsafe.Pointer
	cptr_sub_471250                                    unsafe.Pointer
	cptr_sub_471450                                    unsafe.Pointer
	cptr_sub_476E90                                    unsafe.Pointer
	cptr_sub_478480                                    unsafe.Pointer
	cptr_sub_478650                                    unsafe.Pointer
	cptr_sub_478850                                    unsafe.Pointer
	cptr_sub_478970                                    unsafe.Pointer
	cptr_sub_478E50                                    unsafe.Pointer
	cptr_sub_479680                                    unsafe.Pointer
	cptr_sub_479690                                    unsafe.Pointer
	cptr_sub_479810                                    unsafe.Pointer
	cptr_sub_479820                                    unsafe.Pointer
	cptr_sub_479BE0                                    unsafe.Pointer
	cptr_sub_479C40                                    unsafe.Pointer
	cptr_sub_479CB0                                    unsafe.Pointer
	cptr_sub_479D00                                    unsafe.Pointer
	cptr_sub_47FCE0                                    unsafe.Pointer
	cptr_sub_480220                                    unsafe.Pointer
	cptr_sub_480250                                    unsafe.Pointer
	cptr_sub_481770                                    unsafe.Pointer
	cptr_sub_4873C0                                    unsafe.Pointer
	cptr_sub_48C9F0                                    unsafe.Pointer
	cptr_sub_49B420                                    unsafe.Pointer
	cptr_sub_49CA60                                    unsafe.Pointer
	cptr_sub_4A18E0                                    unsafe.Pointer
	cptr_sub_4A22A0                                    unsafe.Pointer
	cptr_sub_4A4970                                    unsafe.Pointer
	cptr_sub_4A49A0                                    unsafe.Pointer
	cptr_sub_4A49D0                                    unsafe.Pointer
	cptr_sub_4A4A20                                    unsafe.Pointer
	cptr_sub_4A50A0                                    unsafe.Pointer
	cptr_sub_4A50D0                                    unsafe.Pointer
	cptr_sub_4A6890                                    unsafe.Pointer
	cptr_sub_4A6C90                                    unsafe.Pointer
	cptr_sub_4A6D20                                    unsafe.Pointer
	cptr_sub_4A6DC0                                    unsafe.Pointer
	cptr_sub_4A7270                                    unsafe.Pointer
	cptr_sub_4A7330                                    unsafe.Pointer
	cptr_sub_4A7A80                                    unsafe.Pointer
	cptr_sub_4A7AC0                                    unsafe.Pointer
	cptr_sub_4A7B00                                    unsafe.Pointer
	cptr_sub_4A7B40                                    unsafe.Pointer
	cptr_sub_4A7BA0                                    unsafe.Pointer
	cptr_sub_4A7BC0                                    unsafe.Pointer
	cptr_sub_4A7C00                                    unsafe.Pointer
	cptr_sub_4A7C40                                    unsafe.Pointer
	cptr_sub_4A7C60                                    unsafe.Pointer
	cptr_sub_4A7CE0                                    unsafe.Pointer
	cptr_sub_4A7D00                                    unsafe.Pointer
	cptr_sub_4A7D50                                    unsafe.Pointer
	cptr_sub_4AA9C0                                    unsafe.Pointer
	cptr_sub_4AAA10                                    unsafe.Pointer
	cptr_sub_4AABE0                                    unsafe.Pointer
	cptr_sub_4AB0C0                                    unsafe.Pointer
	cptr_sub_4AB340                                    unsafe.Pointer
	cptr_sub_4AB390                                    unsafe.Pointer
	cptr_sub_4AB420                                    unsafe.Pointer
	cptr_sub_4AD570                                    unsafe.Pointer
	cptr_sub_4ADEF0                                    unsafe.Pointer
	cptr_sub_4B4860                                    unsafe.Pointer
	cptr_sub_4B5010                                    unsafe.Pointer
	cptr_sub_4B51E0                                    unsafe.Pointer
	cptr_sub_4B52C0                                    unsafe.Pointer
	cptr_sub_4BA8B0                                    unsafe.Pointer
	cptr_sub_4BD8C0                                    unsafe.Pointer
	cptr_sub_4BD940                                    unsafe.Pointer
	cptr_sub_4BD9B0                                    unsafe.Pointer
	cptr_sub_4BDDA0                                    unsafe.Pointer
	cptr_sub_4BE320                                    unsafe.Pointer
	cptr_sub_4BE330                                    unsafe.Pointer
	cptr_sub_4BFCD0                                    unsafe.Pointer
	cptr_sub_4BFDD0                                    unsafe.Pointer
	cptr_sub_4C0030                                    unsafe.Pointer
	cptr_sub_4C01C0                                    unsafe.Pointer
	cptr_sub_4C0630                                    unsafe.Pointer
	cptr_sub_4C0C90                                    unsafe.Pointer
	cptr_sub_4C0D00                                    unsafe.Pointer
	cptr_sub_4C1120                                    unsafe.Pointer
	cptr_sub_4C24A0                                    unsafe.Pointer
	cptr_sub_4C26F0                                    unsafe.Pointer
	cptr_sub_4C27F0                                    unsafe.Pointer
	cptr_sub_4C2BD0                                    unsafe.Pointer
	cptr_sub_4C2BE0                                    unsafe.Pointer
	cptr_sub_4C2C20                                    unsafe.Pointer
	cptr_sub_4C2CE0                                    unsafe.Pointer
	cptr_sub_4C3410                                    unsafe.Pointer
	cptr_sub_4C3A60                                    unsafe.Pointer
	cptr_sub_4C3A90                                    unsafe.Pointer
	cptr_sub_4C3CD0                                    unsafe.Pointer
	cptr_sub_4C3EB0                                    unsafe.Pointer
	cptr_sub_4CA650                                    unsafe.Pointer
	cptr_sub_4CA720                                    unsafe.Pointer
	cptr_sub_4CAF80                                    unsafe.Pointer
	cptr_sub_4CAFF0                                    unsafe.Pointer
	cptr_sub_4CB1A0                                    unsafe.Pointer
	cptr_sub_4CB880                                    unsafe.Pointer
	cptr_sub_4CBB70                                    unsafe.Pointer
	cptr_sub_4CBBB0                                    unsafe.Pointer
	cptr_sub_4CBE70                                    unsafe.Pointer
	cptr_sub_4CBF60                                    unsafe.Pointer
	cptr_sub_4CC140                                    unsafe.Pointer
	cptr_sub_4CC170                                    unsafe.Pointer
	cptr_sub_4CCD00                                    unsafe.Pointer
	cptr_sub_4CCE70                                    unsafe.Pointer
	cptr_sub_4CD090                                    unsafe.Pointer
	cptr_sub_4CD0C0                                    unsafe.Pointer
	cptr_sub_4CD0F0                                    unsafe.Pointer
	cptr_sub_4CD120                                    unsafe.Pointer
	cptr_sub_4CD400                                    unsafe.Pointer
	cptr_sub_4CD450                                    unsafe.Pointer
	cptr_sub_4CD690                                    unsafe.Pointer
	cptr_sub_4CE0A0                                    unsafe.Pointer
	cptr_sub_4CE340                                    unsafe.Pointer
	cptr_sub_4CE360                                    unsafe.Pointer
	cptr_sub_4CEED0                                    unsafe.Pointer
	cptr_sub_4CF060                                    unsafe.Pointer
	cptr_sub_4DFB50                                    unsafe.Pointer
	cptr_sub_4DFB80                                    unsafe.Pointer
	cptr_sub_4DFD10                                    unsafe.Pointer
	cptr_sub_4DFDB0                                    unsafe.Pointer
	cptr_sub_4DFE10                                    unsafe.Pointer
	cptr_sub_4E0140                                    unsafe.Pointer
	cptr_sub_4E0170                                    unsafe.Pointer
	cptr_sub_4E0370                                    unsafe.Pointer
	cptr_sub_4E0380                                    unsafe.Pointer
	cptr_sub_4E14A0                                    unsafe.Pointer
	cptr_sub_4E14B0                                    unsafe.Pointer
	cptr_sub_4E23C0                                    unsafe.Pointer
	cptr_sub_4E24B0                                    unsafe.Pointer
	cptr_sub_4E24E0                                    unsafe.Pointer
	cptr_sub_4E79B0                                    unsafe.Pointer
	cptr_sub_4EA2C0                                    unsafe.Pointer
	cptr_sub_4EA400                                    unsafe.Pointer
	cptr_sub_4EAAA0                                    unsafe.Pointer
	cptr_sub_4EAAD0                                    unsafe.Pointer
	cptr_sub_4EACA0                                    unsafe.Pointer
	cptr_sub_4EB340                                    unsafe.Pointer
	cptr_sub_4EBB50                                    unsafe.Pointer
	cptr_sub_4EBE40                                    unsafe.Pointer
	cptr_sub_4EDDE0                                    unsafe.Pointer
	cptr_sub_4F0450                                    unsafe.Pointer
	cptr_sub_4F0490                                    unsafe.Pointer
	cptr_sub_4F3400                                    unsafe.Pointer
	cptr_sub_4F3DD0                                    unsafe.Pointer
	cptr_sub_50DFB0                                    unsafe.Pointer
	cptr_sub_515C80                                    unsafe.Pointer
	cptr_sub_5180B0                                    unsafe.Pointer
	cptr_sub_51B860                                    unsafe.Pointer
	cptr_sub_52BEB0                                    unsafe.Pointer
	cptr_sub_52BF50                                    unsafe.Pointer
	cptr_sub_52CA80                                    unsafe.Pointer
	cptr_sub_52CBD0                                    unsafe.Pointer
	cptr_sub_52CCD0                                    unsafe.Pointer
	cptr_sub_52CE60                                    unsafe.Pointer
	cptr_sub_52DD50                                    unsafe.Pointer
	cptr_sub_52E660                                    unsafe.Pointer
	cptr_sub_52EF30                                    unsafe.Pointer
	cptr_sub_52EFD0                                    unsafe.Pointer
	cptr_sub_52F1D0                                    unsafe.Pointer
	cptr_sub_52F220                                    unsafe.Pointer
	cptr_sub_52F2E0                                    unsafe.Pointer
	cptr_sub_52F460                                    unsafe.Pointer
	cptr_sub_52F650                                    unsafe.Pointer
	cptr_sub_52F670                                    unsafe.Pointer
	cptr_sub_530100                                    unsafe.Pointer
	cptr_sub_530250                                    unsafe.Pointer
	cptr_sub_530270                                    unsafe.Pointer
	cptr_sub_5305D0                                    unsafe.Pointer
	cptr_sub_530650                                    unsafe.Pointer
	cptr_sub_530880                                    unsafe.Pointer
	cptr_sub_530A30_spell_execdur                      unsafe.Pointer
	cptr_sub_530CA0                                    unsafe.Pointer
	cptr_sub_530D30                                    unsafe.Pointer
	cptr_sub_531290                                    unsafe.Pointer
	cptr_sub_531490                                    unsafe.Pointer
	cptr_sub_5314F0                                    unsafe.Pointer
	cptr_sub_531560                                    unsafe.Pointer
	cptr_sub_531920                                    unsafe.Pointer
	cptr_sub_5319E0                                    unsafe.Pointer
	cptr_sub_531AF0                                    unsafe.Pointer
	cptr_sub_531E90                                    unsafe.Pointer
	cptr_sub_532040                                    unsafe.Pointer
	cptr_sub_532110                                    unsafe.Pointer
	cptr_sub_532390                                    unsafe.Pointer
	cptr_sub_532540                                    unsafe.Pointer
	cptr_sub_533EB0                                    unsafe.Pointer
	cptr_sub_5361B0                                    unsafe.Pointer
	cptr_sub_536260                                    unsafe.Pointer
	cptr_sub_5364E0                                    unsafe.Pointer
	cptr_sub_536550                                    unsafe.Pointer
	cptr_sub_536580                                    unsafe.Pointer
	cptr_sub_5365B0                                    unsafe.Pointer
	cptr_sub_536600                                    unsafe.Pointer
	cptr_sub_536B40                                    unsafe.Pointer
	cptr_sub_536D80                                    unsafe.Pointer
	cptr_sub_536DA0                                    unsafe.Pointer
	cptr_sub_536DE0                                    unsafe.Pointer
	cptr_sub_536E50                                    unsafe.Pointer
	cptr_sub_536E80                                    unsafe.Pointer
	cptr_sub_538510                                    unsafe.Pointer
	cptr_sub_5386A0                                    unsafe.Pointer
	cptr_sub_53A720                                    unsafe.Pointer
	cptr_sub_53B300                                    unsafe.Pointer
	cptr_sub_53BD10                                    unsafe.Pointer
	cptr_sub_53C140                                    unsafe.Pointer
	cptr_sub_53C240                                    unsafe.Pointer
	cptr_sub_53D8C0                                    unsafe.Pointer
	cptr_sub_53F830                                    unsafe.Pointer
	cptr_sub_53F930                                    unsafe.Pointer
	cptr_sub_544740                                    unsafe.Pointer
	cptr_sub_544750                                    unsafe.Pointer
	cptr_sub_544930                                    unsafe.Pointer
	cptr_sub_544940                                    unsafe.Pointer
	cptr_sub_544950                                    unsafe.Pointer
	cptr_sub_544B20                                    unsafe.Pointer
	cptr_sub_544D60                                    unsafe.Pointer
	cptr_sub_545210                                    unsafe.Pointer
	cptr_sub_545300                                    unsafe.Pointer
	cptr_sub_545340                                    unsafe.Pointer
	cptr_sub_5453E0                                    unsafe.Pointer
	cptr_sub_5456B0                                    unsafe.Pointer
	cptr_sub_5456C0                                    unsafe.Pointer
	cptr_sub_5456D0                                    unsafe.Pointer
	cptr_sub_545790                                    unsafe.Pointer
	cptr_sub_5457C0                                    unsafe.Pointer
	cptr_sub_546410                                    unsafe.Pointer
	cptr_sub_546420                                    unsafe.Pointer
	cptr_sub_548220                                    unsafe.Pointer
	cptr_sub_549270                                    unsafe.Pointer
	cptr_sub_5494C0                                    unsafe.Pointer
	cptr_sub_549D80                                    unsafe.Pointer
	cptr_sub_549E00                                    unsafe.Pointer
	cptr_sub_549E70                                    unsafe.Pointer
	cptr_sub_549E90                                    unsafe.Pointer
	cptr_sub_549FA0                                    unsafe.Pointer
	cptr_sub_54A250                                    unsafe.Pointer
	cptr_sub_54A310                                    unsafe.Pointer
	cptr_sub_54A750                                    unsafe.Pointer
	cptr_sub_54A7D0                                    unsafe.Pointer
	cptr_sub_54A850                                    unsafe.Pointer
	cptr_sub_54A890                                    unsafe.Pointer
	cptr_sub_54A900                                    unsafe.Pointer
	cptr_sub_54A950                                    unsafe.Pointer
	cptr_sub_54C950                                    unsafe.Pointer
	cptr_sub_54E850                                    unsafe.Pointer
	cptr_sub_54EF60                                    unsafe.Pointer
	cptr_winMainMenuAnimOutDoneFnc                     unsafe.Pointer
	cptr_winMainMenuAnimOutStartFnc                    unsafe.Pointer
)

func init() {
	cptr_nox_GlyphDrop_4ED500 = ccall.Register("nox_GlyphDrop_4ED500", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_GlyphDrop_4ED500(a.Int32(0), a.Int32(1), (*float2)(a.Ptr(2))))
	})
	cptr_nox_ai_action_pop_532100 = ccall.Register("nox_ai_action_pop_532100", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_ai_action_pop_532100((*nox_object_t)(a.Ptr(0))))
	})
	cptr_nox_bomberDead_54A150 = ccall.Register("nox_bomberDead_54A150", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_bomberDead_54A150((*nox_object_t)(a.Ptr(0))))
	})
	cptr_nox_client_drawGeneralCallback_4A2200 = ccall.Register("nox_client_drawGeneralCallback_4A2200", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_client_drawGeneralCallback_4A2200())
	})
	cptr_nox_client_mapSpecialRWObjectData_4AC610 = ccall.Register("nox_client_mapSpecialRWObjectData_4AC610", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_client_mapSpecialRWObjectData_4AC610())
	})
	cptr_nox_client_screenParticleDraw_489700 = ccall.Register("nox_client_screenParticleDraw_489700", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_client_screenParticleDraw_489700((*noxrender.Viewport)(a.Ptr(0)), (*nox_screenParticle)(a.Ptr(1))))
	})
	cptr_nox_client_wndQuestBriefProc_44E630 = ccall.Register("nox_client_wndQuestBriefProc_44E630", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_client_wndQuestBriefProc_44E630(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_game_showGameSel_4379F0 = ccall.Register("nox_game_showGameSel_4379F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_game_showGameSel_4379F0())
	})
	cptr_nox_game_showMainMenu_4A1C00 = ccall.Register("nox_game_showMainMenu_4A1C00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_game_showMainMenu_4A1C00())
	})
	cptr_nox_game_showOptions_4AA6B0 = ccall.Register("nox_game_showOptions_4AA6B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_game_showOptions_4AA6B0())
	})
	cptr_nox_game_showSelChar_4A4DB0 = ccall.Register("nox_game_showSelChar_4A4DB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_game_showSelChar_4A4DB0())
	})
	cptr_nox_game_showSelClass_4A4840 = ccall.Register("nox_game_showSelClass_4A4840", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_game_showSelClass_4A4840())
	})
	cptr_nox_game_showSelColor_4A5D00 = ccall.Register("nox_game_showSelColor_4A5D00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_game_showSelColor_4A5D00())
	})
	cptr_nox_game_switchStates_43C0A0 = ccall.Register("nox_game_switchStates_43C0A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_game_switchStates_43C0A0())
	})
	cptr_nox_input_reset_430140 = ccall.Register("nox_input_reset_430140", func(a *ccall.Args) ccall.Ret {
		nox_input_reset_430140(a.Int(0))
		return ccall.RetVoid()
	})
	cptr_nox_objectCollideDefault = ccall.Register("nox_objectCollideDefault", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_objectCollideDefault(a.Int32(0), a.Int32(1), (*float32)(a.Ptr(2))))
	})
	cptr_nox_objectDropAudEvent_4EE2F0 = ccall.Register("nox_objectDropAudEvent_4EE2F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_objectDropAudEvent_4EE2F0((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)), (*float2)(a.Ptr(2))))
	})
	cptr_nox_objectPickupAudEvent_4F3D50 = ccall.Register("nox_objectPickupAudEvent_4F3D50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_objectPickupAudEvent_4F3D50((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)), a.Int(2)))
	})
	cptr_nox_parse_thing_client_update = ccall.Register("nox_parse_thing_client_update", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_parse_thing_client_update((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_parse_thing_light_dir = ccall.Register("nox_parse_thing_light_dir", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_parse_thing_light_dir((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_parse_thing_light_penumbra = ccall.Register("nox_parse_thing_light_penumbra", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_parse_thing_light_penumbra((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_parse_thing_pretty_image = ccall.Register("nox_parse_thing_pretty_image", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_parse_thing_pretty_image((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_script_BecomeEnemy_516810 = ccall.Register("nox_script_BecomeEnemy_516810", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_BecomeEnemy_516810())
	})
	cptr_nox_script_BecomePet_5167D0 = ccall.Register("nox_script_BecomePet_5167D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_BecomePet_5167D0())
	})
	cptr_nox_script_GetQuestFloat_514C60 = ccall.Register("nox_script_GetQuestFloat_514C60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_GetQuestFloat_514C60())
	})
	cptr_nox_script_GetQuestInt_514C40 = ccall.Register("nox_script_GetQuestInt_514C40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_GetQuestInt_514C40())
	})
	cptr_nox_script_GiveExp_516190 = ccall.Register("nox_script_GiveExp_516190", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_GiveExp_516190())
	})
	cptr_nox_script_JournalDelete_515550 = ccall.Register("nox_script_JournalDelete_515550", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_JournalDelete_515550())
	})
	cptr_nox_script_JournalEdit_5155A0 = ccall.Register("nox_script_JournalEdit_5155A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_JournalEdit_5155A0())
	})
	cptr_nox_script_OblivionGive_516890 = ccall.Register("nox_script_OblivionGive_516890", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_OblivionGive_516890())
	})
	cptr_nox_script_ResetQuestStatus_514C90 = ccall.Register("nox_script_ResetQuestStatus_514C90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_ResetQuestStatus_514C90())
	})
	cptr_nox_script_SetQuestFloat_514C10 = ccall.Register("nox_script_SetQuestFloat_514C10", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_SetQuestFloat_514C10())
	})
	cptr_nox_script_SetQuestInt_514BE0 = ccall.Register("nox_script_SetQuestInt_514BE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_SetQuestInt_514BE0())
	})
	cptr_nox_script_SetRoamFlagGroup_515CB0 = ccall.Register("nox_script_SetRoamFlagGroup_515CB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_SetRoamFlagGroup_515CB0())
	})
	cptr_nox_script_SetRoamFlag_515C40 = ccall.Register("nox_script_SetRoamFlag_515C40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_SetRoamFlag_515C40(a.Int32(0)))
	})
	cptr_nox_script_builtin_516790 = ccall.Register("nox_script_builtin_516790", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_builtin_516790(a.Ptr(0)))
	})
	cptr_nox_script_builtin_516850 = ccall.Register("nox_script_builtin_516850", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_script_builtin_516850(a.Ptr(0)))
	})
	cptr_nox_server_handler_PlayerDamage_4E17B0 = ccall.Register("nox_server_handler_PlayerDamage_4E17B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_server_handler_PlayerDamage_4E17B0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_nox_strcmpi = ccall.Register("nox_strcmpi", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_strcmpi((*int8)(a.Ptr(0)), (*int8)(a.Ptr(1))))
	})
	cptr_nox_thing_animate_draw = ccall.Register("nox_thing_animate_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_animate_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_animate_state_draw = ccall.Register("nox_thing_animate_state_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_thing_animate_state_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_armor_animate_draw = ccall.Register("nox_thing_armor_animate_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_armor_animate_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_armor_draw = ccall.Register("nox_thing_armor_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_armor_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_arrow_draw = ccall.Register("nox_thing_arrow_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_arrow_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_arrow_tail_link_draw = ccall.Register("nox_thing_arrow_tail_link_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_arrow_tail_link_draw((*uint32)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_base_draw = ccall.Register("nox_thing_base_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_base_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_black_powder_draw = ccall.Register("nox_thing_black_powder_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_black_powder_draw((*uint32)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_blue_rain_draw = ccall.Register("nox_thing_blue_rain_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_blue_rain_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_blue_rain_spark_draw = ccall.Register("nox_thing_blue_rain_spark_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_blue_rain_spark_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_blue_spark_draw = ccall.Register("nox_thing_blue_spark_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_blue_spark_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_boulder_draw = ccall.Register("nox_thing_boulder_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_boulder_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_bubble_draw = ccall.Register("nox_thing_bubble_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_bubble_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_chain_lightning_bolt_draw = ccall.Register("nox_thing_chain_lightning_bolt_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_chain_lightning_bolt_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_cond_animate_draw = ccall.Register("nox_thing_cond_animate_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_cond_animate_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_cyan_spark_draw = ccall.Register("nox_thing_cyan_spark_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_cyan_spark_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_death_ball_spark_draw = ccall.Register("nox_thing_death_ball_spark_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_death_ball_spark_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_debug_draw = ccall.Register("nox_thing_debug_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_thing_debug_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_door_draw = ccall.Register("nox_thing_door_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_door_draw((*uint32)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_drain_mana_draw = ccall.Register("nox_thing_drain_mana_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_drain_mana_draw())
	})
	cptr_nox_thing_energy_bolt_draw = ccall.Register("nox_thing_energy_bolt_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_energy_bolt_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_flag_draw = ccall.Register("nox_thing_flag_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_flag_draw((*int32)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_glow_orb_draw = ccall.Register("nox_thing_glow_orb_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_glow_orb_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_glow_orb_move_draw = ccall.Register("nox_thing_glow_orb_move_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_glow_orb_move_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_glyph_draw = ccall.Register("nox_thing_glyph_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_glyph_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_green_bolt_draw = ccall.Register("nox_thing_green_bolt_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_green_bolt_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_green_spark_draw = ccall.Register("nox_thing_green_spark_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_green_spark_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_harpoon_draw = ccall.Register("nox_thing_harpoon_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_harpoon_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_harpoon_rope_draw = ccall.Register("nox_thing_harpoon_rope_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_harpoon_rope_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_levelup_draw = ccall.Register("nox_thing_levelup_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_levelup_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_lightning_draw = ccall.Register("nox_thing_lightning_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_lightning_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_magic_draw = ccall.Register("nox_thing_magic_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_magic_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_magic_missle_draw = ccall.Register("nox_thing_magic_missle_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_magic_missle_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_magic_missle_tail_link_draw = ccall.Register("nox_thing_magic_missle_tail_link_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_magic_missle_tail_link_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_magic_sparkle_draw = ccall.Register("nox_thing_magic_sparkle_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_magic_sparkle_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_magic_tail_link_draw = ccall.Register("nox_thing_magic_tail_link_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_magic_tail_link_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_maiden_draw = ccall.Register("nox_thing_maiden_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_maiden_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_monster_draw = ccall.Register("nox_thing_monster_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_thing_monster_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_monster_gen_draw = ccall.Register("nox_thing_monster_gen_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_monster_gen_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_npc_draw = ccall.Register("nox_thing_npc_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_thing_npc_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_oblivion_up_draw = ccall.Register("nox_thing_oblivion_up_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_oblivion_up_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_particle_draw = ccall.Register("nox_thing_particle_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_particle_draw(a.Int32(0), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_pixie_draw = ccall.Register("nox_thing_pixie_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_pixie_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_pixie_dust_draw = ccall.Register("nox_thing_pixie_dust_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_pixie_dust_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_plasma_draw = ccall.Register("nox_thing_plasma_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_plasma_draw((*int32)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_player_draw = ccall.Register("nox_thing_player_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_thing_player_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_player_waypoint_draw = ccall.Register("nox_thing_player_waypoint_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_player_waypoint_draw(a.Int32(0), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_pressure_plate_draw = ccall.Register("nox_thing_pressure_plate_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_pressure_plate_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_rain_orb_draw = ccall.Register("nox_thing_rain_orb_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_rain_orb_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_red_spark_draw = ccall.Register("nox_thing_red_spark_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_red_spark_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_released_soul_draw = ccall.Register("nox_thing_released_soul_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_thing_released_soul_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_slave_draw = ccall.Register("nox_thing_slave_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_slave_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_spherical_shield_draw = ccall.Register("nox_thing_spherical_shield_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_spherical_shield_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_spider_spit_draw = ccall.Register("nox_thing_spider_spit_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_spider_spit_draw((*uint32)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_static_draw = ccall.Register("nox_thing_static_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_static_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_static_random_draw = ccall.Register("nox_thing_static_random_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_static_random_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_summon_effect_draw = ccall.Register("nox_thing_summon_effect_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_summon_effect_draw((*int32)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_trigger_draw = ccall.Register("nox_thing_trigger_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_trigger_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_undead_killer_draw = ccall.Register("nox_thing_undead_killer_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_undead_killer_draw((*noxrender.Viewport)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_vector_animate_draw = ccall.Register("nox_thing_vector_animate_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_thing_vector_animate_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_violet_spark_draw = ccall.Register("nox_thing_violet_spark_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_violet_spark_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_vortex_draw = ccall.Register("nox_thing_vortex_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_vortex_draw((*int32)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_weak_arrow_draw = ccall.Register("nox_thing_weak_arrow_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_weak_arrow_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_weak_arrow_tail_link_draw = ccall.Register("nox_thing_weak_arrow_tail_link_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_weak_arrow_tail_link_draw((*uint32)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_weapon_animate_draw = ccall.Register("nox_thing_weapon_animate_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_weapon_animate_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_weapon_draw = ccall.Register("nox_thing_weapon_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_weapon_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_white_spark_draw = ccall.Register("nox_thing_white_spark_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_white_spark_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_thing_yellow_spark_draw = ccall.Register("nox_thing_yellow_spark_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_thing_yellow_spark_draw((*nox_draw_viewport_t)(a.Ptr(0)), (*nox_drawable)(a.Ptr(1))))
	})
	cptr_nox_things_animate_draw_parse = ccall.Register("nox_things_animate_draw_parse", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_things_animate_draw_parse((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_things_animate_state_draw_parse = ccall.Register("nox_things_animate_state_draw_parse", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_things_animate_state_draw_parse((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_things_cond_animate_draw_parse = ccall.Register("nox_things_cond_animate_draw_parse", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_things_cond_animate_draw_parse((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_things_door_draw_parse = ccall.Register("nox_things_door_draw_parse", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_things_door_draw_parse((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_things_slave_draw_parse = ccall.Register("nox_things_slave_draw_parse", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_things_slave_draw_parse((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_things_static_draw_parse = ccall.Register("nox_things_static_draw_parse", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_things_static_draw_parse((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_things_static_random_draw_parse = ccall.Register("nox_things_static_random_draw_parse", func(a *ccall.Args) ccall.Ret {
		return ccall.RetBool(nox_things_static_random_draw_parse((*nox_thing)(a.Ptr(0)), (*nox_memfile)(a.Ptr(1)), (*int8)(a.Ptr(2))))
	})
	cptr_nox_xxx_Proc_46F070 = ccall.Register("nox_xxx_Proc_46F070", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_Proc_46F070())
	})
	cptr_nox_xxx_XFerAbilityReward_4F6240 = ccall.Register("nox_xxx_XFerAbilityReward_4F6240", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerAbilityReward_4F6240((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerAmmo_4F6B20 = ccall.Register("nox_xxx_XFerAmmo_4F6B20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerAmmo_4F6B20((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerArmor_4F6860 = ccall.Register("nox_xxx_XFerArmor_4F6860", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerArmor_4F6860((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerDefault_4F49A0 = ccall.Register("nox_xxx_XFerDefault_4F49A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_XFerDefault_4F49A0((*nox_object_t)(a.Ptr(0)), a.Ptr(1)))
	})
	cptr_nox_xxx_XFerDoor_4F4CB0 = ccall.Register("nox_xxx_XFerDoor_4F4CB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerDoor_4F4CB0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerElevatorShaft_4F54A0 = ccall.Register("nox_xxx_XFerElevatorShaft_4F54A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerElevatorShaft_4F54A0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerElevator_4F53D0 = ccall.Register("nox_xxx_XFerElevator_4F53D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerElevator_4F53D0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerExit_4F4B90 = ccall.Register("nox_xxx_XFerExit_4F4B90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerExit_4F4B90((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerFieldGuide_4F6390 = ccall.Register("nox_xxx_XFerFieldGuide_4F6390", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerFieldGuide_4F6390((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerGlyph_4F5890 = ccall.Register("nox_xxx_XFerGlyph_4F5890", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerGlyph_4F5890((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerGold_4F6EC0 = ccall.Register("nox_xxx_XFerGold_4F6EC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerGold_4F6EC0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerHole_4F51D0 = ccall.Register("nox_xxx_XFerHole_4F51D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerHole_4F51D0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerInvLight_4F5AA0 = ccall.Register("nox_xxx_XFerInvLight_4F5AA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerInvLight_4F5AA0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerMonsterGen_4F7130 = ccall.Register("nox_xxx_XFerMonsterGen_4F7130", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerMonsterGen_4F7130((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerMonster_528DB0 = ccall.Register("nox_xxx_XFerMonster_528DB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerMonster_528DB0((*nox_object_t)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerMover_4F5730 = ccall.Register("nox_xxx_XFerMover_4F5730", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerMover_4F5730((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerNPC_52ADE0 = ccall.Register("nox_xxx_XFerNPC_52ADE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerNPC_52ADE0((*nox_object_t)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerObelisk_4F6F60 = ccall.Register("nox_xxx_XFerObelisk_4F6F60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerObelisk_4F6F60((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerReadable_4F4AB0 = ccall.Register("nox_xxx_XFerReadable_4F4AB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerReadable_4F4AB0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerRewardMarker_4F74D0 = ccall.Register("nox_xxx_XFerRewardMarker_4F74D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerRewardMarker_4F74D0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerSentry_4F5E50 = ccall.Register("nox_xxx_XFerSentry_4F5E50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerSentry_4F5E50((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerSpellPagePedistal_4F4A20 = ccall.Register("nox_xxx_XFerSpellPagePedistal_4F4A20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerSpellPagePedistal_4F4A20((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerSpellReward_4F5F30 = ccall.Register("nox_xxx_XFerSpellReward_4F5F30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerSpellReward_4F5F30((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerTeam_4F6D20 = ccall.Register("nox_xxx_XFerTeam_4F6D20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerTeam_4F6D20((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerToxicCloud_4F70A0 = ccall.Register("nox_xxx_XFerToxicCloud_4F70A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerToxicCloud_4F70A0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerTransporter_4F5300 = ccall.Register("nox_xxx_XFerTransporter_4F5300", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerTransporter_4F5300((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XFerWeapon_4F64A0 = ccall.Register("nox_xxx_XFerWeapon_4F64A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XFerWeapon_4F64A0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_XorEaxEaxSub_464BA0 = ccall.Register("nox_xxx_XorEaxEaxSub_464BA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_XorEaxEaxSub_464BA0())
	})
	cptr_nox_xxx___mkgmtime_538280 = ccall.Register("nox_xxx___mkgmtime_538280", func(a *ccall.Args) ccall.Ret {
		nox_xxx___mkgmtime_538280((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_attribContinualReplen_4E02C0 = ccall.Register("nox_xxx_attribContinualReplen_4E02C0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_attribContinualReplen_4E02C0((*server.ModifierEff)(a.Ptr(0)), (*uint32)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_blueFREffect_4E05F0 = ccall.Register("nox_xxx_blueFREffect_4E05F0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_blueFREffect_4E05F0(a.Ptr(0), (*nox_object_t)(a.Ptr(1)), (*nox_object_t)(a.Ptr(2)), (*nox_object_t)(a.Ptr(3)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_bookChildWndProcMB_45B360 = ccall.Register("nox_xxx_bookChildWndProcMB_45B360", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_bookChildWndProcMB_45B360((*uint32)(a.Ptr(0)), a.Uint32(1)))
	})
	cptr_nox_xxx_bookClickCreature_45B200 = ccall.Register("nox_xxx_bookClickCreature_45B200", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_bookClickCreature_45B200())
	})
	cptr_nox_xxx_bookClickSpell_45B1F0 = ccall.Register("nox_xxx_bookClickSpell_45B1F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_bookClickSpell_45B1F0())
	})
	cptr_nox_xxx_bookDrawFn_45C7D0 = ccall.Register("nox_xxx_bookDrawFn_45C7D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_bookDrawFn_45C7D0((*nox_window)(a.Ptr(0))))
	})
	cptr_nox_xxx_bookDrawIconFn_45CB30 = ccall.Register("nox_xxx_bookDrawIconFn_45CB30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_bookDrawIconFn_45CB30((*nox_window)(a.Ptr(0))))
	})
	cptr_nox_xxx_bookDrawList_45BD40 = ccall.Register("nox_xxx_bookDrawList_45BD40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_bookDrawList_45BD40((*nox_window)(a.Ptr(0))))
	})
	cptr_nox_xxx_bookListWndProc_45B5F0 = ccall.Register("nox_xxx_bookListWndProc_45B5F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_bookListWndProc_45B5F0((*nox_window)(a.Ptr(0)), a.Uint32(1), a.Uint32(2)))
	})
	cptr_nox_xxx_bookWndFn_45CC10 = ccall.Register("nox_xxx_bookWndFn_45CC10", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_bookWndFn_45CC10((*uint32)(a.Ptr(0)), a.Int32(1), a.Uint32(2)))
	})
	cptr_nox_xxx_bookWndProc_45B070 = ccall.Register("nox_xxx_bookWndProc_45B070", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_bookWndProc_45B070(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_book_45B210 = ccall.Register("nox_xxx_book_45B210", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_book_45B210(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_book_45BD30 = ccall.Register("nox_xxx_book_45BD30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_book_45BD30(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_book_45CF00 = ccall.Register("nox_xxx_book_45CF00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_book_45CF00((*uint32)(a.Ptr(0))))
	})
	cptr_nox_xxx_breakInit_4F0570 = ccall.Register("nox_xxx_breakInit_4F0570", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_breakInit_4F0570(a.Int32(0))))
	})
	cptr_nox_xxx_buff_4DFD80 = ccall.Register("nox_xxx_buff_4DFD80", func(a *ccall.Args) ccall.Ret {
		nox_xxx_buff_4DFD80(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_castBurn_52C3E0 = ccall.Register("nox_xxx_castBurn_52C3E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castBurn_52C3E0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), (*server.SpellAcceptArg)(a.Ptr(4))))
	})
	cptr_nox_xxx_castConfuse_52C1E0 = ccall.Register("nox_xxx_castConfuse_52C1E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castConfuse_52C1E0(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3), (*int32)(a.Ptr(4)), a.Int8(5)))
	})
	cptr_nox_xxx_castCurePoison_52CDB0 = ccall.Register("nox_xxx_castCurePoison_52CDB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castCurePoison_52CDB0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), (*int32)(a.Ptr(4)), a.Int32(5)))
	})
	cptr_nox_xxx_castEquake_52DE40 = ccall.Register("nox_xxx_castEquake_52DE40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castEquake_52DE40(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4), a.Int32(5)))
	})
	cptr_nox_xxx_castFireball_52C790 = ccall.Register("nox_xxx_castFireball_52C790", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castFireball_52C790(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4), a.Int32(5)))
	})
	cptr_nox_xxx_castFist_52D3C0 = ccall.Register("nox_xxx_castFist_52D3C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castFist_52D3C0(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3), (*server.SpellAcceptArg)(a.Ptr(4)), a.Int32(5)))
	})
	cptr_nox_xxx_castFumble_52C060 = ccall.Register("nox_xxx_castFumble_52C060", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castFumble_52C060(a.Int32(0), a.Int32(1), a.Int32(2), (*server.Object)(a.Ptr(3)), (*int32)(a.Ptr(4))))
	})
	cptr_nox_xxx_castLock_52CE90 = ccall.Register("nox_xxx_castLock_52CE90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castLock_52CE90(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_castMeteorShower_52D8A0 = ccall.Register("nox_xxx_castMeteorShower_52D8A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castMeteorShower_52D8A0(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3), (*server.SpellAcceptArg)(a.Ptr(4)), a.Int32(5)))
	})
	cptr_nox_xxx_castMeteor_52D9D0 = ccall.Register("nox_xxx_castMeteor_52D9D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castMeteor_52D9D0(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3), (*server.SpellAcceptArg)(a.Ptr(4)), a.Int32(5)))
	})
	cptr_nox_xxx_castPixies_540440 = ccall.Register("nox_xxx_castPixies_540440", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castPixies_540440(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4), a.Int32(5)))
	})
	cptr_nox_xxx_castPoison_52C720 = ccall.Register("nox_xxx_castPoison_52C720", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castPoison_52C720(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3), (*int32)(a.Ptr(4)), a.Int32(5)))
	})
	cptr_nox_xxx_castPull_52BFA0 = ccall.Register("nox_xxx_castPull_52BFA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castPull_52BFA0(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), (*server.Object)(a.Ptr(3)), a.Int32(4), a.Int32(5)))
	})
	cptr_nox_xxx_castPush_52C000 = ccall.Register("nox_xxx_castPush_52C000", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castPush_52C000(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), (*server.Object)(a.Ptr(3)), a.Int32(4), a.Int32(5)))
	})
	cptr_nox_xxx_castShield1_52F5A0 = ccall.Register("nox_xxx_castShield1_52F5A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castShield1_52F5A0((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_castSpellByUser_4FDD20 = ccall.Register("nox_xxx_castSpellByUser_4FDD20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_castSpellByUser_4FDD20(a.Int(0), (*nox_object_t)(a.Ptr(1)), a.Ptr(2)))
	})
	cptr_nox_xxx_castSpellWinkORrestoreHealth_52BF20 = ccall.Register("nox_xxx_castSpellWinkORrestoreHealth_52BF20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castSpellWinkORrestoreHealth_52BF20(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), (*int32)(a.Ptr(4))))
	})
	cptr_nox_xxx_castStun_52C2C0 = ccall.Register("nox_xxx_castStun_52C2C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castStun_52C2C0(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3), (*int32)(a.Ptr(4)), a.Int8(5)))
	})
	cptr_nox_xxx_castTTT_530B70 = ccall.Register("nox_xxx_castTTT_530B70", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castTTT_530B70((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_castTele_530820 = ccall.Register("nox_xxx_castTele_530820", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castTele_530820((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_castTelekinesis_52D330 = ccall.Register("nox_xxx_castTelekinesis_52D330", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castTelekinesis_52D330(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), (*int32)(a.Ptr(4)), a.Int8(5)))
	})
	cptr_nox_xxx_castToxicCloud_52DB60 = ccall.Register("nox_xxx_castToxicCloud_52DB60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_castToxicCloud_52DB60(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3), (*server.SpellAcceptArg)(a.Ptr(4))))
	})
	cptr_nox_xxx_changeOwner_52BE40 = ccall.Register("nox_xxx_changeOwner_52BE40", func(a *ccall.Args) ccall.Ret {
		nox_xxx_changeOwner_52BE40((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_charmCreature1_5011F0 = ccall.Register("nox_xxx_charmCreature1_5011F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_charmCreature1_5011F0((*int32)(a.Ptr(0))))
	})
	cptr_nox_xxx_charmCreature2_501690 = ccall.Register("nox_xxx_charmCreature2_501690", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_charmCreature2_501690((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_charmCreatureFinish_5013E0 = ccall.Register("nox_xxx_charmCreatureFinish_5013E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_charmCreatureFinish_5013E0((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_checkPoisonProtectEnch_4DFDE0 = ccall.Register("nox_xxx_checkPoisonProtectEnch_4DFDE0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_checkPoisonProtectEnch_4DFDE0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_cliDrawConnectedLoop_43B360 = ccall.Register("nox_xxx_cliDrawConnectedLoop_43B360", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_cliDrawConnectedLoop_43B360())
	})
	cptr_nox_xxx_clientOnCursorHover_477050 = ccall.Register("nox_xxx_clientOnCursorHover_477050", func(a *ccall.Args) ccall.Ret {
		nox_xxx_clientOnCursorHover_477050(a.Int32(0), (*int2)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_clientOrderCreature_4C2A60 = ccall.Register("nox_xxx_clientOrderCreature_4C2A60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_clientOrderCreature_4C2A60((*windowWidgetInt299)(a.Ptr(0)), a.Uint32(1)))
	})
	cptr_nox_xxx_collideAnkhQuest_4EBF40 = ccall.Register("nox_xxx_collideAnkhQuest_4EBF40", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideAnkhQuest_4EBF40(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideArrow_4EB490 = ccall.Register("nox_xxx_collideArrow_4EB490", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideArrow_4EB490(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideBall_4EBA00 = ccall.Register("nox_xxx_collideBall_4EBA00", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideBall_4EBA00(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideBearTrap_4EB890 = ccall.Register("nox_xxx_collideBearTrap_4EB890", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideBearTrap_4EB890((*int32)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideBomb_4E96F0 = ccall.Register("nox_xxx_collideBomb_4E96F0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideBomb_4E96F0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideBoom_4E9770 = ccall.Register("nox_xxx_collideBoom_4E9770", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideBoom_4E9770(a.Int32(0), a.Int32(1), (*float32)(a.Ptr(2)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideChakram_4EAF00 = ccall.Register("nox_xxx_collideChakram_4EAF00", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideChakram_4EAF00(a.Int32(0), a.Int32(1), (*float32)(a.Ptr(2)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideChest_4E9C40 = ccall.Register("nox_xxx_collideChest_4E9C40", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideChest_4E9C40((*uint32)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideDamageLoad_536E10 = ccall.Register("nox_xxx_collideDamageLoad_536E10", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_collideDamageLoad_536E10((*int8)(a.Ptr(0)), (*collideDamage145)(a.Ptr(1))))
	})
	cptr_nox_xxx_collideDamage_4E9430 = ccall.Register("nox_xxx_collideDamage_4E9430", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideDamage_4E9430(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideDeathBallFragment_4E9FE0 = ccall.Register("nox_xxx_collideDeathBallFragment_4E9FE0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideDeathBallFragment_4E9FE0(a.Int32(0), a.Int32(1), (*float32)(a.Ptr(2)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideDeathBall_4E9E90 = ccall.Register("nox_xxx_collideDeathBall_4E9E90", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideDeathBall_4E9E90((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)), (*float32)(a.Ptr(2)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideDie_4E99B0 = ccall.Register("nox_xxx_collideDie_4E99B0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideDie_4E99B0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideDoor_4E8AC0 = ccall.Register("nox_xxx_collideDoor_4E8AC0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideDoor_4E8AC0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideExit_4E9090 = ccall.Register("nox_xxx_collideExit_4E9090", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideExit_4E9090(a.Int32(0), a.Int32(1), a.Int32(2))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideFist_4EADF0 = ccall.Register("nox_xxx_collideFist_4EADF0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideFist_4EADF0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideGlyph_4E9A00 = ccall.Register("nox_xxx_collideGlyph_4E9A00", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideGlyph_4E9A00((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideHarpoon_4EB6A0 = ccall.Register("nox_xxx_collideHarpoon_4EB6A0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideHarpoon_4EB6A0((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideHomeBase_4EBB80 = ccall.Register("nox_xxx_collideHomeBase_4EBB80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt16(nox_xxx_collideHomeBase_4EBB80(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_collideManadrain_4E9490 = ccall.Register("nox_xxx_collideManadrain_4E9490", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideManadrain_4E9490(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideMimic_4E83D0 = ccall.Register("nox_xxx_collideMimic_4E83D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_collideMimic_4E83D0(a.Int32(0), a.Int32(1))))
	})
	cptr_nox_xxx_collideMonsterArrow_4EB800 = ccall.Register("nox_xxx_collideMonsterArrow_4EB800", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideMonsterArrow_4EB800(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideMonsterEventProc_4E83B0 = ccall.Register("nox_xxx_collideMonsterEventProc_4E83B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_collideMonsterEventProc_4E83B0(a.Int32(0), (*server.Object)(a.Ptr(1)))))
	})
	cptr_nox_xxx_collideMonsterGen_4EBE10 = ccall.Register("nox_xxx_collideMonsterGen_4EBE10", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideMonsterGen_4EBE10(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collidePentagram_4EAB20 = ccall.Register("nox_xxx_collidePentagram_4EAB20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_collidePentagram_4EAB20(a.Int32(0)))
	})
	cptr_nox_xxx_collidePickup_4E8DF0 = ccall.Register("nox_xxx_collidePickup_4E8DF0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_collidePickup_4E8DF0(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_collidePixie_4EA080 = ccall.Register("nox_xxx_collidePixie_4EA080", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collidePixie_4EA080(a.Int32(0), a.Int32(1), (*float32)(a.Ptr(2)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collidePlayer_4E8460 = ccall.Register("nox_xxx_collidePlayer_4E8460", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collidePlayer_4E8460(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collidePoisonGasTrap_4EB910 = ccall.Register("nox_xxx_collidePoisonGasTrap_4EB910", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collidePoisonGasTrap_4EB910((*int32)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideProjectileGeneric_4E87B0 = ccall.Register("nox_xxx_collideProjectileGeneric_4E87B0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideProjectileGeneric_4E87B0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideProjectileSpark_4E8880 = ccall.Register("nox_xxx_collideProjectileSpark_4E8880", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideProjectileSpark_4E8880(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideSign_4EAB40 = ccall.Register("nox_xxx_collideSign_4EAB40", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideSign_4EAB40(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideSpark_4EA300 = ccall.Register("nox_xxx_collideSpark_4EA300", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideSpark_4EA300(a.Int32(0), a.Int32(1), (*float32)(a.Ptr(2)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideSpellPedestal_4EAD20 = ccall.Register("nox_xxx_collideSpellPedestal_4EAD20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_collideSpellPedestal_4EAD20((*server.Object)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_collideSulphurShot2_4E9D80 = ccall.Register("nox_xxx_collideSulphurShot2_4E9D80", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideSulphurShot2_4E9D80(a.Int32(0), a.Int32(1), (*float32)(a.Ptr(2)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideSulphurShot_4E9E50 = ccall.Register("nox_xxx_collideSulphurShot_4E9E50", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideSulphurShot_4E9E50(a.Int32(0), a.Int32(1), a.Int32(2))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideTeleportWake_4EAE30 = ccall.Register("nox_xxx_collideTeleportWake_4EAE30", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideTeleportWake_4EAE30((*server.Object)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideTrapDoor_4EAB60 = ccall.Register("nox_xxx_collideTrapDoor_4EAB60", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideTrapDoor_4EAB60(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideTrigger_54FCD0 = ccall.Register("nox_xxx_collideTrigger_54FCD0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideTrigger_54FCD0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideUndeadKiller_4EBD40 = ccall.Register("nox_xxx_collideUndeadKiller_4EBD40", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideUndeadKiller_4EBD40(a.Int32(0), a.Int32(1), a.Int32(2))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideWallReflectSpark_4EA200 = ccall.Register("nox_xxx_collideWallReflectSpark_4EA200", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideWallReflectSpark_4EA200(a.Int32(0), a.Int32(1), (*float2)(a.Ptr(2)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_collideWebbing_4EA380 = ccall.Register("nox_xxx_collideWebbing_4EA380", func(a *ccall.Args) ccall.Ret {
		nox_xxx_collideWebbing_4EA380(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_confuseEffect_4E0670 = ccall.Register("nox_xxx_confuseEffect_4E0670", func(a *ccall.Args) ccall.Ret {
		nox_xxx_confuseEffect_4E0670((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_createFnAnim_54CA50 = ccall.Register("nox_xxx_createFnAnim_54CA50", func(a *ccall.Args) ccall.Ret {
		nox_xxx_createFnAnim_54CA50((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_createFnObelisk_54CA10 = ccall.Register("nox_xxx_createFnObelisk_54CA10", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_createFnObelisk_54CA10(a.Int32(0)))
	})
	cptr_nox_xxx_createMonsterGen_54CA90 = ccall.Register("nox_xxx_createMonsterGen_54CA90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_createMonsterGen_54CA90((*server.Object)(a.Ptr(0)))))
	})
	cptr_nox_xxx_createRewardMarker_54CAC0 = ccall.Register("nox_xxx_createRewardMarker_54CAC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_createRewardMarker_54CAC0((*server.Object)(a.Ptr(0)))))
	})
	cptr_nox_xxx_createTrigger_54CA60 = ccall.Register("nox_xxx_createTrigger_54CA60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_createTrigger_54CA60((*server.Object)(a.Ptr(0)))))
	})
	cptr_nox_xxx_createWeapon_54C710 = ccall.Register("nox_xxx_createWeapon_54C710", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_createWeapon_54C710((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_damageArmor_4E1500 = ccall.Register("nox_xxx_damageArmor_4E1500", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_damageArmor_4E1500(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_nox_xxx_damageBlackPowder_4E2560 = ccall.Register("nox_xxx_damageBlackPowder_4E2560", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_damageBlackPowder_4E2560(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_nox_xxx_damageDefaultProc_4E0B30 = ccall.Register("nox_xxx_damageDefaultProc_4E0B30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_damageDefaultProc_4E0B30(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_nox_xxx_damageFlammable_4E2520 = ccall.Register("nox_xxx_damageFlammable_4E2520", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_damageFlammable_4E2520(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_nox_xxx_damageMonsterGen_4E27D0 = ccall.Register("nox_xxx_damageMonsterGen_4E27D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_damageMonsterGen_4E27D0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_nox_xxx_dieArmor_54E170_obj_die = ccall.Register("nox_xxx_dieArmor_54E170_obj_die", func(a *ccall.Args) ccall.Ret {
		nox_xxx_dieArmor_54E170_obj_die(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_dieBarrel_54DFA0 = ccall.Register("nox_xxx_dieBarrel_54DFA0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_dieBarrel_54DFA0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_dieBoulder_54E4B0 = ccall.Register("nox_xxx_dieBoulder_54E4B0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_dieBoulder_54E4B0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_dieCreateObject_54E010 = ccall.Register("nox_xxx_dieCreateObject_54E010", func(a *ccall.Args) ccall.Ret {
		nox_xxx_dieCreateObject_54E010(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_dieGameBall_54E620 = ccall.Register("nox_xxx_dieGameBall_54E620", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_dieGameBall_54E620(a.Int32(0)))
	})
	cptr_nox_xxx_dieGlyph_54DF30 = ccall.Register("nox_xxx_dieGlyph_54DF30", func(a *ccall.Args) ccall.Ret {
		nox_xxx_dieGlyph_54DF30((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_dieImpEgg_54CAE0 = ccall.Register("nox_xxx_dieImpEgg_54CAE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_dieImpEgg_54CAE0(a.Int32(0)))
	})
	cptr_nox_xxx_dieMarker_54E460 = ccall.Register("nox_xxx_dieMarker_54E460", func(a *ccall.Args) ccall.Ret {
		nox_xxx_dieMarker_54E460(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_dieMonsterGen_54E630 = ccall.Register("nox_xxx_dieMonsterGen_54E630", func(a *ccall.Args) ccall.Ret {
		nox_xxx_dieMonsterGen_54E630(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_diePlayer_54D2B0 = ccall.Register("nox_xxx_diePlayer_54D2B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_diePlayer_54D2B0(a.Int32(0)))
	})
	cptr_nox_xxx_diePolyp_54CB10 = ccall.Register("nox_xxx_diePolyp_54CB10", func(a *ccall.Args) ccall.Ret {
		nox_xxx_diePolyp_54CB10(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_diePotion_54CBB0 = ccall.Register("nox_xxx_diePotion_54CBB0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_diePotion_54CBB0((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_dieSpawnObject_54E070 = ccall.Register("nox_xxx_dieSpawnObject_54E070", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt16(nox_xxx_dieSpawnObject_54E070(a.Int32(0)))
	})
	cptr_nox_xxx_dieWeapon_54E370_obj_die = ccall.Register("nox_xxx_dieWeapon_54E370_obj_die", func(a *ccall.Args) ccall.Ret {
		nox_xxx_dieWeapon_54E370_obj_die(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_drainMEffect_4E0740 = ccall.Register("nox_xxx_drainMEffect_4E0740", func(a *ccall.Args) ccall.Ret {
		nox_xxx_drainMEffect_4E0740((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3), (*int32)(a.Ptr(4)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_drawHealthManaBar_471C00 = ccall.Register("nox_xxx_drawHealthManaBar_471C00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_drawHealthManaBar_471C00(a.Int32(0)))
	})
	cptr_nox_xxx_drawTexEdgesProbably_481900 = ccall.Register("nox_xxx_drawTexEdgesProbably_481900", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_drawTexEdgesProbably_481900((*int2)(a.Ptr(0)), (*tileEdgeRef)(a.Ptr(1))))
	})
	cptr_nox_xxx_dropAnkhTradable_4EE370 = ccall.Register("nox_xxx_dropAnkhTradable_4EE370", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_dropAnkhTradable_4EE370((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)), (*float2)(a.Ptr(2))))
	})
	cptr_nox_xxx_dropArmor_53EB70 = ccall.Register("nox_xxx_dropArmor_53EB70", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_dropArmor_53EB70((*nox_object_t)(a.Ptr(0)), (*uint32)(a.Ptr(1)), (*float2)(a.Ptr(2))))
	})
	cptr_nox_xxx_dropCrown_4ED5E0 = ccall.Register("nox_xxx_dropCrown_4ED5E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_dropCrown_4ED5E0(a.Int32(0), a.Int32(1), (*float2)(a.Ptr(2))))
	})
	cptr_nox_xxx_dropDefault_4ED290 = ccall.Register("nox_xxx_dropDefault_4ED290", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_dropDefault_4ED290((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)), (*float2)(a.Ptr(2))))
	})
	cptr_nox_xxx_dropFood_4EDE50 = ccall.Register("nox_xxx_dropFood_4EDE50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_dropFood_4EDE50((*nox_object_t)(a.Ptr(0)), a.Int32(1), (*float2)(a.Ptr(2))))
	})
	cptr_nox_xxx_dropTrap_4ED580 = ccall.Register("nox_xxx_dropTrap_4ED580", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_dropTrap_4ED580(a.Int32(0), (*nox_object_t)(a.Ptr(1)), (*float2)(a.Ptr(2))))
	})
	cptr_nox_xxx_dropTreasure_4ED710 = ccall.Register("nox_xxx_dropTreasure_4ED710", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_dropTreasure_4ED710(a.Int32(0), (*nox_object_t)(a.Ptr(1)), (*float2)(a.Ptr(2))))
	})
	cptr_nox_xxx_dropWeapon_53AB10 = ccall.Register("nox_xxx_dropWeapon_53AB10", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_dropWeapon_53AB10((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)), (*float2)(a.Ptr(2))))
	})
	cptr_nox_xxx_effectDamageMultiplier_4E04C0 = ccall.Register("nox_xxx_effectDamageMultiplier_4E04C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_effectDamageMultiplier_4E04C0((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3), (*float32)(a.Ptr(4)))))
	})
	cptr_nox_xxx_effectProjectileSpeed_4E09B0 = ccall.Register("nox_xxx_effectProjectileSpeed_4E09B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_effectProjectileSpeed_4E09B0((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_nox_xxx_effectRegeneration_4E01D0 = ccall.Register("nox_xxx_effectRegeneration_4E01D0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_effectRegeneration_4E01D0((*server.ModifierEff)(a.Ptr(0)), (*server.Object)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_effectSpeedDisengage_4DFCA0 = ccall.Register("nox_xxx_effectSpeedDisengage_4DFCA0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_effectSpeedDisengage_4DFCA0((*server.ModifierEff)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_effectSpeedEngage_4DFC30 = ccall.Register("nox_xxx_effectSpeedEngage_4DFC30", func(a *ccall.Args) ccall.Ret {
		nox_xxx_effectSpeedEngage_4DFC30((*server.ModifierEff)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_elevatorFn_53B750 = ccall.Register("nox_xxx_elevatorFn_53B750", func(a *ccall.Args) ccall.Ret {
		nox_xxx_elevatorFn_53B750(a.Int32(0), (*server.Object)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_fireEffect_4E0550 = ccall.Register("nox_xxx_fireEffect_4E0550", func(a *ccall.Args) ccall.Ret {
		nox_xxx_fireEffect_4E0550(a.Ptr(0), (*nox_object_t)(a.Ptr(1)), (*nox_object_t)(a.Ptr(2)), (*nox_object_t)(a.Ptr(3)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_fireRingEffect_4E05B0 = ccall.Register("nox_xxx_fireRingEffect_4E05B0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_fireRingEffect_4E05B0(a.Ptr(0), (*nox_object_t)(a.Ptr(1)), (*nox_object_t)(a.Ptr(2)), (*nox_object_t)(a.Ptr(3)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_fireballCollide_4E9AC0 = ccall.Register("nox_xxx_fireballCollide_4E9AC0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_fireballCollide_4E9AC0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_firewalkTick_52ED40 = ccall.Register("nox_xxx_firewalkTick_52ED40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_firewalkTick_52ED40((*float32)(a.Ptr(0))))
	})
	cptr_nox_xxx_fnElevatorShaft_53B410 = ccall.Register("nox_xxx_fnElevatorShaft_53B410", func(a *ccall.Args) ccall.Ret {
		nox_xxx_fnElevatorShaft_53B410(a.Int32(0), (*server.Object)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_fnFindCloseDoors_4E8340 = ccall.Register("nox_xxx_fnFindCloseDoors_4E8340", func(a *ccall.Args) ccall.Ret {
		nox_xxx_fnFindCloseDoors_4E8340((*float32)(a.Ptr(0)), (*ntype.Point32)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_fnPentagramTeleport_53C060 = ccall.Register("nox_xxx_fnPentagramTeleport_53C060", func(a *ccall.Args) ccall.Ret {
		nox_xxx_fnPentagramTeleport_53C060((*float32)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_gripEffect_4E0480 = ccall.Register("nox_xxx_gripEffect_4E0480", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_gripEffect_4E0480((*spellEffectArg)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4), (*int32)(a.Ptr(5))))
	})
	cptr_nox_xxx_guiBottleSlotDrawFn_471A80 = ccall.Register("nox_xxx_guiBottleSlotDrawFn_471A80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_guiBottleSlotDrawFn_471A80((*nox_window)(a.Ptr(0))))
	})
	cptr_nox_xxx_guiBottleSlotProc_471B90 = ccall.Register("nox_xxx_guiBottleSlotProc_471B90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_guiBottleSlotProc_471B90((*bottleSlotWin158)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_nox_xxx_guiChatMode_4456E0 = ccall.Register("nox_xxx_guiChatMode_4456E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_guiChatMode_4456E0((*int32)(a.Ptr(0))))
	})
	cptr_nox_xxx_guiDialog_479B00 = ccall.Register("nox_xxx_guiDialog_479B00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_guiDialog_479B00(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_guiDrawSummonBox_4C1FE0 = ccall.Register("nox_xxx_guiDrawSummonBox_4C1FE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_guiDrawSummonBox_4C1FE0((*uint32)(a.Ptr(0))))
	})
	cptr_nox_xxx_guiHealthManaTubeDraw_471D10 = ccall.Register("nox_xxx_guiHealthManaTubeDraw_471D10", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_guiHealthManaTubeDraw_471D10((*nox_window)(a.Ptr(0))))
	})
	cptr_nox_xxx_guiHealthManaTubeProc_472100 = ccall.Register("nox_xxx_guiHealthManaTubeProc_472100", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_guiHealthManaTubeProc_472100(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_guiKick_48D0A0 = ccall.Register("nox_xxx_guiKick_48D0A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_guiKick_48D0A0(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_guiServerOptionsProcPre_4585D0 = ccall.Register("nox_xxx_guiServerOptionsProcPre_4585D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_guiServerOptionsProcPre_4585D0(a.Int32(0), a.Uint32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_guiServerOptionsProc_458590 = ccall.Register("nox_xxx_guiServerOptionsProc_458590", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_guiServerOptionsProc_458590(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_initChest_4F0400 = ccall.Register("nox_xxx_initChest_4F0400", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_initChest_4F0400(a.Int32(0))))
	})
	cptr_nox_xxx_initFrog_4F03B0 = ccall.Register("nox_xxx_initFrog_4F03B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_initFrog_4F03B0((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_inventoryDrawAllMB_463430 = ccall.Register("nox_xxx_inventoryDrawAllMB_463430", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_inventoryDrawAllMB_463430((*nox_window)(a.Ptr(0))))
	})
	cptr_nox_xxx_inventoryDrawProc_466580 = ccall.Register("nox_xxx_inventoryDrawProc_466580", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_inventoryDrawProc_466580((*nox_window)(a.Ptr(0))))
	})
	cptr_nox_xxx_inventoryWndProc_464BB0 = ccall.Register("nox_xxx_inventoryWndProc_464BB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_inventoryWndProc_464BB0(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_inventroryOnHovewerSub_4667E0 = ccall.Register("nox_xxx_inventroryOnHovewerSub_4667E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_inventroryOnHovewerSub_4667E0(a.Int32(0), a.Int32(1), a.Uint32(2)))
	})
	cptr_nox_xxx_inversionEffect_4E03D0 = ccall.Register("nox_xxx_inversionEffect_4E03D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_inversionEffect_4E03D0((*spellEffectArg)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4), (*int32)(a.Ptr(5))))
	})
	cptr_nox_xxx_lightngEffect_4E06F0 = ccall.Register("nox_xxx_lightngEffect_4E06F0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_lightngEffect_4E06F0((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_lightningCanAttackCheck_52FF10 = ccall.Register("nox_xxx_lightningCanAttackCheck_52FF10", func(a *ccall.Args) ccall.Ret {
		nox_xxx_lightningCanAttackCheck_52FF10(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_lightningSpellTrapEffect_530020 = ccall.Register("nox_xxx_lightningSpellTrapEffect_530020", func(a *ccall.Args) ccall.Ret {
		nox_xxx_lightningSpellTrapEffect_530020(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_manaBombBoom_5310C0 = ccall.Register("nox_xxx_manaBombBoom_5310C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_manaBombBoom_5310C0((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_manaBomb_530F90 = ccall.Register("nox_xxx_manaBomb_530F90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_manaBomb_530F90((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_menuGameOnButton_445840 = ccall.Register("nox_xxx_menuGameOnButton_445840", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_menuGameOnButton_445840((*nox_window)(a.Ptr(0)), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_meteorExplode_53D6E0 = ccall.Register("nox_xxx_meteorExplode_53D6E0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_meteorExplode_53D6E0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_mobActionConfuse_545140 = ccall.Register("nox_xxx_mobActionConfuse_545140", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionConfuse_545140(a.Int32(0)))
	})
	cptr_nox_xxx_mobActionDead1_544D80 = ccall.Register("nox_xxx_mobActionDead1_544D80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionDead1_544D80((*uint32)(a.Ptr(0))))
	})
	cptr_nox_xxx_mobActionDead2_544EC0 = ccall.Register("nox_xxx_mobActionDead2_544EC0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_mobActionDead2_544EC0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_mobActionDodge_544640 = ccall.Register("nox_xxx_mobActionDodge_544640", func(a *ccall.Args) ccall.Ret {
		nox_xxx_mobActionDodge_544640(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_mobActionEscort_546430 = ccall.Register("nox_xxx_mobActionEscort_546430", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionEscort_546430((*int32)(a.Ptr(0))))
	})
	cptr_nox_xxx_mobActionFightStart_531E20 = ccall.Register("nox_xxx_mobActionFightStart_531E20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_mobActionFightStart_531E20(a.Uint32(0)))
	})
	cptr_nox_xxx_mobActionFight_531EC0 = ccall.Register("nox_xxx_mobActionFight_531EC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionFight_531EC0(a.Int32(0)))
	})
	cptr_nox_xxx_mobActionFlee_544760 = ccall.Register("nox_xxx_mobActionFlee_544760", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionFlee_544760(a.Int32(0)))
	})
	cptr_nox_xxx_mobActionGetUp_534A90 = ccall.Register("nox_xxx_mobActionGetUp_534A90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionGetUp_534A90(a.Int32(0)))
	})
	cptr_nox_xxx_mobActionGuard_546010 = ccall.Register("nox_xxx_mobActionGuard_546010", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_mobActionGuard_546010(a.Int32(0))))
	})
	cptr_nox_xxx_mobActionHunt_5449D0 = ccall.Register("nox_xxx_mobActionHunt_5449D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_mobActionHunt_5449D0(a.Int32(0))))
	})
	cptr_nox_xxx_mobActionMelee1_532130 = ccall.Register("nox_xxx_mobActionMelee1_532130", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_mobActionMelee1_532130(a.Int32(0))))
	})
	cptr_nox_xxx_mobActionMeleeAtt_532440 = ccall.Register("nox_xxx_mobActionMeleeAtt_532440", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionMeleeAtt_532440(a.Int32(0)))
	})
	cptr_nox_xxx_mobActionMissileAtt_532610 = ccall.Register("nox_xxx_mobActionMissileAtt_532610", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionMissileAtt_532610(a.Int32(0)))
	})
	cptr_nox_xxx_mobActionMoveToFar_5445C0 = ccall.Register("nox_xxx_mobActionMoveToFar_5445C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionMoveToFar_5445C0((*int32)(a.Ptr(0))))
	})
	cptr_nox_xxx_mobActionMoveTo_5443F0 = ccall.Register("nox_xxx_mobActionMoveTo_5443F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionMoveTo_5443F0(a.Int32(0)))
	})
	cptr_nox_xxx_mobActionPickupObject_544B90 = ccall.Register("nox_xxx_mobActionPickupObject_544B90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionPickupObject_544B90(a.Int32(0)))
	})
	cptr_nox_xxx_mobActionRandomWalk_545020 = ccall.Register("nox_xxx_mobActionRandomWalk_545020", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionRandomWalk_545020(a.Int32(0)))
	})
	cptr_nox_xxx_mobActionRetreat_545440 = ccall.Register("nox_xxx_mobActionRetreat_545440", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionRetreat_545440(a.Int32(0)))
	})
	cptr_nox_xxx_mobActionReturnToHome_544920 = ccall.Register("nox_xxx_mobActionReturnToHome_544920", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_mobActionReturnToHome_544920((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_mobActionRoam_5457E0 = ccall.Register("nox_xxx_mobActionRoam_5457E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_mobActionRoam_5457E0((*int32)(a.Ptr(0))))
	})
	cptr_nox_xxx_mobGenericDeath_544C40 = ccall.Register("nox_xxx_mobGenericDeath_544C40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_mobGenericDeath_544C40(a.Int32(0)))
	})
	cptr_nox_xxx_mobMayHealThis_5412A0 = ccall.Register("nox_xxx_mobMayHealThis_5412A0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_mobMayHealThis_5412A0((*float32)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_mobSearchEdible2_544A40 = ccall.Register("nox_xxx_mobSearchEdible2_544A40", func(a *ccall.Args) ccall.Ret {
		nox_xxx_mobSearchEdible2_544A40(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_modifFireProtection_4DFD40 = ccall.Register("nox_xxx_modifFireProtection_4DFD40", func(a *ccall.Args) ccall.Ret {
		nox_xxx_modifFireProtection_4DFD40(a.Int32(0), a.Int32(1), a.Int32(2))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_monsterAttackAreaDamage_549860 = ccall.Register("nox_xxx_monsterAttackAreaDamage_549860", func(a *ccall.Args) ccall.Ret {
		nox_xxx_monsterAttackAreaDamage_549860(a.Int32(0), a.Ptr(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_monsterCreateFn_54C480 = ccall.Register("nox_xxx_monsterCreateFn_54C480", func(a *ccall.Args) ccall.Ret {
		nox_xxx_monsterCreateFn_54C480((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_monsterDeadTroll_54A270 = ccall.Register("nox_xxx_monsterDeadTroll_54A270", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_monsterDeadTroll_54A270(a.Int32(0)))
	})
	cptr_nox_xxx_monsterShieldBlockStart_532070 = ccall.Register("nox_xxx_monsterShieldBlockStart_532070", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_monsterShieldBlockStart_532070(a.Int32(0)))
	})
	cptr_nox_xxx_monsterShieldBlockStop_5320E0 = ccall.Register("nox_xxx_monsterShieldBlockStop_5320E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_monsterShieldBlockStop_5320E0(a.Int32(0)))
	})
	cptr_nox_xxx_movEax1Sub_4661C0 = ccall.Register("nox_xxx_movEax1Sub_4661C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_movEax1Sub_4661C0())
	})
	cptr_nox_xxx_onFrameLightning_52F8A0 = ccall.Register("nox_xxx_onFrameLightning_52F8A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_onFrameLightning_52F8A0(a.Ptr(0)))
	})
	cptr_nox_xxx_onStartLightning_52F820 = ccall.Register("nox_xxx_onStartLightning_52F820", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_onStartLightning_52F820(a.Int32(0)))
	})
	cptr_nox_xxx_options_457AA0 = ccall.Register("nox_xxx_options_457AA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_options_457AA0(a.Int32(0), (*uint8)(a.Ptr(1))))
	})
	cptr_nox_xxx_options_457B00 = ccall.Register("nox_xxx_options_457B00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_options_457B00(a.Int32(0), (*uint8)(a.Ptr(1))))
	})
	cptr_nox_xxx_parseFileInfoData_41C3B0 = ccall.Register("nox_xxx_parseFileInfoData_41C3B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_parseFileInfoData_41C3B0(a.Int32(0)))
	})
	cptr_nox_xxx_pickupAbilitybook_4F3CE0 = ccall.Register("nox_xxx_pickupAbilitybook_4F3CE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_pickupAbilitybook_4F3CE0(a.Int32(0), a.Int32(1), a.Int32(2)))
	})
	cptr_nox_xxx_pickupAmmo_4F3B00 = ccall.Register("nox_xxx_pickupAmmo_4F3B00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_pickupAmmo_4F3B00(a.Int32(0), (*nox_object_t)(a.Ptr(1)), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_pickupArmor_53E7F0 = ccall.Register("nox_xxx_pickupArmor_53E7F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_pickupArmor_53E7F0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_pickupDefault_4F31E0 = ccall.Register("nox_xxx_pickupDefault_4F31E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_pickupDefault_4F31E0((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)), a.Int(2)))
	})
	cptr_nox_xxx_pickupFood_4F3350 = ccall.Register("nox_xxx_pickupFood_4F3350", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_pickupFood_4F3350(a.Int32(0), a.Int32(1), a.Int32(2)))
	})
	cptr_nox_xxx_pickupGold_4F3A60_obj_pickup = ccall.Register("nox_xxx_pickupGold_4F3A60_obj_pickup", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_pickupGold_4F3A60_obj_pickup(a.Int32(0), a.Int32(1), a.Int32(2)))
	})
	cptr_nox_xxx_pickupPotion_4F37D0 = ccall.Register("nox_xxx_pickupPotion_4F37D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_pickupPotion_4F37D0((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)), a.Int(2)))
	})
	cptr_nox_xxx_pickupSpellbook_4F3C60 = ccall.Register("nox_xxx_pickupSpellbook_4F3C60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_pickupSpellbook_4F3C60(a.Int32(0), a.Int32(1), a.Int32(2)))
	})
	cptr_nox_xxx_pickupTrap_4F3510 = ccall.Register("nox_xxx_pickupTrap_4F3510", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_pickupTrap_4F3510(a.Int32(0), (*nox_object_t)(a.Ptr(1)), a.Int32(2)))
	})
	cptr_nox_xxx_pickupTreasure_4F3580 = ccall.Register("nox_xxx_pickupTreasure_4F3580", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_pickupTreasure_4F3580(a.Int32(0), (*nox_object_t)(a.Ptr(1)), a.Int32(2)))
	})
	cptr_nox_xxx_pickupUse_4F34D0 = ccall.Register("nox_xxx_pickupUse_4F34D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_pickupUse_4F34D0(a.Int32(0), a.Int32(1), a.Int32(2)))
	})
	cptr_nox_xxx_plasmaShot_531600 = ccall.Register("nox_xxx_plasmaShot_531600", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_plasmaShot_531600(a.Int32(0)))
	})
	cptr_nox_xxx_plasmaSmth_531580 = ccall.Register("nox_xxx_plasmaSmth_531580", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_plasmaSmth_531580(a.Int32(0)))
	})
	cptr_nox_xxx_playGMCAPsmth_44E3E0 = ccall.Register("nox_xxx_playGMCAPsmth_44E3E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_playGMCAPsmth_44E3E0())
	})
	cptr_nox_xxx_playerCursorScanFn_54AFB0 = ccall.Register("nox_xxx_playerCursorScanFn_54AFB0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_playerCursorScanFn_54AFB0(a.Int32(0), (*float32)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_poisonEffect_4E0850 = ccall.Register("nox_xxx_poisonEffect_4E0850", func(a *ccall.Args) ccall.Ret {
		nox_xxx_poisonEffect_4E0850((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), (*server.Object)(a.Ptr(2)), a.Int32(3))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_quickBarDrawFn_45FBD0 = ccall.Register("nox_xxx_quickBarDrawFn_45FBD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickBarDrawFn_45FBD0(a.Int32(0)))
	})
	cptr_nox_xxx_quickBarWarriorDraw_45FDE0 = ccall.Register("nox_xxx_quickBarWarriorDraw_45FDE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickBarWarriorDraw_45FDE0(a.Int32(0)))
	})
	cptr_nox_xxx_quickBarWnd_45EF50 = ccall.Register("nox_xxx_quickBarWnd_45EF50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickBarWnd_45EF50(a.Int32(0), a.Int32(1), a.Uint32(2)))
	})
	cptr_nox_xxx_quickbarButtonBookDraw_45EF30 = ccall.Register("nox_xxx_quickbarButtonBookDraw_45EF30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickbarButtonBookDraw_45EF30())
	})
	cptr_nox_xxx_quickbarButtonBookWnd_45F450 = ccall.Register("nox_xxx_quickbarButtonBookWnd_45F450", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickbarButtonBookWnd_45F450(a.Int32(0), a.Uint32(1)))
	})
	cptr_nox_xxx_quickbarButtonBook_45F3F0 = ccall.Register("nox_xxx_quickbarButtonBook_45F3F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickbarButtonBook_45F3F0())
	})
	cptr_nox_xxx_quickbarDrawFn_460000 = ccall.Register("nox_xxx_quickbarDrawFn_460000", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickbarDrawFn_460000())
	})
	cptr_nox_xxx_quickbarDraw_45FAC0 = ccall.Register("nox_xxx_quickbarDraw_45FAC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickbarDraw_45FAC0((*nox_window)(a.Ptr(0))))
	})
	cptr_nox_xxx_quickbarTrapButtonProc_45F7A0 = ccall.Register("nox_xxx_quickbarTrapButtonProc_45F7A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickbarTrapButtonProc_45F7A0((*uint32)(a.Ptr(0)), a.Uint32(1), a.Uint32(2)))
	})
	cptr_nox_xxx_quickbarTrapProc_45FB90 = ccall.Register("nox_xxx_quickbarTrapProc_45FB90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickbarTrapProc_45FB90((*nox_window)(a.Ptr(0)), a.Uint32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_quickbarTrapUpDownDraw_45F6F0 = ccall.Register("nox_xxx_quickbarTrapUpDownDraw_45F6F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickbarTrapUpDownDraw_45F6F0((*uint32)(a.Ptr(0))))
	})
	cptr_nox_xxx_quickbarTrapUpDownProc_45F630 = ccall.Register("nox_xxx_quickbarTrapUpDownProc_45F630", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickbarTrapUpDownProc_45F630((*nox_window)(a.Ptr(0)), a.Uint32(1)))
	})
	cptr_nox_xxx_quickbar_45F8D0 = ccall.Register("nox_xxx_quickbar_45F8D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quickbar_45F8D0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_quitDialogNo_445B30 = ccall.Register("nox_xxx_quitDialogNo_445B30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_quitDialogNo_445B30())
	})
	cptr_nox_xxx_quitDialogYes_445B20 = ccall.Register("nox_xxx_quitDialogYes_445B20", func(a *ccall.Args) ccall.Ret {
		nox_xxx_quitDialogYes_445B20()
		return ccall.RetVoid()
	})
	cptr_nox_xxx_recoilEffect_4E0640 = ccall.Register("nox_xxx_recoilEffect_4E0640", func(a *ccall.Args) ccall.Ret {
		nox_xxx_recoilEffect_4E0640((*server.ModifierEff)(a.Ptr(0)), (*server.Object)(a.Ptr(1)), a.Int32(2), (*nox_object_t)(a.Ptr(3)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_sendMsgOblivionPickup_53A9C0 = ccall.Register("nox_xxx_sendMsgOblivionPickup_53A9C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_sendMsgOblivionPickup_53A9C0(a.Int32(0), (*nox_object_t)(a.Ptr(1)), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_sentry_511020 = ccall.Register("nox_xxx_sentry_511020", func(a *ccall.Args) ccall.Ret {
		nox_xxx_sentry_511020(a.Int32(0), (*sentryArgs)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_soundDefaultDamageSound_532E20 = ccall.Register("nox_xxx_soundDefaultDamageSound_532E20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_soundDefaultDamageSound_532E20((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_soundPlayerDamageSound_5328B0 = ccall.Register("nox_xxx_soundPlayerDamageSound_5328B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_soundPlayerDamageSound_5328B0((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_spellArachna_52DC80 = ccall.Register("nox_xxx_spellArachna_52DC80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellArachna_52DC80(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3), (*server.SpellAcceptArg)(a.Ptr(4))))
	})
	cptr_nox_xxx_spellBlink1_530380 = ccall.Register("nox_xxx_spellBlink1_530380", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellBlink1_530380((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_spellBlink2_530310 = ccall.Register("nox_xxx_spellBlink2_530310", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellBlink2_530310((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_spellCastCleansingFlame_52D5C0 = ccall.Register("nox_xxx_spellCastCleansingFlame_52D5C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellCastCleansingFlame_52D5C0(a.Int32(0), (*nox_object_t)(a.Ptr(1)), (*nox_object_t)(a.Ptr(2)), (*nox_object_t)(a.Ptr(3)), a.Ptr(4), a.Int32(5)))
	})
	cptr_nox_xxx_spellCreateMoonglow_531A00 = ccall.Register("nox_xxx_spellCreateMoonglow_531A00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellCreateMoonglow_531A00((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_spellDrainMana_52E210 = ccall.Register("nox_xxx_spellDrainMana_52E210", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellDrainMana_52E210(a.Ptr(0)))
	})
	cptr_nox_xxx_spellEnergyBoltStop_52E820 = ccall.Register("nox_xxx_spellEnergyBoltStop_52E820", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellEnergyBoltStop_52E820(a.Int32(0)))
	})
	cptr_nox_xxx_spellEnergyBoltTick_52E850 = ccall.Register("nox_xxx_spellEnergyBoltTick_52E850", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellEnergyBoltTick_52E850(a.Ptr(0)))
	})
	cptr_nox_xxx_spellFlyCollide_4E9500 = ccall.Register("nox_xxx_spellFlyCollide_4E9500", func(a *ccall.Args) ccall.Ret {
		nox_xxx_spellFlyCollide_4E9500(a.Int32(0), a.Int32(1), (*float32)(a.Ptr(2)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_spellFlyUpdate_53B940 = ccall.Register("nox_xxx_spellFlyUpdate_53B940", func(a *ccall.Args) ccall.Ret {
		nox_xxx_spellFlyUpdate_53B940(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_spellTagCreature_530160 = ccall.Register("nox_xxx_spellTagCreature_530160", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellTagCreature_530160((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_spellTurnUndeadCreate_531310 = ccall.Register("nox_xxx_spellTurnUndeadCreate_531310", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellTurnUndeadCreate_531310((*uint32)(a.Ptr(0))))
	})
	cptr_nox_xxx_spellTurnUndeadDelete_531420 = ccall.Register("nox_xxx_spellTurnUndeadDelete_531420", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellTurnUndeadDelete_531420(a.Int32(0)))
	})
	cptr_nox_xxx_spellTurnUndeadUpdate_531410 = ccall.Register("nox_xxx_spellTurnUndeadUpdate_531410", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_spellTurnUndeadUpdate_531410())
	})
	cptr_nox_xxx_spellWallCreate_4FFA90 = ccall.Register("nox_xxx_spellWallCreate_4FFA90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_spellWallCreate_4FFA90((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_spellWallDestroy_500080 = ccall.Register("nox_xxx_spellWallDestroy_500080", func(a *ccall.Args) ccall.Ret {
		nox_xxx_spellWallDestroy_500080((*server.DurSpell)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_spellWallUpdate_500070 = ccall.Register("nox_xxx_spellWallUpdate_500070", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_spellWallUpdate_500070((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_nox_xxx_spriteScanForShield_4B81E0 = ccall.Register("nox_xxx_spriteScanForShield_4B81E0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_spriteScanForShield_4B81E0((*client.Drawable)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_sprite_4CA540 = ccall.Register("nox_xxx_sprite_4CA540", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_sprite_4CA540((*noxrender.Viewport)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_nox_xxx_strikeBomber_549BB0 = ccall.Register("nox_xxx_strikeBomber_549BB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeBomber_549BB0())
	})
	cptr_nox_xxx_strikeGhost_549A60 = ccall.Register("nox_xxx_strikeGhost_549A60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeGhost_549A60(a.Ptr(0)))
	})
	cptr_nox_xxx_strikeMechGolem_549960 = ccall.Register("nox_xxx_strikeMechGolem_549960", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeMechGolem_549960(a.Ptr(0)))
	})
	cptr_nox_xxx_strikeMonsterDefault_549380 = ccall.Register("nox_xxx_strikeMonsterDefault_549380", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeMonsterDefault_549380(a.Ptr(0)))
	})
	cptr_nox_xxx_strikeOgre_549220 = ccall.Register("nox_xxx_strikeOgre_549220", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeOgre_549220(a.Ptr(0)))
	})
	cptr_nox_xxx_strikeScorpion_5495B0 = ccall.Register("nox_xxx_strikeScorpion_5495B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeScorpion_5495B0(a.Ptr(0)))
	})
	cptr_nox_xxx_strikeSpider_549BC0 = ccall.Register("nox_xxx_strikeSpider_549BC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeSpider_549BC0(a.Ptr(0)))
	})
	cptr_nox_xxx_strikeSpittingSpider_549CA0 = ccall.Register("nox_xxx_strikeSpittingSpider_549CA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeSpittingSpider_549CA0(a.Ptr(0)))
	})
	cptr_nox_xxx_strikeStoneGolem_5497E0 = ccall.Register("nox_xxx_strikeStoneGolem_5497E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeStoneGolem_5497E0(a.Ptr(0)))
	})
	cptr_nox_xxx_strikeVileZombie_549700 = ccall.Register("nox_xxx_strikeVileZombie_549700", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeVileZombie_549700(a.Ptr(0)))
	})
	cptr_nox_xxx_strikeWasp_549980 = ccall.Register("nox_xxx_strikeWasp_549980", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_strikeWasp_549980(a.Ptr(0)))
	})
	cptr_nox_xxx_stunEffect_4E04D0 = ccall.Register("nox_xxx_stunEffect_4E04D0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_stunEffect_4E04D0((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_summonCancel_5011C0 = ccall.Register("nox_xxx_summonCancel_5011C0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_summonCancel_5011C0((*summonCancel90)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_summonFinish_5010D0 = ccall.Register("nox_xxx_summonFinish_5010D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_summonFinish_5010D0((*summonSpellData)(a.Ptr(0))))
	})
	cptr_nox_xxx_summonStart_500DA0 = ccall.Register("nox_xxx_summonStart_500DA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_summonStart_500DA0(a.Int32(0)))
	})
	cptr_nox_xxx_sympathyEffect_4E08E0 = ccall.Register("nox_xxx_sympathyEffect_4E08E0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_sympathyEffect_4E08E0((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3), (*int32)(a.Ptr(4)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_tileDraw_4815E0 = ccall.Register("nox_xxx_tileDraw_4815E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_tileDraw_4815E0((*int2)(a.Ptr(0)), (*nox_video_bag_image_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_toxicCloudPoison_53D9D0 = ccall.Register("nox_xxx_toxicCloudPoison_53D9D0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_toxicCloudPoison_53D9D0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_unitBoulderInit_4F0420 = ccall.Register("nox_xxx_unitBoulderInit_4F0420", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_unitBoulderInit_4F0420((*uint32)(a.Ptr(0)))))
	})
	cptr_nox_xxx_unitInitGenerator_4F0590 = ccall.Register("nox_xxx_unitInitGenerator_4F0590", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_unitInitGenerator_4F0590((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_unitInitGold_4F04B0 = ccall.Register("nox_xxx_unitInitGold_4F04B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_unitInitGold_4F04B0(a.Int32(0)))
	})
	cptr_nox_xxx_unitInitPlayer_4EFE80 = ccall.Register("nox_xxx_unitInitPlayer_4EFE80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_unitInitPlayer_4EFE80((*nox_object_t)(a.Ptr(0))))
	})
	cptr_nox_xxx_unitIsAttackReachable_54FC50 = ccall.Register("nox_xxx_unitIsAttackReachable_54FC50", func(a *ccall.Args) ccall.Ret {
		nox_xxx_unitIsAttackReachable_54FC50(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_unitIsMagicMissile_540B60 = ccall.Register("nox_xxx_unitIsMagicMissile_540B60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_unitIsMagicMissile_540B60(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_unitMonsterInit_4F0040 = ccall.Register("nox_xxx_unitMonsterInit_4F0040", func(a *ccall.Args) ccall.Ret {
		nox_xxx_unitMonsterInit_4F0040((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_unitNeedSync_4E44F0 = ccall.Register("nox_xxx_unitNeedSync_4E44F0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_unitNeedSync_4E44F0((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_unitSparkInit_4F0390 = ccall.Register("nox_xxx_unitSparkInit_4F0390", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_unitSparkInit_4F0390((*server.Object)(a.Ptr(0)))))
	})
	cptr_nox_xxx_unitTriggerXfer_4F4E50 = ccall.Register("nox_xxx_unitTriggerXfer_4F4E50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_unitTriggerXfer_4F4E50((*server.Object)(a.Ptr(0))))
	})
	cptr_nox_xxx_unitUpdateMonster_50A5C0 = ccall.Register("nox_xxx_unitUpdateMonster_50A5C0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_unitUpdateMonster_50A5C0((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_unitUpdateMover_54F740 = ccall.Register("nox_xxx_unitUpdateMover_54F740", func(a *ccall.Args) ccall.Ret {
		nox_xxx_unitUpdateMover_54F740(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_unitsHaveSameTeam_4EC520 = ccall.Register("nox_xxx_unitsHaveSameTeam_4EC520", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_unitsHaveSameTeam_4EC520((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_updDrawCloud_4CE1D0 = ccall.Register("nox_xxx_updDrawCloud_4CE1D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawCloud_4CE1D0(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_nox_xxx_updDrawColorlight_4CE390 = ccall.Register("nox_xxx_updDrawColorlight_4CE390", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawColorlight_4CE390((*noxrender.Viewport)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_nox_xxx_updDrawDBallCharge_4CE0C0 = ccall.Register("nox_xxx_updDrawDBallCharge_4CE0C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawDBallCharge_4CE0C0(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_nox_xxx_updDrawDBall_4CDF80 = ccall.Register("nox_xxx_updDrawDBall_4CDF80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawDBall_4CDF80(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_nox_xxx_updDrawFist_4CCDB0 = ccall.Register("nox_xxx_updDrawFist_4CCDB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawFist_4CCDB0(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_nox_xxx_updDrawMagicMissile_4CD9E0 = ccall.Register("nox_xxx_updDrawMagicMissile_4CD9E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawMagicMissile_4CD9E0(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_nox_xxx_updDrawMagic_4CDD80 = ccall.Register("nox_xxx_updDrawMagic_4CDD80", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updDrawMagic_4CDD80(a.Int32(0), (*client.Drawable)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updDrawManabombCharge_4CCAC0 = ccall.Register("nox_xxx_updDrawManabombCharge_4CCAC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawManabombCharge_4CCAC0(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_nox_xxx_updDrawMonsterGen_4BC920 = ccall.Register("nox_xxx_updDrawMonsterGen_4BC920", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawMonsterGen_4BC920())
	})
	cptr_nox_xxx_updDrawSparkleTrail_4CDBF0 = ccall.Register("nox_xxx_updDrawSparkleTrail_4CDBF0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawSparkleTrail_4CDBF0(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_nox_xxx_updDrawTeleportWake_4CD8D0 = ccall.Register("nox_xxx_updDrawTeleportWake_4CD8D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawTeleportWake_4CD8D0(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_nox_xxx_updDrawUndeadKiller_4CCCF0 = ccall.Register("nox_xxx_updDrawUndeadKiller_4CCCF0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawUndeadKiller_4CCCF0())
	})
	cptr_nox_xxx_updDrawVortexSource_4CC950 = ccall.Register("nox_xxx_updDrawVortexSource_4CC950", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updDrawVortexSource_4CC950(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_nox_xxx_updateAntiSpellProj_53BB00 = ccall.Register("nox_xxx_updateAntiSpellProj_53BB00", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateAntiSpellProj_53BB00(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateArachnaphobia_53DA60 = ccall.Register("nox_xxx_updateArachnaphobia_53DA60", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateArachnaphobia_53DA60((*int32)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateBlackPowderBarrel_53C9A0 = ccall.Register("nox_xxx_updateBlackPowderBarrel_53C9A0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateBlackPowderBarrel_53C9A0((*float32)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateBlackPowderBurn_53CCB0 = ccall.Register("nox_xxx_updateBlackPowderBurn_53CCB0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateBlackPowderBurn_53CCB0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateBlow_53C160 = ccall.Register("nox_xxx_updateBlow_53C160", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateBlow_53C160(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateBreakAndRemove_53DC30 = ccall.Register("nox_xxx_updateBreakAndRemove_53DC30", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateBreakAndRemove_53DC30((*uint32)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateBreak_53DB30 = ccall.Register("nox_xxx_updateBreak_53DB30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_updateBreak_53DB30((*uint32)(a.Ptr(0)))))
	})
	cptr_nox_xxx_updateChakramInMotion_53DCC0 = ccall.Register("nox_xxx_updateChakramInMotion_53DCC0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateChakramInMotion_53DCC0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateCrown_53E1D0 = ccall.Register("nox_xxx_updateCrown_53E1D0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateCrown_53E1D0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateDeathBallFragment_53D220 = ccall.Register("nox_xxx_updateDeathBallFragment_53D220", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateDeathBallFragment_53D220(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateDeathBall_53D080 = ccall.Register("nox_xxx_updateDeathBall_53D080", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateDeathBall_53D080((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateDoor_53AC50 = ccall.Register("nox_xxx_updateDoor_53AC50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_updateDoor_53AC50(a.Int32(0)))
	})
	cptr_nox_xxx_updateElevatorShaft_53B380 = ccall.Register("nox_xxx_updateElevatorShaft_53B380", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_updateElevatorShaft_53B380(a.Int32(0)))
	})
	cptr_nox_xxx_updateElevator_53B5D0 = ccall.Register("nox_xxx_updateElevator_53B5D0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateElevator_53B5D0((*uint32)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateExpire_53DB00 = ccall.Register("nox_xxx_updateExpire_53DB00", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateExpire_53DB00(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateFist_53D400 = ccall.Register("nox_xxx_updateFist_53D400", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateFist_53D400(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateFlag_53DDF0 = ccall.Register("nox_xxx_updateFlag_53DDF0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updateFlag_53DDF0(a.Int32(0)))
	})
	cptr_nox_xxx_updateFlameCleanse_53D510 = ccall.Register("nox_xxx_updateFlameCleanse_53D510", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateFlameCleanse_53D510(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateGameBall_53DF40 = ccall.Register("nox_xxx_updateGameBall_53DF40", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateGameBall_53DF40(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateHarpoon_54F380 = ccall.Register("nox_xxx_updateHarpoon_54F380", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateHarpoon_54F380((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateInvisiblePentagram_53C0C0 = ccall.Register("nox_xxx_updateInvisiblePentagram_53C0C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updateInvisiblePentagram_53C0C0(a.Int32(0)))
	})
	cptr_nox_xxx_updateLifetime_53B8F0 = ccall.Register("nox_xxx_updateLifetime_53B8F0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateLifetime_53B8F0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateMagicMissile_53BDA0 = ccall.Register("nox_xxx_updateMagicMissile_53BDA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updateMagicMissile_53BDA0(a.Int32(0)))
	})
	cptr_nox_xxx_updateMeteorShower_53D5A0 = ccall.Register("nox_xxx_updateMeteorShower_53D5A0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateMeteorShower_53D5A0((*float32)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateMonsterGenerator_54E930 = ccall.Register("nox_xxx_updateMonsterGenerator_54E930", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_updateMonsterGenerator_54E930((*uint32)(a.Ptr(0))))
	})
	cptr_nox_xxx_updateMoonglow_53D270 = ccall.Register("nox_xxx_updateMoonglow_53D270", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateMoonglow_53D270(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateObelisk_53C580 = ccall.Register("nox_xxx_updateObelisk_53C580", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updateObelisk_53C580(a.Int32(0)))
	})
	cptr_nox_xxx_updateOneSecondDie_53CB60 = ccall.Register("nox_xxx_updateOneSecondDie_53CB60", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateOneSecondDie_53CB60(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateOpen_53DBB0 = ccall.Register("nox_xxx_updateOpen_53DBB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_updateOpen_53DBB0((*uint32)(a.Ptr(0)))))
	})
	cptr_nox_xxx_updatePhantomPlayer_53B860 = ccall.Register("nox_xxx_updatePhantomPlayer_53B860", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updatePhantomPlayer_53B860(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updatePixie_53CD20 = ccall.Register("nox_xxx_updatePixie_53CD20", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updatePixie_53CD20((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updatePlayerMonsterBot_4FAB20 = ccall.Register("nox_xxx_updatePlayerMonsterBot_4FAB20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updatePlayerMonsterBot_4FAB20((*uint32)(a.Ptr(0))))
	})
	cptr_nox_xxx_updatePlayerObserver_4E62F0 = ccall.Register("nox_xxx_updatePlayerObserver_4E62F0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updatePlayerObserver_4E62F0((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updatePlayer_4F8100 = ccall.Register("nox_xxx_updatePlayer_4F8100", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updatePlayer_4F8100((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateProjTrail_53AEC0 = ccall.Register("nox_xxx_updateProjTrail_53AEC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_updateProjTrail_53AEC0(a.Int32(0))))
	})
	cptr_nox_xxx_updateProjectile_53AC10 = ccall.Register("nox_xxx_updateProjectile_53AC10", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateProjectile_53AC10((*nox_object_t)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updatePush_53B030 = ccall.Register("nox_xxx_updatePush_53B030", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updatePush_53B030((*server.Object)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateSelfDestruct_53CC90 = ccall.Register("nox_xxx_updateSelfDestruct_53CC90", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateSelfDestruct_53CC90(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateSentryGlobe_510E60 = ccall.Register("nox_xxx_updateSentryGlobe_510E60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updateSentryGlobe_510E60(a.Int32(0)))
	})
	cptr_nox_xxx_updateShootingTrap_54F9A0 = ccall.Register("nox_xxx_updateShootingTrap_54F9A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updateShootingTrap_54F9A0(a.Int32(0)))
	})
	cptr_nox_xxx_updateSmallToxicCloud_53D960 = ccall.Register("nox_xxx_updateSmallToxicCloud_53D960", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateSmallToxicCloud_53D960(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateSpark_53ADC0 = ccall.Register("nox_xxx_updateSpark_53ADC0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateSpark_53ADC0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateSwitch_53B320 = ccall.Register("nox_xxx_updateSwitch_53B320", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_updateSwitch_53B320((*uint32)(a.Ptr(0))))
	})
	cptr_nox_xxx_updateTelekinesis_53D330 = ccall.Register("nox_xxx_updateTelekinesis_53D330", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateTelekinesis_53D330(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateTeleportPentagram_53BEF0 = ccall.Register("nox_xxx_updateTeleportPentagram_53BEF0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_updateTeleportPentagram_53BEF0(a.Int32(0)))
	})
	cptr_nox_xxx_updateToggle_53B060 = ccall.Register("nox_xxx_updateToggle_53B060", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_updateToggle_53B060((*uint32)(a.Ptr(0))))
	})
	cptr_nox_xxx_updateToxicCloud_53D850 = ccall.Register("nox_xxx_updateToxicCloud_53D850", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateToxicCloud_53D850(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateTrapDoor_53DE80 = ccall.Register("nox_xxx_updateTrapDoor_53DE80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(nox_xxx_updateTrapDoor_53DE80((*uint32)(a.Ptr(0)))))
	})
	cptr_nox_xxx_updateTrigger_53B1B0 = ccall.Register("nox_xxx_updateTrigger_53B1B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(nox_xxx_updateTrigger_53B1B0(a.Int32(0)))
	})
	cptr_nox_xxx_updateUndeadKiller_53E190 = ccall.Register("nox_xxx_updateUndeadKiller_53E190", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateUndeadKiller_53E190(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_updateWaterBarrel_53CB90 = ccall.Register("nox_xxx_updateWaterBarrel_53CB90", func(a *ccall.Args) ccall.Ret {
		nox_xxx_updateWaterBarrel_53CB90(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_useAbilityReward_53FAE0 = ccall.Register("nox_xxx_useAbilityReward_53FAE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_useAbilityReward_53FAE0(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_useCast_53ED90 = ccall.Register("nox_xxx_useCast_53ED90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_useCast_53ED90((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_useCiderConfuse_53EF00 = ccall.Register("nox_xxx_useCiderConfuse_53EF00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_useCiderConfuse_53EF00((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_useConsume_53EE10 = ccall.Register("nox_xxx_useConsume_53EE10", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_useConsume_53EE10((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_useEnchant_53ED60 = ccall.Register("nox_xxx_useEnchant_53ED60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_useEnchant_53ED60((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_useFireWand_53F670 = ccall.Register("nox_xxx_useFireWand_53F670", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_useFireWand_53F670(a.Int32(0), (*server.Object)(a.Ptr(1))))
	})
	cptr_nox_xxx_useLesserFireballStaff_53F290 = ccall.Register("nox_xxx_useLesserFireballStaff_53F290", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_useLesserFireballStaff_53F290(a.Int32(0), (*uint32)(a.Ptr(1))))
	})
	cptr_nox_xxx_useMushroom_53ECE0 = ccall.Register("nox_xxx_useMushroom_53ECE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_useMushroom_53ECE0((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_usePotion_53EF70 = ccall.Register("nox_xxx_usePotion_53EF70", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(nox_xxx_usePotion_53EF70((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_nox_xxx_useRead_53F7C0 = ccall.Register("nox_xxx_useRead_53F7C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_useRead_53F7C0(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_useShock_52C5A0 = ccall.Register("nox_xxx_useShock_52C5A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_useShock_52C5A0(a.Int32(0), a.Int32(1), a.Int32(2), (*server.Object)(a.Ptr(3)), (*int32)(a.Ptr(4)), a.Int32(5)))
	})
	cptr_nox_xxx_useSpellReward_53F9E0 = ccall.Register("nox_xxx_useSpellReward_53F9E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_useSpellReward_53F9E0(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_useWandCastSpell_53F4F0 = ccall.Register("nox_xxx_useWandCastSpell_53F4F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_useWandCastSpell_53F4F0(a.Int32(0), (*uint32)(a.Ptr(1))))
	})
	cptr_nox_xxx_vampirismEffect_4E07C0 = ccall.Register("nox_xxx_vampirismEffect_4E07C0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_vampirismEffect_4E07C0((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), (*nox_object_t)(a.Ptr(2)), (*server.Object)(a.Ptr(3)), (*int32)(a.Ptr(4)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_warcryStunMonsters_539B90 = ccall.Register("nox_xxx_warcryStunMonsters_539B90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt16(nox_xxx_warcryStunMonsters_539B90(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_waterBarrel_53CC30 = ccall.Register("nox_xxx_waterBarrel_53CC30", func(a *ccall.Args) ccall.Ret {
		nox_xxx_waterBarrel_53CC30((*float32)(a.Ptr(0)), (*types.Pointf)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_nox_xxx_windowAccessProc_454BA0 = ccall.Register("nox_xxx_windowAccessProc_454BA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_windowAccessProc_454BA0(a.Int32(0), a.Int32(1), (*int32)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_windowAdvancedServProc_4BDDB0 = ccall.Register("nox_xxx_windowAdvancedServProc_4BDDB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_windowAdvancedServProc_4BDDB0(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_windowMplayFilterProc_489E70 = ccall.Register("nox_xxx_windowMplayFilterProc_489E70", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_windowMplayFilterProc_489E70(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_windowMultiplayerSub_439E70 = ccall.Register("nox_xxx_windowMultiplayerSub_439E70", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_windowMultiplayerSub_439E70(a.Int32(0), a.Uint32(1), (*int32)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_windowOptionsProc_4ADF30 = ccall.Register("nox_xxx_windowOptionsProc_4ADF30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_windowOptionsProc_4ADF30(a.Int32(0), a.Int32(1), (*int32)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_windowServerOptionsDrawProc_458500 = ccall.Register("nox_xxx_windowServerOptionsDrawProc_458500", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_windowServerOptionsDrawProc_458500((*nox_window)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_nox_xxx_windowServerOptionsGeneralProc_4AD5D0 = ccall.Register("nox_xxx_windowServerOptionsGeneralProc_4AD5D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_windowServerOptionsGeneralProc_4AD5D0(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_wndEditDrawNoImage_488160 = ccall.Register("nox_xxx_wndEditDrawNoImage_488160", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndEditDrawNoImage_488160((*nox_window)(a.Ptr(0)), (*nox_window_data)(a.Ptr(1))))
	})
	cptr_nox_xxx_wndEditDrawWithImage_488870 = ccall.Register("nox_xxx_wndEditDrawWithImage_488870", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndEditDrawWithImage_488870((*nox_window)(a.Ptr(0)), (*nox_window_data)(a.Ptr(1))))
	})
	cptr_nox_xxx_wndEditProcPre_488710 = ccall.Register("nox_xxx_wndEditProcPre_488710", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndEditProcPre_488710(a.Int32(0), a.Uint32(1), (*uint16)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_wndEditProc_487D70 = ccall.Register("nox_xxx_wndEditProc_487D70", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndEditProc_487D70((*nox_window)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_wndListboxDrawNoImage_4A3C50 = ccall.Register("nox_xxx_wndListboxDrawNoImage_4A3C50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndListboxDrawNoImage_4A3C50((*nox_window)(a.Ptr(0)), (*nox_window_data)(a.Ptr(1))))
	})
	cptr_nox_xxx_wndListboxDrawWithImage_4A3FC0 = ccall.Register("nox_xxx_wndListboxDrawWithImage_4A3FC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndListboxDrawWithImage_4A3FC0((*nox_window)(a.Ptr(0)), (*nox_window_data)(a.Ptr(1))))
	})
	cptr_nox_xxx_wndListboxProcPre_4A30D0 = ccall.Register("nox_xxx_wndListboxProcPre_4A30D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndListboxProcPre_4A30D0((*nox_window)(a.Ptr(0)), a.Uint32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_nox_xxx_wndListboxProcWithData10_4A2DE0 = ccall.Register("nox_xxx_wndListboxProcWithData10_4A2DE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndListboxProcWithData10_4A2DE0(a.Int32(0), a.Int32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_nox_xxx_wndListboxProcWithoutData10_4A28E0 = ccall.Register("nox_xxx_wndListboxProcWithoutData10_4A28E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndListboxProcWithoutData10_4A28E0((*uint32)(a.Ptr(0)), a.Int32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_nox_xxx_wndProc_44E6E0 = ccall.Register("nox_xxx_wndProc_44E6E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndProc_44E6E0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_wndRadioButtonDrawNoImg_4A8820 = ccall.Register("nox_xxx_wndRadioButtonDrawNoImg_4A8820", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndRadioButtonDrawNoImg_4A8820(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_wndRadioButtonDraw_4A8A20 = ccall.Register("nox_xxx_wndRadioButtonDraw_4A8A20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndRadioButtonDraw_4A8A20(a.Int32(0), a.Int32(1)))
	})
	cptr_nox_xxx_wndRadioButtonProcPre_4A93C0 = ccall.Register("nox_xxx_wndRadioButtonProcPre_4A93C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndRadioButtonProcPre_4A93C0(a.Int32(0), a.Int32(1), (*uint16)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_wndRadioButtonProc_4A84E0 = ccall.Register("nox_xxx_wndRadioButtonProc_4A84E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndRadioButtonProc_4A84E0((*uint32)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_nox_xxx_wndScrollBoxDraw_4B4BA0 = ccall.Register("nox_xxx_wndScrollBoxDraw_4B4BA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndScrollBoxDraw_4B4BA0(a.Int32(0), a.Int32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_nox_xxx_wndScrollBoxDraw_4B5540 = ccall.Register("nox_xxx_wndScrollBoxDraw_4B5540", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndScrollBoxDraw_4B5540(a.Int32(0), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_nox_xxx_wndScrollBoxDraw_4B5620 = ccall.Register("nox_xxx_wndScrollBoxDraw_4B5620", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndScrollBoxDraw_4B5620((*nox_window)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_nox_xxx_wndScrollBoxProc_4B5320 = ccall.Register("nox_xxx_wndScrollBoxProc_4B5320", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndScrollBoxProc_4B5320(a.Int32(0), a.Uint32(1), a.Int32(2), a.Uint32(3)))
	})
	cptr_nox_xxx_wndSummonBigButtonProc_4C24B0 = ccall.Register("nox_xxx_wndSummonBigButtonProc_4C24B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndSummonBigButtonProc_4C24B0(a.Int32(0), a.Int32(1), a.Uint32(2)))
	})
	cptr_nox_xxx_wndSummonProc_4C2B10 = ccall.Register("nox_xxx_wndSummonProc_4C2B10", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wndSummonProc_4C2B10((*nox_window)(a.Ptr(0)), a.Uint32(1), a.Uint32(2)))
	})
	cptr_nox_xxx_wnd_49C760 = ccall.Register("nox_xxx_wnd_49C760", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nox_xxx_wnd_49C760(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_nox_xxx_zombieBurnDeleteCheck_544CA0 = ccall.Register("nox_xxx_zombieBurnDeleteCheck_544CA0", func(a *ccall.Args) ccall.Ret {
		nox_xxx_zombieBurnDeleteCheck_544CA0((*uint32)(a.Ptr(0)))
		return ccall.RetVoid()
	})
	cptr_nullsub_22 = ccall.Register("nullsub_22", func(a *ccall.Args) ccall.Ret {
		nullsub_22()
		return ccall.RetVoid()
	})
	cptr_nullsub_29 = ccall.Register("nullsub_29", func(a *ccall.Args) ccall.Ret {
		nullsub_29()
		return ccall.RetVoid()
	})
	cptr_nullsub_36 = ccall.Register("nullsub_36", func(a *ccall.Args) ccall.Ret {
		nullsub_36()
		return ccall.RetVoid()
	})
	cptr_nullsub_38 = ccall.Register("nullsub_38", func(a *ccall.Args) ccall.Ret {
		nullsub_38()
		return ccall.RetVoid()
	})
	cptr_nullsub_39 = ccall.Register("nullsub_39", func(a *ccall.Args) ccall.Ret {
		nullsub_39()
		return ccall.RetVoid()
	})
	cptr_nullsub_40 = ccall.Register("nullsub_40", func(a *ccall.Args) ccall.Ret {
		nullsub_40()
		return ccall.RetVoid()
	})
	cptr_nullsub_41 = ccall.Register("nullsub_41", func(a *ccall.Args) ccall.Ret {
		nullsub_41()
		return ccall.RetVoid()
	})
	cptr_nullsub_42 = ccall.Register("nullsub_42", func(a *ccall.Args) ccall.Ret {
		nullsub_42()
		return ccall.RetVoid()
	})
	cptr_nullsub_43 = ccall.Register("nullsub_43", func(a *ccall.Args) ccall.Ret {
		nullsub_43()
		return ccall.RetVoid()
	})
	cptr_nullsub_44 = ccall.Register("nullsub_44", func(a *ccall.Args) ccall.Ret {
		nullsub_44()
		return ccall.RetVoid()
	})
	cptr_nullsub_8 = ccall.Register("nullsub_8", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(nullsub_8(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_4138E0 = ccall.Register("sub_4138E0", func(a *ccall.Args) ccall.Ret {
		sub_4138E0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_sub_413900 = ccall.Register("sub_413900", func(a *ccall.Args) ccall.Ret {
		sub_413900(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_sub_41C280 = ccall.Register("sub_41C280", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_41C280(a.Ptr(0)))
	})
	cptr_sub_41C780 = ccall.Register("sub_41C780", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_41C780(a.Int32(0)))
	})
	cptr_sub_438330 = ccall.Register("sub_438330", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_438330())
	})
	cptr_sub_438370 = ccall.Register("sub_438370", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_438370())
	})
	cptr_sub_438770 = ccall.Register("sub_438770", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_438770())
	})
	cptr_sub_438C80 = ccall.Register("sub_438C80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_438C80(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_438E30 = ccall.Register("sub_438E30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_438E30((*nox_window)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_sub_438EF0 = ccall.Register("sub_438EF0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_438EF0((*uint32)(a.Ptr(0)), a.Int32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_sub_439050 = ccall.Register("sub_439050", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_439050((*nox_window)(a.Ptr(0)), a.Uint32(1), (*int32)(a.Ptr(2)), a.Uint32(3)))
	})
	cptr_sub_439D00 = ccall.Register("sub_439D00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_439D00((*nox_window)(a.Ptr(0)), a.Int32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_sub_43B490 = ccall.Register("sub_43B490", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_43B490())
	})
	cptr_sub_43E8E0 = ccall.Register("sub_43E8E0", func(a *ccall.Args) ccall.Ret {
		sub_43E8E0(a.Int(0))
		return ccall.RetVoid()
	})
	cptr_sub_43E910 = ccall.Register("sub_43E910", func(a *ccall.Args) ccall.Ret {
		sub_43E910(a.Int(0))
		return ccall.RetVoid()
	})
	cptr_sub_43E940 = ccall.Register("sub_43E940", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43E940(a.Ptr(0)))
	})
	cptr_sub_43E9F0 = ccall.Register("sub_43E9F0", func(a *ccall.Args) ccall.Ret {
		sub_43E9F0()
		return ccall.RetVoid()
	})
	cptr_sub_43EA20 = ccall.Register("sub_43EA20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43EA20(a.Ptr(0)))
	})
	cptr_sub_43EC10 = ccall.Register("sub_43EC10", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43EC10())
	})
	cptr_sub_43EC30 = ccall.Register("sub_43EC30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43EC30(a.Ptr(0)))
	})
	cptr_sub_43ECB0 = ccall.Register("sub_43ECB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43ECB0(a.Ptr(0)))
	})
	cptr_sub_43ED00 = ccall.Register("sub_43ED00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43ED00((*uint32)(a.Ptr(0))))
	})
	cptr_sub_43EFD0 = ccall.Register("sub_43EFD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43EFD0(a.Ptr(0)))
	})
	cptr_sub_43F010 = ccall.Register("sub_43F010", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43F010((*AudioVoice)(a.Ptr(0))))
	})
	cptr_sub_43F030 = ccall.Register("sub_43F030", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43F030(a.Int(0)))
	})
	cptr_sub_43F050 = ccall.Register("sub_43F050", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43F050())
	})
	cptr_sub_43F060 = ccall.Register("sub_43F060", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43F060((*uint32)(a.Ptr(0))))
	})
	cptr_sub_43F0D0 = ccall.Register("sub_43F0D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_43F0D0())
	})
	cptr_sub_445B40 = ccall.Register("sub_445B40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_445B40())
	})
	cptr_sub_445BA0 = ccall.Register("sub_445BA0", func(a *ccall.Args) ccall.Ret {
		sub_445BA0()
		return ccall.RetVoid()
	})
	cptr_sub_4466C0 = ccall.Register("sub_4466C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4466C0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_44E320 = ccall.Register("sub_44E320", func(a *ccall.Args) ccall.Ret {
		sub_44E320()
		return ccall.RetVoid()
	})
	cptr_sub_44E6F0 = ccall.Register("sub_44E6F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_44E6F0((*uint32)(a.Ptr(0)), (*nox_window_data)(a.Ptr(1))))
	})
	cptr_sub_44E8D0 = ccall.Register("sub_44E8D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_44E8D0())
	})
	cptr_sub_4526D0 = ccall.Register("sub_4526D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4526D0((*nox_audio_voice_t)(a.Ptr(0))))
	})
	cptr_sub_4526F0 = ccall.Register("sub_4526F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4526F0((*soundHolder139)(a.Ptr(0))))
	})
	cptr_sub_452770 = ccall.Register("sub_452770", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_452770((*nox_audio_voice_t)(a.Ptr(0))))
	})
	cptr_sub_453350 = ccall.Register("sub_453350", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_453350(a.Int32(0), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_4533D0 = ccall.Register("sub_4533D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4533D0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_453750 = ccall.Register("sub_453750", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_453750())
	})
	cptr_sub_453B80 = ccall.Register("sub_453B80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_453B80(a.Int32(0), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_453C00 = ccall.Register("sub_453C00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_453C00(a.Int32(0), a.Int32(1), (*int32)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_454120 = ccall.Register("sub_454120", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_454120())
	})
	cptr_sub_454A90 = ccall.Register("sub_454A90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_454A90(a.Int32(0), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_455CD0 = ccall.Register("sub_455CD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_455CD0((*uint8)(a.Ptr(0)), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_4560D0 = ccall.Register("sub_4560D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4560D0(a.Int32(0), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_456640 = ccall.Register("sub_456640", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_456640(a.Int32(0), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_4567C0 = ccall.Register("sub_4567C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4567C0(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_459150 = ccall.Register("sub_459150", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_459150())
	})
	cptr_sub_45D7D0 = ccall.Register("sub_45D7D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_45D7D0((*int2)(a.Ptr(0)), (*int2)(a.Ptr(1))))
	})
	cptr_sub_45EF40 = ccall.Register("sub_45EF40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_45EF40())
	})
	cptr_sub_45F480 = ccall.Register("sub_45F480", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_45F480((*nox_window)(a.Ptr(0))))
	})
	cptr_sub_45F520 = ccall.Register("sub_45F520", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_45F520((*nox_window)(a.Ptr(0)), a.Uint32(1)))
	})
	cptr_sub_45F5D0 = ccall.Register("sub_45F5D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_45F5D0((*nox_window)(a.Ptr(0))))
	})
	cptr_sub_45F8F0 = ccall.Register("sub_45F8F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_45F8F0())
	})
	cptr_sub_45F9B0 = ccall.Register("sub_45F9B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_45F9B0((*nox_window)(a.Ptr(0))))
	})
	cptr_sub_4625D0 = ccall.Register("sub_4625D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4625D0((*nox_window)(a.Ptr(0))))
	})
	cptr_sub_464770 = ccall.Register("sub_464770", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_464770(a.Int32(0), a.Int32(1), a.Uint32(2)))
	})
	cptr_sub_464BD0 = ccall.Register("sub_464BD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_464BD0(a.Int32(0), a.Int32(1), a.Uint32(2)))
	})
	cptr_sub_465CD0 = ccall.Register("sub_465CD0", func(a *ccall.Args) ccall.Ret {
		sub_465CD0((*int2)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3))
		return ccall.RetVoid()
	})
	cptr_sub_466160 = ccall.Register("sub_466160", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_466160())
	})
	cptr_sub_4661D0 = ccall.Register("sub_4661D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4661D0())
	})
	cptr_sub_466220 = ccall.Register("sub_466220", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_466220(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_466550 = ccall.Register("sub_466550", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_466550(a.Int32(0), a.Uint32(1)))
	})
	cptr_sub_466620 = ccall.Register("sub_466620", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_466620(a.Int32(0), a.Int32(1), a.Uint32(2)))
	})
	cptr_sub_466BA0 = ccall.Register("sub_466BA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_466BA0((*uint32)(a.Ptr(0)), a.Int32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_sub_466BF0 = ccall.Register("sub_466BF0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_466BF0(a.Int32(0), a.Int32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_sub_466E20 = ccall.Register("sub_466E20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_466E20((*uint32)(a.Ptr(0))))
	})
	cptr_sub_466F50 = ccall.Register("sub_466F50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_466F50((*nox_window)(a.Ptr(0)), (*int32)(a.Ptr(1))))
	})
	cptr_sub_46A5D0 = ccall.Register("sub_46A5D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_46A5D0((*nox_window)(a.Ptr(0)), (*nox_window_data)(a.Ptr(1))))
	})
	cptr_sub_46A7E0 = ccall.Register("sub_46A7E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_46A7E0((*nox_window)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_46A820 = ccall.Register("sub_46A820", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_46A820(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_46F060 = ccall.Register("sub_46F060", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_46F060())
	})
	cptr_sub_46F080 = ccall.Register("sub_46F080", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_46F080(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_470E90 = ccall.Register("sub_470E90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_470E90(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_470F40_draw = ccall.Register("sub_470F40_draw", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_470F40_draw((*nox_window)(a.Ptr(0))))
	})
	cptr_sub_4710B0 = ccall.Register("sub_4710B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4710B0())
	})
	cptr_sub_471250 = ccall.Register("sub_471250", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_471250((*nox_window)(a.Ptr(0))))
	})
	cptr_sub_471450 = ccall.Register("sub_471450", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_471450((*nox_window)(a.Ptr(0))))
	})
	cptr_sub_476E90 = ccall.Register("sub_476E90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_476E90())
	})
	cptr_sub_478480 = ccall.Register("sub_478480", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_478480(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_478650 = ccall.Register("sub_478650", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_478650(a.Int32(0), a.Int32(1), a.Uint32(2)))
	})
	cptr_sub_478850 = ccall.Register("sub_478850", func(a *ccall.Args) ccall.Ret {
		sub_478850(a.Int32(0), a.Int16(1), a.Int32(2), a.Int32(3))
		return ccall.RetVoid()
	})
	cptr_sub_478970 = ccall.Register("sub_478970", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_478970())
	})
	cptr_sub_478E50 = ccall.Register("sub_478E50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_478E50(a.Int32(0), a.Int32(1), a.Uint32(2)))
	})
	cptr_sub_479680 = ccall.Register("sub_479680", func(a *ccall.Args) ccall.Ret {
		sub_479680()
		return ccall.RetVoid()
	})
	cptr_sub_479690 = ccall.Register("sub_479690", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_479690(a.Int32(0), a.Int16(1), a.Int16(2), a.Int32(3)))
	})
	cptr_sub_479810 = ccall.Register("sub_479810", func(a *ccall.Args) ccall.Ret {
		sub_479810()
		return ccall.RetVoid()
	})
	cptr_sub_479820 = ccall.Register("sub_479820", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_479820(a.Int32(0), a.Int16(1)))
	})
	cptr_sub_479BE0 = ccall.Register("sub_479BE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_479BE0((*uint32)(a.Ptr(0)), a.Int32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_sub_479C40 = ccall.Register("sub_479C40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_479C40((*nox_window)(a.Ptr(0)), (*nox_window_data)(a.Ptr(1))))
	})
	cptr_sub_479CB0 = ccall.Register("sub_479CB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_479CB0(a.Int32(0), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_479D00 = ccall.Register("sub_479D00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_479D00())
	})
	cptr_sub_47FCE0 = ccall.Register("sub_47FCE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_47FCE0((*uint32)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_sub_480220 = ccall.Register("sub_480220", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(sub_480220((*uint8)(a.Ptr(0)), (*uint8)(a.Ptr(1)))))
	})
	cptr_sub_480250 = ccall.Register("sub_480250", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(sub_480250((*uint8)(a.Ptr(0)), (*uint16)(a.Ptr(1)))))
	})
	cptr_sub_481770 = ccall.Register("sub_481770", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(sub_481770((*int2)(a.Ptr(0)), a.Int32(1), a.Uint16(2))))
	})
	cptr_sub_4873C0 = ccall.Register("sub_4873C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4873C0((*nox_audio_channel_t)(a.Ptr(0))))
	})
	cptr_sub_48C9F0 = ccall.Register("sub_48C9F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_48C9F0((*nox_window)(a.Ptr(0))))
	})
	cptr_sub_49B420 = ccall.Register("sub_49B420", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_49B420(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_49CA60 = ccall.Register("sub_49CA60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_49CA60(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_4A18E0 = ccall.Register("sub_4A18E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_4A18E0((*gui.Window)(a.Ptr(0)), a.Int(1), a.Int(2), a.Int(3)))
	})
	cptr_sub_4A22A0 = ccall.Register("sub_4A22A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A22A0((*nox_window)(a.Ptr(0)), (*nox_window_data)(a.Ptr(1))))
	})
	cptr_sub_4A4970 = ccall.Register("sub_4A4970", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A4970())
	})
	cptr_sub_4A49A0 = ccall.Register("sub_4A49A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A49A0())
	})
	cptr_sub_4A49D0 = ccall.Register("sub_4A49D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A49D0(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_4A4A20 = ccall.Register("sub_4A4A20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A4A20(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_4A50A0 = ccall.Register("sub_4A50A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_4A50A0())
	})
	cptr_sub_4A50D0 = ccall.Register("sub_4A50D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_4A50D0())
	})
	cptr_sub_4A6890 = ccall.Register("sub_4A6890", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A6890())
	})
	cptr_sub_4A6C90 = ccall.Register("sub_4A6C90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A6C90())
	})
	cptr_sub_4A6D20 = ccall.Register("sub_4A6D20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A6D20(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_4A6DC0 = ccall.Register("sub_4A6DC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A6DC0((*nox_window)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_sub_4A7270 = ccall.Register("sub_4A7270", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7270((*nox_window)(a.Ptr(0)), a.Int32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_sub_4A7330 = ccall.Register("sub_4A7330", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7330(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Uint32(3)))
	})
	cptr_sub_4A7A80 = ccall.Register("sub_4A7A80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7A80((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7AC0 = ccall.Register("sub_4A7AC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7AC0((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7B00 = ccall.Register("sub_4A7B00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7B00((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7B40 = ccall.Register("sub_4A7B40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7B40((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7BA0 = ccall.Register("sub_4A7BA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7BA0((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7BC0 = ccall.Register("sub_4A7BC0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7BC0((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7C00 = ccall.Register("sub_4A7C00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7C00((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7C40 = ccall.Register("sub_4A7C40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7C40((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7C60 = ccall.Register("sub_4A7C60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7C60((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7CE0 = ccall.Register("sub_4A7CE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7CE0((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7D00 = ccall.Register("sub_4A7D00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7D00((*int8)(a.Ptr(0))))
	})
	cptr_sub_4A7D50 = ccall.Register("sub_4A7D50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4A7D50((*int8)(a.Ptr(0))))
	})
	cptr_sub_4AA9C0 = ccall.Register("sub_4AA9C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_4AA9C0())
	})
	cptr_sub_4AAA10 = ccall.Register("sub_4AAA10", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_4AAA10())
	})
	cptr_sub_4AABE0 = ccall.Register("sub_4AABE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4AABE0(a.Int32(0), a.Int32(1), (*int32)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_4AB0C0 = ccall.Register("sub_4AB0C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4AB0C0())
	})
	cptr_sub_4AB340 = ccall.Register("sub_4AB340", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4AB340((*nox_window)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_4AB390 = ccall.Register("sub_4AB390", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4AB390(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_4AB420 = ccall.Register("sub_4AB420", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4AB420((*int32)(a.Ptr(0))))
	})
	cptr_sub_4AD570 = ccall.Register("sub_4AD570", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4AD570())
	})
	cptr_sub_4ADEF0 = ccall.Register("sub_4ADEF0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4ADEF0((*uint32)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_sub_4B4860 = ccall.Register("sub_4B4860", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4B4860(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_4B5010 = ccall.Register("sub_4B5010", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4B5010(a.Int32(0), a.Uint32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_4B51E0 = ccall.Register("sub_4B51E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4B51E0(a.Int32(0), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_4B52C0 = ccall.Register("sub_4B52C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4B52C0(a.Int32(0), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_4BA8B0 = ccall.Register("sub_4BA8B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_4BA8B0((*int2)(a.Ptr(0)), (*int2)(a.Ptr(1)), (*int32)(a.Ptr(2))))
	})
	cptr_sub_4BD8C0 = ccall.Register("sub_4BD8C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4BD8C0(a.Int32(0)))
	})
	cptr_sub_4BD940 = ccall.Register("sub_4BD940", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4BD940(a.Int32(0)))
	})
	cptr_sub_4BD9B0 = ccall.Register("sub_4BD9B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4BD9B0((*nox_audio_voice_t)(a.Ptr(0))))
	})
	cptr_sub_4BDDA0 = ccall.Register("sub_4BDDA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4BDDA0())
	})
	cptr_sub_4BE320 = ccall.Register("sub_4BE320", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4BE320())
	})
	cptr_sub_4BE330 = ccall.Register("sub_4BE330", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4BE330(a.Int32(0), a.Uint32(1), (*int32)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_4BFCD0 = ccall.Register("sub_4BFCD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4BFCD0(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_4BFDD0 = ccall.Register("sub_4BFDD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4BFDD0((*uint32)(a.Ptr(0)), a.Int32(1), a.Uint32(2)))
	})
	cptr_sub_4C0030 = ccall.Register("sub_4C0030", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C0030((*nox_window)(a.Ptr(0))))
	})
	cptr_sub_4C01C0 = ccall.Register("sub_4C01C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C01C0(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_4C0630 = ccall.Register("sub_4C0630", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C0630(a.Int32(0), a.Uint32(1), a.Uint32(2)))
	})
	cptr_sub_4C0C90 = ccall.Register("sub_4C0C90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C0C90(a.Int32(0), a.Int32(1), (*nox_window)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_4C0D00 = ccall.Register("sub_4C0D00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C0D00())
	})
	cptr_sub_4C1120 = ccall.Register("sub_4C1120", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C1120(a.Int32(0), a.Int32(1), (**uint16)(a.Ptr(2))))
	})
	cptr_sub_4C24A0 = ccall.Register("sub_4C24A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C24A0())
	})
	cptr_sub_4C26F0 = ccall.Register("sub_4C26F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_4C26F0((*gui.Window)(a.Ptr(0))))
	})
	cptr_sub_4C27F0 = ccall.Register("sub_4C27F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C27F0((*uint32)(a.Ptr(0))))
	})
	cptr_sub_4C2BD0 = ccall.Register("sub_4C2BD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C2BD0())
	})
	cptr_sub_4C2BE0 = ccall.Register("sub_4C2BE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C2BE0())
	})
	cptr_sub_4C2C20 = ccall.Register("sub_4C2C20", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C2C20((*nox_window)(a.Ptr(0)), a.Int32(1), a.Uint32(2)))
	})
	cptr_sub_4C2CE0 = ccall.Register("sub_4C2CE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C2CE0())
	})
	cptr_sub_4C3410 = ccall.Register("sub_4C3410", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C3410((*int32)(a.Ptr(0))))
	})
	cptr_sub_4C3A60 = ccall.Register("sub_4C3A60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C3A60((*uint32)(a.Ptr(0)), a.Uint32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_sub_4C3A90 = ccall.Register("sub_4C3A90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_4C3A90(a.Int(0), a.Int(1), (*int32)(a.Ptr(2)), a.Int(3)))
	})
	cptr_sub_4C3CD0 = ccall.Register("sub_4C3CD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C3CD0((*nox_window)(a.Ptr(0)), a.Uint32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_4C3EB0 = ccall.Register("sub_4C3EB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4C3EB0(a.Int32(0), a.Int32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_sub_4CA650 = ccall.Register("sub_4CA650", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CA650(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_4CA720 = ccall.Register("sub_4CA720", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CA720(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_4CAF80 = ccall.Register("sub_4CAF80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CAF80(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_4CAFF0 = ccall.Register("sub_4CAFF0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CAFF0((*uint32)(a.Ptr(0)), (*nox_window_data)(a.Ptr(1))))
	})
	cptr_sub_4CB1A0 = ccall.Register("sub_4CB1A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CB1A0((*uint32)(a.Ptr(0)), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_4CB880 = ccall.Register("sub_4CB880", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CB880())
	})
	cptr_sub_4CBB70 = ccall.Register("sub_4CBB70", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CBB70())
	})
	cptr_sub_4CBBB0 = ccall.Register("sub_4CBBB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CBBB0())
	})
	cptr_sub_4CBE70 = ccall.Register("sub_4CBE70", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(sub_4CBE70(a.Int(0), a.Int(1), (*int32)(a.Ptr(2)), a.Int(3)))
	})
	cptr_sub_4CBF60 = ccall.Register("sub_4CBF60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CBF60((*nox_window)(a.Ptr(0)), a.Uint32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_4CC140 = ccall.Register("sub_4CC140", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CC140((*uint32)(a.Ptr(0)), a.Uint32(1), a.Uint32(2), a.Int32(3)))
	})
	cptr_sub_4CC170 = ccall.Register("sub_4CC170", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CC170(a.Int32(0), a.Int32(1), (*int8)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_4CCD00 = ccall.Register("sub_4CCD00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CCD00(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_sub_4CCE70 = ccall.Register("sub_4CCE70", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CCE70(a.Int32(0), (*uint32)(a.Ptr(1))))
	})
	cptr_sub_4CD090 = ccall.Register("sub_4CD090", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CD090(a.Int32(0), (*uint32)(a.Ptr(1))))
	})
	cptr_sub_4CD0C0 = ccall.Register("sub_4CD0C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CD0C0(a.Int32(0), (*uint32)(a.Ptr(1))))
	})
	cptr_sub_4CD0F0 = ccall.Register("sub_4CD0F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CD0F0(a.Int32(0), (*uint32)(a.Ptr(1))))
	})
	cptr_sub_4CD120 = ccall.Register("sub_4CD120", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CD120(a.Int32(0), (*uint32)(a.Ptr(1))))
	})
	cptr_sub_4CD400 = ccall.Register("sub_4CD400", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CD400((*noxrender.Viewport)(a.Ptr(0)), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_sub_4CD450 = ccall.Register("sub_4CD450", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CD450((*noxrender.Viewport)(a.Ptr(0)), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_sub_4CD690 = ccall.Register("sub_4CD690", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CD690((*noxrender.Viewport)(a.Ptr(0)), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_sub_4CE0A0 = ccall.Register("sub_4CE0A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CE0A0(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_sub_4CE340 = ccall.Register("sub_4CE340", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CE340(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_4CE360 = ccall.Register("sub_4CE360", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CE360(a.Int32(0), (*client.Drawable)(a.Ptr(1))))
	})
	cptr_sub_4CEED0 = ccall.Register("sub_4CEED0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CEED0(a.Int32(0), (*gui.WindowData)(a.Ptr(1))))
	})
	cptr_sub_4CF060 = ccall.Register("sub_4CF060", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4CF060(a.Int32(0), a.Uint32(1), (*int32)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_4DFB50 = ccall.Register("sub_4DFB50", func(a *ccall.Args) ccall.Ret {
		sub_4DFB50(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4DFB80 = ccall.Register("sub_4DFB80", func(a *ccall.Args) ccall.Ret {
		sub_4DFB80(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4DFD10 = ccall.Register("sub_4DFD10", func(a *ccall.Args) ccall.Ret {
		sub_4DFD10(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4DFDB0 = ccall.Register("sub_4DFDB0", func(a *ccall.Args) ccall.Ret {
		sub_4DFDB0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4DFE10 = ccall.Register("sub_4DFE10", func(a *ccall.Args) ccall.Ret {
		sub_4DFE10(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4E0140 = ccall.Register("sub_4E0140", func(a *ccall.Args) ccall.Ret {
		sub_4E0140(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4E0170 = ccall.Register("sub_4E0170", func(a *ccall.Args) ccall.Ret {
		sub_4E0170(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4E0370 = ccall.Register("sub_4E0370", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(sub_4E0370((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4), (*float32)(a.Ptr(5)))))
	})
	cptr_sub_4E0380 = ccall.Register("sub_4E0380", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(sub_4E0380((*server.ModifierEff)(a.Ptr(0)), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4), (*float32)(a.Ptr(5)))))
	})
	cptr_sub_4E14A0 = ccall.Register("sub_4E14A0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4E14A0())
	})
	cptr_sub_4E14B0 = ccall.Register("sub_4E14B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4E14B0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_sub_4E23C0 = ccall.Register("sub_4E23C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4E23C0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_sub_4E24B0 = ccall.Register("sub_4E24B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4E24B0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_sub_4E24E0 = ccall.Register("sub_4E24E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4E24E0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Int32(4)))
	})
	cptr_sub_4E79B0 = ccall.Register("sub_4E79B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4E79B0(a.Int32(0)))
	})
	cptr_sub_4EA2C0 = ccall.Register("sub_4EA2C0", func(a *ccall.Args) ccall.Ret {
		sub_4EA2C0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4EA400 = ccall.Register("sub_4EA400", func(a *ccall.Args) ccall.Ret {
		sub_4EA400(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4EAAA0 = ccall.Register("sub_4EAAA0", func(a *ccall.Args) ccall.Ret {
		sub_4EAAA0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_sub_4EAAD0 = ccall.Register("sub_4EAAD0", func(a *ccall.Args) ccall.Ret {
		sub_4EAAD0(a.Int32(0), (*server.Object)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_sub_4EACA0 = ccall.Register("sub_4EACA0", func(a *ccall.Args) ccall.Ret {
		sub_4EACA0((*server.Object)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4EB340 = ccall.Register("sub_4EB340", func(a *ccall.Args) ccall.Ret {
		sub_4EB340((*float32)(a.Ptr(0)), (*types.Pointf)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_sub_4EBB50 = ccall.Register("sub_4EBB50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4EBB50(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_4EBE40 = ccall.Register("sub_4EBE40", func(a *ccall.Args) ccall.Ret {
		sub_4EBE40(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_4EDDE0 = ccall.Register("sub_4EDDE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4EDDE0((*nox_object_t)(a.Ptr(0)), (*nox_object_t)(a.Ptr(1)), (*float2)(a.Ptr(2))))
	})
	cptr_sub_4F0450 = ccall.Register("sub_4F0450", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4F0450((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_4F0490 = ccall.Register("sub_4F0490", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4F0490((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_4F3400 = ccall.Register("sub_4F3400", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4F3400(a.Int32(0), a.Int32(1), a.Int32(2)))
	})
	cptr_sub_4F3DD0 = ccall.Register("sub_4F3DD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_4F3DD0(a.Int32(0), (*nox_object_t)(a.Ptr(1))))
	})
	cptr_sub_50DFB0 = ccall.Register("sub_50DFB0", func(a *ccall.Args) ccall.Ret {
		sub_50DFB0((*float32)(a.Ptr(0)), (*server.Object)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_sub_515C80 = ccall.Register("sub_515C80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_515C80(a.Int32(0), (*uint8)(a.Ptr(1))))
	})
	cptr_sub_5180B0 = ccall.Register("sub_5180B0", func(a *ccall.Args) ccall.Ret {
		sub_5180B0(a.Int32(0), (*radiusArgs)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_sub_51B860 = ccall.Register("sub_51B860", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_51B860((*nox_object_t)(a.Ptr(0))))
	})
	cptr_sub_52BEB0 = ccall.Register("sub_52BEB0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52BEB0(a.Int32(0), a.Int32(1), (*nox_object_t)(a.Ptr(2)), a.Int32(3)))
	})
	cptr_sub_52BF50 = ccall.Register("sub_52BF50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52BF50(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), (*int32)(a.Ptr(4))))
	})
	cptr_sub_52CA80 = ccall.Register("sub_52CA80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52CA80(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_52CBD0 = ccall.Register("sub_52CBD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52CBD0(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_52CCD0 = ccall.Register("sub_52CCD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52CCD0(a.Int32(0), a.Int32(1), a.Int32(2)))
	})
	cptr_sub_52CE60 = ccall.Register("sub_52CE60", func(a *ccall.Args) ccall.Ret {
		sub_52CE60(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_sub_52DD50 = ccall.Register("sub_52DD50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52DD50(a.Int32(0), a.Int32(1), a.Int32(2), a.Int32(3), a.Ptr(4)))
	})
	cptr_sub_52E660 = ccall.Register("sub_52E660", func(a *ccall.Args) ccall.Ret {
		sub_52E660(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_52EF30 = ccall.Register("sub_52EF30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52EF30((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_52EFD0 = ccall.Register("sub_52EFD0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52EFD0(a.Int32(0)))
	})
	cptr_sub_52F1D0 = ccall.Register("sub_52F1D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52F1D0(a.Int32(0)))
	})
	cptr_sub_52F220 = ccall.Register("sub_52F220", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52F220((*int32)(a.Ptr(0))))
	})
	cptr_sub_52F2E0 = ccall.Register("sub_52F2E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52F2E0(a.Ptr(0)))
	})
	cptr_sub_52F460 = ccall.Register("sub_52F460", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52F460(a.Ptr(0)))
	})
	cptr_sub_52F650 = ccall.Register("sub_52F650", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52F650((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_52F670 = ccall.Register("sub_52F670", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_52F670((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_530100 = ccall.Register("sub_530100", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_530100((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_530250 = ccall.Register("sub_530250", func(a *ccall.Args) ccall.Ret {
		return ccall.RetUint32(sub_530250((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_530270 = ccall.Register("sub_530270", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_530270((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_5305D0 = ccall.Register("sub_5305D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_5305D0((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_530650 = ccall.Register("sub_530650", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_530650((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_530880 = ccall.Register("sub_530880", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_530880((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_530A30_spell_execdur = ccall.Register("sub_530A30_spell_execdur", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_530A30_spell_execdur(a.Int32(0)))
	})
	cptr_sub_530CA0 = ccall.Register("sub_530CA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_530CA0((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_530D30 = ccall.Register("sub_530D30", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_530D30((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_531290 = ccall.Register("sub_531290", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_531290(a.Int32(0)))
	})
	cptr_sub_531490 = ccall.Register("sub_531490", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_531490((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_5314F0 = ccall.Register("sub_5314F0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_5314F0(a.Int32(0)))
	})
	cptr_sub_531560 = ccall.Register("sub_531560", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_531560((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_531920 = ccall.Register("sub_531920", func(a *ccall.Args) ccall.Ret {
		sub_531920(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_5319E0 = ccall.Register("sub_5319E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_5319E0((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_531AF0 = ccall.Register("sub_531AF0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_531AF0((*server.DurSpell)(a.Ptr(0))))
	})
	cptr_sub_531E90 = ccall.Register("sub_531E90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_531E90(a.Int32(0)))
	})
	cptr_sub_532040 = ccall.Register("sub_532040", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_532040(a.Int32(0), (*server.MonsterUpdateData)(a.Ptr(1))))
	})
	cptr_sub_532110 = ccall.Register("sub_532110", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_532110(a.Int32(0)))
	})
	cptr_sub_532390 = ccall.Register("sub_532390", func(a *ccall.Args) ccall.Ret {
		sub_532390(a.Int32(0), (*server.Object)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_sub_532540 = ccall.Register("sub_532540", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(sub_532540(a.Int32(0))))
	})
	cptr_sub_533EB0 = ccall.Register("sub_533EB0", func(a *ccall.Args) ccall.Ret {
		sub_533EB0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_5361B0 = ccall.Register("sub_5361B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(sub_5361B0((*int8)(a.Ptr(0)), a.Int32(1))))
	})
	cptr_sub_536260 = ccall.Register("sub_536260", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(sub_536260((*int8)(a.Ptr(0)), a.Int32(1))))
	})
	cptr_sub_5364E0 = ccall.Register("sub_5364E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_5364E0((*int8)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_sub_536550 = ccall.Register("sub_536550", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_536550((*int8)(a.Ptr(0)), (*uint32)(a.Ptr(1))))
	})
	cptr_sub_536580 = ccall.Register("sub_536580", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_536580((*int8)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_sub_5365B0 = ccall.Register("sub_5365B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_5365B0((*int8)(a.Ptr(0)), (*server.TriggerUpdateData)(a.Ptr(1))))
	})
	cptr_sub_536600 = ccall.Register("sub_536600", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_536600((*int8)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_sub_536B40 = ccall.Register("sub_536B40", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_536B40((*int8)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_sub_536D80 = ccall.Register("sub_536D80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_536D80((*int8)(a.Ptr(0)), a.Int32(1)))
	})
	cptr_sub_536DA0 = ccall.Register("sub_536DA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_536DA0((*int8)(a.Ptr(0)), (*int32)(a.Ptr(1))))
	})
	cptr_sub_536DE0 = ccall.Register("sub_536DE0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_536DE0((*int8)(a.Ptr(0)), (*uint8)(a.Ptr(1))))
	})
	cptr_sub_536E50 = ccall.Register("sub_536E50", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_536E50((*int8)(a.Ptr(0)), (*uint8)(a.Ptr(1))))
	})
	cptr_sub_536E80 = ccall.Register("sub_536E80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_536E80((*int8)(a.Ptr(0)), (*int32)(a.Ptr(1))))
	})
	cptr_sub_538510 = ccall.Register("sub_538510", func(a *ccall.Args) ccall.Ret {
		sub_538510(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_5386A0 = ccall.Register("sub_5386A0", func(a *ccall.Args) ccall.Ret {
		sub_5386A0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_53A720 = ccall.Register("sub_53A720", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_53A720(a.Int32(0), (*nox_object_t)(a.Ptr(1)), a.Int32(2), a.Int32(3)))
	})
	cptr_sub_53B300 = ccall.Register("sub_53B300", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_53B300((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_53BD10 = ccall.Register("sub_53BD10", func(a *ccall.Args) ccall.Ret {
		sub_53BD10(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_53C140 = ccall.Register("sub_53C140", func(a *ccall.Args) ccall.Ret {
		sub_53C140((*float32)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_53C240 = ccall.Register("sub_53C240", func(a *ccall.Args) ccall.Ret {
		sub_53C240((*float32)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_53D8C0 = ccall.Register("sub_53D8C0", func(a *ccall.Args) ccall.Ret {
		sub_53D8C0(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_53F830 = ccall.Register("sub_53F830", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_53F830(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_53F930 = ccall.Register("sub_53F930", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_53F930(a.Int32(0), a.Int32(1)))
	})
	cptr_sub_544740 = ccall.Register("sub_544740", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_544740((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_544750 = ccall.Register("sub_544750", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_544750((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_544930 = ccall.Register("sub_544930", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_544930((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_544940 = ccall.Register("sub_544940", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_544940((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_544950 = ccall.Register("sub_544950", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_544950(a.Int32(0)))
	})
	cptr_sub_544B20 = ccall.Register("sub_544B20", func(a *ccall.Args) ccall.Ret {
		sub_544B20(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_544D60 = ccall.Register("sub_544D60", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_544D60(a.Int32(0)))
	})
	cptr_sub_545210 = ccall.Register("sub_545210", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_545210(a.Int32(0)))
	})
	cptr_sub_545300 = ccall.Register("sub_545300", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_545300(a.Int32(0)))
	})
	cptr_sub_545340 = ccall.Register("sub_545340", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_545340(a.Int32(0)))
	})
	cptr_sub_5453E0 = ccall.Register("sub_5453E0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt8(sub_5453E0(a.Int32(0)))
	})
	cptr_sub_5456B0 = ccall.Register("sub_5456B0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_5456B0((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_5456C0 = ccall.Register("sub_5456C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_5456C0((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_5456D0 = ccall.Register("sub_5456D0", func(a *ccall.Args) ccall.Ret {
		sub_5456D0(a.Int32(0))
		return ccall.RetVoid()
	})
	cptr_sub_545790 = ccall.Register("sub_545790", func(a *ccall.Args) ccall.Ret {
		return ccall.RetUint32(uint32(sub_545790((*server.Object)(a.Ptr(0)))))
	})
	cptr_sub_5457C0 = ccall.Register("sub_5457C0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_5457C0((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_546410 = ccall.Register("sub_546410", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_546410((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_546420 = ccall.Register("sub_546420", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_546420((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_548220 = ccall.Register("sub_548220", func(a *ccall.Args) ccall.Ret {
		sub_548220((*int32)(a.Ptr(0)), (*float32)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_sub_549270 = ccall.Register("sub_549270", func(a *ccall.Args) ccall.Ret {
		sub_549270(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_5494C0 = ccall.Register("sub_5494C0", func(a *ccall.Args) ccall.Ret {
		sub_5494C0((*float32)(a.Ptr(0)), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_549D80 = ccall.Register("sub_549D80", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_549D80(a.Int32(0)))
	})
	cptr_sub_549E00 = ccall.Register("sub_549E00", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_549E00(a.Int32(0)))
	})
	cptr_sub_549E70 = ccall.Register("sub_549E70", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_549E70((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_549E90 = ccall.Register("sub_549E90", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_549E90(a.Int32(0)))
	})
	cptr_sub_549FA0 = ccall.Register("sub_549FA0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_549FA0(a.Int32(0)))
	})
	cptr_sub_54A250 = ccall.Register("sub_54A250", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_54A250((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_54A310 = ccall.Register("sub_54A310", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_54A310(a.Int32(0)))
	})
	cptr_sub_54A750 = ccall.Register("sub_54A750", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_54A750(a.Int32(0)))
	})
	cptr_sub_54A7D0 = ccall.Register("sub_54A7D0", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_54A7D0((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_54A850 = ccall.Register("sub_54A850", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_54A850((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_54A890 = ccall.Register("sub_54A890", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_54A890((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_54A900 = ccall.Register("sub_54A900", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_54A900((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_54A950 = ccall.Register("sub_54A950", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt32(sub_54A950((*server.Object)(a.Ptr(0))))
	})
	cptr_sub_54C950 = ccall.Register("sub_54C950", func(a *ccall.Args) ccall.Ret {
		return ccall.RetPtr(unsafe.Pointer(sub_54C950((*server.Object)(a.Ptr(0)))))
	})
	cptr_sub_54E850 = ccall.Register("sub_54E850", func(a *ccall.Args) ccall.Ret {
		sub_54E850(a.Int32(0), a.Int32(1))
		return ccall.RetVoid()
	})
	cptr_sub_54EF60 = ccall.Register("sub_54EF60", func(a *ccall.Args) ccall.Ret {
		sub_54EF60((*float32)(a.Ptr(0)), (*float2)(a.Ptr(1)))
		return ccall.RetVoid()
	})
	cptr_winMainMenuAnimOutDoneFnc = ccall.Register("winMainMenuAnimOutDoneFnc", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(winMainMenuAnimOutDoneFnc())
	})
	cptr_winMainMenuAnimOutStartFnc = ccall.Register("winMainMenuAnimOutStartFnc", func(a *ccall.Args) ccall.Ret {
		return ccall.RetInt(winMainMenuAnimOutStartFnc())
	})
}
