package legacy

/*
#include "defs.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_spellBlink1_530380
func nox_xxx_spellBlink1_530380(a1 *C.int) C.int {
	p := unsafe.Pointer(a1)
	s := GetServer().S()
	v1 := uintptr(ldU32(p, 12*4))
	if v1 == 0 {
		return 1
	}
	if ldU32(unsafe.Pointer(v1), 16)&0x8020 != 0 {
		return 1
	}
	if ldU32(p, 17*4)-1 != s.Frame() {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v1)), 14) != 0 {
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 12*4)))), 0, 0)
		return 1
	}
	v13, freeV13 := alloc.New(C.float2{})
	defer freeV13()
	if noxflags.HasGame(noxflags.GameFlag(4096)) && ldU8(unsafe.Pointer(uintptr(ldU32(p, 12*4))), 8)&4 != 0 {
		v3 := uintptr(ldU32(p, 12*4))
		v4 := uintptr(ldU32(unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v3), 748))), 308))
		if v4 != 0 {
			C.sub_4ED970(60.0, (*C.float2)(unsafe.Pointer(v4+7*8)), v13)
		} else {
			nox_xxx_mapFindPlayerStart_4F7AB0(v13, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 12*4)))))
		}
	} else if nox_xxx_waypoint_579F00(v13, (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 12*4))))) == 0 {
		nox_xxx_mapFindPlayerStart_4F7AB0(v13, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 12*4)))))
	}
	u12 := uintptr(ldU32(p, 12*4))
	nox_xxx_spellTeleportCreateWake_530560(C.int(u12), (*C.int)(unsafe.Pointer(u12+56)), (*C.uint32_t)(unsafe.Pointer(v13)))
	C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(uintptr(ldU32(p, 12*4))+56)))
	v5 := nox_xxx_spellGetAud44_424800(int(ldU32(p, 4)), 0)
	nox_xxx_aud_501960(int32(v5), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 12*4)))), 0, 0)
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 12*4)))), 0) == 0 {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(uintptr(ldU32(p, 12*4))+56)))
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), v13)
	}
	nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(uintptr(ldU32(p, 12*4)))), &v13.field_0)
	v6 := C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 12*4)))), 0) == 0
	v7 := uintptr(ldU32(p, 12*4))
	var v10 uintptr
	var v11, v12 int32
	if v6 {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(v7+56)))
		v12 = 0
		v11 = 0
		v10 = uintptr(ldU32(p, 12*4))
	} else {
		if ldU8(unsafe.Pointer(v7), 8)&4 == 0 {
			sub_4E7540((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 12*4)))))
			return 1
		}
		v12 = int32(ldU32(unsafe.Pointer(v7), 36))
		v11 = 2
		v10 = uintptr(ldU32(p, 12*4))
	}
	v8 := nox_xxx_spellGetAud44_424800(int(ldU32(p, 4)), 0)
	nox_xxx_aud_501960(int32(v8), (*C.nox_object_t)(unsafe.Pointer(v10)), int(v11), v12)
	sub_4E7540((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 12*4)))))
	return 1
}

//export nox_xxx_spellTeleportCreateWake_530560
func nox_xxx_spellTeleportCreateWake_530560(a1 C.int, a2 *C.int, a3 *C.uint32_t) *C.uint32_t {
	v3 := int(memmap.Uint32(0x5D4594, 2487916))
	if v3 == 0 {
		v3 = GetServer().S().Types.IndByID("TeleportWake")
		*memmap.PtrUint32(0x5D4594, 2487916) = uint32(v3)
	}
	v5 := nox_xxx_newObjectWithTypeInd_4E3450(v3)
	if v5 == nil {
		return nil
	}
	p5 := unsafe.Pointer(v5)
	v6 := unsafe.Pointer(uintptr(ldU32(p5, 175*4)))
	pa3 := unsafe.Pointer(a3)
	stU32(v6, 0, ldU32(pa3, 0))
	stU32(v6, 4, ldU32(pa3, 4))
	pa2 := unsafe.Pointer(a2)
	nox_xxx_createAt_4DAA50(v5, (*nox_object_t)(unsafe.Pointer(uintptr(uint32(a1)))), C.float(ldF32(pa2, 0)), C.float(ldF32(pa2, 4)))
	s := GetServer().S()
	res := s.Frame() + s.TickRate()
	stU32(p5, 34*4, res)
	return (*C.uint32_t)(unsafe.Pointer(uintptr(res)))
}

//export sub_5305D0
func sub_5305D0(a1 *C.uint32_t) C.int {
	p := unsafe.Pointer(a1)
	v1 := uintptr(ldU32(p, 12))
	if ldU8(unsafe.Pointer(v1), 8)&4 != 0 {
		v2 := uintptr(ldU32(unsafe.Pointer(v1), 748))
		if v2 == 0 || ldU32(unsafe.Pointer(v2+uintptr(4*int32(ldU32(p, 4))-372)), 0) == 0 {
			return 1
		}
	}
	s := GetServer().S()
	if noxflags.HasGame(noxflags.GameFlag(2048)) {
		v4 := float32(s.Balance.FloatInd("TeleportDelay", int(ldU32(p, 8))-1))
		stU32(p, 68, s.Frame()+uint32(int32(v4)))
	} else {
		stU32(p, 68, s.Frame()+1)
	}
	return 0
}

//export sub_530650
func sub_530650(a1 *C.int) C.int {
	p := unsafe.Pointer(a1)
	s := GetServer().S()
	v1 := uintptr(ldU32(p, 12))
	if v1 == 0 {
		return 1
	}
	if ldU8(unsafe.Pointer(v1), 16)&0x20 != 0 {
		return 1
	}
	v2 := uintptr(ldU32(p, 48))
	if v2 == 0 || ldU32(unsafe.Pointer(v2), 16)&0x8020 != 0 || (v2 != v1 && ldU32(p, 20) == 0) {
		return 1
	}
	if ldU32(p, 68)-1 != s.Frame() {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v2)), 14) != 0 {
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0, 0)
		return 1
	}
	v4 := uintptr(ldU32(p, 12))
	if ldU8(unsafe.Pointer(v4), 8)&4 != 0 {
		v5 := uintptr(ldU32(unsafe.Pointer(v4), 748))
		v6 := int32(ldU32(p, 4)) - 122
		v7 := uintptr(ldU32(unsafe.Pointer(v5), int(4*v6+116)))
		if v7 == 0 {
			return 1
		}
		v8 := uintptr(ldU32(p, 48))
		v18, freeV18 := alloc.New(C.float2{})
		defer freeV18()
		v18.field_0 = C.float(ldF32(unsafe.Pointer(v8), 56))
		v18.field_4 = C.float(ldF32(unsafe.Pointer(v8), 60))
		nox_xxx_spellTeleportCreateWake_530560(C.int(v8), (*C.int)(unsafe.Pointer(v8+56)), (*C.uint32_t)(unsafe.Pointer(v7+56)))
		v9 := nox_xxx_spellGetAud44_424800(int(ldU32(p, 4)), 1)
		nox_xxx_aud_501960(int32(v9), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0, 0)
		mark := uintptr(ldU32(unsafe.Pointer(v5), int(4*v6+116)))
		nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), (*C.float)(unsafe.Pointer(mark+56)))
		playAud := true
		var v15 uintptr
		var v16, v17 int32
		if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0) != 0 {
			v10 := uintptr(ldU32(p, 48))
			if ldU8(unsafe.Pointer(v10), 8)&4 == 0 {
				playAud = false
			} else {
				v17 = int32(ldU32(unsafe.Pointer(v10), 36))
				v16 = 2
				v15 = v10
			}
		} else {
			C.nox_xxx_netSendPointFx_522FF0(C.char(-119), v18)
			C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(uintptr(ldU32(p, 48))+56)))
			v17 = 0
			v16 = 0
			v15 = uintptr(ldU32(p, 48))
		}
		if playAud {
			v11 := nox_xxx_spellGetAud44_424800(int(ldU32(p, 4)), 1)
			nox_xxx_aud_501960(int32(v11), (*C.nox_object_t)(unsafe.Pointer(v15)), int(v16), v17)
		}
		mark = uintptr(ldU32(unsafe.Pointer(v5), int(4*v6+116)))
		stU32(unsafe.Pointer(mark), 136, s.Frame())
		v12 := ldU8(unsafe.Pointer(v5), int(v6+156)) - 1
		stU8(unsafe.Pointer(v5), int(v6+156), v12)
		if v12 == 0 {
			mark = uintptr(ldU32(unsafe.Pointer(v5), int(4*v6+116)))
			C.nox_xxx_netSendPointFx_522FF0(C.char(-127), (*C.float2)(unsafe.Pointer(mark+56)))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(mark)))
			stU32(unsafe.Pointer(v5), int(4*v6+116), 0)
		}
	}
	v13 := uintptr(ldU32(p, 16))
	if v13 == 0 || ldU8(unsafe.Pointer(v13), 16)&0x20 != 0 {
		return 1
	}
	sub_4E7540((*nox_object_t)(unsafe.Pointer(v13)), (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))))
	return 1
}

//export nox_xxx_castTele_530820
func nox_xxx_castTele_530820(a1 C.int) C.int {
	p := unsafe.Pointer(uintptr(uint32(a1)))
	s := GetServer().S()
	if noxflags.HasGame(noxflags.GameFlag(2048)) {
		v2 := float32(s.Balance.FloatInd("TeleportDelay", int(ldU32(p, 8))-1))
		stU32(p, 68, s.Frame()+uint32(int32(v2)))
	} else {
		stU32(p, 68, s.Frame()+1)
	}
	return 0
}

//export sub_530880
func sub_530880(a1 *C.int) C.int {
	p := unsafe.Pointer(a1)
	s := GetServer().S()
	v1 := uintptr(ldU32(p, 16))
	if v1 == 0 || ldU32(unsafe.Pointer(v1), 16)&0x8020 != 0 {
		return 1
	}
	v2 := uintptr(ldU32(p, 48))
	if v2 == 0 || ldU32(unsafe.Pointer(v2), 16)&0x8020 != 0 {
		return 1
	}
	if ldU32(p, 68)-1 != s.Frame() {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v2)), 14) != 0 {
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0, 0)
		return 1
	}
	v4 := uintptr(ldU32(p, 16))
	if ldU8(unsafe.Pointer(v4), 8)&4 != 0 {
		v5 := uintptr(ldU32(unsafe.Pointer(v4), 748))
		v6 := 0
		for i := 0; i < 4; i++ {
			if ldU32(unsafe.Pointer(v5), 116+4*i) != 0 {
				v6++
			}
		}
		if v6 == 0 {
			return 1
		}
		u12 := uintptr(ldU32(p, 48))
		v14, freeV14 := alloc.New(C.float2{})
		defer freeV14()
		v14.field_0 = C.float(ldF32(unsafe.Pointer(u12), 56))
		v14.field_4 = C.float(ldF32(unsafe.Pointer(u12), 60))
		var v10 int
		for {
			v10 = int(nox_common_randomInt_415FA0(0, 3))
			if ldU32(unsafe.Pointer(v5), 116+4*v10) != 0 {
				break
			}
		}
		mark := uintptr(ldU32(unsafe.Pointer(v5), 116+4*v10))
		nox_xxx_spellTeleportCreateWake_530560(C.int(u12), (*C.int)(unsafe.Pointer(u12+56)), (*C.uint32_t)(unsafe.Pointer(mark+56)))
		nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), (*C.float)(unsafe.Pointer(mark+56)))
		if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0) == 0 {
			C.nox_xxx_netSendPointFx_522FF0(C.char(-119), v14)
			C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(uintptr(ldU32(p, 48))+56)))
		}
		v11 := nox_xxx_spellGetAud44_424800(int(ldU32(p, 4)), 0)
		nox_xxx_aud_501960(int32(v11), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0, 0)
		v12 := ldU8(unsafe.Pointer(v5), v10+156) - 1
		stU8(unsafe.Pointer(v5), v10+156, v12)
		if v12 == 0 {
			mark = uintptr(ldU32(unsafe.Pointer(v5), 116+4*v10))
			C.nox_xxx_netSendPointFx_522FF0(C.char(-127), (*C.float2)(unsafe.Pointer(mark+56)))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(mark)))
			stU32(unsafe.Pointer(v5), 116+4*v10, 0)
		}
	}
	sub_4E7540((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))))
	return 1
}

//export nox_xxx_castTTT_530B70
func nox_xxx_castTTT_530B70(a1 *C.int) C.int {
	p := unsafe.Pointer(a1)
	s := GetServer().S()
	v1 := uintptr(ldU32(p, 48))
	if v1 == 0 {
		return 1
	}
	v2 := uintptr(ldU32(p, 16))
	if v2 == 0 || ldU32(unsafe.Pointer(v1), 16)&0x8020 != 0 || ldU32(unsafe.Pointer(v2), 16)&0x8020 != 0 {
		return 1
	}
	if ldU32(p, 68)-1 != s.Frame() {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v1)), 14) != 0 {
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0, 0)
		return 1
	}
	C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(uintptr(ldU32(p, 48))+56)))
	v4 := nox_xxx_spellGetAud44_424800(int(ldU32(p, 4)), 0)
	nox_xxx_aud_501960(int32(v4), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0, 0)
	u12 := uintptr(ldU32(p, 48))
	nox_xxx_spellTeleportCreateWake_530560(C.int(u12), (*C.int)(unsafe.Pointer(u12+56)), (*C.uint32_t)(unsafe.Add(p, 13*4)))
	nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), (*C.float)(unsafe.Add(p, 13*4)))
	var v5 int
	var v8 uintptr
	var v9, v10 int32
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0) != 0 {
		v6 := uintptr(ldU32(p, 48))
		if ldU8(unsafe.Pointer(v6), 8)&4 == 0 {
			sub_4E7540((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))))
			return 1
		}
		v10 = int32(ldU32(unsafe.Pointer(v6), 36))
		v9 = 2
		v8 = v6
		v5 = nox_xxx_spellGetAud44_424800(int(ldU32(p, 4)), 0)
	} else {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(uintptr(ldU32(p, 48))+56)))
		v10 = 0
		v9 = 0
		v8 = uintptr(ldU32(p, 48))
		v5 = nox_xxx_spellGetAud44_424800(int(ldU32(p, 4)), 0)
	}
	nox_xxx_aud_501960(int32(v5), (*C.nox_object_t)(unsafe.Pointer(v8)), int(v9), v10)
	sub_4E7540((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))))
	return 1
}

//export sub_530CA0
func sub_530CA0(a1 C.int) C.int {
	p := unsafe.Pointer(uintptr(uint32(a1)))
	v1 := ldU32(p, 16)
	if v1 == 0 {
		return 1
	}
	if ldU8(p, 88)&0x20 != 0 {
		return 1
	}
	v2 := ldU32(p, 48)
	if v2 == 0 {
		return 1
	}
	p2 := unsafe.Pointer(uintptr(v2))
	if ldU32(p2, 16)&0x8020 != 0 {
		return 1
	}
	if v1 == v2 {
		return 1
	}
	if ldU8(p2, 8)&2 != 0 && ldU32(p2, 12)&0x4000 != 0 {
		return 1
	}
	s := GetServer().S()
	if noxflags.HasGame(noxflags.GameFlag(2048)) {
		v5 := float32(s.Balance.FloatInd("TeleportDelay", int(ldU32(p, 8))-1))
		stU32(p, 68, s.Frame()+uint32(int32(v5)))
	} else {
		stU32(p, 68, s.Frame()+1)
	}
	return 0
}

//export sub_530D30
func sub_530D30(a1 *C.int) C.int {
	p := unsafe.Pointer(a1)
	s := GetServer().S()
	v2 := uintptr(ldU32(p, 48))
	if v2 == 0 {
		return 1
	}
	v3 := uintptr(ldU32(p, 16))
	if v3 == 0 || ldU32(unsafe.Pointer(v2), 16)&0x8020 != 0 || ldU32(unsafe.Pointer(v3), 16)&0x8020 != 0 {
		return 1
	}
	if ldU32(p, 68)-1 != s.Frame() {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v2)), 14) != 0 ||
		C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 14) != 0 {
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0, 0)
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 0, 0)
		return 1
	}
	v14, freeV14 := alloc.New(C.float4{})
	defer freeV14()
	if ldU32(p, 20) == 0 {
		if C.nox_xxx_unitCanInteractWith_5370E0((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0) == 0 {
			cstr, freeCstr := alloc.CString("ExecDur.c:NeedClearLOSForSwap")
			defer freeCstr()
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), (*C.char)(unsafe.Pointer(cstr)), 0)
			return 1
		}
		v5 := uintptr(ldU32(p, 16))
		if ldU8(unsafe.Pointer(v5), 8)&4 != 0 {
			v6 := uintptr(ldU32(unsafe.Pointer(v5), 748))
			pl := unsafe.Pointer(uintptr(ldU32(unsafe.Pointer(v6), 276)))
			w := float64(ldU16(pl, 10))
			h := float64(ldU16(pl, 12))
			px := float64(ldF32(unsafe.Pointer(v5), 56))
			py := float64(ldF32(unsafe.Pointer(v5), 60))
			v14.field_0 = C.float(px - w)
			v14.field_4 = C.float(py - h)
			v14.field_8 = C.float(w + px)
			v14.field_C = C.float(h + py)
			if sub_428220((*C.float2)(unsafe.Pointer(uintptr(ldU32(p, 48))+56)), v14) == 0 {
				cstr, freeCstr := alloc.CString("ExecDur.c:NeedClearLOSForSwap")
				defer freeCstr()
				nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), (*C.char)(unsafe.Pointer(cstr)), 0)
				return 1
			}
		}
	}
	v8 := uintptr(ldU32(p, 48))
	v14.field_0 = C.float(ldF32(unsafe.Pointer(v8), 56))
	v14.field_4 = C.float(ldF32(unsafe.Pointer(v8), 60))
	nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(v8)), (*C.float)(unsafe.Pointer(uintptr(ldU32(p, 16))+56)))
	nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), &v14.field_0)
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0) == 0 &&
		C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 0) == 0 {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(uintptr(ldU32(p, 16))+56)))
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(uintptr(ldU32(p, 48))+56)))
	}
	v9 := nox_xxx_spellGetAud44_424800(int(ldU32(p, 4)), 0)
	nox_xxx_aud_501960(int32(v9), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))), 0, 0)
	v10 := nox_xxx_spellGetAud44_424800(int(ldU32(p, 4)), 0)
	nox_xxx_aud_501960(int32(v10), (*C.nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), 0, 0)
	sub_4E7540((*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 16)))), (*nox_object_t)(unsafe.Pointer(uintptr(ldU32(p, 48)))))
	return 1
}
