package legacy

import (
	"encoding/binary"
	"github.com/opennox/opennox/v1/server"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func nox_xxx_guiEnchantment_41B9C0(a1p unsafe.Pointer, a2p unsafe.Pointer) int32 {
	a1 := AsObjectP(a1p)
	ud := (*server.PlayerUpdateData)(a1.UpdateData)
	var v16 uint8 = 1
	var v18 uint32 = 5
	g306_fread(unsafe.Pointer(&v18), 2)
	if int16(v18) > 5 {
		return 0
	}
	if nox_crypt_IsReadOnly() == 1 && nox_common_gameFlags_check_40A5C0(2048) {
		nox_xxx_spellCastByPlayer_4FEEF0()
		sub_4FE8A0(0)
	}
	if nox_common_gameFlags_check_40A5C0(0x2000) {
		v16 = 0
	}
	g306_fread(unsafe.Pointer(&v16), 1)
	if v16 != 0 {
		if !nox_common_gameFlags_check_40A5C0(2048) {
			return 0
		}
		if nox_crypt_IsReadOnly() != 0 {
			var v22 uint32
			g306_fread(unsafe.Pointer(&v22), 1)
			var v27 [256]int8
			var v24 [3]int32
			for v5 := 0; v5 < int(uint8(v22)); v5++ {
				var v20 uint32
				g306_fread(unsafe.Pointer(&v20), 1)
				ln := uint8(v20)
				g306_fread(unsafe.Pointer(&v27[0]), uint32(ln))
				v27[ln] = 0
				v6 := int(nox_xxx_enchantByName_424880(&v27[0]))
				var v17 uint32
				g306_fread(unsafe.Pointer(&v17), 2)
				var v21 uint32 = 2
				if int16(v18) >= 2 {
					g306_fread(unsafe.Pointer(&v21), 1)
				}
				v24[0] = int32(uintptr(a1p))
				v24[1] = int32(math.Float32bits(a1.PosVec.X))
				v24[2] = int32(math.Float32bits(a1.PosVec.Y))
				v8 := nox_xxx_getEnchantSpell_424920(int(v6))
				obj := (*nox_object_t)(a1p)
				nox_xxx_spellAccept_4FD400(v8, obj, obj, obj, (*server.SpellAcceptArg)(unsafe.Pointer(&v24[0])), int(uint8(v21)))
				v9 := uint16(v17)
				if v9 == 0 {
					v9 = uint16(gameFPS())
					v17 = gameFPS()
				}
				if v6 >= 0 && v6 < len(a1.BuffsDur) {
					a1.BuffsDur[v6] = v9
				}
				if v6 == 26 && int16(v18) >= 3 {
					var v23 uint32
					g306_fread(unsafe.Pointer(&v23), 4)
					v10 := uintptr(uint32(sub_4FF2D0(51, int32(uintptr(a1p)))))
					if v10 != 0 {
						(*server.DurSpell)(unsafe.Pointer(v10)).Field72 = int32(v23)
					}
				}
			}
		} else {
			var v22 uint32 = uint32(uint8(sub_424CB0((*nox_object_t)(a1p))))
			g306_fread(unsafe.Pointer(&v22), 1)
			obj := (*nox_object_t)(a1p)
			for i := int(sub_424D00()); i != -1; i = int(sub_424D20(int32(i))) {
				if nox_xxx_testUnitBuffs_4FF350(obj, int8(i)) != 0 {
					v3 := nox_xxx_getEnchantName_4248F0(int(i))
					var v20 uint32 = uint32(uint8(cStrlen(v3)))
					g306_fread(unsafe.Pointer(&v20), 1)
					g306_fread(unsafe.Pointer(v3), uint32(uint8(v20)))
					g306_fread(unsafe.Pointer(&a1.BuffsDur[i]), 2)
					var v21 uint32 = uint32(uint8(nox_xxx_buffGetPower_4FF570(obj, int32(i))))
					g306_fread(unsafe.Pointer(&v21), 1)
					if i == 26 {
						var v17 uint32 = 100
						v4 := uintptr(uint32(sub_4FF2D0(51, int32(uintptr(a1p)))))
						if v4 != 0 {
							v17 = uint32((*server.DurSpell)(unsafe.Pointer(v4)).Field72)
						}
						g306_fread(unsafe.Pointer(&v17), 4)
					}
				}
			}
		}
		if int16(v18) >= 5 && ud.Player.PlayerClass() == 0 {
			obj := (*nox_object_t)(a1p)
			v14 := uint8(nox_common_playerIsAbilityActive_4FC250(obj, 1))
			g306_fread(unsafe.Pointer(&v14), 1)
			if nox_crypt_IsReadOnly() == 1 && v14 == 1 {
				sub_4FC670(1)
			}
			v15 := uint8(nox_common_playerIsAbilityActive_4FC250(obj, 4))
			g306_fread(unsafe.Pointer(&v15), 1)
			v23 := uint32(sub_4FC030(obj, 4))
			g306_fread(unsafe.Pointer(&v23), 4)
			if nox_crypt_IsReadOnly() == 1 && v15 == 1 {
				nox_xxx_playerExecuteAbil_4FBB70(obj, 4)
				sub_4FC070(obj, 4, int(v23))
			}
			j := 2
			if v14 != 1 {
				j = 1
			}
			for ; j < 6; j++ {
				v17 := uint32(sub_4FBE60((*server.Object)(a1p), int(j)))
				g306_fread(unsafe.Pointer(&v17), 4)
				if nox_crypt_IsReadOnly() == 1 {
					sub_4FBEA0((*server.Object)(a1p), int(j), int(v17))
					if v17 != 0 {
						nox_xxx_netAbilRepotState_4D8100(obj, int8(j), 0)
					}
				}
			}
		}
	}
	if uint16(v18) == 4 && ud.Player.PlayerClass() == 0 {
		obj := (*nox_object_t)(a1p)
		v14 := uint8(nox_common_playerIsAbilityActive_4FC250(obj, 1))
		g306_fread(unsafe.Pointer(&v14), 1)
		if nox_crypt_IsReadOnly() == 1 && v14 == 1 {
			sub_4FC670(1)
		}
		v15 := uint8(nox_common_playerIsAbilityActive_4FC250(obj, 4))
		g306_fread(unsafe.Pointer(&v15), 1)
		v19v := uint32(sub_4FC030(obj, 4))
		g306_fread(unsafe.Pointer(&v19v), 4)
		if nox_crypt_IsReadOnly() == 1 && v15 == 1 {
			nox_xxx_playerExecuteAbil_4FBB70(obj, 4)
			sub_4FC070(obj, 4, int(v19v))
		}
		k := 2
		if v14 != 1 {
			k = 1
		}
		for ; k < 6; k++ {
			v17 := uint32(sub_4FBE60((*server.Object)(a1p), int(k)))
			g306_fread(unsafe.Pointer(&v17), 4)
			if nox_crypt_IsReadOnly() == 1 {
				sub_4FBEA0((*server.Object)(a1p), int(k), int(v17))
				if v17 != 0 {
					nox_xxx_netAbilRepotState_4D8100(obj, int8(k), 0)
				}
			}
		}
	}
	return 1
}

func sub_41BEC0(a1p unsafe.Pointer, a2p unsafe.Pointer) int32 {
	pl := (*server.PlayerUpdateData)(AsObjectP(a1p).UpdateData).Player
	var flag uint8 = 1
	var v10 uint32 = 1
	g306_fread(unsafe.Pointer(&v10), 2)
	if int16(v10) > 1 {
		return 0
	}
	if nox_common_gameFlags_check_40A5C0(0x2000) {
		flag = 0
	}
	g306_fread(unsafe.Pointer(&flag), 1)
	if flag == 0 {
		return 1
	}
	if !nox_common_gameFlags_check_40A5C0(2048) {
		return 0
	}
	var v8 uint32
	for i := pl.Journal; i != nil; i = i.Next {
		v8++
	}
	g306_fread(unsafe.Pointer(&v8), 2)
	if nox_crypt_IsReadOnly() != 1 {
		if uint16(v8) > 0 {
			v6 := pl.Journal
			for j := v6.Next; j != nil; j = j.Next {
				v6 = j
			}
			for ; v6 != nil; v6 = v6.Prev {
				var v9 uint32 = uint32(uint8(cStrlen((*int8)(unsafe.Pointer(v6)))))
				g306_fread(unsafe.Pointer(&v9), 1)
				g306_fread(unsafe.Pointer(&v6.EntryBuf[0]), uint32(uint8(v9)))
				g306_fread(unsafe.Pointer(&v6.Field3), 2)
			}
		}
		return 1
	}
	sub_4277B0((*nox_object_t)(a1p), 0xFFFF)
	if uint16(v8) == 0 {
		return 1
	}
	var v12 [64]int8
	for v5 := 0; v5 < int(uint16(v8)); v5++ {
		var v9 uint32
		var v11 uint32
		g306_fread(unsafe.Pointer(&v9), 1)
		ln := uint8(v9)
		g306_fread(unsafe.Pointer(&v12[0]), uint32(ln))
		v12[ln] = 0
		g306_fread(unsafe.Pointer(&v11), 2)
		nox_xxx_comJournalEntryAdd_427500((*nox_object_t)(a1p), &v12[0], int16(v11))
	}
	return 1
}

func sub_41C080(a1p unsafe.Pointer, a2p unsafe.Pointer) int32 {
	v1 := (*nox_object_t)(a1p)
	pl := (*server.PlayerUpdateData)(AsObjectP(a1p).UpdateData).Player
	if nox_common_gameFlags_check_40A5C0(0x2000) {
		return 1
	}
	var ver uint32 = 5
	g306_fread(unsafe.Pointer(&ver), 2)
	if int16(ver) > 5 {
		return 0
	}
	if int16(ver) >= 5 {
		if nox_crypt_IsReadOnly() != 0 {
			var v6 [4]byte
			g306_fread(unsafe.Pointer(&v6[0]), 4)
		} else {
			oid := nox_server_LastObjectScriptID()
			g306_fread(unsafe.Pointer(&oid), 4)
			nox_server_SetLastObjectScriptID(oid)
		}
	}
	if nox_crypt_IsReadOnly() == 0 {
		alloc.StrCopyZero(pl.SaveNameBuf[:], cGoString(nox_xxx_mapGetMapName_409B40()))
	}
	n := uint16(len(alloc.GoStringS(pl.SaveNameBuf[:])))
	g306_fread(unsafe.Pointer(&n), 2)
	wire := saveMapNameWire(pl, n)
	if wire == nil {
		return 0
	}
	if n != 0 {
		g306_fread(unsafe.Pointer(&wire[0]), uint32(len(wire)))
	}
	copy(pl.SaveNameBuf[:], wire)
	pl.SaveNameBuf[n] = 0
	var result int32
	if int16(ver) >= 2 {
		if nox_crypt_IsReadOnly() != 0 {
			result = sub_500B70()
		} else {
			result = sub_500A60()
		}
		if result == 0 {
			return result
		}
	}
	if int16(ver) >= 3 {
		result = int32(sub_5000B0(v1))
		if result == 0 {
			return result
		}
	}
	if int16(ver) >= 4 {
		var v5 uint32 = uint32(uint8(sub_450750()))
		g306_fread(unsafe.Pointer(&v5), 1)
		sub_450760(int8(v5))
		return 1
	}
	sub_450760(0)
	return 1
}

func sub_41C280(a1 unsafe.Pointer) int32 {
	var v4 uint32 = 3
	g306_fread(unsafe.Pointer(&v4), 2)
	if int16(v4) > 3 {
		return 0
	}
	result := sub_460940(a1)
	if result != 0 {
		var b uint8
		if int16(v4) >= 2 {
			b = uint8(nox_xxx_buttonsGetSelectedRow_45E180())
			g306_fread(unsafe.Pointer(&b), 1)
			if nox_crypt_IsReadOnly() == 1 {
				nox_xxx_clientUpdateButtonRow_45E110(int32(b))
			}
			b = uint8(sub_4604E0())
			g306_fread(unsafe.Pointer(&b), 1)
			if nox_crypt_IsReadOnly() == 1 {
				nox_client_trapSetSelect_4604B0(int32(b))
			}
		}
		if int16(v4) >= 3 {
			v2 := nox_common_playerInfoGetByID_417040(int(nox_player_netCode_85319C))
			if v2 != nil {
				b = byte(asPlayerS(v2).SummonOrderAll)
			} else {
				b = 4
			}
			g306_fread(unsafe.Pointer(&b), 1)
			if nox_crypt_IsReadOnly() == 1 {
				if nox_common_gameFlags_check_40A5C0(2048) {
					pid := asPlayerS(v2).PlayerInd
					nox_xxx_orderUnitLocal_500C70(int32(pid), int32(b))
				}
			}
		}
		result = 1
	}
	return result
}

func nox_xxx_parseFileInfoData_41C3B0(a1 int32) int32 {
	var v5 uint32 = 12
	g306_fread(unsafe.Pointer(&v5), 2)
	if int16(v5) > 12 {
		return 0
	}
	p10980 := memmap.PtrUint32(0x85B3FC, 10980)
	if nox_common_gameFlags_check_40A5C0(0x2000) {
		*p10980 &^= 1
		if nox_common_gameFlags_check_40A5C0(4096) || nox_xxx_isQuest_4D6F50() != 0 || sub_4D6F70() != 0 {
			*p10980 |= 4
		} else {
			*p10980 |= 2
		}
	} else {
		*p10980 = (*p10980 & 0xFFFFFFF9) | 1
	}
	g306_fread(memmap.PtrOff(0x85B3FC, 10980), 4)
	var v4 uint32
	var v3 uint32
	if nox_crypt_IsReadOnly() != 0 {
		g306_fread(unsafe.Pointer(&v4), 2)
		g306_fread(memmap.PtrOff(0x85B3FC, 10984), uint32(int32(int16(v4))))
		*memmap.PtrUint8(0x85B3FC, 10984+uintptr(int16(v4))) = 0
		g306_fread(unsafe.Pointer(&v3), 1)
		g306_fread(memmap.PtrOff(0x85B3FC, 12008), uint32(uint8(v3)))
		*memmap.PtrUint8(0x85B3FC, 12008+uintptr(uint8(v3))) = 0
	} else {
		v4 = uint32(cStrlen((*int8)(memmap.PtrOff(0x85B3FC, 10984))))
		g306_fread(unsafe.Pointer(&v4), 2)
		g306_fread(memmap.PtrOff(0x85B3FC, 10984), uint32(int32(int16(v4))))
		v3 = uint32(uint8(cStrlen((*int8)(memmap.PtrOff(0x85B3FC, 12008)))))
		g306_fread(unsafe.Pointer(&v3), 1)
		g306_fread(memmap.PtrOff(0x85B3FC, 12008), uint32(uint8(v3)))
	}
	g306_localtime((*noxSYSTEMTIME)(memmap.PtrOff(0x85B3FC, 12168)))
	for off := uintptr(12168); off <= 12182; off += 2 {
		g306_fread(memmap.PtrOff(0x85B3FC, off), 2)
	}
	g306_fread(memmap.PtrOff(0x85B3FC, 12187), 3)
	g306_fread(memmap.PtrOff(0x85B3FC, 12184), 3)
	g306_fread(memmap.PtrOff(0x85B3FC, 12190), 3)
	g306_fread(memmap.PtrOff(0x85B3FC, 12193), 3)
	g306_fread(memmap.PtrOff(0x85B3FC, 12196), 3)
	for off := uintptr(12199); off <= 12203; off++ {
		g306_fread(memmap.PtrOff(0x85B3FC, off), 1)
	}
	if nox_crypt_IsReadOnly() != 0 {
		g306_fread(unsafe.Pointer(&v3), 1)
		g306_fread(memmap.PtrOff(0x85B3FC, 12204), uint32(2*uint32(uint8(v3))))
		*memmap.PtrUint16(0x85B3FC, 12204+2*uintptr(uint8(v3))) = 0
	} else {
		v3 = uint32(uint8(nox_wcslen((*uint16)(memmap.PtrOff(0x85B3FC, 12204)))))
		g306_fread(unsafe.Pointer(&v3), 1)
		g306_fread(memmap.PtrOff(0x85B3FC, 12204), uint32(2*uint32(uint8(v3))))
	}
	g306_fread(memmap.PtrOff(0x85B3FC, 12254), 1)
	*memmap.PtrUint8(0x85B3FC, 12255) = 0
	g306_fread(memmap.PtrOff(0x85B3FC, 12255), 1)
	if nox_crypt_IsReadOnly() == 0 {
		*memmap.PtrUint8(0x85B3FC, 12256) = uint8(sub_467590())
	}
	g306_fread(memmap.PtrOff(0x85B3FC, 12256), 1)
	if int16(v5) >= 11 {
		cStrcpy((*int8)(memmap.PtrOff(0x85B3FC, 12136)), nox_xxx_mapGetMapName_409B40())
		v3 = uint32(uint8(cStrlen((*int8)(memmap.PtrOff(0x85B3FC, 12136)))))
		g306_fread(unsafe.Pointer(&v3), 1)
		g306_fread(memmap.PtrOff(0x85B3FC, 12136), uint32(uint8(v3)))
		*memmap.PtrUint8(0x85B3FC, 12136+uintptr(uint8(v3))) = 0
	}
	if int16(v5) < 12 {
		*memmap.PtrUint8(0x85B3FC, 12257) = 0
	} else {
		g306_fread(memmap.PtrOff(0x85B3FC, 12257), 1)
	}
	return 1
}

func sub_41CAC0(a1 *int8, a2 unsafe.Pointer) {
	// The native entry point requires a caller-sized destination.
	readPlayerSections(a1, a2, math.MaxInt)
}

func readPlayerSections(a1 *int8, dst unsafe.Pointer, capacity int) {
	f := nox_binfile_open_408CC0(a1, 0)
	if f == nil {
		return
	}
	defer nox_binfile_close_408D90(f)
	if nox_binfile_cryptSet_408D40(f, 27) == 0 {
		return
	}
	offset := 0
	for {
		var v13 int32
		nox_binfile_fread_408E40((*int8)(unsafe.Pointer(&v13)), 4, 1, f)
		if v13 == 0 {
			if offset <= capacity-4 {
				clear(unsafe.Slice((*byte)(dst), offset+4)[offset:])
			}
			return
		}
		v5 := nox_binfile_ftell_426A50(f)
		var v12 int32
		nox_binfile_fread_align_408FE0((*int8)(unsafe.Pointer(&v12)), 4, 1, f)
		v6 := nox_binfile_ftell_426A50(f)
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
				nox_binfile_fread_408E40((*int8)(unsafe.Pointer(&b)), 1, 1, f)
				payload[i] = b
			}
			offset = int(end)
		default:
			nox_binfile_fseek_409050(f, int(v12), SEEK_CUR)
		}
	}
}

func sub_41D670(a1 *int8) int32 {
	var v3 uint16
	var v4 [72]int8
	if sub_420230(&v4[0], &v3) == 0 {
		return 0
	}
	sub_4200E0()
	cAbort()
	return 0
}

func sub_41D6C0() int32 {
	v0 := 1
	var v9 uint16
	var v14 [72]int8
	var v15 [1024]int8
	v15b := unsafe.Slice((*byte)(unsafe.Pointer(&v15[0])), len(v15))
	v11 := 1
	v12 := 1
	if sub_420230(&v14[0], &v9) == 0 {
		return 0
	}
	if uint32(nox_common_playerInfoCount_416F40()) > 25 {
		v1 := nox_common_playerInfoGetFirst_416EA0()
		var v10 *nox_playerInfo
		for v13 := 25; v13 > 0; v13-- {
			if asPlayerS(v1).Field2096Buf[0] != 0 {
				if v0 != 0 {
					cStrcat(&v15[0], (*int8)(unsafe.Pointer(&asPlayerS(v1).Field2096Buf[0])))
					v0 = 0
				} else {
					binary.LittleEndian.PutUint16(v15b[cStrlen(&v15[0]):], *memmap.PtrUint16(0x587000, 58112))
					cStrcat(&v15[0], (*int8)(unsafe.Pointer(&asPlayerS(v1).Field2096Buf[0])))
				}
			}
			v10 = nox_common_playerInfoGetNext_416EE0(v1)
			v1 = v10
		}
		if v0 == 0 {
			sub_4200E0()
			cAbort()
		}
		v3 := 1
		if v10 == nil {
			if v11 != 0 && v12 == 1 {
				return 1
			}
			return 0
		}
		v15[0] = 0
		v4 := nox_common_playerInfoGetNext_416EE0(v10)
		if v4 == nil {
			if v11 != 0 && v12 == 1 {
				return 1
			}
			return 0
		}
		for v4 != nil {
			if asPlayerS(v4).Field2096Buf[0] != 0 {
				if v3 != 0 {
					cStrcat(&v15[0], (*int8)(unsafe.Pointer(&asPlayerS(v4).Field2096Buf[0])))
					v3 = 0
				} else {
					binary.LittleEndian.PutUint16(v15b[cStrlen(&v15[0]):], *memmap.PtrUint16(0x587000, 58116))
					cStrcat(&v15[0], (*int8)(unsafe.Pointer(&asPlayerS(v4).Field2096Buf[0])))
				}
			}
			v4 = nox_common_playerInfoGetNext_416EE0(v4)
		}
		if v3 == 0 {
			sub_4200E0()
			cAbort()
		}
		if v11 != 0 && v12 == 1 {
			return 1
		}
		return 0
	}
	v7 := nox_common_playerInfoGetFirst_416EA0()
	if v7 != nil {
		for v7 != nil {
			if asPlayerS(v7).Field2096Buf[0] != 0 {
				if v0 != 0 {
					cStrcat(&v15[0], (*int8)(unsafe.Pointer(&asPlayerS(v7).Field2096Buf[0])))
					v0 = 0
				} else {
					binary.LittleEndian.PutUint16(v15b[cStrlen(&v15[0]):], *memmap.PtrUint16(0x587000, 58120))
					cStrcat(&v15[0], (*int8)(unsafe.Pointer(&asPlayerS(v7).Field2096Buf[0])))
				}
			}
			v7 = nox_common_playerInfoGetNext_416EE0(v7)
		}
		if v0 == 0 {
			sub_4200E0()
			cAbort()
		}
	}
	return int32(v11)
}

func nox_xxx_reconAttempt_41E390() int32 {
	var result int32
	if gameFrame()-uint32(dword_5d4594_528264) <= uint32(3600*gameFPS()) {
		result = int32(dword_5d4594_528252)
		if dword_5d4594_528252 != 0 {
			result = int32(dword_5d4594_528256)
			if dword_5d4594_528256 == 0 {
				msg, freeMsg := alloc.CString("RECON: Attempting to re-login")
				g306_netlog0((*int8)(unsafe.Pointer(msg)))
				freeMsg()
				sub_40E090()
				result = nox_xxx_officialStringCmp_41FDE0()
				if result == 1 {
					dword_5d4594_528256 = 1
				} else {
					result = sub_41E470()
				}
			}
		}
	} else {
		sub_41E370()
		result = sub_41E4B0(1)
	}
	return result
}

func nox_xxx_reconStart_41E400() {
	if dword_5d4594_528252 != 1 && dword_5d4594_528256 != 1 {
		if dword_5d4594_528260 == 0 {
			if dword_5d4594_528264 == 0 {
				fmtStr, freeFmt := alloc.CString("RECON: Starting reconnection process frame (%d)")
				g306_netlog1((*int8)(unsafe.Pointer(fmtStr)), int32(gameFrame()))
				freeFmt()
				dword_5d4594_528252 = 1
				dword_5d4594_528256 = 0
				dword_5d4594_528264 = uint32(gameFrame())
				dword_5d4594_528260 = uint32(gameFrame() + 120*gameFPS())
			}
		}
	}
}

func sub_41E470() int32 {
	fmtStr, freeFmt := alloc.CString("RECON: TryReconnectAgain called on frame (%d)")
	g306_netlog1((*int8)(unsafe.Pointer(fmtStr)), int32(gameFrame()))
	freeFmt()
	dword_5d4594_528256 = 0
	result := int32(gameFrame() + 120*gameFPS())
	dword_5d4594_528260 = uint32(gameFrame() + 120*gameFPS())
	return result
}

func g306ParseHostPort(src string, a1 *int8, a2 *uint16) {
	*a1 = 0
	*a2 = 0
	toks := strings.FieldsFunc(src, func(r rune) bool { return r == ';' })
	if len(toks) >= 2 {
		s, freeS := alloc.CString(toks[1])
		cStrcpy(a1, (*int8)(unsafe.Pointer(s)))
		freeS()
	}
	if len(toks) >= 3 {
		s, freeS := alloc.CString(toks[2])
		*a2 = uint16(cAtoi((*int8)(unsafe.Pointer(s))))
		freeS()
	}
}

func sub_420230(a1 *int8, a2 *uint16) int32 {
	if a1 == nil || a2 == nil {
		return 0
	}
	v2 := (*directoryEntry)(unsafe.Pointer(uintptr(dword_5d4594_534808)))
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

func sub_420360(a1 *int8, a2 *uint16) int32 {
	if a1 == nil || a2 == nil {
		return 0
	}
	*a1 = 0
	*a2 = 0
	v2 := (*directoryEntry)(unsafe.Pointer(uintptr(dword_5d4594_534808)))
	if v2 == nil {
		return 0
	}
	for {
		if strings.EqualFold(alloc.GoString(&v2.Kind[0]), "GAM") {
			if nox_common_gameFlags_check_40A5C0(4096) {
				if strings.EqualFold(alloc.GoString(&v2.Name[0]), "Quest gameres server") {
					g306ParseHostPort(alloc.GoString(&v2.Address[0]), a1, a2)
				}
			} else {
				if !nox_common_gameFlags_check_40A5C0(0x2000) {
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

func g306_netlog0(s *int8) {
	nox_xxx_networkLog_printf_413D30("%s", s)
}

func g306_netlog1(fmt *int8, a int32) {
	nox_xxx_networkLog_printf_413D30(fmt, a)
}
