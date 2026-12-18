package legacy

/*
#include "GAME1.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_2.h"

extern uint32_t dword_5d4594_1563320;
extern unsigned int gameex_flags;

int nox_common_randomInt_415FA0(int a1, int a2);
*/
import "C"
import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export nox_server_handler_PlayerDamage_4E17B0
func nox_server_handler_PlayerDamage_4E17B0(a1, a2, a3, a4, a5 C.int) C.int {
	v5 := intPtr(a1)
	target := AsObjectP(v5)
	v6 := uint32(target.ObjFlags)
	if (v6&2) != 0 || (v6&0x8000) != 0 {
		return 0
	}
	if nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(v5), 23) != 0 {
		if (gameFrame() & 3) == 0 {
			C.nox_xxx_aud_501960(71, (*C.nox_object_t)(v5), 0, 0)
		}
		return 1
	}
	v9 := a2
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		if unsafe.Pointer(nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(intPtr(a2)))) == v5 &&
			(uint32(target.ObjClass)&4) != 0 && a5 != 15 {
			return 0
		}
	}
	if a3 != 0 {
		v9 = a3
	}
	v9p := intPtr(v9)
	v9obj := AsObjectP(v9p)

	v10 := uint32(target.ObjClass)
	v11 := v10 & 4
	var ud *server.PlayerUpdateData
	var md *server.MonsterUpdateData
	var weaponFlags2, armorFlags uint32
	var v53 float32
	if v11 != 0 {
		ud = (*server.PlayerUpdateData)(target.UpdateData)
		pl := ud.Player
		weaponFlags2 = pl.WeaponEquip
		armorFlags = pl.ArmorEquip
		v53 = math.Float32frombits(ud.Field57)
	} else {
		if (v10&2) == 0 || (uint32(target.ObjSubClass)&0x10) == 0 {
			return 0
		}
		md = (*server.MonsterUpdateData)(target.UpdateData)
		weaponFlags2 = md.Field514
		armorFlags = md.Field515
		v53 = math.Float32frombits(md.Field518)
	}
	if v11 != 0 && (ud.Player.Field3680&1) != 0 {
		return 0
	}
	if v11 != 0 {
		ud.Field76 = 0
	} else if (v10 & 2) != 0 {
		md.Field547 = 0
	}
	if (uint32(target.ObjClass)&4) != 0 && nox_xxx_playerGetPossess_4DDF30((*nox_object_t)(v5)) != nil {
		nox_xxx_playerObserveClear_4DDEF0((*nox_object_t)(v5))
	}
	if nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(v5), 27) != 0 && v9obj != nil {
		if (uint32(v9obj.ObjClass) & 1) != 0 {
			v16 := (*C.float2)(unsafe.Pointer(&target.PosVec))
			if (nox_server_testTwoPointsAndDirection_4E6E50(v16, C.int(int16(target.Direction1)), (*C.float2)(unsafe.Pointer(&v9obj.PosVec))) & 1) != 0 {
				nox_xxx_projectileReflect_4E0A70(v9, a1)
				if (uint32(v9obj.ObjSubClass) & 0x40) == 0 {
					nox_xxx_unitClearOwner_4EC300((*nox_object_t)(v9p))
					nox_xxx_unitSetOwner_4EC290((*nox_object_t)(v5), (*nox_object_t)(v9p))
				}
				if (uint32(v9obj.ObjClass)&1) != 0 && (uint32(v9obj.ObjSubClass)&2) != 0 {
					nox_xxx_changeOwner_52BE40((*nox_object_t)(v9p), (*nox_object_t)(v5))
				}
				if a5 == 16 {
					C.nox_xxx_netSendPointFx_522FF0(C.char(132-256), v16)
				}
				C.nox_xxx_aud_501960(122, (*C.nox_object_t)(v5), 0, 0)
				return 0
			}
		} else if a5 == 16 || a5 == 17 {
			v16 := (*C.float2)(unsafe.Pointer(&target.PosVec))
			if (nox_server_testTwoPointsAndDirection_4E6E50(v16, C.int(int16(target.Direction1)), (*C.float2)(unsafe.Pointer(&v9obj.PosVec))) & 1) != 0 {
				if a5 == 16 {
					C.nox_xxx_netSendPointFx_522FF0(C.char(132-256), v16)
				}
				C.nox_xxx_aud_501960(122, (*C.nox_object_t)(v5), 0, 0)
				return 0
			}
		}
	}

	if a2 != 0 {
		if C.dword_5d4594_1563320 == 0 {
			C.dword_5d4594_1563320 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0(internCStr("SmallFist")))
			*memmap.PtrUint32(0x5D4594, 1563324) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("MediumFist")))
			*memmap.PtrUint32(0x5D4594, 1563328) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("LargeFist")))
			*memmap.PtrUint32(0x5D4594, 1563332) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("Meteor")))
			*memmap.PtrUint32(0x5D4594, 1563336) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("ToxicCloud")))
			*memmap.PtrUint32(0x5D4594, 1563340) = uint32(C.nox_xxx_getNameId_4E3AA0(internCStr("SmallToxicCloud")))
		}
		d0 := uint32(C.dword_5d4594_1563320)
		d1 := memmap.Uint32(0x5D4594, 1563324)
		d2 := memmap.Uint32(0x5D4594, 1563328)
		d3 := memmap.Uint32(0x5D4594, 1563332)
		d4 := memmap.Uint32(0x5D4594, 1563336)
		d5 := memmap.Uint32(0x5D4594, 1563340)

		var a3a C.float2
		var v21 bool
		if a3 != 0 {
			obj3 := AsObjectP(intPtr(a3))
			a3a = *(*C.float2)(unsafe.Pointer(&obj3.PrevPos))
			v20 := uint32(obj3.TypeInd)
			v21 = v20 != d0 && v20 != d1 && v20 != d2 && v20 != d3 && v20 != d4 && v20 != d5
			if a2 != a3 {
				v22 := uint32(target.ObjClass)
				if (v22 & 4) != 0 {
					ud.Field76 = 1
					ud.Field75 = v20
				} else if (v22 & 2) != 0 {
					md.Field547 = 1
					md.Field546 = v20
				}
			}
		} else {
			obj2 := AsObjectP(intPtr(a2))
			a3a = *(*C.float2)(unsafe.Pointer(&obj2.PrevPos))
			v23 := uint32(obj2.TypeInd)
			v21 = v23 != d0 && v23 != d1 && v23 != d2 && v23 != d3
			if a5 == 10 || a5 == 2 {
				v24 := uint32(target.ObjClass)
				if (v24 & 4) != 0 {
					ud.Field76 = 1
					ud.Field75 = v23
				} else if (v24 & 2) != 0 {
					md.Field547 = 1
					md.Field546 = v23
				}
			}
		}

		if a5 != 15 && v21 &&
			(nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&target.PosVec)), C.int(int16(target.Direction1)), &a3a)&1) != 0 {
			c1 := (uint32(target.ObjClass) & 4) != 0
			var state88 byte
			if c1 {
				state88 = byte(ud.State)
			} else {
				state88 = byte(math.Float32bits(md.Path[9].Y))
			}
			doShieldBlock := false
			if ((c1 && ud.State == 16) || (!c1 && nox_xxx_mobActionGet_50A020(a1) == 21)) && (armorFlags&0x3000000) != 0 {
				doShieldBlock = true
			} else {
				if (weaponFlags2 & 0x400) != 0 {
					if (uint32(v9obj.ObjClass)&1) != 0 || a5 == 0 || a5 == 11 {
						canParry := false
						if c1 {
							v28 := ud.State
							canParry = v28 == 13 || v28 == 18 || v28 == 19 || v28 == 20
						} else {
							canParry = sub_534340(a1) != 0
						}
						if canParry {
							if (uint32(v9obj.ObjClass) & 1) != 0 {
								nox_xxx_projectileReflect_4E0A70(v9, a1)
								if (uint32(v9obj.ObjClass)&1) != 0 && (uint32(v9obj.ObjSubClass)&2) == 0 {
									nox_xxx_unitClearOwner_4EC300((*nox_object_t)(v9p))
									nox_xxx_unitSetOwner_4EC290((*nox_object_t)(v5), (*nox_object_t)(v9p))
								}
							}
							C.nox_xxx_aud_501960(890, (*C.nox_object_t)(v5), 0, 0)
							if c1 {
								v29 := int(C.nox_common_randomInt_415FA0(18, 20))
								nox_xxx_playerSetState_4FA020((*nox_object_t)(v5), v29)
							} else {
								nox_xxx_monsterAction_50A360(a1, 23)
							}
							v30 := float64(nox_xxx_gamedataGetFloat_419D40(internCStr("ItemDamageFromBlockPercentage")))
							sub_4E22A0(a1, a2, a3, 1024, C.float(v30*float64(a4)), a5)
							return 0
						}
						goto afterBlock
					}
				} else if state88 == 1 && nox_common_mapPlrActionToStateId_4FA2B0((*nox_object_t)(v5)) == 45 &&
					(armorFlags&0x3000000) != 0 && (uint32(C.gameex_flags)&0x10) != 0 {
					doShieldBlock = true
				}

				if !doShieldBlock && (weaponFlags2&0x7FF8000) != 0 && (a5 == 0 || a5 == 11) && (uint32(v9obj.ObjClass)&1) == 0 {
					canParry := false
					if c1 {
						v31 := ud.State
						canParry = v31 == 13 || v31 == 18 || v31 == 19 || v31 == 20 || (v31 == 0 && (uint32(C.gameex_flags)&0x4) != 0)
					} else {
						canParry = sub_534340(a1) != 0
					}
					if canParry {
						C.nox_xxx_aud_501960(894, (*C.nox_object_t)(v5), 0, 0)
						if c1 {
							nox_xxx_playerSetState_4FA020((*nox_object_t)(v5), 21)
						} else {
							nox_xxx_monsterAction_50A360(a1, 23)
						}
						v32 := float64(nox_xxx_gamedataGetFloat_419D40(internCStr("ItemDamageFromBlockPercentage")))
						sub_4E22A0(a1, a2, a3, 134184960, C.float(v32*float64(a4)), a5)
						return 0
					}
				}
			}

			if doShieldBlock && a5 != 9 && a5 != 17 {
				C.nox_xxx_aud_501960(878, (*C.nox_object_t)(v5), 0, 0)
				if (uint32(v9obj.ObjClass)&1) != 0 && (uint32(v9obj.ObjSubClass)&0x70) == 0 {
					nox_xxx_projectileReflect_4E0A70(v9, a1)
					if (uint32(v9obj.ObjClass)&1) != 0 && (uint32(v9obj.ObjSubClass)&2) == 0 {
						nox_xxx_unitClearOwner_4EC300((*nox_object_t)(v9p))
						nox_xxx_unitSetOwner_4EC290((*nox_object_t)(v5), (*nox_object_t)(v9p))
					}
				}
				v26 := float64(nox_xxx_gamedataGetFloat_419D40(internCStr("ItemDamageFromBlockPercentage")))
				sub_4E2330(a1, a2, a3, 2, C.float(v26*float64(a4)), a5)
				return 0
			}
		}
	}

afterBlock:
	var dmg int32
	setLastDmg := func(asFloat bool) {
		cls := uint32(target.ObjClass)
		if (cls & 4) != 0 {
			if ud.Field76 == 0 {
				ud.Field76 = 2
				if asFloat {
					ud.Field75 = math.Float32bits(float32(a5))
				} else {
					ud.Field75 = 2
				}
			}
		} else if (cls&2) != 0 && md.Field547 == 0 {
			md.Field547 = 2
			if asFloat {
				md.Field546 = math.Float32bits(float32(a5))
			} else {
				md.Field546 = 2
			}
		}
	}

	switch a5 {
	case 0, 3, 7, 8, 10, 11:
		v51 := C.float((1.0 - float64(v53)) * float64(a4))
		nox_xxx_playerDecrementHPMana_4E20F0(a1, C.int(uintptr(unsafe.Pointer(&dmg))), v51)
		nox_xxx_playerDamageItems_4E2180(a1, a2, a3, a4-C.int(dmg), C.float(a5))
		setLastDmg(true)
	case 1, 12:
		dmg = int32(a4)
		nox_xxx_playerDamageItems_4E2180(a1, a2, a3, a4, C.float(a5))
		setLastDmg(true)
	case 2:
		v50 := C.float((1.0 - float64(v53)*0.5) * float64(a4))
		nox_xxx_playerDecrementHPMana_4E20F0(a1, C.int(uintptr(unsafe.Pointer(&dmg))), v50)
		nox_xxx_playerDamageItems_4E2180(a1, a2, a3, a4-C.int(dmg), C.float(math.Float32frombits(2)))
		setLastDmg(false)
	case 4, 5, 6, 14, 15, 16:
		dmg = int32(a4)
		setLastDmg(true)
	case 9, 17:
		v35 := float64(sub_4E2220(a1))
		v49 := C.float(v35 * float64(a4))
		nox_xxx_playerDecrementHPMana_4E20F0(a1, C.int(uintptr(unsafe.Pointer(&dmg))), v49)
		nox_xxx_playerDamageItems_4E2180(a1, a2, a3, a4, C.float(a5))
		setLastDmg(true)
	default:
		dmg = int32(a4)
	}

	if a4 > 0 && dmg == 0 {
		dmg = 1
	}
	if bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_GODMODE)) && (uint32(target.ObjClass)&4) != 0 {
		return 1
	}
	v45 := C.int(dmg)
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		v44 := dmg
		v52 := C.float(float64(sub_4E40B0()) * float64(dmg))
		v45 = C.int(nox_float2int(v52))
		if v44 > 0 && v45 < 1 {
			v45 = 1
		}
	}
	return nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, v45, a5)
}
