// For inet_addr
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
#include "common__net_list.h"
#include "common__system__settings.h"
#include "common__system__team.h"
#include "common__crypt.h"

#include "client__drawable__drawable.h"
#include "client__gui__gamewin__gamewin.h"
#include "client__gui__guiggovr.h"
#include "client__gui__guiquit.h"
#include "client__gui__window.h"
#include "client__shell__noxworld.h"
#include "client__shell__selchar.h"
#include "client__system__ctrlevnt.h"
#include "client__video__draw_common.h"

#include "client__draw__partscrn.h"
#include "client__gui__guicon.h"

#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME5_2.h"
#include "client__draw__fx.h"
#include "client__gui__guiinv.h"
#include "client__gui__guimeter.h"
#include "client__gui__guishop.h"
#include "client__gui__guispell.h"
#include "client__gui__servopts__guiserv.h"
#include "client__gui__window.h"
#include "client__io__win95__focus.h"
#include "client__shell__optsback.h"
#include "client__system__ctrlevnt.h"
#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__binfile.h"
#include "common__log.h"
#include "common__magic__speltree.h"
#include "defs.h"
#include "input.h"
#include "input_common.h"
#include "operators.h"
#include "server__script__builtin.h"
#include "server__script__script.h"

#include <time.h>

extern uint32_t nox_xxx_useAudio_587000_80772;
extern uint32_t dword_5d4594_811904;
extern uint32_t dword_5d4594_805820;
extern uint32_t dword_5d4594_741648;
extern uint32_t dword_5d4594_815052;
extern uint32_t dword_5d4594_741652;
extern uint32_t dword_5d4594_3807116;
extern uint32_t dword_5d4594_3807152;
extern uint32_t dword_5d4594_3807136;
extern uint32_t dword_5d4594_814548;
extern uint32_t dword_5d4594_3807140;
extern uint32_t nox_client_connError_814552;
extern uint32_t dword_5d4594_815056;
extern uint32_t dword_5d4594_741356;
extern uint32_t dword_5d4594_741332;
extern uint32_t dword_5d4594_741364;
extern nox_gui_animation* nox_wnd_xxx_815040;
extern uint32_t dword_587000_87408;
extern uint32_t dword_5d4594_528252;
extern void* nox_alloc_screenParticles_806044;
extern uint32_t dword_5d4594_815044;
extern uint32_t nox_wol_server_result_cnt_815088;
extern uint32_t dword_5d4594_528256;
extern uint32_t dword_5d4594_815032;
extern uint32_t dword_5d4594_815020;
extern uint32_t dword_5d4594_815024;
extern uint32_t dword_5d4594_815028;
extern uint32_t dword_5d4594_814984;
extern uint32_t dword_5d4594_815016;
extern uint32_t nox_game_createOrJoin_815048;
extern uint32_t dword_587000_87412;
extern uint32_t dword_5d4594_815000;
extern uint32_t nox_wol_wnd_gameList_815012;
extern nox_window* dword_5d4594_815004;
extern nox_window* nox_wol_wnd_world_814980;
extern uint32_t nox_color_white_2523948;
extern uint32_t dword_8531A0_2576;

int nox_win_width = 0;
int nox_win_height = 0;


obj_5D4594_754088_t* ptr_5D4594_754088 = 0;
int ptr_5D4594_754088_cnt = 0;

obj_5D4594_754088_t* ptr_5D4594_754092 = 0;
int ptr_5D4594_754092_cnt = 0;


nox_screenParticle* nox_screenParticles_head = 0;
nox_screenParticle* dword_5d4594_806052 = 0;

void* dword_5d4594_814624 = 0;

void* dword_5d4594_805984 = 0;

//----- (0042AC50) --------------------------------------------------------
uint8_t* sub_42AC50(uint8_t* a1, size_t* a2) {
	size_t* v2;        // esi
	void* v3;          // ebp
	size_t v4;         // ecx
	uint8_t* v5;       // edi
	uint8_t* result;   // eax
	time_t v7;         // eax
	int v8;            // ebx
	u_long v9;         // eax
	time_t v10;        // eax
	unsigned char v11; // al
	int v12;           // ebp
	int v13;           // ecx
	uint8_t* v14;      // edx
	int v15;           // ebx
	char v16;          // al
	int v17;           // [esp-Ch] [ebp-28h]
	void* v18;         // [esp-8h] [ebp-24h]
	time_t v19;        // [esp+Ch] [ebp-10h]
	void* lpMem;       // [esp+10h] [ebp-Ch]
	int v21;           // [esp+14h] [ebp-8h]
	u_long v22;        // [esp+18h] [ebp-4h]
	float v23;         // [esp+24h] [ebp+8h]
	unsigned char v24; // [esp+24h] [ebp+8h]

	v2 = a2;
	v19 = 0;
	v3 = calloc(1, *a2);
	v4 = *a2 + 5;
	lpMem = v3;
	v5 = calloc(1, v4);
	if ((int)*a2 >= 15) {
		v7 = time(0);
		v8 = v7;
		if (v7 > 0) {
			v8 = -v7;
		}
		v9 = htonl(v8);
		v17 = *a2;
		v22 = v9;
		sub_42ABF0((int)v3, v17, v8);
		v10 = time(0);
		v19 = v10;
		if (v10 > 0) {
			v19 = -v10;
		}
		if ((int)*a2 >= 241) {
			v23 = 241.0;
		} else {
			v23 = (double)(int)(*a2 - 14);
		}
		v11 = (unsigned long long)(long long)(sub_42AAA0(&v19) * v23) + 10;
		v12 = 0;
		v13 = 0;
		v24 = v11;
		if ((int)*v2 > 0) {
			v21 = v11;
			v14 = a1;
			v15 = (uint8_t*)lpMem - a1;
			while (1) {
				if (v13 == 5) {
					v5[5] = v11;
					v13 = 6;
				}
				if (v13 == v21) {
					*(uint32_t*)&v5[v13] = v22;
					v13 += 4;
				}
				v16 = *v14 ^ v14[v15];
				++v13;
				++v12;
				++v14;
				v5[v13 - 1] = v16;
				if (v12 >= (int)*v2) {
					break;
				}
				v11 = v24;
			}
		}
		v18 = lpMem;
		*v2 += 5;
		free(v18);
		result = v5;
	} else {
		*a2 = -2;
		free(v3);
		free(v5);
		result = 0;
	}
	return result;
}

//----- (0042ADA0) --------------------------------------------------------
uint16_t* sub_42ADA0(int a1, int a2, short a3, unsigned int* a4) {
	int v4;                   // esi
	int v5;                   // edi
	nox_packet_field_t* v6;   // eax
	nox_packet_field_t* v7;   // eax
	int v8;                   // edi
	nox_packet_field_t* v9;   // eax
	nox_packet_field_t* v10;  // eax
	int v11;                  // edi
	nox_packet_field_t* v12;  // eax
	nox_packet_field_t* v13;  // eax
	int v14;                  // edi
	nox_packet_field_t* v15;  // eax
	nox_packet_field_t* v16;  // eax
	nox_packet_field_t* v17;  // eax
	nox_packet_field_t* v18;  // eax
	int v19;                  // edi
	nox_packet_field_t* v20;  // eax
	nox_packet_field_t* v21;  // eax
	int v22;                  // edi
	nox_packet_field_t* v23;  // eax
	nox_packet_field_t* v24;  // eax
	nox_packet_field_t* v25;  // eax
	nox_packet_field_t* v26;  // eax
	int v27;                  // edi
	nox_packet_field_t* v28;  // eax
	nox_packet_field_t* v29;  // eax
	int v30;                  // edi
	nox_packet_field_t* v31;  // eax
	nox_packet_field_t* v32;  // eax
	int v33;                  // edi
	nox_packet_field_t* v34;  // eax
	nox_packet_field_t* v35;  // eax
	int v36;                  // edi
	nox_packet_field_t* v37;  // eax
	nox_packet_field_t* v38;  // eax
	nox_packet_field_t* v39;  // eax
	nox_packet_field_t* v40;  // eax
	nox_packet_field_t* v41;  // eax
	nox_packet_field_t* v42;  // eax
	nox_packet_field_t* v43;  // eax
	nox_packet_field_t* v44;  // eax
	nox_packet_field_t* v45;  // eax
	nox_packet_field_t* v46;  // eax
	nox_packet_field_t* v47;  // eax
	nox_packet_field_t* v48;  // eax
	int v49;                  // edi
	nox_packet_field_t* v50;  // eax
	nox_packet_field_t* v51;  // eax
	int v52;                  // edi
	nox_packet_field_t* v53;  // eax
	nox_packet_field_t* v54;  // eax
	int v55;                  // edi
	nox_packet_field_t* v56;  // eax
	nox_packet_field_t* v57;  // eax
	int v58;                  // edi
	nox_packet_field_t* v59;  // eax
	nox_packet_field_t* v60;  // eax
	nox_packet_field_t* v61;  // eax
	nox_packet_field_t* v62;  // eax
	nox_packet_field_t* v63;  // eax
	nox_packet_field_t* v64;  // eax
	nox_packet_field_t* v65;  // eax
	nox_packet_field_t* v66;  // eax
	int v67;                  // edi
	nox_packet_field_t* v68;  // eax
	nox_packet_field_t* v69;  // eax
	int v70;                  // edi
	nox_packet_field_t* v71;  // eax
	nox_packet_field_t* v72;  // eax
	nox_packet_field_t* v73;  // eax
	nox_packet_field_t* v74;  // eax
	nox_packet_field_t* v75;  // eax
	nox_packet_field_t* v76;  // eax
	nox_packet_field_t* v77;  // eax
	nox_packet_field_t* v78;  // eax
	nox_packet_field_t* v79;  // eax
	nox_packet_field_t* v80;  // eax
	nox_packet_field_t* v81;  // eax
	nox_packet_field_t* v82;  // eax
	int v83;                  // eax
	char v84;                 // di
	nox_packet_field_t* v85;  // eax
	nox_packet_field_t* v86;  // eax
	nox_packet_field_t* v87;  // eax
	nox_packet_field_t* v88;  // eax
	short v89;                // di
	nox_packet_field_t* v90;  // eax
	nox_packet_field_t* v91;  // eax
	int v92;                  // eax
	const char* v93;          // edi
	nox_packet_field_t* v94;  // eax
	nox_packet_field_t* v95;  // eax
	int v96;                  // edi
	nox_packet_field_t* v97;  // eax
	nox_packet_field_t* v98;  // eax
	int v99;                  // edi
	nox_packet_field_t* v100; // eax
	nox_packet_field_t* v101; // eax
	nox_packet_field_t* v102; // eax
	nox_packet_field_t* v103; // eax
	nox_packet_field_t* v104; // eax
	nox_packet_field_t* v105; // eax
	int v106;                 // edi
	nox_packet_field_t* v107; // eax
	nox_packet_field_t* v108; // eax
	nox_packet_field_t* v109; // eax
	nox_packet_field_t* v110; // eax
	const void* v111;         // esi
	nox_packet_field_t* v112; // eax
	nox_packet_field_t* v113; // eax
	int v114;                 // eax
	uint16_t* v115;           // esi
	char v117;                // [esp+Ch] [ebp-10h]
	nox_packet_t v118;        // [esp+10h] [ebp-Ch]
	char v119;                // [esp+20h] [ebp+4h]
	char v120;                // [esp+20h] [ebp+4h]
	char v121;                // [esp+20h] [ebp+4h]
	char v122;                // [esp+20h] [ebp+4h]
	char v123;                // [esp+20h] [ebp+4h]
	char v124;                // [esp+20h] [ebp+4h]
	char v125;                // [esp+20h] [ebp+4h]
	char v126;                // [esp+20h] [ebp+4h]
	char v127;                // [esp+20h] [ebp+4h]
	char v128;                // [esp+20h] [ebp+4h]
	char v129;                // [esp+24h] [ebp+8h]

	v4 = a1;
	v5 = *(uint32_t*)(a1 + 8);
	v118.size = 0;
	v118.id = 0;
	v118.head = 0;
	v6 = calloc(1, sizeof(nox_packet_field_t));
	if (v6) {
		v7 = sub_42C8B0(v6, "MXPL", v5);
	} else {
		v7 = 0;
	}
	sub_42C360(&v118, v7);
	v8 = *(uint32_t*)(a1 + 12);
	v9 = calloc(1, sizeof(nox_packet_field_t));
	if (v9) {
		v10 = sub_42C8B0(v9, "IDNO", v8);
	} else {
		v10 = 0;
	}
	sub_42C360(&v118, v10);
	v11 = *(uint32_t*)(a1 + 16);
	v12 = calloc(1, sizeof(nox_packet_field_t));
	if (v12) {
		v13 = sub_42C8B0(v12, "GSKU", v11);
	} else {
		v13 = 0;
	}
	sub_42C360(&v118, v13);
	v14 = *(uint32_t*)(a1 + 20);
	v15 = calloc(1, sizeof(nox_packet_field_t));
	if (v15) {
		v16 = sub_42C8B0(v15, "GSTY", v14);
	} else {
		v16 = 0;
	}
	sub_42C360(&v118, v16);
	v119 = *(uint8_t*)(a1 + 24);
	v17 = calloc(1, sizeof(nox_packet_field_t));
	if (v17) {
		v18 = sub_42C7F0(v17, "CLGM", v119);
	} else {
		v18 = 0;
	}
	sub_42C360(&v118, v18);
	v19 = *(uint32_t*)(v4 + 32);
	v20 = calloc(1, sizeof(nox_packet_field_t));
	if (v20) {
		v21 = sub_42C8B0(v20, "LIMT", v19);
	} else {
		v21 = 0;
	}
	sub_42C360(&v118, v21);
	v22 = *(uint32_t*)(v4 + 36);
	v23 = calloc(1, sizeof(nox_packet_field_t));
	if (v23) {
		v24 = sub_42C8B0(v23, "TLMT", v22);
	} else {
		v24 = 0;
	}
	sub_42C360(&v118, v24);
	v120 = *(uint8_t*)(v4 + 40);
	v25 = calloc(1, sizeof(nox_packet_field_t));
	if (v25) {
		v26 = sub_42C7F0(v25, "RSTC", v120);
	} else {
		v26 = 0;
	}
	sub_42C360(&v118, v26);
	v27 = *(uint32_t*)(v4 + 44);
	v28 = calloc(1, sizeof(nox_packet_field_t));
	if (v28) {
		v29 = sub_42C8B0(v28, "MINE", v27);
	} else {
		v29 = 0;
	}
	sub_42C360(&v118, v29);
	v30 = *(uint32_t*)(v4 + 48);
	v31 = calloc(1, sizeof(nox_packet_field_t));
	if (v31) {
		v32 = sub_42C8B0(v31, "MAXE", v30);
	} else {
		v32 = 0;
	}
	sub_42C360(&v118, v32);
	v33 = *(uint32_t*)(v4 + 52);
	v34 = calloc(1, sizeof(nox_packet_field_t));
	if (v34) {
		v35 = sub_42C8B0(v34, "MINP", v33);
	} else {
		v35 = 0;
	}
	sub_42C360(&v118, v35);
	v36 = *(uint32_t*)(v4 + 56);
	v37 = calloc(1, sizeof(nox_packet_field_t));
	if (v37) {
		v38 = sub_42C8B0(v37, "MAXP", v36);
	} else {
		v38 = 0;
	}
	sub_42C360(&v118, v38);
	v121 = *(uint8_t*)(v4 + 60);
	v39 = calloc(1, sizeof(nox_packet_field_t));
	if (v39) {
		v40 = sub_42C7F0(v39, "VIDM", v121);
	} else {
		v40 = 0;
	}
	sub_42C360(&v118, v40);
	v122 = *(uint8_t*)(v4 + 61);
	v41 = calloc(1, sizeof(nox_packet_field_t));
	if (v41) {
		v42 = sub_42C7F0(v41, "SVRS", v122);
	} else {
		v42 = 0;
	}
	sub_42C360(&v118, v42);
	v123 = *(uint8_t*)(v4 + 25);
	v43 = calloc(1, sizeof(nox_packet_field_t));
	if (v43) {
		v44 = sub_42C7F0(v43, "NTMS", v123);
	} else {
		v44 = 0;
	}
	sub_42C360(&v118, v44);
	v45 = calloc(1, sizeof(nox_packet_field_t));
	if (v45) {
		v46 = sub_42C8E0(v45, "SCEN", (const char*)(v4 + 96));
	} else {
		v46 = 0;
	}
	sub_42C360(&v118, v46);
	v47 = calloc(1, sizeof(nox_packet_field_t));
	if (v47) {
		v48 = sub_42C8E0(v47, "GNAM", (const char*)(v4 + 352));
	} else {
		v48 = 0;
	}
	sub_42C360(&v118, v48);
	v49 = *(uint32_t*)(v4 + 64);
	v50 = calloc(1, sizeof(nox_packet_field_t));
	if (v50) {
		v51 = sub_42C8B0(v50, "SPL1", v49);
	} else {
		v51 = 0;
	}
	sub_42C360(&v118, v51);
	v52 = *(uint32_t*)(v4 + 68);
	v53 = calloc(1, sizeof(nox_packet_field_t));
	if (v53) {
		v54 = sub_42C8B0(v53, "SPL2", v52);
	} else {
		v54 = 0;
	}
	sub_42C360(&v118, v54);
	v55 = *(uint32_t*)(v4 + 72);
	v56 = calloc(1, sizeof(nox_packet_field_t));
	if (v56) {
		v57 = sub_42C8B0(v56, "SPL3", v55);
	} else {
		v57 = 0;
	}
	sub_42C360(&v118, v57);
	v58 = *(uint32_t*)(v4 + 88);
	v59 = calloc(1, sizeof(nox_packet_field_t));
	if (v59) {
		v60 = sub_42C8B0(v59, "ARMR", v58);
	} else {
		v60 = 0;
	}
	sub_42C360(&v118, v60);
	v124 = *(uint8_t*)(v4 + 84);
	v61 = calloc(1, sizeof(nox_packet_field_t));
	if (v61) {
		v62 = sub_42C7F0(v61, "WPN1", v124);
	} else {
		v62 = 0;
	}
	sub_42C360(&v118, v62);
	v125 = *(uint8_t*)(v4 + 85);
	v63 = calloc(1, sizeof(nox_packet_field_t));
	if (v63) {
		v64 = sub_42C7F0(v63, "WPN2", v125);
	} else {
		v64 = 0;
	}
	sub_42C360(&v118, v64);
	v126 = *(uint8_t*)(v4 + 86);
	v65 = calloc(1, sizeof(nox_packet_field_t));
	if (v65) {
		v66 = sub_42C7F0(v65, "WPN3", v126);
	} else {
		v66 = 0;
	}
	sub_42C360(&v118, v66);
	v67 = *(uint32_t*)(v4 + 92);
	v68 = calloc(1, sizeof(nox_packet_field_t));
	if (v68) {
		v69 = sub_42C8B0(v68, "STAF", v67);
	} else {
		v69 = 0;
	}
	sub_42C360(&v118, v69);
	v70 = *(uint32_t*)(v4 + 28);
	v71 = calloc(1, sizeof(nox_packet_field_t));
	if (v71) {
		v72 = sub_42C8B0(v71, "DURA", v70);
	} else {
		v72 = 0;
	}
	sub_42C360(&v118, v72);
	v73 = calloc(1, sizeof(nox_packet_field_t));
	if (v73) {
		v74 = sub_42C7F0(v73, "FINI", 1);
	} else {
		v74 = 0;
	}
	sub_42C360(&v118, v74);
	v127 = *(uint8_t*)(v4 + 26);
	v75 = calloc(1, sizeof(nox_packet_field_t));
	if (v75) {
		v76 = sub_42C7F0(v75, "TRNY", v127);
	} else {
		v76 = 0;
	}
	sub_42C360(&v118, v76);
	switch (a2) {
	case 0:
		*getMemU32Ptr(0x5D4594, 741668) = 0;
		v77 = calloc(1, sizeof(nox_packet_field_t));
		if (v77) {
			v78 = sub_42C8B0(v77, "SEQU", 0);
		} else {
			v78 = 0;
		}
		sub_42C360(&v118, v78);
		v79 = calloc(1, sizeof(nox_packet_field_t));
		if (v79) {
			v80 = sub_42C7F0(v79, "ENDF", 0);
		} else {
			v80 = 0;
		}
		sub_42C360(&v118, v80);
		v81 = calloc(1, sizeof(nox_packet_field_t));
		if (v81) {
			v82 = sub_42C820(v81, (char*)getMemAt(0x587000, 71872), -1);
			sub_42C360(&v118, v82);
			break;
		}
		sub_42C360(&v118, 0);
		break;
	case 2:
		v83 = *getMemU32Ptr(0x5D4594, 741668) + 1;
		*getMemU32Ptr(0x5D4594, 741668) = v83;
		v84 = v83;
		v85 = calloc(1, sizeof(nox_packet_field_t));
		if (v85) {
			v86 = sub_42C8B0(v85, "SEQU", v84);
		} else {
			v86 = 0;
		}
		sub_42C360(&v118, v86);
		v87 = calloc(1, sizeof(nox_packet_field_t));
		if (v87) {
			v88 = sub_42C7F0(v87, "ENDF", 1);
		} else {
			v88 = 0;
		}
		sub_42C360(&v118, v88);
		v89 = *(uint16_t*)(v4 + 6);
		v90 = calloc(1, sizeof(nox_packet_field_t));
		if (v90) {
			v91 = sub_42C820(v90, (char*)getMemAt(0x587000, 71896), v89);
		} else {
			v91 = 0;
		}
		sub_42C360(&v118, v91);
		v92 = 0;
		for (*getMemU32Ptr(0x5D4594, 741660) = 0; v92 < *(short*)(v4 + 6); *getMemU32Ptr(0x5D4594, 741660) = v92) {
			*getMemU8Ptr(0x587000, 71491) = v92 + 48;
			v93 = *(const char**)(*(uint32_t*)(v4 + 608) + 4 * v92);
			v94 = calloc(1, sizeof(nox_packet_field_t));
			if (v94) {
				v95 = sub_42C8E0(v94, "LGL?", v93);
			} else {
				v95 = 0;
			}
			sub_42C360(&v118, v95);
			*getMemU8Ptr(0x587000, 71499) = getMemByte(0x5D4594, 741660) + 48;
			v96 = *(uint32_t*)(*(uint32_t*)(v4 + 612) + 4 * *getMemU32Ptr(0x5D4594, 741660));
			v97 = calloc(1, sizeof(nox_packet_field_t));
			if (v97) {
				v98 = sub_42C8B0(v97, "IPL?", v96);
			} else {
				v98 = 0;
			}
			sub_42C360(&v118, v98);
			*getMemU8Ptr(0x587000, 71515) = getMemByte(0x5D4594, 741660) + 48;
			v99 = *(uint32_t*)(*(uint32_t*)(v4 + 616) + 4 * *getMemU32Ptr(0x5D4594, 741660));
			v100 = calloc(1, sizeof(nox_packet_field_t));
			if (v100) {
				v101 = sub_42C8B0(v100, "CNL?", v99);
			} else {
				v101 = 0;
			}
			sub_42C360(&v118, v101);
			*getMemU8Ptr(0x587000, 71507) = getMemByte(0x5D4594, 741660) + 48;
			v128 = *(uint8_t*)(*getMemU32Ptr(0x5D4594, 741660) + *(uint32_t*)(v4 + 620));
			v102 = calloc(1, sizeof(nox_packet_field_t));
			if (v102) {
				v103 = sub_42C7F0(v102, "CLL?", v128);
			} else {
				v103 = 0;
			}
			sub_42C360(&v118, v103);
			*getMemU8Ptr(0x587000, 71523) = getMemByte(0x5D4594, 741660) + 48;
			v129 = *(uint8_t*)(*(uint32_t*)(v4 + 624) + *getMemU32Ptr(0x5D4594, 741660));
			v104 = calloc(1, sizeof(nox_packet_field_t));
			if (v104) {
				v105 = sub_42C7F0(v104, "CMP?", v129);
			} else {
				v105 = 0;
			}
			sub_42C360(&v118, v105);
			*getMemU8Ptr(0x587000, 71531) = getMemByte(0x5D4594, 741660) + 48;
			v106 = *(uint32_t*)(*(uint32_t*)(v4 + 628) + 4 * *getMemU32Ptr(0x5D4594, 741660));
			v107 = calloc(1, sizeof(nox_packet_field_t));
			if (v107) {
				v108 = sub_42C8B0(v107, "DUR?", v106);
			} else {
				v108 = 0;
			}
			sub_42C360(&v118, v108);
			*getMemU8Ptr(0x587000, 71539) = getMemByte(0x5D4594, 741660) + 48;
			v117 = *(uint8_t*)(*(uint32_t*)(v4 + 632) + *getMemU32Ptr(0x5D4594, 741660));
			v109 = calloc(1, sizeof(nox_packet_field_t));
			if (v109) {
				v110 = sub_42C7F0(v109, "PAR?", v117);
			} else {
				v110 = 0;
			}
			sub_42C360(&v118, v110);
			v92 = *getMemU32Ptr(0x5D4594, 741660) + 1;
		}
		v111 = *(const void**)(v4 + 636);
		v112 = calloc(1, sizeof(nox_packet_field_t));
		if (v112) {
			v113 = sub_42C910(v112, (char*)getMemAt(0x587000, 71904), v111, 2 * a3);
			sub_42C360(&v118, v113);
			break;
		}
		sub_42C360(&v118, 0);
		break;
	case 1:
		++*getMemU32Ptr(0x5D4594, 741668);
		sub_42BDC0(&v118, "SEQU", getMemByte(0x5D4594, 741668));
		sub_42BCE0(&v118, "ENDF", 0);
		sub_42BD50(&v118, (char*)getMemAt(0x587000, 71928), *(uint16_t*)(v4 + 6));
		v114 = 0;
		for (*getMemU32Ptr(0x5D4594, 741660) = 0; v114 < *(short*)(v4 + 6); *getMemU32Ptr(0x5D4594, 741660) = v114) {
			*getMemU8Ptr(0x587000, 71491) = v114 + 48;
			sub_42BE30(&v118, (char*)getMemAt(0x587000, 71488), *(const char**)(*(uint32_t*)(v4 + 608) + 4 * v114));
			*getMemU8Ptr(0x587000, 71499) = getMemByte(0x5D4594, 741660) + 48;
			sub_42BDC0(&v118, "IPL?", *(uint32_t*)(*(uint32_t*)(v4 + 612) + 4 * *getMemU32Ptr(0x5D4594, 741660)));
			*getMemU8Ptr(0x587000, 71515) = getMemByte(0x5D4594, 741660) + 48;
			sub_42BDC0(&v118, "CNL?", *(uint32_t*)(*(uint32_t*)(v4 + 616) + 4 * *getMemU32Ptr(0x5D4594, 741660)));
			*getMemU8Ptr(0x587000, 71507) = getMemByte(0x5D4594, 741660) + 48;
			sub_42BCE0(&v118, "CLL?", *(uint8_t*)(*getMemU32Ptr(0x5D4594, 741660) + *(uint32_t*)(v4 + 620)));
			*getMemU8Ptr(0x587000, 71523) = getMemByte(0x5D4594, 741660) + 48;
			sub_42BCE0(&v118, "CMP?", *(uint8_t*)(*(uint32_t*)(v4 + 624) + *getMemU32Ptr(0x5D4594, 741660)));
			*getMemU8Ptr(0x587000, 71531) = getMemByte(0x5D4594, 741660) + 48;
			sub_42BDC0(&v118, "DUR?", *(uint32_t*)(*(uint32_t*)(v4 + 628) + 4 * *getMemU32Ptr(0x5D4594, 741660)));
			*getMemU8Ptr(0x587000, 71539) = getMemByte(0x5D4594, 741660) + 48;
			sub_42BCE0(&v118, "PAR?", *(uint8_t*)(*(uint32_t*)(v4 + 632) + *getMemU32Ptr(0x5D4594, 741660)));
			v114 = *getMemU32Ptr(0x5D4594, 741660) + 1;
		}
		sub_42BEA0(&v118, (char*)getMemAt(0x587000, 71936), *(const void**)(v4 + 636), 2 * a3);
		break;
	}
	v115 = sub_42C480(&v118, a4);
	sub_42C330(&v118);
	return v115;
}

//----- (0042B810) --------------------------------------------------------
uint16_t* sub_42B810(short* a1, unsigned int* a2) {
	short* v2;               // esi
	int v3;                  // edi
	nox_packet_field_t* v4;  // eax
	nox_packet_field_t* v5;  // eax
	int v6;                  // edi
	nox_packet_field_t* v7;  // eax
	nox_packet_field_t* v8;  // eax
	int v9;                  // edi
	nox_packet_field_t* v10; // eax
	nox_packet_field_t* v11; // eax
	nox_packet_field_t* v12; // eax
	nox_packet_field_t* v13; // eax
	nox_packet_field_t* v14; // eax
	nox_packet_field_t* v15; // eax
	int v16;                 // edi
	nox_packet_field_t* v17; // eax
	nox_packet_field_t* v18; // eax
	nox_packet_field_t* v19; // eax
	nox_packet_field_t* v20; // eax
	short v21;               // di
	nox_packet_field_t* v22; // eax
	nox_packet_field_t* v23; // eax
	char v24;                // di
	nox_packet_field_t* v25; // eax
	nox_packet_field_t* v26; // eax
	int v27;                 // eax
	const char* v28;         // edi
	nox_packet_field_t* v29; // eax
	nox_packet_field_t* v30; // eax
	int v31;                 // edi
	nox_packet_field_t* v32; // eax
	nox_packet_field_t* v33; // eax
	nox_packet_field_t* v34; // eax
	nox_packet_field_t* v35; // eax
	int v36;                 // edi
	nox_packet_field_t* v37; // eax
	nox_packet_field_t* v38; // eax
	int v39;                 // edi
	nox_packet_field_t* v40; // eax
	nox_packet_field_t* v41; // eax
	int v42;                 // edi
	nox_packet_field_t* v43; // eax
	nox_packet_field_t* v44; // eax
	int v45;                 // edi
	nox_packet_field_t* v46; // eax
	nox_packet_field_t* v47; // eax
	int v48;                 // edi
	nox_packet_field_t* v49; // eax
	nox_packet_field_t* v50; // eax
	int v51;                 // edi
	nox_packet_field_t* v52; // eax
	nox_packet_field_t* v53; // eax
	int v54;                 // edi
	nox_packet_field_t* v55; // eax
	nox_packet_field_t* v56; // eax
	uint16_t* v57;           // esi
	nox_packet_t v59;        // [esp+8h] [ebp-Ch]
	char v60;                // [esp+18h] [ebp+4h]
	char v61;                // [esp+18h] [ebp+4h]

	v2 = a1;
	v3 = *((uint32_t*)a1 + 1);
	v59.size = 0;
	v59.id = 0;
	v59.head = 0;
	v4 = calloc(1, sizeof(nox_packet_field_t));
	if (v4) {
		v5 = sub_42C8B0(v4, "IDNO", v3);
	} else {
		v5 = 0;
	}
	sub_42C360(&v59, v5);
	v6 = *((uint32_t*)a1 + 2);
	v7 = calloc(1, sizeof(nox_packet_field_t));
	if (v7) {
		v8 = sub_42C8B0(v7, "GSKU", v6);
	} else {
		v8 = 0;
	}
	sub_42C360(&v59, v8);
	v9 = *((uint32_t*)a1 + 3);
	v10 = calloc(1, sizeof(nox_packet_field_t));
	if (v10) {
		v11 = sub_42C8B0(v10, "GSTY", v9);
	} else {
		v11 = 0;
	}
	sub_42C360(&v59, v11);
	v12 = calloc(1, sizeof(nox_packet_field_t));
	if (v12) {
		v13 = sub_42C8E0(v12, "SCEN", (const char*)a1 + 24);
	} else {
		v13 = 0;
	}
	sub_42C360(&v59, v13);
	v14 = calloc(1, sizeof(nox_packet_field_t));
	if (v14) {
		v15 = sub_42C8E0(v14, "GNAM", (const char*)a1 + 280);
	} else {
		v15 = 0;
	}
	sub_42C360(&v59, v15);
	v16 = *((uint32_t*)a1 + 5);
	v17 = calloc(1, sizeof(nox_packet_field_t));
	if (v17) {
		v18 = sub_42C8B0(v17, "DURA", v16);
	} else {
		v18 = 0;
	}
	sub_42C360(&v59, v18);
	v60 = *((uint8_t*)a1 + 16);
	v19 = calloc(1, sizeof(nox_packet_field_t));
	if (v19) {
		v20 = sub_42C7F0(v19, "TRNY", v60);
	} else {
		v20 = 0;
	}
	sub_42C360(&v59, v20);
	v21 = *v2;
	v22 = calloc(1, sizeof(nox_packet_field_t));
	if (v22) {
		v23 = sub_42C820(v22, (char*)getMemAt(0x587000, 72000), v21);
	} else {
		v23 = 0;
	}
	sub_42C360(&v59, v23);
	v24 = getMemByte(0x5D4594, 741672);
	v25 = calloc(1, sizeof(nox_packet_field_t));
	if (v25) {
		v26 = sub_42C8B0(v25, "SEQU", v24);
	} else {
		v26 = 0;
	}
	sub_42C360(&v59, v26);
	v27 = 0;
	for (*getMemU32Ptr(0x5D4594, 741664) = 0; v27 < *v2; *getMemU32Ptr(0x5D4594, 741664) = v27) {
		*getMemU8Ptr(0x587000, 71547) = v27 + 48;
		v28 = *(const char**)(*((uint32_t*)v2 + 134) + 4 * v27);
		v29 = calloc(1, sizeof(nox_packet_field_t));
		if (v29) {
			v30 = sub_42C8E0(v29, "LGLS", v28);
		} else {
			v30 = 0;
		}
		sub_42C360(&v59, v30);
		*getMemU8Ptr(0x587000, 71555) = getMemByte(0x5D4594, 741664) + 48;
		v31 = *(uint32_t*)(*((uint32_t*)v2 + 135) + 4 * *getMemU32Ptr(0x5D4594, 741664));
		v32 = calloc(1, sizeof(nox_packet_field_t));
		if (v32) {
			v33 = sub_42C8B0(v32, "IPLS", v31);
		} else {
			v33 = 0;
		}
		sub_42C360(&v59, v33);
		*getMemU8Ptr(0x587000, 71563) = getMemByte(0x5D4594, 741664) + 48;
		v61 = *(uint8_t*)(*getMemU32Ptr(0x5D4594, 741664) + *((uint32_t*)v2 + 144));
		v34 = calloc(1, sizeof(nox_packet_field_t));
		if (v34) {
			v35 = sub_42C7F0(v34, "CLLS", v61);
		} else {
			v35 = 0;
		}
		sub_42C360(&v59, v35);
		*getMemU8Ptr(0x587000, 71571) = getMemByte(0x5D4594, 741664) + 48;
		v36 = *(uint32_t*)(*((uint32_t*)v2 + 136) + 4 * *getMemU32Ptr(0x5D4594, 741664));
		v37 = calloc(1, sizeof(nox_packet_field_t));
		if (v37) {
			v38 = sub_42C8B0(v37, "CSTS", v36);
		} else {
			v38 = 0;
		}
		sub_42C360(&v59, v38);
		*getMemU8Ptr(0x587000, 71579) = getMemByte(0x5D4594, 741664) + 48;
		v39 = *(uint32_t*)(*((uint32_t*)v2 + 137) + 4 * *getMemU32Ptr(0x5D4594, 741664));
		v40 = calloc(1, sizeof(nox_packet_field_t));
		if (v40) {
			v41 = sub_42C8B0(v40, "HSTS", v39);
		} else {
			v41 = 0;
		}
		sub_42C360(&v59, v41);
		*getMemU8Ptr(0x587000, 71587) = getMemByte(0x5D4594, 741664) + 48;
		v42 = *(uint32_t*)(*((uint32_t*)v2 + 138) + 4 * *getMemU32Ptr(0x5D4594, 741664));
		v43 = calloc(1, sizeof(nox_packet_field_t));
		if (v43) {
			v44 = sub_42C8B0(v43, "MKLS", v42);
		} else {
			v44 = 0;
		}
		sub_42C360(&v59, v44);
		*getMemU8Ptr(0x587000, 71595) = getMemByte(0x5D4594, 741664) + 48;
		v45 = *(uint32_t*)(*((uint32_t*)v2 + 139) + 4 * *getMemU32Ptr(0x5D4594, 741664));
		v46 = calloc(1, sizeof(nox_packet_field_t));
		if (v46) {
			v47 = sub_42C8B0(v46, "ANKS", v45);
		} else {
			v47 = 0;
		}
		sub_42C360(&v59, v47);
		*getMemU8Ptr(0x587000, 71603) = getMemByte(0x5D4594, 741664) + 48;
		v48 = *(uint32_t*)(*((uint32_t*)v2 + 140) + 4 * *getMemU32Ptr(0x5D4594, 741664));
		v49 = calloc(1, sizeof(nox_packet_field_t));
		if (v49) {
			v50 = sub_42C8B0(v49, "GNDS", v48);
		} else {
			v50 = 0;
		}
		sub_42C360(&v59, v50);
		*getMemU8Ptr(0x587000, 71611) = getMemByte(0x5D4594, 741664) + 48;
		v51 = *(uint32_t*)(*((uint32_t*)v2 + 141) + 4 * *getMemU32Ptr(0x5D4594, 741664));
		v52 = calloc(1, sizeof(nox_packet_field_t));
		if (v52) {
			v53 = sub_42C8B0(v52, "SECS", v51);
		} else {
			v53 = 0;
		}
		sub_42C360(&v59, v53);
		*getMemU8Ptr(0x587000, 71619) = getMemByte(0x5D4594, 741664) + 48;
		v54 = *(uint32_t*)(*((uint32_t*)v2 + 142) + 4 * *getMemU32Ptr(0x5D4594, 741664));
		v55 = calloc(1, sizeof(nox_packet_field_t));
		if (v55) {
			v56 = sub_42C8B0(v55, "BPTS", v54);
		} else {
			v56 = 0;
		}
		sub_42C360(&v59, v56);
		*getMemU8Ptr(0x587000, 71627) = getMemByte(0x5D4594, 741664) + 48;
		sub_42BDC0(&v59, "SCRS", *(uint32_t*)(*((uint32_t*)v2 + 143) + 4 * *getMemU32Ptr(0x5D4594, 741664)));
		v27 = *getMemU32Ptr(0x5D4594, 741664) + 1;
	}
	v57 = sub_42C480(&v59, a2);
	++*getMemU32Ptr(0x5D4594, 741672);
	sub_42C330(&v59);
	return v57;
}

//----- (00431270) --------------------------------------------------------
void sub_431270() {
	if (dword_5d4594_805984) {
		sub_487680(dword_5d4594_805984);
		dword_5d4594_805984 = 0;
	}
}

//----- (00431540) --------------------------------------------------------
nox_screenParticle* nox_client_newScreenParticle_431540(int a1, int a2, int a3, int a4, int a5, int a6, char a7,
														char a8, char a9, char a10) {
	int v10; // edi
	int v11; // ebx

	if (!nox_alloc_screenParticles_806044) {
		return 0;
	}
	switch (a1) {
	case 0:
		v10 = *getMemU32Ptr(0x5D4594, 806016);
		v11 = *getMemU32Ptr(0x5D4594, 806036);
		break;
	case 1:
		v10 = *getMemU32Ptr(0x5D4594, 806028);
		v11 = *getMemU32Ptr(0x5D4594, 806004);
		break;
	case 2:
		v10 = *getMemU32Ptr(0x5D4594, 806032);
		v11 = *getMemU32Ptr(0x5D4594, 806040);
		break;
	case 3:
		v10 = *getMemU32Ptr(0x5D4594, 806020);
		v11 = *getMemU32Ptr(0x5D4594, 806012);
		break;
	case 4:
		v10 = *getMemU32Ptr(0x5D4594, 806008);
		v11 = *getMemU32Ptr(0x5D4594, 806024);
		break;
	default:
		return 0;
	}
	nox_screenParticle* p = nox_alloc_class_new_obj_zero(nox_alloc_screenParticles_806044);
	if (!p) {
		p = dword_5d4594_806052;
		if (!p) {
			return 0;
		}
		sub_4316C0(p);
	}
	p->field_24 = a2 << 16;
	p->field_28 = a3 << 16;
	p->field_40[0] = a7;
	p->field_40[1] = a8;
	p->field_40[2] = a9;
	p->field_40[3] = a8;
	p->draw_fnc = nox_client_screenParticleDraw_489700;
	p->field_16 = a4 << 16;
	p->field_20 = a5 << 16;
	p->field_36 = a6 << 16;
	*(uint8_t*)(&p->field_32) = a10;
	p->field_4 = a1;
	p->field_8 = v10;
	p->field_12 = v11;
	nox_client_addScreenParticle_431680(p);
	if (!p->field_36 && !p->field_40[1]) {
		p->field_40[1] = 3;
		p->field_40[2] = 2;
		p->field_40[3] = 3;
	}
	return p;
}

//----- (00431720) --------------------------------------------------------
void nox_client_screenParticlesDraw_431720(nox_draw_viewport_t* rdr) {
	if (!rdr) {
		return;
	}
	sub_430B50(rdr->x1, rdr->y1, rdr->x2, rdr->y2);
	nox_screenParticle* p2 = 0;
	for (nox_screenParticle* p = nox_screenParticles_head; p; p = p2) {
		set_dword_5d4594_3799468(1);
		p2 = p->field_44; // getting it after the callback may fail
		p->draw_fnc(rdr, p);
	}
}

// 4335F8: variable 'v12' is possibly undefined

//----- (00437100) --------------------------------------------------------
void sub_4706C0(int a1);
void sub_437100() {
	int result; // eax

	int flag = nox_client_getRenderGUI();
	if (*getMemU32Ptr(0x5D4594, 811064) != flag &&
		!nox_common_getEngineFlag(NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
		*getMemU32Ptr(0x5D4594, 811064) = flag;
		sub_4721A0(flag);
		sub_460EA0(flag);
		nox_window_set_visible_unk5(flag);
		sub_45D500(flag);
		sub_455A00(flag);
		sub_455F10(flag);
		sub_4706C0(flag);
		if (!flag) {
			sub_478000();
		}
	}
}

//----- (00438330) --------------------------------------------------------
int sub_438330() {
	int (*v0)(void); // esi

	v0 = nox_wnd_xxx_815040->field_13;
	nox_gui_freeAnimation_43C570(nox_wnd_xxx_815040);
	if (!nox_common_gameFlags_check_40A5C0(0x10000000)) {
		nox_client_guiXxx_43A9D0();
	}
	if (v0) {
		v0();
	}
	return 1;
}

//----- (00438370) --------------------------------------------------------
int sub_438370() {
	if (nox_wnd_xxx_815040->state == NOX_GUI_ANIM_OUT_DONE) {
		return sub_438330();
	}
	nox_wnd_xxx_815040->state = NOX_GUI_ANIM_OUT;
	sub_43BE40(2);
	nox_xxx_clientPlaySoundSpecial_452D80(923, 100);
	return 1;
}

//----- (00438480) --------------------------------------------------------
int sub_438480() {
	nox_xxx_wndSetProc_46B2C0(*(int*)&nox_wol_wnd_gameList_815012, sub_439050);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&nox_wol_wnd_gameList_815012, sub_438EF0);
	sub_46B120(*(uint32_t**)&dword_5d4594_815016, *(int*)&nox_wol_wnd_gameList_815012);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_815016, sub_438EF0);
	sub_46B120(*(uint32_t**)&dword_5d4594_815020, *(int*)&nox_wol_wnd_gameList_815012);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_815020, sub_438EF0);
	sub_46B120(*(uint32_t**)&dword_5d4594_815024, *(int*)&nox_wol_wnd_gameList_815012);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_815024, sub_438EF0);
	sub_46B120(*(uint32_t**)&dword_5d4594_815028, *(int*)&nox_wol_wnd_gameList_815012);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_815028, sub_438EF0);
	sub_46B120(*(uint32_t**)&dword_5d4594_815032, *(int*)&nox_wol_wnd_gameList_815012);
	nox_xxx_wndSetWindowProc_46B300(*(int*)&dword_5d4594_815032, sub_438EF0);
	**(uint32_t**)(*(uint32_t*)((uint32_t)dword_5d4594_815004 + 32) + 28) = 10035;
	**(uint32_t**)(*(uint32_t*)((uint32_t)dword_5d4594_815004 + 32) + 32) = 10036;
	**(uint32_t**)(*(uint32_t*)((uint32_t)dword_5d4594_815004 + 32) + 36) = 10032;
	nox_window_call_field_94(*(int*)&dword_5d4594_815016, 16408,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 28), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815020, 16408,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 28), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815024, 16408,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 28), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815028, 16408,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 28), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815032, 16408,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 28), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815016, 16409,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 32), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815020, 16409,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 32), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815024, 16409,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 32), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815028, 16409,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 32), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815032, 16409,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 32), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815016, 16410,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 36), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815020, 16410,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 36), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815024, 16410,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 36), 0);
	nox_window_call_field_94(*(int*)&dword_5d4594_815028, 16410,
							 *(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 36), 0);
	return nox_window_call_field_94(*(int*)&dword_5d4594_815032, 16410,
									*(uint32_t*)(*(uint32_t*)(nox_wol_wnd_gameList_815012 + 32) + 36), 0);
}

//----- (00438EF0) --------------------------------------------------------
int sub_438EF0(uint32_t* a1, int a2, unsigned int a3, int a4) {
	int result; // eax
	int v5;     // esi
	int v6;     // esi

	if (a2 == 19) {
		v6 = a1[8];
		nox_window_call_field_94(*(int*)&nox_wol_wnd_gameList_815012, 16391, *(uint32_t*)(v6 + 28), 0);
		nox_window_call_field_94(*(int*)&dword_5d4594_815016, 16391, *(uint32_t*)(v6 + 28), 0);
		nox_window_call_field_94(*(int*)&dword_5d4594_815020, 16391, *(uint32_t*)(v6 + 28), 0);
		nox_window_call_field_94(*(int*)&dword_5d4594_815024, 16391, *(uint32_t*)(v6 + 28), 0);
		nox_window_call_field_94(*(int*)&dword_5d4594_815028, 16391, *(uint32_t*)(v6 + 28), 0);
		nox_window_call_field_94(*(int*)&dword_5d4594_815032, 16391, *(uint32_t*)(v6 + 28), 0);
		result = 0;
	} else if (a2 == 20) {
		v5 = a1[8];
		nox_window_call_field_94(*(int*)&nox_wol_wnd_gameList_815012, 16391, *(uint32_t*)(v5 + 32), 0);
		nox_window_call_field_94(*(int*)&dword_5d4594_815016, 16391, *(uint32_t*)(v5 + 32), 0);
		nox_window_call_field_94(*(int*)&dword_5d4594_815020, 16391, *(uint32_t*)(v5 + 32), 0);
		nox_window_call_field_94(*(int*)&dword_5d4594_815024, 16391, *(uint32_t*)(v5 + 32), 0);
		nox_window_call_field_94(*(int*)&dword_5d4594_815028, 16391, *(uint32_t*)(v5 + 32), 0);
		nox_window_call_field_94(*(int*)&dword_5d4594_815032, 16391, *(uint32_t*)(v5 + 32), 0);
		result = 0;
	} else {
		result = nox_xxx_wndListboxProcWithoutData10_4A28E0(a1, a2, a3, a4);
	}
	return result;
}

//----- (00439050) --------------------------------------------------------
int sub_439050(int a1, unsigned int a2, int* a3, unsigned int a4) {
	int v4; // edi
	int v5; // edi
	int v7; // eax

	if (a2 > 0x400F) {
		if (a2 == 16400) {
			v7 = nox_xxx_wndGetID_46B0A0(a3);
			if (v7 >= 10038 && v7 <= 10042) {
				nox_window_call_field_94(*(int*)&dword_5d4594_815016, 16403, a4, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_815020, 16403, a4, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_815024, 16403, a4, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_815028, 16403, a4, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_815032, 16403, a4, 0);
				if (a4 < *(int*)&nox_wol_server_result_cnt_815088) {
					nox_point pos = nox_client_getMousePos_4309F0();
					dword_5d4594_814624 = sub_4A04C0(a4);
					nox_client_gui_serverInfoBlockCheckExp_439370(&pos, dword_5d4594_814624);
				}
			}
		} else if (a2 == 16403 || a2 == 16412) {
			nox_window_call_field_94(*(int*)&dword_5d4594_815016, a2, (int)a3, 0);
			nox_window_call_field_94(*(int*)&dword_5d4594_815020, a2, (int)a3, 0);
			nox_window_call_field_94(*(int*)&dword_5d4594_815024, a2, (int)a3, 0);
			nox_window_call_field_94(*(int*)&dword_5d4594_815028, a2, (int)a3, 0);
			nox_window_call_field_94(*(int*)&dword_5d4594_815032, a2, (int)a3, 0);
		}
	} else if (a2 >= 0x400E) {
		nox_window_call_field_94(*(int*)&dword_5d4594_815016, a2, (int)a3, a4);
		nox_window_call_field_94(*(int*)&dword_5d4594_815020, a2, (int)a3, a4);
		nox_window_call_field_94(*(int*)&dword_5d4594_815024, a2, (int)a3, a4);
		nox_window_call_field_94(*(int*)&dword_5d4594_815028, a2, (int)a3, a4);
		nox_window_call_field_94(*(int*)&dword_5d4594_815032, a2, (int)a3, a4);
	} else {
		switch (a2) {
		case 0x17u:
			return 1;
		case 0x4000u:
			if (a3 == nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&nox_wol_wnd_gameList_815012, 10043) ||
				a3 == nox_xxx_wndGetChildByID_46B0C0(*(uint32_t**)&nox_wol_wnd_gameList_815012, 10044)) {
				nox_window_call_field_94(*(int*)&dword_5d4594_815016, 0x4000, (int)a3, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_815020, 0x4000, (int)a3, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_815024, 0x4000, (int)a3, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_815028, 0x4000, (int)a3, 0);
				nox_window_call_field_94(*(int*)&dword_5d4594_815032, 0x4000, (int)a3, 0);
			}
			break;
		case 0x4009u:
			v4 = *(uint32_t*)(a1 + 32);
			nox_xxx_wndListboxProcPre_4A30D0(a1, 0x4009u, (wchar2_t*)a3, a4);
			v5 = sub_4A4800(v4);
			nox_window_call_field_94(*(int*)&dword_5d4594_815016, 16412, v5, 0);
			nox_window_call_field_94(*(int*)&dword_5d4594_815020, 16412, v5, 0);
			nox_window_call_field_94(*(int*)&dword_5d4594_815024, 16412, v5, 0);
			nox_window_call_field_94(*(int*)&dword_5d4594_815028, 16412, v5, 0);
			nox_window_call_field_94(*(int*)&dword_5d4594_815032, 16412, v5, 0);
			break;
		}
	}
	return nox_xxx_wndListboxProcPre_4A30D0(a1, a2, (wchar2_t*)a3, a4);
}

// 439385: variable 'v2' is possibly undefined

//----- (00439D00) --------------------------------------------------------
int sub_439D00(int* a1, int a2, unsigned int a3, int a4) {
	if (a2 == 5) {
		if (nox_xxx_wndGetID_46B0A0(a1) == 10020 && nox_game_createOrJoin_815048 == 1) {
			sub_439D90((unsigned short)a3, a3 >> 16);
			return 1;
		}
		return 0;
	}
	if (a2 != 21) {
		return 0;
	}
	if (a3 != 1) {
		if (a3 != 28 && a3 == 57) {
			nox_point mpos = nox_client_getMousePos_4309F0();
			nox_window_call_field_93(a1, 5, mpos.x | (mpos.y << 16), 0);
		}
		return 0;
	}
	if (a4 == 2) {
		sub_4373A0();
	}
	return 1;
}

//----- (00439D90) --------------------------------------------------------
int sub_439D90(unsigned int a1, unsigned int a2) {
	int result; // eax
	short v3;   // dx

	result = sub_438DD0(a1, a2);
	if (result) {
		v3 = a2 + *getMemU16Ptr(0x587000, 87530 + 8 * dword_587000_87412) - 27;
		*getMemU16Ptr(0x5D4594, 814916) = a1 + *getMemU16Ptr(0x587000, 87528 + 8 * dword_587000_87412) - 216;
		*getMemU16Ptr(0x5D4594, 814918) = v3;
		sub_43B460();
		if (sub_43BDB0() & 2) {
			nox_xxx_setQuest_4D6F60(1);
		}
		if (nox_xxx_isQuest_4D6F50()) {
			if (nox_client_countPlayerFiles04_4DC7D0()) {
				sub_4A7A70(1);
				nox_game_showSelChar_4A4DB0();
				return nox_client_setCursorType_477610(0);
			}
		} else if (nox_client_countPlayerFiles02_4DC630()) {
			sub_4A7A70(1);
			nox_game_showSelChar_4A4DB0();
			return nox_client_setCursorType_477610(0);
		}
		sub_4A7A70(0);
		nox_game_showSelClass_4A4840();
		nox_client_setCursorType_477610(0);
	}
	return result;
}

// 43A3CE: variable 'v22' is possibly undefined

//----- (0043A9D0) --------------------------------------------------------
int nox_client_guiXxx_43A9D0() {
	nox_xxx_wndClearCaptureMain_46ADE0(*(int*)&dword_5d4594_814984);
	sub_489FB0();
	sub_4A2890();
	if (dword_5d4594_815000 && !*(uint32_t*)(dword_5d4594_815000 + 396)) {
		nox_xxx_wnd_46C6E0(*(int*)&dword_5d4594_815000);
		nox_xxx_windowDestroyMB_46C4E0(*(uint32_t**)&dword_5d4594_815000);
		dword_5d4594_815000 = 0;
	}
	if (nox_wol_wnd_world_814980) {
		nox_xxx_windowDestroyMB_46C4E0(*(uint32_t**)&nox_wol_wnd_world_814980);
		nox_wol_wnd_world_814980 = 0;
	}
	sub_43A920();
	nox_xxx_windowFocus_46B500(0);
	nox_wol_server_result_cnt_815088 = 0;
	sub_49FFA0(0);
	sub_554D10();
	nox_client_setCursorType_477610(0);
	return sub_43DE40(0);
}

//----- (0043AA70) --------------------------------------------------------
char* sub_43AA70() {
	char* v0;      // esi
	char* v1;      // ebx
	char* v2;      // eax
	char v3;       // al
	char v4;       // al
	char v5;       // cl
	char* v6;      // eax
	char* result;  // eax
	short v8;      // cx
	char v9[32];   // [esp+0h] [ebp-12Ch]
	char v10[268]; // [esp+20h] [ebp-10Ch]

	if (dword_5d4594_528252 && dword_5d4594_528256) {
		nox_xxx_networkLog_printf_413D30("RECON: Posting server to WOL");
	}
	nox_game_createOrJoin_815048 = 0;
	dword_5d4594_815052 = 1;
	v0 = nox_xxx_cliGamedataGet_416590(0);
	v1 = sub_416640();
	memcpy(v1 + 111, v0, 0x3Au);
	*(uint16_t*)(v1 + 163) = nox_common_gameFlags_getVal_40A5B0();
	*(uint32_t*)(v1 + 135) = -1;
	*(uint32_t*)(v1 + 139) = -1;
	*(uint32_t*)(v1 + 143) = -1;
	*(uint32_t*)(v1 + 147) = -1;
	*(uint32_t*)(v1 + 151) = -1;
	*(uint32_t*)(v1 + 155) = -1;
	*(uint32_t*)(v1 + 159) = -1;
	v2 = nox_xxx_serverOptionsGetServername_40A4C0();
	strncpy(v1 + 120, v2, 0xFu);
	strcpy(v1 + 111, nox_xxx_mapGetMapName_409B40());
	if (nox_xxx_isQuest_4D6F50()) {
		if (dword_5d4594_528256) {
			*(uint16_t*)(v1 + 165) = nox_game_getQuestStage_4E3CC0();
		} else {
			*(uint16_t*)(v1 + 165) = 1;
		}
	}
	v1[104] = nox_xxx_servGetPlrLimit_409FA0();
	v3 = nox_common_playerInfoCount_416F40();
	v1[103] = v3;
	if (nox_common_getEngineFlag(NOX_ENGINE_FLAG_DISABLE_GRAPHICS_RENDERING)) {
		v1[103] = v3 - 1;
		--v1[104];
	}
	v4 = sub_43BE50_get_video_mode_id();
	v5 = v1[102];
	*((uint32_t*)v1 + 12) = NOX_CLIENT_VERS_CODE;
	v1[102] = v5 & 0x80 | v4;
	*((uint32_t*)v1 + 11) = *getMemU32Ptr(0x5D4594, 814916);
	*(uint16_t*)(v1 + 109) = nox_xxx_servGetPort_40A430();
	nox_client_setServerConnectAddr_435720("localhost");
	if (0) {
		memset(v10, 0, sizeof(v10));
		v6 = sub_41FA40();
		nox_sprintf(v9, "%s%s", v6, getMemAt(0x587000, 90752));
		strcpy(&v10[52], v9);
		*(uint32_t*)v10 = sub_420100();
		*(uint32_t*)&v10[4] = 1;
		*(uint32_t*)&v10[8] = 32;
		*(uint32_t*)&v10[12] = 0;
		*(uint32_t*)&v10[16] = 0;
		*(uint32_t*)&v10[20] = 1;
		*(uint32_t*)&v10[24] = 1;
		*(uint32_t*)&v10[44] = 0;
		*(uint32_t*)&v10[28] = 0;
		*(uint32_t*)&v10[224] = NOX_CLIENT_VERS_CODE;
		*(uint32_t*)&v10[32] = *getMemU32Ptr(0x5D4594, 814916);
		v10[sub_425550(v1 + 100, &v10[69], 552) + 69] = 0;
	}
	result = nox_xxx_cliGamedataGet_416590(1);
	v8 = *((uint16_t*)result + 26) & 0xE90F;
	HIBYTE(v8) |= 1u;
	*((uint16_t*)result + 26) = v8;
	return result;
}

//----- (0043B460) --------------------------------------------------------
int sub_43B460() {
	sub_438370();
	nox_wnd_xxx_815040->fnc_done_out = sub_43B490;
	nox_xxx_wnd_46C6E0(*(int*)&dword_5d4594_815000);
	return nox_xxx_wnd_46ABB0(*(int*)&dword_5d4594_814984, 0);
}

//----- (0043B490) --------------------------------------------------------
int sub_43B490() {
	if (nox_game_getStateCode_43BE10() == 1700) {
		return sub_438330();
	}
	nox_window_set_hidden(*(int*)&nox_wol_wnd_world_814980, 1);
	nox_window_set_hidden(*(int*)&dword_5d4594_815000, 1);
	nox_client_setCursorType_477610(0);
	return 1;
}
