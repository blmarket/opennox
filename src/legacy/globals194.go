package legacy

/*
#include <stdint.h>
#include <string.h>
int sub_515C80(int a1, uint8_t* a2);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// Functions of the goes of the movers, the sends of the objects of the teams (of their net codes),
// the escorts of the monsters, the flags of the roams of the groups of the scripts, and the checks
// of the frames of the client, ported to Go. They keep their C names and signatures, for the C
// code that calls them (and the builtins of the scripts).

//export nox_xxx_moverGoTo_5124C0
func nox_xxx_moverGoTo_5124C0(a1, a2 *C.uint32_t) C.int {
	// Sets the mover a1 on, of no velocity (at 80 and 84), going (of the flag at 0 of its data at
	// 748 cleared) to the target *a2 (at 8 of its data, read after the stores before it), and adds
	// it to the updatables. Its result is a1.
	p := unsafe.Pointer(a1)
	ud := (*server.MoverUpdateData)(AsObjectP(p).UpdateData)
	nox_xxx_objectSetOn_4E75B0((*nox_object_t)(p))
	AsObjectP(p).VelVec.X = 0
	AsObjectP(p).VelVec.Y = 0
	ud.Field_0 = 0
	ud.Field_2 = int32(*a2)
	nox_xxx_unitAddToUpdatable_4DA8D0((*nox_object_t)(p))
	return C.int(uintptr(p))
}

//export nox_script_SetRoamFlagGroup_515CB0
func nox_script_SetRoamFlagGroup_515CB0() C.int {
	// Sets the flag of the roams (the low byte of the top of the stack of the script) of the
	// monsters of the objects of the group (of the index below it), and of its groups. (The flag is
	// of C memory: the C code of the groups passes its address as an int.)
	v0 := C.char(nox_script_pop())
	v1 := nox_script_pop()
	v4, free := alloc.New(C.char(0))
	defer free()
	*v4 = v0
	g := nox_server_scriptGetGroup_57C0A0(v1)
	nox_server_scriptExecuteFnForEachGroupObj_502670((*C.uchar)(g), 0, nox_group_fn_t(unsafe.Pointer(C.sub_515C80)),
		C.int(uintptr(unsafe.Pointer(v4))))
	return 0
}

//export sub_4198A0
func sub_4198A0(a1, a2, a3 C.int) {
	// Sends to the player a2 the object of the net code a3 (its low 16 bits, and its type at 4) of
	// the team of the id at 4 of a1 (of none for no a1, or no object).
	if a1 == 0 {
		return
	}
	v3 := unsafe.Pointer(nox_server_getObjectFromNetCode_4ECCB0(a3))
	if v3 == nil {
		return
	}
	netSend(a2, pkt([]byte{0xC4, 1}, uint32((*server.ObjectTeam)(intPtr(a1)).ID), uint16(a3), AsObjectP(v3).TypeInd), 1, true)
}

//export nox_xxx_monsterGetObjEscortName_546600
func nox_xxx_monsterGetObjEscortName_546600(a1 C.int) C.int {
	// The object of the name of the escort (at 1364 of the data at 748) of the monster a1: a random
	// player unit of "**PLAYER**" (or none), the owner (at 508) of "**OWNER**", else the object of
	// the script name. The name is cleared.
	v1 := &(*struct {
		_    [1364]byte
		Name [1]C.char
	})(AsObjectP(intPtr(a1)).UpdateData).Name[0]
	var result *nox_object_t
	switch {
	case C.strcmp(v1, internCStr("**PLAYER**")) == 0:
		v2 := 0
		for i := nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = nox_xxx_getNextPlayerUnit_4DA7F0(i) {
			v2++
		}
		v4 := nox_common_randomInt_415FA0(0, v2-1)
		// (The C code returns at once of no next unit before the index, of the same result.)
		for result = nox_xxx_getFirstPlayerUnit_4DA7C0(); result != nil && v4 != 0; v4-- {
			result = nox_xxx_getNextPlayerUnit_4DA7F0(result)
		}
	case C.strcmp(v1, internCStr("**OWNER**")) == 0:
		result = (*nox_object_t)(unsafe.Pointer(AsObjectP(intPtr(a1)).ObjOwner))
	default:
		result = nox_xxx_getObjectByScrName_4DA4F0(v1)
	}
	*v1 = 0
	return C.int(uintptr(unsafe.Pointer(result)))
}

//export sub_436550
func sub_436550() C.int {
	// Of the windows, the menus or the console shown, or of the frame 2, it stores the frame at
	// 811920, of the result 1; else its result is whether the frame is the next of the one at
	// 811920.
	var v0 uint32
	if sub_459DA0() != 0 || nox_gui_xxx_check_446360() != 0 || sub_49CB40() != 0 || sub_49C810() != 0 ||
		sub_446950() != 0 || sub_4706A0() != 0 || nox_gui_console_flagXxx_451410() != 0 {
		v0 = gameFrame()
	} else {
		v0 = gameFrame()
		if gameFrame() != 2 {
			return C.int(bool2int(gameFrame()-memmap.Uint32(0x5D4594, 811920) == 1))
		}
	}
	*memmap.PtrUint32(0x5D4594, 811920) = v0
	return 1
}
