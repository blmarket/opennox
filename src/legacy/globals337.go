package legacy

/*
#include "GAME3_2.h"
#include "GAME4.h"
#include "GAME4_3.h"

static inline uint32_t g337_get_2650652(void) {
	extern uint32_t dword_5d4594_2650652;
	return dword_5d4594_2650652;
}

static inline void* g337_fn_540B60(void) { return (void*)nox_xxx_unitIsMagicMissile_540B60; }
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type staffUseData337 struct {
	Field0       uint32   // 0
	Name         [80]byte // 4
	TypeID       uint32   // 84
	SoundID      uint32   // 88
	SpellID      uint32   // 92
	Flags        uint32   // 96
	Cooldown     uint32   // 100
	LastUseFrame uint32   // 104
}

type pixieUpdateData337 struct {
	Owner        uint32 // 0
	Target       uint32 // 4
	_            uint32 // 8
	SpellID      uint32 // 12
	_            uint32 // 16
	ExpireFrame  uint32 // 20
	CreatedFrame uint32 // 24
}

var (
	_ = [1]struct{}{}[unsafe.Offsetof(staffUseData337{}.TypeID)-84]
	_ = [1]struct{}{}[unsafe.Offsetof(staffUseData337{}.SoundID)-88]
	_ = [1]struct{}{}[unsafe.Offsetof(staffUseData337{}.SpellID)-92]
	_ = [1]struct{}{}[unsafe.Offsetof(staffUseData337{}.Flags)-96]
	_ = [1]struct{}{}[unsafe.Offsetof(staffUseData337{}.Cooldown)-100]
	_ = [1]struct{}{}[unsafe.Offsetof(staffUseData337{}.LastUseFrame)-104]
	_ = [1]struct{}{}[unsafe.Offsetof(pixieUpdateData337{}.Target)-4]
	_ = [1]struct{}{}[unsafe.Offsetof(pixieUpdateData337{}.SpellID)-12]
	_ = [1]struct{}{}[unsafe.Offsetof(pixieUpdateData337{}.ExpireFrame)-20]
	_ = [1]struct{}{}[unsafe.Offsetof(pixieUpdateData337{}.CreatedFrame)-24]
)

//export nox_xxx_useLesserFireballStaff_53F290
func nox_xxx_useLesserFireballStaff_53F290(a1 C.int, a2 *C.uint32_t) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(a2)
	s := GetServer().S()
	v2 := AsObjectP(p2).UseData.Ptr
	if v2 == nil {
		return 1
	}
	sd := (*staffUseData337)(v2)
	if sd.TypeID == 0 {
		sd.TypeID = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(&sd.Name[0]))))
	}
	if (*mapWeaponUse)(v2).Limit != 0 && (*mapWeaponUse)(v2).Current == 0 {
		nox_xxx_aud_501960(222, (*C.nox_object_t)(p1), 0, 0)
		return 0
	}
	cd := sd.Cooldown - uint32(nox_xxx_itemCheckReadinessEffect_4E0960(C.int(uintptr(p2))))
	if s.Frame()-sd.LastUseFrame < cd {
		return 0
	}
	v4 := float64(AsObjectP(p1).Shape.Circle.R) + 4.0
	dir := int32(int16(uint16(AsObjectP(p1).Direction1)))
	off := uintptr(194136 + 8*dir)
	v13, freeV13 := alloc.New(C.float4{})
	defer freeV13()
	v13.field_0 = C.float(AsObjectP(p1).PosVec.X)
	v13.field_4 = C.float(AsObjectP(p1).PosVec.Y)
	v13.field_8 = C.float(float32(v4*float64(memmap.Float32(0x587000, off))+float64(AsObjectP(p1).PosVec.X)) + AsObjectP(p1).VelVec.X)
	v13.field_C = C.float(float32(v4*float64(memmap.Float32(0x587000, off+4))+float64(AsObjectP(p1).PosVec.Y)) + AsObjectP(p1).VelVec.Y)
	if C.nox_xxx_mapTraceRay_535250(v13, nil, nil, 5) == 0 {
		v13.field_8 = v13.field_0
		v13.field_C = v13.field_4
	}
	projID := C.int(sd.TypeID)
	nox_xxx_wandShot_53F480(a1, projID, (*C.int)(unsafe.Pointer(&v13.field_8)), (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(dir)))))
	if sd.Flags&1 != 0 {
		v9 := int32(int16(uint16(AsObjectP(p1).Direction1))) + 8
		if v9 >= 256 {
			v9 += -256 * int32(uint32(v9)>>8)
		}
		nox_xxx_wandShot_53F480(a1, projID, (*C.int)(unsafe.Pointer(&v13.field_8)), (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(v9))))) //pointeraudit:ignore The C argument carries a projectile direction modulo 256.
		v10 := int32(int16(uint16(AsObjectP(p1).Direction1))) - 8
		if v10 < 0 {
			v10 += 256 * int32(uint32(255-v10)>>8)
		}
		nox_xxx_wandShot_53F480(a1, projID, (*C.int)(unsafe.Pointer(&v13.field_8)), (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(v10))))) //pointeraudit:ignore The C argument carries a projectile direction modulo 256.
	}
	nox_xxx_aud_501960(int32(sd.SoundID), (*C.nox_object_t)(p1), 0, 0)
	if v11 := int32((*mapWeaponUse)(v2).Limit); v11 != 0 {
		v12 := (*mapWeaponUse)(v2).Current - 1
		(*mapWeaponUse)(v2).Current = v12
		(*mapWeaponUse)(v2).Value = int32(uint32(100 * int32(v12) / v11))
		if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
			plIdx := asPlayerUpdate(AsObjectP(p1).UpdateData).Player.PlayerInd
			C.nox_xxx_netReportCharges_4D82B0(C.int(plIdx), (*C.nox_object_t)(p2), C.char(v12), C.char(v11))
		}
	}
	sd.LastUseFrame = s.Frame()
	return 1
}

//export nox_xxx_wandShot_53F480
func nox_xxx_wandShot_53F480(a1, a2 C.int, a3 *C.int, a4 *C.uint32_t) *C.uint32_t {
	v5 := nox_xxx_newObjectWithTypeInd_4E3450(int(a2))
	if v5 == nil {
		return nil
	}
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	pt := (*C.float2)(unsafe.Pointer(a3))
	p5 := unsafe.Pointer(v5)
	nox_xxx_createAt_4DAA50(v5, (*nox_object_t)(p1), pt.field_0, pt.field_4)
	dir := uint32(uintptr(unsafe.Pointer(a4)))
	AsObjectP(p5).Direction1 = server.Dir16(uint16(dir))
	AsObjectP(p5).Direction2 = server.Dir16(uint16(dir))
	off := uintptr(194136 + 8*dir)
	spd := AsObjectP(p5).SpeedCur
	vx := memmap.Float32(0x587000, off)*spd + AsObjectP(p1).VelVec.X
	vy := memmap.Float32(0x587000, off+4)*spd + AsObjectP(p1).VelVec.Y
	AsObjectP(p5).VelVec.X = vx
	AsObjectP(p5).VelVec.Y = vy
	return a4
}

//export nox_xxx_useWandCastSpell_53F4F0
func nox_xxx_useWandCastSpell_53F4F0(a1 C.int, a2 *C.uint32_t) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(a2)
	s := GetServer().S()
	v2 := AsObjectP(p2).UseData.Ptr
	sd := (*staffUseData337)(v2)
	if memmap.Uint32(0x5D4594, 2488732) == 0 {
		*memmap.PtrUint32(0x5D4594, 2488732) = uint32(s.Types.IndByID("ForceWand"))
	}
	if (*mapWeaponUse)(v2).Limit != 0 && (*mapWeaponUse)(v2).Current == 0 {
		nox_xxx_aud_501960(222, (*C.nox_object_t)(p1), 0, 0)
		return 0
	}
	cd := sd.Cooldown - 2*uint32(nox_xxx_itemCheckReadinessEffect_4E0960(C.int(uintptr(p2))))
	if s.Frame()-sd.LastUseFrame < cd {
		return 0
	}
	v11, freeV11 := alloc.New(server.SpellAcceptArg{})
	defer freeV11()
	v11p := unsafe.Pointer(v11)
	if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
		v4 := asPlayerUpdate(AsObjectP(p1).UpdateData)
		pl := v4.Player
		v11.Pos.X = float32(int32(uint32(pl.CursorVec.X)))
		v11.Pos.Y = float32(int32(uint32(pl.CursorVec.Y)))
		if v5 := v4.CursorObj; v5 != nil {
			v11.Obj = v5
		} else {
			v11.Obj = AsObjectP(p1)
		}
	} else {
		v11.Pos.X = AsObjectP(p1).PosVec.X
		v11.Pos.Y = AsObjectP(p1).PosVec.Y
		v11.Obj = AsObjectP(p1)
	}
	v7 := int(sd.SpellID)
	sd.Flags |= 4
	if nox_xxx_spellAccept_4FD400(v7, (*nox_object_t)(p1), (*nox_object_t)(p1), (*nox_object_t)(p1), v11p, 4) != 0 {
		sd.LastUseFrame = s.Frame()
		if !(uint32(AsObjectP(p2).ObjClass)&0x1000 != 0 && uint32(AsObjectP(p2).ObjSubClass)&0x4040000 != 0) {
			if v9 := (*mapWeaponUse)(v2).Limit; v9 != 0 {
				v10 := (*mapWeaponUse)(v2).Current - 1
				(*mapWeaponUse)(v2).Current = v10
				(*mapWeaponUse)(v2).Value = int32(uint32(100 * int32(v10) / int32(v9)))
				if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
					plIdx := asPlayerUpdate(AsObjectP(p1).UpdateData).Player.PlayerInd
					C.nox_xxx_netReportCharges_4D82B0(C.int(plIdx), (*C.nox_object_t)(p2), C.char(v10), C.char(v9))
				}
			}
		}
	}
	return 1
}

//export nox_xxx_useFireWand_53F670
func nox_xxx_useFireWand_53F670(a1, a2 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	s := GetServer().S()
	off := uintptr(194136 + 8*int32(int16(uint16(AsObjectP(p1).Direction1))))
	rad := AsObjectP(p1).Shape.Circle.R
	v11 := float32(float64(memmap.Float32(0x587000, off)) * float64(rad) * 1.5)
	v10 := float32(float64(memmap.Float32(0x587000, off+4)) * float64(rad) * 1.5)
	v12 := float32(nox_common_randomFloat_416030(12.0, 25.0))
	v9 := float32(nox_common_randomFloat_416030(-2.0, 2.0)) + v12*memmap.Float32(0x587000, off)
	v13 := float32(nox_common_randomFloat_416030(-2.0, 2.0)) + v12*memmap.Float32(0x587000, off+4)
	nox_xxx_createSpark_54FD80(C.float(v11+AsObjectP(p1).PosVec.X), C.float(v10+AsObjectP(p1).PosVec.Y), 1, 20, C.float(v9), C.float(v13), 0.0, 0)
	if s.Frame()-AsObjectP(p2).Field34 > s.TickRate() {
		nox_xxx_aud_501960(9, (*C.nox_object_t)(p1), 0, 0)
		AsObjectP(p2).Field34 = s.Frame()
	}
	return 0
}

//export nox_xxx_respawnPlayerImpl_53FBC0
func nox_xxx_respawnPlayerImpl_53FBC0(a1 *C.float, a2 C.int) *C.uint32_t {
	if memmap.Uint32(0x5D4594, 2488736) == 0 {
		nox_xxx_createCorpse_53FCA0()
	}
	pos := (*C.float2)(unsafe.Pointer(a1))
	s := GetServer().S()
	v2 := int(nox_xxx_math_509EA0(a2))
	var res uintptr
	for v3 := 0; v3 < 11; v3++ {
		tid := int(memmap.Int32(0x5D4594, uintptr(2488740+44*v2+4*v3)))
		v6 := nox_xxx_newObjectWithTypeInd_4E3450(tid)
		if v6 == nil {
			res = 0
			break
		}
		p6 := unsafe.Pointer(v6)
		if C.g337_get_2650652() != 0 && noxflags.HasGame(noxflags.GameFlag(0x2000)) {
			AsObjectP(p6).ObjFlags = object.Flags(uint32(AsObjectP(p6).ObjFlags) | 0x40)
		}
		off := uintptr(280376 + 88*v2 + 8*v3)
		v9 := memmap.Float32(0x587000, off) + float32(pos.field_0)
		v10 := memmap.Float32(0x587000, off+4) + float32(pos.field_4)
		nox_xxx_createAt_4DAA50(v6, nil, C.float(v9), C.float(v10))
		v8 := nox_common_randomInt_415FA0(10, 20)
		res = uintptr(uint32(nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(p6), C.int(int(s.TickRate())*v8))))
	}
	return (*C.uint32_t)(unsafe.Pointer(res))
}

//export nox_xxx_castPixies_540440
func nox_xxx_castPixies_540440(a1, a2, a3, a4, a5, a6 C.int) C.int {
	p4 := unsafe.Pointer(uintptr(uint32(a4)))
	s := GetServer().S()
	v18 := AsObjectP(p4).Shape.Circle.R + 4.0
	v7 := int(memmap.Uint32(0x5D4594, 2489140))
	if v7 == 0 {
		v7 = s.Types.IndByID("Pixie")
		*memmap.PtrUint32(0x5D4594, 2489140) = uint32(v7)
	}
	v8 := nox_xxx_unitIsUnitTT_4E7C80((*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3)))), v7)
	maxCnt := int(int64(float32(s.Balance.FloatInd("PixieCount", int(a6)-1))))
	if v8 < maxCnt {
		v9 := maxCnt - v8
		v17, freeV17 := alloc.New(C.float4{})
		defer freeV17()
		cs, freeCs := alloc.CString("Pixie")
		defer freeCs()
		for i := 0; i < v9; i++ {
			v10 := nox_common_randomInt_415FA0(0, 255)
			off := uintptr(194136 + 8*v10)
			v17.field_0 = C.float(AsObjectP(p4).PosVec.X)
			v17.field_4 = C.float(AsObjectP(p4).PosVec.Y)
			v17.field_8 = C.float(v18*memmap.Float32(0x587000, off) + AsObjectP(p4).PosVec.X)
			v17.field_C = C.float(v18*memmap.Float32(0x587000, off+4) + AsObjectP(p4).PosVec.Y)
			if C.nox_xxx_mapTraceRay_535250(v17, nil, nil, 5) != 0 {
				if v13 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs))); v13 != nil {
					p13 := unsafe.Pointer(v13)
					v14 := (*pixieUpdateData337)(AsObjectP(p13).UpdateData)
					nox_xxx_createAt_4DAA50(v13, (*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3)))), v17.field_8, v17.field_C)
					AsObjectP(p13).Direction2 = server.Dir16(uint16(v10))
					AsObjectP(p13).Direction1 = server.Dir16(uint16(v10))
					AsObjectP(p13).VelVec.X = 0
					AsObjectP(p13).VelVec.Y = 0
					tgt := nox_xxx_spellFlySearchTarget_540610(nil, v13, 32, 600.0, 0, (*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3)))))
					v14.Target = uint32(uintptr(unsafe.Pointer(tgt)))
					v14.Owner = uint32(a3)
					v14.SpellID = uint32(a1)
					AsObjectP(p13).Pos39.X = math.Float32frombits(math.Float32bits(AsObjectP(p4).PosVec.X))
					AsObjectP(p13).Pos39.Y = math.Float32frombits(math.Float32bits(AsObjectP(p4).PosVec.Y))
					v14.ExpireFrame = s.Frame() + s.TickRate()*uint32(nox_common_randomInt_415FA0(30, 90))
					v14.CreatedFrame = s.Frame()
				}
			}
		}
		v15 := nox_xxx_spellGetAud44_424800(int(a1), 0)
		nox_xxx_aud_501960(int32(v15), (*C.nox_object_t)(p4), 0, 0)
	}
	return 1
}

//export nox_xxx_mobCastInversion_5408D0
func nox_xxx_mobCastInversion_5408D0(a1 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v1 := AsObjectP(p1).UpdateData
	if uint32(AsObjectP(p1).ObjFlags)&0x1000000 == 0 {
		return 0
	}
	if nox_xxx_monsterCanCast_534300((*C.nox_object_t)(p1)) == 0 {
		return 0
	}
	if s.Frame() < asMonsterUpdate(v1).Field363 {
		return 0
	}
	if sub_5408A0(a1) != 0 {
		return 0
	}
	*memmap.PtrUint32(0x5D4594, 2489156) = 0
	v7 := float32(s.Balance.Float("InversionRange") * 0.5)
	nox_xxx_getMissilesInCircle_518170((*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)), v7, C.g337_fn_540B60(), (*nox_object_t)(p1))
	if memmap.Uint32(0x5D4594, 2489156) == 0 {
		return 0
	}
	var v9 [137]int
	v8 := 0
	for v2 := 1; v2 < 137; v2++ {
		if monsterSpellFlags(v1)[v2-1]&0x8000000 != 0 && bool(nox_xxx_spellHasFlags_424A50(v2, 16)) {
			v9[v8] = v2
			v8++
		}
	}
	if v8 == 0 {
		return 0
	}
	v5 := nox_common_randomInt_415FA0(0, v8-1)
	nox_xxx_monsterCast_540A30((*nox_object_t)(p1), C.int(v9[v5]), (*nox_object_t)(p1))
	asMonsterUpdate(v1).Field363 = s.Frame() + uint32(nox_common_randomInt_415FA0(int(asMonsterUpdate(v1).Field362_0), int(asMonsterUpdate(v1).Field362_2)))
	return 1
}

//export nox_xxx_mobCast_541300
func nox_xxx_mobCast_541300(a1 C.int, a2 *C.uint32_t, a3 C.int) C.char {
	p2 := unsafe.Pointer(a2)
	p3 := unsafe.Pointer(uintptr(uint32(a3)))
	v3 := AsObjectP(p2).UpdateData
	if uint32(asMonsterUpdate(v3).StatusFlags)&0x20000 != 0 {
		nox_xxx_mobMorphToPlayer_4FAAF0(a2)
	}
	nox_xxx_mobCalcDir_533CC0(C.int(uintptr(p2)), (*C.float)(unsafe.Pointer(&(*server.SpellAcceptArg)(p3).Pos.X)))
	nox_xxx_castSpellByUser_4FDD20(int(a1), (*nox_object_t)(p2), p3)
	v4 := uint32(asMonsterUpdate(v3).StatusFlags)
	if v4&0x20000 != 0 {
		return nox_xxx_mobMorphFromPlayer_4FAAC0(a2)
	}
	return C.char(v4)
}

//export nox_xxx_mobActionCast_5413B0
func nox_xxx_mobActionCast_5413B0(a1p *C.nox_object_t, a2 C.int) C.char {
	p1 := unsafe.Pointer(a1p)
	ud := (*server.MonsterUpdateData)(AsObjectP(p1).UpdateData)
	top := int(ud.AIStackInd)
	act := &ud.AIStack[top]
	if b482 := ud.Field120_2; b482 != 0 {
		return C.char(b482)
	}
	v4 := ud.Field120_1
	if uint32(v4) == ud.MonsterDef.MissileAttackFrame216 {
		v8, freeV8 := alloc.New(server.SpellAcceptArg{})
		defer freeV8()
		v8p := unsafe.Pointer(v8)
		if a2 != 0 {
			if a2 != 1 {
				return C.char(a2 - 1)
			}
			v8.Obj = nil
			v8.Pos.X = act.ArgF32(2)
			v8.Pos.Y = act.ArgF32(3)
		} else {
			v8.Obj = act.ArgObj(2)
			nox_xxx_mobCastRandomRecoil_541490(C.int(uintptr(p1)), (*C.float)(unsafe.Pointer(v8.Obj)), (*C.float2)(unsafe.Pointer(&v8.Pos)))
		}
		b29 := C.nox_xxx_testUnitBuffs_4FF350(a1p, 29)
		if b29 == 0 {
			return nox_xxx_mobCast_541300(C.int(act.ArgU32(0)), (*C.uint32_t)(p1), C.int(uintptr(v8p)))
		}
		return C.char(b29)
	} else if v4 == 1 {
		if snd := nox_xxx_monsterGetSoundSet_424300(a1p); snd != nil {
			nox_xxx_aud_501960(int32((*monsterSoundSet)(snd).spell_init_sound), a1p, 0, 0)
			return C.char(uintptr(snd))
		}
		return 0
	}
	return C.char(v4)
}
