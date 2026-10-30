#ifndef NOX_SERVER_SCRIPT_BUILTIN_H
#define NOX_SERVER_SCRIPT_BUILTIN_H

#include "defs.h"

int sub_512E80(wchar2_t* a1);

bool nox_script_shouldReadMoreXxx(int fi);
bool nox_script_shouldReadEvenMoreXxx(int fi);

int nox_xxx_moverGoTo_5124C0(uint32_t* a1, uint32_t* a2);
int nox_script_IsTalking_5166A0();
int nox_script_PlayerIsTrading_5166E0();
int nox_script_MakeFriendly_516720();
int nox_script_MakeEnemy_516760();
void nox_xxx_scriptMonsterRoam_512930(nox_object_t* obj);
int nox_script_SetQuestInt_514BE0();
int nox_script_SetQuestFloat_514C10();
int nox_script_GetQuestInt_514C40();
int nox_script_ResetQuestStatus_514C90();
int nox_script_BecomePet_5167D0();
int nox_script_JournalEdit_5155A0();

#endif // NOX_SERVER_SCRIPT_BUILTIN_H
