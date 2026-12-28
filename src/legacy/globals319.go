package legacy

import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func sub_506870(a1 int32, a2 int32, a3 *uint16) int8 {
	result := int8(a2)
	if a2 != 0 && (AsObjectP(intPtr(a2)).ObjClass&4) != 0 {
		switch a1 {
		case 0:
			return sub_5068E0(0, a2, a3)
		case 1:
			return sub_5068E0(1, a2, a3)
		case 2:
			return int8(uintptr(unsafe.Pointer(sub_506B00(2, a2))))
		case 3:
			return int8(uintptr(unsafe.Pointer(sub_506B80(3, a2, a3))))
		}
	}
	return result
}

func sub_5068E0(a1 int32, a2 int32, a3 *uint16) int8 {
	v3 := int32(*memmap.PtrUint8(0x587000, 229980))
	cnt := *memmap.PtrUint32(0x587000, 229980)
	if cnt > 0x20 || cnt == 0 || a3 == nil || a2 == 0 {
		return int8(v3)
	}
	p2 := AsObjectP(intPtr(a2))
	pl := (*server.PlayerUpdateData)(p2.UpdateData).Player.Index()
	v4 := uint32(1) << uint(pl)
	v5p := nox_common_playerInfoGetFirst_416EA0()
	if v5p == nil {
		return 0
	}
	for {
		v5 := AsPlayerP(unsafe.Pointer(v5p))
		if v5.Active == 1 {
			v3 = nox_wcscmp((*uint16)(unsafe.Pointer(&v5.NameFinal[0])), a3)
			if v3 == 0 {
				break
			}
		}
		v5p = nox_common_playerInfoGetNext_416EE0(v5p)
		if v5p == nil {
			return 0
		}
	}
	v5 := AsPlayerP(unsafe.Pointer(v5p))
	if v5.Index() == 31 {
		return int8(v3)
	}
	v6 := uint32(uintptr(unsafe.Pointer(v5.PlayerUnit)))
	if v6 == 0 || uint32(a2) == v6 {
		return int8(v3)
	}
	if !nox_xxx_CheckGameplayFlags_417DA0(4) || func() bool {
		v3 = nox_xxx_servCompareTeams_419150(int32(uintptr(unsafe.Pointer(&p2.TeamVal))), int32(uintptr(unsafe.Pointer(&v5.PlayerUnit.TeamVal))))
		return v3 != 0
	}() {
		v7 := (*nox_vote_t)(unsafe.Pointer(uintptr(dword_5d4594_1599656)))
		for v7 != nil && (v7.kind != uint32(a1) || uint32(v7.target) != v6) {
			v7 = v7.next
		}
		if v7 == nil {
			v7 = sub_506A20(a1, a2)
			if v7 == nil {
				return 0
			}
			v7.target = uint32(v6)
			if nox_xxx_CheckGameplayFlags_417DA0(4) {
				v7.field_20 = 1
			}
		}
		v3 = int32(v7.players)
		if (v4 & uint32(v3)) == 0 {
			nc := uint8(v7.count) + 1
			v7.players |= uint32(v4)
			v7.count = uint8(nc)
			v3 = int32(nc)
		}
	}
	return int8(v3)
}

func sub_506F80(a1 *nox_vote_t) {
	v1 := AsObjectP(unsafe.Pointer(uintptr(a1.target)))
	if (v1.ObjFlags & 0x20) != 0 {
		sub_5067B0(a1)
		return
	}
	a1.team = uint32(uintptr(unsafe.Pointer(&v1.TeamVal)))
	if sub_507000(a1) == 1 {
		pi := (*server.PlayerUpdateData)(v1.UpdateData).Player
		nox_xxx_playerCallDisconnect_4DEAB0(int(pi.Index()), 4)
		sub_416770(15, (*uint16)(unsafe.Pointer(&pi.NameFinal[0])), (*int8)(unsafe.Pointer(&pi.SerialBuf[0])))
		sub_5067B0(a1)
	}
}

func sub_507090(a1 *nox_vote_t) {
	nox_xxx_player_4E3CE0()
	if uint32(a1.count) >= uint32(nox_xxx_player_4E3CE0()) {
		for ip := nox_xxx_getFirstPlayerUnit_4DA7C0(); ip != nil; ip = nox_xxx_getNextPlayerUnit_4DA7F0(ip) {
			v3 := (*server.PlayerUpdateData)(asObjectS(ip).UpdateData).Player
			if v3.Field4792 == 1 {
				nox_xxx_playerRespawn_4F7EF0((*nox_object_t)(unsafe.Pointer(v3.PlayerUnit)))
			}
		}
		nox_game_setQuestStage_4E3CD0(0)
		v4 := nox_xxx_getQuestMapFile_4D0F60()
		nox_xxx_mapLoad_4D2450(v4)
		sub_5067B0(a1)
	}
}

func sub_507100(a1 *nox_vote_t) {
	v1 := AsObjectP(unsafe.Pointer(uintptr(a1.target)))
	if v1 == nil || (v1.ObjFlags&0x20) != 0 {
		sub_5067B0(a1)
		return
	}
	pi := (*server.PlayerUpdateData)(v1.UpdateData).Player
	if pi.Field4792 == 0 {
		sub_5067B0(a1)
		return
	}
	if uint32(a1.count) < uint32(a1.needed) {
		v3 := uint32(nox_xxx_player_4E3CE0())
		if v3 <= 1 {
			sub_5067B0(a1)
			return
		}
		if !(uint32(a1.count) >= v3-1 && uint32(a1.count) >= 2) {
			return
		}
	}
	sub_4DCFB0((*nox_object_t)(unsafe.Pointer(v1)))
	sub_416770(15, (*uint16)(unsafe.Pointer(&pi.NameFinal[0])), (*int8)(unsafe.Pointer(&pi.SerialBuf[0])))
	sub_5067B0(a1)
}

func sub_509120(a1 *uint32, a2 int32, a3 *int8) {
	obj := AsObjectP(unsafe.Pointer(a1))
	name, index := obj.ScriptHandler(int(a2), nox_common_gameFlags_check_40A5C0(6291456))
	if name != nil {
		alloc.StrCopyZeroP(name[:], (*byte)(unsafe.Pointer(a3)))
	} else if index != nil {
		*index = int32(nox_script_indexByEvent(a3))
	}
}

func sub_5096F0() int32 {
	result := sub_40A1A0()
	if result == 0 {
		return int32(result)
	}
	if nox_common_gameFlags_check_40A5C0(4096) {
		v1 := sub_4E8E50()
		nox_xxx_mapLoad_4D2450((*int8)(unsafe.Pointer(v1)))
		s, freeS := alloc.CString("chklimit.c:AutoExitToNextMap")
		nox_xxx_netPrintLineToAll_4DA390((*int8)(unsafe.Pointer(s)))
		freeS()
		for v2p := nox_xxx_getFirstPlayerUnit_4DA7C0(); v2p != nil; v2p = nox_xxx_getNextPlayerUnit_4DA7F0(v2p) {
			v3 := (*server.PlayerUpdateData)(asObjectS(v2p).UpdateData)
			if v3.Field78 == 0 && v3.Player.Field4792 == 1 {
				sub_4D60E0(int32(uintptr(unsafe.Pointer(v2p))))
			}
		}
		return sub_40A1F0(0)
	}
	if sub_40A300() == 0 {
		if nox_common_gameFlags_check_40A5C0(96) {
			sub_5099B0()
			return sub_40A1F0(0)
		}
		if nox_common_gameFlags_check_40A5C0(272) {
			sub_5098A0()
			return sub_40A1F0(0)
		}
		if nox_common_gameFlags_check_40A5C0(1024) {
			sub_5095E0()
		}
		return sub_40A1F0(0)
	}
	nox_xxx_setGameFlags_40A4D0(0x4000000)
	v6, freeV6 := alloc.New(positionPacket{})
	defer freeV6()
	v6.Op = 154
	for v4p := nox_xxx_getFirstPlayerUnit_4DA7C0(); v4p != nil; v4p = nox_xxx_getNextPlayerUnit_4DA7F0(v4p) {
		v4 := asObjectS(v4p)
		if v5 := (*server.PlayerUpdateData)(v4.UpdateData); v5 != nil {
			pi := v5.Player
			v6.X.set(uint16(int64(pi.Pos3632Vec.X)))
			v6.Y.set(uint16(int64(pi.Pos3632Vec.Y)))
			nox_netlist_addToMsgListCli_40EBC0(int(pi.Index()), 1, (*uint8)(unsafe.Pointer(v6)), 5)
		}
		nox_xxx_aud_501960(582, v4p, 2, int32(v4.NetCode))
	}
	return sub_40A1F0(0)
}

