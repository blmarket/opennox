#include <math.h>

#include "client__draw__fx.h"
#include "common__random.h"

#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME3_1.h"
#include "operators.h"

//----- (00499950) --------------------------------------------------------
int sub_499950(int a1, int2* a2, int2* a3, unsigned short a4, char a5) {
	int result; // eax
	int v6;     // esi

	result = nox_xxx_spriteLoadAdd_45A360_drawable(a1, a2->field_0, a2->field_4);
	v6 = result;
	if (result) {
		*(uint32_t*)(result + 104) = a4;
		*(uint8_t*)(result + 296) = a5;
		*(uint16_t*)(result + 440) = a4;
		*(uint8_t*)(result + 442) =
			nox_common_randomIntMinMax_415FF0(3, 10, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 406);
		*(int2*)(v6 + 432) = *a3;
		nox_xxx_sprite_45A110_drawable((uint32_t*)v6);
	}
	return result;
}

//----- (004999D0) --------------------------------------------------------
int nox_xxx_makeLightningParticles_4999D0(int a1, int2* a2, int2* a3) {
	int2* v3;     // ebp
	int v4;       // esi
	int v5;       // edi
	long long v6; // rax
	int v7;       // ebx
	int v8;       // ecx
	int v9;       // esi
	int v10;      // edi
	int v11;      // eax
	int v12;      // ebp
	int v14;      // [esp+10h] [ebp-Ch]
	int v15;      // [esp+14h] [ebp-8h]
	int v16;      // [esp+18h] [ebp-4h]
	int2* v17;    // [esp+28h] [ebp+Ch]

	v3 = a2;
	v4 = a3->field_0 - a2->field_0;
	v5 = a3->field_4 - a2->field_4;
	v14 = a3->field_0 - a2->field_0;
	v15 = v5;
	v6 = (long long)sqrt((double)(v4 * v4 + v5 * v5));
	v7 = v6;
	v16 = v6;
	if ((int)v6 > 0) {
		LODWORD(v6) = nox_common_randomIntMinMax_415FF0(0, v6, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 437);
		v8 = v6;
		v17 = (int2*)v6;
		if ((int)v6 <= v7) {
			while (1) {
				v9 = v3->field_0 + v4 * v8 / v7;
				v10 = v3->field_4 + v5 * v8 / v7;
				v11 = nox_xxx_spriteLoadAdd_45A360_drawable(a1, v9, v10);
				v12 = v11;
				if (v11) {
					if (v11 != -432) {
						*(uint32_t*)(v11 + 432) = v9 << 12;
						*(uint32_t*)(v11 + 436) = v10 << 12;
						*(uint8_t*)(v11 + 299) =
							nox_common_randomIntMinMax_415FF0(0, 255, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 458);
						*(uint32_t*)(v12 + 440) =
							nox_common_randomIntMinMax_415FF0(1, 3000, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 461);
						*(uint32_t*)(v12 + 448) =
							gameFrame() +
							nox_common_randomIntMinMax_415FF0(5, 20, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 464);
						*(uint32_t*)(v12 + 444) = gameFrame();
					}
					*(uint16_t*)(v12 + 104) =
						nox_common_randomIntMinMax_415FF0(15, 30, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 471);
					*(uint8_t*)(v12 + 296) =
						nox_common_randomIntMinMax_415FF0(-4, 4, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 472);
					nox_xxx_sprite_45A110_drawable((uint32_t*)v12);
					v7 = v16;
				}
				LODWORD(v6) = nox_common_randomIntMinMax_415FF0(8, 100, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 439);
				v17 = (int2*)((char*)v17 + v6);
				if ((int)v17 > v7) {
					break;
				}
				v3 = a2;
				v4 = v14;
				v5 = v15;
				v8 = (int)v17;
			}
		}
	}
	return v6;
}

//----- (00499E70) --------------------------------------------------------
int nox_xxx_draw_499E70(int a1, int a2, int a3, int a4, int a5, int a6, int a7) {
	int v7;     // edi
	int v8;     // esi
	char v9;    // bl
	int v10;    // ebp
	int v11;    // eax
	int result; // eax
	int v13;    // [esp+10h] [ebp-4h]

	v13 = 100;
	do {
		if (a6 == 2) {
			v7 = a3;
			v8 = a2 + nox_common_randomIntMinMax_415FF0(0, a4, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 555);
		} else {
			v8 = a2;
			v7 = a3 + nox_common_randomIntMinMax_415FF0(0, a5, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 563);
		}
		v9 = nox_common_randomIntMinMax_415FF0(2, 5, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 568);
		v10 = nox_common_randomIntMinMax_415FF0(-40, -20, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 571);
		if (a7 == 1) {
			v11 = nox_common_randomIntMinMax_415FF0(-20, 0, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 573);
		} else {
			v11 = nox_common_randomIntMinMax_415FF0(0, 20, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 575);
		}
		nox_client_newScreenParticle_431540(a1, v8, v7, v11, v10, 1, v9, 0, 0, 1);
		result = --v13;
	} while (v13);
	return result;
}

//----- (0049A150) --------------------------------------------------------
int sub_49A150(int2* a1, int a2, unsigned char a3) {
	int v3;     // ebx
	int result; // eax
	int v5;     // ebp
	int v6;     // eax
	int v7;     // esi
	int v8;     // [esp+1Ch] [ebp+Ch]

	v3 = 2400 * a3 / 255 + 200;
	result = 84215050 * a3;
	v5 = 10 * a3 / 255 + 5;
	if (180 * a3 / 255 + 10 > 0) {
		v8 = 180 * a3 / 255 + 10;
		do {
			v6 = nox_xxx_spriteLoadAdd_45A360_drawable(a2, a1->field_0, a1->field_4);
			v7 = v6;
			if (v6) {
				if (v6 != -432) {
					*(uint32_t*)(v6 + 432) = *(uint32_t*)(v6 + 12) << 12;
					*(uint32_t*)(v6 + 436) = *(uint32_t*)(v6 + 16) << 12;
					*(uint8_t*)(v6 + 299) =
						nox_common_randomIntMinMax_415FF0(0, 255, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 822);
					*(uint32_t*)(v7 + 440) =
						nox_common_randomIntMinMax_415FF0(1, v3, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 825);
					*(uint32_t*)(v7 + 448) =
						gameFrame() +
						nox_common_randomIntMinMax_415FF0(v5, 96, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 828);
					*(uint32_t*)(v7 + 444) = gameFrame();
				}
				*(uint16_t*)(v7 + 104) =
					nox_common_randomIntMinMax_415FF0(5, 15, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 834);
				*(uint16_t*)(v7 + 106) = 0;
				*(uint8_t*)(v7 + 296) =
					nox_common_randomIntMinMax_415FF0(0, 8, "C:\\NoxPost\\src\\client\\Draw\\Fx.c", 836);
				nox_xxx_sprite_45A110_drawable((uint32_t*)v7);
			}
			result = --v8;
		} while (v8);
	}
	return result;
}
