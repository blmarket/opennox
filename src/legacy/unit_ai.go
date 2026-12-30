package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_gameSetAudioFadeoutMb_501AC0 func(v int)
	Nox_xxx_unitUpdateMonster_50A5C0     func(a1 *server.Object)
)

type Nox_player_polygon_check_data struct {
	Field_0 [35]uint32
}

func init() {
	for typ, a := range map[ai.ActionType]struct {
		Start, Update, End, Cancel func(*server.Object)
	}{
		ai.ACTION_ESCORT: {
			Update: func(u *server.Object) { _ = nox_xxx_mobActionEscort_546430((*int32)(u.CObj())) },
			End:    func(u *server.Object) { _ = sub_546410(u) },
			Cancel: func(u *server.Object) { _ = sub_546420(u) },
		},
		ai.ACTION_GUARD:   {Update: func(u *server.Object) { _ = nox_xxx_mobActionGuard_546010(int32(uintptr(u.CObj()))) }},
		ai.ACTION_HUNT:    {Update: func(u *server.Object) { _ = nox_xxx_mobActionHunt_5449D0(int32(uintptr(u.CObj()))) }},
		ai.ACTION_RETREAT: {Update: func(u *server.Object) { _ = nox_xxx_mobActionRetreat_545440(int32(uintptr(u.CObj()))) }},
		ai.ACTION_MOVE_TO: {Update: func(u *server.Object) { _ = nox_xxx_mobActionMoveTo_5443F0(int32(uintptr(u.CObj()))) }},
		ai.ACTION_FAR_MOVE_TO: {
			Update: func(u *server.Object) { _ = nox_xxx_mobActionMoveToFar_5445C0((*int32)(u.CObj())) },
		},
		ai.ACTION_DODGE: {Update: func(u *server.Object) { nox_xxx_mobActionDodge_544640(int32(uintptr(u.CObj()))) }},
		ai.ACTION_ROAM: {
			Start:  func(u *server.Object) { _ = sub_545790(u) },
			Update: func(u *server.Object) { _ = nox_xxx_mobActionRoam_5457E0((*int32)(u.CObj())) },
			Cancel: func(u *server.Object) { _ = sub_5457C0(u) },
		},
		ai.ACTION_PICKUP_OBJECT: {Update: func(u *server.Object) { _ = nox_xxx_mobActionPickupObject_544B90(int32(uintptr(u.CObj()))) }},
		ai.ACTION_RETREAT_TO_MASTER: {
			Start:  func(u *server.Object) { _ = sub_5456B0(u) },
			Update: func(u *server.Object) { sub_5456D0(int32(uintptr(u.CObj()))) },
			End:    func(u *server.Object) { _ = sub_5456C0(u) },
		},
		ai.ACTION_FIGHT: {
			Start:  func(u *server.Object) { _ = nox_xxx_mobActionFightStart_531E20(uint32(uintptr(u.CObj()))) },
			Update: func(u *server.Object) { _ = nox_xxx_mobActionFight_531EC0(int32(uintptr(u.CObj()))) },
			End:    func(u *server.Object) { _ = sub_531E90(int32(uintptr(u.CObj()))) },
		},
		ai.ACTION_MELEE_ATTACK: {
			Start:  func(u *server.Object) { _ = nox_xxx_mobActionMelee1_532130(int32(uintptr(u.CObj()))) },
			Update: func(u *server.Object) { _ = nox_xxx_mobActionMeleeAtt_532440(int32(uintptr(u.CObj()))) },
			Cancel: aiActionPop,
		},
		ai.ACTION_MISSILE_ATTACK: {
			Start:  func(u *server.Object) { _ = sub_532540(int32(uintptr(u.CObj()))) },
			Update: func(u *server.Object) { _ = nox_xxx_mobActionMissileAtt_532610(int32(uintptr(u.CObj()))) },
			Cancel: aiActionPop,
		},
		ai.ACTION_BLOCK_ATTACK: {
			Update: func(u *server.Object) { _ = nox_xxx_monsterShieldBlockStart_532070(int32(uintptr(u.CObj()))) },
			Cancel: aiActionPop,
		},
		ai.ACTION_BLOCK_FINISH: {
			Update: func(u *server.Object) { _ = nox_xxx_monsterShieldBlockStop_5320E0(int32(uintptr(u.CObj()))) },
			Cancel: aiActionPop,
		},
		ai.ACTION_WEAPON_BLOCK: {
			Update: func(u *server.Object) { _ = sub_532110(int32(uintptr(u.CObj()))) },
			Cancel: aiActionPop,
		},
		ai.ACTION_FLEE: {
			Start:  func(u *server.Object) { _ = sub_544740(u) },
			Update: func(u *server.Object) { _ = nox_xxx_mobActionFlee_544760(int32(uintptr(u.CObj()))) },
			End:    func(u *server.Object) { _ = sub_544750(u) },
		},
		ai.ACTION_FACE_LOCATION: {Update: func(u *server.Object) { _ = sub_545210(int32(uintptr(u.CObj()))) }, Cancel: aiActionPop},
		ai.ACTION_FACE_OBJECT:   {Update: func(u *server.Object) { _ = sub_545300(int32(uintptr(u.CObj()))) }, Cancel: aiActionPop},
		ai.ACTION_FACE_ANGLE:    {Update: func(u *server.Object) { _ = sub_545340(int32(uintptr(u.CObj()))) }, Cancel: aiActionPop},
		ai.ACTION_SET_ANGLE:     {Update: func(u *server.Object) { _ = sub_5453E0(int32(uintptr(u.CObj()))) }, Cancel: aiActionPop},
		ai.ACTION_RANDOM_WALK:   {Update: func(u *server.Object) { _ = nox_xxx_mobActionRandomWalk_545020(int32(uintptr(u.CObj()))) }},
		ai.ACTION_DYING: {
			Start:  func(u *server.Object) { _ = nox_xxx_mobGenericDeath_544C40(int32(uintptr(u.CObj()))) },
			Update: func(u *server.Object) { _ = sub_544D60(int32(uintptr(u.CObj()))) },
			End:    func(u *server.Object) { nox_xxx_zombieBurnDeleteCheck_544CA0((*uint32)(u.CObj())) },
		},
		ai.ACTION_DEAD: {
			Start:  func(u *server.Object) { _ = nox_xxx_mobActionDead1_544D80((*uint32)(u.CObj())) },
			Update: func(u *server.Object) { nox_xxx_mobActionDead2_544EC0(int32(uintptr(u.CObj()))) },
		},
		ai.ACTION_GET_UP:   {Update: func(u *server.Object) { _ = nox_xxx_mobActionGetUp_534A90(int32(uintptr(u.CObj()))) }},
		ai.ACTION_CONFUSED: {Update: func(u *server.Object) { _ = nox_xxx_mobActionConfuse_545140(int32(uintptr(u.CObj()))) }},
		ai.ACTION_MOVE_TO_HOME: {
			Start:  func(u *server.Object) { _ = nox_xxx_mobActionReturnToHome_544920(u) },
			Update: func(u *server.Object) { _ = sub_544950(int32(uintptr(u.CObj()))) },
			End:    func(u *server.Object) { _ = sub_544930(u) },
			Cancel: func(u *server.Object) { _ = sub_544940(u) },
		},
	} {
		server.RegisterAIAction(cgoAIAction{typ: typ, start: a.Start, update: a.Update, end: a.End, cancel: a.Cancel})
	}
}

func aiActionPop(u *server.Object) {
	_ = nox_ai_action_pop_532100(asObjectC(u))
}

type cgoAIAction struct {
	typ                        ai.ActionType
	start, update, end, cancel func(*server.Object)
}

func (a cgoAIAction) Type() ai.ActionType {
	return a.typ
}

func (a cgoAIAction) Start(u *server.Object) {
	if a.start != nil {
		a.start(u)
	}
}

func (a cgoAIAction) Update(u *server.Object) {
	if a.update != nil {
		a.update(u)
	}
}

func (a cgoAIAction) End(u *server.Object) {
	if a.end != nil {
		a.end(u)
	}
}

func (a cgoAIAction) Cancel(u *server.Object) {
	if a.cancel != nil {
		a.cancel(u)
	}
}

func nox_ai_debug_print(str *int8) {
	if noxflags.HasEngine(noxflags.EngineShowAI) {
		ai.Log.Printf("%s", GoString(str))
	}
}

func sub_545E60(a1c *nox_object_t) int { return asObjectS(a1c).Sub_545E60() }

func nox_xxx_gameSetAudioFadeoutMb_501AC0(v int) { Nox_xxx_gameSetAudioFadeoutMb_501AC0(v) }

func nox_xxx_monsterPopAction_50A160(a1 *nox_object_t) int {
	return asObjectS(a1).MonsterPopAction()
}

func nox_xxx_monsterPushAction_50A260_impl(u *nox_object_t, act int, file *int8, line int) unsafe.Pointer {
	return asObjectS(u).MonsterPushActionImpl(ai.ActionType(act), GoString(file), line).C()
}

func nox_xxx_unitUpdateMonster_50A5C0(a1 *nox_object_t) {
	Nox_xxx_unitUpdateMonster_50A5C0(asObjectS(a1))
}

func nox_xxx_monsterClearActionStack_50A3A0(a1 *nox_object_t) {
	asObjectS(a1).ClearActionStack()
}

func nox_xxx_checkMobAction_50A0D0(a1 *nox_object_t, a2 int) int {
	return bool2int(asObjectS(a1).UpdateDataMonster().HasAction(ai.ActionType(a2)))
}

func nox_xxx_generateRetreatPath_50CA00(ptr *types.Pointf, sz int, obj *nox_object_t, p *float2) int {
	return GetServer().Nox_xxx_generateRetreatPath_50CA00(unsafe.Slice(ptr, sz), asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p)))
}

func nox_xxx_creatureSetDetailedPath_50D220(obj *nox_object_t, p *float2) {
	GetServer().Nox_xxx_creatureSetDetailedPath_50D220(asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p)))
}

func sub_50B810(obj *nox_object_t, p *float2) int {
	return bool2int(GetServer().Sub_50B810(asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p))))
}

func sub_50CB20(obj *nox_object_t, p *float2) *nox_waypoint_t {
	return asWaypointC(GetServer().Sub_50CB20(asObjectS(obj), (*types.Pointf)(unsafe.Pointer(p))))
}

func sub_50B500() {
	GetServer().S().AI.Paths.Sub_50B500()
}

func sub_50B510() {
	GetServer().S().AI.Paths.Sub_50B510()
}

func sub_50CB00() int {
	points := GetServer().S().AI.Paths.Points()
	return len(points)
}

func sub_50CB10() unsafe.Pointer {
	points := GetServer().S().AI.Paths.Points()
	if len(points) == 0 {
		return nil
	}
	return unsafe.Pointer(&points[0])
}

func Nox_xxx_mobSearchEdible_544A00(a1 *server.Object, a2 float32) int {
	return int(nox_xxx_mobSearchEdible_544A00(asObjectC(a1), float32(a2)))
}
func Nox_xxx_weaponGetStaminaByType_4F7E80(a1 int) int {
	return int(nox_xxx_weaponGetStaminaByType_4F7E80(int32(a1)))
}
func Nox_xxx_mobGetMoveAttemptTime_534810(a1 *server.Object) int {
	return int(nox_xxx_mobGetMoveAttemptTime_534810(asObjectC(a1)))
}
func Nox_xxx_unitIsDangerous_547120(a1 *server.Object, a2 *server.Object) {
	nox_xxx_unitIsDangerous_547120(asObjectC(a1), asObjectC(a2))
}
func Nox_xxx_checkIsKillable_528190(a1 *server.Object) int {
	return int(nox_xxx_checkIsKillable_528190(asObjectC(a1)))
}
func Nox_xxx_polygonIsPlayerInPolygon_4217B0(a1 unsafe.Pointer, a2 int) *Nox_player_polygon_check_data {
	return (*Nox_player_polygon_check_data)(unsafe.Pointer(nox_xxx_polygonIsPlayerInPolygon_4217B0((*int2)(a1), int32(a2))))
}
func Nox_xxx_mobAction_50A910(a1 *server.Object) {
	nox_xxx_mobAction_50A910(asObjectC(a1))
}
func Nox_xxx_monsterGetSoundSet_424300(a1 *server.Object) unsafe.Pointer {
	return nox_xxx_monsterGetSoundSet_424300(asObjectC(a1))
}
func Nox_xxx_monsterPlayHurtSound_532800(a1 *server.Object) {
	nox_xxx_monsterPlayHurtSound_532800(asObjectC(a1))
}
func Nox_xxx_mobAction_5469B0(a1 *server.Object) {
	nox_xxx_mobAction_5469B0(asObjectC(a1))
}
func Nox_xxx_unitUpdateSightMB_5281F0(a1 *server.Object) {
	nox_xxx_unitUpdateSightMB_5281F0(asObjectC(a1))
}
func Nox_xxx_monsterMainAIFn_547210(a1 *server.Object) {
	nox_xxx_monsterMainAIFn_547210(asObjectC(a1))
}
func Nox_xxx_updateNPCAnimData_50A850(a1 *server.Object) {
	nox_xxx_updateNPCAnimData_50A850(asObjectC(a1))
}
func Nox_xxx_monsterPolygonEnter_421FF0(a1 *server.Object) {
	nox_xxx_monsterPolygonEnter_421FF0(asObjectC(a1))
}
func Nox_xxx_monsterMimicCheckMorph_534950(a1 *server.Object) {
	nox_xxx_monsterMimicCheckMorph_534950(asObjectC(a1))
}
func Sub_5466F0(a1 *server.Object) int {
	return int(sub_5466F0(asObjectC(a1)))
}
func Nox_xxx_mobHealSomeone_5411A0(a1 *server.Object) {
	nox_xxx_mobHealSomeone_5411A0(asObjectC(a1))
}
func Nox_xxx_mobActionCast_5413B0(a1 *server.Object, a2 int) {
	nox_xxx_mobActionCast_5413B0(asObjectC(a1), int32(a2))
}
