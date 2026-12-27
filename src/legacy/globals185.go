package legacy

import "C"
import "unsafe"

// Functions of the winners of the deathmatches (of the lowest and the highest scores) and the
// checks of the victories, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

//export sub_5095E0
func sub_5095E0() C.int {
	// Of the lowest scores.
	return dmWinner(0x7FFFFFFF, true, func(v, best int32) bool { return v <= best })
}

//export sub_5098A0
func sub_5098A0() C.int {
	// Of the highest scores.
	return dmWinner(-0x80000000, false, func(v, best int32) bool { return v >= best })
}

// dmWinner sets the flag 8 of the game, and reports the winner of the best score (of the signed
// compares, from best, of the last of the best): of the active teams (at 52), then of the units of
// the players of no teams, not observers (of the flag 1 at 3680), of their scores at off. It
// reports no team of a tie (of the best of a previous one, team or unit of its kind).
func dmWinner(best int32, fewest bool, better func(v, best int32) bool) C.int {
	var team, unit unsafe.Pointer
	tie := false
	for i := nox_server_teamFirst_418B10(); i != nil; i = nox_server_teamNext_418B60(i) {
		if v := int32(asTeamP(unsafe.Pointer(i)).Lessons); better(v, best) {
			tie = v == best && team != nil
			best = v
			team = unsafe.Pointer(i)
		}
	}
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		p := unsafe.Pointer(u)
		if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&AsObjectP(p).TeamVal)))) != 0 {
			continue
		}
		pl := unsafe.Pointer(asPlayerUpdate(AsObjectP(p).UpdateData).Player)
		if uint8(AsPlayerP(pl).Field3680)&1 != 0 {
			continue
		}
		v := AsPlayerP(pl).Lessons
		if fewest {
			v = int32(AsPlayerP(pl).Field2140)
		}
		if better(v, best) {
			tie = v == best && unit != nil
			best = v
			unit = p
		}
	}
	nox_xxx_setGameFlags_40A4D0(8)
	if tie {
		return nox_xxx_netSendDMTeamWinner_4D8BF0(0, 1)
	}
	if unit != nil {
		return nox_xxx_netSendDMWinner_4D8B90(C.int(uintptr(unit)), 1)
	}
	if team != nil {
		return nox_xxx_netSendDMTeamWinner_4D8BF0(C.int(uintptr(team)), 1)
	}
	return 0
}

//export nox_server_checkVictory_509A60
func nox_server_checkVictory_509A60() {
	// Of the flag 1024 (of the eliminations): of the limit of the mode (of 16 bits, of none for 0),
	// reports the winner of the units of the players not observers (of the flag 1 at 3680) of the
	// lives (at 2140, unsigned) under the limit, of a single team (of the teams of their ids at 52,
	// or none) or a single unit of no team (or none), of more than one playing, and sets the flag 8
	// of the game. Else, of no flag 512: of the limit (of none for 0), reports the first active team
	// of its score (at 52) at the limit at least, or else the first such unit of a player not an
	// observer (of its score at 2136, signed), and sets the flag 8.
	if nox_common_gameFlags_check_40A5C0(1024) {
		limit := uint32(uint16(nox_xxx_servGamedataGet_40A020(C.short(nox_common_gameFlags_getVal_40A5B0()))))
		if limit < 1 {
			return
		}
		var team, unit unsafe.Pointer
		for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
			p := unsafe.Pointer(u)
			pl := unsafe.Pointer(asPlayerUpdate(AsObjectP(p).UpdateData).Player)
			if uint8(AsPlayerP(pl).Field3680)&1 != 0 || AsPlayerP(pl).Field2140 >= limit {
				continue
			}
			if nox_xxx_servObjectHasTeam_419130(C.int(uintptr(unsafe.Pointer(&AsObjectP(p).TeamVal)))) != 0 {
				t := unsafe.Pointer(nox_xxx_getTeamByID_418AB0(int(uint8(AsObjectP(p).TeamVal.ID))))
				if team == nil {
					team = t
				} else if team != t {
					return
				}
			} else {
				if unit != nil || team != nil {
					return
				}
				unit = p
			}
		}
		if nox_xxx_gamePlayIsAnyPlayers_40A8A0() == 0 {
			return
		}
		nox_xxx_setGameFlags_40A4D0(8)
		if team != nil {
			nox_xxx_netSendDMTeamWinner_4D8BF0(C.int(uintptr(team)), 0)
		} else {
			nox_xxx_netSendDMWinner_4D8B90(C.int(uintptr(unit)), 0)
		}
		return
	}
	if nox_common_gameFlags_check_40A5C0(512) {
		return
	}
	limit := int32(uint16(nox_xxx_servGamedataGet_40A020(C.short(nox_common_gameFlags_getVal_40A5B0()))))
	if limit == 0 {
		return
	}
	for t := nox_server_teamFirst_418B10(); t != nil; t = nox_server_teamNext_418B60(t) {
		if int32(asTeam(t).Lessons) >= limit {
			nox_xxx_setGameFlags_40A4D0(8)
			nox_xxx_netSendDMTeamWinner_4D8BF0(C.int(uintptr(unsafe.Pointer(t))), 0)
			return
		}
	}
	for u := nox_xxx_getFirstPlayerUnit_4DA7C0(); u != nil; u = nox_xxx_getNextPlayerUnit_4DA7F0(u) {
		p := unsafe.Pointer(u)
		pl := unsafe.Pointer(asPlayerUpdate(AsObjectP(p).UpdateData).Player)
		if uint8(AsPlayerP(pl).Field3680)&1 == 0 && int32(uint32(AsPlayerP(pl).Lessons)) >= limit {
			nox_xxx_setGameFlags_40A4D0(8)
			nox_xxx_netSendDMWinner_4D8B90(C.int(uintptr(p)), 0)
			break
		}
	}
}
