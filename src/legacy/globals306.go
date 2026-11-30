package legacy

/*
#include <math.h>
#include <stdlib.h>
#include <string.h>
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
#include "client__gui__guibook.h"
#include "client__video__draw_common.h"
#include "common/fs/nox_fs.h"
#include "common__magic__speltree.h"
#include "server__script__builtin.h"
#include "server__script__script.h"

extern uint32_t dword_5d4594_528264;
extern uint32_t dword_5d4594_528260;
extern uint32_t dword_5d4594_528252;
extern uint32_t nox_xxx_polygonNextAngle_587000_60356;
extern uint32_t dword_5d4594_528256;
extern uint32_t dword_5d4594_534808;
extern uint32_t nox_xxx_polygonNextIdx_587000_60352;
extern unsigned int nox_player_netCode_85319C;

extern void nox_xxx_spellCastByPlayer_4FEEF0();
extern int sub_5000B0(nox_object_t* a1);
extern int sub_427C80(int4* a1, int4* a2);

static void g306_fread(void* buf, unsigned int sz) {
	nox_xxx_fileReadWrite_426AC0_file3_fread(buf, sz);
}

static void g306_netlog0(const char* s) {
	nox_xxx_networkLog_printf_413D30("%s", s);
}

static void g306_netlog1(const char* fmt, int a) {
	nox_xxx_networkLog_printf_413D30(fmt, a);
}

static void g306_localtime(void* p) {
	noxGetLocalTime(p);
}
*/
import "C"
import (
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_guiEnchantment_41B9C0
func nox_xxx_guiEnchantment_41B9C0(a1p unsafe.Pointer, a2p unsafe.Pointer) C.int {
	a1 := (*[200]uint32)(a1p)
	v19 := uintptr(a1[187])
	var v16 uint8 = 1
	var v18 uint32 = 5
	C.g306_fread(unsafe.Pointer(&v18), 2)
	if int16(v18) > 5 {
		return 0
	}
	if C.nox_crypt_IsReadOnly() == 1 && bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		C.nox_xxx_spellCastByPlayer_4FEEF0()
		C.sub_4FE8A0(0)
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		v16 = 0
	}
	C.g306_fread(unsafe.Pointer(&v16), 1)
	if v16 != 0 {
		if !bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
			return 0
		}
		if C.nox_crypt_IsReadOnly() != 0 {
			var v22 uint32
			C.g306_fread(unsafe.Pointer(&v22), 1)
			var v27 [256]C.char
			var v24 [3]C.int
			for v5 := 0; v5 < int(uint8(v22)); v5++ {
				var v20 uint32
				C.g306_fread(unsafe.Pointer(&v20), 1)
				ln := uint8(v20)
				C.g306_fread(unsafe.Pointer(&v27[0]), C.uint(ln))
				v27[ln] = 0
				v6 := int(C.nox_xxx_enchantByName_424880(&v27[0]))
				var v17 uint32
				C.g306_fread(unsafe.Pointer(&v17), 2)
				var v21 uint32 = 2
				if int16(v18) >= 2 {
					C.g306_fread(unsafe.Pointer(&v21), 1)
				}
				v24[0] = C.int(uintptr(a1p))
				v24[1] = C.int(a1[14])
				v24[2] = C.int(a1[15])
				v8 := C.nox_xxx_getEnchantSpell_424920(C.int(v6))
				obj := (*C.nox_object_t)(a1p)
				C.nox_xxx_spellAccept_4FD400(v8, obj, obj, obj, unsafe.Pointer(&v24[0]), C.int(uint8(v21)))
				v9 := uint16(v17)
				if v9 == 0 {
					v9 = uint16(C.gameFPS())
					v17 = uint32(C.gameFPS())
				}
				*(*uint16)(unsafe.Add(a1p, uintptr(v6+172)*2)) = v9
				if v6 == 26 && int16(v18) >= 3 {
					var v23 uint32
					C.g306_fread(unsafe.Pointer(&v23), 4)
					v10 := uintptr(uint32(C.sub_4FF2D0(51, C.int(uintptr(a1p)))))
					if v10 != 0 {
						*(*uint32)(unsafe.Pointer(v10 + 72)) = v23
					}
				}
			}
		} else {
			var v22 uint32 = uint32(uint8(C.sub_424CB0(C.int(uintptr(a1p)))))
			C.g306_fread(unsafe.Pointer(&v22), 1)
			obj := (*C.nox_object_t)(a1p)
			for i := int(C.sub_424D00()); i != -1; i = int(C.sub_424D20(C.int(i))) {
				if C.nox_xxx_testUnitBuffs_4FF350(obj, C.char(i)) != 0 {
					v3 := C.nox_xxx_getEnchantName_4248F0(C.int(i))
					var v20 uint32 = uint32(uint8(C.strlen(v3)))
					C.g306_fread(unsafe.Pointer(&v20), 1)
					C.g306_fread(unsafe.Pointer(v3), C.uint(uint8(v20)))
					C.g306_fread(unsafe.Add(a1p, uintptr(2*i+344)), 2)
					var v21 uint32 = uint32(uint8(C.nox_xxx_buffGetPower_4FF570(obj, C.int(i))))
					C.g306_fread(unsafe.Pointer(&v21), 1)
					if i == 26 {
						var v17 uint32 = 100
						v4 := uintptr(uint32(C.sub_4FF2D0(51, C.int(uintptr(a1p)))))
						if v4 != 0 {
							v17 = *(*uint32)(unsafe.Pointer(v4 + 72))
						}
						C.g306_fread(unsafe.Pointer(&v17), 4)
					}
				}
			}
		}
		if int16(v18) >= 5 && *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v19 + 276))) + 2251)) == 0 {
			obj := (*C.nox_object_t)(a1p)
			v14 := uint8(C.nox_common_playerIsAbilityActive_4FC250(obj, 1))
			C.g306_fread(unsafe.Pointer(&v14), 1)
			if C.nox_crypt_IsReadOnly() == 1 && v14 == 1 {
				C.sub_4FC670(1)
			}
			v15 := uint8(C.nox_common_playerIsAbilityActive_4FC250(obj, 4))
			C.g306_fread(unsafe.Pointer(&v15), 1)
			v23 := uint32(C.sub_4FC030(obj, 4))
			C.g306_fread(unsafe.Pointer(&v23), 4)
			if C.nox_crypt_IsReadOnly() == 1 && v15 == 1 {
				C.nox_xxx_playerExecuteAbil_4FBB70(obj, 4)
				C.sub_4FC070(obj, 4, C.int(v23))
			}
			j := 2
			if v14 != 1 {
				j = 1
			}
			for ; j < 6; j++ {
				v17 := uint32(C.sub_4FBE60(a1p, C.int(j)))
				C.g306_fread(unsafe.Pointer(&v17), 4)
				if C.nox_crypt_IsReadOnly() == 1 {
					C.sub_4FBEA0(a1p, C.int(j), C.int(v17))
					if v17 != 0 {
						C.nox_xxx_netAbilRepotState_4D8100(obj, C.char(j), 0)
					}
				}
			}
		}
	}
	if uint16(v18) == 4 && *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v19 + 276))) + 2251)) == 0 {
		obj := (*C.nox_object_t)(a1p)
		v14 := uint8(C.nox_common_playerIsAbilityActive_4FC250(obj, 1))
		C.g306_fread(unsafe.Pointer(&v14), 1)
		if C.nox_crypt_IsReadOnly() == 1 && v14 == 1 {
			C.sub_4FC670(1)
		}
		v15 := uint8(C.nox_common_playerIsAbilityActive_4FC250(obj, 4))
		C.g306_fread(unsafe.Pointer(&v15), 1)
		v19v := uint32(C.sub_4FC030(obj, 4))
		C.g306_fread(unsafe.Pointer(&v19v), 4)
		if C.nox_crypt_IsReadOnly() == 1 && v15 == 1 {
			C.nox_xxx_playerExecuteAbil_4FBB70(obj, 4)
			C.sub_4FC070(obj, 4, C.int(v19v))
		}
		k := 2
		if v14 != 1 {
			k = 1
		}
		for ; k < 6; k++ {
			v17 := uint32(C.sub_4FBE60(a1p, C.int(k)))
			C.g306_fread(unsafe.Pointer(&v17), 4)
			if C.nox_crypt_IsReadOnly() == 1 {
				C.sub_4FBEA0(a1p, C.int(k), C.int(v17))
				if v17 != 0 {
					C.nox_xxx_netAbilRepotState_4D8100(obj, C.char(k), 0)
				}
			}
		}
	}
	return 1
}

//export sub_41BEC0
func sub_41BEC0(a1p unsafe.Pointer, a2p unsafe.Pointer) C.int {
	v1 := uintptr(a1p)
	v2 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(v1 + 748))) + 276)))
	var flag uint8 = 1
	var v10 uint32 = 1
	C.g306_fread(unsafe.Pointer(&v10), 2)
	if int16(v10) > 1 {
		return 0
	}
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		flag = 0
	}
	C.g306_fread(unsafe.Pointer(&flag), 1)
	if flag == 0 {
		return 1
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
		return 0
	}
	var v8 uint32
	for i := uintptr(*(*uint32)(unsafe.Pointer(v2 + 3644))); i != 0; i = uintptr(*(*uint32)(unsafe.Pointer(i + 64))) {
		v8++
	}
	C.g306_fread(unsafe.Pointer(&v8), 2)
	if C.nox_crypt_IsReadOnly() != 1 {
		if uint16(v8) > 0 {
			v6 := uintptr(*(*uint32)(unsafe.Pointer(v2 + 3644)))
			for j := uintptr(*(*uint32)(unsafe.Pointer(v6 + 64))); j != 0; j = uintptr(*(*uint32)(unsafe.Pointer(j + 64))) {
				v6 = j
			}
			for ; v6 != 0; v6 = uintptr(*(*uint32)(unsafe.Pointer(v6 + 68))) {
				var v9 uint32 = uint32(uint8(C.strlen((*C.char)(unsafe.Pointer(v6)))))
				C.g306_fread(unsafe.Pointer(&v9), 1)
				C.g306_fread(unsafe.Pointer(v6), C.uint(uint8(v9)))
				C.g306_fread(unsafe.Pointer(v6+72), 2)
			}
		}
		return 1
	}
	C.sub_4277B0((*C.nox_object_t)(a1p), 0xFFFF)
	if uint16(v8) == 0 {
		return 1
	}
	var v12 [64]C.char
	for v5 := 0; v5 < int(uint16(v8)); v5++ {
		var v9 uint32
		var v11 uint32
		C.g306_fread(unsafe.Pointer(&v9), 1)
		ln := uint8(v9)
		C.g306_fread(unsafe.Pointer(&v12[0]), C.uint(ln))
		v12[ln] = 0
		C.g306_fread(unsafe.Pointer(&v11), 2)
		C.nox_xxx_comJournalEntryAdd_427500((*C.nox_object_t)(a1p), &v12[0], C.short(v11))
	}
	return 1
}

//export sub_41C080
func sub_41C080(a1p unsafe.Pointer, a2p unsafe.Pointer) C.int {
	v1 := (*C.nox_object_t)(a1p)
	v2 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Add(a1p, 748))) + 276)))
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		return 1
	}
	var ver uint32 = 5
	C.g306_fread(unsafe.Pointer(&ver), 2)
	if int16(ver) > 5 {
		return 0
	}
	if int16(ver) >= 5 {
		if C.nox_crypt_IsReadOnly() != 0 {
			var v6 [4]byte
			C.g306_fread(unsafe.Pointer(&v6[0]), 4)
		} else {
			oid := C.nox_server_LastObjectScriptID()
			C.g306_fread(unsafe.Pointer(&oid), 4)
			C.nox_server_SetLastObjectScriptID(oid)
		}
	}
	if C.nox_crypt_IsReadOnly() == 0 {
		C.strcpy((*C.char)(unsafe.Pointer(v2+4760)), C.nox_xxx_mapGetMapName_409B40())
	}
	var v4 uint32 = uint32(C.strlen((*C.char)(unsafe.Pointer(v2 + 4760))))
	C.g306_fread(unsafe.Pointer(&v4), 2)
	C.g306_fread(unsafe.Pointer(v2+4760), C.uint(2*uint32(uint16(v4))))
	*(*uint8)(unsafe.Pointer(v2 + 4760 + uintptr(uint16(v4)))) = 0
	var result C.int
	if int16(ver) >= 2 {
		if C.nox_crypt_IsReadOnly() != 0 {
			result = C.sub_500B70()
		} else {
			result = C.sub_500A60()
		}
		if result == 0 {
			return result
		}
	}
	if int16(ver) >= 3 {
		result = C.sub_5000B0(v1)
		if result == 0 {
			return result
		}
	}
	if int16(ver) >= 4 {
		var v5 uint32 = uint32(uint8(C.sub_450750()))
		C.g306_fread(unsafe.Pointer(&v5), 1)
		C.sub_450760(C.char(v5))
		return 1
	}
	C.sub_450760(0)
	return 1
}

//export sub_41C280
func sub_41C280(a1 unsafe.Pointer) C.int {
	var v4 uint32 = 3
	C.g306_fread(unsafe.Pointer(&v4), 2)
	if int16(v4) > 3 {
		return 0
	}
	result := C.sub_460940(a1)
	if result != 0 {
		var b uint8
		if int16(v4) >= 2 {
			b = uint8(C.nox_xxx_buttonsGetSelectedRow_45E180())
			C.g306_fread(unsafe.Pointer(&b), 1)
			if C.nox_crypt_IsReadOnly() == 1 {
				C.nox_xxx_clientUpdateButtonRow_45E110(C.int(b))
			}
			b = uint8(C.sub_4604E0())
			C.g306_fread(unsafe.Pointer(&b), 1)
			if C.nox_crypt_IsReadOnly() == 1 {
				C.nox_client_trapSetSelect_4604B0(C.int(b))
			}
		}
		if int16(v4) >= 3 {
			v2 := C.nox_common_playerInfoGetByID_417040(C.int(C.nox_player_netCode_85319C))
			if v2 != nil {
				b = *(*uint8)(unsafe.Add(unsafe.Pointer(v2), 3648))
			} else {
				b = 4
			}
			C.g306_fread(unsafe.Pointer(&b), 1)
			if C.nox_crypt_IsReadOnly() == 1 {
				if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
					pid := *(*uint8)(unsafe.Add(unsafe.Pointer(v2), 2064))
					C.nox_xxx_orderUnitLocal_500C70(C.int(pid), C.int(b))
				}
			}
		}
		result = 1
	}
	return result
}

//export nox_xxx_parseFileInfoData_41C3B0
func nox_xxx_parseFileInfoData_41C3B0(a1 C.int) C.int {
	var v5 uint32 = 12
	C.g306_fread(unsafe.Pointer(&v5), 2)
	if int16(v5) > 12 {
		return 0
	}
	p10980 := memmap.PtrUint32(0x85B3FC, 10980)
	if bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
		*p10980 &^= 1
		if bool(C.nox_common_gameFlags_check_40A5C0(4096)) || C.nox_xxx_isQuest_4D6F50() != 0 || C.sub_4D6F70() != 0 {
			*p10980 |= 4
		} else {
			*p10980 |= 2
		}
	} else {
		*p10980 = (*p10980 & 0xFFFFFFF9) | 1
	}
	C.g306_fread(memmap.PtrOff(0x85B3FC, 10980), 4)
	var v4 uint32
	var v3 uint32
	if C.nox_crypt_IsReadOnly() != 0 {
		C.g306_fread(unsafe.Pointer(&v4), 2)
		C.g306_fread(memmap.PtrOff(0x85B3FC, 10984), C.uint(int32(int16(v4))))
		*memmap.PtrUint8(0x85B3FC, 10984+uintptr(int16(v4))) = 0
		C.g306_fread(unsafe.Pointer(&v3), 1)
		C.g306_fread(memmap.PtrOff(0x85B3FC, 12008), C.uint(uint8(v3)))
		*memmap.PtrUint8(0x85B3FC, 12008+uintptr(uint8(v3))) = 0
	} else {
		v4 = uint32(C.strlen((*C.char)(memmap.PtrOff(0x85B3FC, 10984))))
		C.g306_fread(unsafe.Pointer(&v4), 2)
		C.g306_fread(memmap.PtrOff(0x85B3FC, 10984), C.uint(int32(int16(v4))))
		v3 = uint32(uint8(C.strlen((*C.char)(memmap.PtrOff(0x85B3FC, 12008)))))
		C.g306_fread(unsafe.Pointer(&v3), 1)
		C.g306_fread(memmap.PtrOff(0x85B3FC, 12008), C.uint(uint8(v3)))
	}
	C.g306_localtime(memmap.PtrOff(0x85B3FC, 12168))
	for off := uintptr(12168); off <= 12182; off += 2 {
		C.g306_fread(memmap.PtrOff(0x85B3FC, off), 2)
	}
	C.g306_fread(memmap.PtrOff(0x85B3FC, 12187), 3)
	C.g306_fread(memmap.PtrOff(0x85B3FC, 12184), 3)
	C.g306_fread(memmap.PtrOff(0x85B3FC, 12190), 3)
	C.g306_fread(memmap.PtrOff(0x85B3FC, 12193), 3)
	C.g306_fread(memmap.PtrOff(0x85B3FC, 12196), 3)
	for off := uintptr(12199); off <= 12203; off++ {
		C.g306_fread(memmap.PtrOff(0x85B3FC, off), 1)
	}
	if C.nox_crypt_IsReadOnly() != 0 {
		C.g306_fread(unsafe.Pointer(&v3), 1)
		C.g306_fread(memmap.PtrOff(0x85B3FC, 12204), C.uint(2*uint32(uint8(v3))))
		*memmap.PtrUint16(0x85B3FC, 12204+2*uintptr(uint8(v3))) = 0
	} else {
		v3 = uint32(uint8(C.nox_wcslen((*C.wchar2_t)(memmap.PtrOff(0x85B3FC, 12204)))))
		C.g306_fread(unsafe.Pointer(&v3), 1)
		C.g306_fread(memmap.PtrOff(0x85B3FC, 12204), C.uint(2*uint32(uint8(v3))))
	}
	C.g306_fread(memmap.PtrOff(0x85B3FC, 12254), 1)
	*memmap.PtrUint8(0x85B3FC, 12255) = 0
	C.g306_fread(memmap.PtrOff(0x85B3FC, 12255), 1)
	if C.nox_crypt_IsReadOnly() == 0 {
		*memmap.PtrUint8(0x85B3FC, 12256) = uint8(C.sub_467590())
	}
	C.g306_fread(memmap.PtrOff(0x85B3FC, 12256), 1)
	if int16(v5) >= 11 {
		C.strcpy((*C.char)(memmap.PtrOff(0x85B3FC, 12136)), C.nox_xxx_mapGetMapName_409B40())
		v3 = uint32(uint8(C.strlen((*C.char)(memmap.PtrOff(0x85B3FC, 12136)))))
		C.g306_fread(unsafe.Pointer(&v3), 1)
		C.g306_fread(memmap.PtrOff(0x85B3FC, 12136), C.uint(uint8(v3)))
		*memmap.PtrUint8(0x85B3FC, 12136+uintptr(uint8(v3))) = 0
	}
	if int16(v5) < 12 {
		*memmap.PtrUint8(0x85B3FC, 12257) = 0
	} else {
		C.g306_fread(memmap.PtrOff(0x85B3FC, 12257), 1)
	}
	return 1
}

//export sub_41CAC0
func sub_41CAC0(a1 *C.char, a2 unsafe.Pointer) {
	f := C.nox_binfile_open_408CC0(a1, 0)
	if f == nil {
		return
	}
	if C.nox_binfile_cryptSet_408D40(f, 27) == 0 {
		return
	}
	v3 := a2
	for {
		var v13 C.int
		C.nox_binfile_fread_408E40((*C.char)(unsafe.Pointer(&v13)), 4, 1, f)
		if v13 == 0 {
			*(*uint32)(v3) = 0
			C.nox_binfile_close_408D90(f)
			return
		}
		v5 := C.nox_binfile_ftell_426A50(f)
		var v12 C.int
		C.nox_binfile_fread_align_408FE0((*C.char)(unsafe.Pointer(&v12)), 4, 1, f)
		v6 := C.nox_binfile_ftell_426A50(f)
		switch uint32(v13) {
		case 0x2, 0x3, 0x4, 0x5, 0x6, 0x8, 0x9, 0xa, 0xb:
			v9 := int(v6 - v5)
			*(*uint32)(v3) = uint32(v13)
			v10 := unsafe.Add(v3, v9-4)
			*(*uint32)(v10) = uint32(v12)
			v3 = unsafe.Add(v10, 8)
			if v12 != 0 {
				var b uint8
				for v11 := int(v12); v11 > 0; v11-- {
					C.nox_binfile_fread_408E40((*C.char)(unsafe.Pointer(&b)), 1, 1, f)
					*(*uint8)(v3) = b
					v3 = unsafe.Add(v3, 1)
				}
			}
		default:
			C.nox_binfile_fseek_409050(f, v12, C.SEEK_CUR)
		}
	}
}

//export sub_41D670
func sub_41D670(a1 *C.char) C.int {
	var v3 C.uint16_t
	var v4 [72]C.char
	if sub_420230(&v4[0], &v3) == 0 {
		return 0
	}
	C.sub_4200E0()
	C.abort()
	return 0
}

//export sub_41D6C0
func sub_41D6C0() C.int {
	v0 := 1
	var v9 C.uint16_t
	var v14 [72]C.char
	var v15 [1024]C.char
	v11 := 1
	v12 := 1
	if sub_420230(&v14[0], &v9) == 0 {
		return 0
	}
	if uint32(C.nox_common_playerInfoCount_416F40()) > 25 {
		v1 := C.nox_common_playerInfoGetFirst_416EA0()
		var v10 *C.nox_playerInfo
		for v13 := 25; v13 > 0; v13-- {
			if *(*byte)(unsafe.Add(unsafe.Pointer(v1), 2096)) != 0 {
				if v0 != 0 {
					C.strcat(&v15[0], (*C.char)(unsafe.Add(unsafe.Pointer(v1), 2096)))
					v0 = 0
				} else {
					*(*uint16)(unsafe.Add(unsafe.Pointer(&v15[0]), uintptr(C.strlen(&v15[0])))) = *memmap.PtrUint16(0x587000, 58112)
					C.strcat(&v15[0], (*C.char)(unsafe.Add(unsafe.Pointer(v1), 2096)))
				}
			}
			v10 = C.nox_common_playerInfoGetNext_416EE0(v1)
			v1 = v10
		}
		if v0 == 0 {
			C.sub_4200E0()
			C.abort()
		}
		v3 := 1
		if v10 == nil {
			if v11 != 0 && v12 == 1 {
				return 1
			}
			return 0
		}
		v15[0] = 0
		v4 := C.nox_common_playerInfoGetNext_416EE0(v10)
		if v4 == nil {
			if v11 != 0 && v12 == 1 {
				return 1
			}
			return 0
		}
		for v4 != nil {
			if *(*byte)(unsafe.Add(unsafe.Pointer(v4), 2096)) != 0 {
				if v3 != 0 {
					C.strcat(&v15[0], (*C.char)(unsafe.Add(unsafe.Pointer(v4), 2096)))
					v3 = 0
				} else {
					*(*uint16)(unsafe.Add(unsafe.Pointer(&v15[0]), uintptr(C.strlen(&v15[0])))) = *memmap.PtrUint16(0x587000, 58116)
					C.strcat(&v15[0], (*C.char)(unsafe.Add(unsafe.Pointer(v4), 2096)))
				}
			}
			v4 = C.nox_common_playerInfoGetNext_416EE0(v4)
		}
		if v3 == 0 {
			C.sub_4200E0()
			C.abort()
		}
		if v11 != 0 && v12 == 1 {
			return 1
		}
		return 0
	}
	v7 := C.nox_common_playerInfoGetFirst_416EA0()
	if v7 != nil {
		for v7 != nil {
			if *(*byte)(unsafe.Add(unsafe.Pointer(v7), 2096)) != 0 {
				if v0 != 0 {
					C.strcat(&v15[0], (*C.char)(unsafe.Add(unsafe.Pointer(v7), 2096)))
					v0 = 0
				} else {
					*(*uint16)(unsafe.Add(unsafe.Pointer(&v15[0]), uintptr(C.strlen(&v15[0])))) = *memmap.PtrUint16(0x587000, 58120)
					C.strcat(&v15[0], (*C.char)(unsafe.Add(unsafe.Pointer(v7), 2096)))
				}
			}
			v7 = C.nox_common_playerInfoGetNext_416EE0(v7)
		}
		if v0 == 0 {
			C.sub_4200E0()
			C.abort()
		}
	}
	return C.int(v11)
}

//export nox_xxx_reconAttempt_41E390
func nox_xxx_reconAttempt_41E390() C.int {
	var result C.int
	if uint32(C.gameFrame())-uint32(C.dword_5d4594_528264) <= uint32(3600*C.gameFPS()) {
		result = C.int(C.dword_5d4594_528252)
		if C.dword_5d4594_528252 != 0 {
			result = C.int(C.dword_5d4594_528256)
			if C.dword_5d4594_528256 == 0 {
				msg, freeMsg := alloc.CString("RECON: Attempting to re-login")
				C.g306_netlog0((*C.char)(unsafe.Pointer(msg)))
				freeMsg()
				C.sub_40E090()
				result = C.nox_xxx_officialStringCmp_41FDE0()
				if result == 1 {
					C.dword_5d4594_528256 = 1
				} else {
					result = sub_41E470()
				}
			}
		}
	} else {
		C.sub_41E370()
		result = C.sub_41E4B0(1)
	}
	return result
}

//export nox_xxx_reconStart_41E400
func nox_xxx_reconStart_41E400() {
	if C.dword_5d4594_528252 != 1 && C.dword_5d4594_528256 != 1 {
		if C.dword_5d4594_528260 == 0 {
			if C.dword_5d4594_528264 == 0 {
				fmtStr, freeFmt := alloc.CString("RECON: Starting reconnection process frame (%d)")
				C.g306_netlog1((*C.char)(unsafe.Pointer(fmtStr)), C.int(C.gameFrame()))
				freeFmt()
				C.dword_5d4594_528252 = 1
				C.dword_5d4594_528256 = 0
				C.dword_5d4594_528264 = C.uint32_t(C.gameFrame())
				C.dword_5d4594_528260 = C.uint32_t(C.gameFrame() + 120*C.gameFPS())
			}
		}
	}
}

//export sub_41E470
func sub_41E470() C.int {
	fmtStr, freeFmt := alloc.CString("RECON: TryReconnectAgain called on frame (%d)")
	C.g306_netlog1((*C.char)(unsafe.Pointer(fmtStr)), C.int(C.gameFrame()))
	freeFmt()
	C.dword_5d4594_528256 = 0
	result := C.int(C.gameFrame() + 120*C.gameFPS())
	C.dword_5d4594_528260 = C.uint32_t(C.gameFrame() + 120*C.gameFPS())
	return result
}

func g306ParseHostPort(src string, a1 *C.char, a2 *C.uint16_t) {
	*a1 = 0
	*a2 = 0
	toks := strings.FieldsFunc(src, func(r rune) bool { return r == ';' })
	if len(toks) >= 2 {
		s, freeS := alloc.CString(toks[1])
		C.strcpy(a1, (*C.char)(unsafe.Pointer(s)))
		freeS()
	}
	if len(toks) >= 3 {
		s, freeS := alloc.CString(toks[2])
		*a2 = C.uint16_t(C.atoi((*C.char)(unsafe.Pointer(s))))
		freeS()
	}
}

//export sub_420230
func sub_420230(a1 *C.char, a2 *C.uint16_t) C.int {
	if a1 == nil || a2 == nil {
		return 0
	}
	v2 := uintptr(C.dword_5d4594_534808)
	if v2 == 0 {
		return 0
	}
	for {
		if strings.EqualFold(alloc.GoString((*byte)(unsafe.Pointer(v2+95))), "LAD") {
			g306ParseHostPort(alloc.GoString((*byte)(unsafe.Pointer(v2+100))), a1, a2)
			if *a1 != 0 && *a2 != 0 {
				return 1
			}
		}
		v2 = uintptr(*(*uint32)(unsafe.Pointer(v2 + 20)))
		if v2 == 0 {
			return 0
		}
	}
}

//export sub_420360
func sub_420360(a1 *C.char, a2 *C.uint16_t) C.int {
	if a1 == nil || a2 == nil {
		return 0
	}
	*a1 = 0
	*a2 = 0
	v2 := uintptr(C.dword_5d4594_534808)
	if v2 == 0 {
		return 0
	}
	for {
		if strings.EqualFold(alloc.GoString((*byte)(unsafe.Pointer(v2+95))), "GAM") {
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				if strings.EqualFold(alloc.GoString((*byte)(unsafe.Pointer(v2+24))), "Quest gameres server") {
					g306ParseHostPort(alloc.GoString((*byte)(unsafe.Pointer(v2+100))), a1, a2)
				}
			} else {
				if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
					return 0
				}
				if strings.EqualFold(alloc.GoString((*byte)(unsafe.Pointer(v2+24))), "Gameres server") {
					g306ParseHostPort(alloc.GoString((*byte)(unsafe.Pointer(v2+100))), a1, a2)
				}
			}
			if *a1 != 0 && *a2 != 0 {
				return 1
			}
		}
		v2 = uintptr(*(*uint32)(unsafe.Pointer(v2 + 20)))
		if v2 == 0 {
			return 0
		}
	}
}

//export sub_420DA0
func sub_420DA0(a1 C.float, a2 C.float) *C.uint {
	var v10 C.int2
	v10.field_0 = C.int(int32(float32(a1)))
	v10.field_4 = C.int(int32(float32(a2)))
	if bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) {
		v3 := uintptr(uint32(sub_420E80(a1, a2, 900.0)))
		if v3 != 0 {
			if C.sub_421B40((*C.uint32_t)(unsafe.Pointer(v3))) == 0 {
				v8 := *(*uint32)(unsafe.Pointer(v3))
				pCnt := memmap.PtrUint16(0x5D4594, 588072)
				v9 := *pCnt
				*pCnt++
				*memmap.PtrUint32(0x5D4594, 534820+4*uintptr(v9)) = v8
			}
			return nil
		}
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) || nox_xxx_polygonIsPlayerInPolygon_4217B0(&v10, 0) == nil {
		v4 := C.sub_420D10()
		res := C.nox_xxx_polygonSetAngle_420D40(C.int(math.Float32bits(float32(a1))), C.int(math.Float32bits(float32(a2))), C.uint(v4), 0)
		v6 := *(*uint32)(unsafe.Pointer(res))
		pCnt := memmap.PtrUint16(0x5D4594, 588072)
		v7 := *pCnt
		*pCnt++
		*memmap.PtrUint32(0x5D4594, 534820+4*uintptr(v7)) = v6
		return res
	}
	return nil
}

//export sub_420E80
func sub_420E80(a1 C.float, a2 C.float, a3 C.float) C.int {
	var v3 uintptr
	best := float32(a3)
	if uint32(C.nox_xxx_polygonNextAngle_587000_60356) > 1 {
		v4 := uintptr(memmap.PtrOff(0x5D4594, 535864))
		v5 := uint32(C.nox_xxx_polygonNextAngle_587000_60356) - 1
		for ; v5 > 0; v5-- {
			if *(*uint32)(unsafe.Pointer(v4 + 8)) != 0 {
				dy := float64(*(*float32)(unsafe.Pointer(v4 + 4))) - float64(a2)
				dx := float64(*(*float32)(unsafe.Pointer(v4))) - float64(a1)
				v7 := dy*dy + dx*dx
				if v7 < float64(best) {
					best = float32(v7)
					v3 = v4 - 4
				}
			}
			v4 += 16
		}
	}
	return C.int(v3)
}

//export sub_4214D0
func sub_4214D0() {
	pCnt := memmap.PtrUint16(0x5D4594, 588072)
	if *pCnt < 3 {
		return
	}
	v0 := unsafe.Pointer(C.sub_421230())
	if v0 == nil {
		return
	}
	arr := C.calloc(C.size_t(*pCnt), 4)
	*(*uint32)(unsafe.Add(v0, 27*4)) = uint32(uintptr(arr))
	*(*uint16)(unsafe.Add(v0, 64*2)) = *pCnt
	for v1 := uintptr(0); v1 < uintptr(*pCnt); v1++ {
		*(*uint32)(unsafe.Add(arr, 4*v1)) = *memmap.PtrUint32(0x5D4594, 534820+4*v1)
	}
	firstIdx := *(*uint32)(arr)
	v2 := memmap.PtrOff(0x5D4594, 535844+16*uintptr(firstIdx))
	minX := int32(*(*float32)(unsafe.Add(v2, 4)))
	minY := int32(*(*float32)(unsafe.Add(v2, 8)))
	maxX := minX
	maxY := minY
	*(*int32)(unsafe.Add(v0, 22*4)) = minX
	*(*int32)(unsafe.Add(v0, 23*4)) = minY
	*(*int32)(unsafe.Add(v0, 24*4)) = maxX
	*(*int32)(unsafe.Add(v0, 25*4)) = maxY
	cnt := *(*uint16)(unsafe.Add(v0, 64*2))
	for v4 := uint16(1); v4 < cnt; v4++ {
		idx := *(*uint32)(unsafe.Add(arr, 4*uintptr(v4)))
		v6 := memmap.PtrOff(0x5D4594, 535844+16*uintptr(idx))
		fx := *(*float32)(unsafe.Add(v6, 4))
		fy := *(*float32)(unsafe.Add(v6, 8))
		if float64(fx) >= float64(*(*int32)(unsafe.Add(v0, 22*4))) {
			if float64(fx) > float64(*(*int32)(unsafe.Add(v0, 24*4))) {
				*(*int32)(unsafe.Add(v0, 24*4)) = int32(fx)
			}
		} else {
			*(*int32)(unsafe.Add(v0, 22*4)) = int32(fx)
		}
		if float64(fy) >= float64(*(*int32)(unsafe.Add(v0, 23*4))) {
			if float64(fy) > float64(*(*int32)(unsafe.Add(v0, 25*4))) {
				*(*int32)(unsafe.Add(v0, 25*4)) = int32(fy)
			}
		} else {
			*(*int32)(unsafe.Add(v0, 23*4)) = int32(fy)
		}
	}
	*pCnt = 0
}

//export nox_xxx_polygon_421660
func nox_xxx_polygon_421660(a1 *C.int, a2 C.int) C.int {
	if a2 == 0 {
		return 0
	}
	poly := uintptr(uint32(a2))
	var v2 uint8
	var v12, v16 C.int4
	pts := (*[2]C.int)(unsafe.Pointer(a1))
	v16.field_0 = pts[0]
	v16.field_4 = pts[1]
	pRay := memmap.PtrUint32(0x5D4594, 588080)
	if (*pRay & 2) != 0 {
		v16.field_8 = 0x1700
	} else {
		v16.field_8 = 0
	}
	*pRay++
	if (*pRay & 2) != 0 {
		v16.field_C = 0x1700
	} else {
		v16.field_C = 0
	}
	v6 := uintptr(*(*uint32)(unsafe.Pointer(poly + 108)))
	v7 := memmap.PtrOff(0x5D4594, 535844+16*uintptr(*(*uint32)(unsafe.Pointer(v6))))
	v12.field_0 = C.int(int32(*(*float32)(unsafe.Add(v7, 4))))
	v12.field_4 = C.int(int32(*(*float32)(unsafe.Add(v7, 8))))
	v9 := *(*uint16)(unsafe.Pointer(poly + 128))
	for v10 := uint16(1); v10 <= v9; v10++ {
		arr := uintptr(*(*uint32)(unsafe.Pointer(poly + 108)))
		idx := *(*uint32)(unsafe.Pointer(arr + 4*uintptr(int(v10)%int(v9))))
		v11 := memmap.PtrOff(0x5D4594, 535844+16*uintptr(idx))
		if (v10 & 1) != 0 {
			v12.field_8 = C.int(int32(*(*float32)(unsafe.Add(v11, 4))))
			v12.field_C = C.int(int32(*(*float32)(unsafe.Add(v11, 8))))
		} else {
			v12.field_0 = C.int(int32(*(*float32)(unsafe.Add(v11, 4))))
			v12.field_4 = C.int(int32(*(*float32)(unsafe.Add(v11, 8))))
		}
		if C.sub_427C80(&v16, &v12) != 0 {
			v2++
		}
		v9 = *(*uint16)(unsafe.Pointer(poly + 128))
	}
	return C.int(v2 & 1)
}

//export nox_xxx_polygonGetIdxA_421790
func nox_xxx_polygonGetIdxA_421790(a1 *C.int2, a2 C.int) C.int {
	v2 := nox_xxx_polygonIsPlayerInPolygon_4217B0(a1, a2)
	if v2 != nil {
		return *(*C.int)(unsafe.Add(unsafe.Pointer(v2), 20*4))
	}
	return 0
}

//export nox_xxx_polygonIsPlayerInPolygon_4217B0
func nox_xxx_polygonIsPlayerInPolygon_4217B0(a1 *C.int2, a2 C.int) *C.nox_player_polygon_check_data {
	if a2 != 0 && a2 != -559023410 {
		off := uintptr(140 * int(a2))
		if *memmap.PtrUint32(0x5D4594, 552312+off) != 0 {
			if C.nox_xxx_pointInRect_4281F0(a1, (*C.int4)(memmap.PtrOff(0x5D4594, 552316+off))) != 0 {
				poly := memmap.PtrOff(0x5D4594, 552228+off)
				if nox_xxx_polygon_421660(&a1.field_0, C.int(uintptr(poly))) != 0 {
					return (*C.nox_player_polygon_check_data)(poly)
				}
			}
		}
	}
	if uint32(C.nox_xxx_polygonNextIdx_587000_60352) <= 1 {
		return nil
	}
	v4 := uint32(1)
	i := uintptr(memmap.PtrOff(0x5D4594, 552448))
	for {
		if *(*uint32)(unsafe.Pointer(i + 4)) != 0 {
			if *(*uint32)(unsafe.Pointer(i)) != uint32(a2) {
				if C.nox_xxx_pointInRect_4281F0(a1, (*C.int4)(unsafe.Pointer(i+8))) != 0 {
					if nox_xxx_polygon_421660(&a1.field_0, C.int(i-80)) != 0 {
						return (*C.nox_player_polygon_check_data)(unsafe.Pointer(i - 80))
					}
				}
			}
		}
		v4++
		if v4 >= uint32(C.nox_xxx_polygonNextIdx_587000_60352) {
			return nil
		}
		i += 140
	}
}

//export sub_421880
func sub_421880(a1 C.int, a2 C.int, a3 C.float) C.int {
	poly := uintptr(uint32(a2))
	var v9 C.int4
	v3 := memmap.PtrOff(0x5D4594, 535844+16*uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(poly + 108)))))))
	v9.field_0 = C.int(int32(*(*float32)(unsafe.Add(v3, 4))))
	v9.field_4 = C.int(int32(*(*float32)(unsafe.Add(v3, 8))))
	v5 := 1
	v6 := int(*(*uint16)(unsafe.Pointer(poly + 128)))
	if v6 < 1 {
		return 0
	}
	for {
		arr := uintptr(*(*uint32)(unsafe.Pointer(poly + 108)))
		idx := *(*uint32)(unsafe.Pointer(arr + 4*uintptr(v5%v6)))
		v7 := memmap.PtrOff(0x5D4594, 535844+16*uintptr(idx))
		if (v5 & 1) != 0 {
			v9.field_8 = C.int(int32(*(*float32)(unsafe.Add(v7, 4))))
			v9.field_C = C.int(int32(*(*float32)(unsafe.Add(v7, 8))))
		} else {
			v9.field_0 = C.int(int32(*(*float32)(unsafe.Add(v7, 4))))
			v9.field_4 = C.int(int32(*(*float32)(unsafe.Add(v7, 8))))
		}
		if C.sub_427DF0(a1, (*C.int)(unsafe.Pointer(&v9)), a3) != 0 {
			return 1
		}
		v5++
		v6 = int(*(*uint16)(unsafe.Pointer(poly + 128)))
		if v5 > v6 {
			return 0
		}
	}
}

//export sub_421990
func sub_421990(a1 *C.int2, a2 C.float, a3 C.int) *C.int {
	if a3 != 0 && a3 != -559023410 {
		off := uintptr(140 * int(a3))
		i := (*C.int)(memmap.PtrOff(0x5D4594, 552228+off))
		if *memmap.PtrUint32(0x5D4594, 552312+off) != 0 {
			if sub_421880(C.int(uintptr(unsafe.Pointer(a1))), C.int(uintptr(unsafe.Pointer(i))), a2) != 0 {
				return i
			}
		}
	}
	if uint32(C.nox_xxx_polygonNextIdx_587000_60352) > 1 {
		v5 := uint32(1)
		i := uintptr(memmap.PtrOff(0x5D4594, 552368))
		for {
			if *(*uint32)(unsafe.Pointer(i + 21*4)) != 0 && *(*int32)(unsafe.Pointer(i + 20*4)) != int32(a3) && sub_421880(C.int(uintptr(unsafe.Pointer(a1))), C.int(i), a2) != 0 {
				return (*C.int)(unsafe.Pointer(i))
			}
			v5++
			if v5 >= uint32(C.nox_xxx_polygonNextIdx_587000_60352) {
				return nil
			}
			i += 140
		}
	}
	return nil
}

//export nox_xxx_polygonDrawColor_421B80
func nox_xxx_polygonDrawColor_421B80() {
	v0 := uintptr(*memmap.PtrUint32(0x852978, 8))
	if v0 == 0 {
		return
	}
	var v5, v6 C.int2
	C.nox_xxx_getSomeCoods_435670(&v5)
	C.sub_435690((*C.uint32_t)(unsafe.Pointer(&v6)))
	v2 := unsafe.Pointer(C.nox_common_playerInfoGetByID_417040(C.int(*(*uint32)(unsafe.Pointer(v0 + 128)))))
	if v2 == nil {
		return
	}
	if uint32(C.nox_xxx_polygonNextIdx_587000_60352) > 1 {
		cur := *(*int32)(unsafe.Add(v2, 915*4))
		if !(cur == -559023410 || v5.field_0 != v6.field_0 || v5.field_4 != v6.field_4) {
			return
		}
		v3 := nox_xxx_polygonIsPlayerInPolygon_4217B0(&v5, C.int(cur))
		if v3 != nil {
			p3 := (*[35]uint32)(unsafe.Pointer(v3))
			if *(*uint32)(unsafe.Add(v2, 915*4)) != p3[20] {
				*(*uint8)(unsafe.Add(v2, 3668)) = uint8(p3[32] >> 16)
				*(*uint32)(unsafe.Add(v2, 915*4)) = p3[20]
				c26 := p3[26]
				C.sub_434990(C.int(uint8(c26)), C.int(uint8(c26>>8)), C.int(uint8(c26>>16)))
			}
			return
		}
	}
	*(*uint8)(unsafe.Add(v2, 3668)) = 1
	*(*uint32)(unsafe.Add(v2, 915*4)) = 0
	v4 := C.nox_xxx_getAmbientColor_469BB0()
	C.sub_4349C0((*C.uint32_t)(unsafe.Pointer(v4)))
}

//export nox_xxx_questCheckSecretArea_421C70
func nox_xxx_questCheckSecretArea_421C70(a1p *C.nox_object_t) {
	a1 := uintptr(unsafe.Pointer(a1p))
	if a1 == 0 || (*(*uint8)(unsafe.Pointer(a1 + 8))&4) == 0 {
		return
	}
	v1 := uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(a1 + 748))) + 276)))
	var v4 uintptr
	if *(*uint8)(unsafe.Pointer(v1 + 2064)) == 31 {
		v11 := *(*int32)(unsafe.Pointer(v1 + 3660))
		if v11 == 0 {
			*(*uint32)(unsafe.Pointer(v1 + 3664)) = 0
		} else if v11 != -559023410 {
			v4 = uintptr(memmap.PtrOff(0x5D4594, 552228+uintptr(140*int(v11))))
		}
	} else {
		if *(*int32)(unsafe.Pointer(v1 + 3664)) != -559023410 &&
			*(*float32)(unsafe.Pointer(a1 + 56)) == *(*float32)(unsafe.Pointer(a1 + 72)) &&
			*(*float32)(unsafe.Pointer(a1 + 60)) == *(*float32)(unsafe.Pointer(a1 + 76)) {
			return
		}
		var v13 C.int2
		v13.field_0 = C.int(int32(*(*float32)(unsafe.Pointer(a1 + 56))))
		v13.field_4 = C.int(int32(*(*float32)(unsafe.Pointer(a1 + 60))))
		v4 = uintptr(unsafe.Pointer(nox_xxx_polygonIsPlayerInPolygon_4217B0(&v13, C.int(*(*uint32)(unsafe.Pointer(v1 + 3664))))))
		if v4 == 0 {
			v5 := *(*int32)(unsafe.Pointer(v1 + 3664))
			if v5 != 0 && v5 != -559023410 {
				v4 = uintptr(memmap.PtrOff(0x5D4594, 552228+uintptr(140*int(v5))))
			}
		}
	}
	if v4 == 0 {
		v12 := *(*int32)(unsafe.Pointer(v1 + 3664))
		if v12 != 0 && v12 != -559023410 {
			off := uintptr(140 * int(v12))
			if *memmap.PtrInt32(0x5D4594, 552352+off) != -1 {
				C.nox_xxx_scriptCallByEventBlock_502490(memmap.PtrOff(0x5D4594, 552348+off), unsafe.Pointer(a1p), nil, 27)
			}
			*(*uint32)(unsafe.Pointer(v1 + 3664)) = 0
			*(*uint8)(unsafe.Pointer(v1 + 3668)) = 1
		}
		return
	}
	v6 := *(*int32)(unsafe.Pointer(v1 + 3664))
	p4 := (*[35]uint32)(unsafe.Pointer(v4))
	if uint32(v6) != p4[20] {
		if v6 != -559023410 {
			if v6 != 0 {
				off := uintptr(140 * int(v6))
				if *memmap.PtrInt32(0x5D4594, 552352+off) != -1 {
					C.nox_xxx_scriptCallByEventBlock_502490(memmap.PtrOff(0x5D4594, 552348+off), unsafe.Pointer(a1p), nil, 29)
				}
			}
			bit := uint32(1) << *(*uint8)(unsafe.Pointer(v1 + 2064))
			if (bit&p4[34]) == 0 && (*(*uint8)(unsafe.Pointer(v4 + 132))&1) != 0 && bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				C.sub_4D61F0(C.int(a1))
				msg, freeMsg := alloc.CString("GeneralPrint:SecretFound")
				C.nox_xxx_netPriMsgToPlayer_4DA2C0(a1p, (*C.char)(unsafe.Pointer(msg)), 0)
				freeMsg()
				C.nox_xxx_aud_501960(904, a1p, 0, 0)
				for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
					ip := uintptr(unsafe.Pointer(i))
					if ip != a1 {
						pid := *(*uint8)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(ip + 748))) + 276))) + 2064))
						C.nox_xxx_netInformTextMsg_4DA0F0(C.int(pid), 20, (*C.int)(unsafe.Pointer(a1+36)))
					}
				}
				p4[33] &^= 1
			}
			v10 := int32(p4[29])
			p4[34] |= bit
			if v10 != -1 {
				C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(v4+28*4), unsafe.Pointer(a1p), nil, 28)
			}
		}
		*(*uint32)(unsafe.Pointer(v1 + 3664)) = p4[20]
		*(*uint8)(unsafe.Pointer(v1 + 3668)) = *(*uint8)(unsafe.Pointer(v4 + 130))
	}
}

//export sub_421F10
func sub_421F10(a1 *C.int, a2 C.int) *C.uchar {
	if a2 != 0 && uint32(a2) != 0xDEADFACE {
		off := uintptr(140 * int(a2))
		v2 := memmap.PtrOff(0x5D4594, 552228+off)
		if *memmap.PtrUint32(0x5D4594, 552312+off) != 0 {
			if *(*int32)(unsafe.Add(v2, 29*4)) != -1 || *(*int32)(unsafe.Add(v2, 31*4)) != -1 {
				if C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), (*C.int4)(unsafe.Add(v2, 88))) != 0 {
					if nox_xxx_polygon_421660(a1, C.int(uintptr(v2))) != 0 {
						return (*C.uchar)(v2)
					}
				}
			}
		}
	}
	if uint32(C.nox_xxx_polygonNextIdx_587000_60352) <= 1 {
		return nil
	}
	v5 := uint32(1)
	i := uintptr(memmap.PtrOff(0x5D4594, 552448))
	for {
		if *(*uint32)(unsafe.Pointer(i + 4)) != 0 && *(*int32)(unsafe.Pointer(i)) != int32(a2) &&
			(*(*int32)(unsafe.Pointer(i + 9*4)) != -1 || *(*int32)(unsafe.Pointer(i + 11*4)) != -1) {
			if C.nox_xxx_pointInRect_4281F0((*C.int2)(unsafe.Pointer(a1)), (*C.int4)(unsafe.Pointer(i+8))) != 0 {
				if nox_xxx_polygon_421660(a1, C.int(i-80)) != 0 {
					return (*C.uchar)(unsafe.Pointer(i - 80))
				}
			}
		}
		v5++
		if v5 >= uint32(C.nox_xxx_polygonNextIdx_587000_60352) {
			return nil
		}
		i += 140
	}
}

//export nox_xxx_monsterPolygonEnter_421FF0
func nox_xxx_monsterPolygonEnter_421FF0(a1p *C.nox_object_t) {
	a1 := uintptr(unsafe.Pointer(a1p))
	v1 := (*int32)(unsafe.Pointer(uintptr(*(*uint32)(unsafe.Pointer(a1 + 748)))))
	if a1 == 0 || (*(*uint8)(unsafe.Pointer(a1 + 8))&2) == 0 {
		return
	}
	if !(*v1 == -559023410 || *(*float32)(unsafe.Pointer(a1 + 56)) != *(*float32)(unsafe.Pointer(a1 + 72)) || *(*float32)(unsafe.Pointer(a1 + 60)) != *(*float32)(unsafe.Pointer(a1 + 76))) {
		return
	}
	var v10 C.int2
	v10.field_0 = C.int(int32(*(*float32)(unsafe.Pointer(a1 + 56))))
	v10.field_4 = C.int(int32(*(*float32)(unsafe.Pointer(a1 + 60))))
	var v6 uintptr
	if *v1 == -559023410 {
		v6 = uintptr(unsafe.Pointer(nox_xxx_polygonIsPlayerInPolygon_4217B0(&v10, 0)))
	} else {
		v6 = uintptr(unsafe.Pointer(sub_421F10(&v10.field_0, C.int(*v1))))
	}
	v5 := *v1
	if v6 != 0 {
		p6 := (*[35]uint32)(unsafe.Pointer(v6))
		if uint32(v5) != p6[20] {
			if v5 != -559023410 {
				if v5 != 0 {
					off := uintptr(140 * int(v5))
					if *memmap.PtrInt32(0x5D4594, 552352+off) != -1 {
						C.nox_xxx_scriptCallByEventBlock_502490(memmap.PtrOff(0x5D4594, 552348+off), unsafe.Pointer(a1p), nil, 26)
					}
				}
				if int32(p6[29]) != -1 {
					C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(v6+28*4), unsafe.Pointer(a1p), nil, 25)
				}
			}
			*v1 = int32(p6[20])
		}
	} else if v5 != 0 && v5 != -559023410 {
		off := uintptr(140 * int(v5))
		v9 := memmap.PtrOff(0x5D4594, 552228+off)
		if *memmap.PtrUint32(0x5D4594, 552312+off) != 0 && *(*int32)(unsafe.Add(v9, 31*4)) != -1 {
			C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Add(v9, 30*4), unsafe.Pointer(a1p), nil, 24)
		}
		*v1 = 0
	}
}
