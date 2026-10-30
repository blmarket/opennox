package legacy

/*
#include "defs.h"
*/
import "C"

// Functions of the builtins of the scripts of the quests (of the journal, by the strings of the
// scripts), ported to Go. They keep their C names and signatures, for the C code that calls them.

//export nox_script_SetQuestInt_514BE0
func nox_script_SetQuestInt_514BE0() C.int {
	// Sets the quest of the journal of the string (of the top of the stack) to the value below it.
	name := nox_script_pop()
	v := nox_script_pop()
	nox_xxx_journalQuestSet_500540(nox_script_getString_512E40(name), C.int(v))
	return 0
}

//export nox_script_SetQuestFloat_514C10
func nox_script_SetQuestFloat_514C10() C.int {
	// Sets the quest of the journal of the string (of the top of the stack) to the value below it,
	// of the type 1.
	name := nox_script_pop()
	v := nox_script_pop()
	nox_xxx_journalQuestSetBool_5006B0(nox_script_getString_512E40(name), C.int(v))
	return 0
}

//export nox_script_GetQuestInt_514C40
func nox_script_GetQuestInt_514C40() C.int {
	// Pushes the value of the quest of the journal of the string (of the top of the stack).
	name := nox_script_pop()
	nox_script_push(int(sub_500750(nox_script_getString_512E40(name))))
	return 0
}

//export nox_script_ResetQuestStatus_514C90
func nox_script_ResetQuestStatus_514C90() C.int {
	// Deletes the quests of the journal of the pattern of the string (of the top of the stack).
	sub_5007E0(nox_script_getString_512E40(nox_script_pop()))
	return 0
}
