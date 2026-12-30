package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func nox_xxx_updDrawColorlight_4CE390(a1 *noxrender.Viewport, a2 int32) int32 {
	d := AsDrawableP(intPtr(a2))
	if *lightCounts(d) != [3]byte{} {
		vp := a1
		v3 := d.PosVec.X
		v4 := vp.World.Min.X
		if v3 >= v4-100 && v3 <= vp.Size.X+v4+100 {
			v5 := vp.World.Min.Y
			v6 := d.PosVec.Y
			if v6 >= v5-100 && v6 <= vp.Size.Y+v5+100 && !nox_common_gameFlags_check_40A5C0(0x200000) {
				nox_xxx_colorLightAlterB0ArrayColor_4CE440((*client.Drawable)(intPtr(a2)))
				nox_xxx_colorLightAlterIntensity_4CE610((*client.Drawable)(intPtr(a2)))
				nox_xxx_colorLightAlterRadius_4CE760((*client.Drawable)(intPtr(a2)))
				sub_4CE960((*client.Drawable)(intPtr(a2)))
				sub_4CE8C0((*client.Drawable)(intPtr(a2)))
			}
		}
		return 1
	}
	sub_49BCD0((*nox_drawable)(unsafe.Pointer(d)))
	return 1
}

func nox_xxx_colorLightAlterB0ArrayColor_4CE440(a1 *client.Drawable) {
	d := a1
	anim := lightAnimation(d)
	v2 := int8(lightCounts(d)[0])
	period := anim.Field258
	if v2 <= 1 || v2 > 16 || period == 0 {
		return
	}
	v3 := float64(gameFrame()) / float64(int32(period)*int32(v2))
	v4 := int64(v3)
	v5 := v3 - float64(int32(v4))
	v6 := v5 * float64(v2)
	var v15, v7 int8
	if (anim.Field176 & 1) != 0 {
		v15 = int8(int64(v6))
		v7 = v15 + 1
		if v7 >= v2 {
			v7 = 0
		}
	} else if (v4 & 1) != 0 {
		v8 := int8(int64(v2) - int64(v6) - 1)
		v15 = v8
		v7 = v8 - 1
		if v7 < 0 {
			v7 = 0
		}
	} else {
		v15 = int8(int64(v6))
		v7 = v15 + 1
		if v7 >= v2 {
			v7 = v2 - 1
		}
	}
	v13 := float32(period)
	v9 := int(v7)
	v10 := float64(uint8(int64((v6 - float64(int32(int64(v6)))) * float64(v13))))
	idx15 := int(v15)
	c0r := int(anim.Colors[idx15][0])
	c0g := int(anim.Colors[idx15][1])
	c0b := int(anim.Colors[idx15][2])
	c1r := int(anim.Colors[v9][0])
	c1g := int(anim.Colors[v9][1])
	c1b := int(anim.Colors[v9][2])
	r := int32(int64(float64(c1r-c0r)/float64(v13)*v10 + float64(c0r)))
	g := int32(int64(float64(c1g-c0g)/float64(v13)*v10 + float64(c0g)))
	b := int32(int64(float64(c1b-c0b)/float64(v13)*v10 + float64(c0b)))
	nox_xxx_spriteChangeLightColor_484BE0((*uint32)(unsafe.Pointer(&d.LightFlags)), r, g, b)
}

func nox_xxx_colorLightAlterIntensity_4CE610(a1 *client.Drawable) {
	d := a1
	anim := lightAnimation(d)
	v9 := int8(lightCounts(d)[1])
	period := anim.Field260
	if v9 <= 1 || v9 > 16 || period == 0 {
		return
	}
	v2 := float64(gameFrame()) / float64(int32(period)*int32(v9))
	v3 := int64(v2)
	v4 := v2 - float64(int32(v3))
	v5 := v4 * float64(v9)
	var v6, v7 int8
	if (anim.Field176 & 4) != 0 {
		v6 = int8(int64(v5))
		v7 = int8(int64(v5) + 1)
		if v7 >= v9 {
			v7 = 0
		}
	} else if (v3 & 1) != 0 {
		v6 = int8(int64(v9) - int64(v5) - 1)
		v7 = int8(int64(v9) - int64(v5) - 2)
		if v7 < 0 {
			v7 = 0
		}
	} else {
		v6 = int8(int64(v5))
		v7 = int8(int64(v5) + 1)
		if v7 >= v9 {
			v7 = v9 - 1
		}
	}
	v10 := float32(period)
	c0 := int(anim.Intensities[v6])
	c1 := int(anim.Intensities[v7])
	v8 := float32(float64(uint8(int64((v5-float64(int32(int64(v5))))*float64(v10))))*(float64(c1-c0)/float64(v10)) + float64(c0))
	nox_xxx_spriteChangeIntensity_484D70_light_intensity((*spriteLight)(unsafe.Pointer(&d.LightFlags)), float32(v8))
}

func nox_xxx_colorLightAlterRadius_4CE760(a1 *client.Drawable) int32 {
	d := a1
	anim := lightAnimation(d)
	res := int32(d.Field_42)
	v3 := int8(lightCounts(d)[2])
	period := anim.Field262
	if res != 0 || period == 0 || v3 <= 1 || v3 > 16 {
		return int32(res)
	}
	v4 := float64(gameFrame()) / float64(int32(period)*int32(v3))
	v5 := int64(v4)
	v6 := v4 - float64(int32(v5))
	v7 := v6 * float64(v3)
	var v8, v9 int8
	if (anim.Field176 & 0x10) != 0 {
		v8 = int8(int64(v7))
		v9 = int8(int64(v7) + 1)
		if v9 >= v3 {
			v9 = 0
		}
	} else if (v5 & 1) != 0 {
		v10 := int8(int64(v3) - int64(v7) - 1)
		v8 = v10
		v9 = v10 - 1
		if v9 < 0 {
			v9 = 0
		}
	} else {
		v8 = int8(int64(v7))
		v9 = int8(int64(v7) + 1)
		if v9 >= v3 {
			v9 = v3 - 1
		}
	}
	v12 := float32(period)
	c0 := int(anim.Radii[v8])
	c1 := int(anim.Radii[v9])
	sz := int32(int64(float64(uint8(int64((v7-float64(int32(int64(v7))))*float64(v12))))*(float64(c1-c0)/float64(v12)) + float64(c0)))
	return int32(nox_xxx_spriteChangeLightSize_484C30((*spriteLight)(unsafe.Pointer(&d.LightFlags)), sz))
}

func sub_4CE8C0(a1 *client.Drawable) {
	d := a1
	anim := lightAnimation(d)
	if (anim.Field176 & 0x40) == 0 {
		return
	}
	v1 := nox_xxx_netSpriteByCodeStatic_45A720(int(anim.Field264))
	if v1 == nil {
		return
	}
	pos := AsDrawableP(unsafe.Pointer(v1)).PosVec
	v2 := pos.Y - d.PosVec.Y
	v4 := pos.X - d.PosVec.X
	v3 := float64(float32(math.Acos(float64(v4)/math.Sqrt(float64(v4*v4+v2*v2))))) * 57.295776
	if v2 < 0 {
		v3 = 360.0 - v3
	}
	sub_484C00((*spriteLight)(unsafe.Pointer(&d.LightFlags)), int32(int64(v3)))
}

func sub_4CE960(a1 *client.Drawable) {
	d := a1
	anim := lightAnimation(d)
	if d.Field_42 == 0 {
		return
	}
	v2 := anim.Field176
	if (v2 & 0x80) == 0 {
		return
	}
	v1 := int16(anim.Field270)
	if v1 == 0 {
		return
	}
	var v5 float64
	if (v2 & 0x100) == 256 {
		v5 = float64(int32(anim.Field272) - int32(anim.Direction))
	} else {
		v5 = 360.0
	}
	v4 := float64(gameFPS())
	v3 := float64(v1)
	ratio := float64(gameFrame()) / (v5 / v3 * v4)
	v6 := int32((ratio-float64(int32(int64(ratio))))*(v5/v3*v4)*(v3/v4) + float64(anim.Direction))
	if v6 >= 0 {
		if v6 >= 360 {
			v6 -= 360
		}
	} else {
		v6 += 360
	}
	sub_484C00((*spriteLight)(unsafe.Pointer(&d.LightFlags)), int32(v6))
}

func sub_4CEBA0(a1 *nox_window, a2 *int8) int32 {
	fn, freeFn := alloc.CString("rulelist.wnd")
	w := nox_new_window_from_file((*int8)(unsafe.Pointer(fn)), cptr_sub_4CF060)
	freeFn()
	dword_5d4594_1523024 = uint32(uintptr(unsafe.Pointer(w)))
	dword_5d4594_1523028 = uint32(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(w, 10170))))
	dword_5d4594_1523032 = uint32(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(w, 10171))))
	dword_5d4594_1523036 = uint32(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(w, 10172))))
	dword_5d4594_1523040 = uint32(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(w, 10173))))
	dword_5d4594_1523044 = uint32(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(w, 10174))))
	dword_5d4594_1523048 = uint32(uintptr(unsafe.Pointer(nox_xxx_wndGetChildByID_46B0C0(w, 10175))))
	v2 := nox_xxx_wndGetChildByID_46B0C0(w, 10176)
	nox_xxx_wndSetDrawFn_46B340(v2, (*[0]byte)(cptr_sub_4CEED0))
	sub_46B120(w, a1)
	v3 := (*listBoxState)((*nox_window)(unsafe.Pointer(uintptr(dword_5d4594_1523028))).widget_data)
	s1, freeS1 := alloc.CString("UISlider")
	v9 := nox_xxx_gLoadImg_42F970((*int8)(unsafe.Pointer(s1)))
	freeS1()
	s2, freeS2 := alloc.CString("UISliderLit")
	v4 := nox_xxx_gLoadImg_42F970((*int8)(unsafe.Pointer(s2)))
	freeS2()
	v5 := nox_xxx_wndGetChildByID_46B0C0(w, 10179)
	v6 := nox_xxx_wndGetChildByID_46B0C0(w, 10177)
	v8 := nox_xxx_wndGetChildByID_46B0C0(w, 10178)
	v5.field_100.width = 16
	v5.field_100.height = 10
	sub_4B5700(v5, nil, nil, unsafe.Pointer(v9), unsafe.Pointer(v4), unsafe.Pointer(v4))
	nox_xxx_wnd_46B280(int32(uintptr(unsafe.Pointer(v5))), int32(dword_5d4594_1523028))
	nox_xxx_wnd_46B280(int32(uintptr(unsafe.Pointer(v6))), int32(dword_5d4594_1523028))
	nox_xxx_wnd_46B280(int32(uintptr(unsafe.Pointer(v8))), int32(dword_5d4594_1523028))
	v3.Slider = uint32(uintptr(unsafe.Pointer(v5)))
	v3.Up = uint32(uintptr(unsafe.Pointer(v6)))
	v3.Down = uint32(uintptr(unsafe.Pointer(v8)))
	sub_4CED40(a2)
	return int32(dword_5d4594_1523024)
}

func mapRuleName(fd *WIN32_FIND_DATAA, mapName string) string {
	name := alloc.GoStringS(fd.cFileName[:])
	if len(name) < 4 || !strings.EqualFold(name[len(name)-4:], ".rul") {
		return ""
	}
	name = name[:len(name)-4]
	if strings.EqualFold(mapName, name) || strings.EqualFold("user", name) {
		return ""
	}
	return name
}

func sub_4CED40(a1 *int8) unsafe.Pointer {
	var findData WIN32_FIND_DATAA
	var fileName [64]int8
	var v5 [100]uint16
	g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16399, 0, 0)
	fmtStr, freeFmt := alloc.CString("maps\\%s\\*.rul")
	g308_sprintf_1(&fileName[0], (*int8)(unsafe.Pointer(fmtStr)), a1)
	freeFmt()
	v2 := FindFirstFileA((*byte)(unsafe.Pointer(&fileName[0])), &findData)
	if v2 == ^uintptr(0) {
		return unsafe.Pointer(v2)
	}
	a1Go := alloc.GoString((*byte)(unsafe.Pointer(a1)))
	for {
		if name := mapRuleName(&findData, a1Go); name != "" {
			alloc.StrCopyZero16(v5[:], name)
			g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16397, int32(uintptr(unsafe.Pointer(&v5[0]))), -1)
		}
		if FindNextFileA(v2, &findData) == 0 {
			break
		}
	}
	FindClose(v2)
	return unsafe.Pointer(uintptr(1))
}

func sub_4CF060(a1 int32, a2 uint32, a3 *int32, a4 int32) int32 {
	if a2 > 0x4007 {
		if a2 == 16400 {
			nox_xxx_wndGetID_46B0A0((*nox_window)(unsafe.Pointer(a3)))
		}
		return 1
	}
	if a2 != 16391 {
		if a2 != 23 && a2 == 16387 {
			v4 := nox_xxx_wndGetChildByID_46B0C0((*nox_window)(unsafe.Pointer(uintptr(dword_5d4594_1523024))), int(a4))
			if v4 == nil {
				return 0
			}
			if uint16(uintptr(unsafe.Pointer(a3))) == 1 {
				return 0
			}
			v7 := uintptr(uint32(g308_wnd_call94(v4, 16413, 0, 0)))
			if v7 != 0 && *(*byte)(unsafe.Pointer(v7)) != 0 {
				cAtoi((*int8)(unsafe.Pointer(v7)))
				if a4 == 10171 {
					v8 := sub_4165B0()
					s7 := alloc.GoString((*byte)(unsafe.Pointer(v7)))
					s8 := alloc.GoString((*byte)(unsafe.Pointer(v8)))
					if strings.EqualFold(s7, s8) || strings.EqualFold(s7, "user") {
						nox_xxx_wnd_46ABB0((*nox_window)(unsafe.Pointer(uintptr(dword_5d4594_1523036))), 0)
						return 1
					}
				}
			}
		}
		return 1
	}
	v9 := nox_xxx_wndGetID_46B0A0((*nox_window)(unsafe.Pointer(a3)))
	nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	var v28 [16]int8
	switch v9 {
	case 10172:
		sub_416580()
		v22 := (*uint16)(unsafe.Pointer(uintptr(uint32(g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523032))), 16413, 0, 0)))))
		g308_sprintf_Ss(&v28[0], v22, (*int8)(memmap.PtrOff(0x587000, 191640)))
		v23 := sub_4165B0()
		sub_459AA0(unsafe.Pointer(v23))
		v24 := sub_4165B0()
		sub_57AAA0(&v28[0], v24, nil)
		cnt := (*listBoxState)((*nox_window)(unsafe.Pointer(uintptr(dword_5d4594_1523028))).widget_data).Used
		for v25 := int16(0); v25 < cnt; v25++ {
			v27 := (*uint16)(unsafe.Pointer(uintptr(uint32(g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16406, int32(v25), 0)))))
			if _nox_wcsicmp(v22, v27) == 0 {
				g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523032))), 16414, int32(uintptr(memmap.PtrOff(0x5D4594, 1523052))), 0)
				return 1
			}
		}
		g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16397, int32(uintptr(unsafe.Pointer(v22))), -1)
		g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523032))), 16414, int32(uintptr(memmap.PtrOff(0x5D4594, 1523056))), 0)
		nox_xxx_wnd_46ABB0((*nox_window)(unsafe.Pointer(uintptr(dword_5d4594_1523036))), 0)
		return 1
	case 10173:
		sub_416580()
		v10 := g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16404, 0, 0)
		v11 := (*uint16)(unsafe.Pointer(uintptr(uint32(g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16406, v10, 0)))))
		g308_sprintf_Ss(&v28[0], v11, (*int8)(memmap.PtrOff(0x587000, 191592)))
		v12 := sub_4165B0()
		sub_459AA0(unsafe.Pointer(v12))
		v13 := sub_4165B0()
		sub_57AAA0(&v28[0], v13, nil)
		g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16403, -1, 0)
		return 1
	case 10174:
		sub_416580()
		v14 := (*server.Settings2)(unsafe.Pointer(sub_4165B0()))
		v15 := g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16404, 0, 0)
		v16 := (*uint16)(unsafe.Pointer(uintptr(uint32(g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16406, v15, 0)))))
		g308_sprintf_Ss(&v28[0], v16, (*int8)(memmap.PtrOff(0x587000, 191608)))
		sub_57A1E0(v14, &v28[0], nil, 7, int16(v14.Field52))
		sub_453F70(unsafe.Pointer(&v14.Field24))
		sub_4535E0((*int32)(unsafe.Pointer(&v14.Field44)))
		sub_4535F0(int32(v14.Field48))
		v17 := sub_4165B0()
		sub_459880(int32(uintptr(unsafe.Pointer(v17))))
		g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16403, -1, 0)
		sub_459D50(1)
		return 1
	case 10175:
		v18 := sub_4165B0()
		v20 := g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16404, 0, 0)
		v21 := (*uint16)(unsafe.Pointer(uintptr(uint32(g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16406, v20, 0)))))
		g308_sprintf_Ss(&v28[0], v21, (*int8)(memmap.PtrOff(0x587000, 191624)))
		sub_57A9F0(v18, &v28[0])
		g308_wnd_call94((*nox_window)(intPtr(int32(dword_5d4594_1523028))), 16398, v20, 0)
		return 1
	default:
		return 1
	}
}

func sub_4D0550(a1 *int8) int32 {
	if a1 == nil {
		return 0
	}
	var v10 [256]int8
	v10[0] = 0
	cStrncat(&v10[0], a1, 255)
	ln := cStrlen(&v10[0])
	if ln >= 4 {
		v10[ln-4] = 0
	}
	v2 := uint32(cStrlen(&v10[0])) + 1
	v3 := uint8(v2 - 1)
	if uint8(v2) != 1 {
		v9 := v3
		for v10[v9] != '\\' {
			v3--
			v9 = v3
			if v3 == 0 {
				goto append1
			}
		}
		v10[int(v9)+1] = 0
	}
append1:
	v10b := unsafe.Slice((*byte)(unsafe.Pointer(&v10[0])), len(v10))
	if !appendMapSuffix(v10b, memmap.PtrT[[9]byte](0x587000, 191748)[:]) {
		return 0
	}
	if sub_4D0670(&v10[0]) == 0 {
		v10[0] = 0
		cStrncat(&v10[0], a1, 255)
		ln2 := cStrlen(&v10[0])
		if ln2 >= 4 {
			v10[ln2-4] = 0
		}
		if !appendMapSuffix(v10b, memmap.PtrT[[5]byte](0x587000, 191760)[:]) {
			return 0
		}
		sub_4D0670(&v10[0])
	}
	return 1
}

func sub_4D0670(a1 *int8) int32 {
	v1 := int32(6128)
	v3 := nox_fs_open_text(a1)
	if v3 == nil {
		return 0
	}
	var v7 [255]int8
	var v8 [256]uint16
	for !bool(nox_fs_feof(v3)) {
		cMemset(unsafe.Pointer(&v7[0]), 0, 255)
		nox_fs_fgets(v3, &v7[0], 255)
		if nl := cStrchr(&v7[0], '\n'); nl != nil {
			*nl = 0
		}
		if v7[0] != 0 {
			g308_swprintf_S(&v8[0], &v7[0])
			v5 := sub_57AE30(&v7[0])
			if v5 != 0 {
				v1 = v5
			} else if nox_common_gameFlags_check_40A5C0(uint32(v1)) {
				nox_server_parseCmdText_443C80(&v8[0], 1)
			}
		}
	}
	nox_fs_close(v3)
	return 1
}

func nox_common_maplist_add_4D0760(m *nox_map_list_item) {
	it := (*nox_map_list_item)(unsafe.Pointer(nox_common_list_getFirstSafe_425890(&nox_common_maplist)))
	if it == nil {
		nox_common_list_append_4258E0(&nox_common_maplist, (*nox_list_item_t)(unsafe.Pointer(m)))
		return
	}
	for cStrcmp(&m.name[0], &it.name[0]) > 0 {
		it = (*nox_map_list_item)(unsafe.Pointer(nox_common_list_getNextSafe_4258A0((*nox_list_item_t)(unsafe.Pointer(it)))))
		if it == nil {
			nox_common_list_append_4258E0(&nox_common_maplist, (*nox_list_item_t)(unsafe.Pointer(m)))
			return
		}
	}
	nox_common_list_append_4258E0((*nox_list_item_t)(unsafe.Pointer(it)), (*nox_list_item_t)(unsafe.Pointer(m)))
}

func sub_4D1210(a1 int32) {
	if sub_4D12A0(a1) == 0 {
		v2 := nox_common_playerInfoFromNum_417090(int(a1))
		if v2 != nil {
			v3 := nativeAlloc[nox_playerInfo_list_item_t]()
			v3.player = v2
			nox_common_list_append_4258E0((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 1548492)), (*nox_list_item_t)(unsafe.Pointer(v3)))
		}
	}
}

func nox_xxx_servResetPlayers_4D23C0() int32 {
	for i := nox_common_playerInfoGetFirst_416EA0(); i != nil; i = nox_common_playerInfoGetNext_416EE0(i) {
		p := asPlayerS(i)
		v2 := p.PlayerUnit
		if v2 != nil {
			dword_5d4594_2649712 &^= uint32(1) << p.PlayerInd
			p.Field3676 = 2
			nox_xxx_playerMakeDefItems_4EF7D0(int32(uintptr(unsafe.Pointer(v2))), 1, 0)
			p.Field2140 = 0
			p.Lessons = 0
		}
	}
	sub_51A100()
	nox_common_gameFlags_unset_40A540(0x20000)
	nox_xxx_netGameSettings_4DEF00()
	nox_server_gameUnsetMapLoad_40A690()
	return 1
}

func g308_sprintf_Ss(dst *int8, a *uint16, b *int8) {
	noxSprintfG(unsafe.Pointer(dst), "%S%s", a, b)
}

func g308_swprintf_S(dst *uint16, s *int8) {
	noxSwprintfG(unsafe.Pointer(dst), "%S", s)
}

func g308_sprintf_1(dst *int8, fmt *int8, a *int8) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a)
}

func g308_sprintf_2(dst *int8, fmt *int8, a *int8, b *int8) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a, b)
}

func g308_sprintf_3(dst *int8, fmt *int8, a *int8, b *int8, c *int8) {
	noxSprintf(unsafe.Pointer(dst), unsafe.Pointer(fmt), a, b, c)
}
