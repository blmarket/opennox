package legacy

/*
#include <math.h>
#include <stdlib.h>
#include <string.h>
#include "compat.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__system__parsecmd.h"
#include "common__log.h"
#include "common__net_list.h"
#include "common__system__team.h"
#include "server__mapgen__generate__populate.h"
#include "server__system__server.h"
#include "client__gui__chathelp.h"
#include "client__gui__conntype.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__window.h"
#include "client__drawable__update__cloud.h"
#include "client__drawable__update__dball.h"
#include "MixPatch.h"
#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__crypt.h"
#include "common__magic__speltree.h"
#include "defs.h"
#include "server__script__builtin.h"

extern uint32_t nox_server_sendMotd_108752;
extern uint32_t nox_server_sanctuaryHelp_54276;
extern uint32_t nox_server_connectionType_3596;
extern uint32_t dword_5d4594_2649712;

extern void nox_xxx_wall_4DF1E0(int a1);
extern void nox_xxx_playerSendMOTD_4DD140(int a1);
extern void nox_script_event_playerLeave(nox_playerInfo* pl);
extern void sub_4FF990(unsigned int a1);

static void g310_call_v2_u(void* fn, int a, uint32_t b) {
	((void (*)(int, uint32_t))fn)(a, b);
}

static void g310_call_v2_i(void* fn, int a, int b) {
	((void (*)(int, int))fn)(a, b);
}

static void g310_call_v5(void* fn, int a, int b, int c, uint32_t d, int e) {
	((void (*)(int, int, int, uint32_t, int))fn)(a, b, c, d, e);
}



*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_playerIncrementElimDeath_4D8D40
func nox_xxx_playerIncrementElimDeath_4D8D40(a1 C.int) {
	p := uintptr(uint32(a1))
	if (*(*uint8)(unsafe.Pointer(p + 8)) & 4) == 0 {
		return
	}
	pl := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 748))) + 276)))
	*(*uint32)(unsafe.Pointer(pl + 2140))++
	if !bool(C.nox_common_gameFlags_check_40A5C0(1024)) {
		return
	}
	if C.sub_40AA00() != 0 && C.sub_40AA20() == 0 {
		for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
			if (*(*uint8)(unsafe.Add(unsafe.Pointer(i), 3680)) & 1) != 0 {
				C.nox_xxx_netNeedTimestampStatus_4174F0(i, 256)
			}
		}
		C.sub_40AA30(1)
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(0x4000000)) || C.sub_40A300() != 0 || C.sub_40AA00() == 0 {
		return
	}
	sSD, freeSD := alloc.CString("SuddenDeathCountdown")
	defer freeSD()
	if !bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) {
		if int32(C.sub_40A770()) >= int32(C.sub_40AA40()) {
			return
		}
		v7 := float32(C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(sSD))))
		C.nox_xxx_servStartCountdown_40A2A0(C.int(int32(v7)), (*C.char)(memmap.PtrOff(0x587000, 198928)))
		return
	}
	if int32(C.nox_xxx_getTeamCounter_417DD0()) < int32(C.sub_40AA40()) {
		for v3 := C.nox_server_teamFirst_418B10(); v3 != nil; v3 = C.nox_server_teamNext_418B60(v3) {
			if C.nox_xxx_countNonEliminatedPlayersInTeam_40A830(v3) == 1 {
				v7 := float32(C.nox_xxx_gamedataGetFloat_419D40((*C.char)(unsafe.Pointer(sSD))))
				C.nox_xxx_servStartCountdown_40A2A0(C.int(int32(v7)), (*C.char)(memmap.PtrOff(0x587000, 198872)))
				return
			}
		}
	}
}

//export nox_xxx_netReportUnitHeight_4D9020
func nox_xxx_netReportUnitHeight_4D9020(a1 C.int, a2p *C.nox_object_t) C.int {
	v2 := uintptr(unsafe.Pointer(a2p))
	if (*(*uint8)(unsafe.Pointer(v2 + 20)) & 0x20) != 0 {
		v15, freeV15 := alloc.Make([]byte{}, 6)
		defer freeV15()
		v15[0] = 0x9F // -97
		*(*uint16)(unsafe.Pointer(&v15[1])) = *(*uint16)(unsafe.Pointer(v2 + 36))
		v15[3] = uint8(int64(*(*float32)(unsafe.Pointer(v2 + 104))))
		v15[4] = uint8(int64(*(*float32)(unsafe.Pointer(v2 + 108))))
		v15[5] = uint8(int64(*(*float32)(unsafe.Pointer(v2 + 116))))
		return C.nox_netlist_addToMsgListCli_40EBC0(a1, 1, (*C.uchar)(unsafe.Pointer(&v15[0])), 6)
	}
	pkt, freePkt := alloc.Make([]byte{}, 4)
	defer freePkt()
	z := *(*float32)(unsafe.Pointer(v2 + 104))
	code := uint16(C.nox_xxx_netGetUnitCodeServ_578AC0(a2p))
	var v11 float64
	if z < 0.0 {
		pkt[0] = 95
		v11 = -float64(z)
	} else {
		pkt[0] = 94
		v11 = float64(z)
	}
	*(*uint16)(unsafe.Pointer(&pkt[1])) = code
	pkt[3] = uint8(int64(v11))
	return C.nox_netlist_addToMsgListCli_40EBC0(a1, 1, (*C.uchar)(unsafe.Pointer(&pkt[0])), 4)
}

//export nox_xxx_playerReportAnything_4D9900
func nox_xxx_playerReportAnything_4D9900(a1 C.int) {
	v1 := uintptr(uint32(a1))
	if v1 == 0 || (*(*uint8)(unsafe.Pointer(v1 + 8))&4) == 0 {
		return
	}
	v2 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 748)))
	v3 := uintptr(*(*uint32)(unsafe.Pointer(v1 + 556)))
	v16 := *(*float32)(unsafe.Pointer(v2 + 228))
	if *(*float32)(unsafe.Pointer(v2 + 232)) != v16 {
		pid := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v2 + 276))) + 2064))
		C.nox_xxx_netReportArmorVal_4D8A30(C.int(pid), C.int(*(*int32)(unsafe.Pointer(v2 + 228))))
		*(*uint32)(unsafe.Pointer(v2 + 232)) = *(*uint32)(unsafe.Pointer(v2 + 228))
	}
	v4 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
	if *(*uint32)(unsafe.Pointer(v4 + 2168)) != *(*uint32)(unsafe.Pointer(v4 + 2164)) {
		C.sub_4D8870(C.int(*(*uint8)(unsafe.Pointer(v4 + 2064))), a1)
		pl := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
		*(*uint32)(unsafe.Pointer(pl + 2168)) = *(*uint32)(unsafe.Pointer(pl + 2164))
	}
	v5 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
	if *(*uint8)(unsafe.Pointer(v5 + 2172)) != *(*uint8)(unsafe.Pointer(v1 + 440)) {
		C.sub_4D8840(C.int(*(*uint8)(unsafe.Pointer(v5 + 2064))), a1)
		pl := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
		*(*uint8)(unsafe.Pointer(pl + 2172)) = *(*uint8)(unsafe.Pointer(v1 + 440))
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		for i := 0; i < 32; i++ {
			v7 := C.nox_common_playerInfoFromNum_417090(C.int(i))
			if v7 != nil && *(*uint32)(unsafe.Add(unsafe.Pointer(v7), 514*4)) != 0 &&
				*(*uint32)(unsafe.Pointer(v2 + 320)) != uint32(*(*uint8)(unsafe.Pointer(v2 + 452 + uintptr(i)))) {
				C.sub_4D9D60(C.int(i), a1)
				*(*uint8)(unsafe.Pointer(v2 + 452 + uintptr(i))) = *(*uint8)(unsafe.Pointer(v2 + 320))
			}
		}
		pSilv := memmap.PtrUint32(0x5D4594, 1556324)
		for j := 0; j < 32; j++ {
			var v9 uint8
			if *pSilv == 0 {
				s, freeS := alloc.CString("SilverKey")
				*pSilv = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s))))
				freeS()
			}
			if C.nox_common_playerInfoFromNum_417090(C.int(j)) != nil {
				for v10 := C.nox_xxx_inventoryGetFirst_4E7980(a1); v10 != 0; v10 = C.nox_xxx_inventoryGetNext_4E7990(v10) {
					if uint32(*(*uint16)(unsafe.Pointer(uintptr(uint32(v10)) + 4))) == *pSilv {
						v9 = 1
						break
					}
				}
				if v9 != *(*uint8)(unsafe.Pointer(v2 + 484 + uintptr(j))) {
					C.sub_4D9DF0(C.int(j), a1, C.char(v9))
					*(*uint8)(unsafe.Pointer(v2 + 484 + uintptr(j))) = v9
				}
			}
		}
		pGold := memmap.PtrUint32(0x5D4594, 1556328)
		for k := 0; k < 32; k++ {
			var v12 uint8
			if *pGold == 0 {
				s, freeS := alloc.CString("GoldKey")
				*pGold = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s))))
				freeS()
			}
			if C.nox_common_playerInfoFromNum_417090(C.int(k)) != nil {
				for v13 := C.nox_xxx_inventoryGetFirst_4E7980(a1); v13 != 0; v13 = C.nox_xxx_inventoryGetNext_4E7990(v13) {
					if uint32(*(*uint16)(unsafe.Pointer(uintptr(uint32(v13)) + 4))) == *pGold {
						v12 = 1
						break
					}
				}
				if v12 != *(*uint8)(unsafe.Pointer(v2 + 516 + uintptr(k))) {
					C.sub_4D9E30(C.int(k), a1, C.char(v12))
					*(*uint8)(unsafe.Pointer(v2 + 516 + uintptr(k))) = v12
				}
			}
		}
	}
	v14 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
	if *(*uint8)(unsafe.Pointer(v14 + 2184)) != 0 {
		pid := C.int(*(*uint8)(unsafe.Pointer(v14 + 2064)))
		C.nox_xxx_netReportTotalHealth_4D85C0(pid, (*C.uint32_t)(unsafe.Pointer(v1)))
		pl := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
		C.nox_xxx_netReportTotalMana_4D88C0(C.int(*(*uint8)(unsafe.Pointer(pl + 2064))), a1)
		pl = uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
		C.nox_xxx_servSendStats_4D8990(C.int(*(*uint8)(unsafe.Pointer(pl + 2064))), a1, C.char(*(*uint8)(unsafe.Pointer(pl + 3684))))
		*(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v2 + 276))) + 2184)) = 0
	}
	if v3 != 0 && *(*uint16)(unsafe.Pointer(v3)) != *(*uint16)(unsafe.Pointer(v2 + 10)) {
		pl := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
		C.nox_xxx_netSendPlrHealthToTeam_4D86E0(C.int(*(*uint8)(unsafe.Pointer(pl + 2064))))
		*(*uint16)(unsafe.Pointer(v2 + 10)) = *(*uint16)(unsafe.Pointer(v3))
	}
	if *(*uint16)(unsafe.Pointer(v2 + 4)) != *(*uint16)(unsafe.Pointer(v2 + 6)) {
		pl := uintptr(*(*uint32)(unsafe.Pointer(v2 + 276)))
		C.nox_xxx_netReportMana_4D8930(C.int(*(*uint8)(unsafe.Pointer(pl + 2064))), a1)
		*(*uint16)(unsafe.Pointer(v2 + 6)) = *(*uint16)(unsafe.Pointer(v2 + 4))
	}
}

//export nox_client_countSaveFiles_4DC550
func nox_client_countSaveFiles_4DC550() C.int {
	v0 := C.int(0)
	var pathName [1024]C.char
	C.strcpy(&pathName[0], C.nox_fs_root())
	sSave, freeSave := alloc.CString("\\Save\\")
	C.strcat(&pathName[0], (*C.char)(unsafe.Pointer(sSave)))
	freeSave()
	C.nox_fs_mkdir(&pathName[0])
	fmtAuto, freeAuto := alloc.CString("%s\\Save\\AUTOSAVE\\Player.plr")
	g310_sprintf_1(&pathName[0], (*C.char)(unsafe.Pointer(fmtAuto)), C.nox_fs_root())
	freeAuto()
	if C.nox_fs_access(&pathName[0], 0) != -1 {
		v0 = 1
	}
	fmtSlot, freeSlot := alloc.CString("%s\\Save\\SAVE%04d\\Player.plr")
	defer freeSlot()
	for v6 := 0; v6 < 13; v6++ {
		g310_sprintf_1d(&pathName[0], (*C.char)(unsafe.Pointer(fmtSlot)), C.nox_fs_root(), v0)
		if C.nox_fs_access(&pathName[0], 0) != -1 {
			v0++
		}
	}
	return v0
}

//export nox_client_countPlayerFiles02_4DC630
func nox_client_countPlayerFiles02_4DC630() C.int {
	v0 := C.int(0)
	var findData C.struct__WIN32_FIND_DATAA
	var pathName [1024]C.char
	var v10 [1280]C.char
	var v11 [1024]C.char
	C.strcpy(&pathName[0], C.nox_fs_root())
	sSave, freeSave := alloc.CString("\\Save\\")
	C.strcat(&pathName[0], (*C.char)(unsafe.Pointer(sSave)))
	freeSave()
	C.strcpy(&v11[0], &pathName[0])
	C.nox_fs_mkdir(&pathName[0])
	C.nox_fs_set_workdir(&pathName[0])
	sPat, freePat := alloc.CString("*.plr")
	v5 := C.FindFirstFileA((*C.char)(unsafe.Pointer(sPat)), &findData)
	freePat()
	if uintptr(v5) != ^uintptr(0) {
		fmt2, freeFmt2 := alloc.CString("%s%s")
		for {
			if (findData.dwFileAttributes & 0x10) == 0 {
				g310_sprintf_2(&pathName[0], (*C.char)(unsafe.Pointer(fmt2)), &v11[0], &findData.cFileName[0])
				C.sub_41A000(&pathName[0], (*C.nox_savegame_xxx)(unsafe.Pointer(&v10[0])))
				if (uint8(v10[0]) & 2) != 0 {
					v0++
				}
			}
			if C.FindNextFileA(v5, &findData) == 0 {
				break
			}
		}
		freeFmt2()
		C.FindClose(v5)
	}
	C.nox_fs_set_workdir(C.nox_fs_root())
	return v0
}

//export nox_xxx_gameServerReadyMB_4DD180
func nox_xxx_gameServerReadyMB_4DD180(a1 C.int) *C.char {
	v2 := C.nox_common_playerInfoFromNum_417090(a1)
	if v2 == nil {
		return nil
	}
	p2 := unsafe.Pointer(v2)
	C.nox_xxx_netNeedTimestampStatus_4174F0(v2, 16)
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) && !bool(C.nox_common_gameFlags_check_40A5C0(128)) {
		v3 := uintptr(*(*uint32)(unsafe.Add(p2, 514*4)))
		if v3 != 0 {
			obj := (*C.nox_object_t)(unsafe.Pointer(v3))
			C.nox_xxx_spellBuffOff_4FF5B0(obj, 23)
			C.nox_xxx_buffApplyTo_4FF380(obj, 23, C.short(5*uint16(C.gameFPS())), 5)
		}
		for i := C.nox_server_getFirstObject_4DA790(); i != nil; i = C.nox_server_getNextObject_4DA7A0(i) {
			if (*(*uint32)(unsafe.Add(unsafe.Pointer(i), 8)) & 0x10000000) != 0 {
				C.nox_xxx_netMarkMinimapObject_417190(a1, i, 1)
			}
		}
	}
	if (*(*uint8)(unsafe.Add(p2, 3680)) & 1) == 1 {
		v5 := uintptr(*(*uint32)(unsafe.Add(p2, 514*4)))
		*(*uint32)(unsafe.Add(p2, 908*4)) = *(*uint32)(unsafe.Pointer(v5 + 56))
		*(*uint32)(unsafe.Add(p2, 909*4)) = *(*uint32)(unsafe.Pointer(v5 + 60))
		if bool(C.nox_common_gameFlags_check_40A5C0(512)) {
			C.nox_xxx_playerLeaveObserver_0_4E6AA0(v2)
		}
	}
	C.nox_xxx_wall_4DF1E0(a1)
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && C.sub_40A300() == 1 {
		C.nox_xxx_netGauntlet_4D9E70(a1)
	}
	if a1 == 31 && bool(C.nox_common_gameFlags_check_40A5C0(128)) {
		if C.nox_server_sanctuaryHelp_54276 == 1 {
			C.nox_xxx_cliShowHelpGui_49C560()
			u := (*C.nox_object_t)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Add(p2, 514*4)))))
			return (*C.char)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_netStatsMultiplier_4D9C20(u)))))
		}
		C.nox_xxx_guiServerOptsLoad_457500()
	}
	u := (*C.nox_object_t)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Add(p2, 514*4)))))
	return (*C.char)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_netStatsMultiplier_4D9C20(u)))))
}

//export nox_xxx_netPlayerIncomingServ_4DDF60
func nox_xxx_netPlayerIncomingServ_4DDF60(a1 C.int) C.int {
	v2 := C.nox_common_playerInfoFromNum_417090(a1)
	if v2 == nil {
		C.abort()
	}
	p2 := unsafe.Pointer(v2)
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		if a1 != 31 {
			v3 := uintptr(*(*uint32)(unsafe.Add(p2, 514*4)))
			if v3 != 0 {
				*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v3 + 748))) + 552)) = 1
			}
		}
		C.sub_4D9CF0(a1)
		if u := uintptr(*(*uint32)(unsafe.Add(p2, 514*4))); u != 0 {
			C.sub_4D6000((*C.nox_object_t)(unsafe.Pointer(u)))
		}
	}
	C.sub_57B920(unsafe.Add(p2, 16))
	v13 := uintptr(*(*uint32)(unsafe.Add(p2, 514*4)))
	C.dword_5d4594_2649712 |= C.uint32_t(1) << uint32(a1)
	v4 := *(*uint32)(unsafe.Pointer(v13 + 56))
	v5 := *(*uint32)(unsafe.Pointer(v13 + 60))
	C.nox_xxx_newPlayerSendAllPlayers_4DE300(a1)
	*(*uint32)(unsafe.Add(p2, 1175*4)) = 0
	fn := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v13 + 688))))
	C.g310_call_v2_u(fn, C.int(v13), 0)
	*(*uint8)(unsafe.Add(p2, 3676)) = 3
	if !bool(C.nox_common_gameFlags_check_40A5C0(512)) {
		*(*uint32)(unsafe.Add(p2, 908*4)) = v4
		*(*uint32)(unsafe.Add(p2, 909*4)) = v5
	}
	if C.nox_server_sendMotd_108752 != 0 && bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		C.nox_xxx_playerSendMOTD_4DD140(a1)
	}
	for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
		pi := unsafe.Pointer(i)
		v7 := uintptr(*(*uint32)(unsafe.Add(pi, 514*4)))
		if v7 != 0 && i != v2 {
			u2 := (*C.nox_object_t)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Add(p2, 514*4)))))
			ui := (*C.nox_object_t)(unsafe.Pointer(v7))
			pid := C.int(*(*uint8)(unsafe.Add(pi, 2064)))
			C.nox_xxx_netMarkMinimapObject_417190(a1, ui, 1)
			C.nox_xxx_netMarkMinimapObject_417190(pid, u2, 1)
			C.nox_xxx_netSendSimpleObject2_4DF360(pid, u2)
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				C.nox_xxx_netSendTeam_4D8670(pid, (*C.uint32_t)(unsafe.Pointer(u2)))
				C.nox_xxx_netSendTeam_4D8670(a1, (*C.uint32_t)(unsafe.Pointer(ui)))
			}
		}
	}
	C.nox_xxx_servMinimapRevealFlag_4DE380(a1)
	C.sub_4DF2E0(a1)
	if bool(C.nox_common_gameFlags_check_40A5C0(1024)) && C.sub_40AA70(v2) == 0 {
		C.nox_xxx_netNeedTimestampStatus_4174F0(v2, 256)
	}
	C.sub_4E8110(a1)
	if bool(C.nox_common_gameFlags_check_40A5C0(64)) {
		v8 := unsafe.Pointer(C.sub_4E8310())
		C.nox_xxx_netSendBallStatus_4D95F0(a1, C.char(*(*byte)(v8)), C.short(*(*uint16)(unsafe.Add(v8, 2))))
	} else if bool(C.nox_common_gameFlags_check_40A5C0(32)) {
		for j := C.nox_server_teamFirst_418B10(); j != nil; j = C.nox_server_teamNext_418B60(j) {
			v10 := unsafe.Pointer(C.sub_4E8320(C.uchar(*(*byte)(unsafe.Add(unsafe.Pointer(j), 57)))))
			C.nox_xxx_netSendFlagStatus_4D95A0(a1, C.char(*(*byte)(v10)), C.char(*(*byte)(unsafe.Add(v10, 2))), C.char(*(*byte)(unsafe.Add(v10, 1))), C.short(*(*uint16)(unsafe.Add(v10, 4))))
		}
	}
	C.nox_xxx_sendAllClientStatus_4175C0(C.int(uintptr(p2)))
	if C.sub_409F40(0x2000) != 0 {
		C.nox_xxx_sendAllPlayerIDs_4DE270(C.int(uintptr(p2)))
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		for k := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); k != nil; k = C.nox_xxx_getNextPlayerUnit_4DA7F0(k) {
			kp := uintptr(unsafe.Pointer(k))
			if *(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(kp + 748))) + 276))) + 4792)) == 1 {
				C.sub_4D9D20(a1, k)
			}
		}
		C.sub_4D7A60(a1)
	}
	return C.int(*(*uint32)(unsafe.Pointer(v13 + 36)))
}

//export nox_xxx_playerForceDisconnect_4DE7C0
func nox_xxx_playerForceDisconnect_4DE7C0(ind C.int) {
	plr := C.nox_common_playerInfoFromNum_417090(ind)
	C.nox_script_event_playerLeave(plr)
	if C.sub_4D12A0(ind) != 0 {
		C.sub_4D1250(ind)
	}
	if plr.field_2068 != 0 {
		if v3 := C.sub_425A70(C.int(plr.field_2068)); v3 != nil {
			C.sub_425B60(v3, ind)
		}
	}
	v4 := uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(plr.playerUnit), 748)))
	if *(*uint32)(unsafe.Pointer(v4 + 280)) != 0 {
		C.nox_xxx_shopCancelSession_510DC0(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v4 + 280)))))
	}
	*(*uint32)(unsafe.Pointer(v4 + 280)) = 0
	C.sub_510E20(C.int(plr.playerInd))
	C.sub_4FF990(C.uint(1) << uint32(plr.playerInd))
	if !bool(C.nox_common_gameFlags_check_40A5C0(2)) {
		plr.active = 0
	}
	pl := unsafe.Pointer(plr)
	for _, off := range []uintptr{1146, 1148, 1149, 1150, 1151, 1152, 1153, 1154, 1155, 1156, 1157, 1158, 1159, 1147, 1160, 1161} {
		C.sub_56F4F0((*C.int)(unsafe.Add(pl, off*4)))
	}
	buf, freeBuf := alloc.Make([]byte{}, 3)
	buf[0] = 46
	*(*uint16)(unsafe.Pointer(&buf[1])) = uint16(C.nox_xxx_netGetUnitCodeServ_578AC0(plr.playerUnit))
	C.nox_xxx_netSendPacket0_4E5420(ind|0x80, unsafe.Pointer(&buf[0]), 3, 0, 0)
	freeBuf()
	C.nox_xxx_delayedDeleteObject_4E5CC0(plr.playerUnit)
	plr.playerUnit = nil
	for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		v7 := uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(i), 748)))
		*(*uint8)(unsafe.Pointer(v7 + 452 + uintptr(ind))) = 0
		*(*uint32)(unsafe.Pointer(v7 + 324 + 4*uintptr(ind))) = 0
		*(*uint8)(unsafe.Pointer(v7 + 484 + uintptr(ind))) = 0
		*(*uint8)(unsafe.Pointer(v7 + 516 + uintptr(ind))) = 0
	}
	if C.nox_xxx_gamePlayIsAnyPlayers_40A8A0() != 0 {
		if bool(C.nox_common_gameFlags_check_40A5C0(1024)) && C.nox_xxx_serverIsClosing_446180() == 0 && C.sub_40A770() == 1 {
			C.sub_5095E0()
		}
	} else {
		C.sub_40A1F0(0)
		C.nox_xxx_playerForceSendLessons_416E50(1)
		C.nox_server_teamsResetYyy_417D00()
		C.sub_40A970()
	}
	C.sub_4E55F0(C.uchar(ind))
	C.nox_xxx_playerResetImportantCtr_4E4F40(ind)
	C.sub_4E4F30(ind)
	if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		return
	}
	if C.sub_4E9010() == 1 {
		C.nox_xxx_mapLoad_4D2450((*C.char)(unsafe.Pointer(C.sub_4E8E50())))
	} else if bool(C.nox_server_questMaybeWarp_4E8F60()) {
		C.sub_4D60B0()
		C.sub_4D76E0(1)
		v12 := C.nox_game_getQuestStage_4E3CC0()
		v13 := C.nox_server_questNextStageThreshold_4D74F0(v12)
		C.nox_game_setQuestStage_4E3CD0(v13 - 1)
		C.nox_xxx_mapLoad_4D2450((*C.char)(unsafe.Pointer(C.sub_4E8E50())))
	} else {
		for res := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); res != nil; res = C.nox_xxx_getNextPlayerUnit_4DA7F0(res) {
			if *(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(res), 187*4))) + 312)) != 0 {
				C.sub_4E8E60()
				return
			}
		}
	}
}

//export sub_4DF020
func sub_4DF020() *C.char {
	v6, freeV6 := alloc.Make([]byte{}, 60)
	defer freeV6()
	res := C.sub_459AA0(unsafe.Pointer(&v6[0]))
	dst := unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1563214)), 58)
	same := true
	for i := 0; i < 58; i++ {
		if v6[i] != dst[i] {
			same = false
			break
		}
	}
	if !same {
		for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
			pid := *(*uint8)(unsafe.Add(unsafe.Pointer(i), 2064))
			if pid != 31 {
				C.nox_xxx_netGuiGameSettings_4DD9B0(1, unsafe.Pointer(&v6[0]), C.int(pid))
			}
		}
		copy(dst, v6[:58])
		return nil
	}
	return (*C.char)(unsafe.Pointer(res))
}

//export sub_4DF3C0
func sub_4DF3C0(pl *C.nox_playerInfo) {
	a1 := uintptr(unsafe.Pointer(pl))
	v1 := uintptr(*(*uint32)(unsafe.Pointer(a1 + 2056)))
	v3 := unsafe.Pointer(C.sub_416640())
	if v1 == 0 {
		return
	}
	if C.sub_40A740() == 0 && !bool(C.nox_common_gameFlags_check_40A5C0(0x8000)) {
		if uint8(C.nox_xxx_getTeamCounter_417DD0()) != 0 {
			if v4 := C.sub_4189D0(); v4 != nil {
				if C.nox_xxx_servObjectHasTeam_419130(C.int(v1+48)) == 0 {
					C.nox_xxx_createAtImpl_4191D0(C.uint8_t(*(*byte)(unsafe.Add(unsafe.Pointer(v4), 57))), unsafe.Pointer(v1+48), 1, C.int(*(*uint32)(unsafe.Pointer(v1+36))), 1)
				}
			}
		}
		return
	}
	if *(*uint32)(unsafe.Pointer(a1 + 2068)) == 0 {
		return
	}
	v5 := unsafe.Pointer(C.nox_server_teamByXxx_418AE0(C.int(*(*uint32)(unsafe.Pointer(a1 + 2068)))))
	if v5 == nil {
		v8 := int(*(*uint8)(unsafe.Add(v3, 52)))
		if (bool(C.nox_common_gameFlags_check_40A5C0(96)) || (bool(C.nox_common_gameFlags_check_40A5C0(16)) && bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)))) && v8 > 2 {
			v8 = 2
		}
		if int(uint8(C.sub_417DE0())) >= v8 {
			return
		}
		if bool(C.nox_common_gameFlags_check_40A5C0(96)) && int(uint8(C.sub_417DE0())) >= int(C.sub_417DC0()) {
			return
		}
		v5 = unsafe.Pointer(C.sub_418A10())
		if v5 == nil {
			return
		}
		C.sub_418800((*C.wchar2_t)(v5), (*C.wchar2_t)(unsafe.Pointer(a1+2072)), 0)
		C.sub_418830(C.int(uintptr(v5)), C.int(*(*uint32)(unsafe.Pointer(a1+2068))))
		C.sub_4184D0((*C.nox_team_t)(v5))
	}
	if C.nox_xxx_servObjectHasTeam_419130(C.int(v1+48)) != 0 {
		C.sub_4196D0(unsafe.Pointer(v1+48), v5, C.int(*(*uint32)(unsafe.Pointer(v1+36))), 0)
	} else {
		C.nox_xxx_createAtImpl_4191D0(C.uint8_t(*(*byte)(unsafe.Add(v5, 57))), unsafe.Pointer(v1+48), 1, C.int(*(*uint32)(unsafe.Pointer(v1+36))), 0)
	}
}

//export nox_xxx_effectRegeneration_4E01D0
func nox_xxx_effectRegeneration_4E01D0(a1, a2 C.int) {
	if a2 == 0 {
		return
	}
	p2 := uintptr(uint32(a2))
	v2p := uintptr(*(*uint32)(unsafe.Pointer(p2 + 492)))
	if v2p == 0 {
		return
	}
	v2 := (*[140]uint32)(unsafe.Pointer(v2p))
	if v2[139] == 0 {
		return
	}
	if uint32(C.gameFrame())-v2[134] < uint32(C.gameFPS()) || (v2[4]&0x8020) != 0 {
		return
	}
	obj := (*C.nox_object_t)(unsafe.Pointer(v2p))
	v3 := uint16(C.nox_xxx_unitGetMaxHP_4EE7A0(C.int(v2p)))
	if uint16(C.nox_xxx_unitGetHP_4EE780(obj)) < v3 {
		v4 := *(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 108))
		if (*(*uint32)(unsafe.Pointer(p2 + 8)) & 0x2000000) != 0 {
			if (C.nox_xxx_unitArmorInventoryEquipFlags_415C70((*C.nox_object_t)(unsafe.Pointer(p2))) & 0x4000) != 0 {
				v4 /= 3
			}
		}
		denom := v4 * uint32(C.gameFPS()) / uint32(uint16(C.nox_xxx_unitGetMaxHP_4EE7A0(C.int(v2p))))
		if uint32(C.gameFrame())%denom == 0 {
			C.nox_xxx_unitAdjustHP_4EE460(obj, 1)
		}
	}
}

//export nox_xxx_stunEffect_4E04D0
func nox_xxx_stunEffect_4E04D0(a1, a2, a3, a4 C.int) {
	v4 := uintptr(uint32(a4))
	if (*(*uint8)(unsafe.Pointer(v4 + 8)) & 6) == 0 {
		return
	}
	v9, freeV9 := alloc.Make([]int32{}, 3)
	defer freeV9()
	v9[0] = int32(a4)
	v9[1] = *(*int32)(unsafe.Pointer(v4 + 56))
	v9[2] = *(*int32)(unsafe.Pointer(v4 + 60))
	v6 := *(*int32)(unsafe.Pointer(uintptr(uint32(a1)) + 60))
	C.nox_xxx_castStun_52C2C0(74, a3, a3, a3, (*C.int)(unsafe.Pointer(&v9[0])), C.char(v6))
	if (*(*uint8)(unsafe.Pointer(v4 + 8)) & 4) != 0 {
		v8 := uintptr(*(*uint32)(unsafe.Pointer(v4 + 748)))
		zero := C.int(0)
		pid := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v8 + 276))) + 2064))
		C.nox_xxx_netInformTextMsg_4DA0F0(C.int(pid), 13, &zero)
	}
}

//export nox_xxx_confuseEffect_4E0670
func nox_xxx_confuseEffect_4E0670(a1, a2, a3, a4 C.int) {
	v4 := uintptr(uint32(a4))
	if (*(*uint8)(unsafe.Pointer(v4 + 8)) & 6) == 0 {
		return
	}
	v9, freeV9 := alloc.Make([]int32{}, 3)
	defer freeV9()
	v9[0] = int32(a4)
	v9[1] = *(*int32)(unsafe.Pointer(v4 + 56))
	v9[2] = *(*int32)(unsafe.Pointer(v4 + 60))
	v6 := *(*int32)(unsafe.Pointer(uintptr(uint32(a1)) + 60))
	C.nox_xxx_castConfuse_52C1E0(12, a3, a3, a3, (*C.int)(unsafe.Pointer(&v9[0])), C.char(v6))
	if (*(*uint8)(unsafe.Pointer(v4 + 8)) & 4) != 0 {
		v8 := uintptr(*(*uint32)(unsafe.Pointer(v4 + 748)))
		one := C.int(1)
		pid := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v8 + 276))) + 2064))
		C.nox_xxx_netInformTextMsg_4DA0F0(C.int(pid), 13, &one)
	}
}

//export nox_xxx_lightngEffect_4E06F0
func nox_xxx_lightngEffect_4E06F0(a1, a2, a3, a4 C.int) {
	if a4 == 0 {
		return
	}
	p4 := uintptr(uint32(a4))
	fn := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p4 + 716))))
	dmg := uint32(int64(*(*float32)(unsafe.Pointer(uintptr(uint32(a1)) + 56))))
	C.g310_call_v5(fn, a4, a3, a2, C.uint32_t(dmg), 9)
	C.nox_xxx_netSendPointFx_522FF0(C.char(int8(129-256)), (*C.float2)(unsafe.Pointer(p4+56)))
	C.nox_xxx_aud_501960(225, (*C.nox_object_t)(unsafe.Pointer(p4)), 0, 0)
}

//export nox_xxx_drainMEffect_4E0740
func nox_xxx_drainMEffect_4E0740(a1, a2, a3, a4 C.int, a5 *C.int) {
	if a3 == 0 || a4 == 0 || (*(*uint8)(unsafe.Pointer(uintptr(uint32(a4)) + 8))&6) == 0 {
		return
	}
	v5 := int32(int64(float64(*(*float32)(unsafe.Pointer(uintptr(uint32(a1)) + 68))) * float64(*a5)))
	if v5 == 0 {
		v5 = 1
	}
	o3 := (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a3))))
	v6 := uint16(C.nox_xxx_unitGetOldMana_4EEC80(a4))
	if int32(v6) < v5 {
		C.nox_xxx_playerManaSub_4EEBF0(a4, C.int(v6))
		C.nox_xxx_playerManaAdd_4EEB80(o3, C.short(int16(v6)))
	} else {
		C.nox_xxx_playerManaSub_4EEBF0(a4, C.int(v5))
		C.nox_xxx_playerManaAdd_4EEB80(o3, C.short(v5))
	}
}

//export nox_xxx_vampirismEffect_4E07C0
func nox_xxx_vampirismEffect_4E07C0(a1, a2, a3, a4 C.int, a5 *C.int) {
	if a3 == 0 || a4 == 0 {
		return
	}
	p4 := uintptr(uint32(a4))
	v5 := *(*uint32)(unsafe.Pointer(p4 + 8))
	if (v5 & 6) == 0 {
		return
	}
	if (v5&2) != 0 && (*(*uint8)(unsafe.Pointer(p4 + 12))&0x40) != 0 {
		return
	}
	v6 := int32(int64(float64(*a5) * float64(*(*float32)(unsafe.Pointer(uintptr(uint32(a1)) + 68)))))
	if v6 == 0 {
		v6 = 1
	}
	o3 := (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a3))))
	o4 := (*C.nox_object_t)(unsafe.Pointer(p4))
	v7 := int32(uint16(C.nox_xxx_unitGetHP_4EE780(o4)))
	if v7 < v6 {
		C.nox_xxx_unitAdjustHP_4EE460(o3, C.int(v7))
	} else {
		C.nox_xxx_unitAdjustHP_4EE460(o3, C.int(v6))
	}
}

//export nox_xxx_poisonEffect_4E0850
func nox_xxx_poisonEffect_4E0850(a1, a2, a3, a4 C.int) {
	v4 := uintptr(uint32(a4))
	if (*(*uint8)(unsafe.Pointer(v4 + 8))&4) != 0 &&
		*(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v4 + 748))) + 88)) == 16 &&
		(C.nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(v4+56)), C.int(*(*int16)(unsafe.Pointer(v4 + 124))), (*C.float2)(unsafe.Pointer(uintptr(uint32(a3))+56)))&1) != 0 {
		return
	}
	if (*(*uint8)(unsafe.Pointer(v4 + 8))&6) != 0 && C.nox_xxx_activatePoison_4EE7E0(a4, 1, C.int(*(*uint32)(unsafe.Pointer(uintptr(uint32(a1))+72)))) != 0 {
		if (*(*uint8)(unsafe.Pointer(v4 + 8)) & 4) != 0 {
			v5 := uintptr(*(*uint32)(unsafe.Pointer(v4 + 748)))
			two := C.int(2)
			pid := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v5 + 276))) + 2064))
			C.nox_xxx_netInformTextMsg_4DA0F0(C.int(pid), 13, &two)
		}
	}
}

//export nox_xxx_sympathyEffect_4E08E0
func nox_xxx_sympathyEffect_4E08E0(a1, a2, a3, a4 C.int, a5 *C.int) {
	if a3 == 0 || a4 == 0 || (*(*uint8)(unsafe.Pointer(uintptr(uint32(a4)) + 8))&6) == 0 {
		return
	}
	v10 := *(*float32)(unsafe.Pointer(uintptr(uint32(a1)) + 68))
	v9 := int32(*a5)
	v7 := int32(uint16(C.nox_xxx_unitGetHP_4EE780((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a4)))))))
	if v7 < v9 {
		v9 = v7
	}
	C.nox_xxx_unitDamageClear_4EE5E0((*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a3)))), C.int(int64(float64(v9)*float64(v10))))
}

//export nox_xxx_damageDefaultProc_4E0B30
func nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, a4, a5 C.int) C.int {
	if a1 == 0 {
		return 1
	}
	p1 := uintptr(uint32(a1))
	o1 := (*C.nox_object_t)(unsafe.Pointer(p1))
	if C.nox_xxx_testUnitBuffs_4FF350(o1, 23) != 0 {
		if (uint8(C.gameFrame()) & 3) == 0 {
			C.nox_xxx_aud_501960(71, o1, 0, 0)
		}
		return 1
	}
	if (*(*uint8)(unsafe.Pointer(p1 + 8)) & 2) != 0 {
		v7 := uintptr(*(*uint32)(unsafe.Pointer(p1 + 748)))
		*(*uint32)(unsafe.Pointer(v7 + 2188)) = 0
		if a5 == 1 || a5 == 12 || a5 == 7 || a5 == 14 || a5 == 6 {
			*(*uint32)(unsafe.Pointer(v7 + 1440)) |= 0x80000
		}
	}
	if (*(*uint32)(unsafe.Pointer(p1 + 16)) & 0x8000) != 0 {
		if C.nox_xxx_unitIsZombie_534A40(a1) == 0 {
			return 1
		}
		v9 := a3
		if v9 == 0 {
			v9 = a2
		}
		*(*uint32)(unsafe.Pointer(p1 + 520)) = uint32(v9)
		*(*uint32)(unsafe.Pointer(p1 + 524)) = uint32(a5)
		*(*uint32)(unsafe.Pointer(p1 + 536)) = uint32(C.gameFrame())
		return 1
	}
	p2 := uintptr(uint32(a2))
	o2 := (*C.nox_object_t)(unsafe.Pointer(p2))
	p3 := uintptr(uint32(a3))
	o3 := (*C.nox_object_t)(unsafe.Pointer(p3))
	if !bool(C.nox_xxx_CheckGameplayFlags_417DA0(1)) {
		if v11 := C.nox_xxx_findParentChainPlayer_4EC580(o2); v11 != nil {
			v12 := uintptr(unsafe.Pointer(v11))
			if (*(*uint8)(unsafe.Pointer(v12 + 8))&6) != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(o1, v11) == 0 &&
				(p1 != v12 || bool(C.nox_common_gameFlags_check_40A5C0(4096))) {
				return 1
			}
		}
	}
	if (a2 != 0 && a3 != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(o1, o2) == 0 && (*(*uint8)(unsafe.Pointer(p1 + 8))&6) != 0 &&
		C.sub_4E1400(a2, (*C.uint32_t)(unsafe.Pointer(p3))) != 0 && C.sub_4E1470(a3) == 0) ||
		(*(*uint8)(unsafe.Pointer(p1 + 16))&2) != 0 {
		return 1
	}
	if a2 != 0 && C.nox_xxx_testUnitBuffs_4FF350(o1, 22) != 0 && (*(*uint8)(unsafe.Pointer(p2 + 8))&6) != 0 && a3 != 0 && C.sub_4E1400(a2, (*C.uint32_t)(unsafe.Pointer(p3))) != 0 {
		C.nox_xxx_aud_501960(135, o2, 0, 0)
		C.nox_xxx_spellBuffOff_4FF5B0(o1, 22)
		sSD, freeSD := alloc.CString("ShockDamage")
		v41 := float32(C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(sSD)), 4))
		freeSD()
		fn := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p2 + 716))))
		C.g310_call_v5(fn, a2, a1, 0, C.uint32_t(int32(v41)), 9)
		if (*(*uint8)(unsafe.Pointer(p2 + 8)) & 4) != 0 {
			C.nox_xxx_playerSetState_4FA020(o2, 23)
		}
	}
	dmg := int32(a4)
	if (*(*uint8)(unsafe.Pointer(p1 + 8)) & 2) != 0 {
		v14 := *(*uint32)(unsafe.Pointer(p1 + 12))
		if (v14&0x200) != 0 && a5 == 5 {
			return 1
		}
		if (v14 & 0x400) != 0 {
			if a5 == 1 || a5 == 12 {
				return 1
			}
			if a5 == 7 {
				dmg /= 2
			}
		} else if (v14 & 0x800) != 0 {
			if a5 == 9 || a5 == 17 {
				return 1
			}
		}
	}
	if a5 == 1 || a5 == 12 || a5 == 7 {
		v16 := float64(C.nox_xxx_checkFireProtect_4DFE40((*C.uint32_t)(unsafe.Pointer(p1))))
		if v16 != 0.0 && (uint8(C.gameFrame())&3) == 0 {
			C.nox_xxx_aud_501960(104, o1, 0, 0)
		}
		v42 := float32((1.0 - float64(float32(v16))) * float64(dmg))
		dmg = int32(v42)
		if dmg == 0 {
			dmg = 1
		}
	}
	if a5 == 9 || a5 == 17 {
		v17 := float64(C.nox_xxx_checkElectrProtect_4DFF40((*C.uint32_t)(unsafe.Pointer(p1))))
		if v17 != 0.0 && (uint8(C.gameFrame())&3) == 0 {
			C.nox_xxx_aud_501960(108, o1, 0, 0)
		}
		v43 := float32((1.0 - float64(float32(v17))) * float64(dmg))
		dmg = int32(v43)
		if dmg == 0 {
			dmg = 1
		}
		v18 := *(*uint32)(unsafe.Pointer(p1 + 8))
		if (v18 & 4) != 0 {
			*(*uint16)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p1 + 748))) + 160)) = 2
		} else if (v18&2) != 0 && (*(*uint8)(unsafe.Pointer(p1 + 12))&0x10) != 0 {
			*(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p1 + 748))) + 2094)) = 2
		}
	}
	if a2 == 0 {
		*(*uint32)(unsafe.Pointer(p1 + 528)) = 0
		*(*uint32)(unsafe.Pointer(p1 + 532)) = 0
		if a5 == 12 {
			C.nox_xxx_spellBuffOff_4FF5B0(o1, 0)
		}
	} else {
		if a3 != 0 {
			if (*(*uint32)(unsafe.Pointer(p3 + 8)) & 0x1001000) != 0 {
				*(*uint32)(unsafe.Pointer(p1 + 528)) = *(*uint32)(unsafe.Pointer(p2 + 72))
				*(*uint32)(unsafe.Pointer(p1 + 532)) = *(*uint32)(unsafe.Pointer(p2 + 76))
			} else {
				*(*uint32)(unsafe.Pointer(p1 + 528)) = *(*uint32)(unsafe.Pointer(p3 + 72))
				*(*uint32)(unsafe.Pointer(p1 + 532)) = *(*uint32)(unsafe.Pointer(p3 + 76))
			}
			if a3 != a2 && (*(*uint8)(unsafe.Pointer(p1 + 8))&2) != 0 {
				v20 := uintptr(*(*uint32)(unsafe.Pointer(p1 + 748)))
				*(*uint32)(unsafe.Pointer(v20 + 2188)) = 1
				*(*uint32)(unsafe.Pointer(v20 + 2184)) = uint32(*(*uint16)(unsafe.Pointer(p3 + 4)))
			}
		} else {
			*(*uint32)(unsafe.Pointer(p1 + 528)) = *(*uint32)(unsafe.Pointer(p2 + 72))
			*(*uint32)(unsafe.Pointer(p1 + 532)) = *(*uint32)(unsafe.Pointer(p2 + 76))
			if (a5 == 10 || a5 == 2) && (*(*uint8)(unsafe.Pointer(p1 + 8))&2) != 0 {
				v20 := uintptr(*(*uint32)(unsafe.Pointer(p1 + 748)))
				*(*uint32)(unsafe.Pointer(v20 + 2188)) = 1
				*(*uint32)(unsafe.Pointer(v20 + 2184)) = uint32(*(*uint16)(unsafe.Pointer(p2 + 4)))
			}
		}
		C.nox_xxx_spellBuffOff_4FF5B0(o1, 0)
	}
	dmgPtr, freeDmg := alloc.New(dmg)
	defer freeDmg()
	v22 := *(*uint32)(unsafe.Pointer(p1 + 8))
	if (v22&4) != 0 || ((v22&2) != 0 && (*(*uint8)(unsafe.Pointer(p1 + 12))&0x10) != 0) {
		C.nox_xxx_itemApplyDefendEffect2_4E1320(a1, a2, a3, (*C.int)(unsafe.Pointer(dmgPtr)), a5)
	}
	if a3 != 0 {
		*(*uint32)(unsafe.Pointer(p1 + 520)) = uint32(a3)
	} else {
		*(*uint32)(unsafe.Pointer(p1 + 520)) = uint32(a2)
	}
	*(*uint32)(unsafe.Pointer(p1 + 524)) = uint32(a5)
	*(*uint32)(unsafe.Pointer(p1 + 536)) = uint32(C.gameFrame())
	if (*(*uint8)(unsafe.Pointer(p1 + 8)) & 2) != 0 {
		v24 := (*[550]uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p1 + 748)))))
		v24[360] |= 0x200
		if v24[547] == 0 {
			v24[547] = 2
			v24[546] = uint32(a5)
		}
	}
	if a3 != 0 && (*(*uint32)(unsafe.Pointer(p3 + 8))&0x1001000) != 0 {
		C.nox_xxx_itemApplyPreDamageEffect_4E13B0(a1, a2, a3, C.int(uintptr(unsafe.Pointer(dmgPtr))))
	}
	if a1 != a3 || (*(*uint32)(unsafe.Pointer(p1 + 8))&0x1001000) == 0 {
		playDefault := true
		if a2 != 0 && (*(*uint8)(unsafe.Pointer(p2 + 8))&2) != 0 && *(*uint32)(unsafe.Pointer(p2 + 748)) != 0 {
			if v27 := C.nox_xxx_monsterGetSoundSet_424300(o2); v27 != nil {
				if v28 := *(*uint32)(unsafe.Add(unsafe.Pointer(v27), 32)); v28 != 0 && C.nox_xxx_getSevenDwords3_501940(C.int(v28)) > 0 {
					playDefault = false
				}
			}
		}
		if playDefault {
			src := a2
			if a3 != 0 {
				src = a3
			}
			if v29 := uintptr(*(*uint32)(unsafe.Pointer(p1 + 720))); v29 != 0 {
				C.g310_call_v2_i(unsafe.Pointer(v29), a1, src)
			} else {
				C.nox_xxx_soundDefaultDamageSound_532E20(o1, (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(src)))))
			}
		}
	}
	if a2 != 0 && (*(*uint8)(unsafe.Pointer(p1 + 8))&6) != 0 && C.nox_xxx_testUnitBuffs_4FF350(o2, 13) != 0 {
		C.nox_xxx_aud_501960(163, o3, 0, 0)
		v30 := uint8(C.nox_xxx_buffGetPower_4FF570(o2, 13))
		sVC, freeVC := alloc.CString("VampirismCoeff")
		v31 := float64(C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(sVC)), C.int(uint32(v30)-1)))
		freeVC()
		v32 := uint16(int32(float32(v31 * float64(*dmgPtr))))
		if v32 < 1 {
			v32 = 1
		}
		C.nox_xxx_unitAdjustHP_4EE460(o2, C.int(v32))
		v45, freeV45 := alloc.Make([]int32{}, 4)
		v45[0] = int32(*(*float32)(unsafe.Pointer(p2 + 56)))
		v45[1] = int32(*(*float32)(unsafe.Pointer(p2 + 60)))
		v45[2] = int32(*(*float32)(unsafe.Pointer(p1 + 56)))
		v45[3] = int32(*(*float32)(unsafe.Pointer(p1 + 60)))
		C.nox_xxx_netSendVampFx_523270(C.char(int8(162-256)), (*C.short)(unsafe.Pointer(&v45[0])), C.short(v32))
		freeV45()
	}
	nox_xxx_gameballOnPlayerDamage_4E1230(a2, a1, C.int(*dmgPtr))
	if (*(*uint8)(unsafe.Pointer(p1 + 8))&4) != 0 && *dmgPtr >= 20 {
		v37 := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p1 + 748))) + 88))
		if v37 != 1 && v37 != 15 {
			C.nox_xxx_playerSetState_4FA020(o1, 30)
		}
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(6144)) {
		C.sub_4FB050(a2, a1, (*C.int)(unsafe.Pointer(dmgPtr)))
	}
	if a2 != 0 {
		var v38 uintptr
		if (*(*uint8)(unsafe.Pointer(p2 + 8)) & 2) != 0 {
			v38 = p2
		} else {
			v39 := uintptr(*(*uint32)(unsafe.Pointer(p2 + 508)))
			if v39 != 0 && (*(*uint8)(unsafe.Pointer(v39 + 8))&2) != 0 {
				v38 = v39
			}
		}
		if v38 != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(o1, (*C.nox_object_t)(unsafe.Pointer(v38))) != 0 {
			C.sub_532880(C.int(v38))
		}
	}
	if C.nox_xxx_testUnitBuffs_4FF350(o1, 26) != 0 && a5 != 5 {
		v40 := a3
		if v40 == 0 {
			v40 = a2
		}
		if a5 != 15 || a2 != a1 {
			C.nox_xxx_unitShieldReduceDamage_52F710(a1, (*C.int)(unsafe.Pointer(dmgPtr)), a5, v40)
		}
		if *dmgPtr == 0 {
			return 0
		}
	}
	C.nox_xxx_unitDamageClear_4EE5E0(o1, C.int(*dmgPtr))
	return 1
}

//export nox_xxx_gameballOnPlayerDamage_4E1230
func nox_xxx_gameballOnPlayerDamage_4E1230(a1, a2, a3 C.int) {
	p2 := uintptr(uint32(a2))
	if (*(*uint8)(unsafe.Pointer(p2 + 8))&4) == 0 || a3 < 30 {
		return
	}
	pBall := memmap.PtrUint32(0x5D4594, 1563316)
	v3 := *pBall
	if v3 == 0 {
		s, freeS := alloc.CString("GameBall")
		v3 = uint32(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s))))
		freeS()
		*pBall = v3
	}
	v4 := uintptr(*(*uint32)(unsafe.Pointer(p2 + 516)))
	for v4 != 0 {
		if uint32(*(*uint16)(unsafe.Pointer(v4 + 4))) == v3 {
			*(*uint32)(unsafe.Pointer(v4 + 16)) &^= 0x40
			o4 := (*C.nox_object_t)(unsafe.Pointer(v4))
			o2 := (*C.nox_object_t)(unsafe.Pointer(p2))
			C.nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(p2+56)), o4, 30.0)
			C.nox_xxx_unitClearOwner_4EC300(o4)
			C.sub_4EB9B0(C.int(v4), a2)
			p1 := uintptr(uint32(a1))
			teamID := *(*uint8)(unsafe.Pointer(p1 + 52))
			if C.nox_xxx_servObjectHasTeam_419130(C.int(v4+48)) != 0 {
				if v5 := C.nox_xxx_getTeamByID_418AB0(C.int(teamID)); v5 != nil {
					C.sub_4196D0(unsafe.Pointer(v4+48), unsafe.Pointer(v5), C.int(*(*uint32)(unsafe.Pointer(v4+36))), 0)
				}
			} else {
				C.nox_xxx_createAtImpl_4191D0(C.uint8_t(teamID), unsafe.Pointer(v4+48), 1, C.int(*(*uint32)(unsafe.Pointer(v4+36))), 0)
			}
			C.nox_xxx_aud_501960(926, o2, 0, 0)
			return
		}
		v4 = uintptr(*(*uint32)(unsafe.Pointer(v4 + 512)))
	}
}

//export sub_4E14B0
func sub_4E14B0(a1, a2, a3, a4, a5 C.int) C.int {
	if a1 != 0 && (*(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 8))&0x1001000) != 0 &&
		(*(*uint32)(unsafe.Pointer(uintptr(uint32(a1)) + 492)) != 0 || a5 == 12) {
		return nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, a4, a5)
	}
	return 0
}

//export nox_xxx_damageArmor_4E1500
func nox_xxx_damageArmor_4E1500(a1, a2, a3, a4, a5 C.int) C.int {
	p1 := uintptr(uint32(a1))
	if (*(*uint32)(unsafe.Pointer(p1 + 8))&0x2000000) != 0 && (*(*uint32)(unsafe.Pointer(p1 + 492)) != 0 || a5 == 12) {
		v5 := a4
		if a5 == 2 && (*(*uint8)(unsafe.Pointer(p1 + 24))&0x10) != 0 {
			v5 = 2 * a4
		}
		if v5 != 0 {
			return nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, v5, a5)
		}
	}
	return 0
}

func g310_sprintf_1(dst *C.char, fmt *C.char, a *C.char) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a)
}

func g310_sprintf_1d(dst *C.char, fmt *C.char, a *C.char, b C.int) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a, b)
}

func g310_sprintf_2(dst *C.char, fmt *C.char, a *C.char, b *C.char) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a, b)
}
