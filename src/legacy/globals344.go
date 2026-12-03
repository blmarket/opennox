package legacy

/*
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

static int g344_call_drop(uintptr_t fn, int a1, uint32_t* a2, float2* a3) {
	return ((int (*)(int, uint32_t*, float2*))fn)(a1, a2, a3);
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

//export sub_4ED050
func sub_4ED050(a1, a2 C.int) {
	p1 := intPtr(a1)
	if memmap.Uint32(0x5D4594, 1568248) == 0 {
		cs, freeCs := alloc.CString("Crown")
		*memmap.PtrUint32(0x5D4594, 1568248) = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCs()
	}
	crownID := memmap.Uint32(0x5D4594, 1568248)
	for i := uintptr(ldU32(p1, 516)); i != 0; i = uintptr(ldU32(unsafe.Pointer(i), 512)) {
		pi := unsafe.Pointer(i)
		if uint32(ldU16(pi, 4)) == crownID {
			v4 := ldPtr(pi, 748)
			nox_xxx_dropCrown_4ED5E0(a1, C.int(i), (*C.int)(unsafe.Add(p1, 56)))
			stU32(v4, 4, uint32(a2))
		}
	}
}

//export sub_4ED0C0
func sub_4ED0C0(a1p, object *nox_object_t) {
	if a1p == nil || object == nil {
		return
	}
	p1 := unsafe.Pointer(a1p)
	po := unsafe.Pointer(object)
	a1 := C.int(uintptr(p1))
	v2 := C.int(1)
	v3 := ldU32(p1, 8)
	if v3&4 != 0 {
		v4 := ldPtr(p1, 748)
		if !noxflags.HasGame(4096) && ldU32(p1, 16)&0x8000 == 0x8000 && ldU32(po, 8)&0x13001000 != 0 {
			v2 = 0
		}
		if ldU32(po, 8)&0x10000000 != 0 && noxflags.HasGame(32) {
			pl := ldPtr(v4, 276)
			stU32(pl, 4, ldU32(pl, 4)&0xFFFFFFFE)
			if v2 == 1 {
				nox_xxx_netReportDequip_4D84C0(255, object)
			}
		}
		sub_53E430((*C.uint32_t)(p1), (*C.nox_object_t)(po), 0, v2)
		nox_xxx_playerDequipWeapon_53A140((*C.uint32_t)(p1), (*C.nox_object_t)(po), 0, v2)
		C.nox_xxx_netReportDrop_4D8B50(C.int(ldU8(ldPtr(v4, 276), 2064)), (*C.nox_object_t)(po))
		nox_xxx_protect_56FC50(C.int(ldU32(ldPtr(v4, 276), 4632)), object)
	} else if v3&2 != 0 {
		if ldU8(p1, 12)&0x10 != 0 && ldU32(po, 8)&0x10000000 != 0 && noxflags.HasGame(32) {
			C.nox_xxx_npcSetItemEquipFlags_4E4B20(a1, (*C.nox_object_t)(po), 0)
		}
		sub_53E430((*C.uint32_t)(p1), (*C.nox_object_t)(po), 1, 1)
		nox_xxx_playerDequipWeapon_53A140((*C.uint32_t)(p1), (*C.nox_object_t)(po), 1, 1)
	}
	v5 := ldPtr(po, 500)
	next := ldU32(po, 496)
	if v5 != nil {
		stU32(v5, 496, next)
	} else {
		stU32(p1, 504, next)
	}
	if next != 0 {
		stU32(unsafe.Pointer(uintptr(next)), 500, uint32(uintptr(v5)))
	}
	stU32(po, 492, 0)
	C.nox_xxx_unitClearOwner_4EC300((*C.nox_object_t)(po))
	if ldU8(p1, 8)&4 != 0 {
		v8 := ldPtr(p1, 748)
		total := uint32(0)
		for v7 := uintptr(ldU32(p1, 504)); v7 != 0; v7 = uintptr(ldU32(unsafe.Pointer(v7), 496)) {
			total += uint32(ldU8(unsafe.Pointer(v7), 488))
		}
		over := uint32(0)
		if total > uint32(ldU16(p1, 490)) {
			over = 1
		}
		stU32(ldPtr(v8, 276), 3656, over)
	}
}

//export nox_xxx_dropDefault_4ED290
func nox_xxx_dropDefault_4ED290(a1p, a2p *nox_object_t, a3 *C.float2) C.int {
	p1 := unsafe.Pointer(a1p)
	p2 := unsafe.Pointer(a2p)
	a1 := C.int(uintptr(p1))
	a2 := C.int(uintptr(p2))
	s := GetServer().S()
	if ldU32(p2, 492) != uint32(a1) {
		return 0
	}
	if ldU8(p1, 8)&4 != 0 && C.nox_xxx_ItemIsDroppable_53EBF0(a2) != 0 && C.sub_53EC80(a2, 1) != 0 {
		if ldU32(p1, 16)&0x8020 == 0 {
			cs, freeCs := alloc.CString("drop.c:CantDropThat")
			nox_xxx_netPriMsgToPlayer_4DA2C0(a1p, (*C.char)(unsafe.Pointer(cs)), 0)
			freeCs()
			nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(ldU32(p1, 36)))
		}
		return 0
	}
	sub_4ED0C0(a1p, a2p)
	C.nox_xxx_createAt_4DAA50((*C.nox_object_t)(p2), nil, a3.field_0, a3.field_4)
	if ldU32(p2, 8)&0x1000000 != 0 && nox_xxx_weaponInventoryEquipFlags_415820(a2p) == 4 {
		for v5 := uintptr(ldU32(p1, 504)); v5 != 0; v5 = uintptr(ldU32(unsafe.Pointer(v5), 496)) {
			pv5 := unsafe.Pointer(v5)
			if ldU32(pv5, 8)&0x1000000 != 0 && nox_xxx_weaponInventoryEquipFlags_415820((*nox_object_t)(pv5)) == 2 &&
				ldU32(pv5, 16)&0x100 == 0 && ldU8(ldPtr(pv5, 184*4), 2) != 0 {
				sub_4ED0C0(a1p, (*nox_object_t)(pv5))
				nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(pv5))
				break
			}
		}
	}
	if ldU32(p2, 8)&0x10000000 != 0 {
		v7 := ldPtr(p2, 748)
		v8 := int32(C.sub_4ECBD0(a2))
		v14 := ldU8(p2, 52)
		v13, freeV13 := alloc.Make([]byte{}, 10)
		stU32(unsafe.Pointer(&v13[0]), 2, ldU32(p1, 36))
		stU32(unsafe.Pointer(&v13[0]), 6, uint32(v8))
		C.nox_xxx_netInformTextMsg2_4DA180(7, (*C.uint8_t)(unsafe.Pointer(&v13[0])))
		freeV13()
		C.nox_xxx_netMarkMinimapForAll_4174B0(a2, 1)
		stU32(v7, 8, s.Frame())
		C.sub_4E82C0(C.uchar(v14), 2, C.char(v8), 0)
	}
	if memmap.Uint32(0x5D4594, 1568252) == 0 {
		cs, freeCs := alloc.CString("Glyph")
		*memmap.PtrUint32(0x5D4594, 1568252) = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCs()
	}
	if !noxflags.HasGame(2048) && !noxflags.HasGame(4096) &&
		ldU32(p2, 16)&0x80000 == 0 && ldU32(p2, 8)&0x10000000 == 0 &&
		uint32(ldU16(p2, 4)) != memmap.Uint32(0x5D4594, 1568252) {
		C.nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(p2), C.int(10*s.TickRate()))
	}
	C.nox_xxx_unitRaise_4E46F0((*C.nox_object_t)(p2), 0.0)
	if ldU8(p2, 8)&0x40 != 0 {
		nox_xxx_aud_501960(821, (*C.nox_object_t)(p2), 0, 0)
	}
	if ldU8(p2, 8)&2 != 0 {
		v10 := ldPtr(p2, 748)
		stU32(v10, 1360, 15)
		stU32(v10, 1440, ldU32(v10, 1440)|0x100)
	}
	if memmap.Uint32(0x5D4594, 1568256) == 0 {
		cs1, freeCs1 := alloc.CString("Torch")
		*memmap.PtrUint32(0x5D4594, 1568256) = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs1))))
		freeCs1()
		cs2, freeCs2 := alloc.CString("Lantern")
		*memmap.PtrUint32(0x5D4594, 1568244) = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs2))))
		freeCs2()
	}
	v12 := uint32(ldU16(p2, 4))
	if v12 == memmap.Uint32(0x5D4594, 1568256) || v12 == memmap.Uint32(0x5D4594, 1568244) {
		C.nox_xxx_spellBuffOff_4FF5B0((*C.nox_object_t)(p1), 15)
	}
	return 1
}

//export nox_GlyphDrop_4ED500
func nox_GlyphDrop_4ED500(a1, a2 C.int, a3 *C.float2) C.int {
	if nox_xxx_dropTrap_4ED580(a1, a2, a3) == 0 {
		return 0
	}
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	*(*C.float2)(unsafe.Add(ldPtr(p2, 692), 28)) = *a3
	v5, freeV5 := alloc.New(C.float2{})
	v5.field_0 = C.float(ldF32(p1, 56)) - a3.field_0
	v5.field_4 = C.float(ldF32(p1, 60)) - a3.field_4
	v3 := uint16(C.nox_xxx_math_509ED0(v5))
	freeV5()
	stU16(p2, 126, v3)
	stU16(p2, 124, v3)
	nox_xxx_aud_501960(825, (*C.nox_object_t)(p2), 0, 0)
	return 1
}

//export nox_xxx_dropTrap_4ED580
func nox_xxx_dropTrap_4ED580(a1, a2 C.int, a3 *C.float2) C.int {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	if nox_xxx_mapTileAllowTeleport_411A90(a3) != 0 {
		nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(ldU32(p1, 36)))
		return 0
	}
	if nox_xxx_dropDefault_4ED290((*nox_object_t)(p1), (*nox_object_t)(p2), a3) == 0 {
		return 0
	}
	C.nox_xxx_unitSetOwner_4EC290((*C.nox_object_t)(p1), (*C.nox_object_t)(p2))
	return 1
}

//export nox_xxx_dropCrown_4ED5E0
func nox_xxx_dropCrown_4ED5E0(a1, a2 C.int, a3 *C.int) C.int {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	s := GetServer().S()
	if noxflags.HasGame(16) && bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) {
		v4 := s.Frame()
		if ldU8(p2, 52) != 0 {
			v10 := ldPtr(p2, 748)
			v5 := p2
			for v6 := nox_xxx_getFirstPlayerUnit_4DA7C0(); v6 != nil; v6 = nox_xxx_getNextPlayerUnit_4DA7F0(v6) {
				pv6 := unsafe.Pointer(v6)
				v7 := ldPtr(pv6, 748)
				if C.nox_xxx_teamCompare2_419180(unsafe.Add(pv6, 48), C.uchar(ldU8(p2, 52))) != 0 && ldU32(v7, 264) < v4 {
					v4 = ldU32(v7, 264)
					v5 = pv6
				}
			}
			if v5 != nil && p1 != v5 {
				stU32(v10, 4, uint32(uintptr(v5)))
			}
		}
	}
	if nox_xxx_dropDefault_4ED290((*nox_object_t)(p1), (*nox_object_t)(p2), (*C.float2)(unsafe.Pointer(a3))) == 0 {
		return 0
	}
	C.nox_xxx_unitClearOwner_4EC300((*C.nox_object_t)(p2))
	C.nox_xxx_spellBuffOff_4FF5B0((*C.nox_object_t)(p1), 30)
	v11, freeV11 := alloc.Make([]byte{}, 10)
	stU32(unsafe.Pointer(&v11[0]), 2, ldU32(p1, 36))
	if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Add(p1, 48)))) != 0 {
		stU32(unsafe.Pointer(&v11[0]), 6, uint32(ldU8(p1, 52)))
	} else {
		stU32(unsafe.Pointer(&v11[0]), 6, 0)
	}
	C.nox_xxx_netInformTextMsg2_4DA180(11, (*C.uint8_t)(unsafe.Pointer(&v11[0])))
	freeV11()
	C.nox_xxx_netMarkMinimapForAll_4174B0(a2, 1)
	return 1
}

//export nox_xxx_dropTreasure_4ED710
func nox_xxx_dropTreasure_4ED710(a1, a2 C.int, a3 *C.int) C.int {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	if nox_xxx_dropDefault_4ED290((*nox_object_t)(p1), (*nox_object_t)(p2), (*C.float2)(unsafe.Pointer(a3))) == 0 {
		return 0
	}
	if ldU8(p1, 8)&4 != 0 && noxflags.HasGame(64) {
		v3 := ldPtr(p1, 748)
		pl := ldPtr(v3, 276)
		stU32(pl, 2152, ldU32(pl, 2152)-1)
		stU32(pl, 2156, uint32(C.nox_xxx_scavengerTreasureMax_4D1600()))
		C.nox_xxx_scavengerHuntReport_4D8CD0(a1)
		nox_xxx_aud_501960(308, (*C.nox_object_t)(p1), 0, 0)
	}
	return 1
}

//export nox_xxx_drop_4ED790
func nox_xxx_drop_4ED790(a1p, a2p *nox_object_t, a3 *C.float2) C.int {
	if a2p == nil {
		return 0
	}
	p1 := unsafe.Pointer(a1p)
	p2 := unsafe.Pointer(a2p)
	if noxflags.HasGame(0x2000) && !noxflags.HasGame(4096) && ldU32(p2, 8)&0x3001010 != 0 {
		stU32(p2, 16, ldU32(p2, 16)|0x40)
		C.nox_xxx_unit_511810((*C.nox_object_t)(p2))
	}
	if v4 := uintptr(ldU32(p2, 178*4)); v4 != 0 {
		return C.g344_call_drop(C.uintptr_t(v4), C.int(uintptr(p1)), (*C.uint32_t)(p2), a3)
	}
	return nox_xxx_dropDefault_4ED290(a1p, a2p, a3)
}

//export nox_xxx_drop_4ED810
func nox_xxx_drop_4ED810(a1, a2 C.int, a3 *C.float) C.int {
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	p3 := unsafe.Pointer(a3)
	v11, freeV11 := alloc.New(C.float4{})
	defer freeV11()
	v11.field_0 = C.float(ldF32(p1, 56))
	v11.field_4 = C.float(ldF32(p1, 60))
	v11.field_8 = C.float(ldF32(p3, 0))
	v11.field_C = C.float(ldF32(p3, 4))
	v6 := float64(v11.field_8) - float64(v11.field_0)
	v7 := float64(v11.field_C) - float64(v11.field_4)
	v12 := float32(v7)
	v8 := math.Sqrt(v7*float64(v12) + v6*v6)
	v13 := float32(v8)
	if v8 > 75.0 {
		v11.field_8 = C.float(v6*75.0/float64(v13) + float64(v11.field_0))
		v11.field_C = C.float(float64(v12)*75.0/float64(v13) + float64(v11.field_4))
	}
	if C.nox_xxx_mapTraceRay_535250(v11, nil, nil, 0) != 0 {
		if !noxflags.HasGame(16) {
			return nox_xxx_drop_4ED790((*nox_object_t)(p1), (*nox_object_t)(p2), (*C.float2)(unsafe.Pointer(&v11.field_8)))
		}
		v10 := memmap.Uint32(0x5D4594, 1568248)
		if v10 == 0 {
			cs, freeCs := alloc.CString("Crown")
			v10 = uint32(nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
			freeCs()
			*memmap.PtrUint32(0x5D4594, 1568248) = v10
		}
		if uint32(ldU16(p2, 4)) == v10 {
			return 0
		}
		return nox_xxx_drop_4ED790((*nox_object_t)(p1), (*nox_object_t)(p2), (*C.float2)(unsafe.Pointer(&v11.field_8)))
	}
	cs, freeCs := alloc.CString("drop.c:DropNotAllowed")
	nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), (*C.char)(unsafe.Pointer(cs)), 0)
	freeCs()
	nox_xxx_aud_501960(925, (*C.nox_object_t)(p1), 2, int32(ldU32(p1, 36)))
	return 0
}

//export nox_xxx_invForceDropItem_4ED930
func nox_xxx_invForceDropItem_4ED930(a1 C.int, a2 *C.uint32_t) C.int {
	p1 := intPtr(a1)
	v3, freeV3 := alloc.New(C.float2{})
	defer freeV3()
	sub_4ED970(50.0, (*C.float2)(unsafe.Add(p1, 56)), v3)
	return nox_xxx_drop_4ED790((*nox_object_t)(p1), (*nox_object_t)(unsafe.Pointer(a2)), v3)
}

//export sub_4ED970
func sub_4ED970(a1 C.float, a2, a3 *C.float2) *C.float2 {
	v9 := float32(a1) * 0.015625
	v10, freeV10 := alloc.New(C.float4{})
	defer freeV10()
	v10.field_0 = a2.field_0
	v10.field_4 = a2.field_4
	v11 := float32(nox_common_randomFloat_416030(-3.1415927, 3.1415927))
	curR := float32(a1)
	for v5 := 0; v5 < 64; v5++ {
		v6 := float64(v11) + 1.8849558
		v11 = float32(v6)
		v10.field_8 = C.float(math.Cos(v6)*float64(curR) + float64(a2.field_0))
		v10.field_C = C.float(math.Sin(float64(v11))*float64(curR) + float64(a2.field_4))
		if C.nox_xxx_mapTraceRay_535250(v10, nil, nil, 1) != 0 {
			a3.field_0 = v10.field_8
			a3.field_4 = v10.field_C
			return a3
		}
		curR -= v9
	}
	*a3 = *a2
	return a3
}

//export nox_xxx_dropAllItems_4EDA40
func nox_xxx_dropAllItems_4EDA40(a1 *C.uint32_t) *C.uint32_t {
	p1 := unsafe.Pointer(a1)
	a1i := C.int(uintptr(p1))
	v12 := float32(0.0)
	for v3 := uintptr(ldU32(p1, 126*4)); v3 != 0; v3 = uintptr(ldU32(unsafe.Pointer(v3), 496)) {
		if C.nox_xxx_unitDropCheckSome_4EDCD0(a1i, C.int(v3)) != 0 && float64(ldF32(unsafe.Pointer(v3), 176)) > float64(v12) {
			v12 = ldF32(unsafe.Pointer(v3), 176)
		}
	}
	v2 := int32(0)
	v6 := int32(-1)
	v15 := int32(0)
	v7 := int32(3)
	v20 := int32(0)
	v21 := int32(-1)
	v14 := int32(0)
	v16 := false
	v13 := v12 + v12 + 6.0
	v22, freeV22 := alloc.New(C.float4{})
	defer freeV22()
	v22.field_0 = C.float(ldF32(p1, 14*4))
	v22.field_4 = C.float(ldF32(p1, 15*4))

	v23 := uintptr(ldU32(p1, 126*4))
	if v23 == 0 {
		return nil
	}
	var res uintptr = v23
	for {
		v19 := uintptr(ldU32(unsafe.Pointer(v23), 124*4))
		v8 := false
		if C.nox_xxx_unitDropCheckSome_4EDCD0(a1i, C.int(v23)) == 0 {
			v8 = true
		} else {
			v17 := false
			v18 := v7 - 1
			for {
				v22.field_8 = C.float(float64(v20)*float64(v13) + float64(ldF32(p1, 56)))
				v22.field_C = C.float(float64(ldF32(p1, 60)) - float64(v21)*float64(v13))
				v22.field_8 = C.float(nox_common_randomFloat_416030(-3.0, 3.0)) + v22.field_8
				v22.field_C = C.float(nox_common_randomFloat_416030(-3.0, 3.0)) + v22.field_C
				if C.nox_xxx_mapTraceRay_535250(v22, nil, nil, 1) != 0 {
					nox_xxx_drop_4ED790((*nox_object_t)(p1), (*nox_object_t)(unsafe.Pointer(v23)), (*C.float2)(unsafe.Pointer(&v22.field_8)))
					v8 = true
					v16 = true
					v17 = true
				} else {
					v8 = v17
				}
				res = uintptr(v18)
				stepDir := func(dir int32) {
					switch dir {
					case 0:
						v2++
						v20 = v2
					case 1:
						v6++
						v21 = v6
					case 2:
						v2--
						v20 = v2
					case 3:
						v6--
						v21 = v6
					}
				}
				if v14 != v18 {
					v14++
					stepDir(v15)
				} else if v15 != 3 && v18 != 0 {
					v15++
					v14 = 1
					stepDir(v15)
				} else {
					if !v16 {
						break
					}
					v7 += 2
					v18 += 2
					v2 = 1 - v7/2
					v20 = v2
					v14 = 1
					v6 = v7 / -2
					v21 = v6
					v15 = 0
					v16 = false
				}
				if v8 {
					break
				}
			}
		}
		if !v8 {
			break
		}
		res = v19
		v23 = v19
		if v19 == 0 {
			return nil
		}
	}
	for v10 := v23; v10 != 0; {
		v11 := uintptr(ldU32(unsafe.Pointer(v10), 124*4))
		chk := C.nox_xxx_unitDropCheckSome_4EDCD0(a1i, C.int(v10))
		res = uintptr(chk)
		if chk != 0 {
			res = uintptr(nox_xxx_drop_4ED790((*nox_object_t)(p1), (*nox_object_t)(unsafe.Pointer(v10)), (*C.float2)(unsafe.Add(p1, 56))))
		}
		v10 = v11
	}
	return (*C.uint32_t)(unsafe.Pointer(res))
}

//export sub_4EDDE0
func sub_4EDDE0(a1 C.int, a2 *C.uint32_t, a3 *C.int) C.int {
	p1 := intPtr(a1)
	p2 := unsafe.Pointer(a2)
	if nox_xxx_dropDefault_4ED290((*nox_object_t)(p1), (*nox_object_t)(p2), (*C.float2)(unsafe.Pointer(a3))) == 0 {
		return 0
	}
	nox_xxx_aud_501960(833, (*C.nox_object_t)(p2), 0, 0)
	if !noxflags.HasGame(2048) && !noxflags.HasGame(4096) {
		C.nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(p2), C.int(25*GetServer().S().TickRate()))
	}
	return 1
}

//export nox_xxx_dropFood_4EDE50
func nox_xxx_dropFood_4EDE50(a1, a2 C.int, a3 *C.int) C.int {
	if a1 == 0 || a2 == 0 || a3 == nil {
		return 0
	}
	p1 := intPtr(a1)
	p2 := intPtr(a2)
	v3 := nox_xxx_dropDefault_4ED290((*nox_object_t)(p1), (*nox_object_t)(p2), (*C.float2)(unsafe.Pointer(a3)))
	if v3 != 0 {
		if !noxflags.HasGame(2048) {
			C.nox_xxx_unitSetDecayTime_511660((*C.nox_object_t)(p2), C.int(25*GetServer().S().TickRate()))
		}
		off := uintptr(205704)
		if memmap.Uint16(0x587000, 205710) != 0 {
			for {
				if ldU32(p2, 12)&memmap.Uint32(0x587000, off) != 0 || ldU16(p2, 24)&memmap.Uint16(0x587000, off+4) != 0 {
					nox_xxx_aud_501960(int32(memmap.Uint16(0x587000, off+6)), (*C.nox_object_t)(p1), 0, 0)
					break
				}
				off += 8
				if memmap.Uint16(0x587000, off+6) == 0 {
					break
				}
			}
		}
	}
	return v3
}
