#include <math.h>
#include <stdio.h>
#include <time.h>

#include "client/audio/ail/compat_mss.h"

#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__drawable__drawable.h"
#include "common__system__settings.h"
#include "common__system__team.h"

#include "client__gui__gadgets__listbox.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__gui_ctf.h"
#include "client__gui__guibook.h"
#include "client__gui__guibrief.h"
#include "client__gui__guicon.h"
#include "client__gui__guisave.h"
#include "client__gui__guispell.h"
#include "client__gui__servopts__access.h"
#include "client__gui__servopts__general.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__servopts__playrlst.h"
#include "client__gui__window.h"
#include "client__shell__mainmenu.h"
#include "common__gamemech__pausefx.h"
#include "common__net_list.h"
#include "common__strman.h"
#include "common__crypt.h"
#include "operators.h"

#include "client__audio__audevent.h"
#include "client__video__draw_common.h"

#include "client__system__ctrlevnt.h"
#include "common__magic__speltree.h"
#include "input_common.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1046852;
extern uint32_t dword_5d4594_1045576;
extern uint32_t dword_5d4594_1047532;
extern uint32_t dword_5d4594_1045596;
extern uint32_t dword_5d4594_1049692;
extern uint32_t dword_5d4594_1046652;
extern uint32_t dword_5d4594_1047536;
extern uint32_t dword_5d4594_1045420;
extern uint32_t dword_5d4594_1045556;
extern uint32_t dword_5d4594_831240;
extern uint32_t dword_5d4594_1045580;
extern uint32_t dword_5d4594_1045548;
extern uint32_t dword_5d4594_1045640;
extern uint32_t dword_5d4594_831260;
extern uint32_t dword_587000_129656;
extern uint32_t dword_5d4594_832480;
extern uint32_t dword_5d4594_1046360;
extern uint32_t dword_5d4594_1045540;
extern uint32_t dword_587000_126996;
extern uint32_t dword_5d4594_1045428;
extern uint32_t dword_5d4594_1045544;
extern uint32_t dword_5d4594_1045520;
extern uint32_t dword_5d4594_831244;
extern uint32_t dword_5d4594_831076;
extern uint32_t dword_5d4594_1045552;
extern uint32_t dword_5d4594_1049524;
extern uint32_t dword_5d4594_1047524;
extern uint32_t dword_5d4594_1046356;
extern uint32_t dword_5d4594_1046864;
extern uint32_t dword_5d4594_831256;
extern uint32_t dword_5d4594_1049536;
extern uint32_t dword_5d4594_1046944;
extern uint32_t dword_5d4594_1045424;
extern uint32_t dword_5d4594_1045584;
extern uint32_t dword_5d4594_1049696;
extern uint32_t dword_5d4594_1046540;
extern uint32_t dword_5d4594_1045588;
extern uint32_t dword_5d4594_831276;
extern uint32_t dword_5d4594_1046648;
extern uint32_t dword_5d4594_1046640;
extern uint32_t dword_5d4594_1045692;
extern uint32_t dword_5d4594_831084;
extern uint32_t dword_5d4594_1046956;
extern uint32_t dword_5d4594_1047936;
extern float2 obj_5d4594_1046620;
extern uint32_t dword_5d4594_1046536;
extern uint32_t dword_5d4594_1045436;
extern uint32_t dword_5d4594_831220;
extern uint32_t dword_5d4594_1045460;
extern uint32_t dword_587000_122848;
extern uint32_t dword_5d4594_1046932;
extern uint32_t dword_5d4594_1046528;
extern uint32_t dword_5d4594_1046948;
extern uint32_t dword_5d4594_830864;
extern uint32_t dword_5d4594_1047528;
extern uint32_t dword_5d4594_1046636;
extern uint32_t dword_5d4594_832520;
extern uint32_t dword_5d4594_832500;
extern uint32_t dword_5d4594_832528;
extern uint32_t dword_5d4594_1045688;
extern uint32_t dword_5d4594_832524;
extern uint32_t dword_5d4594_832512;
extern uint32_t dword_5d4594_832496;
extern uint32_t nox_xxx_aNox_cfg_0_587000_132136;
extern uint32_t dword_5d4594_832516;
extern uint32_t dword_5d4594_1046520;
extern uint32_t dword_5d4594_1049532;
extern uint32_t dword_5d4594_832508;
extern uint32_t dword_5d4594_832504;
extern uint32_t dword_5d4594_831224;
extern uint32_t dword_5d4594_1046928;
extern uint32_t dword_5d4594_1045508;
extern uint32_t dword_5d4594_1046504;
extern uint32_t dword_5d4594_832492;
extern uint32_t dword_5d4594_1047512;
extern uint32_t dword_5d4594_832532;
extern uint32_t dword_5d4594_1046656;
extern uint32_t dword_5d4594_1049484;
extern uint32_t dword_5d4594_1046516;
extern uint32_t dword_5d4594_832536;
extern uint32_t dword_5d4594_1046952;
extern void* dword_587000_81128;
extern void* dword_587000_122852;
extern uint32_t dword_5d4594_1046532;
extern uint32_t dword_5d4594_1049496;
extern uint32_t dword_5d4594_1047932;
extern uint32_t dword_5d4594_1049512;
extern uint32_t nox_wnd_briefing_831232;
extern uint32_t dword_5d4594_1045432;
extern uint32_t dword_5d4594_1046924;
extern void* dword_587000_127004;
extern uint32_t dword_5d4594_1045468;
extern uint32_t dword_5d4594_1045532;
extern uint32_t dword_5d4594_1045536;
extern uint32_t dword_5d4594_1046508;
extern uint32_t dword_5d4594_1045480;
extern uint32_t dword_5d4594_1047520;
extern uint32_t nox_xxx_aNox_cfg_0_587000_132132;
extern uint32_t dword_5d4594_1045484;
extern uint32_t dword_5d4594_1045464;
extern uint32_t dword_5d4594_1049520;
extern uint32_t dword_5d4594_1045528;
extern uint32_t dword_5d4594_1046936;
extern uint32_t dword_5d4594_1047540;
extern uint32_t dword_5d4594_831236;
extern uint32_t dword_5d4594_1046496;
extern uint32_t dword_5d4594_1046872;
extern uint32_t nox_gameDisableMapDraw_5d4594_2650672;
extern uint32_t dword_5d4594_1045636;
extern uint32_t dword_5d4594_1049508;
extern uint32_t dword_5d4594_1047516;
extern uint32_t dword_5d4594_1049500;
extern uint32_t dword_5d4594_1045604;
extern uint32_t dword_5d4594_1046868;
extern uint32_t dword_5d4594_1049504;
extern uint32_t dword_5d4594_832484;
extern uint32_t dword_5d4594_1045684;
extern uint32_t dword_5d4594_1045516;
extern void* nox_xxx_aClosewoodengat_587000_133480;
extern uint32_t dword_5d4594_1046492;
extern int nox_win_width;
extern int nox_win_height;

extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_black_2650656;

nox_window* nox_win_unk1 = 0;
nox_window* dword_5d4594_1046512 = 0;

uint32_t dword_587000_122856 = 0x1;
uint32_t dword_5d4594_831092 = 0;
uint32_t nox_player_netCode_85319C = 0;

//----- (0045CFE0) --------------------------------------------------------
void nox_xxx_netSpellRewardCli_45CFE0(int a1, int a2, int a3, int a4) {
	int v4;             // ebx
	int v5;             // ebp
	int v6;             // esi
	int* v7;            // edi
	int v8;             // eax
	int v9;             // esi
	unsigned char* v10; // eax
	int v11;            // [esp+14h] [ebp+4h]

	v4 = dword_8531A0_2576;
	if (!dword_8531A0_2576) {
		return;
	}
	v5 = a1;
	if (nox_xxx_playerCheckSpellClass_57AEA0(*(unsigned char*)(dword_8531A0_2576 + 2251), a1) == 9) {
		return;
	}
	*(uint32_t*)(v4 + 4 * a1 + 3696) = a2;
	if (nox_xxx_spellHasFlags_424A50(a1, 0x1000)) {
		v11 = 0x2000;
		goto LABEL_9;
	} else if (nox_xxx_spellHasFlags_424A50(a1, 0x4000)) {
		v11 = 0x8000;
		goto LABEL_9;
	} else if (nox_xxx_spellHasFlags_424A50(a1, 0x10000)) {
		v11 = 0x20000;
		goto LABEL_9;
	} else {
		goto LABEL_A;
	}
LABEL_9:
	v6 = 1;
	v7 = (int*)(v4 + 3700);
	do {
		if (nox_xxx_spellHasFlags_424A50(v6, v11) && nox_xxx_spellIsValid_424B50(v6)) {
			*v7 = a2;
		}
		++v6;
		++v7;
	} while (v6 < 137);
LABEL_A:
	dword_5d4594_1046868 = 0;
	dword_5d4594_1046872 = 0;
	nox_xxx_guiSpellSortList_45ADF0(*(unsigned char*)(v4 + 2251));
	if (v5 == 34) {
		v8 = 1;
		if (*(uint32_t*)(v4 + 3832) != 1 || !a3) {
			v8 = 0;
		}
		nox_xxx_quickbarAddTrap_460EC0(v8);
	} else if (a3) {
		v9 = 0;
		v10 = getMemAt(0x5D4594, 1046960);
		do {
			if (*(uint32_t*)v10 == v5) {
				break;
			}
			v10 += 4;
			++v9;
		} while ((int)v10 < (int)getMemAt(0x5D4594, 1047508));
		if (v9 != 137) {
			nox_xxx_bookHideMB_45ACA0(0);
			nox_xxx_bookMoveToPage_45B930(v9);
			nox_xxx_book_45B010(0);
			nox_xxx_bookRewardCli_499CF0((int*)2, v5, a4);
		}
	}
}

//----- (0045D140) --------------------------------------------------------
void nox_xxx_netGuideRewardCli_45D140(int a1, int a2) {
	int v2;            // edx
	unsigned char* v3; // esi
	uint32_t* v4;      // ecx
	int v5;            // eax
	int* v6;           // ecx
	int v7;            // eax
	int v8;            // esi
	unsigned char* v9; // eax

	v2 = dword_8531A0_2576;
	if (dword_8531A0_2576) {
		v3 = getMemAt(0x587000, 132124);
		*(uint32_t*)(dword_8531A0_2576 + 4 * a1 + 4244) = 1;
		if (*getMemU32Ptr(0x587000, 132124)) {
			do {
				v4 = *(uint32_t**)v3;
				if (a1 == **(uint32_t**)v3) {
					v5 = v4[1];
					v6 = v4 + 1;
					if (v5) {
						do {
							++v6;
							*(uint32_t*)(v2 + 4 * v5 + 4244) = 1;
							v5 = *v6;
						} while (*v6);
					}
				}
				v7 = *((uint32_t*)v3 + 1);
				v3 += 4;
			} while (v7);
		}
		dword_5d4594_1046868 = 1;
		dword_5d4594_1046872 = 1;
		nox_xxx_guiSpellSortList_45ADF0(*(unsigned char*)(v2 + 2251));
		if (a2) {
			v8 = 0;
			v9 = getMemAt(0x5D4594, 1046960);
			do {
				if (*(uint32_t*)v9 == a1) {
					break;
				}
				v9 += 4;
				++v8;
			} while ((int)v9 < (int)getMemAt(0x5D4594, 1047124));
			if (v8 != 41) {
				nox_xxx_bookHideMB_45ACA0(0);
				nox_xxx_bookMoveToPage_45B930(v8);
				nox_xxx_book_45B010(0);
				nox_xxx_bookRewardCli_499CF0((int*)4, a1, 0);
			}
		}
	}
}

//----- (0045D200) --------------------------------------------------------
int* nox_xxx_bookSetForward_45D200(int* a1, int a2, int2* a3) {
	int* result; // eax
	int v4;      // ecx
	int v5;      // ecx

	nox_xxx_bookShowMB_45AD70(1);
	nox_window_setPos_46A9B0(nox_win_unk1, a3->field_0, a3->field_4);
	result = a1;
	if (a1 == (int*)2 || a1 == (int*)4) {
		v5 = 0;
		result = getMemIntPtr(0x5D4594, 1046960);
		do {
			if (*result == a2) {
				break;
			}
			++result;
			++v5;
		} while ((int)result < (int)getMemAt(0x5D4594, 1047508));
		if (v5 != 137) {
			result = (int*)nox_xxx_bookMoveToPage_45B930(v5);
		}
	} else if (a1 == (int*)3) {
		v4 = 0;
		result = getMemIntPtr(0x5D4594, 1046960);
		do {
			if (*result == a2) {
				break;
			}
			++result;
			++v4;
		} while ((int)result < (int)getMemAt(0x5D4594, 1046984));
		if (v4 != 6) {
			result = (int*)nox_xxx_bookMoveToPage_45B930(v4);
		}
	}
	return result;
}

//----- (0045D290) --------------------------------------------------------
void nox_xxx_abilityReward_45D290(int a1, char* a2, int a3) {
	char* result; // eax
	int v4;       // esi

	result = nox_common_playerInfoGetByID_417040(nox_player_netCode_85319C);
	if (result) {
		dword_5d4594_1046868 = 0;
		dword_5d4594_1046872 = 0;
		nox_xxx_guiSpellSortList_45ADF0((unsigned char)result[2251]);
		result = a2;
		if (a2) {
			v4 = 0;
			result = (char*)getMemAt(0x5D4594, 1046960);
			do {
				if (*(uint32_t*)result == a1) {
					break;
				}
				result += 4;
				++v4;
			} while ((int)result < (int)getMemAt(0x5D4594, 1046984));
			if (v4 != 6) {
				nox_xxx_bookHideMB_45ACA0(0);
				nox_xxx_bookMoveToPage_45B930(v4);
				nox_xxx_book_45B010(0);
				result = (char*)a3;
				if (a3) {
					nox_xxx_bookRewardCli_499CF0((int*)3, a1, a3);
				}
			}
		}
	}
}

//----- (0045D320) --------------------------------------------------------
int sub_45D320(int a1) {
	int v1;       // ebx
	int result;   // eax
	int v3;       // ebp
	int v4;       // esi
	uint32_t* v5; // edi

	v1 = dword_8531A0_2576;
	result = nox_xxx_bookHideMB_45ACA0(1);
	if (v1) {
		*(uint32_t*)(v1 + 4 * a1 + 3696) = 0;
		sub_461360(a1);
		if (nox_xxx_spellHasFlags_424A50(a1, 0x1000)) {
			v3 = 0x2000;
		} else if (nox_xxx_spellHasFlags_424A50(a1, 0x4000)) {
			v3 = 0x8000;
		} else {
			if (!nox_xxx_spellHasFlags_424A50(a1, 0x10000)) {
				return nox_xxx_guiSpellSortList_45ADF0(*(unsigned char*)(v1 + 2251));
			}
			v3 = 0x20000;
		}
		v4 = 1;
		v5 = (uint32_t*)(v1 + 3700);
		do {
			if (nox_xxx_spellHasFlags_424A50(v4, v3)) {
				if (nox_xxx_spellIsValid_424B50(v4)) {
					*v5 = 0;
					sub_461360(v4);
				}
			}
			++v4;
			++v5;
		} while (v4 < 137);
		return nox_xxx_guiSpellSortList_45ADF0(*(unsigned char*)(v1 + 2251));
	}
	return result;
}

//----- (0045D400) --------------------------------------------------------
int sub_45D400(int a1) {
	int v1;            // edi
	int result;        // eax
	unsigned char* v3; // ebp
	uint32_t* v4;      // esi
	int v5;            // eax
	uint32_t* i;       // esi
	int v7;            // eax

	v1 = dword_8531A0_2576;
	result = nox_xxx_bookHideMB_45ACA0(1);
	if (v1) {
		*(uint32_t*)(v1 + 4 * a1 + 4244) = 0;
		sub_461360(a1 + 74);
		v3 = getMemAt(0x587000, 132124);
		if (*getMemU32Ptr(0x587000, 132124)) {
			do {
				v4 = *(uint32_t**)v3;
				if (a1 == **(uint32_t**)v3) {
					v5 = v4[1];
					for (i = v4 + 1; v5; ++i) {
						*(uint32_t*)(v1 + 4 * v5 + 4244) = 0;
						sub_461360(*i + 74);
						v5 = i[1];
					}
				}
				v7 = *((uint32_t*)v3 + 1);
				v3 += 4;
			} while (v7);
		}
		result = nox_xxx_guiSpellSortList_45ADF0(*(unsigned char*)(v1 + 2251));
	}
	return result;
}

//----- (0045D4A0) --------------------------------------------------------
char* nox_xxx_clientQuestDisableAbility_45D4A0(int a1) {
	char* result; // eax

	nox_xxx_bookHideMB_45ACA0(1);
	nox_xxx_netAbilityRewardCli_4611E0(a1, 0, 0);
	if (dword_5d4594_1047516) {
		*(uint32_t*)(dword_5d4594_1047516 + 4 * a1 + 3696) = 0;
	}
	sub_461360(a1);
	result = nox_common_playerInfoGetByID_417040(nox_player_netCode_85319C);
	if (result) {
		result = (char*)nox_xxx_guiSpellSortList_45ADF0((unsigned char)result[2251]);
	}
	return result;
}

//----- (0045D570) --------------------------------------------------------
void nox_xxx_bookFillAll_45D570(int a1, int a2) {
	int result; // eax
	double v3;  // st7
	int2 a4;    // [esp+Ch] [ebp-10h]
	int2 a3;    // [esp+14h] [ebp-8h]

	result = dword_5d4594_1047520;
	if (dword_5d4594_1047520 != 1) {
		nox_xxx_quickBarClose_4606B0();
		*getMemU32Ptr(0x5D4594, 1046612) = nox_xxx_buttonsGetSelectedRow_45E180();
		if (a1 != 2 || (result = nox_xxx_spellHasFlags_424A50(a2, 0x15000)) == 0) {
			result = nox_xxx_buttonHaveSpellInBarMB_4612D0(a2);
			if (result != 1) {
				if (a1 == 2 || a1 == 4) {
					result = nox_xxx_buttonFindFirstEmptySlot_461250();
				} else {
					if (a1 != 3) {
						return;
					}
					result = sub_4612A0();
				}
				dword_5d4594_1046852 = result;
				if (result != -1) {
					dword_5d4594_1047520 = 1;
					if (a1 == 2 || a1 == 3) {
						dword_5d4594_1046868 = 0;
						dword_5d4594_1046872 = 0;
					} else {
						dword_5d4594_1046868 = 1;
						dword_5d4594_1046872 = 1;
					}
					sub_45D550(getMemAt(0x5D4594, 1046844));
					*(float*)&dword_5d4594_1046636 = (double)*getMemIntPtr(0x5D4594, 1046844);
					*(float*)&dword_5d4594_1046640 = (double)*getMemIntPtr(0x5D4594, 1046848);
					nox_window_setPos_46A9B0(*(uint32_t**)&dword_5d4594_1046956, *getMemIntPtr(0x5D4594, 1046844),
											 *getMemIntPtr(0x5D4594, 1046848));
					nox_xxx_buttonSetImgMB_461320(*(int*)&dword_5d4594_1046852, getMemAt(0x5D4594, 1046668));
					a3.field_0 = 400;
					a4.field_4 = 400;
					dword_5d4594_1047524 = a2;
					dword_5d4594_1046652 = a1 == 3;
					*getMemU32Ptr(0x5D4594, 1046676) = a1;
					nox_client_setRenderGUI(1);
					a3.field_4 = -500;
					a4.field_0 = 350;
					*getMemU32Ptr(0x5D4594, 1046680) = 0;
					sub_4BEDE0((int2*)getMemAt(0x5D4594, 1046844), (int2*)getMemAt(0x5D4594, 1046668), &a3, &a4, 19,
							   0.0, sub_45D7D0, 0);
					*getMemU32Ptr(0x5D4594, 1046628) = 0;
					obj_5d4594_1046620.field_0 =
						*getMemFloatPtr(0x5D4594, 1046692) - *getMemFloatPtr(0x5D4594, 1046684);
					obj_5d4594_1046620.field_4 =
						*getMemFloatPtr(0x5D4594, 1046696) - *getMemFloatPtr(0x5D4594, 1046688);
					nox_xxx_utilNormalizeVector_509F20(&obj_5d4594_1046620);
					if (nox_win_width < 1000) {
						if (nox_win_width < 750) {
							v3 = 6.0;
						} else {
							v3 = 8.0;
						}
					} else {
						v3 = 10.0;
					}
					obj_5d4594_1046620.field_0 = obj_5d4594_1046620.field_0 * v3;
					obj_5d4594_1046620.field_4 = obj_5d4594_1046620.field_4 * v3;
					nox_window_set_hidden(*(int*)&dword_5d4594_1046956, 0);
					nox_xxx_wndShowModalMB_46A8C0(*(int*)&dword_5d4594_1046956);
					if (nox_common_gameFlags_check_40A5C0(2048)) {
						sub_57AF30(0, a1);
					}
					dword_5d4594_1046648 = nox_xxx_bookGet_430B40_get_mouse_prev_seq();
					if (!nox_common_gameFlags_check_40A5C0(2048) || nox_gui_xxx_check_446360() == 1 ||
						(result = nox_xxx_gameGet_4DB1B0(), result == 1)) {
						sub_45D870();
					}
				}
			}
		}
	}
}

//----- (0045D7D0) --------------------------------------------------------
int sub_45D7D0(int* a1, int* a2) {
	int result; // eax
	double v3;  // st7

	result = *getMemU32Ptr(0x5D4594, 1046680);
	if (*getMemIntPtr(0x5D4594, 1046680) < 20) {
		result = *getMemU32Ptr(0x5D4594, 1046680) + 1;
		*getMemFloatPtr(0x5D4594, 1046676 + 8 * result) = (double)*a1;
		*getMemFloatPtr(0x5D4594, 1046680 + 8 * result) = (double)a1[1];
		*getMemFloatPtr(0x5D4594, 1046684 + 8 * result) = (double)*a2;
		v3 = (double)a2[1];
		*getMemU32Ptr(0x5D4594, 1046680) = result;
		*getMemFloatPtr(0x5D4594, 1046688 + 8 * result) = v3;
	}
	return result;
}

//----- (0045D810) --------------------------------------------------------
void sub_45D810() {
	if (dword_5d4594_1047520) {
		dword_5d4594_1047520 = 0;
		nox_window_set_hidden(*(int*)&dword_5d4594_1046956, 1);
		dword_5d4594_1046648 = 0;
		nox_xxx_clientUpdateButtonRow_45E110(*getMemIntPtr(0x5D4594, 1046612));
		if (nox_common_gameFlags_check_40A5C0(2048)) {
			sub_57B0A0();
			sub_413A00(0);
		}
	}
}

//----- (0045DBE0) --------------------------------------------------------
void* nox_xxx_book_45DBE0(void* a1, int a2, int a3) {
	void* result; // eax

	nox_xxx_spellKeyPackSetSpell_45DC40(*(int*)&nox_xxx_aClosewoodengat_587000_133480, a2, a3);
	result = a1;
	if (a1 == (void*)2) {
		if (a2 && (result = (void*)nox_xxx_spellHasFlags_424A50(a2, 0x600)) != 0) {
			*(uint8_t*)(*(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 204) + 8 * a3 + 4) = 1;
		} else {
			result = *(void**)&nox_xxx_aClosewoodengat_587000_133480;
			*(uint8_t*)(*(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 204) + 8 * a3 + 4) = 0;
		}
	}
	return result;
}

//----- (0045DC40) --------------------------------------------------------
void nox_xxx_spellKeyPackSetSpell_45DC40(int a1, int a2, int a3) {
	wchar2_t* v3; // eax

	*(uint32_t*)(*(uint32_t*)(a1 + 204) + 8 * a3) = a2;
	if (*(uint32_t*)(a1 + 4 * a3 + 212)) {
		v3 = (wchar2_t*)nox_xxx_spellTitle_424930(a2);
		nox_xxx_wndWddSetTooltip_46B000((wchar2_t*)(*(uint32_t*)(a1 + 4 * a3 + 212) + 36), v3);
	}
	if (dword_8531A0_2576) {
		nox_xxx_clientPlaySoundSpecial_452D80(794, 100);
	}
}

//----- (0045DCA0) --------------------------------------------------------
int nox_xxx_bookSpellDrop_45DCA0(int a1, char a2, int a3, int a4, int* a5) {
	unsigned short v5;  // si
	int v6;             // edi
	int* v7;            // esi
	int v8;             // eax
	int v9;             // ebx
	int v10;            // ecx
	int v11;            // edi
	unsigned short v13; // [esp+10h] [ebp-8h]
	unsigned short v14; // [esp+14h] [ebp-4h]

	v5 = 0;
	v14 = 137;
	v13 = 0;
	if ((wndIsShown_nox_xxx_wndIsShown_46ACC0(*getMemIntPtr(0x5D4594, 1048148)) ||
		 !nox_xxx_spellPutInBox_45DEB0(getMemIntPtr(0x5D4594, 1047940), a1, a3, a4)) &&
		a5 != getMemIntPtr(0x5D4594, 1047940)) {
		v6 = *getMemU32Ptr(0x5D4594, 1049476) != 0 ? 0 : 4;
		v7 = getMemIntPtr(0x5D4594, 1048196 + 256 * v6);
		while (1) {
			v8 = nox_xxx_spellBoxPointToWnd_45DE60((int)v7, a3, a4);
			v9 = v8;
			if (v8 >= 0) {
				v10 = v7[51];
				v14 = *(uint16_t*)(v10 + 8 * v8);
				v13 = *(unsigned char*)(v10 + 8 * v8 + 4);
			}
			if (nox_xxx_spellPutInBox_45DEB0(v7, a1, a3, a4)) {
				break;
			}
			v7 += 64;
			++v6;
			if ((int)v7 >= (int)getMemAt(0x5D4594, 1049476)) {
				goto LABEL_16;
			}
		}
		if (nox_xxx_bookGetSpellDnDType_477670() == 1) {
			v11 = v6 << 8;
			*(uint8_t*)(*getMemU32Ptr(0x5D4594, 1048400 + v11) + 8 * v9 + 4) = nox_xxx_spellHasFlags_424A50(a1, 0x600);
		} else {
			v11 = v6 << 8;
			*(uint8_t*)(*getMemU32Ptr(0x5D4594, 1048400 + v11) + 8 * v9 + 4) = a2;
		}
		nox_xxx_updateSpellIcons_45DDF0((int)getMemAt(0x5D4594, 1048196 + v11));
	LABEL_16:
		v5 = v13;
	}
	return v5 | (v14 << 16);
}

//----- (0045DF60) --------------------------------------------------------
int nox_xxx_guiSpellSetCursor_45DF60(int a1, char a2) {
	int result; // eax

	if (a1) {
		nox_xxx_clientPlaySoundSpecial_452D80(766, 100);
		if (!(a2 & 1) || nox_xxx_spellHasFlags_424A50(a1, 0x2000)) {
			*getMemU32Ptr(0x5D4594, 1047556) = a1;
			*getMemU32Ptr(0x5D4594, 1047928) = 1;
			result = 0;
		} else {
			nox_xxx_guiSpell_45DA10(a1);
			result = 1;
		}
	} else {
		*getMemU32Ptr(0x5D4594, 1047928) = 0;
		result = 0;
	}
	return result;
}

//----- (0045DFC0) --------------------------------------------------------
int sub_45DFC0(int a1) {
	int result; // eax
	int v2;     // esi
	int v3;     // eax

	if (a1) {
		v2 = *getMemU32Ptr(0x5D4594, 1047764 + 24*a1 + 4);
		if (v2) {
			dword_5d4594_1047932 = 0;
			dword_5d4594_1047936 = 0;
			nox_xxx_clientSendAbil_45DAF0(a1);
			nox_xxx_clientPlaySoundSpecial_452D80(766, 100);
			result = v2;
		} else {
			v3 = *getMemU32Ptr(0x5D4594, 1047764 + 24*a1);
			dword_5d4594_1047932 = 1;
			dword_5d4594_1047936 = v3;
			nox_xxx_clientPlaySoundSpecial_452D80(766, 100);
			result = 0;
		}
	} else {
		dword_5d4594_1047932 = 0;
		dword_5d4594_1047936 = 0;
		result = 0;
	}
	return result;
}

// 45E040: using guessed type int var_14[5];

//----- (0045E110) --------------------------------------------------------
int nox_xxx_clientUpdateButtonRow_45E110(int a1) {
	int result; // eax

	result = a1;
	if (a1 >= 0 && a1 < 5 && !*getMemU32Ptr(0x5D4594, 1049476) && !dword_5d4594_1049496) {
		*(uint8_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200) = a1;
		*(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 204) =
			(uint32_t)nox_xxx_aClosewoodengat_587000_133480 +
			40 * *(unsigned char*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200);
		if (dword_8531A0_2576) {
			nox_xxx_clientPlaySoundSpecial_452D80(798, 100);
		}
		result = nox_xxx_updateSpellIcons_45DDF0(*(int*)&nox_xxx_aClosewoodengat_587000_133480);
	}
	return result;
}

//----- (0045EF50) --------------------------------------------------------
int nox_xxx_quickBarWnd_45EF50(int a1, int a2, unsigned int a3) {
	int* v3;           // esi
	int v4;            // ebx
	uint32_t* v5;      // eax
	unsigned short v7; // di
	int v8;            // ebp
	uint32_t* v9;      // ecx
	int v10;           // eax
	int v11;           // ecx
	unsigned int v12;  // eax
	int v13;           // eax
	int2 v14;          // [esp+10h] [ebp-8h]
	int v15;           // [esp+24h] [ebp+Ch]

	v3 = *(int**)(a1 + 368);
	if (!*getMemU32Ptr(0x852978, 8) || (*(uint8_t*)(*getMemU32Ptr(0x852978, 8) + 120) & 2) != 2) {
		v4 = 0;
		v5 = v3 + 53;
		do {
			if (a1 == *v5) {
				break;
			}
			++v4;
			++v5;
		} while (v4 < 5);
		if (v4 == 5) {
			return 0;
		}
		v7 = a3;
		v8 = 8 * v4;
		v15 = a3 >> 16;
		v9 = (uint32_t*)(8 * v4 + v3[51]);
		v14.field_0 = 8 * v4 + v3[51];
		switch (a2) {
		case 5:
			if (!*v9 || *getMemU32Ptr(0x5D4594, 1047928) || dword_5d4594_1047932 || nox_xxx_get_57AF20() ||
				*(uint8_t*)(dword_8531A0_2576 + 2251) &&
					!nox_xxx_spellIsEnabled_424B70(*(uint32_t*)v14.field_0)) {
				return 1;
			}
			nox_xxx_wndSetCaptureMain_46ADC0(a1);
			nox_xxx_bookSaveSpellForDragDrop_477640(*(uint32_t*)v14.field_0, 2);
			dword_5d4594_1049692 = v3;
			dword_5d4594_1049696 = v3[51];
			nox_xxx_clientPlaySoundSpecial_452D80(793, 100);
			return 1;
		case 6:
		case 7:
			if (!nox_xxx_wndGetCaptureMain_46AE00()) {
				return 1;
			}
			if (nox_xxx_get_57AF20()) {
				goto LABEL_51;
			}
			v10 = nox_xxx_spellBoxPointToWnd_45DE60((int)v3, v7, v15);
			if (dword_5d4594_1047932) {
				if (v10 < 0) {
					sub_4611B0();
				}
				dword_5d4594_1047932 = 0;
				goto LABEL_51;
			}
			if (*getMemU32Ptr(0x5D4594, 1047928)) {
				if (v10 < 0) {
					nox_xxx_guiSpellTargetClickSet_45D9D0(*getMemIntPtr(0x5D4594, 1047556));
				}
				*getMemU32Ptr(0x5D4594, 1047928) = 0;
				if (!dword_5d4594_1047932) {
					nox_xxx_wndClearCaptureMain_46ADE0(a1);
					dword_5d4594_1049532 = 0;
				}
				nox_xxx_bookSpellDnDclear_477660();
				return 1;
			}
			if (v10 < 0) {
				v12 = nox_xxx_bookSpellDrop_45DCA0(*(uint32_t*)(v8 + v3[51]), *(uint8_t*)(v8 + v3[51] + 4), v7, v15, v3);
				if (v12 >> 16 == 137) {
					v14.field_0 = v7;
					v14.field_4 = v15;
					v13 = nox_xxx_pointInRect_4281F0(&v14, (int4*)getMemAt(0x587000, 133656));
					if (v13 || dword_5d4594_1049696 && dword_5d4594_1049696 != v3[51]) {
						goto LABEL_51;
					}
					*(uint32_t*)(v3[51] + 8 * v4) = 0;
					*(uint8_t*)(v3[51] + v8 + 4) = 0;
					if (v3 == getMemIntPtr(0x5D4594, 1047940)) {
						goto LABEL_51;
					}
				} else {
					*(uint32_t*)(v3[51] + 8 * v4) = v12 >> 16;
					*(uint8_t*)(v3[51] + v8 + 4) = v12;
					if (v3 == getMemIntPtr(0x5D4594, 1047940)) {
						goto LABEL_51;
					}
				}
			} else {
				if (dword_5d4594_1049692) {
					if (*(int**)&dword_5d4594_1049692 == v3 &&
						dword_5d4594_1049692 == nox_xxx_aClosewoodengat_587000_133480) {
						if (dword_5d4594_1049696) {
							v11 = v3[51];
							if (dword_5d4594_1049696 != v11) {
								sub_45F390(*(int*)&dword_5d4594_1049696, v11, v4, v10);
								nox_xxx_clientPlaySoundSpecial_452D80(794, 100);
								nox_xxx_updateSpellIcons_45DDF0((int)v3);
								goto LABEL_51;
							}
						}
					}
				}
				if (v10 == v4) {
					dword_5d4594_1049532 = a1;
					if (!dword_8531A0_2576 || v3 == getMemIntPtr(0x5D4594, 1047940)) {
						nox_xxx_wndClearCaptureMain_46ADE0(a1);
						dword_5d4594_1049532 = 0;
						nox_xxx_bookSpellDnDclear_477660();
						return 1;
					}
					if (*(uint8_t*)(dword_8531A0_2576 + 2251)) {
						if (nox_xxx_spellIsEnabled_424B70(*(uint32_t*)v14.field_0)) {
							nox_xxx_guiSpellSetCursor_45DF60(*(uint32_t*)v14.field_0, *(uint8_t*)(v14.field_0 + 4));
							nox_xxx_clientStoreLastButton_45DAD0(v4);
						}
					} else {
						sub_45DFC0(*(uint32_t*)v14.field_0);
						nox_xxx_clientStoreLastButton_45DAD0(v4);
					}
					goto LABEL_51;
				}
				nox_xxx_clientSwapQuickbarKeys_45F300((int)v3, v4, v10);
				nox_xxx_clientPlaySoundSpecial_452D80(794, 100);
				if (v3 == getMemIntPtr(0x5D4594, 1047940)) {
					goto LABEL_51;
				}
			}
			nox_xxx_updateSpellIcons_45DDF0((int)v3);
		LABEL_51:
			if (!*getMemU32Ptr(0x5D4594, 1047928) && !dword_5d4594_1047932) {
				nox_xxx_wndClearCaptureMain_46ADE0(a1);
				dword_5d4594_1049532 = 0;
			}
			nox_xxx_bookSpellDnDclear_477660();
			return 1;
		case 8:
		case 12:
		case 16:
			return 0;
		default:
			return 1;
		}
	}
	return 1;
}
// 45F261: variable 'v13' is possibly undefined

//----- (0045F450) --------------------------------------------------------
int nox_xxx_quickbarButtonBookWnd_45F450(int a1, unsigned int a2) {
	if (a2 >= 5) {
		if (a2 <= 6) {
			return 1;
		}
		if (a2 == 7) {
			nox_client_toggleSpellbook_45AC70();
			return 1;
		}
	}
	return 0;
}

//----- (0045F520) --------------------------------------------------------
int sub_45F520(int a1, unsigned int a2) {
	int v2; // ebx
	int v3; // esi
	int v4; // eax
	int v5; // edi
	int v6; // eax

	v2 = (unsigned short)(*(uint32_t*)(a1 + 368) >> 16) << 8;
	v3 = *(unsigned short*)(a1 + 368);
	v4 = *getMemU32Ptr(0x5D4594, 1048400 + v2);
	v5 = v4 + 8 * v3;
	v6 = *(uint32_t*)(v4 + 8 * v3);
	if (!v6) {
		return 0;
	}
	if (a2 != 5) {
		if (a2 > 5 && a2 <= 7) {
			return 1;
		}
		return 0;
	}
	if (nox_xxx_spellHasFlags_424A50(v6, 0x200400)) {
		nox_xxx_clientPlaySoundSpecial_452D80(925, 100);
	} else {
		*(uint8_t*)(v5 + 4) ^= 1u;
		nox_xxx_updateSpellIconDir_45DE10(v3, (int)getMemAt(0x5D4594, 1048196 + v2));
		nox_xxx_clientPlaySoundSpecial_452D80(921, 100);
	}
	return 1;
}

//----- (0045F5D0) --------------------------------------------------------
int sub_45F5D0(uint32_t* a1) {
	int v1;    // esi
	short* v2; // esi
	int v4;    // [esp+4h] [ebp-4h]

	v1 = a1[92];
	nox_client_wndGetPosition_46AA60(a1, &v4, &a1);
	v2 = (short*)sub_42E8E0(v1 + 28, 1);
	if (v2) {
		nox_xxx_drawSetTextColor_434390(nox_color_white_2523948);
		nox_xxx_drawString_43F6E0(*getMemIntPtr(0x5D4594, 1049684), v2, v4, (int)a1);
	}
	return 1;
}

//----- (0045F630) --------------------------------------------------------
int nox_xxx_quickbarTrapUpDownProc_45F630(int a1, unsigned int a2) {
	int v2; // esi

	v2 = *(uint32_t*)(a1 + 368);
	if ((!*getMemU32Ptr(0x852978, 8) || (*(uint8_t*)(*getMemU32Ptr(0x852978, 8) + 120) & 2) != 2) && !sub_4AE3D0()) {
		if (a2 == 5) {
			switch (v2) {
			case 0:
				*(uint32_t*)(dword_5d4594_1049508 + 60) = 0;
				nox_client_spellSetPrev_460540();
				break;
			case 1:
				*(uint32_t*)(dword_5d4594_1049508 + 60) = 0;
				nox_client_spellSetNext_4604F0();
				break;
			case 2:
				*(uint32_t*)(dword_5d4594_1049508 + 60) = 0;
				sub_460920();
				break;
			case 3:
				nox_client_trapSetPrev_4603F0();
				break;
			case 4:
				nox_client_trapSetNext_4603A0();
				break;
			default:
				break;
			}
			*getMemU32Ptr(0x5D4594, 1049700) = 2;
			*getMemU32Ptr(0x5D4594, 1049704) = v2;
		} else if (a2 <= 5 || a2 > 7) {
			return 0;
		}
	}
	return 1;
}

//----- (0045F7A0) --------------------------------------------------------
int nox_xxx_quickbarTrapButtonProc_45F7A0(uint32_t* a1, unsigned int a2, unsigned int a3) {
	int result; // eax

	if (a2 < 5) {
		sub_46AE10(*(int*)&dword_5d4594_1049504, 0);
		return 0;
	}
	if (a2 <= 6) {
		return 1;
	}
	if (a2 != 7) {
		sub_46AE10(*(int*)&dword_5d4594_1049504, 0);
		return 0;
	}
	if (*getMemU32Ptr(0x5D4594, 1047928)) {
		if (!nox_xxx_wndPointInWnd_46AAB0(a1, (unsigned short)a3, a3 >> 16)) {
			nox_client_buildTrap_45E040();
		}
		nox_xxx_wndClearCaptureMain_46ADE0((int)a1);
		dword_5d4594_1049532 = 0;
		*getMemU32Ptr(0x5D4594, 1047928) = 0;
		return 1;
	}
	sub_46AE10(*(int*)&dword_5d4594_1049504, 1);
	if (!dword_8531A0_2576) {
		return 1;
	}
	if (*(uint8_t*)(dword_8531A0_2576 + 2251) == 1 && sub_45F890()) {
		nox_xxx_wndSetCaptureMain_46ADC0((int)a1);
		dword_5d4594_1049532 = a1;
		*getMemU32Ptr(0x5D4594, 1047928) = 1;
		result = 1;
	} else {
		nox_client_buildTrap_45E040();
		result = 1;
	}
	return result;
}

//----- (0045F8F0) --------------------------------------------------------
int sub_45F8F0() {
	sub_45F900();
	return 1;
}

//----- (0045F900) --------------------------------------------------------
void sub_45F900() {
	uint32_t* result; // eax
	int i;            // edi
	int v2;           // ecx
	int v3;           // eax
	int v4;           // esi

	if (!nox_xxx_aClosewoodengat_587000_133480) {
		return;
	}
	if (dword_5d4594_1049496) {
		result = (uint32_t*)nox_xxx_bookGet_430B40_get_mouse_prev_seq();
		if (*(uint32_t**)getMemAt(0x5D4594, 1049492) == result) {
			return;
		}
		dword_5d4594_1049496 = 0;
	} else {
		result = (uint32_t*)nox_xxx_bookGet_430B40_get_mouse_prev_seq();
		if (*(uint32_t**)getMemAt(0x5D4594, 1049492) != result) {
			return;
		}
		dword_5d4594_1049496 = 1;
	}
	for (i = 0; i < 5; ++i) {
		v2 = *(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 204);
		v3 = *(uint32_t*)(v2 + 8 * i);
		v4 = v2 + 8 * i;
		if (v3) {
			if (!nox_xxx_spellHasFlags_424A50(v3, 0x200400)) {
				*(uint8_t*)(v4 + 4) ^= 1u;
				nox_xxx_updateSpellIconDir_45DE10(i, *(int*)&nox_xxx_aClosewoodengat_587000_133480);
			}
		}
	}
	nox_xxx_updateSpellIcons_45DDF0(*(int*)&nox_xxx_aClosewoodengat_587000_133480);
	nox_xxx_clientPlaySoundSpecial_452D80(921, 100);
}

//----- (0045FB90) --------------------------------------------------------
int nox_xxx_quickbarTrapProc_45FB90(int a1, unsigned int a2, int a3, int a4) {
	if (a2 >= 5) {
		if (a2 <= 6) {
			return 1;
		}
		if (a2 == 7) {
			if (!wndIsShown_nox_xxx_wndIsShown_46ACC0(a1)) {
				sub_461060();
			}
			return 1;
		}
	}
	return 0;
}

//----- (00460000) --------------------------------------------------------
int nox_xxx_quickbarDrawFn_460000() {
	int v0;     // edx
	int v1;     // eax
	int result; // eax

	v0 = *(uint32_t*)(dword_5d4594_1049504 + 20);
	v1 = *(uint32_t*)(dword_5d4594_1049504 + 20) - dword_5d4594_1049536;
	if (v1 >= 0) {
		if (v1 <= 0) {
			if (dword_5d4594_1049536 > nox_win_height) {
				sub_460070();
				dword_5d4594_1049536 = nox_win_height - 74;
			}
			result = 1;
		} else {
			nox_window_setPos_46A9B0(*(uint32_t**)&dword_5d4594_1049504, *(uint32_t*)(dword_5d4594_1049504 + 16),
									 v0 - 1);
			result = 1;
		}
	} else {
		nox_window_setPos_46A9B0(*(uint32_t**)&dword_5d4594_1049504, *(uint32_t*)(dword_5d4594_1049504 + 16), v0 + 1);
		result = 1;
	}
	return result;
}

//----- (004601F0) --------------------------------------------------------
int nox_xxx_quickBarInitWindow_4601F0(int a1, int a2, int a3, int a4, int a5, int a6, int a7) {
	int v7;             // esi
	char* v8;           // eax
	int v9;             // ebx
	unsigned char* v10; // ebp
	int* v11;           // edi
	uint32_t* v12;      // eax
	int v13;            // eax
	int result;         // eax
	int v15;            // [esp+Ch] [ebp+4h]

	v7 = a1;
	*(uint32_t*)(a1 + 208) = nox_window_new(0, 1224, a2 - 10, a3 - 15, 199, 59, 0);
	v8 = nox_xxx_gLoadImg_42F970("QuickBarBase");
	nox_xxx_wndSetIcon_46AE60(*(uint32_t*)(a1 + 208), (int)v8);
	nox_xxx_wndSetOffsetMB_46AE40(*(uint32_t*)(a1 + 208), -61, -18);
	nox_xxx_wndSetWindowProc_46B300(*(uint32_t*)(a1 + 208), nox_xxx_quickbar_45F8D0);
	v9 = a5 + 10;
	if (a4 > 0) {
		v10 = getMemAt(0x587000, 133488);
		v11 = (int*)(a1 + 212);
		v15 = a4;
		do {
			v12 = nox_window_new(*(uint32_t*)(v7 + 208), 1032, v9, 15, 34, 34, 0);
			*v11 = (int)v12;
			nox_window_set_all_funcs(v12, a6, a7, 0);
			v13 = *v11;
			++v11;
			v10 += 4;
			*(uint32_t*)(v13 + 368) = v7;
			v9 += *((uint32_t*)v10 - 1);
			--v15;
		} while (v15);
	}
	result = *(unsigned char*)(v7 + 200);
	*(uint32_t*)(v7 + 204) = v7 + 40 * result;
	return result;
}

//----- (004602F0) --------------------------------------------------------
void* sub_4602F0() {
	int v0;            // ebp
	unsigned char* v1; // esi
	int v2;            // edi
	uint32_t* v3;      // ecx
	uint8_t* v4;       // eax
	int v5;            // edx
	unsigned char* v6; // edx
	unsigned char* v7; // eax
	int v8;            // ecx
	void* result;      // eax

	nox_xxx_quickBarClose_4606B0();
	v0 = 0;
	v1 = getMemAt(0x5D4594, 1048196);
	do {
		v2 = 5;
		v3 = (uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + v0);
		v4 = v1 + 4;
		v5 = (uint32_t)nox_xxx_aClosewoodengat_587000_133480 + v0 - (uint32_t)v1;
		do {
			*v3 = 0;
			v4[v5] = 0;
			*((uint32_t*)v4 - 1) = 0;
			*v4 = 0;
			v3 += 2;
			v4 += 8;
			--v2;
		} while (v2);
		v1 += 256;
		v0 += 40;
	} while ((int)v1 < (int)getMemAt(0x5D4594, 1049476));
	v6 = getMemAt(0x5D4594, 1047940);
	do {
		v7 = v6;
		v8 = 3;
		do {
			*(uint32_t*)v7 = 0;
			v7[4] = 0;
			v7 += 8;
			--v8;
		} while (v8);
		v6 += 40;
	} while ((int)v6 < (int)getMemAt(0x5D4594, 1048060));
	result = *(void**)&nox_xxx_aClosewoodengat_587000_133480;
	if (*(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 232)) {
		result = (void*)nox_xxx_updateSpellIcons_45DDF0(*(int*)&nox_xxx_aClosewoodengat_587000_133480);
	}
	return result;
}

//----- (00460380) --------------------------------------------------------
void* sub_460380() {
	unsigned char* v0; // eax

	v0 = getMemAt(0x5D4594, 1047764 + 24*1 + 16);
	do {
		*(uint32_t*)v0 = 0;
		v0 += 24;
	} while ((int)v0 < (int)getMemAt(0x5D4594, 1047924));
	return sub_4602F0();
}

//----- (004603A0) --------------------------------------------------------
void nox_client_trapSetNext_4603A0() {
	if (getMemByte(0x5D4594, 1048140) == 2) {
		*getMemU8Ptr(0x5D4594, 1048140) = 0;
	} else {
		++*getMemU8Ptr(0x5D4594, 1048140);
	}
	*getMemU32Ptr(0x5D4594, 1048144) = getMemAt(0x5D4594, 1047940 + 40 * getMemByte(0x5D4594, 1048140));
	nox_xxx_clientPlaySoundSpecial_452D80(798, 100);
}

//----- (004603F0) --------------------------------------------------------
void nox_client_trapSetPrev_4603F0() {
	if (getMemByte(0x5D4594, 1048140)) {
		--*getMemU8Ptr(0x5D4594, 1048140);
	} else {
		*getMemU8Ptr(0x5D4594, 1048140) = 2;
	}
	*getMemU32Ptr(0x5D4594, 1048144) = getMemAt(0x5D4594, 1047940 + 40 * getMemByte(0x5D4594, 1048140));
	nox_xxx_clientPlaySoundSpecial_452D80(798, 100);
}

//----- (004604F0) --------------------------------------------------------
int nox_client_spellSetNext_4604F0() {
	int result; // eax
	int v1;     // eax

	result = *getMemU32Ptr(0x5D4594, 1049476);
	if (!*getMemU32Ptr(0x5D4594, 1049476)) {
		result = dword_5d4594_1049496;
		if (!dword_5d4594_1049496) {
			result = nox_xxx_get_57AF20();
			if (!result) {
				nox_xxx_clientStoreLastButton_45DAD0(-1);
				v1 = *(unsigned char*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200) + 1;
				if (v1 > 4) {
					v1 = 0;
				}
				result = nox_xxx_clientUpdateButtonRow_45E110(v1);
			}
		}
	}
	return result;
}

//----- (00460540) --------------------------------------------------------
int nox_client_spellSetPrev_460540() {
	int result; // eax
	int v1;     // eax

	result = *getMemU32Ptr(0x5D4594, 1049476);
	if (!*getMemU32Ptr(0x5D4594, 1049476)) {
		result = dword_5d4594_1049496;
		if (!dword_5d4594_1049496) {
			result = nox_xxx_get_57AF20();
			if (!result) {
				nox_xxx_clientStoreLastButton_45DAD0(-1);
				v1 = *(unsigned char*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200) - 1;
				if (v1 < 0) {
					v1 = 4;
				}
				result = nox_xxx_clientUpdateButtonRow_45E110(v1);
			}
		}
	}
	return result;
}

//----- (00460590) --------------------------------------------------------
void nox_client_spellSetSelect_460590() {
	int result; // eax

	result = *getMemU32Ptr(0x5D4594, 1049476);
	if (!*getMemU32Ptr(0x5D4594, 1049476)) {
		result = dword_5d4594_1049496;
		if (!dword_5d4594_1049496) {
			if (nox_xxx_checkKeybTimeout_4160F0(7u, gameFPS() >> 1)) {
				LOBYTE(result) = 0;
				*getMemU32Ptr(0x5D4594, 1049712) = 0;
			} else {
				result = ++*getMemU32Ptr(0x5D4594, 1049712);
				if (*getMemIntPtr(0x5D4594, 1049712) >= 5) {
					*(uint8_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200) = 4;
					return;
				}
			}
			*(uint8_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200) = result;
			*(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 204) =
				(uint32_t)nox_xxx_aClosewoodengat_587000_133480 +
				40 * *(unsigned char*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200);
			nox_xxx_setKeybTimeout_4160D0(7);
			nox_xxx_clientPlaySoundSpecial_452D80(798, 100);
			nox_xxx_updateSpellIcons_45DDF0(*(int*)&nox_xxx_aClosewoodengat_587000_133480);
		}
	}
}

//----- (004606B0) --------------------------------------------------------
int nox_xxx_quickBarClose_4606B0() {
	unsigned char* v0; // ebp
	int v1;            // ecx
	unsigned char* v2; // ebx
	int* v3;           // edi
	uint8_t* v4;       // esi
	int v6;            // [esp+0h] [ebp-Ch]
	int v7;            // [esp+4h] [ebp-8h]
	int v8;            // [esp+8h] [ebp-4h]

	if (*getMemU32Ptr(0x5D4594, 1049476) != 1) {
		return 0;
	}
	v6 = 0;
	v0 = getMemAt(0x5D4594, 1048196);
	do {
		v1 = (int)&v0[-v6 - (uint32_t)nox_xxx_aClosewoodengat_587000_133480];
		v2 = v0;
		v3 = (int*)(v0 + 232);
		v4 = (uint8_t*)(v6 + (uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 4);
		v8 = (int)&v0[-v6 - (uint32_t)nox_xxx_aClosewoodengat_587000_133480];
		v7 = 5;
		while (1) {
			*((uint32_t*)v4 - 1) = *(uint32_t*)v2;
			*v4 = v4[v1];
			nox_window_set_hidden(*v3, 1);
			++v3;
			v2 += 8;
			v4 += 8;
			if (!--v7) {
				break;
			}
			v1 = v8;
		}
		nox_window_set_hidden(*((uint32_t*)v0 + 52), 1);
		v0 += 256;
		v6 += 40;
	} while ((int)v0 < (int)getMemAt(0x5D4594, 1049220));
	*(uint8_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200) = getMemByte(0x5D4594, 1047908);
	*(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 204) =
		(uint32_t)nox_xxx_aClosewoodengat_587000_133480 +
		40 * *(unsigned char*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200);
	nox_xxx_updateSpellIcons_45DDF0(*(int*)&nox_xxx_aClosewoodengat_587000_133480);
	nox_window_set_hidden(*(int*)&dword_5d4594_1049512, 0);
	nox_xxx_clientPlaySoundSpecial_452D80(800, 100);
	*getMemU32Ptr(0x5D4594, 1049476) = 0;
	return 1;
}

//----- (00460920) --------------------------------------------------------
void sub_460920() {
	unsigned char* v0; // ebx
	int* v1;           // ebp
	unsigned char* v2; // esi
	uint32_t* v3;      // edi
	int v4;            // eax
	uint32_t* result;  // eax
	int v6;            // [esp+0h] [ebp-Ch]
	int v7;            // [esp+4h] [ebp-8h]
	int i;             // [esp+8h] [ebp-4h]

	if (*getMemU32Ptr(0x5D4594, 1049476)) {
		nox_xxx_quickBarClose_4606B0();
		return;
	}
	result = *(uint32_t**)&dword_5d4594_1049496;
	if (dword_5d4594_1049496) {
		return;
	}
	result = (uint32_t*)nox_xxx_get_57AF20();
	if (result) {
		return;
	}
	result = *(uint32_t**)getMemAt(0x5D4594, 1049476);
	if (*getMemU32Ptr(0x5D4594, 1049476)) {
		return;
	}
	if (dword_5d4594_1049484 == 1) {
		sub_461010();
	}
	v6 = 0;
	v0 = getMemAt(0x5D4594, 1048428);
	do {
		v1 = (int*)v0;
		v2 = v0 - 228;
		v3 = (uint32_t*)(v6 + (uint32_t)nox_xxx_aClosewoodengat_587000_133480);
		v7 = 5;
		v4 = v6 + (uint32_t)nox_xxx_aClosewoodengat_587000_133480 - (uint32_t)(v0 - 232);
		for (i = v6 + (uint32_t)nox_xxx_aClosewoodengat_587000_133480 - (uint32_t)(v0 - 232);; v4 = i) {
			*((uint32_t*)v2 - 1) = *v3;
			*v2 = v2[v4];
			nox_window_set_hidden(*v1, 0);
			++v1;
			v3 += 2;
			v2 += 8;
			if (!--v7) {
				break;
			}
		}
		nox_window_set_hidden(*((uint32_t*)v0 - 6), 0);
		nox_xxx_updateSpellIcons_45DDF0((int)(v0 - 232));
		v0 += 256;
		v6 += 40;
	} while ((int)v0 < (int)getMemAt(0x5D4594, 1049452));
	*getMemU32Ptr(0x5D4594, 1047912) = *(unsigned char*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200);
	*(uint8_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200) = 4;
	*(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 204) =
		(uint32_t)nox_xxx_aClosewoodengat_587000_133480 +
		40 * *(unsigned char*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 200);
	nox_xxx_updateSpellIcons_45DDF0(*(int*)&nox_xxx_aClosewoodengat_587000_133480);
	nox_window_set_hidden(*(int*)&dword_5d4594_1049512, 1);
	nox_xxx_clientPlaySoundSpecial_452D80(799, 100);
	*getMemU32Ptr(0x5D4594, 1049476) = 1;
}

//----- (00460940) --------------------------------------------------------
int sub_460940(void* this) {
	int result; // eax
	void* v2;   // [esp+0h] [ebp-4h]

	v2 = this;
	if (!nox_crypt_IsReadOnly() && sub_461450() == 1) {
		sub_461400();
		sub_461440(0);
	}
	if (dword_8531A0_2576) {
		LOBYTE(v2) = *(uint8_t*)(dword_8531A0_2576 + 2251);
	} else {
		LOBYTE(v2) = nox_xxx_getHostInfoPtr_431770()[66];
	}
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v2, 1u);
	if (!(uint8_t)v2) {
		result = sub_460A10(*(int*)&nox_xxx_aClosewoodengat_587000_133480, 5, 5, 0);
		if (!result) {
			return result;
		}
		return 1;
	}
	result = sub_460A10(*(int*)&nox_xxx_aClosewoodengat_587000_133480, 5, 5, (char)v2);
	if (result) {
		result = sub_460A10((int)getMemAt(0x5D4594, 1047940), 3, 3, (char)v2);
		if (result) {
			if (*(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 232)) {
				nox_xxx_updateSpellIcons_45DDF0(*(int*)&nox_xxx_aClosewoodengat_587000_133480);
			}
			return 1;
		}
	}
	return result;
}

// 460A10: using guessed type char var_100[256];

//----- (00460B90) --------------------------------------------------------
int sub_460B90(int a1) {
	int i;      // esi
	int result; // eax
	int j;      // esi

	if (a1) {
		nox_window_set_hidden(*(int*)&dword_5d4594_1049500, 0);
		nox_window_set_hidden(*(int*)&dword_5d4594_1049504, 0);
		nox_window_set_hidden(*(int*)&dword_5d4594_1049520, 0);
		nox_window_set_hidden(*(int*)&dword_5d4594_1049508, 0);
		nox_window_set_hidden(*(int*)&dword_5d4594_1049512, 0);
		for (i = 232; i < 252; i += 4) {
			nox_window_set_hidden(*(uint32_t*)(i + (uint32_t)nox_xxx_aClosewoodengat_587000_133480 - 20), 0);
			nox_window_set_hidden(*(uint32_t*)(i + (uint32_t)nox_xxx_aClosewoodengat_587000_133480), 0);
			if (dword_5d4594_1049484) {
				nox_window_set_hidden(*getMemU32Ptr(0x5D4594, 1047920 + i), 0);
				nox_window_set_hidden(*getMemU32Ptr(0x5D4594, 1047940 + i), 0);
				nox_window_set_hidden(*(int*)&dword_5d4594_1049512, 1);
			}
		}
		if (dword_5d4594_1049484) {
			nox_window_set_hidden(*getMemIntPtr(0x5D4594, 1048148), 0);
		}
		result = nox_window_set_hidden(*(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 208), 0);
	} else {
		if (*getMemU32Ptr(0x5D4594, 1049476)) {
			sub_460920();
		}
		nox_window_set_hidden(*(int*)&dword_5d4594_1049500, 1);
		nox_window_set_hidden(*(int*)&dword_5d4594_1049504, 1);
		nox_window_set_hidden(*(int*)&dword_5d4594_1049520, 1);
		nox_window_set_hidden(*(int*)&dword_5d4594_1049508, 1);
		nox_window_set_hidden(*(int*)&dword_5d4594_1049512, 1);
		for (j = 232; j < 252; j += 4) {
			nox_window_set_hidden(*(uint32_t*)(j + (uint32_t)nox_xxx_aClosewoodengat_587000_133480 - 20), 1);
			nox_window_set_hidden(*(uint32_t*)(j + (uint32_t)nox_xxx_aClosewoodengat_587000_133480), 1);
		}
		nox_window_set_hidden(*(uint32_t*)((uint32_t)nox_xxx_aClosewoodengat_587000_133480 + 208), 1);
		result = nox_window_set_hidden(*getMemIntPtr(0x5D4594, 1048148), 1);
	}
	return result;
}
