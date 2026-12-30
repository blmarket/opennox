package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func nox_thing_door_draw(a1 *uint32, dr *nox_drawable) int32 {
	imgs := (*nox_thing_static_random_draw_t)(dr.field_76).images
	idx := uintptr(uint8(dr.field_74_4))
	img := unsafe.Slice((*unsafe.Pointer)(unsafe.Pointer(imgs)), int(idx)+1)[idx]
	nox_xxx_drawObject_4C4770_draw((*nox_draw_viewport_t)(unsafe.Pointer(a1)), dr, img)
	if !noxflags.HasGame(noxflags.GameFlag(4096)) || dr.field_108_1 != 1 {
		return 1
	}
	if dr.field_109 == 0 {
		dr.field_110 = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("DoorLockSilverSW")))))
		dr.field_109 = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("DoorLockSilverSE")))))
		dr.field_111 = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("DoorLockGoldSW")))))
		dr.field_112 = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("DoorLockGoldSE")))))
	}
	a3, freeA3 := alloc.New(int2{})
	defer freeA3()
	sub_4739E0(a1, (*int2)(unsafe.Pointer(&dr.pos)), a3)
	a3.field_0 -= 64
	a3.field_4 -= 79
	v2 := unsafe.Pointer(sub_469920((*nox_point)(unsafe.Pointer(&dr.pos))))
	rgb := unsafe.Slice((*uint32)(v2), 3)
	sub_4345F0(1)
	nox_draw_setColorMultAndIntensityRGB_433CD0(uint8(rgb[0]), uint8(rgb[1]), uint8(rgb[2]))
	v6 := int8(dr.field_74_4)
	switch v6 {
	case 0:
		a3.field_0 -= 15
		a3.field_4 -= 20
		if dr.field_108_2 == 1 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(int32(dr.field_110))), int(a3.field_0), int(a3.field_4))
		} else {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(int32(dr.field_111))), int(a3.field_0), int(a3.field_4))
		}
	case 8:
		a3.field_0 += 15
		a3.field_4 -= 20
		if dr.field_108_2 == 1 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(int32(dr.field_109))), int(a3.field_0), int(a3.field_4))
		} else {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(int32(dr.field_112))), int(a3.field_0), int(a3.field_4))
		}
	case 16:
		a3.field_0 += 8
		a3.field_4 += 2
		if dr.field_108_2 == 1 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(int32(dr.field_110))), int(a3.field_0), int(a3.field_4))
		} else {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(int32(dr.field_111))), int(a3.field_0), int(a3.field_4))
		}
	default:
		a3.field_0 -= 8
		a3.field_4 += 2
		if dr.field_108_2 == 1 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(int32(dr.field_109))), int(a3.field_0), int(a3.field_4))
		} else {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(int32(dr.field_112))), int(a3.field_0), int(a3.field_4))
		}
	}
	return 1
}

func nox_things_door_draw_parse(obj *nox_thing, f *nox_memfile, attrValue *int8) bool {
	obj.draw_func = (*[0]byte)(unsafe.Pointer(drawFuncDoor))
	v3 := nox_xxx_spriteLoadStaticRandomData_44C000(attrValue, f)
	obj.field_5c = v3
	return bool(v3 != nil)
}

func nox_thing_monster_gen_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	d := asDrawable(dr)
	countdown := (*uint32)(unsafe.Pointer(&d.Union))
	v3 := uint32(dr.flags70)
	anim := (*generatorAnimation)(unsafe.Pointer(dr.field_76))
	var v5 int
	if v3&0x100 != 0 {
		v5 = 1
	} else if v3&0x200 != 0 {
		v5 = 2
	} else if v3&0xC00 != 0 {
		v5 = 3
	} else {
		v5 = 0
	}
	v6 := int32(anim.Count[v5])
	v21 := uint32(anim.Delay[v5])
	if v6 == 0 {
		return 0
	}
	var v7 int32
	switch anim.Kind[v5] {
	case 0:
		v7 = 0
	case 2:
		v7 = int32((gameFrame() + d.NetCode32) / (v21 + 1))
		if v7 >= v6 {
			v7 %= v6
		}
	case 4:
		v7 = int32(nox_common_randomIntMinMax_415FF0(0, int(v6), internCStr("C:\\NoxPost\\src\\client\\Draw\\MGenDraw.c"), 86))
	case 5:
		v7 = int32(d.AnimFrameSlave)
	default:
		return 0
	}
	if d.Flags70Val&0x800 != 0 {
		d.ObjFlags &^= 0x20000000
		v7 = v6 - 1
		d.ObjClass &^= 0x80000

	}
	v10 := *countdown
	if v10 != 0 {
		v7 = int32(((v21+1)*uint32(v6) - v10) / (v21 + 1))
		if v7 >= v6 {
			v7 = v6 - 1
		}
		if v7 < 0 {
			v7 = 0
		}
		v11 := v10 - 1
		*countdown = v11
		if v11 == 0 {
			v12 := d.Flags70Val
			b1 := (uint8(v12>>8) & 0xFB) | 8
			d.Flags70Val = (v12 &^ 0xFF00) | (uint32(b1) << 8)
		}
	}
	img1 := anim.image(v5, v7)
	nox_xxx_drawObject_4C4770_draw(a1, dr, img1)
	if d.Flags70Val&0xC00 == 0 && anim.Count[4] != 0 {
		v14 := int32(anim.Count[4])
		v15 := int32((gameFrame() + d.NetCode32) / (uint32(anim.Delay[4]) + 1))
		if v15 >= v14 {
			v15 %= v14
		}

		img2 := anim.image(4, v15)
		nox_xxx_drawObject_4C4770_draw(a1, dr, img2)
	}
	if d.Flags70Val&0x800 != 0 {
		d.ObjFlags |= 1
	}
	return 1
}

func nox_thing_bubble_draw(a1 *noxrender.Viewport, dr *nox_drawable) int32 {
	p2 := unsafe.Pointer(dr)
	if drawableEffectBytes((*client.Drawable)(p2))[9] == 3 {
		if drawableEffectBytes((*client.Drawable)(p2))[8] == 0 {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
			return 0
		}
	} else {
		v2 := AsDrawableP(p2).Deadline
		if v2 != 0 && v2 <= gameFrame() {
			drawableEffectBytes((*client.Drawable)(p2))[9] = 3
			drawableEffectBytes((*client.Drawable)(p2))[10] = 4
			drawableEffectBytes((*client.Drawable)(p2))[11] = 4
			nox_xxx_spriteTransparentDecay_49B950((*nox_drawable)(p2), int(gameFPS()))
		}
		if drawableEffectBytes((*client.Drawable)(p2))[9] == 3 && drawableEffectBytes((*client.Drawable)(p2))[8] == 0 {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
			return 0
		}
	}
	xLeft, freeX := alloc.New(int2{})
	defer freeX()
	xLeft.field_0 = int32(int32(uint32(a1.Screen.Min.X)) + int32(uint32(AsDrawableP(p2).PosVec.X)) - int32(uint32(a1.World.Min.X)))
	v5 := int32(drawableEffectBytes((*client.Drawable)(p2))[8])
	xLeft.field_4 = int32(int32(uint32(AsDrawableP(p2).PosVec.Y)) + int32(uint32(a1.Screen.Min.Y)) - int32(uint32(a1.World.Min.Y)) - int32(int16(AsDrawableP(p2).ZVal)))
	sub_4B6720(xLeft, int32(AsDrawableP(p2).UnionEffect().Field_108), int32(v5), int8(v5+3))
	nox_client_drawSetColor_434460(int(AsDrawableP(p2).UnionEffect().Field_109))
	nox_xxx_drawPointMB_499B70(int(xLeft.field_0), int(xLeft.field_4), int(drawableEffectBytes((*client.Drawable)(p2))[8]>>1))
	if uint8(gameFrame())&3 != 0 {
		AsDrawableP(p2).ZVal = uint16(int16(AsDrawableP(p2).ZVal) + int16(int8(drawableEffectBytes((*client.Drawable)(p2))[14])))
	}
	v6 := drawableEffectBytes((*client.Drawable)(p2))[10]
	if v6 != 0 {
		v7 := v6 - 1
		drawableEffectBytes((*client.Drawable)(p2))[10] = v7
		if v7 == 0 {
			v8 := drawableEffectBytes((*client.Drawable)(p2))[9]
			if v8 == 1 {
				v9 := drawableEffectBytes((*client.Drawable)(p2))[8] + 1
				drawableEffectBytes((*client.Drawable)(p2))[8] = v9
				if v9 >= 5 {
					drawableEffectBytes((*client.Drawable)(p2))[9] = 2
				}
			} else if v8 == 2 {
				v15 := drawableEffectBytes((*client.Drawable)(p2))[8] - 1
				drawableEffectBytes((*client.Drawable)(p2))[8] = v15
				if v15 == 0 {
					drawableEffectBytes((*client.Drawable)(p2))[9] = 1
				}
			} else {
				v16 := drawableEffectBytes((*client.Drawable)(p2))[8] - 1
				drawableEffectBytes((*client.Drawable)(p2))[8] = v16
				if v16 == 0 {
					nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
					return 0
				}
			}
			drawableEffectBytes((*client.Drawable)(p2))[10] = drawableEffectBytes((*client.Drawable)(p2))[11]
		}
	}
	v10 := drawableEffectBytes((*client.Drawable)(p2))[13]
	if v10 != 0 {
		v11 := v10 - 1
		drawableEffectBytes((*client.Drawable)(p2))[13] = v11
		if v11 == 0 {
			drawableEffectBytes((*client.Drawable)(p2))[14] = uint8(-int8(drawableEffectBytes((*client.Drawable)(p2))[14]))
			drawableEffectBytes((*client.Drawable)(p2))[13] = drawableEffectBytes((*client.Drawable)(p2))[12]
		}
	}
	if int16(AsDrawableP(p2).ZVal) >= 0 {
		return 1
	}
	nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
	return 0
}

func nox_xxx_clientDrawAll_436100_draw_A() {
	if sub_436550() == 0 {
		noxflags.UnsetEngine(noxflags.EngineFlag9)
	} else {
		noxflags.SetEngine(noxflags.EngineFlag9)
	}
	if *memmap.PtrUint32(0x5D4594, 814540) == 0 {
		*memmap.PtrUint32(0x5D4594, 814540) = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(internCStr("MenuSystemBG")))))
	}
	if noxflags.HasEngine(noxflags.EngineFlag9) {
		v10 := nox_xxx_guiFontPtrByName_43F360(internCStr("large"))
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(int32(*memmap.PtrInt32(0x5D4594, 814540)))), 0, 0)
		v11 := nox_strman_loadString_40F1D0(internCStr("InProgress"), nil, internCStr("C:\\NoxPost\\src\\client\\System\\client.c"), 1550)
		szBuf, freeSz := alloc.New(int32(0))
		defer freeSz()
		v22 := szBuf
		*v22 = 0
		nox_xxx_drawGetStringSize_43F840(v10, v11, v22, nil, 0)
		nox_xxx_drawSetTextColor_434390(int(nox_color_white_2523948))
		v21 := int(nox_win_height) / 2
		v20 := (int(nox_win_width) - int(*v22)) / 2
		v12 := nox_strman_loadString_40F1D0(internCStr("InProgress"), nil, internCStr("C:\\NoxPost\\src\\client\\System\\client.c"), 1553)
		nox_xxx_drawString_43F6E0(v10, v12, v20, v21)
	}
}

func nox_xxx_clientDrawAll_436100_draw_B() {
	v25Buf, freeV25 := alloc.New([128]uint16{})
	defer freeV25()
	v25 := &v25Buf[0]
	nox_wcscpy(v25, (*uint16)(memmap.PtrOff(0x5D4594, 811376)))
	v14 := (int(nox_win_width) - 310) / 2
	v16 := (int(nox_win_height) - 200) / 2
	idx := uintptr(*memmap.PtrUint32(0x5D4594, 811060))
	v15 := memmap.PtrUint32(0x5D4594, 811888+4*idx)
	if *v15 == 0 {
		name := (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, 85712+4*idx)))
		*v15 = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970(name))))
	}
	nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(int32(*v15))), v14, v16)
	szBuf, freeSz := alloc.New(int2{})
	defer freeSz()
	v22 := &szBuf.field_0
	v23 := &szBuf.field_4
	*v22 = 0
	*v23 = 0
	nox_xxx_drawGetStringSize_43F840(nil, v25, v22, v23, 220)
	v17 := v14 + 45
	v18 := v16 + (49-int(*v23))/2 + 143
	nox_client_drawSetColor_434460(int(nox_color_white_2523948))
	delim := internWStr("\n\r")
	for tok := nox_wcstok(v25, delim); tok != nil; tok = nox_wcstok(nil, delim) {
		nox_xxx_drawSetTextColor_434390(int(nox_color_white_2523948))
		nox_xxx_drawGetStringSize_43F840(nil, tok, v22, nil, 0)
		nox_xxx_drawStringWrap_43FAF0(nil, tok, v17+(220-int(*v22))/2, v18, 220, 0)
		v18 += nox_xxx_guiFontHeightMB_43F320(nil)
	}
}

func sub_436F50() int32 {
	v0 := nox_xxx_guiFontHeightMB_43F320(nil)
	rdr := nox_draw_getViewport_437250()
	v2 := int(rdr.x1) + 10
	v3 := int(rdr.y1) + 90
	nox_xxx_drawSetTextColor_434390(int(nox_color_white_2523948))
	v4 := nox_server_currentMapGetFilename_409B30()
	buf := (*uint16)(memmap.PtrOff(0x5D4594, 811120))
	nox_go_swprintf_278_S(buf, v4)
	nox_xxx_drawString_43F6E0(nil, buf, v2, v3)
	drAddr := *memmap.PtrUint32(0x852978, 8)
	result := int32(drAddr)
	v6 := v0 + v3
	if drAddr != 0 && dword_8531A0_2576 != 0 {
		drPtr := intPtr(int32(drAddr))
		nox_go_swprintf_278_xy(buf, int32(uint32(AsDrawableP(drPtr).PosVec.X)), int32(uint32(AsDrawableP(drPtr).PosVec.Y)))
		nox_xxx_drawString_43F6E0(nil, buf, v2, v6)
		pInfo := intPtr(int32(dword_8531A0_2576))
		clsKey := (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, 29456+4*uintptr(uint8(AsPlayerP(pInfo).PlayerClass())))))
		v9 := nox_strman_loadString_40F1D0(clsKey, nil, internCStr("C:\\NoxPost\\src\\client\\System\\client.c"), 1357)
		v8 := int32(int8(AsPlayerP(pInfo).Level))
		v7 := nox_strman_loadString_40F1D0(internCStr("PlayerInfo"), nil, internCStr("C:\\NoxPost\\src\\client\\System\\client.c"), 1355)
		nox_go_swprintf_278_iv(buf, v7, v8, unsafe.Pointer(v9))
		result = int32(nox_xxx_drawString_43F6E0(nil, buf, v2, v0+v6))
	}
	return result
}

func sub_4CBD30() *int8 {
	v12Buf, freeV12 := alloc.New([256]int8{})
	defer freeV12()
	v12 := &v12Buf[0]

	v0 := (*listBoxState)(dword_5d4594_1522620.widget_data)
	sub_42CD90()
	cnt := int(v0.Used)
	w20 := int32(uintptr(unsafe.Pointer(dword_5d4594_1522620)))
	w24 := int32(uintptr(unsafe.Pointer(dword_5d4594_1522624)))
	w28 := int32(uintptr(unsafe.Pointer(dword_5d4594_1522628)))
	for i := 0; i < cnt; i++ {
		v2 := (*uint16)(intPtr(nox_go_window_call_94_278((*nox_window)(intPtr(w20)), 16406, int32(i), 0)))
		v3 := nox_xxx_bindevent_bindNameByTitle_42EA40(v2)
		v4 := (*uint16)(intPtr(nox_go_window_call_94_278((*nox_window)(intPtr(w24)), 16406, int32(i), 0)))
		v5 := nox_xxx_keybind_nameByTitle_42E960(v4)
		v6 := (*uint16)(intPtr(nox_go_window_call_94_278((*nox_window)(intPtr(w28)), 16406, int32(i), 0)))
		v7 := nox_xxx_keybind_nameByTitle_42E960(v6)
		if v7 != nil {
			nox_go_sprintf_278_ss(v12, v7, v3)
			nox_client_parseConfigHotkeysLine_42CF50(v12)
		}
		if v5 != nil {
			nox_go_sprintf_278_ss(v12, v5, v3)
			nox_client_parseConfigHotkeysLine_42CF50(v12)
		}
	}
	v8 := nox_strman_loadString_40F1D0(internCStr("bindevent:ToggleQuitMenu"), nil, internCStr("C:\\NoxPost\\src\\Client\\shell\\InputCfg\\inputcfg.c"), 192)
	v9 := nox_xxx_bindevent_bindNameByTitle_42EA40(v8)
	v10 := nox_strman_loadString_40F1D0(internCStr("keybind:Esc"), nil, internCStr("C:\\NoxPost\\src\\Client\\shell\\InputCfg\\inputcfg.c"), 193)
	res := nox_xxx_keybind_nameByTitle_42E960(v10)
	if res != nil {
		nox_go_sprintf_278_ss(v12, res, v9)
		res = (*int8)(intPtr(int32(nox_client_parseConfigHotkeysLine_42CF50(v12))))
	}
	return res
}

func sub_4CBF60(a1 *nox_window, a2 uint32, a3 int32, a4 int32) int32 {
	w20 := int32(uintptr(unsafe.Pointer(dword_5d4594_1522620)))
	w24 := int32(uintptr(unsafe.Pointer(dword_5d4594_1522624)))
	w28 := int32(uintptr(unsafe.Pointer(dword_5d4594_1522628)))
	w1 := a1
	if a2 > 0x4007 {
		if a2 == 16393 {
			v7 := int32(uintptr(w1.widget_data))
			nox_xxx_wndListboxProcPre_4A30D0(w1, 0x4009, uint32(a3), a4)
			v8 := sub_4A4800((*gui.ScrollListBoxData)(intPtr(v7)))
			nox_go_window_call_94_278((*nox_window)(intPtr(w20)), 16412, v8, 0)
			nox_go_window_call_94_278((*nox_window)(intPtr(w24)), 16412, v8, 0)
			nox_go_window_call_94_278((*nox_window)(intPtr(w28)), 16412, v8, 0)
		} else if a2 == 16400 {
			v5 := (*listBoxState)((*nox_window)(intPtr(a3)).widget_data)
			if v5.Selection >= 0 {
				dword_5d4594_1522632 = uint32(a3)
				v9 := nox_go_window_call_94_278((*nox_window)(intPtr(w20)), 16406, int32(v5.Selection), 0)
				v6 := nox_strman_loadString_40F1D0(internCStr("InputCfg.wnd:PressKey"), nil, internCStr("C:\\NoxPost\\src\\Client\\shell\\InputCfg\\inputcfg.c"), 424)
				nox_go_swprintf_278_presskey((*uint16)(memmap.PtrOff(0x5D4594, 1522636)), v6, v9)
				w12 := (*nox_window)(intPtr(int32(dword_5d4594_1522612)))
				nox_xxx_wndShowModalMB_46A8C0(w12)
				nox_xxx_windowFocus_46B500(w12)
				sub_46C690((*nox_window)(unsafe.Pointer(w12)))
				return nox_xxx_wndListboxProcPre_4A30D0(w1, 0x4010, uint32(a3), a4)
			}
		}
	} else {
		if a2 != 16391 {
			if a2 == 23 {
				return 1
			}
			if a2 != 0x4000 {
				return nox_xxx_wndListboxProcPre_4A30D0(w1, a2, uint32(a3), a4)
			}
		}
		w04 := (*nox_window)(intPtr(int32(dword_5d4594_1522604)))
		c921 := nox_xxx_wndGetChildByID_46B0C0(w04, 921)
		c922 := nox_xxx_wndGetChildByID_46B0C0(w04, 922)
		if uintptr(intPtr(a3)) == uintptr(unsafe.Pointer(c921)) || uintptr(intPtr(a3)) == uintptr(unsafe.Pointer(c922)) {
			nox_go_window_call_94_278((*nox_window)(intPtr(w20)), int32(a2), a3, 0)
			nox_go_window_call_94_278((*nox_window)(intPtr(w24)), int32(a2), a3, 0)
			nox_go_window_call_94_278((*nox_window)(intPtr(w28)), int32(a2), a3, 0)
			return nox_xxx_wndListboxProcPre_4A30D0(w1, a2, uint32(a3), a4)
		}
	}
	return nox_xxx_wndListboxProcPre_4A30D0(w1, a2, uint32(a3), a4)
}

func sub_4A22A0(a1 *nox_window, a2 *nox_window_data) int32 {
	w := a1
	d := a2
	nox_xxx_bookGet_430B40_get_mouse_prev_seq()
	posBuf, freePos := alloc.New(nox_point{})
	defer freePos()
	xLeft := (*uint32)(unsafe.Pointer(&posBuf.x))
	yTop := (*uint32)(unsafe.Pointer(&posBuf.y))
	nox_client_wndGetPosition_46AA60(w, xLeft, yTop)
	if int8(w.flags) >= 0 {
		if d.bg_color != 0x80000000 {
			nox_client_drawSetColor_434460(int(d.bg_color))
			nox_client_drawRectFilledOpaque_49CE30(int(int32(*xLeft)), int(int32(*yTop)), int(w.width), int(w.height))
		}
	} else {
		x := int(int32(*xLeft)) + int(w.draw_data.img_px)
		y := int(int32(*yTop)) + int(w.draw_data.img_py)
		if w.draw_data.field_0&2 != 0 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(d.hl_image), x, y)
		} else {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(d.bg_image), x, y)
		}
	}
	// Five menu entries precede a zero terminator at 169072.
	entries := memmap.PtrT[[5]menuAnimation](0x587000, 168832)
	for i := range entries {
		a := &entries[i]
		if a.Image == nil {
			break
		}
		a.tick(func(lo, hi, line int) uint32 {
			return uint32(nox_common_randomIntMinMax_415FF0(lo, hi, internCStr(`C:\NoxPost\src\Client\shell\mainmenu.c`), line))
		})
	}
	for _, a := range entries {
		if a.Name == nil {
			break
		}
		if a.Hidden == 0 && a.Blink == 0 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(a.Image), int(a.X), int(a.Y))
		}
	}
	return 1
}

func nox_xxx_netDrawRays_49BDD0(a1 *uint8) int32 {
	result := int32(*memmap.PtrUint32(0x5D4594, 1304308))
	if *memmap.PtrInt32(0x5D4594, 1304308) < 96 {
		if *memmap.PtrUint32(0x5D4594, 1304316) == 0 {
			*memmap.PtrUint32(0x5D4594, 1304316) = thingTypeIndByIDC(internCStr("DynamicLightning"))
			*memmap.PtrUint32(0x5D4594, 1304320) = thingTypeIndByIDC(internCStr("DynamicChainLightning"))
			*memmap.PtrUint32(0x5D4594, 1304324) = thingTypeIndByIDC(internCStr("DynamicEnergyBolt"))
			*memmap.PtrUint32(0x5D4594, 1304348) = thingTypeIndByIDC(internCStr("GreenZap"))
			dword_5d4594_1304328 = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("OrbRay")))
			*memmap.PtrUint32(0x5D4594, 1304332) = thingTypeIndByIDC(internCStr("PlasmaRay"))
			*memmap.PtrUint32(0x5D4594, 1304336) = thingTypeIndByIDC(internCStr("DrainManaOrb"))
			*memmap.PtrUint32(0x5D4594, 1304340) = thingTypeIndByIDC(internCStr("HealOrb"))
			*memmap.PtrUint32(0x5D4594, 1304344) = thingTypeIndByIDC(internCStr("CharmOrb"))
		}
		packet := unsafe.Slice((*byte)(unsafe.Pointer(a1)), 9)
		v3 := unsafe.Pointer(&packet[1])
		x0 := int32(binary.LittleEndian.Uint16(packet[1:]))
		y0 := int32(binary.LittleEndian.Uint16(packet[3:]))
		x1 := int32(binary.LittleEndian.Uint16(packet[5:]))
		y1 := int32(binary.LittleEndian.Uint16(packet[7:]))
		v4 := int(x0 + (x1-x0)/2)
		op := packet[0]
		result = int32(int32(op) - 125)
		v5 := int(y0 + (y1-y0)/2)
		var v20 int
		switch op {
		case 0x7D:
			v20 = int(*memmap.PtrUint32(0x5D4594, 1304332))
		case 0x8C:
			v20 = int(*memmap.PtrUint32(0x5D4594, 1304316))
		case 0x8D:
			v20 = int(*memmap.PtrUint32(0x5D4594, 1304324))
		case 0x8E:
			v20 = int(*memmap.PtrUint32(0x5D4594, 1304320))
		case 0x8F:
			v18 := int8(nox_common_randomIntMinMax_415FF0(6, 12, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 137))
			v20 = int(dword_5d4594_1304328)
			if nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 140) < 50 {
				v15 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 143)
				v10 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 142)
				sub_499490(int32(*memmap.PtrInt32(0x5D4594, 1304336)), (*orbEndpoints)(v3), int32(v10), int32(v15), int8(v18), 0)
			}
		case 0x90:
			v16 := int8(nox_common_randomIntMinMax_415FF0(6, 12, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 101))
			v20 = int(dword_5d4594_1304328)
			if nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 104) < 50 {
				v12 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 107)
				v6 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 106)
				sub_499490(int32(*memmap.PtrInt32(0x5D4594, 1304344)), (*orbEndpoints)(v3), int32(v6), int32(v12), int8(v16), 0)
			}
			v19Buf, freeV19 := alloc.New(orbEndpoints{})
			defer freeV19()
			v19Buf.setPacked(binary.LittleEndian.Uint32(packet[5:]), binary.LittleEndian.Uint32(packet[1:]))
			if nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 112) < 50 {
				v13 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 115)
				v8 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 114)
				sub_499490(int32(*memmap.PtrInt32(0x5D4594, 1304344)), v19Buf, int32(v8), int32(v13), int8(v16), 0)
			}
		case 0x91:
			v17 := int8(nox_common_randomIntMinMax_415FF0(6, 12, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 123))
			v20 = int(dword_5d4594_1304328)
			if nox_common_randomIntMinMax_415FF0(0, 100, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 126) < 50 {
				v14 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 129)
				v9 := nox_common_randomIntMinMax_415FF0(-20, 20, internCStr("C:\\NoxPost\\src\\Client\\Draw\\drawrays.c"), 128)
				sub_499490(int32(*memmap.PtrInt32(0x5D4594, 1304340)), (*orbEndpoints)(v3), int32(v9), int32(v14), int8(v17), 0)
			}
		default:
			return result
		}
		dr := nox_xxx_spriteLoadAdd_45A360_drawable(v20, v4, v5)
		result = int32(uintptr(unsafe.Pointer(dr)))
		if dr != nil {
			bolt := (*boltData)(unsafe.Pointer(&AsDrawableP(unsafe.Pointer(dr)).Union))
			bolt.Mode = 0
			copy(bolt.Endpoints[:], packet[1:])
			v11 := *memmap.PtrUint32(0x5D4594, 1304308)
			*memmap.PtrUint32(0x5D4594, 1303540+4*uintptr(v11)) = uint32(result)
			*memmap.PtrUint32(0x5D4594, 1304308) = v11 + 1
		}
	}
	return result
}

func sub_454740() *int32 {
	wideBuf, freeWide := alloc.New([18]uint16{})
	defer freeWide()
	wide := &wideBuf[0]

	v0 := getServerSettings()
	w516 := (*nox_window)(intPtr(int32(dword_5d4594_1045516)))
	v1 := nox_xxx_wndGetChildByID_46B0C0(w516, 10136)
	v2 := nox_xxx_sysopGetPass_40A630()
	nox_go_window_call_94_278(v1, 16414, int32(uintptr(unsafe.Pointer(v2))), 0)

	if int16(binary.LittleEndian.Uint16(v0.RestrictedPingMind105[:])) != -1 {
		nox_xxx_wnd_46ABB0((*nox_window)(intPtr(int32(dword_5d4594_1045584))), 1)
		p568 := (*nox_window)(intPtr(int32(*memmap.PtrUint32(0x5D4594, 1045568))))
		p568.draw_data.field_0 |= 4
		nox_itow(int32(binary.LittleEndian.Uint16(v0.RestrictedPingMind105[:])), wide, 10)
		nox_go_window_call_94_278((*nox_window)(intPtr(int32(dword_5d4594_1045584))), 16414, int32(uintptr(unsafe.Pointer(wideBuf))), 0)
	}
	if int16(binary.LittleEndian.Uint16(v0.RestrictedPingMax107[:])) != -1 {
		nox_xxx_wnd_46ABB0((*nox_window)(intPtr(int32(dword_5d4594_1045588))), 1)
		p572 := (*nox_window)(intPtr(int32(*memmap.PtrUint32(0x5D4594, 1045572))))
		p572.draw_data.field_0 |= 4
		nox_itow(int32(binary.LittleEndian.Uint16(v0.RestrictedPingMax107[:])), wide, 10)
		nox_go_window_call_94_278((*nox_window)(intPtr(int32(dword_5d4594_1045588))), 16414, int32(uintptr(unsafe.Pointer(wideBuf))), 0)
	}
	v3 := nox_xxx_wndGetChildByID_46B0C0(w516, 10124)
	if int8(byte(v0.Flags102)) < 0 {
		v3.draw_data.field_0 |= 4
	}
	if byte(v0.Flags100)&0x20 != 0 {
		nox_xxx_wnd_46ABB0((*nox_window)(intPtr(int32(dword_5d4594_1045556))), 1)
		p524 := (*nox_window)(intPtr(int32(*memmap.PtrUint32(0x5D4594, 1045524))))
		p524.draw_data.field_0 |= 4
	}
	nox_go_window_call_94_278((*nox_window)(intPtr(int32(dword_5d4594_1045556))), 16414, int32(uintptr(unsafe.Pointer(&v0.ServerPass78[0]))), 0)
	if sub_4D6F30() != 0 {
		nox_xxx_wnd_46ABB0((*nox_window)(intPtr(int32(dword_5d4594_1045520))), 0)
	} else {
		nox_xxx_wnd_46ABB0((*nox_window)(intPtr(int32(dword_5d4594_1045520))), 1)
		if byte(v0.Flags100)&0x10 != 0 {
			(*nox_window)(intPtr(int32(dword_5d4594_1045520))).draw_data.field_0 = 4
		} else {
			v4 := nox_xxx_wndGetChildByID_46B0C0(w516, 10206)
			nox_xxx_wnd_46ABB0((*nox_window)(unsafe.Pointer(v4)), 0)
		}
	}
	v5 := nox_xxx_wndGetChildByID_46B0C0(w516, 10207)
	v5.draw_data.field_0 |= 4
	dword_5d4594_1045596 = dword_5d4594_1045528

	v6 := nox_strman_loadString_40F1D0(internCStr("WARRIOR"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\access.c"), 242)
	nox_go_window_call_94_278((*nox_window)(intPtr(int32(dword_5d4594_1045552))), 16397, int32(uintptr(unsafe.Pointer(v6))), -1)
	v7 := nox_strman_loadString_40F1D0(internCStr("WIZARD"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\access.c"), 243)
	nox_go_window_call_94_278((*nox_window)(intPtr(int32(dword_5d4594_1045552))), 16397, int32(uintptr(unsafe.Pointer(v7))), -1)
	v8 := nox_strman_loadString_40F1D0(internCStr("CONJURER"), nil, internCStr("C:\\NoxPost\\src\\client\\Gui\\ServOpts\\access.c"), 244)
	nox_go_window_call_94_278((*nox_window)(intPtr(int32(dword_5d4594_1045552))), 16397, int32(uintptr(unsafe.Pointer(v8))), -1)

	if byte(v0.Flags100)&0x10 != 0 {
		nox_window_set_hidden((*nox_window)(intPtr(int32(dword_5d4594_1045532))), 0)
		nox_window_set_hidden((*nox_window)(intPtr(int32(dword_5d4594_1045528))), 1)
	}
	v9 := byte(v0.Flags100)
	if v9 != 0 {
		v10 := 0
		v11 := (*listBoxState)((*nox_window)(intPtr(int32(dword_5d4594_1045552))).widget_data)
		arr := unsafe.Slice((*uint32)(u32Ptr(uint32(v11.Selection))), 4)
		if v9&1 != 0 {
			arr[0] = 0
			v10 = 1
			arr[1] = 0xFFFFFFFF
		}
		if byte(v0.Flags100)&2 != 0 {
			v10++
			arr[v10-1] = 1
			arr[v10] = 0xFFFFFFFF
		}
		if byte(v0.Flags100)&4 != 0 {
			arr[v10] = 2
			arr[v10+1] = 0xFFFFFFFF
		}
	}
	nox_itow(int32(v0.MaxPlayers104), wide, 10)
	nox_go_window_call_94_278((*nox_window)(intPtr(int32(*memmap.PtrInt32(0x5D4594, 1045592)))), 16414, int32(uintptr(unsafe.Pointer(wideBuf))), 0)
	for i := nox_common_playerInfoGetFirst_416EA0(); i != nil; i = nox_common_playerInfoGetNext_416EE0(i) {
		p := unsafe.Pointer(i)
		if AsPlayerP(p).PlayerInd != 31 || !noxflags.HasEngine(noxflags.EngineNoRendering) {
			sub_455920((*uint16)(unsafe.Pointer(&AsPlayerP(p).NameFinal[0])))
		}
	}
	return sub_455800()
}

func nox_xxx_gui_4AD320(a1 *nox_window) int32 {
	v1 := nox_strman_get_lang_code()
	if nox_xxx_guiFontHeightMB_43F320(nil) > 10 {
		v1 = 2
	}
	if dword_5d4594_1309812 != 0 {
		return 0
	}
	fname := (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, uintptr(173556+4*v1))))
	v3 := nox_new_window_from_file(fname, winProc_nox_xxx_windowServerOptionsGeneralProc_4AD5D0)
	dword_5d4594_1309812 = uint32(uintptr(unsafe.Pointer(v3)))
	sub_46B120(v3, a1)
	nox_xxx_wndSetDrawFn_46B340_go((*nox_window)(unsafe.Pointer(v3)), winDraw_sub_4AD570)
	v4 := nox_xxx_wndGetChildByID_46B0C0(v3, 10306)
	if noxflags.HasGame(noxflags.GameFlag(1056)) {
		nox_xxx_wnd_46ABB0((*nox_window)(unsafe.Pointer(v4)), 0)
	}
	nox_xxx_wndRetNULL_46A8A0()
	sub_4AD840()
	v9 := nox_xxx_wndGetChildByID_46B0C0(v3, 10319)
	nox_window_set_hidden(v9, 1)
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		v10 := nox_xxx_wndGetChildByID_46B0C0(v3, 10304)
		nox_xxx_wnd_46ABB0((*nox_window)(unsafe.Pointer(v10)), 0)
	}
	return int32(dword_5d4594_1309812)
}

func sub_4AD840() int32 {
	result := int32(dword_5d4594_1309812)
	if dword_5d4594_1309812 != 0 {
		w := (*nox_window)(intPtr(int32(dword_5d4594_1309812)))
		if nox_server_doPlayersAutoRespawn_40A5F0() != 0 {
			v1 := nox_xxx_wndGetChildByID_46B0C0(w, 10301)
			v1.draw_data.field_0 |= 4
			if noxflags.HasGame(noxflags.GameFlag(1024)) {
				nox_xxx_wnd_46ABB0((*nox_window)(unsafe.Pointer(v1)), 0)
			}
		}
		if nox_server_sendMotd_108752 != 0 {
			v2 := nox_xxx_wndGetChildByID_46B0C0(w, 10302)
			v2.draw_data.field_0 |= 4
		}
		if sub_4D0D70() != 0 {
			v3 := nox_xxx_wndGetChildByID_46B0C0(w, 10304)
			v3.draw_data.field_0 |= 4
		}
		if sub_409F40(2) != 0 {
			v4 := nox_xxx_wndGetChildByID_46B0C0(w, 10305)
			v4.draw_data.field_0 |= 4
		}
		if sub_409F40(0x2000) != 0 {
			v5 := nox_xxx_wndGetChildByID_46B0C0(w, 10306)
			v5.draw_data.field_0 |= 4
		}
	}
	return result
}

func sub_4A4A20(a1 int32, a2 int32, a3 *nox_window, a4 int32) int32 {
	if a2 != 16389 {
		if a2 != 16391 {
			return 0
		}
		v4 := nox_xxx_wndGetID_46B0A0(a3)
		if v4 >= 601 {
			if v4 <= 603 {
				return 1
			}
			if v4 == 610 {
				if noxflags.HasGame(noxflags.GameFlag(0x2000)) && !noxflags.HasGame(noxflags.GameFlag(4096)) {
					v5 := int32(0)
					if nox_xxx_isQuest_4D6F50() != 0 || sub_4D6F70() != 0 {
						v5 = 1
					}
					sub_4A4B70(v5)
				}
				sub_4A4970()
				nox_wnd_xxx_1307732.field_13 = (*[0]byte)(unsafe.Pointer(guiAnimFuncShowSelColor))
			}
		}
		nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
		return 1
	}
	v7 := nox_xxx_wndGetID_46B0A0(a3)
	if v7 >= 601 && v7 <= 603 {
		nox_xxx_wnd_46ABB0((*nox_window)(intPtr(int32(*memmap.PtrInt32(0x5D4594, 1307728)))), 1)
		v8 := nox_xxx_wndGetChildByID_46B0C0((*nox_window)(intPtr(int32(dword_5d4594_1307736))), 605)
		cls := uint8(v7 - 89)
		(*server.PlayerInfo)(intPtr(int32(dword_5d4594_1307724))).SetPlayerClass(player.Class(cls))
		key := (*int8)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, 170208+4*uintptr(cls))))
		v9 := nox_strman_loadString_40F1D0(key, nil, internCStr("C:\\NoxPost\\src\\client\\shell\\SelClass.c"), 279)
		nox_go_window_call_94_278(v8, 16385, int32(uintptr(unsafe.Pointer(v9))), 0)
		*memmap.PtrUint32(0x5D4594, 1307740) = uint32(v7)
	}
	nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
	return 1
}

type spellRow278 struct {
	Slots [5]byte
}

func sub_4A4B70(a1 int32) unsafe.Pointer {
	info := (*server.PlayerInfo)(intPtr(int32(dword_5d4594_1307724)))
	cls := uint32(info.PlayerClass())
	result := unsafe.Pointer(uintptr(cls))
	rows := (*spellRow278)(*(*unsafe.Pointer)(memmap.PtrOff(0x587000, 170156+4*uintptr(cls))))
	if rows.Slots[0] != 0 {
		v1 := uint8(0)
		for {
			v1++
			result = unsafe.Pointer(uintptr(v1)) //pointeraudit:ignore The native result carries the class row index.
			if unsafe.Slice(rows, int(v1)+1)[v1].Slots[0] == 0 {
				break
			}
		}
		if v1 != 0 {
			v9 := uint8(nox_common_randomIntMinMax_415FF0(0, int(v1)-1, internCStr("C:\\NoxPost\\src\\client\\shell\\SelClass.c"), 195))
			row := &unsafe.Slice(rows, int(v9)+1)[v9]
			if info.PlayerClass() != 0 {
				for v10 := 0; v10 < 5; v10++ {
					nox_xxx_clientUpdateButtonRow_45E110(int32(v10))
					for v6 := 0; v6 < 5; v6++ {
						if a1 == 1 {
							nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(2)), 0, int32(v6))
						} else {
							nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(2)), int32(row.Slots[v6]), int32(v6))
						}
					}
				}
				result = unsafe.Pointer(uintptr(nox_xxx_clientUpdateButtonRow_45E110(0)))
			} else {
				nox_xxx_clientUpdateButtonRow_45E110(0)
				for v4 := 0; v4 < 5; v4++ {
					if a1 == 1 {
						result = unsafe.Pointer(nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(3)), 0, int32(v4)))
					} else {
						result = unsafe.Pointer(nox_xxx_book_45DBE0(unsafe.Pointer(uintptr(3)), int32(row.Slots[v4]), int32(v4)))
					}
				}
			}
		}
	}
	return result
}

func nox_xxx_dieArmor_54E170_obj_die(a1 int32) {
	p1 := intPtr(a1)
	v2 := 0
	if nox_strman_get_lang_code() == 0 || nox_strman_get_lang_code() == 1 {
		v3 := nox_xxx_equipClothFindDefByTT_413270(int32(AsObjectP(p1).TypeInd))
		if v3 != nil {
			s := (*uint16)(unsafe.Pointer((*server.Modifier)(v3).Desc8))
			n := int(nox_wcslen(s))
			v4 := unsafe.Slice((*uint16)(unsafe.Pointer(s)), n)[n-1]
			if v4 == 83 || v4 == 115 {
				v2 = 1
			}
		}
	}
	v5 := int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p1).InvHolder))))
	var v10 *float2
	if v5 != 0 {
		v10 = (*float2)(unsafe.Pointer(&AsObjectP(intPtr(v5)).PosVec))
	} else {
		v10 = (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))
	}
	v6 := AsObjectP(p1).Material
	var v7 *uint16
	var v8 int32
	if v6&0x10 != 0 {
		if v2 != 0 {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieMetalPlural"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1536)
		} else {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieMetal"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1538)
		}
		v8 = 806
	} else if v6&8 != 0 {
		if v2 != 0 {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieWoodPlural"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1547)
		} else {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieWood"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1549)
		}
		v8 = 812
	} else if v6&4 != 0 {
		if v2 != 0 {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieHidePlural"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1558)
		} else {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieHide"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1560)
		}
		v8 = 809
	} else if v6&2 != 0 {
		if v2 != 0 {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieClothPlural"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1569)
		} else {
			v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieCloth"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1571)
		}
		v8 = 815
	} else {
		v8 = int32(uintptr(unsafe.Pointer(v10)))
		v7 = nox_strman_loadString_40F1D0(internCStr("ArmorDieGeneric"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1579)
	}
	v9 := nox_xxx_itemGetName_4E77E0_obj_util(a1)
	nox_go_netSendLineMessage_278_p(v5, v7, unsafe.Pointer(v9))
	nox_xxx_audCreate_501A30(v8, v10, 0, 0)
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

func nox_xxx_dieWeapon_54E370_obj_die(a1 int32) {
	p1 := intPtr(a1)
	v1 := int32(uint32(uintptr(unsafe.Pointer(AsObjectP(p1).InvHolder))))
	var v2 *float2
	if v1 != 0 {
		v2 = (*float2)(unsafe.Pointer(&AsObjectP(intPtr(v1)).PosVec))
	} else {
		v2 = (*float2)(unsafe.Pointer(&AsObjectP(p1).PosVec))
	}
	v3 := AsObjectP(p1).Material
	if v3&0x10 != 0 {
		v7 := nox_xxx_itemGetName_4E77E0_obj_util(a1)
		v4 := nox_strman_loadString_40F1D0(internCStr("WeaponDieMetal"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1626)
		nox_go_netSendLineMessage_278_p(v1, v4, unsafe.Pointer(v7))
		nox_xxx_audCreate_501A30(818, v2, 0, 0)
		nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
		return
	}
	if v3&8 != 0 {
		v8 := nox_xxx_itemGetName_4E77E0_obj_util(a1)
		v5 := nox_strman_loadString_40F1D0(internCStr("WeaponDieWood"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1633)
		nox_go_netSendLineMessage_278_p(v1, v5, unsafe.Pointer(v8))
		nox_xxx_audCreate_501A30(819, v2, 0, 0)
	} else {
		v9 := sub_415B60((*nox_object_t)(p1))
		v6 := nox_strman_loadString_40F1D0(internCStr("WeaponDieGeneric"), nil, internCStr("C:\\NoxPost\\src\\Server\\Object\\die\\Die.c"), 1640)
		nox_go_netSendLineMessage_278_p(v1, v6, unsafe.Pointer(v9))
	}
	nox_xxx_delayedDeleteObject_4E5CC0((*nox_object_t)(p1))
}

func nox_thing_animate_draw(a1 *nox_draw_viewport_t, dr *nox_drawable) int32 {
	v2 := (*nox_thing_animate_draw_t)(dr.field_76)
	var v3 int32
	switch v2.kind {
	case 0:
		v3 = int32((gameFrame() - uint32(dr.field_79)) / (uint32(v2.frame_dur) + 1))
		v7 := int32(v2.count)
		if v3 >= v7 {
			v3 = v7 - 1
		}
	case 1:
		v3 = int32((gameFrame() - uint32(dr.field_79)) / (uint32(v2.frame_dur) + 1))
		if v3 >= int32(v2.count) {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
			return 0
		}
	case 2:
		if dr.flags30&0x1000000 != 0 {
			v3 = int32((gameFrame() + uint32(dr.field_32)) / (uint32(v2.frame_dur) + 1))
			v4 := int32(v2.count)
			if v3 >= v4 {
				v3 %= v4
			}
		} else if dr.flags28&0x10000000 != 0 {
			if noxflags.HasGame(noxflags.GameFlag(32)) {
				v3 = int32((gameFrame() + uint32(dr.field_32)) / (uint32(v2.frame_dur) + 1))
				v4 := int32(v2.count)
				if v3 >= v4 {
					v3 %= v4
				}
			} else {
				return 1
			}
		} else {
			v3 = 0
		}
	case 3:
		v6 := 2 * int32(v2.count)
		nox_client_drawEnableAlpha_434560(1)
		v3 = int32((gameFrame() - uint32(dr.field_79)) / (uint32(v2.frame_dur) + 1))
		if v3 >= v6 {
			nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
			return 0
		}
		nox_client_drawSetAlpha_434580(uint8(int8(-56 - 200*v3/v6)))
		v4 := int32(v2.count)
		if v3 >= v4 {
			v3 %= v4
		}
	case 4:
		v3 = int32(nox_common_randomIntMinMax_415FF0(0, int(v2.count)-1, internCStr("C:\\NoxPost\\src\\Client\\Draw\\animdraw.c"), 24))
	case 5:
		v3 = int32(dr.field_77)
	default:
		return 1
	}
	img := unsafe.Slice((*unsafe.Pointer)(unsafe.Pointer(v2.images)), int(v3)+1)[v3]
	nox_xxx_drawObject_4C4770_draw(a1, dr, img)
	if v2.kind == 3 {
		nox_client_drawEnableAlpha_434560(0)
	}
	return 1
}

func nox_things_animate_state_draw_parse(obj *nox_thing, f *nox_memfile, attrValue *int8) bool {
	data := nativeAlloc[client.AnimateStateDrawData]()
	if data == nil {
		return false
	}
	data.Size = uint32(unsafe.Sizeof(*data))
	defer func() {
		if data != nil {
			for _, state := range data.States {
				alloc.FreePinned(unsafe.Pointer(state.Frames[0]))
			}
			alloc.FreePinned(unsafe.Pointer(data))
		}
	}()
	for {
		cmd := nox_memfile_read_u32(f)
		if cmd == 0x454E4420 {
			break
		}
		params := nox_memfile_read_u32(f)
		if params&0xE == 0 {
			return false
		}
		n := nox_memfile_read_u8(f)
		nox_memfile_skip(f, int32(n))
		n = nox_memfile_read_u8(f)
		nox_memfile_skip(f, int32(n))

		var offsetIdx uint32
		if params&2 != 0 {
			offsetIdx = 0
		} else if params&4 != 0 {
			offsetIdx = 1
		} else if params&8 != 0 {
			offsetIdx = 2
		}
		state := &data.States[offsetIdx]
		alloc.FreePinned(unsafe.Pointer(state.Frames[0]))
		state.Frames[0] = nil
		v9 := int32(uintptr(unsafe.Pointer(state)))
		if nox_xxx_loadVectorAnimated_44B8B0((*client.AnimationVector)(intPtr(v9)), f) == 0 {
			return false
		}
		if sub_44BE90((*client.AnimationVector)(intPtr(v9)), f) == 0 {
			return false
		}
	}
	obj.field_54 = 2
	obj.draw_func = (*[0]byte)(unsafe.Pointer(drawFuncAnimateState))
	obj.field_5c = unsafe.Pointer(data)
	data = nil
	return true
}

func nox_go_sprintf_278_ss(dst *int8, s1 *int8, s2 *int8) int32 {
	return int32(noxSprintfG(unsafe.Pointer(dst), "%s = %s", s1, s2))
}

func nox_go_swprintf_278_S(dst *uint16, s *int8) int32 {
	return int32(noxSwprintfG(unsafe.Pointer(dst), "%S", s))
}

func nox_go_swprintf_278_xy(dst *uint16, x int32, y int32) int32 {
	return int32(noxSwprintfG(unsafe.Pointer(dst), "X:%d\tY:%d", x, y))
}

func nox_go_swprintf_278_iv(dst *uint16, fmt *uint16, a1 int32, a2 unsafe.Pointer) int32 {
	return int32(noxSwprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a1, a2))
}

func nox_go_swprintf_278_presskey(dst *uint16, s1 *uint16, s2 int32) int32 {
	return int32(noxSwprintfG(unsafe.Pointer(dst), "%s\n'%s'", s1, s2))
}

func nox_go_netSendLineMessage_278_p(a1 int32, fmt *uint16, p unsafe.Pointer) int32 {
	return int32(nox_xxx_netSendLineMessage_4D9EB0(unsafe.Pointer(uintptr(a1)), fmt, p))
}
