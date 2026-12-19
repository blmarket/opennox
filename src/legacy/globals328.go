package legacy

/*
#include "GAME4.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
*/
import "C"
import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_spellBlink1_530380
func nox_xxx_spellBlink1_530380(a1 *C.int) C.int {
	p := (*server.DurSpell)(unsafe.Pointer(a1))
	s := GetServer().S()
	v1 := p.Target48
	if v1 == nil {
		return 1
	}
	if v1.ObjFlags&0x8020 != 0 {
		return 1
	}
	if p.Frame68-1 != s.Frame() {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v1)), 14) != 0 {
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0, 0)
		return 1
	}
	v13, freeV13 := alloc.New(C.float2{})
	defer freeV13()
	if noxflags.HasGame(noxflags.GameFlag(4096)) && p.Target48.ObjClass&4 != 0 {
		v3 := p.Target48
		v4 := (*server.Object)((*server.PlayerUpdateData)(v3.UpdateData).Field77)
		if v4 != nil {
			sub_4ED970(60.0, (*C.float2)(unsafe.Pointer(&v4.PosVec)), v13)
		} else {
			nox_xxx_mapFindPlayerStart_4F7AB0(v13, (*C.nox_object_t)(unsafe.Pointer(p.Target48)))
		}
	} else if nox_xxx_waypoint_579F00(v13, (*nox_object_t)(unsafe.Pointer(p.Target48))) == 0 {
		nox_xxx_mapFindPlayerStart_4F7AB0(v13, (*C.nox_object_t)(unsafe.Pointer(p.Target48)))
	}
	u12 := p.Target48
	nox_xxx_spellTeleportCreateWake_530560(C.int(uintptr(unsafe.Pointer(u12))), (*C.int)(unsafe.Pointer(&u12.PosVec)), (*C.uint32_t)(unsafe.Pointer(v13)))
	C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(&p.Target48.PosVec)))
	v5 := nox_xxx_spellGetAud44_424800(int(p.Spell), 0)
	nox_xxx_aud_501960(int32(v5), (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0, 0)
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0) == 0 {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(&p.Target48.PosVec)))
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), v13)
	}
	nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(p.Target48)), &v13.field_0)
	v6 := C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0) == 0
	v7 := p.Target48
	var v10 *server.Object
	var v11, v12 int32
	if v6 {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(&v7.PosVec)))
		v12 = 0
		v11 = 0
		v10 = p.Target48
	} else {
		if v7.ObjClass&4 == 0 {
			sub_4E7540((*nox_object_t)(unsafe.Pointer(p.Caster16)), (*nox_object_t)(unsafe.Pointer(p.Target48)))
			return 1
		}
		v12 = int32(v7.NetCode)
		v11 = 2
		v10 = p.Target48
	}
	v8 := nox_xxx_spellGetAud44_424800(int(p.Spell), 0)
	nox_xxx_aud_501960(int32(v8), (*C.nox_object_t)(unsafe.Pointer(v10)), int(v11), v12)
	sub_4E7540((*nox_object_t)(unsafe.Pointer(p.Caster16)), (*nox_object_t)(unsafe.Pointer(p.Target48)))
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
	wake := AsObjectP(unsafe.Pointer(v5))
	*(*C.float2)(wake.CollideData) = *(*C.float2)(unsafe.Pointer(a3))
	start := (*C.float2)(unsafe.Pointer(a2))
	nox_xxx_createAt_4DAA50(v5, (*nox_object_t)(intPtr(a1)), start.field_0, start.field_4)
	s := GetServer().S()
	res := s.Frame() + s.TickRate()
	wake.Field34 = res
	return (*C.uint32_t)(unsafe.Pointer(uintptr(res))) //pointeraudit:ignore The C return type carries the wake expiration frame.
}

//export sub_5305D0
func sub_5305D0(a1 *C.uint32_t) C.int {
	p := (*server.DurSpell)(unsafe.Pointer(a1))
	v1 := p.Obj12
	if v1.ObjClass&4 != 0 {
		v2 := (*server.PlayerUpdateData)(v1.UpdateData)
		if !hasTeleportMark(v2, p.Spell) {
			return 1
		}
	}
	s := GetServer().S()
	if noxflags.HasGame(noxflags.GameFlag(2048)) {
		v4 := float32(s.Balance.FloatInd("TeleportDelay", int(p.Level)-1))
		p.Frame68 = s.Frame() + uint32(int32(v4))
	} else {
		p.Frame68 = s.Frame() + 1
	}
	return 0
}

//export sub_530650
func sub_530650(a1 *C.int) C.int {
	p := (*server.DurSpell)(unsafe.Pointer(a1))
	s := GetServer().S()
	v1 := p.Obj12
	if v1 == nil {
		return 1
	}
	if v1.ObjFlags&0x20 != 0 {
		return 1
	}
	v2 := p.Target48
	if v2 == nil || v2.ObjFlags&0x8020 != 0 || (v2 != v1 && p.Flag20 == 0) {
		return 1
	}
	if p.Frame68-1 != s.Frame() {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v2)), 14) != 0 {
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0, 0)
		return 1
	}
	v4 := p.Obj12
	if v4.ObjClass&4 != 0 {
		v5 := (*server.PlayerUpdateData)(v4.UpdateData)
		if !hasTeleportMark(v5, p.Spell) {
			return 1
		}
		v6 := p.Spell - 122
		v7 := v5.Field29[v6]
		if v7 == nil {
			return 1
		}
		v8 := p.Target48
		v18, freeV18 := alloc.New(C.float2{})
		defer freeV18()
		v18.field_0 = C.float(v8.PosVec.X)
		v18.field_4 = C.float(v8.PosVec.Y)
		nox_xxx_spellTeleportCreateWake_530560(C.int(uintptr(unsafe.Pointer(v8))), (*C.int)(unsafe.Pointer(&v8.PosVec)), (*C.uint32_t)(unsafe.Pointer(&v7.PosVec)))
		v9 := nox_xxx_spellGetAud44_424800(int(p.Spell), 1)
		nox_xxx_aud_501960(int32(v9), (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0, 0)
		mark := v5.Field29[v6]
		nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(p.Target48)), (*C.float)(unsafe.Pointer(&mark.PosVec)))
		playAud := true
		var v15 *server.Object
		var v16, v17 int32
		if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0) != 0 {
			v10 := p.Target48
			if v10.ObjClass&4 == 0 {
				playAud = false
			} else {
				v17 = int32(v10.NetCode)
				v16 = 2
				v15 = v10
			}
		} else {
			C.nox_xxx_netSendPointFx_522FF0(C.char(-119), v18)
			C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(&p.Target48.PosVec)))
			v17 = 0
			v16 = 0
			v15 = p.Target48
		}
		if playAud {
			v11 := nox_xxx_spellGetAud44_424800(int(p.Spell), 1)
			nox_xxx_aud_501960(int32(v11), (*C.nox_object_t)(unsafe.Pointer(v15)), int(v16), v17)
		}
		mark = v5.Field29[v6]
		mark.Field34 = s.Frame()
		v5.MarkUses[v6]--
		if v5.MarkUses[v6] == 0 {
			mark = v5.Field29[v6]
			C.nox_xxx_netSendPointFx_522FF0(C.char(-127), (*C.float2)(unsafe.Pointer(&mark.PosVec)))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(mark)))
			v5.Field29[v6] = nil
		}
	}
	v13 := p.Caster16
	if v13 == nil || v13.ObjFlags&0x20 != 0 {
		return 1
	}
	sub_4E7540((*nox_object_t)(unsafe.Pointer(v13)), (*nox_object_t)(unsafe.Pointer(p.Target48)))
	return 1
}

//export nox_xxx_castTele_530820
func nox_xxx_castTele_530820(a1 C.int) C.int {
	p := (*server.DurSpell)(intPtr(a1))
	s := GetServer().S()
	if noxflags.HasGame(noxflags.GameFlag(2048)) {
		v2 := float32(s.Balance.FloatInd("TeleportDelay", int(p.Level)-1))
		p.Frame68 = s.Frame() + uint32(int32(v2))
	} else {
		p.Frame68 = s.Frame() + 1
	}
	return 0
}

//export sub_530880
func sub_530880(a1 *C.int) C.int {
	p := (*server.DurSpell)(unsafe.Pointer(a1))
	s := GetServer().S()
	v1 := p.Caster16
	if v1 == nil || v1.ObjFlags&0x8020 != 0 {
		return 1
	}
	v2 := p.Target48
	if v2 == nil || v2.ObjFlags&0x8020 != 0 {
		return 1
	}
	if p.Frame68-1 != s.Frame() {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v2)), 14) != 0 {
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0, 0)
		return 1
	}
	v4 := p.Caster16
	if v4.ObjClass&4 != 0 {
		v5 := (*server.PlayerUpdateData)(v4.UpdateData)
		v6 := 0
		for i := 0; i < 4; i++ {
			if v5.Field29[i] != nil {
				v6++
			}
		}
		if v6 == 0 {
			return 1
		}
		u12 := p.Target48
		v14, freeV14 := alloc.New(C.float2{})
		defer freeV14()
		v14.field_0 = C.float(u12.PosVec.X)
		v14.field_4 = C.float(u12.PosVec.Y)
		var v10 int
		for {
			v10 = int(nox_common_randomInt_415FA0(0, 3))
			if v5.Field29[v10] != nil {
				break
			}
		}
		mark := v5.Field29[v10]
		nox_xxx_spellTeleportCreateWake_530560(C.int(uintptr(unsafe.Pointer(u12))), (*C.int)(unsafe.Pointer(&u12.PosVec)), (*C.uint32_t)(unsafe.Pointer(&mark.PosVec)))
		nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(p.Target48)), (*C.float)(unsafe.Pointer(&mark.PosVec)))
		if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0) == 0 {
			C.nox_xxx_netSendPointFx_522FF0(C.char(-119), v14)
			C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(&p.Target48.PosVec)))
		}
		v11 := nox_xxx_spellGetAud44_424800(int(p.Spell), 0)
		nox_xxx_aud_501960(int32(v11), (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0, 0)
		v5.MarkUses[v10]--
		if v5.MarkUses[v10] == 0 {
			mark = v5.Field29[v10]
			C.nox_xxx_netSendPointFx_522FF0(C.char(-127), (*C.float2)(unsafe.Pointer(&mark.PosVec)))
			nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(unsafe.Pointer(mark)))
			v5.Field29[v10] = nil
		}
	}
	sub_4E7540((*nox_object_t)(unsafe.Pointer(p.Caster16)), (*nox_object_t)(unsafe.Pointer(p.Target48)))
	return 1
}

//export nox_xxx_castTTT_530B70
func nox_xxx_castTTT_530B70(a1 *C.int) C.int {
	p := (*server.DurSpell)(unsafe.Pointer(a1))
	s := GetServer().S()
	v1 := p.Target48
	if v1 == nil {
		return 1
	}
	v2 := p.Caster16
	if v2 == nil || v1.ObjFlags&0x8020 != 0 || v2.ObjFlags&0x8020 != 0 {
		return 1
	}
	if p.Frame68-1 != s.Frame() {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v1)), 14) != 0 {
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0, 0)
		return 1
	}
	C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(&p.Target48.PosVec)))
	v4 := nox_xxx_spellGetAud44_424800(int(p.Spell), 0)
	nox_xxx_aud_501960(int32(v4), (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0, 0)
	u12 := p.Target48
	nox_xxx_spellTeleportCreateWake_530560(C.int(uintptr(unsafe.Pointer(u12))), (*C.int)(unsafe.Pointer(&u12.PosVec)), (*C.uint32_t)(unsafe.Pointer(&p.Pos2)))
	nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(p.Target48)), (*C.float)(unsafe.Pointer(&p.Pos2)))
	var v5 int
	var v8 *server.Object
	var v9, v10 int32
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0) != 0 {
		v6 := p.Target48
		if v6.ObjClass&4 == 0 {
			sub_4E7540((*nox_object_t)(unsafe.Pointer(p.Caster16)), (*nox_object_t)(unsafe.Pointer(p.Target48)))
			return 1
		}
		v10 = int32(v6.NetCode)
		v9 = 2
		v8 = v6
		v5 = nox_xxx_spellGetAud44_424800(int(p.Spell), 0)
	} else {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(&p.Target48.PosVec)))
		v10 = 0
		v9 = 0
		v8 = p.Target48
		v5 = nox_xxx_spellGetAud44_424800(int(p.Spell), 0)
	}
	nox_xxx_aud_501960(int32(v5), (*C.nox_object_t)(unsafe.Pointer(v8)), int(v9), v10)
	sub_4E7540((*nox_object_t)(unsafe.Pointer(p.Caster16)), (*nox_object_t)(unsafe.Pointer(p.Target48)))
	return 1
}

//export sub_530CA0
func sub_530CA0(a1 C.int) C.int {
	p := (*server.DurSpell)(intPtr(a1))
	v1 := p.Caster16
	if v1 == nil {
		return 1
	}
	if p.Flags88&0x20 != 0 {
		return 1
	}
	v2 := p.Target48
	if v2 == nil {
		return 1
	}
	p2 := v2
	if p2.ObjFlags&0x8020 != 0 {
		return 1
	}
	if v1 == v2 {
		return 1
	}
	if p2.ObjClass&2 != 0 && p2.ObjSubClass&0x4000 != 0 {
		return 1
	}
	s := GetServer().S()
	if noxflags.HasGame(noxflags.GameFlag(2048)) {
		v5 := float32(s.Balance.FloatInd("TeleportDelay", int(p.Level)-1))
		p.Frame68 = s.Frame() + uint32(int32(v5))
	} else {
		p.Frame68 = s.Frame() + 1
	}
	return 0
}

//export sub_530D30
func sub_530D30(a1 *C.int) C.int {
	p := (*server.DurSpell)(unsafe.Pointer(a1))
	s := GetServer().S()
	v2 := p.Target48
	if v2 == nil {
		return 1
	}
	v3 := p.Caster16
	if v3 == nil || v2.ObjFlags&0x8020 != 0 || v3.ObjFlags&0x8020 != 0 {
		return 1
	}
	if p.Frame68-1 != s.Frame() {
		return 0
	}
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(v2)), 14) != 0 ||
		C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(p.Caster16)), 14) != 0 {
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0, 0)
		nox_xxx_aud_501960(231, (*C.nox_object_t)(unsafe.Pointer(p.Caster16)), 0, 0)
		return 1
	}
	v14, freeV14 := alloc.New(C.float4{})
	defer freeV14()
	if p.Flag20 == 0 {
		if C.nox_xxx_unitCanInteractWith_5370E0((*C.nox_object_t)(unsafe.Pointer(p.Caster16)), (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0) == 0 {
			cstr, freeCstr := alloc.CString("ExecDur.c:NeedClearLOSForSwap")
			defer freeCstr()
			nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(unsafe.Pointer(p.Caster16)), (*C.char)(unsafe.Pointer(cstr)), 0)
			return 1
		}
		v5 := p.Caster16
		if v5.ObjClass&4 != 0 {
			v6 := (*server.PlayerUpdateData)(v5.UpdateData)
			pl := v6.Player
			w := float64(pl.Field10)
			h := float64(pl.Field12)
			px := float64(v5.PosVec.X)
			py := float64(v5.PosVec.Y)
			v14.field_0 = C.float(px - w)
			v14.field_4 = C.float(py - h)
			v14.field_8 = C.float(w + px)
			v14.field_C = C.float(h + py)
			if sub_428220((*C.float2)(unsafe.Pointer(&p.Target48.PosVec)), v14) == 0 {
				cstr, freeCstr := alloc.CString("ExecDur.c:NeedClearLOSForSwap")
				defer freeCstr()
				nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(unsafe.Pointer(p.Caster16)), (*C.char)(unsafe.Pointer(cstr)), 0)
				return 1
			}
		}
	}
	v8 := p.Target48
	v14.field_0 = C.float(v8.PosVec.X)
	v14.field_4 = C.float(v8.PosVec.Y)
	nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(v8)), (*C.float)(unsafe.Pointer(&p.Caster16.PosVec)))
	nox_xxx_teleportToMB_4E7190((*C.uint8_t)(unsafe.Pointer(p.Caster16)), &v14.field_0)
	if C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0) == 0 &&
		C.nox_xxx_testUnitBuffs_4FF350((*C.nox_object_t)(unsafe.Pointer(p.Caster16)), 0) == 0 {
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(&p.Caster16.PosVec)))
		C.nox_xxx_netSendPointFx_522FF0(C.char(-119), (*C.float2)(unsafe.Pointer(&p.Target48.PosVec)))
	}
	v9 := nox_xxx_spellGetAud44_424800(int(p.Spell), 0)
	nox_xxx_aud_501960(int32(v9), (*C.nox_object_t)(unsafe.Pointer(p.Target48)), 0, 0)
	v10 := nox_xxx_spellGetAud44_424800(int(p.Spell), 0)
	nox_xxx_aud_501960(int32(v10), (*C.nox_object_t)(unsafe.Pointer(p.Caster16)), 0, 0)
	sub_4E7540((*nox_object_t)(unsafe.Pointer(p.Caster16)), (*nox_object_t)(unsafe.Pointer(p.Target48)))
	return 1
}

func hasTeleportMark(ud *server.PlayerUpdateData, id uint32) bool {
	i := id - 122
	return ud != nil && i < uint32(len(ud.Field29)) && ud.Field29[i] != nil
}
