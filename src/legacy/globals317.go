package legacy

/*
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_2.h"
#include "GAME4_3.h"

extern uint32_t dword_5d4594_1568868;
extern unsigned int dword_5d4594_2650652;

extern uint32_t gameFPS();
extern int nox_common_randomInt_415FA0(int min, int max);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_mapFindPlayerStart_4F7AB0
func nox_xxx_mapFindPlayerStart_4F7AB0(a1 *C.float2, a2p *C.nox_object_t) {
	if C.dword_5d4594_1568868 == 0 {
		s, freeS := alloc.CString("PlayerStart")
		C.dword_5d4594_1568868 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s))))
		freeS()
	}
	if a2p == nil {
		return
	}
	a2 := asObjectS(a2p)
	v16 := C.int(0)
	if C.nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&a2.TeamVal)))) != 0 {
		v16 = C.int(a2.TeamVal.ID)
		C.nox_xxx_getTeamByID_418AB0(v16)
	}
	v4 := int32(0)
	var v5 *C.nox_object_t
	v6 := C.nox_server_getFirstObject_4DA790()
	if v6 == nil {
		a1.field_0 = 2000.0
		a1.field_4 = 2000.0
		return
	}
	for v6 != nil {
		if uint32(asObjectS(v6).TypeInd) == uint32(C.dword_5d4594_1568868) {
			v5 = v6
			if C.sub_4F7CE0(C.int(uintptr(unsafe.Pointer(v6))), v16) != 0 {
				v4++
			}
		}
		v6 = C.nox_server_getNextObject_4DA7A0(v6)
	}
	if v4 == 0 {
		if v5 == nil {
			a1.field_0 = 2000.0
			a1.field_4 = 2000.0
			return
		}
		*a1 = *(*C.float2)(unsafe.Pointer(&asObjectS(v5).PosVec))
		return
	}
	v17 := float32(0.0)
	var best *C.nox_object_t
	v8 := true
	for v9 := C.nox_server_getFirstObject_4DA790(); v9 != nil; v9 = C.nox_server_getNextObject_4DA7A0(v9) {
		if uint32(asObjectS(v9).TypeInd) == uint32(C.dword_5d4594_1568868) && C.sub_4F7CE0(C.int(uintptr(unsafe.Pointer(v9))), v16) != 0 {
			v15 := float32(10000000.0)
			for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
				if i != a2p && C.nox_xxx_unitIsEnemyTo_5330C0(a2p, i) != 0 {
					dx := float64(asObjectS(v9).PosVec.X) - float64(asObjectS(i).PosVec.X)
					dy := float64(asObjectS(v9).PosVec.Y) - float64(asObjectS(i).PosVec.Y)
					d2 := dy*dy + dx*dx
					if d2 < float64(v15) {
						v15 = float32(d2)
					}
					v8 = false
				}
			}
			if float64(v15) > float64(v17) {
				best = v9
				v17 = v15
			}
		}
	}
	if v8 || best == nil {
		v14 := C.nox_common_randomInt_415FA0(0, C.int(v4-1))
		for best = C.nox_server_getFirstObject_4DA790(); best != nil; best = C.nox_server_getNextObject_4DA7A0(best) {
			if uint32(asObjectS(best).TypeInd) == uint32(C.dword_5d4594_1568868) && C.sub_4F7CE0(C.int(uintptr(unsafe.Pointer(best))), v16) != 0 {
				if v14 == 0 {
					break
				}
				v14--
			}
		}
	}
	*a1 = *(*C.float2)(unsafe.Pointer(&asObjectS(best).PosVec))
}

//export nox_xxx_playerRespawn_4F7EF0
func nox_xxx_playerRespawn_4F7EF0(a1p *C.nox_object_t) C.short {
	v2 := C.sub_416640()
	v1 := uintptr(unsafe.Pointer(v2))
	if a1p == nil {
		return C.short(v1)
	}
	p := asObjectS(a1p)
	v3 := (*server.PlayerUpdateData)(p.UpdateData)
	v4 := v3.Player
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && v3.Field137 != 0 {
		return C.short(v3.Field137)
	}
	if v4 != nil {
		v4.Field4700 = 0
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		C.nox_xxx_playerMakeDefItems_4EF7D0(C.int(uintptr(unsafe.Pointer(p))), 1, 1)
		if idx := v3.Player.Index(); idx >= 0 && idx < len(v3.LastReported80) {
			v3.LastReported80[idx] = 0xFA
		}
		s, freeS := alloc.CString("GeneralPrint:Respawn")
		C.nox_xxx_netPriMsgToPlayer_4DA2C0(a1p, (*C.char)(unsafe.Pointer(s)), 0)
		freeS()
		C.nox_xxx_aud_501960(1006, a1p, 0, 0)
	} else {
		C.nox_xxx_playerMakeDefItems_4EF7D0(C.int(uintptr(unsafe.Pointer(p))), 1, 0)
		C.nox_xxx_aud_501960(148, a1p, 0, 0)
	}
	if C.dword_5d4594_2650652 == 0 || (*server.Settings)(unsafe.Pointer(v2)).PlayerSkeletons58 != [4]byte{} {
		C.nox_xxx_respawnPlayerImpl_53FBC0((*C.float)(unsafe.Pointer(&p.PosVec)), C.int(int16(p.Direction1)))
	}
	var v9 C.float2
	v9.field_0 = C.float(p.PosVec.X)
	v9.field_4 = C.float(p.PosVec.Y)
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && v3.Field77 != nil {
		sub_4F80C0(C.int(uintptr(v3.Field77)), &v9)
	} else {
		nox_xxx_mapFindPlayerStart_4F7AB0(&v9, a1p)
	}
	C.nox_xxx_unitMove_4E7010(a1p, &v9)
	if bool(C.nox_common_gameFlags_check_40A5C0(16)) && bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) {
		unit := v4.PlayerUnit
		team := (*server.Team)(unsafe.Pointer(C.nox_xxx_getTeamByID_418AB0(C.int(unit.TeamVal.ID))))
		if team != nil && team.Field76 != 0 && AsObjectP(unsafe.Pointer(uintptr(team.Field76))).InvHolder == nil {
			C.sub_4F3400(C.int(uintptr(unsafe.Pointer(unit))), C.int(team.Field76), 1)
		}
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		C.nox_xxx_buffApplyTo_4FF380(a1p, 23, C.short(5*uint16(C.gameFPS())), 5)
		return 1
	}
	return 0
}

//export sub_4F80C0
func sub_4F80C0(a1 C.int, a3 *C.float2) C.int {
	src := (*C.float2)(unsafe.Pointer(&AsObjectP(intPtr(a1)).PosVec))
	*a3 = *src
	var res C.int
	for v2 := 32; v2 != 0; v2-- {
		sub_4ED970(60.0, src, a3)
		res = C.nox_xxx_mapTileAllowTeleport_411A90(a3)
		if res == 0 {
			break
		}
	}
	return res
}
