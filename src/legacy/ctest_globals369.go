package legacy

/*
#include "GAME4_2.h"
extern uint32_t dword_5d4594_2487804;
int nox_xxx_spellCastCleansingFlame_52D5C0(int,nox_object_t*,nox_object_t*,nox_object_t*,void*,int);
static int quake369(int target,int owner,int src,int damage,int kind){
 int* out=*(int**)(target+748);
 out[0]++;out[1]=owner;out[2]=src;out[3]=damage;out[4]=kind;return 77;
}
static uint32_t quakeAddr369(void){return (uint32_t)quake369;}
*/
import "C"
import "unsafe"

func meteor369() unsafe.Pointer { return unsafe.Pointer(&C.dword_5d4594_2487804) }
func quakeAddr369() uint32      { return uint32(C.quakeAddr369()) }
func damage369(target, src int32) int {
	return int(C.nox_xxx_equakeDamage_52DEC0(C.int(target), C.int(src)))
}
func cast369(name string, owner, caster, source int32, args unsafe.Pointer, level int) int {
	o, c, s, a, l := C.int(owner), C.int(caster), C.int(source), C.int(uintptr(args)), C.int(level)
	switch name {
	case "fist":
		return int(C.nox_xxx_castFist_52D3C0(0, o, c, s, a, l))
	case "meteor":
		return int(C.nox_xxx_castMeteor_52D9D0(0, o, c, s, a, l))
	case "shower":
		return int(C.nox_xxx_castMeteorShower_52D8A0(0, o, c, s, a, l))
	case "cloud":
		return int(C.nox_xxx_castToxicCloud_52DB60(0, o, c, s, a))
	case "arachna":
		return int(C.nox_xxx_spellArachna_52DC80(0, o, c, s, a))
	case "heal":
		return int(C.sub_52DD50(0, o, c, s, args))
	case "quake":
		return int(C.nox_xxx_castEquake_52DE40(0, o, c, s, a, l))
	case "flame", "blue":
		id := C.int(10)
		if name == "blue" {
			id = 11
		}
		return int(C.nox_xxx_spellCastCleansingFlame_52D5C0(id, (*nox_object_t)(intPtr(o)), (*nox_object_t)(intPtr(c)), (*nox_object_t)(intPtr(s)), args, l))
	}
	panic(name)
}
