package legacy

/*
#include <string.h>
#include "GAME1_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_2.h"
#include "GAME4_3.h"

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

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type arrowCollideData343 struct {
	Field0   uint32 // 0
	Attacker uint32 // 4
}

var _ = [1]struct{}{}[unsafe.Offsetof(arrowCollideData343{}.Attacker)-4]

//export nox_xxx_collideArrow_4EB490
func nox_xxx_collideArrow_4EB490(a1, a2 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v22 := AsObjectP(p1).CollideData
	v3 := nox_xxx_getProjectileClassById_413250(int32(AsObjectP(p1).TypeInd))
	if v3 == nil {
		return
	}
	v4 := uint32(uintptr(unsafe.Pointer(AsObjectP(p1).ObjOwner)))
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
		if v16 := (*C.int2)(unsafe.Pointer(uintptr(C.sub_537760()))); v16 != nil {
			v17 := float64(C.nox_xxx_calcBoltDamage_4EF1E0(v5, C.int(uintptr(v3))))
			C.nox_xxx_damageToMap_534BC0(v16.field_0, v16.field_4, C.int(int64(v17)), 11, (*C.nox_object_t)(p1))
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
			if byte(AsObjectP(unsafe.Pointer(v6)).ObjClass)&4 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(v6, (*C.nox_object_t)(p2)) == 0 {
				return
			}
		}
	}
	if a2 == 0 {
		hitWall()
		return
	}
	nox_xxx_unitGetStrength_4F9FD0(C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(p1).ObjOwner)))))
	if memmap.Uint32(0x5D4594, 1568000) == 0 {
		cs, freeCs := alloc.CString("ArcherBolt")
		*memmap.PtrUint32(0x5D4594, 1568000) = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCs()
	}
	if uint32(AsObjectP(p2).ObjFlags)&0x8000 != 0 {
		return
	}
	v21, freeV21 := alloc.New(attackData{})
	defer freeV21()
	v21.Position.X = AsObjectP(p1).PosVec.X
	v21.Position.Y = AsObjectP(p1).PosVec.Y
	v21.Item = uint32(a1)
	v21.Damage = float32(C.nox_xxx_calcBoltDamage_4EF1E0(v5, C.int(uintptr(v3))))
	v21.DamageType = 11
	v21.Reach = AsObjectP(p1).Shape.Circle.R
	v12 := (*arrowCollideData343)(v22).Attacker
	v21.Attacker = v12
	v21.Flags = 0
	C.nox_xxx_itemApplyAttackEffect_538840(a1, C.int(v12), C.int(uintptr(unsafe.Pointer(v21))))
	if uint32(uintptr(unsafe.Pointer(AsObjectP(p1).ObjOwner))) != uint32(a2) {
		C.nox_xxx_playerPreAttackEffects_538290(a2, C.int((*arrowCollideData343)(v22).Attacker), a1, C.int(uintptr(unsafe.Pointer(v21))))
	}
	v20 := C.int(v21.DamageType)
	v18 := C.int(int64(float64(v21.Damage) + math.Float64frombits(uint64(C.qword_581450_9544))))
	v13 := C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(p1))
	v14 := int8(C.g343_call_i5(C.uintptr_t(uintptr(AsObjectP(p2).Damage)), a2, C.int(uintptr(unsafe.Pointer(v13))), a1, v18, v20))
	if uint32(AsObjectP(p1).TypeInd) == memmap.Uint32(0x5D4594, 1568000) {
		v15 := AsObjectP(p2).HealthData
		if v15 != nil && v15.Cur == 0 {
			if v15.Max == 0 {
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
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(unsafe.Pointer(v2)), (*C.nox_object_t)(unsafe.Pointer(AsObjectP(p1).ObjOwner)), C.float(AsObjectP(p1).PosVec.X), C.float(AsObjectP(p1).PosVec.Y))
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
		C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(pv2), (*C.nox_object_t)(unsafe.Pointer(AsObjectP(p1).ObjOwner)), C.float(AsObjectP(p1).PosVec.X), C.float(AsObjectP(p1).PosVec.Y))
		v3 := AsObjectP(pv2).UpdateData
		v4 := float32(s.Balance.Float("ToxicCloudLifetime") * float64(int32(s.TickRate())))
		*(*uint32)(v3) = uint32(nox_float2int(C.float(v4)))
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
	v3 := AsObjectP(p1).UpdateData
	if a2 != 0 {
		v2 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(byte(AsObjectP(p2).TeamVal.ID))))
		if *(*uint32)(v3) == uint32(a2) && v2 != nil && C.sub_418BC0(C.int(uintptr(v2))) > 1 {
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
	if AsObjectP(p1).ObjOwner != nil || a2 == 0 || byte(AsObjectP(p2).ObjClass)&4 == 0 {
		nox_xxx_aud_501960(928, (*C.nox_object_t)(p1), 0, 0)
		return
	}
	for res := AsObjectP(p2).Field129; res != nil; res = res.Field128 {
		if res.TypeInd == AsObjectP(p1).TypeInd {
			return
		}
	}
	C.nox_xxx_unitSetOwner_4EC290((*C.nox_object_t)(p2), (*C.nox_object_t)(p1))
	skipTeam := false
	if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&AsObjectP(p1).TeamVal)))) != 0 {
		if v2 == nil {
			skipTeam = true
		} else {
			C.sub_4196D0(unsafe.Pointer(&AsObjectP(p1).TeamVal), v2, C.int(AsObjectP(p1).NetCode), 0)
		}
	} else {
		C.nox_xxx_createAtImpl_4191D0(C.uchar(byte(AsObjectP(p2).TeamVal.ID)), unsafe.Pointer(&AsObjectP(p1).TeamVal), 1, C.int(AsObjectP(p1).NetCode), 0)
	}
	if !skipTeam && v2 != nil {
		if asTeamP(v2).ColorInd == 2 {
			C.sub_4E8290(4, C.short(uint16(AsObjectP(p2).NetCode)))
		} else {
			C.sub_4E8290(2, C.short(uint16(AsObjectP(p2).NetCode)))
		}
	}
	C.sub_4EB9B0(a1, a2)
	nox_xxx_aud_501960(927, (*C.nox_object_t)(p1), 0, 0)
	AsObjectP(p1).ObjFlags = object.Flags(uint32(AsObjectP(p1).ObjFlags) | 0x40)
	sub_4EA7A0(a2)
}

//export sub_4EBB50
func sub_4EBB50(a1, a2 C.int) C.int {
	res := a2
	if a2 != 0 {
		p2 := intPtr(a2)
		if uint32(AsObjectP(p2).ObjFlags)&0x8020 == 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 {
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
		v3 = uint32(AsObjectP(p2).TypeInd)
		if v3 == v2 {
			v4 := AsObjectP(p2).UpdateData
			var v5, v6 unsafe.Pointer
			if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&AsObjectP(p1).TeamVal)))) != 0 {
				v5 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(byte(AsObjectP(p1).TeamVal.ID))))
			}
			f0 := *(*unsafe.Pointer)(v4)
			if f0 != nil && C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&AsObjectP(f0).TeamVal)))) != 0 {
				v6 = unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(uint8(AsObjectP(f0).TeamVal.ID))))
			}
			if v5 == v6 {
				C.nox_xxx_changeScore_4D8E90(C.int(uintptr(f0)), 1)
				C.nox_xxx_netReportLesson_4D8EF0((*C.nox_object_t)(f0))
			}
			if v5 != nil {
				C.nox_xxx_netChangeTeamID_419090(C.int(uintptr(v5)), C.int(uint32(asTeamP(v5).Lessons)+1))
				if C.dword_5d4594_2650652 != 0 {
					if v7 := *(*unsafe.Pointer)(v4); v7 != nil {
						if v8 := AsObjectP(v7).UpdateData; v8 != nil {
							C.sub_425CA0(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v8).Player)))), 0)
						}
					}
				}
				nox_xxx_aud_501960(929, (*C.nox_object_t)(p1), 0, 0)
				C.nox_xxx_netSendPointFx_522FF0(C.char(-102), (*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)))
			}
			v9 := 0
			for i := nox_server_getFirstObject_4DA790(); i != nil; i = nox_server_getNextObject_4DA7A0(i) {
				if uint32(AsObjectP(unsafe.Pointer(i)).TypeInd) == v14 {
					v9++
				}
			}
			v11 := nox_common_randomInt_415FA0(0, v9-1)
			j := nox_server_getFirstObject_4DA790()
			v3 = uint32(uintptr(unsafe.Pointer(j)))
			for j != nil {
				pj := unsafe.Pointer(j)
				v3 = v14
				if uint32(AsObjectP(pj).TypeInd) == v14 {
					if v11 == 0 {
						C.nox_xxx_unitClearOwner_4EC300((*C.nox_object_t)(p2))
						C.nox_xxx_unitMove_4E7010((*C.nox_object_t)(p2), (*C.float2)(unsafe.Pointer(&AsObjectP(pj).PosVec)))
						v3 = uint32(uint16(C.nox_xxx_netSendPointFx_522FF0(C.char(-127), (*C.float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)))))
						AsObjectP(p2).VelVec.X = 0
						AsObjectP(p2).VelVec.Y = 0
						AsObjectP(p2).ForceVec.X = 0
						AsObjectP(p2).Pos24.Y = 0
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
	v7 := AsObjectP(p1).CollideData
	if noxflags.HasGame(4096) && a2 != 0 && byte(AsObjectP(p2).ObjClass)&4 != 0 {
		C.sub_4D7520(0)
		v3 := 1
		v4 := nox_xxx_getFirstPlayerUnit_4DA7C0()
		if v4 == nil {
			C.sub_4D71E0(C.int(s.Frame()))
		} else {
			for v4 != nil {
				v5 := AsObjectP(unsafe.Pointer(v4)).UpdateData
				if asPlayerUpdate(v5).Player.Field4792 == 1 && uint32(uintptr(asPlayerUpdate(v5).Field77)) != 0 {
					v3 = 0
				}
				v4 = nox_xxx_getNextPlayerUnit_4DA7F0(v4)
			}
			if v3 == 1 {
				C.sub_4D71E0(C.int(s.Frame()))
			}
		}
		v6 := asPlayerUpdate(AsObjectP(p2).UpdateData)
		if v6.Field77 != p1 || s.Frame()-*(*uint32)(v7) > s.TickRate() {
			nox_xxx_aud_501960(1005, (*C.nox_object_t)(p1), 0, 0)
			C.nox_xxx_netSendPointFx_522FF0(C.char(-126), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
			cs, freeCs := alloc.CString("objcoll.c:SoulGateCollide")
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(cs)), 0)
			freeCs()
		}
		v6.Field77 = p1
		*(*uint32)(v7) = s.Frame()
	}
}

//export nox_xxx_collideAnkhQuest_4EBF40
func nox_xxx_collideAnkhQuest_4EBF40(a1, a2 C.int) {
	if a2 == 0 {
		return
	}
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	if byte(AsObjectP(p2).ObjClass)&4 == 0 {
		return
	}
	s := GetServer().S()
	history := (*ankhHistory)(AsObjectP(p1).InitData)
	ud := (*server.PlayerUpdateData)(AsObjectP(p2).UpdateData)
	pl := ud.Player
	v19 := false
	for _, id := range pl.Ankhs {
		if id == uint32(a1) {
			v19 = true
			break
		}
	}
	for i := range history.Entries {
		entry := &history.Entries[i]
		if s.Frame()-entry.Frame > 240*s.TickRate() {
			C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&entry.Name[0])), (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 1568012)))
			entry.Serial[0] = memmap.Uint8(0x5D4594, 1568016)
			entry.Class, entry.Frame = 0, 0
		}
		if entry.Class == byte(pl.Info().PlayerClass()) && C.nox_wcscmp((*C.wchar2_t)(unsafe.Pointer(&entry.Name[0])), (*C.wchar2_t)(pl.Info().C())) == 0 && C.strcmp((*C.char)(unsafe.Pointer(&entry.Serial[0])), (*C.char)(unsafe.Pointer(&pl.SerialBuf[0]))) == 0 {
			rememberAnkh(pl, uint32(a1))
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
	if ud.Field80 < uint32(nox_float2int(C.float(v17))) {
		csAnkh, freeAnkh := alloc.CString("AnkhTradable")
		v12 := C.nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(csAnkh)))
		freeAnkh()
		if v12 != nil {
			C.g343_call_v4(C.uintptr_t(uintptr(AsObjectP(unsafe.Pointer(v12)).Pickup.Ptr)), a2, (*C.uint32_t)(unsafe.Pointer(v12)), 1, 0)
		}
		AsObjectP(p1).Field34 = s.Frame()
		nox_xxx_aud_501960(1004, (*C.nox_object_t)(p1), 0, 0)
		C.nox_xxx_netSendPointFx_522FF0(C.char(-126), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PosVec)))
		csAw, freeAw := alloc.CString("objcoll.c:AwardExtraLife")
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(csAw)), 0)
		freeAw()
		rememberAnkh(ud.Player, uint32(a1))
		entry := history.next()
		C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&entry.Name[0])), (*C.wchar2_t)(ud.Player.Info().C()))
		entry.Class = byte(ud.Player.Info().PlayerClass())
		C.strcpy((*C.char)(unsafe.Pointer(&entry.Serial[0])), (*C.char)(unsafe.Pointer(&ud.Player.SerialBuf[0])))
		entry.Frame = s.Frame()
	} else if uint64(nox_platform_get_ticks())-uint64(C.qword_5d4594_1567940) > 0x5DC {
		csMax, freeMax := alloc.CString("pickup.c:MaxTradableAnkhsReached")
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p2), (*C.char)(unsafe.Pointer(csMax)), 0)
		freeMax()
		nox_xxx_aud_501960(925, (*C.nox_object_t)(p2), 0, 0)
		C.qword_5d4594_1567940 = C.uint64_t(nox_platform_get_ticks())
	}
}

type ankhEntry struct {
	Name   [25]uint16
	Class  byte
	Serial [25]byte
	Frame  uint32
}
type ankhHistory struct {
	Entries [64]ankhEntry
	Next    byte
}

func (h *ankhHistory) next() *ankhEntry {
	i := int(h.Next) % len(h.Entries)
	h.Next = byte((i + 1) % len(h.Entries))
	return &h.Entries[i]
}
func rememberAnkh(p *server.Player, id uint32) {
	for i, v := range p.Ankhs {
		if v == 0 {
			p.Ankhs[i] = id
			return
		}
	}
}
