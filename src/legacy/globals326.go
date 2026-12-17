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

func g326MeleeHit(a1p *C.nox_object_t, a1, v4, v1 uintptr, v81 C.int, v82 *attackData, dmgType uint8, flag24 uint32, missSound int32) {
	v82.Position.X = ldF32(unsafe.Pointer(a1), 56)
	v82.Position.Y = ldF32(unsafe.Pointer(a1), 60)
	v82.Damage = float32(C.nox_xxx_calcBoltDamage_4EF1E0(v81, C.int(v1)))
	v82.DamageType = dmgType
	v82.Attacker = uint32(a1)
	v82.Flags = flag24
	v82.DirectionMask = 1
	reach := float64(ldF32(unsafe.Pointer(a1), 176)) + float64(ldF32(unsafe.Pointer(v1), 17*4))
	v82.Reach = float32(reach)
	nox_xxx_itemApplyAttackEffect_538840(C.int(v4), C.int(a1), C.int(uintptr(unsafe.Pointer(v82))))
	if C.nox_xxx_playerTraceAttack_538330(C.int(a1), C.int(uintptr(unsafe.Pointer(v82)))) == 0 {
		nox_xxx_aud_501960(missSound, a1p, 0, 0)
	}
}

//export nox_xxx_playerAttack_538960
func nox_xxx_playerAttack_538960(a1p *C.nox_object_t) C.int {
	a1 := uintptr(unsafe.Pointer(a1p))
	pA1 := unsafe.Pointer(a1)
	s := GetServer().S()

	var (
		v1        uintptr
		v4        uintptr
		v5        uint32
		v6        uint8
		v79       uintptr
		prevFrame uint8
		curFrame  uint8
		v77       C.int
		v78       C.int
		v80       int
	)

	v2 := ldU32(pA1, 8)
	if v2&4 != 0 {
		v79 = uintptr(ldU32(pA1, 748))
		v3 := uintptr(ldU32(unsafe.Pointer(v79), 276))
		v4 = uintptr(ldU32(unsafe.Pointer(v79), 104))
		v5 = ldU32(unsafe.Pointer(v3), 4)
		v6 = ldU8(unsafe.Pointer(v3), 8)
		prevFrame = ldU8(unsafe.Pointer(v79), 236)
	} else {
		if v2&2 == 0 || ldU8(pA1, 12)&0x10 == 0 {
			return 0
		}
		v79 = uintptr(ldU32(pA1, 748))
		v5 = ldU32(unsafe.Pointer(v79), 2056)
		v4 = uintptr(ldU32(unsafe.Pointer(v79), 2064))
		v6 = ldU8(unsafe.Pointer(v79), 2068)
		prevFrame = ldU8(unsafe.Pointer(v79), 481)
	}
	v80 = int(v6)

	if v4 != 0 {
		mod := s.Modif.Nox_xxx_getProjectileClassById413250(int(ldU16(unsafe.Pointer(v4), 4)))
		if mod == nil {
			return 0
		}
		v1 = uintptr(unsafe.Pointer(mod.C()))
		stU32(unsafe.Pointer(v4), 56, ldU32(pA1, 56))
		stU32(unsafe.Pointer(v4), 60, ldU32(pA1, 60))
		stU32(unsafe.Pointer(v4), 72, ldU32(pA1, 56))
		stU32(unsafe.Pointer(v4), 76, ldU32(pA1, 60))
	} else if v6 == 0 {
		r := uint8(nox_common_randomInt_415FA0(23, 24))
		v80 = int(r)
		if ldU8(pA1, 8)&4 == 0 {
			stU8(unsafe.Pointer(v79), 2068, r)
		} else {
			plInfo := unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v79), 276)))
			if ldU8(plInfo, 2251) == 0 && nox_common_randomInt_415FA0(0, 100) >= 75 {
				r = 25
				v80 = 25
			}
			if ldU8(pA1, 8)&4 != 0 {
				stU8(plInfo, 8, r)
			} else {
				stU8(unsafe.Pointer(v79), 2068, r)
			}
		}
	}

	v82, freeV82 := alloc.New(attackData{})
	defer freeV82()

	v82.Item = uint32(v4)

	v81 := nox_xxx_unitGetStrength_4F9FD0(C.int(a1))

	finish := func() C.int {
		v70 := ldU32(pA1, 8)
		v72 := curFrame
		if v70&4 != 0 {
			stU8(unsafe.Pointer(v79), 236, curFrame)
			if int32(curFrame) >= int32(v77) {
				stU8(unsafe.Pointer(v79), 236, uint8(v77-1))
			}
		} else if v70&2 != 0 && ldU8(pA1, 12)&0x10 != 0 {
			stU8(unsafe.Pointer(v79), 481, curFrame)
			if int32(curFrame) >= int32(v77) {
				stU8(unsafe.Pointer(v79), 481, uint8(v77-1))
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
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if curFrame == 3 && prevFrame == 2 { // v76 == 770
			C.nox_xxx_earthquakeSend_4D9110((*C.float)(unsafe.Pointer(&AsObjectP(pA1).PosVec.X)), 15)
			C.g326_warcry_stun((*C.float2)(unsafe.Pointer(&AsObjectP(pA1).PosVec)), pA1)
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
			curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
			v10 := float64(ldF32(pA1, 548)) * 6.0
			stF32(pA1, 544, float32(v10))
			dx, dy := g326DirVec(ldI16(pA1, 124))
			stF32(pA1, 88, float32(v10*float64(dx)+float64(ldF32(pA1, 88))))
			stF32(pA1, 92, float32(v10*float64(dy)+float64(ldF32(pA1, 92))))
			if int32(curFrame) >= int32(v77)-1 {
				curFrame = 0
			}
			return finish()
		}
		return 0
	}

	// Unarmed attack.
	if v4 == 0 {
		nox_xxx_animPlayerGetFrameRange_4F9F90(int(uint8(v80)), &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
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
		v82.Position.X = ldF32(pA1, 56)
		v82.Position.Y = ldF32(pA1, 60)
		v82.Damage = float32(C.nox_xxx_calcBoltDamage_4EF1E0(v81, C.int(uintptr(unsafe.Pointer(v87)))))
		v82.DamageType = 10
		v82.Attacker = uint32(a1)
		v82.Flags = 0
		v82.Reach = float32(float64(ldF32(pA1, 176)) + 20.0)
		v82.DirectionMask = 1
		v82.Item = 0
		if C.nox_xxx_playerTraceAttack_538330(C.int(a1), C.int(uintptr(unsafe.Pointer(v82)))) == 0 {
			nox_xxx_aud_501960(879, a1p, 0, 0)
		}
		return finish()
	}

	// Staff / wand (0x47F8000).
	if v5&0x47F8000 != 0 {
		v86 := uintptr(ldU32(unsafe.Pointer(v4), 736))
		if v5&0x8000 != 0 {
			v80 = 29
		} else {
			v80 = 31
			if ldU8(unsafe.Pointer(v86), 96)&2 != 0 {
				v80 = 29
			}
		}
		nox_xxx_animPlayerGetFrameRange_4F9F90(v80, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			if v80 == 29 {
				stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
			} else {
				stU32(unsafe.Pointer(v79), 0, s.Frame())
			}
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if int32(curFrame) >= int32(v77) {
			if v5&0x47F0000 != 0 {
				stU32(unsafe.Pointer(v86), 96, ldU32(unsafe.Pointer(v86), 96)&^uint32(2))
			}
			return finish()
		}
		if v80 != 29 || int32(curFrame) != int32(v77)/2 || curFrame <= prevFrame {
			if ldU8(pA1, 8)&2 != 0 {
				if v80 != 29 && curFrame == 1 && prevFrame == 0 { // v76 == 256
					v24 := uintptr(ldU32(unsafe.Pointer(v4), 736))
					C.nox_xxx_useByNetCode_53F8E0(C.int(a1), C.int(v4))
					if ldU8(unsafe.Pointer(v24), 108) == 0 && ldU8(unsafe.Pointer(v24), 109) != 0 {
						C.nox_xxx_equipWeaponNPC_53A030(C.int(a1), C.int(v4))
					}
				}
			}
			return finish()
		}
		g326MeleeHit(a1p, a1, v4, v1, v81, v82, 0, 0, 879)
		return finish()
	}

	// Staff thrust / blast (0x7800000).
	if v5&0x7800000 != 0 {
		v25 := 31
		if v5&0x3800000 != 0 {
			v25 = 32
		}
		nox_xxx_animPlayerGetFrameRange_4F9F90(v25, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if v25 == 32 && int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, a1, v4, v1, v81, v82, 0, 0, 879)
		}
		return finish()
	}

	// Round chakram (0x40).
	if v5&0x40 != 0 {
		nox_xxx_animPlayerGetFrameRange_4F9F90(44, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if int32(curFrame) != int32(v77)/2 || curFrame <= prevFrame {
			return finish()
		}
		v29 := float64(ldF32(pA1, 176)) + 4.0
		dx, dy := g326DirVec(ldI16(pA1, 124))
		ax := ldF32(pA1, 56)
		ay := ldF32(pA1, 60)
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
		v34 := uintptr(unsafe.Pointer(asObjectC(obj)))
		v35 := uintptr(ldU32(unsafe.Pointer(v34), 187*4))
		C.sub_4ED0C0(a1p, (*C.nox_object_t)(unsafe.Pointer(v4)))
		GetServer().CreateObjectAt(obj, asObjectS(a1p), types.Pointf{X: tx, Y: ty})
		C.nox_xxx_inventoryPutImpl_4F3070((*C.nox_object_t)(unsafe.Pointer(v34)), (*C.nox_object_t)(unsafe.Pointer(v4)), 1)
		C.nox_xxx_modifSetItemAttrs_4E4990((*C.nox_object_t)(unsafe.Pointer(v34)), (*C.int)(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v4), 692)))))
		dx2, dy2 := g326DirVec(ldI16(pA1, 124))
		spd := ldF32(unsafe.Pointer(v34), 544)
		stF32(unsafe.Pointer(v34), 80, dx2*spd)
		stF32(unsafe.Pointer(v34), 84, dy2*spd)
		dir := ldU16(pA1, 124)
		stU16(unsafe.Pointer(v34), 124, dir)
		stU16(unsafe.Pointer(v34), 126, dir)
		stU8(unsafe.Pointer(v35), 4, 4)
		stU32(unsafe.Pointer(v35), 16, ldU32(pA1, 56))
		stU32(unsafe.Pointer(v35), 20, ldU32(pA1, 60))
		stU8(unsafe.Pointer(v35), 24, 2)
		nox_xxx_aud_501960(891, a1p, 0, 0)
		return finish()
	}

	// Fan chakram (0x80).
	if v5&0x80 != 0 {
		nox_xxx_animPlayerGetFrameRange_4F9F90(44, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if int32(curFrame) != int32(v77)/2 || curFrame <= prevFrame {
			return finish()
		}
		v37 := float64(ldF32(pA1, 176)) + 4.0
		dx, dy := g326DirVec(ldI16(pA1, 124))
		ax := ldF32(pA1, 56)
		ay := ldF32(pA1, 60)
		v40 := unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v4), 736)))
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
		v43 := uintptr(unsafe.Pointer(asObjectC(obj)))
		stU32(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v43), 175*4))), 4, uint32(a1))
		GetServer().CreateObjectAt(obj, asObjectS(a1p), types.Pointf{X: tx, Y: ty})
		C.nox_xxx_modifSetItemAttrs_4E4990((*C.nox_object_t)(unsafe.Pointer(v43)), (*C.int)(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v4), 692)))))
		dx2, dy2 := g326DirVec(ldI16(pA1, 124))
		spd := ldF32(unsafe.Pointer(v43), 544)
		stF32(unsafe.Pointer(v43), 80, dx2*spd)
		stF32(unsafe.Pointer(v43), 84, dy2*spd)
		dir := ldU16(pA1, 124)
		stU16(unsafe.Pointer(v43), 124, dir)
		stU16(unsafe.Pointer(v43), 126, dir)
		nox_xxx_aud_501960(891, a1p, 0, 0)
		if ldU8(v40, 2) == 0 {
			v45 := ldU8(v40, 1) - 1
			stU8(v40, 1, v45)
			if v45 != 0 {
				if ldU8(pA1, 8)&4 != 0 {
					plInd := ldU8(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v79), 276))), 2064)
					C.nox_xxx_netReportCharges_4D82B0(C.int(plInd), (*C.nox_object_t)(unsafe.Pointer(v4)), C.char(v45), C.char(ldU8(v40, 0)))
				}
			} else {
				C.sub_4ED0C0(a1p, (*C.nox_object_t)(unsafe.Pointer(v4)))
				GetServer().DelayedDelete(asObjectS((*C.nox_object_t)(unsafe.Pointer(v4))))
				C.sub_539FB0((*C.uint32_t)(pA1))
			}
		}
		return finish()
	}

	// Remaining melee & ranged weapons.
	switch {
	case v5&0x200 != 0: // Longsword
		nox_xxx_animPlayerGetFrameRange_4F9F90(28, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, a1, v4, v1, v81, v82, 0, 0, 880)
		}
	case v5&0x100 != 0: // Sword
		nox_xxx_animPlayerGetFrameRange_4F9F90(27, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, a1, v4, v1, v81, v82, 0, 0, 881)
		}
	case v5&0x400 != 0: // Greatsword
		nox_xxx_animPlayerGetFrameRange_4F9F90(37, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, a1, v4, v1, v81, v82, 0, 0, 881)
		}
	case v5&0x4000 != 0: // Warhammer
		nox_xxx_animPlayerGetFrameRange_4F9F90(39, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			dx, dy := g326DirVec(ldI16(pA1, 124))
			v82.Position.X = float32(float64(dx)*35.0 + float64(ldF32(pA1, 56)))
			v82.Position.Y = float32(float64(dy)*35.0 + float64(ldF32(pA1, 60)))
			v82.Damage = float32(C.nox_xxx_calcBoltDamage_4EF1E0(v81, C.int(v1)))
			v82.DamageType = 2
			v82.Attacker = uint32(a1)
			v82.Reach = ldF32(unsafe.Pointer(v1), 17*4)
			v82.Flags = 1
			v82.DirectionMask = 1
			nox_xxx_itemApplyAttackEffect_538840(C.int(v4), C.int(a1), C.int(uintptr(unsafe.Pointer(v82))))
			C.nox_xxx_playerTraceAttack_538330(C.int(a1), C.int(uintptr(unsafe.Pointer(v82))))
			v56 := C.int(float32(float64(v81) * 0.1))
			C.nox_xxx_earthquakeSend_4D9110((*C.float)(unsafe.Pointer(&AsObjectP(pA1).PosVec.X)), v56)
			nox_xxx_aud_501960(882, a1p, 0, 0)
		}
	case v5&0x800 != 0: // Mace
		nox_xxx_animPlayerGetFrameRange_4F9F90(26, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, a1, v4, v1, v81, v82, 2, 1, 884)
		}
	case v5&0x3000 != 0: // Axe
		nox_xxx_animPlayerGetFrameRange_4F9F90(35, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1)))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		if int32(curFrame) == int32(v77)/2 && curFrame > prevFrame {
			g326MeleeHit(a1p, a1, v4, v1, v81, v82, 0, 1, 883)
		}
	case v5&4 != 0: // Bow
		nox_xxx_animPlayerGetFrameRange_4F9F90(33, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			v64 := nox_xxx_itemCheckReadinessEffect_4E0960(C.int(v4))
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1))-uint32(v64))
		}
		v65 := int8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		v66 := uint8(int32(nox_xxx_itemCheckReadinessEffect_4E0960(C.int(v4))) + int32(v65))
		curFrame = v66
		if int32(v66) >= int32(v77)-1 && v66 > prevFrame {
			C.nox_xxx_shootBowCrossbow1_539BD0(C.int(a1), C.int(v4))
			curFrame = uint8(v77)
		}
	case v5&8 != 0: // Crossbow
		nox_xxx_animPlayerGetFrameRange_4F9F90(34, &v77, &v78)
		if ldU8(pA1, 8)&4 != 0 && ldU32(unsafe.Pointer(v79), 0) == 0 {
			v68 := nox_xxx_itemCheckReadinessEffect_4E0960(C.int(v4))
			stU32(unsafe.Pointer(v79), 0, s.Frame()+uint32(v77*(v78+1))-uint32(v68))
		}
		curFrame = uint8((s.Frame() - ldU32(pA1, 136)) / uint32(v78+1))
		v69 := int32(curFrame) < 1
		if curFrame == 1 {
			if prevFrame == 0 {
				C.nox_xxx_shootBowCrossbow1_539BD0(C.int(a1), C.int(v4))
			}
			v69 = false
		}
		if !v69 {
			curFrame += uint8(nox_xxx_itemCheckReadinessEffect_4E0960(C.int(v4)))
		}
	}

	return finish()
}
