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
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_useLesserFireballStaff_53F290
func nox_xxx_useLesserFireballStaff_53F290(a1 C.int, a2 *C.uint32_t) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(a2)
	s := GetServer().S()
	v2 := unsafe.Pointer(uintptr(ldU32(p2, 184*4)))
	if v2 == nil {
		return 1
	}
	type staffUseData337 struct {
		Field0 uint32
		Name   [80]byte
		TypeID uint32
	}
	sd := (*staffUseData337)(v2)
	if sd.TypeID == 0 {
		sd.TypeID = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(&sd.Name[0]))))
	}
	if ldU8(v2, 109) != 0 && ldU8(v2, 108) == 0 {
		nox_xxx_aud_501960(222, (*C.nox_object_t)(p1), 0, 0)
		return 0
	}
	cd := ldU32(v2, 100) - uint32(nox_xxx_itemCheckReadinessEffect_4E0960(C.int(uintptr(p2))))
	if s.Frame()-ldU32(v2, 104) < cd {
		return 0
	}
	v4 := float64(ldF32(p1, 176)) + 4.0
	dir := int32(int16(ldU16(p1, 124)))
	off := uintptr(194136 + 8*dir)
	v13, freeV13 := alloc.New(C.float4{})
	defer freeV13()
	v13.field_0 = C.float(ldF32(p1, 56))
	v13.field_4 = C.float(ldF32(p1, 60))
	v13.field_8 = C.float(float32(v4*float64(memmap.Float32(0x587000, off))+float64(ldF32(p1, 56))) + ldF32(p1, 80))
	v13.field_C = C.float(float32(v4*float64(memmap.Float32(0x587000, off+4))+float64(ldF32(p1, 60))) + ldF32(p1, 84))
	if C.nox_xxx_mapTraceRay_535250(v13, nil, nil, 5) == 0 {
		v13.field_8 = v13.field_0
		v13.field_C = v13.field_4
	}
	projID := C.int(ldU32(v2, 84))
	nox_xxx_wandShot_53F480(a1, projID, (*C.int)(unsafe.Pointer(&v13.field_8)), (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(dir)))))
	if ldU8(v2, 96)&1 != 0 {
		v9 := int32(int16(ldU16(p1, 124))) + 8
		if v9 >= 256 {
			v9 += -256 * int32(uint32(v9)>>8)
		}
		nox_xxx_wandShot_53F480(a1, projID, (*C.int)(unsafe.Pointer(&v13.field_8)), (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(v9)))))
		v10 := int32(int16(ldU16(p1, 124))) - 8
		if v10 < 0 {
			v10 += 256 * int32(uint32(255-v10)>>8)
		}
		nox_xxx_wandShot_53F480(a1, projID, (*C.int)(unsafe.Pointer(&v13.field_8)), (*C.uint32_t)(unsafe.Pointer(uintptr(uint32(v10)))))
	}
	nox_xxx_aud_501960(int32(ldU32(v2, 88)), (*C.nox_object_t)(p1), 0, 0)
	if v11 := int32(ldU8(v2, 109)); v11 != 0 {
		v12 := ldU8(v2, 108) - 1
		stU8(v2, 108, v12)
		stU32(v2, 112, uint32(100*int32(v12)/v11))
		if ldU8(p1, 8)&4 != 0 {
			plIdx := ldU8(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(uintptr(ldU32(p1, 748))), 276))), 2064)
			C.nox_xxx_netReportCharges_4D82B0(C.int(plIdx), (*C.nox_object_t)(p2), C.char(v12), C.char(v11))
		}
	}
	stU32(v2, 104, s.Frame())
	return 1
}

//export nox_xxx_wandShot_53F480
func nox_xxx_wandShot_53F480(a1, a2 C.int, a3 *C.int, a4 *C.uint32_t) *C.uint32_t {
	v5 := nox_xxx_newObjectWithTypeInd_4E3450(int(a2))
	if v5 == nil {
		return nil
	}
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p3 := unsafe.Pointer(a3)
	p5 := unsafe.Pointer(v5)
	nox_xxx_createAt_4DAA50(v5, (*nox_object_t)(p1), C.float(ldF32(p3, 0)), C.float(ldF32(p3, 4)))
	dir := uint32(uintptr(unsafe.Pointer(a4)))
	stU16(p5, 62*2, uint16(dir))
	stU16(p5, 63*2, uint16(dir))
	off := uintptr(194136 + 8*dir)
	spd := ldF32(p5, 136*4)
	vx := memmap.Float32(0x587000, off)*spd + ldF32(p1, 80)
	vy := memmap.Float32(0x587000, off+4)*spd + ldF32(p1, 84)
	stF32(p5, 20*4, vx)
	stF32(p5, 21*4, vy)
	return a4
}

//export nox_xxx_useWandCastSpell_53F4F0
func nox_xxx_useWandCastSpell_53F4F0(a1 C.int, a2 *C.uint32_t) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(a2)
	s := GetServer().S()
	v2 := unsafe.Pointer(uintptr(ldU32(p2, 184*4)))
	if memmap.Uint32(0x5D4594, 2488732) == 0 {
		*memmap.PtrUint32(0x5D4594, 2488732) = uint32(s.Types.IndByID("ForceWand"))
	}
	if ldU8(v2, 109) != 0 && ldU8(v2, 108) == 0 {
		nox_xxx_aud_501960(222, (*C.nox_object_t)(p1), 0, 0)
		return 0
	}
	cd := ldU32(v2, 100) - 2*uint32(nox_xxx_itemCheckReadinessEffect_4E0960(C.int(uintptr(p2))))
	if s.Frame()-ldU32(v2, 104) < cd {
		return 0
	}
	v11, freeV11 := alloc.New(server.SpellAcceptArg{})
	defer freeV11()
	v11p := unsafe.Pointer(v11)
	if ldU8(p1, 8)&4 != 0 {
		v4 := unsafe.Pointer(uintptr(ldU32(p1, 748)))
		pl := unsafe.Pointer(uintptr(ldU32(v4, 276)))
		v11.Pos.X = float32(int32(ldU32(pl, 2284)))
		v11.Pos.Y = float32(int32(ldU32(pl, 2288)))
		if v5 := ldU32(v4, 288); v5 != 0 {
			v11.Obj = (*server.Object)(unsafe.Pointer(uintptr(v5)))
		} else {
			v11.Obj = (*server.Object)(unsafe.Pointer(uintptr(uint32(a1))))
		}
	} else {
		v11.Pos.X = ldF32(p1, 56)
		v11.Pos.Y = ldF32(p1, 60)
		v11.Obj = (*server.Object)(unsafe.Pointer(uintptr(uint32(a1))))
	}
	v7 := int(ldU32(v2, 92))
	stU32(v2, 96, ldU32(v2, 96)|4)
	if nox_xxx_spellAccept_4FD400(v7, (*nox_object_t)(p1), (*nox_object_t)(p1), (*nox_object_t)(p1), v11p, 4) != 0 {
		stU32(v2, 104, s.Frame())
		if !(ldU32(p2, 8)&0x1000 != 0 && ldU32(p2, 12)&0x4040000 != 0) {
			if v9 := ldU8(v2, 109); v9 != 0 {
				v10 := ldU8(v2, 108) - 1
				stU8(v2, 108, v10)
				stU32(v2, 112, uint32(100*int32(v10)/int32(v9)))
				if ldU8(p1, 8)&4 != 0 {
					plIdx := ldU8(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(uintptr(ldU32(p1, 748))), 276))), 2064)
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
	off := uintptr(194136 + 8*int32(int16(ldU16(p1, 124))))
	rad := ldF32(p1, 176)
	v11 := float32(float64(memmap.Float32(0x587000, off)) * float64(rad) * 1.5)
	v10 := float32(float64(memmap.Float32(0x587000, off+4)) * float64(rad) * 1.5)
	v12 := float32(nox_common_randomFloat_416030(12.0, 25.0))
	v9 := float32(nox_common_randomFloat_416030(-2.0, 2.0)) + v12*memmap.Float32(0x587000, off)
	v13 := float32(nox_common_randomFloat_416030(-2.0, 2.0)) + v12*memmap.Float32(0x587000, off+4)
	nox_xxx_createSpark_54FD80(C.float(v11+ldF32(p1, 56)), C.float(v10+ldF32(p1, 60)), 1, 20, C.float(v9), C.float(v13), 0.0, 0)
	if s.Frame()-ldU32(p2, 136) > s.TickRate() {
		nox_xxx_aud_501960(9, (*C.nox_object_t)(p1), 0, 0)
		stU32(p2, 136, s.Frame())
	}
	return 0
}

//export nox_xxx_respawnPlayerImpl_53FBC0
func nox_xxx_respawnPlayerImpl_53FBC0(a1 *C.float, a2 C.int) *C.uint32_t {
	if memmap.Uint32(0x5D4594, 2488736) == 0 {
		nox_xxx_createCorpse_53FCA0()
	}
	p1 := unsafe.Pointer(a1)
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
			stU32(p6, 16, ldU32(p6, 16)|0x40)
		}
		off := uintptr(280376 + 88*v2 + 8*v3)
		v9 := memmap.Float32(0x587000, off) + ldF32(p1, 0)
		v10 := memmap.Float32(0x587000, off+4) + ldF32(p1, 4)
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
	v18 := ldF32(p4, 176) + 4.0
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
			v17.field_0 = C.float(ldF32(p4, 56))
			v17.field_4 = C.float(ldF32(p4, 60))
			v17.field_8 = C.float(v18*memmap.Float32(0x587000, off) + ldF32(p4, 56))
			v17.field_C = C.float(v18*memmap.Float32(0x587000, off+4) + ldF32(p4, 60))
			if C.nox_xxx_mapTraceRay_535250(v17, nil, nil, 5) != 0 {
				if v13 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs))); v13 != nil {
					p13 := unsafe.Pointer(v13)
					v14 := unsafe.Pointer(uintptr(ldU32(p13, 187*4)))
					nox_xxx_createAt_4DAA50(v13, (*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3)))), v17.field_8, v17.field_C)
					stU16(p13, 63*2, uint16(v10))
					stU16(p13, 62*2, uint16(v10))
					stU32(p13, 20*4, 0)
					stU32(p13, 21*4, 0)
					tgt := nox_xxx_spellFlySearchTarget_540610(nil, v13, 32, 600.0, 0, (*nox_object_t)(unsafe.Pointer(uintptr(uint32(a3)))))
					stU32(v14, 4, uint32(uintptr(unsafe.Pointer(tgt))))
					stU32(v14, 0, uint32(a3))
					stU32(v14, 12, uint32(a1))
					stU32(p13, 39*4, ldU32(p4, 56))
					stU32(p13, 40*4, ldU32(p4, 60))
					stU32(v14, 20, s.Frame()+s.TickRate()*uint32(nox_common_randomInt_415FA0(30, 90)))
					stU32(v14, 24, s.Frame())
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
	v1 := unsafe.Pointer(uintptr(ldU32(p1, 748)))
	if ldU32(p1, 16)&0x1000000 == 0 {
		return 0
	}
	if nox_xxx_monsterCanCast_534300((*C.nox_object_t)(p1)) == 0 {
		return 0
	}
	if s.Frame() < ldU32(v1, 1452) {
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
		if ldU32(v1, 1492+4*(v2-1))&0x8000000 != 0 && bool(nox_xxx_spellHasFlags_424A50(v2, 16)) {
			v9[v8] = v2
			v8++
		}
	}
	if v8 == 0 {
		return 0
	}
	v5 := nox_common_randomInt_415FA0(0, v8-1)
	nox_xxx_monsterCast_540A30((*nox_object_t)(p1), C.int(v9[v5]), (*nox_object_t)(p1))
	stU32(v1, 1452, s.Frame()+uint32(nox_common_randomInt_415FA0(int(ldU16(v1, 1448)), int(ldU16(v1, 1450)))))
	return 1
}

//export nox_xxx_mobCast_541300
func nox_xxx_mobCast_541300(a1 C.int, a2 *C.uint32_t, a3 C.int) C.char {
	p2 := unsafe.Pointer(a2)
	p3 := unsafe.Pointer(uintptr(uint32(a3)))
	v3 := unsafe.Pointer(uintptr(ldU32(p2, 187*4)))
	if ldU32(v3, 1440)&0x20000 != 0 {
		nox_xxx_mobMorphToPlayer_4FAAF0(a2)
	}
	nox_xxx_mobCalcDir_533CC0(C.int(uintptr(p2)), (*C.float)(unsafe.Pointer(&(*server.SpellAcceptArg)(p3).Pos.X)))
	nox_xxx_castSpellByUser_4FDD20(int(a1), (*nox_object_t)(p2), p3)
	v4 := ldU32(v3, 1440)
	if v4&0x20000 != 0 {
		return nox_xxx_mobMorphFromPlayer_4FAAC0(a2)
	}
	return C.char(v4)
}

//export nox_xxx_mobActionCast_5413B0
func nox_xxx_mobActionCast_5413B0(a1p *C.nox_object_t, a2 C.int) C.char {
	p1 := unsafe.Pointer(a1p)
	ud := (*server.MonsterUpdateData)(AsObjectP(p1).UpdateData)
	v2 := uintptr(unsafe.Pointer(ud))
	top := int(ud.AIStackInd)
	v3 := unsafe.Pointer(&ud.AIStack[top])
	if b482 := ldU8(unsafe.Pointer(v2), 482); b482 != 0 {
		return C.char(b482)
	}
	v4 := ldU8(unsafe.Pointer(v2), 481)
	if uint32(v4) == ldU32(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v2), 484))), 216) {
		v8, freeV8 := alloc.New(server.SpellAcceptArg{})
		defer freeV8()
		v8p := unsafe.Pointer(v8)
		if a2 != 0 {
			if a2 != 1 {
				return C.char(a2 - 1)
			}
			v8.Obj = nil
			v8.Pos.X = ldF32(v3, 12)
			v8.Pos.Y = ldF32(v3, 16)
		} else {
			v8.Obj = (*server.Object)(unsafe.Pointer(uintptr(ldU32(v3, 12))))
			nox_xxx_mobCastRandomRecoil_541490(C.int(uintptr(p1)), (*C.float)(unsafe.Pointer(v8.Obj)), (*C.float2)(unsafe.Pointer(&v8.Pos)))
		}
		b29 := C.nox_xxx_testUnitBuffs_4FF350(a1p, 29)
		if b29 == 0 {
			return nox_xxx_mobCast_541300(C.int(ldU32(v3, 4)), (*C.uint32_t)(p1), C.int(uintptr(v8p)))
		}
		return C.char(b29)
	} else if v4 == 1 {
		if snd := nox_xxx_monsterGetSoundSet_424300(a1p); snd != nil {
			nox_xxx_aud_501960(int32(ldU32(snd, 56)), a1p, 0, 0)
			return C.char(uintptr(snd))
		}
		return 0
	}
	return C.char(v4)
}
