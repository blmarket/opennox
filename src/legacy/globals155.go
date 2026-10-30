package legacy

/*
#include "defs.h"
*/
import "C"

// Functions of the reports of the healths and the manas of the players, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

// absInt is the absolute value of v.
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

//export sub_528030
func sub_528030(a1 C.int) C.short {
	// Reports the health (of its last at 10 of the data, and its frame at 2176 of the player) and
	// the mana (at 4, of its last at 6, the max at 8, and the frame at 2180) of the player unit a1,
	// of changes of a tenth of the max, or after a quarter of second. Its result is the low half of
	// the frame of the report of the mana, or the mana, or none.
	p := intPtr(a1)
	ud := ldPtr(p, 748)
	hp := ldPtr(p, 556)
	pl := ldPtr(ud, 276)
	ind := C.int(ldU8(pl, 2064))
	frame, fps := gameFrame(), gameFPS()
	if ldU16(ud, 10) != ldU16(hp, 0) {
		if absInt(int(ldU16(hp, 0))-int(ldU16(ud, 10))) >= int(ldU16(hp, 4))/10 || frame-ldU32(pl, 2176) > uint32(int32(fps)>>2) {
			nox_xxx_netSendPlrHealthToTeam_4D86E0(ind)
			stU16(ud, 10, ldU16(ldPtr(p, 556), 0))
			stU32(ldPtr(ud, 276), 2176, gameFrame())
		}
	}
	// (The C code compares the last mana to the mana as a short: of the manas of 0x8000 and up,
	// never equal.)
	res := int16(ldU16(ud, 4))
	if int(ldU16(ud, 6)) == int(res) {
		return C.short(res)
	}
	if absInt(int(ldU16(ud, 4))-int(ldU16(ud, 6))) >= int(ldU16(ud, 8))/10 || frame-ldU32(ldPtr(ud, 276), 2180) > fps>>2 {
		nox_xxx_netReportMana_4D8930(ind, a1)
		stU16(ud, 6, ldU16(ud, 4))
		stU32(ldPtr(ud, 276), 2180, gameFrame())
		return C.short(uint16(gameFrame()))
	}
	return 0
}
