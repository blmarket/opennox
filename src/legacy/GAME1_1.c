#include <math.h>
#include <time.h>

// For htonl
#ifdef _WIN32
#include <winsock.h>
#else
#include <arpa/inet.h>
#endif

#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME5_2.h"
#include "common__system__team.h"
#include "server__ability__ability.h"
#include "server__magic__plyrgide.h"
#include "server__magic__plyrspel.h"
#include "server__system__server.h"

#include "client__gui__guiinv.h"
#include "client__gui__guijourn.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__servopts__playrlst.h"
#include "common__binfile.h"
#include "common__crypt.h"
#include "common__log.h"
#include "common__random.h"
#include "operators.h"

#include "client__gui__guibook.h"

#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__magic__speltree.h"
#include "server__script__builtin.h"
#include "server__script__script.h"

extern uint32_t dword_5d4594_739392;
extern uint32_t dword_5d4594_527988;
extern uint32_t dword_5d4594_529332;
extern uint32_t dword_5d4594_600116;
extern uint32_t dword_5d4594_528264;
extern uint32_t dword_5d4594_599496;
extern uint32_t dword_5d4594_528260;
extern uint32_t dword_5d4594_531652;
extern uint32_t dword_587000_66116;
extern uint32_t dword_5d4594_529336;
extern uint32_t dword_5d4594_531656;
extern uint32_t dword_5d4594_588068;
extern uint32_t dword_5d4594_608316;
extern uint32_t dword_5d4594_588084;
extern uint32_t dword_5d4594_588120;
extern uint32_t dword_5d4594_528252;
extern uint32_t dword_587000_60044;
extern uint32_t dword_5d4594_531648;
extern uint32_t nox_xxx_polygonNextAngle_587000_60356;
extern uint32_t dword_5d4594_528256;
extern uint32_t dword_5d4594_534808;
extern uint32_t dword_5d4594_529340;
extern uint32_t nox_xxx_polygonNextIdx_587000_60352;
extern uint32_t dword_5d4594_2660652;
extern uint32_t dword_5d4594_529316;
extern uint32_t nox_player_netCode_85319C;
extern obj_5D4594_2650668_t** ptr_5D4594_2650668;
extern int ptr_5D4594_2650668_cap;

typedef struct table_55816_t {
	const char* name;
	unsigned int ind;
	int (*fnc)(int, int);
} table_55816_t;

table_55816_t table_55816[] = {
    {"Attrib Data", 0x2, &sub_41A590},     {"Status Data", 0x3, &sub_41AA30},    {"Inventory Data", 0x4, &sub_41AC30},
    {"FieldGuide Data", 0x8, &nox_xxx_guiFieldbook_41B420}, {"Spellbook Data", 0x5, &nox_xxx_guiSpellbook_41B660}, {"Enchantment Data", 0x6, &nox_xxx_guiEnchantment_41B9C0},
    {"Journal Data", 0x9, &sub_41BEC0},    {"Game Data", 0xa, &sub_41C080},      {"PAD_DATA", 0xb, &sub_41C200},
    {0},
};
int table_55816_cnt = sizeof(table_55816) / sizeof(table_55816_t) - 1;

//----- (0041B9C0) --------------------------------------------------------
void nox_xxx_spellCastByPlayer_4FEEF0();
int nox_xxx_guiEnchantment_41B9C0(void* a1p, void* a2p) {
	uint32_t* a1 = a1p;
	int a2 = a2p;
	int result;    // eax
	int i;         // ebp
	char* v3;      // ebx
	int v4;        // eax
	int v5;        // ebp
	int v6;        // edi
	int v7;        // ecx
	int v8;        // eax
	short v9;      // ax
	int v10;       // eax
	int j;         // edi
	int k;         // edi
	int v13;       // [esp-8h] [ebp-140h]
	char v14;      // [esp+Dh] [ebp-12Bh]
	char v15;      // [esp+Eh] [ebp-12Ah]
	char v16;      // [esp+Fh] [ebp-129h]
	int v17;       // [esp+10h] [ebp-128h]
	int v18;       // [esp+14h] [ebp-124h]
	int v19;       // [esp+18h] [ebp-120h]
	int v20;       // [esp+1Ch] [ebp-11Ch]
	int v21;       // [esp+20h] [ebp-118h]
	int v22;       // [esp+24h] [ebp-114h]
	int v23;       // [esp+28h] [ebp-110h]
	int v24[3];    // [esp+2Ch] [ebp-10Ch]
	char v27[256]; // [esp+38h] [ebp-100h]

	v19 = a1[187];
	v16 = 1;
	v18 = 5;
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v18, 2u);
	if ((short)v18 > 5) {
		return 0;
	}
	if (nox_crypt_IsReadOnly() == 1 && nox_common_gameFlags_check_40A5C0(2048)) {
		nox_xxx_spellCastByPlayer_4FEEF0();
		sub_4FE8A0(0);
	}
	if (nox_common_gameFlags_check_40A5C0(0x2000)) {
		v16 = 0;
	}
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v16, 1u);
	if (v16) {
		result = nox_common_gameFlags_check_40A5C0(2048);
		if (!result) {
			return result;
		}
		if (nox_crypt_IsReadOnly()) {
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v22, 1u);
			v5 = 0;
			if ((uint8_t)v22) {
				do {
					nox_xxx_fileReadWrite_426AC0_file3_fread(&v20, 1u);
					nox_xxx_fileReadWrite_426AC0_file3_fread(v27, (unsigned char)v20);
					v27[(unsigned char)v20] = 0;
					v6 = nox_xxx_enchantByName_424880(v27);
					nox_xxx_fileReadWrite_426AC0_file3_fread(&v17, 2u);
					LOBYTE(v21) = 2;
					if ((short)v18 >= 2) {
						nox_xxx_fileReadWrite_426AC0_file3_fread(&v21, 1u);
					}
					v7 = a1[15];
					v24[1] = a1[14];
					v13 = (unsigned char)v21;
					v24[0] = a1;
					v24[2] = v7;
					v8 = nox_xxx_getEnchantSpell_424920(v6);
					nox_xxx_spellAccept_4FD400(v8, (int)a1, a1, (int)a1, (int*)&v24, v13);
					v9 = v17;
					if (!(uint16_t)v17) {
						v9 = (uint16_t)gameFPS();
						v17 = gameFPS();
					}
					*((uint16_t*)a1 + v6 + 172) = v9;
					if (v6 == 26 && (short)v18 >= 3) {
						nox_xxx_fileReadWrite_426AC0_file3_fread(&v23, 4u);
						v10 = sub_4FF2D0(51, (int)a1);
						if (v10) {
							*(uint32_t*)(v10 + 72) = v23;
						}
					}
					++v5;
				} while (v5 < (unsigned char)v22);
			}
		} else {
			LOBYTE(v22) = sub_424CB0((int)a1);
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v22, 1u);
			for (i = sub_424D00(); i != -1; i = sub_424D20(i)) {
				if (nox_xxx_testUnitBuffs_4FF350((int)a1, i)) {
					v3 = nox_xxx_getEnchantName_4248F0(i);
					LOBYTE(v20) = strlen(v3);
					nox_xxx_fileReadWrite_426AC0_file3_fread(&v20, 1u);
					nox_xxx_fileReadWrite_426AC0_file3_fread(v3, (unsigned char)v20);
					nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)a1 + 2 * i + 344, 2u);
					LOBYTE(v21) = nox_xxx_buffGetPower_4FF570((int)a1, i);
					nox_xxx_fileReadWrite_426AC0_file3_fread(&v21, 1u);
					if (i == 26) {
						v4 = sub_4FF2D0(51, (int)a1);
						if (v4) {
							v17 = *(uint32_t*)(v4 + 72);
						} else {
							v17 = 100;
						}
						nox_xxx_fileReadWrite_426AC0_file3_fread(&v17, 4u);
					}
				}
			}
		}
		if ((short)v18 >= 5 && !*(uint8_t*)(*(uint32_t*)(v19 + 276) + 2251)) {
			v14 = nox_common_playerIsAbilityActive_4FC250((int)a1, 1);
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v14, 1u);
			if (nox_crypt_IsReadOnly() == 1 && v14 == 1) {
				sub_4FC670(1);
			}
			v15 = nox_common_playerIsAbilityActive_4FC250((int)a1, 4);
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v15, 1u);
			v23 = sub_4FC030((int)a1, 4);
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v23, 4u);
			if (nox_crypt_IsReadOnly() == 1 && v15 == 1) {
				nox_xxx_playerExecuteAbil_4FBB70((int)a1, 4);
				sub_4FC070((int)a1, 4, v23);
			}
			for (j = 2 - (v14 != 1); j < 6; ++j) {
				v17 = sub_4FBE60((int)a1, j);
				nox_xxx_fileReadWrite_426AC0_file3_fread(&v17, 4u);
				if (nox_crypt_IsReadOnly() == 1) {
					sub_4FBEA0((int)a1, j, v17);
					if (v17) {
						nox_xxx_netAbilRepotState_4D8100((int)a1, j, 0);
					}
				}
			}
		}
	}
	if ((uint16_t)v18 == 4 && !*(uint8_t*)(*(uint32_t*)(v19 + 276) + 2251)) {
		v14 = nox_common_playerIsAbilityActive_4FC250((int)a1, 1);
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v14, 1u);
		if (nox_crypt_IsReadOnly() == 1 && v14 == 1) {
			sub_4FC670(1);
		}
		v15 = nox_common_playerIsAbilityActive_4FC250((int)a1, 4);
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v15, 1u);
		v19 = sub_4FC030((int)a1, 4);
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v19, 4u);
		if (nox_crypt_IsReadOnly() == 1 && v15 == 1) {
			nox_xxx_playerExecuteAbil_4FBB70((int)a1, 4);
			sub_4FC070((int)a1, 4, v19);
		}
		for (k = 2 - (v14 != 1); k < 6; ++k) {
			v17 = sub_4FBE60((int)a1, k);
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v17, 4u);
			if (nox_crypt_IsReadOnly() == 1) {
				sub_4FBEA0((int)a1, k, v17);
				if (v17) {
					nox_xxx_netAbilRepotState_4D8100((int)a1, k, 0);
				}
			}
		}
	}
	return 1;
}
// 41B9C0: using guessed type char var_100[256];

//----- (0041BEC0) --------------------------------------------------------
int sub_41BEC0(void* a1p, void* a2p) {
	int a1 = a1p;
	int a2 = a2p;
	int v1;       // edi
	int v2;       // esi
	int result;   // eax
	int i;        // eax
	int v5;       // esi
	int v6;       // esi
	int j;        // eax
	int v8;       // [esp+Ch] [ebp-50h]
	int v9;       // [esp+10h] [ebp-4Ch]
	int v10;      // [esp+14h] [ebp-48h]
	int v11;      // [esp+18h] [ebp-44h]
	char v12[64]; // [esp+1Ch] [ebp-40h]

	v1 = a1;
	v2 = *(uint32_t*)(*(uint32_t*)(a1 + 748) + 276);
	LOBYTE(a1) = 1;
	v10 = 1;
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v10, 2u);
	if ((short)v10 > 1) {
		return 0;
	}
	if (nox_common_gameFlags_check_40A5C0(0x2000)) {
		LOBYTE(a1) = 0;
	}
	nox_xxx_fileReadWrite_426AC0_file3_fread(&a1, 1u);
	if (!(uint8_t)a1) {
		return 1;
	}
	result = nox_common_gameFlags_check_40A5C0(2048);
	if (!result) {
		return result;
	}
	v8 = 0;
	for (i = *(uint32_t*)(v2 + 3644); i; i = *(uint32_t*)(i + 64)) {
		++v8;
	}
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v8, 2u);
	if (nox_crypt_IsReadOnly() != 1) {
		if ((unsigned short)v8 > 0u) {
			v6 = *(uint32_t*)(v2 + 3644);
			for (j = *(uint32_t*)(v6 + 64); j; j = *(uint32_t*)(j + 64)) {
				v6 = j;
			}
			for (; v6; v6 = *(uint32_t*)(v6 + 68)) {
				LOBYTE(v9) = strlen((const char*)v6);
				nox_xxx_fileReadWrite_426AC0_file3_fread(&v9, 1u);
				nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)v6, (unsigned char)v9);
				nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)(v6 + 72), 2u);
			}
		}
		return 1;
	}
	sub_4277B0(v1, 0xFFFFu);
	v5 = 0;
	if ((unsigned short)v8 <= 0u) {
		return 1;
	}
	do {
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v9, 1u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(v12, (unsigned char)v9);
		v12[(unsigned char)v9] = 0;
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v11, 2u);
		nox_xxx_comJournalEntryAdd_427500(v1, v12, v11);
		++v5;
	} while (v5 < (unsigned short)v8);
	return 1;
}
// 41BEC0: using guessed type char var_40[64];

//----- (0041C080) --------------------------------------------------------
int sub_5000B0(nox_object_t* a1);
int sub_41C080(void* a1p, void* a2p) {
	int a1 = a1p;
	int a2 = a2p;
	uint32_t* v1;    // ebp
	int v2;          // ebx
	int result;      // eax
	unsigned int v4; // [esp+8h] [ebp-Ch]
	int v5;          // [esp+Ch] [ebp-8h]
	char v6[4];      // [esp+10h] [ebp-4h]

	v1 = (uint32_t*)a1;
	v2 = *(uint32_t*)(*(uint32_t*)(a1 + 748) + 276);
	if (nox_common_gameFlags_check_40A5C0(0x2000)) {
		return 1;
	}
	a1 = 5;
	nox_xxx_fileReadWrite_426AC0_file3_fread(&a1, 2u);
	if ((short)a1 > 5) {
		return 0;
	}
	if ((short)a1 >= 5) {
		if (nox_crypt_IsReadOnly()) {
			nox_xxx_fileReadWrite_426AC0_file3_fread(v6, 4u);
		} else {
			int oid = nox_server_LastObjectScriptID();
			nox_xxx_fileReadWrite_426AC0_file3_fread(&oid, 4u);
			nox_server_SetLastObjectScriptID(oid);
		}
	}
	if (!nox_crypt_IsReadOnly()) {
		strcpy((char*)(v2 + 4760), nox_xxx_mapGetMapName_409B40());
	}
	v4 = strlen((const char*)(v2 + 4760));
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v4, 2u);
	nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)(v2 + 4760), 2 * (unsigned short)v4);
	*(uint8_t*)((unsigned short)v4 + v2 + 4760) = 0;
	if ((short)a1 < 2 || (nox_crypt_IsReadOnly() ? (result = sub_500B70()) : (result = sub_500A60()), result)) {
		if ((short)a1 < 3 || (result = sub_5000B0(v1)) != 0) {
			if ((short)a1 >= 4) {
				LOBYTE(v5) = sub_450750();
				nox_xxx_fileReadWrite_426AC0_file3_fread(&v5, 1u);
				sub_450760(v5);
				return 1;
			}
			sub_450760(0);
			return 1;
		}
	}
	return result;
}

//----- (0041C280) --------------------------------------------------------
// Related to placing traps??
int sub_41C280(void* a1) {
	int result; // eax
	char* v2;   // eax
	char* v3;   // esi
	int v4;     // [esp+4h] [ebp-4h]

	v4 = 3;
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v4, 2u);
	if ((short)v4 > 3) {
		return 0;
	}
	result = sub_460940(a1);
	if (result) {
		if ((short)v4 >= 2) {
			LOBYTE(a1) = nox_xxx_buttonsGetSelectedRow_45E180();
			nox_xxx_fileReadWrite_426AC0_file3_fread(&a1, 1u);
			if (nox_crypt_IsReadOnly() == 1) {
				nox_xxx_clientUpdateButtonRow_45E110((unsigned char)a1);
			}
			LOBYTE(a1) = sub_4604E0();
			nox_xxx_fileReadWrite_426AC0_file3_fread(&a1, 1u);
			if (nox_crypt_IsReadOnly() == 1) {
				nox_client_trapSetSelect_4604B0((unsigned char)a1);
			}
		}
		if ((short)v4 >= 3) {
			v2 = nox_common_playerInfoGetByID_417040(nox_player_netCode_85319C);
			v3 = v2;
			if (v2) {
				LOBYTE(a1) = v2[3648];
			} else {
				LOBYTE(a1) = 4;
			}
			nox_xxx_fileReadWrite_426AC0_file3_fread(&a1, 1u);
			if (nox_crypt_IsReadOnly() == 1) {
				if (nox_common_gameFlags_check_40A5C0(2048)) {
					nox_xxx_orderUnitLocal_500C70((unsigned char)v3[2064], (unsigned char)a1);
				}
			}
		}
		result = 1;
	}
	return result;
}

//----- (0041C3B0) --------------------------------------------------------
int nox_xxx_parseFileInfoData_41C3B0(int a1) {
	int v1;          // eax
	int v2;          // eax
	int v3;          // [esp+0h] [ebp-Ch]
	unsigned int v4; // [esp+4h] [ebp-8h]
	int v5;          // [esp+8h] [ebp-4h]

	v5 = 12;
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v5, 2u);
	if ((short)v5 > 12) {
		return 0;
	}
	if (nox_common_gameFlags_check_40A5C0(0x2000)) {
		*getMemU32Ptr(0x85B3FC, 10980) &= 0xFFFFFFFE;
		if (nox_common_gameFlags_check_40A5C0(4096) || nox_xxx_isQuest_4D6F50() || sub_4D6F70()) {
			v2 = *getMemU32Ptr(0x85B3FC, 10980);
			LOBYTE(v2) = getMemByte(0x85B3FC, 10980) | 4;
			*getMemU32Ptr(0x85B3FC, 10980) = v2;
		} else {
			v1 = *getMemU32Ptr(0x85B3FC, 10980);
			LOBYTE(v1) = getMemByte(0x85B3FC, 10980) | 2;
			*getMemU32Ptr(0x85B3FC, 10980) = v1;
		}
	} else {
		*getMemU32Ptr(0x85B3FC, 10980) = *getMemU32Ptr(0x85B3FC, 10980) & 0xFFFFFFF9 | 1;
	}
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 10980), 4u);
	if (nox_crypt_IsReadOnly()) {
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v4, 2u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 10984), (short)v4);
		*getMemU8Ptr(0x85B3FC, 10984 + (short)v4) = 0;
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v3, 1u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12008), (unsigned char)v3);
		*getMemU8Ptr(0x85B3FC, 12008 + (unsigned char)v3) = 0;
	} else {
		v4 = strlen((const char*)getMemAt(0x85B3FC, 10984));
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v4, 2u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 10984), (short)v4);
		LOBYTE(v3) = strlen((const char*)getMemAt(0x85B3FC, 12008));
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v3, 1u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12008), (unsigned char)v3);
	}
	noxGetLocalTime(getMemAt(0x85B3FC, 12168));
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12168), 2u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12170), 2u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12172), 2u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12174), 2u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12176), 2u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12178), 2u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12180), 2u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12182), 2u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12187), 3u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12184), 3u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12190), 3u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12193), 3u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12196), 3u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12199), 1u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12200), 1u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12201), 1u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12202), 1u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12203), 1u);
	if (nox_crypt_IsReadOnly()) {
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v3, 1u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12204), 2 * (unsigned char)v3);
		*getMemU16Ptr(0x85B3FC, 12204 + 2 * (unsigned char)v3) = 0;
	} else {
		LOBYTE(v3) = nox_wcslen((const wchar2_t*)getMemAt(0x85B3FC, 12204));
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v3, 1u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12204), 2 * (unsigned char)v3);
	}
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12254), 1u);
	*getMemU8Ptr(0x85B3FC, 12255) = 0;
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12255), 1u);
	if (!nox_crypt_IsReadOnly()) {
		*getMemU8Ptr(0x85B3FC, 12256) = sub_467590();
	}
	nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12256), 1u);
	if ((short)v5 >= 11) {
		strcpy((char*)getMemAt(0x85B3FC, 12136), nox_xxx_mapGetMapName_409B40());
		LOBYTE(v3) = strlen((const char*)getMemAt(0x85B3FC, 12136));
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v3, 1u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12136), (unsigned char)v3);
		*getMemU8Ptr(0x85B3FC, 12136 + (unsigned char)v3) = 0;
	}
	if ((short)v5 < 12) {
		*getMemU8Ptr(0x85B3FC, 12257) = 0;
	} else {
		nox_xxx_fileReadWrite_426AC0_file3_fread(getMemAt(0x85B3FC, 12257), 1u);
	}
	return 1;
}

//----- (0041CAC0) --------------------------------------------------------
void sub_41CAC0(char* a1, void* a2) {
	FILE* f = nox_binfile_open_408CC0(a1, 0);
	if (!f) {
		return;
	}
	if (!nox_binfile_cryptSet_408D40(f, 27)) {
		return;
	}
	char* v3 = a2;
	int v4 = 0;
	while (1) {
		int v13 = 0;
		nox_binfile_fread_408E40(&v13, 4, 1, f);
		if (!v13) {
			*(uint32_t*)v3 = 0;
			nox_binfile_close_408D90(f);
			return;
		}
		int v5 = nox_binfile_ftell_426A50(f);
		int v12 = 0;
		nox_binfile_fread_align_408FE0(&v12, 4, 1, f);
		int v6 = nox_binfile_ftell_426A50(f);
		if (table_55816_cnt == 0) {
			nox_binfile_fseek_409050(f, v12, SEEK_CUR);
			continue;
		}
		table_55816_t* csec = 0;
		for (int i = 0; i < table_55816_cnt; i++) {
			table_55816_t* sec = &table_55816[i];
			if (v13 == sec->ind) {
				csec = sec;
				break;
			}
		}
		if (!csec) {
			nox_binfile_fseek_409050(f, v12, SEEK_CUR);
			continue;
		}
		int v9 = v6 - v5;
		*(uint32_t*)v3 = v13;
		uint32_t* v10 = (char**)((char*)v3 + v9 - 4);
		v4 += v9 + 4;
		*v10 = v12;
		v3 = (char**)(v10 + 2);
		if (v12) {
			v4 += v12;
			for (int v11 = v12; v11 > 0; v11--) {
				nox_binfile_fread_408E40(&a1, 1, 1, f);
				*(uint8_t*)v3 = (uint8_t)a1;
				v3 = (char**)((char*)v3 + 1);
			}
		}
	}
}

//----- (0041D670) --------------------------------------------------------
int sub_41D670(char* a1) {
	int v1;      // eax
	short v3;    // [esp+2h] [ebp-4Ah]
	char v4[72]; // [esp+4h] [ebp-48h]

	if (!sub_420230(v4, &v3)) {
		return 0;
	}
	v1 = sub_4200E0();
	abort();
	return 0;
}

//----- (0041D6C0) --------------------------------------------------------
int sub_41D6C0() {
	int v0;         // ebx
	char* v1;       // ebp
	int v2;         // eax
	int v3;         // ebp
	char* v4;       // ebx
	int v5;         // eax
	int result;     // eax
	char* v7;       // ebp
	int v8;         // eax
	short v9;       // [esp+12h] [ebp-45Ah]
	char* v10;      // [esp+14h] [ebp-458h]
	int v11;        // [esp+18h] [ebp-454h]
	int v12;        // [esp+1Ch] [ebp-450h]
	int v13;        // [esp+20h] [ebp-44Ch]
	char v14[72];   // [esp+24h] [ebp-448h]
	char v15[1024]; // [esp+6Ch] [ebp-400h]

	v0 = 1;
	memset(v15, 0, sizeof(v15));
	v11 = 1;
	v12 = 1;
	if (!sub_420230(v14, &v9)) {
		return 0;
	}
	if ((unsigned int)nox_common_playerInfoCount_416F40() > 25) {
		v1 = nox_common_playerInfoGetFirst_416EA0();
		v13 = 25;
		while (1) {
			if (v1[2096]) {
				if (v0) {
					strcat(v15, v1 + 2096);
					v0 = 0;
				} else {
					*(uint16_t*)&v15[strlen(v15)] = *getMemU16Ptr(0x587000, 58112);
					strcat(v15, v1 + 2096);
				}
			}
			v10 = nox_common_playerInfoGetNext_416EE0((int)v1);
			--v13;
			if (!v13) {
				break;
			}
			v1 = v10;
		}
		if (!v0) {
			v2 = sub_4200E0();
			abort();
		}
		v3 = 1;
		if (!v10) {
			return v11 && v12 == 1;
		}
		v15[0] = 0;
		v4 = nox_common_playerInfoGetNext_416EE0((int)v10);
		if (!v4) {
			return v11 && v12 == 1;
		}
		do {
			if (v4[2096]) {
				if (v3) {
					strcat(v15, v4 + 2096);
					v3 = 0;
				} else {
					*(uint16_t*)&v15[strlen(v15)] = *getMemU16Ptr(0x587000, 58116);
					strcat(v15, v4 + 2096);
				}
			}
			v4 = nox_common_playerInfoGetNext_416EE0((int)v4);
		} while (v4);
		if (!v3) {
			v5 = sub_4200E0();
			abort();
		} else {
			result = v12;
		}
		return v11 && result == 1;
	}
	v7 = nox_common_playerInfoGetFirst_416EA0();
	if (v7) {
		do {
			if (v7[2096]) {
				if (v0) {
					strcat(v15, v7 + 2096);
					v0 = 0;
				} else {
					*(uint16_t*)&v15[strlen(v15)] = *getMemU16Ptr(0x587000, 58120);
					strcat(v15, v7 + 2096);
				}
			}
			v7 = nox_common_playerInfoGetNext_416EE0((int)v7);
		} while (v7);
		if (!v0) {
			v8 = sub_4200E0();
			abort();
		}
	}
	return v11;
}

//----- (0041E390) --------------------------------------------------------
int nox_xxx_reconAttempt_41E390() {
	int result; // eax

	if (gameFrame() - dword_5d4594_528264 <= (unsigned int)(3600 * gameFPS())) {
		result = dword_5d4594_528252;
		if (dword_5d4594_528252) {
			result = dword_5d4594_528256;
			if (!dword_5d4594_528256) {
				nox_xxx_networkLog_printf_413D30("RECON: Attempting to re-login");
				sub_40E090();
				result = nox_xxx_officialStringCmp_41FDE0();
				if (result == 1) {
					dword_5d4594_528256 = 1;
				} else {
					result = sub_41E470();
				}
			}
		}
	} else {
		sub_41E370();
		result = sub_41E4B0(1);
	}
	return result;
}

//----- (0041E400) --------------------------------------------------------
void nox_xxx_reconStart_41E400() {
	if (dword_5d4594_528252 != 1 && dword_5d4594_528256 != 1) {
		if (!dword_5d4594_528260) {
			if (!dword_5d4594_528264) {
				nox_xxx_networkLog_printf_413D30("RECON: Starting reconnection process frame (%d)",
												 gameFrame());
				dword_5d4594_528252 = 1;
				dword_5d4594_528256 = 0;
				dword_5d4594_528264 = gameFrame();
				dword_5d4594_528260 = gameFrame() + 120 * gameFPS();
			}
		}
	}
}

//----- (0041E470) --------------------------------------------------------
int sub_41E470() {
	int result; // eax

	nox_xxx_networkLog_printf_413D30("RECON: TryReconnectAgain called on frame (%d)", gameFrame());
	dword_5d4594_528256 = 0;
	result = gameFrame() + 120 * gameFPS();
	dword_5d4594_528260 = gameFrame() + 120 * gameFPS();
	return result;
}

//----- (00420230) --------------------------------------------------------
int sub_420230(char* a1, uint16_t* a2) {
	int v2;       // ebx
	char* v3;     // eax
	char* v4;     // eax
	char v6[128]; // [esp+10h] [ebp-80h]

	if (!a1) {
		return 0;
	}
	if (!a2) {
		return 0;
	}
	v2 = dword_5d4594_534808;
	if (!dword_5d4594_534808) {
		return 0;
	}
	while (1) {
		if (!nox_strcmpi((const char*)(v2 + 95), "LAD")) {
			strcpy(v6, (const char*)(v2 + 100));
			*a1 = 0;
			*a2 = 0;
			strtok(v6, ";");
			v3 = strtok(0, ";");
			if (v3) {
				strcpy(a1, v3);
			}
			v4 = strtok(0, ";");
			if (v4) {
				*a2 = atoi(v4);
			}
			if (*a1 && *a2) {
				break;
			}
		}
		v2 = *(uint32_t*)(v2 + 20);
		if (!v2) {
			return 0;
		}
	}
	return 1;
}

//----- (00420360) --------------------------------------------------------
int sub_420360(char* a1, uint16_t* a2) {
	int v2;       // ebx
	char* v3;     // eax
	char* v4;     // eax
	char* v5;     // eax
	char v7[128]; // [esp+10h] [ebp-80h]

	if (!a1) {
		return 0;
	}
	if (!a2) {
		return 0;
	}
	*a1 = 0;
	*a2 = 0;
	v2 = dword_5d4594_534808;
	if (!dword_5d4594_534808) {
		return 0;
	}
	while (1) {
		if (!nox_strcmpi((const char*)(v2 + 95), "GAM")) {
			if (nox_common_gameFlags_check_40A5C0(4096)) {
				if (!nox_strcmpi((const char*)(v2 + 24), "Quest gameres server")) {
					strcpy(v7, (const char*)(v2 + 100));
					*a1 = 0;
					*a2 = 0;
					strtok(v7, ";");
					v3 = strtok(0, ";");
					if (v3) {
						strcpy(a1, v3);
					}
					v4 = strtok(0, ";");
					if (v4) {
						*a2 = atoi(v4);
					}
				}
			} else {
				if (!nox_common_gameFlags_check_40A5C0(0x2000)) {
					return 0;
				}
				if (!nox_strcmpi((const char*)(v2 + 24), "Gameres server")) {
					strcpy(v7, (const char*)(v2 + 100));
					*a1 = 0;
					*a2 = 0;
					strtok(v7, ";");
					v5 = strtok(0, ";");
					if (v5) {
						strcpy(a1, v5);
					}
					v4 = strtok(0, ";");
					if (v4) {
						*a2 = atoi(v4);
					}
				}
			}
			if (*a1 && *a2) {
				return 1;
			}
		}
		v2 = *(uint32_t*)(v2 + 20);
		if (!v2) {
			return 0;
		}
	}
}

//----- (00420DA0) --------------------------------------------------------
unsigned int* sub_420DA0(float a1, float a2) {
	int* v2;              // eax
	int* v3;              // ebx
	int v4;               // eax
	unsigned int* result; // eax
	int v6;               // edx
	int v7;               // ecx
	int v8;               // ecx
	int v9;               // eax
	int2 v10;             // [esp+Ch] [ebp-8h]

	v10.field_0 = nox_float2int(a1);
	v10.field_4 = nox_float2int(a2);
	if (nox_common_gameFlags_check_40A5C0(0x200000) && (v2 = (int*)sub_420E80(a1, a2, 900.0), (v3 = v2) != 0)) {
		if (!sub_421B40(v2)) {
			v8 = *v3;
			v9 = *getMemU16Ptr(0x5D4594, 588072);
			++*getMemU16Ptr(0x5D4594, 588072);
			*getMemU32Ptr(0x5D4594, 534820 + 4 * v9) = v8;
		}
	} else if (!nox_common_gameFlags_check_40A5C0(0x200000) || !nox_xxx_polygonIsPlayerInPolygon_4217B0(&v10, 0)) {
		v4 = sub_420D10();
		result = nox_xxx_polygonSetAngle_420D40(SLODWORD(a1), SLODWORD(a2), v4, 0);
		v6 = *result;
		v7 = *getMemU16Ptr(0x5D4594, 588072);
		++*getMemU16Ptr(0x5D4594, 588072);
		*getMemU32Ptr(0x5D4594, 534820 + 4 * v7) = v6;
		return result;
	}
	return 0;
}

//----- (00420E80) --------------------------------------------------------
int sub_420E80(float a1, float a2, float a3) {
	int v3;            // esi
	unsigned char* v4; // ecx
	int v5;            // edx
	double v6;         // st6
	double v7;         // st5

	v3 = 0;
	if (nox_xxx_polygonNextAngle_587000_60356 > 1u) {
		v4 = getMemAt(0x5D4594, 535864);
		v5 = nox_xxx_polygonNextAngle_587000_60356 - 1;
		do {
			if (*((uint32_t*)v4 + 2)) {
				v6 = *((float*)v4 + 1) - a2;
				v7 = v6 * v6 + (*(float*)v4 - a1) * (*(float*)v4 - a1);
				if (v7 < a3) {
					a3 = v7;
					v3 = (int)(v4 - 4);
				}
			}
			v4 += 16;
			--v5;
		} while (v5);
	}
	return v3;
}

//----- (004214D0) --------------------------------------------------------
void sub_4214D0() {
	unsigned char* v0; // esi
	int v1;            // eax
	unsigned char* v2; // edi
	int v3;            // eax
	int v4;            // ebx
	bool v5;           // cc
	unsigned char* v6; // edi

	if (*getMemU16Ptr(0x5D4594, 588072) >= 3u) {
		v0 = sub_421230();
		if (v0) {
			*((uint32_t*)v0 + 27) = calloc(*getMemU16Ptr(0x5D4594, 588072), 4u);
			v1 = 0;
			*((uint16_t*)v0 + 64) = *getMemU16Ptr(0x5D4594, 588072);
			if (*getMemU16Ptr(0x5D4594, 588072)) {
				do {
					*(uint32_t*)(*((uint32_t*)v0 + 27) + 4 * v1) = *getMemU32Ptr(0x5D4594, 534820 + 4 * v1);
					++v1;
				} while (v1 < *getMemU16Ptr(0x5D4594, 588072));
			}
			v2 = getMemAt(0x5D4594, 535844 + 16 * **((uint32_t**)v0 + 27));
			*((uint32_t*)v0 + 22) = nox_float2int(*((float*)v2 + 1));
			*((uint32_t*)v0 + 23) = nox_float2int(*((float*)v2 + 2));
			*((uint32_t*)v0 + 24) = nox_float2int(*((float*)v2 + 1));
			v3 = nox_float2int(*((float*)v2 + 2));
			v4 = 1;
			v5 = *((uint16_t*)v0 + 64) <= 1u;
			*((uint32_t*)v0 + 25) = v3;
			if (!v5) {
				do {
					v6 = getMemAt(0x5D4594, 535844 + 16 * *(uint32_t*)(*((uint32_t*)v0 + 27) + 4 * v4));
					if (*((float*)v6 + 1) >= (double)*((int*)v0 + 22)) {
						if (*((float*)v6 + 1) > (double)*((int*)v0 + 24)) {
							*((uint32_t*)v0 + 24) = nox_float2int(*((float*)v6 + 1));
						}
					} else {
						*((uint32_t*)v0 + 22) = nox_float2int(*((float*)v6 + 1));
					}
					if (*((float*)v6 + 2) >= (double)*((int*)v0 + 23)) {
						if (*((float*)v6 + 2) > (double)*((int*)v0 + 25)) {
							*((uint32_t*)v0 + 25) = nox_float2int(*((float*)v6 + 2));
						}
					} else {
						*((uint32_t*)v0 + 23) = nox_float2int(*((float*)v6 + 2));
					}
					++v4;
				} while (v4 < *((unsigned short*)v0 + 64));
			}
			*getMemU16Ptr(0x5D4594, 588072) = 0;
		}
	}
}

//----- (00421660) --------------------------------------------------------
int sub_427C80(int4* a1, int4* a2);
int nox_xxx_polygon_421660(int* a1, int a2) {
	char v2;            // bp
	int v4;             // edx
	int v5;             // ecx
	uint32_t* v6;       // edx
	unsigned char* v7;  // esi
	int v8;             // eax
	unsigned short v9;  // cx
	unsigned short v10; // bx
	unsigned char* v11; // esi
	int4 v12 = {0};     // [esp+8h] [ebp-20h]
	int4 v16;           // [esp+18h] [ebp-10h]

	v2 = 0;
	if (!a2) {
		return 0;
	}
	v4 = a1[1];
	v16.field_0 = *a1;
	v16.field_4 = v4;
	v5 = (getMemByte(0x5D4594, 588080) & 2) != 0 ? 0x1700 : 0;
	++*getMemU32Ptr(0x5D4594, 588080);
	v6 = *(uint32_t**)(a2 + 108);
	v16.field_8 = v5;
	v16.field_C = (getMemByte(0x5D4594, 588080) & 2) != 0 ? 0x1700 : 0;
	v7 = getMemAt(0x5D4594, 535844 + 16 * *v6);
	v12.field_0 = nox_float2int(*((float*)v7 + 1));
	v8 = nox_float2int(*((float*)v7 + 2));
	v9 = *(uint16_t*)(a2 + 128);
	v10 = 1;
	for (v12.field_4 = v8; v10 <= v9; ++v10) {
		v11 = getMemAt(0x5D4594, 535844 + 16 * *(uint32_t*)(*(uint32_t*)(a2 + 108) + 4 * (v10 % (int)v9)));
		if (v10 & 1) {
			v12.field_8 = nox_float2int(*((float*)v11 + 1));
			v12.field_C = nox_float2int(*((float*)v11 + 2));
		} else {
			v12.field_0 = nox_float2int(*((float*)v11 + 1));
			v12.field_4 = nox_float2int(*((float*)v11 + 2));
		}
		if (sub_427C80(&v16, &v12)) {
			++v2;
		}
		v9 = *(uint16_t*)(a2 + 128);
	}
	return v2 & 1;
}

//----- (00421790) --------------------------------------------------------
int nox_xxx_polygonGetIdxA_421790(int2* a1, int a2) {
	nox_player_polygon_check_data* v2; // eax
	int result;                        // eax

	v2 = nox_xxx_polygonIsPlayerInPolygon_4217B0(a1, a2);
	if (v2) {
		result = v2->field_0[20];
	} else {
		result = 0;
	}
	return result;
}

//----- (004217B0) --------------------------------------------------------
nox_player_polygon_check_data* nox_xxx_polygonIsPlayerInPolygon_4217B0(int2* a1, int a2) {
	int v2;           // eax
	int v4;           // edi
	unsigned char* i; // esi
	int v6;           // eax

	if (a2) {
		if (a2 != -559023410) {
			if (*getMemU32Ptr(0x5D4594, 552312 + 140 * a2)) {
				v2 = nox_xxx_pointInRect_4281F0(a1, (int4*)getMemAt(0x5D4594, 552316 + 140 * a2));
				if (v2) {
					if (nox_xxx_polygon_421660(&a1->field_0, (int)getMemAt(0x5D4594, 552228 + 140 * a2))) {
						return (nox_player_polygon_check_data*)getMemAt(0x5D4594, 552228 + 140 * a2);
					}
				}
			}
		}
	}
	v4 = 1;
	if (nox_xxx_polygonNextIdx_587000_60352 <= 1u) {
		return 0;
	}
	for (i = getMemAt(0x5D4594, 552448);; i += 140) {
		if (*((uint32_t*)i + 1)) {
			if (*(uint32_t*)i != a2) {
				v6 = nox_xxx_pointInRect_4281F0(a1, (int4*)(i + 8));
				if (v6) {
					if (nox_xxx_polygon_421660(&a1->field_0, (int)(i - 80))) {
						break;
					}
				}
			}
		}
		if ((unsigned int)++v4 >= *(int*)&nox_xxx_polygonNextIdx_587000_60352) {
			return 0;
		}
	}
	return (nox_player_polygon_check_data*)(i - 80);
}
// 4217F5: variable 'v2' is possibly undefined
// 421840: variable 'v6' is possibly undefined

//----- (00421880) --------------------------------------------------------
int sub_421880(int a1, int a2, float a3) {
	unsigned char* v3; // esi
	int v4;            // eax
	int v5;            // ebx
	int v6;            // ecx
	unsigned char* v7; // esi
	int4 v9 = {0};     // [esp+10h] [ebp-10h]

	v3 = getMemAt(0x5D4594, 535844 + 16 * **(uint32_t**)(a2 + 108));
	v9.field_0 = nox_float2int(*((float*)v3 + 1));
	v4 = nox_float2int(*((float*)v3 + 2));
	v5 = 1;
	v6 = *(unsigned short*)(a2 + 128);
	v9.field_4 = v4;
	if ((int)(unsigned short)v6 < 1) {
		return 0;
	}
	while (1) {
		v7 = getMemAt(0x5D4594, 535844 + 16 * *(uint32_t*)(*(uint32_t*)(a2 + 108) + 4 * (v5 % v6)));
		if (v5 & 1) {
			v9.field_8 = nox_float2int(*((float*)v7 + 1));
			v9.field_C = nox_float2int(*((float*)v7 + 2));
		} else {
			v9.field_0 = nox_float2int(*((float*)v7 + 1));
			v9.field_4 = nox_float2int(*((float*)v7 + 2));
		}
		if (sub_427DF0(a1, &v9, a3)) {
			break;
		}
		++v5;
		v6 = *(unsigned short*)(a2 + 128);
		if (v5 > (unsigned short)v6) {
			return 0;
		}
	}
	return 1;
}

//----- (00421990) --------------------------------------------------------
int* sub_421990(int2* a1, float a2, int a3) {
	int* i; // esi
	int v5; // edi

	if (a3) {
		if (a3 != -559023410) {
			i = getMemIntPtr(0x5D4594, 552228 + 140 * a3);
			if (*getMemU32Ptr(0x5D4594, 552312 + 140 * a3)) {
				if (sub_421880((int)a1, (int)getMemAt(0x5D4594, 552228 + 140 * a3), a2)) {
					return i;
				}
			}
		}
	}
	v5 = 1;
	if (nox_xxx_polygonNextIdx_587000_60352 > 1u) {
		for (i = getMemIntPtr(0x5D4594, 552368); !i[21] || i[20] == a3 || !sub_421880((int)a1, (int)i, a2); i += 35) {
			if ((unsigned int)++v5 >= *(int*)&nox_xxx_polygonNextIdx_587000_60352) {
				return 0;
			}
		}
		return i;
	}
	return 0;
}

//----- (00421B80) --------------------------------------------------------
void nox_xxx_polygonDrawColor_421B80() {
	int v0;                            // esi
	char* v1;                          // eax
	char* v2;                          // esi
	nox_player_polygon_check_data* v3; // eax
	char* v4;                          // eax
	int2 v5;                           // [esp+4h] [ebp-10h]
	int2 v6;                           // [esp+Ch] [ebp-8h]

	v0 = *getMemU32Ptr(0x852978, 8);
	if (!v0) {
		return;
	}
	nox_xxx_getSomeCoods_435670(&v5);
	sub_435690(&v6);
	v1 = nox_common_playerInfoGetByID_417040(*(uint32_t*)(v0 + 128));
	v2 = v1;
	if (!v1) {
		return;
	}
	if (nox_xxx_polygonNextIdx_587000_60352 > 1u) {
		if (!(*((int*)v1 + 915) == -559023410 || v5.field_0 != v6.field_0 || v5.field_4 != v6.field_4)) {
			return;
		}
		v3 = nox_xxx_polygonIsPlayerInPolygon_4217B0(&v5, *((uint32_t*)v1 + 915));
		if (v3) {
			if (*((uint32_t*)v2 + 915) != v3->field_0[20]) {
				v2[3668] = BYTE2(v3->field_0[32]);
				*((uint32_t*)v2 + 915) = v3->field_0[20];
				sub_434990(LOBYTE(v3->field_0[26]), BYTE1(v3->field_0[26]), BYTE2(v3->field_0[26]));
			}
			return;
		}
	}
	v2[3668] = 1;
	*((uint32_t*)v2 + 915) = 0;
	v4 = nox_xxx_getAmbientColor_469BB0();
	sub_4349C0(v4);
}

//----- (00421C70) --------------------------------------------------------
void nox_xxx_questCheckSecretArea_421C70(nox_object_t* a1p) {
	int a1 = a1p;
	int v1;            // ebp
	int v2;            // eax
	float v3;          // edx
	unsigned char* v4; // esi
	int v5;            // ecx
	int v6;            // ecx
	int v7;            // ecx
	int i;             // edi
	int v9;            // eax
	int v10;           // eax
	int v11;           // eax
	int v12;           // ecx
	int2 v13;          // [esp+10h] [ebp-8h]

	if (!a1 || !(*(uint8_t*)(a1 + 8) & 4)) {
		return;
	}
	v1 = *(uint32_t*)(*(uint32_t*)(a1 + 748) + 276);
	if (*(uint8_t*)(v1 + 2064) == 31) {
		v11 = *(uint32_t*)(v1 + 3660);
		if (!v11) {
			*(uint32_t*)(v1 + 3664) = 0;
			goto LABEL_33;
		}
		if (v11 == -559023410) {
			goto LABEL_33;
		}
		v4 = getMemAt(0x5D4594, 552228 + 140 * v11);
	} else {
		if (*(int*)(v1 + 3664) != -559023410 && *(float*)(a1 + 56) == *(float*)(a1 + 72) &&
			*(float*)(a1 + 60) == *(float*)(a1 + 76)) {
			return;
		}
		v2 = nox_float2int(*(float*)(a1 + 56));
		v3 = *(float*)(a1 + 60);
		v13.field_0 = v2;
		v13.field_4 = nox_float2int(v3);
		v4 = (unsigned char*)nox_xxx_polygonIsPlayerInPolygon_4217B0(&v13, *(uint32_t*)(v1 + 3664));
		if (v4) {
			goto LABEL_12;
		}
		v5 = *(uint32_t*)(v1 + 3664);
		if (!v5 || v5 == -559023410) {
			goto LABEL_33;
		}
		v4 = getMemAt(0x5D4594, 552228 + 140 * v5);
	}
	if (!v4) {
		goto LABEL_33;
	} else {
		goto LABEL_12;
	}
LABEL_33:
	v12 = *(uint32_t*)(v1 + 3664);
	if (v12 && v12 != -559023410) {
		if (*getMemIntPtr(0x5D4594, 552352 + 140 * v12) != -1) {
			nox_xxx_scriptCallByEventBlock_502490(getMemIntPtr(0x5D4594, 552348 + 140 * v12), a1, 0, 27);
		}
		*(uint32_t*)(v1 + 3664) = 0;
		*(uint8_t*)(v1 + 3668) = 1;
	}
	return;
LABEL_12:
	v6 = *(uint32_t*)(v1 + 3664);
	if (v6 != *((uint32_t*)v4 + 20)) {
		if (v6 != -559023410) {
			if (v6) {
				v7 = 35 * v6;
				if (*getMemIntPtr(0x5D4594, 552352 + 4 * v7) != -1) {
					nox_xxx_scriptCallByEventBlock_502490(getMemIntPtr(0x5D4594, 552348 + 4 * v7), a1, 0, 29);
				}
			}
			if (!((1 << *(uint8_t*)(v1 + 2064)) & *((uint32_t*)v4 + 34)) && v4[132] & 1 &&
				nox_common_gameFlags_check_40A5C0(4096)) {
				sub_4D61F0(a1);
				nox_xxx_netPriMsgToPlayer_4DA2C0(a1, "GeneralPrint:SecretFound", 0);
				nox_xxx_aud_501960(904, a1, 0, 0);
				for (i = nox_xxx_getFirstPlayerUnit_4DA7C0(); i; i = nox_xxx_getNextPlayerUnit_4DA7F0(i)) {
					if (i != a1) {
						nox_xxx_netInformTextMsg_4DA0F0(
							*(unsigned char*)(*(uint32_t*)(*(uint32_t*)(i + 748) + 276) + 2064), 20,
							(int*)(a1 + 36));
					}
				}
				v9 = *((uint32_t*)v4 + 33);
				LOBYTE(v9) = v9 & 0xFE;
				*((uint32_t*)v4 + 33) = v9;
			}
			v10 = *((uint32_t*)v4 + 29);
			*((uint32_t*)v4 + 34) |= 1 << *(uint8_t*)(v1 + 2064);
			if (v10 != -1) {
				nox_xxx_scriptCallByEventBlock_502490((int*)v4 + 28, a1, 0, 28);
			}
		}
		*(uint32_t*)(v1 + 3664) = *((uint32_t*)v4 + 20);
		*(uint8_t*)(v1 + 3668) = v4[130];
	}
	return;
}

//----- (00421F10) --------------------------------------------------------
unsigned char* sub_421F10(int* a1, int a2) {
	unsigned char* v2; // esi
	int v3;            // eax
	int v5;            // edi
	unsigned char* i;  // esi
	int v7;            // eax

	if (a2) {
		if (a2 != 0xDEADFACE) {
			v2 = getMemAt(0x5D4594, 552228 + 140 * a2);
			if (*getMemU32Ptr(0x5D4594, 552312 + 140 * a2)) {
				if (*((int*)v2 + 29) != -1 || *((int*)v2 + 31) != -1) {
					v3 = nox_xxx_pointInRect_4281F0((int2*)a1, (int4*)(v2 + 88));
					if (v3) {
						if (nox_xxx_polygon_421660(a1, (int)getMemAt(0x5D4594, 552228 + 140 * a2))) {
							return getMemAt(0x5D4594, 552228 + 140 * a2);
						}
					}
				}
			}
		}
	}
	v5 = 1;
	if (nox_xxx_polygonNextIdx_587000_60352 <= 1u) {
		return 0;
	}
	for (i = getMemAt(0x5D4594, 552448);; i += 140) {
		if (*((uint32_t*)i + 1) && *(int*)i != a2 && (*((int*)i + 9) != -1 || *((int*)i + 11) != -1)) {
			v7 = nox_xxx_pointInRect_4281F0((int2*)a1, (int4*)(i + 8));
			if (v7) {
				if (nox_xxx_polygon_421660(a1, (int)(i - 80))) {
					break;
				}
			}
		}
		if ((unsigned int)++v5 >= *(int*)&nox_xxx_polygonNextIdx_587000_60352) {
			return 0;
		}
	}
	return i - 80;
}
// 421F64: variable 'v3' is possibly undefined
// 421FBE: variable 'v7' is possibly undefined

//----- (00421FF0) --------------------------------------------------------
void nox_xxx_monsterPolygonEnter_421FF0(nox_object_t* a1p) {
	int a1 = a1p;
	int* v1;           // ebp
	int v2;            // eax
	float v3;          // ecx
	uint32_t* v4;      // eax
	int v5;            // ecx
	uint32_t* v6;      // edi
	int v7;            // ecx
	int v8;            // ecx
	unsigned char* v9; // eax
	int2 v10;          // [esp+Ch] [ebp-8h]

	v1 = *(int**)(a1 + 748);
	if (a1 && *(uint8_t*)(a1 + 8) & 2 &&
		(*v1 == -559023410 || *(float*)(a1 + 56) != *(float*)(a1 + 72) || *(float*)(a1 + 60) != *(float*)(a1 + 76))) {
		v2 = nox_float2int(*(float*)(a1 + 56));
		v3 = *(float*)(a1 + 60);
		v10.field_0 = v2;
		v10.field_4 = nox_float2int(v3);
		if (*v1 == -559023410) {
			v4 = nox_xxx_polygonIsPlayerInPolygon_4217B0(&v10, 0);
		} else {
			v4 = sub_421F10(&v10.field_0, *v1);
		}
		v5 = *v1;
		v6 = v4;
		if (v4) {
			if (v5 != v4[20]) {
				if (v5 != -559023410) {
					if (v5) {
						v7 = 35 * v5;
						if (*getMemIntPtr(0x5D4594, 552352 + 4 * v7) != -1) {
							nox_xxx_scriptCallByEventBlock_502490(getMemIntPtr(0x5D4594, 552348 + 4 * v7), a1, 0, 26);
						}
					}
					if (v6[29] != -1) {
						nox_xxx_scriptCallByEventBlock_502490(v6 + 28, a1, 0, 25);
					}
				}
				*v1 = v6[20];
			}
		} else if (v5 && v5 != -559023410) {
			v8 = 35 * v5;
			v9 = getMemAt(0x5D4594, 552228 + 4 * v8);
			if (*getMemU32Ptr(0x5D4594, 552312 + 4 * v8) && *((int*)v9 + 31) != -1) {
				nox_xxx_scriptCallByEventBlock_502490((int*)v9 + 30, a1, 0, 24);
			}
			*v1 = 0;
		}
	}
}

//----- (00422230) --------------------------------------------------------
int nox_server_mapRWFloorMap_422230(int a1) {
	int v2;             // ecx
	char v3;            // bl
	int v4;             // esi
	int l;              // edx
	uint32_t* v6;       // eax
	char v7;            // bl
	int v8;             // esi
	int m;              // edx
	int v10;            // ecx
	uint32_t* v11;      // eax
	char v12;           // bl
	int v13;            // edx
	uint8_t** v14;      // esi
	uint8_t* v15;       // ecx
	int v16;            // eax
	uint8_t** v17;      // esi
	int v18;            // ebp
	char v19;           // bl
	int n;              // edx
	uint8_t* v21;       // ecx
	int v22;            // eax
	int v23;            // edi
	int v24;            // eax
	int v25;            // esi
	int ii;             // ebx
	int v27;            // ecx
	unsigned short v28; // dx
	int v29;            // ecx
	int v30;            // eax
	uint8_t* v31;       // ecx
	uint8_t* v32;       // ecx
	int v33;            // ebx
	int v34;            // ebp
	char v35;           // al
	int v36;            // esi
	uint8_t* v37;       // eax
	uint8_t* v38;       // edi
	uint8_t* v39;       // eax
	unsigned short v40; // cx
	int v41;            // ebp
	int v42;            // esi
	unsigned short v43; // cx
	unsigned short k;   // cx
	short v47;          // bx
	int v48;            // esi
	int v49;            // edi
	int v50;            // eax
	int v51;            // ebx
	int v52;            // edi
	int v53;            // esi
	uint8_t* v54;       // eax
	uint8_t* v55;       // ecx
	int v56;            // edi
	int v58;            // esi
	int v59;            // [esp+10h] [ebp-40h]
	int v60;            // [esp+14h] [ebp-3Ch]
	int v61;            // [esp+18h] [ebp-38h]
	int v62;            // [esp+1Ch] [ebp-34h]
	int v63 = 0;        // [esp+20h] [ebp-30h]
	int v64 = 0;        // [esp+24h] [ebp-2Ch]
	int v65 = 0;        // [esp+28h] [ebp-28h]
	int v66;            // [esp+2Ch] [ebp-24h]
	int v67;            // [esp+30h] [ebp-20h]
	int v68;            // [esp+34h] [ebp-1Ch]
	int2 v69;           // [esp+38h] [ebp-18h]
	int4 v70;           // [esp+40h] [ebp-10h]

	v62 = 4;
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v62, 2u);
	if ((short)v62 > 4) {
		return 0;
	}
	if ((short)v62 <= 3) {
		return nox_xxx_tile_422C10(v62, a1);
	}
	if (nox_crypt_IsReadOnly()) {
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v60, 4u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v61, 4u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v66, 4u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v67, 4u);
		if (a1) {
			sub_428170((uint32_t*)a1, &v70);
			v41 = v70.field_0 / 23 - v60;
			v42 = v70.field_4 / 23 - v61;
			a1 = v70.field_4 / 23 - v61;
			v61 = v70.field_4 / 23;
			v60 = v70.field_0 / 23;
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v59, 2u);
			v43 = v59;
			if ((uint16_t)v59 != (uint16_t)-1) {
				while (1) {
					v50 = v41 + (v43 >> 8);
					v51 = v42 + (unsigned char)v43;
					if (((uint8_t)v42 + (uint8_t)v43) & 1) {
						v56 = (23 * v50 - 23) / 46;
						v58 = (23 * v51 + 23) / 46;
						if (nox_common_gameFlags_check_40A5C0(0x400000)) {
							v54 = (uint8_t*)*nox_xxx_tileAllocTileInCoordList_5040A0(v56, v58, COERCE_FLOAT(1));
						} else {
							*(uint8_t*)(&ptr_5D4594_2650668[v56][v58].field_0) |= 0x1;
							v54 = (uint8_t*)(&ptr_5D4594_2650668[v56][v58].field_1);
						}
					} else {
						v52 = 23 * v50 / 46;
						v53 = 23 * v51 / 46;
						if (nox_common_gameFlags_check_40A5C0(0x400000)) {
							v54 =
								(uint8_t*)*nox_xxx_tileAllocTileInCoordList_5040A0(v52, 23 * v51 / 46, COERCE_FLOAT(2));
						} else {
							v55 = (uint8_t*)(&ptr_5D4594_2650668[v52][v53].field_0);
							*v55 |= 0x2;
							v54 = (uint8_t*)(&ptr_5D4594_2650668[v52][v53].field_6);
						}
					}
					nox_xxx_tileReadOne_422A40(v62, v54);
					nox_xxx_fileReadWrite_426AC0_file3_fread(&v59, 2u);
					v43 = v59;
					if ((uint16_t)v59 == (uint16_t)-1) {
						break;
					}
					v42 = a1;
				}
				return 1;
			}
		} else {
			for (int i = 0; i < ptr_5D4594_2650668_cap; i++) {
				for (int j = 0; j < ptr_5D4594_2650668_cap; j++) {
					*(uint8_t*)(&ptr_5D4594_2650668[j][i].field_0) = 0;
				}
			}
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v59, 2u);
			for (k = v59; (uint16_t)v59 != (uint16_t)-1; k = v59) {
				v47 = 0;
				v48 = (k >> 8) & 0x7F;
				v49 = k & 0x7F;
				if ((k & 0x8000u) != 0) {
					v47 = -32768;
				}
				if ((k & 0x80u) != 0) {
					LOBYTE(v47) = v47 | 0x80;
				}
				if (v47 < 0) {
					*(uint8_t*)(&ptr_5D4594_2650668[v48][v49].field_0) |= 0x1;
					nox_xxx_tileReadOne_422A40(v62, (uint8_t*)(&ptr_5D4594_2650668[v48][v49].field_1));
				}
				if (v47 & 0x80) {
					*(uint8_t*)(&ptr_5D4594_2650668[v48][v49].field_0) |= 0x2;
					nox_xxx_tileReadOne_422A40(v62, (uint8_t*)(&ptr_5D4594_2650668[v48][v49].field_6));
				}
				nox_xxx_fileReadWrite_426AC0_file3_fread(&v59, 2u);
			}
		}
		return 1;
	}
	if (a1) {
		sub_428170((uint32_t*)a1, &v70);
		v60 = v70.field_0 / 23;
		v18 = v70.field_8 / 23;
		v64 = v70.field_8 / 23;
		v63 = v70.field_C / 23;
		v61 = v70.field_4 / 23;
		v66 = v70.field_8 / 23 - v70.field_0 / 23 + 1;
		v67 = v70.field_C / 23 - v70.field_4 / 23 + 1;
		goto LABEL_43;
	}
	v2 = v65;
	v3 = 0;
	v4 = 0;
	for (l = 0; l < ptr_5D4594_2650668_cap * 44; l += 44) {
		if (v3) {
			break;
		}
		v2 = 0;
		v65 = l;
		v6 = ptr_5D4594_2650668;
		while (!*(uint8_t*)(l + *v6)) {
			++v2;
			++v6;
			if (v2 >= ptr_5D4594_2650668_cap) {
				goto LABEL_14;
			}
		}
		v61 = v4;
		v3 = 1;
	LABEL_14:
		++v4;
	}
	if (v2 == ptr_5D4594_2650668_cap && v4 == ptr_5D4594_2650668_cap) {
		return 1;
	}
	v7 = 0;
	v8 = 127;
	for (m = 5588; m >= 0; m -= 44) {
		if (v7) {
			break;
		}
		v10 = 0;
		v65 = m;
		v11 = ptr_5D4594_2650668;
		while (!*(uint8_t*)(m + *v11)) {
			++v10;
			++v11;
			if (v10 >= ptr_5D4594_2650668_cap) {
				goto LABEL_24;
			}
		}
		v63 = v8;
		v7 = 1;
	LABEL_24:
		--v8;
	}
	v12 = 0;
	v13 = 0;
	v14 = ptr_5D4594_2650668;
	do {
		if (v12) {
			break;
		}
		v15 = *v14;
		v16 = 0;
		while (!*v15) {
			++v16;
			v15 += 44;
			if (v16 >= ptr_5D4594_2650668_cap) {
				goto LABEL_32;
			}
		}
		v60 = v13;
		v12 = 1;
	LABEL_32:
		++v13;
		++v14;
	} while (v13 < ptr_5D4594_2650668_cap);
	v17 = &ptr_5D4594_2650668[ptr_5D4594_2650668_cap - 1];
	v18 = v64;
	v19 = 0;
	for (n = ptr_5D4594_2650668_cap - 1; n >= 0; --n) {
		if (v19) {
			break;
		}
		v21 = *v17;
		v22 = 0;
		while (!*v21) {
			++v22;
			v21 += 44;
			if (v22 >= ptr_5D4594_2650668_cap) {
				goto LABEL_40;
			}
		}
		v18 = n;
		v19 = 1;
	LABEL_40:
		--v17;
	}
	v64 = v18;
	v66 = v18 - v60 + 1;
	v67 = v63 - v61 + 1;
LABEL_43:
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v60, 4u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v61, 4u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v66, 4u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v67, 4u);
	if (a1) {
		v33 = v61;
		if (v61 > v63) {
			v59 = 0xFFFF;
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v59, 2u);
			return 1;
		}
		v34 = v60;
		while (1) {
			v35 = v34;
			v65 = v34;
			if (v34 <= v64) {
				v36 = 23 * v34 + 11;
				while (1) {
					if (!(((uint8_t)v33 + v35) & 1)) {
						if (v33 & 1) {
							v39 = (uint8_t*)((uint32_t)(ptr_5D4594_2650668[(v36 - 34) / 46]) + 44 * (23 * (v33 + 1) / 46));
							if (*v39 & 1) {
								v38 = v39 + 4;
								v69.field_0 = v36;
								v69.field_4 = 23 * v33 + 34;
								if (nox_xxx_wallMath_427F30(&v69, (uint32_t*)a1)) {
									LOBYTE(v40) = 0;
									HIBYTE(v40) = v65;
									v68 = v33 | v40;
									nox_xxx_fileReadWrite_426AC0_file3_fread(&v68, 2u);
									nox_xxx_tileReadOne_422A40(v62, v38);
								}
								v34 = v60;
								goto LABEL_73;
							}
						} else {
							v37 = (uint8_t*)((uint32_t)(ptr_5D4594_2650668[(v36 - 11) / 46]) + 44 * (23 * v33 / 46));
							if (*v37 & 2) {
								v38 = v37 + 24;
								v69.field_0 = v36;
								v69.field_4 = 23 * v33 + 34;
								if (nox_xxx_wallMath_427F30(&v69, (uint32_t*)a1)) {
									LOBYTE(v40) = 0;
									HIBYTE(v40) = v65;
									v68 = v33 | v40;
									nox_xxx_fileReadWrite_426AC0_file3_fread(&v68, 2u);
									nox_xxx_tileReadOne_422A40(v62, v38);
								}
								v34 = v60;
								goto LABEL_73;
							}
						}
					}
				LABEL_73:
					v35 = v65 + 1;
					v36 += 23;
					if (++v65 > v64) {
						break;
					}
				}
			}
			++v33;
			if (v33 > v63) {
				v59 = 0xFFFF;
				nox_xxx_fileReadWrite_426AC0_file3_fread(&v59, 2u);
				return 1;
			}
		}
	}
	v23 = v61;
	if (v61 <= v63) {
		v24 = ptr_5D4594_2650668;
		v25 = 44 * v61;
		do {
			for (ii = v60; ii <= v18; ++ii) {
				v27 = *(uint32_t*)(v24 + 4 * ii);
				if (*(uint8_t*)(v25 + v27) & 3) {
					LOBYTE(v28) = 0;
					HIBYTE(v28) = ii;
					a1 = v23 | v28;
					if (*(uint8_t*)(v25 + v27) & 1) {
						v29 = a1;
						BYTE1(v29) |= 0x80u;
						a1 = v29;
					}
					if (*(uint8_t*)(v25 + *(uint32_t*)(v24 + 4 * ii)) & 2) {
						v30 = a1;
						LOBYTE(v30) = a1 | 0x80;
						a1 = v30;
					}
					nox_xxx_fileReadWrite_426AC0_file3_fread(&a1, 2u);
					v24 = ptr_5D4594_2650668;
				}
				v31 = (uint8_t*)(v25 + *(uint32_t*)(v24 + 4 * ii));
				if (*v31 & 1) {
					nox_xxx_tileReadOne_422A40(v62, v31 + 4);
					v24 = ptr_5D4594_2650668;
				}
				v32 = (uint8_t*)(v25 + *(uint32_t*)(v24 + 4 * ii));
				if (*v32 & 2) {
					nox_xxx_tileReadOne_422A40(v62, v32 + 24);
					v24 = ptr_5D4594_2650668;
				}
			}
			++v23;
			v25 += 44;
		} while (v23 <= v63);
	}
	v59 = 0xFFFF;
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v59, 2u);
	return 1;
}

//----- (00422C10) --------------------------------------------------------
int nox_xxx_tile_422C10(int a1, int a2) {
	int v3;          // ecx
	char v4;         // bl
	int v5;          // esi
	int i;           // edx
	uint32_t* v7;    // eax
	char v8;         // bl
	int v9;          // esi
	int j;           // edx
	int v11;         // ecx
	uint32_t* v12;   // eax
	char v13;        // bl
	int v14;         // edx
	uint8_t** v15;   // esi
	uint8_t* v16;    // ecx
	int v17;         // eax
	uint8_t** v18;   // esi
	int v19;         // edi
	char v20;        // bl
	int k;           // edx
	uint8_t* v22;    // ecx
	int v23;         // eax
	int v24;         // esi
	int v26;         // edi
	int v27;         // ebp
	int l;           // eax
	int m;           // esi
	int n;           // eax
	int ii;          // esi
	int v35;         // ebx
	int v36;         // eax
	int v37;         // ebp
	int v38;         // edi
	uint8_t* v39;    // eax
	int v40;         // esi
	uint8_t* v41;    // eax
	int jj;          // eax
	int kk;          // esi
	int v44;         // ecx
	int v45;         // edx
	int v46;         // ebx
	int v47;         // edi
	int v48;         // esi
	int v49;         // edi
	int v51;         // esi
	int v52;         // esi
	int v55;         // ecx
	int v56;         // esi
	int v57;         // eax
	int v58;         // ebp
	int v59;         // esi
	uint8_t* v60;    // eax
	int v61;         // ebx
	int v62;         // edi
	nox_tile_t* v63; // esi
	int v64;         // edi
	int v66;         // esi
	int v67;         // ebp
	nox_tile_t* v68; // edi
	nox_tile_t* v69; // esi
	bool v70;        // cc
	uint8_t* v71;    // eax
	int v72;         // ebx
	int v73;         // edi
	nox_tile_t* v74; // esi
	int v75;         // [esp+10h] [ebp-34h]
	int v76;         // [esp+14h] [ebp-30h]
	int v77;         // [esp+18h] [ebp-2Ch]
	int v78;         // [esp+1Ch] [ebp-28h]
	int v79;         // [esp+20h] [ebp-24h]
	int v80 = 0;     // [esp+24h] [ebp-20h]
	int v81 = 0;     // [esp+28h] [ebp-1Ch]
	int2 v82;        // [esp+2Ch] [ebp-18h]
	int4 v83;        // [esp+34h] [ebp-10h]

	if ((short)a1 < 3) {
		return 0;
	}
	if (!nox_crypt_IsReadOnly()) {
		if (a2) {
			sub_428170((uint32_t*)a2, &v83);
			v76 = v83.field_0 / 23;
			v80 = v83.field_8 / 23;
			v77 = v83.field_4 / 23;
			v81 = v83.field_C / 23;
			v24 = v81;
			v78 = v83.field_8 / 23 - v83.field_0 / 23 + 1;
			v79 = v81 - v83.field_4 / 23 + 1;
		} else {
			v3 = 0;
			v4 = 0;
			v5 = 0;
			for (i = 0; i < ptr_5D4594_2650668_cap * 44; i += 44) {
				if (v4) {
					break;
				}
				v3 = 0;
				a1 = i;
				v7 = ptr_5D4594_2650668;
				while (!*(uint8_t*)(i + *v7)) {
					++v3;
					++v7;
					if (v3 >= ptr_5D4594_2650668_cap) {
						goto LABEL_12;
					}
				}
				v77 = v5;
				v4 = 1;
			LABEL_12:
				++v5;
			}
			if (v3 == ptr_5D4594_2650668_cap && v5 == ptr_5D4594_2650668_cap) {
				return 1;
			}
			v8 = 0;
			v9 = 127;
			for (j = 5588; j >= 0; j -= 44) {
				if (v8) {
					break;
				}
				v11 = 0;
				a1 = j;
				v12 = ptr_5D4594_2650668;
				while (!*(uint8_t*)(j + *v12)) {
					++v11;
					++v12;
					if (v11 >= ptr_5D4594_2650668_cap) {
						goto LABEL_22;
					}
				}
				v81 = v9;
				v8 = 1;
			LABEL_22:
				--v9;
			}
			v13 = 0;
			v14 = 0;
			v15 = ptr_5D4594_2650668;
			do {
				if (v13) {
					break;
				}
				v16 = *v15;
				v17 = 0;
				while (!*v16) {
					++v17;
					v16 += 44;
					if (v17 >= ptr_5D4594_2650668_cap) {
						goto LABEL_30;
					}
				}
				v76 = v14;
				v13 = 1;
			LABEL_30:
				++v14;
				++v15;
			} while (v14 < 128);
			v18 = (uint8_t**)(ptr_5D4594_2650668 + ptr_5D4594_2650668_cap - 1);
			v19 = v80;
			v20 = 0;
			for (k = ptr_5D4594_2650668_cap - 1; k >= 0; --k) {
				if (v20) {
					break;
				}
				v22 = *v18;
				v23 = 0;
				while (!*v22) {
					++v23;
					v22 += 44;
					if (v23 >= ptr_5D4594_2650668_cap) {
						goto LABEL_38;
					}
				}
				v19 = k;
				v20 = 1;
			LABEL_38:
				--v18;
			}
			v24 = v81;
			v80 = v19;
			v78 = v19 - v76 + 1;
			v79 = v81 - v77 + 1;
		}
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v76, 4u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v77, 4u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v78, 4u);
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v79, 4u);
		if (!a2) {
			if (v77 > v24) {
				return 1;
			}

			v26 = v76;
			v27 = v80;
			int v28 = v77;
			a2 = v81 - v77 + 1;
			do {
				if (v26 <= v27) {
					do {
						obj_5D4594_2650668_t* obj = &ptr_5D4594_2650668[v26][v28];

						nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)(&obj->field_0), 1);
						if (obj->field_0 & 0x1) {
							nox_xxx_fileReadWrite_426AC0_file3_fread(&obj->field_1, 16);
							LOBYTE(v75) = 0;
							for (l = obj->field_5; l; l = *(uint32_t*)(l + 16)) {
								LOBYTE(v75) = v75 + 1;
							}
							nox_xxx_fileReadWrite_426AC0_file3_fread(&v75, 1);
							for (m = obj->field_5; m; m = *(uint32_t*)(m + 16)) {
								nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)m, 16);
							}
						}
						if (obj->field_0 & 0x2) {
							nox_xxx_fileReadWrite_426AC0_file3_fread(&obj->field_6, 16);
							LOBYTE(v75) = 0;
							for (n = obj->field_10; n; n = *(uint32_t*)(n + 16)) {
								LOBYTE(v75) = v75 + 1;
							}
							nox_xxx_fileReadWrite_426AC0_file3_fread(&v75, 1);
							for (ii = obj->field_10; ii; ii = *(uint32_t*)(ii + 16)) {
								nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)ii, 16);
							}
						}
						++v26;
					} while (v26 <= v27);
					v26 = v76;
				}
				v28++;
				--a2;
			} while (a2);
			return 1;
		}
		v35 = v77;
		if (v77 > v24) {
			return 1;
		}
		v36 = v76;
	LABEL_61:
		v37 = v36;
		if (v36 > v80) {
			if (++v35 > v81) {
				return 1;
			}
			goto LABEL_61;
		}
		v38 = 23 * v36 + 11;
		while (1) {
			if (!(((uint8_t)v35 + (uint8_t)v37) & 1)) {
				if (v35 & 1) {
					v41 = (uint8_t*)((uint32_t)(ptr_5D4594_2650668[(v38 - 34) / 46]) + 44 * (23 * (v35 + 1) / 46));
					if (!(*v41 & 1)) {
						goto LABEL_75;
					}
					v40 = (int)(v41 + 4);
				} else {
					v39 = (uint8_t*)((uint32_t)(ptr_5D4594_2650668[(v38 - 11) / 46]) + 44 * (23 * v35 / 46));
					if (!(*v39 & 2)) {
						goto LABEL_75;
					}
					v40 = (int)(v39 + 24);
				}
				v82.field_0 = v38;
				v82.field_4 = 23 * v35 + 34;
				if (nox_xxx_wallMath_427F30(&v82, (uint32_t*)a2)) {
					LOBYTE(a1) = 1;
					nox_xxx_fileReadWrite_426AC0_file3_fread(&a1, 1u);
					nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)v40, 0x10u);
					LOBYTE(v75) = 0;
					for (jj = *(uint32_t*)(v40 + 16); jj; jj = *(uint32_t*)(jj + 16)) {
						LOBYTE(v75) = v75 + 1;
					}
					nox_xxx_fileReadWrite_426AC0_file3_fread(&v75, 1u);
					for (kk = *(uint32_t*)(v40 + 16); kk; kk = *(uint32_t*)(kk + 16)) {
						nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)kk, 0x10u);
					}
					goto LABEL_76;
				}
			}
		LABEL_75:
			LOBYTE(a1) = 0;
			nox_xxx_fileReadWrite_426AC0_file3_fread(&a1, 1u);
		LABEL_76:
			++v37;
			v38 += 23;
			if (v37 > v80) {
				v36 = v76;
				if (++v35 > v81) {
					return 1;
				}
				goto LABEL_61;
			}
		}
	}
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v76, 4u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v77, 4u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v78, 4u);
	nox_xxx_fileReadWrite_426AC0_file3_fread(&v79, 4u);
	if (!a2) {
		for (int ll = 0; ll < ptr_5D4594_2650668_cap; ll++) {
			for (int mm = 0; mm < ptr_5D4594_2650668_cap; mm++) {
				*(uint8_t*)&ptr_5D4594_2650668[mm][ll] = 0;
			}
		}
		v55 = v77;
		v81 = v77;
		if (v77 < v77 + v79) {
			v56 = v78;
			a2 = 44 * v77;
			v57 = v76;
			do {
				v58 = v57;
				if (v57 < v56 + v57) {
					do {
						v59 = a2;
						nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)(a2 + (uint32_t)(ptr_5D4594_2650668[v58])),
																 1u);
						v60 = (uint8_t*)(v59 + (uint32_t)(ptr_5D4594_2650668[v58]));
						if (*v60 & 1) {
							nox_xxx_fileReadWrite_426AC0_file3_fread(v60 + 4, 0x10u);
							nox_xxx_fileReadWrite_426AC0_file3_fread(&v75, 1u);
							if ((uint8_t)v75) {
								v61 = 0;
								v62 = (uint32_t)(ptr_5D4594_2650668[v58]) + v59 + 4;
								if ((uint8_t)v75) {
									do {
										v63 = nox_xxx_tileListAddNewSubtile_422160(0, 0, 0, 0);
										nox_xxx_fileReadWrite_426AC0_file3_fread(v63, 0x10u);
										((nox_tile_t*)v62)->next = v63;
										++v61;
										v62 = (int)v63;
									} while (v61 < (unsigned char)v75);
								}
							} else {
								*(uint32_t*)((uint32_t)(ptr_5D4594_2650668[v58]) + a2 + 20) = 0;
							}
						}
						v71 = (uint8_t*)((uint32_t)(ptr_5D4594_2650668[v58]) + a2);
						if (*v71 & 2) {
							nox_xxx_fileReadWrite_426AC0_file3_fread(v71 + 24, 0x10u);
							nox_xxx_fileReadWrite_426AC0_file3_fread(&v75, 1u);
							if ((uint8_t)v75) {
								v72 = 0;
								v73 = (uint32_t)(ptr_5D4594_2650668[v58]) + a2 + 24;
								if ((uint8_t)v75) {
									do {
										v74 = nox_xxx_tileListAddNewSubtile_422160(0, 0, 0, 0);
										nox_xxx_fileReadWrite_426AC0_file3_fread(v74, 0x10u);
										((nox_tile_t*)v73)->next = v74;
										++v72;
										v73 = (int)v74;
									} while (v72 < (unsigned char)v75);
								}
							} else {
								*(uint32_t*)((uint32_t)(ptr_5D4594_2650668[v58]) + a2 + 40) = 0;
							}
						}
						v56 = v78;
						v57 = v76;
						++v58;
					} while (v58 < v78 + v76);
					v55 = v77;
				}
				v70 = ++v81 < v55 + v79;
				a2 += 44;
			} while (v70);
		}
		return 1;
	}
	sub_428170((uint32_t*)a2, &v83);
	v44 = v83.field_0 / 23;
	v76 = v83.field_0 / 23;
	v45 = v83.field_4 / 23;
	v77 = v83.field_4 / 23;
	v46 = v83.field_4 / 23;
	if (v83.field_4 / 23 >= v83.field_4 / 23 + v79) {
		return 1;
	}
	v47 = v78;
	do {
		a2 = v44;
		if (v44 < v47 + v44) {
			v81 = 23 * v44;
			v48 = 23 * v44;
			do {
				nox_xxx_fileReadWrite_426AC0_file3_fread(&a1, 1u);
				if ((uint8_t)a1) {
					if (v46 & 1) {
						v64 = (v48 - 23) / 46;
						v66 = (v46 + 23) / 46;
						if (nox_common_gameFlags_check_40A5C0(0x400000)) {
							v52 = *nox_xxx_tileAllocTileInCoordList_5040A0(v64, v66, COERCE_FLOAT(1));
						} else {
							*(uint8_t*)((uint32_t)(ptr_5D4594_2650668[v64]) + 44 * v66) |= 1u;
							v52 = (uint32_t)(ptr_5D4594_2650668[v64]) + 44 * v66 + 4;
						}
					} else {
						v49 = v48 / 46;
						v51 = v46 / 46;
						if (nox_common_gameFlags_check_40A5C0(0x400000)) {
							v52 = *nox_xxx_tileAllocTileInCoordList_5040A0(v49, v51, COERCE_FLOAT(2));
						} else {
							*(uint8_t*)((uint32_t)(ptr_5D4594_2650668[v49]) + 44 * v51) |= 2u;
							v52 = (uint32_t)(ptr_5D4594_2650668[v49]) + 44 * v51 + 24;
						}
					}
					nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)v52, 0x10u);
					nox_xxx_fileReadWrite_426AC0_file3_fread(&v75, 1u);
					if ((uint8_t)v75) {
						v67 = 0;
						v68 = (nox_tile_t*)v52;
						if ((uint8_t)v75) {
							do {
								v69 = nox_xxx_tileListAddNewSubtile_422160(0, 0, 0, 0);
								nox_xxx_fileReadWrite_426AC0_file3_fread(v69, 0x10u);
								v68->next = v69;
								++v67;
								v68 = v69;
							} while (v67 < (unsigned char)v75);
						}
					} else {
						*(uint32_t*)(v52 + 16) = 0;
					}
				}
				v47 = v78;
				v44 = v76;
				v48 = v81 + 23;
				v70 = ++a2 < v78 + v76;
				v81 += 23;
			} while (v70);
			v45 = v77;
		}
		++v46;
	} while (v46 < v45 + v79);
	return 1;
}

//----- (00423930) --------------------------------------------------------
void set_bitmask_flags_from_plus_separated_names_423930(const char* input, uint32_t* bitmask,
														const char** allowed_names) {
	char input_copy[256];
	strcpy(input_copy, input);
	if (strncmp(input_copy, "NULL", 4u) == 0) {
		return;
	}

	char* cur_value = strtok(input_copy, "+");
	while (cur_value) {
		set_one_bitmask_flag_by_name_4239C0(cur_value, bitmask, (char**)allowed_names);
		cur_value = strtok(0, "+");
	}
}

// 424FE7: variable 'v34' is possibly undefined
// 424F00: using guessed type char var_100[256];

//----- (00425790) --------------------------------------------------------
int sub_425790(int* a1, uint32_t* a2) {
	int v2;     // esi
	int v3;     // ebx
	int* v4;    // eax

	v2 = 0;
	v3 = a2[2];
	v4 = (int*)nox_common_list_getNext_425940(a1);
	if (!v4) {
		nox_common_list_append_4258E0((int)a1, a2);
		return v2;
	}
	while (v3 > v4[2]) {
		++v2;
		v4 = nox_common_list_getNext_425940(v4);
		if (!v4) {
			nox_common_list_append_4258E0((int)a1, a2);
			return v2;
		}
	}
	nox_common_list_append_4258E0((int)v4, a2);
	return v2;
}

//----- (004257F0) --------------------------------------------------------
void sub_4257F0(int* a1, uint32_t* a2) {
	int v2;  // esi
	int* v3; // eax

	v2 = a2[2];
	v3 = (int*)nox_common_list_getNext_425940(a1);
	if (!v3) {
		nox_common_list_append_4258E0((int)a1, a2);
		return;
	}
	while (v3[2] > v2) {
		v3 = (int*)nox_common_list_getNext_425940(v3);
		if (!v3) {
			nox_common_list_append_4258E0((int)a1, a2);
			return;
		}
	}
	nox_common_list_append_4258E0((int)v3, a2);
}

//----- (004258E0) --------------------------------------------------------
void nox_common_list_append_4258E0(nox_list_item_t* list, nox_list_item_t* cur) {
	if (!list || !cur) {
		abort();
	}
	nox_list_item_t* it = list->field_1;

	// FIXME: in some cases 'it' is null, which suggests that some lists are not initialized properly
	//        auto-initializing them however leads to more serious issues like double-free

	//	if (!it && !list->field_0 && !list->field_2) {
	//		nox_common_list_clear_425760(list);
	//		it = list->field_1;
	//	}

	cur->field_0 = list;
	cur->field_1 = it;

	list->field_1 = cur;
	if (it) { // see above note
		it->field_0 = cur;
	}
}

//----- (00425AD0) --------------------------------------------------------
nox_player_team_t* sub_425AD0(int a1, wchar2_t* a2) {
	nox_player_team_t* v2; // esi

	v2 = 0;
	if (!sub_425AA0(a1)) {
		v2 = calloc(1, sizeof(nox_player_team_t));
		v2->id = a1;
		nox_wcscpy(v2->name, a2);
		v2->team = 0;
		sub_425770(v2);
		nox_common_list_clear_425760(&v2->members);
		nox_common_list_append_4258E0((int)getMemAt(0x5D4594, 599460), &v2->list);
	}
	return v2;
}

//----- (00425B30) --------------------------------------------------------
void sub_425B30(nox_player_team_t* a1, int a2) {
	nox_player_team_member_t* v2; // eax
	nox_player_team_member_t* v3; // esi

	v2 = calloc(1, sizeof(nox_player_team_member_t));
	v3 = v2;
	v2->player_ind = a2;
	sub_425770(v2);
	nox_common_list_append_4258E0(&a1->members, &v3->list);
}

//----- (00425CA0) --------------------------------------------------------
char* sub_425CA0(int a1, int a2) {
	char* result; // eax
	int v3;       // ebx
	int v4;       // ebp
	int v5;       // ebp
	int v6;       // eax
	int v7;       // eax
	int v8;       // esi
	int v9;       // eax
	int v10;      // eax
	int v11;      // eax
	int v12;      // [esp+8h] [ebp+4h]
	int v13;      // [esp+Ch] [ebp+8h]

	result = (char*)nox_common_gameFlags_check_40A5C0(0x2000);
	if (result) {
		result = (char*)nox_common_gameFlags_check_40A5C0(4096);
		if (!result) {
			if (a1) {
				v3 = a2;
				if (*(int*)(a1 + 4648) == -1) {
					v4 = (dword_5d4594_608316)++;
					v13 = v4;
					v5 = 32 * v4;
					strcpy((char*)getMemAt(0x5D4594, 600124 + v5), (const char*)(a1 + 2096));
					if (*(uint8_t*)(v3 + 2064) == 31) {
						v6 = nox_xxx_net_getIP_554200(0);
					} else {
						v6 = nox_xxx_net_getIP_554200(*(unsigned char*)(a1 + 2064) + 1);
					}
					*getMemU32Ptr(0x5D4594, 600136 + v5) = htonl(v6);
					*getMemU32Ptr(0x5D4594, 600140 + v5) = *(uint32_t*)(a1 + 2068);
					*getMemU8Ptr(0x5D4594, 600144 + v5) = *(uint8_t*)(a1 + 2251);
					*(uint32_t*)(a1 + 4648) = v13;
				} else {
					v13 = *(uint32_t*)(a1 + 4648);
				}
				if (v3) {
					if (*(int*)(v3 + 4648) == -1) {
						v12 = (dword_5d4594_608316)++;
						strcpy((char*)getMemAt(0x5D4594, 600124 + 32 * v13), (const char*)(v3 + 2096));
						if (*(uint8_t*)(v3 + 2064) == 31) {
							v7 = nox_xxx_net_getIP_554200(0);
							v8 = v12;
							*getMemU32Ptr(0x5D4594, 600136 + 32 * v13) = htonl(v7);
						} else {
							v9 = nox_xxx_net_getIP_554200(*(unsigned char*)(v3 + 2064) + 1);
							v8 = v12;
							*getMemU32Ptr(0x5D4594, 600136 + 32 * v12) = htonl(v9);
						}
						v10 = 32 * v8;
						*getMemU32Ptr(0x5D4594, 600140 + v10) = *(uint32_t*)(v3 + 2068);
						*getMemU8Ptr(0x5D4594, 600144 + v10) = *(uint8_t*)(v3 + 2251);
						*(uint32_t*)(v3 + 4648) = v8;
					} else {
						v12 = *(uint32_t*)(v3 + 4648);
					}
				} else {
					LOBYTE(v12) = -1;
				}
				v11 = dword_5d4594_739392;
				*getMemU8Ptr(0x5D4594, 608320 + 2 * dword_5d4594_739392) = v13;
				*getMemU8Ptr(0x5D4594, 608321 + 2 * v11) = v12;
				dword_5d4594_739392 = v11 + 1;
				result = *(char**)&dword_5d4594_608316;
				if (dword_5d4594_608316 >= 0xFFu) {
					result = nox_xxx_net_4263C0();
				}
			}
		}
	}
	return result;
}

//----- (00425F10) --------------------------------------------------------
void sub_425F10(nox_playerInfo* pl) {
	int a1 = pl;
	int result;  // eax
	int v2;      // ebx
	int v3;      // ecx
	int v4;      // ebp
	uint8_t* v5; // edi
	int v6;      // ebp
	bool v7;     // zf
	int v8;      // eax
	int v9;      // eax
	int v10;     // eax
	int v11;     // eax
	int v12;     // [esp+8h] [ebp+4h]

	result = nox_common_gameFlags_check_40A5C0(0x2000);
	if (result) {
		result = nox_common_gameFlags_check_40A5C0(4096);
		if (!result) {
			v2 = a1;
			if (a1) {
				result = *(uint32_t*)(a1 + 4648);
				v3 = -1;
				if (result == -1) {
					v4 = (dword_5d4594_608316)++;
					v12 = v4;
					v5 = (uint8_t*)(v2 + 2096);
					v6 = 32 * v4;
					do {
						if (!v3) {
							break;
						}
						v7 = *v5++ == 0;
						--v3;
					} while (!v7);
					memcpy(getMemAt(0x5D4594, 600124 + v6), &v5[v3 + 1], ~v3);
					if (*(uint8_t*)(v2 + 2064) == 31) {
						v8 = nox_xxx_net_getIP_554200(0);
						*getMemU32Ptr(0x5D4594, 600136 + v6) = htonl(v8);
						if (nox_common_getEngineFlag(NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
							*getMemU8Ptr(0x5D4594, 600152 + v6) = 0;
							goto LABEL_18;
						}
						v9 = *(uint32_t*)(v2 + 3680);
						if (v9 & 1 && !(v9 & 0x20)) {
							*getMemU8Ptr(0x5D4594, 600152 + v6) = 0;
							goto LABEL_18;
						}
					} else {
						v10 = nox_xxx_net_getIP_554200(*(unsigned char*)(v2 + 2064) + 1);
						*getMemU32Ptr(0x5D4594, 600136 + v6) = htonl(v10);
						v11 = *(uint32_t*)(v2 + 3680);
						if (v11 & 1 && !(v11 & 0x20)) {
							*getMemU8Ptr(0x5D4594, 600152 + v6) = 0;
							goto LABEL_18;
						}
					}
					*getMemU8Ptr(0x5D4594, 600152 + v6) = 1;
				LABEL_18:
					*getMemU32Ptr(0x5D4594, 600140 + v6) = *(uint32_t*)(v2 + 2068);
					*getMemU8Ptr(0x5D4594, 600144 + v6) = *(uint8_t*)(v2 + 2251);
					*getMemU32Ptr(0x5D4594, 600148 + v6) = time(0);
					result = v12;
					*getMemU8Ptr(0x5D4594, 600145 + v6) = 1;
					*(uint32_t*)(v2 + 4648) = v12;
				}
			}
		}
	}
}

//----- (004263C0) --------------------------------------------------------
char* nox_xxx_net_4263C0() {
	char* result; // eax
	char* i;      // eax
	char* v2;     // eax
	int j;        // esi

	result = (char*)nox_common_gameFlags_check_40A5C0(0x2000);
	if (result) {
		result = (char*)nox_common_gameFlags_check_40A5C0(4096);
		if (!result) {
			sub_4282F0((int)getMemAt(0x5D4594, 599476), (int)getMemAt(0x5D4594, 600124),
					   *(size_t*)&dword_5d4594_608316);
			sub_428540((int)getMemAt(0x5D4594, 599476), (char*)getMemAt(0x5D4594, 608320), *(int*)&dword_5d4594_739392);
			*getMemU32Ptr(0x5D4594, 599504) = time(0) - dword_5d4594_600116;
			sub_428810((int)getMemAt(0x5D4594, 599476), 1);
			memset(getMemAt(0x5D4594, 600124), 0, 0x2000u);
			memset(getMemAt(0x5D4594, 608320), 0, 0x20000u);
			dword_5d4594_608316 = 0;
			dword_5d4594_739392 = 0;
			for (i = nox_common_playerInfoGetFirst_416EA0(); i; i = nox_common_playerInfoGetNext_416EE0((int)i)) {
				*((uint32_t*)i + 1162) = -1;
			}
			v2 = nox_common_playerInfoFromNum_417090(31);
			if (v2) {
				sub_425F10((int)v2);
			}
			result = nox_common_playerInfoGetFirst_416EA0();
			for (j = (int)result; result; j = (int)result) {
				if (*(uint8_t*)(j + 2064) != 31) {
					sub_425F10(j);
				}
				result = nox_common_playerInfoGetNext_416EE0(j);
			}
		}
	}
	return result;
}

//----- (004264D0) --------------------------------------------------------
int sub_4264D0() {
	char* i; // esi

	if (!nox_common_gameFlags_check_40A5C0(0x2000) || nox_common_gameFlags_check_40A5C0(4096)) {
		if (nox_common_gameFlags_check_40A5C0(4096)) {
			*getMemU32Ptr(0x5D4594, 739416) = time(0) - dword_5d4594_600116;
		}
	} else {
		for (i = nox_common_playerInfoGetFirst_416EA0(); i; i = nox_common_playerInfoGetNext_416EE0((int)i)) {
			sub_425E90((int)i, 1);
		}
		*getMemU32Ptr(0x5D4594, 599504) = time(0) - dword_5d4594_600116;
	}
	if (!nox_common_gameFlags_check_40A5C0(4096)) {
		return sub_428810((int)getMemAt(0x5D4594, 599476), 2);
	}
	sub_4285C0(getMemI16Ptr(0x5D4594, 739396));
	return sub_428890(getMemI16Ptr(0x5D4594, 739396));
}

//----- (00427500) --------------------------------------------------------
void nox_xxx_comJournalEntryAdd_427500(nox_object_t* a1p, char* a2, short a3) {
	int a1 = a1p;
	int v3;      // esi
	uint8_t* v4; // eax

	v3 = *(uint32_t*)(*(uint32_t*)(a1 + 748) + 276);
	v4 = nox_xxx_journalEntryAdd_427490(v3, a2, a3);
	if (v4) {
		if (*(uint8_t*)(v3 + 2064) == 31) {
			nox_xxx_cliBuildJournalString_469BC0();
		} else {
			nox_xxx_netSendJournalAdd_4D9440(*(unsigned char*)(v3 + 2064), (int)v4);
		}
	}
}

//----- (00427630) --------------------------------------------------------
void nox_xxx_comJournalEntryRemove_427630(int a1, const char* a2) {
	int v2; // esi

	v2 = *(uint32_t*)(*(uint32_t*)(a1 + 748) + 276);
	if (nox_xxx_journalEntryRemove_427590(v2, a2)) {
		if (*(uint8_t*)(v2 + 2064) == 31) {
			nox_xxx_cliBuildJournalString_469BC0();
		} else {
			nox_xxx_netSendJournalRemove_4D94A0(*(unsigned char*)(v2 + 2064), a2);
		}
	}
}

//----- (00427680) --------------------------------------------------------
int nox_xxx_comRemoveEntryAll_427680(const char* a1) {
	int result; // eax
	int i;      // esi

	result = nox_xxx_getFirstPlayerUnit_4DA7C0();
	for (i = result; result; i = result) {
		nox_xxx_comJournalEntryRemove_427630(i, a1);
		result = nox_xxx_getNextPlayerUnit_4DA7F0(i);
	}
	return result;
}

//----- (004277B0) --------------------------------------------------------
// This removes player's journal with matching bitmask
//----- (00427DF0) --------------------------------------------------------
int sub_427DF0(int a1, int* a2, float a3) {
	double v3; // st7
	double v4; // st7
	double v6; // st7
	float v7;  // [esp+Ch] [ebp-1Ch]
	float v8;  // [esp+10h] [ebp-18h]
	float v9;  // [esp+10h] [ebp-18h]
	float v10; // [esp+10h] [ebp-18h]
	float v11; // [esp+14h] [ebp-14h]
	float v12; // [esp+14h] [ebp-14h]
	float v13; // [esp+14h] [ebp-14h]
	float v14; // [esp+18h] [ebp-10h]
	float v15; // [esp+1Ch] [ebp-Ch]
	float v16; // [esp+20h] [ebp-8h]
	float v17; // [esp+24h] [ebp-4h]
	float v18; // [esp+30h] [ebp+8h]

	v16 = (double)*a2;
	v17 = (double)a2[1];
	v8 = (double)a2[2] - v16;
	v3 = (double)a2[3] - v17;
	v11 = v3;
	v7 = nox_double2float(sqrt(v3 * v11 + v8 * v8));
	v14 = v8 / v7;
	v4 = v11 / v7;
	v15 = v4;
	v9 = (double)*(int*)a1 - v16;
	v12 = (double)*(int*)(a1 + 4) - v17;
	if (nox_double2float(fabs(v9 * -v4 + v12 * v14)) > a3) {
		return 0;
	}
	v6 = v12 * v15 + v9 * v14;
	v18 = v6;
	if (v6 > v7) {
		return 0;
	}
	if (v18 < 0.0) {
		return 0;
	}
	v10 = v18 * v14 + v16;
	v13 = v18 * v15 + v17;
	*(uint32_t*)a1 = nox_float2int(v10);
	*(uint32_t*)(a1 + 4) = nox_float2int(v13);
	return 1;
}
