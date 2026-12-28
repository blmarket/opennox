package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func sub_476AE0(vp *nox_draw_viewport_t, dr *nox_drawable) unsafe.Pointer {
	d := asDrawable(dr)
	var img *nox_video_bag_image_t
	if d.DrawFuncPtr == cptr_nox_thing_static_draw {
		if d.ObjClass&0x40000 != 0 && d.ObjFlags&0x1000000 == 0 {
			return d.DrawFuncPtr
		}
		img = (*nox_thing_static_draw_t)(d.DrawData).img
	} else {
		data := (*nox_thing_static_random_draw_t)(d.DrawData)
		if d.AnimFrameSlave >= uint32(data.count) {
			return nil
		}
		img = unsafe.Slice(data.images, data.count)[d.AnimFrameSlave]
	}
	pix := asImage(img).Pixdata()
	if len(pix) < 17 {
		return nil
	}
	v5, v6, x, y := spriteGeometry(pix)
	v7 := x + int32(d.PosVec.X) - int32(byte(d.Field_0))
	resY := y + int32(d.PosVec.Y) - int32(int16(d.ZVal2)) - int32(int16(d.ZVal)) - int32(byte(d.Field_0>>8))
	if v7 < int32(dword_5d4594_3798820) || v7+v5 >= int32(dword_5d4594_3798820)+int32(dword_5d4594_3798800) ||
		resY < int32(dword_5d4594_3798824) || resY+v6 >= int32(dword_5d4594_3798824)+int32(dword_5d4594_3798808) {
		d.Field_86 = 0
		return unsafe.Pointer(uintptr(uint32(resY))) //pointeraudit:ignore The C return type carries a screen coordinate.
	}
	v10 := int32(nox_xxx_waypointCounterMB_587000_154948)
	if v10 <= 0 {
		d.Field_86 = 0
		v10 = int32(nox_xxx_waypointCounterMB_587000_154948)
	}
	if v10-int32(d.Field_86) <= 1 && v10 > 0 {
		d.Field_86 = uint32(v10)
		return unsafe.Pointer(uintptr(uint32(resY))) //pointeraudit:ignore The C return type carries a screen coordinate.
	}
	pitch := int(dword_5d4594_3798804)
	row := int(resY) + int(dword_5d4594_3798840) - int(dword_5d4594_3798824)
	col := int(v7) + int(dword_5d4594_3798836) - int(dword_5d4594_3798820)
	currentTilePixels().drawRuns(pix[17:], row*pitch+2*col, pitch, int(v5), int(v6))
	if v6 == 0 {
		return unsafe.Pointer(uintptr(^uint32(0)))
	}
	return nil
}

func currentTilePixels() tilePixels {
	base := nox_video_tileBuf_ptr_3798796
	size := nox_video_tileBuf_end_3798844 - uintptr(base)
	return unsafe.Slice((*byte)(base), size)
}

func sub_476E20() *uint32 {
	for v0 := uintptr(0); v0 < 32; v0 += 4 {
		name := *(**int8)(memmap.PtrOff(0x587000, 151272+v0))
		v1 := nox_xxx_gLoadImg_42F970(name)
		*memmap.PtrUint32(0x5D4594, 1096564+v0) = uint32(uintptr(unsafe.Pointer(v1)))
		if v1 == nil {
			return nil
		}
	}
	v2 := nox_window_new(nil, 64, (nox_win_width-100)/2, (nox_win_height-100)/2, 1, 1, nil)
	nox_window_set_all_funcs(v2, nil, (*[0]byte)(cptr_sub_476E90), nil)
	return (*uint32)(unsafe.Pointer(v2))
}

func nox_xxx_clientOnCursorHover_477050(arg0 int32, a2 int32) {
	if *memmap.PtrUint32(0x5D4594, 1096648) == 0 {
		s, freeS := alloc.CString("Polyp")
		*memmap.PtrUint32(0x5D4594, 1096648) = thingTypeIndByIDC((*int8)(unsafe.Pointer(s)))
		freeS()
	}
	v2 := AsDrawableP(intPtr(arg0))
	if uint32(arg0) == *memmap.PtrUint32(0x852978, 8) {
		return
	}
	v3 := v2.ObjFlags
	if (v3&0x8000) != 0 || (bool(nox_client_drawable_testBuff_4356C0((*nox_drawable)(unsafe.Pointer(v2)), 0)) &&
		!bool(nox_client_drawable_testBuff_4356C0((*nox_drawable)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x852978, 8)))), 21))) {
		return
	}
	v4 := v2.ObjClass
	if (v4&2) != 0 && (v2.ObjSubClass&0x4000) != 0 {
		return
	}
	if (v4&0x80400206) == 0 && v2.TypeIDVal != *memmap.PtrUint32(0x5D4594, 1096648) {
		return
	}
	if nox_xxx_client_4984B0_drawable((*nox_drawable)(unsafe.Pointer(v2))) == 0 {
		return
	}
	if (v2.ObjClass & 4) != 0 {
		v6 := nox_common_playerInfoGetByID_417040(int(v2.NetCode32))
		if v6 == nil || (asPlayerS(v6).Field3680&1) != 0 {
			return
		}
	}
	v7 := v2.ObjClass
	if ((v7&0x400000) != 0 && (v2.ObjSubClass&0x80) == 0) || ((v7&2) != 0 && v2.AnimInd == 10) {
		return
	}
	v23 := float32(float64(int32(v2.PosVec.Y)) - float64(v2.ZSizeMax) - float64(int16(v2.ZVal)))
	v29 := int32(nox_float2int(float32(v23)))
	v24 := float32(float64(int32(v2.PosVec.Y)) - float64(v2.ZSizeMin) - float64(int16(v2.ZVal)))
	v8i := int32(nox_float2int(float32(v24)))
	p2 := (*int2)(intPtr(a2))
	hit := false
	var v15i, v16i int32
	if v2.Shape.Kind == 2 {
		rad := v2.Shape.Circle.R
		radSq := int32(nox_float2int(float32(rad * rad)))
		v17 := int32(nox_float2int(float32(rad)))
		v18 := int32(v2.PosVec.X)
		v19 := v18 - v17
		v20 := v18 + v17
		v21 := int32(p2.field_4)
		if v21 <= v8i {
			v8i = v29
			if v21 >= v29 {
				mx := int32(p2.field_0)
				if mx <= v19 || mx >= v20 {
					return
				}
				hit = true
			}
		}
		if !hit {
			dx := int32(p2.field_0) - v18
			dy := v21 - v8i
			v15i = radSq
			v16i = dx*dx + dy*dy
		}
	} else {
		if v2.Shape.Kind != 3 {
			return
		}
		var a1f, a3f float2
		a1f.field_0 = float32(float64(int32(v2.PosVec.X)))
		a1f.field_4 = float32(float64(v8i))
		a3f.field_0 = float32(float64(int32(p2.field_0)))
		a3f.field_4 = float32(float64(int32(p2.field_4)))
		if nox_xxx_map_57B850(&a1f, (*float32)(unsafe.Pointer(&v2.Shape)), &a3f) != 0 {
			hit = true
		} else {
			a1f.field_4 = float32(float64(v29))
			if nox_xxx_map_57B850(&a1f, (*float32)(unsafe.Pointer(&v2.Shape)), &a3f) != 0 {
				hit = true
			} else {
				v9 := int32(v2.PosVec.X) + int32(nox_float2int(float32(v2.Shape.Box.LeftBottom2)))
				v10 := v29 + int32(nox_float2int(float32(v2.Shape.Box.LeftTop2)))
				v11 := v8i + int32(nox_float2int(float32(v2.Shape.Box.LeftTop2)))
				mx := int32(p2.field_0)
				my := int32(p2.field_4)
				if uint32(mx) > uint32(v9) && mx < int32(v2.PosVec.X) && uint32(my) > uint32(v10) && my < v11 {
					hit = true
				} else {
					v13 := int32(v2.PosVec.X) + int32(nox_float2int(float32(v2.Shape.Box.RightTop)))
					v14 := v29 + int32(nox_float2int(float32(v2.Shape.Box.RightBottom)))
					v15i = v8i + int32(nox_float2int(float32(v2.Shape.Box.RightBottom)))
					if mx < int32(v2.PosVec.X) || mx >= v13 || my <= v14 {
						return
					}
					v16i = my
				}
			}
		}
	}
	if !hit && v16i >= v15i {
		return
	}
	v26 := float32(float64(int16(v2.ZVal)) + float64(int32(v2.PosVec.Y)) + float64(v2.ZSizeMin))
	v22 := int32(nox_float2int(float32(v26)))
	if v22 > *memmap.PtrInt32(0x5D4594, 1096628) {
		*memmap.PtrUint32(0x5D4594, 1096628) = uint32(v22)
		dword_5d4594_1096640 = unsafe.Pointer(v2)
	}
	if uint32(arg0) != *memmap.PtrUint32(0x852978, 8) && v22 > int32(dword_5d4594_1096636) && nox_xxx_client_57B400(arg0) != 0 {
		if dword_8531A0_2576 != 0 && AsPlayerP(unsafe.Pointer(uintptr(dword_8531A0_2576))).PlayerClass() == 1 &&
			v2.TypeIDVal == *memmap.PtrUint32(0x5D4594, 1096632) {
			if nox_client_spriteUnderCursorXxx_1096644 == nil {
				nox_client_spriteUnderCursorXxx_1096644 = unsafe.Pointer(v2)
				dword_5d4594_1096636 = 0
			}
		} else {
			dword_5d4594_1096636 = uint32(v22)
			nox_client_spriteUnderCursorXxx_1096644 = unsafe.Pointer(v2)
		}
	}
}

func nox_xxx_cursorSetTooltip_4776B0(a1 *uint16) {
	dst := (*uint16)(memmap.PtrOff(0x5D4594, 1096676))
	if a1 != nil {
		if int32(nox_wcslen(a1)) >= 256 {
			nox_wcsncpy(dst, a1, 0xFF)
			*memmap.PtrUint16(0x5D4594, 1097186) = 0
		} else {
			nox_wcscpy(dst, a1)
		}
	} else {
		*memmap.PtrUint16(0x5D4594, 1096676) = 0
	}
}

func sub_478110() int32 {
	*memmap.PtrUint32(0x5D4594, 1098500) = uint32(nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1098504) = uint32(nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1098524) = uint32(nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1098492) = 0
	*memmap.PtrUint32(0x5D4594, 1098496) = 0
	*memmap.PtrUint32(0x5D4594, 1098528) = uint32(nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1098508) = 0
	*memmap.PtrUint32(0x5D4594, 1098512) = 0
	s1, free1 := alloc.CString("Shop.wnd")
	v0 := nox_new_window_from_file((*int8)(unsafe.Pointer(s1)), cptr_sub_478480)
	free1()
	dword_5d4594_1098576 = uint32(uintptr(unsafe.Pointer(v0)))
	if v0 == nil {
		return 0
	}
	nox_window_set_all_funcs(v0, (*[0]byte)(cptr_sub_478650), (*[0]byte)(cptr_sub_478970), nil)
	v2 := nox_xxx_wndGetChildByID_46B0C0(v0, 3806)
	nox_gui_winSetFunc96_46B070(v2, cptr_sub_478E50)
	for r := uintptr(0); r < 10; r++ {
		for c := uintptr(0); c < 6; c++ {
			*memmap.PtrUint32(0x5D4594, 1098636+140*r+1400*c) = 0
		}
	}
	sub_478F10()
	var v7, v8 int32
	nox_window_get_size(v0, &v8, &v7)
	nox_window_setPos_46A9B0(v0, int(nox_win_width-v8), int(nox_win_height-v7))
	nox_window_set_hidden(v0, 1)
	nox_xxx_wnd_46ABB0(v0, 0)
	loadImg := func(name string, off uintptr) {
		s, freeS := alloc.CString(name)
		*memmap.PtrUint32(0x5D4594, off) = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970((*int8)(unsafe.Pointer(s))))))
		freeS()
	}
	loadImg("ShopBase", 1098400)
	loadImg("ShopTradeMode", 1098404)
	loadImg("ShopIdentifyMode", 1098408)
	loadImg("ShopRepairMode", 1098412)
	loadImg("ShopRepairMode", 1098416)
	loadImg("ShopExitMode", 1098420)
	loadImg("ShopInventoryBar1", 1098424)
	loadImg("ShopInventoryBar2", 1098428)
	loadImg("ShopInventorySlider", 1098432)
	loadImg("ShopInventorySliderSelected", 1098436)
	loadImg("ShopInventoryUp", 1098448)
	loadImg("ShopInventoryUpSelected", 1098452)
	loadImg("ShopInventorydown", 1098440)
	loadImg("ShopInventorydownSelected", 1098444)
	sB, freeSB := alloc.CString("ShopTextBorder")
	dword_5d4594_1098456 = uint32(uintptr(unsafe.Pointer(nox_xxx_gLoadImg_42F970((*int8)(unsafe.Pointer(sB))))))
	freeSB()
	loadImg("ShopkeeperPic", 1098460)
	loadImg("ShopkeeperWarriorPic", 1098464)
	loadImg("ShopkeeperConjurerPic", 1098468)
	loadImg("ShopkeeperWizardPic", 1098472)
	loadImg("ShopkeeperLandOfTheDeadPic", 1098476)
	loadImg("ShopkeeperMagicShopPic", 1098480)

	sl := nox_xxx_wndGetChildByID_46B0C0(v0, 3807)
	dword_5d4594_1098580 = uint32(uintptr(unsafe.Pointer(sl)))
	*memmap.PtrUint32(0x5D4594, 1098584) = uint32(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(v0, 3808))))
	*memmap.PtrUint32(0x5D4594, 1098588) = uint32(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(v0, 3809))))
	v6 := nox_xxx_wndGetChildByID_46B0C0(v0, 3806)
	nox_client_wndGetPosition_46AA60(v6, (*uint32)(memmap.PtrOff(0x5D4594, 1098380)), (*uint32)(memmap.PtrOff(0x5D4594, 1098384)))
	nox_window_get_size(v6, (*int32)(memmap.PtrOff(0x5D4594, 1098388)), (*int32)(memmap.PtrOff(0x5D4594, 1098392)))
	*memmap.PtrUint32(0x5D4594, 1098388) += *memmap.PtrUint32(0x5D4594, 1098380)
	*memmap.PtrUint32(0x5D4594, 1098392) += *memmap.PtrUint32(0x5D4594, 1098384)
	sl.field_100.width = 16
	sl.field_100.height = 12
	nox_xxx_wndSetOffsetMB_46AE40(int32(uintptr(unsafe.Pointer(sl.field_100))), 0, -15)
	sub_4B5700(sl, nil, nil,
		unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098432))),
		unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098436))),
		unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098436))))
	dword_5d4594_1098592 = (*nox_slider_data)(sl.widget_data).max
	return 1
}

func sub_478480(a1 int32, a2 int32, a3 *int32, a4 int32) int32 {
	if a2 != 16391 {
		if a2 == 16393 {
			dword_5d4594_1107036 = dword_5d4594_1098592 - uint32(a4)
		}
		return 0
	}
	if sub_45D9B0() != 0 {
		return 0
	}
	v5 := nox_xxx_wndGetID_46B0A0((*nox_window)(unsafe.Pointer(a3)))
	nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch v5 {
	case 3801:
		if dword_5d4594_1098624 != 0 {
			sub_478040()
		}
	case 3802:
		if dword_5d4594_1098624 != 0 {
			if dword_5d4594_1098628 == 4 {
				sub_467680()
			}
			nox_client_setCursorType_477610(12)
			dword_5d4594_1098628 = 3
			if sub_467C80() == 0 {
				sub_467BB0()
			}
		}
	case 3803:
		if dword_5d4594_1098624 != 0 {
			sub_467650()
			dword_5d4594_1098628 = 4
		}
	case 3804:
		if dword_5d4594_1098624 != 0 {
			if dword_5d4594_1098628 == 4 {
				sub_467680()
			}
			nox_client_setCursorType_477610(11)
			dword_5d4594_1098628 = 2
		}
	case 3808:
		cur := int32(dword_5d4594_1107036)
		var v8 int32
		if cur-50 >= 0 {
			v8 = cur - 50 - (cur-50)%50
		}
		dword_5d4594_1107036 = uint32(v8)
		g314_wnd_call94(int32(dword_5d4594_1098580), 16394, int32(int32(dword_5d4594_1098592)-v8), 0)
	case 3809:
		cur := int32(dword_5d4594_1107036)
		mx := int32(dword_5d4594_1098592)
		var v7 int32
		if cur+50 <= mx {
			v7 = cur + 50 - (cur+50)%50
		} else {
			v7 = mx
		}
		dword_5d4594_1107036 = uint32(v7)
		g314_wnd_call94(int32(dword_5d4594_1098580), 16394, int32(mx-v7), 0)
	}
	return 0
}

func sub_478650(a1 int32, a2 int32, a3 uint32) int32 {
	var v5 int2
	v5.field_0 = int32(uint16(a3))
	v5.field_4 = int32(a3 >> 16)
	if sub_45D9B0() == 0 {
		switch a2 {
		case 5:
			if nox_xxx_pointInRect_4281F0(&v5, (*int4)(memmap.PtrOff(0x5D4594, 1098380))) != 0 {
				if dword_5d4594_1098628 == 2 {
					sub_478730(&v5.field_0)
				}
			}
		case 19:
			if dword_5d4594_1098628 == 2 {
				g314_wnd_call94(int32(dword_5d4594_1098576), 16391, int32(*memmap.PtrInt32(0x5D4594, 1098584)), 0)
				return 1
			}
		case 20:
			if dword_5d4594_1098628 == 2 {
				g314_wnd_call94(int32(dword_5d4594_1098576), 16391, int32(*memmap.PtrInt32(0x5D4594, 1098588)), 0)
				return 1
			}
		default:
			return 0
		}
	}
	return 1
}

func sub_478850(a1 int32, a2 int16, a3 int32, a4 int32) {
	if a4 != 0 {
		if a4 == 1 {
			nox_client_tradeXxxBuyAccept_478880(a3, a2)
		} else {
			sub_4788F0(a3, a4)
		}
	}
}

func sub_478970() int32 {
	var a1 int2
	a1.field_0 = nox_win_width - NOX_DEFAULT_WIDTH
	a1.field_4 = nox_win_height - NOX_DEFAULT_HEIGHT
	nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098400)))), int(a1.field_0), int(a1.field_4))
	switch dword_5d4594_1098628 {
	case 2:
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098404)))), int(a1.field_0), int(a1.field_4))
		sub_478C80()
	case 3:
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098408)))), int(a1.field_0), int(a1.field_4))
		sub_478B10(&a1)
	case 1:
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098412)))), int(a1.field_0), int(a1.field_4))
		sub_478A70(&a1)
	case 4:
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098416)))), int(a1.field_0), int(a1.field_4))
		sub_478BC0(&a1.field_0)
	}
	return 1
}

func sub_478A70(a1 *int2) int32 {
	v1 := nox_xxx_wndGetChildByID_46B0C0((*nox_window)(unsafe.Pointer(uintptr(dword_5d4594_1098576))), 3806)
	var v5, v6 uint32
	var v4, v3 int32
	nox_client_wndGetPosition_46AA60(v1, &v5, &v6)
	nox_window_get_size(v1, &v4, &v3)
	nox_xxx_drawSetTextColor_434390(int(nox_color_white_2523948))
	nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(uintptr(dword_5d4594_1098456))), int(a1.field_0), int(a1.field_4))
	if dword_5d4594_1098604 != 0 {
		return int32(nox_xxx_drawStringWrap_43FAF0(nil, (*uint16)(unsafe.Pointer(uintptr(dword_5d4594_1098604))), int(int32(v5)+8), int(int32(v6)+8), int(v4-16), int(v3-16)))
	}
	return 0
}

func sub_478C80() int32 {
	v8 := uint32(sub_4674A0())
	nox_xxx_wndDraw_49F7F0()
	x0 := *memmap.PtrInt32(0x5D4594, 1098380)
	y0 := *memmap.PtrInt32(0x5D4594, 1098384)
	x1 := *memmap.PtrInt32(0x5D4594, 1098388)
	y1 := *memmap.PtrInt32(0x5D4594, 1098392)
	nox_client_copyRect_49F6F0(int32(x0), int32(y0), int32(x1-x0), int32(y1-y0))
	v1 := y0 - int32(dword_5d4594_1107036)
	v9 := int32(nox_xxx_guiFontHeightMB_43F320(nil))
	var v11 [32]uint16
	for v6 := uintptr(0); v6 < 10; v6++ {
		if v1 > y0-50 {
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1098424+4*(v6%2))))), int(x0), int(v1))
			v3 := x0 + 5
			for col := uintptr(0); col < 6; col++ {
				slot := uintptr(1098640) + 140*v6 + 1400*col
				cnt := *memmap.PtrUint32(0x5D4594, slot)
				if cnt != 0 {
					dr := *memmap.PtrUint32(0x5D4594, slot-4)
					AsDrawableP(unsafe.Pointer(uintptr(dr))).PosVec.X = int(v3) + 20
					AsDrawableP(unsafe.Pointer(uintptr(dr))).PosVec.Y = int(v1) + 25
					g314_draw_dr300(memmap.PtrOff(0x5D4594, 1098492), uint32(dr))
					price := *memmap.PtrUint32(0x5D4594, slot+132)
					if v8 < price {
						nox_client_drawRectFilledAlpha_49CF10(int(v3-5), int(v1), 50, 50)
					}
					if cnt > 1 {
						g314_swprintf_d(&v11[0], int32(cnt))
						nox_xxx_drawSetTextColor_434390(int(nox_color_white_2523948))
						nox_xxx_drawStringWrap_43FAF0(nil, &v11[0], int(v3), int(v1+5), 320, 0)
					}
					g314_swprintf_d(&v11[0], int32(price))
					nox_xxx_drawSetTextColor_434390(int(nox_color_yellow_2589772))
					nox_xxx_drawStringWrap_43FAF0(nil, &v11[0], int(v3), int(v1-v9+45), 320, 0)
				}
				v3 += 50
			}
		}
		v1 += 50
		if v1 >= y1 {
			break
		}
	}
	return sub_49F860()
}

func sub_478E50(a1 int32, a2 int32, a3 uint32) int32 {
	if dword_5d4594_1098628 == 2 {
		v3 := int32(uint32(uint16(a3))-*memmap.PtrUint32(0x5D4594, 1098380)) / 50
		v4 := int32((uint32(a3)>>16)-*memmap.PtrUint32(0x5D4594, 1098384)+uint32(dword_5d4594_1107036)) / 50
		if v3 >= 6 {
			v3 = 5
		}
		if v4 >= 10 {
			v4 = 9
		}
		v5 := uintptr(35 * (v4 + 10*v3))
		if *memmap.PtrUint32(0x5D4594, 1098640+4*v5) != 0 {
			dr := uintptr(*memmap.PtrUint32(0x5D4594, 1098636+4*v5))
			AsDrawableP(unsafe.Pointer(dr)).NetCode32 = *memmap.PtrUint32(0x5D4594, 1098636+4*v5+8)
			v7 := nox_xxx_clientAskInfoMb_4BF050((*nox_drawable)(unsafe.Pointer(dr)))
			nox_xxx_cursorSetTooltip_4776B0(v7)
		}
	}
	return 1
}

func sub_479280() {
	if dword_5d4594_1098624 != 0 {
		sub_467680()
		dword_5d4594_1098624 = 0
		dword_5d4594_1098628 = 0
		sub_478F10()
		sub_44D8F0()
		w := (*nox_window)(unsafe.Pointer(uintptr(dword_5d4594_1098576)))
		nox_window_set_hidden(w, 1)
		nox_xxx_wnd_46ABB0(w, 0)
		sub_467C10()
		nox_client_setCursorType_477610(0)
		if nox_client_getRenderGUI() == 0 && *memmap.PtrUint32(0x5D4594, 1098612) == 1 {
			nox_client_setRenderGUI(1)
		}
	}
}

func sub_4799A0() int32 {
	*memmap.PtrUint32(0x5D4594, 1107052) = nox_color_rgb_4344A0(240, 128, 64)
	s1, free1 := alloc.CString("Dialog.wnd")
	w := nox_new_window_from_file((*int8)(unsafe.Pointer(s1)), cptr_nox_xxx_guiDialog_479B00)
	free1()
	dword_5d4594_1123524 = unsafe.Pointer(w)
	if w == nil {
		return 0
	}
	nox_xxx_wndSetWindowProc_46B300(int32(uintptr(dword_5d4594_1123524)), (*[0]byte)(cptr_sub_479BE0))
	nox_xxx_wndSetDrawFn_46B340(int32(uintptr(dword_5d4594_1123524)), (*[0]byte)(cptr_sub_479CB0))
	nox_gui_winSetFunc96_46B070(w, cptr_sub_479D00)
	v1 := nox_xxx_wndGetChildByID_46B0C0(w, 3904)
	v2 := nox_xxx_wndGetChildByID_46B0C0(w, 3903)
	v10 := nox_xxx_wndGetChildByID_46B0C0(w, 3902)
	v3 := nox_xxx_wndGetChildByID_46B0C0(w, 3901)
	v4 := int32(uintptr(unsafe.Pointer(v3)))
	v5 := (*listBoxState)(v3.widget_data)
	sl, freeSl := alloc.CString("UISliderLit")
	sn, freeSn := alloc.CString("UISlider")
	v9 := nox_xxx_gLoadImg_42F970((*int8)(unsafe.Pointer(sl)))
	v8 := nox_xxx_gLoadImg_42F970((*int8)(unsafe.Pointer(sl)))
	v6 := nox_xxx_gLoadImg_42F970((*int8)(unsafe.Pointer(sn)))
	freeSl()
	freeSn()
	sub_4B5700(v1, nil, nil, unsafe.Pointer(v6), unsafe.Pointer(v8), unsafe.Pointer(v9))
	nox_xxx_wnd_46B280(int32(uintptr(unsafe.Pointer(v1))), v4)
	nox_xxx_wnd_46B280(int32(uintptr(unsafe.Pointer(v2))), v4)
	nox_xxx_wnd_46B280(int32(uintptr(unsafe.Pointer(v10))), v4)
	v5.Slider = uint32(uintptr(unsafe.Pointer(v1)))
	v5.Up = uint32(uintptr(unsafe.Pointer(v2)))
	v5.Down = uint32(uintptr(unsafe.Pointer(v10)))
	v7 := nox_xxx_wndGetChildByID_46B0C0(w, 3906)
	nox_xxx_wndSetDrawFn_46B340(int32(uintptr(unsafe.Pointer(v7))), (*[0]byte)(cptr_sub_479C40))
	nox_xxx_wnd_46ABB0(w, 0)
	nox_window_set_hidden(w, 1)
	dword_5d4594_1123520 = 0
	return 1
}

func nox_xxx_guiDialog_479B00(a1 int32, a2 int32, a3 *int32, a4 int32) int32 {
	if a2 != 16391 {
		return 0
	}
	v3 := nox_xxx_wndGetID_46B0A0((*nox_window)(unsafe.Pointer(a3)))
	if sub_45D9B0() != 0 {
		return 0
	}
	nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch v3 {
	case 3906:
		sub_479950()
	case 3907:
		nox_xxx_playDialogFile_44D900((*byte)(unsafe.Pointer((*uint8)(unsafe.Pointer(uintptr(*memmap.PtrUint32(0x5D4594, 1115312)))))), 100)
	case 3908:
		*memmap.PtrUint8(0x5D4594, 1123516) = 1
		pkt, freeBuf := alloc.New(choicePacket{})
		*pkt = choicePacket{Op: 0xd0, Action: 2, Choice: 1}
		nox_netlist_addToMsgListCli_40EBC0(31, 0, (*uint8)(unsafe.Pointer(pkt)), 3)
		freeBuf()
	case 3909:
		*memmap.PtrUint8(0x5D4594, 1123516) = 2
		pkt, freeBuf := alloc.New(choicePacket{})
		*pkt = choicePacket{Op: 0xd0, Action: 2, Choice: 2}
		nox_netlist_addToMsgListCli_40EBC0(31, 0, (*uint8)(unsafe.Pointer(pkt)), 3)
		freeBuf()
	}
	return 0
}

func sub_479C40(a1 *uint32, a2 int32) int32 {
	v2 := uint8(nox_xxx_bookGet_430B40_get_mouse_prev_seq())
	if sub_44D930() == 0 && (v2&0x7F) < 0x1E && (v2&8) != 0 {
		var xLeft, yTop uint32
		w := (*nox_window)(unsafe.Pointer(a1))
		nox_client_wndGetPosition_46AA60(w, &xLeft, &yTop)
		sub_49CD30(int32(xLeft), int32(yTop), w.width, w.height-2, int32(*memmap.PtrInt32(0x5D4594, 1107052)), 4)
	}
	return int32(nox_xxx_wndButtonDrawNoImg_4A81D0((*nox_window)(unsafe.Pointer(a1)), (*nox_window_data)(unsafe.Pointer(uintptr(uint32(a2))))))
}

func nox_xxx_edgeDraw_480EF0(a1 int32, a2 int32, a3 int32, a4 *int32, a5 *int32, a6 int32, a7 int32, a8 int32, a9 int32, a10 int32) *int32 {
	if a1 == 0 {
		return nil
	}
	v10 := int32(0)
	v44 := int32(0)
	v11 := nox_video_bag_image_type((*nox_video_bag_image_t)(unsafe.Pointer(uintptr(uint32(a1)))))
	var v45, v46 int2
	if (v11 & 0x3F) != 3 {
		return (*int32)(unsafe.Pointer(uintptr(uint32(a1))))
	}
	pix := asImage((*nox_video_bag_image_t)(intPtr(a1))).Pixdata()
	if len(pix) < 17 {
		return nil
	}
	v12, h, x, v15 := spriteGeometry(pix)
	v13 := h - int32(a9)
	v43 := v12
	v40 := v12
	v41 := v13
	if v13 <= 0 {
		return (*int32)(unsafe.Pointer(&pix[0]))
	}
	resX := x + int32(a2)
	runs := spriteRuns(pix[17:])
	v17 := v15 + int32(a3)
	v53 := v17
	clipR := int32(dword_5d4594_3807116)
	clipB := int32(dword_5d4594_3807152)
	clipL := int32(dword_5d4594_3807140)
	clipT := int32(dword_5d4594_3807136)
	if resX > clipR || v17 > clipB {
		return (*int32)(unsafe.Pointer(uintptr(uint32(resX)))) //pointeraudit:ignore The C return type carries a screen coordinate.
	}
	if resX < clipL {
		if resX+v12 < clipL {
			return (*int32)(unsafe.Pointer(uintptr(uint32(resX)))) //pointeraudit:ignore The C return type carries a screen coordinate.
		}
		v10 = clipL - resX
		v40 = v12 - (clipL - resX)
		resX = clipL
	}
	if resX+v40 > clipR {
		v40 = clipR - resX
	}
	if v17 < clipT {
		if v13+v17 < clipT {
			return (*int32)(unsafe.Pointer(uintptr(uint32(resX)))) //pointeraudit:ignore The C return type carries a screen coordinate.
		}
		v18 := clipT - v17
		v17 = clipT
		v13 -= v18
		v53 = clipT
		v41 = v13
		v44 = v18
	}
	if v13+v17 > clipB {
		v13 = clipB - v17
		v41 = v13
	}
	if v40 <= 0 || v13 <= 0 {
		return (*int32)(unsafe.Pointer(uintptr(uint32(resX)))) //pointeraudit:ignore The C return type carries a screen coordinate.
	}
	v19 := int32(a6)
	if v19 < v17 {
		v19 = v17
	}
	if v13+v17 > v19 {
		v41 = v19 - v17
	}
	var v20 int32
	if int32(a7) > resX+v10 {
		v20 = int32(a7) - v10 - resX
		v10 = int32(a7) - resX
		v40 -= v20
	}
	if int32(a8) < resX+v40+v10 {
		v40 = int32(a8) - v10 - resX
	}
	if v40 <= 0 {
		return (*int32)(unsafe.Pointer(uintptr(uint32(resX)))) //pointeraudit:ignore The C return type carries a screen coordinate.
	}
	for i := int32(0); i < v44; i++ {
		if _, ok := runs.drawEdgeRow(nil, int(v43), 0, nil); !ok {
			return nil
		}
	}
	v46.field_4 = int32(v53)
	sub_473970(&v46, &v45)
	if v41 <= 0 {
		return (*int32)(unsafe.Pointer(uintptr(^uint32(0))))
	}
	first, last := unsafe.Slice((*int32)(unsafe.Pointer(a4)), 3), unsafe.Slice((*int32)(unsafe.Pointer(a5)), 3)
	var base, step [3]uint32
	for i := range base {
		base[i] = uint32(first[i] << 8)
		step[i] = uint32(((last[i] << 8) - (first[i] << 8)) / v43)
	}
	shade := func(dst, src []uint16, x int) {
		var start [3]uint32
		for i := range start {
			start[i] = base[i] + uint32(x)*step[i]
		}
		Sub_480860(dst, src, len(src), start[:], step[:])
	}
	col := int(resX + v20)
	pitch := int(nox_getBackbufferPitch()) / 2
	if col < 0 || col+int(v40) > pitch {
		return nil
	}
	if nox_pixbuffer_rows_3798784 == nil || v17 < 0 {
		return nil
	}
	rows := unsafe.Slice(nox_pixbuffer_rows_3798784, int(v17+v41))
	var previous []uint16
	for y := int32(0); y < v41; y++ {
		rowPtr := rows[v17+y]
		row := unsafe.Slice((*uint16)(unsafe.Pointer(rowPtr)), pitch)[col : col+int(v40)]
		if nox_client_highResFrontWalls_80820 != 0 || (v45.field_4&1) == 0 {
			n, ok := runs.drawEdgeRow(row, int(v43), int(v10), shade)
			if !ok {
				return nil
			}
			previous = row[:n]
		} else {
			copy(row, previous)
			previous = nil
			if _, ok := runs.drawEdgeRow(nil, int(v43), 0, nil); !ok {
				return nil
			}
		}
		v45.field_4++
	}
	return nil
}

func tileStart(point *uint32, shift byte, pitch int) int {
	xy := (*int2)(unsafe.Pointer(point))
	row := int(xy.field_4) + int(dword_5d4594_3798840) - int(dword_5d4594_3798824)
	col := int(xy.field_0) + int(dword_5d4594_3798836) - int(dword_5d4594_3798820)
	return row*pitch + (col << shift)
}

func nox_xxx_tileDraw_4815E0(a1 *uint32, a2 int32) int8 {
	buf := currentTilePixels()
	src := asImage((*nox_video_bag_image_t)(intPtr(a2))).Pixdata()
	if len(buf) == 0 || len(src) == 0 {
		return 0
	}
	shift := memmap.Uint8(0x973F18, 7696)
	pitch := int(dword_5d4594_3798804)
	start := tileStart(a1, shift, pitch) % len(buf)
	if start < 0 {
		start += len(buf)
	}
	if start+int(*memmap.PtrInt32(0x973CE0, 376)) < len(buf) {
		return int8(sub_4831C0(int32(uintptr(unsafe.Pointer(&src[0]))), int32(uintptr(unsafe.Pointer(&buf[start])))))
	}
	offsets := memmap.PtrT[[46]uint32](0x973CE0, 192)
	sizes := memmap.PtrT[[46]uint32](0x973CE0, 384)
	for i, off := range offsets {
		n := int(sizes[i] << shift)
		if n > len(src) || n > len(buf) {
			return 0
		}
		first, second := buf.spans(start+(int(off)<<shift), n)
		copy(first, src[:n])
		copy(second, src[len(first):n])
		src = src[n:]
		start += pitch
	}
	return int8(int8(184 - 256))
}

func sub_481770(a1 *uint32, a2 int32, a3 uint16) *int8 {
	tile := &nox_tile_defs_arr[a3]
	if !bool(get_nox_client_texturedFloors_154956()) && (tile.field_58&1) == 1 {
		dword_5d4594_1193156 = 1
	}
	cl := int32(tile.color_48)
	buf := currentTilePixels()
	if len(buf) == 0 {
		return nil
	}
	shift := memmap.Uint8(0x973F18, 7696)
	pitch := int(dword_5d4594_3798804)
	start := tileStart(a1, shift, pitch) % len(buf)
	if start < 0 {
		start += len(buf)
	}
	if start+int(*memmap.PtrUint32(0x973CE0, 376)) < len(buf) {
		return (*int8)(unsafe.Pointer(uintptr(uint32(sub_484450(cl, int32(uintptr(unsafe.Pointer(&buf[start]))))))))
	}
	offsets := memmap.PtrT[[46]uint32](0x973CE0, 192)
	sizes := memmap.PtrT[[46]uint32](0x973CE0, 384)
	var res int
	for i, off := range offsets {
		n := int(sizes[i] << shift)
		if n > len(buf) {
			return nil
		}
		pos := (start + (int(off) << shift)) % len(buf)
		first, second := buf.spans(pos, n)
		fillTileBytes(first, uint32(cl))
		fillTileBytes(second, uint32(cl))
		res = 0
		if pos+n >= len(buf) {
			res = -len(buf)
		}
		start += pitch
	}
	return (*int8)(unsafe.Pointer(uintptr(res)))
}

func g314_swprintf_d(dst *uint16, v int32) {
	noxSwprintfG(unsafe.Pointer(dst), "%d", v)
}
