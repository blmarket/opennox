#include <math.h>
#include <sys/stat.h>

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
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__draw__animdraw.h"
#include "client__drawable__drawable.h"
#include "client__video__draw_common.h"
#include "common__system__team.h"

#include "client__gui__guicon.h"
#include "client__gui__guiquit.h"
#include "client__gui__window.h"
#include "client__shell__mainmenu.h"
#include "client__shell__noxworld.h"
#include "client__shell__optsback.h"
#include "client__shell__selchar.h"
#include "client__shell__selclass.h"
#include "client__shell__selcolor.h"

#include "client__draw__drawrays.h"
#include "client__draw__fx.h"
#include "client__draw__lvupdraw.h"

#include "common/fs/nox_fs.h"
#include "common__binfile.h"
#include "common__crypt.h"
#include "input.h"
#include "input_common.h"
#include "operators.h"

extern uint32_t dword_8531A0_2572;
extern uint32_t dword_5d4594_1307792;
extern uint32_t dword_5d4594_1313788;
extern uint32_t dword_5d4594_1308136;
extern uint32_t nox_xxx_normalWndBits_587000_172880;
extern uint32_t dword_5d4594_1308104;
extern uint32_t dword_5d4594_1313532;
extern uint32_t dword_5d4594_1313564;
extern uint32_t dword_5d4594_1308096;
extern uint32_t dword_5d4594_1307724;
extern uint32_t dword_5d4594_1308112;
extern uint32_t nox_server_sendMotd_108752;
extern uint32_t dword_5d4594_1308148;
extern uint32_t dword_587000_171388;
extern uint32_t dword_5d4594_1308140;
extern uint32_t dword_5d4594_1308144;
extern uint32_t dword_5d4594_1308152;
extern uint32_t dword_5d4594_1313536;
extern uint32_t dword_5d4594_1308116;
extern uint32_t dword_5d4594_1313740;
extern uint32_t dword_5d4594_1308100;
extern uint32_t dword_5d4594_1308132;
extern uint32_t dword_5d4594_1308108;
extern uint32_t dword_5d4594_1308120;
extern uint32_t dword_5d4594_1308128;
extern uint32_t dword_5d4594_1308124;
extern uint32_t dword_5d4594_1309736;
extern uint32_t dword_5d4594_1309756;
extern uint32_t dword_5d4594_1309832;
extern uint32_t dword_5d4594_1313540;
extern uint32_t dword_5d4594_1309824;
extern uint32_t dword_5d4594_1307720;
extern uint32_t dword_5d4594_1307736;
extern uint32_t nox_server_connectionType_3596;
extern void* dword_587000_122852;
extern uint32_t dword_5d4594_1309828;
extern uint32_t dword_5d4594_1309836;
extern uint32_t dword_5d4594_1309728;
extern uint32_t dword_5d4594_1309732;
extern uint64_t qword_581450_9552;
extern void* dword_587000_93164;
extern uint32_t dword_5d4594_1307716;
extern void* dword_587000_127004;
extern uint32_t dword_5d4594_1308088;
extern uint32_t dword_5d4594_1309748;
extern uint32_t dword_5d4594_1309720;
extern uint32_t dword_5d4594_1308084;
extern uint32_t dword_5d4594_1309812;
extern uint32_t dword_5d4594_1309820;
extern uint32_t dword_5d4594_2650652;
extern uint32_t dword_5d4594_1307784;
extern int nox_win_width;
extern int nox_win_height;

extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_blue_2650684;
extern uint32_t nox_color_violet_2598268;
extern uint32_t nox_color_black_2650656;

nox_gui_animation* nox_wnd_xxx_1307732 = 0;
nox_gui_animation* nox_wnd_xxx_1308092 = 0;
nox_gui_animation* nox_wnd_xxx_1309740 = 0;

void* dword_5d4594_1308156 = 0;
void* dword_5d4594_1308160 = 0;
void* dword_5d4594_1308164 = 0;
void nox_video_setMenuOptions(nox_window* root);

// Batch 311 functions (sub_4A2560..nox_xxx_wndListboxDrawWithImage_4A3FC0) ported to globals311.go.

//----- (004ACE00) --------------------------------------------------------
int nox_xxx_cliLoadTeamBase_4ACE00(int a1) {
	int v1;       // eax
	int v2;       // esi
	int result;   // eax
	int i;        // edi
	int v5;       // eax
	int v6;       // [esp+Ch] [ebp-10Ch]
	int v7;       // [esp+10h] [ebp-108h]
	int v8;       // [esp+14h] [ebp-104h]
	char v9[256]; // [esp+18h] [ebp-100h]

	nox_xxx_fileReadWrite_426AC0_file3_fread(&v8, 2u);
	v6 = 2;
	v1 = nox_xxx_spriteLoadFromMap_4AC020(a1, v8, &v6);
	v2 = v1;
	if (v1) {
		*(uint32_t*)(v1 + 288) = 0;
		nox_xxx_spriteSetActiveMB_45A990_drawable(v1);
		for (i = 0; i < 16; i += 4) {
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v7, 1u);
			++v6;
			nox_xxx_fileReadWrite_426AC0_file3_fread(v9, (unsigned char)v7);
			v6 += (unsigned char)v7;
			v9[(unsigned char)v7] = 0;
			v5 = nox_xxx_modifGetIdByName_413290(v9);
			*(uint32_t*)(i + v2 + 432) = nox_xxx_modifGetDescById_413330(v5);
			*(uint16_t*)(v2 + 448) = -1;
			*(uint16_t*)(v2 + 450) = -1;
		}
		result = v6;
	} else {
		nox_xxx_spriteLoadError_4356E0();
		result = 0;
	}
	return result;
}
// 4ACE00: using guessed type char var_100[256];

//----- (004ACEF0) --------------------------------------------------------
int sub_4ACEF0(int a1) {
	int v1;      // eax
	int v2;      // edi
	int result;  // eax
	uint8_t* v4; // esi
	int v5;      // [esp+Ch] [ebp-10h]
	int v6;      // [esp+10h] [ebp-Ch]
	int v7;      // [esp+14h] [ebp-8h]
	uint8_t* v8; // [esp+18h] [ebp-4h]

	nox_xxx_fileReadWrite_426AC0_file3_fread(&v7, 2u);
	v5 = 2;
	v1 = nox_xxx_spriteLoadFromMap_4AC020(a1, v7, &v5);
	v2 = v1;
	if (v1) {
		v4 = (uint8_t*)(v1 + 432);
		*(uint32_t*)(v1 + 288) = 0;
		nox_xxx_spriteSetActiveMB_45A990_drawable(v1);
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v6, 4u);
		*(float*)(v2 + 56) = (double)v6;
		v5 += 4;
		nox_xxx_fileReadWrite_426AC0_file3_fread(&v6, 4u);
		*(float*)(v2 + 60) = (double)v6;
		v5 += 4;
		nox_shape_box_calc((nox_shape*)(v2 + 44));
		v4[4] = 10;
		*v4 = 90;
		v4[1] = 90;
		v4[2] = 90;
		v4[3] = 10;
		v4[5] = 10;
		v8 = v4 + 5;
		if ((short)v7 >= 41) {
			nox_xxx_fileReadWrite_426AC0_file3_fread(v4, 1u);
			++v5;
			nox_xxx_fileReadWrite_426AC0_file3_fread(v4 + 1, 1u);
			++v5;
			nox_xxx_fileReadWrite_426AC0_file3_fread(v4 + 2, 1u);
			++v5;
			nox_xxx_fileReadWrite_426AC0_file3_fread(v4 + 3, 1u);
			++v5;
			nox_xxx_fileReadWrite_426AC0_file3_fread(v4 + 4, 1u);
			++v5;
			nox_xxx_fileReadWrite_426AC0_file3_fread(v8, 1u);
			++v5;
		}
		result = v5;
	} else {
		nox_xxx_spriteLoadError_4356E0();
		result = 0;
	}
	return result;
}

//----- (004AD040) --------------------------------------------------------
int sub_4AD040(int a1) {
	int v1;     // esi
	int result; // eax
	int v3;     // [esp+4h] [ebp-Ch]
	int v4;     // [esp+8h] [ebp-8h]
	int v5;     // [esp+Ch] [ebp-4h]

	nox_xxx_fileReadWrite_426AC0_file3_fread(&v4, 2u);
	v3 = 2;
	v1 = nox_xxx_spriteLoadFromMap_4AC020(a1, v4, &v3);
	if (v1) {
		if ((short)v4 >= 61) {
			LOBYTE(a1) = 0;
			nox_xxx_fileReadWrite_426AC0_file3_fread(&v5, 4u);
			v3 += 4;
			nox_xxx_fileReadWrite_426AC0_file3_fread(&a1, 1u);
			++v3;
			if ((uint8_t)a1 == 1) {
				sub_459DD0(v1, 1);
			}
		}
		*(uint32_t*)(v1 + 288) = 0;
		nox_xxx_spriteSetActiveMB_45A990_drawable(v1);
		result = v3;
	} else {
		nox_xxx_spriteLoadError_4356E0();
		result = 0;
	}
	return result;
}

//----- (004AD5D0) --------------------------------------------------------
int nox_xxx_windowServerOptionsGeneralProc_4AD5D0(int a1, int a2, int* a3, int a4) {
	uint32_t* v4;  // ebx
	int v5;        // eax
	int v6;        // esi
	int v7;        // eax
	int v8;        // eax
	int v9;        // esi
	uint32_t* v10; // eax
	int v12;       // esi
	uint32_t* v13; // esi

	if (a2 == 16391) {
		v12 = nox_xxx_wndGetID_46B0A0(a3);
		nox_xxx_clientPlaySoundSpecial_452D80(766, 100);
		switch (v12) {
		case 10301:
			if (nox_server_doPlayersAutoRespawn_40A5F0()) {
				nox_xxx_ruleSetNoRespawn_40A5E0(0);
			} else {
				nox_xxx_ruleSetNoRespawn_40A5E0(1);
			}
			return 0;
		case 10302:
			nox_server_sendMotd_108752 ^= 1u;
			return 0;
		case 10304:
			if (sub_4D0D70()) {
				sub_4D0D90(0);
			} else {
				sub_4D0D90(1);
			}
			return 0;
		case 10305:
			sub_409EF0(2);
			return 0;
		case 10306:
			sub_409EF0(0x2000);
			if (sub_409F40(0x2000)) {
				return 0;
			}
			sub_4D7EA0();
			return 0;
		case 10316:
			v13 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309812, 10317);
			nox_window_set_hidden((int)v13, 0);
			nox_xxx_wndShowModalMB_46A8C0((int)v13);
			nox_xxx_wndSetCaptureMain_46ADC0((int)v13);
			return 0;
		case 10319:
			sub_4BDFD0();
			return 0;
		default:
			return 0;
		}
	} else if (a2 == 16393) {
		nox_xxx_rateUpdate_40A6D0(4 - a4);
		return 0;
	} else if (a2 != 16400 || nox_xxx_wndGetID_46B0A0(a3) != 10317 ||
			   (v4 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309812, 10316),
				v5 = nox_window_call_field_94((int)a3, 16404, 0, 0), v6 = v5, v5 < 0) ||
			   v5 >= *(short*)(a3[8] + 44)) {
		return 0;
	} else {
		v7 = nox_window_call_field_94((int)a3, 16406, a4, 0);
		nox_window_call_field_94((int)v4, 16385, v7, -1);
		nox_server_connectionType_3596 = v6 + 1;
		v8 = sub_40A710(v6 + 1);
		nox_xxx_rateUpdate_40A6D0(v8);
		v9 = 4 - nox_xxx_rateGet_40A6C0();
		v10 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309812, 10312);
		nox_window_call_field_94((int)v10, 16394, v9, 0);
		nox_window_set_hidden((int)a3, 1);
		nox_xxx_wndClearCaptureMain_46ADE0((int)a3);
		return 0;
	}
}

//----- (004AD9B0) --------------------------------------------------------
void nox_common_writecfgfile(char* a1);
int sub_4AD9B0(int a1) {
	if (wndIsShown_nox_xxx_wndIsShown_46ACC0(*(int*)&dword_5d4594_1309820)) {
		return 0;
	}
	sub_413A00(0);
	sub_44D8F0();
	if (a1) {
		nox_window_set_hidden(*(int*)&dword_5d4594_1309820, 1);
		nox_window_set_hidden(*(int*)&dword_5d4594_1309824, 1);
	} else {
		nox_common_writecfgfile("nox.cfg");
		nox_window_set_hidden(*(int*)&dword_5d4594_1309820, 1);
		nox_window_set_hidden(*(int*)&dword_5d4594_1309824, 1);
		sub_445C40();
	}
	return 1;
}

//----- (004ADAD0) --------------------------------------------------------
int nox_game_initOptionsInGame_4ADAD0() {
	uint32_t* v1;     // esi
	char* v2;         // eax
	int v3;           // eax
	int v4;           // ecx
	unsigned int v5;  // ecx
	uint32_t* v6;     // esi
	char* v7;         // eax
	int v8;           // eax
	int v9;           // ecx
	unsigned int v10; // ecx
	uint32_t* v11;    // esi
	char* v12;        // eax
	int v13;          // eax
	int v14;          // ecx
	unsigned int v15; // ecx
	uint32_t* v16;    // eax
	uint32_t* v17;    // eax
	int i;            // esi
	uint32_t* v19;    // eax
	int v20;          // eax
	int* v21;         // esi
	uint32_t* v22;    // eax
	int v23;          // kr00_4
	uint32_t* v24;    // eax
	char* v25;        // [esp-Ch] [ebp-18h]
	char* v26;        // [esp-Ch] [ebp-18h]
	char* v27;        // [esp-Ch] [ebp-18h]
	char* v28;        // [esp-8h] [ebp-14h]
	char* v29;        // [esp-8h] [ebp-14h]
	char* v30;        // [esp-8h] [ebp-14h]
	int v31;          // [esp-8h] [ebp-14h]

	dword_5d4594_1309820 = nox_new_window_from_file("Options.wnd", nox_xxx_windowOptionsProc_4ADF30);
	if (!dword_5d4594_1309820) {
		return 0;
	}
	if (!nox_client_advVideoOpts_New_4CB590(dword_5d4594_1309820)) {
		return 0;
	}
	v1 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309820, 351);
	*(uint32_t*)(v1[100] + 8) = 24;
	*(uint32_t*)(v1[100] + 12) = 20;
	v28 = nox_xxx_gLoadImg_42F970("OptionsVolumeSliderLit");
	v25 = nox_xxx_gLoadImg_42F970("OptionsVolumeSliderLit");
	v2 = nox_xxx_gLoadImg_42F970("OptionsVolumeSlider");
	sub_4B5700((int)v1, 0, 0, (int)v2, (int)v25, (int)v28);
	nox_window_call_field_94((int)v1, 16395, 0, 0x4000);
	nox_window_call_field_94((int)v1, 16394, *(uint32_t*)((uint32_t)dword_587000_127004 + 4) >> 16, 0);
	dword_5d4594_1309828 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309820, 361);
	v3 = sub_453070();
	v4 = *(uint32_t*)(dword_5d4594_1309828 + 36);
	if (v3 == 1) {
		v5 = v4 | 4;
	} else {
		v5 = v4 & 0xFFFFFFFB;
	}
	*(uint32_t*)(dword_5d4594_1309828 + 36) = v5;
	v6 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309820, 352);
	*(uint32_t*)(v6[100] + 8) = 24;
	*(uint32_t*)(v6[100] + 12) = 20;
	v29 = nox_xxx_gLoadImg_42F970("OptionsVolumeSliderLit");
	v26 = nox_xxx_gLoadImg_42F970("OptionsVolumeSliderLit");
	v7 = nox_xxx_gLoadImg_42F970("OptionsVolumeSlider");
	sub_4B5700((int)v6, 0, 0, (int)v7, (int)v26, (int)v29);
	nox_window_call_field_94((int)v6, 16395, 0, 0x4000);
	nox_window_call_field_94((int)v6, 16394, *(uint32_t*)((uint32_t)dword_587000_122852 + 4) >> 16, 0);
	dword_5d4594_1309836 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309820, 362);
	v8 = sub_44D990();
	v9 = *(uint32_t*)(dword_5d4594_1309836 + 36);
	if (v8 == 1) {
		v10 = v9 | 4;
	} else {
		v10 = v9 & 0xFFFFFFFB;
	}
	*(uint32_t*)(dword_5d4594_1309836 + 36) = v10;
	v11 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309820, 353);
	*(uint32_t*)(v11[100] + 8) = 24;
	*(uint32_t*)(v11[100] + 12) = 20;
	v30 = nox_xxx_gLoadImg_42F970("OptionsVolumeSliderLit");
	v27 = nox_xxx_gLoadImg_42F970("OptionsVolumeSliderLit");
	v12 = nox_xxx_gLoadImg_42F970("OptionsVolumeSlider");
	sub_4B5700((int)v11, 0, 0, (int)v12, (int)v27, (int)v30);
	nox_window_call_field_94((int)v11, 16395, 0, 0x4000);
	nox_window_call_field_94((int)v11, 16394, *(uint32_t*)((uint32_t)dword_587000_93164 + 4) >> 16, 0);
	dword_5d4594_1309832 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309820, 363);
	v13 = sub_43DC30();
	v14 = *(uint32_t*)(dword_5d4594_1309832 + 36);
	if (v13 == 1) {
		v15 = v14 | 4;
	} else {
		v15 = v14 & 0xFFFFFFFB;
	}
	*(uint32_t*)(dword_5d4594_1309832 + 36) = v15;

	nox_video_setMenuOptions(dword_5d4594_1309820);
	if (nox_video_getFullScreen()) {
		v17 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309820, 333);
	} else {
		v17 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309820, 334);
	}
	nox_window_call_field_94((int)v17, 16392, 1, 0);
	for (i = 320; i <= 332; ++i) {
		v19 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309820, i);
		if (v19 && !(v19[9] & 4)) {
			nox_xxx_wndClearFlag_46AD80((int)v19, 8);
		}
	}
	dword_5d4594_1309824 = nox_window_new(0, 32, 0, 0, 1, 1, 0);
	v20 = *getMemU32Ptr(0x587000, 174072);
	if (*getMemIntPtr(0x587000, 174072) != -1) {
		v21 = getMemIntPtr(0x587000, 174080);
		do {
			v22 = nox_window_new(*(int*)&dword_5d4594_1309824, 0, v20, *(v21 - 1), *v21, v21[1], 0);
			nox_xxx_wndSetDrawFn_46B340((int)v22, sub_4ADEF0);
			v20 = v21[2];
			v21 += 4;
		} while (v20 != -1);
	}
	v23 = nox_win_width - *(uint32_t*)(dword_5d4594_1309820 + 8);
	nox_window_setPos_46A9B0(*(uint32_t**)&dword_5d4594_1309820, v23 / 2, 0);
	nox_window_setPos_46A9B0(*(uint32_t**)&dword_5d4594_1309824, v23 / 2, 0);
	v24 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1309820, 371);
	nox_window_set_hidden((int)v24, 0);
	nox_window_set_hidden(*(int*)&dword_5d4594_1309820, 1);
	nox_window_set_hidden(*(int*)&dword_5d4594_1309824, 1);
	return 1;
}

//----- (004ADF30) --------------------------------------------------------
int nox_xxx_windowOptionsProc_4ADF30(int a1, int a2, int* a3, int a4) {
	int result = 0;                       // eax
	int v5;                               // edi
	int v6;                               // esi
	void (*v7)(uint32_t, int, int, int);  // eax
	void (*v8)(uint32_t, int, int, int);  // eax
	void (*v9)(uint32_t, int, int, int);  // eax
	void* v10;                            // ecx
	void (*v11)(void*, int, int, int);    // eax
	void (*v12)(uint32_t, int, int, int); // eax
	int v13;                              // ecx
	void (*v14)(int, int, int, int);      // eax
	int v15;                              // eax
	void (*v16)(uint32_t, int, int, int); // eax
	void (*v17)(uint32_t, int, int, int); // eax

	switch (a2) {
	case 16389:
		nox_xxx_clientPlaySoundSpecial_452D80(920, 100);
		return 1;
	case 16391:
		switch (nox_xxx_wndGetID_46B0A0(a3)) {
		case 311:
			nox_draw_setCutSize_476700(65, 0);
			break;
		case 312:
			nox_draw_setCutSize_476700(75, 0);
			break;
		case 313:
			nox_draw_setCutSize_476700(85, 0);
			break;
		case 314:
			nox_draw_setCutSize_476700(100, 0);
			break;
		case 341:
			sub_4AD9B0(0);
			sub_445C40();
			sub_4C4260();
			break;
		case 361:
			if (sub_453070() == 1) {
				sub_453050();
			} else {
				nox_xxx____setargv_9_453060();
			}
			break;
		case 362:
			if (sub_44D990() == 1) {
				sub_44D960();
			} else {
				sub_44D970();
			}
			break;
		case 363:
			if (sub_43DC30() == 1) {
				sub_43DC00();
			} else {
				sub_43DC10();
				sub_486320(*(uint32_t**)&dword_587000_93164, *(uint32_t*)((uint32_t)dword_587000_93164 + 4) >> 16);
			}
			break;
		case 371:
			sub_4AD9B0(0);
			break;
		default:
			break;
		}
		nox_xxx_clientPlaySoundSpecial_452D80(921, 100);
		return 1;
	case 16393:
		v5 = nox_xxx_wndGetID_46B0A0(a3);
		v6 = nox_client_getWin1064916_46C720();
		switch (v5) {
		case 351:
			sub_486320(*(uint32_t**)&dword_587000_127004, a4);
			if (v6 && *(int**)(v6 + 396) == a3) {
				return 0;
			}
			if (a4) {
				if (sub_453070()) {
					nox_xxx_clientPlaySoundSpecial_452D80(768, 100);
					return 0;
				}
				v13 = dword_5d4594_1309828;
				v14 = *(void (**)(int, int, int, int))(dword_5d4594_1309828 + 372);
				if (!v14) {
					nox_xxx_clientPlaySoundSpecial_452D80(768, 100);
					return 0;
				}
				v14(v13, 21, 28, 2);
				nox_xxx_clientPlaySoundSpecial_452D80(768, 100);
				return 0;
			}
			if (sub_453070() != 1) {
				return 0;
			}
			v12 = *(void (**)(uint32_t, int, int, int))(dword_5d4594_1309828 + 372);
			if (!v12) {
				return 0;
			}
			v12(dword_5d4594_1309828, 21, 28, 2);
			result = 0;
			break;
		case 352:
			sub_486320(*(uint32_t**)&dword_587000_122852, a4);
			if (a4) {
				if (sub_44D990()) {
					sub_4AA650();
					return 0;
				}
				v10 = *(void**)&dword_5d4594_1309836;
				v11 = *(void (**)(void*, int, int, int))(dword_5d4594_1309836 + 372);
				if (!v11) {
					sub_4AA650();
					return 0;
				}
				v11(v10, 21, 28, 2);
				sub_4AA650();
				return 0;
			}
			if (sub_44D990() != 1) {
				return 0;
			}
			v9 = *(void (**)(uint32_t, int, int, int))(dword_5d4594_1309836 + 372);
			if (!v9) {
				return 0;
			}
			v9(dword_5d4594_1309836, 21, 28, 2);
			return 0;
		case 353:
			sub_486320(*(uint32_t**)&dword_587000_93164, a4);
			if (a4) {
				if (sub_43DC30()) {
					return 0;
				}
				v8 = *(void (**)(uint32_t, int, int, int))(dword_5d4594_1309832 + 372);
				if (!v8) {
					return 0;
				}
				v8(dword_5d4594_1309832, 21, 28, 2);
				result = 0;
			} else {
				if (sub_43DC30() != 1) {
					return 0;
				}
				v7 = *(void (**)(uint32_t, int, int, int))(dword_5d4594_1309832 + 372);
				if (!v7) {
					return 0;
				}
				v7(dword_5d4594_1309832, 21, 28, 2);
				result = 0;
			}
			break;
		case 316: // gamma slider
			nox_video_setGammaSlider(a4);
			break;
		case 318: // input sensitivity slider
			nox_input_setSensitivity(powf(10.0, a4 / 50.0f - 1.0));
			break;
		default:
			return 0;
		}
		break;
	case 16396:
		v15 = nox_xxx_wndGetID_46B0A0(a3) - 351;
		if (v15) {
			if (v15 != 1) {
				return 0;
			}
			sub_486320(*(uint32_t**)&dword_587000_122852, a4);
			if (a4) {
				if (!sub_44D990()) {
					v10 = *(void**)&dword_5d4594_1309836;
					v11 = *(void (**)(void*, int, int, int))(dword_5d4594_1309836 + 372);
					if (v11) {
						v11(v10, 21, 28, 2);
					}
				}
				sub_4AA650();
				return 0;
			} else {
				if (sub_44D990() != 1) {
					return 0;
				}
				v16 = *(void (**)(uint32_t, int, int, int))(dword_5d4594_1309836 + 372);
				if (!v16) {
					return 0;
				}
				v16(dword_5d4594_1309836, 21, 28, 2);
				return 0;
			}
		} else {
			sub_486320(*(uint32_t**)&dword_587000_127004, a4);
			if (a4) {
				if (!sub_453070()) {
					v13 = dword_5d4594_1309828;
					v14 = *(void (**)(int, int, int, int))(dword_5d4594_1309828 + 372);
					if (v14) {
						v14(v13, 21, 28, 2);
					}
				}
				nox_xxx_clientPlaySoundSpecial_452D80(768, 100);
				return 0;
			}
			if (sub_453070() != 1) {
				return 0;
			}
			v17 = *(void (**)(uint32_t, int, int, int))(dword_5d4594_1309828 + 372);
			if (!v17) {
				return 0;
			}
			v17(dword_5d4594_1309828, 21, 28, 2);
			return 0;
		}
		break;
	default:
		return 0;
	}
	return result;
}
// 4AE184: variable 'v10' is possibly undefined

//----- (004AEE30) --------------------------------------------------------
long long sub_4AEE30() {
	int v0;            // edi
	unsigned char* v1; // esi
	long long result;  // rax

	v0 = 0;
	v1 = getMemAt(0x5D4594, 1309840);
	do {
		result =
			(long long)(sin((double)(v0 + 192) * *getMemDoublePtr(0x581450, 9768) * *getMemDoublePtr(0x581450, 9760)) *
						*(double*)&qword_581450_9552);
		*(uint32_t*)v1 = result;
		v1 += 4;
		++v0;
	} while ((int)v1 < (int)getMemAt(0x5D4594, 1311120));
	return result;
}

//----- (004B4860) --------------------------------------------------------
int sub_4B4860(int a1, int a2, int a3, int a4) {
	nox_slider_data* v4; // edi
	int v5;     // eax
	int v7;     // eax
	int v8;     // eax
	int v9;     // ebx
	int v10;    // edi
	int v11;    // eax
	int v12;    // eax
	int v13;    // eax
	int v14;    // eax

	v4 = *(uint32_t*)(a1 + 32);
	switch (a2) {
	case 5:
		return 1;
	case 6:
	case 7:
		v9 = a3;
		v10 = (unsigned short)a3;
		nox_client_wndGetPosition_46AA60((uint32_t*)a1, &a4, &a3);
		if (v10 > *(int*)(a1 + 8) + a4 - 10) {
			v10 = *(uint32_t*)(a1 + 8) + a4 - 10;
		}
		nox_window_setPos_46A9B0(*(uint32_t**)(a1 + 400), v10 - a4 - 5, 0);
		nox_window_call_field_94(a1, 0x4000, 0, v9);
		return 1;
	case 8:
		v8 = *(uint32_t*)(a1 + 44);
		if (!(v8 & 0x100)) {
			return 1;
		}
		nox_window_call_field_94(*(uint32_t*)(a1 + 52), 0x4000, a1, 0);
		return 1;
	case 17:
		v5 = *(uint32_t*)(a1 + 44);
		if (!(v5 & 0x100)) {
			return 1;
		}
		nox_xxx_wndSetRectColor2MB_46AFE0(a1, *(uint32_t*)(a1 + 72));
		nox_window_call_field_94(*(uint32_t*)(a1 + 52), 16389, a1, 0);
		nox_xxx_windowFocus_46B500(a1);
		return 1;
	case 18:
		v7 = *(uint32_t*)(a1 + 44);
		if (v7 & 0x100) {
			nox_xxx_wndSetRectColor2MB_46AFE0(a1, *(uint32_t*)(a1 + 64));
			nox_window_call_field_94(*(uint32_t*)(a1 + 52), 16390, a1, 0);
		}
		return 1;
	case 21:
		switch (a3) {
		case 15:
		case 208:
			if (a4 != 2) {
				return 1;
			}
			nox_xxx_wndRetNULL_46A8A0();
			return 1;
		case 200:
			if (a4 == 2) {
				nox_xxx_wndRetNULL_0_46A8B0();
			}
			return 1;
		case 203:
			if (a4 != 2) {
				return 1;
			}
			v13 = v4->value;
			if (v13 >= (int)v4->max - 1) {
				return 1;
			}
			v14 = v13 + 2;
			v4->value = v14;
			nox_window_call_field_94(*(uint32_t*)(a1 + 52), 16393, a1, v14);
			nox_window_setPos_46A9B0(
				*(uint32_t**)(a1 + 400),
				(long long)((double)(int)(v4->value - v4->min) * v4->scale), 0);
			return 1;
		case 205:
			if (a4 != 2) {
				return 1;
			}
			v11 = v4->value;
			if (v11 <= (int)v4->min + 1) {
				return 1;
			}
			v12 = v11 - 2;
			v4->value = v12;
			nox_window_call_field_94(*(uint32_t*)(a1 + 52), 16393, a1, v12);
			nox_window_setPos_46A9B0(
				*(uint32_t**)(a1 + 400),
				(long long)((double)(int)(v4->value - v4->min) * v4->scale), 0);
			return 1;
		default:
			return 0;
		}
	default:
		return 0;
	}
}

//----- (004B4BA0) --------------------------------------------------------
int nox_xxx_wndScrollBoxDraw_4B4BA0(int a1, int a2, unsigned int a3, int a4) {
	nox_slider_data* v4; // edi
	int v5;         // eax
	int v7;         // eax
	int v8;         // eax
	int v9;         // ebx
	signed int v10; // edi
	int v11;        // eax
	int v12;        // eax
	int v13;        // eax
	int v14;        // eax

	v4 = *(uint32_t*)(a1 + 32);
	switch (a2) {
	case 5:
		return 1;
	case 6:
	case 7:
		v9 = a3;
		v10 = a3 >> 16;
		nox_client_wndGetPosition_46AA60((uint32_t*)a1, &a3, &a4);
		if (v10 > *(int*)(a1 + 12) + a4 - 10) {
			v10 = *(uint32_t*)(a1 + 12) + a4 - 10;
		}
		nox_window_setPos_46A9B0(*(uint32_t**)(a1 + 400), 0, v10 - a4 - 5);
		nox_window_call_field_94(a1, 0x4000, 0, v9);
		return 1;
	case 8:
		v8 = *(uint32_t*)(a1 + 44);
		if (!(v8 & 0x100)) {
			return 1;
		}
		nox_window_call_field_94(*(uint32_t*)(a1 + 52), 0x4000, a1, 0);
		return 1;
	case 17:
		v5 = *(uint32_t*)(a1 + 44);
		if (!(v5 & 0x100)) {
			return 1;
		}
		nox_xxx_wndSetRectColor2MB_46AFE0(a1, *(uint32_t*)(a1 + 72));
		nox_window_call_field_94(*(uint32_t*)(a1 + 52), 16389, a1, 0);
		nox_xxx_windowFocus_46B500(a1);
		return 1;
	case 18:
		v7 = *(uint32_t*)(a1 + 44);
		if (v7 & 0x100) {
			nox_xxx_wndSetRectColor2MB_46AFE0(a1, *(uint32_t*)(a1 + 64));
			nox_window_call_field_94(*(uint32_t*)(a1 + 52), 16390, a1, 0);
		}
		return 1;
	case 21:
		switch (a3) {
		case 0xFu:
		case 0xCDu:
			if (a4 != 2) {
				return 1;
			}
			nox_xxx_wndRetNULL_46A8A0();
			return 1;
		case 0xC8u:
			if (a4 != 2) {
				return 1;
			}
			v11 = v4->value;
			if (v11 >= (int)v4->max - 1) {
				return 1;
			}
			v12 = v11 + 2;
			v4->value = v12;
			nox_window_call_field_94(*(uint32_t*)(a1 + 52), 16393, a1, v12);
			nox_window_setPos_46A9B0(
				*(uint32_t**)(a1 + 400), 0,
				(long long)((double)(int)(v4->max - v4->value) * v4->scale));
			return 1;
		case 0xCBu:
			if (a4 == 2) {
				nox_xxx_wndRetNULL_0_46A8B0();
			}
			return 1;
		case 0xD0u:
			if (a4 != 2) {
				return 1;
			}
			v13 = v4->value;
			if (v13 <= (int)v4->min + 1) {
				return 1;
			}
			v14 = v13 - 2;
			v4->value = v14;
			nox_window_call_field_94(*(uint32_t*)(a1 + 52), 16393, a1, v14);
			nox_window_setPos_46A9B0(
				*(uint32_t**)(a1 + 400), 0,
				(long long)((double)(int)(v4->max - v4->value) * v4->scale));
			return 1;
		default:
			return 0;
		}
	default:
		return 0;
	}
}

//----- (004B4EE0) --------------------------------------------------------
nox_window* nox_gui_newSlider_4B4EE0(int a1, int a2, int a3, int a4, int a5, int a6, uint32_t* a7, float* a8) {
	int v8;        // eax
	int v9;        // ebp
	uint32_t* v10; // edi
	int v11;       // eax
	double v12;           // st7
	nox_slider_data* v13; // edx
	nox_slider_data* a8d = (nox_slider_data*)a8;

	v8 = a7[2];
	if (v8 & 0x10) {
		v9 = a6;
		v10 = nox_window_new(a1, a2 | 0x100, a3, a4, a5, a6, sub_4B5010);
		sub_4B51A0((int)v10);
	} else {
		if (!(v8 & 8)) {
			return 0;
		}
		v9 = a6;
		v10 = nox_window_new(a1, a2 | 0x100, a3, a4, a5, a6, nox_xxx_wndScrollBoxProc_4B5320);
		nox_xxx_wndScrollBoxSetAllFn_4B5500((int)v10);
	}
	if (v10) {
		if (!a7[4]) {
			a7[4] = v10;
		}
		nox_gui_windowCopyDrawData_46AF80((int)v10, a7);
		nox_xxx_wndScrollBoxButtonCreate_4B5640((int)v10, a2 | 0x100, (int)a7);
		v11 = a8d->min;
		if (a8d->max == a8d->min) {
			a8d->max = v11 + 1;
		}
		if (a7[2] & 0x10) {
			v12 = (double)(a5 - 10) / (double)(int)(a8d->max - v11);
		} else {
			v12 = (double)(v9 - 10) / (double)(int)(a8d->max - v11);
		}
		a8d->scale = v12;
		v13 = (nox_slider_data*)calloc(1, sizeof(nox_slider_data));
		v13->min = a8d->min;
		v13->max = a8d->max;
		v13->scale = a8d->scale;
		v13->value = a8d->value;
		v10[8] = v13;
	}
	return v10;
}

//----- (004B5010) --------------------------------------------------------
int sub_4B5010(int a1, unsigned int a2, int a3, int a4) {
	int v4;        // edi
	nox_slider_data* v5; // esi
	int v6;        // esi
	int v7;        // eax
	int v8;        // eax
	int v10;       // ebx
	int v11;       // ecx
	int v12;       // eax
	long long v13; // rax
	int v14;       // ecx
	int v15;       // eax
	int v16;       // edx
	double v17;    // st7
	int* v18;      // [esp-4h] [ebp-Ch]

	v4 = a1;
	v5 = *(uint32_t*)(a1 + 32);
	if (a2 > 0x4000) {
		if (a2 == 16394) {
			if (a3 >= (int)v5->min && a3 <= (int)v5->max) {
				v17 = (double)a3;
				v5->value = a3;
				nox_window_setPos_46A9B0(*(uint32_t**)(v4 + 400), (long long)(v17 * v5->scale), 0);
			}
		} else if (a2 == 16395) {
			v14 = a3;
			v15 = a4;
			v5->min = a3;
			v5->max = v15;
			v16 = *(uint32_t*)(v4 + 8) - 10;
			v5->value = v14;
			a3 = v15 - v14;
			v5->scale = (double)v16 / (double)(v15 - v14);
			nox_window_setPos_46A9B0(*(uint32_t**)(v4 + 400), 0, 0);
			return 0;
		}
		return 0;
	}
	if (a2 == 0x4000) {
		v10 = (unsigned short)a4;
		nox_client_wndGetPosition_46AA60((uint32_t*)a1, &a3, &a1);
		if (v10 < a3) {
			nox_window_setPos_46A9B0(*(uint32_t**)(v4 + 400), 0, 0);
			v11 = v5->min;
			v5->value = v11;
			nox_window_call_field_94(*(uint32_t*)(v4 + 52), 16393, v4, v5->value);
			return 0;
		}
		v12 = *(uint32_t*)(v4 + 8);
		if (v10 < v12 + a3) {
			a4 = v10 - a3;
			v13 = (long long)((double)(v10 - a3) / v5->scale);
			v11 = v5->max;
			v5->value = v13;
			if ((int)v13 > v11) {
				v5->value = v11;
				nox_window_call_field_94(*(uint32_t*)(v4 + 52), 16393, v4, v5->value);
				return 0;
			}
		} else {
			nox_window_setPos_46A9B0(*(uint32_t**)(v4 + 400), v12 - *(uint32_t*)(*(uint32_t*)(v4 + 400) + 8), 0);
			v5->value = v5->max;
		}
		nox_window_call_field_94(*(uint32_t*)(v4 + 52), 16393, v4, v5->value);
		return 0;
	}
	if (a2 == 2) {
		free(*(void**)(a1 + 32));
		return 0;
	}
	if (a2 != 23) {
		return 0;
	}
	v6 = a3;
	v7 = *(uint32_t*)(a1 + 36);
	if (a3) {
		LOBYTE(v7) = v7 | 2;
	} else {
		LOBYTE(v7) = v7 & 0xFD;
	}
	v18 = (int*)a1;
	*(uint32_t*)(a1 + 36) = v7;
	v8 = nox_xxx_wndGetID_46B0A0(v18);
	nox_window_call_field_94(*(uint32_t*)(v4 + 52), 16387, v6, v8);
	return 1;
}

//----- (004B5320) --------------------------------------------------------
int nox_xxx_wndScrollBoxProc_4B5320(int a1, unsigned int a2, int a3, unsigned int a4) {
	int v4;           // edi
	nox_slider_data* v5; // esi
	signed int v6;    // ebx
	int v7;           // eax
	long long v8;     // rax
	int v9;           // ecx
	int v11;          // esi
	int v12;          // eax
	int v13;          // eax
	unsigned int v14; // eax
	int v15;          // ecx
	int v16;          // eax
	double v17;       // st7
	int v18;          // eax
	int v19;          // eax
	int* v20;         // [esp-4h] [ebp-Ch]

	v4 = a1;
	v5 = *(uint32_t*)(a1 + 32);
	if (a2 > 0x4007) {
		if (a2 == 16394) {
			if (a3 >= (int)v5->min) {
				v18 = v5->max;
				if (a3 <= v18) {
					v19 = v18 - a3;
					v5->value = a3;
					a3 = v19;
					nox_window_setPos_46A9B0(*(uint32_t**)(v4 + 400), 0, (long long)((double)v19 * v5->scale));
				}
			}
		} else if (a2 == 16395) {
			v14 = a4;
			v15 = a3;
			v5->max = a4;
			v5->min = v15;
			a3 = v14 - v15;
			v16 = *(uint32_t*)(v4 + 12);
			v5->value = v15;
			v17 = (double)a3;
			a3 = v16 - 10;
			v5->scale = (double)(v16 - 10) / v17;
			nox_window_setPos_46A9B0(*(uint32_t**)(v4 + 400), 0, (long long)(v17 * v5->scale));
			return 0;
		}
		return 0;
	}
	switch (a2) {
	case 0x4007u:
		nox_window_call_field_94(*(uint32_t*)(a1 + 52), 16396, a1, v5->value);
		return 0;
	case 2u:
		free(*(void**)(a1 + 32));
		return 0;
	case 0x17u:
		v11 = a3;
		v12 = *(uint32_t*)(a1 + 36);
		if (a3) {
			LOBYTE(v12) = v12 | 2;
		} else {
			LOBYTE(v12) = v12 & 0xFD;
		}
		v20 = (int*)a1;
		*(uint32_t*)(a1 + 36) = v12;
		v13 = nox_xxx_wndGetID_46B0A0(v20);
		nox_window_call_field_94(*(uint32_t*)(v4 + 52), 16387, v11, v13);
		return 1;
	}
	if (a2 != 0x4000) {
		return 0;
	}
	v6 = a4 >> 16;
	nox_client_wndGetPosition_46AA60((uint32_t*)a1, &a1, &a3);
	if (v6 >= a3) {
		v7 = *(uint32_t*)(v4 + 12);
		if (v6 < v7 + a3) {
			a4 = v6 - a3;
			v8 = (long long)((double)(v6 - a3) / v5->scale);
			v9 = v5->max;
			v5->value = v8;
			if ((int)v8 > v9) {
				v5->value = v9;
			}
			v5->value = v9 - v5->value;
		} else {
			nox_window_setPos_46A9B0(*(uint32_t**)(v4 + 400), 0, v7 - *(uint32_t*)(*(uint32_t*)(v4 + 400) + 12));
			v5->value = v5->min;
		}
	} else {
		nox_window_setPos_46A9B0(*(uint32_t**)(v4 + 400), 0, 0);
		v5->value = v5->max;
	}
	nox_window_call_field_94(*(uint32_t*)(v4 + 52), 16393, v4, v5->value);
	return 0;
}

//----- (004B63B0) --------------------------------------------------------
int sub_4B63B0(int2* a1, int2* a2) {
	int v2; // ebx
	int v3; // ebp

	nox_client_drawSetColor_434460(*getMemIntPtr(0x5D4594, 1312492));
	nox_client_drawAddPoint_49F500(a1->field_0, a1->field_4);
	nox_client_drawAddPoint_49F500(a2->field_0, a2->field_4);
	nox_client_drawLineFromPoints_49E4B0();
	v2 = a2->field_0 - a1->field_0;
	v3 = a2->field_4 - a1->field_4;
	nox_client_drawSetColor_434460(*getMemIntPtr(0x5D4594, 1312496));
	if (v2 < 0) {
		v2 = -v2;
	}
	if (v3 < 0) {
		v3 = -v3;
	}
	if (v2 <= v3) {
		nox_client_drawAddPoint_49F500(a1->field_0 - 1, a1->field_4);
		nox_client_drawAddPoint_49F500(a2->field_0 - 1, a2->field_4);
		nox_client_drawLineFromPoints_49E4B0();
		nox_client_drawAddPoint_49F500(a1->field_0 + 1, a1->field_4);
		nox_client_drawAddPoint_49F500(a2->field_0 + 1, a2->field_4);
	} else {
		nox_client_drawAddPoint_49F500(a1->field_0, a1->field_4 - 1);
		nox_client_drawAddPoint_49F500(a2->field_0, a2->field_4 - 1);
		nox_client_drawLineFromPoints_49E4B0();
		nox_client_drawAddPoint_49F500(a1->field_0, a1->field_4 + 1);
		nox_client_drawAddPoint_49F500(a2->field_0, a2->field_4 + 1);
	}
	return nox_client_drawLineFromPoints_49E4B0();
}

//----- (004B64C0) --------------------------------------------------------
int sub_4B64C0() {
	unsigned char v0;  // bl
	unsigned char* v1; // esi
	int v2;            // ebp
	int v3;            // edi
	int v5;            // [esp+10h] [ebp-10h]
	int v6;            // [esp+14h] [ebp-Ch]
	int v7;            // [esp+18h] [ebp-8h]
	int v8;            // [esp+1Ch] [ebp-4h]

	*getMemU32Ptr(0x5D4594, 1313524) = nox_color_rgb_4344A0(255, 255, 0);
	*getMemU32Ptr(0x5D4594, 1313528) = nox_color_rgb_4344A0(255, 100, 0);
	dword_5d4594_1313532 = nox_color_rgb_4344A0(255, 255, 0);
	dword_5d4594_1313536 = nox_color_rgb_4344A0(0, 0, 255);
	dword_5d4594_1313540 = nox_color_rgb_4344A0(0, 200, 255);
	*getMemU32Ptr(0x5D4594, 1313544) = nox_color_rgb_4344A0(0, 200, 200);
	*getMemU32Ptr(0x5D4594, 1313548) = nox_color_rgb_4344A0(50, 255, 255);
	*getMemU32Ptr(0x5D4594, 1313552) = nox_color_rgb_4344A0(255, 0, 255);
	*getMemU32Ptr(0x5D4594, 1313556) = nox_color_rgb_4344A0(255, 200, 255);
	*getMemU32Ptr(0x5D4594, 1313560) = nox_color_rgb_4344A0(255, 200, 0);
	dword_5d4594_1313564 = nox_color_rgb_4344A0(255, 255, 100);
	*getMemU32Ptr(0x5D4594, 1313568) = nox_color_rgb_4344A0(100, 255, 50);
	*getMemU32Ptr(0x5D4594, 1313572) = nox_color_rgb_4344A0(150, 255, 150);
	*getMemU32Ptr(0x5D4594, 1313576) = nox_color_rgb_4344A0(255, 255, 0);
	*getMemU32Ptr(0x5D4594, 1313580) = nox_color_rgb_4344A0(0, 220, 0);
	*getMemU32Ptr(0x5D4594, 1313584) = nox_color_rgb_4344A0(150, 255, 150);
	*getMemU32Ptr(0x5D4594, 1313588) = nox_color_rgb_4344A0(200, 200, 200);
	*getMemU32Ptr(0x5D4594, 1313592) = nox_color_rgb_4344A0(255, 255, 255);
	LOBYTE(v8) = -1;
	LOBYTE(v7) = -1;
	LOBYTE(v6) = -1;
	v0 = 0;
	v1 = getMemAt(0x5D4594, 1313656);
	v2 = 1085;
	v5 = 600;
	v3 = 765;
	do {
		if (v0 > 3u) {
			if (v0 > 7u) {
				LOBYTE(v8) = v2 / 9 - 1;
			} else {
				LOBYTE(v7) = v5 / 4 - 1;
			}
		} else {
			LOBYTE(v6) = v3 / 3;
		}
		*(uint32_t*)v1 = nox_color_rgb_4344A0(v8, v7, v6);
		++v0;
		v3 -= 255;
		v2 -= 155;
		v1 -= 4;
		v5 -= 200;
	} while (v0 < 0x10u);
	return sub_4B5CD0();
}
// 4B66DF: variable 'v8' is possibly undefined
// 4B66DF: variable 'v7' is possibly undefined
// 4B66DF: variable 'v6' is possibly undefined

//----- (004B6880) --------------------------------------------------------
int sub_4B6880(uint32_t* a1, int a2, int a3, int a4) {
	int v4;     // edx
	int v5;     // ebx
	int v6;     // eax
	int result; // eax
	int v8;     // ecx
	int v9;     // eax
	int v10;    // edx
	int v11;    // eax
	bool v12;   // cc
	int v13;    // esi
	int2 xLeft; // [esp+Ch] [ebp-8h]
	int v15;    // [esp+1Ch] [ebp+8h]

	v4 = a2;
	v5 = *(uint32_t*)(a2 + 448) - *(uint32_t*)(a2 + 444);
	v15 = *(uint32_t*)(a2 + 448) - gameFrame();
	v6 = v15;
	if (v15 == v5) {
		v6 = --v15;
	}
	if (v6 > 0) {
		v8 = *a1 + *(uint32_t*)(v4 + 12) - a1[4];
		v9 = *(uint32_t*)(v4 + 16) - *(short*)(v4 + 106) - *(short*)(v4 + 104) - a1[5];
		v10 = a1[1];
		v11 = v10 + v9;
		v12 = v8 - 10 < *a1;
		xLeft.field_0 = v8;
		xLeft.field_4 = v11;
		if (!v12 && v11 - 10 >= v10 && v8 + 10 < a1[2] && v11 + 10 < a1[3]) {
			v13 = 4 * v15 / v5;
			sub_4B6720(&xLeft, a4, 2 * v13 + 1, 5 * v15 / v5);
			nox_client_drawSetColor_434460(a3);
			nox_xxx_drawPointMB_499B70(xLeft.field_0, xLeft.field_4, v13);
		}
		result = 1;
	} else {
		nox_xxx_spriteDeleteStatic_45A4E0_drawable(v4);
		result = 0;
	}
	return result;
}

//----- (004B6970) --------------------------------------------------------
int sub_4B6970(uint32_t* a1, nox_drawable* dr, int a3, int a4) {
	int v4; // eax
	int v5; // eax

	int a2 = dr;

	v4 = *(uint32_t*)(a2 + 440);
	*(uint32_t*)(a2 + 432) += v4 * *getMemIntPtr(0x587000, 192088 + 8 * *(unsigned char*)(a2 + 299));
	v5 = v4 * *getMemIntPtr(0x587000, 192092 + 8 * *(unsigned char*)(a2 + 299)) + *(uint32_t*)(a2 + 436);
	*(uint32_t*)(a2 + 436) = v5;
	nox_xxx_updateSpritePosition_49AA90((uint32_t*)a2, *(uint32_t*)(a2 + 432) >> 12, v5 >> 12);
	sub_4B69F0(a2);
	return sub_4B6880(a1, a2, a3, a4);
}

//----- (004B6B80) --------------------------------------------------------
int sub_4B6B80(int* a1, nox_drawable* dr, int a3) {
	int v3;     // esi
	int v4;     // eax
	int v5;     // ecx
	int v6;     // edi
	int v7;     // ebx
	int v8;     // eax
	int v10;    // edi
	int v11;    // ebp
	int v12;    // edx
	int v13;    // edx
	int v14;    // edi
	int v15;    // ebx
	char v16;   // al
	char v17;   // cl
	char v18;   // al
	int v19;    // [esp+10h] [ebp-Ch]
	int2 xLeft; // [esp+14h] [ebp-8h]
	int v21;    // [esp+24h] [ebp+8h]

	int a2 = dr;

	v3 = a2;
	if (!*getMemU32Ptr(0x5D4594, 1313660)) {
		*getMemU32Ptr(0x5D4594, 1313660) = nox_xxx_getTTByNameSpriteMB_44CFC0("DrainManaOrb");
		*getMemU32Ptr(0x5D4594, 1313664) = nox_xxx_getTTByNameSpriteMB_44CFC0("HealOrb");
		*getMemU32Ptr(0x5D4594, 1313668) = nox_xxx_getTTByNameSpriteMB_44CFC0("CharmOrb");
		*getMemU32Ptr(0x5D4594, 1313672) = nox_xxx_getTTByNameSpriteMB_44CFC0("WhiteOrb");
		*getMemU32Ptr(0x5D4594, 1313676) = nox_xxx_getTTByNameSpriteMB_44CFC0("ManaBombOrb");
		*getMemU32Ptr(0x5D4594, 1313680) = nox_xxx_getTTByNameSpriteMB_44CFC0("WhiteMoveOrb");
		*getMemU32Ptr(0x5D4594, 1313684) = nox_xxx_getTTByNameSpriteMB_44CFC0("BlueMoveOrb");
	}
	v4 = *(uint32_t*)(a2 + 108);
	if (v4 == *getMemU32Ptr(0x5D4594, 1313660) || v4 == *getMemU32Ptr(0x5D4594, 1313684)) {
		v5 = dword_5d4594_1313540;
		v21 = dword_5d4594_1313536;
		v19 = v5;
		goto LABEL_14;
	}
	if (v4 == *getMemU32Ptr(0x5D4594, 1313668)) {
		v5 = *getMemU32Ptr(0x5D4594, 1313584);
		v21 = *getMemU32Ptr(0x5D4594, 1313580);
		v19 = v5;
		goto LABEL_14;
	}
	if (v4 == *getMemU32Ptr(0x5D4594, 1313672) || v4 == *getMemU32Ptr(0x5D4594, 1313676) ||
		v4 == *getMemU32Ptr(0x5D4594, 1313680)) {
		v21 = *getMemU32Ptr(0x5D4594, 1313588);
		v19 = *getMemU32Ptr(0x5D4594, 1313592);
	} else {
		v21 = *getMemU32Ptr(0x5D4594, 1313528);
		v19 = dword_5d4594_1313532;
	}
LABEL_14:
	if (a3) {
		v6 = *(unsigned short*)(v3 + 432) - *(uint32_t*)(v3 + 12);
		v7 = *(unsigned short*)(v3 + 434) - *(uint32_t*)(v3 + 16);
		v8 = sub_48C6B0(v6, v7);
		if (v8 + 1 <= 10) {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable(v3);
			return 0;
		}
		nox_xxx_updateSpritePosition_49AA90((uint32_t*)v3,
											*(uint32_t*)(v3 + 12) + v6 * *(unsigned char*)(v3 + 443) / (v8 + 1),
											*(uint32_t*)(v3 + 16) + v7 * *(unsigned char*)(v3 + 443) / (v8 + 1));
	}
	v10 = *a1;
	v11 = a1[1];
	v12 = *(uint32_t*)(v3 + 16) - a1[5];
	xLeft.field_0 = *(uint32_t*)(v3 + 12) + *a1 - a1[4];
	xLeft.field_4 = v12 + v11 - 22;
	v13 = *(unsigned char*)(v3 + 444);
	if (xLeft.field_0 - v13 < v10) {
		return 1;
	}
	if (xLeft.field_4 - v13 < v11) {
		return 1;
	}
	if (v13 + xLeft.field_0 >= a1[2]) {
		return 1;
	}
	if (v13 + xLeft.field_4 >= a1[3]) {
		return 1;
	}
	sub_4B6720(&xLeft, v21, v13, 5);
	nox_client_drawSetColor_434460(v19);
	nox_xxx_drawPointMB_499B70(xLeft.field_0, xLeft.field_4, *(unsigned char*)(v3 + 444) >> 1);
	v14 = *(uint32_t*)(v3 + 32) - *(uint32_t*)(v3 + 12);
	v15 = *(uint32_t*)(v3 + 36) - *(uint32_t*)(v3 + 16);
	nox_client_drawSetColor_434460(v19);
	nox_client_drawAddPoint_49F500(xLeft.field_0, xLeft.field_4);
	nox_xxx_rasterPointRel_49F570(v14, v15);
	nox_client_drawLineFromPoints_49E4B0();
	v16 = *(uint8_t*)(v3 + 445);
	if (!v16) {
		return 1;
	}
	v17 = *(uint8_t*)(v3 + 446) - 1;
	*(uint8_t*)(v3 + 446) = v17;
	if (v17) {
		return 1;
	}
	*(uint8_t*)(v3 + 446) = v16;
	v18 = *(uint8_t*)(v3 + 444) - 1;
	*(uint8_t*)(v3 + 444) = v18;
	if (v18) {
		return 1;
	}
	nox_xxx_spriteDeleteStatic_45A4E0_drawable(v3);
	return 0;
}
// 4B6CB4: variable 'v8' is possibly undefined

//----- (004B7C40) --------------------------------------------------------
uint32_t* nox_xxx_netHandleSummonPacket_4B7C40(short a1, unsigned short* a2, unsigned short a3, unsigned char a4,
											   short a5) {
	int v5;           // eax
	uint32_t* result; // eax
	uint32_t* v7;     // edi
	uint32_t* v8;     // esi
	int v9;           // [esp-8h] [ebp-1Ch]
	int v10;          // [esp-4h] [ebp-18h]
	int v11;          // [esp+10h] [ebp-4h]

	v10 = a2[1];
	v9 = *a2;
	v5 = nox_xxx_getTTByNameSpriteMB_44CFC0("SummonEffect");
	result = (uint32_t*)nox_xxx_spriteLoadAdd_45A360_drawable(v5, v9, v10);
	v7 = result;
	if (result) {
		result = nox_new_drawable_for_thing(a3);
		v8 = result;
		if (result) {
			result[3] = *a2;
			result[4] = a2[1];
			*((uint8_t*)result + 297) = nox_xxx_math_509EA0(a4);
			HIWORD(v11) = a1;
			LOWORD(v11) = a5;
			v8[69] = 8;
			v7[108] = v8;
			v7[109] = v11;
			result = gameFrame();
			v7[79] = gameFrame();
		}
	}
	return result;
}

// 4B8040: variable 'v3' is possibly undefined
// 4B804D: variable 'v5' is possibly undefined

//----- (004B8090) --------------------------------------------------------
uint32_t* nox_xxx_fxShield_4B8090(unsigned int a1, int a2) {
	int v2;           // edi
	int v3;           // eax
	uint32_t* result; // eax
	int v5;           // eax
	uint32_t* v6;     // esi
	int4 v7;          // [esp+0h] [ebp-10h]

	if (!*getMemU32Ptr(0x5D4594, 1313784)) {
		nox_xxx_spriteShieldLoad_4B7F90();
	}
	v2 = a2;
	switch (a2) {
	case 0:
		nox_xxx_getTTByNameSpriteMB_44CFC0("SphericalShieldNW");
		break;
	case 1:
		nox_xxx_getTTByNameSpriteMB_44CFC0("ShpericalShieldN");
		break;
	case 2:
		nox_xxx_getTTByNameSpriteMB_44CFC0("SphericalShieldNW");
		break;
	case 3:
		nox_xxx_getTTByNameSpriteMB_44CFC0("SphericalShieldW");
		break;
	case 5:
		nox_xxx_getTTByNameSpriteMB_44CFC0("SphericalShieldE");
		break;
	case 6:
		nox_xxx_getTTByNameSpriteMB_44CFC0("SphericalShieldSW");
		break;
	case 7:
		nox_xxx_getTTByNameSpriteMB_44CFC0("SphericalShieldS");
		break;
	case 8:
		nox_xxx_getTTByNameSpriteMB_44CFC0("SphericalShieldSE");
		break;
	default:
		break;
	}
	if (nox_xxx_netTestHighBit_578B70(a1)) {
		v3 = nox_xxx_netClearHighBit_578B30(a1);
		result = nox_xxx_netSpriteByCodeStatic_45A720(v3);
	} else {
		v5 = nox_xxx_netClearHighBit_578B30(a1);
		result = nox_xxx_netSpriteByCodeDynamic_45A6F0(v5);
	}
	v6 = result;
	if (result) {
		v7.field_0 = result[3] - 10;
		v7.field_4 = result[4] - 10;
		v7.field_8 = result[3] + 10;
		v7.field_C = result[4] + 10;
		dword_5d4594_1313788 = 0;
		nox_xxx_forEachSprite_49AB00(&v7, nox_xxx_spriteScanForShield_4B81E0, (int)&a1);
		result = *(uint32_t**)&dword_5d4594_1313788;
		if (dword_5d4594_1313788 != 1) {
			result = (uint32_t*)nox_xxx_spriteLoadAdd_45A360_drawable(*getMemU32Ptr(0x5D4594, 1313748 + 4 * v2), v6[3],
																	  v6[4] + 3);
			if (result) {
				result[108] = a1;
			}
		}
	}
	return result;
}
// 4B810D: variable 'v3' is possibly undefined
// 4B811F: variable 'v5' is possibly undefined

