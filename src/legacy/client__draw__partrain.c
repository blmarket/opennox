#include "client__draw__partrain.h"
#include "client__draw__lvupdraw.h"
#include "common__random.h"

#include "GAME1.h"
#include "GAME2.h"

//----- (004B7700) --------------------------------------------------------
int nox_thing_levelup_draw(int a1, nox_drawable* dr) {
	int v2; // eax

	v2 = *getMemU32Ptr(0x5D4594, 1313708);
	if (!*getMemU32Ptr(0x5D4594, 1313708)) {
		v2 = nox_xxx_getTTByNameSpriteMB_44CFC0("RainOrbWhite");
		*getMemU32Ptr(0x5D4594, 1313708) = v2;
	}
	nox_thing_falling_sparks_draw_4B7740(v2, a1, dr);
	return 1;
}

//----- (004B77D0) --------------------------------------------------------
int nox_thing_oblivion_up_draw(int a1, nox_drawable* dr) {
	int v2; // eax

	v2 = *getMemU32Ptr(0x5D4594, 1313712);
	if (!*getMemU32Ptr(0x5D4594, 1313712)) {
		v2 = nox_xxx_getTTByNameSpriteMB_44CFC0("RainOrbBlue");
		*getMemU32Ptr(0x5D4594, 1313712) = v2;
	}
	nox_thing_falling_sparks_draw_4B7740(v2, a1, dr);
	return 1;
}
