package legacy

/*
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME5_2.h"
#include "client__gui__guiinv.h"
#include "client__gui__servopts__playrlst.h"
#include "common__crypt.h"
#include "common__magic__speltree.h"
#include "server__ability__ability.h"
#include "server__magic__plyrgide.h"
#include "server__magic__plyrspel.h"
#include "server__system__server.h"

extern unsigned int nox_player_netCode_85319C;

static size_t g305_fread(void* dst, size_t sz) {
	return nox_xxx_fileReadWrite_426AC0_file3_fread(dst, sz);
}
static int g305_call_fn1(void* fn, void* a1) {
	return ((int (*)(void*))fn)(a1);
}
static int g305_call_xfer(void* fn, void* obj) {
	return ((int (*)(void*, uint32_t))fn)(obj, 0);
}
*/
import "C"
import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_unused_418840
func nox_xxx_unused_418840() C.int {
	v0 := 0
	v1 := unsafe.Pointer(C.sub_416640())
	v2 := unsafe.Pointer(C.sub_4165B0())
	C.nox_server_teamsZzz_419030(1)
	v3 := (*[27]uint16)(v2)[26] & 0x3FFF
	v3 |= 0x8000
	(*[27]uint16)(v2)[26] = v3
	for i := C.sub_425A50(); i != nil; i = C.sub_425A60(i) {
		if v0 >= int((*[53]uint8)(v1)[52]) {
			break
		}
		v5 := C.nox_xxx_teamCreate_4186D0(0)
		i.team = C.uint32_t(uintptr(unsafe.Pointer(v5)))
		if v5 != nil {
			C.sub_418800((*C.wchar2_t)(unsafe.Pointer(v5)), &i.name[0], 0)
			C.sub_418830(C.int(i.team), i.id)
			C.sub_4184D0(v5)
			v0++
			for j := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); j != nil; j = C.nox_xxx_getNextPlayerUnit_4DA7F0(j) {
				jp := unsafe.Pointer(j)
				ud := (*server.PlayerUpdateData)(AsObjectP(jp).UpdateData)
				v7 := ud.Player
				if v7.NetCodeVal != uint32(C.nox_player_netCode_85319C) ||
					!bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
					v8 := v7.Field3680
					if (v8&1) == 0 || (v8&0x20) != 0 {
						v9 := int32(v7.Field2068)
						if v9 != 0 && v9 == int32(i.id) {
							C.nox_xxx_createAtImpl_4191D0(C.uchar(uint8(asTeamP(intPtr(C.int(i.team))).IDVal)), unsafe.Pointer(&AsObjectP(jp).TeamVal), 1, C.int(AsObjectP(jp).NetCode), 0)
						}
					}
				}
			}
		}
	}
	for k := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); k != nil; k = C.nox_xxx_getNextPlayerUnit_4DA7F0(k) {
		kp := unsafe.Pointer(k)
		if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&AsObjectP(kp).TeamVal)))) == 0 {
			ud := (*server.PlayerUpdateData)(AsObjectP(kp).UpdateData)
			v11 := ud.Player
			if (v11.NetCodeVal != uint32(C.nox_player_netCode_85319C) ||
				!bool(C.nox_common_getEngineFlag(C.NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING))) &&
				(v11.Field3680&1) == 0 {
				C.nox_xxx_playerGoObserver_4E6860((*C.nox_playerInfo)(unsafe.Pointer(v11)), 0, 0)
			}
		}
	}
	C.nox_xxx_SetGameplayFlag_417D50(4)
	return 1
}

//export sub_418A40
func sub_418A40(a1 *C.wchar2_t) *C.char {
	v1 := C.nox_server_teamFirst_418B10()
	for v1 != nil {
		if C._nox_wcsicmp((*C.wchar2_t)(unsafe.Pointer(v1)), a1) == 0 {
			return (*C.char)(unsafe.Pointer(v1))
		}
		v1 = C.nox_server_teamNext_418B60(v1)
	}
	return nil
}

//export nox_xxx_teamRenameMB_418CD0
func nox_xxx_teamRenameMB_418CD0(a1 *C.wchar2_t, a2 *C.wchar2_t) {
	if a1 == nil {
		return
	}
	a1p := unsafe.Pointer(a1)
	C.sub_457010(C.int(uintptr(a1p)), a2)
	(*[18]uint32)(a1p)[17] = 0
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		pkt, freePacket := alloc.New(teamRenamePacket{})
		defer freePacket()
		pkt.teamCommand = makeTeamCommand(4, uint32(uint8(asTeamP(a1p).IDVal)))
		C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&pkt.Name[0])), a2)
		C.nox_xxx_netSendPacket1_4E5390(159, C.int(uintptr(unsafe.Pointer(pkt))), C.int(unsafe.Sizeof(*pkt)), 0, 1)
	}
	C.nox_wcscpy(a1, a2)
}

//export sub_418D80
func sub_418D80(a1 C.int) {
	if a1 == 0 || C.sub_418BC0(a1) <= 0 {
		return
	}
	a1p := intPtr(a1)
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) {
		pkt, freePacket := alloc.New(teamCommand{})
		defer freePacket()
		*pkt = makeTeamCommand(5, uint32(uint8(asTeamP(a1p).IDVal)))

		C.nox_xxx_netSendPacket1_4E5390(159, C.int(uintptr(unsafe.Pointer(pkt))), C.int(unsafe.Sizeof(*pkt)), 0, 1)
	}
	for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
		ip := unsafe.Pointer(i)
		netCode := C.int(AsPlayerP(ip).NetCodeVal)
		v3 := C.nox_xxx_objGetTeamByNetCode_418C80(netCode)
		if v3 != nil && (*[5]uint8)(unsafe.Pointer(v3))[4] == uint8(asTeamP(a1p).IDVal) {
			C.sub_4571A0(netCode, 0)
			C.sub_418E40(a1p, unsafe.Pointer(v3))
		}
	}
}

//export sub_4190F0
func sub_4190F0(a1 *C.wchar2_t) C.int {
	v1 := C.nox_server_teamFirst_418B10()
	for v1 != nil {
		if C._nox_wcsicmp((*C.wchar2_t)(unsafe.Pointer(v1)), a1) == 0 {
			return 1
		}
		v1 = C.nox_server_teamNext_418B60(v1)
	}
	return 0
}

//export nox_xxx_netChangeTeamMb_419570
func nox_xxx_netChangeTeamMb_419570(a1p unsafe.Pointer, a2 C.int) {
	if a1p == nil {
		return
	}
	tid := (*[5]uint8)(a1p)[4]
	v2 := C.nox_xxx_getTeamByID_418AB0(C.int(tid))
	if v2 == nil {
		return
	}
	if C.nox_xxx_teamCompare2_419180(a1p, C.uchar(tid)) == 0 {
		return
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) && bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		C.nox_common_playerInfoGetByID_417040(a2)
		C.sub_4571A0(a2, 0)
		pkt, freePacket := alloc.New(teamCommand{})
		defer freePacket()
		*pkt = makeTeamCommand(2, uint32(a2))

		C.nox_xxx_netSendPacket1_4E5390(159, C.int(uintptr(unsafe.Pointer(pkt))), C.int(unsafe.Sizeof(*pkt)), 0, 1)
	}
	v2p := unsafe.Pointer(v2)
	C.sub_418E40(v2p, a1p)
	(*[16]uint32)(v2p)[12] = (*[16]uint32)(v2p)[12] - 1
	if (C.sub_40A740() != 0 || bool(C.nox_common_gameFlags_check_40A5C0(0x8000))) && C.sub_418BC0(C.int(uintptr(v2p))) == 0 {
		if bool(C.nox_common_gameFlags_check_40A5C0(96)) ||
			(bool(C.nox_common_gameFlags_check_40A5C0(16)) && bool(C.nox_xxx_CheckGameplayFlags_417DA0(4))) {
			(*[16]uint32)(v2p)[15] = 0
			C.sub_418800((*C.wchar2_t)(v2p), (*C.wchar2_t)(memmap.PtrOff(0x5D4594, 527664)), 0)
		} else {
			C.sub_418F20(v2, 1)
		}
	}
}

//export sub_4196D0
func sub_4196D0(a1p unsafe.Pointer, a2p unsafe.Pointer, a3 C.int, a4 C.int) C.int {
	if a1p == nil || a2p == nil || C.nox_xxx_teamCompare2_419180(a1p, C.uchar((*[5]uint8)(a1p)[4])) == 0 {
		return 0
	}
	C.nox_common_playerInfoGetByID_417040(a3)
	if bool(C.nox_common_gameFlags_check_40A5C0(1)) && bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		pkt, freePacket := alloc.New(teamMemberPacket{})
		defer freePacket()
		pkt.teamCommand = makeTeamCommand(3, uint32(uint8(asTeamP(a2p).IDVal)))
		pkt.Member = uint16(a3)
		C.nox_xxx_netSendPacket1_4E5390(159, C.int(uintptr(unsafe.Pointer(pkt))), C.int(unsafe.Sizeof(*pkt)), 0, 1)
		C.sub_4571A0(a3, C.int(uint8(asTeamP(a2p).IDVal)))
	}
	v5 := C.nox_xxx_getTeamByID_418AB0(C.int((*[5]uint8)(a1p)[4]))
	v5p := unsafe.Pointer(v5)
	(*[13]uint32)(v5p)[12] = (*[13]uint32)(v5p)[12] - 1
	C.sub_418E40(v5p, a1p)
	C.nox_xxx_createAtImpl_4191D0(C.uchar(uint8(asTeamP(a2p).IDVal)), a1p, 0, a3, a4)
	if uint32(a3) == uint32(C.nox_player_netCode_85319C) {
		C.sub_455E70(C.uchar(uint8(asTeamP(a2p).IDVal)))
	}
	return 1
}

//export nox_xxx_cliPlrInfoLoadFromFile_41A2E0
func nox_xxx_cliPlrInfoLoadFromFile_41A2E0(path *C.char, pind C.int) C.int {
	pl := C.nox_common_playerInfoFromNum_417090(pind)
	if pl == nil {
		return 0
	}
	plp := unsafe.Pointer(pl)
	v3 := uintptr(unsafe.Pointer(AsPlayerP(plp).PlayerUnit))
	if v3 == 0 {
		return 0
	}
	v3p := intPtr(C.int(v3))
	v3obj := (*C.nox_object_t)(v3p)
	v4 := AsPlayerP(plp).Info().C()
	if C.nox_xxx_cryptOpen_426910(path, 1, 27) == 0 {
		return 0
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		C.nox_xxx_set_god_4EF500(0)
	}
	hp := uint16(C.nox_xxx_unitGetHP_4EE780(v3obj))
	*memmap.PtrUint32(0x5D4594, 527696) = uint32(hp)
	mp := uint16(C.nox_xxx_unitGetOldMana_4EEC80(C.int(v3)))
	*memmap.PtrUint32(0x5D4594, 527700) = uint32(mp)
	C.sub_4EFF10(C.int(v3))
	C.sub_419E10(v3obj, 1)

	header, freeBuf := alloc.New(saveSectionHeader{})
	defer freeBuf()
	for {
		header.ID = 0
		C.g305_fread(unsafe.Pointer(&header.ID), 4)
		a2b := header.ID
		if a2b == 0 {
			C.nox_xxx_cryptClose_4269F0()
			C.sub_4EF140(C.int(v3))
			v10 := uint32(uint16(C.nox_xxx_unitGetMaxHP_4EE7A0(C.int(v3))))
			C.nox_xxx_unitDamageClear_4EE5E0(v3obj, C.int(v10-memmap.Uint32(0x5D4594, 527696)))
			v11 := uint32(uint16(C.nox_xxx_playerGetMaxMana_4EECB0(C.int(v3))))
			C.nox_xxx_playerManaSub_4EEBF0(C.int(v3), C.int(v11-memmap.Uint32(0x5D4594, 527700)))
			C.nox_xxx_playerHP_4EE730(C.int(v3))
			C.sub_419E10(v3obj, 0)
			return 1
		}
		header.Size = 0
		C.nox_xxx_fileCryptReadCrcMB_426C20((*C.uchar)(unsafe.Pointer(&header.Size)), 4)
		a1b := C.int(header.Size)
		var ok C.int
		switch a2b {
		case 0x2:
			ok = sub_41A590(v3p, v4)
		case 0x3:
			ok = sub_41AA30(v3p, v4)
		case 0x4:
			ok = sub_41AC30(v3p, v4)
		case 0x5:
			ok = nox_xxx_guiSpellbook_41B660(v3p, v4)
		case 0x6:
			ok = C.nox_xxx_guiEnchantment_41B9C0(v3p, v4)
		case 0x8:
			ok = nox_xxx_guiFieldbook_41B420(v3p, v4)
		case 0x9:
			ok = C.sub_41BEC0(v3p, v4)
		case 0xa:
			ok = C.sub_41C080(v3p, v4)
		case 0xb:
			ok = C.sub_41C200(v3p, C.int(uintptr(v4)))
		default:
			C.nox_xxx_cryptSeekCur_40E0A0(a1b)
			continue
		}
		if ok == 0 {
			v8 := uint32(uintptr(unsafe.Pointer(AsObjectP(v3p).InvFirstItem)))
			for v8 != 0 {
				v9 := uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(v8))).InvNextItem)))
				C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(intPtr(C.int(v8))))
				v8 = v9
			}
			C.sub_419E10(v3obj, 0)
			C.nox_xxx_cryptClose_4269F0()
			return 0
		}
	}
}

//export nox_xxx_plrLoad_41A480
func nox_xxx_plrLoad_41A480(a1 *C.char) C.int {
	path, freeV7 := alloc.New([1024]C.char{})
	defer freeV7()
	C.strcpy(&path[0], a1)
	if C.nox_xxx_cryptOpen_426910(a1, 1, 27) == 0 {
		return 0
	}
	C.sub_4602F0()
	header, freeBuf := alloc.New(saveSectionHeader{})
	defer freeBuf()
	for {
		C.g305_fread(unsafe.Pointer(&header.ID), 4)
		v5 := header.ID
		if v5 == 0 {
			break
		}
		C.nox_xxx_fileCryptReadCrcMB_426C20((*C.uchar)(unsafe.Pointer(&header.Size)), 4)
		v6 := C.int(header.Size)
		if memmap.Uint32(0x587000, 55936) == 0 {
			C.nox_xxx_cryptSeekCur_40E0A0(v6)
			continue
		}
		v2 := 0
		for {
			off := uintptr(55936 + 12*v2)
			if v5 == memmap.Uint32(0x587000, off+4) {
				fn := intPtr(C.int(memmap.Uint32(0x587000, off+8)))
				if C.g305_call_fn1(fn, nil) == 0 {
					C.nox_xxx_cryptClose_4269F0()
					return 0
				}
				break
			}
			v4 := memmap.Uint32(0x587000, off+12)
			v2++
			if v4 == 0 {
				C.nox_xxx_cryptSeekCur_40E0A0(v6)
				break
			}
		}
	}
	C.nox_xxx_cryptClose_4269F0()
	C.strcpy((*C.char)(memmap.PtrOff(0x85B3FC, 10984)), &path[0])
	return 1
}

//export sub_41A590
func sub_41A590(a1p unsafe.Pointer, a2p unsafe.Pointer) C.int {
	if a2p == nil {
		return 0
	}
	v2 := a2p
	info := (*savedPlayerInfo)(v2)
	var v3 *server.PlayerUpdateData
	var v4 *server.Player
	if a1p != nil {
		v3 = (*server.PlayerUpdateData)(AsObjectP(a1p).UpdateData)
		if v3 != nil {
			v4 = v3.Player
		}
	}
	tmp, freeTmp := alloc.New(playerInfoTransfer{})
	defer freeTmp()
	tmp.Version = 5
	C.g305_fread(unsafe.Pointer(&tmp.Version), 2)
	ver := tmp.Version
	if ver > 5 {
		return 0
	}
	if ver >= 5 {
		var v13 int32
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			v13 = 4
		} else {
			if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
				v13 = 1
			} else {
				v13 = 2
			}
		}
		tmp.ModeOrLives = uint32(v13)
		C.g305_fread(unsafe.Pointer(&tmp.ModeOrLives), 4)
		v13 = int32(tmp.ModeOrLives)
		if v4 != nil && v4.PlayerInd != 31 {
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				if v13 != 4 {
					C.nox_xxx_playerCallDisconnect_4DEAB0(C.int(v4.PlayerInd), 1)
					return 0
				}
			} else if v13 == 4 {
				C.nox_xxx_playerCallDisconnect_4DEAB0(C.int(v4.PlayerInd), 1)
				return 0
			}
		}
	}

	tmp.NameLen = uint8(C.nox_wcslen((*C.wchar2_t)(v2)))
	C.g305_fread(unsafe.Pointer(&tmp.NameLen), 1)
	nameLen := int(tmp.NameLen)
	if nameLen >= 0x19 {
		return 0
	}
	C.g305_fread(v2, C.size_t(2*nameLen))
	info.Name[nameLen] = [2]byte{}
	if v3 != nil {
		pl := v3.Player
		C.nox_wcscpy((*C.wchar2_t)(unsafe.Pointer(&pl.NameFinal[0])), (*C.wchar2_t)(v2))
	}
	if C.nox_crypt_IsReadOnly() == 1 && v3 != nil {
		v6 := C.nox_wcslen((*C.wchar2_t)(v2))
		v7 := C.nox_xxx_protectionStringCRCLen_56FAE0((*C.int)(v2), C.uint(2*v6))
		pl := v3.Player
		C.nox_xxx_playerResetProtectionCRC_56F7D0(C.int(pl.ProtPlayerOrigName), v7)
	}
	C.g305_fread(unsafe.Pointer(&info.Values[0]), 4)
	C.g305_fread(unsafe.Pointer(&info.Values[1]), 4)
	if C.nox_crypt_IsReadOnly() == 1 && v3 != nil {
		pl := v3.Player
		C.sub_56F780(C.int(pl.ProtPlayerField2239), C.int(binary.LittleEndian.Uint32(info.Values[1][:])))
		C.sub_56F780(C.int(pl.ProtPlayerField2235), C.int(binary.LittleEndian.Uint32(info.Values[0][:])))
	}
	C.g305_fread(unsafe.Pointer(&info.Values[2]), 4)
	C.g305_fread(unsafe.Pointer(&info.Values[3]), 4)
	C.g305_fread(unsafe.Pointer(&info.Class), 1)
	if C.nox_crypt_IsReadOnly() == 1 && v3 != nil {
		pl := v3.Player
		C.sub_56F820(C.int(pl.ProtPlayerClass), C.uchar(info.Class))
	}
	C.g305_fread(unsafe.Pointer(&info.Female), 1)
	C.g305_fread(unsafe.Pointer(&info.Colors.Hair), 3)
	C.g305_fread(unsafe.Pointer(&info.Colors.Skin), 3)
	C.g305_fread(unsafe.Pointer(&info.Colors.Mustache), 3)
	C.g305_fread(unsafe.Pointer(&info.Colors.Goatee), 3)
	C.g305_fread(unsafe.Pointer(&info.Colors.Beard), 3)
	if ver >= 2 {
		C.g305_fread(unsafe.Pointer(&info.Colors.Pants), 1)
		C.g305_fread(unsafe.Pointer(&info.Colors.Shirt1), 1)
		C.g305_fread(unsafe.Pointer(&info.Colors.Shirt2), 1)
		C.g305_fread(unsafe.Pointer(&info.Colors.Shoes1), 1)
		C.g305_fread(unsafe.Pointer(&info.Colors.Shoes2), 1)
	}
	if C.nox_crypt_IsReadOnly() == 1 && a1p != nil {
		v9 := C.nox_common_playerInfoGetByID_417040(C.int(AsObjectP(a1p).NetCode))
		if v9 != nil {
			C.nox_xxx_playerInitColors_461460(v9)
		}
	}
	C.g305_fread(unsafe.Pointer(&info.Field2273), 1)
	if ver >= 3 {
		v13 := uint32(0)
		if v3 != nil {
			v13 = v3.Field80
		}
		tmp.ModeOrLives = v13
		C.g305_fread(unsafe.Pointer(&tmp.ModeOrLives), 4)
		v13 = tmp.ModeOrLives
		if C.nox_crypt_IsReadOnly() == 1 && v3 != nil {
			v3.Field80 = v13
		}
		cs, freeCs := alloc.CString("MaxExtraLives")
		v12 := C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(cs)))
		freeCs()
		v10 := uint32(C.nox_float2int(C.float(v12)))
		if v3 != nil && v3.Field80 > v10 {
			return 0
		}
		if uint16(ver) == 3 {
			for k := 0; k < 9; k++ {
				C.g305_fread(unsafe.Pointer(&tmp.Value), 4)
			}
		}
	}
	if C.nox_crypt_IsReadOnly() == 1 {
		C.sub_4D6000((*C.nox_object_t)(a1p))
	}
	if ver >= 4 {
		val := uint32(0)
		if v4 != nil {
			val = v4.Field4696
		}
		tmp.Value = val
		C.g305_fread(unsafe.Pointer(&tmp.Value), 4)
		val = tmp.Value
		if C.nox_crypt_IsReadOnly() == 1 {
			if v4 != nil {
				v4.Field4696 = val
			}
			if C.nox_crypt_IsReadOnly() == 1 && v3 != nil {
				pl := v3.Player
				C.sub_4D7450(C.int(pl.PlayerInd), C.short(pl.Field4696))
			}
		}
	}
	return 1
}

//export sub_41AA30
func sub_41AA30(a1p unsafe.Pointer, a2p unsafe.Pointer) C.int {
	v1 := a1p
	v1i := C.int(uintptr(v1))
	v1obj := (*C.nox_object_t)(v1)
	v2 := intPtr(C.int(uint32(uintptr(AsObjectP(v1).UpdateData))))
	if C.nox_common_playerInfoGetByID_417040(C.int(AsObjectP(v1).NetCode)) == nil {
		return 0
	}
	tmp, freeTmp := alloc.New(playerStatsTransfer{})
	defer freeTmp()
	tmp.Version = 2
	C.g305_fread(unsafe.Pointer(&tmp.Version), 2)
	ver := tmp.Version
	if ver > 2 {
		return 0
	}
	flag := uint8(1)
	if !bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		flag = 0
	}
	tmp.Enabled = flag
	C.g305_fread(unsafe.Pointer(&tmp.Enabled), 1)
	if tmp.Enabled != 0 {
		if !bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			return 0
		}
		tmp.MaxValue = uint16(C.nox_xxx_unitGetMaxHP_4EE7A0(v1i))
		C.g305_fread(unsafe.Pointer(&tmp.MaxValue), 2)
		if C.nox_crypt_IsReadOnly() == 1 {
			hp := tmp.MaxValue
			C.nox_xxx_unitSetMaxHP_4EE7C0(v1i, C.short(hp))
			C.nox_xxx_unitSetHP_4E4560(v1obj, C.ushort(hp))
		}
		tmp.MaxValue = uint16(C.nox_xxx_playerGetMaxMana_4EECB0(v1i))
		C.g305_fread(unsafe.Pointer(&tmp.MaxValue), 2)
		if C.nox_crypt_IsReadOnly() == 1 {
			C.nox_xxx_playerSetMaxMana_4EECD0(v1i, C.short(tmp.MaxValue))
			C.nox_xxx_playerManaRefresh_4EECF0(v1i)
		}
		*memmap.PtrUint32(0x5D4594, 527696) = uint32(*(*uint16)(intPtr(C.int(uint32(uintptr(unsafe.Pointer(AsObjectP(v1).HealthData)))))))
		C.g305_fread(memmap.PtrOff(0x5D4594, 527696), 2)
		*memmap.PtrUint32(0x5D4594, 527700) = uint32((*[3]uint16)(v2)[2])
		C.g305_fread(memmap.PtrOff(0x5D4594, 527700), 2)
		tmp.Poison = AsObjectP(v1).Poison540
		C.g305_fread(unsafe.Pointer(&tmp.Poison), 1)
		if C.nox_crypt_IsReadOnly() == 1 {
			C.nox_xxx_setSomePoisonData_4EEA90(v1i, C.int(tmp.Poison))
		}
		C.g305_fread(unsafe.Pointer(&AsObjectP(v1).Field541), 1)
		C.g305_fread(unsafe.Pointer(&AsObjectP(v1).Field542), 2)
		C.g305_fread(unsafe.Pointer(&AsObjectP(v1).Experience), 4)
		if C.nox_crypt_IsReadOnly() == 1 {
			pl := intPtr(C.int(uint32(uintptr(unsafe.Pointer(asPlayerUpdate(v2).Player)))))
			C.sub_56F8C0(C.int(AsPlayerP(pl).ProtUnitExperience), C.float(AsObjectP(v1).Experience))
			C.sub_4D81A0(v1i)
		}
		if ver >= 2 {
			C.g305_fread(unsafe.Pointer(&AsObjectP(v1).Direction1), 2)
			if C.nox_crypt_IsReadOnly() == 1 {
				AsObjectP(v1).Direction2 = AsObjectP(v1).Direction1
			}
		}
	}
	return 1
}

//export sub_41AC30
func sub_41AC30(a1p unsafe.Pointer, a2p unsafe.Pointer) C.int {
	v1 := a1p
	v1i := C.int(uintptr(v1))
	v1obj := (*C.nox_object_t)(v1)
	v40 := (*server.PlayerUpdateData)(AsObjectP(v1).UpdateData)
	if memmap.Uint32(0x5D4594, 527704) == 0 {
		cs, freeCs := alloc.CString("Glyph")
		*memmap.PtrUint32(0x5D4594, 527704) = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(cs))))
		freeCs()
	}
	if C.nox_crypt_IsReadOnly() == 1 {
		C.sub_4EF140(v1i)
	}
	tmp, freeTmp := alloc.New(inventoryTransfer{})
	defer freeTmp()
	name, freeV46 := alloc.New([256]C.char{})
	defer freeV46()

	tmp.Version = 3
	C.g305_fread(unsafe.Pointer(&tmp.Version), 2)
	ver := tmp.Version
	if ver > 3 {
		return 0
	}
	v36 := uint8(1)
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		v36 = 0
	}
	tmp.Enabled = v36
	C.g305_fread(unsafe.Pointer(&tmp.Enabled), 1)
	if tmp.Enabled != 0 {
		if !bool(C.nox_common_gameFlags_check_40A5C0(2048)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			return 0
		}
		pl := unsafe.Pointer(v40.Player)
		tmp.Gold = AsPlayerP(pl).GoldVal
		C.g305_fread(unsafe.Pointer(&tmp.Gold), 4)
		if C.nox_crypt_IsReadOnly() == 1 {
			v3 := C.nox_xxx_playerGetGold_4FA6B0(v1i)
			C.nox_xxx_playerSubGold_4FA5D0(v1i, C.uint(v3))
			C.nox_xxx_playerAddGold_4FA590(v1i, C.int(tmp.Gold))
		}
		if C.nox_crypt_IsReadOnly() != 0 {
			v21 := uint32(uintptr(unsafe.Pointer(AsObjectP(v1).InvFirstItem)))
			for v21 != 0 {
				v22 := uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(v21))).InvNextItem)))
				C.nox_xxx_delayedDeleteObject_4E5CC0((*C.nox_object_t)(intPtr(C.int(v21))))
				v21 = v22
			}
			C.g305_fread(unsafe.Pointer(&tmp.Count), 4)
			k := int32(tmp.Count)
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && k > 2560 {
				return 0
			}
			for v23 := int32(0); v23 < k; v23++ {
				C.g305_fread(unsafe.Pointer(&tmp.NameLen), 1)
				slen := int(tmp.NameLen)
				C.g305_fread(unsafe.Pointer(&name[0]), C.size_t(slen))
				name[slen] = 0
				v24 := C.nox_xxx_newObjectByTypeID_4E3810(&name[0])
				if v24 == nil {
					return 0
				}
				v25 := unsafe.Pointer(v24)
				if C.g305_call_xfer(intPtr(C.int((*[177]uint32)(v25)[176])), v25) == 0 {
					return 0
				}
				(*[15]uint32)(v25)[14] = 1161297920
				(*[16]uint32)(v25)[15] = 1161297920
				if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && C.sub_4F2590(C.int(uintptr(v25))) == 0 {
					return 0
				}
				C.nox_xxx_servMapLoadPlaceObj_4F3F50(v24, v1i, nil)
				C.nox_xxx_unitsNewAddToList_4DAC00()
				if C.nox_xxx_inventoryServPlace_4F36F0(v1obj, v24, 1, 1) == 0 {
					if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
						return 0
					}
					C.nox_xxx_delayedDeleteObject_4E5CC0(v24)
				}
				v26 := (*[5]uint32)(v25)[4]
				if (v26&0x20) == 0 && (v26&0x100) != 0 {
					C.nox_xxx_playerTryDequip_4F2FB0(v1obj, v24)
				}
			}
			C.g305_fread(unsafe.Pointer(&tmp.Equipped), 1)
			eqCnt := int(tmp.Equipped)
			for v27 := 0; v27 < eqCnt; v27++ {
				C.g305_fread(unsafe.Pointer(&tmp.ObjectID), 4)
				v37 := tmp.ObjectID
				for i := uint32(uintptr(unsafe.Pointer(AsObjectP(v1).InvFirstItem))); i != 0; i = uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(i))).InvNextItem))) {
					if uint32(AsObjectP(intPtr(C.int(i))).ScriptIDVal) == v37 {
						C.nox_xxx_playerTryEquip_4F2F70(v1obj, (*C.nox_object_t)(intPtr(C.int(i))))
					}
				}
			}
			if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
				C.sub_467750(0, 0)
				C.sub_467740(0)
			}
			C.g305_fread(unsafe.Pointer(&tmp.ObjectID), 4)
			v37 := tmp.ObjectID
			if v37 != 0 {
				for v29 := uint32(uintptr(unsafe.Pointer(AsObjectP(v1).InvFirstItem))); v29 != 0; v29 = uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(v29))).InvNextItem))) {
					if uint32(AsObjectP(intPtr(C.int(v29))).ScriptIDVal) == v37 {
						C.nox_xxx_netSendSecondaryWeapon_4D9670(C.int(AsPlayerP(pl).PlayerInd), (*C.uint32_t)(intPtr(C.int(v29))), 0)
						break
					}
				}
			}
			if ver >= 2 {
				C.g305_fread(unsafe.Pointer(&tmp.ObjectID), 4)
				v37 = tmp.ObjectID
				if v37 != 0 {
					for v30 := uint32(uintptr(unsafe.Pointer(AsObjectP(v1).InvFirstItem))); v30 != 0; v30 = uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(v30))).InvNextItem))) {
						if uint32(AsObjectP(intPtr(C.int(v30))).ScriptIDVal) == v37 {
							C.nox_xxx_netMsgLastQuiver_4D96B0(C.int(AsPlayerP(pl).PlayerInd), (*C.uint32_t)(intPtr(C.int(v30))))
							break
						}
					}
				}
			}
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				for j := C.nox_xxx_inventoryGetFirst_4E7980(v1i); j != 0; j = C.nox_xxx_inventoryGetNext_4E7990(j) {
					jp := intPtr(j)
					(*[12]uint32)(jp)[11] = uint32(C.nox_server_NextObjectScriptID())
					(*[12]uint32)(jp)[10] = (*[12]uint32)(jp)[9]
				}
			}
		} else {
			k := int32(0)
			for v4 := uint32(uintptr(unsafe.Pointer(AsObjectP(v1).InvFirstItem))); v4 != 0; v4 = uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(v4))).InvNextItem))) {
				if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) || C.sub_41B3E0(C.int(v4)) != 0 {
					k++
				}
			}
			tmp.Count = uint32(k)
			C.g305_fread(unsafe.Pointer(&tmp.Count), 4)
			v5 := int32(0)
			if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
				v5 = int32(C.sub_41B3B0())
			}
			if k != v5 || !bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
				for v15 := uint32(uintptr(unsafe.Pointer(AsObjectP(v1).InvFirstItem))); v15 != 0; v15 = uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(v15))).InvNextItem))) {
					if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) || C.sub_41B3E0(C.int(v15)) != 0 {
						v15obj := (*C.nox_object_t)(intPtr(C.int(v15)))
						uname := C.nox_xxx_getUnitName_4E39D0(v15obj)
						slen := uint8(C.strlen(uname))
						tmp.NameLen = slen
						C.g305_fread(unsafe.Pointer(&tmp.NameLen), 1)
						C.g305_fread(unsafe.Pointer(C.nox_xxx_getUnitName_4E39D0(v15obj)), C.size_t(slen))
						if C.g305_call_xfer(intPtr(C.int(uint32(uintptr(AsObjectP(intPtr(C.int(v15))).Xfer)))), intPtr(C.int(v15))) == 0 {
							return 0
						}
					}
				}
			} else {
				for v6 := C.int(0); v6 < 20; v6++ {
					for v7 := C.int(0); v7 < 4; v7++ {
						v8 := int(C.sub_467810(v7, v6))
						if v8 > 0 {
							v9 := unsafe.Pointer(C.sub_467870(v7, v6))
							for v10 := 0; v10 < v8; v10++ {
								v12 := C.nox_xxx_equipedItemByCode_4F7920(v1i, C.int(unsafe.Slice((*int32)(v9), v8)[v10]))
								if v12 == 0 {
									return 0
								}
								v12p := intPtr(v12)
								v12obj := (*C.nox_object_t)(v12p)
								uname := C.nox_xxx_getUnitName_4E39D0(v12obj)
								slen := uint8(C.strlen(uname))
								tmp.NameLen = slen
								C.g305_fread(unsafe.Pointer(&tmp.NameLen), 1)
								C.g305_fread(unsafe.Pointer(C.nox_xxx_getUnitName_4E39D0(v12obj)), C.size_t(slen))
								if C.g305_call_xfer(intPtr(C.int(uint32(uintptr(AsObjectP(v12p).Xfer)))), v12p) == 0 {
									return 0
								}
							}
						}
					}
				}
			}
			l := uint8(0)
			for v17 := uint32(uintptr(unsafe.Pointer(AsObjectP(v1).InvFirstItem))); v17 != 0; v17 = uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(v17))).InvNextItem))) {
				if (uint32(AsObjectP(intPtr(C.int(v17))).ObjFlags) & 0x100) != 0 {
					l++
				}
			}
			tmp.Equipped = l
			C.g305_fread(unsafe.Pointer(&tmp.Equipped), 1)
			m := uint32(0)
			for m = uint32(uintptr(unsafe.Pointer(AsObjectP(v1).InvFirstItem))); m != 0; m = uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(m))).InvNextItem))) {
				if (uint32(AsObjectP(intPtr(C.int(m))).ObjFlags) & 0x100) != 0 {
					C.g305_fread(unsafe.Pointer(&AsObjectP(intPtr(C.int(m))).ScriptIDVal), 4)
				}
			}
			v19 := uint32(C.sub_4678B0())
			v37 := uint32(0)
			if v19 != 0 {
				for m = uint32(uintptr(unsafe.Pointer(AsObjectP(v1).InvFirstItem))); m != 0; m = uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(m))).InvNextItem))) {
					if AsObjectP(intPtr(C.int(m))).NetCode == v19 {
						v37 = uint32(AsObjectP(intPtr(C.int(m))).ScriptIDVal)
						break
					}
				}
			}
			tmp.ObjectID = v37
			C.g305_fread(unsafe.Pointer(&tmp.ObjectID), 4)
			v20 := uint32(C.sub_4678C0())
			v37 = 0
			if v20 != 0 {
				for m = uint32(uintptr(unsafe.Pointer(AsObjectP(v1).InvFirstItem))); m != 0; m = uint32(uintptr(unsafe.Pointer(AsObjectP(intPtr(C.int(m))).InvNextItem))) {
					if AsObjectP(intPtr(C.int(m))).NetCode == v20 {
						v37 = uint32(AsObjectP(intPtr(C.int(m))).ScriptIDVal)
						break
					}
				}
			}
			tmp.ObjectID = v37
			C.g305_fread(unsafe.Pointer(&tmp.ObjectID), 4)
		}
		if ver < 3 {
			v40.CurTraps &^= 0xff
		} else {
			C.g305_fread(unsafe.Pointer(&v40.CurTraps), 1)
		}
		if C.nox_crypt_IsReadOnly() == 1 && bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			v40.CurTraps &^= 0xff
		}
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && C.sub_4F2C30(v1i) == 0 {
		return 0
	}
	pl := unsafe.Pointer(v40.Player)
	C.nox_xxx_netMsgInventoryLoaded_4D96E0(C.int(AsPlayerP(pl).PlayerInd))
	return 1
}

//export nox_xxx_guiFieldbook_41B420
func nox_xxx_guiFieldbook_41B420(a1p unsafe.Pointer, a2p unsafe.Pointer) C.int {
	v1 := C.nox_common_playerInfoGetByID_417040(C.int((*[10]uint32)(a1p)[9]))
	if v1 == nil {
		return 0
	}
	v1p := unsafe.Pointer(v1)
	tmp, freeTmp := alloc.New(bookTransfer{})
	defer freeTmp()
	tmp.Version = 1
	C.g305_fread(unsafe.Pointer(&tmp.Version), 2)
	if tmp.Version > 1 {
		return 0
	}
	v12 := uint8(1)
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		v12 = 0
	}
	tmp.Enabled = v12
	C.g305_fread(unsafe.Pointer(&tmp.Enabled), 1)
	if tmp.Enabled == 0 {
		return 1
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(2048)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return 0
	}
	if C.nox_crypt_IsReadOnly() != 0 {
		C.g305_fread(unsafe.Pointer(&tmp.Count), 1)
		cnt := int(tmp.Count)
		if cnt > 0x29 {
			return 0
		}
		name, freeV16 := alloc.New([256]C.char{})
		defer freeV16()
		for v8 := 0; v8 < cnt; v8++ {
			C.g305_fread(unsafe.Pointer(&tmp.NameLen), 1)
			slen := int(tmp.NameLen)
			if slen >= 256 {
				return 0
			}
			C.g305_fread(unsafe.Pointer(&name[0]), C.size_t(slen))
			name[slen] = 0
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				v9 := C.nox_xxx_guide_427010(&name[0])
				if C.sub_4F2EF0(v9) == 0 {
					return 0
				}
			}
			v10 := C.nox_xxx_guide_427010(&name[0])
			C.nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(C.int(uintptr(a1p)), v10, 0)
		}
		return 1
	}
	cnt := uint8(0)
	for idx := 0; idx < 40; idx++ {
		if AsPlayerP(v1p).BeastScrollLvl[idx+1] != 0 {
			cnt++
		}
	}
	tmp.Count = cnt
	C.g305_fread(unsafe.Pointer(&tmp.Count), 1)
	for i := C.int(1); i < 41; i++ {
		if AsPlayerP(v1p).BeastScrollLvl[i] != 0 {
			gn := C.nox_xxx_guideNameByN_427230(i)
			slen := uint8(C.strlen(gn))
			tmp.NameLen = slen
			C.g305_fread(unsafe.Pointer(&tmp.NameLen), 1)
			C.g305_fread(unsafe.Pointer(C.nox_xxx_guideNameByN_427230(i)), C.size_t(slen))
		}
	}
	return 1
}

//export nox_xxx_guiSpellbook_41B660
func nox_xxx_guiSpellbook_41B660(a1p unsafe.Pointer, a2p unsafe.Pointer) C.int {
	v2 := C.nox_common_playerInfoGetByID_417040(C.int(AsObjectP(a1p).NetCode))
	if v2 == nil {
		return 0
	}
	player := AsPlayerP(unsafe.Pointer(v2))
	tmp, freeTmp := alloc.New(spellbookTransfer{})
	defer freeTmp()
	tmp.Version = 3
	C.g305_fread(unsafe.Pointer(&tmp.Version), 2)
	ver := tmp.Version
	if ver > 3 {
		return 0
	}
	v19 := uint8(1)
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		v19 = 0
	}
	tmp.Enabled = v19
	C.g305_fread(unsafe.Pointer(&tmp.Enabled), 1)
	if tmp.Enabled == 0 {
		return 1
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(2048)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return 0
	}
	if C.nox_crypt_IsReadOnly() != 0 {
		C.g305_fread(unsafe.Pointer(&tmp.Count), 1)
		cnt := int(tmp.Count)
		if cnt > 0x89 {
			return 0
		}
		name, freeV24 := alloc.New([256]C.char{})
		defer freeV24()
		for v11 := 0; v11 < cnt; v11++ {
			C.g305_fread(unsafe.Pointer(&tmp.NameLen), 1)
			slen := int(tmp.NameLen)
			if slen >= 256 {
				return 0
			}
			C.g305_fread(unsafe.Pointer(&name[0]), C.size_t(slen))
			name[slen] = 0
			tmp.Level = 3
			if ver >= 2 {
				C.g305_fread(unsafe.Pointer(&tmp.Level), 4)
			}
			v23 := tmp.Level
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && v23 > 3 && player.Info().PlayerClass() != 0 {
				return 0
			}
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && player.Info().PlayerClass() != 0 {
				v13 := C.nox_xxx_spellNameToN_4243F0(&name[0])
				if C.nox_xxx_spell_4F2E70(v13) == 0 {
					return 0
				}
			}
			if ver < 3 || player.Info().PlayerClass() != 0 {
				v15 := C.nox_xxx_spellNameToN_4243F0(&name[0])
				C.nox_xxx_spellGrantToPlayer_4FB550((*C.nox_object_t)(a1p), v15, 0, 0, C.int(v23))
			} else {
				v14 := C.nox_xxx_abilityNameToN_424D80(&name[0])
				C.nox_xxx_abilityRewardServ_4FB9C0_ability(C.int(uintptr(a1p)), v14, 0)
			}
		}
		return 1
	}
	cnt := uint8(0)
	limit := 5
	if player.Info().PlayerClass() != 0 {
		limit = 136
	}
	for idx := 0; idx < limit; idx++ {
		if player.SpellLvl[idx+1] != 0 {
			cnt++
		}
	}
	tmp.Count = cnt
	C.g305_fread(unsafe.Pointer(&tmp.Count), 1)
	if player.Info().PlayerClass() != 0 {
		for v8 := C.int(1); v8 < 137; v8++ {
			slot := &player.SpellLvl[v8]
			if *slot != 0 {
				sn := C.nox_xxx_spellNameByN_424870(v8)
				slen := uint8(C.strlen(sn))
				tmp.NameLen = slen
				C.g305_fread(unsafe.Pointer(&tmp.NameLen), 1)
				C.g305_fread(unsafe.Pointer(C.nox_xxx_spellNameByN_424870(v8)), C.size_t(slen))
				C.g305_fread(unsafe.Pointer(slot), 4)
			}
		}
	} else {
		for v8 := C.int(1); v8 < 6; v8++ {
			slot := &player.SpellLvl[v8]
			if *slot != 0 {
				an := C.nox_xxx_abilityGetName_425250(v8)
				slen := uint8(C.strlen(an))
				tmp.NameLen = slen
				C.g305_fread(unsafe.Pointer(&tmp.NameLen), 1)
				C.g305_fread(unsafe.Pointer(C.nox_xxx_abilityGetName_425250(v8)), C.size_t(slen))
				C.g305_fread(unsafe.Pointer(slot), 4)
			}
		}
	}
	return 1
}
