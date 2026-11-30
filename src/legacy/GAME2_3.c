#include <math.h>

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
#include "GAME5_2.h"
#include "client__drawable__drawable.h"
#include "common__system__team.h"

#include "client__gui__chathelp.h"
#include "client__gui__gadgets__listbox.h"
#include "client__gui__guicon.h"
#include "client__gui__guiinv.h"
#include "client__gui__guiquit.h"
#include "client__gui__guivote.h"
#include "client__gui__window.h"
#include "client__network__cdecode.h"
#include "client__network__deathmsg.h"
#include "client__shell__noxworld.h"

#include "client__draw__fx.h"
#include "client__gui__guibook.h"
#include "client__video__draw_common.h"

#include "common/fs/nox_fs.h"
#include "common__magic__speltree.h"
#include "common__net_list.h"
#include "defs.h"
#include "input_common.h"
#include "operators.h"

extern uint32_t dword_8531A0_2572;
extern uint32_t dword_5d4594_1303508;
extern uint32_t dword_5d4594_1200776;
extern uint32_t dword_5d4594_1203832;
extern uint32_t dword_5d4594_1200796;
extern uint32_t dword_5d4594_1305788;
extern void* nox_alloc_healthChange_1301772;
extern uint32_t nox_server_sanctuaryHelp_54276;
extern uint32_t dword_5d4594_1197308;
extern uint32_t dword_5d4594_1197372;
extern void* nox_alloc_friendList_1203860;
extern uint32_t dword_5d4594_1305748;
extern uint32_t dword_5d4594_1197328;
extern uint32_t dword_5d4594_1197352;
extern uint32_t dword_5d4594_1197336;
extern uint32_t dword_5d4594_1197356;
extern uint32_t dword_5d4594_1301780;
extern uint32_t dword_5d4594_1203836;
extern uint32_t dword_5d4594_1203840;
extern uint32_t dword_5d4594_1197332;
extern void* nox_alloc_chat_1197364;
extern uint32_t dword_5d4594_1203864;
extern uint32_t dword_5d4594_1193712;
extern uint32_t nox_server_connectionType_3596;
extern uint32_t dword_5d4594_1301776;
extern uint32_t dword_5d4594_1197316;
extern void* nox_alloc_pixelSpan_1301844;
extern uint32_t dword_5d4594_1197320;
extern uint32_t nox_wol_servers_sorting_166704;
extern uint32_t dword_5d4594_1197324;
extern uint32_t dword_5d4594_1305680;
extern uint32_t dword_5d4594_1301848;
extern uint32_t dword_5d4594_1197312;
extern uint32_t dword_5d4594_1303452;
extern uint32_t dword_5d4594_1305684;
extern uint32_t nox_player_netCode_85319C;
extern int nox_win_width;
extern int nox_win_height;

extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_yellow_2589772;
extern uint32_t nox_color_black_2650656;

nox_render_data_t* nox_draw_curDrawData_3799572 = 0;

nox_list_item_t nox_gui_wol_servers_list = {0};

void nox_gui_winParentsReset_4A0CF0();
nox_window* nox_gui_winParentsTop_4A14F0();
nox_window* nox_gui_winParentsPop_4A18A0();
void nox_gui_winParentsPush_4A18C0(nox_window* win);

//----- (00495500) --------------------------------------------------------
int* sub_495500(int* a1) {
	int v1;          // edi
	int v2;          // eax
	int v3;          // ebp
	bool v4;         // zf
	char* v5;        // eax
	char* v6;        // eax
	char* v7;        // eax
	int v8;          // ebp
	int v11;         // esi
	int v12;         // esi
	int v13;         // ecx
	int v14;         // kr04_4
	int v15;         // esi
	int v16;         // edi
	int v17;         // ebx
	int v18;         // esi
	int* result;     // eax
	int v20;         // esi
	int v21;         // [esp+10h] [ebp-DCh]
	int v22;         // [esp+14h] [ebp-D8h]
	int v23;         // [esp+18h] [ebp-D4h]
	int v24;         // [esp+1Ch] [ebp-D0h]
	int v25;         // [esp+20h] [ebp-CCh]
	int v26;         // [esp+24h] [ebp-C8h]
	int v27;         // [esp+28h] [ebp-C4h]
	wchar2_t v28[32]; // [esp+2Ch] [ebp-C0h]
	wchar2_t v29[32]; // [esp+6Ch] [ebp-80h]
	wchar2_t v30[32]; // [esp+ACh] [ebp-40h]
	nox_thing* t9 = 0;

	v1 = nox_xxx_guiFontPtrByName_43F360("large");
	v2 = *a1;
	v3 = 0;
	v4 = *a1 == 0;
	v24 = v1;
	v29[0] = 0;
	v28[0] = 0;
	v30[0] = 0;
	v23 = 0;
	v25 = 0;
	v27 = 0;
	v26 = 0;
	if (!v4) {
		v5 = nox_common_playerInfoGetByID_417040(v2);
		if (v5) {
			v3 = 1;
			nox_swprintf(v29, (const wchar2_t*)v5 + 2352);
		}
	}
	if (a1[1]) {
		v6 = nox_common_playerInfoGetByID_417040(a1[1]);
		if (v6) {
			if (v3) {
				nox_swprintf(v28, L"+%s", v6 + 4704);
			} else {
				nox_swprintf(v28, (const wchar2_t*)v6 + 2352);
			}
		}
	}
	if (a1[2]) {
		v7 = nox_common_playerInfoGetByID_417040(a1[2]);
		if (v7) {
			nox_swprintf(v30, (const wchar2_t*)v7 + 2352);
		}
	}
	if (a1[4] != 1) {
		if (a1[4] == 2) {
			switch (a1[3]) {
			case 1:
			case 12:
				v8 = nox_xxx_spellIcon_424A90(5);
				goto LABEL_26;
			case 2:
				v8 = nox_xxx_spellGetAbilityIcon_425310(1, 0);
				goto LABEL_26;
			case 4:
				v8 = nox_xxx_spellIcon_424A90(130);
				goto LABEL_26;
			case 5:
				v8 = nox_xxx_spellIcon_424A90(60);
				goto LABEL_26;
			case 9:
			case 17:
				v8 = nox_xxx_spellIcon_424A90(43);
				goto LABEL_26;
			case 15:
				v8 = nox_xxx_spellIcon_424A90(56);
				goto LABEL_26;
			case 16:
				v8 = nox_xxx_spellIcon_424A90(16);
				goto LABEL_26;
			default:
				break;
			}
		}
		v8 = *getMemU32Ptr(0x5D4594, 1203828);
		goto LABEL_28;
	}
	t9 = nox_get_thing(a1[3]);
	if (!t9) {
		v8 = *getMemU32Ptr(0x5D4594, 1203828);
		goto LABEL_28;
	}
	if (t9->pri_class & 0x1001000) {
		sub_4B9650(a1[3]);
	}
	v8 = t9->pretty_image;
LABEL_26:
	if (!v8) {
		v8 = *getMemU32Ptr(0x5D4594, 1203828);
	}
LABEL_28:
	nox_draw_imageMeta_47D5C0(v8, &v27, &v26, &v23, &v25);
	nox_xxx_drawGetStringSize_43F840(v1, v29, &v21, &v22, 0);
	v11 = v21;
	nox_xxx_drawGetStringSize_43F840(v1, v28, &v21, &v22, 0);
	v12 = v21 + v11;
	nox_xxx_drawGetStringSize_43F840(v1, v30, &v21, &v22, 0);
	v13 = v12 + v23 + v21 + 20;
	v14 = nox_win_width - (v12 + v23 + v21 + 10);
	v15 = v14 / 2;
	v16 = 36 * dword_5d4594_1203832;
	nox_client_drawRectFilledAlpha_49CF10(v14 / 2 - 5, 36 * dword_5d4594_1203832, v13, 36);
	v17 = v16 + (36 - v22) / 2;
	if (*a1) {
		nox_xxx_drawSetTextColor_434390(*getMemIntPtr(0x5D4594, 2597996));
		if (*a1 == nox_player_netCode_85319C) {
			nox_xxx_drawSetTextColor_434390(dword_8531A0_2572);
		}
		v15 = nox_xxx_drawString_43F6E0(v24, (short*)v29, v14 / 2, v17);
	}
	if (a1[1]) {
		nox_xxx_drawSetTextColor_434390(*getMemIntPtr(0x5D4594, 2597996));
		if (a1[1] == nox_player_netCode_85319C) {
			nox_xxx_drawSetTextColor_434390(dword_8531A0_2572);
		}
		v15 = nox_xxx_drawString_43F6E0(v24, (short*)v28, v15, v17);
	}
	v18 = v15 + 5;
	if (v8) {
		nox_client_drawImageAt_47D2C0(v8, v18 - v27, v16 + (36 - v25) / 2 - v26);
	}
	result = a1;
	v20 = v18 + v23 + 5;
	if (a1[2]) {
		nox_xxx_drawSetTextColor_434390(*getMemIntPtr(0x5D4594, 2597996));
		if (a1[2] == nox_player_netCode_85319C) {
			nox_xxx_drawSetTextColor_434390(dword_8531A0_2572);
		}
		result = (int*)nox_xxx_drawString_43F6E0(v24, (short*)v30, v20, v17);
	}
	return result;
}

//----- (00495BB0) --------------------------------------------------------
uint32_t* sub_495BB0(nox_drawable* dr, nox_draw_viewport_t* vp) {
	uint32_t* a1 = dr;
	uint32_t* a2 = vp;
	uint32_t* result; // eax
	uint32_t* v3;     // esi

	result = (uint32_t*)a1[114];
	if (result) {
		do {
			v3 = (uint32_t*)result[16];
			if (*result == 1) {
				sub_495BF0((int)a1, (int)result, (int)a2);
			} else if (*result == 2) {
				sub_495D00(a1, (int)result, a2);
			}
			result = v3;
		} while (v3);
	}
	return result;
}

//----- (00495BF0) --------------------------------------------------------
int sub_495BF0(int a1, int a2, int a3) {
	int v3;            // ecx
	int result;        // eax
	uint32_t* v5;      // edx
	int v6;            // edx
	int v7;            // edi
	int v8;            // ebx
	uint32_t* v9;      // edi
	int v10;           // ecx
	uint32_t* v11;     // eax
	char v12;          // al
	unsigned char v13; // [esp+10h] [ebp-Ch]
	int v14;           // [esp+14h] [ebp-8h]
	int v15;           // [esp+18h] [ebp-4h]

	v3 = 0;
	result = *(unsigned char*)(a2 + 56);
	v13 = -1;
	if (result <= 0) {
		if (*(uint32_t*)(a1 + 12) == *(uint32_t*)(a1 + 32) && *(uint32_t*)(a1 + 16) == *(uint32_t*)(a1 + 36)) {
			*(uint8_t*)(a2 + 56) = 0;
			return result;
		}
	} else {
		v5 = (uint32_t*)(a2 + 8);
		while (1) {
			if (!(*v5 == v5[2] || v5[1] == v5[3])) {
				break;
			}
			++v3;
			v5 += 2;
			if (v3 >= result) {
				if (*(uint32_t*)(a1 + 12) == *(uint32_t*)(a1 + 32) && *(uint32_t*)(a1 + 16) == *(uint32_t*)(a1 + 36)) {
					*(uint8_t*)(a2 + 56) = 0;
					return result;
				}
				break;
			}
		}
	}
	v6 = *(uint32_t*)(a1 + 12);
	v7 = *(uint32_t*)(a1 + 16);
	v8 = 0;
	v14 = *(uint32_t*)(a1 + 12);
	v15 = *(uint32_t*)(a1 + 16);
	if (result > 0) {
		v9 = (uint32_t*)(a2 + 8);
		do {
			v13 -= 42;
			nox_client_drawEnableAlpha_434560(1);
			nox_client_drawSetAlpha_434580(v13);
			*(uint32_t*)(a1 + 12) = *v9;
			*(uint32_t*)(a1 + 16) = v9[1];
			(*(void (**)(int, int))(a1 + 300))(a3, a1);
			++v8;
			v9 += 2;
		} while (v8 < *(unsigned char*)(a2 + 56));
		v7 = v15;
		v6 = v14;
	}
	v10 = *(unsigned char*)(a2 + 56);
	if (v10 > 0) {
		v11 = (uint32_t*)(a2 + 8 * v10);
		do {
			v11[2] = *v11;
			v11[3] = v11[1];
			v11 -= 2;
			--v10;
		} while (v10);
	}
	*(uint32_t*)(a1 + 12) = v6;
	*(uint32_t*)(a1 + 16) = v7;
	v12 = *(uint8_t*)(a2 + 56);
	*(uint32_t*)(a2 + 8) = v6;
	*(uint32_t*)(a2 + 12) = v7;
	if (v12 != 5) {
		*(uint8_t*)(a2 + 56) = v12 + 1;
	}
	nox_client_drawEnableAlpha_434560(0);
	return 1;
}

//----- (00495D00) --------------------------------------------------------
int sub_495D00(uint32_t* a1, int a2, uint32_t* a3) {
	int v3;            // eax
	int v4;            // ecx
	uint32_t* v5;      // edx
	uint32_t* v6;      // ebp
	int result;        // eax
	uint32_t* v8;      // edi
	int v9;            // ebx
	int v10;           // esi
	int v11;           // ebx
	int v12;           // ecx
	int v13;           // esi
	int v14;           // ebp
	int v15;           // esi
	int v16;           // ebp
	int v17;           // eax
	bool v18;          // cc
	int v19;           // edx
	uint32_t* v20;     // eax
	char v21;          // al
	float v22;         // [esp+0h] [ebp-2Ch]
	float v23;         // [esp+0h] [ebp-2Ch]
	float v24;         // [esp+0h] [ebp-2Ch]
	float v25;         // [esp+0h] [ebp-2Ch]
	unsigned char v26; // [esp+14h] [ebp-18h]
	int v27;           // [esp+18h] [ebp-14h]
	float* v28;        // [esp+1Ch] [ebp-10h]
	float* v29;        // [esp+20h] [ebp-Ch]
	int v30;           // [esp+28h] [ebp-4h]
	int v31;           // [esp+28h] [ebp-4h]
	uint32_t* v32;     // [esp+38h] [ebp+Ch]

	v3 = 0;
	v4 = *(unsigned char*)(a2 + 56);
	v26 = -1;
	if (v4 <= 0) {
		v6 = a1;
		if (a1[3] == a1[8]) {
			result = a1[9];
			if (a1[4] == result) {
				*(uint8_t*)(a2 + 56) = 0;
				return result;
			}
		}
	} else {
		v5 = (uint32_t*)(a2 + 8);
		while (1) {
			if (!(*v5 == v5[2] || v5[1] == v5[3])) {
				v6 = a1;
				break;
			}
			++v3;
			v5 += 2;
			if (v3 >= v4) {
				v6 = a1;
				if (a1[3] == a1[8]) {
					result = a1[9];
					if (a1[4] == result) {
						*(uint8_t*)(a2 + 56) = 0;
						return result;
					}
				}
				break;
			}
		}
	}
	v8 = a3;
	v9 = v6[3] + *a3 - a3[4];
	v10 = 8 * v6[77];
	v30 = v6[4] - *((short*)v6 + 52) - *((short*)v6 + 53) - a3[5] + a3[1] - 10;
	v28 = getMemFloatPtr(0x587000, 194136 + 64 * v6[77]);
	v22 = *getMemFloatPtr(0x587000, 194136 + 64 * v6[77]) * -12.0;
	v11 = nox_float2int(v22) + v9;
	v29 = getMemFloatPtr(0x587000, 194140 + 8 * v10);
	v23 = *getMemFloatPtr(0x587000, 194140 + 8 * v10) * -12.0;
	v27 = 0;
	v31 = nox_float2int(v23) + v30;
	v12 = a2;
	if (*(uint8_t*)(a2 + 56)) {
		v32 = (uint32_t*)(a2 + 12);
		do {
			v26 -= 63;
			nox_client_drawEnableAlpha_434560(1);
			nox_client_drawSetAlpha_434580(v26);
			v13 = *v8 + *(v32 - 1) - v8[4];
			v14 = *v32 - *((short*)v6 + 52) - *((short*)v6 + 53) - v8[5] + v8[1] - 10;
			v24 = *v28 * -12.0;
			v15 = nox_float2int(v24) + v13;
			v25 = *v29 * -12.0;
			v16 = nox_float2int(v25) + v14;
			v17 = nox_color_rgb_4344A0(200, 200, 200);
			nox_client_drawSetColor_434460(v17);
			nox_client_drawAddPoint_49F500(v11, v31);
			nox_client_drawAddPoint_49F500(v15, v16);
			nox_client_drawLineFromPoints_49E4B0();
			v12 = a2;
			v32 += 2;
			v31 = v16;
			v6 = a1;
			v18 = v27 + 1 < *(unsigned char*)(a2 + 56);
			v11 = v15;
			++v27;
		} while (v18);
	}
	v19 = *(unsigned char*)(v12 + 56);
	if (v19 > 0) {
		v20 = (uint32_t*)(v12 + 8 * v19);
		do {
			v20[2] = *v20;
			v20[3] = v20[1];
			v20 -= 2;
			--v19;
		} while (v19);
	}
	*(uint32_t*)(v12 + 8) = v6[3];
	*(uint32_t*)(v12 + 12) = v6[4];
	v21 = *(uint8_t*)(v12 + 56);
	if (v21 != 5) {
		*(uint8_t*)(v12 + 56) = v21 + 1;
	}
	nox_client_drawEnableAlpha_434560(0);
	return 1;
}

//----- (00499880) --------------------------------------------------------
uint32_t* nox_xxx_fxDrawTurnUndead_499880(short* a1) {
	int i;            // ebx
	uint32_t* result; // eax
	uint32_t* v3;     // esi
	int v4;           // eax
	double v5;        // st7

	if (!*getMemU32Ptr(0x5D4594, 1217508)) {
		*getMemU32Ptr(0x5D4594, 1217508) = nox_xxx_getTTByNameSpriteMB_44CFC0("UndeadKiller");
	}
	for (i = 0; i < 256; i += 6) {
		result = (uint32_t*)nox_xxx_spriteLoadAdd_45A360_drawable(*getMemIntPtr(0x5D4594, 1217508), *a1, a1[1]);
		v3 = result;
		if (result) {
			v4 = 8 * (short)i;
			*((uint16_t*)v3 + 254) = i;
			*((float*)v3 + 117) = *getMemFloatPtr(0x587000, 194136 + v4) * 4.0;
			v5 = *getMemFloatPtr(0x587000, 194140 + v4) * 4.0;
			v3[119] = 0;
			*((float*)v3 + 118) = v5;
			v3[79] = gameFrame();
			v3[81] = *a1;
			v3[82] = a1[1];
			v3[115] = nox_xxx_sprite_4CA540;
			nox_xxx_spriteToList_49BC80_drawable(v3);
			nox_xxx_spriteToSightDestroyList_49BAB0_drawable(v3);
		}
	}
	return result;
}

//----- (00499CF0) --------------------------------------------------------
void nox_xxx_bookRewardCli_499CF0(int* a1, int a2, int a3) {
	unsigned int result; // eax
	int v4;              // esi
	int2 a3a;            // [esp+8h] [ebp-8h]

	if (!nox_common_gameFlags_check_40A5C0(2048) ||
		(result = nox_xxx_bookGet_430B40_get_mouse_prev_seq() - *getMemU32Ptr(0x5D4594, 1217504), result >= 2)) {
		*getMemU32Ptr(0x5D4594, 1217504) = nox_xxx_bookGet_430B40_get_mouse_prev_seq();
		if (a1 == (int*)2) {
			v4 = 0;
		} else {
			v4 = (a1 == (int*)3) + 2;
		}
		a3a.field_0 = 5;
		a3a.field_4 = nox_win_height / 3;
		nox_xxx_bookSetForward_45D200(a1, a2, &a3a);
		nox_xxx_draw_499E70(v4, a3a.field_0, a3a.field_4, 271, 166, 1, 1);
		nox_xxx_draw_499E70(v4, a3a.field_0, a3a.field_4, 135, 166, 2, 1);
		nox_xxx_draw_499E70(v4, a3a.field_0, a3a.field_4 + 166, 135, 166, 2, 1);
		nox_xxx_draw_499E70(v4, a3a.field_0 + 271, a3a.field_4, 271, 166, 1, 2);
		nox_xxx_draw_499E70(v4, a3a.field_0 + 135, a3a.field_4, 135, 166, 2, 2);
		nox_xxx_draw_499E70(v4, a3a.field_0 + 135, a3a.field_4 + 166, 135, 166, 2, 2);
		if (a1 != (int*)4 && a3 == 1) {
			nox_xxx_bookFillAll_45D570((int)a1, a2);
		}
	}
}

//----- (00499F60) --------------------------------------------------------
void sub_499F60(int a1, int a2, int a3, short a4, char a5, char a6, char a7, char a8, char a9, int a10) {
	uint32_t* result; // eax
	int v11;          // edx
	int v12;          // ecx
	uint32_t* v13;    // esi
	int v14;          // eax

	if (!*getMemU32Ptr(0x5D4594, 1217512)) {
		*getMemU32Ptr(0x5D4594, 1217512) = nox_xxx_getTTByNameSpriteMB_44CFC0("RedBubbleParticle");
		*getMemU32Ptr(0x5D4594, 1217516) = nox_xxx_getTTByNameSpriteMB_44CFC0("WhiteBubbleParticle");
		*getMemU32Ptr(0x5D4594, 1217520) = nox_xxx_getTTByNameSpriteMB_44CFC0("LightBlueBubbleParticle");
		*getMemU32Ptr(0x5D4594, 1217524) = nox_xxx_getTTByNameSpriteMB_44CFC0("OrangeBubbleParticle");
		*getMemU32Ptr(0x5D4594, 1217528) = nox_xxx_getTTByNameSpriteMB_44CFC0("GreenBubbleParticle");
		*getMemU32Ptr(0x5D4594, 1217532) = nox_xxx_getTTByNameSpriteMB_44CFC0("VioletBubbleParticle");
		*getMemU32Ptr(0x5D4594, 1217536) = nox_xxx_getTTByNameSpriteMB_44CFC0("LightVioletBubbleParticle");
		*getMemU32Ptr(0x5D4594, 1217540) = nox_xxx_getTTByNameSpriteMB_44CFC0("YellowBubbleParticle");
	}
	result = (uint32_t*)nox_xxx_spriteLoadAdd_45A360_drawable(a1, a2, a3);
	v13 = result;
	if (result) {
		BYTE1(v11) = HIBYTE(a4);
		LOBYTE(result) = *((uint8_t*)result + 160);
		LOBYTE(v12) = *((uint8_t*)v13 + 156);
		*((uint16_t*)v13 + 52) = a4;
		LOBYTE(v11) = *((uint8_t*)v13 + 152);
		v13[108] = nox_color_rgb_4344A0(v11, v12, (int)result);
		if (a1 == *getMemU32Ptr(0x5D4594, 1217512)) {
			v14 = nox_color_rgb_4344A0(255, 128, 128);
		} else if (a1 == *getMemU32Ptr(0x5D4594, 1217516)) {
			v14 = nox_color_rgb_4344A0(255, 255, 255);
		} else if (a1 == *getMemU32Ptr(0x5D4594, 1217524)) {
			v14 = nox_color_rgb_4344A0(255, 100, 50);
		} else if (a1 == *getMemU32Ptr(0x5D4594, 1217528)) {
			v14 = nox_color_rgb_4344A0(64, 255, 64);
		} else if (a1 == *getMemU32Ptr(0x5D4594, 1217532)) {
			v14 = nox_color_rgb_4344A0(255, 100, 255);
		} else if (a1 == *getMemU32Ptr(0x5D4594, 1217536)) {
			v14 = nox_color_rgb_4344A0(255, 200, 255);
		} else if (a1 == *getMemU32Ptr(0x5D4594, 1217540)) {
			v14 = nox_color_rgb_4344A0(255, 255, 200);
		} else {
			v14 = nox_color_rgb_4344A0(200, 200, 255);
		}
		v13[109] = v14;
		*((uint8_t*)v13 + 440) = a5;
		*((uint8_t*)v13 + 443) = a6;
		*((uint8_t*)v13 + 442) = a6;
		*((uint8_t*)v13 + 441) = 1;
		*((uint8_t*)v13 + 444) = a8;
		*((uint8_t*)v13 + 445) = a9;
		*((uint8_t*)v13 + 446) = a7;
		nox_xxx_spriteToSightDestroyList_49BAB0_drawable(v13);
		nox_xxx_spriteTransparentDecay_49B950(v13, a10);
		nox_xxx_sprite_45A110_drawable(v13);
	}
}
// 49A025: variable 'v11' is possibly undefined
// 49A025: variable 'v12' is possibly undefined

//----- (0049A6A0) --------------------------------------------------------
void sub_49A6A0(nox_draw_viewport_t* vp, nox_drawable* dr) {
	uint32_t* a1 = vp;
	int a2 = dr;
	nox_health_change_t* v2; // eax
	int v3;          // esi
	nox_health_change_t* v4; // edi
	int v5;          // edi
	int v6;          // esi
	int v7;          // edi
	nox_health_change_t* v8; // [esp+4h] [ebp-C0h]
	int v9;          // [esp+Ch] [ebp-B8h]
	int v10;         // [esp+10h] [ebp-B4h]
	nox_health_change_t* v11; // [esp+1Ch] [ebp-A8h]
	int v12;         // [esp+20h] [ebp-A4h]
	wchar2_t v13[80]; // [esp+24h] [ebp-A0h]

	v10 = nox_xxx_bookGet_430B40_get_mouse_prev_seq();
	if (a2 == *getMemU32Ptr(0x852978, 8)) {
		v9 = *getMemU32Ptr(0x85B3FC, 940);
	} else {
		v9 = nox_color_yellow_2589772;
	}
	v2 = *(nox_health_change_t**)&dword_5d4594_1301776;
	v8 = *(nox_health_change_t**)&dword_5d4594_1301776;
	if (dword_5d4594_1301776) {
		while (1) {
			v3 = v2->frame;
			v4 = v2->next;
			v11 = v2->next;
			if ((unsigned int)(v10 - v3) <= 0x1E) {
				if (v2->net_code == *(uint32_t*)(a2 + 128)) {
					v5 = *a1 + *(uint32_t*)(a2 + 12) - a1[4];
					v6 = *(uint32_t*)(a2 + 16) + a1[1] + 2 * (v3 - v10) - *(short*)(a2 + 104) -
						 (unsigned long long)(long long)*(float*)(a2 + 100) - a1[5];
					nox_swprintf(v13, L"%d", abs(v8->delta));
					nox_xxx_drawGetStringSize_43F840(*(int*)&dword_5d4594_1301780, v13, &v12, 0, 0);
					v7 = v12 / -2 + v5;
					nox_xxx_drawSetTextColor_434390(nox_color_black_2650656);
					nox_xxx_drawString_43F6E0(*(int*)&dword_5d4594_1301780, (short*)v13, v7 - 1, v6 - 1);
					nox_xxx_drawString_43F6E0(*(int*)&dword_5d4594_1301780, (short*)v13, v7 - 1, v6 + 1);
					nox_xxx_drawString_43F6E0(*(int*)&dword_5d4594_1301780, (short*)v13, v7 + 1, v6 - 1);
					nox_xxx_drawString_43F6E0(*(int*)&dword_5d4594_1301780, (short*)v13, v7 + 1, v6 + 1);
					if (v8->delta <= 0) {
						nox_xxx_drawSetTextColor_434390(v9);
					} else {
						nox_xxx_drawSetTextColor_434390(dword_8531A0_2572);
					}
					nox_xxx_drawString_43F6E0(*(int*)&dword_5d4594_1301780, (short*)v13, v7, v6);
					v4 = v11;
				}
			} else {
				sub_49A880(v2);
			}
			v8 = v4;
			if (!v4) {
				break;
			}
			v2 = v4;
		}
	}
}

//----- (0049B420) --------------------------------------------------------
int sub_49B420(int a1, int a2, int* a3, int a4) {
	int v3; // esi

	if (a2 == 16391) {
		v3 = nox_xxx_wndGetID_46B0A0(a3);
		nox_xxx_clientPlaySoundSpecial_452D80(766, 100);
		if (v3 == 10701) {
			nox_client_quit_4460C0();
			sub_49B6B0();
		} else if (v3 == 10702) {
			LOWORD(a2) = 1008;
			nox_xxx_netClientSend2_4E53C0(31, &a2, 2, 0, 1);
			sub_49B6B0();
			return 0;
		}
	}
	return 0;
}

//----- (0049B7A0) --------------------------------------------------------
void nox_xxx_consoleEsc_49B7A0() {
	int v0; // esi

	v0 = 0;
	if (!nox_xxx_guiCursor_477600() && !nox_video_inFadeTransition_44E0D0()) {
		if (sub_460660()) {
			v0 = 1;
		}
		if (!sub_46A6A0() && v0 != 1) {
			if (sub_45D9B0() == 1) {
				sub_45D870();
			} else {
				if (sub_4BFE40()) {
					v0 = 1;
				}
				if (nox_xxx_quickBarClose_4606B0()) {
					v0 = 1;
				}
				if (sub_462740()) {
					v0 = 1;
				}
				if (!sub_44A4E0() && v0 != 1) {
					if (sub_479590() == 2) {
						sub_4795A0(1);
					} else if (sub_479590() == 3) {
						sub_4795A0(1);
					} else if (sub_479590() == 4) {
						sub_4795A0(1);
					} else if (!sub_478040() && !sub_479950()) {
						if (sub_467C10()) {
							v0 = 1;
						}
						if (nox_xxx_bookHideMB_45ACA0(0)) {
							v0 = 1;
						}
						if (nox_gui_console_Hide_4512B0()) {
							v0 = 1;
						}
						if (sub_446780()) {
							v0 = 1;
						}
						if (nox_xxx_guiServerOptionsTryHide_4574D0()) {
							v0 = 1;
						}
						if (sub_48CAD0()) {
							v0 = 1;
						}
						if (sub_4AD9B0(1)) {
							v0 = 1;
						}
						if (sub_4C35B0(1)) {
							v0 = 1;
						}
						if (!sub_46D6F0() && v0 != 1) {
							if (nox_xxx_game_4DCCB0()) {
								sub_445C40();
							} else {
								nox_xxx_clientPlaySoundSpecial_452D80(231, 100);
							}
						}
					}
				}
			}
		}
	}
}
// 49B874: variable 'v1' is possibly undefined
// 49B881: variable 'v2' is possibly undefined

//----- (0049BBC0) --------------------------------------------------------
void sub_49BBC0() {
	int v0;           // eax
	unsigned char v1; // [esp+0h] [ebp-4h]

	if (getMemByte(0x5D4594, 1303504)) {
		v1 = nox_xxx_spellPhonemes_424A20(getMemByte(0x5D4594, 1303504), getMemByte(0x5D4594, 1303512));
		if (gameFrame() >= *getMemIntPtr(0x5D4594, 1303516)) {
			v0 = nox_xxx_spellGetPhoneme_4FE1C0(nox_player_netCode_85319C, v1);
			nox_xxx_clientPlaySoundSpecial_452D80(v0, 100);
			nox_client_setPhonemeFrame_476E00(*getMemU32Ptr(0x587000, 163576 + 4 * v1));
			*getMemU32Ptr(0x5D4594, 1303516) = gameFrame() + 3;
			dword_5d4594_1303508 = nox_xxx_updateSpellRelated_424830(*(int*)&dword_5d4594_1303508, v1);
			++*getMemU8Ptr(0x5D4594, 1303512);
		}
		if (**(uint32_t**)&dword_5d4594_1303508 == getMemByte(0x5D4594, 1303504)) {
			sub_49BBB0();
		}
	}
}

//----- (0049C160) --------------------------------------------------------
uint32_t* nox_xxx_clientAddRayEffect_49C160(int a1) {
	uint32_t* result;   // eax
	int v2;             // eax
	int v3;             // esi
	int v4;             // eax
	int v5;             // ebx
	uint32_t* v6;       // eax
	uint32_t* v7;       // edi
	int v8;             // esi
	int v9;             // edi
	int v10;            // kr00_4
	int v11;            // ecx
	int v12;            // edx
	int v13;            // edx
	unsigned char* v14; // ecx

	result = *(uint32_t**)getMemAt(0x5D4594, 1304312);
	if (*getMemIntPtr(0x5D4594, 1304312) < 96) {
		if (!*getMemU32Ptr(0x5D4594, 1304352)) {
			*getMemU32Ptr(0x5D4594, 1304352) = nox_xxx_getTTByNameSpriteMB_44CFC0("DynamicLightning");
			*getMemU32Ptr(0x5D4594, 1304356) = nox_xxx_getTTByNameSpriteMB_44CFC0("DynamicChainLightning");
			*getMemU32Ptr(0x5D4594, 1304360) = nox_xxx_getTTByNameSpriteMB_44CFC0("DynamicEnergyBolt");
			*getMemU32Ptr(0x5D4594, 1304364) = nox_xxx_getTTByNameSpriteMB_44CFC0("OrbRay");
			*getMemU32Ptr(0x5D4594, 1304368) = nox_xxx_getTTByNameSpriteMB_44CFC0("PlasmaRay");
			*getMemU32Ptr(0x5D4594, 1304372) = nox_xxx_getTTByNameSpriteMB_44CFC0("DrainManaRay");
			*getMemU32Ptr(0x5D4594, 1304376) = nox_xxx_getTTByNameSpriteMB_44CFC0("HealRay");
			*getMemU32Ptr(0x5D4594, 1304380) = nox_xxx_getTTByNameSpriteMB_44CFC0("CharmRay");
			*getMemU32Ptr(0x5D4594, 1304384) = nox_xxx_getTTByNameSpriteMB_44CFC0("DrainManaOrb");
			*getMemU32Ptr(0x5D4594, 1304388) = nox_xxx_getTTByNameSpriteMB_44CFC0("HealOrb");
			*getMemU32Ptr(0x5D4594, 1304392) = nox_xxx_getTTByNameSpriteMB_44CFC0("CharmOrb");
			*getMemU32Ptr(0x5D4594, 1304396) = nox_xxx_getTTByNameSpriteMB_44CFC0("HarpoonRope");
		}
		v2 = nox_xxx_netClearHighBit_578B30(*(uint16_t*)(a1 + 3));
		v3 = v2;
		v4 = nox_xxx_netClearHighBit_578B30(*(uint16_t*)(a1 + 5));
		v5 = v4;
		v6 = nox_xxx_netTestHighBit_578B70(*(unsigned short*)(a1 + 3)) ? nox_xxx_netSpriteByCodeStatic_45A720(v3)
																	   : nox_xxx_netSpriteByCodeDynamic_45A6F0(v3);
		v7 = v6;
		result = nox_xxx_netTestHighBit_578B70(*(unsigned short*)(a1 + 5)) ? nox_xxx_netSpriteByCodeStatic_45A720(v5)
																		   : nox_xxx_netSpriteByCodeDynamic_45A6F0(v5);
		if (v7 && result) {
			v8 = v7[3];
			v9 = v7[4];
			v10 = result[4] - v9;
			v11 = v8 + ((int)result[3] - v8) / 2;
			result = (uint32_t*)(v9 + v10 / 2);
			switch (*(unsigned char*)(a1 + 1)) {
			case 1u:
				v12 = *getMemU32Ptr(0x5D4594, 1304368);
				break;
			case 2u:
				v12 = *getMemU32Ptr(0x5D4594, 1304380);
				break;
			case 3u:
				v12 = *getMemU32Ptr(0x5D4594, 1304356);
				break;
			case 4u:
				v12 = *getMemU32Ptr(0x5D4594, 1304360);
				break;
			case 5u:
				v12 = *getMemU32Ptr(0x5D4594, 1304372);
				break;
			case 6u:
				v12 = *getMemU32Ptr(0x5D4594, 1304376);
				break;
			case 7u:
				v12 = *getMemU32Ptr(0x5D4594, 1304396);
				break;
			case 0x8Cu:
				v12 = *getMemU32Ptr(0x5D4594, 1304352);
				break;
			default:
				return result;
			}
			result = (uint32_t*)nox_xxx_spriteLoadAdd_45A360_drawable(v12, v11, v9 + v10 / 2);
			if (!result) {
				return result;
			}
			*((uint8_t*)result + 432) = 1;
			*(uint32_t*)((char*)result + 437) = *(unsigned short*)(a1 + 3);
			*(uint32_t*)((char*)result + 441) = *(unsigned short*)(a1 + 5);
			v13 = 0;
			*(uint32_t*)((char*)result + 433) = *(unsigned char*)(a1 + 2);
			v14 = getMemAt(0x5D4594, 1303924);
			while (*(uint32_t*)v14) {
				v14 += 4;
				++v13;
				if ((int)v14 >= (int)getMemAt(0x5D4594, 1304308)) {
					return result;
				}
			}
			*getMemU32Ptr(0x5D4594, 1303924 + 4 * v13) = result;
		}
	}
	return result;
}
// 49C248: variable 'v2' is possibly undefined
// 49C256: variable 'v4' is possibly undefined

//----- (0049C760) --------------------------------------------------------
int nox_xxx_wnd_49C760(int a1, int a2, int* a3, int a4) {
	int v3; // esi

	if (a2 == 16391) {
		v3 = nox_xxx_wndGetID_46B0A0(a3);
		nox_xxx_clientPlaySoundSpecial_452D80(766, 100);
		if (v3 == 4103) {
			sub_49C7A0();
		}
	}
	return 1;
}

//----- (0049CA60) --------------------------------------------------------
int sub_49CA60(int a1, int a2, int* a3, int a4) {
	int v3;       // esi
	uint32_t* v4; // eax
	int v5;       // eax
	int v6;       // eax

	if (a2 == 16391) {
		v3 = nox_xxx_wndGetID_46B0A0(a3);
		nox_xxx_clientPlaySoundSpecial_452D80(766, 100);
		if (v3 == 10353) {
			nox_xxx_wnd_46C6E0(*(int*)&dword_5d4594_1305684);
			nox_xxx_wndClearCaptureMain_46ADE0(*(int*)&dword_5d4594_1305684);
			if (nox_common_gameFlags_check_40A5C0(128) && nox_server_sanctuaryHelp_54276) {
				nox_xxx_cliShowHelpGui_49C560();
			} else {
				sub_459D80(0);
			}
			v4 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1305684, 10352);
			v5 = nox_window_call_field_94((int)v4, 16404, 0, 0);
			nox_server_connectionType_3596 = v5 + 1;
			v6 = sub_40A710(v5 + 1);
			nox_xxx_rateUpdate_40A6D0(v6);
			nox_xxx_windowDestroyMB_46C4E0(*(uint32_t**)&dword_5d4594_1305684);
			dword_5d4594_1305684 = 0;
			nox_xxx_windowFocus_46B500(0);
		}
	}
	return 1;
}

// Most probably borders with alpha
//----- (0049CD30) --------------------------------------------------------
void sub_49CD30(int xLeft, int yTop, int a3, int a4, int a5, int a6) {
	nox_rect rc; // [esp+10h] [ebp-10h]

	if (a3) {
		if (a4) {
			if (!nox_draw_curDrawData_3799572->flag_0 ||
				(noxSetRect(&rc, xLeft, yTop, xLeft + a3, yTop + a4),
				 nox_xxx_utilRect_49F930((int4*)&rc, (int4*)&rc, (int4*)(&nox_draw_curDrawData_3799572->clip)))) {
				nox_draw_set54RGB32_434040(a5);
				sub_434080(a6);
				nox_client_drawAddPoint_49F500(xLeft, yTop);
				nox_client_drawAddPoint_49F500(xLeft + a3 - 1, yTop);
				sub_49E4F0(64);
				nox_client_drawAddPoint_49F500(xLeft + a3, yTop);
				nox_client_drawAddPoint_49F500(xLeft + a3, yTop + a4 - 1);
				sub_49E4F0(64);
				nox_client_drawAddPoint_49F500(xLeft + a3, yTop + a4);
				nox_client_drawAddPoint_49F500(xLeft, yTop + a4);
				sub_49E4F0(64);
				nox_client_drawAddPoint_49F500(xLeft, yTop + a4 - 1);
				nox_client_drawAddPoint_49F500(xLeft, yTop + 1);
				sub_49E4F0(64);
			}
		}
	}
}

//----- (0049FDB0) --------------------------------------------------------
void sub_49FDB0(int a1) {
	unsigned char* v1; // ebx
	int j;             // esi
	int v3;            // eax
	unsigned char* v4; // ebx
	int i;             // esi
	int v6;            // eax
	int v7;            // [esp+0h] [ebp-90h]
	char v8[140];      // [esp+4h] [ebp-8Ch]

	if (!dword_5d4594_1305788) {
		if (0) {
			v7 = 0;
			if (*getMemU32Ptr(0x587000, 166016 + 4 * a1) > 0) {
				v4 = getMemAt(0x587000, 166032 + 80 * a1);
				do {
					for (i = 0; i < (char)*v4; ++i) {
						v6 = 8 * (12 * a1 + (char)v4[i + 1]);
						sub_420DA0(*getMemFloatPtr(0x587000, 165360 + v6), *getMemFloatPtr(0x587000, 165364 + v6));
					}
					strcpy(&v8[4], *((const char**)v4 + 3));
					sub_4211D0((int)v8);
					sub_4214D0();
					v4 += 16;
					++v7;
				} while (v7 < *getMemIntPtr(0x587000, 166016 + 4 * a1));
			}
		} else {
			v1 = getMemAt(0x587000, 165744);
			do {
				for (j = 0; j < (char)*v1; ++j) {
					v3 = 8 * (char)v1[j + 1];
					sub_420DA0(*getMemFloatPtr(0x587000, 165104 + v3), *getMemFloatPtr(0x587000, 165108 + v3));
				}
				strcpy(&v8[4], *((const char**)v1 + 3));
				sub_4211D0((int)v8);
				sub_4214D0();
				v1 += 16;
			} while ((int)v1 < (int)getMemAt(0x587000, 166016));
		}
		dword_5d4594_1305788 = 1;
	}
}

//----- (004A0030) --------------------------------------------------------
int nox_wol_servers_addResult_4A0030(nox_gui_server_ent_t* srv) {
	int* v3;     // edi
	wchar2_t* v6; // ebp
	wchar2_t* v7; // eax
	wchar2_t* v8; // ebp
	wchar2_t* v9; // eax

	nox_gui_server_ent_t* rec = calloc(1, sizeof(nox_gui_server_ent_t));
	memcpy(rec, srv, sizeof(nox_gui_server_ent_t));

	int v2 = 0;
	switch (nox_wol_servers_sorting_166704) {
	case 0: // by name (asc)
		if (nox_gui_wol_servers_list.field_1 == &nox_gui_wol_servers_list) {
			return sub_425790(&nox_gui_wol_servers_list, rec);
		}
		v3 = nox_common_list_getFirstSafe_425890(&nox_gui_wol_servers_list);
		if (!v3) {
			nox_common_list_append_4258E0(&nox_gui_wol_servers_list, rec);
			return 0;
		}
		do {
			if (nox_strcmpi(rec->server_name, (const char*)v3 + 120) <= 0) {
				nox_common_list_append_4258E0((int)v3, rec);
				return v2;
			}
			++v2;
			v3 = nox_common_list_getNextSafe_4258A0(v3);
		} while (v3);
		nox_common_list_append_4258E0(&nox_gui_wol_servers_list, rec);
		return v2;
	case 1: // by name (desc)
		if (nox_gui_wol_servers_list.field_1 == &nox_gui_wol_servers_list) {
			return sub_425790(&nox_gui_wol_servers_list, rec);
		}
		v3 = nox_common_list_getFirstSafe_425890(&nox_gui_wol_servers_list);
		if (!v3) {
			nox_common_list_append_4258E0(&nox_gui_wol_servers_list, rec);
			return 0;
		}
		while (nox_strcmpi(rec->server_name, (const char*)v3 + 120) < 0) {
			++v2;
			v3 = nox_common_list_getNextSafe_4258A0(v3);
			if (!v3) {
				nox_common_list_append_4258E0(&nox_gui_wol_servers_list, rec);
				return v2;
			}
		}
		nox_common_list_append_4258E0((int)v3, rec);
		return v2;
	case 2: // by players (asc)
		rec->sort_key = rec->players;
		return sub_425790(&nox_gui_wol_servers_list, rec);
	case 3: // by players (desc)
		rec->sort_key = 32 - rec->players;
		return sub_425790(&nox_gui_wol_servers_list, rec);
	case 4: // by mode (asc)
		if (nox_gui_wol_servers_list.field_1 == &nox_gui_wol_servers_list) {
			return sub_425790(&nox_gui_wol_servers_list, rec);
		}
		v6 = nox_gui_wol_gameModeString_43BCB0(rec->flags);
		v3 = nox_common_list_getFirstSafe_425890(&nox_gui_wol_servers_list);
		if (!v3) {
			nox_common_list_append_4258E0(&nox_gui_wol_servers_list, rec);
			return 0;
		}
		while (1) {
			v7 = nox_gui_wol_gameModeString_43BCB0(*(uint16_t*)((char*)v3 + 163));
			if (nox_wcscmp(v6, v7) <= 0) {
				nox_common_list_append_4258E0((int)v3, rec);
				return v2;
			}
			++v2;
			v3 = nox_common_list_getNextSafe_4258A0(v3);
			if (!v3) {
				nox_common_list_append_4258E0(&nox_gui_wol_servers_list, rec);
				return v2;
			}
		}
	case 5: // by mode (desc)
		if (nox_gui_wol_servers_list.field_1 == &nox_gui_wol_servers_list) {
			return sub_425790(&nox_gui_wol_servers_list, rec);
		}
		v8 = nox_gui_wol_gameModeString_43BCB0(rec->flags);
		v3 = nox_common_list_getFirstSafe_425890(&nox_gui_wol_servers_list);
		if (!v3) {
			nox_common_list_append_4258E0(&nox_gui_wol_servers_list, rec);
			return 0;
		}
		while (1) {
			v9 = nox_gui_wol_gameModeString_43BCB0(*(uint16_t*)((char*)v3 + 163));
			if (nox_wcscmp(v8, v9) >= 0) {
				break;
			}
			++v2;
			v3 = nox_common_list_getNextSafe_4258A0(v3);
			if (!v3) {
				nox_common_list_append_4258E0(&nox_gui_wol_servers_list, rec);
				return v2;
			}
		}
		nox_common_list_append_4258E0((int)v3, rec);
		return v2;
	case 6: // by ping (asc)
		rec->sort_key = rec->ping;
		return sub_425790(&nox_gui_wol_servers_list, rec);
	case 7: // by ping (desc)
		rec->sort_key = 1000 - rec->ping;
		return sub_425790(&nox_gui_wol_servers_list, rec);
	case 8: // by status (asc)
		rec->sort_key = rec->status & 0x30;
		return sub_425790(&nox_gui_wol_servers_list, rec);
	case 9: // by status (desc)
		rec->sort_key = 48 - (rec->status & 0x30);
		return sub_425790(&nox_gui_wol_servers_list, rec);
	default:
		return 0;
	}
}

//----- (004A0360) --------------------------------------------------------
int* sub_4A0360() {
	int* result; // eax
	int* i;      // esi

	result = nox_common_list_getFirstSafe_425890(&nox_gui_wol_servers_list);
	for (i = result; result; i = result) {
		nox_gui_wol_newServerLine_43B7C0(i);
		result = nox_common_list_getNextSafe_4258A0(i);
	}
	return result;
}

//----- (004A0390) --------------------------------------------------------
int* sub_4A0390() {
	uint32_t* v0; // ecx
	int* v1;      // esi
	int* v2;      // edi
	int v4[3];    // [esp+0h] [ebp-Ch]
	uint32_t* v5; // [esp+4h] [ebp-8h]

	nox_common_list_clear_425760(&v4);
	v0 = nox_gui_wol_servers_list.field_1;
	v4[0] = nox_gui_wol_servers_list.field_0;
	v5 = nox_gui_wol_servers_list.field_1;
	if (nox_gui_wol_servers_list.field_0) {
		*(uint32_t*)((uint32_t)nox_gui_wol_servers_list.field_0 + 4) = &v4;
		v0 = v5;
	}
	if (v0) {
		*v0 = &v4;
	}
	nox_common_list_clear_425760(&nox_gui_wol_servers_list);
	v1 = nox_common_list_getFirstSafe_425890(&v4);
	if (v1) {
		do {
			v2 = nox_common_list_getNextSafe_4258A0(v1);
			nox_wol_servers_addResult_4A0030(v1);
			v1 = v2;
		} while (v2);
	}
	return sub_4A0360();
}

