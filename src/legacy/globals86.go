package legacy

import "C"
import "unsafe"

// Functions that take spells and guides (at random, of tables of them) from players, and send them,
// ported to Go. They keep their C names and signatures, for the C code that calls them.

// takeRandom clears a random one of the values of the player pi that ok
// accepts, and sends it (of the code typ) to the player.
func takeRandom(pi unsafe.Pointer, values []uint32, typ uint16, ok func(i int) bool) {
	cnt := 0
	for i := range values {
		if ok(i) {
			cnt++
		}
	}
	k := nox_common_randomInt_415FA0(0, cnt-1)
	j := 0
	for i := range values {
		if !ok(i) {
			continue
		}
		if j == k {
			values[i] = 0
			var buf [4]byte
			p := unsafe.Pointer(&buf[0])
			*(*uint16)(p) = typ
			(*[2]uint16)(p)[1] = uint16(i)
			nox_xxx_netSendPacket0_4E5420(C.int(AsPlayerP(pi).PlayerInd), p, 4, 0, 1)
			return
		}
		j++
	}
}

//export sub_54CE00
func sub_54CE00(a1 C.int) {
	// Takes a random spell (at 3696, of the table at 207108) from the player (of the class 1 or 2)
	// of the unit a1.
	pi := unsafe.Pointer(asPlayerUpdate(AsObjectP(intPtr(a1)).UpdateData).Player)
	if cls := uint8(AsPlayerP(pi).PlayerClass()); cls != 2 && cls != 1 {
		return
	}
	takeRandom(pi, AsPlayerP(pi).SpellLvl[:], 4592, func(i int) bool {
		return AsPlayerP(pi).SpellLvl[i] != 0 && sub_4F24E0(C.int(i)) != 0
	})
}

//export sub_54CEE0
func sub_54CEE0(a1 C.int) {
	// Takes a random guide (at 4244, of the table at 207796) from the player (of the class 2) of the
	// unit a1.
	pi := unsafe.Pointer(asPlayerUpdate(AsObjectP(intPtr(a1)).UpdateData).Player)
	if uint8(AsPlayerP(pi).PlayerClass()) != 2 {
		return
	}
	takeRandom(pi, AsPlayerP(pi).BeastScrollLvl[:], 5104, func(i int) bool {
		return AsPlayerP(pi).BeastScrollLvl[i] == 1 && sub_4F2530(C.int(i)) != 0
	})
}
