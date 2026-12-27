package legacy

/*
#include "GAME3_2.h"
#include "GAME4_2.h"
#include "GAME4_3.h"

extern uint64_t qword_581450_10176;
extern void nullsub_36();

static inline void* g334_fn_53BD10(void) { return (void*)sub_53BD10; }
static inline uintptr_t g334_nullsub36_addr(void) { return (uintptr_t)nullsub_36; }
*/
import "C"
import (
	"math"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type spellFlyUpdateData334 struct {
	Caster  uint32 // 0
	Target  uint32 // 4
	Field8  uint32 // 8
	SpellID uint32 // 12
}

type antiSpellProjUpdateData334 struct {
	Field0 uint32 // 0
	Target uint32 // 4
}

var (
	_ = [1]struct{}{}[4-unsafe.Offsetof(spellFlyUpdateData334{}.Target)]
	_ = [1]struct{}{}[8-unsafe.Offsetof(spellFlyUpdateData334{}.Field8)]
	_ = [1]struct{}{}[12-unsafe.Offsetof(spellFlyUpdateData334{}.SpellID)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(antiSpellProjUpdateData334{}.Target)]
)

//export nox_xxx_updateProjTrail_53AEC0
func nox_xxx_updateProjTrail_53AEC0(a1 C.int) *C.float {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	v2 := uintptr(8 * int32(int16(uint16(AsObjectP(p1).Direction1))))
	spd := AsObjectP(p1).SpeedCur
	v4 := float64(memmap.Float32(0x587000, 194136+v2)) * float64(spd)
	AsObjectP(p1).ForceVec.X = float32(v4*0.25 + float64(AsObjectP(p1).ForceVec.X))
	AsObjectP(p1).ForceVec.Y = float32(float64(memmap.Float32(0x587000, 194140+v2))*float64(spd)*0.25 + float64(AsObjectP(p1).ForceVec.Y))
	v14 := (AsObjectP(p1).PosVec.X - AsObjectP(p1).PrevPos.X) * 0.25
	v15 := (AsObjectP(p1).PosVec.Y - AsObjectP(p1).PrevPos.Y) * 0.25
	var res *C.float
	for v3 := 0; v3 < 4; v3++ {
		v5 := float64(v3)
		v16 := int32(float32(v5*float64(v14) + float64(AsObjectP(p1).PrevPos.X)))
		v13 := float32(v5*float64(v15) + float64(AsObjectP(p1).PrevPos.Y))
		v20 := float32(int32(v13))
		v17 := float32(v16)
		for v6 := 0; v6 < 2; v6++ {
			v11 := float32(nox_common_randomFloat_416030(-2.0, 2.0))
			v10 := float32(nox_common_randomFloat_416030(-2.0, 2.0))
			v9 := float32(nox_common_randomFloat_416030(-4.0, 4.0)) + v20
			v8 := float32(nox_common_randomFloat_416030(-4.0, 4.0)) + v17
			res = nox_xxx_createSpark_54FD80(C.float(v8), C.float(v9), 1, 6, C.float(v10), C.float(v11), 0.0, a1)
		}
	}
	return res
}

//export nox_xxx_spellFlyUpdate_53B940
func nox_xxx_spellFlyUpdate_53B940(a1 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v2 := (*spellFlyUpdateData334)(AsObjectP(p1).UpdateData)
	var v3 float64
	if v2.Target != 0 {
		v3 = s.Balance.Float("TargetedSpellLifetime")
	} else {
		v3 = s.Balance.Float("UnTargetedSpellLifetime")
	}
	if s.Frame()-AsObjectP(p1).Field32 > uint32(int32(float32(v3))) {
		nox_xxx_netSendPointFx_522FF0(C.char(-106), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
		sub_4E71F0((*nox_object_t)(p1))
		return
	}
	if u0 := uintptr(v2.Caster); u0 != 0 && uint8(AsObjectP(unsafe.Pointer(u0)).ObjFlags)&0x20 != 0 {
		v2.Caster = 0
	}
	if u2 := uintptr(v2.Field8); u2 != 0 && uint8(AsObjectP(unsafe.Pointer(u2)).ObjFlags)&0x20 != 0 {
		v2.Field8 = 0
	}
	if u1 := uintptr(v2.Target); u1 != 0 && uint32(AsObjectP(unsafe.Pointer(u1)).ObjFlags)&0x8020 != 0 {
		v2.Target = 0
	}
	if v2.Target == 0 {
		v7 := AsObjectP(p1).Field34
		if s.Frame()-v7 > uint32(int32(s.TickRate())>>2) || v7 == AsObjectP(p1).Field32 {
			v8 := nox_xxx_spellFlags_424A70(int(v2.SpellID))
			tgt := nox_xxx_spellFlySearchTarget_540610(nil, (*nox_object_t)(p1), C.int(v8), 600.0, 0, (*nox_object_t)(unsafe.Pointer(uintptr(v2.Caster))))
			v2.Target = uint32(uintptr(unsafe.Pointer(tgt)))
			AsObjectP(p1).Field34 = s.Frame()
		}
	}
	eps := math.Float64frombits(uint64(qword_581450_10176))
	spd := float64(AsObjectP(p1).SpeedCur)
	if v9 := uintptr(v2.Target); v9 != 0 {
		v18 := AsObjectP(unsafe.Pointer(v9)).PosVec.X - AsObjectP(p1).PosVec.X
		v17 := AsObjectP(unsafe.Pointer(v9)).PosVec.Y - AsObjectP(p1).PosVec.Y
		v11 := float64(float32(math.Sqrt(float64(v17)*float64(v17)+float64(v18)*float64(v18)) + eps))
		AsObjectP(p1).Float28 = math.Float32frombits(1063675494)
		AsObjectP(p1).ForceVec.X = float32(float64(v18) * spd / v11)
		AsObjectP(p1).ForceVec.Y = float32(float64(v17) * spd / v11)
	} else {
		vx := float64(AsObjectP(p1).VelVec.X)
		vy := float64(AsObjectP(p1).VelVec.Y)
		v13 := float64(float32(math.Sqrt(vx*vx+vy*vy) + eps))
		AsObjectP(p1).Float28 = math.Float32frombits(1063675494)
		AsObjectP(p1).ForceVec.X = float32(spd * vx / v13)
		AsObjectP(p1).ForceVec.Y = float32(spd * vy / v13)
	}
}

//export nox_xxx_updateAntiSpellProj_53BB00
func nox_xxx_updateAntiSpellProj_53BB00(a1 C.int) {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v1 := s.Frame()
	v3 := (*antiSpellProjUpdateData334)(AsObjectP(p1).UpdateData)
	v4 := s.TickRate()
	if s.Frame()-AsObjectP(p1).Field32 > 5*s.TickRate() {
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		return
	}
	if v5 := uintptr(v3.Target); v5 != 0 && uint8(AsObjectP(unsafe.Pointer(v5)).ObjFlags)&0x20 != 0 {
		v3.Target = 0
		v1 = s.Frame()
		v4 = s.TickRate()
	}
	if v3.Target == 0 && v1-AsObjectP(p1).Field34 > v4>>2 {
		*memmap.PtrUint32(0x5D4594, 2488668) = 0
		*memmap.PtrUint32(0x5D4594, 2488672) = 1287568416
		nox_xxx_getMissilesInCircle_518170((*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)), 600.0, C.g334_fn_53BD10(), (*nox_object_t)(p1))
		v3.Target = memmap.Uint32(0x5D4594, 2488668)
		AsObjectP(p1).Field34 = s.Frame()
	}
	spd := float64(AsObjectP(p1).SpeedCur)
	if v6 := uintptr(v3.Target); v6 != 0 {
		v7 := float64(AsObjectP(unsafe.Pointer(v6)).PosVec.X) - float64(AsObjectP(p1).PosVec.X)
		v8 := float64(AsObjectP(unsafe.Pointer(v6)).PosVec.Y) - float64(AsObjectP(p1).PosVec.Y)
		v10 := math.Sqrt(v8*v8+v7*v7) + 0.1
		AsObjectP(p1).ForceVec.X = float32(v7 * spd / v10)
		AsObjectP(p1).ForceVec.Y = float32(v8 * spd / v10)
		if v10 < 10.0 {
			nox_xxx_aud_501960(20, (*C.nox_object_t)(p1), 0, 0)
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(uintptr(v3.Target))))
		}
	} else {
		vx := float64(AsObjectP(p1).VelVec.X)
		vy := float64(AsObjectP(p1).VelVec.Y)
		v11 := math.Sqrt(vx*vx+vy*vy) + 0.1
		AsObjectP(p1).ForceVec.X = float32(spd * vx / v11)
		AsObjectP(p1).ForceVec.Y = float32(spd * vy / v11)
	}
	v17 := AsObjectP(p1).PosVec.X
	v18 := AsObjectP(p1).PosVec.Y
	v16 := float32(nox_common_randomFloat_416030(-2.0, 2.0))
	v15 := float32(nox_common_randomFloat_416030(-2.0, 2.0))
	v14 := nox_common_randomInt_415FA0(15, 30)
	v13 := float32(nox_common_randomFloat_416030(-4.0, 4.0)) + v18
	v12 := float32(nox_common_randomFloat_416030(-4.0, 4.0)) + v17
	nox_xxx_createSpark_54FD80(C.float(v12), C.float(v13), 3, C.int(v14), C.float(v15), C.float(v16), 0.0, a1)
}

//export sub_53C240
func sub_53C240(a1 *C.float, arg4 C.int) {
	p1 := unsafe.Pointer(a1)
	p3 := unsafe.Pointer(uintptr(uint32(arg4)))
	if uint8(AsObjectP(p1).ObjFlags)&0x20 != 0 || uint32(AsObjectP(p1).ObjClass)&0x400000 != 0 {
		return
	}
	v15 := AsObjectP(p1).PosVec.X - AsObjectP(p3).PosVec.X
	v13 := AsObjectP(p1).PosVec.Y - AsObjectP(p3).PosVec.Y
	v5 := math.Sqrt(float64(v13)*float64(v13)+float64(v15)*float64(v15)) + 0.1
	v11 := float32(v5)
	if v5 >= 400.0 {
		return
	}
	a2, freeA2 := alloc.New(C.int2{})
	defer freeA2()
	nox_xxx_xferIndexedDirection_509E20(C.int(int16(uint16(AsObjectP(p3).Direction1))), a2)
	v10 := v15
	if v10 < 0 {
		v10 = -v10
	}
	v16 := v13
	if v16 < 0 {
		v16 = -v16
	}
	ratio := float64(v16) / float64(v10)
	switch int(a2.field_4) + int(a2.field_0) + 2*int(a2.field_4) + 4 {
	case 0:
		if !(v15 < 0 && v13 < 0 && ratio >= 0.57730001 && ratio <= 0.1732) {
			return
		}
	case 1:
		if !(v13 < 0 && ratio <= 0.3732) {
			return
		}
	case 2:
		if !(v15 > 0 && v13 < 0 && ratio >= 0.57730001 && ratio <= 0.1732) {
			return
		}
	case 3:
		if !(v15 < 0 && ratio <= 0.26789999) {
			return
		}
	case 5:
		if !(v15 > 0 && ratio <= 0.26789999) {
			return
		}
	case 6:
		if !(v15 < 0 && v13 > 0 && ratio >= 0.57730001 && ratio <= 0.1732) {
			return
		}
	case 7:
		if !(v13 > 0 && ratio <= 0.3732) {
			return
		}
	case 8:
		if !(v15 > 0 && v13 > 0 && ratio >= 0.57730001 && ratio <= 0.1732) {
			return
		}
	}
	if nox_xxx_unitCanInteractWith_5370E0((*C.nox_object_t)(p3), (*C.nox_object_t)(p1), 0) != 0 {
		d := float64(400.0 - v11)
		v14 := float32(d * d * d * 0.0000005)
		v9 := float64(v14) / float64(nox_xxx_objectGetMass_4E4A70(C.int(uintptr(p1))))
		off := uintptr(194136 + 8*int32(int16(uint16(AsObjectP(p3).Direction1))))
		AsObjectP(p1).ForceVec.X = float32(v9*float64(memmap.Float32(0x587000, off)) + float64(AsObjectP(p1).ForceVec.X))
		AsObjectP(p1).ForceVec.Y = float32(v9*float64(memmap.Float32(0x587000, off+4)) + float64(AsObjectP(p1).ForceVec.Y))
	}
}

//export nox_xxx_updateObelisk_53C580
func nox_xxx_updateObelisk_53C580(a1 C.int) C.int {
	p1 := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	v23 := int32(1)
	v24 := AsObjectP(p1).UpdateData
	v3 := nox_xxx_getFirstPlayerUnit_4DA7C0()
	for v3 != nil {
		p3 := unsafe.Pointer(v3)
		if uint32(AsObjectP(p3).ObjFlags)&0x8000 == 0 {
			teamOK := true
			if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&AsObjectP(p1).TeamVal)))) != 0 &&
				nox_xxx_servCompareTeams_419150(C.int(uintptr(unsafe.Pointer(&AsObjectP(p1).TeamVal))), C.int(uintptr(unsafe.Pointer(&AsObjectP(p3).TeamVal)))) == 0 {
				teamOK = false
			}
			if teamOK {
				v5 := AsObjectP(p3).UpdateData
				v6 := float64(AsObjectP(p1).PosVec.X) - float64(AsObjectP(p3).PosVec.X)
				v7 := float64(AsObjectP(p1).PosVec.Y) - float64(AsObjectP(p3).PosVec.Y)
				v22 := false
				if v7*v7+v6*v6 < 2500.0 && nox_xxx_mapCheck_537110((*nox_object_t)(p1), v3) != 0 {
					v23 = 0
					if int32(*(*uint32)(v24)) >= 1 {
						v8 := nox_xxx_getRechargeRate_53C940((*C.uint32_t)(unsafe.Pointer(uintptr(asPlayerUpdate(v5).Field26))))
						doStaff := true
						if !noxflags.HasGame(noxflags.GameFlag(0x2000)) || noxflags.HasGame(noxflags.GameFlag(4096)) {
							if v8 == 0 {
								doStaff = false
							}
						} else {
							v8 = 1
						}
						if doStaff {
							if v9 := uintptr(asPlayerUpdate(v5).Field26); v9 != 0 {
								p9 := unsafe.Pointer(v9)
								if uint32(AsObjectP(p9).ObjClass)&0x1000 != 0 && uint32(AsObjectP(p9).ObjSubClass)&0x47F0000 != 0 {
									v11 := AsObjectP(p9).UseData.Ptr
									if int32(uint32((*mapWeaponUse)(v11).Value)) < 100 {
										if noxflags.HasGame(noxflags.GameFlag(4096)) {
											if s.Frame()%(s.TickRate()>>1) == 0 {
												nox_xxx_aud_501960(230, (*C.nox_object_t)(p1), 0, 0)
											}
										} else {
											v22 = true
											*(*uint32)(v24) = uint32(int32(*(*uint32)(v24)) - 1)
										}
										if nox_xxx_rechargeItem_53C520(C.int(asPlayerUpdate(v5).Field26), v8) != 0 {
											plIdx := asPlayerUpdate(v5).Player.PlayerInd
											nox_xxx_netReportCharges_4D82B0(C.int(plIdx), (*C.nox_object_t)(unsafe.Pointer(uintptr(asPlayerUpdate(v5).Field26))), C.char((*mapWeaponUse)(v11).Current), C.char((*mapWeaponUse)(v11).Limit))
										}
									}
								}
							}
						}
					}

					doSync := false
					if int32(*(*uint32)(v24)) >= 1 && asPlayerUpdate(v5).ManaCur < asPlayerUpdate(v5).ManaMax {
						v12 := int16(1)
						if noxflags.HasGame(noxflags.GameFlag(4096)) {
							v13 := uint8(asPlayerUpdate(v5).Player.PlayerClass())
							switch v13 {
							case 0:
								v12 = int16(int32(get_nox_xxx_warriorMaxMana_587000_312788()))
							case 1:
								v12 = int16(int32(get_nox_xxx_wizardMaximumMana_587000_312820()))
							case 2:
								v12 = int16(int32(get_nox_xxx_conjurerMaxMana_587000_312804()))
							}
						}
						v15 := unsafe.Pointer(asPlayerUpdate(v5).Player)
						asPlayerUpdate(v5).ManaCur = uint16(int16(asPlayerUpdate(v5).ManaCur) + v12)
						nox_xxx_protectMana_56F9E0(C.int(AsPlayerP(v15).ProtUnitManaCur), C.short(v12))
						v16 := asPlayerUpdate(v5).ManaMax
						if asPlayerUpdate(v5).ManaCur > v16 {
							v17 := unsafe.Pointer(asPlayerUpdate(v5).Player)
							asPlayerUpdate(v5).ManaCur = v16
							nox_xxx_protectPlayerHPMana_56F870(C.int(AsPlayerP(v17).ProtUnitManaCur), C.ushort(v16))
						}
						if noxflags.HasGame(noxflags.GameFlag(4096)) {
							if s.Frame()%(s.TickRate()>>1) == 0 {
								nox_xxx_aud_501960(230, (*C.nox_object_t)(p1), 0, 0)
							}
							doSync = v22
						} else {
							*(*uint32)(v24) = uint32(int32(*(*uint32)(v24)) - 1)
							doSync = true
						}
					} else if v22 {
						doSync = true
					}
					if doSync {
						if int32(*(*uint32)(v24))%8 == 0 {
							nox_xxx_unitNeedSync_4E44F0((*C.nox_object_t)(p1))
						}
						if s.Frame()-AsObjectP(p1).Field34 > uint32(int32(s.TickRate())>>1) {
							nox_xxx_aud_501960(230, (*C.nox_object_t)(p1), 0, 0)
							AsObjectP(p1).Field34 = s.Frame()
						}
					}
				}
			}
		}
		v3 = nox_xxx_getNextPlayerUnit_4DA7F0(v3)
	}
	if v23 == 0 {
		return 0
	}
	half := s.TickRate() >> 1
	res := int32(s.Frame() / half)
	if s.Frame()%half == 0 {
		res = int32(*(*uint32)(v24))
		if res < 50 {
			if res%8 == 0 {
				nox_xxx_unitNeedSync_4E44F0((*C.nox_object_t)(p1))
			}
			*(*uint32)(v24) = uint32(res + 1)
		}
	}
	return C.int(res)
}

func nox_xxx_getRechargeRate_53C940(a1 *C.uint32_t) C.int {
	if a1 == nil {
		return 0
	}
	p1 := unsafe.Pointer(a1)
	if uint32(AsObjectP(p1).ObjClass)&0x1000 != 0 && uint32(AsObjectP(p1).ObjSubClass)&0x4000000 != 0 {
		return C.int(int32(float32(GetServer().S().Balance.Float("OblivionStaffRechargeRate"))))
	}
	initData := (*server.ModifierInitData)(AsObjectP(p1).InitData)
	n36 := uint32(C.g334_nullsub36_addr())
	for v3 := 2; v3 < 4; v3++ {
		mod := initData.Modifiers[v3]
		if mod != nil && uint32(uintptr(mod.Attack40.Fnc)) == n36 {
			return C.int(mod.Attack40.Val)
		}
	}
	return 0
}
