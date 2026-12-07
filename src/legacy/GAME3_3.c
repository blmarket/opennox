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
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "common__net_list.h"
#include "common__random.h"
#include "common__system__team.h"
#include "operators.h"
#include "server__ability__ability.h"
#include "server__magic__plyrspel.h"
#include "server__object__health.h"
#include "server__system__server.h"

#include "common__gamemech__pausefx.h"

#include "client__gui__window.h"
#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__crypt.h"
#include "common__magic__speltree.h"
#include "server__script__script.h"
#include "server__script__activator.h"

extern uint32_t nox_xxx_respawnAllow_587000_205200;
extern uint32_t dword_5d4594_1567960;
extern uint32_t dword_5d4594_1568280;
extern uint32_t dword_5d4594_1568288;
extern uint32_t dword_5d4594_1563320;
extern uint32_t dword_5d4594_1567988;
extern uint32_t dword_5d4594_1565628;
extern uint32_t dword_5d4594_1565632;
extern uint32_t dword_5d4594_1565520;
extern uint32_t nox_server_needInitNetCodeCache;
extern uint32_t dword_5d4594_1565516;
extern uint32_t dword_5d4594_1567928;
extern void* nox_alloc_respawn_1568020;
extern uint32_t dword_5d4594_1565616;

extern uint32_t dword_5d4594_2649712;
extern uint64_t qword_581450_10176;
extern uint64_t qword_581450_10256;
extern uint64_t qword_5d4594_1567940;
extern uint64_t qword_581450_9544;
extern uint32_t dword_5d4594_1568024;
extern uint32_t dword_5d4594_1565512;
extern uint32_t dword_5d4594_2650652;
extern unsigned int gameex_flags;

//----- (004E17B0) --------------------------------------------------------
int nox_server_handler_PlayerDamage_4E17B0(int a1, int a2, int a3, int a4, int a5) {
	int v5;           // esi
	int v6;           // eax
	int v8;           // eax
	int v9;           // ebx
	int v10;          // edx
	int v11;          // ecx
	int v12;          // edi
	int* v13;         // eax
	int weaponFlags;  // ebp
	float v15;        // eax
	float2* v16;      // ebp
	int v17;          // ecx
	int v18;          // eax
	int v19;          // edx
	int v20;          // eax
	int v21;          // ecx
	int v22;          // eax
	int v23;          // eax
	int v24;          // eax
	int v25;          // ebp
	double v26;       // st7
	int v27;          // ebp
	char v28;         // al
	int v29;          // eax
	double v30;       // st7
	char v31;         // al
	double v32;       // st7
	int v33;          // ebp
	int v34;          // eax
	double v35;       // st7
	float v36;        // edx
	float v37;        // eax
	int v38;          // eax
	float v39;        // ecx
	float v40;        // edx
	int v41;          // eax
	float v42;        // ebx
	int v43;          // eax
	int v44;          // edi
	int v45;          // eax
	float v46;        // [esp+0h] [ebp-2Ch]
	float v47;        // [esp+0h] [ebp-2Ch]
	float v48;        // [esp+0h] [ebp-2Ch]
	float v49;        // [esp+4h] [ebp-28h]
	float v50;        // [esp+4h] [ebp-28h]
	float v51;        // [esp+4h] [ebp-28h]
	float v52;        // [esp+4h] [ebp-28h]
	float v53;        // [esp+18h] [ebp-14h]
	int armorrFlags;  // [esp+1Ch] [ebp-10h]
	int weaponFlags2; // [esp+20h] [ebp-Ch]
	float2 a3a;       // [esp+24h] [ebp-8h]

	v5 = a1;
	v6 = *(uint32_t*)(a1 + 16);
	if (v6 & 2 || (v6 & 0x8000) != 0) {
		return 0;
	}
	if (nox_xxx_testUnitBuffs_4FF350(a1, 23)) {
		if (!((unsigned char)gameFrame() & 3)) {
			nox_xxx_aud_501960(71, v5, 0, 0);
		}
		return 1;
	}
	v8 = nox_common_gameFlags_check_40A5C0(2048);
	v9 = a2;
	if (v8) {
		if (nox_xxx_findParentChainPlayer_4EC580(a2) == v5 && *(uint8_t*)(v5 + 8) & 4 && LODWORD(a5) != 15) {
			return 0;
		}
	}
	if (a3) {
		v9 = a3;
	}
	v10 = *(uint32_t*)(v5 + 8);
	v11 = *(uint32_t*)(v5 + 8) & 4;
	if (v11) {                        // Is player
		v12 = *(uint32_t*)(v5 + 748); // UC
		v13 = *(int**)(v12 + 276);    // PlayerInfo
		weaponFlags = v13[1];
		armorrFlags = *v13;
		v15 = *(float*)(v12 + 228);
		weaponFlags2 = weaponFlags;
	} else {
		if (!(v10 & 2) || !(*(uint8_t*)(v5 + 12) & 0x10)) {
			return 0;
		}
		v12 = *(uint32_t*)(v5 + 748);
		weaponFlags2 = *(uint32_t*)(v12 + 2056);
		armorrFlags = *(uint32_t*)(v12 + 2060);
		v15 = *(float*)(v12 + 2072);
	}
	v53 = v15;
	if (v11) {
		if (*(uint8_t*)(*(uint32_t*)(v12 + 276) + 3680) & 1) {
			return 0;
		}
	}
	if (v11) {
		*(uint32_t*)(v12 + 304) = 0;
	} else if (v10 & 2) {
		*(uint32_t*)(v12 + 2188) = 0;
	}
	if (*(uint8_t*)(v5 + 8) & 4 && nox_xxx_playerGetPossess_4DDF30(v5)) {
		nox_xxx_playerObserveClear_4DDEF0(v5);
	}
	if (nox_xxx_testUnitBuffs_4FF350(v5, 27) && v9) {
		if (*(uint8_t*)(v9 + 8) & 1) {
			v16 = (float2*)(v5 + 56);
			if (nox_server_testTwoPointsAndDirection_4E6E50((float2*)(v5 + 56), *(short*)(v5 + 124),
															(float2*)(v9 + 56)) &
				1) {
				nox_xxx_projectileReflect_4E0A70(v9, v5);
				if (!(*(uint8_t*)(v9 + 12) & 0x40)) {
					nox_xxx_unitClearOwner_4EC300(v9);
					nox_xxx_unitSetOwner_4EC290(v5, v9);
				}
				if (*(uint8_t*)(v9 + 8) & 1 && *(uint8_t*)(v9 + 12) & 2) {
					nox_xxx_changeOwner_52BE40(v9, v5);
				}
				if (LODWORD(a5) == 16) {
					nox_xxx_netSendPointFx_522FF0(132, v16);
				}
				nox_xxx_aud_501960(122, v5, 0, 0);
				return 0;
			}
		} else if (LODWORD(a5) == 16 || LODWORD(a5) == 17) {
			v16 = (float2*)(v5 + 56);
			if (nox_server_testTwoPointsAndDirection_4E6E50((float2*)(v5 + 56), *(short*)(v5 + 124),
															(float2*)(v9 + 56)) &
				1) {
				if (LODWORD(a5) == 16) {
					nox_xxx_netSendPointFx_522FF0(132, v16);
				}
				nox_xxx_aud_501960(122, v5, 0, 0);
				return 0;
			}
		}
	}
	if (a2) {
		v17 = dword_5d4594_1563320;
		if (!dword_5d4594_1563320) {
			dword_5d4594_1563320 = nox_xxx_getNameId_4E3AA0("SmallFist");
			*getMemU32Ptr(0x5D4594, 1563324) = nox_xxx_getNameId_4E3AA0("MediumFist");
			*getMemU32Ptr(0x5D4594, 1563328) = nox_xxx_getNameId_4E3AA0("LargeFist");
			*getMemU32Ptr(0x5D4594, 1563332) = nox_xxx_getNameId_4E3AA0("Meteor");
			*getMemU32Ptr(0x5D4594, 1563336) = nox_xxx_getNameId_4E3AA0("ToxicCloud");
			v18 = nox_xxx_getNameId_4E3AA0("SmallToxicCloud");
			v17 = dword_5d4594_1563320;
			*getMemU32Ptr(0x5D4594, 1563340) = v18;
		}
		v19 = a3;
		if (a3) {
			a3a = *(float2*)(a3 + 72);
			v20 = *(unsigned short*)(a3 + 4);
			v21 = (unsigned short)v20 != v17 && v20 != *getMemU32Ptr(0x5D4594, 1563324) &&
				  v20 != *getMemU32Ptr(0x5D4594, 1563328) && v20 != *getMemU32Ptr(0x5D4594, 1563332) &&
				  v20 != *getMemU32Ptr(0x5D4594, 1563336) && v20 != *getMemU32Ptr(0x5D4594, 1563340);
			if (a2 != a3) {
				v22 = *(uint32_t*)(v5 + 8);
				if (v22 & 4) {
					*(uint32_t*)(v12 + 304) = 1;
					*(uint32_t*)(v12 + 300) = *(unsigned short*)(v19 + 4);
				} else if (v22 & 2) {
					*(uint32_t*)(v12 + 2188) = 1;
					*(uint32_t*)(v12 + 2184) = *(unsigned short*)(v19 + 4);
				}
			}
		} else {
			v19 = a2;
			a3a = *(float2*)(a2 + 72);
			v23 = *(unsigned short*)(a2 + 4);
			v21 = (unsigned short)v23 != v17 && v23 != *getMemU32Ptr(0x5D4594, 1563324) &&
				  v23 != *getMemU32Ptr(0x5D4594, 1563328) && v23 != *getMemU32Ptr(0x5D4594, 1563332);
			if (LODWORD(a5) == 10 || LODWORD(a5) == 2) {
				v24 = *(uint32_t*)(v5 + 8);
				if (v24 & 4) {
					*(uint32_t*)(v12 + 304) = 1;
					*(uint32_t*)(v12 + 300) = *(unsigned short*)(v19 + 4);
				} else if (v24 & 2) {
					*(uint32_t*)(v12 + 2188) = 1;
					*(uint32_t*)(v12 + 2184) = *(unsigned short*)(v19 + 4);
				}
			}
		}
		if (!(LODWORD(a5) == 15 || !v21 ||
			  !(nox_server_testTwoPointsAndDirection_4E6E50((float2*)(v5 + 56), *(short*)(v5 + 124), &a3a) & 1))) {
			int c1 = *(uint8_t*)(v5 + 8) & 4;
			if (((c1 && *(uint8_t*)(v12 + 88) != 16) || (!c1 && nox_xxx_mobActionGet_50A020(v5) != 21)) ||
				!(armorrFlags & 0x3000000)) {
				v27 = LODWORD(a5);
				if (weaponFlags2 & 0x400) {
					v27 = LODWORD(a5);
					if (*(uint8_t*)(v9 + 8) & 1 || a5 == 0.0 || LODWORD(a5) == 11) {
						if (*(uint8_t*)(v5 + 8) & 4) {
							v28 = *(uint8_t*)(v12 + 88);
							if (v28 != 13 && v28 != 18 && v28 != 19 && v28 != 20) {
								goto LABEL_120;
							}
						} else if (!sub_534340(v5)) {
							goto LABEL_120;
						}
						if (*(uint8_t*)(v9 + 8) & 1) {
							nox_xxx_projectileReflect_4E0A70(v9, v5);
							if (*(uint8_t*)(v9 + 8) & 1) {
								if (!(*(uint8_t*)(v9 + 12) & 2)) {
									nox_xxx_unitClearOwner_4EC300(v9);
									nox_xxx_unitSetOwner_4EC290(v5, v9);
								}
							}
						}
						nox_xxx_aud_501960(890, v5, 0, 0);
						if (*(uint8_t*)(v5 + 8) & 4) {
							v29 = nox_common_randomInt_415FA0(18, 20);
							nox_xxx_playerSetState_4FA020((uint32_t*)v5, v29);
						} else {
							nox_xxx_monsterAction_50A360(v5, 23);
						}
						v30 = nox_xxx_gamedataGetFloat_419D40("ItemDamageFromBlockPercentage");
						v47 = v30 * (double)a4;
						sub_4E22A0(v5, a2, a3, 1024, v47, v27);
						return 0;
					}
				} else {
					// actionId (+88) = 1 corresposponds either to attacking OR using berserker charge
					// armorrFlags & 0x3000000 tests if either Steel or Wooden shields are equipped (see 58F820 -- table
					// that references armor types and corresponding flags)
					if (*(uint8_t*)(v12 + 88) == 1 && nox_common_mapPlrActionToStateId_4FA2B0(v5) == 45 &&
						armorrFlags & 0x3000000) {
						if (gameex_flags & 0x10) { // BERSERKER_SHIED_BLOCK
							goto M_LABEL_78;
						}
					}
				}
				if (!(weaponFlags2 & 0x7FF8000) || v27 && v27 != 11 || *(uint8_t*)(v9 + 8) & 1) {
					goto LABEL_120;
				}
				if (*(uint8_t*)(v5 + 8) & 4) {
					v31 = *(uint8_t*)(v12 + 88);
					if (v31 != 13 && v31 != 18 && v31 != 19 && v31 != 20 &&
						(v31 || !(gameex_flags & 0x4))) { // GREAT_SWORD_BLOKING_WALK
						goto LABEL_120;
					}
				} else if (!sub_534340(v5)) {
					goto LABEL_120;
				}
				nox_xxx_aud_501960(894, v5, 0, 0);
				if (*(uint8_t*)(v5 + 8) & 4) {
					nox_xxx_playerSetState_4FA020((uint32_t*)v5, 21);
				} else {
					nox_xxx_monsterAction_50A360(v5, 23);
				}
				v32 = nox_xxx_gamedataGetFloat_419D40("ItemDamageFromBlockPercentage");
				v48 = v32 * (double)a4;
				sub_4E22A0(v5, a2, a3, 134184960, v48, v27);
				return 0;
			}
		M_LABEL_78:
			v25 = LODWORD(a5);
			if (LODWORD(a5) != 9 && LODWORD(a5) != 17) { // Blocking
				nox_xxx_aud_501960(878, v5, 0, 0);
				if ((*(uint8_t*)(v9 + 8) & 1) && (!(*(uint8_t*)(v9 + 12) & 0x70))) {
					nox_xxx_projectileReflect_4E0A70(v9, v5);
					if ((*(uint8_t*)(v9 + 8) & 1) && (!(*(uint8_t*)(v9 + 12) & 2))) {
						nox_xxx_unitClearOwner_4EC300(v9);
						nox_xxx_unitSetOwner_4EC290(v5, v9);
					}
				}
				v26 = nox_xxx_gamedataGetFloat_419D40("ItemDamageFromBlockPercentage");
				v46 = v26 * (double)a4;
				sub_4E2330(v5, a2, a3, 2, v46, v25);
				return 0;
			}
		}
	}
LABEL_120:
	switch (LODWORD(a5)) {
	case 0:
	case 3:
	case 7:
	case 8:
	case 0xA:
	case 0xB:
		v51 = (1.0 - v53) * (double)a4;
		nox_xxx_playerDecrementHPMana_4E20F0(v5, (int)&a1, v51);
		v33 = a4;
		v42 = a5;
		nox_xxx_playerDamageItems_4E2180(v5, a2, a3, a4 - a1, a5);
		v43 = *(uint32_t*)(v5 + 8);
		if (v43 & 4) {
			if (!*(uint32_t*)(v12 + 304)) {
				*(uint32_t*)(v12 + 304) = 2;
				*(float*)(v12 + 300) = v42;
			}
		} else if (v43 & 2 && !*(uint32_t*)(v12 + 2188)) {
			*(uint32_t*)(v12 + 2188) = 2;
			*(float*)(v12 + 2184) = v42;
		}
		break;
	case 1:
	case 0xC:
		v33 = a4;
		a1 = a4;
		nox_xxx_playerDamageItems_4E2180(v5, a2, a3, a4, a5);
		v34 = *(uint32_t*)(v5 + 8);
		if (v34 & 4) {
			if (!*(uint32_t*)(v12 + 304)) {
				v36 = a5;
				*(uint32_t*)(v12 + 304) = 2;
				*(float*)(v12 + 300) = v36;
			}
		} else if (v34 & 2 && !*(uint32_t*)(v12 + 2188)) {
			v37 = a5;
			*(uint32_t*)(v12 + 2188) = 2;
			*(float*)(v12 + 2184) = v37;
		}
		break;
	case 2:
		v50 = (1.0 - v53 * 0.5) * (double)a4;
		nox_xxx_playerDecrementHPMana_4E20F0(v5, (int)&a1, v50);
		v33 = a4;
		nox_xxx_playerDamageItems_4E2180(v5, a2, a3, a4 - a1, COERCE_FLOAT(2));
		v41 = *(uint32_t*)(v5 + 8);
		if (v41 & 4) {
			if (!*(uint32_t*)(v12 + 304)) {
				*(uint32_t*)(v12 + 304) = 2;
				*(uint32_t*)(v12 + 300) = 2;
			}
		} else if (v41 & 2 && !*(uint32_t*)(v12 + 2188)) {
			*(uint32_t*)(v12 + 2188) = 2;
			*(uint32_t*)(v12 + 2184) = 2;
		}
		break;
	case 4:
	case 5:
	case 6:
	case 0xE:
	case 0xF:
	case 0x10:
		v38 = *(uint32_t*)(v5 + 8);
		v33 = a4;
		a1 = a4;
		if (v38 & 4) {
			if (!*(uint32_t*)(v12 + 304)) {
				v39 = a5;
				*(uint32_t*)(v12 + 304) = 2;
				*(float*)(v12 + 300) = v39;
			}
		} else if (v38 & 2 && !*(uint32_t*)(v12 + 2188)) {
			v40 = a5;
			*(uint32_t*)(v12 + 2188) = 2;
			*(float*)(v12 + 2184) = v40;
		}
		break;
	case 9:
	case 0x11:
		v35 = sub_4E2220(v5);
		v49 = v35 * (double)a4;
		nox_xxx_playerDecrementHPMana_4E20F0(v5, (int)&a1, v49);
		v33 = a4;
		nox_xxx_playerDamageItems_4E2180(v5, a2, a3, a4, a5);
		v34 = *(uint32_t*)(v5 + 8);
		if (v34 & 4) {
			if (!*(uint32_t*)(v12 + 304)) {
				v36 = a5;
				*(uint32_t*)(v12 + 304) = 2;
				*(float*)(v12 + 300) = v36;
			}
		} else if (v34 & 2 && !*(uint32_t*)(v12 + 2188)) {
			v37 = a5;
			*(uint32_t*)(v12 + 2188) = 2;
			*(float*)(v12 + 2184) = v37;
		}
		break;
	default:
		v33 = a4;
		a1 = a4;
		break;
	}
	if (v33 > 0 && !a1) {
		a1 = 1;
	}
	if (nox_common_getEngineFlag(NOX_ENGINE_FLAG_GODMODE) && *(uint8_t*)(v5 + 8) & 4) {
		return 1;
	}
	if (nox_common_gameFlags_check_40A5C0(4096)) {
		v44 = a1;
		v52 = sub_4E40B0() * (double)a1;
		v45 = nox_float2int(v52);
		a1 = v45;
		if (v44 > 0 && v45 < 1) {
			v45 = 1;
			a1 = 1;
		}
	} else {
		v45 = a1;
	}
	return nox_xxx_damageDefaultProc_4E0B30(v5, a2, a3, v45, SLODWORD(a5));
}

nox_server_netCodeCacheStruct nox_server_netCodeCache;

