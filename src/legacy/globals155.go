package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Functions of the reports of the healths and the manas of the players, ported to Go. They keep
// their C names and signatures, for the C code that calls them.

type playerReportFrames155 struct {
	_           [2176]byte
	HealthFrame uint32 // 544, 2176
	ManaFrame   uint32 // 545, 2180
}

var (
	_ = [1]struct{}{}[2176-unsafe.Offsetof(playerReportFrames155{}.HealthFrame)]
	_ = [1]struct{}{}[2180-unsafe.Offsetof(playerReportFrames155{}.ManaFrame)]
)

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
	ud := AsObjectP(p).UpdateData
	hp := unsafe.Pointer(AsObjectP(p).HealthData)
	pl := unsafe.Pointer(asPlayerUpdate(ud).Player)
	ind := C.int(AsPlayerP(pl).PlayerInd)
	frame, fps := gameFrame(), gameFPS()
	if asPlayerUpdate(ud).Field2_1 != *(*uint16)(hp) {
		if absInt(int(*(*uint16)(hp))-int(asPlayerUpdate(ud).Field2_1)) >= int((*server.HealthData)(hp).Max)/10 || frame-(*playerReportFrames155)(pl).HealthFrame > uint32(int32(fps)>>2) {
			nox_xxx_netSendPlrHealthToTeam_4D86E0(ind)
			asPlayerUpdate(ud).Field2_1 = *(*uint16)(unsafe.Pointer(AsObjectP(p).HealthData))
			(*playerReportFrames155)(unsafe.Pointer(asPlayerUpdate(ud).Player)).HealthFrame = gameFrame()
		}
	}
	// (The C code compares the last mana to the mana as a short: of the manas of 0x8000 and up,
	// never equal.)
	res := int16(asPlayerUpdate(ud).ManaCur)
	if int(asPlayerUpdate(ud).ManaPrev) == int(res) {
		return C.short(res)
	}
	if absInt(int(asPlayerUpdate(ud).ManaCur)-int(asPlayerUpdate(ud).ManaPrev)) >= int(asPlayerUpdate(ud).ManaMax)/10 || frame-(*playerReportFrames155)(unsafe.Pointer(asPlayerUpdate(ud).Player)).ManaFrame > fps>>2 {
		nox_xxx_netReportMana_4D8930(ind, a1)
		asPlayerUpdate(ud).ManaPrev = asPlayerUpdate(ud).ManaCur
		(*playerReportFrames155)(unsafe.Pointer(asPlayerUpdate(ud).Player)).ManaFrame = gameFrame()
		return C.short(uint16(gameFrame()))
	}
	return 0
}
