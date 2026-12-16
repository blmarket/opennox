package legacy

/*
#include "GAME4_2.h"
*/
import "C"
import "math"

func drain370(p int32) int {
	return int(C.nox_xxx_spellDrainMana_52E210(C.float(math.Float32frombits(uint32(p)))))
}
func transfer370(a, b int32, amount int) int {
	return int(C.sub_52E450(C.int(a), C.int(b), C.int(amount)))
}
func select370(a, b int32) { C.sub_52E660(C.int(a), C.int(b)) }
