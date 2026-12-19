package legacy

/*
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include "GAME3_2.h"

extern uint32_t dword_5d4594_2516328;
extern uint32_t dword_5d4594_2516344;
extern uint32_t dword_5d4594_2516348;
extern uint32_t dword_5d4594_2516352;
extern uint32_t dword_5d4594_2516356;
extern uint32_t dword_5d4594_2523764;
extern unsigned int dword_5d4594_2650652;

void nox_common_list_append_4258E0(nox_list_item_t* list, nox_list_item_t* cur);
*/
import "C"
import (
	"encoding/binary"
	"math"
	"strings"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_server_makeServerInfoPacket_554040
func nox_server_makeServerInfoPacket_554040(inBuf *C.char, inSz C.int, out *C.char) C.uint {
	v3 := sub_416640()
	game := unsafe.Pointer(nox_xxx_cliGamedataGet_416590(0))
	if sub_43AF30() == 0 || sub_4D6F30() != 0 {
		return 0
	}
	playerLimit := int8(nox_xxx_servGetPlrLimit_409FA0())
	playerCount := int8(nox_common_playerInfoCount_416F40())
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		playerCount--
		playerLimit--
	}
	srvName := nox_xxx_serverOptionsGetServername_40A4C0()
	var buf [72]byte
	buf[0] = 0
	buf[1] = 0
	buf[2] = 13
	buf[3] = byte(playerCount)
	buf[4] = byte(playerLimit)
	v3_101 := (*[103]uint8)(v3)[101]
	buf[5] = v3_101 & 0xF
	buf[6] = v3_101 >> 4
	binary.LittleEndian.PutUint32(buf[7:], (*[13]uint32)(game)[11])
	mapName := GoString(nox_xxx_mapGetMapName_409B40())
	copy(buf[10:], mapName)
	if 10+len(mapName) < len(buf) {
		buf[10+len(mapName)] = 0
	}
	buf[19] = (*[103]uint8)(v3)[102] | byte(sub_43BE50_get_video_mode_id())
	v3_100 := (*[103]uint8)(v3)[100]
	buf[20] = v3_100
	buf[21] = v3_100 & 0x10
	binary.LittleEndian.PutUint32(buf[24:], (*[13]uint32)(v3)[12])
	gameFlags := uint32(nox_common_gameFlags_getVal_40A5B0())
	if nox_xxx_isQuest_4D6F50() != 0 {
		gameFlags = (gameFlags & 0xFFFFFF7F) | 0x1000
		binary.LittleEndian.PutUint16(buf[68:], uint16(nox_game_getQuestStage_4E3CC0()))
	}
	binary.LittleEndian.PutUint32(buf[28:], gameFlags)
	binary.LittleEndian.PutUint32(buf[32:], (*[13]uint32)(game)[12])
	binary.LittleEndian.PutUint16(buf[36:], binary.LittleEndian.Uint16((*[107]byte)(v3)[105:]))
	binary.LittleEndian.PutUint16(buf[38:], binary.LittleEndian.Uint16((*[109]byte)(v3)[107:]))
	binary.LittleEndian.PutUint32(buf[40:], (*[13]uint32)(v3)[11])
	binary.LittleEndian.PutUint32(buf[44:], (*[3]uint32)(unsafe.Pointer(inBuf))[2])
	copy(buf[48:68], unsafe.Slice((*byte)(unsafe.Pointer(&(*server.Settings2)(game).Field24)), 20))
	outBytes := unsafe.Slice((*byte)(unsafe.Pointer(out)), 72+int(C.strlen(srvName))+1)
	copy(outBytes[:72], buf[:])
	C.strcpy((*C.char)(unsafe.Pointer(&outBytes[72])), srvName)
	return C.uint(72 + C.strlen(srvName) + 1)
}

//export sub_56F1C0
func sub_56F1C0() C.int {
	v0 := C.int(C.time(nil))
	sub_56FF00(v0)
	C.dword_5d4594_2516352 = 0
	C.dword_5d4594_2516348 = C.gameFrame()
	C.dword_5d4594_2516344 = 0
	*memmap.PtrUint16(0x587000, 311204) = 0
	C.dword_5d4594_2516356 = 657757279
	C.dword_5d4594_2516348 ^= C.uint32_t(nox_xxx_protect_56F240())
	C.dword_5d4594_2516328 = ^C.dword_5d4594_2516348
	*memmap.PtrUint32(0x5D4594, 2516340) = uint32(nox_xxx_protectionCreateInt_56F400(0))
	sub_56F250()
	result := nox_xxx_protectionCreateInt_56F400(1)
	*memmap.PtrUint32(0x5D4594, 2516332) = uint32(result)
	return result
}

//export nox_xxx_protectionCreateStructForFloat_56F480
func nox_xxx_protectionCreateStructForFloat_56F480(a1 C.int, val C.float) C.int {
	a2 := math.Float32bits(float32(val))
	v2 := nativeAlloc[C.nox_protection_t]()
	if v2 == nil {
		return 0
	}
	v2.prev = nil
	v2.next = nil
	v3 := C.uint32_t(a1) ^ C.dword_5d4594_2516348
	v2.key = v3
	C.dword_5d4594_2516328 ^= v3
	v4 := C.uint32_t(a2) ^ C.dword_5d4594_2516348
	v2.value = v4
	C.dword_5d4594_2516328 ^= v4
	return sub_56F2F0(v2)
}

//export nox_xxx_protectData_56F5C0
func nox_xxx_protectData_56F5C0() C.int {
	if C.dword_5d4594_2516348 == 0 {
		nullsub_31(1)
	}
	v0 := uint32(C.gameFrame())
	v1 := uint32(C.dword_5d4594_2516348)
	v2 := uint32(nox_xxx_protect_56F240()) ^ v0
	v3 := v2 ^ v1
	C.dword_5d4594_2516328 = C.uint32_t(^v2)
	cntPtr := memmap.PtrUint16(0x587000, 311204)
	v4 := uint32(*cntPtr)
	for i := int32(0); i < int32(*cntPtr>>2); i++ {
		v6 := nox_common_randomInt_415FA0(0, int(v4>>1))
		v7 := nox_common_randomInt_415FA0(int(*cntPtr>>1)+1, int(*cntPtr)-1)
		if v6 != v7 {
			v14 := sub_56F6F0(C.int(v7))
			v8 := sub_56F6F0(C.int(v6))
			sub_56F720(v8, v14)
		}
		v4 = uint32(*cntPtr)
	}
	v9 := (*C.nox_protection_t)(intPtr(C.int(C.dword_5d4594_2516344)))
	C.dword_5d4594_2516348 = 0
	for v9 != nil {
		v10 := C.uint32_t(v3) ^ v9.key
		v11 := C.uint32_t(v3) ^ v9.value
		v9.key = v10
		v9.value = v11
		C.dword_5d4594_2516328 ^= v10
		C.dword_5d4594_2516328 ^= v9.value
		v9 = v9.next
	}
	result := v2 ^ uint32(C.dword_5d4594_2516348)
	v12 := v2 == uint32(C.dword_5d4594_2516348)
	*memmap.PtrUint32(0x5D4594, 2516364)++
	C.dword_5d4594_2516348 ^= C.uint32_t(v2)
	if v12 {
		nullsub_31(1)
	}
	return C.int(result)
}

//export sub_57A1E0
func sub_57A1E0(a1 *C.int, a2 *C.char, a3 *C.int, a4 C.char, a5 C.short) C.char {
	v5 := a3
	v6 := C.int(int32(int16(a5)) & 0x17F0)
	if a3 != nil {
		sub_57ADF0(a3)
	}
	rules := (*server.Settings2)(unsafe.Pointer(a1))
	resetRuleMasks(rules)
	if int8(a4)&3 != 0 {
		v14p, free14 := alloc.New([256]C.char{})
		defer free14()
		v15p, free15 := alloc.New([256]C.char{})
		defer free15()
		v14 := &v14p[0]
		v15 := &v15p[0]
		v15p[0] = 0
		C.strcpy(v14, internCStr("maps\\"))
		C.strncat(v14, (*C.char)(unsafe.Pointer(&rules.Field0[0])), 8)
		C.strcat(v14, internCStr("\\"))
		var v10 C.int
		if int8(a4)&2 != 0 {
			C.strcpy(v15, v14)
			if a2 != nil {
				C.strcat(v15, a2)
			} else {
				C.strcat(v15, internCStr("user.rul"))
			}
			v10 = sub_57A3F0(v15, C.int(uintptr(unsafe.Pointer(rules))), C.int(uintptr(unsafe.Pointer(a3))), v6)
			v5 = a3
		}
		if int8(a4)&1 != 0 && v10 == 0 {
			C.strncat(v14, (*C.char)(unsafe.Pointer(&rules.Field0[0])), 8)
			C.strncat(v14, internCStr(".rul"), 255)
			sub_57A3F0(v14, C.int(uintptr(unsafe.Pointer(rules))), C.int(uintptr(unsafe.Pointer(v5))), v6)
		}
	}
	if C.dword_5d4594_2650652 != 0 && int8(a4)&4 != 0 {
		sub_57A3F0(internCStr("internet.rul"), C.int(uintptr(unsafe.Pointer(rules))), C.int(uintptr(unsafe.Pointer(v5))), v6)
	}
	result := C.char(a5)
	if int16(a5)&0x40 != 0 {
		result = C.char(sub_453FA0(C.int(uintptr(unsafe.Pointer(&rules.Field24))), 132, 0))
	}
	return result
}

//export sub_57A3F0
func sub_57A3F0(a1 *C.char, a2, a3, a4 C.int) C.int {
	C.dword_5d4594_2523764 = 6128
	v5 := nox_fs_open_text(a1)
	if v5 == nil {
		return 0
	}
	v8p, free8 := alloc.New([256]byte{})
	defer free8()
	v9p, free9 := alloc.New([256]C.wchar2_t{})
	defer free9()
	v8 := v8p[:]
	v9 := v9p[:]
	if !bool(nox_fs_feof(v5)) {
		for {
			clear(v8)
			nox_fs_fgets(v5, (*C.char)(unsafe.Pointer(&v8p[0])), 256)
			for i := 0; i < 256; i++ {
				if v8[i] == '\n' {
					v8[i] = 0
					break
				}
				if v8[i] == 0 {
					break
				}
			}
			if v8[0] != 0 {
				i := 0
				for ; i < 255 && v8[i] != 0; i++ {
					v9[i] = C.wchar2_t(v8[i])
				}
				v9[i] = 0
				sub_57A4D0(&v9p[0], a2, a3, a4)
			}
			if bool(nox_fs_feof(v5)) {
				break
			}
		}
	}
	nox_fs_close(v5)
	return 1
}

//export sub_57A4D0
func sub_57A4D0(a1 *C.wchar2_t, a2, a3, a4 C.int) {
	tokens, free12 := alloc.New([32]*C.wchar2_t{})
	defer free12()
	v13p, free13 := alloc.New([256]C.wchar2_t{})
	defer free13()

	v13 := &v13p[0]

	var v4 uint8
	var v5 int
	var v11 uint8
	sub_416580()
	C.nox_wcscpy(v13, a1)
	delimQuote := internWStr("\"\n\r")
	delimSpace := internWStr(" \n\t\r")
	var v7 *C.wchar2_t
	if v13p[0] == 34 {
		v7 = C.nox_wcstok(&v13p[1], delimQuote)
		v5 = 1
	} else {
		v7 = C.nox_wcstok(v13, delimSpace)
	}
	if v7 != nil {
		for {
			v8 := v11
			v4++
			v11 = v4
			tokens[v8] = v7
			n := uintptr(C.nox_wcslen(v7)) + 1
			if v5 != 0 {
				n++
			}
			ws := unsafe.Slice((*uint16)(unsafe.Pointer(v7)), n+2)
			if ws[n] == 34 {
				v7 = C.nox_wcstok((*C.wchar2_t)(unsafe.Pointer(&ws[n+1])), delimQuote)
				v5 = 1
			} else {
				v7 = C.nox_wcstok(nil, delimSpace)
				v5 = 0
			}
			if v7 == nil {
				break
			}
		}
		if v4 != 0 {
			if sub_57A620(C.uchar(v4), &tokens[0], a2, a4) == 0 {
				if a3 != 0 {
					v10 := nativeAlloc[C.nox_wstring_list_item_t]()
					C.nox_wcscpy(&v10.text[0], a1)
					C.nox_common_list_append_4258E0((*C.nox_list_item_t)(intPtr(a3)), (*C.nox_list_item_t)(unsafe.Pointer(v10)))
				}
			}
		}
	}
}

func wstrToNarrowBuf(dst []byte, w *C.wchar2_t) {
	if w == nil {
		dst[0] = 0
		return
	}
	ws := unsafe.Slice((*uint16)(unsafe.Pointer(w)), len(dst))
	i := 0
	for ; i < len(dst)-1; i++ {
		c := ws[i]
		if c == 0 {
			break
		}
		dst[i] = byte(c)
	}
	dst[i] = 0
}

//export sub_57A620
func sub_57A620(a1 C.uchar, a2 **C.wchar2_t, a3, a4 C.int) C.int {
	v4 := unsafe.Slice(a2, int(uint8(a1)))
	v16p, free16 := alloc.New([100]byte{})
	defer free16()
	v16 := v16p[:]
	v16c := (*C.char)(unsafe.Pointer(&v16p[0]))

	wstrToNarrowBuf(v16, v4[0])
	for v5 := uint8(0); v5 < 7; v5++ {
		if C.strcmp((*C.char)(*memmap.PtrPtr(0x587000, uintptr(312208+8*int(v5)))), v16c) == 0 {
			C.dword_5d4594_2523764 = C.uint32_t(memmap.Uint32(0x587000, uintptr(312212+8*int(v5))))
			return C.int(bool2int(uint32(a4) == uint32(C.dword_5d4594_2523764)))
		}
	}
	if uint32(C.dword_5d4594_2523764)&uint32(a4) == 0 || C._nox_wcsicmp(v4[0], internWStr("set")) != 0 || uint8(a1) <= 1 {
		return 0
	}
	rules := (*server.Settings2)(intPtr(a3))
	if C._nox_wcsicmp(v4[1], internWStr("spell")) != 0 {
		if C._nox_wcsicmp(v4[1], internWStr("weapon")) != 0 {
			if C._nox_wcsicmp(v4[1], internWStr("armor")) != 0 {
				return 0
			}
			if uint8(a1) != 4 {
				return 0
			}
			if !noxflags.HasGame(noxflags.GameFlag(1)) {
				return 0
			}
			wstrToNarrowBuf(v16, v4[2])
			v13 := sub_415EC0(v16c)
			if v13 < 0 {
				return 0
			}
			v14 := uint32(sub_415D10(v13))
			if v14 == 0 {
				return 0
			}
			var v15 uint32
			if C._nox_wcsicmp(v4[3], internWStr("off")) != 0 {
				v15 = v14 | rules.Field48
			} else {
				v15 = ^v14 & rules.Field48
			}
			rules.Field48 = v15
		} else {
			if uint8(a1) != 4 {
				return 0
			}
			if !noxflags.HasGame(noxflags.GameFlag(1)) {
				return 0
			}
			wstrToNarrowBuf(v16, v4[2])
			v8 := sub_415A30(v16c)
			if v8 < 0 {
				return 0
			}
			v9 := int32(nox_xxx_ammoCheck_415880(v8))
			v10 := v9
			if v9 == 0 {
				return 0
			}
			// A single weapon bit is stored in the highest nonzero byte.
			idx := 0
			for v10 > 255 {
				v10 >>= 8
				idx++
			}
			if C._nox_wcsicmp(v4[3], internWStr("off")) != 0 {
				rules.Field44[idx] |= byte(v10)
			} else {
				rules.Field44[idx] &^= byte(v10)
			}
		}
	} else {
		if uint8(a1) != 4 {
			return 0
		}
		wstrToNarrowBuf(v16, v4[2])
		v6 := nox_xxx_spellNameToN_4243F0(v16c)
		if v6 == 0 {
			v6 = nox_xxx_spellByTitle_424960(v4[2])
			if v6 == 0 {
				return 0
			}
		}
		if !bool(nox_xxx_spellIsValid_424B50(v6)) {
			return 0
		}
		if uint32(nox_xxx_spellFlags_424A70(v6))&0x7000000 != 0 {
			if C._nox_wcsicmp(v4[3], internWStr("off")) == 0 {
				sub_453FA0(C.int(uintptr(unsafe.Pointer(&rules.Field24))), C.int(v6), 0)
			}
		}
	}
	if uint32(a4) == uint32(C.dword_5d4594_2523764) {
		return 1
	}
	return 0
}

//export sub_57A950
func sub_57A950(a1 *C.char) C.int {
	v2p, free2 := alloc.New([256]C.char{})
	defer free2()
	v2 := &v2p[0]
	C.strcpy(v2, internCStr("maps\\"))
	C.strncat(v2, a1, 256-6)
	n := C.strlen(v2)
	v2p[n-4] = 0
	C.strncat(v2, internCStr("\\"), 256-4)
	C.strcat(v2, a1)
	return C.sub_4D0550(v2)
}

//export sub_57AAA0
func sub_57AAA0(a1 *C.char, a2 *C.char, a3 *C.int) C.char {
	rules := (*server.Settings2)(unsafe.Pointer(a2))
	v3 := int8(rules.Field52)
	if v3 < 0 {
		return C.char(v3)
	}
	fnP, freeFn := alloc.New([256]C.char{})
	defer freeFn()
	fn := &fnP[0]
	C.strcpy(fn, internCStr("maps\\"))
	C.strncat(fn, a2, 8)
	C.strncat(fn, internCStr("\\"), 10)
	C.strcat(fn, a1)
	v4 := nox_fs_create_text(fn)
	if v4 == nil {
		return 0
	}
	v19p, free19 := alloc.New(server.Settings2{})
	defer free19()
	v21p, free21 := alloc.New(server.Settings2{})
	defer free21()
	v23p, free23 := alloc.New([256]byte{})
	defer free23()
	v23 := v23p[:]
	v23c := (*C.char)(unsafe.Pointer(&v23p[0]))
	writeStr := func(s string) {
		copy(v23, s)
		if len(s) < len(v23) {
			v23[len(s)] = 0
		} else {
			v23[len(v23)-1] = 0
		}
		nox_fs_fputs(v4, v23c)
	}

	if C.dword_5d4594_2650652 != 0 {
		C.strcpy((*C.char)(unsafe.Pointer(&v21p.Field0[0])), a2)
		C.strcpy((*C.char)(unsafe.Pointer(&v19p.Field0[0])), a2)
		mode := C.short(rules.Field52)
		sub_57A1E0((*C.int)(unsafe.Pointer(v21p)), nil, nil, 4, mode)
		sub_57A1E0((*C.int)(unsafe.Pointer(v19p)), nil, nil, 3, mode)
	}
	if a3 != nil {
		for it := nox_common_list_getFirstSafe_425890((*C.nox_list_item_t)(unsafe.Pointer(a3))); it != nil; it = nox_common_list_getNextSafe_4258A0(it) {
			wstrToNarrowBuf(v23, &(*C.nox_wstring_list_item_t)(unsafe.Pointer(it)).text[0])
			n := strings.IndexByte(string(v23), 0)
			if n < 0 {
				n = len(v23) - 2
			}
			if n+1 < len(v23) {
				v23[n] = '\n'
				v23[n+1] = 0
			}
			nox_fs_fputs(v4, v23c)
		}
	}
	v6 := sub_57A1B0(C.short(rules.Field52))
	nox_fs_fputs(v4, v6)
	nox_fs_fputs(v4, internCStr("\n"))
	for v7 := 1; v7 <= 136; v7++ {
		if bool(nox_xxx_spellIsValid_424B50(v7)) &&
			sub_454000(C.int(uintptr(unsafe.Pointer(&rules.Field24))), C.int(v7)) == 0 &&
			uint32(nox_xxx_spellFlags_424A70(v7))&0x7000000 != 0 &&
			(C.dword_5d4594_2650652 == 0 ||
				sub_454000(C.int(uintptr(unsafe.Pointer(&v21p.Field24))), C.int(v7)) != 0 ||
				sub_454000(C.int(uintptr(unsafe.Pointer(&v19p.Field24))), C.int(v7)) == 0) {
			v9 := GoString(nox_xxx_spellNameByN_424870(v7))
			writeStr("set spell \"" + v9 + "\" off\n")
		}
	}
	v10 := uint32(1)
	for v11 := 0; v11 < 26; v11++ {
		if v10&rules.Field48 == 0 {
			if v12 := sub_415E40(int(v10)); v12 != nil {
				writeStr("set Armor \"" + GoString(v12) + "\" off\n")
			}
		}
		v10 <<= 1
	}
	for i := 0; i < 27; i++ {
		if rules.Field44[i/8]&(1<<(i%8)) == 0 {
			if weapon := sub_4159B0(1 << i); weapon != nil {
				writeStr("set weapon \"" + GoString(weapon) + "\" off\n")
			}
		}
	}
	nox_fs_close(v4)
	return 0
}

//export sub_57CDB0
func sub_57CDB0(a1 *C.int2, a2 *C.float, a3 *C.float2) C.int {
	const diag = C.float(0.70709997)
	pts := unsafe.Slice((*C.float2)(unsafe.Pointer(a2)), 2)
	v9 := int8(sub_57F2A0(&pts[0], a1.field_0, a1.field_4))
	v4 := int8(sub_57F1D0(&pts[1]))
	switch int8(sub_57B500(int(a1.field_0), int(a1.field_4), 64)) {
	case 0:
		if v9 != 1 && v9 != 0 {
			a3.field_0 = diag
			a3.field_4 = diag
			return 1
		}
		a3.field_0 = -diag
		a3.field_4 = -diag
		return 1
	case 1:
		if v9 == 1 || v9 == 2 {
			a3.field_0 = diag
			a3.field_4 = -diag
			return 1
		}
		a3.field_0 = -diag
		a3.field_4 = diag
		return 1
	case 2:
		switch v9 {
		case 0:
			a3.field_0 = -diag
			if v4&2 == 0 {
				a3.field_4 = -diag
				return 1
			}
			a3.field_4 = diag
			return 1
		case 1:
			if v4&1 == 0 {
				a3.field_0 = diag
				a3.field_4 = -diag
				return 1
			}
			a3.field_0 = -diag
			a3.field_4 = -diag
			return 1
		case 2:
			a3.field_0 = diag
			if v4&1 != 0 {
				a3.field_4 = diag
				return 1
			}
			a3.field_4 = -diag
			return 1
		case 3:
			if v4&4 == 0 {
				a3.field_0 = diag
				a3.field_4 = diag
				return 1
			}
			a3.field_0 = -diag
			a3.field_4 = diag
			return 1
		default:
			return 1
		}
	case 3:
		if v9 == 0 {
			a3.field_0 = -diag
			if v4&2 == 0 {
				a3.field_4 = -diag
				return 1
			}
			a3.field_4 = diag
			return 1
		}
		if v9 != 1 {
			a3.field_0 = diag
			a3.field_4 = diag
			return 1
		}
		if v4&1 == 0 {
			a3.field_0 = diag
			a3.field_4 = -diag
			return 1
		}
		a3.field_0 = -diag
		a3.field_4 = -diag
		return 1
	case 4:
		if v9 == 1 {
			if v4&1 == 0 {
				a3.field_0 = diag
				a3.field_4 = -diag
				return 1
			}
			a3.field_0 = -diag
			a3.field_4 = -diag
			return 1
		}
		if v9 == 2 {
			a3.field_0 = diag
			if v4&1 != 0 {
				a3.field_4 = diag
				return 1
			}
			a3.field_4 = -diag
			return 1
		}
		a3.field_0 = -diag
		a3.field_4 = diag
		return 1
	case 5:
		if v9 == 2 {
			a3.field_0 = diag
			if v4&1 != 0 {
				a3.field_4 = diag
				return 1
			}
			a3.field_4 = -diag
			return 1
		}
		if v9 == 3 {
			if v4&4 == 0 {
				a3.field_0 = diag
				a3.field_4 = diag
				return 1
			}
			a3.field_0 = -diag
			a3.field_4 = diag
			return 1
		}
		a3.field_0 = -diag
		a3.field_4 = -diag
		return 1
	case 6:
		if v9 == 0 {
			a3.field_0 = -diag
			if v4&2 == 0 {
				a3.field_4 = -diag
				return 1
			}
			a3.field_4 = diag
			return 1
		}
		if v9 == 3 {
			if v4&4 == 0 {
				a3.field_0 = diag
				a3.field_4 = diag
				return 1
			}
			a3.field_0 = -diag
			a3.field_4 = diag
			return 1
		}
		a3.field_0 = diag
		a3.field_4 = -diag
		return 1
	case 7:
		if v9 == 1 {
			if v4&1 == 0 {
				a3.field_0 = diag
				a3.field_4 = -diag
				return 1
			}
			a3.field_0 = -diag
			a3.field_4 = -diag
			return 1
		}
		if v4&1 != 0 {
			a3.field_0 = diag
			a3.field_4 = diag
			return 1
		}
		a3.field_0 = -diag
		a3.field_4 = diag
		return 1
	case 8:
		if v9 == 2 {
			a3.field_0 = diag
			if v4&1 != 0 {
				a3.field_4 = diag
				return 1
			}
			a3.field_4 = -diag
			return 1
		}
		a3.field_0 = -diag
		if v4&1 == 0 {
			a3.field_4 = diag
			return 1
		}
		a3.field_4 = -diag
		return 1
	case 9:
		if v9 == 3 {
			if v4&4 == 0 {
				a3.field_0 = diag
				a3.field_4 = diag
				return 1
			}
			a3.field_0 = -diag
			a3.field_4 = diag
			return 1
		}
		if v4&4 != 0 {
			a3.field_0 = diag
			a3.field_4 = -diag
			return 1
		}
		a3.field_0 = -diag
		a3.field_4 = -diag
		return 1
	case 0xA:
		if v9 != 0 {
			if v4&2 != 0 {
				a3.field_0 = diag
				a3.field_4 = -diag
				return 1
			}
			a3.field_0 = diag
			a3.field_4 = diag
			return 1
		}
		a3.field_0 = -diag
		if v4&2 == 0 {
			a3.field_4 = -diag
			return 1
		}
		a3.field_4 = diag
		return 1
	default:
		return 0
	}
}

func resetRuleMasks(rules *server.Settings2) {
	for i := range rules.Field24.Vals {
		rules.Field24.Vals[i] = 0xffffffff
	}
	rules.Field44 = [4]byte{255, 255, 255, 255}
	rules.Field48 = 0xffffffff
}

func sameRuleMasks(a, b *server.Settings2) bool {
	return a.Field24 == b.Field24 && a.Field44 == b.Field44 && a.Field48 == b.Field48
}
