package legacy

// Functions of the builtins of the scripts of the quests (of the journal, by the strings of the
// scripts), ported to Go. They keep their C names and signatures, for the C code that calls them.

func nox_script_SetQuestInt_514BE0() int32 {
	// Sets the quest of the journal of the string (of the top of the stack) to the value below it.
	name := nox_script_pop()
	v := nox_script_pop()
	nox_xxx_journalQuestSet_500540(nox_script_getString_512E40(name), int32(v))
	return 0
}

func nox_script_SetQuestFloat_514C10() int32 {
	// Sets the quest of the journal of the string (of the top of the stack) to the value below it,
	// of the type 1.
	name := nox_script_pop()
	v := nox_script_pop()
	nox_xxx_journalQuestSetBool_5006B0(nox_script_getString_512E40(name), int32(v))
	return 0
}

func nox_script_GetQuestInt_514C40() int32 {
	// Pushes the value of the quest of the journal of the string (of the top of the stack).
	name := nox_script_pop()
	nox_script_push(int(sub_500750(nox_script_getString_512E40(name))))
	return 0
}

func nox_script_ResetQuestStatus_514C90() int32 {
	// Deletes the quests of the journal of the pattern of the string (of the top of the stack).
	sub_5007E0(nox_script_getString_512E40(nox_script_pop()))
	return 0
}
