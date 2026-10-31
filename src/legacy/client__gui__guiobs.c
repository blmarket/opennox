#include "client__gui__window.h"
#include "common__strman.h"

#include "GAME1_2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "client__gui__gamewin__gamewin.h"

extern uint32_t dword_5d4594_1193712;
extern uint32_t dword_8531A0_2576;
extern int nox_win_width;
extern int nox_win_height;

//----- (0048C980) --------------------------------------------------------
int sub_48C980() {
	*getMemU32Ptr(0x5D4594, 1193716) = nox_xxx_gLoadImg_42F970("ObserverIcon");
	dword_5d4594_1193712 = nox_window_new(0, 136, nox_win_width - 50, nox_win_height / 2 - 100, 50, 50, 0);
	nox_xxx_wndSetIcon_46AE60(*(int*)&dword_5d4594_1193712, *getMemIntPtr(0x5D4594, 1193716));
	nox_window_set_all_funcs(*(uint32_t**)&dword_5d4594_1193712, 0, sub_48C9F0, 0);
	return 1;
}
