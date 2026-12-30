package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

type guideEntry277 struct {
	Title   *uint16        // 0 (i-4)
	TypeID  uint32         // 4 (i+0)
	Desc    *uint16        // 8 (i+4)
	Img1    unsafe.Pointer // 12 (i+8)
	Img2    unsafe.Pointer // 16 (i+12)
	Field20 uint32         // 20 (i+16)
	Flags   uint8          // 24 (i+20)
	_       [3]byte        // 25..27
}

type summonOff277 struct {
	X, Y int32
	_    [72]byte
}

func sub_530A30_spell_execdur(a1 int32) int32 {
	v1 := intPtr(a1)
	var v2 unsafe.Pointer
	if asDurSpell(v1).Target48 == nil {
		asDurSpell(v1).Target48 = asDurSpell(v1).Caster16
	}
	v3 := unsafe.Pointer(asDurSpell(v1).Caster16)
	if uint8(AsObjectP(v3).ObjClass)&4 != 0 {
		v2 = AsObjectP(v3).UpdateData
	}
	if nox_xxx_mapTileAllowTeleport_411A90((*float2)(unsafe.Pointer(&(*server.DurSpell)(v1).Pos2))) != 0 {
		v4 := nox_strman_loadString_40F1D0(internCStr("UnseenTarget"), nil,
			internCStr("C:\\NoxPost\\src\\Server\\Magic\\Spell\\ExecDur.c"), 2912)
		nox_go_netSendLineMessage_277_0(int32(uint32(uintptr(unsafe.Pointer(asDurSpell(v1).Target48)))), v4)
		nox_xxx_aud_501960(231, (*nox_object_t)(unsafe.Pointer(asDurSpell(v1).Target48)), 0, 0)
		return 1
	}
	v6 := unsafe.Pointer(asDurSpell(v1).Target48)
	v12, freeV12 := alloc.New(float4{})
	defer freeV12()
	v12.field_0 = float32(AsObjectP(v6).PosVec.X)
	v12.field_4 = float32(AsObjectP(v6).PosVec.Y)
	v12.field_8 = float32(asDurSpell(v1).Pos2.X)
	v12.field_C = float32(asDurSpell(v1).Pos2.Y)
	v9 := uint32(uintptr(unsafe.Pointer(asDurSpell(v1).Caster16)))
	if v9 == 0 || uint8(nox_xxx_traceRay_5374B0(v12)) != 0 {
		if noxflags.HasGame(noxflags.GameFlag(2048)) {
			v11 := nox_xxx_gamedataGetFloatTable_419D70(internCStr("TeleportDelay"), int(int32(asDurSpell(v1).Level)-1))
			asDurSpell(v1).Frame68 = gameFrame() + uint32(nox_float2int(float32(v11)))
		} else {
			asDurSpell(v1).Frame68 = gameFrame() + 1
		}
		return 0
	}
	if v2 != nil {
		v10 := unsafe.Pointer(asPlayerUpdate(v2).Player)
		msgBuf, freeMsg := alloc.New(int32(0))
		defer freeMsg()
		*msgBuf = 2
		nox_xxx_netInformTextMsg_4DA0F0(int32(AsPlayerP(v10).PlayerInd), 0, msgBuf)
	}
	return 1
}

func nox_thing_undead_killer_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	p2 := unsafe.Pointer(dr)
	if *memmap.PtrUint32(0x5D4594, 1313728) == 0 {
		*memmap.PtrUint32(0x5D4594, 1313736) = thingTypeIndByIDC(internCStr("WhiteOrb"))
		*memmap.PtrUint32(0x5D4594, 1313732) = nox_color_rgb_4344A0(100, 100, 255)
		*memmap.PtrUint32(0x5D4594, 1313728) = 1
	}
	if gameFrame()-AsDrawableP(p2).AnimStart <= 0x46 {
		if nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\client\\Draw\\UDedDraw.c"), 54) > 85 {
			points, freeV14 := alloc.New(orbEndpoints{})
			defer freeV14()
			points.TargetX = uint16(AsDrawableP(p2).Field_81)
			points.TargetY = uint16(AsDrawableP(p2).Field_82)
			r1 := nox_common_randomIntMinMax_415FF0(-5, 5, internCStr("C:\\NoxPost\\src\\client\\Draw\\UDedDraw.c"), 60)
			points.X = uint16(int16(uint16(AsDrawableP(p2).PosVec.X)) + int16(r1))
			r2 := nox_common_randomIntMinMax_415FF0(-5, 5, internCStr("C:\\NoxPost\\src\\client\\Draw\\UDedDraw.c"), 61)
			points.Y = uint16(int16(uint16(AsDrawableP(p2).PosVec.Y)) + int16(r2))
			v13 := int8(nox_common_randomIntMinMax_415FF0(6, 10, internCStr("C:\\NoxPost\\src\\client\\Draw\\UDedDraw.c"), 66))
			v4 := nox_common_randomIntMinMax_415FF0(-5, 5, internCStr("C:\\NoxPost\\src\\client\\Draw\\UDedDraw.c"), 65)
			sub_499490(int32(*memmap.PtrInt32(0x5D4594, 1313736)), points, 0, int32(v4), int8(v13), 0)
		}
		v5 := int32(uint32(AsDrawableP(p2).PosVec.X))
		v6 := int32(uint32(a1.Screen.Min.Y)) - int32(int16(AsDrawableP(p2).ZVal2)) - int32(int16(AsDrawableP(p2).ZVal))
		v7 := int32(uint32(a1.World.Min.Y))
		v8 := int32(AsDrawableP(p2).Field_82)
		v15, freeV15 := alloc.New(int2{})
		defer freeV15()
		v15.field_0 = int32(v5 + int32(uint32(a1.Screen.Min.X)) - int32(uint32(a1.World.Min.X)))
		v12 := int32(AsDrawableP(p2).Field_81)
		v11 := int32(uint32(AsDrawableP(p2).PosVec.Y))
		v15.field_4 = int32(v11 + v6 - v7)
		v9 := int32(sub_48C690(int32(v5), int32(v11), int32(v12), int32(v8)))
		v10 := 8 - v9/40
		if v10 < 0 {
			v10 = 1
		}
		sub_4B6720(v15, int32(*memmap.PtrInt32(0x5D4594, 1313732)), int32(v10), 12)
		return 1
	}
	nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
	return 0
}

func nox_xxx_loadGuides_427070() int32 {
	v13Buf, freeV13 := alloc.New([256]byte{})
	defer freeV13()
	v13 := (*int8)(unsafe.Pointer(&v13Buf[0]))

	names := memmap.PtrT[[40]*int8](0x587000, 70504)
	guides := memmap.PtrT[[40]guideEntry277](0x5D4594, 740104)
	for idx, namePtr := range names {
		g := &guides[idx]
		v2 := sub_44D330(namePtr)
		if v2 == nil {
			return 0
		}
		nox_go_sprintf_277_s(v13, internCStr("creature:%s"), namePtr)
		s1 := nox_strman_loadString_40F1D0(v13, nil, internCStr("C:\\NoxPost\\src\\common\\Magic\\ComGuide.c"), 57)
		g.Title = s1
		if cStrcmp(v2.name, internCStr("Bomber")) == 0 {
			g.TypeID = 0
		} else {
			g.TypeID = thingTypeIndByIDC(namePtr)
		}
		nox_go_sprintf_277_s(v13, internCStr("creature_desc:%s"), namePtr)
		v3 := nox_strman_loadString_40F1D0(v13, nil, internCStr("C:\\NoxPost\\src\\common\\Magic\\ComGuide.c"), 65)
		g.Desc = v3

		v4 := *memmap.PtrUint32(0x587000, 71248)
		v5 := *memmap.PtrUint32(0x587000, 71252)
		binary.LittleEndian.PutUint32(v13Buf[0:], v4)
		cStrcpy((*int8)(unsafe.Pointer(&v13Buf[8])), internCStr("Cage"))
		binary.LittleEndian.PutUint32(v13Buf[4:], v5)
		cStrcat(v13, namePtr)
		v7 := nox_xxx_gLoadImg_42F970(v13)
		g.Img1 = unsafe.Pointer(v7)

		v8 := *memmap.PtrUint32(0x587000, 71264)
		v9 := *memmap.PtrUint32(0x587000, 71268)
		binary.LittleEndian.PutUint32(v13Buf[0:], v8)
		cStrcpy((*int8)(unsafe.Pointer(&v13Buf[8])), internCStr("k"))
		binary.LittleEndian.PutUint32(v13Buf[4:], v9)
		cStrcat(v13, namePtr)
		vImg2 := nox_xxx_gLoadImg_42F970(v13)
		g.Img2 = unsafe.Pointer(vImg2)
		g.Field20 = 0

		v11 := uint32(v2.sub_class)
		if v11&1 != 0 {
			g.Flags = 1
		} else if v11&2 != 0 {
			g.Flags = 2
		} else {
			g.Flags = 4
		}
	}
	return 1
}

func sub_4CCEA0(a1 *client.Drawable, a2 int32) {
	if *memmap.PtrUint32(0x5D4594, 1522964) == 0 {
		*memmap.PtrUint32(0x5D4594, 1522964) = thingTypeIndByIDC(internCStr("Spark"))
	}
	v3 := int32(uint32(a1.PosVec.Y)) - int32(a1.Field_9)
	v4 := int32(uint32(a1.PosVec.X)) - int32(a1.Field_8)
	v18 := v4
	v15 := v3
	absI32 := func(x int32) int32 {
		if x < 0 {
			return -x
		}
		return x
	}
	v6 := absI32(v4) + absI32(v3)
	if v6/7 > 0 {
		v17, freeV17 := alloc.New(float2{})
		defer freeV17()
		for v16 := v6 / 7; v16 > 0; v16-- {
			v8 := int32(nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\client\\Drawable\\Update\\Fireball.c"), 46))
			v9 := int32(a1.Field_8) + v18*v8/100
			v11 := int32(a1.Field_9) + (v15*v8)/100
			v12 := nox_xxx_spriteLoadAdd_45A360_drawable(int(*memmap.PtrInt32(0x5D4594, 1522964)), int(v9), int(v11))
			if v12 != nil {
				p12 := unsafe.Pointer(v12)
				AsDrawableP(p12).UnionEffect().Field_108 = uint32(v9 << 12)
				AsDrawableP(p12).UnionEffect().Field_109 = uint32(v11 << 12)
				v17.field_0 = float32(float64(-v18))
				v17.field_4 = float32(float64(-v15))
				v13 := int32(nox_common_randomIntMinMax_415FF0(-25, 25, internCStr("C:\\NoxPost\\src\\client\\Drawable\\Update\\Fireball.c"), 63))
				v14 := int32(nox_xxx_math_509ED0(v17)) + v13
				if v14 < 0 {
					v14 += int32((uint32(255-v14) >> 8) << 8)
				}
				AsDrawableP(p12).Field_74_4 = uint8(v14)
				rSpd := int32(nox_common_randomIntMinMax_415FF0(100, 300, internCStr("C:\\NoxPost\\src\\client\\Drawable\\Update\\Fireball.c"), 74))
				AsDrawableP(p12).UnionEffect().Field_110 = uint32(int32(a2) * rSpd)
				rDur := uint32(nox_common_randomIntMinMax_415FF0(30, 45, internCStr("C:\\NoxPost\\src\\client\\Drawable\\Update\\Fireball.c"), 77))
				AsDrawableP(p12).UnionEffect().Field_112 = gameFrame() + rDur
				AsDrawableP(p12).UnionEffect().Field_111 = gameFrame()
				AsDrawableP(p12).ZVal = 28
				AsDrawableP(p12).ZVal2 = 0
				r296 := nox_common_randomIntMinMax_415FF0(-2, 4, internCStr("C:\\NoxPost\\src\\client\\Drawable\\Update\\Fireball.c"), 84)
				AsDrawableP(p12).VelZ = int8(uint8(r296))
				nox_xxx_sprite_45A110_drawable(v12)
			}
		}
	}
}

func nox_thing_pressure_plate_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	v2 := unsafe.Pointer(dr)
	if drawableEffectBytes((*client.Drawable)(v2))[0] == 0 && drawableEffectBytes((*client.Drawable)(v2))[1] == 0 && drawableEffectBytes((*client.Drawable)(v2))[2] == 0 &&
		drawableEffectBytes((*client.Drawable)(v2))[3] == 0 && drawableEffectBytes((*client.Drawable)(v2))[4] == 0 && drawableEffectBytes((*client.Drawable)(v2))[5] == 0 {
		return 1
	}
	v4 := int32(uint32(a1.Screen.Min.Y)) - int32(uint32(a1.World.Min.Y))
	v5 := int32(uint32(a1.Screen.Min.X)) - int32(uint32(a1.World.Min.X))
	v20 := v4
	v18 := int32(uint32(AsDrawableP(v2).PosVec.X)) + v5 + int32(nox_float2int(float32(AsDrawableP(v2).Shape.Box.LeftTop)))
	v6 := int32(uint32(AsDrawableP(v2).PosVec.Y)) + v4 + int32(nox_float2int(float32(AsDrawableP(v2).Shape.Box.LeftBottom)))
	v19 := int32(uint32(AsDrawableP(v2).PosVec.X)) + v5 + int32(nox_float2int(float32(AsDrawableP(v2).Shape.Box.RightBottom2)))
	v7 := int32(uint32(AsDrawableP(v2).PosVec.Y)) + v20 + int32(nox_float2int(float32(AsDrawableP(v2).Shape.Box.RightTop2)))
	v16 := int32(uint32(AsDrawableP(v2).PosVec.X)) + v5 + int32(nox_float2int(float32(AsDrawableP(v2).Shape.Box.LeftBottom2)))
	v17 := int32(uint32(AsDrawableP(v2).PosVec.Y)) + v20 + int32(nox_float2int(float32(AsDrawableP(v2).Shape.Box.LeftTop2)))
	v14 := int32(uint32(AsDrawableP(v2).PosVec.X)) + v5 + int32(nox_float2int(float32(AsDrawableP(v2).Shape.Box.RightTop)))
	v8 := int32(nox_float2int(float32(AsDrawableP(v2).Shape.Box.RightBottom)))
	v15 := int32(uint32(AsDrawableP(v2).PosVec.Y)) + v20 + v8
	for v12 := int32(0); v12 < 2; v12++ {
		var r, g, b byte
		if v12 != 0 {
			r = drawableEffectBytes((*client.Drawable)(v2))[3]
			g = drawableEffectBytes((*client.Drawable)(v2))[4]
			b = drawableEffectBytes((*client.Drawable)(v2))[5]
		} else {
			r = drawableEffectBytes((*client.Drawable)(v2))[0]
			g = drawableEffectBytes((*client.Drawable)(v2))[1]
			b = drawableEffectBytes((*client.Drawable)(v2))[2]
		}
		nox_set_color_rgb_434430(int(r), int(g), int(b))
		nox_client_drawAddPoint_49F500(int(v12+v18), int(v6))
		nox_client_drawAddPoint_49F500(int(v12+v14), int(v15))
		nox_client_drawLineFromPoints_49E4B0()
		nox_client_drawAddPoint_49F500(int(v12+v19), int(v7))
		nox_client_drawAddPoint_49F500(int(v12+v14), int(v15))
		nox_client_drawLineFromPoints_49E4B0()
		nox_client_drawAddPoint_49F500(int(v12+v18), int(v6))
		nox_client_drawAddPoint_49F500(int(v12+v16), int(v17))
		nox_client_drawLineFromPoints_49E4B0()
		nox_client_drawAddPoint_49F500(int(v12+v19), int(v7))
		nox_client_drawAddPoint_49F500(int(v12+v16), int(v17))
		nox_client_drawLineFromPoints_49E4B0()
	}
	return 1
}

func nox_xxx_cliShowHelpGui_49C560() *uint32 {
	v0 := nox_strman_get_lang_code()
	if nox_xxx_guiFontHeightMB_43F320(nil) > 10 {
		v0 = 2
	}
	fname := (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, uintptr(164512+4*v0))))
	res := nox_new_window_from_file(fname, cptr_nox_xxx_wnd_49C760)
	dword_5d4594_1305680 = uint32(uintptr(unsafe.Pointer(res)))
	result := (*uint32)(unsafe.Pointer(res))
	if res != nil {
		sub_46B120(res, nil)
		nox_xxx_wndShowModalMB_46A8C0(res)
		sub_46C690((*nox_window)(unsafe.Pointer(res)))
		nox_xxx_windowFocus_46B500(res)
		wPtr := intPtr(int32(dword_5d4594_1305680))
		nox_window_setPos_46A9B0(res,
			(int(nox_win_width)-int(int32(uint32(AsWindowP(wPtr).SizeVal.X))))/2,
			(int(nox_win_height)-int(int32(uint32(AsWindowP(wPtr).SizeVal.Y))))/2)
		buf1 := (*uint16)(memmap.PtrOff(0x5D4594, 1304656))
		buf2 := (*uint16)(memmap.PtrOff(0x5D4594, 1304400))
		var v2 *nox_window
		var v4 *uint16
		var v7 *uint16
		if noxflags.HasGame(noxflags.GameFlag(1)) {
			v2 = nox_xxx_wndGetChildByID_46B0C0(res, 4102)
			v6 := sub_42E8E0(45, 1)
			v3 := nox_strman_loadString_40F1D0(internCStr("Sanchlp.wnd:Help"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\chathelp.c"), 85)
			nox_go_swprintf_277_p(buf1, v3, unsafe.Pointer(v6))
			nox_wcscat(buf1, internWStr(" "))
			v7 = sub_42E8E0(8, 1)
			v4 = nox_strman_loadString_40F1D0(internCStr("cdecode.c:KeyToChat"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\chathelp.c"), 87)
		} else {
			v2 = nox_xxx_wndGetChildByID_46B0C0(res, 4102)
			v8 := sub_42E8E0(45, 1)
			v5 := nox_strman_loadString_40F1D0(internCStr("Sanchlp.wnd:ClientHelp"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\chathelp.c"), 94)
			nox_go_swprintf_277_p(buf1, v5, unsafe.Pointer(v8))
			nox_wcscat(buf1, internWStr(" "))
			v7 = sub_42E8E0(8, 1)
			v4 = nox_strman_loadString_40F1D0(internCStr("cdecode.c:KeyToChat"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\chathelp.c"), 96)
		}
		nox_go_swprintf_277_p(buf2, v4, unsafe.Pointer(v7))
		nox_wcscat(buf1, buf2)
		nox_go_window_call_94_277(v2, 16385, int32(uintptr(unsafe.Pointer(buf1))), 0)
		if noxflags.HasGame(noxflags.GameFlag(1)) {
			if sub_459DA0() == 0 {
				nox_xxx_guiServerOptsLoad_457500()
			}
			sub_459D80(1)
		}
		if noxflags.HasGame(noxflags.GameFlag(4096)) {
			result = (*uint32)(intPtr(sub_49C7A0()))
		} else {
			result = (*uint32)(intPtr(int32(nox_xxx_isQuest_4D6F50())))
			if result != nil {
				result = (*uint32)(intPtr(sub_49C7A0()))
			}
		}
	}
	return result
}

func nox_thing_harpoon_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return nox_thing_slave_draw(a1, dr)
}

func nox_thing_harpoon_rope_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	p2 := unsafe.Pointer(dr)
	ptsBuf, freePts := alloc.New([2]int2{})
	defer freePts()
	a1a := &ptsBuf[0]
	a2a := &ptsBuf[1]

	if drawableEffectBytes((*client.Drawable)(p2))[0] == 0 {
		v2 := int32(uint32(a1.World.Min.X))
		v3 := int32(uint32(a1.Screen.Min.X))
		v4 := int32(binary.LittleEndian.Uint16(drawableEffectBytes((*client.Drawable)(p2))[7:]))
		a1a.field_0 = int32(v3 + int32(binary.LittleEndian.Uint16(drawableEffectBytes((*client.Drawable)(p2))[5:])) - v2)
		v5 := int32(uint32(a1.World.Min.Y))
		v6 := int32(uint32(a1.Screen.Min.Y))
		a1a.field_4 = int32(v4 - v5 + v6 - 20)
		v7 := int32(binary.LittleEndian.Uint16(drawableEffectBytes((*client.Drawable)(p2))[9:])) - v2
		v8 := int32(binary.LittleEndian.Uint16(drawableEffectBytes((*client.Drawable)(p2))[11:])) - v5
		a2a.field_0 = int32(v3 + v7)
		a2a.field_4 = int32(v8 + v6 - 20)
		*memmap.PtrUint32(0x5D4594, 1312492) = nox_color_rgb_4344A0(144, 104, 64)
		*memmap.PtrUint32(0x5D4594, 1312496) = nox_color_rgb_4344A0(24, 16, 0)
		sub_4B63B0(a1a, a2a)
		return 1
	}
	code1 := int(binary.LittleEndian.Uint32(drawableEffectBytes((*client.Drawable)(p2))[5:]))
	var v10 unsafe.Pointer
	if nox_xxx_netTestHighBit_578B70(uint32(code1)) != 0 {
		v10 = unsafe.Pointer(nox_xxx_netSpriteByCodeStatic_45A720(code1))
	} else {
		v10 = unsafe.Pointer(nox_xxx_netSpriteByCodeDynamic_45A6F0(code1))
	}
	code2 := int(binary.LittleEndian.Uint32(drawableEffectBytes((*client.Drawable)(p2))[9:]))
	var v11 unsafe.Pointer
	if nox_xxx_netTestHighBit_578B70(uint32(code2)) != 0 {
		v11 = unsafe.Pointer(nox_xxx_netSpriteByCodeStatic_45A720(code2))
	} else {
		v11 = unsafe.Pointer(nox_xxx_netSpriteByCodeDynamic_45A6F0(code2))
	}
	if v10 != nil && v11 != nil {
		v12 := int32(uint32(a1.World.Min.X))
		v13 := int32(uint32(a1.Screen.Min.X))
		v14 := int32(uint32(a1.Screen.Min.Y))
		v18 := int32(uint32(a1.World.Min.Y))
		a1a.field_0 = int32(v13 + int32(uint32(AsDrawableP(v10).PosVec.X)) - v12)
		a1a.field_4 = int32(v14 + int32(uint32(AsDrawableP(v10).PosVec.Y)) - v18)
		a2a.field_0 = int32(v13 + int32(uint32(AsDrawableP(v11).PosVec.X)) - v12)
		a2a.field_4 = int32(v14 + int32(uint32(AsDrawableP(v11).PosVec.Y)) - int32(int16(AsDrawableP(v11).ZVal2)) - int32(int16(AsDrawableP(v11).ZVal)) - v18)
		dir := uintptr(AsDrawableP(v10).AnimDir)
		a1a.field_0 += int32(*memmap.PtrInt32(0x587000, 175864+8*dir))
		a1a.field_4 += int32(*memmap.PtrInt32(0x587000, 175868+8*dir))
		a2a.field_4 -= 8
		*memmap.PtrUint32(0x5D4594, 1312492) = nox_color_rgb_4344A0(144, 104, 64)
		*memmap.PtrUint32(0x5D4594, 1312496) = nox_color_rgb_4344A0(24, 16, 0)
		sub_4B63B0(a1a, a2a)
	}
	return 1
}

func nox_xxx_guiObjlistLoad_4530C0(a1 int32, a2 int32) int32 {
	v14Buf, freeV14 := alloc.New([66]uint16{})
	defer freeV14()
	v14 := &v14Buf[0]

	v2 := uint32(0)
	w := nox_new_window_from_file(internCStr("objlst.wnd"), cptr_sub_4533D0)
	dword_5d4594_1045468 = uint32(uintptr(unsafe.Pointer(w)))
	nox_xxx_wndSetDrawFn_46B340_go((*nox_window)(unsafe.Pointer(w)), cptr_sub_453350)
	sub_46B120(w, (*nox_window)(intPtr(a1)))
	nox_xxx_wnd_46B280(int32(uintptr(unsafe.Pointer(w))), a1)
	lb := nox_xxx_wndGetChildByID_46B0C0(w, 1510)
	dword_5d4594_1045464 = uint32(uintptr(unsafe.Pointer(lb)))
	sub_4532E0()
	lbInt := int32(uintptr(unsafe.Pointer(lb)))
	nox_go_window_call_94_277((*nox_window)(intPtr(lbInt)), 16399, 0, 0)
	if a2 == 0x1000000 {
		dword_5d4594_1045460 = 0
		v7 := nox_strman_loadString_40F1D0(internCStr("Weapons"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\objlst.c"), 321)
		nox_wcscpy(v14, v7)
		v8 := int32(4)
		for v9 := 25; v9 > 0; v9-- {
			v10 := sub_4159F0(int32(v8))
			if v10 != 0 {
				nox_go_window_call_94_277((*nox_window)(intPtr(lbInt)), 16397, v10, -1)
				v2++
			}
			v8 *= 2
		}
	} else if a2 == 0x2000000 {
		dword_5d4594_1045460 = 1
		v3 := nox_strman_loadString_40F1D0(internCStr("servopts.wnd:Armor"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\objlst.c"), 308)
		nox_wcscpy(v14, v3)
		v4 := int32(1)
		for v5 := 26; v5 > 0; v5-- {
			v6 := sub_415E80(int32(v4))
			if v6 != 0 {
				nox_go_window_call_94_277((*nox_window)(intPtr(lbInt)), 16397, v6, -1)
				v2++
			}
			v4 *= 2
		}
	}
	nox_go_window_call_94_277((*nox_window)(intPtr(lbInt)), 16385, int32(uintptr(unsafe.Pointer(v14Buf))), 0)
	v11 := nox_xxx_wndGetChildByID_46B0C0(w, 1513)
	nox_go_window_call_94_277((*nox_window)(intPtr(lbInt)), 16408, int32(uintptr(unsafe.Pointer(v11))), 0)
	v12 := nox_xxx_wndGetChildByID_46B0C0(w, 1514)
	nox_go_window_call_94_277((*nox_window)(intPtr(lbInt)), 16409, int32(uintptr(unsafe.Pointer(v12))), 0)
	*memmap.PtrUint32(0x5D4594, uintptr(1045472+4*uint32(dword_5d4594_1045460))) = v2
	sub_453750()
	if !noxflags.HasGame(noxflags.GameFlag(1)) || noxflags.HasGame(noxflags.GameFlag(49152)) {
		sub_46AD20(w, 1515, 1533, 0)
	}
	return int32(dword_5d4594_1045468)
}

func nox_xxx_unitGiveXP_4EF270(a1 int32, a2 float32) float64 {
	p1 := intPtr(a1)
	if float64(AsObjectP(p1).Experience) >= float64(a2) {
		return 0.0
	}
	v3 := AsObjectP(p1).UpdateData
	v4 := float64(float32(a2)-AsObjectP(p1).Experience)*float64(memmap.Float32(0x587000, 206148)) + 1.0
	v5 := float32(v4)
	AsObjectP(p1).Experience = float32(v4 + float64(AsObjectP(p1).Experience))
	sub_56FA40(int32(asPlayerUpdate(v3).Player.ProtUnitExperience), float32(v5))
	sub_4D81A0((*server.Object)(intPtr(a1)))
	sub_4EF2E0_exp_level(a1)
	return float64(v5)
}

func nox_xxx_soloMonsterKillReward_4EE500_obj_health(a1 *server.Object) {
	if a1 == nil {
		return
	}
	if !noxflags.HasGame(noxflags.GameFlag(2048)) {
		return
	}
	v2 := unsafe.Pointer(a1.Obj130)
	if v2 == nil {
		return
	}
	v3 := int32(1)
	v4Obj := nox_xxx_findParentChainPlayer_4EC580((*nox_object_t)(v2))
	v4 := unsafe.Pointer(v4Obj)
	if uint8(AsObjectP(v4).ObjClass)&4 == 0 {
		return
	}
	v5 := 0
	if v2 != v4 {
		for v2 != v4 {
			if v5 != 0 {
				break
			}
			if uint8(AsObjectP(v2).ObjClass)&2 != 0 {
				v3 = int32(nox_xxx_creatureIsMonitored_500CC0((*nox_object_t)(v4), (*nox_object_t)(v2)))
				v5 = 1
			}
			v2 = unsafe.Pointer(AsObjectP(v2).ObjOwner)
		}
		if v3 == 0 {
			return
		}
	}
	v6 := nox_xxx_unitGiveXP_4EF270(int32(uintptr(v4)), float32(a1.Experience))
	if float64(v6) > 0.0 {
		v7 := nox_strman_loadString_40F1D0(internCStr("gainpoints"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\health.c"), 172)
		nox_go_netSendLineMessage_277_u(int32(uintptr(v4)), v7, uint32(uint32(int64(v6))))
	}
}

func sub_57AF30(a1 int32, a2 int32) {
	if !(dword_5d4594_2523804 != 1 && nox_xxx_checkGameFlagPause_413A50() == 0) {
		return
	}
	v2 := uint32(a1)
	if a1 != 0 {
		dword_5d4594_2523780 = uint32(a1)
	} else {
		v2 = uint32(dword_5d4594_2523780)
	}
	var v3 unsafe.Pointer
	if a2 != 0 {
		if a2 != 1 {
			v3 = intPtr(int32(dword_5d4594_2523776))
		} else {
			v3 = unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(internCStr("OblivionUp")))
			v2 = uint32(dword_5d4594_2523780)
			dword_5d4594_2523776 = uint32(uintptr(v3))
		}
	} else {
		v3 = unsafe.Pointer(nox_xxx_newObjectByTypeID_4E3810(internCStr("LevelUp")))
		v2 = uint32(dword_5d4594_2523780)
		dword_5d4594_2523776 = uint32(uintptr(v3))
	}
	if v3 != nil {
		if v2 != 0 {
			p2 := intPtr(int32(v2))
			nox_xxx_createAt_4DAA50((*nox_object_t)(v3), nil, float32(AsObjectP(p2).PosVec.X), float32(AsObjectP(p2).PosVec.Y))
		} else {
			nox_xxx_objectFreeMem_4E38A0((*nox_object_t)(v3))
			dword_5d4594_2523776 = 0
		}
		v2 = uint32(dword_5d4594_2523780)
	}
	if (a2 == 0 || a2 == 1) && v2 != 0 {
		p2 := intPtr(int32(v2))
		nox_xxx_netSendPointFx_522FF0(int8(-102), (*float2)(unsafe.Pointer(&AsObjectP(p2).PosVec)))
		v2 = uint32(dword_5d4594_2523780)
	}
	set5000 := false
	if a2 == 0 {
		if v2 == 0 {
			set5000 = true
		} else {
			p2 := intPtr(int32(v2))
			nox_xxx_aud_501960(902, (*nox_object_t)(p2), 2, int32(AsObjectP(p2).NetCode))
			v4 := nox_strman_loadString_40F1D0(internCStr("expLevel.c:LevelUP"), nil, internCStr("C:\\NoxPost\\src\\common\\GameMech\\PauseFX.c"), 109)
			nox_go_netSendLineMessage_277_0(int32(dword_5d4594_2523780), v4)
			v2 = uint32(dword_5d4594_2523780)
		}
	}
	if !set5000 {
		if v2 != 0 {
			p2 := intPtr(int32(v2))
			v5 := AsObjectP(p2).UpdateData
			if nox_xxx_playerSetState_4FA020((*nox_object_t)(p2), 30) == 1 {
				asPlayerUpdate(v5).Field59_0 = 4
			}
		}
		if a2 != 0 {
			*memmap.PtrUint32(0x5D4594, 2523796) = 0
			if a2 == 1 {
				set5000 = true
			}
		} else {
			set5000 = true
		}
	}
	if set5000 {
		*memmap.PtrUint32(0x5D4594, 2523796) = 5000
	}
	*memmap.PtrUint32(0x5D4594, 2523800) = 0
	*memmap.PtrUint32(0x5D4594, 2523772) = uint32(a2)
	dword_5d4594_2523804 = 1
	sub_413A00(1)
	*memmap.PtrUint64(0x5D4594, 2523788) = uint64(nox_platform_get_ticks())
}

func nox_xxx_awardBeastGuide_4FAE80_magic_plyrgide(a1 int32, a2 int32, a3 int32) int32 {
	v3 := intPtr(a1)
	if uint8(AsObjectP(v3).ObjClass)&4 == 0 {
		return 0
	}
	if a2 <= 0 || a2 >= 41 {
		v16 := nox_strman_loadString_40F1D0(internCStr("AwardGuideError"), nil, internCStr("C:\\NoxPost\\src\\Server\\Magic\\PlyrGide.c"), 39)
		nox_go_netSendLineMessage_277_0(a1, v16)
		return 0
	}
	v4 := AsObjectP(v3).UpdateData
	v5 := unsafe.Pointer(asPlayerUpdate(v4).Player)

	if AsPlayerP(v5).BeastScrollLvl[a2] != 0 {
		return 0
	}
	AsPlayerP(v5).BeastScrollLvl[a2] = 1
	pInfo := unsafe.Pointer(asPlayerUpdate(v4).Player)
	nox_xxx_playerAwardSpellProtectionCRC_56FCE0(int32(AsPlayerP(pInfo).Prot4640), a2, int32(AsPlayerP(pInfo).BeastScrollLvl[a2]))
	if a3 != 0 {
		nox_xxx_aud_501960(227, (*nox_object_t)(v3), 0, 0)
		nox_xxx_netSendRewardNotify_4FAD50(a1, 1, (*server.Object)(intPtr(a1)), int8(a2))
	}
	groups := unsafe.Slice((**uint32)(memmap.PtrOff(0x587000, 216292)), 64)
	for _, v9 := range groups {
		if v9 == nil {
			break
		}
		row := unsafe.Slice(v9, 64)
		if uint32(a2) == row[0] {
			for _, v10 := range row[1:] {
				if v10 == 0 {
					break
				}
				pi := unsafe.Pointer(asPlayerUpdate(v4).Player)

				AsPlayerP(pi).BeastScrollLvl[v10] = 1
				nox_xxx_playerAwardSpellProtectionCRC_56FCE0(int32(AsPlayerP(pi).Prot4640), int32(v10), int32(AsPlayerP(pi).BeastScrollLvl[v10]))
			}
		}
	}
	if a3 != 0 {
		for i := nox_common_playerInfoGetFirst_416EA0(); i != nil; i = nox_common_playerInfoGetNext_416EE0(i) {
			v14 := uint32(uintptr(unsafe.Pointer(AsPlayerP(unsafe.Pointer(i)).PlayerUnit)))
			if v14 != uint32(a1) && v14 != 0 {
				nox_xxx_netSendRewardNotify_4FAD50(int32(v14), 1, (*server.Object)(intPtr(a1)), int8(a2))
			}
		}
	}
	nox_xxx_netReportGuideAward_4D8000(a1, int8(a2), int8(a3), 0)
	return 1
}

func nox_thing_vortex_draw(a1 *int32, dr *nox_drawable) int32 {
	p1 := unsafe.Pointer(a1)
	p2 := unsafe.Pointer(dr)
	if *memmap.PtrUint32(0x5D4594, 1313820) == 0 {
		dword_5d4594_1313816 = uint32(nox_color_rgb_4344A0(170, 170, 170))
		*memmap.PtrUint32(0x5D4594, 1313820) = 1
	}
	ptsBuf, freePts := alloc.New([3]int2{})
	defer freePts()
	xLeft := &ptsBuf[0]
	a2a := &ptsBuf[1]
	a3 := &ptsBuf[2]

	v2 := uintptr(8 * uint32(drawableEffectBytes((*client.Drawable)(p2))[16]))
	v3 := int32(drawableEffectBytes((*client.Drawable)(p2))[18])
	a2a.field_0 = int32(int32(AsDrawableP(p2).UnionEffect().Field_110) + v3*(*memmap.PtrInt32(0x587000, 192088+v2))/16)
	a2a.field_4 = int32(int32(AsDrawableP(p2).UnionEffect().Field_111) + v3*(*memmap.PtrInt32(0x587000, 192092+v2))/16)
	sub_4739E0((*uint32)(unsafe.Pointer(a1)), a2a, xLeft)
	xLeft.field_4 -= int32(int16(AsDrawableP(p2).ZVal))
	v4 := int32(xLeft.field_4)
	vp := asViewportP(p1)
	if int32(xLeft.field_0) <= int32(vp.Screen.Min.X) || int32(xLeft.field_0) >= int32(vp.Screen.Max.X) ||
		v4 <= int32(vp.Screen.Min.Y) || v4 >= int32(vp.Screen.Max.Y) {
		nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
		return 0
	}
	if int32(a2a.field_4) >= int32(AsDrawableP(p2).UnionEffect().Field_111) {
		sub_4B6720(xLeft, int32(AsDrawableP(p2).UnionEffect().Field_108), 3, 5)
		nox_client_drawSetColor_434460(int(AsDrawableP(p2).UnionEffect().Field_109))
		nox_xxx_drawPointMB_499B70(int(xLeft.field_0), int(xLeft.field_4), 3)
	} else {
		sub_4B6720(xLeft, int32(dword_5d4594_1313816), 2, 4)
		nox_client_drawSetColor_434460(int(dword_5d4594_1313816))
		nox_xxx_drawPointMB_499B70(int(xLeft.field_0), int(xLeft.field_4), 2)
	}
	nox_client_drawAddPoint_49F500(int(xLeft.field_0), int(xLeft.field_4))
	v6 := int8(drawableEffectBytes((*client.Drawable)(p2))[17])
	v7 := int32(drawableEffectBytes((*client.Drawable)(p2))[16]) - 2*int32(v6)
	if v6 > 0 {
		if v7 < 0 {
			v7 += 0x100
		}
	} else if v7 >= 256 {
		v7 -= 256
	}
	v8 := int32(drawableEffectBytes((*client.Drawable)(p2))[18])
	a2a.field_0 = int32(int32(AsDrawableP(p2).UnionEffect().Field_110) + int32(uint32(v8)*(*memmap.PtrUint32(0x587000, uintptr(192088+8*v7)))/16))
	a2a.field_4 = int32(int32(AsDrawableP(p2).UnionEffect().Field_111) + int32(uint32(v8)*(*memmap.PtrUint32(0x587000, uintptr(192092+8*v7)))/16))
	sub_4739E0((*uint32)(unsafe.Pointer(a1)), a2a, xLeft)
	xLeft.field_4 -= int32(int16(AsDrawableP(p2).ZVal))
	nox_client_drawAddPoint_49F500(int(xLeft.field_0), int(xLeft.field_4))
	if int32(a2a.field_4) >= int32(AsDrawableP(p2).UnionEffect().Field_111) {
		nox_client_drawSetColor_434460(int(AsDrawableP(p2).UnionEffect().Field_109))
	} else {
		nox_client_drawSetColor_434460(int(dword_5d4594_1313816))
	}
	nox_client_drawLineFromPoints_49E4B0()
	drawableEffectBytes((*client.Drawable)(p2))[16] = drawableEffectBytes((*client.Drawable)(p2))[16] + drawableEffectBytes((*client.Drawable)(p2))[17]
	AsDrawableP(p2).ZVal = AsDrawableP(p2).ZVal + uint16(drawableEffectBytes((*client.Drawable)(p2))[19])
	sub_4739E0((*uint32)(unsafe.Pointer(a1)), (*int2)(unsafe.Pointer(&asDrawable(dr).PosVec)), a3)
	v11 := float32(float64(int16(AsDrawableP(p2).ZVal)) * 0.0024999999 * 50.0)
	v9 := int32(nox_float2int(float32(v11)))
	if 50-v9 <= 0 {
		nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
		return 0
	}
	drawableEffectBytes((*client.Drawable)(p2))[18] = uint8(50 - v9)
	return 1
}

func nox_thing_summon_effect_draw(a1 *int32, dr *nox_drawable) int32 {
	v2 := unsafe.Pointer(dr)
	v15 := int32(uint32(AsDrawableP(v2).PosVec.X))
	v17 := int32(uint32(AsDrawableP(v2).PosVec.Y))
	v5 := (*nox_thing_animate_draw_t)(AsDrawableP(v2).DrawData)
	v18 := AsDrawableP(v2).AnimFrameSlave
	v6 := dword_5d4594_1313740
	if v6 == 0 {
		v6 = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("BlueSpark")))
		dword_5d4594_1313740 = v6
	}
	v7 := gameFrame() - AsDrawableP(v2).AnimStart
	v8 := uint32(drawableEffectWords((*client.Drawable)(v2))[2])
	if v7 < v8 {
		if int32(v7) >= int32(v8)-1 {
			nox_xxx_makePointFxCli_499610(int32(v6), 50, 1000, 30, int32(uint32(AsDrawableP(v2).PosVec.X)), int32(uint32(AsDrawableP(v2).PosVec.Y)))
		}
		nox_thing_animate_draw((*nox_draw_viewport_t)(unsafe.Pointer(a1)), dr)
		v10 := uint32(0)
		pts := memmap.PtrT[[26]summonOff277](0x587000, 192088)
		for k := range pts {
			cnt := uint32(v5.count)
			if v10 >= cnt {
				v10 = 0
			}
			v12 := (v10 + gameFrame() + AsDrawableP(v2).NetCode32) / (uint32(v5.frame_dur) + 1)
			AsDrawableP(v2).AnimFrameSlave = v12
			if v12 >= cnt {
				AsDrawableP(v2).AnimFrameSlave = v12 % cnt
			}
			v5.kind = 5
			v13 := v15 + 2*pts[k].X
			AsDrawableP(v2).PosVec.X = int(uint32(v13))
			v14 := v17 + 2*pts[k].Y
			AsDrawableP(v2).PosVec.Y = int(uint32(v14))
			if v13 >= 0 && v13 < 5888 && v14 >= 0 && v14 < 5888 {
				nox_thing_animate_draw((*nox_draw_viewport_t)(unsafe.Pointer(a1)), dr)
			}
			v10++
		}
		AsDrawableP(v2).PosVec.X = int(uint32(v15))
		AsDrawableP(v2).PosVec.Y = int(uint32(v17))
		AsDrawableP(v2).AnimFrameSlave = v18
		v5.kind = 2
		nox_client_drawEnableAlpha_434560(1)
		v16 := int64(AsDrawableP(v2).AnimStart)
		alpha := int64((float64(gameFrame()) - float64(v16)) / float64(drawableEffectWords((*client.Drawable)(v2))[2]) * 255.0)
		nox_client_drawSetAlpha_434580(uint8(alpha))
		subDr := AsDrawableP(v2).UnionEffect().Field_108
		fnPtr := AsDrawableP(intPtr(int32(subDr))).DrawFuncPtr
		nox_go_call_draw_fn_277(fnPtr, a1, uint32(subDr))
		nox_client_drawEnableAlpha_434560(0)
		return 1
	}
	nox_xxx_spriteDelete_45A4B0((*nox_drawable)(intPtr(int32(AsDrawableP(v2).UnionEffect().Field_108))))
	nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
	return 0
}

func sub_49C820() int32 {
	w := nox_new_window_from_file(internCStr("conntype.wnd"), cptr_sub_49CA60)
	dword_5d4594_1305684 = uint32(uintptr(unsafe.Pointer(w)))
	sub_46B120(w, nil)
	nox_xxx_wndShowModalMB_46A8C0(w)
	sub_46C690((*nox_window)(unsafe.Pointer(w)))
	nox_xxx_windowFocus_46B500(w)
	sub_49C910()
	wPtr := unsafe.Pointer(w)
	nox_window_setPos_46A9B0(w,
		int(nox_win_width)/2-int(int32(uint32(AsWindowP(wPtr).SizeVal.X)))/2,
		int(nox_win_height)/2-int(int32(uint32(AsWindowP(wPtr).SizeVal.Y)))/2)
	nox_xxx_guiServerOptsLoad_457500()
	sub_459D80(1)
	v0 := nox_xxx_wndGetChildByID_46B0C0(w, 10352)
	v0Int := int32(uintptr(unsafe.Pointer(v0)))
	connNames := memmap.PtrT[[4]*int8](0x587000, 164928)
	for _, cname := range connNames {
		v2 := nox_strman_loadString_40F1D0(cname, nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\conntype.c"), 158)
		nox_go_window_call_94_277((*nox_window)(intPtr(v0Int)), 16397, int32(uintptr(unsafe.Pointer(v2))), -1)
	}
	return nox_go_window_call_94_277((*nox_window)(intPtr(v0Int)), 16403, 0, 0)
}

func sub_49C910() *uint32 {
	w := (*nox_window)(intPtr(int32(dword_5d4594_1305684)))
	v0 := nox_xxx_wndGetChildByID_46B0C0(w, 10352)
	v1 := unsafe.Pointer(v0)
	connNames := memmap.PtrT[[4]*int8](0x587000, 164928)
	fnt := AsWindowP(v1).DrawData().FontPtr
	v3 := int32(5 * (nox_xxx_guiFontHeightMB_43F320(fnt) + 1))
	AsWindowP(v1).EndPos.Y = int(uint32(int32(uint32(AsWindowP(v1).Off.Y)) + v3 + 2))
	AsWindowP(v1).SizeVal.Y = int(uint32(v3 + 2))
	szBuf, freeSz := alloc.New(int2{})
	defer freeSz()
	v11 := &szBuf.field_0
	v12 := &szBuf.field_4
	v4 := int32(0)
	for _, cname := range connNames {
		v5 := nox_strman_loadString_40F1D0(cname, nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\conntype.c"), 53)
		nox_xxx_drawGetStringSize_43F840(fnt, v5, v11, nil, 0)
		if int32(*v11) > v4 {
			v4 = int32(*v11)
		}
	}
	v6 := v4 + 7
	nox_xxx_drawGetStringSize_43F840(fnt, &(*nox_window)(v1).draw_data.text[0], v12, nil, 0)
	if v6 <= int32(*v12) {
		v6 = int32(*v12)
	}
	v7 := int32(uint32(AsWindowP(v1).Off.X))
	AsWindowP(v1).SizeVal.X = int(uint32(v6))
	AsWindowP(v1).EndPos.X = int(uint32(v7 + v6))
	wPtr := unsafe.Pointer(w)
	AsWindowP(wPtr).Off.X = int(uint32(v7 - 40))
	AsWindowP(wPtr).Off.Y = int(uint32(int32(uint32(AsWindowP(v1).Off.Y)) - 40))
	AsWindowP(wPtr).EndPos.X = int(uint32(int32(uint32(AsWindowP(v1).EndPos.X)) + 40))
	AsWindowP(wPtr).EndPos.Y = int(uint32(int32(uint32(AsWindowP(v1).EndPos.Y)) + 40))
	AsWindowP(wPtr).SizeVal.X = int(uint32(int32(uint32(AsWindowP(v1).SizeVal.X)) + 80))
	AsWindowP(wPtr).SizeVal.Y = int(uint32(int32(uint32(AsWindowP(v1).SizeVal.Y)) + 80))
	res := nox_xxx_wndGetChildByID_46B0C0(w, 10353)
	rp := unsafe.Pointer(res)
	AsWindowP(rp).Off.Y = int(uint32(int32(uint32(AsWindowP(v1).EndPos.Y)) + 10))
	v9 := int32(uint32(AsWindowP(rp).SizeVal.X))
	v10 := int32(uint32(AsWindowP(rp).Off.Y))
	AsWindowP(rp).Off.X = int(uint32(int32(uint32(AsWindowP(v1).EndPos.X)) - v9))
	AsWindowP(rp).EndPos.Y = int(uint32(v10 + int32(uint32(AsWindowP(rp).SizeVal.Y))))
	AsWindowP(rp).EndPos.X = int(uint32(v9 + int32(uint32(AsWindowP(rp).Off.X))))
	return (*uint32)(rp)
}

func sub_49B4B0(a1 *uint16) int32 {
	type gameOverStats277 struct {
		_          uint16
		Generators uint16
		Secrets    uint16
		Kills      uint16
	}
	stats := (*gameOverStats277)(unsafe.Pointer(a1))
	w := (*nox_window)(intPtr(int32(dword_5d4594_1303452)))
	nox_window_set_hidden(w, 0)
	nox_xxx_wnd_46ABB0((*nox_window)(unsafe.Pointer(w)), 1)
	nox_xxx_clientPlaySoundSpecial_452D80(1007, 100)
	szBuf, freeSz := alloc.New(int2{})
	defer freeSz()
	v15 := &szBuf.field_0
	v14 := &szBuf.field_4
	nox_window_get_size((*nox_window)(unsafe.Pointer(w)), v15, v14)
	nox_window_setPos_46A9B0(w, int(nox_win_width)/2-int(*v15)/2, int(nox_win_height)/2-int(*v14)/2)

	v1 := nox_strman_loadString_40F1D0(internCStr("GGOver.wnd:GeneratorsDestroyed"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\GUIGGOvr.c"), 178)
	nox_go_swprintf_277_i((*uint16)(memmap.PtrOff(0x5D4594, 1302172)), v1, int32(stats.Generators))
	v2 := nox_strman_loadString_40F1D0(internCStr("GGOver.wnd:NumSecretsFound"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\GUIGGOvr.c"), 181)
	nox_go_swprintf_277_i((*uint16)(memmap.PtrOff(0x5D4594, 1301916)), v2, int32(stats.Secrets))
	v3 := nox_strman_loadString_40F1D0(internCStr("GGOver.wnd:Kills"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\GUIGGOvr.c"), 183)
	nox_go_swprintf_277_i((*uint16)(memmap.PtrOff(0x5D4594, 1302428)), v3, int32(stats.Kills))
	nox_go_swprintf_277_0((*uint16)(memmap.PtrOff(0x5D4594, 1303196)), (*uint16)(memmap.PtrOff(0x5D4594, 1303460)))

	v4 := nox_xxx_wndGetChildByID_46B0C0(w, 10710)
	sub_46AEE0(v4, int32(uintptr(memmap.PtrOff(0x5D4594, 1302172))))
	v5 := nox_xxx_wndGetChildByID_46B0C0(w, 10705)
	sub_46AEE0(v5, int32(uintptr(memmap.PtrOff(0x5D4594, 1302940))))
	v6 := nox_xxx_wndGetChildByID_46B0C0(w, 10706)
	sub_46AEE0(v6, int32(uintptr(memmap.PtrOff(0x5D4594, 1302684))))
	v7 := nox_xxx_wndGetChildByID_46B0C0(w, 10707)
	sub_46AEE0(v7, int32(uintptr(memmap.PtrOff(0x5D4594, 1301916))))
	v8 := nox_xxx_wndGetChildByID_46B0C0(w, 10708)
	sub_46AEE0(v8, int32(uintptr(memmap.PtrOff(0x5D4594, 1302428))))
	v9 := nox_xxx_wndGetChildByID_46B0C0(w, 10711)
	sub_46AEE0(v9, int32(uintptr(memmap.PtrOff(0x5D4594, 1303196))))
	res := gameFrame()
	*memmap.PtrUint32(0x5D4594, 1303456) = gameFrame()
	return int32(res)
}

func sub_49B6E0() int32 {
	result := int32(dword_5d4594_1303452)
	if dword_5d4594_1303452 != 0 {
		w := (*nox_window)(intPtr(int32(dword_5d4594_1303452)))
		result = int32(wndIsShown_nox_xxx_wndIsShown_46ACC0(w))
		if result == 0 {
			v1 := int32(*memmap.PtrUint32(0x5D4594, 1303456) + 30*gameFPS() - gameFrame())
			if v1 < 0 {
				v1 = 0
			}
			if dword_8531A0_2576 != 0 && AsPlayerP(intPtr(int32(dword_8531A0_2576))).PlayerInd == 31 {
				nox_wcscpy((*uint16)(memmap.PtrOff(0x5D4594, 1301852)), (*uint16)(memmap.PtrOff(0x5D4594, 1303464)))
			} else {
				v4 := uint32(v1) / gameFPS()
				v2 := nox_strman_loadString_40F1D0(internCStr("Rules.c:Time"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\GUIGGOvr.c"), 265)
				nox_go_swprintf_277_time((*uint16)(memmap.PtrOff(0x5D4594, 1301852)), v2, int32(v4))
			}
			v3 := nox_xxx_wndGetChildByID_46B0C0(w, 10712)
			result = sub_46AEE0(v3, int32(uintptr(memmap.PtrOff(0x5D4594, 1301852))))
		}
	}
	return result
}

func nox_go_sprintf_277_s(dst *int8, fmt *int8, s *int8) int32 {
	return int32(noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), s))
}

func nox_go_swprintf_277_0(dst *uint16, fmt *uint16) int32 {
	return int32(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt)))
}

func nox_go_swprintf_277_i(dst *uint16, fmt *uint16, v int32) int32 {
	return int32(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), v))
}

func nox_go_swprintf_277_p(dst *uint16, fmt *uint16, p unsafe.Pointer) int32 {
	return int32(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), p))
}

func nox_go_swprintf_277_time(dst *uint16, s *uint16, v int32) int32 {
	return int32(noxSwprintfG(unsafe.Pointer(dst), "%s - %d", s, v))
}

func nox_go_netSendLineMessage_277_0(a1 int32, fmt *uint16) int32 {
	return int32(nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(uintptr(a1)), fmt))
}

func nox_go_netSendLineMessage_277_u(a1 int32, fmt *uint16, v uint32) int32 {
	return int32(nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(uintptr(a1)), fmt, v))
}
