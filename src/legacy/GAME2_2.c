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
#include "GAME3_3.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__draw__debugdraw.h"
#include "client__draw__staticdraw.h"
#include "client__drawable__drawable.h"

#include "client__gui__gadgets__listbox.h"
#include "client__gui__guibook.h"
#include "client__gui__guicon.h"
#include "client__gui__guishop.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__tooltip.h"
#include "client__gui__window.h"

#include "client__video__draw_common.h"

#include "common/fs/nox_fs.h"
#include "common__binfile.h"
#include "common__magic__speltree.h"
#include "common__net_list.h"
#include "common__strman.h"
#include "input.h"
#include "input_common.h"
#include "operators.h"

extern uint32_t dword_8531A0_2576;
extern uint32_t dword_5d4594_1098456;
extern uint32_t dword_5d4594_1193352;
extern uint32_t dword_5d4594_1096636;
extern uint32_t dword_5d4594_3807116;
extern uint32_t dword_5d4594_1098620;
extern uint32_t dword_5d4594_1123520;
extern uint32_t dword_5d4594_1193188;
extern uint32_t dword_5d4594_1098596;
extern uint32_t dword_5d4594_3799452;
extern uint32_t dword_5d4594_1098600;
extern uint32_t dword_5d4594_3807152;
extern uint32_t dword_5d4594_1098616;
extern uint32_t dword_5d4594_3807136;
extern uint32_t dword_5d4594_1098604;
extern uint32_t dword_5d4594_3804684;
extern uint32_t dword_5d4594_3807140;
extern uint32_t nox_xxx_waypointCounterMB_587000_154948;
extern uint32_t dword_5d4594_1098592;
extern uint32_t dword_5d4594_1098580;
extern uint32_t dword_5d4594_3798812;
extern uint32_t dword_5d4594_3798800;
extern uint32_t dword_5d4594_3798828;
extern uint64_t qword_581450_9552;
extern uint64_t qword_581450_9544;
extern uint32_t dword_5d4594_1098624;
extern uint32_t dword_5d4594_3798816;
extern uint32_t dword_5d4594_3798808;
extern uint32_t dword_5d4594_3798832;
extern uint32_t dword_5d4594_1193384;
extern uint32_t dword_5d4594_1193348;
extern uint32_t dword_5d4594_1193360;
extern uint32_t nox_client_highResFrontWalls_80820;
extern uint32_t dword_5d4594_3798836;
extern uint32_t dword_5d4594_1107036;
extern uint32_t dword_5d4594_251572;
extern uint32_t dword_5d4594_1098628;
extern uint32_t dword_5d4594_3798804;
extern uint32_t dword_5d4594_1098576;
extern uint32_t dword_5d4594_3798820;
extern uint32_t dword_5d4594_3798824;
extern void* dword_587000_155144;
extern uint32_t dword_5d4594_3798840;
extern void* dword_5d4594_1123524;
extern uint32_t dword_5d4594_1193380;
extern int nox_win_width;
extern int nox_win_height;

extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_yellow_2589772;

extern nox_render_data_t* nox_draw_curDrawData_3799572;

extern obj_5D4594_2650668_t** ptr_5D4594_2650668;

extern uint32_t nox_tile_def_cnt;
extern nox_tileDef_t nox_tile_defs_arr[176];

uint8_t** nox_pixbuffer_rows_3798784 = 0;

void* dword_5d4594_1096640 = 0;

void (*func_587000_154940)(int2*, uint32_t, uint32_t) = nox_xxx_tileDraw_4815E0;
int (*func_587000_154944)(int, int) = nox_xxx_drawTexEdgesProbably_481900;

void* nox_client_spriteUnderCursorXxx_1096644 = 0;
uint32_t nox_client_highResFloors_154952 = 1;
void* nox_video_tileBuf_ptr_3798796 = 0;
void* nox_video_tileBuf_end_3798844 = 0;


// Batch 314 functions (sub_476AE0..sub_481770) ported to globals314.go.


// Batch 315 functions (nox_xxx_drawTexEdgesProbably_481900..sub_484450) ported to globals315.go.

//----- (00484C00) --------------------------------------------------------
long long sub_484C00(int a1, int a2) {
	long long result; // rax

	result = (long long)((double)a2 * 0.0027777778 * *(double*)&qword_581450_9552 + *(double*)&qword_581450_9544);
	*(uint16_t*)(a1 + 28) = result;
	*(uint32_t*)(a1 + 32) = 0;
	return result;
}

//----- (00484C30) --------------------------------------------------------
long long nox_xxx_spriteChangeLightSize_484C30(int a1, int a2) {
	long long result; // rax

	result = (long long)((double)a2 * 0.0027777778 * *(double*)&qword_581450_9552 + *(double*)&qword_581450_9544);
	*(uint16_t*)(a1 + 30) = result;
	return result;
}

//----- (00484CE0) --------------------------------------------------------
int sub_484CE0(int a1, float a2) {
	int result; // eax

	if (a2 > 63.0) {
		a2 = 63.0;
	}
	*(float*)(a1 + 4) = a2;
	result = sub_484C60(a2);
	*(uint32_t*)(a1 + 8) = result;
	return result;
}

//----- (00484D70) --------------------------------------------------------
int nox_xxx_spriteChangeIntensity_484D70_light_intensity(int a1, float a2) {
	int result; // eax

	if (a2 > 63.0) {
		a2 = 63.0;
	}
	*(float*)(a1 + 4) = a2;
	*(uint32_t*)(a1 + 12) = (long long)(a2 * *(double*)&qword_581450_9552 + *(double*)&qword_581450_9544);
	result = sub_484C60(a2);
	*(uint32_t*)(a1 + 8) = result;
	return result;
}


// 485CB9: variable 'v21' is possibly undefined
// 485B30: using guessed type char var_20[32];

// 485EEB: variable 'v25' is possibly undefined
// 485D40: using guessed type char var_20[32];

//----- (00486B60) --------------------------------------------------------
int sub_486B60(int a1, int a2) {
	int v2;       // ebp
	FILE* v3;     // eax
	FILE* v6;     // eax
	FILE* v7;     // esi
	int v8;       // edi
	int v9;       // eax
	int v10;      // ecx
	int v12;      // [esp+10h] [ebp-12Ch]
	char v13[8];  // [esp+14h] [ebp-128h]
	char v14[16]; // [esp+1Ch] [ebp-120h]
	int v15[12];  // [esp+2Ch] [ebp-110h]

	v12 = 1;
	v2 = sub_4866D0((uint32_t*)a1, a2);
	sub_486E00(a1);
	v3 = *(FILE**)(a1 + 268);
	*(uint32_t*)(a1 + 280) = v3;
	*(uint32_t*)(a1 + 284) = *(uint32_t*)(v2 + 20);
	if (nox_fs_fseek_start(v3, *(uint32_t*)(v2 + 16))) {
		v12 = 0;
	}
	if (!*(uint32_t*)(v2 + 20)) {
		v12 = 0;
	}
	if (!*(uint32_t*)(a1 + 276)) {
		return v12;
	}
	strcpy((char*)&v15[3], (const char*)(a1 + 8));
	strcat((char*)&v15[3], (const char*)v2);
	strcat((char*)&v15[3], ".wav");
	v6 = nox_fs_open((const char*)&v15[3]);
	v7 = v6;
	v8 = 0;
	*(uint32_t*)(a1 + 272) = v6;
	if (!v6) {
		return v12;
	}
	if (nox_binfile_fread_raw_40ADD0((char*)v15, 0xCu, 1u, v6) != 1 || v15[0] != 1179011410 || v15[2] != 1163280727) {
		printf("error: '%s' is bad - cannot read\n", &v15[3]);
		if (*(uint32_t*)(a1 + 272)) {
			nox_fs_close(*(FILE**)(a1 + 272));
			*(uint32_t*)(a1 + 272) = 0;
		}
		return v12;
	}
	if (nox_binfile_fread_raw_40ADD0(v13, 8u, 1u, v7) != 1) {
		goto LABEL_18;
	}
	while (1) {
		if (*(uint32_t*)v13 == 544501094) {
			nox_binfile_fread_raw_40ADD0(v14, 0x10u, 1u, v7);
			nox_fs_fseek_cur(v7, *(uint32_t*)&v13[4] - 16);
			goto LABEL_15;
		}
		if (*(uint32_t*)v13 == 1635017060) {
			break;
		}
		nox_fs_fseek_cur(v7, *(int*)&v13[4]);
	LABEL_15:
		if (nox_binfile_fread_raw_40ADD0(v13, 8u, 1u, v7) != 1) {
			goto LABEL_18;
		}
	}
	v8 = *(uint32_t*)&v13[4];
LABEL_18:
	*(uint32_t*)(v2 + 28) = 2;
	if (*(unsigned short*)&v14[12] / (int)*(unsigned short*)&v14[2] == 2) {
		*(uint32_t*)(v2 + 28) = 6;
	}
	if (*(uint16_t*)&v14[2] == 2) {
		v9 = *(uint32_t*)(v2 + 28);
		LOBYTE(v9) = v9 | 1;
		*(uint32_t*)(v2 + 28) = v9;
	}
	*(uint32_t*)(v2 + 24) = *(uint32_t*)&v14[4];
	v10 = *(uint32_t*)(a1 + 272);
	*(uint32_t*)(a1 + 284) = v8;
	*(uint32_t*)(a1 + 280) = v10;
	return 1;
}

//----- (00486E30) --------------------------------------------------------
int sub_486E30(nox_audio_channel_t* a1, nox_audio_voice_t* a2) {
	int result; // eax

	a2->field_132 = a1;
	++a1->field_192;
	++a1->field_212;
	nox_common_list_append_4258E0((nox_list_item_t*)a1->field_200, (nox_list_item_t*)a2);
	result = a1->field_212 - 1;
	a1->field_212 = result;
	if (result < 0) {
		a1->field_212 = 0;
	}
	return result;
}

//----- (00486FA0) --------------------------------------------------------
nox_audio_driver_t* sub_486FA0(int a1) {
	nox_audio_driver_t* result; // eax
	nox_audio_driver_t* v2;     // edi
	int v3;                     // eax

	result = sub_486FE0(a1);
	v2 = result;
	if (result) {
		v3 = *(uint32_t*)(a1 + 12);
		LOBYTE(v3) = v3 | 1;
		*(uint32_t*)(a1 + 12) = v3;
		sub_487050(v2);
		if (*(uint8_t*)(a1 + 8) & 2) {
			*getMemU32Ptr(0x5D4594, 1193332) = 1;
		}
		result = v2;
	}
	return result;
}

//----- (00487050) --------------------------------------------------------
void sub_487050(nox_audio_driver_t* a1) { nox_common_list_append_4258E0(*(int*)&dword_587000_155144, a1); }

//----- (00487150) --------------------------------------------------------
nox_audio_channel_t* sub_487150(int a1, const void* a2) {
	int v2;                  // edi
	nox_audio_channel_t* v3; // esi
	nox_audio_channel_t* v4; // eax
	int v6;                  // [esp+8h] [ebp-4h]

	v2 = a1;
	if (a1 == -1) {
		v2 = 0;
	}
	sub_487360(v2, (int**)&a1, &v6);
	if (!a1) {
		return 0;
	}
	v3 = ((nox_audio_driver_t*)a1)->channels[v6];
	if (!v3) {
		v4 = sub_4871C0((nox_audio_driver_t*)a1, v6, a2);
		v3 = v4;
		if (!v4) {
			return 0;
		}
		v4->field_188 = v2;
		sub_487310(v4);
	}
	++v3->field_16;
	return v3;
}

//----- (00487310) --------------------------------------------------------
int sub_487310(uint32_t* a1) {
	int result; // eax

	++*(uint32_t*)((uint32_t)dword_587000_155144 + 24);
	nox_common_list_append_4258E0((uint32_t)dword_587000_155144 + 12, a1);
	result = *(uint32_t*)((uint32_t)dword_587000_155144 + 24) - 1;
	*(uint32_t*)((uint32_t)dword_587000_155144 + 24) = result;
	if (result < 0) {
		*(uint32_t*)((uint32_t)dword_587000_155144 + 24) = 0;
	}
	return result;
}

//----- (004873C0) --------------------------------------------------------
int sub_4873C0(int a3) {
	int v1;           // esi
	long long v3;     // rax
	unsigned int v4;  // ecx
	int v5;           // ebp
	bool v6;          // cf
	unsigned int v7;  // ebx
	unsigned int v8;  // ecx
	int v9;           // edi
	unsigned int v10; // eax
	uint32_t* v11;    // ebx
	int v12;          // edi
	int v13;          // ebp
	uint32_t* v14;    // esi
	int v15;          // [esp+10h] [ebp-Ch]
	int v16;          // [esp+18h] [ebp-4h]
	int v17;          // [esp+20h] [ebp+4h]

	v1 = a3;
	if (*(uint32_t*)(a3 + 212)) {
		return -2146304000;
	}
	v3 = nox_platform_get_ticks();
	v4 = *(uint32_t*)(a3 + 248);
	v5 = v3;
	v6 = (unsigned int)v3 < v4;
	v7 = v3 - v4;
	v8 = *(uint32_t*)(a3 + 224);
	v16 = HIDWORD(v3);
	v9 = HIDWORD(v3) - (v6 + *(uint32_t*)(a3 + 252));
	v10 = *(uint32_t*)(a3 + 228);
	if (__PAIR64__(v9, v7) >= __PAIR64__(v10, v8)) {
		*(uint32_t*)(a3 + 232) = v7;
		*(uint32_t*)(a3 + 236) = v9;
		if (*(uint64_t*)(a3 + 240) > 10 * __PAIR64__(v10, v8)) {
			*(uint32_t*)(a3 + 240) = 0;
			*(uint32_t*)(a3 + 244) = 0;
		}
		if (__PAIR64__(v9, v7) > *(uint64_t*)(a3 + 240)) {
			*(uint32_t*)(a3 + 240) = v7;
			*(uint32_t*)(a3 + 244) = v9;
		}
		v11 = (uint32_t*)(a3 + 88);
		v15 = a3 + 88;
		sub_486520((unsigned int*)(a3 + 88));
		if (*(uint32_t*)(a3 + 184)) {
			sub_486520(*(unsigned int**)(a3 + 184));
		}
		if (!*(uint32_t*)(a3 + 184) || !(v17 = sub_486550(*(uint8_t**)(a3 + 184)))) {
			v17 = sub_486550((uint8_t*)(v1 + 88));
		}
		*(uint32_t*)(v1 + 248) = v5;
		*(uint32_t*)(v1 + 252) = v16;
		v12 = *(uint32_t*)(v1 + 200);
		if (v12 != v1 + 200) {
			do {
				v13 = *(uint32_t*)v12;
				if (*(uint8_t*)(v12 + 124) & 1 && *(uint32_t*)(v12 + 288)) {
					if ((sub_486520((unsigned int*)(v12 + 16)), v17) || sub_486550((uint8_t*)(v12 + 16)) ||
						*(uint32_t*)(v12 + 116) && sub_486550(*(uint8_t**)(v12 + 116)) ||
						*(uint32_t*)(v12 + 112) && sub_486550(*(uint8_t**)(v12 + 112))) {
						sub_4BD840((nox_audio_voice_t*)v12);
						(*(void (**)(int))(*(uint32_t*)(v12 + 172) + 32))(v12);
					}
				}
				v12 = v13;
			} while (v13 != v1 + 200);
			v11 = (uint32_t*)v15;
		}
		v14 = *(uint32_t**)(v1 + 184);
		if (v14) {
			sub_486620(v14);
		}
		sub_486620(v11);
	}
	return 0;
}

//----- (00487750) --------------------------------------------------------
nox_audio_voice_t* sub_487750(int a1) {
	nox_audio_voice_t* v1; // eax
	nox_audio_voice_t* v2; // esi

	if ((int)((nox_audio_channel_t*)a1)->field_192 >= (int)((nox_audio_channel_t*)a1)->field_196) {
		return 0;
	}
	v1 = sub_4BD720((nox_audio_channel_t*)a1);
	v2 = v1;
	if (!v1) {
		return 0;
	}
	sub_486E30((nox_audio_channel_t*)a1, v1);
	return v2;
}

//----- (00487790) --------------------------------------------------------
int sub_487790(int a1, int a2) {
	int v2; // esi
	int v3; // edi

	v2 = 0;
	if (sub_487750(a1)) {
		v3 = a2;
		do {
			++v2;
			--v3;
		} while (v3 && sub_487750(a1));
	}
	return v2;
}

//----- (00487C50) --------------------------------------------------------
int sub_487C50(int a1, uint32_t* a2) {
	int result; // eax

	nox_common_list_append_4258E0(a1 + 8, a2);
	result = a2[4] + *(uint32_t*)(a1 + 4);
	*(uint32_t*)(a1 + 4) = result;
	a2[5] = a1;
	return result;
}

//----- (00487D70) --------------------------------------------------------
int nox_xxx_wndEditProc_487D70_key(uint32_t* a1, nox_entryField_data* v4, int a3, int a4) {
	switch (a3) {
	case 1:
	case 58:
	case 59:
	case 60:
	case 61:
	case 62:
	case 63:
	case 64:
	case 65:
	case 66:
	case 67:
	case 68:
	case 87:
	case 88:
	case 199:
	case 201:
	case 207:
	case 209:
		return 0;
	case 14:
	case 211:
		if (a3 != 14 && (nox_strman_get_lang_code() == 6 || nox_strman_get_lang_code() == 8)) {
			break;
		}
		if (a4 != 2) {
			return 1;
		}
		if (!v4->ime_len) {
			short v6 = v4->text_len;
			if (!v6) {
				return 1;
			}
			unsigned short v7 = v6 - 1;
			v4->text_len = v7;
			v4->text[v7] = 0;
			return 1;
		}
		break;
	case 15:
	case 205:
	case 208:
		if (a4 != 2) {
			return 1;
		}
		nox_xxx_wndRetNULL_46A8A0();
		return 1;
	case 28:
	case 156:
		if (a4 != 2 || v4->field_1044) {
			return 1;
		}
		nox_window_call_field_94(a1[13], 16415, (int)a1, 0);
		return 1;
	case 200:
	case 203:
		if (a4 != 2) {
			return 1;
		}
		nox_xxx_wndRetNULL_0_46A8B0();
		return 1;
	default:
		break;
	}
	if (nox_strman_get_lang_code() == 6 || nox_strman_get_lang_code() == 8) {
		if (!v4->field_1036 && !v4->field_1032 && !v4->field_1028) {
			wchar2_t* v8 = nox_input_getStringBuffer_57011C();
			nox_wcscpy(v4->ime_text, (const wchar2_t*)v8);
			nox_input_freeStringBuffer_57011C(v8);
			v4->ime_len = nox_wcslen(v4->ime_text);
			if (0) { // if (!nox_xxx_string_5702B4(*(uint32_t***)&dword_5d4594_1193348))
				return 1;
			}
			// nox_xxx_string_570392(*(uint32_t***)&dword_5d4594_1193348);
			nox_window_set_hidden(v4->field_1048, 1);
			return 1;
		}
	}
	unsigned short v9 = nox_input_scanCodeToAlpha_47F950(a3);
	if (!v9 || a4 != 2) {
		return 1;
	}
	int v10 = 0;
	if (v4->field_1028) {
		v10 = iswdigit(v9);
		if (!v10) {
			return 1;
		}
	} else if (v4->field_1032) {
		v10 = iswalnum(v9);
		if (!v10) {
			return 1;
		}
	}
	int v11 = v4->text_len;
	if ((unsigned short)v11 >= v4->max_len - 1) {
		return 1;
	}
	v4->text[v11] = v9;
	v4->text[(unsigned short)++v4->text_len] = 0;
	return 1;
}
int nox_xxx_wndEditProc_487D70(nox_window* a1p, int a2, int a3, int a4) {
	uint32_t* a1 = a1p;
	nox_entryField_data* v4; // esi
			 //	int result;          // eax
			 //	short v6;          // ax
			 //	unsigned short v7; // ax
			 //	unsigned short v9; // di
			 //	int v10;             // eax
			 //	int v11;             // eax
	int v12; // eax
	int v13; // eax
	int v14; // eax
	int v15; // eax
	int v16; // [esp-10h] [ebp-20h]
	int v17; // [esp-10h] [ebp-20h]

	v4 = a1[8];
	switch (a2) {
	case 7:
		a1[9] |= 2u;
		nox_xxx_windowFocus_46B500((int)a1);
		return 1;
	case 8:
		v15 = a1[11];
		if (v15 & 0x100) {
			nox_window_call_field_94(a1[13], 0x4000, (int)a1, 0);
		}
		return 1;
	case 17:
		v12 = a1[11];
		if (!(v12 & 0x100)) {
			return 1;
		}
		v16 = a1[13];
		a1[9] |= 2u;
		nox_window_call_field_94(v16, 16389, (int)a1, 0);
		nox_xxx_windowFocus_46B500((int)a1);
		return 1;
	case 18:
		v13 = a1[11];
		if (v13 & 0x100) {
			v14 = a1[9];
			LOBYTE(v14) = v14 & 0xFD;
			v17 = a1[13];
			a1[9] = v14;
			nox_window_call_field_94(v17, 16390, (int)a1, 0);
		}
		return 1;
	case 21:
		return nox_xxx_wndEditProc_487D70_key(a1, v4, a3, a4);
	default:
		return 0;
	}
}

//----- (00488160) --------------------------------------------------------
int nox_xxx_wndEditDrawNoImage_488160(int a1, int a2) {
	int v2;          // edi
	int v3;          // edx
	int v4;          // ebx
	int v5;          // ecx
	int v6;          // kr04_4
	int v7;          // ebp
	nox_entryField_data* v8; // ecx
	signed short v9; // ax
	size_t v10;      // edx
	size_t v11;      // eax
	short* v12;      // edi
	int i;           // ecx
	uint32_t* v14;   // eax
	int v15;         // eax
	int v16;         // ebx
	bool v17;        // zf
	int v19;         // [esp-28h] [ebp-260h]
	int v20;         // [esp-14h] [ebp-24Ch]
	int v21;         // [esp+10h] [ebp-228h]
	int v22;         // [esp+14h] [ebp-224h]
	nox_entryField_data* v23; // [esp+18h] [ebp-220h]
	int v24;         // [esp+1Ch] [ebp-21Ch]
	wchar2_t* v25;    // [esp+20h] [ebp-218h]
	short* v26;      // [esp+24h] [ebp-214h]
	int yTop;        // [esp+28h] [ebp-210h]
	int xLeft;       // [esp+2Ch] [ebp-20Ch]
	int v29;         // [esp+30h] [ebp-208h]
	int v30;         // [esp+34h] [ebp-204h]
	short v31[256];  // [esp+38h] [ebp-200h]

	v2 = a1;
	v3 = *(uint32_t*)(a2 + 20);
	v25 = *(wchar2_t**)(a2 + 28);
	v23 = *(nox_entryField_data**)(a1 + 32);
	v22 = 0;
	v24 = 0;
	v23->field_1044 = 0;
	v30 = v3;
	v26 = v31;
	nox_client_wndGetPosition_46AA60((uint32_t*)a1, &xLeft, &yTop);
	v4 = xLeft;
	v21 = *(uint32_t*)(a1 + 8);
	v5 = nox_xxx_guiFontHeightMB_43F320(*(uint32_t*)(a2 + 200));
	v6 = *(uint32_t*)(a1 + 12);
	v29 = v5;
	v7 = yTop + v6 / 2 - v5 / 2;
	if (((*(uint32_t*)(a1 + 4) >> 13) & 1) == 1) {
		nox_draw_enableTextSmoothing_43F670(1);
	}
	if ((*(uint32_t*)(a1 + 4) >> 3) & 1) {
		if (*(uint8_t*)a2 & 2) {
			v25 = *(wchar2_t**)(a2 + 36);
		}
	} else {
		v30 = *(uint32_t*)(a2 + 44);
	}
	if (*(uint16_t*)(a2 + 72)) {
		nox_xxx_drawGetStringSize_43F840(*(uint32_t*)(a2 + 200), (unsigned short*)(a2 + 72), &v22, 0, 0);
		nox_xxx_drawSetTextColor_434390(*(uint32_t*)(a2 + 68));
		nox_xxx_drawStringWrap_43FAF0(*(uint32_t*)(a2 + 200), (uint16_t*)(a2 + 72), v4 + 2, v7, v21, 0);
		v4 += v22 + 6;
		v21 += -6 - v22;
	}
	v8 = v23;
	v9 = v23->field_1042;
	if (v9 > 0 && v21 > v9) {
		v21 = v9;
		v4 = xLeft + *(uint32_t*)(a1 + 8) - v9;
	}
	if (v30 != 0x80000000) {
		nox_client_drawSetColor_434460(v30);
		nox_client_drawRectFilledOpaque_49CE30(v4 + 1, yTop + 1, v21 - 2, *(uint32_t*)(a1 + 12) - 2);
		v8 = v23;
	}
	if (v25 != (wchar2_t*)0x80000000) {
		nox_client_drawSetColor_434460((int)v25);
		nox_client_drawBorderLines_49CC70(v4, yTop, v21, *(uint32_t*)(a1 + 12));
		v8 = v23;
	}
	if (*(uint32_t*)(a2 + 68) != 0x80000000) {
		if (v8->password) {
			v10 = nox_wcslen(v8->text);
			v11 = 0;
			if ((int)v10 > 0) {
				memset32(v31, 2752554, v10 >> 1);
				v12 = &v31[2 * (v10 >> 1)];
				for (i = v10 & 1; i; --i) {
					*v12 = 42;
					++v12;
				}
				v2 = a1;
				v11 = v10;
			}
			v31[v11] = 0;
		} else {
			nox_wcscpy((wchar2_t*)v31, v8->text);
		}
		nox_xxx_drawGetStringSize_43F840(*(uint32_t*)(a2 + 200), (unsigned short*)v31, &v22, 0, 0);
		v19 = *(uint32_t*)(a2 + 200);
		v25 = v23->ime_text;
		nox_xxx_drawGetStringSize_43F840(v19, v23->ime_text, &v24, 0, 0);
		if (((*(uint32_t*)(v2 + 4) >> 14) & 1) == 1 && v24 + v22 > 0 && v21 >= 10 && v24 + v22 + 10 > v21) {
			do {
				v20 = *(uint32_t*)(a2 + 200);
				++v26;
				nox_xxx_drawGetStringSize_43F840(v20, (unsigned short*)v26, &v22, 0, 0);
			} while (v24 + v22 + 10 > v21);
		}
		v14 = (uint32_t*)v23->field_1048;
		if (v14) {
			nox_window_setPos_46A9B0(v14, v4 + v22, v29 + v7);
		}
		nox_xxx_drawSetTextColor_434390(*(uint32_t*)(a2 + 68));
		nox_xxx_drawStringWrap_43FAF0(*(uint32_t*)(a2 + 200), v26, v4 + 5, v7, 0, 0);
		v15 = nox_color_rgb_4344A0(192, 0, 192);
		nox_xxx_drawSetTextColor_434390(v15);
		nox_xxx_drawStringWrap_43FAF0(*(uint32_t*)(a2 + 200), v25, v4 + v22 + 5, v7, 0, 0);
		v16 = v4 + v22 + v24 + 5;
		if (v2 == nox_xxx_wndGetFocus_46B4F0()) {
			v17 = ((*getMemU8Ptr(0x5D4594, 1193344))++ & 8) == 0;
			if (!v17) {
				nox_client_drawSetColor_434460(*(uint32_t*)(a2 + 68));
				nox_client_drawRectFilledOpaque_49CE30(v16, v7, 2, v29);
			}
		}
	}
	nox_draw_enableTextSmoothing_43F670(0);
	return 1;
}
// 488160: using guessed type wchar2_t var_200[256];

//----- (00488500) --------------------------------------------------------
nox_window* nox_gui_newEntryField_488500(nox_window* a1p, int a2, int a3, int a4, int a5, int a6, int a7, nox_entryField_data* a8) {
	int a1 = a1p;
	uint32_t* v8;     // esi
	bool v9;          // cc
	nox_entryField_data* v10; // ebx
	uint32_t* result; // eax
	uint32_t* v12;    // eax
	int v13;          // eax
	char v14[56];     // [esp+14h] [ebp-184h]
	char v15[332];    // [esp+4Ch] [ebp-14Ch]

	if (*(uint8_t*)(a7 + 8) & 0x80) {
		v8 = nox_window_new(a1, a2, a3, a4, a5, a6, nox_xxx_wndEditProcPre_488710);
		nox_xxx_wndEdit_488830((int)v8);
		if (!v8) {
			return v8;
		}
		if (!*(uint32_t*)(a7 + 16)) {
			*(uint32_t*)(a7 + 16) = v8;
		}
		nox_gui_windowCopyDrawData_46AF80((int)v8, (void*)a7);
		memset(a8->text, 0, 0x100u);
		memset(a8->ime_text, 0, 0x100u);
		a8->text_len = nox_wcslen(a8->text);
		v9 = a8->max_len < 256;
		a8->ime_len = 0;
		a8->field_1044 = 0;
		if (!v9) {
			a8->max_len = 256;
		}
		v10 = (nox_entryField_data*)calloc(1, sizeof(nox_entryField_data));
		memcpy(v10, a8, sizeof(nox_entryField_data));
		v8[8] = v10;
		if (nox_strman_get_lang_code() != 8 && nox_strman_get_lang_code() != 6) {
			result = v8;
			v10->field_1048 = 0;
			return result;
		}
		memset(v15, 0, sizeof(v15));
		*(uint32_t*)&v15[24] = 0;
		*(uint32_t*)&v15[28] = *(uint32_t*)(a7 + 68);
		*(uint32_t*)&v15[36] = 0x80000000;
		*(uint32_t*)&v15[52] = 0x80000000;
		*(uint32_t*)&v15[68] = *(uint32_t*)&v15[28];
		memset(v14, 0, sizeof(v14));
		*(uint32_t*)&v14[8] = 1;
		*(uint32_t*)&v14[12] = 1;
		*(uint32_t*)&v15[48] = 0;
		*(uint16_t*)&v14[2] = 0x0a;
		*(uint16_t*)&v14[0] = 0x80;
		*(uint32_t*)&v14[4] = 0;
		*(uint32_t*)&v14[16] = 0;
		*(uint16_t*)&v15[72] = 0;
		*(uint32_t*)&v15[8] = 288;
		v12 = nox_gui_newScrollListBox_4A4310(0, 17584, 0, a6, 110, 119, (int)v15, (short*)v14);
		v10->field_1048 = (nox_window*)v12;
		if (v12) {
			nox_xxx_wndClearFlag_46AD80((int)v12, 128);
			nox_xxx_wndListboxInit_4A3C00((int)v10->field_1048, (int)v10->field_1048->widget_data);
			v13 = nox_color_rgb_4344A0(0, 0, 0);
			nox_xxx_wndSetRectColor2MB_46AFE0(v10->field_1048, v13);
			return v8;
		}
	}
	return 0;
}

//----- (00488710) --------------------------------------------------------
int nox_xxx_wndEditProcPre_488710(int a1, unsigned int a2, wchar2_t* a3, int a4) {
	nox_entryField_data* v3; // esi
	int v4; // eax
	int v6; // eax
	int v7; // eax

	v3 = *(uint32_t*)(a1 + 32);
	if (a2 > 0x401D) {
		if (a2 == 16414) {
			nox_wcsncpy(v3->text, a3, 0xFFu);
			v3->text[255] = 0;
			v3->text_len = nox_wcslen(v3->text);
			v3->ime_text[0] = 0;
			v3->ime_len = 0;
		}
		return 0;
	}
	if (a2 == 16413) {
		return *(uint32_t*)(a1 + 32);
	}
	if (a2 == 2) {
		nox_xxx_windowDestroyMB_46C4E0(v3->field_1048);
		free(*(void**)(a1 + 32));
		return 0;
	}
	if (a2 != 23) {
		return 0;
	}
	if (a3) {
		dword_5d4594_1193352 = a1;
		nox_input_enableTextEdit_5700CA();
		v6 = *(uint32_t*)(a1 + 36);
		LOBYTE(v6) = v6 | 6;
		*(uint32_t*)(a1 + 36) = v6;
	} else {
		nox_input_disableTextEdit_5700F6();
		dword_5d4594_1193352 = 0;
		v4 = *(uint32_t*)(a1 + 36);
		LOBYTE(v4) = v4 & 0xF9;
		*(uint32_t*)(a1 + 36) = v4;
		nox_window_set_hidden(v3->field_1048, 1);
		v3->ime_text[0] = 0;
		v3->ime_len = 0;
	}
	v7 = nox_xxx_wndGetID_46B0A0((int*)a1);
	nox_window_call_field_94(*(uint32_t*)(a1 + 52), 16387, (int)a3, v7);
	return 1;
}

//----- (00488870) --------------------------------------------------------
int nox_xxx_wndEditDrawWithImage_488870(int a1, int a2) {
	int v2;         // edi
	int v3;         // ebp
	int v4;         // ecx
	int v5;         // kr04_4
	int v6;         // ebx
	int v7;         // eax
	size_t v8;      // edx
	size_t v9;      // eax
	short* v10;     // edi
	int i;          // ecx
	int v12;        // eax
	bool v13;       // zf
	int v15;        // [esp-14h] [ebp-244h]
	int xLeft;      // [esp+10h] [ebp-220h]
	int v17;        // [esp+14h] [ebp-21Ch]
	short* v18;     // [esp+18h] [ebp-218h]
	int v19;        // [esp+1Ch] [ebp-214h]
	wchar2_t* v20;   // [esp+20h] [ebp-210h]
	int v21;        // [esp+24h] [ebp-20Ch]
	nox_entryField_data* v22; // [esp+28h] [ebp-208h]
	int v23;        // [esp+2Ch] [ebp-204h]
	short v24[256]; // [esp+30h] [ebp-200h]

	v2 = a1;
	v20 = *(wchar2_t**)(a2 + 24);
	v22 = *(nox_entryField_data**)(a1 + 32);
	v22->field_1044 = 0;
	v18 = v24;
	nox_client_wndGetPosition_46AA60((uint32_t*)a1, &xLeft, &v21);
	v3 = *(uint32_t*)(a1 + 8);
	v4 = nox_xxx_guiFontHeightMB_43F320(*(uint32_t*)(a2 + 200));
	v5 = *(uint32_t*)(a1 + 12);
	v23 = v4;
	v6 = v21 + v5 / 2 - v4 / 2;
	if (((*(uint32_t*)(a1 + 4) >> 13) & 1) == 1) {
		nox_draw_enableTextSmoothing_43F670(1);
	}
	if ((*(uint32_t*)(a1 + 4) >> 3) & 1) {
		v7 = (int)v20;
	} else {
		v7 = *(uint32_t*)(a2 + 48);
	}
	if (v7) {
		nox_client_drawImageAt_47D2C0(v7, xLeft, v21);
	}
	nox_xxx_drawSetTextColor_434390(*(uint32_t*)(a2 + 68));
	if (*(uint16_t*)(a2 + 72)) {
		nox_xxx_drawGetStringSize_43F840(*(uint32_t*)(a2 + 200), (unsigned short*)(a2 + 72), &v17, 0, 0);
		nox_xxx_drawStringWrap_43FAF0(*(uint32_t*)(a2 + 200), (uint16_t*)(a2 + 72), xLeft + 2, v6, v3, 0);
		v3 += -6 - v17;
		xLeft += v17 + 6;
	}
	if (*(uint32_t*)(a2 + 68) != 0x80000000) {
		if (v22->password) {
			v8 = nox_wcslen(v22->text);
			v9 = 0;
			if ((int)v8 > 0) {
				memset32(v24, 2752554, v8 >> 1);
				v10 = &v24[2 * (v8 >> 1)];
				for (i = v8 & 1; i; --i) {
					*v10 = 42;
					++v10;
				}
				v2 = a1;
				v9 = v8;
			}
			v24[v9] = 0;
		} else {
			nox_wcscpy((wchar2_t*)v24, v22->text);
		}
		nox_xxx_drawGetStringSize_43F840(*(uint32_t*)(a2 + 200), (unsigned short*)v24, &v17, 0, 0);
		v20 = v22->ime_text;
		nox_xxx_drawGetStringSize_43F840(*(uint32_t*)(a2 + 200), v22->ime_text, &v19, 0, 0);
		if (((*(uint32_t*)(v2 + 4) >> 14) & 1) == 1 && v17 + v19 > 0 && v17 + v19 + 10 > v3) {
			do {
				v15 = *(uint32_t*)(a2 + 200);
				++v18;
				nox_xxx_drawGetStringSize_43F840(v15, (unsigned short*)v18, &v17, 0, 0);
			} while (v19 + v17 + 10 > v3);
		}
		nox_xxx_drawSetTextColor_434390(*(uint32_t*)(a2 + 68));
		nox_xxx_drawStringWrap_43FAF0(*(uint32_t*)(a2 + 200), v18, xLeft + 5, v6, v3, 0);
		v12 = nox_color_rgb_4344A0(192, 0, 192);
		nox_xxx_drawSetTextColor_434390(v12);
		nox_xxx_drawStringWrap_43FAF0(*(uint32_t*)(a2 + 200), v20, v17 + xLeft + 5, v6, v3, 0);
		xLeft += v17 + v19 + 5;
		if (v2 == nox_xxx_wndGetFocus_46B4F0()) {
			v13 = ((*getMemU8Ptr(0x5D4594, 1193344))++ & 8) == 0;
			if (!v13) {
				nox_client_drawSetColor_434460(*(uint32_t*)(a2 + 68));
				nox_client_drawRectFilledOpaque_49CE30(xLeft, v6, 2, v23);
			}
		}
	}
	nox_draw_enableTextSmoothing_43F670(0);
	return 1;
}
// 488870: using guessed type wchar2_t var_200[256];

//----- (00488BD0) --------------------------------------------------------
void nox_xxx_onChar_488BD0(unsigned short a1) {
	nox_entryField_data* v2; // esi
	int v3; // eax

	if (dword_5d4594_1193348) {
		if (dword_5d4594_1193352) {
			v2 = *(uint32_t*)(dword_5d4594_1193352 + 32);
			if (nox_strman_get_lang_code() == 6 || nox_strman_get_lang_code() == 8) {
				if (!v2->field_1036) {
					if (!v2->field_1032) {
						if (!v2->field_1028) {
							v2->field_1044 = 1;
							switch (a1) {
							case 7u:
							case 8u:
							case 9u:
							case 0xBu:
							case 0xCu:
								break;
							case 0xAu:
							case 0xDu:
								v2->field_1044 = 0;
								break;
							default:
								v3 = v2->text_len;
								if ((unsigned short)v3 < v2->max_len - 1) {
									v2->text[v3] = a1;
									v2->text[(unsigned short)++v2->text_len] = 0;
								}
								wchar2_t* v4 = nox_input_getStringBuffer_57011C();
								nox_wcscpy(v2->ime_text, (const wchar2_t*)v4);
								nox_input_freeStringBuffer_57011C(v4);
								v2->ime_len = nox_wcslen(v2->ime_text);
								// nox_xxx_string_570392(*(uint32_t***)&dword_5d4594_1193348);
								nox_window_set_hidden(v2->field_1048, 1);
								break;
							}
						}
					}
				}
			}
		}
	}
}

//----- (00489870) --------------------------------------------------------
int sub_489870() {
	int v0;            // eax
	unsigned char* v1; // esi
	uint32_t* v2;      // eax
	const wchar2_t* v3; // eax
	unsigned int v4;   // eax
	int v5;            // edx
	char v6;           // cl
	int v7;            // eax

	v0 = 0;
	v1 = getMemAt(0x5D4594, 1193388 + 44 * v0);
	if (*getMemU32Ptr(0x5D4594, 1193372 + 4 * v0) == 2) {
		*(uint32_t*)v1 =
			(nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10028)->draw_data.field_0 >> 2) & 1;
		v2 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10031);
		v3 = (const wchar2_t*)nox_window_call_field_94((int)v2, 16413, 0, 0);
		*((uint32_t*)v1 + 4) = nox_wcstol(v3, 0, 10);
		*((uint32_t*)v1 + 1) =
			(nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10029)->draw_data.field_0 >> 2) & 1;
		v4 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10030)->draw_data.field_0;
		*((uint32_t*)v1 + 3) = 0;
		*((uint32_t*)v1 + 2) = (v4 >> 2) & 1;
		if (nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10015)->draw_data.field_0 & 4) {
			v5 = *((uint32_t*)v1 + 3);
			LOBYTE(v5) = v5 | 0x80;
			*((uint32_t*)v1 + 3) = v5;
			v6 = *((uint8_t*)(&nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10016)
								   ->draw_data.field_0));
			v7 = *((uint32_t*)v1 + 3);
			if (v6 & 4) {
				LOBYTE(v7) = v7 | 1;
			} else {
				LOBYTE(v7) = v7 | 2;
			}
			*((uint32_t*)v1 + 3) = v7;
		}
		*((uint32_t*)v1 + 5) =
			(nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10014)->draw_data.field_0 >> 2) & 1;
		*((uint32_t*)v1 + 10) =
			(nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10018)->draw_data.field_0 >> 2) & 1;
	}
	return nox_window_set_hidden(*(int*)&dword_5d4594_1193380, 1);
}

//----- (004899C0) --------------------------------------------------------
int nox_xxx_checkSomeFlagsOnJoin_4899C0(nox_gui_server_ent_t* srv) {
	int a1 = srv;
	int v1;            // eax
	int v2;            // edx
	int v3;            // eax
	unsigned char* v4; // ebp
	int v5;            // eax
	int v6;            // ebx
	unsigned int v7;   // eax
	char v9;           // al
	unsigned char v10; // cl
	unsigned char v11; // cl
	char v12;          // al
	int v13[15];       // [esp+Ch] [ebp-3Ch]
	unsigned char v14; // [esp+4Ch] [ebp+4h]
	unsigned char v15; // [esp+4Ch] [ebp+4h]

	v1 = 0;
	v2 = 11 * v1;
	v3 = *getMemU32Ptr(0x5D4594, 1193372 + 4 * v1);
	v4 = getMemAt(0x5D4594, 1193388 + 4 * v2);
	if (!v3) {
		return 1;
	}
	v5 = v3 - 1;
	if (v5) {
		if (v5 == 1) {
			v6 = a1;
			if (*(uint32_t*)v4) {
				v7 = *(uint32_t*)(a1 + 96);
				if (v7 > *((uint32_t*)v4 + 4) && v7 != 9999) {
					return 0;
				}
			}
			if (*((uint32_t*)v4 + 1) && *(uint8_t*)(a1 + 100) & 0x10) {
				return 0;
			}
			if (*((uint32_t*)v4 + 2) && *(uint8_t*)(a1 + 100) & 0x20) {
				return 0;
			}
			v9 = *(uint8_t*)(a1 + 102);
			if (v9 < 0 && *((uint32_t*)v4 + 3) > (v9 & 0x7F)) {
				return 0;
			}
			if (*((uint32_t*)v4 + 5)) {
				strcpy((char*)v13, (const char*)(a1 + 111));
				sub_57A1E0(v13, 0, 0, 5, *(uint16_t*)(a1 + 163));
				v10 = 0;
				v14 = 0;
				while (v13[v14 + 6] == *(uint32_t*)(4 * v14 + v6 + 135)) {
					v14 = ++v10;
					if (v10 >= 5u) {
						v11 = 0;
						v15 = 0;
						while (*((uint8_t*)&v13[11] + v15) == *(uint8_t*)(v15 + v6 + 155)) {
							v15 = ++v11;
							if (v11 >= 4u) {
								if (v13[12] == *(uint32_t*)(v6 + 159)) {
									goto LABEL_26;
								}
								return 0;
							}
						}
						return 0;
					}
				}
				return 0;
			}
		LABEL_26:
			if (*((uint32_t*)v4 + 10) && *(uint32_t*)(v6 + 48) != NOX_CLIENT_VERS_CODE) {
				return 0;
			}
		}
		return 1;
	}
	v12 = *(uint8_t*)(a1 + 100);
	if (v12 & 0x10) {
		return 0;
	}
	if (v12 & 0x20) {
		return 0;
	}
	return *(uint32_t*)(a1 + 48) == NOX_CLIENT_VERS_CODE;
}

//----- (00489B80) --------------------------------------------------------
uint32_t* sub_489B80(int a1) {
	uint32_t* result;  // eax
	int v2;            // ebx
	unsigned char* v3; // edi
	uint32_t* v4;      // eax
	uint32_t* v5;      // eax
	uint32_t* v6;      // eax
	uint32_t* v7;      // eax
	uint32_t* v8;      // eax
	uint32_t* v9;      // eax
	uint32_t* v10;     // esi
	int v11;           // ebx
	int v12;           // ebx
	wchar2_t v13[16];   // [esp+0h] [ebp-20h]

	result = nox_new_window_from_file("filter.wnd", nox_xxx_windowMplayFilterProc_489E70);
	dword_5d4594_1193380 = result;
	if (result) {
		dword_5d4594_1193384 = nox_xxx_wndGetChildByID_46B0C0(result, 10012);
		v2 = 0;
		v3 = getMemAt(0x5D4594, 1193388 + 44 * v2);
		sub_46B120(*(uint32_t**)&dword_5d4594_1193380, a1);
		sub_46B120(*(uint32_t**)&dword_5d4594_1193384, *(int*)&dword_5d4594_1193380);
		nox_xxx_wndSetProc_46B2C0(*(int*)&dword_5d4594_1193384, nox_xxx_windowMplayFilterProc_489E70);
		if (*(uint32_t*)v3) {
			v4 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10028);
			v4[9] |= 4u;
		}
		nox_swprintf(v13, L"%d", *((uint32_t*)v3 + 4));
		v5 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10031);
		nox_window_call_field_94((int)v5, 16414, (int)v13, -1);
		if (*((uint32_t*)v3 + 1)) {
			v6 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10029);
			v6[9] |= 4u;
		}
		if (*((uint32_t*)v3 + 2)) {
			v7 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10030);
			v7[9] |= 4u;
		}
		if (*((uint32_t*)v3 + 3)) {
			v8 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10015);
			v8[9] |= 4u;
		}
		if (v3[12] & 2) {
			v9 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10017);
		} else {
			v9 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10016);
		}
		v10 = v9;
		v9[9] |= 4u;
		if (*((uint32_t*)v3 + 5)) {
			v10 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10014);
			v10[9] |= 4u;
		}
		if (*((uint32_t*)v3 + 10)) {
			v10 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10018);
			v10[9] |= 4u;
		}
		v11 = *getMemU32Ptr(0x5D4594, 1193372 + 4 * v2);
		if (v11) {
			v12 = v11 - 1;
			if (v12) {
				if (v12 == 1) {
					v10 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10026);
					sub_489DC0();
				}
			} else {
				v10 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10025);
				nox_window_set_hidden(*(int*)&dword_5d4594_1193384, 1);
			}
		} else {
			v10 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10024);
			nox_window_set_hidden(*(int*)&dword_5d4594_1193384, 1);
		}
		v10[9] |= 4u;
		result = *(uint32_t**)&dword_5d4594_1193380;
	}
	return result;
}

//----- (00489E70) --------------------------------------------------------
int nox_xxx_windowMplayFilterProc_489E70(int a1, int a2, int* a3, int a4) {
	int v3;       // ebx
	int v4;       // esi
	int result;   // eax
	uint32_t* v6; // eax
	int v7;       // [esp-Ch] [ebp-10h]
	int v8;       // [esp-Ch] [ebp-10h]

	v3 = 0;
	if (a2 == 23) {
		return 1;
	}
	if (a2 != 16391) {
		return 0;
	}
	v4 = nox_xxx_wndGetID_46B0A0(a3);
	nox_xxx_clientPlaySoundSpecial_452D80(766, 100);
	switch (v4) {
	case 10015:
		sub_46AD20(*(uint32_t**)&dword_5d4594_1193380, 10016, 10017, ((unsigned int)~a3[9] >> 2) & 1);
		return 0;
	case 10024:
		v7 = dword_5d4594_1193384;
		*getMemU32Ptr(0x5D4594, 1193372 + 4 * v3) = 0;
		nox_window_set_hidden(v7, 1);
		result = 0;
		break;
	case 10025:
		v8 = dword_5d4594_1193384;
		*getMemU32Ptr(0x5D4594, 1193372 + 4 * v3) = 1;
		nox_window_set_hidden(v8, 1);
		result = 0;
		break;
	case 10026:
		*getMemU32Ptr(0x5D4594, 1193372 + 4 * v3) = 2;
		sub_489DC0();
		result = 0;
		break;
	case 10028:
		v6 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1193380, 10031);
		nox_xxx_wnd_46ABB0((int)v6, ((unsigned int)~a3[9] >> 2) & 1);
		result = 0;
		break;
	default:
		return 0;
	}
	return result;
}

//----- (00489FB0) --------------------------------------------------------
int sub_489FB0() {
	int result; // eax

	result = dword_5d4594_1193380;
	if (dword_5d4594_1193380) {
		sub_489870();
		nox_xxx_wndClearCaptureMain_46ADE0(*(int*)&dword_5d4594_1193380);
		result = nox_xxx_windowDestroyMB_46C4E0(*(uint32_t**)&dword_5d4594_1193380);
		dword_5d4594_1193380 = 0;
	}
	return result;
}

