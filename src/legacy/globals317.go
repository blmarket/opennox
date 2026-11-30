package legacy

/*
#include <string.h>
#include "defs.h"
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
#include "common__crypt.h"
#include "operators.h"

extern uint32_t dword_5d4594_1568868;
extern unsigned int dword_5d4594_2650652;

extern uint32_t gameFPS();
extern int nox_common_randomInt_415FA0(int min, int max);
extern int nox_xxx_spellNameToN_4243F0(char* id);
extern char* nox_xxx_spellNameByN_424870(int ind);
extern int nox_xxx_xferReadScriptHandler_4F5580(int a1, char* a2);

static int g317_fread(void* p, uint32_t n) {
	return nox_xxx_fileReadWrite_426AC0_file3_fread((uint8_t*)p, n);
}
static int g317_is_readonly() {
	return nox_crypt_IsReadOnly() ? 1 : 0;
}
static int g317_call_xfer176(uint32_t* obj) {
	return ((int (*)(uint32_t*, uint32_t))obj[176])(obj, 0);
}
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func g317ReadWriteModif4(a1 uintptr) int32 {
	var v20 [20]byte
	var v21 [256]C.char
	if C.g317_is_readonly() != 0 {
		for i := uintptr(0); i < 4; i++ {
			var n uint8
			C.g317_fread(unsafe.Pointer(&n), 1)
			C.g317_fread(unsafe.Pointer(&v21[0]), C.uint32_t(n))
			v21[n] = 0
			v6 := C.nox_xxx_modifGetIdByName_413290(&v21[0])
			*(*uint32)(unsafe.Pointer(&v20[4*i])) = uint32(uintptr(unsafe.Pointer(C.nox_xxx_modifGetDescById_413330(v6))))
		}
		*(*uint16)(unsafe.Pointer(&v20[16])) = 0xFFFF
		*(*uint16)(unsafe.Pointer(&v20[18])) = 0xFFFF
		C.nox_xxx_modifSetItemAttrs_4E4990((*C.nox_object_t)(unsafe.Pointer(a1)), (*C.int)(unsafe.Pointer(&v20[0])))
	} else {
		arr := uintptr(*(*uint32)(unsafe.Pointer(a1 + 692)))
		for i := uintptr(0); i < 4; i++ {
			ent := uintptr(*(*uint32)(unsafe.Pointer(arr + 4*i)))
			if ent != 0 {
				strPtr := *(**C.char)(unsafe.Pointer(ent))
				n := uint8(C.strlen(strPtr))
				C.g317_fread(unsafe.Pointer(&n), 1)
				C.g317_fread(unsafe.Pointer(strPtr), C.uint32_t(n))
			} else {
				var n uint8
				C.g317_fread(unsafe.Pointer(&n), 1)
			}
		}
	}
	return 1
}

//export nox_xxx_XFerSpellReward_4F5F30
func nox_xxx_XFerSpellReward_4F5F30(a1 *C.int) C.int {
	a1u := (*[190]uint32)(unsafe.Pointer(a1))
	v1 := (*uint8)(unsafe.Pointer(uintptr(a1u[184])))
	v13 := a1u[34]
	var v10 int16 = 60
	C.g317_fread(unsafe.Pointer(&v10), 2)
	if v10 > 60 {
		return 0
	}
	if C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(a1)), C.int(v10)) == 0 {
		return 0
	}
	var v14 [128]C.char
	ro := C.g317_is_readonly() == 1
	if v10 >= 31 && ro {
		readSpell := func() (uint8, bool) {
			var n uint8
			C.g317_fread(unsafe.Pointer(&n), 1)
			if n >= 0x80 {
				return 0, false
			}
			C.g317_fread(unsafe.Pointer(&v14[0]), C.uint32_t(n))
			v14[n] = 0
			return uint8(C.nox_xxx_spellNameToN_4243F0(&v14[0])), true
		}
		if v10 >= 41 {
			sp, ok := readSpell()
			if !ok {
				return 0
			}
			*v1 = sp
		} else {
			if _, ok := readSpell(); !ok {
				return 0
			}
			v5, ok := readSpell()
			if !ok {
				return 0
			}
			v6, ok := readSpell()
			if !ok {
				return 0
			}
			*v1 = v5
			if v6 != 0 {
				*v1 = v6
			}
		}
	} else if v10 < 31 && ro {
		var v12, v9, v8, v11 uint8
		C.g317_fread(unsafe.Pointer(&v12), 1)
		C.g317_fread(unsafe.Pointer(&v9), 1)
		C.g317_fread(unsafe.Pointer(&v8), 1)
		if v9 >= 0x89 {
			v9 = 0
		}
		if v8 >= 0x89 {
			v8 = 0
		}
		*v1 = v9
		if v8 != 0 {
			*v1 = v8
		}
		if uint16(v10) == 10 {
			C.g317_fread(unsafe.Pointer(&v11), 1)
		}
	} else {
		C.strcpy(&v14[0], C.nox_xxx_spellNameByN_424870(C.int(*v1)))
		n := uint8(C.strlen(&v14[0]))
		C.g317_fread(unsafe.Pointer(&n), 1)
		C.g317_fread(unsafe.Pointer(&v14[0]), C.uint32_t(n))
	}
	if a1u[34] != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(v10), (*C.nox_object_t)(unsafe.Pointer(a1)), C.int(a1u[34])) == 0 {
			return 0
		}
	}
	a1u[34] = v13
	return 1
}

//export nox_xxx_XFerAbilityReward_4F6240
func nox_xxx_XFerAbilityReward_4F6240(a1 *C.int) C.int {
	a1u := (*[190]uint32)(unsafe.Pointer(a1))
	v1 := (*uint8)(unsafe.Pointer(uintptr(a1u[184])))
	v5 := a1u[34]
	var v4 int16 = 61
	C.g317_fread(unsafe.Pointer(&v4), 2)
	if v4 > 61 {
		return 0
	}
	if C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(a1)), C.int(v4)) == 0 {
		return 0
	}
	var v6 [128]C.char
	C.strcpy(&v6[0], C.nox_xxx_abilityGetName_425250(C.int(*v1)))
	n := uint8(C.strlen(&v6[0]))
	C.g317_fread(unsafe.Pointer(&n), 1)
	if n >= 0x80 {
		return 0
	}
	C.g317_fread(unsafe.Pointer(&v6[0]), C.uint32_t(n))
	v6[n] = 0
	*v1 = uint8(C.nox_xxx_abilityNameToN_424D80(&v6[0]))
	if a1u[34] != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(v4), (*C.nox_object_t)(unsafe.Pointer(a1)), C.int(a1u[34])) == 0 {
			return 0
		}
	}
	a1u[34] = v5
	return 1
}

//export nox_xxx_XFerFieldGuide_4F6390
func nox_xxx_XFerFieldGuide_4F6390(a1 *C.int) C.int {
	a1u := (*[190]uint32)(unsafe.Pointer(a1))
	v2 := (*C.char)(unsafe.Pointer(uintptr(a1u[184])))
	v3 := a1u[34]
	var v5 int16 = 60
	C.g317_fread(unsafe.Pointer(&v5), 2)
	if v5 > 60 {
		return 0
	}
	if C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(a1)), C.int(v5)) == 0 {
		return 0
	}
	if C.g317_is_readonly() != 0 {
		var n uint8
		C.g317_fread(unsafe.Pointer(&n), 1)
		if n >= 0x40 {
			return 0
		}
		C.g317_fread(unsafe.Pointer(v2), C.uint32_t(n))
		*(*uint8)(unsafe.Add(unsafe.Pointer(v2), uintptr(n))) = 0
	} else {
		n := uint8(C.strlen(v2))
		C.g317_fread(unsafe.Pointer(&n), 1)
		C.g317_fread(unsafe.Pointer(v2), C.uint32_t(n))
	}
	if a1u[34] != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(v5), (*C.nox_object_t)(unsafe.Pointer(a1)), C.int(a1u[34])) == 0 {
			return 0
		}
	}
	a1u[34] = v3
	return 1
}

//export nox_xxx_XFerWeapon_4F64A0
func nox_xxx_XFerWeapon_4F64A0(a1 C.int) C.int {
	p := uintptr(uint32(a1))
	v19 := *(*uint32)(unsafe.Pointer(p + 136))
	var v17 int16 = 64
	C.g317_fread(unsafe.Pointer(&v17), 2)
	if v17 > 64 {
		return 0
	}
	if C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(p)), C.int(v17)) == 0 {
		return 0
	}
	if v17 < 11 && C.g317_is_readonly() == 1 {
		var v20 [20]byte
		C.nox_xxx_modifSetItemAttrs_4E4990((*C.nox_object_t)(unsafe.Pointer(p)), (*C.int)(unsafe.Pointer(&v20[0])))
		return 1
	}
	g317ReadWriteModif4(p)
	if v17 >= 41 {
		f8 := *(*uint32)(unsafe.Pointer(p + 8))
		f12 := *(*uint32)(unsafe.Pointer(p + 12))
		v7 := (f8&0x1000) != 0 && (f12&0x47F0000) != 0
		if (v17 >= 62 || (f8&0x1000) == 0 || (f12&0x4000000) == 0) && v7 {
			v8 := uintptr(*(*uint32)(unsafe.Pointer(p + 736)))
			v14 := *(*uint8)(unsafe.Pointer(v8 + 108))
			v15 := *(*uint8)(unsafe.Pointer(v8 + 109))
			v9 := v15
			v16 := *(*int32)(unsafe.Pointer(v8 + 112))
			v10 := v16
			C.g317_fread(unsafe.Pointer(&v14), 1)
			C.g317_fread(unsafe.Pointer(&v15), 1)
			if v17 >= 61 {
				C.g317_fread(unsafe.Pointer(&v16), 4)
			}
			if !bool(C.nox_common_gameFlags_check_40A5C0(4096)) || (v14 <= v9 && v16 >= 0 && v16 <= v10 && v9 == v15) {
				*(*uint8)(unsafe.Pointer(v8 + 108)) = v14
				*(*uint8)(unsafe.Pointer(v8 + 109)) = v15
				*(*int32)(unsafe.Pointer(v8 + 112)) = v16
			} else {
				*(*uint8)(unsafe.Pointer(v8 + 108)) = 0
				*(*uint8)(unsafe.Pointer(v8 + 109)) = v9
				*(*int32)(unsafe.Pointer(v8 + 112)) = 0
			}
		}
	}
	if v17 >= 42 {
		hp := uint16(C.nox_xxx_unitGetHP_4EE780((*C.nox_object_t)(unsafe.Pointer(p))))
		C.g317_fread(unsafe.Pointer(&hp), 2)
		hpPtr := uintptr(*(*uint32)(unsafe.Pointer(p + 556)))
		maxHP := *(*uint16)(unsafe.Pointer(hpPtr + 4))
		if hp > maxHP {
			hp = maxHP
		}
		if C.g317_is_readonly() == 1 {
			if C.nox_xxx_gameIsSwitchToSolo_4DB240() == 1 || C.nox_xxx_gameIsNotMultiplayer_4DB250() == 1 ||
				(bool(C.nox_common_gameFlags_check_40A5C0(4096)) && C.sub_419EA0() != 0) {
				C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(unsafe.Pointer(p)), C.uint16_t(hp))
			} else {
				v13 := C.nox_xxx_getProjectileClassById_413250(C.int(*(*uint16)(unsafe.Pointer(p + 4))))
				if v13 != nil {
					defHP := *(*uint16)(unsafe.Add(unsafe.Pointer(v13), 52))
					*(*uint16)(unsafe.Pointer(hpPtr + 4)) = defHP
					*(*uint16)(unsafe.Pointer(hpPtr + 2)) = defHP
					C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(unsafe.Pointer(p)), C.uint16_t(defHP))
				}
			}
		}
	}
	if uint16(v17) == 63 {
		var dummy uint8
		C.g317_fread(unsafe.Pointer(&dummy), 1)
	}
	if v17 >= 64 {
		C.g317_fread(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p+748)))+4), 4)
	}
	if f136 := *(*uint32)(unsafe.Pointer(p + 136)); f136 != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(v17), (*C.nox_object_t)(unsafe.Pointer(p)), C.int(f136)) == 0 {
			return 0
		}
	}
	*(*uint32)(unsafe.Pointer(p + 136)) = v19
	return 1
}

//export nox_xxx_XFerArmor_4F6860
func nox_xxx_XFerArmor_4F6860(a1 C.int) C.int {
	p := uintptr(uint32(a1))
	v14 := *(*uint32)(unsafe.Pointer(p + 136))
	var v10 int16 = 62
	C.g317_fread(unsafe.Pointer(&v10), 2)
	if v10 > 62 {
		return 0
	}
	if C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(p)), C.int(v10)) == 0 {
		return 0
	}
	if v10 < 11 && C.g317_is_readonly() == 1 {
		var v15 [20]byte
		C.nox_xxx_modifSetItemAttrs_4E4990((*C.nox_object_t)(unsafe.Pointer(p)), (*C.int)(unsafe.Pointer(&v15[0])))
		return 1
	}
	g317ReadWriteModif4(p)
	if v10 >= 41 {
		hp := uint16(C.nox_xxx_unitGetHP_4EE780((*C.nox_object_t)(unsafe.Pointer(p))))
		C.g317_fread(unsafe.Pointer(&hp), 2)
		hpPtr := uintptr(*(*uint32)(unsafe.Pointer(p + 556)))
		maxHP := *(*uint16)(unsafe.Pointer(hpPtr + 4))
		if hp > maxHP {
			hp = maxHP
		}
		if C.g317_is_readonly() == 1 {
			if C.nox_xxx_gameIsSwitchToSolo_4DB240() == 1 || C.nox_xxx_gameIsNotMultiplayer_4DB250() == 1 ||
				(bool(C.nox_common_gameFlags_check_40A5C0(4096)) && C.sub_419EA0() != 0) {
				C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(unsafe.Pointer(p)), C.uint16_t(hp))
			} else {
				v9 := C.nox_xxx_equipClothFindDefByTT_413270(C.int(*(*uint16)(unsafe.Pointer(p + 4))))
				if v9 != nil {
					defHP := *(*uint16)(unsafe.Add(unsafe.Pointer(v9), 52))
					*(*uint16)(unsafe.Pointer(hpPtr + 4)) = defHP
					*(*uint16)(unsafe.Pointer(hpPtr + 2)) = defHP
					C.nox_xxx_unitSetHP_4E4560((*C.nox_object_t)(unsafe.Pointer(p)), C.uint16_t(defHP))
				}
			}
		}
	}
	if uint16(v10) == 61 {
		var dummy uint8
		C.g317_fread(unsafe.Pointer(&dummy), 1)
	}
	if v10 >= 62 {
		C.g317_fread(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p+748)))+4), 4)
	}
	if f136 := *(*uint32)(unsafe.Pointer(p + 136)); f136 != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(v10), (*C.nox_object_t)(unsafe.Pointer(p)), C.int(f136)) == 0 {
			return 0
		}
	}
	*(*uint32)(unsafe.Pointer(p + 136)) = v14
	return 1
}

//export nox_xxx_XFerAmmo_4F6B20
func nox_xxx_XFerAmmo_4F6B20(a1 *C.int) C.int {
	p := uintptr(unsafe.Pointer(a1))
	a1u := (*[190]uint32)(unsafe.Pointer(a1))
	v15 := uintptr(a1u[184])
	v17 := a1u[34]
	var v16 int16 = 60
	C.g317_fread(unsafe.Pointer(&v16), 2)
	if v16 > 60 {
		return 0
	}
	if C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(a1)), C.int(v16)) == 0 {
		return 0
	}
	g317ReadWriteModif4(p)
	if C.g317_is_readonly() != 0 {
		var v13, v12 uint8
		C.g317_fread(unsafe.Pointer(&v13), 1)
		C.g317_fread(unsafe.Pointer(&v12), 1)
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
			*(*uint8)(unsafe.Pointer(v15 + 2)) = 0
		}
		*(*uint8)(unsafe.Pointer(v15 + 1)) = v13
		*(*uint8)(unsafe.Pointer(v15)) = v12
	} else {
		C.g317_fread(unsafe.Pointer(v15+1), 1)
		C.g317_fread(unsafe.Pointer(v15), 1)
	}
	if a1u[34] != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(v16), (*C.nox_object_t)(unsafe.Pointer(a1)), C.int(a1u[34])) == 0 {
			return 0
		}
	}
	a1u[34] = v17
	return 1
}

//export nox_xxx_XFerTeam_4F6D20
func nox_xxx_XFerTeam_4F6D20(a1 *C.int) C.int {
	p := uintptr(unsafe.Pointer(a1))
	a1u := (*[190]uint32)(unsafe.Pointer(a1))
	v10 := a1u[34]
	var v9 int16 = 60
	C.g317_fread(unsafe.Pointer(&v9), 2)
	if v9 > 60 {
		return 0
	}
	if C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(a1)), C.int(v9)) == 0 {
		return 0
	}
	g317ReadWriteModif4(p)
	if C.g317_is_readonly() != 0 && (a1u[2]&0x10000000) != 0 {
		v7 := (*[2]uint32)(unsafe.Pointer(uintptr(a1u[187])))
		v7[0] = a1u[14]
		v7[1] = a1u[15]
	}
	if a1u[34] != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(v9), (*C.nox_object_t)(unsafe.Pointer(a1)), C.int(a1u[34])) == 0 {
			return 0
		}
	}
	a1u[34] = v10
	return 1
}

//export nox_xxx_XFerGold_4F6EC0
func nox_xxx_XFerGold_4F6EC0(a1 C.int) C.int {
	p := uintptr(uint32(a1))
	v2 := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 692))))
	v3 := *(*uint32)(unsafe.Pointer(p + 136))
	var ver int16 = 60
	C.g317_fread(unsafe.Pointer(&ver), 2)
	if ver > 60 {
		return 0
	}
	if C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(p)), C.int(ver)) == 0 {
		return 0
	}
	C.g317_fread(v2, 4)
	if f136 := *(*uint32)(unsafe.Pointer(p + 136)); f136 != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(ver), (*C.nox_object_t)(unsafe.Pointer(p)), C.int(f136)) == 0 {
			return 0
		}
	}
	*(*uint32)(unsafe.Pointer(p + 136)) = v3
	return 1
}

//export nox_xxx_XFerObelisk_4F6F60
func nox_xxx_XFerObelisk_4F6F60(a1 *C.int) C.int {
	a1u := (*[190]uint32)(unsafe.Pointer(a1))
	v2 := unsafe.Pointer(uintptr(a1u[187]))
	v3 := a1u[34]
	var v8 int16 = 61
	C.g317_fread(unsafe.Pointer(&v8), 2)
	if v8 > 61 {
		return 0
	}
	if C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(a1)), C.int(v8)) == 0 {
		return 0
	}
	if v8 >= 61 {
		var flag uint8
		C.g317_fread(v2, 4)
		if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			v5 := C.nox_xxx_netSpriteByCodeStatic_45A720(C.int(a1u[10]))
			if v5 != nil {
				for v6 := C.nox_xxx_cliFirstMinimapObj_459EB0(); v6 != nil; v6 = (*C.nox_drawable)(unsafe.Pointer(uintptr(uint32(C.nox_xxx_cliNextMinimapObj_459EC0(C.int(uintptr(unsafe.Pointer(v6)))))))) {
					if unsafe.Pointer(v6) == unsafe.Pointer(v5) {
						flag = 1
						break
					}
				}
			}
		}
		C.g317_fread(unsafe.Pointer(&flag), 1)
	}
	if a1u[34] != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(v8), (*C.nox_object_t)(unsafe.Pointer(a1)), C.int(a1u[34])) == 0 {
			return 0
		}
	}
	a1u[34] = v3
	return 1
}

//export nox_xxx_XFerToxicCloud_4F70A0
func nox_xxx_XFerToxicCloud_4F70A0(a1 C.int) C.int {
	p := uintptr(uint32(a1))
	v2 := unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 748))))
	v3 := *(*uint32)(unsafe.Pointer(p + 136))
	var ver int16 = 61
	C.g317_fread(unsafe.Pointer(&ver), 2)
	if ver > 61 || ver <= 0 {
		return 0
	}
	if C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(p)), C.int(ver)) == 0 {
		return 0
	}
	C.g317_fread(v2, 4)
	if f136 := *(*uint32)(unsafe.Pointer(p + 136)); f136 != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(ver), (*C.nox_object_t)(unsafe.Pointer(p)), C.int(f136)) == 0 {
			return 0
		}
	}
	*(*uint32)(unsafe.Pointer(p + 136)) = v3
	return 1
}

//export nox_xxx_XFerMonsterGen_4F7130
func nox_xxx_XFerMonsterGen_4F7130(a1 *C.int) C.int {
	a1u := (*[192]uint32)(unsafe.Pointer(a1))
	v1 := uintptr(a1u[187])
	v33 := a1u[34]
	v3 := uintptr(a1u[189])
	var v29 int16 = 63
	C.g317_fread(unsafe.Pointer(&v29), 2)
	if v29 > 63 || v29 <= 0 || C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(a1)), C.int(v29)) == 0 {
		return 0
	}
	var v31 uint8 = 3
	C.g317_fread(unsafe.Pointer(&v31), 1)
	for i := uintptr(0); i < uintptr(v31); i++ {
		C.g317_fread(unsafe.Pointer(v1+80+i), 1)
	}
	C.g317_fread(unsafe.Pointer(v1+86), 1)
	C.g317_fread(unsafe.Pointer(v1+87), 1)
	C.g317_fread(unsafe.Pointer(v1+88), 4)
	scriptPtr := func(off uintptr) *C.char {
		if v3 == 0 {
			return nil
		}
		return (*C.char)(unsafe.Pointer(v3 + off))
	}
	C.nox_xxx_xferReadScriptHandler_4F5580(C.int(v1+48), scriptPtr(1920))
	C.nox_xxx_xferReadScriptHandler_4F5580(C.int(v1+56), scriptPtr(2048))
	C.nox_xxx_xferReadScriptHandler_4F5580(C.int(v1+72), scriptPtr(2176))
	C.nox_xxx_xferReadScriptHandler_4F5580(C.int(v1+64), scriptPtr(2304))
	if C.g317_is_readonly() != 0 {
		var v27 uint8
		C.g317_fread(unsafe.Pointer(&v27), 1)
		var v34 [256]C.char
		for v16 := uintptr(0); v16 < uintptr(v27); v16++ {
			var v30 uint8
			C.g317_fread(unsafe.Pointer(&v30), 1)
			for v17 := uintptr(0); v17 < uintptr(v30); v17++ {
				var v28 uint8
				C.g317_fread(unsafe.Pointer(&v28), 1)
				C.g317_fread(unsafe.Pointer(&v34[0]), C.uint32_t(v28))
				v34[v28] = 0
				v18 := C.nox_xxx_newObjectByTypeID_4E3810(&v34[0])
				if v18 == nil {
					return 0
				}
				var v26 uint16
				var crc uint32
				C.g317_fread(unsafe.Pointer(&v26), 2)
				C.nox_xxx_fileCryptReadCrcMB_426C20((*C.uint8_t)(unsafe.Pointer(&crc)), 4)
				if C.g317_call_xfer176((*C.uint32_t)(unsafe.Pointer(v18))) == 0 {
					return 0
				}
				*(*uint32)(unsafe.Pointer(v1 + 4*(v17+4*v16))) = uint32(uintptr(unsafe.Pointer(v18)))
			}
		}
	} else {
		var v26 uint8 = 3
		C.g317_fread(unsafe.Pointer(&v26), 1)
		for g := uintptr(0); g < 3; g++ {
			var cnt uint8
			for j := uintptr(0); j < 4; j++ {
				if *(*uint32)(unsafe.Pointer(v1 + 4*(4*g+j))) != 0 {
					cnt++
				}
			}
			C.g317_fread(unsafe.Pointer(&cnt), 1)
			for j := uintptr(0); j < 4; j++ {
				obj := *(*uint32)(unsafe.Pointer(v1 + 4*(4*g+j)))
				if obj != 0 {
					nm := C.nox_xxx_getUnitName_4E39D0((*C.nox_object_t)(unsafe.Pointer(uintptr(obj))))
					n := uint8(C.strlen(nm))
					C.g317_fread(unsafe.Pointer(&n), 1)
					C.g317_fread(unsafe.Pointer(nm), C.uint32_t(n))
					C.nox_xxx_xfer_saveObj_51DF90((*C.nox_object_t)(unsafe.Pointer(uintptr(obj))))
				}
			}
		}
	}
	if v29 >= 62 {
		var v26 uint8 = 3
		C.g317_fread(unsafe.Pointer(&v26), 1)
		for i := uintptr(0); i < uintptr(v26); i++ {
			C.g317_fread(unsafe.Pointer(v1+83+i), 1)
		}
	}
	if v29 >= 63 {
		C.g317_fread(unsafe.Pointer(v1+92), 4)
	}
	if a1u[34] != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(v29), (*C.nox_object_t)(unsafe.Pointer(a1)), C.int(a1u[34])) == 0 {
			return 0
		}
	}
	a1u[34] = v33
	return 1
}

//export nox_xxx_XFerRewardMarker_4F74D0
func nox_xxx_XFerRewardMarker_4F74D0(a1 *C.int) C.int {
	a1u := (*[190]uint32)(unsafe.Pointer(a1))
	v1 := uintptr(a1u[173])
	v24 := a1u[34]
	var v23 int16 = 63
	C.g317_fread(unsafe.Pointer(&v23), 2)
	if v23 > 63 || v23 <= 0 || C.nox_xxx_mapReadWriteObjData_4F4530((*C.nox_object_t)(unsafe.Pointer(a1)), C.int(v23)) == 0 {
		return 0
	}
	C.g317_fread(unsafe.Pointer(v1), 4)
	C.g317_fread(unsafe.Pointer(v1+4), 4)
	var v25 [256]C.char
	rwList := func(baseOff uintptr, maxN int, nameToN func(*C.char) int, nameByN func(int) *C.char) bool {
		var cnt uint16
		for i := 0; i < maxN; i++ {
			if *(*uint8)(unsafe.Pointer(v1 + baseOff + uintptr(i))) == 1 {
				cnt++
			}
		}
		C.g317_fread(unsafe.Pointer(&cnt), 2)
		if C.g317_is_readonly() != 0 {
			for i := uint16(0); i < cnt; i++ {
				var n uint8
				C.g317_fread(unsafe.Pointer(&n), 1)
				C.g317_fread(unsafe.Pointer(&v25[0]), C.uint32_t(n))
				v25[n] = 0
				idx := nameToN(&v25[0])
				if idx == 0 {
					return false
				}
				*(*uint8)(unsafe.Pointer(v1 + baseOff + uintptr(idx))) = 1
			}
		} else {
			for i := 0; i < maxN; i++ {
				if *(*uint8)(unsafe.Pointer(v1 + baseOff + uintptr(i))) != 0 {
					nm := nameByN(i)
					n := uint8(C.strlen(nm))
					C.g317_fread(unsafe.Pointer(&n), 1)
					C.g317_fread(unsafe.Pointer(nm), C.uint32_t(n))
				}
			}
		}
		return true
	}
	if !rwList(8, 137,
		func(s *C.char) int { return int(C.nox_xxx_spellNameToN_4243F0(s)) },
		func(i int) *C.char { return C.nox_xxx_spellNameByN_424870(C.int(i)) }) {
		return 0
	}
	if !rwList(145, 6,
		func(s *C.char) int { return int(C.nox_xxx_abilityNameToN_424D80(s)) },
		func(i int) *C.char { return C.nox_xxx_abilityGetName_425250(C.int(i)) }) {
		return 0
	}
	if !rwList(151, 41,
		func(s *C.char) int { return int(C.nox_xxx_guide_427010(s)) },
		func(i int) *C.char { return C.nox_xxx_guideNameByN_427230(C.int(i)) }) {
		return 0
	}
	C.g317_fread(unsafe.Pointer(v1+196), 4)
	C.g317_fread(unsafe.Pointer(v1+192), 4)
	C.g317_fread(unsafe.Pointer(v1+200), 4)
	C.g317_fread(unsafe.Pointer(v1+204), 4)
	C.g317_fread(unsafe.Pointer(v1+208), 4)
	if v23 >= 62 {
		C.g317_fread(unsafe.Pointer(v1+212), 4)
	}
	if v23 >= 63 {
		C.g317_fread(unsafe.Pointer(v1+216), 1)
	}
	if a1u[34] != 0 && C.g317_is_readonly() == 1 {
		if C.nox_xxx_xfer_4F3E30(C.ushort(v23), (*C.nox_object_t)(unsafe.Pointer(a1)), C.int(a1u[34])) == 0 {
			return 0
		}
	}
	a1u[34] = v24
	return 1
}

//export nox_xxx_mapFindPlayerStart_4F7AB0
func nox_xxx_mapFindPlayerStart_4F7AB0(a1 *C.float2, a2p *C.nox_object_t) {
	if C.dword_5d4594_1568868 == 0 {
		s, freeS := alloc.CString("PlayerStart")
		C.dword_5d4594_1568868 = C.uint32_t(C.nox_xxx_getNameId_4E3AA0((*C.char)(unsafe.Pointer(s))))
		freeS()
	}
	if a2p == nil {
		return
	}
	a2 := uintptr(unsafe.Pointer(a2p))
	v16 := C.int(0)
	if C.nox_xxx_servObjectHasTeam_419130(C.int(a2+48)) != 0 {
		v16 = C.int(*(*uint8)(unsafe.Pointer(a2 + 52)))
		C.nox_xxx_getTeamByID_418AB0(v16)
	}
	v4 := int32(0)
	var v5 *C.nox_object_t
	v6 := C.nox_server_getFirstObject_4DA790()
	if v6 == nil {
		a1.field_0 = 2000.0
		a1.field_4 = 2000.0
		return
	}
	for v6 != nil {
		if uint32(*(*uint16)(unsafe.Add(unsafe.Pointer(v6), 4))) == uint32(C.dword_5d4594_1568868) {
			v5 = v6
			if C.sub_4F7CE0(C.int(uintptr(unsafe.Pointer(v6))), v16) != 0 {
				v4++
			}
		}
		v6 = C.nox_server_getNextObject_4DA7A0(v6)
	}
	if v4 == 0 {
		if v5 == nil {
			a1.field_0 = 2000.0
			a1.field_4 = 2000.0
			return
		}
		*a1 = *(*C.float2)(unsafe.Add(unsafe.Pointer(v5), 56))
		return
	}
	v17 := float32(0.0)
	var best *C.nox_object_t
	v8 := true
	for v9 := C.nox_server_getFirstObject_4DA790(); v9 != nil; v9 = C.nox_server_getNextObject_4DA7A0(v9) {
		if uint32(*(*uint16)(unsafe.Add(unsafe.Pointer(v9), 4))) == uint32(C.dword_5d4594_1568868) && C.sub_4F7CE0(C.int(uintptr(unsafe.Pointer(v9))), v16) != 0 {
			v15 := float32(10000000.0)
			for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
				if i != a2p && C.nox_xxx_unitIsEnemyTo_5330C0(a2p, i) != 0 {
					dx := float64(*(*float32)(unsafe.Add(unsafe.Pointer(v9), 56))) - float64(*(*float32)(unsafe.Add(unsafe.Pointer(i), 56)))
					dy := float64(*(*float32)(unsafe.Add(unsafe.Pointer(v9), 60))) - float64(*(*float32)(unsafe.Add(unsafe.Pointer(i), 60)))
					d2 := dy*dy + dx*dx
					if d2 < float64(v15) {
						v15 = float32(d2)
					}
					v8 = false
				}
			}
			if float64(v15) > float64(v17) {
				best = v9
				v17 = v15
			}
		}
	}
	if v8 || best == nil {
		v14 := C.nox_common_randomInt_415FA0(0, C.int(v4-1))
		for best = C.nox_server_getFirstObject_4DA790(); best != nil; best = C.nox_server_getNextObject_4DA7A0(best) {
			if uint32(*(*uint16)(unsafe.Add(unsafe.Pointer(best), 4))) == uint32(C.dword_5d4594_1568868) && C.sub_4F7CE0(C.int(uintptr(unsafe.Pointer(best))), v16) != 0 {
				if v14 == 0 {
					break
				}
				v14--
			}
		}
	}
	*a1 = *(*C.float2)(unsafe.Add(unsafe.Pointer(best), 56))
}

//export nox_xxx_playerRespawn_4F7EF0
func nox_xxx_playerRespawn_4F7EF0(a1p *C.nox_object_t) C.short {
	v2 := C.sub_416640()
	v1 := uintptr(unsafe.Pointer(v2))
	if a1p == nil {
		return C.short(v1)
	}
	p := uintptr(unsafe.Pointer(a1p))
	v3 := (*[140]uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(p + 748)))))
	v4 := uintptr(v3[69])
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && v3[137] != 0 {
		return C.short(v3[137])
	}
	if v4 != 0 {
		*(*uint32)(unsafe.Pointer(v4 + 4700)) = 0
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
		C.nox_xxx_playerMakeDefItems_4EF7D0(C.int(p), 1, 1)
		idx := uintptr(*(*uint8)(unsafe.Pointer(uintptr(v3[69]) + 2064)))
		*(*uint8)(unsafe.Add(unsafe.Pointer(v3), 452+idx)) = 0xFA
		s, freeS := alloc.CString("GeneralPrint:Respawn")
		C.nox_xxx_netPriMsgToPlayer_4DA2C0(a1p, (*C.char)(unsafe.Pointer(s)), 0)
		freeS()
		C.nox_xxx_aud_501960(1006, a1p, 0, 0)
	} else {
		C.nox_xxx_playerMakeDefItems_4EF7D0(C.int(p), 1, 0)
		C.nox_xxx_aud_501960(148, a1p, 0, 0)
	}
	if C.dword_5d4594_2650652 == 0 || *(*uint32)(unsafe.Add(unsafe.Pointer(v2), 58)) != 0 {
		C.nox_xxx_respawnPlayerImpl_53FBC0((*C.float)(unsafe.Pointer(p+56)), C.int(*(*int16)(unsafe.Pointer(p + 124))))
	}
	var v9 C.float2
	v9.field_0 = C.float(*(*float32)(unsafe.Pointer(p + 56)))
	v9.field_4 = C.float(*(*float32)(unsafe.Pointer(p + 60)))
	if bool(C.nox_common_gameFlags_check_40A5C0(4096)) && v3[77] != 0 {
		sub_4F80C0(C.int(v3[77]), &v9)
	} else {
		nox_xxx_mapFindPlayerStart_4F7AB0(&v9, a1p)
	}
	C.nox_xxx_unitMove_4E7010(a1p, &v9)
	if bool(C.nox_common_gameFlags_check_40A5C0(16)) && bool(C.nox_xxx_CheckGameplayFlags_417DA0(4)) {
		u2056 := uintptr(*(*uint32)(unsafe.Pointer(v4 + 2056)))
		team := C.nox_xxx_getTeamByID_418AB0(C.int(*(*uint8)(unsafe.Pointer(u2056 + 52))))
		v7 := uintptr(*(*uint32)(unsafe.Add(unsafe.Pointer(team), 76)))
		if v7 != 0 && *(*uint32)(unsafe.Pointer(v7+492)) == 0 {
			C.sub_4F3400(C.int(u2056), C.int(v7), 1)
		}
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		C.nox_xxx_buffApplyTo_4FF380(a1p, 23, C.short(5*uint16(C.gameFPS())), 5)
		return 1
	}
	return 0
}

//export sub_4F80C0
func sub_4F80C0(a1 C.int, a3 *C.float2) C.int {
	src := (*C.float2)(unsafe.Pointer(uintptr(uint32(a1)) + 56))
	*a3 = *src
	var res C.int
	for v2 := 32; v2 != 0; v2-- {
		C.sub_4ED970(60.0, src, a3)
		res = C.nox_xxx_mapTileAllowTeleport_411A90(a3)
		if res == 0 {
			break
		}
	}
	return res
}
