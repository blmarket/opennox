package legacy

import (
	"encoding/binary"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func nox_thing_weapon_draw(a1 *int32, dr *nox_drawable) int32 {
	sub_4B95D0(dr)
	return nox_thing_static_draw((*uint32)(unsafe.Pointer(a1)), dr)
}

func nox_thing_weapon_animate_draw(a1 *int32, dr *nox_drawable) int32 {
	sub_4B95D0(dr)
	return nox_thing_animate_draw((*uint32)(unsafe.Pointer(a1)), dr)
}

func nox_thing_spherical_shield_draw(a1 *int32, dr *nox_drawable) int32 {
	v2 := AsDrawableP(unsafe.Pointer(dr)).UnionEffect().Field_108
	var v4 *nox_drawable
	if nox_xxx_netTestHighBit_578B70(uint32(v2)) != 0 {
		v3 := nox_xxx_netClearHighBit_578B30(int16(v2))
		v4 = nox_xxx_netSpriteByCodeStatic_45A720(int(v3))
	} else {
		v5 := nox_xxx_netClearHighBit_578B30(int16(v2))
		v4 = nox_xxx_netSpriteByCodeDynamic_45A6F0(int(v5))
	}
	if v4 != nil {
		p4 := unsafe.Pointer(v4)
		nox_xxx_updateSpritePosition_49AA90(dr, int(int32(uint32(AsDrawableP(p4).PosVec.X))), int(int32(uint32(AsDrawableP(p4).PosVec.Y))+3))
		return nox_thing_animate_draw((*uint32)(unsafe.Pointer(a1)), dr)
	}
	GetClient().Nox_xxx_spriteDeleteStatic_45A4E0_drawable(asDrawable(dr))
	return 0
}

func nox_thing_glyph_draw(a1 *int32, dr *nox_drawable) int32 {
	pDr := unsafe.Pointer(dr)
	alpha := byte(uintptr(pDr))
	plrDr := (*nox_drawable)(*(*unsafe.Pointer)(memmap.PtrOff(0x852978, 8)))
	if noxflags.HasGame(noxflags.GameFlag(2)) && plrDr != nil {
		if uint32(AsDrawableP(pDr).ObjFlags)&0x40000000 != 0 {
			alpha = 0xFF
		} else if bool(nox_client_drawable_testBuff_4356C0(plrDr, 21)) {
			nox_xxx_draw_434600(1)
			nox_draw_setColorMultAndIntensity_433E40(int(int32(dword_8531A0_2572)))
			alpha = 0xFF
		} else {
			pPlr := unsafe.Pointer(plrDr)
			v4 := int32(uint32(AsDrawableP(pDr).PosVec.X)) - int32(uint32(AsDrawableP(pPlr).PosVec.X))
			v5 := int32(uint32(AsDrawableP(pDr).PosVec.Y)) - int32(uint32(AsDrawableP(pPlr).PosVec.Y))
			v6 := v4*v4 + v5*v5
			if v6 >= 22500 {
				return 1
			}
			alpha = byte(int8(-56 - 200*v6/22500))
		}
	}
	nox_client_drawEnableAlpha_434560(1)
	nox_client_drawSetAlpha_434580(uint8(alpha))
	v7 := nox_thing_animate_draw((*uint32)(unsafe.Pointer(a1)), dr)
	nox_client_drawEnableAlpha_434560(0)
	nox_xxx_draw_434600(0)
	return v7
}

func nox_thing_cond_animate_draw(a1 *uint32, dr *nox_drawable) int32 {
	v2 := (*nox_thing_cond_animate_draw_t)(dr.field_76)
	idx := 1
	if dr.flags30&0x1000000 != 0 {
		idx = 0
	}
	v3 := unsafe.Pointer(v2.images[idx])
	v4 := int32(v2.count[idx])
	v5 := int32(v2.frame_dur[idx])
	v6 := int32(v2.kind[idx])
	var v10 int32
	switch v6 {
	case 2:
		v10 = int32((gameFrame() + uint32(dr.field_32)) / uint32(v5+1))
		if v10 >= v4 {
			v10 %= v4
		}
	case 4:
		v10 = int32(nox_common_randomIntMinMax_415FF0(0, int(v4), internCStr("C:\\NoxPost\\src\\client\\Draw\\CAniDraw.c"), 57))
	case 5:
		v10 = int32(dr.field_77)
	default:
		return 0
	}
	img := unsafe.Slice((*unsafe.Pointer)(v3), int(v10)+1)[v10]
	nox_xxx_drawObject_4C4770_draw((*nox_draw_viewport_t)(unsafe.Pointer(a1)), dr, img)
	return 1
}

func sub_42EBB0(a1 uint32, fnc unsafe.Pointer, field_4 int32, name *int8) {
	if a1 == 1 {
		n := int(ptr_5D4594_754088_cnt)
		arr := (*obj_5D4594_754088_t)(alloc.ReallocPinned(unsafe.Pointer(ptr_5D4594_754088), unsafe.Sizeof(obj_5D4594_754088_t{})*uintptr(n+1)))
		if arr == nil {
			panic("sub_42EBB0: realloc failed")
		}
		ptr_5D4594_754088 = arr
		el := &unsafe.Slice(arr, n+1)[n]
		el.fnc = (*[0]byte)(fnc)
		el.field_4 = field_4
		cStrcpy(&el.name[0], name)
		ptr_5D4594_754088_cnt++
	} else if a1 == 2 {
		n := int(ptr_5D4594_754092_cnt)
		arr := (*obj_5D4594_754088_t)(alloc.ReallocPinned(unsafe.Pointer(ptr_5D4594_754092), unsafe.Sizeof(obj_5D4594_754088_t{})*uintptr(n+1)))
		if arr == nil {
			panic("sub_42EBB0: realloc failed")
		}
		ptr_5D4594_754092 = arr
		el := &unsafe.Slice(arr, n+1)[n]
		el.fnc = (*[0]byte)(fnc)
		el.field_4 = field_4
		cStrcpy(&el.name[0], name)
		ptr_5D4594_754092_cnt++
	}
}

func nox_xxx_netSendChat_528AC0(a1p *nox_object_t, a2 *uint16, a3 uint16) int32 {
	pkt, free := alloc.New(chatPacket{})
	defer free()
	narrow := nox_xxx_cliCanTalkMB_4100F0((*int16)(unsafe.Pointer(a2))) != 0
	code := uint16(nox_xxx_netGetUnitCodeServ_578AC0(a1p))
	p1 := unsafe.Pointer(a1p)
	pkt.init(code, uint16(int64(AsObjectP(p1).PosVec.X)), uint16(int64(AsObjectP(p1).PosVec.Y)), uint16(a3), byte(nox_wcslen(a2)+1), narrow)
	if narrow {
		wstrToNarrowBuf(pkt.Text[:], a2)
	} else {
		nox_wcscpy((*uint16)(unsafe.Pointer(&pkt.Text[0])), a2)
	}
	sz := pkt.size()
	var result *nox_object_t
	for i := nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = nox_xxx_getNextPlayerUnit_4DA7F0(i) {
		pl := unsafe.Pointer(asPlayerUpdate(AsObjectP(unsafe.Pointer(i)).UpdateData).Player)
		nox_netlist_addToMsgListCli_40EBC0(int(AsPlayerP(pl).PlayerInd), 1, (*uint8)(unsafe.Pointer(pkt)), sz)
		result = i
	}
	_ = result
	return 0
}

func sub_4952E0(a1 *uint16) int32 {
	v11p, free11 := alloc.New([32]uint16{})
	defer free11()
	v12p, free12 := alloc.New([32]uint16{})
	defer free12()
	v13p, free13 := alloc.New([64]uint16{})
	defer free13()
	v11 := &v11p[0]
	v12 := &v12p[0]
	v13 := &v13p[0]
	v11p[0] = 0

	type deathMsgPkt276 struct {
		_         uint16
		Attacker1 uint16
		Attacker2 uint16
		Victim    uint16
	}
	pkt := (*deathMsgPkt276)(unsafe.Pointer(a1))
	file := internCStr("C:\\NoxPost\\src\\client\\Network\\deathmsg.c")
	id1 := pkt.Attacker1
	var v1 *nox_playerInfo
	if id1 != 0 {
		v1 = nox_common_playerInfoGetByID_417040(int(id1))
	}
	if v1 != nil {
		v2 := nox_strman_loadString_40F1D0(internCStr("die.c:LocalizeAttacker"), nil, file, 48)
		nox_go_swprintf_276_ptr(v13, v2, unsafe.Pointer(&(*server.Player)(unsafe.Pointer(v1)).NameFinal[0]))
		if id2 := pkt.Attacker2; id2 != 0 {
			if v3 := nox_common_playerInfoGetByID_417040(int(id2)); v3 != nil {
				nox_go_swprintf_276_ptr(v12, internWStr(" + %s"), unsafe.Pointer(&(*server.Player)(unsafe.Pointer(v3)).NameFinal[0]))
				nox_wcscat(v13, v12)
			}
		}
	} else {
		v9 := nox_strman_loadString_40F1D0(internCStr("die.c:AttackerNasty"), nil, file, 65)
		v4 := nox_strman_loadString_40F1D0(internCStr("die.c:LocalizeAttacker"), nil, file, 64)
		nox_go_swprintf_276_ptr(v13, v4, unsafe.Pointer(v9))
	}
	if id3 := pkt.Victim; id3 != 0 {
		if v5 := nox_common_playerInfoGetByID_417040(int(id3)); v5 != nil {
			v6 := nox_strman_loadString_40F1D0(internCStr("die.c:LocalizeVictim"), nil, file, 72)
			nox_go_swprintf_276_ptr(v11, v6, unsafe.Pointer(&(*server.Player)(unsafe.Pointer(v5)).NameFinal[0]))
		}
	}
	return nox_go_console_printf_276_2w(NOX_CONSOLE_WHITE, (*uint16)(memmap.PtrOff(0x587000, 161668)), v11, v13)
}

func nox_thing_maiden_draw(a1 *uint32, dr *nox_drawable) int32 {
	if !noxflags.HasGame(noxflags.GameFlag(0x200000)) {
		npc := (*server.NPC)(nox_npc_by_id(int(dr.field_32)))
		if npc == nil {
			return 1
		}
		for v10, col := range npc.Color8 {
			nox_draw_setMaterial_4341D0(v10+1, int(int32(col)))
		}
		return int32(nox_thing_monster_draw((*nox_draw_viewport_t)(unsafe.Pointer(a1)), dr))
	}
	v2 := nox_server_getFirstObject_4DA790()
	for v2 != nil {
		if dr.field_32 == v2.extent {
			mud := asMonsterUpdate(unsafe.Pointer(v2.data_update))
			for v6, col := range mud.Color {
				nox_draw_setMaterial_4340A0(v6+1, int(col.R), int(col.G), int(col.B))
			}
			break
		}
		v2 = nox_server_getNextObject_4DA7A0(v2)
	}
	return int32(nox_thing_monster_draw((*nox_draw_viewport_t)(unsafe.Pointer(a1)), dr))
}

func nox_thing_boulder_draw(a1 *int32, dr *nox_drawable) int32 {
	pDr := unsafe.Pointer(dr)
	v2 := AsDrawableP(pDr).DrawData
	if AsDrawableP(pDr).UnionEffect().Field_108 == 0 && AsDrawableP(pDr).UnionEffect().Field_109 == 0 {
		AsDrawableP(pDr).UnionEffect().Field_108 = uint32(AsDrawableP(pDr).PosVec.X)
		AsDrawableP(pDr).UnionEffect().Field_109 = uint32(AsDrawableP(pDr).PosVec.Y)
	}
	v3 := int32(uint32(AsDrawableP(pDr).PosVec.X)) - int32(AsDrawableP(pDr).UnionEffect().Field_108)
	v4 := int32(uint32(AsDrawableP(pDr).PosVec.Y)) - int32(AsDrawableP(pDr).UnionEffect().Field_109)
	drawCur := func() int32 {
		d := (*nox_thing_static_random_draw_t)(v2)
		idx := AsDrawableP(pDr).UnionEffect().Field_110 + AsDrawableP(pDr).UnionEffect().Field_111
		img := unsafe.Slice((*unsafe.Pointer)(unsafe.Pointer(d.images)), int(idx)+1)[idx]
		nox_xxx_drawObject_4C4770_draw((*nox_draw_viewport_t)(unsafe.Pointer(a1)), dr, img)
		return 1
	}
	if v3*v3+v4*v4 < 100 {
		return drawCur()
	}
	if v4 > 0 {
		if v3 <= 0 {
			AsDrawableP(pDr).UnionEffect().Field_111 = 0
		} else {
			AsDrawableP(pDr).UnionEffect().Field_111 = 16
		}
		v5 := AsDrawableP(pDr).UnionEffect().Field_110 + 1
		if v5 >= 0x10 {
			v5 = 0
		}
		AsDrawableP(pDr).UnionEffect().Field_110 = v5
	} else {
		if v3 <= 0 {
			AsDrawableP(pDr).UnionEffect().Field_111 = 16
		} else {
			AsDrawableP(pDr).UnionEffect().Field_111 = 0
		}
		v6 := AsDrawableP(pDr).UnionEffect().Field_110
		if v6 != 0 {
			AsDrawableP(pDr).UnionEffect().Field_110 = v6 - 1
		} else {
			AsDrawableP(pDr).UnionEffect().Field_110 = 15
		}
	}
	AsDrawableP(pDr).UnionEffect().Field_108 = uint32(AsDrawableP(pDr).PosVec.X)
	AsDrawableP(pDr).UnionEffect().Field_109 = uint32(AsDrawableP(pDr).PosVec.Y)
	return drawCur()
}

func arrowDrawCommon(a1 *int32, dr *nox_drawable, cacheOff uintptr, tailName string) int32 {
	pCache := memmap.PtrUint32(0x5D4594, cacheOff)
	v2 := *pCache
	if v2 == 0 {
		v2 = thingTypeIndByIDC(internCStr(tailName))
		*pCache = v2
	}
	pDr := unsafe.Pointer(dr)
	x := int32(uint32(AsDrawableP(pDr).PosVec.X))
	y := int32(uint32(AsDrawableP(pDr).PosVec.Y))
	ox := int32(AsDrawableP(pDr).Field_81)
	oy := int32(AsDrawableP(pDr).Field_82)
	if (x-ox)*(x-ox)+(y-oy)*(y-oy) > 200 {
		v4 := nox_xxx_spriteLoadAdd_45A360_drawable(int(v2), int(ox), int(oy))
		p4 := unsafe.Pointer(v4)
		AsDrawableP(p4).UnionEffect().Field_108 = uint32(x)
		AsDrawableP(p4).UnionEffect().Field_109 = uint32(y)
		nox_xxx_sprite_45A110_drawable(v4)
		AsDrawableP(pDr).Field_81 = uint32(x)
		AsDrawableP(pDr).Field_82 = uint32(y)
		nox_xxx_spriteTransparentDecay_49B950(v4, int(gameFPS()/3))
	}
	return nox_thing_slave_draw(a1, dr)
}

func nox_thing_arrow_draw(a1 *int32, dr *nox_drawable) int32 {
	return arrowDrawCommon(a1, dr, 1313720, "ArrowTailLink")
}

func nox_thing_weak_arrow_draw(a1 *int32, dr *nox_drawable) int32 {
	return arrowDrawCommon(a1, dr, 1313724, "WeakArrowTailLink")
}

func nox_client_screenParticleDraw_489700(a1p unsafe.Pointer, p *nox_screenParticle) int32 {
	xLeft, freeXL := alloc.New(int2{})
	defer freeXL()
	xLeft.field_0 = int32(int32(p.field_24) >> 16)
	xLeft.field_4 = int32(int32(p.field_28) >> 16)
	vp := asViewportP(a1p)
	if int32(xLeft.field_0) <= 0 || int32(xLeft.field_4) <= 0 ||
		int32(xLeft.field_0) >= int32(vp.Size.X) ||
		int32(xLeft.field_4) >= int32(vp.Size.Y) {
		sub_431700((*uint64)(unsafe.Pointer(p)))
		return 0
	}
	sub_4B6720(xLeft, int32(p.field_8), int32(p.field_40[0]), int8(p.field_40[0]))
	nox_client_drawSetColor_434460(int(p.field_12))
	nox_xxx_drawPointMB_499B70(int(xLeft.field_0), int(xLeft.field_4), int(int8(p.field_40[0])>>1))
	v3 := int8(p.field_40[1])
	p.field_20 += p.field_36
	if v3 != 0 {
		v4 := v3 - 1
		p.field_40[1] = uint8(v4)
		if v4 == 0 {
			if p.field_40[2] == 1 {
				v5 := uint8(p.field_40[0]) + 1
				p.field_40[0] = uint8(v5)
				if v5 >= 4 {
					p.field_40[2] = 2
				}
			} else {
				v6 := int8(p.field_40[0]) - 1
				p.field_40[0] = uint8(v6)
				if v6 == 0 {
					sub_431700((*uint64)(unsafe.Pointer(p)))
					return 0
				}
			}
			p.field_40[1] = p.field_40[3]
		}
	}
	file := internCStr("C:\\NoxPost\\src\\client\\Draw\\PartScrn.c")
	if byte(p.field_32) == 1 && nox_common_randomIntMinMax_415FF0(0, 10, file, 105) >= 8 {
		v12 := int8(nox_common_randomIntMinMax_415FF0(3, 5, file, 115))
		v11 := int8(nox_common_randomIntMinMax_415FF0(2, 3, file, 114))
		v10 := int32(xLeft.field_4)
		v7 := int32(nox_common_randomIntMinMax_415FF0(-2, 2, file, 109))
		nox_client_newScreenParticle_431540(int32(p.field_4), int32(int32(xLeft.field_0)+v7), int32(v10), 0, 0, 1, int8(v11), int8(v12), 2, 2)
	}
	p.field_24 += p.field_16
	p.field_28 += p.field_20
	return 1
}

func nox_xxx_mapGenClientText_4A9D00(a1 *uint8) int16 {
	pkt := unsafe.Slice((*byte)(unsafe.Pointer(a1)), 3)
	v2 := uint32(binary.LittleEndian.Uint16(pkt[1:3]))
	if v2 == memmap.Uint32(0x5D4594, 1309668) {
		return int16(v2)
	}
	*memmap.PtrUint32(0x5D4594, 1309668) = v2
	nox_xxx_clientPlaySoundSpecial_452D80(897, 50)
	sub_430B50(0, 0, nox_win_width-1, nox_win_height-1)
	nox_client_clearScreen_440900()
	v3 := int(nox_win_height)/2 - 120
	v4 := int(nox_win_width)/2 - 160
	idx := memmap.Uint32(0x5D4594, 1309672)
	img1 := (*nox_video_bag_image_t)(intPtr(int32(memmap.Uint32(0x5D4594, uintptr(1309644+4*(idx%4))))))
	img2 := (*nox_video_bag_image_t)(intPtr(int32(memmap.Uint32(0x5D4594, uintptr(1309516+4*idx)))))
	nox_client_drawImageAt_47D2C0(img1, v4, v3)
	nox_client_drawImageAt_47D2C0(img2, v4, v3)
	file := internCStr("C:\\NoxPost\\src\\client\\Gui\\guigen.c")
	switch pkt[0] {
	case 0x9B:
		v5 := nox_strman_loadString_40F1D0(internCStr("Generating"), nil, file, 89)
		*memmap.PtrUint32(0x5D4594, 1309660) = uint32(uintptr(unsafe.Pointer(v5)))
	case 0x9C:
		v5 := nox_strman_loadString_40F1D0(internCStr("Assembling"), nil, file, 92)
		*memmap.PtrUint32(0x5D4594, 1309660) = uint32(uintptr(unsafe.Pointer(v5)))
	case 0x9D:
		v5 := nox_strman_loadString_40F1D0(internCStr("Populating"), nil, file, 95)
		*memmap.PtrUint32(0x5D4594, 1309660) = uint32(uintptr(unsafe.Pointer(v5)))
	}
	strPtr := (*wchar2_t)(*memmap.PtrPtr(0x5D4594, 1309660))
	var w int32
	nox_xxx_drawGetStringSize_43F840(nil, strPtr, &w, nil, 0)
	v6 := int(nox_win_width) - int(w)
	v7 := int(nox_win_height)/2 - (2*nox_xxx_guiFontHeightMB_43F320(nil) + 70)
	nox_xxx_drawSetTextColor_434390(int(int32(nox_color_white_2523948)))
	nox_xxx_drawSetColor_4343E0(int(int32(memmap.Uint32(0x852978, 4))))
	nox_draw_drawStringHL_43F730(nil, strPtr, v6/2, v7)
	*memmap.PtrUint32(0x5D4594, 1309672)++
	if memmap.Uint32(0x5D4594, 1309672) >= 32 {
		*memmap.PtrUint32(0x5D4594, 1309672) = 0
	}
	nox_video_callCopyBackBuffer_4AD170()
	return int16(v2)
}

func sub_56F980(a1 int32, a2 uint8) *uint32 {
	result := (*uint32)(intPtr(a1))
	if int32(a1) >= 657757279 {
		p := sub_56F590(a1)
		result = (*uint32)(unsafe.Pointer(p))
		if result != nil {
			dword_5d4594_2516328 ^= p.value
			v3 := dword_5d4594_2516348 ^ (uint32(uint8(a2)) + (dword_5d4594_2516348 ^ p.value))
			p.value = v3
			dword_5d4594_2516328 ^= v3
			result = (*uint32)(intPtr(nox_xxx_protectData_56F5C0()))
		}
	}
	return result
}

func sub_4EF2E0_exp_level(a1 int32) {
	p1 := intPtr(a1)
	v1 := unsafe.Pointer(asPlayerUpdate(AsObjectP(p1).UpdateData).Player)
	if (nox_xxx_gameGet_4DB1B0() != 1 || sub_4DB1C0() == nil) &&
		float64(nox_xxx_gamedataGetFloatTable_419D70(internCStr("XPTable"), int(int8(AsPlayerP(v1).Level))+1)) <= float64(AsObjectP(p1).Experience) {
		AsPlayerP(v1).Level = AsPlayerP(v1).Level + 1
		sub_56F980(int32(AsPlayerP(v1).ProtPlayerLevel), 1)
		nox_xxx_plrReadVals_4EEDC0((*nox_object_t)(p1), 1)
		if noxflags.HasGame(noxflags.GameFlag(2048)) {
			sub_57AF30(a1, 0)
		} else {
			nox_xxx_aud_501960(902, (*nox_object_t)(p1), 2, int32(AsObjectP(p1).NetCode))
			v2 := nox_strman_loadString_40F1D0(internCStr("LevelUP"), nil,
				internCStr("C:\\NoxPost\\src\\Server\\GameMech\\explevel.c"), 253)
			nox_go_netSendLineMessage_276_0(a1, v2)
		}
	}
}

func nox_xxx_plyrGiveExp_4EF3A0_exp_level(a1 int32, a2 float32) {
	p1 := intPtr(a1)
	v2 := AsObjectP(p1).UpdateData
	AsObjectP(p1).Experience = float32(a2) + AsObjectP(p1).Experience
	sub_56FA40(int32(asPlayerUpdate(v2).Player.ProtUnitExperience), a2)
	sub_4D81A0(a1)
	v3 := nox_strman_loadString_40F1D0(internCStr("health.c:gainpoints"), nil,
		internCStr("C:\\NoxPost\\src\\Server\\GameMech\\explevel.c"), 381)
	nox_go_netSendLineMessage_276_u(a1, v3, uint32(int64(float32(a2))))
	sub_4EF2E0_exp_level(a1)
}

func nox_xxx_itemGetName_4E77E0_obj_util(a1 int32) *uint16 {
	p1 := intPtr(a1)
	dst := (*uint16)(memmap.PtrOff(0x5D4594, 1565660))
	v1 := uint32(AsObjectP(p1).ObjClass)
	file := internCStr("C:\\NoxPost\\src\\Server\\Object\\objutil.c")
	if v1&0x13001000 != 0 {
		v2 := AsObjectP(p1).InitData
		var v4 unsafe.Pointer
		if v1&0x11001000 != 0 {
			v4 = nox_xxx_getProjectileClassById_413250(int32(AsObjectP(p1).TypeInd))
		} else {
			v4 = nox_xxx_equipClothFindDefByTT_413270(int32(AsObjectP(p1).TypeInd))
		}
		if v4 == nil {
			v12 := nox_xxx_getUnitName_4E39D0((*nox_object_t)(p1))
			v5 := nox_strman_loadString_40F1D0(internCStr("NoInfo"), nil, file, 983)
			nox_go_swprintf_276_ptr(dst, v5, unsafe.Pointer(v12))
			return dst
		}
		nox_wcscpy(dst, (*uint16)(memmap.PtrOff(0x5D4594, 1567732)))
		space := internWStr(" ")
		mods := (*server.ModifierInitData)(v2)
		mod := (*server.Modifier)(v4)
		if m0 := mods.Modifiers[0]; m0 != nil {
			if s0 := (*uint16)(unsafe.Pointer(m0.DescPtr())); s0 != nil {
				nox_wcscat(dst, s0)
				nox_wcscat(dst, space)
			}
		}
		if m1 := mods.Modifiers[1]; m1 != nil {
			if s1 := (*uint16)(unsafe.Pointer(m1.DescPtr())); s1 != nil {
				nox_wcscat(dst, s1)
				nox_wcscat(dst, space)
			}
		}
		if s4 := (*uint16)(unsafe.Pointer(mod.Desc8)); s4 != nil {
			nox_wcscat(dst, s4)
		}
		if m2 := mods.Modifiers[2]; m2 != nil {
			if s2 := (*uint16)(unsafe.Pointer(m2.DescPtr())); s2 != nil {
				nox_wcscat(dst, space)
				nox_wcscat(dst, s2)
			}
		}
		if m3 := mods.Modifiers[3]; m3 != nil {
			if s3 := (*uint16)(unsafe.Pointer(m3.SecDescPtr())); s3 != nil {
				nox_wcscat(dst, space)
				nox_wcscat(dst, s3)
			}
		}
	} else {
		v11 := nox_strman_loadString_40F1D0(internCStr("NoDescription"), nil, file, 1032)
		nox_wcscpy(dst, v11)
	}
	return dst
}

func nox_xxx_abilGetSuccess_4FB960_ability(a1 int32) {
	v1 := nox_strman_loadString_40F1D0((*int8)(*memmap.PtrPtr(0x587000, uintptr(217092+4*int(a1)))), nil,
		internCStr("C:\\NoxPost\\src\\Server\\Ability\\Ability.c"), 75)
	nox_xxx_printCentered_445490(v1)
}

func nox_xxx_abilityRewardServ_4FB9C0_ability(a1, a2, a3 int32) int32 {
	p1 := intPtr(a1)
	if uint8(AsObjectP(p1).ObjClass)&4 == 0 {
		return 0
	}
	if a2 <= 0 || a2 >= 6 {
		v10 := nox_strman_loadString_40F1D0(internCStr("AwardAbilityError"), nil,
			internCStr("C:\\NoxPost\\src\\Server\\Ability\\Ability.c"), 108)
		nox_go_netSendLineMessage_276_0(a1, v10)
		return 0
	}
	v3 := AsObjectP(p1).UpdateData
	v4 := unsafe.Pointer(asPlayerUpdate(v3).Player)

	if AsPlayerP(v4).SpellLvl[a2] != 0 {
		nox_xxx_netPriMsgToPlayer_4DA2C0((*nox_object_t)(p1), internCStr("use.c:HadAbility"), 0)
		return 0
	}
	AsPlayerP(v4).SpellLvl[a2] = 5
	if AsPlayerP(v4).SpellLvl[a2] > 5 {
		AsPlayerP(v4).SpellLvl[a2] = 5
	}
	nox_xxx_playerAwardSpellProtectionCRC_56FCE0(int32(AsPlayerP(v4).Prot4636), a2, int32(AsPlayerP(v4).SpellLvl[a2]))
	nox_xxx_netAbilityReport_4D8060(a1, a2, a3)
	if noxflags.HasGame(noxflags.GameFlag(4096)) {
		nox_xxx_netSendRewardNotify_4FAD50(a1, 2, a1, int8(a2))
		if sub_419E60((*nox_object_t)(p1)) == 0 {
			for i := nox_xxx_getFirstPlayerUnit_4DA7C0(); i != nil; i = nox_xxx_getNextPlayerUnit_4DA7F0(i) {
				if unsafe.Pointer(i) != p1 {
					nox_xxx_netSendRewardNotify_4FAD50(int32(uintptr(unsafe.Pointer(i))), 2, a1, int8(a2))
				}
			}
		}
	}
	return 1
}

func nox_go_swprintf_276_ptr(dst *uint16, fmt *uint16, a1 unsafe.Pointer) int32 {
	return int32(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1))
}

func nox_go_console_printf_276_2w(cl uint8, fmt *uint16, a1 *uint16, a2 *uint16) int32 {
	return int32(nox_gui_console_Printf_450C00(uint8(cl), fmt, a1, a2))
}

func nox_go_netSendLineMessage_276_0(a1 int32, fmt *uint16) int32 {
	return int32(nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(uintptr(a1)), fmt))
}

func nox_go_netSendLineMessage_276_u(a1 int32, fmt *uint16, v uint32) int32 {
	return int32(nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(uintptr(a1)), fmt, v))
}
