package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487712;
static void push367(int unit, uint32_t dist, uint32_t* out){out[0]=unit;out[1]=dist;}
static int drop367(int unit, uint32_t* item, float2* pos){item[4]&=~0x100;return 1;}
static uint32_t dropAddr367(void){return (uint32_t)drop367;}
static uint32_t pushAddr367(void){return (uint32_t)push367;}
*/
import "C"
import "unsafe"

func glyph367() unsafe.Pointer { return unsafe.Pointer(&C.dword_5d4594_2487712) }
func dropAddr367() uint32      { return uint32(C.dropAddr367()) }
func pushAddr367() uint32      { return uint32(C.pushAddr367()) }
func push367(obj int32, args unsafe.Pointer) {
	C.nox_xxx_unitPushAroundFn_52E0E0(C.int(obj), (**C.int)(args))
}
func cast367(name string, src int32, args unsafe.Pointer, level int) int {
	a, b, n := C.int(src), (*C.int)(args), C.int(level)
	switch name {
	case "heal":
		return int(C.nox_xxx_castSpellWinkORrestoreHealth_52BF20(0, a, a, a, b))
	case "mana":
		return int(C.sub_52BF50(0, a, a, a, b))
	case "pull":
		return int(C.nox_xxx_castPull_52BFA0(0, a, a, a, 0, n))
	case "push":
		return int(C.nox_xxx_castPush_52C000(0, a, a, a, 0, n))
	case "fumble":
		return int(C.nox_xxx_castFumble_52C060(0, a, a, a, b))
	case "confuse":
		return int(C.nox_xxx_castConfuse_52C1E0(0, a, a, a, b, C.char(n)))
	case "stun":
		return int(C.nox_xxx_castStun_52C2C0(0, a, a, a, b, C.char(n)))
	case "burn":
		return int(C.nox_xxx_castBurn_52C3E0(0, a, a, a, C.int(uintptr(args))))
	case "shock":
		return int(C.nox_xxx_useShock_52C5A0(0, a, a, a, b, n))
	case "poison":
		return int(C.nox_xxx_castPoison_52C720(0, a, a, a, b, n))
	case "cure":
		return int(C.nox_xxx_castCurePoison_52CDB0(0, a, a, a, b, n))
	case "hand":
		return int(C.nox_xxx_castTelekinesis_52D330(0, a, a, a, b, C.char(n)))
	}
	panic(name)
}
