package legacy

/*
#include "common__system__team.h"
#include "GAME2.h"
#include "client__gui__servopts__guiserv.h"
extern unsigned int nox_player_netCode_85319C;
*/
import "C"
import (
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/server"
)

type nox_team_t = C.nox_team_t

func asTeam(p *nox_team_t) *server.Team {
	if p == nil {
		return nil
	}
	return asTeamP(unsafe.Pointer(p))
}

func asTeamP(p unsafe.Pointer) *server.Team {
	if p == nil {
		return nil
	}
	return (*server.Team)(p)
}

func nox_server_teamByXxx_418AE0(a1 int) *nox_team_t {
	return (*nox_team_t)(GetServer().S().Teams.ByXxx(a1).C())
}

func nox_xxx_getTeamByID_418AB0(a1 int) *nox_team_t {
	return (*nox_team_t)(GetServer().S().Teams.ByID(server.TeamID(a1)).C())
}

func nox_server_teamFirst_418B10() *nox_team_t {
	return (*nox_team_t)(GetServer().S().Teams.First().C())
}

func nox_server_teamNext_418B60(t *nox_team_t) *nox_team_t {
	return (*nox_team_t)(GetServer().S().Teams.Next(asTeam(t)).C())
}

func nox_server_teamTitle_418C20(a1 int) *wchar2_t {
	return internWStr(GetServer().S().Teams.TeamTitle(server.TeamColor(a1)))
}

func nox_xxx_teamCreate_4186D0(a1 C.char) *nox_team_t {
	return (*nox_team_t)(GetServer().S().Teams.Create(server.TeamID(a1)).C())
}

func nox_xxx_materialGetTeamColor_418D50(t *nox_team_t) C.uint {
	c := GetServer().S().Teams.GetTeamColor(asTeam(t))
	return C.uint(noxcolor.ToRGBA5551Color(c).Color32())
}

func nox_xxx_getTeamCounter_417DD0() C.uchar {
	return C.uchar(GetServer().S().Teams.Count())
}

func nox_server_teamsResetYyy_417D00() int {
	return GetServer().TeamsResetYyy()
}

func nox_server_teamsZzz_419030(a1 int) int {
	return GetServer().TeamsRemoveActive(a1 != 0)
}

func sub_418F20(t *nox_team_t, a2 int) {
	GetServer().TeamRemove(asTeam(t), a2 != 0)
}
func Sub_459CD0() {
	sub_459CD0()
}
func Sub_456FA0() {
	sub_456FA0()
}
func Sub_418E40(t *server.Team, p *server.ObjectTeam) {
	sub_418E40(t.C(), unsafe.Pointer(p))
}
func Sub_456EA0(name string) {
	sub_456EA0(internWStr(name))
}
