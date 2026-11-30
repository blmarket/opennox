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

// Batch 306 functions (nox_xxx_guiEnchantment_41B9C0..nox_xxx_monsterPolygonEnter_421FF0) ported to globals306.go.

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
