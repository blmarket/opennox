package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_1.h"
#include "GAME4_3.h"

static inline void g326_warcry_stun(float2* pos, void* a1) {
	nox_xxx_unitsGetInCircle_517F90(pos, 300.0f, (void*)nox_xxx_warcryStunMonsters_539B90, a1);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func g326DirVec(dir int16) (float32, float32) {
	off := uintptr(8 * int32(dir))
	return memmap.Float32(0x587000, 194136+off), memmap.Float32(0x587000, 194140+off)
}

func g326MeleeHit(a1p *C.nox_object_t, attacker, weapon *server.Object, mod *server.Modifier, v81 C.int, v82 *attackData, dmgType uint8, flag24 uint32, missSound int32) {
	a1 := uintptr(unsafe.Pointer(a1p))
	v82.Position.X = attacker.PosVec.X
	v82.Position.Y = attacker.PosVec.Y
	v82.Damage = float32(C.nox_xxx_calcBoltDamage_4EF1E0(v81, C.int(uintptr(mod.C()))))
	v82.DamageType = dmgType
	v82.Attacker = uint32(a1)
	v82.Flags = flag24
	v82.DirectionMask = 1
	reach := float64(attacker.Shape.Circle.R) + float64(mod.Range68)
	v82.Reach = float32(reach)
	nox_xxx_itemApplyAttackEffect_538840(C.int(uintptr(weapon.CObj())), C.int(a1), C.int(uintptr(unsafe.Pointer(v82))))
	if C.nox_xxx_playerTraceAttack_538330(C.int(a1), C.int(uintptr(unsafe.Pointer(v82)))) == 0 {
		nox_xxx_aud_501960(missSound, a1p, 0, 0)
	}
}

//export nox_xxx_playerAttack_538960
func nox_xxx_playerAttack_538960(a1p *C.nox_object_t) C.int {
	pA1 := unsafe.Pointer(a1p)
	a1 := uintptr(pA1)
	attacker := AsObjectP(pA1)
	s := GetServer().S()

	var (
		mod       *server.Modifier
		weapon    *server.Object
		v5        uint32
		v6        uint8
		ud        *server.PlayerUpdateData
		md        *server.MonsterUpdateData
		prevFrame uint8
		curFrame  uint8
		v77       C.int
		v78       C.int
		v80       int
	)

	v2 := uint32(attacker.ObjClass)
	if v2&4 != 0 {
		ud = (*server.PlayerUpdateData)(attacker.UpdateData)
		pl := ud.Player
		weapon = (*server.Object)(unsafe.Pointer(uintptr(ud.Field26)))
		v5 = pl.WeaponEquip
		v6 = uint8(pl.Field8)
		prevFrame = ud.Field59_0
	} else {
		if v2&2 == 0 || uint32(attacker.ObjSubClass)&0x10 == 0 {
			return 0
		}
		md = (*server.MonsterUpdateData)(attacker.UpdateData)
		v5 = md.Field514
		weapon = (*server.Object)(unsafe.Pointer(uintptr(md.Field516)))
		v6 = uint8(md.Field517)
		prevFrame = md.Field120_1
	}
	v80 = int(v6)

	if weapon != nil {
		mod = s.Modif.Nox_xxx_getProjectileClassById413250(int(weapon.TypeInd))
		if mod == nil {
			return 0
		}
		weapon.PosVec = attacker.PosVec
		weapon.PrevPos = attacker.PosVec
	} else if v6 == 0 {
		r := uint8(nox_common_randomInt_415FA0(23, 24))
		v80 = int(r)
		if uint32(attacker.ObjClass)&4 == 0 {
			md.Field517 = md.Field517&0xFFFFFF00 | uint32(r)
		} else {
			pl := ud.Player
			if pl.PlayerClass() == 0 && nox_common_randomInt_415FA0(0, 100) >= 75 {
				r = 25
				v80 = 25
			}
			if uint32(attacker.ObjClass)&4 != 0 {
				pl.Field8 = pl.Field8&0xFF00 | uint16(r)
			} else {
				md.Field517 = md.Field517&0xFFFFFF00 | uint32(r)
			}
		}
	}

	v82, freeV82 := alloc.New(attackData{})
	defer freeV82()

	v82.Item = uint32(uintptr(weapon.CObj()))

	v81 := nox_xxx_unitGetStrength_4F9FD0(C.int(a1))

	finish := func() C.int {
		v70 := uint32(attacker.ObjClass)
		v72 := curFrame
		if v70&4 != 0 {
			ud.Field59_0 = curFrame
			if int32(curFrame) >= int32(v77) {
				ud.Field59_0 = uint8(v77 - 1)
			}
		} else if v70&2 != 0 && uint32(attacker.ObjSubClass)&0x10 != 0 {
			md.Field120_1 = curFrame
			if int32(curFrame) >= int32(v77) {
				md.Field120_1 = uint8(v77 - 1)
			}
		}
		if int32(v72) < int32(v77) {
			return 1
		}
		return 0
	}

	// Warcry ability (2).
	if nox_common_playerIsAbilityActive_4FC250(a1p, 2) != 0 && nox_xxx_probablyWarcryCheck_4FC3E0(a1p, 2) != 0 {
		nox_xxx_animPlayerGetFrameRange_4F9F90(46, &v77, &v78)
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if curFrame == 3 && prevFrame == 2 { // v76 == 770
			C.nox_xxx_earthquakeSend_4D9110((*C.float)(unsafe.Pointer(&attacker.PosVec.X)), 15)
			C.g326_warcry_stun((*C.float2)(unsafe.Pointer(&attacker.PosVec)), pA1)
			nox_xxx_castCounterSpell_52BBB0(13, a1p, a1p, a1p)
		}
		if int32(curFrame) >= int32(v77) {
			sub_4FC440(a1p, 2)
		}
		return finish()
	}

	// Berserker charge ability (1).
	if nox_common_playerIsAbilityActive_4FC250(a1p, 1) != 0 {
		if nox_xxx_testUnitBuffs_4FF350(a1p, 25) == 0 && nox_xxx_testUnitBuffs_4FF350(a1p, 5) == 0 {
			nox_xxx_animPlayerGetFrameRange_4F9F90(45, &v77, &v78)
			curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
			v10 := float64(attacker.SpeedBase) * 6.0
			attacker.SpeedCur = float32(v10)
			dx, dy := g326DirVec(int16(attacker.Direction1))
			attacker.ForceVec.X = float32(v10*float64(dx) + float64(attacker.ForceVec.X))
			attacker.ForceVec.Y = float32(v10*float64(dy) + float64(attacker.ForceVec.Y))
			if int32(curFrame) >= int32(v77)-1 {
				curFrame = 0
			}
			return finish()
		}
		return 0
	}

	// Unarmed attack.
	if weapon == nil {
		nox_xxx_animPlayerGetFrameRange_4F9F90(int(uint8(v80)), &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			ud.Field0 = s.Frame() + uint32(v77*(v78+1))
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if int32(curFrame) < int32(v77) {
			return finish()
		}
		var v13 float64
		var v14 uint16
		u80 := uint8(v80)
		if u80 < 0x17 {
			v13 = 0.0
			v14 = 0
		} else if u80 <= 0x18 {
			v13 = 0.039999999
			v14 = 5
		} else if u80 == 25 {
			v13 = 0.039999999
			v14 = 10
		} else {
			v13 = 0.0
			v14 = 0
		}
		v87, freeV87 := alloc.New(server.Modifier{})
		defer freeV87()

		v87.DamageCoeffOrArmor64 = float32(v13)
		v87.DamageMin72 = v14
		v87.ReqStrength60 = 0
		v82.Position.X = attacker.PosVec.X
	v82.Position.Y = attacker.PosVec.Y
		v82.Damage = float32(C.nox_xxx_calcBoltDamage_4EF1E0(v81, C.int(uintptr(unsafe.Pointer(v87)))))
		v82.DamageType = 10
		v82.Attacker = uint32(a1)
		v82.Flags = 0
		v82.Reach = float32(float64(attacker.Shape.Circle.R) + 20.0)
		v82.DirectionMask = 1
		v82.Item = 0
		if C.nox_xxx_playerTraceAttack_538330(C.int(a1), C.int(uintptr(unsafe.Pointer(v82)))) == 0 {
			nox_xxx_aud_501960(879, a1p, 0, 0)
		}
		return finish()
	}

	// Staff / wand (0x47F8000).
	if v5&0x47F8000 != 0 {
		v86 := (*attackUseData)(weapon.UseData.Ptr)
		if v5&0x8000 != 0 {
			v80 = 29
		} else {
			v80 = 31
			if v86.Flags&2 != 0 {
				v80 = 29
			}
		}
		nox_xxx_animPlayerGetFrameRange_4F9F90(v80, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			if v80 == 29 {
				ud.Field0 = s.Frame() + uint32(v77*(v78+1))
			} else {
				ud.Field0 = s.Frame()
			}
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if int32(curFrame) >= int32(v77) {
			if v5&0x47F0000 != 0 {
				v86.Flags &^= 2
			}
			return finish()
		}
		if v80 != 29 || int32(curFrame) != int32(v77)/2 || curFrame <= prevFrame {
			if uint32(attacker.ObjClass)&2 != 0 {
				if v80 != 29 && curFrame == 1 && prevFrame == 0 { // v76 == 256
					v24 := (*attackUseData)(weapon.UseData.Ptr)
					C.nox_xxx_useByNetCode_53F8E0(C.int(a1), C.int(uintptr(weapon.CObj())))
					if v24.Field108 == 0 && v24.Field109 != 0 {
						C.nox_xxx_equipWeaponNPC_53A030(C.int(a1), C.int(uintptr(weapon.CObj())))
					}
				}
			}
			return finish()
		}
		g326MeleeHit(a1p, attacker, weapon, mod, v81, v82, 0, 0, 879)
		return finish()
	}

	// Staff thrust / blast (0x7800000).
	if v5&0x7800000 != 0 {
		v25 := 31
		if v5&0x3800000 != 0 {
			v25 = 32
		}
		nox_xxx_animPlayerGetFrameRange_4F9F90(v25, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			ud.Field0 = s.Frame() + uint32(v77*(v78+1))
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if v25 == 32 && int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, attacker, weapon, mod, v81, v82, 0, 0, 879)
		}
		return finish()
	}

	// Round chakram (0x40).
	if v5&0x40 != 0 {
		nox_xxx_animPlayerGetFrameRange_4F9F90(44, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			ud.Field0 = s.Frame() + uint32(v77*(v78+1))
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if int32(curFrame) != int32(v77)/2 || curFrame <= prevFrame {
			return finish()
		}
		v29 := float64(attacker.Shape.Circle.R) + 4.0
		dx, dy := g326DirVec(int16(attacker.Direction1))
		ax, ay := attacker.PosVec.X, attacker.PosVec.Y
		tx := float32(v29*float64(dx) + float64(ax))
		ty := float32(v29*float64(dy) + float64(ay))
		if !s.MapTraceRayAt(types.Pointf{X: ax, Y: ay}, types.Pointf{X: tx, Y: ty}, nil, nil, 5) {
			nox_xxx_aud_501960(323, a1p, 0, 0)
			return finish()
		}
		obj := s.NewObjectByTypeID("RoundChakramInMotion")
		if obj == nil {
			return 0
		}
		v35 := (*chakramUpdateData)(obj.UpdateData)
		C.sub_4ED0C0(a1p, (*C.nox_object_t)(weapon.CObj()))
		GetServer().CreateObjectAt(obj, attacker, types.Pointf{X: tx, Y: ty})
		C.nox_xxx_inventoryPutImpl_4F3070(asObjectC(obj), (*C.nox_object_t)(weapon.CObj()), 1)
		C.nox_xxx_modifSetItemAttrs_4E4990(asObjectC(obj), (*C.int)(weapon.InitData))
		dx2, dy2 := g326DirVec(int16(attacker.Direction1))
		spd := obj.SpeedCur
		obj.VelVec.X = dx2 * spd
		obj.VelVec.Y = dy2 * spd
		obj.Direction1 = attacker.Direction1
		obj.Direction2 = attacker.Direction1
		v35.Bounces = 4
		v35.HomePos = attacker.PosVec
		v35.State = 2
		nox_xxx_aud_501960(891, a1p, 0, 0)
		return finish()
	}

	// Fan chakram (0x80).
	if v5&0x80 != 0 {
		nox_xxx_animPlayerGetFrameRange_4F9F90(44, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			ud.Field0 = s.Frame() + uint32(v77*(v78+1))
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if int32(curFrame) != int32(v77)/2 || curFrame <= prevFrame {
			return finish()
		}
		v37 := float64(attacker.Shape.Circle.R) + 4.0
		dx, dy := g326DirVec(int16(attacker.Direction1))
		ax, ay := attacker.PosVec.X, attacker.PosVec.Y
		v40 := (*mapAmmoUse)(weapon.UseData.Ptr)
		tx := float32(v37*float64(dx) + float64(ax))
		ty := float32(v37*float64(dy) + float64(ay))
		if !s.MapTraceRayAt(types.Pointf{X: ax, Y: ay}, types.Pointf{X: tx, Y: ty}, nil, nil, 4) {
			nox_xxx_aud_501960(323, a1p, 0, 0)
			return finish()
		}
		obj := s.NewObjectByTypeID("FanChakramInMotion")
		if obj == nil {
			return 0
		}
		(*fanChakramCollideData)(obj.CollideData).Owner = attacker
		GetServer().CreateObjectAt(obj, attacker, types.Pointf{X: tx, Y: ty})
		C.nox_xxx_modifSetItemAttrs_4E4990(asObjectC(obj), (*C.int)(weapon.InitData))
		dx2, dy2 := g326DirVec(int16(attacker.Direction1))
		spd := obj.SpeedCur
		obj.VelVec.X = dx2 * spd
		obj.VelVec.Y = dy2 * spd
		obj.Direction1 = attacker.Direction1
		obj.Direction2 = attacker.Direction1
		nox_xxx_aud_501960(891, a1p, 0, 0)
		if v40.Field2 == 0 {
			v45 := v40.Field1 - 1
			v40.Field1 = v45
			if v45 != 0 {
				if uint32(attacker.ObjClass)&4 != 0 {
					C.nox_xxx_netReportCharges_4D82B0(C.int(ud.Player.PlayerInd), (*C.nox_object_t)(weapon.CObj()), C.char(v45), C.char(v40.Field0))
				}
			} else {
				C.sub_4ED0C0(a1p, (*C.nox_object_t)(weapon.CObj()))
				GetServer().DelayedDelete(weapon)
				C.sub_539FB0((*C.uint32_t)(pA1))
			}
		}
		return finish()
	}

	// Remaining melee & ranged weapons.
	switch {
	case v5&0x200 != 0: // Longsword
		nox_xxx_animPlayerGetFrameRange_4F9F90(28, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			ud.Field0 = s.Frame() + uint32(v77*(v78+1))
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, attacker, weapon, mod, v81, v82, 0, 0, 880)
		}
	case v5&0x100 != 0: // Sword
		nox_xxx_animPlayerGetFrameRange_4F9F90(27, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			ud.Field0 = s.Frame() + uint32(v77*(v78+1))
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, attacker, weapon, mod, v81, v82, 0, 0, 881)
		}
	case v5&0x400 != 0: // Greatsword
		nox_xxx_animPlayerGetFrameRange_4F9F90(37, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			ud.Field0 = s.Frame() + uint32(v77*(v78+1))
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, attacker, weapon, mod, v81, v82, 0, 0, 881)
		}
	case v5&0x4000 != 0: // Warhammer
		nox_xxx_animPlayerGetFrameRange_4F9F90(39, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			ud.Field0 = s.Frame() + uint32(v77*(v78+1))
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			dx, dy := g326DirVec(int16(attacker.Direction1))
			v82.Position.X = float32(float64(dx)*35.0 + float64(attacker.PosVec.X))
			v82.Position.Y = float32(float64(dy)*35.0 + float64(attacker.PosVec.Y))
			v82.Damage = float32(C.nox_xxx_calcBoltDamage_4EF1E0(v81, C.int(uintptr(mod.C()))))
			v82.DamageType = 2
			v82.Attacker = uint32(a1)
			v82.Reach = mod.Range68
			v82.Flags = 1
			v82.DirectionMask = 1
			nox_xxx_itemApplyAttackEffect_538840(C.int(uintptr(weapon.CObj())), C.int(a1), C.int(uintptr(unsafe.Pointer(v82))))
			C.nox_xxx_playerTraceAttack_538330(C.int(a1), C.int(uintptr(unsafe.Pointer(v82))))
			v56 := C.int(float32(float64(v81) * 0.1))
			C.nox_xxx_earthquakeSend_4D9110((*C.float)(unsafe.Pointer(&attacker.PosVec.X)), v56)
			nox_xxx_aud_501960(882, a1p, 0, 0)
		}
	case v5&0x800 != 0: // Mace
		nox_xxx_animPlayerGetFrameRange_4F9F90(26, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			ud.Field0 = s.Frame() + uint32(v77*(v78+1))
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, attacker, weapon, mod, v81, v82, 2, 1, 884)
		}
	case v5&0x3000 != 0: // Axe
		nox_xxx_animPlayerGetFrameRange_4F9F90(35, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			ud.Field0 = s.Frame() + uint32(v77*(v78+1))
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, attacker, weapon, mod, v81, v82, 0, 1, 883)
		}
	case v5&4 != 0: // Bow
		nox_xxx_animPlayerGetFrameRange_4F9F90(33, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			v64 := nox_xxx_itemCheckReadinessEffect_4E0960(C.int(uintptr(weapon.CObj())))
			ud.Field0 = s.Frame() + uint32(v77*(v78+1)) - uint32(v64)
		}
		v65 := int8((s.Frame() - attacker.Field34) / uint32(v78+1))
		v66 := uint8(int32(nox_xxx_itemCheckReadinessEffect_4E0960(C.int(uintptr(weapon.CObj())))) + int32(v65))
		curFrame = v66
		if int32(v66) >= int32(v77)-1 && v66 > prevFrame {
			C.nox_xxx_shootBowCrossbow1_539BD0(C.int(a1), C.int(uintptr(weapon.CObj())))
			curFrame = uint8(v77)
		}
	case v5&8 != 0: // Crossbow
		nox_xxx_animPlayerGetFrameRange_4F9F90(34, &v77, &v78)
		if uint32(attacker.ObjClass)&4 != 0 && ud.Field0 == 0 {
			v68 := nox_xxx_itemCheckReadinessEffect_4E0960(C.int(uintptr(weapon.CObj())))
			ud.Field0 = s.Frame() + uint32(v77*(v78+1)) - uint32(v68)
		}
		curFrame = uint8((s.Frame() - attacker.Field34) / uint32(v78+1))
		v69 := int32(curFrame) < 1
		if curFrame == 1 {
			if prevFrame == 0 {
				C.nox_xxx_shootBowCrossbow1_539BD0(C.int(a1), C.int(uintptr(weapon.CObj())))
			}
			v69 = false
		}
		if !v69 {
			curFrame += uint8(nox_xxx_itemCheckReadinessEffect_4E0960(C.int(uintptr(weapon.CObj()))))
		}
	}

	return finish()
}
