package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func nox_xxx_cliPrepareGameplay1_460E60() int32 {
	if sub_460D40() != 0 {
		sub_460D50()
	}
	res := nox_xxx_quickBarCreate_45E190()
	if res != 0 {
		sub_460EA0(int32(nox_client_getRenderGUI()))
		return 1
	}
	return 0
}

func sub_460EA0(a1 int32) int32 {
	return sub_460B90(a1)
}

func sub_461010() {
	if dword_5d4594_1049484 == 0 {
		return
	}
	nox_window_set_hidden((*nox_window)(u32Ptr(memmap.Uint32(0x5D4594, 1048148))), 1)
	nox_window_set_hidden((*nox_window)(u32Ptr(uint32(dword_5d4594_1049512))), 0)
	sub_46AE10(int32(dword_5d4594_1049500), 0)
	nox_xxx_clientPlaySoundSpecial_452D80(797, 100)
	dword_5d4594_1049484 = 0
}

func sub_461060() {
	if dword_5d4594_1049484 == 1 {
		sub_461010()
		return
	}
	if memmap.Uint32(0x5D4594, 1049476) == 1 {
		nox_xxx_quickBarClose_4606B0()
	}
	nox_window_set_hidden((*nox_window)(u32Ptr(memmap.Uint32(0x5D4594, 1048148))), 0)
	nox_window_set_hidden((*nox_window)(u32Ptr(uint32(dword_5d4594_1049512))), 1)
	sub_46AE10(int32(dword_5d4594_1049500), 1)
	nox_xxx_clientPlaySoundSpecial_452D80(796, 100)
	dword_5d4594_1049484 = 1
}

func nox_xxx_netAbilityRewardCli_4611E0(a1 int32, a2 int32, a3 *int8) {
	if a1 >= 1 && a1 < 6 {
		for i := 1; i < len(abilityButtons()); i++ {
			button := &abilityButtons()[i]
			if button.ID == uint32(a1) && button.Level != uint32(a2) {
				if nox_common_gameFlags_check_40A5C0(2) && dword_8531A0_2576 != 0 {
					AsPlayerP(unsafe.Pointer(uintptr(dword_8531A0_2576))).SpellLvl[a1] = uint32(a2)
				}
				button.Level = uint32(a2)
				if a2 != 0 {
					nox_xxx_abilityReward_45D290(a1, a3, int32(uintptr(unsafe.Pointer(a3))))
				}
			}
		}
	}
}

func nox_xxx_buttonFindFirstEmptySlot_461250() int32 {
	base := (*quickBar)(nox_xxx_aClosewoodengat_587000_133480)
	start := int32(base.Selected)
	v0 := start
	for {
		for v1 := int32(0); v1 < 5; v1++ {
			if base.Rows[v0][v1].Spell == 0 {
				nox_xxx_clientUpdateButtonRow_45E110(int32(v0))
				return int32(v1)
			}
		}
		v0++
		if v0 >= 5 {
			v0 = 0
		}
		if v0 == start {
			break
		}
	}
	return -1
}

func sub_461B50() *uint8 {
	const rowCnt = int(NOX_INVENTORY_ROW_COUNT)
	grid := &nox_client_inventory_grid_1050020
	for v0 := 0; v0 < rowCnt-1; v0++ {
		for v2 := 0; v2 < 4; v2++ {
			dstIdx := v0 + rowCnt*v2
			if grid[dstIdx].field_140 == 0 {
				// Find next non-empty cell starting from (v0, v2)
				v3 := v0
				v4 := v2
				found := false
				for v3 < 20 {
					if v3 != v0 {
						v4 = 0
					}
					for v4 < 4 {
						if grid[v3+rowCnt*v4].field_140 != 0 {
							found = true
							break
						}
						v4++
					}
					if found {
						break
					}
					v3++
				}
				if !found {
					var last *uint8
					for j := v0; j < rowCnt-1; j++ {
						startCol := 0
						if j == v0 {
							startCol = v2
						}
						for c := startCol; c < 4; c++ {
							idx := j + rowCnt*c
							grid[idx].field_132 = 0
							grid[idx].field_136 = 0
							last = (*uint8)(unsafe.Pointer(&grid[idx].field_136))
						}
					}
					return last
				}
				v5 := v3 + rowCnt*v4
				v7 := unsafe.Pointer(grid[v5].field_0)
				v30 := AsDrawableP(v7).TypeIDVal
				mergedAll := false
				if uint32(AsDrawableP(v7).ObjClass)&0x4000000 == 0 {
					for v23 := 0; v23 < rowCnt-1; v23++ {
						v10 := 0
						for v10 < 4 {
							candIdx := v23 + rowCnt*v10
							if grid[candIdx].field_140 != 0 && grid[candIdx].field_140 != 32 &&
								AsDrawableP(unsafe.Pointer(grid[candIdx].field_0)).TypeIDVal == v30 &&
								!(v10 == v4 && v23 == v3) {
								break
							}
							v10++
						}
						if v10 < 4 {
							v11 := v23 + rowCnt*v10
							v12 := int(grid[v11].field_140)
							i := int(grid[v5].field_140)
							dstItems := unsafe.Slice((*uint32)(unsafe.Pointer(&grid[v11].field_4)), 33)
							srcItems := unsafe.Slice((*uint32)(unsafe.Pointer(&grid[v5].field_4)), 33)
							for i > 0 && v12 != 32 {
								i--
								dstItems[v12] = srcItems[i]
								v12++
							}
							grid[v11].field_140 = uint8(v12)
							if i <= 0 {
								grid[v5].field_140 = 0
								nox_xxx_spriteDelete_45A4B0((*nox_drawable)(unsafe.Pointer(grid[v5].field_0)))
								grid[v5].field_0 = nil
								v2--
								mergedAll = true
								break
							}
							grid[v5].field_140 = uint8(i)
						}
					}
				}
				if !mergedAll {
					grid[dstIdx] = grid[v5]
					if grid[dstIdx].field_136 != 0 {
						dword_5d4594_1062480 = uint32(uintptr(unsafe.Pointer(&grid[dstIdx])))
					}
					grid[v5].field_140 = 0
					grid[v5].field_0 = nil
					grid[v5].field_132 = 0
				}
			}
		}
	}
	return (*uint8)(unsafe.Pointer(&grid[rowCnt-1].field_136))
}

func sub_4626C0(a1 *client.Drawable) float64 {
	if a1 == nil {
		return 0.0
	}
	dr := a1
	if uint32(dr.ObjClass)&0x13001000 == 0 {
		return 0.0
	}
	u := dr.UnionEffect()
	for _, p := range [2]uint32{u.Field_110, u.Field_111} {
		if p != 0 {
			mod := (*server.ModifierEff)(u32Ptr(p))
			if c301_is_lightng(uint32(uintptr(mod.AttackPreHit52.Fnc))) != 0 {
				return float64(mod.AttackPreHit52.Valf)
			}
		}
	}
	return 0.0
}

func sub_462700(a1 *client.Drawable) float64 {
	if a1 == nil {
		return 0.0
	}
	dr := a1
	if uint32(dr.ObjClass)&0x13001000 == 0 {
		return 0.0
	}
	u := dr.UnionEffect()
	for _, p := range [2]uint32{u.Field_110, u.Field_111} {
		if p != 0 {
			mod := (*server.ModifierEff)(u32Ptr(p))
			if c301_is_fire(uint32(uintptr(mod.AttackPreHit52.Fnc))) != 0 {
				return float64(mod.AttackPreHit52.Valf)
			}
		}
	}
	return 0.0
}

func sub_4633B0(a1 int32, a2 *float32, a3 *float32) int32 {
	dr := AsDrawableP(intPtr(a1))
	res := a1
	*a2 = float32(dr.Field_73_1)
	*a3 = float32(dr.Field_73_2)
	if uint32(dr.ObjClass)&0x13001000 != 0 {
		if p := dr.UnionEffect().Field_109; p != 0 {
			mod := (*server.ModifierEff)(u32Ptr(p))
			if c301_is_4E0380(uint32(uintptr(mod.Defend76.Fnc))) != 0 {
				scale := float64(mod.Defend76.Valf)
				v5 := float32(float64(*a2) * scale)
				*a2 = float32(int32(v5))
				v6 := float32(float64(*a3) * scale)
				res = int32(int32(v6))
				*a3 = float32(res)
			}
		}
	}
	return res
}

func nox_xxx_inventoryDrawAllMB_463430(a1 *nox_window) int32 {
	nox_window_setPos_46A9B0(a1.parent, 0, int(dword_587000_136184))
	var vx, vy uint32
	nox_client_wndGetPosition_46AA60(a1, &vx, &vy)
	v16 := int2{field_0: int32(vx), field_4: int32(vy)}
	nox_xxx_guiFontHeightMB_43F320(nil)

	v3 := int32(v16.field_0) + 10
	v4 := int32(v16.field_4) + 234
	mask := memmap.Uint32(0x5D4594, 1062540)
	for v2 := uint32(0); v2 < 32; v2++ {
		if mask&(1<<v2) != 0 && v2 != 31 && v2 != 30 {
			v5 := nox_xxx_getEnchantSpell_424920(int(v2))
			v6 := nox_xxx_spellIcon_424A90(v5)
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(v6), int(v3), int(v4))
			v3 += 35
		}
	}
	bmask := memmap.Uint8(0x5D4594, 1062536)
	for v7 := uint32(0); v7 < 6; v7++ {
		if bmask&(1<<v7) != 0 {
			v8 := sub_413420(int8(1 << v7))
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(intPtr(v8)), int(v3), int(v4))
			v3 += 35
		}
	}
	var v17 [16]uint16
	if nox_common_gameFlags_check_40A5C0(4096) && dword_5d4594_1050008 != 0 {
		v4 += 5
		v3 += 6
		anim := (*ImageRefAnim)(AsImageRefP(u32Ptr(uint32(dword_5d4594_1050008))).Field_24)
		cnt := uint32(anim.ImagesSz)
		img := anim.Images()[gameFrame()%cnt]
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(unsafe.Pointer(img)), int(v3-58), int(v4-53))
		c301_swprintf_xd(&v17[0], int32(memmap.Uint32(0x5D4594, 1050012)))
		nox_xxx_drawSetTextColor_434390(int(memmap.Int32(0x852978, 0)))
		nox_xxx_drawString_43F6E0(u32Ptr(uint32(dword_5d4594_1063636)), &v17[0], int(v3+20), int(v4+9))
		*memmap.PtrUint32(0x5D4594, 1049812) = uint32(v3 - 30)
		*memmap.PtrUint32(0x5D4594, 1049816) = uint32(v4 - 20)
		*memmap.PtrUint32(0x5D4594, 1049820) = uint32(v3 + 30)
		*memmap.PtrUint32(0x5D4594, 1049824) = uint32(v4 + 20)
	}
	if nox_common_gameFlags_check_40A5C0(4096) && sub_4BFD30() != 0 {
		v9 := v4 + 5
		v10 := v3 + 66
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1050004))), int(v10-64), int(v9-58))
		*memmap.PtrUint32(0x5D4594, 1049828) = uint32(v10 - 30)
		*memmap.PtrUint32(0x5D4594, 1049832) = uint32(v9 - 20)
		*memmap.PtrUint32(0x5D4594, 1049836) = uint32(v10 + 30)
		*memmap.PtrUint32(0x5D4594, 1049840) = uint32(v9 + 20)
	}
	if memmap.Uint8(0x5D4594, 1049868) != 0 {
		v11 := int32(v16.field_4) + 13
		v12 := int32(v16.field_0) + 254
		if int32(v16.field_4)+163 > 0 {
			nox_xxx_wndDraw_49F7F0()
			nox_client_copyRect_49F6F0(int32(v12), int32(v11), 260, 150)
			if b := memmap.Uint8(0x5D4594, 1049869); b != 0 {
				if b == 1 {
					nox_xxx_guiDrawJournal_469D40(int32(v12), int32(v11), int32(dword_5d4594_1062512))
				}
			} else {
				nox_xxx_guiDrawInventoryTray_4643B0(int32(v12), int32(v11))
			}
			sub_49F860()
		}
		if dword_5d4594_1049864 == 5 {
			sub_4627F0((*uint32)(unsafe.Pointer(&v16)))
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049912))), int(v16.field_0), int(v16.field_4))
		} else {
			if b := memmap.Uint8(0x5D4594, 1049870); b != 0 {
				if b == 1 {
					nox_client_makePlayerStatsDlg_463880(&v16.field_0)
					nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049912))), int(v16.field_0), int(v16.field_4))
				}
			} else {
				sub_4BF7E0(&v16)
				nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049908))), int(v16.field_0), int(v16.field_4))
			}
			nox_xxx_drawSetTextColor_434390(int(nox_color_white_2523948))
			nox_xxx_drawStringWrap_43FAF0(nil, (*uint16)(memmap.PtrOff(0x5D4594, 1062588)), int(v16.field_0+13), int(v16.field_4+17), 196, 0)
		}
	}
	if memmap.Uint8(0x5D4594, 1049868) == 1 {
		v14 := int32(dword_587000_136184) + 64
		if v14 > 0 {
			v14 = 0
			*memmap.PtrUint8(0x5D4594, 1049868) = 2
		}
		dword_587000_136184 = uint32(v14)
	} else if memmap.Uint8(0x5D4594, 1049868) == 3 {
		v13 := int32(dword_587000_136184) - 32
		if v13 <= -225 {
			v13 = -225
			*memmap.PtrUint8(0x5D4594, 1049868) = 0
			if b := memmap.Uint8(0x5D4594, 1049869); b != 0 {
				if b == 1 {
					dword_5d4594_1062520 = dword_5d4594_1062512
				}
			} else {
				dword_5d4594_1062516 = dword_5d4594_1062512
			}
			*memmap.PtrUint8(0x5D4594, 1049869) = 0
			dword_5d4594_1062512 = dword_5d4594_1062516
			w508 := u32Ptr(uint32(dword_5d4594_1062508))
			c301_call94((*nox_window)(w508), 16395, 0, 850)
			sliderMax := (*gui.SliderData)((*nox_window)(w508).widget_data).Max
			c301_call94((*nox_window)(w508), 16394, int32(sliderMax-uint32(dword_5d4594_1062512)), 0)
			nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(dword_5d4594_1062528))), 0)
			sub_46AEC0((*gui.Window)(intPtr(int32(dword_5d4594_1062528))), int32(dword_5d4594_1049976))
			nox_xxx_wndSetID_46B080((*nox_window)(u32Ptr(uint32(dword_5d4594_1062528))), 9105)
			*memmap.PtrUint8(0x5D4594, 1049870) = 0
			nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(dword_5d4594_1062524))), int32(dword_5d4594_1049992))
			sub_46AEC0((*gui.Window)(intPtr(int32(dword_5d4594_1062524))), int32(dword_5d4594_1049996))
			nox_xxx_wndSetID_46B080((*nox_window)(u32Ptr(uint32(dword_5d4594_1062524))), 9107)
			nox_window_set_hidden((*nox_window)(u32Ptr(uint32(dword_5d4594_1062468))), 0)
		}
		dword_587000_136184 = uint32(v13)
	}
	if sub_467C80() != 0 && nox_xxx_playerAnimCheck_4372B0() != 0 {
		sub_467C10()
	}
	return 1
}

func nox_xxx_guiDrawInventoryTray_4643B0(a1 int32, a2 int32) int32 {
	const rowCnt = int(NOX_INVENTORY_ROW_COUNT)
	font := u32Ptr(uint32(dword_5d4594_1063636))
	var wideStr [16]uint16
	var v24, v26 int32
	nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049928))), int(a1), int(a2))
	nox_itow(int32(dword_5d4594_1062552), &wideStr[0], 10)
	nox_xxx_drawSetTextColor_434390(int(nox_color_yellow_2589772))
	nox_xxx_drawGetStringSize_43F840(font, &wideStr[0], &v24, nil, 0)
	nox_xxx_drawString_43F6E0(font, &wideStr[0], int(a1-v24+43), int(a2+36))
	if dword_5d4594_1049864 == 5 {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049932))), int(a1), int(a2+50))
	}
	if sub_473670() != 0 {
		nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049936))), int(a1), int(a2+100))
	}

	grid := &nox_client_inventory_grid_1050020
	v3 := int32(a1) + 60
	v5 := int32(a2) - int32(dword_5d4594_1062512)
	q9544 := math.Float64frombits(uint64(qword_581450_9544))
	result := int32(a2) + 150
	for v20 := 0; v20 < rowCnt-1; v20++ {
		if v5 > int32(a2)-50 {
			v6 := v3
			nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, uintptr(1049916+4*(v20%3))))), int(v3), int(v5))
			for col := 0; col < 4; col++ {
				cell := &grid[v20+rowCnt*col]
				if cell.field_140 != 0 && cell.field_0 != nil {
					v7 := unsafe.Pointer(cell.field_0)
					v21 := 0
					nox_client_drawEnableAlpha_434560(1)
					nox_client_drawSetAlpha_434580(0x40)
					v8 := float64(AsDrawableP(v7).Field_73_1)
					v9 := float64(AsDrawableP(v7).Field_73_2)
					var v10 uint32 = 0x80000000
					if v8 < v9*memmap.Float64(0x581450, 9608) {
						v10 = memmap.Uint32(0x85B3FC, 940)
					} else if v8 < v9*q9544 {
						v10 = uint32(nox_color_yellow_2589772)
					}
					if v10 != 0x80000000 {
						nox_client_drawSetColor_434460(int(v10))
						nox_client_drawRectFilledOpaque_49CE30(int(v6), int(v5), 50, 50)
					}
					nox_client_drawSetAlpha_434580(0x80)
					if cell.field_132 != 0 {
						nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049964))), int(v6), int(v5))
					} else if cell.field_136 != 0 {
						nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049968))), int(v6), int(v5))
					} else if uint32(cell.field_4) == uint32(dword_5d4594_1062488) && dword_5d4594_1062480 != 0 {
						v12 := *(*unsafe.Pointer)(u32Ptr(uint32(dword_5d4594_1062480)))
						if v12 != nil && uint32(AsDrawableP(v12).ObjClass)&0x1000000 != 0 && uint8(AsDrawableP(v12).ObjSubClass)&0xC != 0 {
							nox_client_drawImageAt_47D2C0((*nox_video_bag_image_t)(u32Ptr(memmap.Uint32(0x5D4594, 1049968))), int(v6), int(v5))
						}
					}
					nox_client_drawEnableAlpha_434560(0)
					AsDrawableP(v7).PosVec.Y = int(uint32(v5 + 25))
					AsDrawableP(v7).PosVec.X = int(uint32(v6 + 25))
					c301_call_draw_300(uint32(uintptr(v7)), memmap.PtrOff(0x5D4594, 1049732))
					if dword_5d4594_1049864 == 6 {
						if uint32(AsDrawableP(v7).ObjClass)&0x13001000 != 0 && uint32(AsDrawableP(v7).ObjClass)&0x1000 == 4096 {
							v13 := int16(drawableEffectWords((*client.Drawable)(v7))[9])
							if int16(drawableEffectWords((*client.Drawable)(v7))[8]) < v13 && v13 != 0 {
								v21 = 1
							}
						}
						v14 := int16(AsDrawableP(v7).Field_73_2)
						if (int16(AsDrawableP(v7).Field_73_1) == v14 || v14 == 0) && v21 == 0 {
							nox_client_drawRectFilledAlpha_49CF10(int(v6), int(v5), 50, 50)
						}
					}
					if cell.field_140 > 1 {
						c301_swprintf_d(&wideStr[0], int32(cell.field_140))
						nox_xxx_drawSetTextColor_434390(int(nox_color_white_2523948))
						nox_xxx_drawString_43F6E0(font, &wideStr[0], int(v6+6), int(v5+6))
					}
					if uint32(AsDrawableP(v7).ObjClass)&0x13001000 != 0 {
						v15 := int16(drawableEffectWords((*client.Drawable)(v7))[8])
						if v15 >= 0 {
							c301_swprintf_d(&wideStr[0], int32(v15))
							nox_xxx_drawSetTextColor_434390(int(nox_color_blue_2650684))
							nox_xxx_drawGetStringSize_43F840(font, &wideStr[0], &v26, nil, 0)
							nox_xxx_drawString_43F6E0(font, &wideStr[0], int(v6-int32(v26)+44), int(v5+6))
						}
					}
				}
				v6 += 50
			}
		}
		v5 += 50
		result = int32(a2) + 150
		if v5 > result {
			break
		}
	}
	return int32(result)
}

func sub_464770(a1 int32, a2 int32, a3 uint32) int32 {
	if dword_5d4594_1049864 == 6 {
		return 1
	}
	switch a2 {
	case 5, 8:
		return 1
	case 6:
		w456 := (*nox_window)(u32Ptr(uint32(dword_5d4594_1062456)))
		dragged := memmap.Uint32(0x5D4594, 1049848)
		if dragged != 0 {
			if bool(nox_xxx_wndPointInWnd_46AAB0((*uint32)(unsafe.Pointer(w456)), int32(uint16(a3)), int32(a3>>16))) {
				col := int32(dword_5d4594_1049796_inventory_click_column_index)
				row := int32(dword_5d4594_1049800_inventory_click_row_index)
				dragPtr := u32Ptr(dragged)
				if dword_5d4594_1049856 != 0 {
					if uint32(AsDrawableP(dragPtr).ObjClass)&0x1001000 != 0 {
						if dword_5d4594_1062480 != 0 {
							nox_client_invAlterWeapon_4672C0()
						} else {
							dword_5d4594_1062492 = uint32(dragged)
							nox_xxx_clientDequip_464B70((*client.Drawable)(intPtr(int32(dragged))))
						}
					}
				} else {
					cell := &nox_client_inventory_grid_1050020[int(row)+int(NOX_INVENTORY_ROW_COUNT)*int(col)]
					if uint32(AsDrawableP(dragPtr).ObjClass)&0x1001000 == 0 || cell.field_132 != 0 {
						sub_4649B0((*client.Drawable)(intPtr(int32(dragged))), col, row)
					} else {
						if nox_xxx_ammoCheck_415880(int(AsDrawableP(dragPtr).TypeIDVal)) == 2 {
							v4 := sub_461600(int32(sub_415840(4)))
							v6 := sub_461600(int32(sub_415840(8)))
							if v4 == 0 && v6 == 0 {
								sub_4649B0((*client.Drawable)(intPtr(int32(dragged))), col, row)
								nox_xxx_cursorResetDraggedItem_4776A0()
								if dword_5d4594_1049856 == 0 {
									nox_xxx_spriteDelete_45A4B0((*nox_drawable)(u32Ptr(memmap.Uint32(0x5D4594, 1049848))))
								}
								*memmap.PtrUint32(0x5D4594, 1049848) = 0
								dword_5d4594_1049856 = 0
								return 1
							}
						}
						if dword_5d4594_1062480 != 0 {
							(*nox_inventory_cell_t)(u32Ptr(uint32(dword_5d4594_1062480))).field_136 = 0
						}
						sub_4649B0((*client.Drawable)(intPtr(int32(dragged))), col, row)
						nox_xxx_clientSetAltWeapon_461550(int32(uintptr(unsafe.Pointer(cell))))
						(*nox_inventory_cell_t)(u32Ptr(uint32(dword_5d4594_1062480))).field_136 = 1
					}
				}
			}
			nox_xxx_cursorResetDraggedItem_4776A0()
			if dword_5d4594_1049856 == 0 {
				nox_xxx_spriteDelete_45A4B0((*nox_drawable)(u32Ptr(memmap.Uint32(0x5D4594, 1049848))))
			}
			*memmap.PtrUint32(0x5D4594, 1049848) = 0
			dword_5d4594_1049856 = 0
		}
		nox_xxx_wndClearCaptureMain_46ADE0(w456)
		return 1
	case 7:
		if dword_5d4594_1062480 != 0 {
			nox_client_invAlterWeapon_4672C0()
		}
		return 1
	default:
		return 0
	}
}

func nox_xxx_clientTradeMB_4657E0(a1 *int2) int8 {
	pt := a1
	v1 := nox_xxx_pointInRect_4281F0(pt, (*int4)(memmap.PtrOff(0x587000, 136352)))
	if v1 == 0 {
		return 0
	}
	i := (int32(pt.field_4)+int32(dword_5d4594_1062512)-13)/50 + int32(NOX_INVENTORY_ROW_COUNT)*((int32(pt.field_0)-314)/50)
	cell := &nox_client_inventory_grid_1050020[i]
	n := cell.field_140
	if n == 0 {
		return 0
	}
	items := unsafe.Slice((*uint32)(unsafe.Pointer(&cell.field_4)), int(n))
	return int8(nox_xxx_clientTrade_465870(int16(items[n-1])))
}

func sub_4658A0(a1 int32, a2 *int2) {
	if memmap.Uint8(0x5D4594, 1049868) != 2 {
		return
	}
	if nox_xxx_pointInRect_4281F0(a2, (*int4)(memmap.PtrOff(0x587000, 136336))) != 0 {
		*memmap.PtrUint32(0x5D4594, 1049848) = uint32(array_5D4594_1049872[sub_465990((*uint32)(unsafe.Pointer(a2)))])
		dword_5d4594_1049856 = 1
	} else {
		dword_5d4594_1049856 = 0
		if nox_xxx_pointInRect_4281F0(a2, (*int4)(memmap.PtrOff(0x587000, 136368))) != 0 {
			if (int32(a2.field_4)-13)/50 == 2 {
				nox_client_toggleMap_473610()
			}
		} else if nox_xxx_pointInRect_4281F0(a2, (*int4)(memmap.PtrOff(0x587000, 136352))) != 0 {
			col := (int32(a2.field_0) - 314) / 50
			row := (int32(a2.field_4) + int32(dword_5d4594_1062512) - 13) / 50
			dword_5d4594_1049796_inventory_click_column_index = uint32(col)
			dword_5d4594_1049800_inventory_click_row_index = uint32(row)
			if sub_464B40(int32(col), int32(row)) != 0 {
				nox_xxx_cliInventorySpriteUpd_465A30()
			}
		}
	}
}

func nox_xxx_clientKeyEquip_465C30(a1 int32, a2 int32) int32 {
	dword_5d4594_1049796_inventory_click_column_index = uint32(a1)
	dword_5d4594_1049800_inventory_click_row_index = uint32(a2)
	nox_xxx_cliInventorySpriteUpd_465A30()
	nox_xxx_clientEquip_4623B0((*client.Drawable)(intPtr(int32(memmap.Int32(0x5D4594, 1049848)))))
	return sub_4649B0((*client.Drawable)(intPtr(int32(memmap.Int32(0x5D4594, 1049848)))), a1, a2)
}

func sub_465CD0(a1 *int2, a2 int32, a3 int32, a4 int32) {
	if a4 == 0 {
		return
	}
	var v7 int2
	sub_473970(a1, &v7)
	v5 := unsafe.Pointer(sub_461EF0(a2))
	if v5 == nil {
		return
	}
	v6 := 4
	for v4 := int32(a4); v4 != 0; v4-- {
		cell := *(**nox_inventory_cell_t)(v5)
		p := unsafe.Pointer(cell)
		*memmap.PtrUint32(0x5D4594, 1049848) = uint32(uintptr(p))
		cell.field_128 = uint32(unsafe.Slice((*uint32)(p), int(a4)+1)[v6/4])
		if sub_4C12C0() == 0 {
			nox_xxx_clientDrop_465BE0(&v7)
		}
		v6 += 4
		*memmap.PtrUint32(0x5D4594, 1049848) = 0
	}
}

func sub_465DE0(a1 int32) int32 {
	dword_5d4594_1049844 = uint32(a1)
	return nox_xxx_j_inventoryNameSignInit_467460()
}

func nox_xxx_wndCreateInventoryMB_465E00() int32 {
	nox_xxx_inventoryLoadImages_467050()
	nox_xxx_inventoryNameSignInit_4671E0()
	csSmall, free_csSmall := cStr("small")
	dword_5d4594_1063636 = uint32(uintptr(unsafe.Pointer(nox_xxx_guiFontPtrByName_43F360(csSmall))))
	free_csSmall()
	*memmap.PtrUint32(0x5D4594, 1049732) = 0
	*memmap.PtrUint32(0x5D4594, 1049736) = 0
	*memmap.PtrUint32(0x5D4594, 1049740) = uint32(nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1049744) = uint32(nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1049764) = uint32(nox_win_width)
	*memmap.PtrUint32(0x5D4594, 1049768) = uint32(nox_win_height)
	*memmap.PtrUint32(0x5D4594, 1049748) = 0
	*memmap.PtrUint32(0x5D4594, 1049752) = 0
	dword_5d4594_1062452 = nox_window_new(nil, 552, 0, 0, 563, 264, nil)
	nox_window_set_all_funcs(dword_5d4594_1062452, nil, (*[0]byte)(cptr_nox_xxx_movEax1Sub_4661C0), nil)
	v0 := nox_window_new(dword_5d4594_1062452, 8, 0, 224, nox_win_width, 40, nil)
	nox_window_set_all_funcs(v0, (*[0]byte)(cptr_nox_xxx_XorEaxEaxSub_464BA0), (*[0]byte)(cptr_nox_xxx_movEax1Sub_4661C0), cptr_nox_xxx_inventroryOnHovewerSub_4667E0)
	w456 := nox_window_new(dword_5d4594_1062452, 40, 0, 0, 563, 224, (*[0]byte)(cptr_sub_466220))
	dword_5d4594_1062456 = uint32(uintptr(unsafe.Pointer(w456)))
	nox_window_set_all_funcs(w456, (*[0]byte)(cptr_sub_464BD0), (*[0]byte)(cptr_nox_xxx_inventoryDrawAllMB_463430), cptr_sub_466620)
	w456.draw_data.style |= 0x100
	w472 := nox_window_new(dword_5d4594_1062452, 40, 0, 0, 1, 1, nil)
	*memmap.PtrUint32(0x5D4594, 1062472) = uint32(uintptr(unsafe.Pointer(w472)))
	nox_window_set_all_funcs(w472, (*[0]byte)(cptr_sub_464BD0), (*[0]byte)(cptr_nox_xxx_movEax1Sub_4661C0), nil)
	w468 := nox_window_new(w456, 40, 173, 174, 50, 50, nil)
	dword_5d4594_1062468 = uint32(uintptr(unsafe.Pointer(w468)))
	nox_window_set_all_funcs(w468, (*[0]byte)(cptr_sub_464770), (*[0]byte)(cptr_sub_4625D0), cptr_sub_4661D0)
	w468.draw_data.style |= 0x100
	if sub_466950(int32(dword_5d4594_1062456)) == 0 {
		return 0
	}
	if sub_466C40(int32(dword_5d4594_1062456)) == 0 {
		return 0
	}
	if sub_466ED0((*nox_window)(intPtr(int32(dword_5d4594_1062456)))) == 0 {
		return 0
	}
	nox_win_unk5 = nox_window_new(nil, 0x408|NOX_WIN_LAYER_BACK, -1, nox_win_height-127, 111, 127, nil)
	if nox_win_unk5 == nil {
		return 0
	}
	nox_window_set_all_funcs(nox_win_unk5, (*[0]byte)(cptr_nox_xxx_inventoryWndProc_464BB0), (*[0]byte)(cptr_nox_xxx_inventoryDrawProc_466580), nil)
	csCW, free_csCW := cStr("CurrentWeapon")
	v3 := nox_xxx_gLoadImg_42F970(csCW)
	free_csCW()
	nox_xxx_wndSetIcon_46AE60((*gui.Window)(unsafe.Pointer(nox_win_unk5)), int32(uintptr(unsafe.Pointer(v3))))
	csCWL, free_csCWL := cStr("CurrentWeaponLit")
	v4 := nox_xxx_gLoadImg_42F970(csCWL)
	free_csCWL()
	nox_xxx_wndSetIconLit_46AEA0((*gui.Window)(unsafe.Pointer(nox_win_unk5)), int32(uintptr(unsafe.Pointer(v4))))
	nox_xxx_wndSetOffsetMB_46AE40(int32(uintptr(unsafe.Pointer(nox_win_unk5))), -1, 0)
	nox_win_init_cur_weapon(nox_win_unk5, 24, 51, 53, 53)
	sub_471160(nox_win_unk5, 79, 40, 20, 127)
	sub_470D70()
	v5 := nox_window_new(nox_win_unk5, 8, 5, 11, 28, 29, nil)
	nox_window_set_all_funcs(v5, (*[0]byte)(cptr_sub_466550), (*[0]byte)(cptr_nox_xxx_movEax1Sub_4661C0), cptr_sub_466160)
	cMemset(unsafe.Pointer(&nox_client_inventory_grid_1050020[0]), 0, uint32(sizeof_nox_inventory_cell_t*NOX_INVENTORY_CELLS_MAX))

	lookupTT := func(name string) int32 {
		cs, free_cs := cStr(name)
		r := nox_xxx_getTTByNameSpriteMB_44CFC0(cs)
		free_cs()
		return int32(r)
	}
	if dword_5d4594_1062560 == 0 {
		dword_5d4594_1062560 = uint32(lookupTT("Gold"))
		*memmap.PtrUint32(0x5D4594, 1049728) = uint32(lookupTT("QuestGoldPile"))
		*memmap.PtrUint32(0x5D4594, 1049724) = uint32(lookupTT("QuestGoldChest"))
	}
	const rowCnt = int(NOX_INVENTORY_ROW_COUNT)
	grid := &nox_client_inventory_grid_1050020
	grid[1*rowCnt-1].field_0 = nox_new_drawable_for_thing(int(dword_5d4594_1062560))
	if grid[rowCnt-1].field_0 != nil {
		grid[rowCnt-1].field_140 = 1
	}
	if dword_5d4594_1062564 == 0 {
		dword_5d4594_1062564 = uint32(lookupTT("Identify"))
	}
	grid[2*rowCnt-1].field_0 = nox_new_drawable_for_thing(int(dword_5d4594_1062564))
	if grid[2*rowCnt-1].field_0 != nil {
		grid[2*rowCnt-1].field_140 = 1
	}
	if dword_5d4594_1062556 == 0 {
		dword_5d4594_1062556 = uint32(lookupTT("AutoMap"))
	}
	grid[3*rowCnt-1].field_0 = nox_new_drawable_for_thing(int(dword_5d4594_1062556))
	if grid[3*rowCnt-1].field_0 != nil {
		grid[3*rowCnt-1].field_140 = 1
	}
	return int32(dword_5d4594_1062456)
}

func sub_466220(a1 int32, a2 int32, a3 *nox_window, a4 int32) int32 {
	w508 := u32Ptr(uint32(dword_5d4594_1062508))
	sliderMax := func() uint32 {
		return (*gui.SliderData)((*nox_window)(w508).widget_data).Max
	}
	if a2 == 16391 {
		switch nox_xxx_wndGetID_46B0A0(a3) {
		case 9102:
			v5 := int32(0)
			if d := int32(dword_5d4594_1062512) - 25; d >= 0 {
				v5 = d - d%50
			}
			dword_5d4594_1062512 = uint32(v5)
			c301_call94((*nox_window)(w508), 16394, int32(int32(sliderMax())-v5), 0)
			nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
			return 0
		case 9103:
			v6 := int32(dword_5d4594_1062512) + 50
			maxv := int32(sliderMax())
			var v7 int32
			if v6 <= maxv {
				v7 = v6 - v6%50
			} else {
				v7 = maxv
			}
			dword_5d4594_1062512 = uint32(v7)
			c301_call94((*nox_window)(w508), 16394, int32(maxv-v7), 0)
			nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
			return 0
		case 9105:
			v8 := int32(sub_469FA0()) - 150
			if dword_5d4594_1049864 == 5 {
				return 0
			}
			if v8 < 0 {
				v8 = 0
			}
			*memmap.PtrUint8(0x5D4594, 1049869) = 1
			dword_5d4594_1062516 = dword_5d4594_1062512
			dword_5d4594_1062512 = dword_5d4594_1062520
			c301_call94((*nox_window)(w508), 16395, 0, int32(v8))
			c301_call94((*nox_window)(w508), 16394, int32(sliderMax()-uint32(dword_5d4594_1062512)), 0)
			nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(dword_5d4594_1062528))), int32(memmap.Int32(0x5D4594, 1049980)))
			sub_46AEC0((*gui.Window)(intPtr(int32(dword_5d4594_1062528))), int32(memmap.Int32(0x5D4594, 1049984)))
			nox_xxx_wndSetID_46B080((*nox_window)(u32Ptr(uint32(dword_5d4594_1062528))), 9106)
			return 0
		case 9106:
			*memmap.PtrUint8(0x5D4594, 1049869) = 0
			dword_5d4594_1062520 = dword_5d4594_1062512
			dword_5d4594_1062512 = dword_5d4594_1062516
			c301_call94((*nox_window)(w508), 16395, 0, 850)
			c301_call94((*nox_window)(w508), 16394, int32(sliderMax()-uint32(dword_5d4594_1062512)), 0)
			nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(dword_5d4594_1062528))), 0)
			sub_46AEC0((*gui.Window)(intPtr(int32(dword_5d4594_1062528))), int32(dword_5d4594_1049976))
			nox_xxx_wndSetID_46B080((*nox_window)(u32Ptr(uint32(dword_5d4594_1062528))), 9105)
			return 0
		case 9107:
			if dword_5d4594_1049864 == 5 {
				return 0
			}
			*memmap.PtrUint8(0x5D4594, 1049870) = 1
			nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(dword_5d4594_1062524))), 0)
			sub_46AEC0((*gui.Window)(intPtr(int32(dword_5d4594_1062524))), int32(memmap.Int32(0x5D4594, 1049988)))
			nox_xxx_wndSetID_46B080((*nox_window)(u32Ptr(uint32(dword_5d4594_1062524))), 9108)
			nox_window_set_hidden((*nox_window)(u32Ptr(uint32(dword_5d4594_1062468))), 1)
			return 0
		case 9108:
			if dword_5d4594_1049864 != 5 {
				*memmap.PtrUint8(0x5D4594, 1049870) = 0
				nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(dword_5d4594_1062524))), int32(dword_5d4594_1049992))
				sub_46AEC0((*gui.Window)(intPtr(int32(dword_5d4594_1062524))), int32(dword_5d4594_1049996))
				nox_xxx_wndSetID_46B080((*nox_window)(u32Ptr(uint32(dword_5d4594_1062524))), 9107)
				nox_window_set_hidden((*nox_window)(u32Ptr(uint32(dword_5d4594_1062468))), 0)
			}
			return 0
		case 9111:
			sub_467C10()
			return 0
		default:
			return 0
		}
	} else if a2 == 16393 {
		dword_5d4594_1062512 = uint32(sliderMax() - uint32(a4))
		return 0
	}
	return 0
}

func sub_466550(a1 int32, a2 uint32) int32 {
	if a2 >= 5 {
		if a2 <= 6 {
			return 1
		}
		if a2 == 7 {
			nox_client_toggleInventory_467C60()
			return 1
		}
	}
	return 0
}

func sub_466620(a1 int32, a2 int32, a3 uint32) int32 {
	var a2a int2
	a2a.field_4 = int32(a3 >> 16)
	a2a.field_0 = int32(uint16(a3))
	v3 := sub_466660(a1, &a2a)
	nox_xxx_cursorSetTooltip_4776B0(v3)
	return 1
}

func c301_swprintf_xd(dst *uint16, v int32) {
	noxSwprintfG(unsafe.Pointer(dst), "X %d", v)
}

func c301_swprintf_d(dst *uint16, v int32) {
	noxSwprintfG(unsafe.Pointer(dst), "%d", v)
}
