package legacy

/*
#include "GAME1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "common__net_list.h"

extern uint32_t dword_5d4594_1565516;
extern uint32_t dword_5d4594_2649712;
extern uint64_t qword_5d4594_1567940;

static uintptr_t g340_fn_4FAB20(void) { return (uintptr_t)nox_xxx_updatePlayerMonsterBot_4FAB20; }
static void* g340_fn_4F8100(void) { return (void*)nox_xxx_updatePlayer_4F8100; }
static void* g340_fn_4E8340(void) { return (void*)nox_xxx_fnFindCloseDoors_4E8340; }
static void g340_call_v5(uintptr_t fn, int a, int b, int c, int d, int e) {
	((void (*)(int, int, int, int, int))fn)(a, b, c, d, e);
}
*/
import "C"
import (
	"strings"
	"unsafe"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_netImportant_4E5770
func nox_xxx_netImportant_4E5770(a1 C.uchar, a2 C.int) {
	s := GetServer().S()
	idx := uint32(a1)
	v2 := uint32(1) << idx
	v15 := true
	v14 := int32(0)
	v3 := unsafe.Pointer(C.nox_common_playerInfoFromNum_417090(C.int(idx)))
	sendFn := func(buf unsafe.Pointer, sz int) int32 {
		if idx == 31 {
			return int32(C.nox_netlist_addToMsgListCli_40EBC0(C.int(idx), a2, (*C.uchar)(buf), C.int(sz)))
		}
		return int32(C.nox_netlist_clientSendWrap_40ECA0(C.int(idx), a2, (*C.uchar)(buf), C.int(sz)))
	}
	if v3 == nil || !noxflags.HasGame(1) || uint8(AsPlayerP(v3).Field3680)&0x10 != 0 {
		for v4 := (*C.nox_important_msg_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1565516))); v4 != nil; {
			v17 := v4.prev
			v5 := uintptr(v4.field_404)
			if v5 != 0 && uint8(AsObjectP(unsafe.Pointer(v5)).ObjFlags)&0x20 != 0 {
				v4.field_404 = 0
			}
			if v2&uint32(v4.acked) != 0 {
				v4 = v17
				continue
			}
			v6 := int8(v4.target)
			if v6 != -1 {
				if v6 >= 0 {
					if uint32(v6) != idx {
						v4 = v17
						continue
					}
				} else if idx == uint32(v6&0x7F) {
					v4 = v17
					continue
				}
			}
			v7 := uintptr(v4.field_404)
			if (v7 != 0 && v2&AsObjectP(unsafe.Pointer(v7)).Field37 == 0) || (v4.field_180 != 0 && v2&uint32(C.dword_5d4594_2649712) == 0) {
				sub_4E54D0(C.int(v2), v4, C.int(idx))
				return
			}
			if v2&uint32(v4.sent) != 0 {
				v8 := uint8(v4.timeout[idx])
				if v8 != 0 {
					v4.timeout[idx] = C.uint8_t(v8 - 1)
					v4 = v17
					continue
				}
				if v14 >= int32(memmap.Uint8(0x5D4594, uintptr(1565124+12*idx))) {
					v4 = v17
					continue
				}
				v4.sent &^= C.uint32_t(v2)
				v4.retries++
				v14++
			}
			if v15 {
				if a2 != 0 && idx != 31 {
					v12, freeV12 := alloc.New(byte(0))
					*v12 = 0xaa
					ok := sendFn(unsafe.Pointer(v12), 1)
					freeV12()
					if ok == 0 {
						return
					}
				} else {
					v18, freeV18 := alloc.New(framePacket{})
					v18.Op = 0xaa
					v18.Frame.set(s.Frame())
					ok := sendFn(unsafe.Pointer(v18), 5)
					freeV18()
					if ok == 0 {
						return
					}
				}
				v15 = false
			}
			var v11 int32
			if v4.has_seq == 0 {
				v11 = sendFn(unsafe.Pointer(&v4.data[0]), int(v4.size))
			} else {
				*memmap.PtrUint8(0x5D4594, 1564964) = 0xCC
				seqVal := uint16(v4.seq[idx])
				*memmap.PtrUint16(0x5D4594, 1564965) = seqVal
				*memmap.PtrUint8(0x5D4594, 1564967) = uint8(v4.size)
				sz := int(v4.size)
				copy(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1564968)), sz), unsafe.Slice((*byte)(unsafe.Pointer(&v4.data[0])), sz))
				v11 = sendFn(memmap.PtrOff(0x5D4594, 1564964), sz+4)
			}
			if v11 != 0 {
				v4.sent |= C.uint32_t(v2)
				v4.timeout[idx] = C.uint8_t(s.TickRate() * uint32(memmap.Uint8(0x5D4594, uintptr(1565125+12*idx))) / uint32(C.nox_xxx_rateGet_40A6C0()))
				v4.sent_frame[idx] = C.uint32_t(s.Frame())
				if noxflags.HasEngine(noxflags.EngineReplayRead) {
					sub_4E54D0(C.int(v2), v4, C.int(idx))
				}
			}
			v4 = v17
		}
		if noxflags.HasGame(1) && s.Frame()%(s.TickRate()*uint32(memmap.Uint8(0x5D4594, uintptr(1565125+12*idx)))) == 0 {
			nox_xxx_importantCheckRate2_4E5670(a1)
		}
	}
}

//export nox_xxx_playerRemoveSpawnedStuff_4E5AD0
func nox_xxx_playerRemoveSpawnedStuff_4E5AD0(a1p *nox_object_t) {
	p1 := unsafe.Pointer(a1p)
	a1 := C.int(uintptr(p1))
	if uint8(AsObjectP(p1).ObjClass)&4 != 0 {
		v1 := uint8(asPlayerUpdate(AsObjectP(p1).UpdateData).Player.PlayerClass())
		if v1 == 1 {
			sub_4E5F40(a1)
		} else if v1 == 2 {
			sub_4E5FC0(a1)
		}
	}
	for v2 := uintptr(unsafe.Pointer(AsObjectP(p1).Field129)); v2 != 0; {
		p2 := unsafe.Pointer(v2)
		v3 := uintptr(unsafe.Pointer(AsObjectP(p2).Field128))
		if uint8(AsObjectP(p2).ObjClass)&1 != 0 || sub_4E3B80(int(AsObjectP(p2).TypeInd)) == 0 {
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p2))
		}
		v2 = v3
	}
}

//export sub_4E5F40
func sub_4E5F40(a1 C.int) C.int {
	if memmap.Uint32(0x5D4594, 1565600) == 0 {
		cs, freeCs := alloc.CString("Glyph")
		*memmap.PtrUint32(0x5D4594, 1565600) = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCs()
	}
	p1 := (*nox_object_t)(intPtr(a1))
	glyphID := memmap.Uint32(0x5D4594, 1565600)
	res := nox_server_getFirstObject_4DA790()
	for i := res; res != nil; i = res {
		pi := unsafe.Pointer(i)
		if nox_xxx_unitHasThatParent_4EC4F0((*nox_object_t)(pi), p1) != 0 && uint32(AsObjectP(pi).TypeInd) == glyphID && uint8(AsObjectP(pi).ObjFlags)&0x20 == 0 {
			C.nox_xxx_netSendPointFx_522FF0(C.char(-127), (*C.float2)(unsafe.Pointer(&AsObjectP(pi).PosVec)))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(pi))
		}
		res = nox_server_getNextObject_4DA7A0(i)
	}
	return C.int(uintptr(unsafe.Pointer(res)))
}

//export sub_4E5FC0
func sub_4E5FC0(a1 C.int) {
	p1 := intPtr(a1)
	for v1 := uintptr(unsafe.Pointer(AsObjectP(p1).Field129)); v1 != 0; {
		pv1 := unsafe.Pointer(v1)
		v2 := uintptr(unsafe.Pointer(AsObjectP(pv1).Field128))
		if nox_xxx_creatureIsMonitored_500CC0((*nox_object_t)(p1), (*nox_object_t)(pv1)) != 0 {
			for v3 := nox_xxx_inventoryGetFirst_4E7980(C.int(v1)); v3 != 0; {
				v4 := nox_xxx_inventoryGetNext_4E7990(v3)
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(intPtr(v3)))
				v3 = v4
			}
			C.nox_xxx_netSendPointFx_522FF0(C.char(-127), (*C.float2)(unsafe.Pointer(&AsObjectP(pv1).PosVec)))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(pv1))
		}
		v1 = v2
	}
}

//export nox_xxx_playerLeaveObserver_0_4E6AA0
func nox_xxx_playerLeaveObserver_0_4E6AA0(pl *C.nox_playerInfo) {
	if pl == nil {
		return
	}
	p := unsafe.Pointer(pl)
	v1 := unsafe.Pointer(AsPlayerP(p).PlayerUnit)
	if v1 == nil {
		return
	}
	if uintptr(uint32(uintptr(AsObjectP(v1).Update))) == uintptr(C.g340_fn_4FAB20()) {
		return
	}
	C.nox_xxx_playerUnsetStatus_417530(pl, 289)
	C.nox_xxx_spellBuffOff_4FF5B0((*C.nox_object_t)(v1), 0)
	AsObjectP(v1).Update = C.g340_fn_4F8100()
	AsObjectP(v1).ObjFlags = object.Flags(uint32(AsObjectP(v1).ObjFlags) & 0xFFFFFFBF)
	C.nox_xxx_monsterMarkUpdate_4E8020((*C.nox_object_t)(unsafe.Pointer(AsPlayerP(p).PlayerUnit)))
	if noxflags.HasGame(16) && bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) {
		team := unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(uint8(AsObjectP(unsafe.Pointer(AsPlayerP(p).PlayerUnit)).TeamVal.ID))))
		v3 := u32Ptr(asTeamP(team).Field76)
		if v3 != nil && AsObjectP(v3).InvHolder == nil {
			C.sub_4F3400(C.int(uintptr(unsafe.Pointer(AsPlayerP(p).PlayerUnit))), C.int(uintptr(v3)), 1)
		}
	}
	if noxflags.HasGame(49152) && C.sub_509D80(C.int(uintptr(p))) == 0 {
		C.sub_509C30(pl)
	}
	if noxflags.HasGame(4096) {
		for i := nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = nox_xxx_getNextPlayerUnit_4DA7F0(i) {
			pi := unsafe.Pointer(i)
			if asPlayerUpdate(AsObjectP(pi).UpdateData).Player.Field4792 == 1 {
				C.nox_xxx_netReportEnchant_4D8F90(C.int(AsPlayerP(p).PlayerInd), (*C.uint32_t)(pi))
			}
		}
	}
}

//export nox_xxx_spawnSomeBarrel_4E7470
func nox_xxx_spawnSomeBarrel_4E7470(a1, a2 C.int) {
	v2 := C.GoString(C.nox_xxx_getUnitName_4E39D0((*C.nox_object_t)(intPtr(a1))))
	off := uintptr(203080)
	if !strings.HasPrefix(v2, "Barrel") {
		off = 203240
	}
	v4 := int32(nox_common_randomInt_415FA0(0, 99))
	v5 := uintptr(0)
	if memmap.Uint32(0x587000, off) != 0 {
		for {
			if int32(memmap.Uint32(0x587000, off+12*v5+8)) > v4 {
				break
			}
			v8 := memmap.Uint32(0x587000, off+12*v5+12)
			v5++
			if v8 == 0 {
				break
			}
		}
	}
	entryOff := off + 12*v5
	namePtr := uintptr(memmap.Uint32(0x587000, entryOff))
	if namePtr != 0 {
		a3, freeA3 := alloc.New(C.float2{})
		defer freeA3()
		for i := int32(0); i < int32(memmap.Uint32(0x587000, entryOff+4)); i++ {
			v12 := C.nox_xxx_newObjectByTypeID_4E3810((*C.char)(unsafe.Pointer(uintptr(memmap.Uint32(0x587000, entryOff)))))
			if v12 != nil {
				sub_4ED970(35.0, (*C.float2)(intPtr(a2)), a3)
				C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(unsafe.Pointer(v12)), nil, a3.field_0, a3.field_4)
			}
		}
	}
}

//export nox_xxx_collidePlayer_4E8460
func nox_xxx_collidePlayer_4E8460(a1, a2 C.int) {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	if C.nox_common_playerIsAbilityActive_4FC250((*C.nox_object_t)(p1), 1) != 0 {
		doCharge := false
		if a2 == 0 {
			doCharge = true
		} else {
			v2 := uint32(AsObjectP(p2).ObjClass)
			skip := false
			if v2&6 == 0 || (*(*uint16)(unsafe.Pointer(AsObjectP(p2).HealthData)) == 0 && AsObjectP(p2).HealthData.Max != 0) {
				if v2&0x400000 == 0 && int8(uint8(AsObjectP(p2).ObjFlags)) >= 0 && float64(AsObjectP(p2).Mass) <= float64(AsObjectP(p1).Mass) {
					skip = true
				}
			}
			if !skip {
				if v2&0x80 == 0 {
					if uint8(AsObjectP(p2).ObjFlags)&9 == 0 && v2&1 == 0 {
						doCharge = true
					}
				} else if (*server.DoorUpdateData)(AsObjectP(p2).UpdateData).Lock != 0 {
					doCharge = true
				}
			}
		}
		if doCharge {
			C.nox_xxx_playerSetState_4FA020((*C.nox_object_t)(p1), 13)
			C.nox_xxx_earthquakeSend_4D9110((*C.float)(unsafe.Pointer(&AsObjectP(p1).PosVec.X)), 10)
			sub_4FC300((*nox_object_t)(p1), 1)
			doPain := true
			if a2 != 0 {
				v4 := int32(nox_float2int(C.float(float32(s.Balance.Float("BerserkerDamage")))))
				if uint32(AsObjectP(p2).ObjClass)&0x400000 == 0 {
					sub_4E86E0(a1, (*C.float)(p2))
				}
				v5 := C.nox_xxx_findParentChainPlayer_4EC580((*C.nox_object_t)(p1))
				C.g340_call_v5(C.uintptr_t(uint32(uintptr(AsObjectP(p2).Damage))), a2, C.int(uintptr(unsafe.Pointer(v5))), a1, C.int(v4), 2)
				if uint32(AsObjectP(p2).ObjClass)&0x20006 != 0 {
					C.nox_xxx_unitMove_4E7010((*C.nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PrevPos)))
					doPain = false
				} else {
					v6 := int16(nox_float2int(C.float(float32(s.Balance.Float("BerserkerStunDuration")))))
					C.nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(p1), 5, C.short(v6), 5)
				}
			} else {
				v7 := u32Ptr(asPlayerUpdate(AsObjectP(p1).UpdateData).Field74)
				if v7 != nil && nox_xxx_wallFlags(int((*server.Wall)(v7).Tile1))&5 == 0 {
					C.nox_xxx_unitMove_4E7010((*C.nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PrevPos)))
					doPain = false
				} else {
					nox_xxx_aud_501960(171, (*C.nox_object_t)(p1), 0, 0)
					v8 := int16(nox_float2int(C.float(float32(s.Balance.Float("BerserkerStunDuration")))))
					C.nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(p1), 5, C.short(v8), 5)
					v15 := nox_float2int(C.float(float32(float64(AsObjectP(p1).NewPos.Y) * 0.043478262)))
					v9 := nox_float2int(C.float(float32(float64(AsObjectP(p1).NewPos.X) * 0.043478262)))
					C.nox_xxx_damageToMap_534BC0(v9, v15, 100, 2, (*C.nox_object_t)(p1))
				}
			}
			if doPain {
				v19 := float32(s.Balance.Float("BerserkerPainRatio") * float64(*(*uint16)(unsafe.Pointer(AsObjectP(p1).HealthData))))
				v10 := int32(nox_float2int(C.float(v19)))
				if v10 < 1 {
					v10 = 1
				}
				C.nox_xxx_unitDamageClear_4EE5E0((*C.nox_object_t)(p1), C.int(v10))
				C.nox_xxx_unitMove_4E7010((*C.nox_object_t)(p1), (*C.float2)(unsafe.Pointer(&AsObjectP(p1).PrevPos)))
			}
		}
	}
	if a2 != 0 && uint8(AsObjectP(p2).ObjClass)&4 != 0 && uint32(AsObjectP(p2).ObjFlags)&0x8000 == 0 {
		if nox_xxx_testUnitBuffs_4FF350((*nox_object_t)(p1), 16) != 0 {
			if uint32(C.nox_xxx_unitGetBuffTimer_4FF550((*C.nox_object_t)(p1), 16)) < 14*s.TickRate() {
				v12 := C.nox_xxx_buffGetPower_4FF570((*C.nox_object_t)(p1), 16)
				C.nox_xxx_buffApplyTo_4FF380((*C.nox_object_t)(p2), 16, C.short(15*uint16(s.TickRate())), C.char(v12))
				C.nox_xxx_spellBuffOff_4FF5B0((*C.nox_object_t)(p1), 16)
			}
		}
	}
}

//export nox_xxx_collideDoor_4E8AC0
func nox_xxx_collideDoor_4E8AC0(a2, a3 C.int) {
	p2 := intPtr(a2)
	p3 := intPtr(a3)
	s := GetServer().S()
	v3 := AsObjectP(p2).UpdateData
	if a3 == 0 || (*server.DoorUpdateData)(v3).Angle != (*server.DoorUpdateData)(v3).TargetAngle {
		return
	}
	v4 := C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(p2).ObjOwner))))
	if v4 != 0 {
		if AsObjectP(p2).Field34 <= s.Frame() {
			AsObjectP(p2).ObjOwner = nil
		} else if v4 != a3 {
			if uint64(nox_platform_get_ticks())-uint64(C.qword_5d4594_1567940) <= 0x5DC {
				return
			}
			if uint8(AsObjectP(p2).ObjSubClass)&4 != 0 {
				nox_xxx_aud_501960(244, (*C.nox_object_t)(p2), 0, 0)
				cs, freeCs := alloc.CString("objcoll.c:GateLockedMagic")
				nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p3), (*C.char)(unsafe.Pointer(cs)), 0)
				freeCs()
			} else {
				nox_xxx_aud_501960(240, (*C.nox_object_t)(p2), 0, 0)
				cs, freeCs := alloc.CString("objcoll.c:DoorLockedMagic")
				nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p3), (*C.char)(unsafe.Pointer(cs)), 0)
				freeCs()
			}
			C.qword_5d4594_1567940 = C.uint64_t(nox_platform_get_ticks())
			return
		}
	}
	v6 := (*server.DoorUpdateData)(v3).Lock
	if v6 == 0 {
		return
	}
	if v6 == 5 {
		if uint64(nox_platform_get_ticks())-uint64(C.qword_5d4594_1567940) <= 0x5DC {
			return
		}
		if uint8(AsObjectP(p2).ObjSubClass)&4 != 0 {
			nox_xxx_aud_501960(244, (*C.nox_object_t)(p2), 0, 0)
			cs, freeCs := alloc.CString("objcoll.c:GateLockedMechanism")
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p3), (*C.char)(unsafe.Pointer(cs)), 0)
			freeCs()
		} else {
			nox_xxx_aud_501960(240, (*C.nox_object_t)(p2), 0, 0)
			cs, freeCs := alloc.CString("objcoll.c:DoorLockedMechanism")
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p3), (*C.char)(unsafe.Pointer(cs)), 0)
			freeCs()
		}
		C.qword_5d4594_1567940 = C.uint64_t(nox_platform_get_ticks())
		return
	}
	v8 := nox_xxx_doorGetSomeKey_4E8910((*nox_object_t)(p3), (*nox_object_t)(p2))
	if v8 == nil {
		if uint64(nox_platform_get_ticks())-uint64(C.qword_5d4594_1567940) <= 0x5DC {
			return
		}
		if uint8(AsObjectP(p2).ObjSubClass)&4 != 0 {
			nox_xxx_aud_501960(244, (*C.nox_object_t)(p2), 0, 0)
			cs, freeCs := alloc.CString("objcoll.c:GateLockedKey")
			sub_4FADD0(a3, (*C.char)(unsafe.Pointer(cs)), C.char((*server.DoorUpdateData)(v3).Lock))
			freeCs()
		} else {
			nox_xxx_aud_501960(240, (*C.nox_object_t)(p2), 0, 0)
			cs, freeCs := alloc.CString("objcoll.c:DoorLockedKey")
			sub_4FADD0(a3, (*C.char)(unsafe.Pointer(cs)), C.char((*server.DoorUpdateData)(v3).Lock))
			freeCs()
		}
		C.qword_5d4594_1567940 = C.uint64_t(nox_platform_get_ticks())
		return
	}
	v9 := int32(uint32((*server.DoorUpdateData)(v3).GridX))
	v10 := int32(uint32((*server.DoorUpdateData)(v3).GridY))
	(*server.DoorUpdateData)(v3).Lock = 0
	v11 := (*server.DoorUpdateData)(v3).TargetAngle
	a1r, freeA1r := alloc.New(C.float4{})
	defer freeA1r()
	v12 := float64(23 * v9)
	a1r.field_0 = C.float(v12 - 34.0)
	v13 := float64(23 * v10)
	v20 := float32(v13)
	a1r.field_4 = C.float(v13 - 34.0)
	a1r.field_8 = C.float(v12 + 34.0)
	a1r.field_C = C.float(float64(v20) + 34.0)
	a3a, freeA3a := alloc.New(ntype.Point32{})
	defer freeA3a()
	switch v11 {
	case 0:
		a3a.X = v9 - 1
		a3a.Y = v10 - 1
	case 8:
		a3a.X = v9 + 1
		a3a.Y = v10 - 1
	case 16:
		a3a.X = v9 + 1
		a3a.Y = v10 + 1
	case 24:
		a3a.X = v9 - 1
		a3a.Y = v10 + 1
	}
	if noxflags.HasGame(4096) {
		sub_4E8390(a2)
		C.sub_4D71E0(C.int(s.Frame()))
	}
	C.nox_xxx_getUnitsInRect_517C10(a1r, C.g340_fn_4E8340(), unsafe.Pointer(a3a))
	nox_xxx_aud_501960(234, (*C.nox_object_t)(p2), 0, 0)
	pv8 := unsafe.Pointer(v8)
	v16 := unsafe.Pointer(AsObjectP(pv8).InvHolder)
	if v16 != nil && p3 != v16 && uint8(AsObjectP(v16).ObjClass)&4 != 0 && noxflags.HasGame(4096) && C.sub_4D72C0() == 1 {
		cs, freeCs := alloc.CString("GeneralPrint:KeyShared1")
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(v16), (*C.char)(unsafe.Pointer(cs)), 0)
		freeCs()
	}
	nox_xxx_delayedDeleteObject_4E5CC0(v8)
}

//export sub_4E8E60
func sub_4E8E60() C.int {
	s := GetServer().S()
	v0 := int32(nox_float2int(C.float(float32(s.Balance.Float("QuestExitTimerStart")))))
	v1 := int32(0)
	v14 := v0
	v2 := v0
	v13 := int32(0)
	if C.sub_40A220() != 0 {
		v3 := int32(C.sub_40A230())
		v0 = v3 / 1000
		v14 = v0
		v2 = v0
	}
	v6 := nox_xxx_getFirstPlayerUnit_4DA7C0()
	if v6 == nil {
		return C.sub_40A1F0(0)
	}
	for v6 != nil {
		v7 := AsObjectP(unsafe.Pointer(v6)).UpdateData
		if asPlayerUpdate(v7).Player.Field4792 == 1 {
			v1++
			if asPlayerUpdate(v7).Field78 != 0 {
				v13++
			}
		}
		v6 = nox_xxx_getNextPlayerUnit_4DA7F0(v6)
	}
	if v1 == 0 {
		return C.sub_40A1F0(0)
	}
	v12 := float32(float64(v13) / float64(v1) * float64(v14))
	v9 := int32(nox_float2int(C.float(v12)))
	v10 := v0 - v9
	var res C.int
	needStart := false
	if v10 < v0 {
		v0 -= v9
		if v2 != v10 {
			needStart = true
		}
	}
	if !needStart {
		res = C.sub_40A300()
		if res == 0 {
			needStart = true
		}
	}
	if needStart {
		cs, freeCs := alloc.CString("objcoll.c:ExitCountdown")
		nox_xxx_servStartCountdown_40A2A0(int(v0), (*C.char)(unsafe.Pointer(cs)))
		freeCs()
		res = nox_xxx_netGauntlet_4D9E70(255)
	}
	return res
}
