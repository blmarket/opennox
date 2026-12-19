package legacy

import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server/noxscript"
)

// Builtins of scripts (of the player of the index 31, and of owners of objects), ported to Go.
// They keep their C names and signatures, for the C code that calls them.

// wrapScriptGo is the builtin of the function (as wrapScriptC, of a C one).
func wrapScriptGo(fnc func() C.int) noxscript.Builtin {
	return func(_ noxscript.VM) int {
		return int(fnc())
	}
}

// pushPlayerFlag pushes whether the unit of the player of the index 31 is talking or trading.
func pushPlayerFlag(talking bool) C.int {
	pi := unsafe.Pointer(nox_common_playerInfoFromNum_417090(31))
	v := 0
	if pi != nil {
		ud := asPlayerUpdate(AsPlayerP(pi).PlayerUnit.UpdateData)
		if talking && ud.DialogWith != nil || !talking && ud.Trade70 != nil {
			v = 1
		}
	}
	nox_script_push(v)
	return 0
}

//export nox_script_IsTalking_5166A0
func nox_script_IsTalking_5166A0() C.int {
	return pushPlayerFlag(true)
}

//export nox_script_PlayerIsTrading_5166E0
func nox_script_PlayerIsTrading_5166E0() C.int {
	return pushPlayerFlag(false)
}

//export nox_script_MakeFriendly_516720
func nox_script_MakeFriendly_516720() C.int {
	// Makes the object friendly (of the bit 0x100 at 12), of the owner of the unit of the player
	// of the index 31.
	pi := unsafe.Pointer(nox_common_playerInfoFromNum_417090(31))
	obj := nox_server_scriptValToObjectPtr_511B60(nox_script_pop())
	if obj == nil {
		return 0
	}
	p := unsafe.Pointer(obj)
	(*[4]uint32)(p)[3] = (*[4]uint32)(p)[3] | 0x100
	if u := unsafe.Pointer(AsPlayerP(pi).PlayerUnit); u != nil {
		nox_xxx_unitSetOwner_4EC290((*nox_object_t)(u), obj)
	}
	return 0
}

//export nox_script_MakeEnemy_516760
func nox_script_MakeEnemy_516760() C.int {
	// Makes the object an enemy (of no bit 0x100 at 12), of no owner.
	obj := nox_server_scriptValToObjectPtr_511B60(nox_script_pop())
	if obj == nil {
		return 0
	}
	p := unsafe.Pointer(obj)
	(*[4]uint32)(p)[3] = (*[4]uint32)(p)[3] &^ 0x100
	nox_xxx_unitClearOwner_4EC300(obj)
	return 0
}
