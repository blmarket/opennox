package legacy

/*
#include <stdlib.h>
#include <string.h>
#include <math.h>
#include "GAME1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "common/fs/nox_fs.h"

extern uint32_t dword_5d4594_1549844;
extern uint32_t dword_5d4594_1550912;
extern uint32_t dword_5d4594_1550916;
extern uint32_t dword_5d4594_1556144;

static double g309_pow_ld(unsigned int a4, const void* ldptr) {
	return pow((double)a4, *(const long double*)ldptr);
}
*/
import "C"
import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_4D6540
func sub_4D6540(a1 C.int) C.uint {
	v1 := C.nox_xxx_player_4E3CE0()
	v2 := C.nox_common_playerInfoFromNum_417090(a1)
	if v2 == nil {
		return 0
	}
	v3 := AsPlayerP(unsafe.Pointer(v2))
	if v3.Field4792 == 0 {
		return 0
	}
	var res uint32
	if v1 == 1 {
		res = uint32(sub_4D66E0(C.uint(v3.Field4668), C.uint(v3.Field4672), C.uint(v3.Field4664), C.uint(v3.Field4688)))
	} else {
		var v5, v11, v14 uint32
		v12 := uint32(1)
		v13 := float32(1.0)
		for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
			v7 := (*server.PlayerUpdateData)(asObjectS(i).UpdateData).Player
			if v3.Field4792 != 0 {
				v8 := uint32(sub_4D66E0(C.uint(v7.Field4668), C.uint(v7.Field4672), 0, C.uint(v7.Field4688)))
				if v8 > v5 {
					v5 = v8
				}
				v11 += v7.Field4668
				v12 = v7.Field4688
				v14 += v7.Field4672
			}
		}
		v9 := uint32(sub_4D66E0(C.uint(v11), C.uint(v14), 0, C.uint(v12)))
		if v5 > 0 {
			v13 = float32(float64(v9) / float64(v5))
		}
		v10 := float32(float64(uint32(sub_4D66E0(C.uint(v3.Field4668), C.uint(v3.Field4672), C.uint(v3.Field4664), C.uint(v3.Field4688)))) * float64(v13))
		res = uint32(int32(v10))
	}
	if res > 0x3B9AC9FF {
		res = 999999999
	}
	return C.uint(res)
}

//export sub_4D66E0
func sub_4D66E0(a1, a2, a3, a4 C.uint) C.int {
	p := float32(C.g309_pow_ld(a4, memmap.PtrOff(0x581450, 10088)))
	v5 := float32(float64(p) * (float64(a1)*10.0 + float64(a2)*35.0 + float64(a3)*0.1))
	return C.int(int32(v5))
}

//export sub_4D6770
func sub_4D6770(a1 C.int) C.int {
	v1 := C.nox_common_playerInfoFromNum_417090(a1)
	pkt, free := alloc.New(scorePacket{})
	defer free()
	pkt.Op, pkt.Action = 0xf0, 12
	pkt.Field2 = uint16(C.sub_4D7300())
	v2 := 0
	for v3 := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); v3 != nil; v3 = C.nox_xxx_getNextPlayerUnit_4DA7F0(v3) {
		p := asObjectS(v3)
		pl := (*server.PlayerUpdateData)(p.UpdateData).Player
		if pl.Field4792 == 1 && v2 < len(pkt.Players) {
			entry := &pkt.Players[v2]
			entry.Unit = uint16(p.NetCode)
			entry.Field2 = uint16(pl.Field4668)
			entry.Field8 = uint16(pl.Field4664)
			entry.Field4 = uint16(pl.Field4672)
			entry.Field6 = uint16(pl.Field4680)
			entry.Value.set(uint32(sub_4D6540(C.int(pl.Index()))))
			v2++

			pkt.Field4 = uint16(AsPlayerP(unsafe.Pointer(v1)).Field4688)
		}
	}
	return C.nox_xxx_netSendPacket1_4E5390(a1, C.int(uintptr(unsafe.Pointer(pkt))), 90, 0, 1)
}

//export sub_4D7150
func sub_4D7150() C.int {
	res := C.int(C.dword_5d4594_1556144)
	if C.dword_5d4594_1556144 != 0 && int32(C.gameFrame()) > int32(C.dword_5d4594_1556144) {
		for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
			v2 := (*server.PlayerUpdateData)(asObjectS(i).UpdateData)
			v3 := v2.Player
			if v3.Field3680&0x11 == 0x11 && v3.Field4792 == 1 && v2.Field78 == 0 && v2.Field79 == 0 {
				C.sub_4DF3C0((*C.nox_playerInfo)(unsafe.Pointer(v3)))
				C.nox_xxx_playerLeaveObserver_0_4E6AA0((*C.nox_playerInfo)(unsafe.Pointer(v3)))
				C.nox_xxx_playerCameraUnlock_4E6040(i)
			}
		}
		return 0
	}
	return res
}

//export sub_4D7480
func sub_4D7480(a1p *C.nox_object_t) {
	a1 := asObjectS(a1p)
	if a1 == nil || a1.ObjClass&4 == 0 {
		return
	}
	v1 := (*server.PlayerUpdateData)(a1.UpdateData)
	if v1.Field79 == 0 {
		return
	}
	gate := AsObjectP(unsafe.Pointer(uintptr(v1.Field79)))
	pos := (*C.float2)(unsafe.Pointer(&(*exitDestination)(gate.CollideData).Pos))
	C.nox_xxx_playerLeaveObserver_0_4E6AA0((*C.nox_playerInfo)(unsafe.Pointer(v1.Player)))
	C.nox_xxx_playerCameraUnlock_4E6040(a1p)
	v1.Field79 = 0
	C.nox_xxx_unitMove_4E7010(a1p, pos)
	C.nox_xxx_aud_501960(312, a1p, 2, C.int(a1.NetCode))
	C.nox_xxx_netSendPointFx_522FF0(C.char(int8(129-256)), pos)
}

//export sub_4D7520
func sub_4D7520(a1 C.int) C.char {
	p120 := memmap.PtrUint32(0x5D4594, 1556120)
	v1 := uint8(*p120)
	if *p120 != 1 || a1 != 0 {
		*p120 = uint32(a1)
		return C.char(v1)
	}
	for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		if playerInGate((*server.PlayerUpdateData)(asObjectS(i).UpdateData)) {
			sub_4D7480(i)
		}
	}
	v4 := C.nox_server_getFirstObject_4DA790()
	if v4 == nil {
		*p120 = uint32(a1)
		return 0
	}
	var ret uint8
	for v4 != nil {
		v5 := C.nox_server_getNextObject_4DA7A0(v4)
		p := asObjectS(v4)
		ret = byte(p.ObjClass)
		if (ret&0x20) != 0 && (byte(p.ObjSubClass)&2) != 0 {
			ret = uint8(C.nox_xxx_objectSetOff_4E7600(v4))
		}
		v4 = v5
	}
	*p120 = 0
	return C.char(ret)
}

//export nox_server_checkWarpGate_4D7600
func nox_server_checkWarpGate_4D7600() {
	exp := int(C.nox_xxx_player_4E3CE0())
	if exp == 0 {
		return
	}
	if uint32(C.gameFrame())-*memmap.PtrUint32(0x5D4594, 1556108) < 30 {
		return
	}
	inGate := 0
	for unit := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); unit != nil; unit = C.nox_xxx_getNextPlayerUnit_4DA7F0(unit) {
		if playerInGate((*server.PlayerUpdateData)(asObjectS(unit).UpdateData)) {
			inGate++
		}
	}
	if exp != inGate {
		return
	}
	if !bool(C.nox_server_questMaybeWarp_4E8F60()) {
		sSolo, freeSolo := alloc.CString("Gauntlet.c:WarpRestrictedSolo")
		defer freeSolo()
		sMulti, freeMulti := alloc.CString("Gauntlet.c:WarpRestrictedMulti")
		defer freeMulti()
		for unit := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); unit != nil; unit = C.nox_xxx_getNextPlayerUnit_4DA7F0(unit) {
			if playerInGate((*server.PlayerUpdateData)(asObjectS(unit).UpdateData)) {
				sub_4D7480(unit)
				if exp <= 1 {
					C.nox_xxx_netPriMsgToPlayer_4DA2C0(unit, (*C.char)(unsafe.Pointer(sSolo)), 0)
				} else {
					C.nox_xxx_netPriMsgToPlayer_4DA2C0(unit, (*C.char)(unsafe.Pointer(sMulti)), 0)
				}
			}
		}
	}
}

func g309_sprintf_1(dst *C.char, fmt *C.char, a *C.char) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a)
}

func playerInGate(data *server.PlayerUpdateData) bool {
	return data.Player.Field4792 != 0 && data.Field79 != 0
}
