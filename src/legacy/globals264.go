package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/funcptr"
	"github.com/opennox/opennox/v1/server"
)

type groupObjFunc = funcptr.Callback[func(a1, a2 int32)]

var groupObjFuncSub515C80 = funcptr.New("sub_515C80", func(a1, a2 int32) {
	_ = sub_515C80(a1, (*uint8)(intPtr(a2)))
})

// Functions of player custom waypoints, magic entity spells, journal quest values, script group
// callbacks, mapgen prefabs and objects, vector normalization, NPC animations, monster spawns and
// onscreen counts, sentries, monster look-at, phantom player and simple object net sends, object
// velocities, and room coordinate rounding and rects, ported to Go.

func nox_xxx_playerSetCustomWP_4F79A0(a1, a2, a3 int32) {
	type customWPData struct {
		_         [168]byte
		Waypoints [3]*nox_object_t
		Cur       uint8
	}
	p1 := intPtr(a1)
	v3 := AsObjectP(p1).UpdateData
	if uint8(asPlayerUpdate(v3).Player.Field3680)&3 == 0 {
		wp := (*customWPData)(v3)
		slot := &wp.Waypoints[wp.Cur]
		if *slot != nil {
			v5 := float2{
				field_0: float32(math.Float32frombits(uint32(a2))),
				field_4: float32(math.Float32frombits(uint32(a3))),
			}
			nox_xxx_unitMove_4E7010(*slot, &v5)
		} else {
			*slot = nox_xxx_newObjectByTypeID_4E3810(internCStr("PlayerWaypoint"))
			nox_xxx_createAt_4DAA50(*slot, (*nox_object_t)(p1),
				float32(math.Float32frombits(uint32(a2))), float32(math.Float32frombits(uint32(a3))))
		}
	}
}

func nox_xxx_spell_4FE680(a1p *nox_object_t, a2 float32) {
	v3 := unsafe.Pointer(a1p)
	target := AsObjectP(v3)
	for v2 := (*nox_magic_entity_t)(intPtr(int32(dword_5d4594_1569672))); v2 != nil; {
		v4 := intPtr(int32(v2.caster))
		v6 := float64(AsObjectP(v4).PosVec.X) - float64(target.PosVec.X)
		v7 := float64(AsObjectP(v4).PosVec.Y) - float64(target.PosVec.Y)
		if (byte(AsObjectP(v4).ObjClass)&4 != 4 || nox_xxx_servCompareTeams_419150(&target.TeamVal, &AsObjectP(v4).TeamVal) == 0) &&
			math.Sqrt(v7*v7+v6*v6)+0.1 < float64(a2) &&
			nox_xxx_mapCheck_537110((*nox_object_t)(v3), (*nox_object_t)(intPtr(int32(v2.caster)))) != 0 {
			v8 := intPtr(int32(v2.caster))
			if uint8(AsObjectP(v8).ObjClass)&4 == 4 {
				v9 := AsObjectP(v8).UpdateData
				asPlayerUpdate(v9).SpellCastStart = 0
				asPlayerUpdate(v9).Field47_0 = 0
				msg := int32(15)
				nox_xxx_netInformTextMsg_4DA0F0(int32(asPlayerUpdate(v9).Player.PlayerInd), 0, &msg)
				nox_xxx_aud_501960(231, (*nox_object_t)(intPtr(int32(v2.caster))), 0, 0)
				nox_xxx_playerSetState_4FA020((*nox_object_t)(intPtr(int32(v2.caster))), 13)
			}
			v10 := v2.next
			if v10 != nil {
				v10.prev = v2.prev
			}
			v11 := v2.prev
			if v11 != nil {
				v11.next = v2.next
			} else {
				dword_5d4594_1569672 = uint32(uintptr(unsafe.Pointer(v2.next)))
			}
			v12 := v2.next
			nox_alloc_class_free_obj_first((*nox_alloc_class)(nox_alloc_magicEnt_1569668), unsafe.Pointer(v2))
			v2 = v12
		} else {
			v2 = v2.next
		}
	}
}

func sub_500770(a1 *int8) float64 {
	v1 := unsafe.Pointer(nox_xxx_scriptGetJournal_5005E0(a1))
	if v1 != nil {
		type journalEntry264 struct {
			_      [136]byte
			Val136 float32
		}
		return float64((*journalEntry264)(v1).Val136)
	}
	return 0.0
}

func nox_server_scriptExecuteFnForEachGroupObj_502670(groupPtr *uint8, expectedType int32, a3 nox_group_fn_t, a4 int32) {
	type scriptGroupNode struct {
		A, B uint32
		Next *scriptGroupNode
	}
	type scriptGroup struct {
		Type uint8
		_    [83]byte
		List *scriptGroupNode
	}
	if groupPtr == nil {
		return
	}
	gp := (*scriptGroup)(unsafe.Pointer(groupPtr))
	fn := (*groupObjFunc)(unsafe.Pointer(a3))
	switch gp.Type {
	case 0:
		if expectedType != 0 {
			break
		}
		for i := gp.List; i != nil; i = i.Next {
			if v5 := nox_xxx_netGetUnitByExtent_4ED020(int32(i.A)); v5 != 0 {
				if fn != nil {
					fn.Func()(v5, a4)
				}
			}
		}
	case 1:
		if expectedType != 1 {
			break
		}
		for j := gp.List; j != nil; j = j.Next {
			if v7 := nox_server_getWaypointById_579C40(int(j.A)); v7 != nil {
				if fn != nil {
					fn.Func()(int32(uintptr(unsafe.Pointer(v7))), a4)
				}
			}
		}
	case 2:
		if expectedType != 2 {
			break
		}
		for k := gp.List; k != nil; k = k.Next {
			if v9 := nox_server_getWallAtGrid_410580(int(k.A), int(k.B)); v9 != nil {
				if fn != nil {
					fn.Func()(int32(uintptr(v9)), a4)
				}
			}
		}
		fallthrough
	case 3:
		for l := gp.List; l != nil; l = l.Next {
			if v11 := nox_server_scriptGetGroup_57C0A0(int(l.A)); v11 != nil {
				nox_server_scriptExecuteFnForEachGroupObj_502670((*uint8)(v11), expectedType, a3, a4)
			}
		}
	}
}

func sub_504910(a1, a2 int32) int32 {
	type prefabObjNode struct {
		Obj  unsafe.Pointer
		Next *prefabObjNode
	}
	v2 := (*prefabObjNode)(dword_5d4594_1599540)
	if v2 != nil {
		v4 := float32(float64(int32(a1)))
		v5 := float32(float64(int32(a2)))
		for v2 != nil {
			obj := v2.Obj
			nx := float32(float64(v4) + float64(AsObjectP(obj).PosVec.X))
			ny := float32(float64(v5) + float64(AsObjectP(obj).PosVec.Y))
			AsObjectP(obj).PosVec.X = nx
			AsObjectP(obj).PosVec.Y = ny
			nox_xxx_createAt_4DAA50((*nox_object_t)(obj), nil, float32(nx), float32(ny))
			AsObjectP(obj).ObjFlags = object.Flags(uint32(AsObjectP(obj).ObjFlags) | 0x80000000)
			v2 = v2.Next
		}
	}
	return 1
}

func nox_xxx_utilNormalizeVector_509F20(a1 *float2) {
	x := float64(a1.field_0)
	y := float64(a1.field_4)
	v1 := float64(float32(math.Sqrt(x*x + y*y)))
	a1.field_0 = float32(float32(x / v1))
	a1.field_4 = float32(float32(y / v1))
}

func nox_xxx_updateNPCAnimData_50A850(a1p *nox_object_t) int8 {
	p1 := unsafe.Pointer(a1p)
	obj1 := AsObjectP(p1)
	v1 := obj1.UpdateData
	if byte(obj1.ObjSubClass)&0x10 != 0 {
		act := currentMonsterAction(v1).Action
		if act == 16 || act == 17 {
			asMonsterUpdate(v1).Field120_3 = 0
			return int8(int8(act))
		}
	}
	v2b := asMonsterUpdate(v1).Field120_3
	if v2b == 0 {
		type npcAnimEntry struct {
			_      [9]byte
			Frames uint8
			Delay  uint8
			_      byte
			Loop   uint32
		}
		v2 := (*npcAnimEntry)(unsafe.Pointer(nox_xxx_unitNPCActionToAnim_533D00(int32(uintptr(p1)))))
		v2b = uint8(uintptr(unsafe.Pointer(v2)))
		if v2 != nil {
			n := v2.Frames
			asMonsterUpdate(v1).Field120_0 = n
			if n == 0 {
				asMonsterUpdate(v1).Field120_3 = 1
				return int8(int8(v2b))
			}
			v3 := asMonsterUpdate(v1).Field120_2 + 1
			asMonsterUpdate(v1).Field120_2 = v3
			if int(v3) >= int(v2.Delay)+1 {
				v4 := asMonsterUpdate(v1).Field120_1 + 1
				asMonsterUpdate(v1).Field120_2 = 0
				asMonsterUpdate(v1).Field120_1 = v4
				v6 := v2.Frames
				if v4 >= v6 {
					if v2.Loop != 0 {
						asMonsterUpdate(v1).Field120_1 = 0
						return int8(int8(v2b))
					}
					asMonsterUpdate(v1).Field120_1 = v6 - 1
					asMonsterUpdate(v1).Field120_3 = 1
					return int8(int8(v2b))
				}
			}
		}
	}
	return int8(int8(v2b))
}

func sub_50D8D0() {
	for v0 := (*nox_spawn_t)(intPtr(int32(dword_5d4594_2386212))); v0 != nil; {
		v1 := v0.next
		v2 := 1
		for v3 := nox_xxx_getFirstPlayerUnit_4DA7C0(); v3 != nil; v3 = nox_xxx_getNextPlayerUnit_4DA7F0(v3) {
			p3 := unsafe.Pointer(v3)
			v4 := AsObjectP(p3).UpdateData
			if asPlayerUpdate(v4).Player.Field4792 == 1 && asPlayerUpdate(v4).Field78 == 0 &&
				float64(nox_xxx_calcDistance_4E6C00(v3, v0.obj)) < 700.0 {
				v2 = 0
			}
		}
		if v2 == 1 {
			nox_xxx_delayedDeleteObject_4E5CC0(v0.obj)
		}
		v0 = v1
	}
}

func sub_50DFB0(a1 *float32, a2 *server.Object) {
	p1 := unsafe.Pointer(a1)
	obj1 := AsObjectP(p1)
	if uint8(obj1.ObjClass)&2 != 0 && uint32(obj1.ObjFlags)&0x20 == 0 &&
		(uint32(obj1.ObjFlags)&0x8000 != 0x8000 || nox_xxx_unitIsZombie_534A40((*server.Object)(p1)) != 0) {
		v5 := float4{
			field_0: float32(a2.PosVec.X),
			field_4: float32(a2.PosVec.Y),
			field_8: float32(obj1.PosVec.X),
			field_C: float32(obj1.PosVec.Y),
		}
		if nox_xxx_mapTraceRay_535250(&v5, nil, nil, 69) == 1 {
			*memmap.PtrUint32(0x5D4594, 2386208)++
		}
	}
}

func nox_xxx_sentry_511020(a1 int32, a2 *sentryArgs) {
	p1 := intPtr(a1)
	obj1 := AsObjectP(p1)
	args := a2
	v2 := uint32(obj1.ObjFlags)
	if v2&0x41 == 0 &&
		(v2&0x10 == 0 || (nox_common_gameFlags_check_40A5C0(4096) && byte(obj1.ObjClass)&2 != 0 && uint32(obj1.ObjFlags)&0x8000 != 0x8000)) &&
		AsObjectP(p1).HealthData != nil {
		var a3 float2
		if nox_xxx_mathPointOnTheLine_57C8A0(args.Line, (*float2)(unsafe.Pointer(&obj1.PosVec)), &a3) != 0 {
			dx := float64(obj1.PosVec.X) - float64(a3.field_0)
			dy := float64(obj1.PosVec.Y) - float64(a3.field_4)
			r := float64(obj1.Shape.Circle.R)
			if r*r > dy*dy+dx*dx {
				v7 := args.Source
				v6 := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(intPtr(int32(v7))))
				callDamage(AsObjectP(p1).Damage, p1, unsafe.Pointer(v6), intPtr(int32(v7)), 500, 16)
				nox_xxx_aud_501960(298, (*nox_object_t)(p1), 0, 0)
			}
		}
	}
}

func sub_511250(a1 int32, a2 *float32) int32 {
	p2 := unsafe.Pointer(a2)
	obj2 := AsObjectP(p2)
	var v7 [9]byte
	v7[0] = 0x95 // -107
	*(*uint16)(unsafe.Pointer(&v7[1])) = uint16(sub_419A30(float32(obj2.PosVec.X)))
	*(*uint16)(unsafe.Pointer(&v7[3])) = uint16(sub_419A30(float32(obj2.PosVec.Y)))
	*(*uint16)(unsafe.Pointer(&v7[5])) = uint16(sub_419A30(float32(obj2.Pos39.X)))
	*(*uint16)(unsafe.Pointer(&v7[7])) = uint16(sub_419A30(float32(obj2.Pos39.Y)))
	return int32(nox_netlist_addToMsgListCli_40EBC0(int(a1), 1, (*uint8)(unsafe.Pointer(&v7[0])), 9))
}

func nox_xxx_monsterLookAt_5125A0(obj *nox_object_t, a2 int32) *float32 {
	p1 := unsafe.Pointer(obj)
	obj1 := AsObjectP(p1)
	ang := uint32(nox_xxx_mathDirection4ToAngle_509E90(a2))
	res := unsafe.Pointer(uintptr(ang))
	if byte(obj1.ObjClass)&2 != 0 && uint32(obj1.ObjFlags)&0x8000 == 0 {
		v4 := float32(float64(memmap.Float32(0x587000, uintptr(194136+8*ang)))*10.0 + float64(obj1.PosVec.X))
		v5 := float32(float64(memmap.Float32(0x587000, uintptr(194140+8*ang)))*10.0 + float64(obj1.PosVec.Y))
		res = pushAction((*nox_object_t)(p1), 25, "nox_xxx_monsterLookAt_5125A0")
		if res != nil {
			act := (*server.AIStackItem)(res)
			act.Args[0] = uintptr(math.Float32bits(v4))
			act.Args[1] = uintptr(math.Float32bits(v5))
		}
	}
	return (*float32)(res)
}

func nox_xxx_netSendPhantomPlrMb_5187E0(a1, a2 int32) int32 {
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	var v10 [11]byte
	v10[0] = 48
	*(*uint16)(unsafe.Pointer(&v10[3])) = obj2.TypeInd
	*(*uint16)(unsafe.Pointer(&v10[1])) = uint16(nox_xxx_netGetUnitCodeServ_578AC0((*nox_object_t)(p2)))
	*(*uint16)(unsafe.Pointer(&v10[5])) = uint16(int16(int32(obj2.PosVec.X)))
	*(*uint16)(unsafe.Pointer(&v10[7])) = uint16(int16(int32(obj2.PosVec.Y)))
	if byte(obj2.ObjClass)&1 != 0 && byte(obj2.ObjSubClass)&0x30 != 0 {
		v10[10] = uint8(uint16(obj2.Direction1) >> 3)
	} else {
		v10[10] = 0xFF
	}
	var a2a int2
	nox_xxx_xferIndexedDirection_509E20(int32(int16(uint16(obj2.Direction1))), &a2a)
	d := uint8(a2a.field_0) + 3*uint8(a2a.field_4) + 4
	var v7 uint8
	if d <= 3 {
		v7 = d
	} else {
		v7 = d - 1
	}
	v10[9] = 16 * v7
	return bool2Cint(bool(nox_netlist_addToMsgListSrv_40EF40(int(a1), (*uint8)(unsafe.Pointer(&v10[0])), 11)))
}

func nox_xxx_netSendSimpleObj_5188A0(a1, a2 int32) int32 {
	p2 := intPtr(a2)
	obj2 := AsObjectP(p2)
	if uint32(obj2.ObjClass)&0x20000 != 0 {
		if v2 := obj2.HealthData; v2 != nil {
			type clientHealthCache struct {
				_        [96]byte
				LastSent [32]uint16
			}
			v3 := (*clientHealthCache)(obj2.UpdateData)
			if gameFrame()-AsObjectP(p2).Frame134 > 2 {
				v4 := int16(v2.Cur)
				v5 := int16(v3.LastSent[int(a1)])
				if v4 != v5 {
					nox_xxx_netReportHealthDelta_4D8760(a1, int16(obj2.NetCode), int16(v4-v5))
					v3.LastSent[int(a1)] = obj2.HealthData.Cur
				}
			}
		}
	}
	var v10 [9]byte
	v10[0] = 47
	*(*uint16)(unsafe.Pointer(&v10[3])) = obj2.TypeInd
	*(*uint16)(unsafe.Pointer(&v10[1])) = uint16(nox_xxx_netGetUnitCodeServ_578AC0((*nox_object_t)(p2)))
	*(*uint16)(unsafe.Pointer(&v10[5])) = uint16(int16(int32(obj2.PosVec.X)))
	*(*uint16)(unsafe.Pointer(&v10[7])) = uint16(int16(int32(obj2.PosVec.Y)))
	return bool2Cint(bool(nox_netlist_addToMsgListSrv_40EF40(int(a1), (*uint8)(unsafe.Pointer(&v10[0])), 9)))
}

func sub_51B810(a1p *nox_object_t) {
	p1 := unsafe.Pointer(a1p)
	obj1 := AsObjectP(p1)
	v2 := float64(obj1.ForceVec.X) + float64(obj1.VelVec.X)
	v3 := math.Float32bits(AsObjectP(p1).NewPos.Y)
	AsObjectP(p1).PosVec.X = math.Float32frombits(math.Float32bits(AsObjectP(p1).NewPos.X))
	AsObjectP(p1).PosVec.Y = math.Float32frombits(v3)
	v4 := v2 * float64(obj1.Float28)
	obj1.VelVec.X = float32(v4)
	v7 := float32((float64(obj1.ForceVec.Y) + float64(obj1.VelVec.Y)) * float64(obj1.Float28))
	obj1.VelVec.Y = v7
	obj1.NewPos.X = float32(v4 + float64(obj1.NewPos.X))
	obj1.NewPos.Y = float32(float64(v7) + float64(obj1.NewPos.Y))
	nox_xxx_objectUnkUpdateCoords_4E7290((*nox_object_t)(p1))
}
