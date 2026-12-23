package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "common__net_list.h"
#include "client__gui__chathelp.h"
#include "client__gui__servopts__guiserv.h"
#include "common/fs/nox_fs.h"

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
	"bytes"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_playerIncrementElimDeath_4D8D40
func nox_xxx_playerIncrementElimDeath_4D8D40(a1 C.int) {
	obj := AsObjectP(intPtr(a1))
	if obj.ObjClass&4 == 0 {
		return
	}
	obj.UpdateDataPlayer().Player.Field2140++
	if !bool(C.nox_common_gameFlags_check_40A5C0(1024)) {
		return
	}
	if C.sub_40AA00() != 0 && C.sub_40AA20() == 0 {
		for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
			if (byte(asPlayerS(i).Field3680) & 1) != 0 {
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
	obj := asObjectS(a2p)
	if (byte(obj.Field5) & 0x20) != 0 {
		v15, freeV15 := alloc.New(unitHeightPacket{})
		defer freeV15()
		v15.Op = 0x9F // -97
		v15.Unit.set(uint16(obj.NetCode))
		v15.Z = uint8(int64(obj.ZVal))
		v15.Velocity = uint8(int64(obj.Field27))
		v15.Field5 = uint8(int64(math.Float32frombits(obj.Field29)))
		return C.nox_netlist_addToMsgListCli_40EBC0(a1, 1, (*C.uchar)(unsafe.Pointer(v15)), 6)
	}
	pkt, freePkt := alloc.New(spriteStatePacket{})
	defer freePkt()
	z := obj.ZVal
	code := uint16(C.nox_xxx_netGetUnitCodeServ_578AC0(a2p))
	var v11 float64
	if z < 0.0 {
		pkt.Op = 95
		v11 = -float64(z)
	} else {
		pkt.Op = 94
		v11 = float64(z)
	}
	pkt.Unit.set(code)
	pkt.State = uint8(int64(v11))
	return C.nox_netlist_addToMsgListCli_40EBC0(a1, 1, (*C.uchar)(unsafe.Pointer(pkt)), 4)
}

//export nox_xxx_playerReportAnything_4D9900
func nox_xxx_playerReportAnything_4D9900(a1 C.int) {
	obj := AsObjectP(intPtr(a1))
	if obj == nil || obj.ObjClass&4 == 0 {
		return
	}
	ud := obj.UpdateDataPlayer()
	health := obj.HealthData
	if math.Float32frombits(ud.Field58) != math.Float32frombits(ud.Field57) {
		C.nox_xxx_netReportArmorVal_4D8A30(C.int(ud.Player.PlayerInd), C.int(ud.Field57))
		ud.Field58 = ud.Field57
	}
	if ud.Player.Field2168 != ud.Player.GoldVal {
		C.sub_4D8870(C.int(ud.Player.PlayerInd), a1)
		ud.Player.Field2168 = ud.Player.GoldVal
	}
	if ud.Player.Field2172 != byte(obj.Field110) {
		C.sub_4D8840(C.int(ud.Player.PlayerInd), a1)
		ud.Player.Field2172 = byte(obj.Field110)
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		for i := 0; i < 32; i++ {
			v7 := C.nox_common_playerInfoFromNum_417090(C.int(i))
			if v7 != nil && asPlayerS(v7).PlayerUnit != nil &&
				ud.Field80 != uint32(ud.LastReported80[i]) {
				C.sub_4D9D60(C.int(i), a1)
				ud.LastReported80[i] = byte(ud.Field80)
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
					if uint32(AsObjectP(intPtr(v10)).TypeInd) == *pSilv {
						v9 = 1
						break
					}
				}
				if v9 != ud.SentSilverKey[j] {
					C.sub_4D9DF0(C.int(j), a1, C.char(v9))
					ud.SentSilverKey[j] = v9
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
					if uint32(AsObjectP(intPtr(v13)).TypeInd) == *pGold {
						v12 = 1
						break
					}
				}
				if v12 != ud.SentGoldKey[k] {
					C.sub_4D9E30(C.int(k), a1, C.char(v12))
					ud.SentGoldKey[k] = v12
				}
			}
		}
	}

	if ud.Player.StatsPending != 0 {
		C.nox_xxx_netReportTotalHealth_4D85C0(C.int(ud.Player.PlayerInd), (*C.uint32_t)(unsafe.Pointer(obj)))
		C.nox_xxx_netReportTotalMana_4D88C0(C.int(ud.Player.PlayerInd), a1)
		C.nox_xxx_servSendStats_4D8990(C.int(ud.Player.PlayerInd), a1, C.char(ud.Player.Level))
		ud.Player.StatsPending = 0
	}
	if health != nil && health.Cur != ud.Field2_1 {
		C.nox_xxx_netSendPlrHealthToTeam_4D86E0(C.int(ud.Player.PlayerInd))
		ud.Field2_1 = health.Cur
	}
	if ud.ManaCur != ud.ManaPrev {
		C.nox_xxx_netReportMana_4D8930(C.int(ud.Player.PlayerInd), a1)
		ud.ManaPrev = ud.ManaCur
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
	var findData WIN32_FIND_DATAA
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
	v5 := FindFirstFileA(sPat, &findData)
	freePat()
	if v5 != ^uintptr(0) {
		fmt2, freeFmt2 := alloc.CString("%s%s")
		for {
			if (findData.FileAttributes & 0x10) == 0 {
				g310_sprintf_2(&pathName[0], (*C.char)(unsafe.Pointer(fmt2)), &v11[0], (*C.char)(unsafe.Pointer(&findData.cFileName[0])))
				C.sub_41A000(&pathName[0], (*C.nox_savegame_xxx)(unsafe.Pointer(&v10[0])))
				if (uint8(v10[0]) & 2) != 0 {
					v0++
				}
			}
			if FindNextFileA(v5, &findData) == 0 {
				break
			}
		}
		freeFmt2()
		FindClose(v5)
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
	pl := asPlayerS(v2)
	C.nox_xxx_netNeedTimestampStatus_4174F0(v2, 16)
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) && !bool(C.nox_common_gameFlags_check_40A5C0(128)) {
		v3 := pl.PlayerUnit
		if v3 != nil {
			obj := asObjectC(v3)
			C.nox_xxx_spellBuffOff_4FF5B0(obj, 23)
			C.nox_xxx_buffApplyTo_4FF380(obj, 23, C.short(5*uint16(C.gameFPS())), 5)
		}
		for i := C.nox_server_getFirstObject_4DA790(); i != nil; i = C.nox_server_getNextObject_4DA7A0(i) {
			if (asObjectS(i).ObjClass & 0x10000000) != 0 {
				C.nox_xxx_netMarkMinimapObject_417190(a1, i, 1)
			}
		}
	}
	if (pl.Field3680 & 1) == 1 {
		pl.Pos3632Vec = pl.PlayerUnit.PosVec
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
			u := asObjectC(pl.PlayerUnit)
			return (*C.char)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_netStatsMultiplier_4D9C20(u)))))
		}
		C.nox_xxx_guiServerOptsLoad_457500()
	}
	u := asObjectC(pl.PlayerUnit)
	return (*C.char)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_netStatsMultiplier_4D9C20(u)))))
}

//export nox_xxx_netPlayerIncomingServ_4DDF60
func nox_xxx_netPlayerIncomingServ_4DDF60(a1 C.int) C.int {
	v2 := C.nox_common_playerInfoFromNum_417090(a1)
	if v2 == nil {
		C.abort()
	}
	pl := asPlayerS(v2)
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		if a1 != 31 {
			v3 := pl.PlayerUnit
			if v3 != nil {
				v3.UpdateDataPlayer().Field138 = 1
			}
		}
		C.sub_4D9CF0(a1)
		if u := pl.PlayerUnit; u != nil {
			C.sub_4D6000(asObjectC(u))
		}
	}
	C.sub_57B920(unsafe.Pointer(&pl.NetData16))
	v13 := pl.PlayerUnit
	C.dword_5d4594_2649712 |= C.uint32_t(1) << uint32(a1)
	pos := v13.PosVec
	C.nox_xxx_newPlayerSendAllPlayers_4DE300(a1)
	pl.Field4700 = 0
	C.g310_call_v2_u(v13.Init, C.int(uintptr(unsafe.Pointer(v13))), 0)
	pl.Field3676 = 3
	if !bool(C.nox_common_gameFlags_check_40A5C0(512)) {
		pl.Pos3632Vec = pos
	}
	if C.nox_server_sendMotd_108752 != 0 && bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) && !bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		C.nox_xxx_playerSendMOTD_4DD140(a1)
	}
	for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
		pi := asPlayerS(i)
		if pi.PlayerUnit != nil && i != v2 {
			u2 := asObjectC(pl.PlayerUnit)
			ui := asObjectC(pi.PlayerUnit)
			pid := C.int(pi.PlayerInd)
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
		ball := (*ballStatus)(unsafe.Pointer(C.sub_4E8310()))
		C.nox_xxx_netSendBallStatus_4D95F0(a1, C.char(ball.State), C.short(ball.Unit))
	} else if bool(C.nox_common_gameFlags_check_40A5C0(32)) {
		for j := C.nox_server_teamFirst_418B10(); j != nil; j = C.nox_server_teamNext_418B60(j) {
			flag := (*flagStatus)(unsafe.Pointer(C.sub_4E8320(C.uchar(asTeamP(unsafe.Pointer(j)).IDVal))))
			C.nox_xxx_netSendFlagStatus_4D95A0(a1, C.char(flag.Team), C.char(flag.State), C.char(flag.Field1), C.short(flag.Unit))
		}
	}
	C.nox_xxx_sendAllClientStatus_4175C0(C.int(uintptr(unsafe.Pointer(pl))))
	if C.sub_409F40(0x2000) != 0 {
		C.nox_xxx_sendAllPlayerIDs_4DE270(C.int(uintptr(unsafe.Pointer(pl))))
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		for k := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); k != nil; k = C.nox_xxx_getNextPlayerUnit_4DA7F0(k) {
			if asObjectS(k).UpdateDataPlayer().Player.Field4792 == 1 {
				C.sub_4D9D20(a1, k)
			}
		}
		C.sub_4D7A60(a1)
	}
	return C.int(v13.NetCode)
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
	ud := asPlayerS(plr).PlayerUnit.UpdateDataPlayer()
	if ud.Trade70 != nil {
		C.nox_xxx_shopCancelSession_510DC0(unsafe.Pointer(ud.Trade70))
	}
	ud.Trade70 = nil
	C.sub_510E20(C.int(plr.playerInd))
	C.sub_4FF990(C.uint(1) << uint32(plr.playerInd))
	if !bool(C.nox_common_gameFlags_check_40A5C0(2)) {
		plr.active = 0
	}
	for _, field := range playerProtectionFields(asPlayerS(plr)) {
		C.sub_56F4F0((*C.int)(unsafe.Pointer(field)))
	}
	buf, freeBuf := alloc.New(unitPacket{})
	buf.Op = 46
	buf.Unit.set(uint16(C.nox_xxx_netGetUnitCodeServ_578AC0(plr.playerUnit)))
	C.nox_xxx_netSendPacket0_4E5420(ind|0x80, unsafe.Pointer(buf), 3, 0, 0)
	freeBuf()
	C.nox_xxx_delayedDeleteObject_4E5CC0(plr.playerUnit)
	plr.playerUnit = nil
	for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		clearPlayerReports(asObjectS(i).UpdateDataPlayer(), int(ind))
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
			if asObjectS(res).UpdateDataPlayer().Field78 != 0 {
				C.sub_4E8E60()
				return
			}
		}
	}
}

//export sub_4DF020
func sub_4DF020() *C.char {
	settings, freeSettings := alloc.New(server.Settings2{})
	defer freeSettings()
	res := C.sub_459AA0(unsafe.Pointer(settings))
	// Only the first 58 bytes are part of the wire representation.
	raw := unsafe.Slice((*byte)(unsafe.Pointer(settings)), 58)
	dst := memmap.PtrT[[58]byte](0x5D4594, 1563214)
	if !bytes.Equal(raw, dst[:]) {
		for i := C.nox_common_playerInfoGetFirst_416EA0(); i != nil; i = C.nox_common_playerInfoGetNext_416EE0(i) {
			pid := asPlayerS(i).PlayerInd
			if pid != 31 {
				C.nox_xxx_netGuiGameSettings_4DD9B0(1, unsafe.Pointer(settings), C.int(pid))
			}
		}
		copy(dst[:], raw)
		return nil
	}
	return (*C.char)(unsafe.Pointer(res))
}

//export sub_4DF3C0
func sub_4DF3C0(pl *C.nox_playerInfo) {
	player := asPlayerS(pl)
	unit := player.PlayerUnit
	v3 := unsafe.Pointer(C.sub_416640())
	if unit == nil {
		return
	}
	if C.sub_40A740() == 0 && !bool(C.nox_common_gameFlags_check_40A5C0(0x8000)) {
		if uint8(C.nox_xxx_getTeamCounter_417DD0()) != 0 {
			if v4 := C.sub_4189D0(); v4 != nil {
				if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&unit.TeamVal)))) == 0 {
					C.nox_xxx_createAtImpl_4191D0(C.uint8_t(asTeamP(unsafe.Pointer(v4)).IDVal), unsafe.Pointer(&unit.TeamVal), 1, C.int(unit.NetCode), 1)
				}
			}
		}
		return
	}
	if player.Field2068 == 0 {
		return
	}
	v5 := unsafe.Pointer(C.nox_server_teamByXxx_418AE0(C.int(player.Field2068)))
	if v5 == nil {
		v8 := int((*server.Settings)(v3).Field52)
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
		C.sub_418800((*C.wchar2_t)(v5), (*C.wchar2_t)(unsafe.Pointer(&player.Field2072[0])), 0)
		C.sub_418830(C.int(uintptr(v5)), C.int(player.Field2068))
		C.sub_4184D0((*C.nox_team_t)(v5))
	}
	if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&unit.TeamVal)))) != 0 {
		C.sub_4196D0(unsafe.Pointer(&unit.TeamVal), v5, C.int(unit.NetCode), 0)
	} else {
		C.nox_xxx_createAtImpl_4191D0(C.uint8_t(asTeamP(v5).IDVal), unsafe.Pointer(&unit.TeamVal), 1, C.int(unit.NetCode), 0)
	}
}

//export nox_xxx_effectRegeneration_4E01D0
func nox_xxx_effectRegeneration_4E01D0(a1, a2 C.int) {
	if a2 == 0 {
		return
	}
	item := AsObjectP(intPtr(a2))
	holder := item.InvHolder
	if holder == nil {
		return
	}
	if holder.HealthData == nil {
		return
	}
	if uint32(C.gameFrame())-holder.Frame134 < uint32(C.gameFPS()) || (holder.ObjFlags&0x8020) != 0 {
		return
	}
	obj := asObjectC(holder)
	v3 := uint16(C.nox_xxx_unitGetMaxHP_4EE7A0(C.int(uintptr(unsafe.Pointer(holder)))))
	if uint16(C.nox_xxx_unitGetHP_4EE780(obj)) < v3 {
		v4 := uint32((*server.ModifierEff)(intPtr(a1)).Update100.Val)
		if (item.ObjClass & 0x2000000) != 0 {
			if (C.nox_xxx_unitArmorInventoryEquipFlags_415C70(asObjectC(item)) & 0x4000) != 0 {
				v4 /= 3
			}
		}
		denom := v4 * uint32(C.gameFPS()) / uint32(uint16(C.nox_xxx_unitGetMaxHP_4EE7A0(C.int(uintptr(unsafe.Pointer(holder))))))
		if uint32(C.gameFrame())%denom == 0 {
			C.nox_xxx_unitAdjustHP_4EE460(obj, 1)
		}
	}
}

//export nox_xxx_stunEffect_4E04D0
func nox_xxx_stunEffect_4E04D0(a1, a2, a3, a4 C.int) {
	victim := AsObjectP(intPtr(a4))
	if (victim.ObjClass & 6) == 0 {
		return
	}
	target, freeV9 := alloc.New(server.SpellAcceptArg{})
	defer freeV9()
	target.Obj = (*server.Object)(intPtr(a4))
	target.Pos = victim.PosVec
	v6 := (*server.ModifierEff)(intPtr(a1)).AttackPreHit52.Val
	C.nox_xxx_castStun_52C2C0(74, a3, a3, a3, (*C.int)(unsafe.Pointer(target)), C.char(v6))
	if (victim.ObjClass & 4) != 0 {
		zero := C.int(0)
		pid := victim.UpdateDataPlayer().Player.PlayerInd
		C.nox_xxx_netInformTextMsg_4DA0F0(C.int(pid), 13, &zero)
	}
}

//export nox_xxx_confuseEffect_4E0670
func nox_xxx_confuseEffect_4E0670(a1, a2, a3, a4 C.int) {
	victim := AsObjectP(intPtr(a4))
	if (victim.ObjClass & 6) == 0 {
		return
	}
	target, freeV9 := alloc.New(server.SpellAcceptArg{})
	defer freeV9()
	target.Obj = (*server.Object)(intPtr(a4))
	target.Pos = victim.PosVec
	v6 := (*server.ModifierEff)(intPtr(a1)).AttackPreHit52.Val
	C.nox_xxx_castConfuse_52C1E0(12, a3, a3, a3, (*C.int)(unsafe.Pointer(target)), C.char(v6))
	if (victim.ObjClass & 4) != 0 {
		one := C.int(1)
		pid := victim.UpdateDataPlayer().Player.PlayerInd
		C.nox_xxx_netInformTextMsg_4DA0F0(C.int(pid), 13, &one)
	}
}

//export nox_xxx_lightngEffect_4E06F0
func nox_xxx_lightngEffect_4E06F0(a1, a2, a3, a4 C.int) {
	if a4 == 0 {
		return
	}
	victim := AsObjectP(intPtr(a4))
	fn := victim.Damage
	dmg := uint32(int64((*server.ModifierEff)(intPtr(a1)).AttackPreHit52.Valf))
	C.g310_call_v5(fn, a4, a3, a2, C.uint32_t(dmg), 9)
	C.nox_xxx_netSendPointFx_522FF0(C.char(int8(129-256)), (*C.float2)(unsafe.Pointer(&victim.PosVec)))
	C.nox_xxx_aud_501960(225, asObjectC(victim), 0, 0)
}

//export nox_xxx_drainMEffect_4E0740
func nox_xxx_drainMEffect_4E0740(a1, a2, a3, a4 C.int, a5 *C.int) {
	if a3 == 0 || a4 == 0 || (AsObjectP(intPtr(a4)).ObjClass&6) == 0 {
		return
	}
	v5 := int32(int64(float64((*server.ModifierEff)(intPtr(a1)).AttackPreDmg64.Valf) * float64(*a5)))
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
	victim := AsObjectP(intPtr(a4))
	v5 := victim.ObjClass
	if (v5 & 6) == 0 {
		return
	}
	if (v5&2) != 0 && (victim.ObjSubClass&0x40) != 0 {
		return
	}
	v6 := int32(int64(float64(*a5) * float64((*server.ModifierEff)(intPtr(a1)).AttackPreDmg64.Valf)))
	if v6 == 0 {
		v6 = 1
	}
	o3 := (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(a3))))
	o4 := asObjectC(victim)
	v7 := int32(uint16(C.nox_xxx_unitGetHP_4EE780(o4)))
	if v7 < v6 {
		C.nox_xxx_unitAdjustHP_4EE460(o3, C.int(v7))
	} else {
		C.nox_xxx_unitAdjustHP_4EE460(o3, C.int(v6))
	}
}

//export nox_xxx_poisonEffect_4E0850
func nox_xxx_poisonEffect_4E0850(a1, a2, a3, a4 C.int) {
	victim := AsObjectP(intPtr(a4))
	if (victim.ObjClass&4) != 0 &&
		victim.UpdateDataPlayer().State == 16 &&
		(C.nox_server_testTwoPointsAndDirection_4E6E50((*C.float2)(unsafe.Pointer(&victim.PosVec)), C.int(int16(victim.Direction1)), (*C.float2)(unsafe.Pointer(&AsObjectP(intPtr(a3)).PosVec)))&1) != 0 {
		return
	}
	if (victim.ObjClass&6) != 0 && C.nox_xxx_activatePoison_4EE7E0(a4, 1, C.int(uint32((*server.ModifierEff)(intPtr(a1)).AttackPreDmg64.Val))) != 0 {
		if (victim.ObjClass & 4) != 0 {
			two := C.int(2)
			pid := victim.UpdateDataPlayer().Player.PlayerInd
			C.nox_xxx_netInformTextMsg_4DA0F0(C.int(pid), 13, &two)
		}
	}
}

//export nox_xxx_sympathyEffect_4E08E0
func nox_xxx_sympathyEffect_4E08E0(a1, a2, a3, a4 C.int, a5 *C.int) {
	if a3 == 0 || a4 == 0 || (AsObjectP(intPtr(a4)).ObjClass&6) == 0 {
		return
	}
	v10 := (*server.ModifierEff)(intPtr(a1)).AttackPreDmg64.Valf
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
	p1 := AsObjectP(intPtr(a1))
	o1 := asObjectC(p1)
	if C.nox_xxx_testUnitBuffs_4FF350(o1, 23) != 0 {
		if (uint8(C.gameFrame()) & 3) == 0 {
			C.nox_xxx_aud_501960(71, o1, 0, 0)
		}
		return 1
	}
	if (p1.ObjClass & 2) != 0 {
		v7 := p1.UpdateDataMonster()
		v7.Field547 = 0
		if a5 == 1 || a5 == 12 || a5 == 7 || a5 == 14 || a5 == 6 {
			v7.StatusFlags |= 0x80000
		}
	}
	if (p1.ObjFlags & 0x8000) != 0 {
		if C.nox_xxx_unitIsZombie_534A40(a1) == 0 {
			return 1
		}
		v9 := a3
		if v9 == 0 {
			v9 = a2
		}
		p1.Obj130 = AsObjectP(intPtr(v9))
		p1.Field131 = uint32(a5)
		p1.Frame134 = uint32(C.gameFrame())
		return 1
	}
	p2 := AsObjectP(intPtr(a2))
	o2 := asObjectC(p2)
	p3 := AsObjectP(intPtr(a3))
	o3 := asObjectC(p3)
	if !bool(C.nox_xxx_CheckGameplayFlags_417DA0(1)) {
		if v11 := C.nox_xxx_findParentChainPlayer_4EC580(o2); v11 != nil {
			v12 := asObjectS(v11)
			if (v12.ObjClass&6) != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(o1, v11) == 0 &&
				(p1 != v12 || bool(C.nox_common_gameFlags_check_40A5C0(4096))) {
				return 1
			}
		}
	}
	if (a2 != 0 && a3 != 0 && C.nox_xxx_unitIsEnemyTo_5330C0(o1, o2) == 0 && (p1.ObjClass&6) != 0 &&
		C.sub_4E1400(a2, (*C.uint32_t)(unsafe.Pointer(p3))) != 0 && C.sub_4E1470(a3) == 0) ||
		(p1.ObjFlags&2) != 0 {
		return 1
	}
	if a2 != 0 && C.nox_xxx_testUnitBuffs_4FF350(o1, 22) != 0 && (p2.ObjClass&6) != 0 && a3 != 0 && C.sub_4E1400(a2, (*C.uint32_t)(unsafe.Pointer(p3))) != 0 {
		C.nox_xxx_aud_501960(135, o2, 0, 0)
		C.nox_xxx_spellBuffOff_4FF5B0(o1, 22)
		sSD, freeSD := alloc.CString("ShockDamage")
		v41 := float32(C.nox_xxx_gamedataGetFloatTable_419D70((*C.char)(unsafe.Pointer(sSD)), 4))
		freeSD()
		fn := p2.Damage
		C.g310_call_v5(fn, a2, a1, 0, C.uint32_t(int32(v41)), 9)
		if (p2.ObjClass & 4) != 0 {
			C.nox_xxx_playerSetState_4FA020(o2, 23)
		}
	}
	dmg := int32(a4)
	if (p1.ObjClass & 2) != 0 {
		v14 := p1.ObjSubClass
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
		v18 := p1.ObjClass
		if (v18 & 4) != 0 {
			p1.UpdateDataPlayer().Field40_0 = 2
		} else if (v18&2) != 0 && (p1.ObjSubClass&0x10) != 0 {
			p1.UpdateDataMonster().Field523_2 = 2
		}
	}
	if a2 == 0 {
		p1.Pos132.X = 0
		p1.Pos132.Y = 0
		if a5 == 12 {
			C.nox_xxx_spellBuffOff_4FF5B0(o1, 0)
		}
	} else {
		if a3 != 0 {
			if (p3.ObjClass & 0x1001000) != 0 {
				p1.Pos132 = p2.PrevPos
			} else {
				p1.Pos132 = p3.PrevPos
			}
			if a3 != a2 && (p1.ObjClass&2) != 0 {
				v20 := p1.UpdateDataMonster()
				v20.Field547 = 1
				v20.Field546 = uint32(p3.TypeInd)
			}
		} else {
			p1.Pos132 = p2.PrevPos
			if (a5 == 10 || a5 == 2) && (p1.ObjClass&2) != 0 {
				v20 := p1.UpdateDataMonster()
				v20.Field547 = 1
				v20.Field546 = uint32(p2.TypeInd)
			}
		}
		C.nox_xxx_spellBuffOff_4FF5B0(o1, 0)
	}
	dmgPtr, freeDmg := alloc.New(dmg)
	defer freeDmg()
	v22 := p1.ObjClass
	if (v22&4) != 0 || ((v22&2) != 0 && (p1.ObjSubClass&0x10) != 0) {
		C.nox_xxx_itemApplyDefendEffect2_4E1320(a1, a2, a3, (*C.int)(unsafe.Pointer(dmgPtr)), a5)
	}
	if a3 != 0 {
		p1.Obj130 = AsObjectP(intPtr(a3))
	} else {
		p1.Obj130 = AsObjectP(intPtr(a2))
	}
	p1.Field131 = uint32(a5)
	p1.Frame134 = uint32(C.gameFrame())
	if (p1.ObjClass & 2) != 0 {
		v24 := p1.UpdateDataMonster()
		v24.StatusFlags |= 0x200
		if v24.Field547 == 0 {
			v24.Field547 = 2
			v24.Field546 = uint32(a5)
		}
	}
	if a3 != 0 && (p3.ObjClass&0x1001000) != 0 {
		C.nox_xxx_itemApplyPreDamageEffect_4E13B0(a1, a2, a3, C.int(uintptr(unsafe.Pointer(dmgPtr))))
	}
	if a1 != a3 || (p1.ObjClass&0x1001000) == 0 {
		playDefault := true
		if a2 != 0 && (p2.ObjClass&2) != 0 && p2.UpdateData != nil {
			if v27 := C.nox_xxx_monsterGetSoundSet_424300(o2); v27 != nil {
				if v28 := (*monsterSoundSet)(unsafe.Pointer(v27)).melee_attack_hitting_sound; v28 != 0 && C.nox_xxx_getSevenDwords3_501940(C.int(v28)) > 0 {
					playDefault = false
				}
			}
		}
		if playDefault {
			src := a2
			if a3 != 0 {
				src = a3
			}
			if v29 := p1.DamageSound; v29 != nil {
				C.g310_call_v2_i(v29, a1, src)
			} else {
				C.nox_xxx_soundDefaultDamageSound_532E20(o1, (*C.nox_object_t)(unsafe.Pointer(uintptr(uint32(src)))))
			}
		}
	}
	if a2 != 0 && (p1.ObjClass&6) != 0 && C.nox_xxx_testUnitBuffs_4FF350(o2, 13) != 0 {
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
		line, freeV45 := alloc.New(C.int4{})
		line.field_0 = C.int(p2.PosVec.X)
		line.field_4 = C.int(p2.PosVec.Y)
		line.field_8 = C.int(p1.PosVec.X)
		line.field_C = C.int(p1.PosVec.Y)
		C.nox_xxx_netSendVampFx_523270(C.char(int8(162-256)), (*C.short)(unsafe.Pointer(line)), C.short(v32))
		freeV45()
	}
	nox_xxx_gameballOnPlayerDamage_4E1230(a2, a1, C.int(*dmgPtr))
	if (p1.ObjClass&4) != 0 && *dmgPtr >= 20 {
		v37 := p1.UpdateDataPlayer().State
		if v37 != 1 && v37 != 15 {
			C.nox_xxx_playerSetState_4FA020(o1, 30)
		}
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(6144)) {
		C.sub_4FB050(a2, a1, (*C.int)(unsafe.Pointer(dmgPtr)))
	}
	if a2 != 0 {
		var v38 *server.Object
		if (p2.ObjClass & 2) != 0 {
			v38 = p2
		} else {
			v39 := p2.ObjOwner
			if v39 != nil && (v39.ObjClass&2) != 0 {
				v38 = v39
			}
		}
		if v38 != nil && C.nox_xxx_unitIsEnemyTo_5330C0(o1, asObjectC(v38)) != 0 {
			C.sub_532880(C.int(uintptr(unsafe.Pointer(v38))))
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
	p2 := AsObjectP(intPtr(a2))
	if (p2.ObjClass&4) == 0 || a3 < 30 {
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
	v4 := p2.Field129
	for v4 != nil {
		if uint32(v4.TypeInd) == v3 {
			v4.ObjFlags &^= 0x40
			o4 := asObjectC(v4)
			o2 := asObjectC(p2)
			C.nox_xxx_objectApplyForce_52DF80((*C.float)(unsafe.Pointer(&p2.PosVec)), o4, 30.0)
			C.nox_xxx_unitClearOwner_4EC300(o4)
			C.sub_4EB9B0(C.int(uintptr(unsafe.Pointer(v4))), a2)
			p1 := AsObjectP(intPtr(a1))
			teamID := p1.TeamVal.ID
			if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&v4.TeamVal)))) != 0 {
				if v5 := C.nox_xxx_getTeamByID_418AB0(C.int(teamID)); v5 != nil {
					C.sub_4196D0(unsafe.Pointer(&v4.TeamVal), unsafe.Pointer(v5), C.int(v4.NetCode), 0)
				}
			} else {
				C.nox_xxx_createAtImpl_4191D0(C.uint8_t(teamID), unsafe.Pointer(&v4.TeamVal), 1, C.int(v4.NetCode), 0)
			}
			C.nox_xxx_aud_501960(926, o2, 0, 0)
			return
		}
		v4 = v4.Field128
	}
}

//export sub_4E14B0
func sub_4E14B0(a1, a2, a3, a4, a5 C.int) C.int {
	if a1 != 0 && (AsObjectP(intPtr(a1)).ObjClass&0x1001000) != 0 &&
		(AsObjectP(intPtr(a1)).InvHolder != nil || a5 == 12) {
		return nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, a4, a5)
	}
	return 0
}

//export nox_xxx_damageArmor_4E1500
func nox_xxx_damageArmor_4E1500(a1, a2, a3, a4, a5 C.int) C.int {
	p1 := AsObjectP(intPtr(a1))
	if (p1.ObjClass&0x2000000) != 0 && (p1.InvHolder != nil || a5 == 12) {
		v5 := a4
		if a5 == 2 && (p1.Material&0x10) != 0 {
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
