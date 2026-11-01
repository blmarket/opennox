#include "client__draw__staticdraw.h"
#include "GAME1_2.h"
#include "GAME3_1.h"
#include "client__draw__parse__parse.h"
#include "operators.h"

//----- (004BCC20) --------------------------------------------------------
int nox_thing_static_draw(uint32_t* a1, nox_drawable* dr) {
	if (!(dr->flags28 & 0x40000) || dr->flags30 & 0x1000000) {
		nox_xxx_drawObject_4C4770_draw(a1, dr, ((nox_thing_static_draw_t*)dr->field_76)->img);
	}
	return 1;
}

//----- (004BCC60) --------------------------------------------------------
int nox_thing_static_random_draw(uint32_t* a1, nox_drawable* dr) {
	nox_xxx_drawObject_4C4770_draw(a1, dr, ((nox_thing_static_random_draw_t*)dr->field_76)->images[dr->field_77]);
	return 1;
}

//----- (0044BFD0) --------------------------------------------------------
bool nox_things_static_random_draw_parse(nox_thing* obj, nox_memfile* f, char* attr_value) {
	obj->draw_func = nox_thing_static_random_draw;
	obj->field_5c = nox_xxx_spriteLoadStaticRandomData_44C000(attr_value, f);

	return obj->field_5c != 0;
}
