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

//----- (0044B560) --------------------------------------------------------
bool nox_things_cond_animate_draw_parse(nox_thing* obj, nox_memfile* f, char* attr_value) {
	nox_thing_cond_animate_draw_t* v3;  // eax
	uint8_t* v6;                        // edi
	int i;                              // ebp
	unsigned char v9;                   // cl
	unsigned char v11;                  // cl
	void* v14;                          // eax
	int v16;                            // ecx
	char v18;                           // cl
	const char* v21;                    // [esp+18h] [ebp-10h]
	int v23;                            // [esp+20h] [ebp-8h]
	nox_thing_cond_animate_draw_t* v24; // [esp+24h] [ebp-4h]
	unsigned char v25;                  // [esp+30h] [ebp+8h]
	unsigned char v26;                  // [esp+30h] [ebp+8h]
	unsigned char v27;                  // [esp+30h] [ebp+8h]
	int v28;                            // [esp+34h] [ebp+Ch]

	v3 = calloc(1u, sizeof(nox_thing_cond_animate_draw_t));
	v3->size = 16;
	v24 = v3;
	v25 = nox_memfile_read_u8(f);
	v23 = v25;
	if ((int)v25 <= 0) {
		obj->field_5c = v3;
		obj->draw_func = &nox_thing_cond_animate_draw;
		obj->field_60 = 0;
		return 1;
	}
	v6 = attr_value;
	i = 0;
	while (1) {
		v9 = nox_memfile_read_u8(f);
		v3->count[i] = v9;
		v11 = nox_memfile_read_u8(f);
		v3->frame_dur[i] = v11;
		v26 = nox_memfile_read_u8(f);
		nox_memfile_read(v6, 1u, v26, f);
		v6[v26] = 0;
		v3->kind[i] = get_animation_kind_id_44B4C0(v6);
		v14 = calloc(v3->count[i], sizeof(nox_video_bag_image_t*));
		v3->images[i] = v14;
		if (!v14) {
			break;
		}
		v28 = 0;
		if (v3->count[i]) {
			do {
				v16 = nox_memfile_read_u32(f);
				*v6 = getMemByte(0x5D4594, 830836);
				if (v16 == -1) {
					v18 = nox_memfile_read_u8(f);
					LOBYTE(v21) = v18;
					v27 = nox_memfile_read_u8(f);
					nox_memfile_read(v6, 1u, v27, f);
					v16 = -1;
					v6[v27] = 0;
				}
				v3->images[i][v28++] = nox_xxx_readImgMB_42FAA0(v16, v21, v6);
			} while (v28 < v3->count[i]);
		}
		++i;
		if (i >= v23) {
			v3 = v24;
			obj->field_5c = v3;
			obj->draw_func = &nox_thing_cond_animate_draw;
			obj->field_60 = 0;
			return 1;
		}
	}
	return 0;
}
