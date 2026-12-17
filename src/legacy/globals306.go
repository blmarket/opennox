package legacy

/*
#include <stdlib.h>
#include <string.h>
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME3_2.h"
#include "GAME4.h"
#include "server__system__server.h"
#include "common__binfile.h"
#include "common__crypt.h"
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



static void g306_localtime(void* p) {
	noxGetLocalTime(p);
}
*/
import "C"
import (
	"encoding/binary"
	"github.com/opennox/opennox/v1/server"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

//export nox_xxx_guiEnchantment_41B9C0
func nox_xxx_guiEnchantment_41B9C0(a1p unsafe.Pointer, a2p unsafe.Pointer) C.int {
	a1 := AsObjectP(a1p)
	ud := (*server.PlayerUpdateData)(a1.UpdateData)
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
				v24[1] = C.int(math.Float32bits(a1.PosVec.X))
				v24[2] = C.int(math.Float32bits(a1.PosVec.Y))
				v8 := C.nox_xxx_getEnchantSpell_424920(C.int(v6))
				obj := (*C.nox_object_t)(a1p)
				C.nox_xxx_spellAccept_4FD400(v8, obj, obj, obj, unsafe.Pointer(&v24[0]), C.int(uint8(v21)))
				v9 := uint16(v17)
				if v9 == 0 {
					v9 = uint16(C.gameFPS())
					v17 = uint32(C.gameFPS())
				}
				if v6 >= 0 && v6 < len(a1.BuffsDur) {
					a1.BuffsDur[v6] = v9
				}
				if v6 == 26 && int16(v18) >= 3 {
					var v23 uint32
					C.g306_fread(unsafe.Pointer(&v23), 4)
					v10 := uintptr(uint32(C.sub_4FF2D0(51, C.int(uintptr(a1p)))))
					if v10 != 0 {
						(*server.DurSpell)(unsafe.Pointer(v10)).Field72 = int32(v23)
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
					C.g306_fread(unsafe.Pointer(&a1.BuffsDur[i]), 2)
					var v21 uint32 = uint32(uint8(C.nox_xxx_buffGetPower_4FF570(obj, C.int(i))))
					C.g306_fread(unsafe.Pointer(&v21), 1)
					if i == 26 {
						var v17 uint32 = 100
						v4 := uintptr(uint32(C.sub_4FF2D0(51, C.int(uintptr(a1p)))))
						if v4 != 0 {
							v17 = uint32((*server.DurSpell)(unsafe.Pointer(v4)).Field72)
						}
						C.g306_fread(unsafe.Pointer(&v17), 4)
					}
				}
			}
		}
		if int16(v18) >= 5 && ud.Player.PlayerClass() == 0 {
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
	if uint16(v18) == 4 && ud.Player.PlayerClass() == 0 {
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
	pl := (*server.PlayerUpdateData)(AsObjectP(a1p).UpdateData).Player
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
	for i := pl.Journal; i != nil; i = i.Next {
		v8++
	}
	C.g306_fread(unsafe.Pointer(&v8), 2)
	if C.nox_crypt_IsReadOnly() != 1 {
		if uint16(v8) > 0 {
			v6 := pl.Journal
			for j := v6.Next; j != nil; j = j.Next {
				v6 = j
			}
			for ; v6 != nil; v6 = v6.Prev {
				var v9 uint32 = uint32(uint8(C.strlen((*C.char)(unsafe.Pointer(v6)))))
				C.g306_fread(unsafe.Pointer(&v9), 1)
				C.g306_fread(unsafe.Pointer(&v6.EntryBuf[0]), C.uint(uint8(v9)))
				C.g306_fread(unsafe.Pointer(&v6.Field3), 2)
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
	pl := (*server.PlayerUpdateData)(AsObjectP(a1p).UpdateData).Player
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
		alloc.StrCopyZero(pl.SaveNameBuf[:], C.GoString(C.nox_xxx_mapGetMapName_409B40()))
	}
	n := uint16(len(alloc.GoStringS(pl.SaveNameBuf[:])))
	C.g306_fread(unsafe.Pointer(&n), 2)
	wire := saveMapNameWire(pl, n)
	if wire == nil {
		return 0
	}
	if n != 0 {
		C.g306_fread(unsafe.Pointer(&wire[0]), C.uint(len(wire)))
	}
	copy(pl.SaveNameBuf[:], wire)
	pl.SaveNameBuf[n] = 0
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
				b = byte(asPlayerS(v2).SummonOrderAll)
			} else {
				b = 4
			}
			C.g306_fread(unsafe.Pointer(&b), 1)
			if C.nox_crypt_IsReadOnly() == 1 {
				if bool(C.nox_common_gameFlags_check_40A5C0(2048)) {
					pid := asPlayerS(v2).PlayerInd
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
	// The native entry point requires a caller-sized destination.
	readPlayerSections(a1, a2, math.MaxInt)
}

func readPlayerSections(a1 *C.char, dst unsafe.Pointer, capacity int) {
	f := C.nox_binfile_open_408CC0(a1, 0)
	if f == nil {
		return
	}
	defer C.nox_binfile_close_408D90(f)
	if C.nox_binfile_cryptSet_408D40(f, 27) == 0 {
		return
	}
	offset := 0
	for {
		var v13 C.int
		C.nox_binfile_fread_408E40((*C.char)(unsafe.Pointer(&v13)), 4, 1, f)
		if v13 == 0 {
			if offset <= capacity-4 {
				clear(unsafe.Slice((*byte)(dst), offset+4)[offset:])
			}
			return
		}
		v5 := C.nox_binfile_ftell_426A50(f)
		var v12 C.int
		C.nox_binfile_fread_align_408FE0((*C.char)(unsafe.Pointer(&v12)), 4, 1, f)
		v6 := C.nox_binfile_ftell_426A50(f)
		switch uint32(v13) {
		case 0x2, 0x3, 0x4, 0x5, 0x6, 0x8, 0x9, 0xa, 0xb:
			span, size := int(v6-v5), int(v12)
			end := int64(offset) + int64(span) + 4 + int64(size)
			if span < 4 || size < 0 || end > int64(capacity) {
				return
			}
			section := unsafe.Slice((*byte)(dst), int(end))[offset:]
			payload := saveSectionPayload(section, span, uint32(v13))
			var b uint8
			for i := range payload {
				C.nox_binfile_fread_408E40((*C.char)(unsafe.Pointer(&b)), 1, 1, f)
				payload[i] = b
			}
			offset = int(end)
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
			if asPlayerS(v1).Field2096Buf[0] != 0 {
				if v0 != 0 {
					C.strcat(&v15[0], (*C.char)(unsafe.Pointer(&asPlayerS(v1).Field2096Buf[0])))
					v0 = 0
				} else {
					binary.LittleEndian.PutUint16((*[1024]byte)(unsafe.Pointer(&v15))[C.strlen(&v15[0]):], *memmap.PtrUint16(0x587000, 58112))
					C.strcat(&v15[0], (*C.char)(unsafe.Pointer(&asPlayerS(v1).Field2096Buf[0])))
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
			if asPlayerS(v4).Field2096Buf[0] != 0 {
				if v3 != 0 {
					C.strcat(&v15[0], (*C.char)(unsafe.Pointer(&asPlayerS(v4).Field2096Buf[0])))
					v3 = 0
				} else {
					binary.LittleEndian.PutUint16((*[1024]byte)(unsafe.Pointer(&v15))[C.strlen(&v15[0]):], *memmap.PtrUint16(0x587000, 58116))
					C.strcat(&v15[0], (*C.char)(unsafe.Pointer(&asPlayerS(v4).Field2096Buf[0])))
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
			if asPlayerS(v7).Field2096Buf[0] != 0 {
				if v0 != 0 {
					C.strcat(&v15[0], (*C.char)(unsafe.Pointer(&asPlayerS(v7).Field2096Buf[0])))
					v0 = 0
				} else {
					binary.LittleEndian.PutUint16((*[1024]byte)(unsafe.Pointer(&v15))[C.strlen(&v15[0]):], *memmap.PtrUint16(0x587000, 58120))
					C.strcat(&v15[0], (*C.char)(unsafe.Pointer(&asPlayerS(v7).Field2096Buf[0])))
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
				g306_netlog0((*C.char)(unsafe.Pointer(msg)))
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
				g306_netlog1((*C.char)(unsafe.Pointer(fmtStr)), C.int(C.gameFrame()))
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
	g306_netlog1((*C.char)(unsafe.Pointer(fmtStr)), C.int(C.gameFrame()))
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
	v2 := (*directoryEntry)(unsafe.Pointer(uintptr(C.dword_5d4594_534808)))
	if v2 == nil {
		return 0
	}
	for {
		if strings.EqualFold(alloc.GoString(&v2.Kind[0]), "LAD") {
			g306ParseHostPort(alloc.GoString(&v2.Address[0]), a1, a2)
			if *a1 != 0 && *a2 != 0 {
				return 1
			}
		}
		v2 = v2.Next
		if v2 == nil {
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
	v2 := (*directoryEntry)(unsafe.Pointer(uintptr(C.dword_5d4594_534808)))
	if v2 == nil {
		return 0
	}
	for {
		if strings.EqualFold(alloc.GoString(&v2.Kind[0]), "GAM") {
			if bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				if strings.EqualFold(alloc.GoString(&v2.Name[0]), "Quest gameres server") {
					g306ParseHostPort(alloc.GoString(&v2.Address[0]), a1, a2)
				}
			} else {
				if !bool(C.nox_common_gameFlags_check_40A5C0(0x2000)) {
					return 0
				}
				if strings.EqualFold(alloc.GoString(&v2.Name[0]), "Gameres server") {
					g306ParseHostPort(alloc.GoString(&v2.Address[0]), a1, a2)
				}
			}
			if *a1 != 0 && *a2 != 0 {
				return 1
			}
		}
		v2 = v2.Next
		if v2 == nil {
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
				appendPolygonIndex(v8)
			}
			return nil
		}
	}
	if !bool(C.nox_common_gameFlags_check_40A5C0(0x200000)) || nox_xxx_polygonIsPlayerInPolygon_4217B0(&v10, 0) == nil {
		v4 := C.sub_420D10()
		res := C.nox_xxx_polygonSetAngle_420D40(C.int(math.Float32bits(float32(a1))), C.int(math.Float32bits(float32(a2))), C.uint(v4), 0)
		v6 := *(*uint32)(unsafe.Pointer(res))
		appendPolygonIndex(v6)
		return res
	}
	return nil
}

//export sub_420E80
func sub_420E80(a1 C.float, a2 C.float, a3 C.float) C.int {
	var found *polygonVertex
	best := float32(a3)
	vertices := polygonVertices()
	for i := 1; i < min(len(vertices), int(C.nox_xxx_polygonNextAngle_587000_60356)); i++ {
		v := &vertices[i]
		if v.Active == 0 {
			continue
		}
		dy, dx := float64(v.Y)-float64(a2), float64(v.X)-float64(a1)
		if d := dy*dy + dx*dx; d < float64(best) {
			best = float32(d)
			found = v
		}
	}
	return C.int(uintptr(unsafe.Pointer(found)))
}

//export sub_4214D0
func sub_4214D0() {
	pCnt := memmap.PtrUint16(0x5D4594, 588072)
	if *pCnt < 3 {
		return
	}
	poly := (*mapPolygon)(unsafe.Pointer(C.sub_421230()))
	if poly == nil || *pCnt > 256 {
		return
	}
	ids := (*uint32)(C.calloc(C.size_t(*pCnt), 4))
	if ids == nil {
		return
	}
	poly.Indices, poly.Count = ids, *pCnt
	copy(poly.indices(), memmap.PtrT[[256]uint32](0x5D4594, 534820)[:poly.Count])
	poly.updateBounds(polygonVertices()[:])
	*pCnt = 0
}

//export nox_xxx_polygon_421660
func nox_xxx_polygon_421660(a1 *C.int, a2 C.int) C.int {
	if a2 == 0 {
		return 0
	}
	poly := (*mapPolygon)(intPtr(a2))
	ids := poly.indices()
	if len(ids) == 0 {
		return 0
	}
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
	v7 := polygonVertices()[ids[0]]
	v12.field_0 = C.int(int32(v7.X))
	v12.field_4 = C.int(int32(v7.Y))
	v9 := poly.Count
	for v10 := uint16(1); v10 <= v9; v10++ {
		v11 := polygonVertices()[ids[v10%v9]]
		if (v10 & 1) != 0 {
			v12.field_8 = C.int(int32(v11.X))
			v12.field_C = C.int(int32(v11.Y))
		} else {
			v12.field_0 = C.int(int32(v11.X))
			v12.field_4 = C.int(int32(v11.Y))
		}
		if C.sub_427C80(&v16, &v12) != 0 {
			v2++
		}
		v9 = poly.Count
	}
	return C.int(v2 & 1)
}

//export nox_xxx_polygonGetIdxA_421790
func nox_xxx_polygonGetIdxA_421790(a1 *C.int2, a2 C.int) C.int {
	v2 := nox_xxx_polygonIsPlayerInPolygon_4217B0(a1, a2)
	if v2 != nil {
		return C.int((*mapPolygon)(unsafe.Pointer(v2)).ID)
	}
	return 0
}

//export nox_xxx_polygonIsPlayerInPolygon_4217B0
func nox_xxx_polygonIsPlayerInPolygon_4217B0(a1 *C.int2, a2 C.int) *C.nox_player_polygon_check_data {
	p := findMapPolygon(int(a2), int(C.nox_xxx_polygonNextIdx_587000_60352), func(p *mapPolygon) bool {
		return polygonContains(p, a1)
	})
	return (*C.nox_player_polygon_check_data)(unsafe.Pointer(p))
}

//export sub_421880
func sub_421880(a1 C.int, a2 C.int, a3 C.float) C.int {
	poly := (*mapPolygon)(intPtr(a2))
	ids := poly.indices()
	if len(ids) == 0 {
		return 0
	}
	var v9 C.int4
	v3 := polygonVertices()[ids[0]]
	v9.field_0 = C.int(int32(v3.X))
	v9.field_4 = C.int(int32(v3.Y))
	v5 := 1
	v6 := int(poly.Count)
	if v6 < 1 {
		return 0
	}
	for {
		v7 := polygonVertices()[ids[v5%v6]]
		if (v5 & 1) != 0 {
			v9.field_8 = C.int(int32(v7.X))
			v9.field_C = C.int(int32(v7.Y))
		} else {
			v9.field_0 = C.int(int32(v7.X))
			v9.field_4 = C.int(int32(v7.Y))
		}
		if C.sub_427DF0(a1, (*C.int)(unsafe.Pointer(&v9)), a3) != 0 {
			return 1
		}
		v5++
		v6 = int(poly.Count)
		if v5 > v6 {
			return 0
		}
	}
}

//export sub_421990
func sub_421990(a1 *C.int2, a2 C.float, a3 C.int) *C.int {
	p := findMapPolygon(int(a3), int(C.nox_xxx_polygonNextIdx_587000_60352), func(p *mapPolygon) bool {
		return sub_421880(C.int(uintptr(unsafe.Pointer(a1))), C.int(uintptr(unsafe.Pointer(p))), a2) != 0
	})
	return (*C.int)(unsafe.Pointer(p))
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
	v2 := asPlayerS(C.nox_common_playerInfoGetByID_417040(C.int(AsDrawableP(unsafe.Pointer(v0)).NetCode32)))
	if v2 == nil {
		return
	}
	if uint32(C.nox_xxx_polygonNextIdx_587000_60352) > 1 {
		cur := int32(v2.Field3660)
		if !(cur == -559023410 || v5.field_0 != v6.field_0 || v5.field_4 != v6.field_4) {
			return
		}
		v3 := nox_xxx_polygonIsPlayerInPolygon_4217B0(&v5, C.int(cur))
		if v3 != nil {
			p3 := (*mapPolygon)(unsafe.Pointer(v3))
			if v2.Field3660 != p3.ID {
				v2.Field3668 = p3.Region
				v2.Field3660 = p3.ID
				c26 := p3.Color
				C.sub_434990(C.int(uint8(c26)), C.int(uint8(c26>>8)), C.int(uint8(c26>>16)))
			}
			return
		}
	}
	v2.Field3668 = 1
	v2.Field3660 = 0
	v4 := C.nox_xxx_getAmbientColor_469BB0()
	C.sub_4349C0((*C.uint32_t)(unsafe.Pointer(v4)))
}

//export nox_xxx_questCheckSecretArea_421C70
func nox_xxx_questCheckSecretArea_421C70(a1p *C.nox_object_t) {
	a1 := asObjectS(a1p)
	if a1 == nil || (a1.ObjClass&4) == 0 {
		return
	}
	v1 := a1.UpdateDataPlayer().Player
	var v4 *mapPolygon
	if v1.PlayerInd == 31 {
		v11 := int32(v1.Field3660)
		if v11 == 0 {
			v1.Field3664 = 0
		} else if v11 != -559023410 {
			v4 = &mapPolygons()[v11]
		}
	} else {
		if int32(v1.Field3664) != -559023410 &&
			a1.PosVec.X == a1.PrevPos.X &&
			a1.PosVec.Y == a1.PrevPos.Y {
			return
		}
		var v13 C.int2
		v13.field_0 = C.int(int32(a1.PosVec.X))
		v13.field_4 = C.int(int32(a1.PosVec.Y))
		v4 = (*mapPolygon)(unsafe.Pointer(nox_xxx_polygonIsPlayerInPolygon_4217B0(&v13, C.int(v1.Field3664))))
		if v4 == nil {
			v5 := int32(v1.Field3664)
			if v5 != 0 && v5 != -559023410 {
				v4 = &mapPolygons()[v5]
			}
		}
	}
	if v4 == nil {
		v12 := int32(v1.Field3664)
		if v12 != 0 && v12 != -559023410 {
			old := &mapPolygons()[v12]
			if old.Exit.Func != -1 {
				C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&old.Exit), unsafe.Pointer(a1p), nil, 27)
			}
			v1.Field3664 = 0
			v1.Field3668 = 1
		}
		return
	}
	v6 := int32(v1.Field3664)

	if uint32(v6) != v4.ID {
		if v6 != -559023410 {
			if v6 != 0 {
				old := &mapPolygons()[v6]
				if old.Exit.Func != -1 {
					C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&old.Exit), unsafe.Pointer(a1p), nil, 29)
				}
			}
			bit := uint32(1) << v1.PlayerInd
			if (bit&v4.Visited) == 0 && (v4.Flags&1) != 0 && bool(C.nox_common_gameFlags_check_40A5C0(4096)) {
				C.sub_4D61F0(C.int(uintptr(unsafe.Pointer(a1))))
				msg, freeMsg := alloc.CString("GeneralPrint:SecretFound")
				C.nox_xxx_netPriMsgToPlayer_4DA2C0(a1p, (*C.char)(unsafe.Pointer(msg)), 0)
				freeMsg()
				C.nox_xxx_aud_501960(904, a1p, 0, 0)
				for i := C.nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = C.nox_xxx_getNextPlayerUnit_4DA7F0(i) {
					ip := asObjectS(i)
					if ip != a1 {
						pid := ip.UpdateDataPlayer().Player.PlayerInd
						C.nox_xxx_netInformTextMsg_4DA0F0(C.int(pid), 20, (*C.int)(unsafe.Pointer(&a1.NetCode)))
					}
				}
				v4.Flags &^= 1
			}
			v10 := int32(v4.Enter.Func)
			v4.Visited |= bit
			if v10 != -1 {
				C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&v4.Enter), unsafe.Pointer(a1p), nil, 28)
			}
		}
		v1.Field3664 = v4.ID
		v1.Field3668 = v4.Region
	}
}

//export sub_421F10
func sub_421F10(a1 *C.int, a2 C.int) *C.uchar {
	p := findMapPolygon(int(a2), int(C.nox_xxx_polygonNextIdx_587000_60352), func(p *mapPolygon) bool {
		return (p.Enter.Func != -1 || p.Exit.Func != -1) && polygonContains(p, (*C.int2)(unsafe.Pointer(a1)))
	})
	return (*C.uchar)(unsafe.Pointer(p))
}

//export nox_xxx_monsterPolygonEnter_421FF0
func nox_xxx_monsterPolygonEnter_421FF0(a1p *C.nox_object_t) {
	a1 := asObjectS(a1p)
	if a1 == nil || (a1.ObjClass&2) == 0 {
		return
	}
	v1 := (*int32)(unsafe.Pointer(&a1.UpdateDataMonster().Field0))
	if !(*v1 == -559023410 || a1.PosVec.X != a1.PrevPos.X || a1.PosVec.Y != a1.PrevPos.Y) {
		return
	}
	var v10 C.int2
	v10.field_0 = C.int(int32(a1.PosVec.X))
	v10.field_4 = C.int(int32(a1.PosVec.Y))
	var v6 *mapPolygon
	if *v1 == -559023410 {
		v6 = (*mapPolygon)(unsafe.Pointer(nox_xxx_polygonIsPlayerInPolygon_4217B0(&v10, 0)))
	} else {
		v6 = (*mapPolygon)(unsafe.Pointer(sub_421F10(&v10.field_0, C.int(*v1))))
	}
	v5 := *v1
	if v6 != nil {

		if uint32(v5) != v6.ID {
			if v5 != -559023410 {
				if v5 != 0 {
					old := &mapPolygons()[v5]
					if old.Exit.Func != -1 {
						C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&old.Exit), unsafe.Pointer(a1p), nil, 26)
					}
				}
				if int32(v6.Enter.Func) != -1 {
					C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&v6.Enter), unsafe.Pointer(a1p), nil, 25)
				}
			}
			*v1 = int32(v6.ID)
		}
	} else if v5 != 0 && v5 != -559023410 {
		old := &mapPolygons()[v5]
		if old.Active != 0 && old.Exit.Func != -1 {
			C.nox_xxx_scriptCallByEventBlock_502490(unsafe.Pointer(&old.Exit), unsafe.Pointer(a1p), nil, 24)
		}
		*v1 = 0
	}
}

func polygonContains(p *mapPolygon, point *C.int2) bool {
	return C.nox_xxx_pointInRect_4281F0(point, (*C.int4)(unsafe.Pointer(&p.Bounds))) != 0 && nox_xxx_polygon_421660(&point.field_0, C.int(uintptr(unsafe.Pointer(p)))) != 0
}
func g306_netlog0(s *C.char) {
	nox_xxx_networkLog_printf_413D30("%s", s)
}

func g306_netlog1(fmt *C.char, a C.int) {
	nox_xxx_networkLog_printf_413D30(fmt, a)
}
