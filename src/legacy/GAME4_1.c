#include <math.h>

#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__system__ctrlevnt.h"
#include "common__binfile.h"
#include "common__crypt.h"
#include "common__net_list.h"
#include "common__random.h"
#include "operators.h"
#include "common__system__team.h"
#include "server__gamemech__explevel.h"
#include "server__magic__plyrspel.h"
#include "server__system__trade.h"

#include "client__gui__window.h"
#include "client__video__draw_common.h"
#include "common__magic__speltree.h"
#include "server__script__script.h"

extern uint32_t dword_5d4594_3835364;
extern uint32_t dword_5d4594_1599708;
extern uint32_t dword_5d4594_1599688;
extern uint32_t dword_587000_234176;
extern uint32_t dword_5d4594_2487244;
extern uint32_t dword_5d4594_1599696;
extern uint32_t dword_587000_237036;
extern void* nox_alloc_pendingOwn_2386916;
extern uint32_t dword_5d4594_2386228;
extern void* nox_alloc_spawn_2386216;
extern uint32_t dword_587000_230092;
extern uint32_t dword_5d4594_3835348;
extern void* nox_alloc_tradeSession_2386492;
extern uint32_t dword_5d4594_2386564;
extern uint32_t dword_5d4594_2386920;
extern void* nox_alloc_monsterList_2386220;
extern uint32_t dword_5d4594_2386500;
extern uint32_t dword_5d4594_2386576;
extern uint32_t dword_5d4594_2386212;
extern void* nox_alloc_tradeItems_2386496;
extern uint32_t dword_5d4594_2386224;

extern uint32_t nox_tile_def_cnt;
extern nox_tileDef_t nox_tile_defs_arr[176];

void* nox_monsterBin_head_2386924 = 0;

// 509BEA: variable 'v0' is possibly undefined

//----- (00510E60) --------------------------------------------------------
signed int nox_xxx_updateSentryGlobe_510E60(int a1) {
	signed int result; // eax
	int v2;            // edi
	float v3;          // eax
	float v4;          // ecx
	float v5;          // eax
	float v6;          // ecx
	float2 a2;         // [esp+8h] [ebp-30h]
	int v8[2];         // [esp+10h] [ebp-28h]
	float4 a1a;        // [esp+18h] [ebp-20h]
	float4 v10;        // [esp+28h] [ebp-10h]

	result = *(uint32_t*)(a1 + 16);
	v2 = *(uint32_t*)(a1 + 748);
	if (result >= 0) {
		*(uint32_t*)(a1 + 500) = 0;
		*(uint32_t*)(a1 + 496) = dword_5d4594_2386564;
		if (dword_5d4594_2386564) {
			*(uint32_t*)(dword_5d4594_2386564 + 500) = a1;
		}
		dword_5d4594_2386564 = a1;
		result = *(uint32_t*)(a1 + 16) | 0x80000000;
		*(uint32_t*)(a1 + 16) = result;
	}
	if (*(uint8_t*)(a1 + 16) & 0x20) {
		result = (signed int)nox_xxx_sentryUpdateList_510FD0((uint32_t*)a1);
	}
	if (*(uint32_t*)(a1 + 16) & 0x1000000) {
		v3 = *(float*)(a1 + 60);
		a1a.field_0 = *(float*)(a1 + 56);
		a1a.field_4 = v3;
		a1a.field_8 = cos(*(float*)v2) * 600.0 + *(float*)(a1 + 56);
		a1a.field_C = sin(*(float*)v2) * 600.0 + *(float*)(a1 + 60);
		if (nox_xxx_mapTraceRay_535250(&a1a, &a2, 0, 5)) {
			v4 = a1a.field_C;
			*(float*)(a1 + 156) = a1a.field_8;
			*(float*)(a1 + 160) = v4;
		} else {
			v5 = a2.field_0;
			v6 = a2.field_4;
			*(float*)(a1 + 156) = a2.field_0;
			*(float*)(a1 + 160) = v6;
			a1a.field_8 = v5;
			a1a.field_C = v6;
		}
		*(float*)v2 = *(float*)(v2 + 8) + *(float*)v2;
		if (a1a.field_0 >= (double)a1a.field_8) {
			v10.field_8 = a1a.field_0;
			v10.field_0 = a1a.field_8;
		} else {
			v10.field_0 = a1a.field_0;
			v10.field_8 = a1a.field_8;
		}
		if (a1a.field_4 >= (double)a1a.field_C) {
			v10.field_C = a1a.field_4;
			v10.field_4 = a1a.field_C;
		} else {
			v10.field_4 = a1a.field_4;
			v10.field_C = a1a.field_C;
		}
		v8[0] = a1;
		v8[1] = (int)&a1a;
		nox_xxx_getUnitsInRect_517C10(&v10, nox_xxx_sentry_511020, (int)v8);
	} else {
		*(uint32_t*)v2 = *(uint32_t*)(v2 + 4);
	}
	return result;
}

//----- (00511100) --------------------------------------------------------
void sub_511100(int a1) {
	int v1;    // edi
	char* v2;  // eax
	int v3;    // esi
	double v4; // st7
	double v5; // st7
	float v6;  // [esp+8h] [ebp-20h]
	float v7;  // [esp+Ch] [ebp-1Ch]
	float v8;  // [esp+14h] [ebp-14h]
	float v9;  // [esp+18h] [ebp-10h]
	float v10; // [esp+1Ch] [ebp-Ch]
	float v11; // [esp+20h] [ebp-8h]
	float i;   // [esp+24h] [ebp-4h]
	float v13; // [esp+2Ch] [ebp+4h]

	v1 = a1;
	v2 = nox_common_playerInfoFromNum_417090(a1);
	v3 = dword_5d4594_2386564;
	v4 = (double)*((unsigned short*)v2 + 5);
	v9 = *((float*)v2 + 908) - v4;
	v13 = (double)*((unsigned short*)v2 + 6);
	v10 = *((float*)v2 + 909) - v13;
	v11 = v4 + *((float*)v2 + 908);
	for (i = v13 + *((float*)v2 + 909); v3; v3 = *(uint32_t*)(v3 + 496)) {
		if (*(uint32_t*)(v3 + 16) & 0x1000000) {
			if (*(float*)(v3 + 56) >= (double)*(float*)(v3 + 156)) {
				v5 = *(float*)(v3 + 56);
				v6 = *(float*)(v3 + 156);
			} else {
				v5 = *(float*)(v3 + 156);
				v6 = *(float*)(v3 + 56);
			}
			if (*(float*)(v3 + 60) >= (double)*(float*)(v3 + 160)) {
				v8 = *(float*)(v3 + 60);
				v7 = *(float*)(v3 + 160);
			} else {
				v7 = *(float*)(v3 + 60);
				v8 = *(float*)(v3 + 160);
			}
			if (v9 < v5 && v11 > (double)v6 && v10 < (double)v8 && i > (double)v7) {
				sub_511250(v1, (float*)v3);
			}
		} else {
			**(uint32_t**)(v3 + 748) = *(uint32_t*)(*(uint32_t*)(v3 + 748) + 4);
		}
	}
}

//----- (005118A0) --------------------------------------------------------
int nox_xxx_updateObjectsVelocity_5118A0(float step) {
	int i;             // esi
	int result;        // eax
	int j;             // esi
	double v4;         // st7
	float v5;          // ecx
	float* v6;         // edi
	unsigned char* v7; // edx
	char v8;           // al
	int v9;            // eax
	double v10;        // st7
	double v11;        // st6
	float v12;         // [esp+8h] [ebp-24h]
	float v13;         // [esp+10h] [ebp-1Ch]
	float2 v15;        // [esp+14h] [ebp-18h]
	float4 v16;        // [esp+1Ch] [ebp-10h]

	if (!*getMemU32Ptr(0x5D4594, 2386580)) {
		*getMemU32Ptr(0x5D4594, 2386580) = nox_xxx_getNameId_4E3AA0("SmallFlameCleanse");
		*getMemU32Ptr(0x5D4594, 2386584) = nox_xxx_getNameId_4E3AA0("SmallFlameCleanse");
		*getMemU32Ptr(0x5D4594, 2386588) = nox_xxx_getNameId_4E3AA0("MediumFlameCleanse");
		*getMemU32Ptr(0x5D4594, 2386592) = nox_xxx_getNameId_4E3AA0("FlameCleanse");
		*getMemU32Ptr(0x5D4594, 2386596) = nox_xxx_getNameId_4E3AA0("LargeFlameCleanse");
		*getMemU32Ptr(0x5D4594, 2386600) = nox_xxx_getNameId_4E3AA0("SmallBlueFlameCleanse");
		*getMemU32Ptr(0x5D4594, 2386604) = nox_xxx_getNameId_4E3AA0("SmallBlueFlameCleanse");
		*getMemU32Ptr(0x5D4594, 2386608) = nox_xxx_getNameId_4E3AA0("MediumBlueFlameCleanse");
		*getMemU32Ptr(0x5D4594, 2386612) = nox_xxx_getNameId_4E3AA0("BlueFlameCleanse");
		*getMemU32Ptr(0x5D4594, 2386616) = nox_xxx_getNameId_4E3AA0("LargeBlueFlameCleanse");
	}
	for (i = sub_537740(); i; i = sub_537750(i)) {
		sub_5481C0(i);
	}
	nox_xxx_updateSprings_5113A0();
	result = sub_537740();
	for (j = result; result; j = result) {
		if (*(uint8_t*)(j + 16) & 2 || *(uint8_t*)(j + 8) & 2 && nox_xxx_checkMobAction_50A0D0(j, 67)) {
			*(uint32_t*)(j + 100) = 0;
			*(uint32_t*)(j + 96) = 0;
			*(uint32_t*)(j + 84) = 0;
			*(uint32_t*)(j + 80) = 0;
		} else {
			if (nox_xxx_testUnitBuffs_4FF350(j, 5) || nox_xxx_testUnitBuffs_4FF350(j, 25) ||
				nox_xxx_testUnitBuffs_4FF350(j, 28)) {
				v4 = *(float*)(j + 96);
				v13 = *(float*)(j + 100);
			} else {
				v4 = *(float*)(j + 96) + *(float*)(j + 88);
				v13 = *(float*)(j + 100) + *(float*)(j + 92);
			}
			v5 = *(float*)(j + 64);
			v6 = (float*)(j + 64);
			// update velocity
			*(float*)(j + 80) += (v4 - *(float*)(j + 80) * *(float*)(j + 112)) * step;
			*(float*)(j + 84) += (v13 - *(float*)(j + 84) * *(float*)(j + 112)) * step;
			v16.field_0 = v5;
			v16.field_4 = *(float*)(j + 68);
			v7 = getMemAt(0x5D4594, 2386580);
			// calc new pos
			v16.field_8 = step * *(float*)(j + 80) + *(float*)(j + 64);
			v16.field_C = step * *(float*)(j + 84) + *(float*)(j + 68);
			v8 = (*(uint32_t*)(j + 16) >> 12) & 4 | 1;
			while (*(unsigned short*)(j + 4) != *(uint32_t*)v7) {
				v7 += 4;
				if ((int)v7 >= (int)getMemAt(0x5D4594, 2386620)) {
					goto LABEL_20;
				}
			}
			v8 = (*(uint32_t*)(j + 16) >> 12) & 4 | 0x41;
		LABEL_20:
			if (nox_xxx_mapTraceRay_535250(&v16, 0, 0, v8)) {
				// sets new pos
				*(float*)(j + 64) = v16.field_8;
				*(float*)(j + 68) = v16.field_C;
			}
			v9 = *(uint32_t*)(j + 16);
			if (!(v9 & 0x4000) && *(uint32_t*)(j + 556) && nox_xxx_tileNFromPoint_411160((float2*)(j + 64)) == 6) {
				v15.field_0 = 0.0;
				v15.field_4 = 0.0;
				nox_xxx_collSysAddCollision_548630(j, 6u, &v15);
			}
			v10 = *v6 - *(float*)(j + 56);
			if (v10 < 0.0) {
				v10 = -v10;
			}
			v11 = *(float*)(j + 68) - *(float*)(j + 60);
			if (v11 < 0.0) {
				v11 = -v11;
			}
			if (v10 > 0.0099999998 || (v12 = v11, v12 > 0.0099999998)) {
				nox_xxx_unitNeedSync_4E44F0(j);
				nox_xxx_objectUnkUpdateCoords_4E7290(j);
				nox_xxx_moveUpdateSpecial_517970(j);
			}
		}
		result = sub_537750(j);
	}
	return result;
}

//----- (00514110) --------------------------------------------------------
void nox_xxx_monsterWalkTo_514110(nox_object_t* obj, float x, float y) {
	int a1 = obj;
	int* result; // eax
	int* v4;     // eax

	result = *(int**)(a1 + 16);
	if (SBYTE1(result) >= 0 && *(uint8_t*)(a1 + 8) & 2) {
		nox_xxx_monsterClearActionStack_50A3A0(a1);
		v4 = nox_xxx_monsterPushAction_50A260(a1, 32);
		if (v4) {
			v4[1] = 8;
		}
		result = nox_xxx_monsterPushAction_50A260(a1, 8);
		if (result) {
			((float*)result)[1] = x;
			((float*)result)[2] = y;
			result[3] = 0;
		}
	}
}

//----- (00515680) --------------------------------------------------------
void nox_xxx_monsterGoPatrol_515680(nox_object_t* a1p, void* a2p) {
	int a1 = a1p;
	int a2 = a2p;
	int v2;    // ebx
	int v3;    // eax
	int* v4;   // edi
	float2 v5; // [esp+8h] [ebp-8h]

	v2 = *(uint32_t*)(a1 + 748);
	if (a1) {
		if (*(uint8_t*)(a1 + 8) & 2) {
			v3 = *(uint32_t*)(a1 + 16);
			if ((v3 & 0x8000) == 0) {
				v5.field_0 = *(float*)(a2 + 8) - *(float*)a2;
				v5.field_4 = *(float*)(a2 + 12) - *(float*)(a2 + 4);
				nox_xxx_monsterClearActionStack_50A3A0(a1);
				v4 = nox_xxx_monsterPushAction_50A260(a1, 4);
				if (v4) {
					v4[1] = *(uint32_t*)a2;
					v4[2] = *(uint32_t*)(a2 + 4);
					v4[3] = nox_xxx_math_509ED0(&v5);
				}
				*(uint32_t*)(v2 + 1312) = *(uint32_t*)(a2 + 16);
			}
		}
	}
}

//----- (00515A30) --------------------------------------------------------
void nox_xxx_monsterActionMelee_515A30(nox_object_t* a1p, float2* a2) {
	int a1 = a1p;
	int v2;    // eax
	int* v3;   // eax
	float* v4; // edi
	float* v5; // eax

	if (a1) {
		if (*(uint8_t*)(a1 + 8) & 2) {
			v2 = *(uint32_t*)(a1 + 16);
			if ((v2 & 0x8000) == 0) {
				if (nox_xxx_monsterCanMelee_534220(a1)) {
					nox_xxx_monsterClearActionStack_50A3A0(a1);
					v3 = nox_xxx_monsterPushAction_50A260(a1, 32);
					if (v3) {
						v3[1] = 16;
					}
					nox_xxx_monsterPushAction_50A260(a1, 16);
					v4 = (float*)nox_xxx_monsterPushAction_50A260(a1, 51);
					if (v4) {
						v4[1] = sub_534470(a1) + *(float*)(a1 + 176);
						v4[3] = a2->field_0;
						v4[4] = a2->field_4;
					}
					v5 = (float*)nox_xxx_monsterPushAction_50A260(a1, 7);
					if (v5) {
						v5[1] = a2->field_0;
						v5[2] = a2->field_4;
						v5[3] = 0;
					}
				}
			}
		}
	}
}

//----- (00515B80) --------------------------------------------------------
void nox_xxx_monsterMissileAttack_515B80(nox_object_t* a1p, float2* a2) {
	int a1 = a1p;
	int v2;  // eax
	int* v3; // eax
	int* v4; // eax

	if (a1) {
		if (a2) {
			if (*(uint8_t*)(a1 + 8) & 2) {
				v2 = *(uint32_t*)(a1 + 16);
				if ((v2 & 0x8000) == 0) {
					if (nox_xxx_monsterCanShoot_534280(a1)) {
						nox_xxx_monsterClearActionStack_50A3A0(a1);
						v3 = nox_xxx_monsterPushAction_50A260(a1, 32);
						if (v3) {
							v3[1] = 17;
						}
						v4 = nox_xxx_monsterPushAction_50A260(a1, 17);
						if (v4) {
							v4[1] = *(uint32_t*)(&a2->field_0);
							v4[2] = *(uint32_t*)(&a2->field_4);
							v4[3] = 0;
						}
					}
				}
			}
		}
	}
}

//----- (00516570) --------------------------------------------------------
extern uint32_t nox_gameDisableMapDraw_5d4594_2650672;
//----- (00516D00) --------------------------------------------------------
unsigned int sub_516D00(nox_object_t* a1p) {
	int a1 = a1p;
	unsigned int result; // eax
	int v2;              // edx

	result = a1;
	if (a1 && *(uint8_t*)(a1 + 8) & 2) {
		v2 = *(uint32_t*)(a1 + 16);
		if ((v2 & 0x8000) != 0) {
			*(uint32_t*)(*(uint32_t*)(a1 + 748) + 1440) &= 0xFFEFFFFF;
			result = nox_xxx_mobRaiseZombie_534AB0(a1);
		}
	}
	return result;
}

//----- (00517010) --------------------------------------------------------
int nox_xxx_loadMonsterBin_517010() {
	int result;   // eax
	FILE* v1;     // esi
	char v2[256]; // [esp+4h] [ebp-100h]

	nox_monsterBin_head_2386924 = 0;
	result = nox_binfile_open_408CC0("monster.bin", 0);
	v1 = (FILE*)result;
	if (result) {
		result = nox_binfile_cryptSet_408D40(result, 23);
		if (result) {
			while (nox_xxx_readStr_517090(v1, v2) && nox_xxx_servParseMonsterDef_517170(v1, v2)) {
				;
			}
			nox_binfile_close_408D90(v1);
			result = 1;
		}
	}
	return result;
}

//----- (00517170) --------------------------------------------------------
int nox_xxx_servParseMonsterDef_517170(FILE* a1, const char* a2) {
	int result;            // eax
	nox_monsterDef_t* v3;  // ebx
	unsigned char* v4;     // esi
	int v5;                // eax
	char* v6;              // edi
	int v7;                // edi
	unsigned char* v8;     // esi
	int v9;                // [esp+10h] [ebp-104h]
	char v10[256];         // [esp+14h] [ebp-100h]

	result = (int)calloc(1u, sizeof(nox_monsterDef_t));
	v3 = (nox_monsterDef_t*)result;
	if (!result) {
		return 0;
	}
	// through the object base, so a long token keeps the original fortify bound
	strcpy((char*)v3 + offsetof(nox_monsterDef_t, name), a2);
	while (1) {
		if (!nox_xxx_readStr_517090(a1, v10) || !nox_strcmpi("END", v10)) {
			v3->next = nox_monsterBin_head_2386924;
			nox_monsterBin_head_2386924 = v3;
			return 1;
		}
		if (nox_common_gameFlags_check_40A5C0(2048) || nox_common_gameFlags_check_40A5C0(0x200000)) {
			if (nox_strcmpi("ARENA", v10)) {
				if (nox_strcmpi("SOLO", v10)) {
					goto LABEL_10;
				}
			} else {
				sub_517140(a1);
			}
			continue;
		}
	LABEL_10:
		if (!nox_common_gameFlags_check_40A5C0(0x2000)) {
			goto LABEL_14;
		}
		if (!nox_strcmpi("SOLO", v10)) {
			sub_517140(a1);
			continue;
		}
		if (!nox_strcmpi("ARENA", v10)) {
			continue;
		}
	LABEL_14:
		v4 = getMemAt(0x587000, 248192);
		if (*getMemU32Ptr(0x587000, 248192)) {
			do {
				if (!nox_strcmpi(*(const char**)v4, v10)) {
					break;
				}
				v5 = *((uint32_t*)v4 + 3);
				v4 += 12;
			} while (v5);
		}
		if (!*(uint32_t*)v4) {
			free(v3);
			return 0;
		}
		v6 = (char*)v3 + *((uint32_t*)v4 + 2);
		switch (*((uint32_t*)v4 + 1)) {
		case 0:
			nox_xxx_readStr_517090(a1, v10);
			*(uint32_t*)v6 = atoi(v10);
			continue;
		case 1:
			nox_xxx_readStr_517090(a1, v10);
			*(float*)v6 = atof(v10);
			continue;
		case 2:
			nox_xxx_readStr_517090(a1, v10);
			*(uint32_t*)v6 = nox_xxx_utilFindSound_40AF50(v10);
			continue;
		case 3:
			nox_xxx_readStr_517090(a1, v10);
			if (nox_xxx_monsterLoadStrikeFn_549040(v3, v10)) {
				continue;
			}
			return 0;
		case 4:
			nox_xxx_readStr_517090(a1, v10);
			if (nox_xxx_monsterLoadDieFn_5490E0(v3, v10)) {
				continue;
			}
			return 0;
		case 5:
			nox_xxx_readStr_517090(a1, v10);
			if (nox_xxx_monsterLoadDeadFn_549180(v3, v10)) {
				continue;
			}
			return 0;
		case 6:
			v9 = 0;
			nox_xxx_readStr_517090(a1, v10);
			set_bitmask_flags_from_plus_separated_names_423930(
				v10, &v9, (const char**)getMemAt(0x587000, 247536));
			*(uint16_t*)v6 = v9;
			continue;
		case 7:
			nox_xxx_readStr_517090(a1, v6);
			if (!strcmp("NULL", v6)) {
				*v6 = 0;
			}
			continue;
		case 8:
			nox_xxx_readStr_517090(a1, v10);
			v3->meleeAttackDamageType = 18;
			v7 = 0;
			v8 = getMemAt(0x587000, 247464);
			break;
		default:
			continue;
		}
		while (nox_strcmpi(v10, (const char*)(*(uint32_t*)v8 + 7))) {
			v8 += 4;
			++v7;
			if ((int)v8 >= (int)getMemAt(0x587000, 247536)) {
				goto LABEL_27;
			}
		}
		v3->meleeAttackDamageType = v7;
	LABEL_27:
		if (v3->meleeAttackDamageType == 18) {
			return 0;
		}
	}
	return result;
}

//----- (00518040) --------------------------------------------------------
int sub_518040(int arg0, float a2, int arg8, int a4) {
	int result; // eax
	double v5;  // st7
	double v6;  // st7
	int a3[4];  // [esp+0h] [ebp-20h]
	float4 a1;  // [esp+10h] [ebp-10h]

	result = arg0;
	if (arg0) {
		v5 = *(float*)arg0 - a2;
		a3[2] = arg8;
		a3[0] = arg0;
		*(float*)&a3[1] = a2;
		a1.field_0 = v5;
		v6 = *(float*)(arg0 + 4) - a2;
		a3[3] = a4;
		a1.field_4 = v6;
		a1.field_8 = a2 + *(float*)arg0;
		a1.field_C = a2 + *(float*)(arg0 + 4);
		nox_xxx_getUnitsInRect_517C10(&a1, sub_5180B0, (int)a3);
	}
	return result;
}

//----- (005180B0) --------------------------------------------------------
void sub_5180B0(int a1, int a2) {
	float2* v2;     // eax
	double v3;      // st7
	long double v4; // st7
	long double v5; // st7
	float2* v6;     // eax
	double v7;      // st7
	float2 v8;

	if (a1 && a2) {
		if (*(uint32_t*)(a1 + 172) == 2) {
			v6 = *(float2**)a2;
			*(float*)&v8 = **(float**)a2 - *(float*)(a1 + 56);
			v7 = v6->field_4 - *(float*)(a1 + 60);
			v8.field_4 = v7;
			v4 = sqrt(v7 * v8.field_4 + v8.field_0 * v8.field_0) - *(float*)(a1 + 176);
		} else {
			if (*(uint32_t*)(a1 + 172) == 3) {
				v5 = sub_54A990((float2*)*(uint32_t*)a2, *(float*)(a2 + 4), a1, &v8);
				goto LABEL_9;
			}
			v2 = *(float2**)a2;
			*(float*)&v8 = **(float**)a2 - *(float*)(a1 + 56);
			v3 = v2->field_4 - *(float*)(a1 + 60);
			v8.field_4 = v3;
			v4 = sqrt(v3 * v8.field_4 + v8.field_0 * v8.field_0);
		}
		v5 = *(float*)(a2 + 4) - v4;
	LABEL_9:
		if (v5 > 0.0) {
			(*(void (**)(int, uint32_t))(a2 + 8))(a1, *(uint32_t*)(a2 + 12));
		}
	}
}

//----- (00518960) --------------------------------------------------------
int nox_xxx_netSendComplexObject_518960(int a1, uint32_t* a2, int a3) {
	int v3;       // ebx
	uint32_t* v4; // esi
	short* v5;    // eax
	int v6;       // edi
	short v7;     // ax
	short v8;     // cx
	short v9;     // dx
	short v10;    // ax
	float v11;    // ecx
	short v12;    // ax
	int v13;      // edi
	char v14;     // al
	char v15;     // al
	int2 a2a;     // [esp+Ch] [ebp-14h]
	char v18[11]; // [esp+14h] [ebp-Ch]

	v3 = a1;
	v4 = a2;
	if (a3) {
		v5 = (short*)a2[139];
		if (v5) {
			v6 = a2[187];
			if ((unsigned int)(gameFrame() - a2[134]) > 2) {
				v7 = *v5;
				v8 = *(uint16_t*)(v6 + 2 * a1 + 412);
				if (v7 != v8) {
					nox_xxx_netReportHealthDelta_4D8760(a1, a2[9], v7 - v8);
					*(uint16_t*)(v6 + 2 * v3 + 412) = *(uint16_t*)v4[139];
				}
			}
		}
	}
	v9 = *((uint16_t*)v4 + 2);
	v18[0] = 48;
	*(uint16_t*)&v18[3] = v9;
	*(uint16_t*)&v18[1] = nox_xxx_netGetUnitCodeServ_578AC0(v4);
	v10 = nox_float2int(*((float*)v4 + 14));
	v11 = *((float*)v4 + 15);
	*(uint16_t*)&v18[5] = v10;
	v12 = nox_float2int(v11);
	v13 = v4[187];
	*(uint16_t*)&v18[7] = v12;
	v18[9] = nox_xxx_mobActionToAnimation_533790((int)v4);
	v14 = *((uint8_t*)v4 + 12);
	v18[10] = *(uint8_t*)(v13 + 481);
	if (v14 & 0x10 && *(uint8_t*)(v13 + 2094) && nox_common_randomInt_415FA0(0, 10) >= 8) {
		v18[9] = 14;
		nox_xxx_animPlayerGetFrameRange_4F9F90(50, &a3, &a1);
		v18[10] = nox_common_randomInt_415FA0(0, a3);
	}
	nox_xxx_xferIndexedDirection_509E20(*((short*)v4 + 62), &a2a);
	LOBYTE(a3) = LOBYTE(a2a.field_0) + 3 * LOBYTE(a2a.field_4) + 4;
	if ((unsigned char)a3 <= 3u) {
		v15 = a3;
	} else {
		v15 = a3 - 1;
	}
	v18[9] |= 16 * v15;
	return nox_netlist_addToMsgListSrv_40EF40(v3, v18, 11);
}

//----- (00518AE0) --------------------------------------------------------
int nox_xxx_netSpriteUpdate_518AE0(int a1, int a2, uint32_t* a3) {
	uint32_t* v3;      // esi
	short v4;          // ax
	int v5;            // ecx
	int v7;            // eax
	char v8;           // dl
	int v9;            // eax
	char v10;          // dl
	unsigned char v11; // cl
	int v12;           // esi
	int v13;           // esi
	unsigned char v14; // al
	char v15;          // dl

	v3 = a3;
	v4 = nox_xxx_netGetUnitCodeServ_578AC0(a3);
	v5 = v3[2];
	*(uint16_t*)((char*)&a3 + 1) = v4;
	if (v5 & 0x400000 && v3[3] & 0x18) {
		HIBYTE(a3) = *(uint8_t*)v3[187];
		LOBYTE(a3) = -77;
		return nox_xxx_netSendPacket1_4E5390(a2, (int)&a3, 4, 0, 1);
	}
	v7 = *((unsigned short*)v3 + 2);
	if ((unsigned short)v7 == *getMemU32Ptr(0x5D4594, 2386972)) {
		v8 = *(uint8_t*)(v3[187] + 20);
		LOBYTE(a3) = 57;
		HIBYTE(a3) = v8;
		return nox_netlist_addToMsgListCli_40EBC0(a2, 1, &a3, 4);
	}
	if (v7 == *getMemU32Ptr(0x5D4594, 2386980)) {
		v9 = v3[4];
		LOBYTE(a3) = 57;
		HIBYTE(a3) = ~HIBYTE(v9) & 1;
		return nox_netlist_addToMsgListCli_40EBC0(a2, 1, &a3, 4);
	}
	if (v7 == *getMemU32Ptr(0x5D4594, 2386976)) {
		v10 = *(uint8_t*)v3[187];
		LOBYTE(a3) = -76;
		HIBYTE(a3) = v10 & 1;
		return nox_netlist_addToMsgListCli_40EBC0(a2, 1, &a3, 4);
	}
	if (v5 & 0x4000) {
		v11 = *(uint8_t*)(v3[187] + 16);
		LOBYTE(a3) = 57;
		HIBYTE(a3) = v11 >> 2;
		return nox_netlist_addToMsgListCli_40EBC0(a2, 1, &a3, 4);
	}
	if ((v5 & 0x8000) != 0) {
		v12 = v3[187];
		if (v12 && (v13 = *(uint32_t*)(v12 + 4)) != 0) {
			v14 = *(uint8_t*)(*(uint32_t*)(v13 + 748) + 16);
			LOBYTE(a3) = 57;
			HIBYTE(a3) = v14 >> 2;
		} else {
			HIBYTE(a3) = 0;
			LOBYTE(a3) = 57;
		}
		return nox_netlist_addToMsgListCli_40EBC0(a2, 1, &a3, 4);
	}
	if ((v5 & 0x80u) != 0) {
		v15 = *(uint8_t*)(v3[187] + 12);
		LOBYTE(a3) = -78;
		HIBYTE(a3) = v15;
		return nox_netlist_addToMsgListCli_40EBC0(a2, 1, &a3, 4);
	}
	nox_xxx_netUpdateObjectSpecial_527E50(a1, v3);
	return 0;
}

//----- (00518C30) --------------------------------------------------------
int nox_xxx_netPlayerObjSend_518C30(nox_object_t* a1p, nox_object_t* a2p, int a3, signed int a4) {
	int a1 = a1p;
	uint32_t* a2 = a2p;
	int v4;         // ebx
	uint32_t* v5;   // esi
	int v6;         // edi
	int v7;         // ebp
	short* v8;      // eax
	short v9;       // ax
	short v10;      // cx
	short v11;      // ax
	short v12;      // ax
	float v13;      // ecx
	short v14;      // ax
	float v15;      // edx
	char v16;       // al
	char v17;       // al
	signed int v18; // eax
	char v19;       // al
	int result;     // eax
	int2 a2a;       // [esp+10h] [ebp-14h]
	char v22[12];   // [esp+18h] [ebp-Ch]
	int v23;        // [esp+28h] [ebp+4h]

	v4 = a1;
	v5 = a2;
	v23 = *(uint32_t*)(a1 + 748);
	v6 = a2[187];
	v7 = *(unsigned char*)(*(uint32_t*)(v23 + 276) + 2064);
	if (a4) {
		v8 = (short*)a2[139];
		if (v8) {
			if ((unsigned int)(gameFrame() - a2[134]) > 2) {
				v9 = *v8;
				v10 = *(uint16_t*)(v6 + 2 * v7 + 12);
				if (v9 != v10) {
					nox_xxx_netReportHealthDelta_4D8760(v7, a2[9], v9 - v10);
					*(uint16_t*)(v6 + 2 * v7 + 12) = *(uint16_t*)v5[139];
				}
			}
		}
	}
	if ((uint32_t*)v4 == v5) {
		nox_xxx_playerReportAnything_4D9900(v4);
	}
	*(uint32_t*)(*(uint32_t*)(v23 + 276) + 4 * *(unsigned char*)(*(uint32_t*)(v6 + 276) + 2064) + 4452) =
		gameFrame();
	v11 = *((uint16_t*)v5 + 2);
	v22[0] = -61;
	*(uint16_t*)&v22[3] = v11;
	v12 = nox_xxx_netGetUnitCodeServ_578AC0(v5);
	v13 = *((float*)v5 + 14);
	*(uint16_t*)&v22[1] = v12;
	v14 = nox_float2int(v13);
	v15 = *((float*)v5 + 15);
	*(uint16_t*)&v22[5] = v14;
	*(uint16_t*)&v22[7] = nox_float2int(v15);
	v22[9] = 0;
	v22[11] = nox_common_mapPlrActionToStateId_4FA2B0((int)v5);
	v16 = *(uint8_t*)(v6 + 88);
	if (v16 == 1 || v16 == 10 || v16 == 2 || v16 == 15 || v16 == 16 || v16 == 17 || v16 == 14 || v16 == 20 ||
		v16 == 18 || v16 == 19 || v16 == 21 || v16 == 22 || v16 == 24 || v16 == 25 || v16 == 27 || v16 == 28 ||
		v16 == 29 || v16 == 26 || v16 == 30 || v16 == 32) {
		v22[10] = *(uint8_t*)(v6 + 236);
	} else {
		v22[10] = -1;
	}
	if (*(uint16_t*)(v6 + 160) && nox_common_randomInt_415FA0(0, 10) >= 8) {
		v22[11] = 50;
		v22[10] = -1;
	}
	v17 = *(uint8_t*)(v6 + 88);
	if ((v17 == 3 || v17 == 4) && v5[131] == 16) {
		v22[11] = 51;
		v22[10] = -1;
	}
	if (*(uint8_t*)(v6 + 88) != 30 && *(uint32_t*)(v6 + 164)) {
		nox_xxx_animPlayerGetFrameRange_4F9F90(52, &a4, (int*)&a2);
		v18 = (gameFrame() - *(uint32_t*)(v6 + 164)) / ((unsigned int)a2 + 1);
		if (v18 >= a4 || (unsigned int)(gameFrame() - *(uint32_t*)(v6 + 164)) >= 4) {
			*(uint32_t*)(v6 + 164) = 0;
		} else {
			v22[11] = 52;
			v22[10] = v18;
		}
	}
	nox_xxx_xferIndexedDirection_509E20(*((short*)v5 + 62), &a2a);
	LOBYTE(a2) = LOBYTE(a2a.field_0) + 3 * LOBYTE(a2a.field_4) + 4;
	if ((unsigned char)a2 <= 3u) {
		v19 = (char)a2;
	} else {
		v19 = (uint8_t)a2 - 1;
	}
	v22[9] |= 16 * v19;
	if (a3) {
		result = nox_netlist_addToMsgListSrv_40EF40(*(unsigned char*)(*(uint32_t*)(v23 + 276) + 2064), v22, 12);
	} else {
		result = nox_netlist_addToMsgListCli_40EBC0(*(unsigned char*)(*(uint32_t*)(v23 + 276) + 2064), 1, v22, 12);
	}
	return result;
}

//----- (00519410) --------------------------------------------------------
char nox_xxx_netSendObjects2Plr_519410(nox_object_t* a1p, nox_object_t* a2p) {
	int a1 = a1p;
	int a2 = a2p;
	int v2;     // ebx
	int v3;     // ecx
	int v4;     // eax
	int v5;     // edi
	int v6;     // ebp
	int v7;     // eax
	int v8;     // eax
	float v9;   // ecx
	float v10;  // edx
	int v11;    // eax
	int v13;    // [esp+10h] [ebp-14h]
	float4 v14; // [esp+14h] [ebp-10h]

	v4 = *(uint32_t*)(a1 + 748);
	v13 = v4;
	v2 = 0;
	v3 = *(unsigned char*)(*(uint32_t*)(v4 + 276) + 2064);
	LOBYTE(v4) = *(uint8_t*)(a2 + 16);
	v5 = v3;
	if (!(v4 & 0x20) && !(*(uint32_t*)(a2 + 8) & 0x40000000)) {
		v6 = 1 << v3;
		if (a2 != a1 && v6 & *(uint32_t*)(a2 + 140)) {
			nox_xxx_netFriendAddRemove_4D97A0(v3, (uint32_t*)a2, (v6 & *(uint32_t*)(a2 + 144)) != 0);
			LOBYTE(v4) = ~(uint8_t)v6;
			*(uint32_t*)(a2 + 140) &= ~v6;
		}
		if (v6 & *(uint32_t*)(a2 + 152) || *(uint8_t*)(a2 + 8) & 1) {
			v7 = *(uint32_t*)(a2 + 16);
			if (!(v7 & 0x800) || nox_xxx_unitHasThatParent_4EC4F0(a2, a1) ||
				(v4 = nox_common_gameFlags_check_40A5C0(512)) != 0) {
				v8 = *(uint32_t*)(v13 + 276);
				v14.field_0 = *(float*)(v8 + 3632);
				v9 = *(float*)(a2 + 60);
				v10 = *(float*)(v8 + 3636);
				v14.field_8 = *(float*)(a2 + 56);
				v4 = *(uint32_t*)(a2 + 8);
				v14.field_4 = v10;
				v14.field_C = v9;
				if (v4 & 0x20400000 || (v4 = nox_xxx_playerMapTracksObj_4173D0(v5, a2)) != 0 ||
					(v4 = nox_xxx_mapTraceRay_535250(&v14, 0, 0, 69)) != 0) {
					if (v6 & *(uint32_t*)(a2 + 148)) {
						if (*(uint8_t*)(a2 + 20) & 0x20) {
							return v4;
						}
					} else if (*(uint32_t*)(a2 + 4 * v5 + 560) & 0xFFF) {
						*(uint32_t*)(a2 + 4 * v5 + 560) |= (*(uint32_t*)(a2 + 4 * v5 + 560) & 0xFFF) << 16;
					}
					v11 = *(uint32_t*)(a2 + 8);
					if (v11 & 0x400000) {
						v2 = nox_xxx_netSpriteUpdate_518AE0(a1, v5, (uint32_t*)a2);
					} else if (v11 & 0x200000) {
						if (v11 & 2) {
							v2 = nox_xxx_netSendComplexObject_518960(v5, (uint32_t*)a2, 1);
						} else if (v11 & 4) {
							v2 = nox_xxx_netPlayerObjSend_518C30(a1, (uint32_t*)a2, 1, 1);
						} else {
							v2 = nox_xxx_netSendPhantomPlrMb_5187E0(v5, a2);
						}
					} else if (v11 & 0x100000) {
						v2 = nox_xxx_netSendSimpleObj_5188A0(v5, a2);
					} else {
						*(uint32_t*)(a2 + 152) = 0;
					}
					LOBYTE(v4) = nox_xxx_netUpdateObjectSpecial_527E50(a1, (uint32_t*)a2);
					if (v2) {
						v4 = v6 | *(uint32_t*)(a2 + 148);
						*(uint32_t*)(a2 + 152) &= ~v6;
						*(uint32_t*)(a2 + 148) = v4;
					}
				} else if (v6 & *(uint32_t*)(a2 + 148)) {
					if (*(uint8_t*)(a2 + 8) & 6) {
						nox_xxx_netObjectOutOfSight_528A60(v5, (uint32_t*)a2);
					} else {
						nox_xxx_netObjectInShadows_528A90(v5, (uint32_t*)a2);
					}
					v4 = ~v6 & *(uint32_t*)(a2 + 148);
					*(uint32_t*)(a2 + 152) |= v6;
					*(uint32_t*)(a2 + 148) = v4;
				}
			}
		}
	}
	return v4;
}

//----- (0051A5A0) --------------------------------------------------------
void* nox_xxx_objectTypeByIndHealthData(int a1);
void nox_xxx_spawnHecubahQuest_51A5A0(int* a1) {
	uint32_t* v1;  // edi
	uint32_t* v2;  // esi
	int v3;        // eax
	int v4;        // eax
	double v5;     // st7
	int v6;        // eax
	uint32_t* v7;  // esi
	int v8;        // eax
	uint32_t* v9;  // eax
	int v10;       // eax
	uint32_t* v11; // eax
	int v12;       // eax
	uint32_t* v13; // eax
	int v14;       // eax
	uint32_t* v15; // eax
	float v16;     // [esp+8h] [ebp-8h]
	float v17;     // [esp+Ch] [ebp-4h]

	v1 = nox_xxx_newObjectByTypeID_4E3810("Hecubah");
	v16 = sub_4E40F0();
	if (v1) {
		v2 = (uint32_t*)v1[187];
		v3 = v2[121];
		if (v3) {
			v4 = *(uint32_t*)(v3 + 72);
		} else {
			v4 = *(unsigned short*)((int)nox_xxx_objectTypeByIndHealthData(*((unsigned short*)v1 + 2)) + 4);
		}
		if (v16 < 1.0) {
			v16 = 1.0;
		}
		v5 = (double)v4 * v16;
		v17 = v5;
		nox_xxx_unitSetHP_4E4560((int)v1, (long long)v5);
		*(uint16_t*)(v1[139] + 4) = nox_float2int(v17);
		if (!*(uint16_t*)v1[139]) {
			nox_xxx_unitSetHP_4E4560((int)v1, 1u);
		}
		v6 = v1[139];
		if (!*(uint16_t*)(v6 + 4)) {
			*(uint16_t*)(v6 + 4) = 1;
		}
		v2[411] = 0x10000000;
		v2[423] = 0x10000000;
		v2[340] = 4;
		v2[326] = 1062501089;
		v2[510] = 3;
		v2[410] = 0x8000000;
		v2[444] = 0x20000000;
		v2[388] = 0x40000000;
		v2[415] = 0x40000000;
		nox_xxx_gamedataGetFloat_419D40("HecubahQuestSkill");
		v2[330] = 1062836634;
		nox_xxx_createAt_4DAA50((int)v1, 0, *(float*)a1, *((float*)a1 + 1));
		v7 = nox_xxx_newObjectByTypeID_4E3810("RewardMarker");
		if (v7) {
			v8 = nox_game_getQuestStage_4E3CC0();
			v9 = nox_server_rewardgen_activateMarker_4F0720((int)v7, v8 + 2);
			if (v9) {
				nox_xxx_inventoryPutImpl_4F3070((int)v1, (int)v9, 0);
			}
			v10 = nox_game_getQuestStage_4E3CC0();
			v11 = nox_server_rewardgen_activateMarker_4F0720((int)v7, v10 + 2);
			if (v11) {
				nox_xxx_inventoryPutImpl_4F3070((int)v1, (int)v11, 0);
			}
			v12 = nox_game_getQuestStage_4E3CC0();
			v13 = nox_server_rewardgen_activateMarker_4F0720((int)v7, v12 + 2);
			if (v13) {
				nox_xxx_inventoryPutImpl_4F3070((int)v1, (int)v13, 0);
			}
			v14 = nox_game_getQuestStage_4E3CC0();
			v15 = nox_server_rewardgen_activateMarker_4F0720((int)v7, v14 + 2);
			if (v15) {
				nox_xxx_inventoryPutImpl_4F3070((int)v1, (int)v15, 0);
			}
			nox_xxx_objectFreeMem_4E38A0((int)v7);
		}
	}
}

//----- (0051A7A0) --------------------------------------------------------
void nox_xxx_spawnNecroQuest_51A7A0(int* a1) {
	uint32_t* v1; // edi
	uint32_t* v2; // esi
	int v3;       // eax
	int v4;       // eax
	double v5;    // st7
	int v6;       // eax
	uint32_t* v7; // esi
	int v8;       // eax
	uint32_t* v9; // eax
	float v10;    // [esp+8h] [ebp-8h]
	float v11;    // [esp+Ch] [ebp-4h]

	v1 = nox_xxx_newObjectByTypeID_4E3810("Necromancer");
	v10 = sub_4E40F0();
	if (v1) {
		v2 = (uint32_t*)v1[187];
		v3 = v2[121];
		if (v3) {
			v4 = *(uint32_t*)(v3 + 72);
		} else {
			v4 = *(unsigned short*)((int)nox_xxx_objectTypeByIndHealthData(*((unsigned short*)v1 + 2)) + 4);
		}
		if (v10 < 1.0) {
			v10 = 1.0;
		}
		v5 = (double)v4 * v10;
		v11 = v5;
		nox_xxx_unitSetHP_4E4560((int)v1, (long long)v5);
		*(uint16_t*)(v1[139] + 4) = nox_float2int(v11);
		if (!*(uint16_t*)v1[139]) {
			nox_xxx_unitSetHP_4E4560((int)v1, 1u);
		}
		v6 = v1[139];
		if (!*(uint16_t*)(v6 + 4)) {
			*(uint16_t*)(v6 + 4) = 1;
		}
		v2[340] = 4;
		v2[411] = 0x10000000;
		v2[423] = 0x10000000;
		v2[326] = 1062501089;
		v2[510] = 1;
		v2[410] = 0x8000000;
		v2[444] = 0x20000000;
		v2[415] = 0x40000000;
		nox_xxx_createAt_4DAA50((int)v1, 0, *(float*)a1, *((float*)a1 + 1));
		v7 = nox_xxx_newObjectByTypeID_4E3810("RewardMarker");
		if (v7) {
			v8 = nox_game_getQuestStage_4E3CC0();
			v9 = nox_server_rewardgen_activateMarker_4F0720((int)v7, v8 + 2);
			if (v9) {
				nox_xxx_inventoryPutImpl_4F3070((int)v1, (int)v9, 0);
			}
			nox_xxx_objectFreeMem_4E38A0((int)v7);
		}
	}
}

//----- (0051B870) --------------------------------------------------------
void nox_xxx_updateFallLogic_51B870(nox_object_t* a1p) {
	int a1 = a1p;
	int v1;         // esi
	int v2;         // ecx
	double v3;      // st7
	double v4;      // st7
	double v5;      // st7
	double v6;      // st6
	long double v7; // st6
	double v8;      // st7
	double v9;      // st7
	float v10;      // [esp+0h] [ebp-14h]
	float v11;      // [esp+0h] [ebp-14h]
	float v12;      // [esp+0h] [ebp-14h]
	float v13;      // [esp+10h] [ebp-4h]
	int v14;        // [esp+18h] [ebp+4h]

	v1 = a1;
	v2 = *(uint32_t*)(a1 + 16);
	v3 = *(float*)(a1 + 104);
	if (v2 & 0x40000) {
		v10 = v3 + *(float*)(a1 + 108);
		nox_xxx_unitRaise_4E46F0(a1, v10);
		v4 = *(float*)(a1 + 108) - 1.0;
		*(uint32_t*)(a1 + 88) = 0;
		*(uint32_t*)(a1 + 92) = 0;
		*(uint32_t*)(a1 + 80) = 0;
		*(uint32_t*)(a1 + 84) = 0;
		*(float*)(a1 + 108) = v4;
		v5 = *(float*)(a1 + 56) - *(float*)(a1 + 156);
		v6 = *(float*)(a1 + 60) - *(float*)(a1 + 160);
		v13 = v6;
		v7 = sqrt(v6 * v13 + v5 * v5);
		*(float*)&v14 = v7;
		if (v7 > 0.0) {
			*(float*)(v1 + 88) = v5 * -3.0 / *(float*)&v14;
			*(float*)(v1 + 92) = v13 * -3.0 / *(float*)&v14;
		}
		if (*(float*)(v1 + 104) < -50.0) {
			nox_xxx_unitRaise_4E46F0(v1, 90.0);
			*(uint32_t*)(v1 + 16) &= 0xFFFBFFFF;
			nox_xxx_unitMove_4E7010(v1, (float2*)(v1 + 164));
		}
	} else if (v3 != 0.0 || *(float*)(a1 + 108) != 0.0) {
		if (0x800000 & v2) {
			v11 = *(float*)(a1 + 104) + *(float*)(a1 + 108);
			nox_xxx_unitRaise_4E46F0(a1, v11);
			if (*(float*)(a1 + 104) >= 0.0) {
				*(float*)(a1 + 108) = *(float*)(a1 + 108) - 0.5;
			} else {
				nox_xxx_unitRaise_4E46F0(a1, 0.0);
				v8 = -*(float*)(a1 + 108) * *(float*)(a1 + 116) * 0.1;
				*(float*)(a1 + 108) = v8;
				if (v8 < 2.0) {
					nox_xxx_unitRaise_4E46F0(a1, 0.0);
					*(uint32_t*)(a1 + 108) = 0;
				}
			}
		} else if (!(v2 & 0x100000)) {
			if (*(float*)(a1 + 104) > 0.0) {
				if (*(float*)(a1 + 108) <= 0.0) {
					*(uint32_t*)(a1 + 16) = v2 | 0x20000;
				}
				v12 = *(float*)(a1 + 104) + *(float*)(a1 + 108);
				nox_xxx_unitRaise_4E46F0(a1, v12);
				*(float*)(a1 + 108) = *(float*)(a1 + 108) - 1.0;
			}
			if (*(float*)(a1 + 104) <= 0.0) {
				v9 = *(float*)(a1 + 108);
				*(uint32_t*)(a1 + 16) &= 0xFFFDFFFF;
				if (v9 < 0.0 && !(*(uint8_t*)(a1 + 8) & 1)) {
					nox_xxx_unitHasCollideOrUpdateFn_537610(a1);
					if (*(float*)(a1 + 108) < -10.0) {
						if (*(uint8_t*)(a1 + 8) & 4) {
							nox_xxx_aud_501960(280, a1, 0, 0);
						}
					}
				}
				nox_xxx_unitRaise_4E46F0(a1, 0.0);
				*(uint32_t*)(a1 + 108) = 0;
			}
		}
	}
}

//----- (0051D120) --------------------------------------------------------
nox_waypoint_t* nox_xxx_waypointNew_5798F0(float a1, float a2);
uint32_t* sub_51D120(float* a1) {
	uint32_t* result; // eax
	uint32_t* v2;     // esi
	float2 v3;        // [esp+4h] [ebp-8h]

	result = (float*)nox_xxx_mapGenFixCoords_4D3D90((float2*)a1, &v3);
	if (result) {
		result = nox_xxx_waypointNew_5798F0(v3.field_0, v3.field_4);
		v2 = result;
		if (result) {
			if (dword_5d4594_2487244) {
				if (*getMemU32Ptr(0x973F18, 35976) == 1) {
					sub_51D300(*(int*)&dword_5d4594_2487244, (int)result, getMemByte(0x973F18, 35972));
					sub_51D300((int)v2, *(int*)&dword_5d4594_2487244, getMemByte(0x973F18, 35972));
				}
			}
			dword_5d4594_2487244 = v2;
			result = v2;
		}
	}
	return result;
}

//----- (0051D1A0) --------------------------------------------------------
nox_waypoint_t* sub_579AD0(float a1, float a2);
float* sub_51D1A0(float2* a1) {
	float* result; // eax
	float2 a2;     // [esp+0h] [ebp-8h]

	result = (float*)nox_xxx_mapGenFixCoords_4D3D90(a1, &a2);
	if (result) {
		result = sub_579AD0(a2.field_0, a2.field_4);
	}
	return result;
}

//----- (0051D3F0) --------------------------------------------------------
float2* sub_51D3F0(float2* a1, float2* a2) {
	float2* result; // eax
	float2* v3;     // esi

	result = a1;
	if (a1) {
		if (a2) {
			result = (float2*)sub_51D1A0(a1);
			v3 = result;
			if (result) {
				result = (float2*)sub_51D1A0(a2);
				if (result) {
					result = (float2*)sub_51D2C0((int)v3, (int)result);
				}
			}
		} else {
			result = 0;
		}
	}
	return result;
}

//----- (0051D5E0) --------------------------------------------------------
float* sub_51D5E0(float* a1) {
	float* result; // eax
	float2 v2;     // [esp+0h] [ebp-8h]

	result = a1;
	if (a1) {
		if (*getMemU32Ptr(0x973F18, 35912) == 255 ||
			(nox_xxx_mapGenFixCoords_4D3D90((float2*)a1, &v2), (result = (float*)sub_51D8F0(&v2)) != 0) &&
				(dword_5d4594_3835364 != 1 || (result = (float*)sub_527380(&v2.field_0)) != 0)) {
			result = (float*)1;
		}
	}
	return result;
}

//----- (0051D8F0) --------------------------------------------------------
int sub_51D8F0(float2* a1) {
	double v1;  // st7
	double v2;  // st6
	int v3;     // esi
	int v4;     // edi
	int v5;     // ebp
	int v6;     // edx
	int result; // eax
	int v8;     // [esp+10h] [ebp-20h]
	int v9;     // [esp+14h] [ebp-1Ch]
	int v10;    // [esp+18h] [ebp-18h]
	int v11;    // [esp+1Ch] [ebp-14h]
	int v12;    // [esp+20h] [ebp-10h]
	char v13;   // [esp+24h] [ebp-Ch]
	int v14;    // [esp+28h] [ebp-8h]
	int v15;    // [esp+2Ch] [ebp-4h]
	float v16;  // [esp+34h] [ebp+4h]

	v9 = dword_5d4594_3835348;
	v1 = a1->field_0 + 11.5;
	v8 = *getMemU32Ptr(0x973F18, 35912);
	v10 = 0;
	v13 = 0;
	v11 = -1;
	v12 = -1;
	v14 = 255;
	v15 = 0;
	v2 = a1->field_4 + 11.5;
	v3 = (long long)(v1 * 0.021739131);
	v16 = v2;
	v4 = (long long)(v2 * 0.021739131);
	v5 = (int)(long long)v1 % 46;
	v6 = (long long)v16 % 46;
	if (*getMemU32Ptr(0x973F18, 35912) == 255) {
		result = sub_51D9C0(v3, v4, v5, v6, 0);
	} else {
		result = sub_51D9C0(v3, v4, v5, v6, (int)&v8);
	}
	return result;
}

