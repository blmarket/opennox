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
#include "client__draw__animdraw.h"
#include "client__drawable__drawable.h"
#include "client__gui__guisumn.h"
#include "client__gui__servopts__advserv.h"
#include "common__net_list.h"
#include "common__system__team.h"

#include "client__gui__guiinput.h"
#include "client__gui__servopts__objlst.h"
#include "client__gui__servopts__spelllst.h"
#include "client__gui__tooltip.h"
#include "client__gui__window.h"
#include "client__shell__inputcfg__inputcfg.h"
#include "client__shell__mainmenu.h"

#include "client__draw__plasma.h"
#include "client__drawable__update__charmup.h"
#include "client__drawable__update__fireball.h"
#include "client__system__ctrlevnt.h"

#include "client__shell__optsback.h"
#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__strman.h"
#include "input_common.h"
#include "operators.h"

extern uint32_t dword_8531A0_2572;
extern uint32_t dword_8531A0_2576;
extern uint32_t dword_587000_180476;
extern uint32_t dword_5d4594_1319260;
extern uint32_t dword_5d4594_1321196;
extern uint32_t dword_5d4594_1313880;
extern uint32_t dword_5d4594_1320944;
extern uint32_t dword_5d4594_1320948;
extern uint32_t dword_587000_183460;
extern uint32_t dword_5d4594_1316412;
extern uint32_t dword_5d4594_1522968;
extern uint32_t dword_5d4594_1321520;
extern uint32_t dword_5d4594_1319268;
extern uint32_t dword_5d4594_1321024;
extern uint32_t dword_5d4594_1320936;
extern uint32_t dword_587000_183456;
extern uint32_t dword_5d4594_1320988;
extern uint32_t dword_5d4594_1319248;
extern uint32_t dword_587000_180480;
extern uint32_t dword_5d4594_1319236;
extern uint32_t dword_5d4594_1320972;
extern uint32_t dword_5d4594_1316704;
extern uint32_t dword_5d4594_1321208;
extern uint32_t dword_5d4594_1321800;
extern uint32_t dword_5d4594_1321224;
extern uint32_t dword_5d4594_1319056;
extern uint32_t dword_5d4594_1320932;
extern uint32_t dword_5d4594_1321032;
extern uint32_t dword_5d4594_1319264;
extern uint32_t dword_5d4594_1321044;
extern uint32_t dword_5d4594_1319232;
extern uint32_t dword_5d4594_1321216;
extern nox_window* dword_5d4594_1321236;
extern nox_window* dword_5d4594_1321240;
extern nox_window* dword_5d4594_1321248;
extern nox_window* dword_5d4594_1321244;
nox_window* dword_5d4594_1522616 = 0;
nox_window* dword_5d4594_1522620 = 0;
nox_window* dword_5d4594_1522624 = 0;
nox_window* dword_5d4594_1522628 = 0;
extern uint32_t dword_5d4594_1320992;
extern uint32_t dword_5d4594_1321204;
extern uint32_t dword_5d4594_1316408;
extern uint64_t qword_581450_9512;
extern uint64_t qword_581450_9544;
extern uint32_t dword_5d4594_1320968;
extern uint32_t dword_5d4594_1319060;
extern uint32_t dword_5d4594_1522632;
extern uint32_t dword_5d4594_1321252;
extern uint32_t dword_5d4594_1522612;
extern uint32_t dword_5d4594_1522604;
extern uint32_t dword_5d4594_1321232;
extern uint32_t dword_5d4594_1316712;
extern uint32_t dword_5d4594_1320964;
extern uint32_t dword_5d4594_1316708;
extern uint32_t dword_5d4594_1321228;
extern uint32_t dword_5d4594_1321040;
extern uint32_t dword_5d4594_1316972;
extern uint32_t dword_5d4594_1320940;
extern uint32_t nox_player_netCode_85319C;
extern int nox_win_width;
extern int nox_win_height;

extern uint32_t nox_color_white_2523948;
extern uint32_t nox_color_blue_2650684;
extern uint32_t nox_color_yellow_2589772;
extern uint32_t nox_color_violet_2598268;
extern uint32_t nox_color_black_2650656;

nox_gui_animation* nox_wnd_xxx_1522608 = 0;

void* nox_gui_itemAmount_item_1319256 = 0;
void* nox_gui_itemAmount_dialog_1319228 = 0;
void nox_common_writecfgfile(char* a1);

// 4B9604: variable 'v2' is possibly undefined
// 4B9604: variable 'v3' is possibly undefined

// 4B9677: variable 'v2' is possibly undefined
// 4B9677: variable 'v3' is possibly undefined

// 4B9724: variable 'v2' is possibly undefined
// 4B9724: variable 'v3' is possibly undefined

//----- (004C4770) --------------------------------------------------------
void nox_xxx_drawObject_4C4770_draw(nox_draw_viewport_t* vp, nox_drawable* dr, void* img) {
	int* a1 = vp;
	unsigned char* a2 = dr;
	int a3 = img;
	unsigned char* v3;  // esi
	char* v4;           // eax
	uint32_t* v5;       // edi
	uint32_t* v6;       // eax
	int v7;             // ecx
	int v8;             // edi
	int v9;             // ecx
	int v10;            // ebp
	int v11;            // edx
	int v12;            // eax
	int v13;            // ebx
	int v14;            // edx
	int v15;            // ebx
	int v16;            // edi
	int v17;            // ebx
	unsigned char v18;  // al
	unsigned char v19;  // cl
	int v20;            // ecx
	int v21;            // edx
	int v22;            // ecx
	int v23;            // edi
	int v24;            // ebx
	int v25;            // ebx
	int v26;            // edi
	int v27;            // ecx
	unsigned char* v28; // edi
	short v29;          // ax
	int v30;            // ebp
	int v31;            // edx
	int v32;            // eax
	int v33;            // eax
	int v34;            // edx
	int v35;            // ecx
	double v36;         // st7
	double v37;         // st7
	unsigned char v38;  // bl
	unsigned char v39;  // al
	int v40;            // edx
	int v41;            // ecx
	int v42;            // edi
	int v43;            // ebx
	int v44;            // eax
	int v45;            // eax
	int v46;            // eax
	int v47;            // ebp
	int v48;            // eax
	int v49;            // eax
	int v50;            // eax
	int v53;            // [esp+18h] [ebp-30h]
	int v54;            // [esp+1Ch] [ebp-2Ch]
	int2 a1a;           // [esp+20h] [ebp-28h]
	int2 a2a;           // [esp+28h] [ebp-20h]
	int a4;             // [esp+30h] [ebp-18h]
	int a3a;            // [esp+34h] [ebp-14h]
	int v59a;           // [esp+38h] [ebp-10h]
	int v59b;           // [esp+38h] [ebp-10h]
	long long v60;      // [esp+40h] [ebp-8h]
	unsigned char v61;  // [esp+4Ch] [ebp+4h]
	unsigned char v62;  // [esp+4Ch] [ebp+4h]
	unsigned char v63;  // [esp+50h] [ebp+8h]
	unsigned char v64;  // [esp+50h] [ebp+8h]

	v53 = 0;
	v54 = 0;
	if (!dword_5d4594_1321520) {
		dword_5d4594_1321520 = nox_xxx_getTTByNameSpriteMB_44CFC0("Ghost");
	}
	v3 = a2;
	if (a2[112] & 4) {
		v4 = nox_common_playerInfoGetByID_417040(*((uint32_t*)a2 + 32));
		if (nox_player_netCode_85319C == *((uint32_t*)a2 + 32)) {
			if (v4 && v4[3680] & 1) {
				v54 = 1;
			}
		} else if (v4 && v4[3680] & 1) {
			return;
		}
		v5 = nox_xxx_objGetTeamByNetCode_418C80(nox_player_netCode_85319C);
		if (v5) {
			v6 = nox_xxx_objGetTeamByNetCode_418C80(*((uint32_t*)a2 + 32));
			if (v6) {
				if (nox_player_netCode_85319C == *((uint32_t*)a2 + 32) ||
					nox_xxx_servCompareTeams_419150((int)v5, (int)v6)) {
					v53 = 1;
				}
			}
		}
	}
	v7 = *((uint32_t*)a2 + 3);
	a3a = 0;
	v8 = *a1;
	v9 = v7 - a1[4];
	v10 = a1[1];
	v11 = *((short*)a2 + 53);
	v59a = v9 + *a1 - *a2;
	v12 = *((uint32_t*)a2 + 4);
	v13 = *((uint32_t*)a2 + 4) - v11 - a2[1] - *((short*)a2 + 52);
	v14 = a1[5];
	v59b = v10 + v13 - v14;
	a4 = nox_win_width;
	if (*getMemU32Ptr(0x587000, 80808)) {
		v15 = *((uint32_t*)a2 + 30);
		if (!(v15 & 0x40000000) && !(v15 & 1) && (a2[112] & 0x80u) != 0) {
			v16 = v9 + v8;
			a1a.field_0 = v16;
			v17 = v10 + v12 - v14;
			v18 = a2[299];
			v19 = a2[299];
			a1a.field_4 = v17;
			v20 = 8 * v19;
			v21 = v16 + *getMemIntPtr(0x587000, 196184 + v20);
			v22 = v17 + *getMemIntPtr(0x587000, 196188 + v20);
			a2a.field_0 = v21;
			a2a.field_4 = v22;
			if (v18 < 0x18u && v18 && (v18 < 8u || v18 > 0x10u)) {
				v23 = (v21 + v16) >> 1;
				v24 = (v22 + v17) >> 1;
				if (sub_4C5630(v23 - 5, v23 - 5, v24)) {
					a1a.field_0 -= 2;
					a2a.field_0 -= 2;
				} else if (sub_4C5630(v23 + 5, v23 + 5, v24)) {
					a1a.field_0 += 2;
					a2a.field_0 += 2;
				}
			} else {
				v25 = (v22 + v17) >> 1;
				v26 = (v21 + v16) >> 1;
				if (sub_4C5630(v26, v26, v25 - 5)) {
					v27 = a2a.field_4 - 2;
					a1a.field_4 -= 2;
					a2a.field_4 = v27;
				} else if (sub_4C5630(v26, v26, v25 + 5)) {
					v27 = a2a.field_4 + 2;
					a1a.field_4 += 2;
					a2a.field_4 = v27;
				}
			}
			if (!sub_4C42A0(&a1a, &a2a, &a3a, &a4)) {
				return;
			}
		}
	}
	if ((*((uint32_t*)a2 + 28) & 0x80000) && (*((uint32_t*)a2 + 30) & 0x1000000) || (*((uint32_t*)a2 + 30) & 0x40000000)) {
		v28 = getMemAt(0x587000, 185472);
	} else {
		v28 = sub_469920((int2*)(a2 + 12));
	}
	v29 = *((uint16_t*)a2 + 52);
	int a2b = 0;
	if (v29 >= 0) {
		v30 = 0;
	} else {
		if (*getMemIntPtr(0x5D4594, 1321512) < 0 && a2 == *(unsigned char**)getMemAt(0x5D4594, 1321516)) {
			a2b = 1;
		}
		v30 = -v29;
	}
	*getMemU32Ptr(0x5D4594, 1321516) = a2;
	v31 = *((short*)a2 + 52);
	a1a.field_0 = v30;
	*getMemU32Ptr(0x5D4594, 1321512) = v31;
	if (nox_client_drawable_testBuff_4356C0((int)a2, 25)) {
		nox_xxx_draw_434600(1);
		nox_draw_setColorMultAndIntensity_433E40(nox_color_blue_2650684);
	} else if ((a2[112] & 2) && (v32 = *((uint32_t*)a2 + 30), v32 & 0x40000000) && !(v32 & 0x8020)) {
		nox_xxx_draw_434600(1);
		nox_draw_setColorMultAndIntensity_433E40(nox_color_blue_2650684);
	} else {
		sub_4345F0(1);
		LOBYTE(v34) = v28[8];
		v33 = v28[4];
		LOBYTE(v35) = *v28;
		nox_draw_setColorMultAndIntensityRGB_433CD0(v35, v33, v34);
	}
	if (*((uint32_t*)a2 + 120)) {
		v60 = (unsigned int)(gameFrame() - *((uint32_t*)a2 + 85));
		v36 = (double)v60;
		v60 = gameFPS();
		v37 = 1.0 - v36 / (double)(int)gameFPS();
		if (v37 < 0.0) {
			v37 = 0.001;
		}
		v38 = (long long)(v37 * 255.0);
		v63 = (long long)(v37 * 255.0);
		if (*((uint32_t*)v3 + 27) == dword_5d4594_1321520) {
			v39 = sub_4C4EC0(a1, (int)v3);
			if (v39 < v38) {
				v64 = v39;
				nox_client_drawEnableAlpha_434560(1);
				nox_client_drawSetAlpha_434580(v64);
			} else {
				nox_client_drawEnableAlpha_434560(1);
				nox_client_drawSetAlpha_434580(v63);
			}
		} else {
			if (*((uint32_t*)v3 + 30) & 0x4000000) {
				v63 = v38 >> 1;
			}
			nox_client_drawEnableAlpha_434560(1);
			nox_client_drawSetAlpha_434580(v63);
		}
	} else if (*((uint32_t*)a2 + 27) == dword_5d4594_1321520) {
		v61 = sub_4C4EC0(a1, (int)a2);
		nox_client_drawEnableAlpha_434560(1);
		nox_client_drawSetAlpha_434580(v61);
	} else if (*((uint32_t*)a2 + 30) & 0x4000000) {
		nox_client_drawEnableAlpha_434560(1);
		nox_client_drawSetAlpha_434580(0x80u);
	}
	if (!(!nox_client_drawable_testBuff_4356C0((int)v3, 0) && !v54 &&
		(*((uint32_t*)v3 + 27) != dword_5d4594_1321520 || !*getMemU32Ptr(0x852978, 8) ||
		 !nox_client_drawable_testBuff_4356C0(*getMemIntPtr(0x852978, 8), 21)))) {
		if (dword_8531A0_2576 && (*(uint8_t*)(dword_8531A0_2576 + 3680) & 1)) {
			nox_client_drawEnableAlpha_434560(1);
			nox_client_drawSetAlpha_434580(0x80u);
		} else {
			v40 = *((uint32_t*)v3 + 8);
			v41 = *((uint32_t*)v3 + 9);
			v42 = *((uint32_t*)v3 + 3) - v40;
			v43 = *((uint32_t*)v3 + 4) - v41;
			v44 = *((uint32_t*)v3 + 3) - v40;
			if (v42 < 0) {
				v44 = v40 - *((uint32_t*)v3 + 3);
			}
			if (v44 < 4) {
				v45 = *((uint32_t*)v3 + 4) - v41;
				if (v43 < 0) {
					v45 = v41 - *((uint32_t*)v3 + 4);
				}
				if (v45 < 4) {
					v46 = *getMemU32Ptr(0x852978, 8);
					if (!*getMemU32Ptr(0x852978, 8)) {
						goto LABEL_82;
					}
					if (!nox_client_drawable_testBuff_4356C0(*getMemIntPtr(0x852978, 8), 21)) {
						LOWORD(v4) = v53;
						if (!v53) {
							return;
						}
					}
				}
			}
			v46 = *getMemU32Ptr(0x852978, 8);
		LABEL_82:
			if (v42 || v43) {
				v47 = *((uint32_t*)v3 + 5) - *((uint32_t*)v3 + 10);
				if (!v47) {
					v47 = 1;
				}
				v48 = nox_double2int(sqrt((double)(v42 * v42 + v43 * v43))) / v47;
				v30 = a1a.field_0;
				v42 = v48;
				v46 = *getMemU32Ptr(0x852978, 8);
			}
			if (!v46) {
				goto LABEL_123;
			}
			if (v54) {
				LOBYTE(v49) = -128;
				v62 = v49;
				goto LABEL_B;
			}
			if (!(v53 || !nox_client_drawable_testBuff_4356C0(v46, 21))) {
				nox_xxx_draw_434600(1);
				nox_draw_setColorMultAndIntensity_433E40(dword_8531A0_2572);
				v62 = -1;
				nox_client_drawEnableAlpha_434560(1);
				nox_client_drawSetAlpha_434580(v62);
				goto LABEL_A;
			}
		LABEL_123:
			if (v42 < 8) {
				v49 = (v42 << 7) / 8;
				v62 = v49;
				if (!(uint8_t)v49) {
					LOBYTE(v49) = 1;
					v62 = v49;
				}
			} else {
				LOBYTE(v49) = -128;
				v62 = v49;
			}
		LABEL_B:
			if (v53 && (unsigned char)v49 <= 1u) {
				if ((v50 = *((uint32_t*)v3 + 28), v50 & 2) && (*((uint32_t*)v3 + 69) == 8) ||
					(v50 & 4) && !*((uint32_t*)v3 + 69)) {
					nox_xxx_draw_434600(1);
					nox_draw_setColorMultAndIntensity_433E40(dword_8531A0_2572);
					v62 = -128;
				}
			}
			nox_client_drawEnableAlpha_434560(1);
			nox_client_drawSetAlpha_434580(v62);
		}
	}
LABEL_A:
	if (!(v3[112] & 4) && nox_client_drawable_testBuff_4356C0((int)v3, 23) && !nox_common_gameFlags_check_40A5C0(2048)) {
		nox_xxx_draw_434600(1);
		if ((unsigned char)gameFrame() & 1) {
			nox_draw_setColorMultAndIntensity_433E40(nox_color_white_2523948);
		} else {
			nox_draw_setColorMultAndIntensity_433E40(nox_color_blue_2650684);
		}
	}
	if (!nox_client_drawable_testBuff_4356C0((int)v3, 23) && nox_client_drawable_testBuff_4356C0((int)v3, 11)) {
		nox_xxx_draw_434600(1);
		nox_draw_setColorMultAndIntensity_433E40(*getMemIntPtr(0x85B3FC, 956));
	}
	if (a2b) {
		nox_xxx_wndDraw_49F7F0();
		sub_49F7C0_def();
	} else {
		sub_47D370(v30);
	}
	nox_client_drawImageAt_47D2C0(a3, v59a, v59b);
	sub_4345F0(0);
	nox_client_drawEnableAlpha_434560(0);
	nox_xxx_draw_434600(0);
	if (a2b) {
		sub_49F860();
	}
	*((uint16_t*)v3 + 1) = 1;
	LOWORD(v4) = *getMemU16Ptr(0x973F18, 88);
	*((uint16_t*)v3 + 2) = *getMemU16Ptr(0x973F18, 88);
	*((uint16_t*)v3 + 3) = *getMemU16Ptr(0x973F18, 76);
	*((uint32_t*)v3 + 2) = a3;
}
// 4C4AD0: variable 'v35' is possibly undefined
// 4C4AD0: variable 'v34' is possibly undefined

//----- (004C5060) --------------------------------------------------------
int sub_498C20(int2* a1, int2* a2, int a3);
int sub_4C5060(nox_draw_viewport_t* a1p) {
	uint32_t* a1 = a1p;
	int result;         // eax
	unsigned short* v2; // ebp
	int v3;             // esi
	int v4;             // edi
	int v5;             // ebx
	int v6;             // ecx
	int v7;             // edi
	int v8;             // esi
	int v10;            // [esp+0h] [ebp-24h]
	int2 a1a;           // [esp+4h] [ebp-20h]
	int2 v12;           // [esp+Ch] [ebp-18h]
	int2 a2;            // [esp+14h] [ebp-10h]
	int2 v14;           // [esp+1Ch] [ebp-8h]

	result = *getMemU32Ptr(0x852978, 8);
	if (*getMemU32Ptr(0x852978, 8)) {
		result = dword_5d4594_1321800;
		v10 = 0;
		if (dword_5d4594_1321800 > 0) {
			v2 = getMemU16Ptr(0x5D4594, 1321540);
			do {
				v3 = *a1 + *v2 - a1[4];
				v4 = a1[1] + v2[1] - a1[5];
				v5 = sub_4992B0(v3, v4);
				v6 = v2[3] - v2[1];
				if (v3 <= 0 || v3 >= a1[8] - 1 || v4 <= 0 || v4 >= a1[9] - 1) {
					v5 = 0;
				}
				v14.field_0 = v3 + v2[2] - *v2;
				v14.field_4 = v4 + v6;
				v12.field_0 = v3;
				v12.field_4 = v4;
				v7 = sub_498C20(&v12, &v14, (int)a1);
				if (v7) {
					v8 = 0;
					for (a1a = v12; v8 < v7; v5 = 1 - v5) {
						*(nox_point*)&a2 = sub_499290(v8);
						if (v5) {
							sub_4C51D0(&a1a, &a2);
						}
						a1a = a2;
						++v8;
					}
					if (v5) {
						sub_4C51D0(&a1a, &v14);
					}
				} else if (v5) {
					sub_4C51D0(&v12, &v14);
				}
				result = v10 + 1;
				v2 += 4;
				++v10;
			} while (v10 < *(int*)&dword_5d4594_1321800);
		}
	}
	return result;
}
// 4C5151: variable 'v9' is possibly undefined

//----- (004C51D0) --------------------------------------------------------
int sub_4C51D0(int2* a1, int2* a2) {
	int v2;  // esi
	int v3;  // edi
	int v4;  // ebx
	int v5;  // ebp
	int v6;  // esi
	int v7;  // ecx
	int v8;  // eax
	int v9;  // ebx
	int v11; // ebp

	v2 = a1->field_4;
	v3 = a1->field_0;
	v4 = a2->field_0 - a1->field_0;
	v5 = a2->field_4 - v2;
	nox_client_drawSetColor_434460(*getMemIntPtr(0x5D4594, 1321532));
	nox_client_drawEnableAlpha_434560(1);
	nox_client_drawAddPoint_49F500(v3, v2);
	nox_xxx_rasterPointRel_49F570(v4, v5);
	nox_client_drawLineFromPoints_49E4B0();
	nox_client_drawEnableAlpha_434560(0);
	v6 = v2 - 22;
	nox_client_drawSetColor_434460(*getMemIntPtr(0x5D4594, 1321536));
	nox_client_drawAddPoint_49F500(v3, v6);
	nox_xxx_rasterPointRel_49F570(v4, v5);
	nox_client_drawLineFromPoints_49E4B0();
	nox_client_drawSetColor_434460(*getMemIntPtr(0x5D4594, 1321796));
	v7 = v4;
	if (v4 < 0) {
		v7 = -v4;
	}
	v8 = v5;
	if (v5 < 0) {
		v8 = -v5;
	}
	if (v7 <= v8) {
		nox_client_drawAddPoint_49F500(v3 - 1, v6);
		v11 = v6 + v5;
		nox_client_drawAddPoint_49F500(v4 + v3 - 1, v11);
		nox_client_drawLineFromPoints_49E4B0();
		nox_client_drawAddPoint_49F500(v3 + 1, v6);
		nox_client_drawAddPoint_49F500(v4 + v3 + 1, v11);
	} else {
		nox_client_drawAddPoint_49F500(v3, v6 - 1);
		v9 = v3 + v4;
		nox_client_drawAddPoint_49F500(v9, v6 + v5 - 1);
		nox_client_drawLineFromPoints_49E4B0();
		nox_client_drawAddPoint_49F500(v3, v6 + 1);
		nox_client_drawAddPoint_49F500(v9, v6 + v5 + 1);
	}
	return nox_client_drawLineFromPoints_49E4B0();
}

//----- (004CA540) --------------------------------------------------------
int nox_xxx_sprite_4CA540(uint32_t* a1, int a2) {
	uint32_t* v2; // esi
	double v3;    // st7
	double v4;    // st6
	double v5;    // st5
	double v6;    // st4
	int v7;       // eax
	int v8;       // edi
	int v9;       // eax
	float v11;    // [esp+0h] [ebp-14h]
	float v12;    // [esp+0h] [ebp-14h]
	float v13;    // [esp+10h] [ebp-4h]
	float v14;    // [esp+1Ch] [ebp+8h]

	v2 = (uint32_t*)a2;
	v3 = 0.0;
	v4 = *(float*)(a2 + 468);
	v5 = *(float*)(a2 + 472);
	v6 = 0.0;
	v7 = gameFrame() - *(uint32_t*)(a2 + 316) + 1;
	do {
		--v7;
		v13 = -(v5 * *(float*)(a2 + 476));
		v4 = v4 - v4 * *(float*)(a2 + 476);
		v5 = v5 + v13;
		v3 = v3 + v4;
		v6 = v6 + v5;
	} while (v7);
	v14 = v6;
	v11 = (double)(int)v2[81] + v3;
	v8 = nox_float2int(v11);
	v12 = (double)(int)v2[82] + v14;
	v9 = nox_float2int(v12);
	if (v8 > 0 && v9 > 0 && v8 < 5888 && v9 < 5888) {
		nox_xxx_updateSpritePosition_49AA90(v2, v8, v9);
		if (sub_4992B0(*a1 + v2[3] - a1[4], v2[4] + a1[1] - a1[5])) {
			return 1;
		}
	}
	nox_xxx_spriteDeleteStatic_45A4E0_drawable((int)v2);
	return 0;
}

//----- (004CAF10) --------------------------------------------------------
nox_window* nox_gui_newProgressBar_4CAF10(int a1, int a2, int a3, int a4, int a5, int a6, uint32_t* a7) {
	int v7;       // eax
	uint32_t* v8; // esi

	v7 = a7[2];
	if (!(v7 & 0x1000)) {
		return 0;
	}
	v8 = nox_window_new(a1, a2 & 0xFFFFFFF7, a3, a4, a5, a6, sub_4CAF80);
	sub_4CAFB0((int)v8);
	if (v8) {
		if (!a7[4]) {
			a7[4] = v8;
		}
		nox_gui_windowCopyDrawData_46AF80((int)v8, a7);
	}
	return v8;
}

//----- (004CAFF0) --------------------------------------------------------
int sub_4CAFF0(uint32_t* a1, uint32_t* a2) {
	int v2;          // ecx
	int v3;          // ebp
	int v4;          // edi
	int v5;          // edi
	int v6;          // edi
	int v7;          // ebp
	int xLeft;       // [esp+10h] [ebp-98h]
	int yTop;        // [esp+14h] [ebp-94h]
	int v11;         // [esp+18h] [ebp-90h]
	int v12;         // [esp+1Ch] [ebp-8Ch]
	int v13;         // [esp+20h] [ebp-88h]
	int v14;         // [esp+24h] [ebp-84h]
	wchar2_t v15[64]; // [esp+28h] [ebp-80h]

	v2 = a2[17];
	v3 = a2[9];
	v14 = a2[7];
	v4 = a2[5];
	v11 = v2;
	nox_client_wndGetPosition_46AA60(a1, &xLeft, &yTop);
	if (v4 != 0x80000000) {
		nox_client_drawSetColor_434460(v4);
		nox_client_drawRectFilledOpaque_49CE30(xLeft, yTop, a1[2], a1[3]);
	}
	if (v3 != 0x80000000) {
		v5 = a1[2] * a1[8] / 100;
		nox_client_drawSetColor_434460(v3);
		nox_client_drawRectFilledOpaque_49CE30(xLeft, yTop, v5, a1[3]);
	}
	if (v11 != 0x80000000) {
		if ((a1[1] & 0x2000) == 0x2000) {
			nox_draw_enableTextSmoothing_43F670(1);
		}
		nox_swprintf(v15, L"%i%%", a1[8]);
		nox_xxx_drawGetStringSize_43F840(a2[50], v15, &v13, &v12, 64);
		v6 = xLeft + a1[2] / 2 - v13 / 2;
		v7 = a1[3] / 2 - v12 / 2 + yTop + 1;
		nox_xxx_drawSetTextColor_434390(v11);
		nox_xxx_drawStringWrap_43FAF0(a2[50], v15, v6, v7, a1[2], 0);
		nox_draw_enableTextSmoothing_43F670(0);
	}
	if (v14 != 0x80000000) {
		nox_client_drawSetColor_434460(v14);
		nox_client_drawBorderLines_49CC70(xLeft, yTop, a1[2], a1[3]);
	}
	return 1;
}

//----- (004CB880) --------------------------------------------------------
int sub_4CB880() {
	int result;    // eax
	uint32_t** v1; // eax
	uint32_t* v2;  // esi
	uint32_t* v3;  // esi
	int v4;        // esi
	int v5;        // edi
	uint32_t* v6;  // eax
	int v7;        // eax
	uint32_t* v8;  // eax
	uint32_t* v9;  // eax

	nox_game_addStateCode_43BDD0(900);
	result = nox_new_window_from_file("InputCfg.wnd", sub_4CBE70);
	dword_5d4594_1522604 = result;
	if (result) {
		nox_xxx_wndSetWindowProc_46B300(result, sub_4A18E0);
		result = nox_gui_makeAnimation_43C5B0(*(uint32_t**)&dword_5d4594_1522604, 0, 0, 0, -480, 0, 20, 0, -40);
		nox_wnd_xxx_1522608 = result;
		if (result) {
			nox_wnd_xxx_1522608->field_0 = 900;
			nox_wnd_xxx_1522608->field_12 = sub_4CBB70;
			nox_wnd_xxx_1522608->fnc_done_out = sub_4CBBB0;
			dword_5d4594_1522616 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1522604, 910);
			dword_5d4594_1522620 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1522604, 911);
			dword_5d4594_1522624 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1522604, 912);
			dword_5d4594_1522628 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1522604, 913);
			result = dword_5d4594_1522616;
			if (dword_5d4594_1522616) {
				v1 = *(uint32_t***)((uint32_t)dword_5d4594_1522616 + 32);
				*v1[7] = 921;
				*v1[8] = 922;
				*v1[9] = 920;
				nox_xxx_wndSetProc_46B2C0(*(int*)&dword_5d4594_1522616, sub_4CBF60);
				sub_46B120(*(uint32_t**)&dword_5d4594_1522620, *(int*)&dword_5d4594_1522616);
				sub_46B120(*(uint32_t**)&dword_5d4594_1522624, *(int*)&dword_5d4594_1522616);
				sub_46B120(*(uint32_t**)&dword_5d4594_1522628, *(int*)&dword_5d4594_1522616);
				nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_1522624, sub_4CC140);
				nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_1522628, sub_4CC140);
				v2 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1522604, 921);
				nox_window_call_field_94(*(int*)&dword_5d4594_1522620, 16408, (int)v2, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_1522624, 16408, (int)v2, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_1522628, 16408, (int)v2, 0);
				v3 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1522604, 922);
				nox_window_call_field_94(*(int*)&dword_5d4594_1522620, 16409, (int)v3, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_1522624, 16409, (int)v3, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_1522628, 16409, (int)v3, 0);
				sub_4CBBF0();
				v4 = 971;
				v5 = sub_47DBC0() + 971;
				if (v5 > 971) {
					do {
						v6 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1522604, v4);
						nox_xxx_wnd_46ABB0((int)v6, 1);
						++v4;
					} while (v4 < v5);
				}
				v7 = nox_client_mousePriKey_430AF0();
				v8 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1522604, v7 + 971);
				nox_window_call_field_94((int)v8, 16392, 1, 0);
				dword_5d4594_1522612 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1522604, 980);
				sub_46B120(*(uint32_t**)&dword_5d4594_1522612, 0);
				nox_xxx_wndSetProc_46B2C0(*(int*)&dword_5d4594_1522612, sub_4CBE70);
				nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_1522612, sub_4CC170);
				nox_window_set_hidden(*(int*)&dword_5d4594_1522612, 1);
				v9 = nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&dword_5d4594_1522612, 981);
				sub_46AEE0((int)v9, (int)getMemAt(0x5D4594, 1522636));
				result = 1;
			}
		}
	}
	return result;
}
// 4A18E0: using guessed type int  sub_4A18E0(int, int, int, int);

//----- (004CBB70) --------------------------------------------------------
int sub_4CBB70() {
	sub_4CBD30();
	nox_common_writecfgfile("nox.cfg");
	nox_wnd_xxx_1522608->state = NOX_GUI_ANIM_OUT;
	sub_43BE40(2);
	nox_xxx_clientPlaySoundSpecial_452D80(923, 100);
	return 1;
}

//----- (004CC140) --------------------------------------------------------
int sub_4CC140(uint32_t* a1, unsigned int a2, unsigned int a3, int a4) {
	if (a2 < 0x13 || a2 > 0x14) {
		return nox_xxx_wndListboxProcWithoutData10_4A28E0(a1, a2, a3, a4);
	} else {
		return 0;
	}
}

//----- (004CC170) --------------------------------------------------------
int sub_4CC170(int a1, int a2, char* a3, int a4) {
	switch (a2) {
	case 6:
	case 7:
		sub_4CC3C0(0x10000);
		nox_xxx_windowFocus_46B500(0);
		nox_xxx_wnd_46C6E0(*(int*)&dword_5d4594_1522612);
		nox_window_set_hidden(*(int*)&dword_5d4594_1522612, 1);
		return 1;
	case 10:
	case 11:
		sub_4CC3C0(0x10002);
		nox_xxx_windowFocus_46B500(0);
		nox_xxx_wnd_46C6E0(*(int*)&dword_5d4594_1522612);
		nox_window_set_hidden(*(int*)&dword_5d4594_1522612, 1);
		return 1;
	case 14:
	case 15:
		sub_4CC3C0(0x10001);
		nox_xxx_windowFocus_46B500(0);
		nox_xxx_wnd_46C6E0(*(int*)&dword_5d4594_1522612);
		nox_window_set_hidden(*(int*)&dword_5d4594_1522612, 1);
		return 1;
	case 19:
		sub_4CC3C0(0x10003);
		nox_xxx_windowFocus_46B500(0);
		nox_xxx_wnd_46C6E0(*(int*)&dword_5d4594_1522612);
		nox_window_set_hidden(*(int*)&dword_5d4594_1522612, 1);
		return 1;
	case 20:
		sub_4CC3C0(0x10004);
		nox_xxx_windowFocus_46B500(0);
		nox_xxx_wnd_46C6E0(*(int*)&dword_5d4594_1522612);
		nox_window_set_hidden(*(int*)&dword_5d4594_1522612, 1);
		return 1;
	case 21:
		if (a3 == (char*)1) {
			if (a4 == 2) {
				nox_xxx_windowFocus_46B500(0);
				nox_xxx_wnd_46C6E0(*(int*)&dword_5d4594_1522612);
				nox_window_set_hidden(*(int*)&dword_5d4594_1522612, 1);
				if (dword_5d4594_1522632) {
					nox_window_call_field_94(*(int*)&dword_5d4594_1522632, 16403, -1, 0);
				}
			}
			return 1;
		} else if (a4 == 1 && sub_4CC280(a3)) {
			sub_4CC3C0(0x10000);
			nox_xxx_windowFocus_46B500(0);
			nox_xxx_wnd_46C6E0(*(int*)&dword_5d4594_1522612);
			nox_window_set_hidden(*(int*)&dword_5d4594_1522612, 1);
			return 1;
		} else {
			return 0;
		}
	default:
		return 0;
	}
}

//----- (004CC280) --------------------------------------------------------
int sub_4CC280(unsigned int a1) {
	const wchar2_t* v6 = nox_xxx_keybind_titleByKeyZero_42EA00(a1);
	if (!v6) {
		return 0;
	}
	if (!dword_5d4594_1522632) {
		return 1;
	}
	int v7 = 0;
	int v8 = *(uint32_t*)((uint32_t)dword_5d4594_1522624 + 32);
	if (*(uint16_t*)(v8 + 44) > 0) {
		do {
			const wchar2_t* v9 = (const wchar2_t*)nox_window_call_field_94(*(int*)&dword_5d4594_1522624, 16406, v7, 0);
			if (!nox_wcscmp(v9, v6)) {
				nox_window_call_field_94(*(int*)&dword_5d4594_1522624, 16407, (int)getMemAt(0x587000, 187824), v7);
			}
			++v7;
		} while (v7 < *(short*)(v8 + 44));
	}
	int v10 = 0;
	int v11 = *(uint32_t*)((uint32_t)dword_5d4594_1522628 + 32);
	if (*(uint16_t*)(v11 + 44) > 0) {
		do {
			const wchar2_t* v12 = (const wchar2_t*)nox_window_call_field_94(*(int*)&dword_5d4594_1522628, 16406, v10, 0);
			if (!nox_wcscmp(v12, v6)) {
				nox_window_call_field_94(*(int*)&dword_5d4594_1522628, 16407, (int)getMemAt(0x587000, 187828), v10);
			}
			++v10;
		} while (v10 < *(short*)(v11 + 44));
	}
	nox_window_call_field_94(*(int*)&dword_5d4594_1522632, 16407, (int)v6,
							 *(uint32_t*)(*(uint32_t*)(dword_5d4594_1522632 + 32) + 48));
	nox_window_call_field_94(*(int*)&dword_5d4594_1522632, 16403, -1, 0);
	dword_5d4594_1522632 = 0;
	return 1;
}

//----- (004CC3C0) --------------------------------------------------------
int sub_4CC3C0(unsigned int a1) {
	char* v1;          // edi
	int v2;            // esi
	int v3;            // ebx
	const wchar2_t* v4; // eax
	int v5;            // esi
	int v6;            // ebx
	const wchar2_t* v7; // eax

	v1 = nox_xxx_keybind_titleByKey_42EA00(a1);
	if (!dword_5d4594_1522632) {
		return 1;
	}
	v2 = 0;
	v3 = *(uint32_t*)((uint32_t)dword_5d4594_1522624 + 32);
	if (*(uint16_t*)(v3 + 44) > 0) {
		do {
			v4 = (const wchar2_t*)nox_window_call_field_94(*(int*)&dword_5d4594_1522624, 16406, v2, 0);
			if (!nox_wcscmp(v4, (const wchar2_t*)v1)) {
				nox_window_call_field_94(*(int*)&dword_5d4594_1522624, 16407, (int)getMemAt(0x587000, 187832), v2);
			}
			++v2;
		} while (v2 < *(short*)(v3 + 44));
	}
	v5 = 0;
	v6 = *(uint32_t*)((uint32_t)dword_5d4594_1522628 + 32);
	if (*(uint16_t*)(v6 + 44) > 0) {
		do {
			v7 = (const wchar2_t*)nox_window_call_field_94(*(int*)&dword_5d4594_1522628, 16406, v5, 0);
			if (!nox_wcscmp(v7, (const wchar2_t*)v1)) {
				nox_window_call_field_94(*(int*)&dword_5d4594_1522628, 16407, (int)getMemAt(0x587000, 187836), v5);
			}
			++v5;
		} while (v5 < *(short*)(v6 + 44));
	}
	nox_window_call_field_94(*(int*)&dword_5d4594_1522632, 16407, (int)v1,
							 *(uint32_t*)(*(uint32_t*)(dword_5d4594_1522632 + 32) + 48));
	nox_window_call_field_94(*(int*)&dword_5d4594_1522632, 16403, -1, 0);
	dword_5d4594_1522632 = 0;
	return 1;
}

//----- (004CCD00) --------------------------------------------------------
int sub_4CCD00(int a1, int a2) {
	unsigned int i; // ecx

	for (i = *(uint32_t*)(a2 + 432); i < gameFrame(); ++i) {
		if (*(float*)(a2 + 436) > 0.0) {
			*(float*)(a2 + 436) = *(float*)(a2 + 440) + *(float*)(a2 + 436);
			*(float*)(a2 + 440) = *(float*)(a2 + 440) - 1.0;
		}
		if (*(float*)(a2 + 436) <= 0.0) {
			*(uint32_t*)(a2 + 436) = 0;
			*(uint32_t*)(a2 + 440) = 0;
		}
	}
	*(uint16_t*)(a2 + 104) = (long long)*(float*)(a2 + 436);
	*(uint8_t*)(a2 + 296) = (long long)*(float*)(a2 + 440);
	*(uint32_t*)(a2 + 432) = gameFrame();
	return 1;
}

//----- (004CCDB0) --------------------------------------------------------
int nox_xxx_updDrawFist_4CCDB0(int a1, int a2) {
	unsigned int i; // edx
	double v3;      // st7
	double v4;      // st7
	double v5;      // st7

	for (i = *(uint32_t*)(a2 + 432); i < gameFrame(); ++i) {
		v3 = *(float*)(a2 + 436) + *(float*)(a2 + 440);
		*(float*)(a2 + 436) = v3;
		if (v3 >= 0.0) {
			*(float*)(a2 + 440) = *(float*)(a2 + 440) - 0.5;
		} else {
			v4 = -*(float*)(a2 + 440) * *(float*)(a2 + 444);
			*(uint32_t*)(a2 + 436) = 0;
			v5 = v4 * 0.1;
			*(float*)(a2 + 440) = v5;
			if (v5 < 2.0) {
				*(uint32_t*)(a2 + 436) = 0;
				*(uint32_t*)(a2 + 440) = 0;
			}
		}
	}
	*(uint16_t*)(a2 + 104) = (long long)*(float*)(a2 + 436);
	*(uint8_t*)(a2 + 296) = (long long)*(float*)(a2 + 440);
	*(uint32_t*)(a2 + 432) = gameFrame();
	return 1;
}

//----- (004CCE70) --------------------------------------------------------
int sub_4CCE70(int a1, uint32_t* a2) {
	if (!a2[120] && !nox_xxx_checkGameFlagPause_413A50()) {
		sub_4CCEA0(a2, 5);
	}
	return 1;
}

//----- (004CD090) --------------------------------------------------------
int sub_4CD090(int a1, uint32_t* a2) {
	if (!a2[120] && !nox_xxx_checkGameFlagPause_413A50()) {
		sub_4CCEA0(a2, 4);
	}
	return 1;
}

//----- (004CD0C0) --------------------------------------------------------
int sub_4CD0C0(int a1, uint32_t* a2) {
	if (!a2[120] && !nox_xxx_checkGameFlagPause_413A50()) {
		sub_4CCEA0(a2, 3);
	}
	return 1;
}

//----- (004CD0F0) --------------------------------------------------------
int sub_4CD0F0(int a1, uint32_t* a2) {
	if (!a2[120] && !nox_xxx_checkGameFlagPause_413A50()) {
		sub_4CCEA0(a2, 2);
	}
	return 1;
}

//----- (004CD120) --------------------------------------------------------
int sub_4CD120(int a1, uint32_t* a2) {
	if (!a2[120] && !nox_xxx_checkGameFlagPause_413A50()) {
		sub_4CCEA0(a2, 1);
	}
	return 1;
}

// 4CD249: variable 'v11' is possibly undefined
// 4CD25A: variable 'v13' is possibly undefined
// 4CD27E: variable 'v15' is possibly undefined
// 4CD28F: variable 'v16' is possibly undefined

// 4CD516: variable 'v5' is possibly undefined
// 4CD527: variable 'v7' is possibly undefined
// 4CD54B: variable 'v9' is possibly undefined
// 4CD55C: variable 'v11' is possibly undefined
