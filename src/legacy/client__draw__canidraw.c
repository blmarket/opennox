#include "client__draw__canidraw.h"
#include "GAME1_2.h"
#include "GAME3_1.h"
#include "client__draw__parse__parse.h"
#include "common__random.h"
#include "operators.h"

//----- (004BC930) --------------------------------------------------------
int nox_thing_cond_animate_draw(unsigned int* a1, struct nox_drawable* dr) {
	nox_thing_cond_animate_draw_t* v2; // eax
	nox_video_bag_image_t** v3;        // edi
	int v4;                            // ecx
	int v5;                            // esi
	int v6;                            // edx
	int v7;                            // edx
	int v8;                            // edx
	signed int v10;                    // eax

	v2 = dr->field_76;
	if (dr->flags30 & 0x1000000) {
		v3 = v2->images[0];
		v4 = v2->count[0];
		v5 = v2->frame_dur[0];
		v6 = v2->kind[0];
	} else {
		v3 = v2->images[1];
		v4 = v2->count[1];
		v5 = v2->frame_dur[1];
		v6 = v2->kind[1];
	}
	v7 = v6 - 2;
	if (v7) {
		v8 = v7 - 2;
		if (v8) {
			if (v8 != 1) {
				return 0;
			}
			v10 = dr->field_77;
		} else {
			v10 = nox_common_randomIntMinMax_415FF0(0, v4, "C:\\NoxPost\\src\\client\\Draw\\CAniDraw.c", 57);
		}
	} else {
		v10 = (gameFrame() + dr->field_32) / (unsigned int)(v5 + 1);
		if (v10 >= v4) {
			v10 %= v4;
		}
	}
	nox_xxx_drawObject_4C4770_draw(a1, dr, v3[v10]);
	return 1;
}
