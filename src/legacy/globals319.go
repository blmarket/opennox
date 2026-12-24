package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "common__crypt.h"
#include "common__net_list.h"
#include "common/fs/nox_fs.h"
#include "server__script__file.h"
#include "server__script__script.h"

extern uint32_t dword_5d4594_3835368;
extern uint32_t dword_5d4594_1599644;
extern uint32_t dword_5d4594_3835392;
extern uint32_t dword_5d4594_3835312;
extern uint32_t dword_5d4594_1599616;
extern uint32_t dword_5d4594_3835396;
extern uint32_t dword_5d4594_1599596;
extern uint32_t dword_5d4594_1599576;
extern uint32_t dword_5d4594_1599656;
extern FILE* nox_file_8;
extern uint32_t dword_5d4594_1599480;
extern uint32_t dword_5d4594_1599476;
extern void* dword_5d4594_1599540;
extern void* dword_5d4594_1599532;
extern void* dword_5d4594_1599556;
extern void* dword_5d4594_1599548;
extern void* dword_5d4594_1599588;
extern void* dword_5d4594_1599592;
extern uint32_t nox_tile_def_cnt;
extern nox_tileDef_t nox_tile_defs_arr[176];

extern void nox_xxx_waypoint_5799C0();
extern void sub_579D20();
extern nox_waypoint_t* sub_579890();
extern void sub_579E90(nox_waypoint_t* a1);
extern int nox_server_mapLoadAddGroup_57C0C0(char* a1, unsigned int a2, unsigned char a3);
extern nox_waypoint_t* nox_xxx_waypointNewNotMap_579970(int a1, float a2, float a3);

static int g319_fseek_cur(FILE* f, int off) {
	return nox_fs_fseek_cur(f, off);
}
static int g319_call_xfer(uint32_t* v2, int4* v25) {
	return ((int (*)(uint32_t*, int4*))v2[176])(v2, v25);
}
static size_t g319_fread(unsigned char* a1, size_t a2) {
	return nox_xxx_fileReadWrite_426AC0_file3_fread(a1, a2);
}
*/
import "C"
import (
	"github.com/opennox/opennox/v1/server"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export sub_506870
func sub_506870(a1 C.int, a2 C.int, a3 *C.wchar2_t) C.char {
	result := C.char(a2)
	if a2 != 0 && (AsObjectP(intPtr(a2)).ObjClass&4) != 0 {
		switch a1 {
		case 0:
			return sub_5068E0(0, a2, a3)
		case 1:
			return sub_5068E0(1, a2, a3)
		case 2:
			return C.char(uintptr(unsafe.Pointer(C.sub_506B00(2, a2))))
		case 3:
			return C.char(uintptr(unsafe.Pointer(C.sub_506B80(3, a2, a3))))
		}
	}
	return result
}

//export sub_5068E0
func sub_5068E0(a1 C.int, a2 C.int, a3 *C.wchar2_t) C.char {
	v3 := C.int(*memmap.PtrUint8(0x587000, 229980))
	cnt := *memmap.PtrUint32(0x587000, 229980)
	if cnt > 0x20 || cnt == 0 || a3 == nil || a2 == 0 {
		return C.char(v3)
	}
	p2 := AsObjectP(intPtr(a2))
	pl := (*server.PlayerUpdateData)(p2.UpdateData).Player.Index()
	v4 := uint32(1) << uint(pl)
	v5p := C.nox_common_playerInfoGetFirst_416EA0()
	if v5p == nil {
		return 0
	}
	for {
		v5 := AsPlayerP(unsafe.Pointer(v5p))
		if v5.Active == 1 {
			v3 = C.nox_wcscmp((*C.wchar2_t)(unsafe.Pointer(&v5.NameFinal[0])), a3)
			if v3 == 0 {
				break
			}
		}
		v5p = C.nox_common_playerInfoGetNext_416EE0(v5p)
		if v5p == nil {
			return 0
		}
	}
	v5 := AsPlayerP(unsafe.Pointer(v5p))
	if v5.Index() == 31 {
		return C.char(v3)
	}
	v6 := uint32(uintptr(unsafe.Pointer(v5.PlayerUnit)))
	if v6 == 0 || uint32(a2) == v6 {
		return C.char(v3)
	}
	if !bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) || func() bool {
		v3 = C.nox_xxx_servCompareTeams_419150(C.int(uintptr(unsafe.Pointer(&p2.TeamVal))), C.int(uintptr(unsafe.Pointer(&v5.PlayerUnit.TeamVal))))
		return v3 != 0
	}() {
		v7 := (*C.nox_vote_t)(unsafe.Pointer(uintptr(C.dword_5d4594_1599656)))
		for v7 != nil && (v7.kind != C.uint32_t(a1) || uint32(v7.target) != v6) {
			v7 = v7.next
		}
		if v7 == nil {
			v7 = C.sub_506A20(a1, a2)
			if v7 == nil {
				return 0
			}
			v7.target = C.uint32_t(v6)
			if bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) {
				v7.field_20 = 1
			}
		}
		v3 = C.int(v7.players)
		if (v4 & uint32(v3)) == 0 {
			nc := uint8(v7.count) + 1
			v7.players |= C.uint32_t(v4)
			v7.count = C.uint8_t(nc)
			v3 = C.int(nc)
		}
	}
	return C.char(v3)
}

//export sub_506F80
func sub_506F80(a1 *C.nox_vote_t) {
	v1 := AsObjectP(unsafe.Pointer(uintptr(a1.target)))
	if (v1.ObjFlags & 0x20) != 0 {
		C.sub_5067B0(a1)
		return
	}
	a1.team = C.uint32_t(uintptr(unsafe.Pointer(&v1.TeamVal)))
	if C.sub_507000(a1) == 1 {
		pi := (*server.PlayerUpdateData)(v1.UpdateData).Player
		C.nox_xxx_playerCallDisconnect_4DEAB0(C.int(pi.Index()), 4)
		C.sub_416770(15, (*C.wchar2_t)(unsafe.Pointer(&pi.NameFinal[0])), (*C.char)(unsafe.Pointer(&pi.SerialBuf[0])))
		C.sub_5067B0(a1)
	}
}

//export sub_507090
func sub_507090(a1 *C.nox_vote_t) {
	C.nox_xxx_player_4E3CE0()
	if uint32(a1.count) >= uint32(C.nox_xxx_player_4E3CE0()) {
		for ip := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); ip != nil; ip = C.nox_xxx_getNextPlayerUnit_4DA7F0(ip) {
			v3 := (*server.PlayerUpdateData)(asObjectS(ip).UpdateData).Player
			if v3.Field4792 == 1 {
				C.nox_xxx_playerRespawn_4F7EF0((*C.nox_object_t)(unsafe.Pointer(v3.PlayerUnit)))
			}
		}
		C.nox_game_setQuestStage_4E3CD0(0)
		v4 := C.nox_xxx_getQuestMapFile_4D0F60()
		C.nox_xxx_mapLoad_4D2450(v4)
		C.sub_5067B0(a1)
	}
}

//export sub_507100
func sub_507100(a1 *C.nox_vote_t) {
	v1 := AsObjectP(unsafe.Pointer(uintptr(a1.target)))
	if v1 == nil || (v1.ObjFlags&0x20) != 0 {
		C.sub_5067B0(a1)
		return
	}
	pi := (*server.PlayerUpdateData)(v1.UpdateData).Player
	if pi.Field4792 == 0 {
		C.sub_5067B0(a1)
		return
	}
	if uint32(a1.count) < uint32(a1.needed) {
		v3 := uint32(C.nox_xxx_player_4E3CE0())
		if v3 <= 1 {
			C.sub_5067B0(a1)
			return
		}
		if !(uint32(a1.count) >= v3-1 && uint32(a1.count) >= 2) {
			return
		}
	}
	C.sub_4DCFB0((*C.nox_object_t)(unsafe.Pointer(v1)))
	C.sub_416770(15, (*C.wchar2_t)(unsafe.Pointer(&pi.NameFinal[0])), (*C.char)(unsafe.Pointer(&pi.SerialBuf[0])))
	C.sub_5067B0(a1)
}

//export sub_509120
func sub_509120(a1 *C.uint32_t, a2 C.int, a3 *C.char) {
	obj := AsObjectP(unsafe.Pointer(a1))
	name, index := obj.ScriptHandler(int(a2), bool(C.nox_common_gameFlags_check_40A5C0(6291456)))
	if name != nil {
		alloc.StrCopyZeroP(name[:], (*byte)(unsafe.Pointer(a3)))
	} else if index != nil {
		*index = int32(C.nox_script_indexByEvent(a3))
	}
}

//export sub_5096F0
func sub_5096F0() C.int {
	result := C.sub_40A1A0()
	if result == 0 {
		return result
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		v1 := C.sub_4E8E50()
		C.nox_xxx_mapLoad_4D2450((*C.char)(unsafe.Pointer(v1)))
		s, freeS := alloc.CString("chklimit.c:AutoExitToNextMap")
		C.nox_xxx_netPrintLineToAll_4DA390((*C.char)(unsafe.Pointer(s)))
		freeS()
		for v2p := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); v2p != nil; v2p = C.nox_xxx_getNextPlayerUnit_4DA7F0(v2p) {
			v3 := (*server.PlayerUpdateData)(asObjectS(v2p).UpdateData)
			if v3.Field78 == 0 && v3.Player.Field4792 == 1 {
				C.sub_4D60E0(C.int(uintptr(unsafe.Pointer(v2p))))
			}
		}
		return C.sub_40A1F0(0)
	}
	if C.sub_40A300() == 0 {
		if bool(C.nox_common_gameFlags_check_40A5C0(96)) {
			C.sub_5099B0()
			return C.sub_40A1F0(0)
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(272)) {
			C.sub_5098A0()
			return C.sub_40A1F0(0)
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(1024)) {
			C.sub_5095E0()
		}
		return C.sub_40A1F0(0)
	}
	C.nox_xxx_setGameFlags_40A4D0(0x4000000)
	v6, freeV6 := alloc.New(positionPacket{})
	defer freeV6()
	v6.Op = 154
	for v4p := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); v4p != nil; v4p = C.nox_xxx_getNextPlayerUnit_4DA7F0(v4p) {
		v4 := asObjectS(v4p)
		if v5 := (*server.PlayerUpdateData)(v4.UpdateData); v5 != nil {
			pi := v5.Player
			v6.X.set(uint16(int64(pi.Pos3632Vec.X)))
			v6.Y.set(uint16(int64(pi.Pos3632Vec.Y)))
			C.nox_netlist_addToMsgListCli_40EBC0(C.int(pi.Index()), 1, (*C.uchar)(unsafe.Pointer(v6)), 5)
		}
		C.nox_xxx_aud_501960(582, v4p, 2, C.int(v4.NetCode))
	}
	return C.sub_40A1F0(0)
}

