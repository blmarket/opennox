#include "client__draw__arrowdraw.h"
#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME2_3.h"
#include "client__draw__slavedraw.h"

//----- (004B7920) --------------------------------------------------------
int nox_thing_arrow_draw(int* a1, nox_drawable* dr) {
	int v2;       // eax
	int v3;       // edi
	uint32_t* v4; // edi
	int v5;       // eax

	uint32_t* a2 = dr;

	v2 = *getMemU32Ptr(0x5D4594, 1313720);
	if (!*getMemU32Ptr(0x5D4594, 1313720)) {
		v2 = nox_xxx_getTTByNameSpriteMB_44CFC0("ArrowTailLink");
		*getMemU32Ptr(0x5D4594, 1313720) = v2;
	}
	v3 = a2[81];
	if ((a2[3] - v3) * (a2[3] - v3) + (a2[4] - a2[82]) * (a2[4] - a2[82]) > 200) {
		v4 = (uint32_t*)nox_xxx_spriteLoadAdd_45A360_drawable(v2, v3, a2[82]);
		v4[108] = a2[3];
		v4[109] = a2[4];
		nox_xxx_sprite_45A110_drawable(v4);
		v5 = a2[4];
		a2[81] = a2[3];
		a2[82] = v5;
		nox_xxx_spriteTransparentDecay_49B950(v4, gameFPS() / 3u);
	}
	return nox_thing_slave_draw(a1, dr);
}

//----- (004B79D0) --------------------------------------------------------
int nox_thing_weak_arrow_draw(int* a1, nox_drawable* dr) {
	int v2;       // eax
	int v3;       // edi
	uint32_t* v4; // edi
	int v5;       // eax

	uint32_t* a2 = dr;

	v2 = *getMemU32Ptr(0x5D4594, 1313724);
	if (!*getMemU32Ptr(0x5D4594, 1313724)) {
		v2 = nox_xxx_getTTByNameSpriteMB_44CFC0("WeakArrowTailLink");
		*getMemU32Ptr(0x5D4594, 1313724) = v2;
	}
	v3 = a2[81];
	if ((a2[3] - v3) * (a2[3] - v3) + (a2[4] - a2[82]) * (a2[4] - a2[82]) > 200) {
		v4 = (uint32_t*)nox_xxx_spriteLoadAdd_45A360_drawable(v2, v3, a2[82]);
		v4[108] = a2[3];
		v4[109] = a2[4];
		nox_xxx_sprite_45A110_drawable(v4);
		v5 = a2[4];
		a2[81] = a2[3];
		a2[82] = v5;
		nox_xxx_spriteTransparentDecay_49B950(v4, gameFPS() / 3u);
	}
	return nox_thing_slave_draw(a1, dr);
}
