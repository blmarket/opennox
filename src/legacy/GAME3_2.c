#include <math.h>

#include "compat.h"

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
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__system__parsecmd.h"
#include "common__log.h"
#include "common__net_list.h"
#include "common__random.h"
#include "common__system__team.h"
#include "server__mapgen__generate__populate.h"
#include "server__system__server.h"

#include "client__gui__chathelp.h"
#include "client__gui__conntype.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__window.h"

#include "client__drawable__update__cloud.h"
#include "client__drawable__update__dball.h"

#include "MixPatch.h"
#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__crypt.h"
#include "common__magic__speltree.h"
#include "defs.h"
#include "operators.h"
#include "server__script__builtin.h"

extern uint32_t dword_5d4594_3835368;
extern uint32_t dword_5d4594_3835360;
extern uint32_t dword_5d4594_1549844;
extern uint32_t dword_5d4594_3835364;
extern uint32_t dword_5d4594_1556128;
extern uint32_t dword_5d4594_1556136;
extern uint32_t dword_5d4594_3835372;
extern uint32_t dword_5d4594_1556144;
extern uint32_t dword_5d4594_1523040;
extern uint32_t dword_5d4594_1563276;
extern uint32_t dword_5d4594_3835392;
extern uint32_t nox_server_sendMotd_108752;
extern uint32_t dword_5d4594_1556856;
extern uint32_t dword_5d4594_1548480;
extern uint32_t dword_5d4594_1523048;
extern uint32_t dword_5d4594_1523044;
extern uint32_t dword_5d4594_1523032;
extern uint32_t nox_server_sanctuaryHelp_54276;
extern uint32_t dword_5d4594_3835312;
extern uint32_t dword_5d4594_3835388;
extern uint32_t dword_5d4594_3835348;
extern uint32_t dword_5d4594_3835352;
extern uint32_t dword_5d4594_1550912;
extern uint32_t dword_5d4594_1523036;
extern uint32_t dword_5d4594_1548700;
extern uint32_t dword_5d4594_3835356;

extern uint32_t nox_server_connectionType_3596;
extern uint32_t dword_5d4594_1550916;
extern uint32_t dword_5d4594_2649712;
extern uint32_t dword_5d4594_3835396;
extern uint32_t dword_5d4594_1523024;
extern uint32_t dword_5d4594_1523028;
extern uint32_t dword_5d4594_1548476;

extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern int ptr_5D4594_2650668_cap;

nox_list_item_t nox_common_maplist = {0};

// Batch 308 functions (nox_xxx_updDrawColorlight_4CE390..nox_xxx_mapGenStep_4D44E0) ported to globals308.go.
// Batch 309 functions (nox_xxx_mapgen_Doors_4D4790..nox_server_checkWarpGate_4D7600) ported to globals309.go.

//----- (004D8D40) --------------------------------------------------------
void nox_xxx_playerIncrementElimDeath_4D8D40(int a1) {
	char* result;      // eax
	char* i;           // esi
	char* v3;          // esi
	double v4;         // st7
	int v5;            // esi
	int v6;            // eax
	float v7;          // [esp+0h] [ebp-Ch]
	unsigned char* v8; // [esp+4h] [ebp-8h]
	int v9;            // [esp+10h] [ebp+4h]

	result = (char*)a1;
	if (*(uint8_t*)(a1 + 8) & 4) {
		++*(uint32_t*)(*(uint32_t*)(*(uint32_t*)(a1 + 748) + 276) + 2140);
		result = (char*)nox_common_gameFlags_check_40A5C0(1024);
		if (result) {
			if (sub_40AA00() && !sub_40AA20()) {
				for (i = nox_common_playerInfoGetFirst_416EA0(); i; i = nox_common_playerInfoGetNext_416EE0((int)i)) {
					if (i[3680] & 1) {
						nox_xxx_netNeedTimestampStatus_4174F0((int)i, 256);
					}
				}
				sub_40AA30(1);
			}
			result = (char*)nox_common_gameFlags_check_40A5C0(0x4000000);
			if (!result) {
				result = (char*)sub_40A300();
				if (!result) {
					result = (char*)sub_40AA00();
					if (result) {
						if (!nox_xxx_CheckGameplayFlags_417DA0(4)) {
							v5 = sub_40A770();
							result = (char*)sub_40AA40();
							if (v5 >= (int)result) {
								return;
							}
							v8 = getMemAt(0x587000, 198928);
							v4 = nox_xxx_gamedataGetFloat_419D40("SuddenDeathCountdown");
							v7 = v4;
							v6 = nox_float2int(v7);
							nox_xxx_servStartCountdown_40A2A0(v6, (const char*)v8);
							return;
						}
						v9 = nox_xxx_getTeamCounter_417DD0();
						result = (char*)sub_40AA40();
						if (v9 < (int)result) {
							result = nox_server_teamFirst_418B10();
							v3 = result;
							if (result) {
								while (nox_xxx_countNonEliminatedPlayersInTeam_40A830((int)v3) != 1) {
									result = nox_server_teamNext_418B60((int)v3);
									v3 = result;
									if (!result) {
										return;
									}
								}
								v8 = getMemAt(0x587000, 198872);
								v4 = nox_xxx_gamedataGetFloat_419D40("SuddenDeathCountdown");
								v7 = v4;
								v6 = nox_float2int(v7);
								nox_xxx_servStartCountdown_40A2A0(v6, (const char*)v8);
								return;
							}
						}
					}
				}
			}
		}
	}
}

//----- (004D9020) --------------------------------------------------------
int nox_xxx_netReportUnitHeight_4D9020(int a1, nox_object_t* a2p) {
	int a2 = a2p;
	int v2;        // esi
	short v3;      // ax
	double v4;     // st7
	long long v5;  // rax
	double v6;     // st7
	long long v7;  // rax
	double v8;     // st7
	int result;    // eax
	short v10;     // ax
	double v11;    // st7
	short v12;     // ax
	double v13;    // st7
	uint32_t* v14; // [esp-4h] [ebp-10h]
	char v15[6];   // [esp+4h] [ebp-8h]

	v2 = a2;
	if (*(uint8_t*)(a2 + 20) & 0x20) {
		v3 = *(uint16_t*)(a2 + 36);
		v15[0] = -97;
		v4 = *(float*)(a2 + 104);
		*(uint16_t*)&v15[1] = v3;
		v5 = (long long)v4;
		v6 = *(float*)(a2 + 108);
		v15[3] = v5;
		v7 = (long long)v6;
		v8 = *(float*)(a2 + 116);
		v15[4] = v7;
		v15[5] = (long long)v8;
		result = nox_netlist_addToMsgListCli_40EBC0(a1, 1, v15, 6);
	} else {
		v14 = (uint32_t*)a2;
		if (*(float*)(a2 + 104) < 0.0) {
			LOBYTE(a2) = 95;
			v12 = nox_xxx_netGetUnitCodeServ_578AC0(v14);
			v13 = *(float*)(v2 + 104);
			*(uint16_t*)((char*)&a2 + 1) = v12;
			v11 = -v13;
		} else {
			LOBYTE(a2) = 94;
			v10 = nox_xxx_netGetUnitCodeServ_578AC0(v14);
			v11 = *(float*)(v2 + 104);
			*(uint16_t*)((char*)&a2 + 1) = v10;
		}
		HIBYTE(a2) = (long long)v11;
		result = nox_netlist_addToMsgListCli_40EBC0(a1, 1, &a2, 4);
	}
	return result;
}

//----- (004D9900) --------------------------------------------------------
void nox_xxx_playerReportAnything_4D9900(int a1) {
	int v1;        // ebp
	int v2;        // esi
	uint16_t* v3;  // edi
	int v4;        // eax
	int v5;        // eax
	int i;         // edi
	char* v7;      // eax
	int j;         // edi
	int v9;        // ebx
	int v10;       // eax
	int k;         // edi
	int v12;       // ebx
	int v13;       // eax
	int v14;       // eax
	uint16_t* v15; // [esp+Ch] [ebp-4h]
	int v16;       // [esp+14h] [ebp+4h]

	v1 = a1;
	if (a1 && *(uint8_t*)(a1 + 8) & 4) {
		v2 = *(uint32_t*)(a1 + 748);
		v3 = *(uint16_t**)(a1 + 556);
		v15 = *(uint16_t**)(a1 + 556);
		v16 = *(int*)(v2 + 228);
		if (*(float*)(v2 + 232) != *(float*)&v16) {
			nox_xxx_netReportArmorVal_4D8A30(*(unsigned char*)(*(uint32_t*)(v2 + 276) + 2064), v16);
			*(uint32_t*)(v2 + 232) = *(uint32_t*)(v2 + 228);
		}
		v4 = *(uint32_t*)(v2 + 276);
		if (*(uint32_t*)(v4 + 2168) != *(uint32_t*)(v4 + 2164)) {
			sub_4D8870(*(unsigned char*)(v4 + 2064), v1);
			*(uint32_t*)(*(uint32_t*)(v2 + 276) + 2168) = *(uint32_t*)(*(uint32_t*)(v2 + 276) + 2164);
		}
		v5 = *(uint32_t*)(v2 + 276);
		if (*(uint8_t*)(v5 + 2172) != *(uint8_t*)(v1 + 440)) {
			sub_4D8840(*(unsigned char*)(v5 + 2064), v1);
			*(uint8_t*)(*(uint32_t*)(v2 + 276) + 2172) = *(uint8_t*)(v1 + 440);
		}
		if (nox_common_gameFlags_check_40A5C0(4096)) {
			for (i = 0; i < 32; ++i) {
				v7 = nox_common_playerInfoFromNum_417090(i);
				if (v7 && *((uint32_t*)v7 + 514) && *(uint32_t*)(v2 + 320) != *(unsigned char*)(i + v2 + 452)) {
					sub_4D9D60(i, v1);
					*(uint8_t*)(i + v2 + 452) = *(uint8_t*)(v2 + 320);
				}
			}
			for (j = 0; j < 32; ++j) {
				v9 = 0;
				if (!*getMemU32Ptr(0x5D4594, 1556324)) {
					*getMemU32Ptr(0x5D4594, 1556324) = nox_xxx_getNameId_4E3AA0("SilverKey");
				}
				if (nox_common_playerInfoFromNum_417090(j)) {
					v10 = nox_xxx_inventoryGetFirst_4E7980(v1);
					if (v10) {
						while (*(unsigned short*)(v10 + 4) != *getMemU32Ptr(0x5D4594, 1556324)) {
							v10 = nox_xxx_inventoryGetNext_4E7990(v10);
							if (!v10) {
								goto LABEL_25;
							}
						}
						v9 = 1;
					}
				LABEL_25:
					if (v9 != *(unsigned char*)(j + v2 + 484)) {
						sub_4D9DF0(j, v1, v9);
						*(uint8_t*)(j + v2 + 484) = v9;
					}
				}
			}
			for (k = 0; k < 32; ++k) {
				v12 = 0;
				if (!*getMemU32Ptr(0x5D4594, 1556328)) {
					*getMemU32Ptr(0x5D4594, 1556328) = nox_xxx_getNameId_4E3AA0("GoldKey");
				}
				if (nox_common_playerInfoFromNum_417090(k)) {
					v13 = nox_xxx_inventoryGetFirst_4E7980(v1);
					if (v13) {
						while (*(unsigned short*)(v13 + 4) != *getMemU32Ptr(0x5D4594, 1556328)) {
							v13 = nox_xxx_inventoryGetNext_4E7990(v13);
							if (!v13) {
								goto LABEL_37;
							}
						}
						v12 = 1;
					}
				LABEL_37:
					if (v12 != *(unsigned char*)(k + v2 + 516)) {
						sub_4D9E30(k, v1, v12);
						*(uint8_t*)(k + v2 + 516) = v12;
					}
				}
			}
			v3 = v15;
		}
		v14 = *(uint32_t*)(v2 + 276);
		if (*(uint8_t*)(v14 + 2184)) {
			nox_xxx_netReportTotalHealth_4D85C0(*(unsigned char*)(v14 + 2064), (uint32_t*)v1);
			nox_xxx_netReportTotalMana_4D88C0(*(unsigned char*)(*(uint32_t*)(v2 + 276) + 2064), v1);
			nox_xxx_servSendStats_4D8990(*(unsigned char*)(*(uint32_t*)(v2 + 276) + 2064), v1,
										 *(uint8_t*)(*(uint32_t*)(v2 + 276) + 3684));
			*(uint8_t*)(*(uint32_t*)(v2 + 276) + 2184) = 0;
		}
		if (0) {
			sub_528030(v1);
		} else {
			if (v3 && *v3 != *(uint16_t*)(v2 + 10)) {
				nox_xxx_netSendPlrHealthToTeam_4D86E0(*(unsigned char*)(*(uint32_t*)(v2 + 276) + 2064));
				*(uint16_t*)(v2 + 10) = *v3;
			}
			if (*(uint16_t*)(v2 + 4) != *(uint16_t*)(v2 + 6)) {
				nox_xxx_netReportMana_4D8930(*(unsigned char*)(*(uint32_t*)(v2 + 276) + 2064), v1);
				*(uint16_t*)(v2 + 6) = *(uint16_t*)(v2 + 4);
			}
		}
	}
}

//----- (004D9EB0) --------------------------------------------------------
int nox_xxx_netSendLineMessage_4D9EB0(int a1, wchar2_t* a2, ...) {
	int result;      // eax
	int v3;          // esi
	char v4;         // al
	int v5;          // eax
	wchar2_t v6[516]; // [esp+4h] [ebp-408h]
	va_list va;      // [esp+418h] [ebp+Ch]

	va_start(va, a2);
	result = a1;
	if (a1 && *(uint8_t*)(a1 + 8) & 4) {
		v3 = *(uint32_t*)(a1 + 748);
		nox_vswprintf(&v6[260], a2, va);
		LOBYTE(v6[0]) = -88; // MSG_TEXT_MESSAGE
		*(wchar2_t*)((char*)v6 + 1) = 0;
		HIBYTE(v6[1]) = 0;
		if (nox_xxx_cliCanTalkMB_4100F0((short*)&v6[260])) {
			v4 = HIBYTE(v6[1]) | 2;
		} else {
			v4 = HIBYTE(v6[1]) | 4;
		}
		HIBYTE(v6[1]) = v4;
		v6[2] = 0;
		v6[3] = 0;
		LOBYTE(v6[5]) = 0;
		v6[4] = (unsigned char)(nox_wcslen(&v6[260]) + 1);
		if (v6[1] & 0x400) {
			nox_wcscpy((wchar2_t*)((char*)&v6[5] + 1), &v6[260]);
			v5 = 2;
		} else {
			nox_sprintf((char*)&v6[5] + 1, "%S", &v6[260]);
			v5 = 1;
		}
		result = nox_netlist_addToMsgListCli_40EBC0(*(unsigned char*)(*(uint32_t*)(v3 + 276) + 2064), 1, v6,
													v5 * LOBYTE(v6[4]) + 11);
	}
	return result;
}

//----- (004D9FD0) --------------------------------------------------------
int nox_xxx_printToAll_4D9FD0(char a1, wchar2_t* a2, ...) {
	char v2;         // al
	int v3;          // edi
	int result;      // eax
	int i;           // esi
	wchar2_t v6[516]; // [esp+Ch] [ebp-408h]
	va_list va;      // [esp+420h] [ebp+Ch]

	va_start(va, a2);
	nox_vswprintf(&v6[260], a2, va);
	LOBYTE(v6[0]) = -88; // MSG_TEXT_MESSAGE
	*(wchar2_t*)((char*)v6 + 1) = 0;
	HIBYTE(v6[1]) = a1;
	if (nox_xxx_cliCanTalkMB_4100F0((short*)&v6[260])) {
		v2 = HIBYTE(v6[1]) | 2;
	} else {
		v2 = HIBYTE(v6[1]) | 4;
	}
	HIBYTE(v6[1]) = v2;
	v6[2] = 0;
	v6[3] = 0;
	LOBYTE(v6[5]) = 0;
	v6[4] = (unsigned char)(nox_wcslen(&v6[260]) + 1);
	if (v6[1] & 0x400) {
		nox_wcscpy((wchar2_t*)((char*)&v6[5] + 1), &v6[260]);
		v3 = 2;
	} else {
		nox_sprintf((char*)&v6[5] + 1, "%S", &v6[260]);
		v3 = 1;
	}
	result = nox_xxx_getFirstPlayerUnit_4DA7C0();
	for (i = result; result; i = result) {
		nox_netlist_addToMsgListCli_40EBC0(*(unsigned char*)(*(uint32_t*)(*(uint32_t*)(i + 748) + 276) + 2064), 1, v6,
										   v3 * LOBYTE(v6[4]) + 11);
		result = nox_xxx_getNextPlayerUnit_4DA7F0(i);
	}
	return result;
}

//----- (004DC550) --------------------------------------------------------
int nox_client_countSaveFiles_4DC550() {
	int v0;              // ebx
	char* v1;            // edi
	char* v5;            // eax
	int v6;              // esi
	char* v7;            // eax
	char PathName[1024]; // [esp+Ch] [ebp-400h]

	v0 = 0;
	v1 = nox_fs_root();
	strcpy(PathName, v1);
	strcat(PathName, "\\Save\\");
	nox_fs_mkdir(PathName);
	v5 = nox_fs_root();
	nox_sprintf(PathName, "%s\\Save\\AUTOSAVE\\Player.plr", v5);
	if (nox_fs_access(PathName, 0) != -1) {
		v0 = 1;
	}
	v6 = 13;
	do {
		v7 = nox_fs_root();
		nox_sprintf(PathName, "%s\\Save\\SAVE%04d\\Player.plr", v7, v0);
		if (nox_fs_access(PathName, 0) != -1) {
			++v0;
		}
		--v6;
	} while (v6);
	return v0;
}
// 4DC550: using guessed type char PathName[1024];

//----- (004DC630) --------------------------------------------------------
int nox_client_countPlayerFiles02_4DC630() {
	int v0;                                // ebp
	char* v1;                              // edi
	HANDLE v5;                             // esi
	char* v6;                              // eax
	struct _WIN32_FIND_DATAA FindFileData; // [esp+10h] [ebp-E40h]
	char PathName[1024];                   // [esp+150h] [ebp-D00h]
	char v10[1280];                        // [esp+550h] [ebp-900h]
	char v11[1024];                        // [esp+A50h] [ebp-400h]

	v0 = 0;
	v1 = nox_fs_root();
	strcpy(PathName, v1);
	strcat(PathName, "\\Save\\");
	strcpy(v11, PathName);
	nox_fs_mkdir(PathName);
	nox_fs_set_workdir(PathName);
	v5 = FindFirstFileA("*.plr", &FindFileData);
	if (v5 != (HANDLE)-1) {
		if (!(FindFileData.dwFileAttributes & 0x10)) {
			nox_sprintf(PathName, "%s%s", v11, FindFileData.cFileName);
			sub_41A000(PathName, v10);
			if (v10[0] & 2) {
				v0 = 1;
			}
		}
		while (FindNextFileA(v5, &FindFileData)) {
			if (!(FindFileData.dwFileAttributes & 0x10)) {
				nox_sprintf(PathName, "%s%s", v11, FindFileData.cFileName);
				sub_41A000(PathName, v10);
				if (v10[0] & 2) {
					++v0;
				}
			}
		}
		FindClose(v5);
	}
	v6 = nox_fs_root();
	nox_fs_set_workdir(v6);
	return v0;
}
// 4DC630: using guessed type char PathName[1024];

//----- (004DD180) --------------------------------------------------------
int nox_xxx_wall_4DF1E0(int a1);
char* nox_xxx_gameServerReadyMB_4DD180(int a1) {
	char* result; // eax
	char* v2;     // edi
	int v3;       // eax
	int i;        // esi
	int v5;       // eax

	result = nox_common_playerInfoFromNum_417090(a1);
	v2 = result;
	if (result) {
		nox_xxx_netNeedTimestampStatus_4174F0((int)result, 16);
		if (nox_common_gameFlags_check_40A5C0(0x2000) && !nox_common_gameFlags_check_40A5C0(128)) {
			v3 = *((uint32_t*)v2 + 514);
			if (v3) {
				nox_xxx_spellBuffOff_4FF5B0(v3, 23);
				nox_xxx_buffApplyTo_4FF380(*((uint32_t*)v2 + 514), 23, 5 * (uint16_t)gameFPS(), 5);
			}
			for (i = nox_server_getFirstObject_4DA790(); i; i = nox_server_getNextObject_4DA7A0(i)) {
				if (*(uint32_t*)(i + 8) & 0x10000000) {
					nox_xxx_netMarkMinimapObject_417190(a1, i, 1);
				}
			}
		}
		if ((v2[3680] & 1) == 1) {
			v5 = *((uint32_t*)v2 + 514);
			*((uint32_t*)v2 + 908) = *(uint32_t*)(v5 + 56);
			*((uint32_t*)v2 + 909) = *(uint32_t*)(v5 + 60);
			if (nox_common_gameFlags_check_40A5C0(512)) {
				nox_xxx_playerLeaveObserver_0_4E6AA0((int)v2);
			}
		}
		nox_xxx_wall_4DF1E0(a1);
		if (nox_common_gameFlags_check_40A5C0(4096) && sub_40A300() == 1) {
			nox_xxx_netGauntlet_4D9E70(a1);
		}
		if (a1 == 31 && nox_common_gameFlags_check_40A5C0(128)) {
			if (!nox_server_connectionType_3596 && 0) {
				sub_49C820();
				return (char*)nox_xxx_netStatsMultiplier_4D9C20(*((uint32_t*)v2 + 514));
			}
			if (nox_server_sanctuaryHelp_54276 == 1) {
				nox_xxx_cliShowHelpGui_49C560();
				return (char*)nox_xxx_netStatsMultiplier_4D9C20(*((uint32_t*)v2 + 514));
			}
			nox_xxx_guiServerOptsLoad_457500();
		}
		result = (char*)nox_xxx_netStatsMultiplier_4D9C20(*((uint32_t*)v2 + 514));
	}
	return result;
}

//----- (004DDF60) --------------------------------------------------------
void nox_xxx_playerSendMOTD_4DD140(int a1);
int nox_xxx_netPlayerIncomingServ_4DDF60(int a1) {
	int v1;             // ebx
	char* v2;           // esi
	int v3;             // eax
	int v4;             // edi
	int v5;             // ebp
	char* i;            // edi
	int v7;             // eax
	char* v8;           // eax
	char* j;            // edi
	unsigned char* v10; // eax
	int k;              // esi
	int v13;            // [esp+Ch] [ebp+4h]

	v1 = a1;
	v2 = nox_common_playerInfoFromNum_417090(a1);
	if (!v2) {
		abort();
	}
	if (nox_common_gameFlags_check_40A5C0(4096)) {
		if (a1 != 31) {
			if (v2) {
				v3 = *((uint32_t*)v2 + 514);
				if (v3) {
					*(uint32_t*)(*(uint32_t*)(v3 + 748) + 552) = 1;
				}
			}
		}
		sub_4D9CF0(a1);
		if (v2 && *((uint32_t*)v2 + 514)) {
			sub_4D6000(*((uint32_t*)v2 + 514));
		}
	}
	sub_57B920(v2 + 16);
	v13 = *((uint32_t*)v2 + 514);
	dword_5d4594_2649712 |= 1 << v1;
	v4 = *(uint32_t*)(v13 + 56);
	v5 = *(uint32_t*)(v13 + 60);
	nox_xxx_newPlayerSendAllPlayers_4DE300(v1);
	*((uint32_t*)v2 + 1175) = 0;
	(*(void (**)(int, uint32_t))(v13 + 688))(v13, 0);
	v2[3676] = 3;
	if (!nox_common_gameFlags_check_40A5C0(512)) {
		*((uint32_t*)v2 + 908) = v4;
		*((uint32_t*)v2 + 909) = v5;
	}
	if (nox_server_sendMotd_108752 && nox_common_gameFlags_check_40A5C0(0x2000) &&
		!nox_common_gameFlags_check_40A5C0(4096)) {
		nox_xxx_playerSendMOTD_4DD140(v1);
	}
	for (i = nox_common_playerInfoGetFirst_416EA0(); i; i = nox_common_playerInfoGetNext_416EE0((int)i)) {
		v7 = *((uint32_t*)i + 514);
		if (v7) {
			if (i != v2) {
				nox_xxx_netMarkMinimapObject_417190(v1, v7, 1);
				nox_xxx_netMarkMinimapObject_417190((unsigned char)i[2064], *((uint32_t*)v2 + 514), 1);
				nox_xxx_netSendSimpleObject2_4DF360((unsigned char)i[2064], *((uint32_t*)v2 + 514));
				if (nox_common_gameFlags_check_40A5C0(4096)) {
					nox_xxx_netSendTeam_4D8670((unsigned char)i[2064], *((uint32_t**)v2 + 514));
					nox_xxx_netSendTeam_4D8670(v1, *((uint32_t**)i + 514));
				}
			}
		}
	}
	nox_xxx_servMinimapRevealFlag_4DE380(v1);
	sub_4DF2E0(v1);
	if (nox_common_gameFlags_check_40A5C0(1024) && !sub_40AA70((int)v2)) {
		nox_xxx_netNeedTimestampStatus_4174F0((int)v2, 256);
	}
	if (0) {
		sub_4161E0();
		sub_416690();
	}
	sub_4E8110(v1);
	if (nox_common_gameFlags_check_40A5C0(64)) {
		v8 = sub_4E8310();
		nox_xxx_netSendBallStatus_4D95F0(v1, *v8, *((uint16_t*)v8 + 1));
	} else if (nox_common_gameFlags_check_40A5C0(32)) {
		for (j = nox_server_teamFirst_418B10(); j; j = nox_server_teamNext_418B60((int)j)) {
			v10 = sub_4E8320(j[57]);
			nox_xxx_netSendFlagStatus_4D95A0(v1, *v10, v10[2], v10[1], *((uint16_t*)v10 + 2));
		}
	}
	nox_xxx_sendAllClientStatus_4175C0((int)v2);
	if (sub_409F40(0x2000)) {
		nox_xxx_sendAllPlayerIDs_4DE270((int)v2);
	}
	if (nox_common_gameFlags_check_40A5C0(4096)) {
		for (k = nox_xxx_getFirstPlayerUnit_4DA7C0(); k; k = nox_xxx_getNextPlayerUnit_4DA7F0(k)) {
			if (*(uint32_t*)(*(uint32_t*)(*(uint32_t*)(k + 748) + 276) + 4792) == 1) {
				sub_4D9D20(v1, k);
			}
		}
	}
	if (nox_common_gameFlags_check_40A5C0(4096)) {
		sub_4D7A60(v1);
	}
	return *(uint32_t*)(v13 + 36);
}

//----- (004DE7C0) --------------------------------------------------------
void nox_script_event_playerLeave(nox_playerInfo* pl);
int sub_4FF990(unsigned int a1);
void nox_xxx_playerForceDisconnect_4DE7C0(int ind) {
	nox_playerInfo* plr = nox_common_playerInfoFromNum_417090(ind);
	nox_script_event_playerLeave(plr);
	if (sub_4D12A0(ind)) {
		sub_4D1250(ind);
	}
	if (plr->field_2068) {
		nox_player_team_t* v3 = sub_425A70(plr->field_2068);
		if (v3) {
			sub_425B60(v3, ind);
		}
	}
	int v4 = *(uint32_t*)((uint32_t)(plr->playerUnit) + 748);
	if (*(uint32_t*)(v4 + 280)) {
		nox_xxx_shopCancelSession_510DC0(*(uint32_t**)(v4 + 280));
	}
	*(uint32_t*)(v4 + 280) = 0;
	sub_510E20(plr->playerInd);
	sub_4FF990(1 << plr->playerInd);

#ifndef NOX_SERVER
	if (!nox_common_gameFlags_check_40A5C0(2))
#endif // NOX_SERVER
	{
		plr->active = 0;
	}

	char* pl = plr;
	sub_56F4F0((int*)pl + 1146);
	sub_56F4F0((int*)pl + 1148);
	sub_56F4F0((int*)pl + 1149);
	sub_56F4F0((int*)pl + 1150);
	sub_56F4F0((int*)pl + 1151);
	sub_56F4F0((int*)pl + 1152);
	sub_56F4F0((int*)pl + 1153);
	sub_56F4F0((int*)pl + 1154);
	sub_56F4F0((int*)pl + 1155);
	sub_56F4F0((int*)pl + 1156);
	sub_56F4F0((int*)pl + 1157);
	sub_56F4F0((int*)pl + 1158);
	sub_56F4F0((int*)pl + 1159);
	sub_56F4F0((int*)pl + 1147);
	sub_56F4F0((int*)pl + 1160);
	sub_56F4F0((int*)pl + 1161);

	char buf[3];
	buf[0] = 46;
	*(uint16_t*)(&buf[1]) = nox_xxx_netGetUnitCodeServ_578AC0(plr->playerUnit);
	nox_xxx_netSendPacket0_4E5420(ind | 0x80, buf, 3, 0, 0);
	nox_xxx_delayedDeleteObject_4E5CC0(plr->playerUnit);
	plr->playerUnit = 0;
	for (int i = nox_xxx_getFirstPlayerUnit_4DA7C0(); i; i = nox_xxx_getNextPlayerUnit_4DA7F0(i)) {
		int v7 = *(uint32_t*)(i + 748);
		*(uint8_t*)(ind + v7 + 452) = 0;
		*(uint32_t*)(v7 + 4 * ind + 324) = 0;
		*(uint8_t*)(ind + v7 + 484) = 0;
		*(uint8_t*)(ind + v7 + 516) = 0;
	}
	if (nox_xxx_gamePlayIsAnyPlayers_40A8A0()) {
		if (nox_common_gameFlags_check_40A5C0(1024) && !nox_xxx_serverIsClosing_446180() && sub_40A770() == 1) {
			sub_5095E0();
		}
	} else {
		sub_40A1F0(0);
		nox_xxx_playerForceSendLessons_416E50(1);
		nox_server_teamsResetYyy_417D00();
		sub_40A970();
	}
	sub_4E55F0(ind);
	nox_xxx_playerResetImportantCtr_4E4F40(ind);
	sub_4E4F30(ind);
	if (0) {
		sub_4161E0();
		sub_416690();
	}
	if (!nox_common_gameFlags_check_40A5C0(4096)) {
		return;
	}
	if (sub_4E9010() == 1) {
		nox_xxx_mapLoad_4D2450(sub_4E8E50());
	} else if (nox_server_questMaybeWarp_4E8F60()) {
		sub_4D60B0();
		sub_4D76E0(1);
		int v12 = nox_game_getQuestStage_4E3CC0();
		int v13 = nox_server_questNextStageThreshold_4D74F0(v12);
		nox_game_setQuestStage_4E3CD0(v13 - 1);
		nox_xxx_mapLoad_4D2450(sub_4E8E50());
	} else {
		char* result = nox_xxx_getFirstPlayerUnit_4DA7C0();
		if (result) {
			while (!*(uint32_t*)(*((uint32_t*)result + 187) + 312)) {
				result = (char*)nox_xxx_getNextPlayerUnit_4DA7F0((int)result);
				if (!result) {
					return;
				}
			}
			result = (char*)sub_4E8E60();
		}
	}
}

//----- (004DF020) --------------------------------------------------------
char* sub_4DF020() {
	char* result;      // eax
	int v1;            // ecx
	unsigned char* v2; // edi
	char* v3;          // esi
	bool v4;           // zf
	char* i;           // esi
	char v6[60];       // [esp+8h] [ebp-3Ch]

	result = sub_459AA0((int)v6);
	v1 = 29;
	v2 = getMemAt(0x5D4594, 1563214);
	v3 = v6;
	v4 = 1;
	do {
		if (!v1) {
			break;
		}
		v4 = *(uint16_t*)v3 == *(uint16_t*)v2;
		v3 += 2;
		v2 += 2;
		--v1;
	} while (v4);
	if (!v4) {
		result = nox_common_playerInfoGetFirst_416EA0();
		for (i = result; result; i = result) {
			if (i[2064] != 31) {
				nox_xxx_netGuiGameSettings_4DD9B0(1, v6, (unsigned char)i[2064]);
			}
			result = nox_common_playerInfoGetNext_416EE0((int)i);
		}
		memcpy(getMemAt(0x5D4594, 1563214), v6, 0x38u);
		*getMemU16Ptr(0x5D4594, 1563270) = *(uint16_t*)&v6[56];
	}
	return result;
}

//----- (004DF3C0) --------------------------------------------------------
void sub_4DF3C0(nox_playerInfo* pl) {
	int a1 = pl;
	int v1;   // edi
	char* v2; // eax
	char* v3; // ebx
	char* v4; // ebx
	char* v5; // esi
	int v6;   // ebx
	int v7;   // eax
	int v8;   // esi
	int v9;   // ebx

	v1 = *(uint32_t*)(a1 + 2056);
	v2 = sub_416640();
	v3 = v2;
	if (!v1) {
		return;
	}
	if (!sub_40A740() && !nox_common_gameFlags_check_40A5C0(0x8000)) {
		uint8_t v2b = nox_xxx_getTeamCounter_417DD0();
		if (v2b) {
			v2 = sub_4189D0();
			v4 = v2;
			if (v2) {
				v2 = (char*)nox_xxx_servObjectHasTeam_419130(v1 + 48);
				if (!v2) {
					nox_xxx_createAtImpl_4191D0(v4[57], v1 + 48, 1, *(uint32_t*)(v1 + 36), 1);
				}
			}
		}
		return;
	}
	v2 = *(char**)(a1 + 2068);
	if (!v2) {
		return;
	}
	v5 = nox_server_teamByXxx_418AE0(*(uint32_t*)(a1 + 2068));
	if (v5) {
		v6 = v1 + 48;
		v7 = nox_xxx_servObjectHasTeam_419130(v1 + 48);
	} else {
		v8 = (unsigned char)v3[52];
		if ((nox_common_gameFlags_check_40A5C0(96) ||
			 nox_common_gameFlags_check_40A5C0(16) && nox_xxx_CheckGameplayFlags_417DA0(4)) &&
			v8 > 2) {
			v8 = 2;
		}
		v2 = (char*)(unsigned char)sub_417DE0();
		if ((int)v2 >= v8) {
			return;
		}
		if (!nox_common_gameFlags_check_40A5C0(96) ||
			(v9 = (unsigned char)sub_417DE0(), v2 = (char*)sub_417DC0(), v9 < (int)v2)) {
			v2 = sub_418A10();
			v5 = v2;
			if (!v2) {
				return;
			}
			sub_418800((wchar2_t*)v2, (wchar2_t*)(a1 + 2072), 0);
			sub_418830((int)v5, *(uint32_t*)(a1 + 2068));
			sub_4184D0((wchar2_t*)v5);
			v6 = v1 + 48;
			v7 = nox_xxx_servObjectHasTeam_419130(v1 + 48);
		} else {
			return;
		}
	}
	if (v7) {
		sub_4196D0(v6, (int)v5, *(uint32_t*)(v1 + 36), 0);
	} else {
		nox_xxx_createAtImpl_4191D0(v5[57], v6, 1, *(uint32_t*)(v1 + 36), 0);
	}
	return;
}

//----- (004E01D0) --------------------------------------------------------
void nox_xxx_effectRegeneration_4E01D0(int a1, int a2) {
	uint32_t* v2;      // esi
	unsigned short v3; // di
	unsigned int v4;   // edi
	int v5;            // eax

	if (a2) {
		v2 = *(uint32_t**)(a2 + 492);
		if (v2) {
			if (v2[139]) {
				if ((unsigned int)(gameFrame() - v2[134]) >= (int)gameFPS() && !(v2[4] & 0x8020)) {
					v3 = nox_xxx_unitGetMaxHP_4EE7A0(*(uint32_t*)(a2 + 492));
					if ((unsigned short)nox_xxx_unitGetHP_4EE780((int)v2) < v3) {
						v4 = *(uint32_t*)(a1 + 108);
						if (*(uint32_t*)(a2 + 8) & 0x2000000) {
							v5 = nox_xxx_unitArmorInventoryEquipFlags_415C70(a2);
							if (v5 & 0x4000) {
								v4 /= 3u;
							}
						}
						if (!(gameFrame() %
							  (v4 * gameFPS() / (unsigned short)nox_xxx_unitGetMaxHP_4EE7A0((int)v2)))) {
							nox_xxx_unitAdjustHP_4EE460((int)v2, 1);
						}
					}
				}
			}
		}
	}
}

//----- (004E04D0) --------------------------------------------------------
void nox_xxx_stunEffect_4E04D0(int a1, int a2, int a3, int a4) {
	int v4;    // esi
	int v5;    // ecx
	int v6;    // eax
	int v8;    // eax
	int v9[3]; // [esp+4h] [ebp-Ch]

	v4 = a4;
	if (*(uint8_t*)(a4 + 8) & 6) {
		v5 = *(uint32_t*)(a4 + 60);
		v9[1] = *(uint32_t*)(a4 + 56);
		v6 = *(uint32_t*)(a1 + 60);
		v9[2] = v5;
		v9[0] = a4;
		nox_xxx_castStun_52C2C0(74, a3, a3, a3, v9, v6);
		if (*(uint8_t*)(v4 + 8) & 4) {
			v8 = *(uint32_t*)(v4 + 748);
			a4 = 0;
			nox_xxx_netInformTextMsg_4DA0F0(*(unsigned char*)(*(uint32_t*)(v8 + 276) + 2064), 13, &a4);
		}
	}
}

//----- (004E0670) --------------------------------------------------------
void nox_xxx_confuseEffect_4E0670(int a1, int a2, int a3, int a4) {
	int v4;    // esi
	int v5;    // ecx
	int v6;    // eax
	int v8;    // eax
	int v9[3]; // [esp+4h] [ebp-Ch]

	v4 = a4;
	if (*(uint8_t*)(a4 + 8) & 6) {
		v5 = *(uint32_t*)(a4 + 60);
		v9[1] = *(uint32_t*)(a4 + 56);
		v6 = *(uint32_t*)(a1 + 60);
		v9[2] = v5;
		v9[0] = a4;
		nox_xxx_castConfuse_52C1E0(12, a3, a3, a3, v9, v6);
		if (*(uint8_t*)(v4 + 8) & 4) {
			v8 = *(uint32_t*)(v4 + 748);
			a4 = 1;
			nox_xxx_netInformTextMsg_4DA0F0(*(unsigned char*)(*(uint32_t*)(v8 + 276) + 2064), 13, &a4);
		}
	}
}

//----- (004E06F0) --------------------------------------------------------
void nox_xxx_lightngEffect_4E06F0(int a1, int a2, int a3, int a4) {
	if (a4) {
		(*(void (**)(int, int, int, uint32_t, int))(a4 + 716))(a4, a3, a2, (long long)*(float*)(a1 + 56), 9);
		nox_xxx_netSendPointFx_522FF0(129, (float2*)(a4 + 56));
		nox_xxx_aud_501960(225, a4, 0, 0);
	}
}

//----- (004E0740) --------------------------------------------------------
void nox_xxx_drainMEffect_4E0740(int a1, int a2, int a3, int a4, int* a5) {
	int v5;            // edi
	unsigned short v6; // ax
	short v7;          // si

	if (a3 && a4 && *(uint8_t*)(a4 + 8) & 6) {
		v5 = (long long)(*(float*)(a1 + 68) * (double)*a5);
		if (!v5) {
			v5 = 1;
		}
		v6 = nox_xxx_unitGetOldMana_4EEC80(a4);
		v7 = v6;
		if (v6 < v5) {
			nox_xxx_playerManaSub_4EEBF0(a4, v6);
			nox_xxx_playerManaAdd_4EEB80(a3, v7);
		} else {
			nox_xxx_playerManaSub_4EEBF0(a4, v5);
			nox_xxx_playerManaAdd_4EEB80(a3, v5);
		}
	}
}

//----- (004E07C0) --------------------------------------------------------
void nox_xxx_vampirismEffect_4E07C0(int a1, int a2, int a3, int a4, int* a5) {
	int v5; // eax
	int v6; // esi
	int v7; // eax

	if (a3) {
		if (a4) {
			v5 = *(uint32_t*)(a4 + 8);
			if (v5 & 6) {
				if (!(v5 & 2) || !(*(uint8_t*)(a4 + 12) & 0x40)) {
					v6 = (long long)((double)*a5 * *(float*)(a1 + 68));
					if (!v6) {
						v6 = 1;
					}
					v7 = (unsigned short)nox_xxx_unitGetHP_4EE780(a4);
					if (v7 < v6) {
						nox_xxx_unitAdjustHP_4EE460(a3, v7);
					} else {
						nox_xxx_unitAdjustHP_4EE460(a3, v6);
					}
				}
			}
		}
	}
}

//----- (004E0850) --------------------------------------------------------
void nox_xxx_poisonEffect_4E0850(int a1, int a2, int a3, int a4) {
	int v4; // esi
	int v5; // eax

	v4 = a4;
	if ((!(*(uint8_t*)(a4 + 8) & 4) || *(uint8_t*)(*(uint32_t*)(a4 + 748) + 88) != 16 ||
		 !(nox_server_testTwoPointsAndDirection_4E6E50((float2*)(a4 + 56), *(short*)(a4 + 124), (float2*)(a3 + 56)) &
		   1)) &&
		*(uint8_t*)(v4 + 8) & 6 && nox_xxx_activatePoison_4EE7E0(v4, 1, *(uint32_t*)(a1 + 72))) {
		if (*(uint8_t*)(v4 + 8) & 4) {
			v5 = *(uint32_t*)(v4 + 748);
			a4 = 2;
			nox_xxx_netInformTextMsg_4DA0F0(*(unsigned char*)(*(uint32_t*)(v5 + 276) + 2064), 13, &a4);
		}
	}
}

//----- (004E08E0) --------------------------------------------------------
void nox_xxx_sympathyEffect_4E08E0(int a1, int a2, int a3, int a4, int* a5) {
	int v5;    // edi
	int v6;    // esi
	int v7;    // eax
	int v8;    // [esp-8h] [ebp-Ch]
	int v9;    // [esp+10h] [ebp+Ch]
	float v10; // [esp+14h] [ebp+10h]

	v5 = a3;
	if (a3 && a4 && *(uint8_t*)(a4 + 8) & 6) {
		v8 = a4;
		v10 = *(float*)(a1 + 68);
		v6 = *a5;
		v9 = *a5;
		v7 = (unsigned short)nox_xxx_unitGetHP_4EE780(v8);
		if (v7 < v6) {
			v9 = v7;
		}
		nox_xxx_unitDamageClear_4EE5E0(v5, (long long)((double)v9 * v10));
	}
}

// 4E0950: using guessed type void nullsub_22();

//----- (004E0B30) --------------------------------------------------------
int nox_xxx_damageDefaultProc_4E0B30(int a1, int a2, int a3, int a4, int a5) {
	int v6;                // edi
	int v7;                // eax
	int v8;                // eax
	int v9;                // eax
	int v10;               // edi
	int v11;               // eax
	int v12;               // ebp
	int v13;               // eax
	int v14;               // eax
	int v15;               // ebp
	double v16;            // st7
	double v17;            // st7
	int v18;               // eax
	int v19;               // ebx
	int v20;               // eax
	int v21;               // edx
	int v22;               // eax
	char v23;              // al
	uint32_t* v24;         // eax
	int v25;               // edx
	int v26;               // ecx
	int v27;               // eax
	int v28;               // eax
	void (*v29)(int, int); // eax
	unsigned char v30;     // al
	double v31;            // st7
	unsigned short v32;    // bp
	int v33;               // eax
	float v34;             // ecx
	int v35;               // eax
	float v36;             // edx
	char v37;              // al
	int v38;               // ebp
	int v39;               // eax
	int v40;               // eax
	float v41;             // [esp+0h] [ebp-28h]
	float v42;             // [esp+4h] [ebp-24h]
	float v43;             // [esp+4h] [ebp-24h]
	float v44;             // [esp+4h] [ebp-24h]
	int v45[4];            // [esp+18h] [ebp-10h]
	float v46;             // [esp+30h] [ebp+8h]
	float v47;             // [esp+30h] [ebp+8h]

	if (!a1) {
		return 1;
	}
	if (nox_xxx_testUnitBuffs_4FF350(a1, 23)) {
		if (!((unsigned char)gameFrame() & 3)) {
			nox_xxx_aud_501960(71, a1, 0, 0);
			return 1;
		}
		return 1;
	}
	v6 = a5;
	if (*(uint8_t*)(a1 + 8) & 2) {
		v7 = *(uint32_t*)(a1 + 748);
		*(uint32_t*)(v7 + 2188) = 0;
		if (v6 == 1 || v6 == 12 || v6 == 7 || v6 == 14 || v6 == 6) {
			*(uint32_t*)(v7 + 1440) |= 0x80000u;
		}
	}
	v8 = *(uint32_t*)(a1 + 16);
	if ((v8 & 0x8000) != 0) {
		if (!nox_xxx_unitIsZombie_534A40(a1)) {
			return 1;
		}
		v9 = a3;
		if (!a3) {
			v9 = a2;
		}
		*(uint32_t*)(a1 + 520) = v9;
		*(uint32_t*)(a1 + 524) = v6;
		*(uint32_t*)(a1 + 536) = gameFrame();
		return 1;
	}
	v10 = a2;
	if (!nox_xxx_CheckGameplayFlags_417DA0(1)) {
		v11 = nox_xxx_findParentChainPlayer_4EC580(a2);
		v12 = v11;
		if (v11) {
			if (*(uint8_t*)(v11 + 8) & 6 && !nox_xxx_unitIsEnemyTo_5330C0(a1, v11) &&
				(a1 != v12 || nox_common_gameFlags_check_40A5C0(4096))) {
				return 1;
			}
		}
	}
	if (a2 && a3 && !nox_xxx_unitIsEnemyTo_5330C0(a1, a2) && *(uint8_t*)(a1 + 8) & 6 &&
			sub_4E1400(a2, (uint32_t*)a3) && !sub_4E1470(a3) ||
		*(uint8_t*)(a1 + 16) & 2) {
		return 1;
	}
	if (a2) {
		if (nox_xxx_testUnitBuffs_4FF350(a1, 22)) {
			if (*(uint8_t*)(a2 + 8) & 6) {
				if (a3) {
					if (sub_4E1400(a2, (uint32_t*)a3)) {
						nox_xxx_aud_501960(135, a2, 0, 0);
						nox_xxx_spellBuffOff_4FF5B0(a1, 22);
						v41 = nox_xxx_gamedataGetFloatTable_419D70("ShockDamage", 4);
						v13 = nox_float2int(v41);
						(*(void (**)(int, int, uint32_t, int, int))(a2 + 716))(a2, a1, 0, v13, 9);
						if (*(uint8_t*)(a2 + 8) & 4) {
							nox_xxx_playerSetState_4FA020((uint32_t*)a2, 23);
						}
					}
				}
			}
		}
	}
	if (*(uint8_t*)(a1 + 8) & 2) {
		v14 = *(uint32_t*)(a1 + 12);
		v15 = a5;
		if (v14 & 0x200 && a5 == 5) {
			return 1;
		}
		if (v14 & 0x400) {
			if (a5 == 1 || a5 == 12) {
				return 1;
			}
			if (a5 == 7) {
				a4 /= 2;
				goto LABEL_53;
			}
		} else if (v14 & 0x800) {
			if (a5 == 9) {
				return 1;
			}
			if (a5 == 17) {
				return 1;
			}
		}
	} else {
		v15 = a5;
	}
	if (v15 != 1 && v15 != 12 && v15 != 7) {
		goto LABEL_58;
	}
LABEL_53:
	v16 = nox_xxx_checkFireProtect_4DFE40((uint32_t*)a1);
	if (v16 != 0.0 && !((unsigned char)gameFrame() & 3)) {
		nox_xxx_aud_501960(104, a1, 0, 0);
	}
	v46 = v16;
	v42 = (1.0 - v46) * (double)a4;
	a4 = nox_float2int(v42);
	if (!a4) {
		a4 = 1;
	}
LABEL_58:
	if (v15 == 9 || v15 == 17) {
		v17 = nox_xxx_checkElectrProtect_4DFF40((uint32_t*)a1);
		if (v17 != 0.0 && !((unsigned char)gameFrame() & 3)) {
			nox_xxx_aud_501960(108, a1, 0, 0);
		}
		v47 = v17;
		v43 = (1.0 - v47) * (double)a4;
		a4 = nox_float2int(v43);
		if (!a4) {
			a4 = 1;
		}
		v18 = *(uint32_t*)(a1 + 8);
		if (v18 & 4) {
			*(uint16_t*)(*(uint32_t*)(a1 + 748) + 160) = 2;
		} else if (v18 & 2 && *(uint8_t*)(a1 + 12) & 0x10) {
			*(uint8_t*)(*(uint32_t*)(a1 + 748) + 2094) = 2;
		}
	}
	if (!v10) {
		*(uint32_t*)(a1 + 528) = 0;
		*(uint32_t*)(a1 + 532) = 0;
		if (v15 == 12) {
			nox_xxx_spellBuffOff_4FF5B0(a1, 0);
		}
		v19 = a3;
		goto LABEL_87;
	}
	v19 = a3;
	if (a3) {
		if (*(uint32_t*)(a3 + 8) & 0x1001000) {
			*(uint32_t*)(a1 + 528) = *(uint32_t*)(v10 + 72);
			*(uint32_t*)(a1 + 532) = *(uint32_t*)(v10 + 76);
		} else {
			*(uint32_t*)(a1 + 528) = *(uint32_t*)(a3 + 72);
			*(uint32_t*)(a1 + 532) = *(uint32_t*)(a3 + 76);
		}
		if (a3 == v10 || !(*(uint8_t*)(a1 + 8) & 2)) {
			goto LABEL_83;
		}
		v20 = *(uint32_t*)(a1 + 748);
		HIWORD(v21) = 0;
		*(uint32_t*)(v20 + 2188) = 1;
		LOWORD(v21) = *(uint16_t*)(a3 + 4);
	} else {
		*(uint32_t*)(a1 + 528) = *(uint32_t*)(v10 + 72);
		*(uint32_t*)(a1 + 532) = *(uint32_t*)(v10 + 76);
		if (v15 != 10 && v15 != 2 || !(*(uint8_t*)(a1 + 8) & 2)) {
			goto LABEL_83;
		}
		v20 = *(uint32_t*)(a1 + 748);
		HIWORD(v21) = 0;
		*(uint32_t*)(v20 + 2188) = 1;
		LOWORD(v21) = *(uint16_t*)(v10 + 4);
	}
	*(uint32_t*)(v20 + 2184) = v21;
LABEL_83:
	nox_xxx_spellBuffOff_4FF5B0(a1, 0);
LABEL_87:
	v22 = *(uint32_t*)(a1 + 8);
	if (v22 & 4 || v22 & 2 && *(uint8_t*)(a1 + 12) & 0x10) {
		nox_xxx_itemApplyDefendEffect2_4E1320(a1, v10, v19, &a4, v15);
	}
	if (v19) {
		*(uint32_t*)(a1 + 520) = v19;
	} else {
		*(uint32_t*)(a1 + 520) = v10;
	}
	v23 = *(uint8_t*)(a1 + 8);
	*(uint32_t*)(a1 + 524) = v15;
	*(uint32_t*)(a1 + 536) = gameFrame();
	if (v23 & 2) {
		v24 = *(uint32_t**)(a1 + 748);
		v25 = v24[360];
		v26 = v24[547];
		BYTE1(v25) |= 2u;
		v24[360] = v25;
		if (!v26) {
			v24[547] = 2;
			v24[546] = v15;
		}
	}
	if (v19 && *(uint32_t*)(v19 + 8) & 0x1001000) {
		nox_xxx_itemApplyPreDamageEffect_4E13B0(a1, v10, v19, (int)&a4);
	}
	if (a1 != v19 || !(*(uint32_t*)(a1 + 8) & 0x1001000)) {
		if (!v10 || !(*(uint8_t*)(v10 + 8) & 2) || !*(uint32_t*)(v10 + 748) ||
			(v27 = nox_xxx_monsterGetSoundSet_424300(v10)) == 0 ||
			(v28 = *(uint32_t*)(v27 + 32)) == 0 || nox_xxx_getSevenDwords3_501940(v28) <= 0) {
			v29 = *(void (**)(int, int))(a1 + 720);
			if (v29) {
				if (v19) {
					v29(a1, v19);
				} else {
					v29(a1, v10);
				}
			} else if (v19) {
				nox_xxx_soundDefaultDamageSound_532E20(a1, v19);
			} else {
				nox_xxx_soundDefaultDamageSound_532E20(a1, v10);
			}
		}
	}
	if (v10 && *(uint8_t*)(a1 + 8) & 6 && nox_xxx_testUnitBuffs_4FF350(v10, 13)) {
		nox_xxx_aud_501960(163, a3, 0, 0);
		v30 = nox_xxx_buffGetPower_4FF570(v10, 13);
		v31 = nox_xxx_gamedataGetFloatTable_419D70("VampirismCoeff", (unsigned int)v30 - 1);
		v44 = v31 * (double)a4;
		v32 = nox_float2int(v44);
		if (v32 < 1u) {
			v32 = 1;
		}
		nox_xxx_unitAdjustHP_4EE460(v10, v32);
		v45[0] = nox_float2int(*(float*)(v10 + 56));
		v33 = nox_float2int(*(float*)(v10 + 60));
		v34 = *(float*)(a1 + 56);
		v45[1] = v33;
		v35 = nox_float2int(v34);
		v36 = *(float*)(a1 + 60);
		v45[2] = v35;
		v45[3] = nox_float2int(v36);
		nox_xxx_netSendVampFx_523270(162, (short*)v45, v32);
	}
	nox_xxx_gameballOnPlayerDamage_4E1230(v10, a1, a4);
	if (*(uint8_t*)(a1 + 8) & 4) {
		if (a4 >= 20) {
			v37 = *(uint8_t*)(*(uint32_t*)(a1 + 748) + 88);
			if (v37 != 1 && v37 != 15) {
				nox_xxx_playerSetState_4FA020((uint32_t*)a1, 30);
			}
		}
	}
	if (nox_common_gameFlags_check_40A5C0(6144)) {
		sub_4FB050(v10, a1, &a4);
	}
	if (!v10) {
		goto LABEL_137;
	}
	if (*(uint8_t*)(v10 + 8) & 2) {
		v38 = v10;
	} else {
		v39 = *(uint32_t*)(v10 + 508);
		if (!v39 || !(*(uint8_t*)(v39 + 8) & 2)) {
			goto LABEL_137;
		}
		v38 = *(uint32_t*)(v10 + 508);
	}
	if (v38 && nox_xxx_unitIsEnemyTo_5330C0(a1, v38)) {
		sub_532880(v38);
	}
LABEL_137:
	if (nox_xxx_testUnitBuffs_4FF350(a1, 26) && a5 != 5) {
		v40 = a3;
		if (!a3) {
			v40 = v10;
		}
		if (a5 != 15 || v10 != a1) {
			nox_xxx_unitShieldReduceDamage_52F710(a1, &a4, a5, v40);
		}
		if (!a4) {
			return 0;
		}
	}
	nox_xxx_unitDamageClear_4EE5E0(a1, a4);
	return 1;
}

//----- (004E1230) --------------------------------------------------------
void nox_xxx_gameballOnPlayerDamage_4E1230(int a1, int a2, int a3) {
	int v3;   // eax
	int v4;   // esi
	char* v5; // eax

	if (*(uint8_t*)(a2 + 8) & 4 && a3 >= 30) {
		v3 = *getMemU32Ptr(0x5D4594, 1563316);
		if (!*getMemU32Ptr(0x5D4594, 1563316)) {
			v3 = nox_xxx_getNameId_4E3AA0("GameBall");
			*getMemU32Ptr(0x5D4594, 1563316) = v3;
		}
		v4 = *(uint32_t*)(a2 + 516);
		if (v4) {
			while (*(unsigned short*)(v4 + 4) != v3) {
				v4 = *(uint32_t*)(v4 + 512);
				if (!v4) {
					return;
				}
			}
			*(uint32_t*)(v4 + 16) &= 0xFFFFFFBF;
			nox_xxx_objectApplyForce_52DF80(a2 + 56, v4, 30.0);
			nox_xxx_unitClearOwner_4EC300(v4);
			sub_4EB9B0(v4, a2);
			if (nox_xxx_servObjectHasTeam_419130(v4 + 48)) {
				v5 = nox_xxx_getTeamByID_418AB0(*(unsigned char*)(a1 + 52));
				if (v5) {
					sub_4196D0(v4 + 48, (int)v5, *(uint32_t*)(v4 + 36), 0);
				}
			} else {
				nox_xxx_createAtImpl_4191D0(*(uint8_t*)(a1 + 52), v4 + 48, 1, *(uint32_t*)(v4 + 36), 0);
			}
			nox_xxx_aud_501960(926, a2, 0, 0);
		}
	}
}

//----- (004E14B0) --------------------------------------------------------
int sub_4E14B0(int a1, int a2, int a3, int a4, int a5) {
	int result; // eax

	if (a1 && *(uint32_t*)(a1 + 8) & 0x1001000 && (*(uint32_t*)(a1 + 492) || a5 == 12)) {
		result = nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, a4, a5);
	} else {
		result = 0;
	}
	return result;
}

//----- (004E1500) --------------------------------------------------------
int nox_xxx_damageArmor_4E1500(int a1, int a2, int a3, int a4, int a5) {
	int v5;     // eax
	int result; // eax

	if (*(uint32_t*)(a1 + 8) & 0x2000000 && (*(uint32_t*)(a1 + 492) || a5 == 12) &&
		(a5 != 2 || !(*(uint8_t*)(a1 + 24) & 0x10) ? (v5 = a4) : (v5 = 2 * a4), v5)) {
		result = nox_xxx_damageDefaultProc_4E0B30(a1, a2, a3, v5, a5);
	} else {
		result = 0;
	}
	return result;
}
