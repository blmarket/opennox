package legacy

/*
#include <string.h>
#include <stdint.h>
#include "defs.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "common__system__team.h"

extern unsigned int dword_5d4594_2650652;
extern uint64_t qword_5d4594_1567940;
extern uint64_t qword_581450_9544;

static int g343_call_i5(uintptr_t fn, int a, int b, int c, int d, int e) {
	return ((int (*)(int, int, int, int, int))fn)(a, b, c, d, e);
}
static void g343_call_v4(uintptr_t fn, int a, uint32_t* b, int c, uint32_t d) {
	((void (*)(int, uint32_t*, int, uint32_t))fn)(a, b, c, d);
}
*/
import "C"
import (
	"math"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_collideArrow_4EB490
func nox_xxx_collideArrow_4EB490(a1, a2 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v22 := ldPtr(p1, 700)
	v3 := nox_xxx_getProjectileClassById_413250(int32(ldU16(p1, 4)))
	if v3 == nil {
		return
	}
	v4 := ldU32(p1, 508)
	if v4 == uint32(a2) && a2 != 0 {
		return
	}
	var v5 C.int
	if v4 != 0 {
		v5 = nox_xxx_unitGetStrength_4F9FD0(C.int(v4))
	} else {
		v5 = 30
	}
	hitWall := func() {
		if v16 := unsafe.Pointer(uintptr(C.sub_537760())); v16 != nil {
			v17 := float64(C.nox_xxx_calcBoltDamage_4EF1E0(v5, C.int(uintptr(v3))))
			C.nox_xxx_damageToMap_534BC0(C.int(ldU32(v16, 0)), C.int(ldU32(v16, 4)), C.int(int64(v17)), 11, (*C.nox_object_t)(p1))
		}
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
	if noxflags.HasGame(4096) {
		v6 := C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(p1))
		if v6 != nil {
			if a2 == 0 {
				hitWall()
				return
			}
			if ldU8(unsafe.Pointer(v6), 8)&4 != 0 && ldU8(p2, 8)&4 != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(v6, (*C.nox_object_t)(p2)) == 0 {
				return
			}
		}
	}
	if a2 == 0 {
		hitWall()
		return
	}
	nox_xxx_unitGetStrength_4F9FD0(C.int(ldU32(p1, 508)))
	if memmap.Uint32(0x5D4594, 1568000) == 0 {
		cs, freeCs := alloc.CString("ArcherBolt")
		*memmap.PtrUint32(0x5D4594, 1568000) = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCs()
	}
	if ldU32(p2, 16)&0x8000 != 0 {
		return
	}
	v21, freeV21 := alloc.Make([]uint32{}, 9)
	defer freeV21()
	v21[4] = ldU32(p1, 56)
	v21[5] = ldU32(p1, 60)
	v21[7] = uint32(a1)
	v21[0] = math.Float32bits(float32(C.nox_xxx_calcBoltDamage_4EF1E0(v5, C.int(uintptr(v3)))))
	v21[1] = 11
	v21[2] = ldU32(p1, 176)
	v12 := ldU32(v22, 4)
	v21[3] = v12
	v21[6] = 0
	C.nox_xxx_itemApplyAttackEffect_538840(a1, C.int(v12), C.int(uintptr(unsafe.Pointer(&v21[0]))))
	if ldU32(p1, 508) != uint32(a2) {
		C.nox_xxx_playerPreAttackEffects_538290(a2, C.int(ldU32(v22, 4)), a1, C.int(uintptr(unsafe.Pointer(&v21[0]))))
	}
	v20 := C.int(v21[1] & 0xFF)
	v18 := C.int(int64(float64(math.Float32frombits(v21[0])) + math.Float64frombits(uint64(C.qword_581450_9544))))
	v13 := C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(p1))
	v14 := int8(C.g343_call_i5(C.uintptr_t(ldU32(p2, 716)), a2, C.int(uintptr(unsafe.Pointer(v13))), a1, v18, v20))
	if uint32(ldU16(p1, 4)) == memmap.Uint32(0x5D4594, 1568000) {
		v15 := ldPtr(p2, 556)
		if v15 != nil && ldU16(v15, 0) == 0 {
			if ldU16(v15, 4) == 0 {
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
			}
			return
		}
	} else if v14 == 0 {
		return
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

//export nox_xxx_collideBearTrap_4EB890
func nox_xxx_collideBearTrap_4EB890(a1 *C.int, a2 C.int) {
	if a2 == 0 {
		return
	}
	p1 := unsafe.Pointer(a1)
	p2 := intPtr(a2)
	if C.sub_4E9A30((*C.nox_object_t)(p1), (*C.nox_object_t)(p2)) == 0 {
		return
	}
	cs, freeCs := alloc.CString("ClosedBearTrap")
	v2 := C.nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs)))
	freeCs()
	if v2 != nil {
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(unsafe.Pointer(v2)), (*C.nox_object_t)(ldPtr(p1, 127*4)), C.float(ldF32(p1, 14*4)), C.float(ldF32(p1, 15*4)))
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		C.nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(p2), 5, 90, 5)
		C.nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(p2), 14, 90, 5)
		nox_xxx_aud_501960(846, (*C.nox_object_t)(p1), 0, 0)
	}
}

//export nox_xxx_collidePoisonGasTrap_4EB910
func nox_xxx_collidePoisonGasTrap_4EB910(a1 *C.int, a2 C.int) {
	if a2 == 0 {
		return
	}
	p1 := unsafe.Pointer(a1)
	p2 := intPtr(a2)
	if C.sub_4E9A30((*C.nox_object_t)(p1), (*C.nox_object_t)(p2)) == 0 {
		return
	}
	s := GetServer().S()
	cs, freeCs := alloc.CString("ToxicCloud")
	v2 := C.nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(cs)))
	freeCs()
	if v2 != nil {
		pv2 := unsafe.Pointer(v2)
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(pv2), (*C.nox_object_t)(ldPtr(p1, 127*4)), C.float(ldF32(p1, 14*4)), C.float(ldF32(p1, 15*4)))
		v3 := ldPtr(pv2, 187*4)
		v4 := float32(s.Balance.Float("ToxicCloudLifetime") * float64(int32(s.TickRate())))
		stU32(v3, 0, uint32(nox_float2int(C.float(v4))))
		nox_xxx_aud_501960(847, (*C.nox_object_t)(p1), 0, 0)
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
	}
}

//export nox_xxx_collideBall_4EBA00
func nox_xxx_collideBall_4EBA00(a1, a2 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	var v2 unsafe.Pointer
	v3 := ldPtr(p1, 748)
	if a2 != 0 {
		v2 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(ldU8(p2, 52))))
		if ldU32(v3, 0) == uint32(a2) && v2 != nil && C.sub_418BC0(C.int(uintptr(v2))) > 1 {
			if s.Frame()-memmap.Uint32(0x5D4594, 1568008) > 0x2D {
				cs, freeCs := alloc.CString("objcoll.c:CantPickupBall")
				nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(cs)), 0)
				freeCs()
				*memmap.PtrUint32(0x5D4594, 1568008) = s.Frame()
			}
			nox_xxx_aud_501960(928, (*C.nox_object_t)(p1), 0, 0)
			return
		}
	}
	if ldU32(p1, 508) != 0 || a2 == 0 || ldU8(p2, 8)&4 == 0 {
		nox_xxx_aud_501960(928, (*C.nox_object_t)(p1), 0, 0)
		return
	}
	for res := uintptr(ldU32(p2, 516)); res != 0; res = uintptr(ldU32(unsafe.Pointer(res), 128*4)) {
		if ldU16(unsafe.Pointer(res), 4) == ldU16(p1, 4) {
			return
		}
	}
	C.nox_xxx_unitSetOwner_4EC290((*C.nox_object_t)(p2), (*C.nox_object_t)(p1))
	skipTeam := false
	if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Add(p1, 48)))) != 0 {
		if v2 == nil {
			skipTeam = true
		} else {
			C.sub_4196D0(unsafe.Add(p1, 48), v2, C.int(ldU32(p1, 36)), 0)
		}
	} else {
		C.nox_xxx_createAtImpl_4191D0(C.uchar(ldU8(p2, 52)), unsafe.Add(p1, 48), 1, C.int(ldU32(p1, 36)), 0)
	}
	if !skipTeam && v2 != nil {
		if ldU8(v2, 56) == 2 {
			C.sub_4E8290(4, C.short(ldU16(p2, 36)))
		} else {
			C.sub_4E8290(2, C.short(ldU16(p2, 36)))
		}
	}
	C.sub_4EB9B0(a1, a2)
	nox_xxx_aud_501960(927, (*C.nox_object_t)(p1), 0, 0)
	stU32(p1, 16, ldU32(p1, 16)|0x40)
	sub_4EA7A0(a2)
}

//export sub_4EBB50
func sub_4EBB50(a1, a2 C.int) C.int {
	res := a2
	if a2 != 0 {
		p2 := intPtr(a2)
		if ldU32(p2, 16)&0x8020 == 0 && ldU8(p2, 8)&4 != 0 {
			res = C.sub_4F3400(a2, a1, 1)
		}
	}
	return res
}

//export nox_xxx_collideHomeBase_4EBB80
func nox_xxx_collideHomeBase_4EBB80(a1, a2 C.int) C.short {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	cs1, freeCs1 := alloc.CString("GameBall")
	v2 := uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs1))))
	freeCs1()
	cs2, freeCs2 := alloc.CString("GameBallStart")
	v3 := uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs2))))
	freeCs2()
	v14 := v3
	if a2 != 0 {
		v3 = uint32(ldU16(p2, 4))
		if v3 == v2 {
			v4 := ldPtr(p2, 748)
			var v5, v6 unsafe.Pointer
			if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Add(p1, 48)))) != 0 {
				v5 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(ldU8(p1, 52))))
			}
			f0 := ldPtr(v4, 0)
			if f0 != nil && C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Add(f0, 48)))) != 0 {
				v6 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(ldU8(f0, 52))))
			}
			if v5 == v6 {
				C.nox_xxx_changeScore_4D8E90(C.int(uintptr(f0)), 1)
				C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(f0))
			}
			if v5 != nil {
				C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(v5)), C.int(ldU32(v5, 13*4)+1))
				if C.dword_5d4594_2650652 != 0 {
					if v7 := ldPtr(v4, 0); v7 != nil {
						if v8 := ldPtr(v7, 748); v8 != nil {
							C.sub_425CA0(C.int(ldU32(v8, 276)), 0)
						}
					}
				}
				nox_xxx_aud_501960(929, (*C.nox_object_t)(p1), 0, 0)
				C.nox_xxx_netSendPointFx_522FF0(C.char(-102), (*C.float2)(unsafe.Add(p2, 56)))
			}
			v9 := 0
			for i := nox_server_getFirstObject_4DA790(); i != nil; i = nox_server_getNextObject_4DA7A0(i) {
				if uint32(ldU16(unsafe.Pointer(i), 4)) == v14 {
					v9++
				}
			}
			v11 := nox_common_randomInt_415FA0(0, v9-1)
			j := nox_server_getFirstObject_4DA790()
			v3 = uint32(uintptr(unsafe.Pointer(j)))
			for j != nil {
				pj := unsafe.Pointer(j)
				v3 = v14
				if uint32(ldU16(pj, 4)) == v14 {
					if v11 == 0 {
						C.nox_xxx_unitClearOwner_4EC300((*C.nox_object_t)(p2))
						C.nox_xxx_unitMove_4E7010((*C.nox_object_t)(p2), (*C.float2)(unsafe.Add(pj, 56)))
						v3 = uint32(uint16(C.nox_xxx_netSendPointFx_522FF0(C.char(-127), (*C.float2)(unsafe.Add(p2, 56)))))
						stU32(p2, 80, 0)
						stU32(p2, 84, 0)
						stU32(p2, 88, 0)
						stU32(p2, 100, 0)
						return C.short(int16(v3))
					}
					v11--
				}
				j = nox_server_getNextObject_4DA7A0(j)
				v3 = uint32(uintptr(unsafe.Pointer(j)))
			}
		}
	}
	return C.short(int16(v3))
}

//export sub_4EBE40
func sub_4EBE40(a1, a2 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	v7 := ldPtr(p1, 700)
	if noxflags.HasGame(4096) && a2 != 0 && ldU8(p2, 8)&4 != 0 {
		C.sub_4D7520(0)
		v3 := 1
		v4 := nox_xxx_getFirstPlayerUnit_4DA7C0()
		if v4 == nil {
			C.sub_4D71E0(C.int(s.Frame()))
		} else {
			for v4 != nil {
				v5 := ldPtr(unsafe.Pointer(v4), 748)
				if ldU32(ldPtr(v5, 276), 4792) == 1 && ldU32(v5, 308) != 0 {
					v3 = 0
				}
				v4 = nox_xxx_getNextPlayerUnit_4DA7F0(v4)
			}
			if v3 == 1 {
				C.sub_4D71E0(C.int(s.Frame()))
			}
		}
		v6 := ldPtr(p2, 748)
		if ldU32(v6, 308) != uint32(a1) || s.Frame()-ldU32(v7, 0) > s.TickRate() {
			nox_xxx_aud_501960(1005, (*C.nox_object_t)(p1), 0, 0)
			C.nox_xxx_netSendPointFx_522FF0(C.char(-126), (*C.float2)(unsafe.Add(p1, 7*8)))
			cs, freeCs := alloc.CString("objcoll.c:SoulGateCollide")
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(cs)), 0)
			freeCs()
		}
		stU32(v6, 308, uint32(a1))
		stU32(v7, 0, s.Frame())
	}
}

//export nox_xxx_collideAnkhQuest_4EBF40
func nox_xxx_collideAnkhQuest_4EBF40(a1, a2 C.int) {
	if a2 == 0 {
		return
	}
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	if ldU8(p2, 8)&4 == 0 {
		return
	}
	s := GetServer().S()
	v3 := ldPtr(p1, 692)
	v4 := ldPtr(p2, 748)
	v19 := false
	pl := ldPtr(v4, 276)
	for v5 := 0; v5 < 5; v5++ {
		if ldU32(pl, 4796+4*v5) == uint32(a1) {
			v19 = true
			break
		}
	}
	for v18 := 0; v18 < 64; v18++ {
		pv7 := unsafe.Add(v3, 50+80*v18)
		if s.Frame()-ldU32(pv7, 26) > 240*s.TickRate() {
			C.nox_wcscpy((*C.wchar2_t)(unsafe.Add(v3, 80*v18)), (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1568012)))
			stU8(pv7, 1, memmap.Uint8(0x5D4594, 1568016))
			stU8(pv7, 0, 0)
			stU32(pv7, 26, 0)
		}
		v8 := ldPtr(v4, 276)
		if ldU8(pv7, 0) == ldU8(v8, 2251) &&
			C.nox_wcscmp((*C.wchar2_t)(unsafe.Add(v3, 80*v18)), (*C.wchar2_t)(unsafe.Add(v8, 2185))) == 0 &&
			C.strcmp((*C.char)(unsafe.Add(pv7, 1)), (*C.char)(unsafe.Add(ldPtr(v4, 276), 2112))) == 0 {
			v9 := ldPtr(v4, 276)
			for v10 := 0; v10 < 5; v10++ {
				if ldU32(v9, 4796+4*v10) == 0 {
					stU32(v9, 4796+4*v10, uint32(a1))
					break
				}
			}
			if uint64(nox_platform_get_ticks())-uint64(C.qword_5d4594_1567940) <= 0x5DC {
				return
			}
			cs, freeCs := alloc.CString("objcoll.c:ExtraLifeAlreadyAwarded")
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(cs)), 0)
			freeCs()
			nox_xxx_aud_501960(925, (*C.nox_object_t)(p2), 0, 0)
			C.qword_5d4594_1567940 = C.uint64_t(nox_platform_get_ticks())
			return
		}
	}
	if v19 {
		if uint64(nox_platform_get_ticks())-uint64(C.qword_5d4594_1567940) <= 0x5DC {
			return
		}
		cs, freeCs := alloc.CString("objcoll.c:ExtraLifeAlreadyAwarded")
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(cs)), 0)
		freeCs()
		nox_xxx_aud_501960(925, (*C.nox_object_t)(p2), 0, 0)
		C.qword_5d4594_1567940 = C.uint64_t(nox_platform_get_ticks())
		return
	}
	v17 := float32(s.Balance.Float("MaxExtraLives"))
	if ldU32(v4, 320) < uint32(nox_float2int(C.float(v17))) {
		csAnkh, freeAnkh := alloc.CString("AnkhTradable")
		v12 := C.nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(csAnkh)))
		freeAnkh()
		if v12 != nil {
			C.g343_call_v4(C.uintptr_t(ldU32(unsafe.Pointer(v12), 177*4)), a2, (*C.uint32_t)(unsafe.Pointer(v12)), 1, 0)
		}
		stU32(p1, 136, s.Frame())
		nox_xxx_aud_501960(1004, (*C.nox_object_t)(p1), 0, 0)
		C.nox_xxx_netSendPointFx_522FF0(C.char(-126), (*C.float2)(unsafe.Add(p1, 56)))
		csAw, freeAw := alloc.CString("objcoll.c:AwardExtraLife")
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(csAw)), 0)
		freeAw()
		v13 := ldPtr(v4, 276)
		for v14 := 0; v14 < 5; v14++ {
			if ldU32(v13, 4796+4*v14) == 0 {
				stU32(v13, 4796+4*v14, uint32(a1))
				break
			}
		}
		idx := int(ldU8(v3, 5120))
		C.nox_wcscpy((*C.wchar2_t)(unsafe.Add(v3, 80*idx)), (*C.wchar2_t)(unsafe.Add(ldPtr(v4, 276), 2185)))
		stU8(v3, 80*idx+50, ldU8(ldPtr(v4, 276), 2251))
		C.strcpy((*C.char)(unsafe.Add(v3, 80*idx+51)), (*C.char)(unsafe.Add(ldPtr(v4, 276), 2112)))
		stU32(v3, 80*idx+76, s.Frame())
		v16 := ldU8(v3, 5120) + 1
		if v16 >= 0x40 {
			v16 = 0
		}
		stU8(v3, 5120, v16)
	} else if uint64(nox_platform_get_ticks())-uint64(C.qword_5d4594_1567940) > 0x5DC {
		csMax, freeMax := alloc.CString("pickup.c:MaxTradableAnkhsReached")
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(csMax)), 0)
		freeMax()
		nox_xxx_aud_501960(925, (*C.nox_object_t)(p2), 0, 0)
		C.qword_5d4594_1567940 = C.uint64_t(nox_platform_get_ticks())
	}
}
