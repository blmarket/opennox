package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

// GoldenVars maps original Nox 1.2b global addresses to OpenNox Go
// variables that replaced parts of the memmap blobs. Differential tests
// bind these addresses so the same fixture reaches both implementations.
// Only tests read it; it adds no work at run time. Each area registers
// its variables in its own golden_vars_*.go file.
var goldenVars = map[uint32]goldenVar{}

type goldenVar struct {
	ptr  unsafe.Pointer
	size uintptr
}

func registerGoldenVar[T any](addr uint32, p *T) {
	goldenVars[addr] = goldenVar{unsafe.Pointer(p), unsafe.Sizeof(*p)}
}

// GoldenVar returns OpenNox storage for an original global, or nil.
func GoldenVar(addr uint32) (unsafe.Pointer, uintptr) {
	v := goldenVars[addr]
	return v.ptr, v.size
}

// GoldenVarAddrs lists every registered original address.
func GoldenVarAddrs() []uint32 {
	out := make([]uint32, 0, len(goldenVars))
	for a := range goldenVars {
		out = append(out, a)
	}
	return out
}

// Thin wrappers for golden differential tests (zero production overhead).
func GoldenCircleCollide_550D00(a1, a2 *server.Object) {
	nox_xxx_collisionCheckCircleCircle_550D00(int32(uintptr(unsafe.Pointer(a1))), int32(uintptr(unsafe.Pointer(a2))))
}

func GoldenElevatorCollide_551AE0(a1, a2 *server.Object, a3 int32) {
	sub_551AE0(int32(uintptr(unsafe.Pointer(a1))), int32(uintptr(unsafe.Pointer(a2))), a3)
}

func GoldenElevatorShaftCollide_551C40(a1, a2 *server.Object) {
	sub_551C40(a1, int32(uintptr(unsafe.Pointer(a2))))
}

func GoldenDamageWeapon_4E1560(item, holder, attacker, src *server.Object, amt float32, dtyp int32) {
	nox_xxx_playerDamageWeapon_4E1560(
		int32(uintptr(unsafe.Pointer(item))),
		int32(uintptr(unsafe.Pointer(holder))),
		int32(uintptr(unsafe.Pointer(attacker))),
		int32(uintptr(unsafe.Pointer(src))),
		amt, dtyp,
	)
}

func GoldenEquipDamage_4E16D0(item, holder, attacker, src *server.Object, amt float32, dtyp int32) {
	nox_xxx_equipDamage_4E16D0(
		int32(uintptr(unsafe.Pointer(item))),
		int32(uintptr(unsafe.Pointer(holder))),
		int32(uintptr(unsafe.Pointer(attacker))),
		int32(uintptr(unsafe.Pointer(src))),
		amt, dtyp,
	)
}

func GoldenDurabilityTier_57B190(cur, max uint16) int32 {
	return sub_57B190(cur, max)
}

func GoldenDamageArmor_4E1500(a1, a2, a3 *server.Object, dmg, dtyp int32) int32 {
	return nox_xxx_damageArmor_4E1500(
		int32(uintptr(unsafe.Pointer(a1))),
		int32(uintptr(unsafe.Pointer(a2))),
		int32(uintptr(unsafe.Pointer(a3))),
		dmg, dtyp,
	)
}

func GoldenNPCEquipWeapon_53A2C0(npc, item *server.Object) int32 {
	return nox_xxx_NPCEquipWeapon_53A2C0(int32(uintptr(unsafe.Pointer(npc))), asObjectC(item))
}

func GoldenNPCUnequipWeapon_53A030(npc, item *server.Object) int32 {
	return nox_xxx_equipWeaponNPC_53A030(int32(uintptr(unsafe.Pointer(npc))), int32(uintptr(unsafe.Pointer(item))))
}

func GoldenNPCEquipArmor_53E520(npc, item *server.Object) int32 {
	return nox_xxx_NPCEquipArmor_53E520(int32(uintptr(unsafe.Pointer(npc))), (*uint32)(unsafe.Pointer(item)))
}

func GoldenNPCUnequipArmor_53E3A0(npc, item *server.Object) int32 {
	return sub_53E3A0(int32(uintptr(unsafe.Pointer(npc))), asObjectC(item))
}

func GoldenRechargeItem_53C520(item *server.Object, amt int32) int32 {
	return nox_xxx_rechargeItem_53C520(item, amt)
}

func GoldenInventoryCountObjects_4E7D30(holder *server.Object, typ int32) int32 {
	return nox_xxx_inventoryCountObjects_4E7D30(holder, typ)
}

func GoldenDamageDefaultProc_4E0B30(a1, a2, a3 *server.Object, dmg, dtyp int32) int32 {
	return nox_xxx_damageDefaultProc_4E0B30(
		int32(uintptr(unsafe.Pointer(a1))),
		int32(uintptr(unsafe.Pointer(a2))),
		int32(uintptr(unsafe.Pointer(a3))),
		dmg, dtyp,
	)
}

func GoldenPlayerDamage_4E17B0(a1, a2, a3 *server.Object, dmg, dtyp int32) int32 {
	return nox_server_handler_PlayerDamage_4E17B0(
		int32(uintptr(unsafe.Pointer(a1))),
		int32(uintptr(unsafe.Pointer(a2))),
		int32(uintptr(unsafe.Pointer(a3))),
		dmg, dtyp,
	)
}

func GoldenUnitHPSetMax_4EE6F0(u *server.Object) {
	nox_xxx_unitHPsetOnMax_4EE6F0(int32(uintptr(unsafe.Pointer(u))))
}

func GoldenPlayerManaSub_4EEBF0(u *server.Object, amt int32) {
	nox_xxx_playerManaSub_4EEBF0(int32(uintptr(unsafe.Pointer(u))), amt)
}

func GoldenPlayerManaRefresh_4EECF0(u *server.Object) {
	nox_xxx_playerManaRefresh_4EECF0(int32(uintptr(unsafe.Pointer(u))))
}

func GoldenSpellManaCostCheck_4FCF90(u *server.Object, sp, mode int32) int32 {
	return sub_4FCF90(asObjectC(u), sp, mode)
}

func GoldenCheckPlrCantCast_4FD150(u *server.Object, sp, a3 int32) int32 {
	return nox_xxx_checkPlrCantCastSpell_4FD150(asObjectC(u), sp, a3)
}

func GoldenCollideProjectileSpark_4E8880(proj, target *server.Object) {
	nox_xxx_collideProjectileSpark_4E8880(int32(uintptr(unsafe.Pointer(proj))), int32(uintptr(unsafe.Pointer(target))))
}

func GoldenCollideSulphurShot_4E9D80(proj, target *server.Object, normal *float32) {
	nox_xxx_collideSulphurShot2_4E9D80(int32(uintptr(unsafe.Pointer(proj))), int32(uintptr(unsafe.Pointer(target))), normal)
}

func GoldenTestUnitBuffs_4FF350(u *server.Object, buff int8) int32 {
	return nox_xxx_testUnitBuffs_4FF350(asObjectC(u), buff)
}

func GoldenMobActionGet_50A020(u *server.Object) int32 {
	return nox_xxx_mobActionGet_50A020(u)
}

func GoldenMobActionScheduled_50A090(u *server.Object, act int32) int32 {
	return nox_xxx_monsterIsActionScheduled_50A090(u, act)
}

func GoldenMobPushAction_50A260(u *server.Object, act int32) unsafe.Pointer {
	return nox_xxx_monsterPushAction_50A260_impl(asObjectC(u), int(act), nil, 0)
}

func GoldenMobPopAction_50A160(u *server.Object) int {
	return nox_xxx_monsterPopAction_50A160(asObjectC(u))
}

func GoldenMobClearActionStack_50A3A0(u *server.Object) {
	nox_xxx_monsterClearActionStack_50A3A0(asObjectC(u))
}

func GoldenMobSetFightTarg_515D30(u, targ *server.Object) {
	nox_xxx_mobSetFightTarg_515D30(asObjectC(u), asObjectC(targ))
}

func GoldenUnitSetFollow_5158C0(u, targ *server.Object) {
	nox_xxx_unitSetFollow_5158C0(asObjectC(u), asObjectC(targ))
}

func GoldenUnitHunt_5157A0(u *server.Object) {
	nox_xxx_unitHunt_5157A0(asObjectC(u))
}

func GoldenUnitIdle_515820(u *server.Object) {
	nox_xxx_unitIdle_515820(asObjectC(u))
}

func GoldenMonsterWalkTo_514110(u *server.Object, x, y float32) {
	nox_xxx_monsterWalkTo_514110(asObjectC(u), x, y)
}

func GoldenMobRandomWalkDir_545090(u *server.Object) int32 {
	return sub_545090(u)
}

func GoldenJournalQuestSet_500540(name *int8, val int32) {
	nox_xxx_journalQuestSet_500540(name, val)
}

func GoldenJournalQuestGet_500750(name *int8) int32 {
	return sub_500750(name)
}

func GoldenJournalQuestReset_5007E0(pattern *int8) {
	sub_5007E0(pattern)
}

func GoldenQuestStageSet_4D7440(v int32) int32 {
	return sub_4D7440(v)
}

func GoldenQuestStageGet_4D7430() int32 {
	return sub_4D7430()
}

func GoldenDoorUpdate_548B60() {
	sub_548B60()
}

func GoldenChangeScore_4D8E90(u *server.Object, d int32) {
	nox_xxx_changeScore_4D8E90(int32(uintptr(unsafe.Pointer(u))), d)
}

func GoldenSubLessons_4D8EC0(u *server.Object, d int32) {
	nox_xxx_playerSubLessons_4D8EC0(int32(uintptr(unsafe.Pointer(u))), d)
}

func GoldenHasTeam_419130(t *server.ObjectTeam) int32 {
	return nox_xxx_servObjectHasTeam_419130(t)
}

func GoldenCompareTeams_419150(a, b *server.ObjectTeam) int32 {
	return nox_xxx_servCompareTeams_419150(a, b)
}

func GoldenNetSendFlagStatus_4D95A0(pl int32, a2, a3, a4 int8, a5 int16) int32 {
	return nox_xxx_netSendFlagStatus_4D95A0(pl, a2, a3, a4, a5)
}

func GoldenNetSendBallStatus_4D95F0(pl int32, a2 int8, a3 int16) int32 {
	return nox_xxx_netSendBallStatus_4D95F0(pl, a2, a3)
}

func GoldenNetFriendAddRemove_4D97A0(pl int32, u *server.Object, add int32) int32 {
	return nox_xxx_netFriendAddRemove_4D97A0(pl, asObjectC(u), add)
}

func GoldenNetSendSecondaryWeapon_4D9670(pl int32, u *server.Object, a3 int8) int32 {
	return nox_xxx_netSendSecondaryWeapon_4D9670(pl, asObjectC(u), a3)
}

func GoldenNetMsgLastQuiver_4D96B0(pl int32, u *server.Object) int32 {
	return nox_xxx_netMsgLastQuiver_4D96B0(pl, asObjectC(u))
}

func GoldenNetReportDequip_4D8590(pl int32, u *server.Object) int32 {
	return nox_xxx_netReportDequip_4D8590(pl, asObjectC(u))
}

func GoldenNetReportTotalHealth_4D85C0(pl int32, u *server.Object) int32 {
	return nox_xxx_netReportTotalHealth_4D85C0(pl, (*uint32)(unsafe.Pointer(u)))
}

func GoldenNetReportUnitCurrentHP_4D8620(pl int32, u *server.Object) int32 {
	return nox_xxx_netReportUnitCurrentHP_4D8620(pl, (*uint32)(unsafe.Pointer(u)))
}

func GoldenNetReportHealthDelta_4D8760(pl int32, code, delta int16) int16 {
	return nox_xxx_netReportHealthDelta_4D8760(pl, code, delta)
}

func GoldenNetReportStamina_4D8800(pl int32, u *server.Object) int32 {
	return nox_xxx_netReportStamina_4D8800(pl, int32(uintptr(unsafe.Pointer(u))))
}

func GoldenNetReportCharges_4D82B0(pl int32, item *server.Object, cur, max int8) int32 {
	return nox_xxx_netReportCharges_4D82B0(pl, asObjectC(item), cur, max)
}

func GoldenNetReportSpellStat_4D9630(pl, sp int32, lvl int8) int32 {
	return nox_xxx_netReportSpellStat_4D9630(pl, sp, lvl)
}

func GoldenScriptDialog_548D30(u *server.Object, ans int8) {
	nox_xxx_scriptDialog_548D30(asObjectC(u), ans)
}

func GoldenCircleBoxCollide_54AD50(a1, a2 *server.Object, a3 int32) {
	sub_54AD50(int32(uintptr(unsafe.Pointer(a1))), int32(uintptr(unsafe.Pointer(a2))), a3)
}

func GoldenBoxBoxCollide_550F80(a1, a2 *server.Object) {
	sub_550F80((*float32)(unsafe.Pointer(a1)), int32(uintptr(unsafe.Pointer(a2))))
}

func GoldenCircleDoorCollide_5488B0(door, obj *server.Object, a3 int32) {
	sub_5488B0((*int32)(unsafe.Pointer(door)), (*float32)(unsafe.Pointer(obj)), a3)
}

func GoldenBoxWallCollide_5504B0(obj *server.Object) {
	sub_5504B0(int32(uintptr(unsafe.Pointer(obj))))
}

func GoldenRecalcArmor_53E300(u *server.Object) int32 {
	return nox_xxx_recalculateArmorVal_53E300(u)
}

func GoldenDamageItems_4E2180(u, attacker, src *server.Object, dmg, dmgType int32) {
	nox_xxx_playerDamageItems_4E2180(int32(uintptr(unsafe.Pointer(u))), int32(uintptr(unsafe.Pointer(attacker))), int32(uintptr(unsafe.Pointer(src))), dmg, dmgType)
}

func GoldenCalcBoltDamage_4EF1E0(str int32, mod *server.Modifier) float64 {
	return nox_xxx_calcBoltDamage_4EF1E0(str, mod)
}

func GoldenSetSecondaryWeapon_53AB90(u, item *server.Object) {
	sub_53AB90(int32(uintptr(unsafe.Pointer(u))), int32(uintptr(unsafe.Pointer(item))))
}

func GoldenPlayerEquipWeapon_53A420(u, item *server.Object, a3, a4 int32) int32 {
	return nox_xxx_playerEquipWeapon_53A420((*uint32)(unsafe.Pointer(u)), asObjectC(item), a3, a4)
}

func GoldenPlayerDequipWeapon_53A140(u, item *server.Object, a3, a4 int32) int32 {
	return nox_xxx_playerDequipWeapon_53A140((*uint32)(unsafe.Pointer(u)), asObjectC(item), a3, a4)
}

func GoldenPlayerEquipArmor_53E650(u, item *server.Object, a3, a4 int32) int32 {
	return nox_xxx_playerEquipArmor_53E650((*uint32)(unsafe.Pointer(u)), asObjectC(item), a3, a4)
}

func GoldenPlayerDequipArmor_53E430(u, item *server.Object, a3, a4 int32) int32 {
	return sub_53E430((*uint32)(unsafe.Pointer(u)), asObjectC(item), a3, a4)
}

func GoldenMeleeTargetScan_5386A0(target, attacker *server.Object) {
	sub_5386A0(int32(uintptr(unsafe.Pointer(target))), int32(uintptr(unsafe.Pointer(attacker))))
}

func GoldenTestTwoPointsDir_4E6E50(p1 *types.Pointf, dir int32, p2 *types.Pointf) int32 {
	return nox_server_testTwoPointsAndDirection_4E6E50((*float2)(unsafe.Pointer(p1)), dir, (*float2)(unsafe.Pointer(p2)))
}

func init() {
	registerGoldenVar(0x5D4594+2488604, &dword_5d4594_2488604) // collide/update list head
	registerGoldenVar(0x5D4594+2488608, &dword_5d4594_2488608) // collide/update list tail
	registerGoldenVar(0x5D4594+2491552, &dword_5d4594_2491552) // active doors list head
	registerGoldenVar(0x5D4594+2386576, &dword_5d4594_2386576) // decay timer list head
	registerGoldenVar(0x5D4594+1563320, &dword_5d4594_1563320) // cached SmallFist type ID in PlayerDamage_4E17B0
	registerGoldenVar(0x5D4594+1570272, &dword_5d4594_1570272) // journal quest script state list head
	registerGoldenVar(0x5D4594+2649712, &dword_5d4594_2649712) // active player bitmask for important messages
	registerGoldenVar(0x5D4594+1565512, &dword_5d4594_1565512) // important message list head
	registerGoldenVar(0x5D4594+1565516, &dword_5d4594_1565516) // important message list tail
	registerGoldenVar(0x5D4594+2488652, &dword_5d4594_2488652) // melee best distance (0x833ee0)
	registerGoldenVar(0x5D4594+2488660, &dword_5d4594_2488660) // melee best target (0x833ee8)
}
