package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func sub_4D6540(a1 int32) uint32 {
	v1 := nox_xxx_player_4E3CE0()
	v2 := nox_common_playerInfoFromNum_417090(int(a1))
	if v2 == nil {
		return 0
	}
	v3 := AsPlayerP(unsafe.Pointer(v2))
	if v3.Field4792 == 0 {
		return 0
	}
	var res uint32
	if v1 == 1 {
		res = uint32(sub_4D66E0(uint32(v3.Field4668), uint32(v3.Field4672), uint32(v3.Field4664), uint32(v3.Field4688)))
	} else {
		var v5, v11, v14 uint32
		v12 := uint32(1)
		v13 := float32(1.0)
		for i := nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = nox_xxx_getNextPlayerUnit_4DA7F0(i) {
			v7 := (*server.PlayerUpdateData)(asObjectS(i).UpdateData).Player
			if v3.Field4792 != 0 {
				v8 := uint32(sub_4D66E0(uint32(v7.Field4668), uint32(v7.Field4672), 0, uint32(v7.Field4688)))
				if v8 > v5 {
					v5 = v8
				}
				v11 += v7.Field4668
				v12 = v7.Field4688
				v14 += v7.Field4672
			}
		}
		v9 := uint32(sub_4D66E0(uint32(v11), uint32(v14), 0, uint32(v12)))
		if v5 > 0 {
			v13 = float32(float64(v9) / float64(v5))
		}
		v10 := float32(float64(uint32(sub_4D66E0(uint32(v3.Field4668), uint32(v3.Field4672), uint32(v3.Field4664), uint32(v3.Field4688)))) * float64(v13))
		res = uint32(int32(v10))
	}
	if res > 0x3B9AC9FF {
		res = 999999999
	}
	return uint32(res)
}

func sub_4D66E0(a1, a2, a3, a4 uint32) int32 {
	p := float32(math.Pow(float64(a4), memmap.Float64(0x581450, 10088)))
	v5 := float32(float64(p) * (float64(a1)*10.0 + float64(a2)*35.0 + float64(a3)*0.1))
	return int32(v5)
}

func sub_4D6770(a1 int32) int32 {
	v1 := nox_common_playerInfoFromNum_417090(int(a1))
	pkt, free := alloc.New(scorePacket{})
	defer free()
	pkt.Op, pkt.Action = 0xf0, 12
	pkt.Field2 = uint16(sub_4D7300())
	v2 := 0
	for v3 := nox_xxx_getFirstPlayerUnit_4DA7C0(); v3 != nil; v3 = nox_xxx_getNextPlayerUnit_4DA7F0(v3) {
		p := asObjectS(v3)
		pl := (*server.PlayerUpdateData)(p.UpdateData).Player
		if pl.Field4792 == 1 && v2 < len(pkt.Players) {
			entry := &pkt.Players[v2]
			entry.Unit = uint16(p.NetCode)
			entry.Field2 = uint16(pl.Field4668)
			entry.Field8 = uint16(pl.Field4664)
			entry.Field4 = uint16(pl.Field4672)
			entry.Field6 = uint16(pl.Field4680)
			entry.Value.set(uint32(sub_4D6540(int32(pl.Index()))))
			v2++

			pkt.Field4 = uint16(AsPlayerP(unsafe.Pointer(v1)).Field4688)
		}
	}
	return nox_xxx_netSendPacket1_4E5390(a1, int32(uintptr(unsafe.Pointer(pkt))), 90, 0, 1)
}

func sub_4D7150() int32 {
	res := int32(dword_5d4594_1556144)
	if dword_5d4594_1556144 != 0 && int32(gameFrame()) > int32(dword_5d4594_1556144) {
		for i := nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = nox_xxx_getNextPlayerUnit_4DA7F0(i) {
			v2 := (*server.PlayerUpdateData)(asObjectS(i).UpdateData)
			v3 := v2.Player
			if v3.Field3680&0x11 == 0x11 && v3.Field4792 == 1 && v2.Field78 == 0 && v2.Field79 == 0 {
				sub_4DF3C0((*nox_playerInfo)(unsafe.Pointer(v3)))
				nox_xxx_playerLeaveObserver_0_4E6AA0((*nox_playerInfo)(unsafe.Pointer(v3)))
				nox_xxx_playerCameraUnlock_4E6040(i)
			}
		}
		return 0
	}
	return res
}

func sub_4D7480(a1p *nox_object_t) {
	a1 := asObjectS(a1p)
	if a1 == nil || a1.ObjClass&4 == 0 {
		return
	}
	v1 := (*server.PlayerUpdateData)(a1.UpdateData)
	if v1.Field79 == 0 {
		return
	}
	gate := AsObjectP(unsafe.Pointer(uintptr(v1.Field79)))
	pos := (*float2)(unsafe.Pointer(&(*exitDestination)(gate.CollideData).Pos))
	nox_xxx_playerLeaveObserver_0_4E6AA0((*nox_playerInfo)(unsafe.Pointer(v1.Player)))
	nox_xxx_playerCameraUnlock_4E6040(a1p)
	v1.Field79 = 0
	nox_xxx_unitMove_4E7010(a1p, pos)
	nox_xxx_aud_501960(312, a1p, 2, int32(a1.NetCode))
	nox_xxx_netSendPointFx_522FF0(int8(int8(129-256)), pos)
}

func sub_4D7520(a1 int32) int8 {
	p120 := memmap.PtrUint32(0x5D4594, 1556120)
	v1 := uint8(*p120)
	if *p120 != 1 || a1 != 0 {
		*p120 = uint32(a1)
		return int8(v1)
	}
	for i := nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		if playerInGate((*server.PlayerUpdateData)(asObjectS(i).UpdateData)) {
			sub_4D7480(i)
		}
	}
	v4 := nox_server_getFirstObject_4DA790()
	if v4 == nil {
		*p120 = uint32(a1)
		return 0
	}
	var ret uint8
	for v4 != nil {
		v5 := nox_server_getNextObject_4DA7A0(v4)
		p := asObjectS(v4)
		ret = byte(p.ObjClass)
		if (ret&0x20) != 0 && (byte(p.ObjSubClass)&2) != 0 {
			ret = uint8(nox_xxx_objectSetOff_4E7600(v4))
		}
		v4 = v5
	}
	*p120 = 0
	return int8(ret)
}

func nox_server_checkWarpGate_4D7600() {
	exp := int(nox_xxx_player_4E3CE0())
	if exp == 0 {
		return
	}
	if gameFrame()-*memmap.PtrUint32(0x5D4594, 1556108) < 30 {
		return
	}
	inGate := 0
	for unit := nox_xxx_getFirstPlayerUnit_4DA7C0(); unit != nil; unit = nox_xxx_getNextPlayerUnit_4DA7F0(unit) {
		if playerInGate((*server.PlayerUpdateData)(asObjectS(unit).UpdateData)) {
			inGate++
		}
	}
	if exp != inGate {
		return
	}
	if !bool(nox_server_questMaybeWarp_4E8F60()) {
		sSolo, freeSolo := alloc.CString("Gauntlet.c:WarpRestrictedSolo")
		defer freeSolo()
		sMulti, freeMulti := alloc.CString("Gauntlet.c:WarpRestrictedMulti")
		defer freeMulti()
		for unit := nox_xxx_getFirstPlayerUnit_4DA7C0(); unit != nil; unit = nox_xxx_getNextPlayerUnit_4DA7F0(unit) {
			if playerInGate((*server.PlayerUpdateData)(asObjectS(unit).UpdateData)) {
				sub_4D7480(unit)
				if exp <= 1 {
					nox_xxx_netPriMsgToPlayer_4DA2C0(unit, (*int8)(unsafe.Pointer(sSolo)), 0)
				} else {
					nox_xxx_netPriMsgToPlayer_4DA2C0(unit, (*int8)(unsafe.Pointer(sMulti)), 0)
				}
			}
		}
	}
}

func g309_sprintf_1(dst *int8, fmt *int8, a *int8) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a)
}

func playerInGate(data *server.PlayerUpdateData) bool {
	return data.Player.Field4792 != 0 && data.Field79 != 0
}
