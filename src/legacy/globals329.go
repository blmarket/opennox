package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"

extern uint32_t dword_5d4594_2487932;

static inline void g329_units_in_circle_plasma(float2* pos, float r, int src) {
	nox_xxx_unitsGetInCircle_517F90(pos, r, (void*)sub_531920, (void*)(uintptr_t)src);
}

static inline void g329_call_damage(uint32_t target, uint32_t src, uint32_t a3, int dmg, int dtype) {
	nox_object_t* obj = (nox_object_t*)(uintptr_t)target;
	obj->func_damage(obj, (nox_object_t*)(uintptr_t)src, (int)a3, dmg, dtype);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_manaBomb_530F90
func nox_xxx_manaBomb_530F90(a1 *C.uint32_t) C.int {
	p := unsafe.Pointer(a1)
	s := GetServer().S()
	if memmap.Uint32(0x5D4594, 2487920) == 0 {
		*memmap.PtrUint32(0x5D4594, 2487920) = uint32(s.Types.IndByID("ManaBombCharge"))
	}
	v4 := float32(s.Balance.FloatInd("ManaBombInitPower", int(ldU32(p, 8))-1))
	stU32(p, 18*4, uint32(int32(v4)))
	stU32(p, 19*4, 0)
	stU32(p, 21*4, 0)
	v1 := uintptr(ldU32(p, 16))
	if (v1 != 0 && ldU8(unsafe.Pointer(v1), 8)&4 == 0) || ldU32(p, 20) != 0 {
		v5 := float32(s.Balance.Float("ManaBombGlyphDuration"))
		stU32(p, 17*4, s.Frame()+uint32(int32(v5)))
	} else {
		dur := C.short(10 * uint16(s.TickRate()))
		nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(unsafe.Pointer(v1)), 5, dur, 5)
		nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 14, dur, 5)
		nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 29, dur, 5)
		u4 := unsafe.Pointer(uintptr(ldU32(p, 16)))
		stU32(p, 20*4, ldU32(u4, 120))
		stU32(u4, 120, 1203982323)
		stU32(u4, 84, 0)
		stU32(u4, 80, 0)
		stU32(u4, 92, 0)
		stU32(u4, 88, 0)
		stU32(u4, 100, 0)
		stU32(u4, 96, 0)
	}
	v2 := nox_xxx_newObjectWithTypeInd_4E3450(int(memmap.Uint32(0x5D4594, 2487920)))
	if v2 != nil {
		nox_xxx_createAt_4DAA50(v2, nil, C.float(ldF32(p, 28)), C.float(ldF32(p, 32)))
		stU32(p, 19*4, uint32(uintptr(unsafe.Pointer(v2))))
	}
	return 0
}

//export nox_xxx_manaBombBoom_5310C0
func nox_xxx_manaBombBoom_5310C0(a1 *C.int) C.int {
	p := unsafe.Pointer(a1)
	s := GetServer().S()
	v1 := 0
	v2 := uintptr(ldU32(p, 16))
	if v2 == 0 && ldU32(p, 20) == 0 {
		return 1
	}
	if ldU32(p, 17*4)-1 == s.Frame() {
		v1 = 1
	}
	if v2 != 0 && ldU8(unsafe.Pointer(v2), 8)&4 != 0 && C.nox_xxx_unitGetOldMana_4EEC80(C.int(ldU32(p, 16))) == 0 {
		v1 = 1
	}
	if ldU32(p, 19*4) != 0 {
		delCharge := false
		if ldU32(p, 20) == 0 && ldU32(p, 16) != 0 && ldU8(unsafe.Pointer(uintptr(ldU32(p, 16))), 8)&4 != 0 {
			if uint16(C.nox_xxx_unitGetOldMana_4EEC80(C.int(ldU32(p, 16)))) < 15 {
				delCharge = true
			}
		} else if ldU32(p, 17*4)-s.Frame() < 10 {
			delCharge = true
		}
		if delCharge {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 19*4)))))
			stU32(p, 19*4, 0)
		}
	}
	v6 := int32(ldU32(p, 18*4))
	if v1 != 0 {
		v15, freeV15 := alloc.New(C.float2{})
		defer freeV15()
		if ldU32(p, 20) != 0 {
			v15.field_0 = C.float(ldF32(p, 28))
			v15.field_4 = C.float(ldF32(p, 32))
		} else {
			v8 := uintptr(ldU32(p, 16))
			if v8 == 0 {
				return 1
			}
			v15.field_0 = C.float(ldF32(unsafe.Pointer(v8), 56))
			v15.field_4 = C.float(ldF32(unsafe.Pointer(v8), 60))
		}
		nox_xxx_gameSetWallsDamage_4E25A0(1)
		v11 := float32(s.Balance.Float("ManaBombInRadius"))
		v10 := float32(s.Balance.Float("ManaBombOutRadius"))
		nox_xxx_mapDamageUnitsAround_4E25B0(&v15.field_0, C.float(v10), C.float(v11), int(v6), 15, (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), nil)
		v13 := float32(s.Balance.Float("ManaBombShakeMag"))
		nox_xxx_earthquakeSend_4D9110(&v15.field_0, C.int(int32(v13)))
		C.nox_xxx_netSendPointFx_522FF0(C.char(-127), v15)
		C.nox_xxx_netSendPointFx_522FF0(C.char(-102), v15)
		nox_xxx_aud_501960(81, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 0, 0)
		stU32(p, 21*4, 1)
		return 1
	}
	v14 := float32(s.Balance.FloatInd("ManaBombDeltaPower", int(ldU32(p, 8))-1))
	stU32(p, 18*4, uint32(v6+int32(v14)))
	if ldU32(p, 20) == 0 {
		if sub_4E7BC0(C.int(ldU32(p, 16))) != 0 {
			C.nox_xxx_playerManaSub_4EEBF0(C.int(ldU32(p, 16)), C.int(ldU32(p, 8)))
		}
	}
	return 0
}

//export sub_531290
func sub_531290(a1 C.int) C.int {
	p := unsafe.Pointer(uintptr(uint32(a1)))
	if ldU32(p, 76) != 0 {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 76)))))
		stU32(p, 76, 0)
	}
	if ldU32(p, 20) == 0 {
		v1 := uintptr(ldU32(p, 16))
		if v1 != 0 && ldU8(unsafe.Pointer(v1), 8)&4 != 0 {
			nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(unsafe.Pointer(v1)), 5)
			nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 14)
			nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 29)
			stU32(unsafe.Pointer(uintptr(ldU32(p, 16))), 120, ldU32(p, 80))
		}
	}
	res := int32(ldU32(p, 84))
	if res == 0 {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-93), (*C.float2)(unsafe.Pointer(&(*server.DurSpell)(p).Pos)))
		return 0
	}
	return C.int(res)
}

//export nox_xxx_spellTurnUndeadCreate_531310
func nox_xxx_spellTurnUndeadCreate_531310(a1 *C.uint32_t) C.int {
	p := unsafe.Pointer(a1)
	s := GetServer().S()
	v8 := float32(s.Balance.FloatInd("TurnUndeadKillPoints", int(ldU32(p, 8))-1))
	stU32(p, 18*4, uint32(int32(v8)))
	if memmap.Uint32(0x5D4594, 2487924) == 0 {
		*memmap.PtrUint32(0x5D4594, 2487924) = uint32(s.Types.IndByID("UndeadKiller"))
	}
	var v1 uintptr
	if ldU32(p, 20) != 0 {
		v1 = uintptr(ldU32(p, 24))
	} else {
		v1 = uintptr(ldU32(p, 16))
	}
	v9, freeV9 := alloc.New(C.float2{})
	defer freeV9()
	v9.field_0 = C.float(ldF32(unsafe.Pointer(v1), 56))
	v9.field_4 = C.float(ldF32(unsafe.Pointer(v1), 60))
	for v2 := 0; v2 < 256; v2 += 6 {
		v4 := nox_xxx_newObjectWithTypeInd_4E3450(int(memmap.Uint32(0x5D4594, 2487924)))
		if v4 != nil {
			p4 := unsafe.Pointer(v4)
			stU32(unsafe.Pointer(uintptr(ldU32(p4, 175*4))), 0, uint32(uintptr(p)))
			nox_xxx_createAt_4DAA50(v4, (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), v9.field_0, v9.field_4)
			stU16(p4, 63*2, uint16(v2))
			v5 := uintptr(8 * int16(v2))
			stU16(p4, 62*2, uint16(v2))
			stF32(p4, 20*4, float32(float64(memmap.Float32(0x587000, 194136+v5))*4.0))
			v6 := float64(memmap.Float32(0x587000, 194140+v5)) * 4.0
			stU32(p4, 28*4, 0)
			stF32(p4, 21*4, float32(v6))
		}
	}
	C.nox_xxx_netSendPointFx_522FF0(C.char(-96), v9)
	return 0
}

//export sub_531490
func sub_531490(a1 *C.uint32_t) C.int {
	p := unsafe.Pointer(a1)
	s := GetServer().S()
	v1 := uintptr(ldU32(p, 48))
	v2 := 20 * ldU32(p, 8) * s.TickRate()
	if v1 == 0 || ldU8(unsafe.Pointer(v1), 8)&4 == 0 {
		return 1
	}
	sub_4FF310((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))))
	nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 27, C.short(v2), C.char(ldU32(p, 8)))
	stU32(p, 17*4, v2+s.Frame())
	return 0
}

//export sub_5314F0
func sub_5314F0(a1 C.int) C.int {
	p := unsafe.Pointer(uintptr(uint32(a1)))
	v1 := uintptr(ldU32(p, 48))
	if v1 == 0 {
		return 1
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v1)), 8) != 0 {
		return 1
	}
	v3 := uintptr(ldU32(p, 48))
	if v3 != 0 && ldU8(unsafe.Pointer(v3), 8)&2 != 0 && C.sub_4FEA70(C.int(v3), (*C.float2)(unsafe.Pointer(&(*server.DurSpell)(p).Pos))) != 0 {
		return 1
	}
	if ldU32(unsafe.Pointer(uintptr(ldU32(p, 48))), 16)&0x8020 != 0 {
		return 1
	}
	return 0
}

//export sub_531560
func sub_531560(a1 C.int) C.int {
	p := unsafe.Pointer(uintptr(uint32(a1)))
	res := uintptr(ldU32(p, 48))
	if res != 0 {
		return nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(unsafe.Pointer(res)), 27)
	}
	return 0
}

//export nox_xxx_plasmaSmth_531580
func nox_xxx_plasmaSmth_531580(a1 C.int) C.int {
	p := unsafe.Pointer(uintptr(uint32(a1)))
	stU32(p, 72, 0)
	stU32(p, 76, 0)
	stU32(p, 48, 0)
	C.nox_xxx_netSendPointFx_522FF0(C.char(-125), (*C.float2)(unsafe.Pointer(&(*server.DurSpell)(p).Pos)))
	v1 := uintptr(ldU32(p, 16))
	if v1 == 0 || ldU8(unsafe.Pointer(v1), 8)&4 == 0 {
		return 0
	}
	v2 := uintptr(ldU32(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v1), 748))), 104))
	if v2 != 0 && ldU32(unsafe.Pointer(v2), 12)&0x4000000 != 0 {
		if ldU8(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v2), 736))), 96)&4 != 0 {
			stU32(p, 72, uint32(v2))
			stU8(p, 88, ldU8(p, 88)|2)
		}
		return 0
	}
	return 1
}

//export nox_xxx_plasmaShot_531600
func nox_xxx_plasmaShot_531600(a1 C.int) C.int {
	p := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	if memmap.Uint32(0x5D4594, 2487936) == 0 {
		*memmap.PtrUint32(0x5D4594, 2487936) = uint32(s.Types.IndByID("Hecubah"))
		*memmap.PtrUint32(0x5D4594, 2487940) = uint32(s.Types.IndByID("HecubahWithOrb"))
	}
	v1 := uintptr(ldU32(p, 16))
	if v1 == 0 || ldU8(p, 88)&0x20 != 0 || (ldU8(unsafe.Pointer(v1), 8)&2 != 0 && C.sub_4FEA70(C.int(v1), (*C.float2)(unsafe.Pointer(&(*server.DurSpell)(p).Pos))) != 0) {
		return 1
	}

	needSearch := false
	v2 := uintptr(ldU32(p, 48))
	if v2 == 0 {
		needSearch = true
	} else if ldU32(unsafe.Pointer(v2), 16)&0x8020 != 0 {
		stU32(p, 48, 0)
		needSearch = true
	} else {
		u16 := uintptr(ldU32(p, 16))
		dir := int16(ldU16(unsafe.Pointer(u16), 124))
		if nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(u16)).PosVec)), C.int(dir), (*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(v2)).PosVec)))&2 != 0 {
			if ldU32(p, 76) == 0 {
				stU32(p, 76, 3*s.TickRate())
			}
		} else {
			stU32(p, 76, 0)
		}
		if float32(C.nox_xxx_calcDistance_4E6C00((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))))) > 400.0 ||
			C.nox_xxx_unitCanInteractWith_5370E0((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0) == 0 {
			stU32(p, 48, 0)
			needSearch = true
		}
	}

	if needSearch {
		u16 := uintptr(ldU32(p, 16))
		v3 := uintptr(ldU32(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(u16), 748))), 288))
		C.dword_5d4594_2487932 = 0
		if v3 == 0 {
			*memmap.PtrUint32(0x587000, 260404) = 1209810944
			C.g329_units_in_circle_plasma((*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(u16)).PosVec)), 400.0, C.int(u16))
		} else {
			if C.nox_xxx_unitIsEnemyTo_5330C0((*C.nox_object_t)(unsafe.Pointer(u16)), (*C.nox_object_t)(unsafe.Pointer(v3))) != 0 &&
				float32(C.nox_xxx_calcDistance_4E6C00((*C.nox_object_t)(unsafe.Pointer(u16)), (*C.nox_object_t)(unsafe.Pointer(v3)))) <= 400.0 {
				C.dword_5d4594_2487932 = C.uint32_t(v3)
			}
			if C.dword_5d4594_2487932 == 0 {
				*memmap.PtrUint32(0x587000, 260404) = 1209810944
				u16p := ldU32(p, 16)
				C.g329_units_in_circle_plasma((*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(uintptr(u16p))).PosVec)), 400.0, C.int(u16p))
			}
		}
		stU32(p, 48, uint32(C.dword_5d4594_2487932))
		stU32(p, 76, 0)
	}

	if v4 := ldU32(p, 76); v4 != 0 {
		v5 := v4 - 1
		stU32(p, 76, v5)
		if v5 == 0 {
			stU32(p, 48, 0)
		}
	}

	v6 := ldU32(p, 48)
	v7 := ldU32(p, 36)
	if v6 != 0 {
		if v6 != v7 {
			if v7 != 0 {
				C.nox_xxx_netStopRaySpell_4FEF90(p, (*C.nox_object_t)(unsafe.Pointer(uintptr(v7))))
			}
			C.nox_xxx_netStartDurationRaySpell_4FF130(a1)
		}
		v8 := uint32(ldU16(unsafe.Pointer(uintptr(ldU32(p, 48))), 4))
		var v9 float64
		if v8 == memmap.Uint32(0x5D4594, 2487936) || v8 == memmap.Uint32(0x5D4594, 2487940) {
			v9 = s.Balance.Float("PlasmaDamageHecubah")
		} else {
			v9 = s.Balance.Float("PlasmaDamage")
		}
		v10 := int32(float32(v9))
		C.g329_call_damage(C.uint32_t(ldU32(p, 48)), C.uint32_t(ldU32(p, 16)), 0, C.int(v10), 14)
		v11 := uintptr(ldU32(p, 48))
		if ldU32(unsafe.Pointer(v11), 16)&0x8020 != 0 {
			C.nox_xxx_netSendPointFx_522FF0(C.char(-125), (*C.float2)(unsafe.Pointer(&AsObjectP(unsafe.Pointer(v11)).PosVec)))
		}
		stU32(p, 36, ldU32(p, 48))
		C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 22)
		if s.Frame()%(s.TickRate()/3) == 0 {
			nox_xxx_aud_501960(98, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 0, 0)
			nox_xxx_aud_501960(98, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0, 0)
		}
		if ldU32(p, 76) == 0 {
			v21 := float32(s.Balance.Float("PlasmaSearchTime"))
			stU32(p, 68, s.Frame()+uint32(int32(v21)))
		}
		if v12 := uintptr(ldU32(p, 72)); v12 != 0 {
			v13 := uintptr(ldU32(unsafe.Pointer(v12), 736))
			v14 := ldU8(unsafe.Pointer(v13), 108)
			if v14 == 0 {
				return 1
			}
			v15 := v14 - 1
			stU8(unsafe.Pointer(v13), 108, v15)
			stU32(unsafe.Pointer(v13), 112, uint32(100*int32(v15)/int32(ldU8(unsafe.Pointer(v13), 109))))
			v16 := uintptr(ldU32(p, 16))
			if v16 != 0 && ldU8(unsafe.Pointer(v16), 8)&4 != 0 {
				v17 := uintptr(ldU32(unsafe.Pointer(v16), 748))
				C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(unsafe.Pointer(v16)), 22)
				plIdx := ldU8(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v17), 276))), 2064)
				C.nox_xxx_netReportCharges_4D82B0(C.int(plIdx), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 72)))), C.char(ldU8(unsafe.Pointer(v13), 108)), C.char(ldU8(unsafe.Pointer(v13), 109)))
			}
			if ldU8(unsafe.Pointer(v13), 108) == 0 {
				return 1
			}
		}
	} else if v7 != 0 {
		C.nox_xxx_netStopRaySpell_4FEF90(p, (*C.nox_object_t)(unsafe.Pointer(uintptr(v7))))
		stU32(p, 36, 0)
	}
	return 0
}

//export sub_531920
func sub_531920(a1, a2 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	p2 := unsafe.Pointer(uintptr(uint32(a2)))
	v2 := ldU32(p1, 8)
	if v2&0x20006 == 0 {
		return
	}
	if ldU32(p1, 16)&0x8020 != 0 || a1 == a2 {
		return
	}
	if v2&2 != 0 && ldU32(p1, 12)&0x8000 != 0 {
		return
	}
	if C.nox_xxx_unitIsEnemyTo_5330C0((*C.nox_object_t)(p2), (*C.nox_object_t)(p1)) == 0 {
		return
	}
	dir := int16(ldU16(p2, 124))
	_ = nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)), C.int(dir), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
	if C.nox_xxx_unitCanInteractWith_5370E0((*C.nox_object_t)(p2), (*C.nox_object_t)(p1), 0) != 0 {
		v4 := float64(ldF32(p1, 56)) - float64(ldF32(p2, 56))
		v5 := float64(ldF32(p1, 60)) - float64(ldF32(p2, 60))
		v6 := v5*v5 + v4*v4
		if v6 < float64(memmap.Float32(0x587000, 260404)) {
			*memmap.PtrFloat32(0x587000, 260404) = float32(v6)
			C.dword_5d4594_2487932 = C.uint32_t(a1)
		}
	}
}

//export nox_xxx_spellCreateMoonglow_531A00
func nox_xxx_spellCreateMoonglow_531A00(a1 *C.uint32_t) C.int {
	p := unsafe.Pointer(a1)
	s := GetServer().S()
	v1 := int16(int32(float32(s.Balance.Float("MoonglowEnchantmentDuration"))))
	v2 := uintptr(ldU32(p, 48))
	if v2 == 0 || ldU32(unsafe.Pointer(v2), 16)&0x8020 != 0 {
		return 1
	}
	if ldU8(unsafe.Pointer(v2), 8)&4 != 4 {
		nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(unsafe.Pointer(v2)), 15, C.short(v1), C.char(ldU32(p, 8)))
		return 1
	}
	cstr, freeCstr := alloc.CString("Moonglow")
	defer freeCstr()
	v3 := nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cstr)))
	stU32(p, 18*4, uint32(uintptr(unsafe.Pointer(v3))))
	if v3 == nil {
		return 1
	}
	v4 := uintptr(ldU32(p, 48))
	v5 := uintptr(ldU32(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v4), 748))), 276))
	var v8, v9 float32
	if ldU8(unsafe.Pointer(v5), 3680)&0x10 != 0 {
		v8 = float32(int32(ldU32(unsafe.Pointer(v5), 2284)))
		v9 = float32(int32(ldU32(unsafe.Pointer(v5), 2288)))
	} else {
		v8 = 2944.0
		v9 = 2944.0
	}
	nox_xxx_createAt_4DAA50(v3, (*nox_object_t)(unsafe.Pointer(v4)), C.float(v8), C.float(v9))
	nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 1, C.short(v1), C.char(ldU32(p, 8)))
	return 0
}

//export sub_531AF0
func sub_531AF0(a1 C.int) C.int {
	p := unsafe.Pointer(uintptr(uint32(a1)))
	res := uintptr(ldU32(p, 48))
	if res == 0 {
		return 0
	}
	if ldU8(unsafe.Pointer(res), 8)&4 == 4 {
		if ldU32(p, 72) != 0 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 72)))))
		}
		stU32(p, 72, 0)
		return nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 1)
	}
	return nox_xxx_spellBuffOff_4FF5B0((*nox_object_t)(unsafe.Pointer(res)), 15)
}
