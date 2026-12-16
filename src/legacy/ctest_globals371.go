package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487884;
extern uint32_t nox_xxx_energyBoltTarget_5d4594_2487880;
*/
import "C"
import "math"

func bolt371(p int32) int {
	return int(C.nox_xxx_spellEnergyBoltTick_52E850(C.float(math.Float32frombits(uint32(p)))))
}
func stop371(p int32) int { return int(C.nox_xxx_spellEnergyBoltStop_52E820(C.int(p))) }
func restore371() func() {
	a, b := C.dword_5d4594_2487884, C.nox_xxx_energyBoltTarget_5d4594_2487880
	return func() { C.dword_5d4594_2487884, C.nox_xxx_energyBoltTarget_5d4594_2487880 = a, b }
}
