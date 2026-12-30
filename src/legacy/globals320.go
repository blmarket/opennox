package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/interp"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

func sub_44E110() *uint32 {
	if dword_5d4594_832484 == 0 {
		s, freeS := alloc.CString("default")
		dword_5d4594_832484 = uint32(uintptr(unsafe.Pointer(nox_xxx_guiFontPtrByName_43F360((*int8)(unsafe.Pointer(s))))))
		freeS()
	}
	loadDr := func(dst *uint32, name string) *uint32 {
		v := (*uint32)(unsafe.Pointer(uintptr(*dst)))
		if *dst == 0 {
			s, freeS := alloc.CString(name)
			tid := nox_xxx_getTTByNameSpriteMB_44CFC0((*int8)(unsafe.Pointer(s)))
			freeS()
			v = (*uint32)(unsafe.Pointer(nox_new_drawable_for_thing(tid)))
			*dst = uint32(uintptr(unsafe.Pointer(v)))
		}
		AsDrawableP(unsafe.Pointer(v)).ObjFlags |= 0x1000000
		return v
	}
	loadDr(&dword_5d4594_832496, "GauntletExitB")
	loadDr(&dword_5d4594_832492, "BeholderGenerator")
	loadDr(&dword_5d4594_832500, "Ankh")
	loadDr(&dword_5d4594_832504, "SoulGate")
	loadDr(&dword_5d4594_832508, "SilverKey")
	loadDr(&dword_5d4594_832512, "GoldKey")
	loadDr(&dword_5d4594_832516, "QuestGoldChest")
	loadDr(&dword_5d4594_832520, "QuestGoldPile")
	loadDr(&dword_5d4594_832524, "DunMirChest4")
	loadDr(&dword_5d4594_832528, "WarHammer")
	loadDr(&dword_5d4594_832532, "HastePotion")
	return loadDr(&dword_5d4594_832536, "ConjurerSpellBook")
}

func ptr831236() *uint32 {
	return &dword_5d4594_831236
}

func sub_44E560() *uint32 {
	*memmap.PtrInt32(0x5D4594, 831284) = (int32(nox_win_width) - 640) / 2
	*memmap.PtrInt32(0x5D4594, 831288) = (int32(nox_win_height) - 480) / 2
	result := (*uint32)(unsafe.Pointer(nox_window_new(nil, 56, 0, 0, nox_win_width, nox_win_height, (*[0]byte)(cptr_nox_xxx_wndProc_44E6E0))))
	*ptr831236() = uint32(uintptr(unsafe.Pointer(result)))
	if result != nil {
		nox_xxx_wndSetWindowProc_46B300((*nox_window)(unsafe.Pointer(result)), (*[0]byte)(cptr_nox_client_wndQuestBriefProc_44E630))
		(*nox_window)(unsafe.Pointer(uintptr(*ptr831236()))).draw_data.bg_color = uint32(nox_color_black_2650656)
		fn, freeFn := alloc.CString("Briefing.wnd")
		w := nox_new_window_from_file((*int8)(unsafe.Pointer(fn)), nil)
		freeFn()
		nox_wnd_briefing_831232 = uint32(uintptr(unsafe.Pointer(w)))
		result = (*uint32)(unsafe.Pointer(w))
		if result != nil {
			sub_46B120((*nox_window)(unsafe.Pointer(result)), (*nox_window)(unsafe.Pointer(uintptr(*ptr831236()))))
			nox_window_setPos_46A9B0(
				(*nox_window)(unsafe.Pointer(uintptr(nox_wnd_briefing_831232))),
				int(*memmap.PtrInt32(0x5D4594, 831284)),
				int(*memmap.PtrInt32(0x5D4594, 831288)),
			)
			v1 := nox_xxx_wndGetChildByID_46B0C0((*nox_window)(unsafe.Pointer(uintptr(nox_wnd_briefing_831232))), 1010)
			nox_xxx_wndSetDrawFn_46B340(v1, (*[0]byte)(cptr_sub_44E6F0))
			sub_44E410()
			result = (*uint32)(unsafe.Pointer(uintptr(*ptr831236())))
		}
	}
	return result
}

func nox_client_wndQuestBriefProc_44E630(a1, a2, a3, a4 int32) int32 {
	if *memmap.PtrUint32(0x5D4594, 831248) != 0 && a2 != 18 && a2 != 17 && sub_41D1B0() != 1 {
		sub_450580()
		if dword_5d4594_831220 != 0 {
			if dword_5d4594_831220 == 255 {
				nox_gameDisableMapDraw_5d4594_2650672 = 0
				v2 := client.IntroScreenDuration()
				g320_fade_in_44E320(int32(v2))
				nox_gameDisableMapDraw_5d4594_2650672 = 1
			}
		} else {
			nox_xxx_wndClearCaptureMain_46ADE0((*nox_window)(unsafe.Pointer(uintptr(*ptr831236()))))
			nox_xxx_windowFocus_46B500(nil)
			dword_5d4594_831256 = 1
			nox_savegame_sub_46D580()
		}
		nox_xxx_wndSetWindowProc_46B300((*nox_window)(intPtr(int32(*ptr831236()))), nil)
	}
	return 1
}

func sub_44E6F0(a1 *uint32, xLeft *nox_window_data) int32 {
	f := float32(float64(math.Float32frombits(uint32(dword_5d4594_831276))) - float64(sub_44E8B0()))
	dword_5d4594_831276 = uint32(math.Float32bits(f))
	v2 := nox_float2int(float32(f))
	nox_window_setPos_46A9B0((*nox_window)(unsafe.Pointer(a1)), 0, int(v2))
	nox_client_copyRect_49F6F0(
		int32(*memmap.PtrInt32(0x5D4594, 831284)),
		int32(*memmap.PtrInt32(0x5D4594, 831288)),
		640, 480,
	)
	flags := *memmap.PtrUint8(0x5D4594, 832472)
	if (flags & 1) != 0 {
		sub_44E8E0(int32(uintptr(unsafe.Pointer(a1))), xLeft)
	} else if (flags & 2) != 0 {
		sub_44F0F0(int32(uintptr(unsafe.Pointer(a1))), xLeft)
	} else if (flags & 4) != 0 {
		sub_44F300(int32(uintptr(unsafe.Pointer(a1))), xLeft)
	} else {
		nox_xxx_wndStaticDrawNoImage_488D00((*nox_window)(unsafe.Pointer(a1)), xLeft)
	}
	nox_client_copyRect_49F6F0(0, 0, int32(nox_getBackbufWidth()), int32(nox_getBackbufHeight()))
	if int64(math.Float32frombits(uint32(dword_5d4594_831276))) <= int64(*memmap.PtrInt32(0x5D4594, 831280)) &&
		dword_5d4594_831244 == 1 &&
		sub_44D930() == 0 &&
		(uint64(nox_platform_get_ticks())-*memmap.PtrUint64(0x5D4594, 831292)) > uint64(client.BriefingDurationMS()) &&
		(*memmap.PtrUint32(0x5D4594, 832488) == 1 || (*memmap.PtrUint8(0x5D4594, 832472)&5) == 0) {
		if (*memmap.PtrUint8(0x5D4594, 832472)&2) != 0 && dword_5d4594_832480 != 0 {
			nox_xxx_clientPlaySoundSpecial_452D80(582, 100)
		}
		sub_450580()
		if dword_5d4594_831220 != 0 {
			nox_gameDisableMapDraw_5d4594_2650672 = 0
			v3 := client.IntroScreenDuration()
			g320_fade_in_44E320(int32(v3))
			nox_gameDisableMapDraw_5d4594_2650672 = 1
		} else if dword_5d4594_831256 == 0 {
			nox_xxx_wndClearCaptureMain_46ADE0((*nox_window)(unsafe.Pointer(uintptr(*ptr831236()))))
			dword_5d4594_831256 = 1
			nox_savegame_sub_46D580()
			nox_xxx_wndSetWindowProc_46B300((*nox_window)(intPtr(int32(*ptr831236()))), nil)
		}
		nox_xxx_wndSetDrawFn_46B340((*nox_window)(unsafe.Pointer(a1)), (*[0]byte)(cptr_sub_44E8D0))
	}
	return 1
}

func sub_44E8B0() float64 {
	if dword_5d4594_831220 == 255 {
		return 1.0
	}
	return 0.0
}

func nox_client_lockScreenBriefing_450160(a1 int32, a2 int32, a3 int8) int32 {
	v3 := int32(a1)
	dword_5d4594_831260 = 1
	dword_5d4594_831244 = 1
	pl := asPlayerS((*nox_playerInfo)(unsafe.Pointer(uintptr(dword_8531A0_2576))))
	*memmap.PtrUint32(0x5D4594, 832488) = 0
	*memmap.PtrUint32(0x5D4594, 832472) = 0
	dword_5d4594_831256 = 0
	*memmap.PtrUint8(0x5D4594, 831252) = uint8(v3 + 1)
	var v4 int32
	if dword_8531A0_2576 != 0 {
		v4 = int32(pl.PlayerClass())
	} else {
		v4 = int32(a2)
	}
	w831236 := (*nox_window)(unsafe.Pointer(uintptr(*ptr831236())))
	nox_xxx_wndShowModalMB_46A8C0(w831236)
	nox_xxx_wndSetCaptureMain_46ADC0(w831236)
	nox_xxx_windowFocus_46B500(w831236)
	nox_xxx_wndSetWindowProc_46B300((*nox_window)(intPtr(int32(*ptr831236()))), (*[0]byte)(cptr_nox_client_wndQuestBriefProc_44E630))
	wBrief := (*nox_window)(unsafe.Pointer(uintptr(nox_wnd_briefing_831232)))
	v5 := nox_xxx_wndGetChildByID_46B0C0(wBrief, 1010)

	nox_xxx_wndSetDrawFn_46B340(v5, (*[0]byte)(cptr_sub_44E6F0))
	dword_5d4594_831220 = uint32(a2)
	v15 := (**uint16)(unsafe.Pointer(v5.widget_data))
	var v6 int32
	if v3 == 255 {
		nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(nox_wnd_briefing_831232))), 0)
		g320_call_field_94(v5, 16385, uint32(*memmap.PtrUint32(0x5D4594, 831268)), 0)
		nox_xxx_wndClearFlag_46AD80((*gui.Window)(unsafe.Pointer(v5)), 0x2000)
		dword_5d4594_831240 = uint32(uintptr(unsafe.Pointer(nox_xxx_GetEndgameDialog_578D80())))
		v6 = 24
		dword_5d4594_831220 = 255
	} else if v3 == 254 {
		nox_server_currentMapGetFilename_409B30()
		s1, freeS1 := alloc.CString("GauntletStartMines")
		v7 := nox_xxx_gLoadImg_42F970((*int8)(unsafe.Pointer(s1)))
		freeS1()
		nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(nox_wnd_briefing_831232))), int32(uintptr(unsafe.Pointer(v7))))
		g320_call_field_94(v5, 16385, uint32(uintptr(memmap.PtrOff(0x5D4594, 832540))), 0)
		v6 = 0
		if (uint8(a3) & 1) != 0 {
			*memmap.PtrUint32(0x5D4594, 832472) = 1
			s2, freeS2 := alloc.CString("MenuSystemBG")
			v8 := nox_xxx_gLoadImg_42F970((*int8)(unsafe.Pointer(s2)))
			freeS2()
			nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(nox_wnd_briefing_831232))), int32(uintptr(unsafe.Pointer(v8))))
			nox_client_resetScreenParticles_431510()
			nox_xxx_bookHideMB_45ACA0(1)
		} else if (uint8(a3) & 4) != 0 {
			*memmap.PtrUint32(0x5D4594, 832472) = 4
			s3, freeS3 := alloc.CString("GauntletInstructionBackground")
			v9 := nox_xxx_gLoadImg_42F970((*int8)(unsafe.Pointer(s3)))
			freeS3()
			nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(nox_wnd_briefing_831232))), int32(uintptr(unsafe.Pointer(v9))))
			nox_client_resetScreenParticles_431510()
			nox_xxx_bookHideMB_45ACA0(1)
		} else {
			*memmap.PtrUint32(0x5D4594, 832472) = 2
			nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(nox_wnd_briefing_831232))), int32(*memmap.PtrInt32(0x5D4594, 832460)))
			if *memmap.PtrUint32(0x5D4594, 832464) != 0 {
				g320_call_field_94(v5, 16385, uint32(*memmap.PtrUint32(0x5D4594, 832464)), 0)
			}
			nox_client_resetScreenParticles_431510()
			nox_xxx_bookHideMB_45ACA0(1)
		}
		sub_446780()
		dword_5d4594_831240 = 0
		dword_5d4594_831244 = 1
		dword_5d4594_831224 = 0
	} else {
		v10 := uintptr(32 * (v3 + v4 + 10*v4))
		var v11 uint32
		if a2 != 0 {
			nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(nox_wnd_briefing_831232))), int32(*memmap.PtrUint32(0x5D4594, 831300+v10)))
			g320_call_field_94(v5, 16385, uint32(*memmap.PtrUint32(0x5D4594, 831304+v10)), 0)
			v11 = uint32(*memmap.PtrUint32(0x5D4594, 831308+v10))
			v6 = int32(*memmap.PtrUint32(0x5D4594, 831312+v10))
		} else {
			nox_xxx_wndSetIcon_46AE60((*gui.Window)(intPtr(int32(nox_wnd_briefing_831232))), int32(*memmap.PtrUint32(0x5D4594, 831316+v10)))
			g320_call_field_94(v5, 16385, uint32(*memmap.PtrUint32(0x5D4594, 831320+v10)), 0)
			v11 = uint32(*memmap.PtrUint32(0x5D4594, 831324+v10))
			v6 = int32(*memmap.PtrUint32(0x5D4594, 831328+v10))
		}
		dword_5d4594_831240 = v11
	}
	nox_xxx_drawGetStringSize_43F840(v5.draw_data.font, *v15, nil, (*int32)(memmap.PtrOff(0x5D4594, 831280)), 480)
	sub_46AB20(v5, 640, int32(*memmap.PtrInt32(0x5D4594, 831280)))
	if v3 == 255 {
		dword_5d4594_831276 = 1140457472
		*memmap.PtrInt32(0x5D4594, 831280) = -20 - *memmap.PtrInt32(0x5D4594, 831280)
	} else {
		*memmap.PtrInt32(0x5D4594, 831280) = (480 - int32(nox_xxx_guiFontHeightMB_43F320(v5.draw_data.font)) - *memmap.PtrInt32(0x5D4594, 831280)) / 2
		dword_5d4594_831276 = uint32(math.Float32bits(float32(float64(*memmap.PtrInt32(0x5D4594, 831280)))))
	}
	sub_431290()
	dword_5d4594_831224 = 0
	if a2 != 0 || v3 == 255 {
		if v3 != 254 {
			dword_5d4594_831224 = 1
		}
	} else if pl != nil && uint32(v3) < uint32(len(pl.Briefings)) {
		if pl.Briefings[v3] != 0 {
			nox_xxx_wndClearCaptureMain_46ADE0(w831236)
			dword_5d4594_831256 = 1
			nox_savegame_sub_46D580()
			nox_xxx_wndSetWindowProc_46B300((*nox_window)(intPtr(int32(*ptr831236()))), nil)
		} else {
			dword_5d4594_831224 = 1
			pl.Briefings[v3] = 1
		}
	}
	sub_43DD70(int(v6), 50)
	*memmap.PtrUint64(0x5D4594, 831292) = uint64(nox_platform_get_ticks())
	*memmap.PtrUint32(0x5D4594, 831248) = 0
	v12 := client.IntroScreenDuration()
	g320_fade_out_gmcap(int32(v12))
	result := int32(dword_5d4594_831224)
	if dword_5d4594_831224 != 0 {
		dword_5d4594_831244 = 0
	}
	return result
}

func sub_451850(a2 int32, a3p unsafe.Pointer) int32 {
	a3 := uint32(uintptr(a3p))
	events := soundEvents()
	for i := range events {
		e := &events[i]
		sub_451920(e)
		e.Name = (*byte)(unsafe.Pointer(nox_xxx_getSndName_40AF80(int(i))))
	}
	dword_5d4594_1045420 = a3
	dword_5d4594_1045428 = uint32(a2)
	if a3 != 0 {
		dword_5d4594_1045424 = uint32(uintptr(unsafe.Pointer(sub_4BD340(int32(a3), 0x100000, 200, 0x2000))))
		dword_5d4594_1045436 = uint32(uintptr(unsafe.Pointer(sub_4BD280(200, 576))))
	}
	if dword_5d4594_1045424 == 0 || dword_5d4594_1045420 == 0 || dword_5d4594_1045428 == 0 || dword_5d4594_1045436 == 0 {
		return 0
	}
	nox_common_list_clear_425760((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 840612)))
	sub_4864A0((*interp.TimerGroup)(memmap.PtrOff(0x5D4594, 1045228)))
	(*nox_audio_channel_t)(intPtr(a2)).field_184 = memmap.PtrOff(0x5D4594, 1045228)
	dword_5d4594_1045432 = 1
	return 1
}

func sub_4519C0() {
	if dword_5d4594_1045432 == 0 {
		return
	}
	if *memmap.PtrUint32(0x5D4594, 1045448) != 0 {
		return
	}
	*memmap.PtrUint32(0x5D4594, 1045448) = 1
	sub_486520((*interp.TimerGroup)(dword_587000_127004))
	head := (*soundInstance)(memmap.PtrOff(0x5D4594, 840612))
	generation := memmap.PtrUint32(0x5D4594, 1045440)
	*generation++
	for s := head.Next; s != head; s = s.Next {
		if s.Event.Generation != *generation {
			nox_common_list_clear_425760((*nox_list_item_t)(unsafe.Pointer(&s.Event.List)))
			s.Event.Active = 0
			s.Event.Generation = *generation
		}
		sub_486520((*interp.TimerGroup)(s.Timers.C()))
		if s.State != 4 {
			sub_451BE0(s)
		}
	}
	for s := head.Next; s != head; s = s.Next {
		sub_452510(int32(uintptr(unsafe.Pointer(s))))
	}
	v3 := int32(0)
	first := head.Next
	sub_452010()
	for s := first; s != head; {
		next := s.Next
		if s.Voice == nil || uint32(uintptr(unsafe.Pointer(s))) != uint32((*nox_audio_voice_t)(s.Voice).field_152) {
			sub_4523D0(unsafe.Pointer(s))
		}
		if s.Flags&1 != 0 {
			sub_451FE0(int32(uintptr(unsafe.Pointer(s))))
		} else {
			v3 += int32((33 * (s.Event.Volume.Current >> 16)) >> 14)
			sub_452050(s)
		}
		s = next
	}
	if v3 <= 100 {
		sub_486350((*interp.Timer)(memmap.PtrOff(0x5D4594, 1045228)), 0x4000)
	} else {
		sub_486350((*interp.Timer)(memmap.PtrOff(0x5D4594, 1045228)), int(uint32(0x190000)/uint32(v3)))
	}
	sub_486520((*interp.TimerGroup)(memmap.PtrOff(0x5D4594, 1045228)))
	for s := head.Next; s != head; {
		next := s.Next
		if s.State == 1 {
			addr := int32(uintptr(unsafe.Pointer(s)))
			ptr := (*uint32)(unsafe.Pointer(s))
			sub_451DC0((*soundInstance)(intPtr(addr)))
			s.Ready = uint32(sub_451CA0(ptr))
			for s.Ready == 0 && sub_452120((*soundInstance)(intPtr(addr))) != nil {
				next = s.Next
				sub_451DC0((*soundInstance)(intPtr(addr)))
				s.Ready = uint32(sub_451CA0(ptr))
			}
			s.Ready = uint32(sub_451CA0(ptr))
			if s.Ready == 0 || sub_452490(ptr) == 0 {
				sub_4523D0(unsafe.Pointer(s))
				sub_451FE0(addr)
			}
		}
		s = next
	}
	*memmap.PtrUint32(0x5D4594, 1045448) = 0
}

func soundEvents() *[1023]soundEvent { return memmap.PtrT[[1023]soundEvent](0x5D4594, 840628) }
func soundRanks() *[6][10]nox_list_item_t {
	return memmap.PtrT[[6][10]nox_list_item_t](0x5D4594, 839892)
}

func sub_451CA0(a1 *uint32) int32 {
	s := (*soundInstance)(unsafe.Pointer(a1))
	s.Remaining = s.Count
	if s.Count == 0 || s.Count > uint32(len(s.Order)) {
		return 0
	}
	for i := range s.Order[:s.Count] {
		s.Order[i] = uint32(i)
	}
	s.Index = ^uint32(0)
	return sub_451CF0(a1)
}

func sub_451F30(a1 *soundInstance, a2 int32) int32 {
	s := a1
	if s.Count >= uint32(len(s.Samples)) || uint32(a2) >= uint32(len(s.Event.Samples)) {
		return 0
	}
	id := s.Event.Samples[a2]
	res := sub_4BD470((*nox_audio_sample_cache_t)(unsafe.Pointer(uintptr(dword_5d4594_1045424))), int32(id))
	s.Samples[s.Count] = unsafe.Pointer(res)
	if res == nil {
		return 0
	}
	sub_4BD650(int32(uintptr(unsafe.Pointer(res))))
	s.Count++
	return int32(s.Count)
}

func sub_452050(a1 *soundInstance) {
	s := a1
	e := s.Event
	rank := e.Priority + s.Priority
	bucket := (s.Timers.Timers[0].Current >> 16) / 0x666
	ranks := soundRanks()
	if uint32(rank) >= uint32(len(ranks)) || bucket >= uint32(len(ranks[0])) {
		return
	}
	frame := memmap.Uint32(0x5D4594, 1045444)
	link := (*nox_list_item_t)(unsafe.Pointer(&e.Link))
	if e.Frame == frame {
		if rank < e.Rank || rank == e.Rank && bucket <= e.Bucket {
			return
		}
		nox_common_list_remove_425920(unsafe.Pointer(link))
	} else {
		e.Frame = frame
		sub_425770(unsafe.Pointer(link))
	}
	e.Rank, e.Bucket = rank, bucket
	nox_common_list_append_4258E0(&ranks[rank][bucket], link)
}

func nox_xxx_draw_452300(a1 *uint32) *uint32 {
	if dword_5d4594_1045432 == 0 || dword_587000_126996 == 0 || *a1 == 0 {
		return nil
	}
	v1 := sub_4BD2E0((**uint32)(unsafe.Pointer(uintptr(dword_5d4594_1045436))))
	if v1 == nil {
		sub_452230()
		v1 = sub_4BD2E0((**uint32)(unsafe.Pointer(uintptr(dword_5d4594_1045436))))
		if v1 == nil {
			return nil
		}
	}
	cMemset(unsafe.Pointer(v1), 0, 0x240)
	inst := (*soundInstance)(unsafe.Pointer(v1))
	inst.Event = (*soundEvent)(unsafe.Pointer(a1))
	sub_425770(unsafe.Pointer(v1))
	sub_4864A0((*interp.TimerGroup)(inst.Timers.C()))
	nox_common_list_append_4258E0((*nox_list_item_t)(memmap.PtrOff(0x5D4594, 840612)), (*nox_list_item_t)(unsafe.Pointer(v1)))
	cnt := memmap.PtrUint32(0x587000, 127000)
	inst.ID = *cnt
	*cnt++
	return (*uint32)(unsafe.Pointer(v1))
}

func readSoundString(f *nox_memfile, dst *int8, n int) {
	nox_memfile_read(unsafe.Pointer(dst), 1, int32(n), f)
	endCStr(dst, n)
}

func readSoundSamples(f *nox_memfile, dst *int8, e *soundEvent, stripExtension bool) {
	e.Count = 0
	for {
		n := int(nox_memfile_read_u8(f))
		if n == 0 {
			return
		}
		readSoundString(f, dst, n)
		if stripExtension {
			if dot := cStrrchr(dst, 46); dot != nil {
				*dot = 0
			}
		}
		if e.Count < uint32(len(e.Samples)) {
			e.addSample(int16(sub_486A10((*sortedNameTable142)(intPtr(int32(dword_5d4594_1045420))), unsafe.Pointer(dst))))
		}
	}
}

func findSoundEvent(f *nox_memfile, dst *int8) *soundEvent {
	readSoundString(f, dst, int(nox_memfile_read_u8(f)))
	id := nox_xxx_utilFindSound_40AF50(dst)
	if id == 0 {
		return nil
	}
	return (*soundEvent)(unsafe.Pointer(nox_xxx_draw_452270(int32(id))))
}

func nox_thing_read_AVNT_452890(f *nox_memfile, a2 unsafe.Pointer) int32 {
	dst := (*int8)(a2)
	e := findSoundEvent(f, dst)
	if e == nil {
		nox_thing_skip_AVNT_inner_452B30(f)
		return 1
	}
	for {
		switch nox_memfile_read_u8(f) {
		case 0:
			e.Enabled = 1
			return 1
		case 1:
			e.Priority = int32(nox_memfile_read_u8(f))
		case 2:
			e.Mode = int32(nox_memfile_read_u8(f))
		case 3:
			sub_4862E0((*interp.Timer)(e.Volume.C()), int32(163*int32(nox_memfile_read_u8(f))))
		case 4:
			e.Field56 = int32(nox_memfile_read_u8(f))
		case 5:
			e.Field60 = int32(nox_memfile_read_u8(f))
		case 6:
			e.Field76 = int32(nox_memfile_read_i8(f))
			e.Field80 = int32(nox_memfile_read_i8(f))
		case 7:
			readSoundSamples(f, dst, e, false)
		case 8:
			e.Field68 = uint32(nox_memfile_read_u32(f))
			e.Field72 = uint32(nox_memfile_read_u32(f))
		case 9:
			if delay := nox_memfile_read_i16(f); delay > 0 {
				e.Delay = 15 * uint32(delay)
			}
		case 10:
			e.Field8 = int32(nox_memfile_read_i16(f))
		default:
			return 0
		}
	}
}

func sub_452BD0(a1 *nox_memfile, dst *int8) int32 {
	f := a1
	e := findSoundEvent(f, dst)
	if e == nil {
		memfileAdvance(f, 9)
		for {
			n := nox_memfile_read_u8(f)
			if n == 0 {
				return 1
			}
			memfileAdvance(f, uintptr(n))
		}
	}
	e.Mode = 2
	e.Field8 = int32(nox_memfile_read_i16(f))
	sub_4862E0((*interp.Timer)(e.Volume.C()), int32(163*int32(nox_memfile_read_u8(f))))
	if delay := nox_memfile_read_i16(f); delay > 0 {
		e.Delay = 15 * uint32(delay)
	}
	e.Field56 = int32(nox_memfile_read_i8(f))
	e.Field76 = int32(nox_memfile_read_i8(f))
	e.Field80 = int32(nox_memfile_read_i8(f))
	e.Priority = int32(nox_memfile_read_i8(f))
	if e.Priority >= 3 {
		return 0
	}
	readSoundSamples(f, dst, e, true)
	e.Enabled = 1
	return 1
}

func nox_xxx_clientPlaySoundSpecial_452D80(a1 int32, a2 int32) {
	result := nox_xxx_draw_452270(a1)
	if result == nil {
		return
	}
	v3 := nox_xxx_draw_452300((*uint32)(unsafe.Pointer(result)))
	if v3 == nil {
		return
	}
	sub_452EE0((*soundInstance)(unsafe.Pointer(v3)), a2)
	sub_452510(int32(uintptr(unsafe.Pointer(v3))))
}

func sub_452DC0(a1, a2, a3 int32) {
	result := nox_xxx_draw_452270(a1)
	if result == nil {
		return
	}
	v4 := nox_xxx_draw_452300((*uint32)(unsafe.Pointer(result)))
	if v4 == nil {
		return
	}
	sub_452EE0((*soundInstance)(unsafe.Pointer(v4)), a2)
	sub_452F80((*soundInstance)(unsafe.Pointer(v4)), a3)
	sub_452510(int32(uintptr(unsafe.Pointer(v4))))
}

func sub_452E10(a1, a2, a3 int32) {
	result := nox_xxx_draw_452270(a1)
	if result == nil {
		return
	}
	v4 := nox_xxx_draw_452300((*uint32)(unsafe.Pointer(result)))
	if v4 == nil {
		return
	}
	sub_452EE0((*soundInstance)(unsafe.Pointer(v4)), a2)
	sub_452F80((*soundInstance)(unsafe.Pointer(v4)), a3)
	(*soundInstance)(unsafe.Pointer(v4)).Priority = 2
	sub_452510(int32(uintptr(unsafe.Pointer(v4))))
}
