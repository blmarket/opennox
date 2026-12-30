package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/audio"
)

// Functions of lists, rectangles and windows (of GAME1.c, GAME1_1.c, GAME1_2.c, GAME2_1.c,
// GAME2_2.c, GAME2_3.c, GAME3_2.c, MixPatch.c and client__gui__window.c), ported to Go. They keep
// their C names and signatures, for the C code that calls them.

func nox_common_list_getNext_425940(list *nox_list_item_t) *nox_list_item_t {
	// The next item, or nil at the end (an item that is its own field_2: the head of a list).
	it := list.field_0
	if it != nil && it == it.field_2 {
		return nil
	}
	return it
}

func nox_common_list_getNextSafe_4258A0(list *nox_list_item_t) *nox_list_item_t {
	if list == nil {
		return nil
	}
	return nox_common_list_getNext_425940(list)
}

func nox_common_list_getFirstSafe_425890(list *nox_list_item_t) *nox_list_item_t {
	return nox_common_list_getNextSafe_4258A0(list)
}

// listNext is nox_common_list_getNextSafe_4258A0 of any item.
func listNext(p *nox_list_item_t) unsafe.Pointer {
	return unsafe.Pointer(nox_common_list_getNextSafe_4258A0(p))
}

func sub_4168F0(a1 *nox_allowed_user_t) *nox_allowed_user_t {
	return (*nox_allowed_user_t)(listNext((*nox_list_item_t)(unsafe.Pointer(a1))))
}

func sub_416910(a1 *nox_banned_user_t) *nox_banned_user_t {
	return (*nox_banned_user_t)(listNext((*nox_list_item_t)(unsafe.Pointer(a1))))
}

func sub_425A60(a1 *nox_player_team_t) *nox_player_team_t {
	return (*nox_player_team_t)(listNext((*nox_list_item_t)(unsafe.Pointer(a1))))
}

func sub_425BC0(a1 *nox_player_team_t) *nox_player_team_member_t {
	return (*nox_player_team_member_t)(unsafe.Pointer(
		nox_common_list_getFirstSafe_425890((*nox_list_item_t)(unsafe.Pointer(&a1.members)))))
}

func sub_425BE0(a1 *nox_player_team_member_t) *nox_player_team_member_t {
	return (*nox_player_team_member_t)(listNext((*nox_list_item_t)(unsafe.Pointer(a1))))
}

func nox_common_maplist_next_4D09C0(list *nox_map_list_item) *nox_map_list_item {
	return (*nox_map_list_item)(listNext((*nox_list_item_t)(unsafe.Pointer(list))))
}

func sub_427C80(a1, a2 *int4) int32 {
	// Whether the segments intersect, with the 32-bit wraps of C.
	x1, y1, x2, y2 := int32(a1.field_0), int32(a1.field_4), int32(a1.field_8), int32(a1.field_C)
	x3, y3, x4, y4 := int32(a2.field_0), int32(a2.field_4), int32(a2.field_8), int32(a2.field_C)
	dx1, dx2 := x2-x1, x3-x4
	lo, hi := x1, x2
	if dx1 < 0 {
		lo, hi = x2, x1
	}
	if dx2 <= 0 {
		if hi < x3 || x4 < lo {
			return 0
		}
	} else if hi < x4 || x3 < lo {
		return 0
	}
	dy1, dy2 := y2-y1, y3-y4
	lo, hi = y1, y2
	if dy1 < 0 {
		lo, hi = y2, y1
	}
	if dy2 <= 0 {
		if hi < y3 || y4 < lo {
			return 0
		}
	} else if hi < y4 || y3 < lo {
		return 0
	}
	ex, ey := x1-x3, y1-y3
	num := dy2*ex - dx2*ey
	den := dx2*dy1 - dx1*dy2
	if den <= 0 {
		if num > 0 || num < den {
			return 0
		}
	} else if num < 0 || num > den {
		return 0
	}
	num = dx1*ey - dy1*ex
	if den <= 0 {
		return bool2Cint(num <= 0 && num >= den)
	}
	return bool2Cint(num >= 0 && num <= den)
}

func sub_42C360(this *nox_packet_t, a2 *nox_packet_field_t) *nox_packet_field_t {
	a2.next = this.head
	this.head = a2
	return a2
}

func nox_gui_windowCopyDrawData_46AF80(win *nox_window, p unsafe.Pointer) int32 {
	if win == nil {
		return -2
	}
	if p == nil {
		return -3
	}
	n := unsafe.Sizeof(win.draw_data)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&win.draw_data)), n), unsafe.Slice((*byte)(p), n))
	return 0
}

func sub_486E90(a1 *nox_audio_voice_t) int32 {
	ch := a1.field_132
	nox_common_list_remove_425920(unsafe.Pointer(a1))
	ch.field_192--
	ch.field_212++
	nox_common_list_remove_425920(unsafe.Pointer(a1))
	res := int32(ch.field_212 - 1)
	ch.field_212 = uint32(res)
	if res < 0 {
		ch.field_212 = 0
	}
	return int32(res)
}

// listCursorNext moves the cursor *a1 to its next item, if any, and returns it.
func listCursorNext(a1 **int32) *int32 {
	if *a1 != nil {
		*a1 = (*int32)(listNext((*nox_list_item_t)(unsafe.Pointer(*a1))))
	}
	return *a1
}

func sub_487100(a1 **int32) *int32 { return listCursorNext(a1) }

func sub_4875D0(a1 **int32) *int32 { return listCursorNext(a1) }

func sub_4877F0(a1 **int32) *int32 { return listCursorNext(a1) }

// channelVoices is the list of voices of the channel.
func channelVoices(a1 *nox_audio_channel_t) *nox_list_item_t {
	return (*nox_list_item_t)(unsafe.Pointer(&a1.field_200))
}

func sub_4877D0(a1 *nox_audio_channel_t, a2 *int32) *int32 {
	res := (*int32)(unsafe.Pointer(nox_common_list_getFirstSafe_425890(channelVoices(a1))))
	*a2 = int32(uintptr(unsafe.Pointer(res)))
	return res
}

func sub_487810(a1 *nox_audio_channel_t, a2 int32) *int32 {
	// A voice of the channel for a2: a free one, else the one of the lowest priority, the
	// oldest one of them.
	if a2 == -1 {
		a2 = 1
	}
	lowAge, lowPrio, oldPrio := uint32(0xFFFFFFFF), int32(127), int32(127)
	var low, old unsafe.Pointer
	for v := unsafe.Pointer(nox_common_list_getFirstSafe_425890(channelVoices(a1))); v != nil; v = listNext((*nox_list_item_t)(v)) {
		voice := (*nox_audio_voice_t)(v)
		if int32(voice.field_12) != a2 {
			continue
		}
		flags := uint32(voice.field_124)
		if flags&0x15 == 0 {
			return (*int32)(v)
		}
		prio := int32(voice.field_120)
		if flags&1 != 0 {
			if prio < lowPrio {
				lowAge, lowPrio, low = uint32(voice.field_176[1]), prio, v
			} else if prio == lowPrio {
				if age := uint32(voice.field_176[1]); age < lowAge && lowAge-age >= 0x666 {
					lowPrio, low, lowAge = prio, v, age
				}
			}
		} else if prio < oldPrio {
			oldPrio, old = prio, v
		}
	}
	if old == nil || oldPrio > lowPrio {
		return (*int32)(low)
	}
	return (*int32)(old)
}

func sub_487C80(a1 *audio.SampleBufHeader) int32 {
	return int32(uintptr(unsafe.Pointer(a1.FirstChunk())))
}

func nox_xxx_utilRect_49F930(a1, a2, a3 *int4) *int4 {
	// The intersection of a2 and a3 to a1, or nil for none.
	x0, x1 := max(a2.field_0, a3.field_0), min(a2.field_8, a3.field_8)
	if x0 >= x1 {
		return nil
	}
	y0, y1 := max(a2.field_4, a3.field_4), min(a2.field_C, a3.field_C)
	if y0 >= y1 {
		return nil
	}
	a1.field_0, a1.field_4, a1.field_8, a1.field_C = x0, y0, x1, y1
	return a1
}

func sub_9805EB(unit *nox_object_t) *nox_object_t {
	if unit == nil {
		return nil
	}
	for it := unit.inv_first_item; it != nil; it = it.inv_next_item {
		if it.obj_class&0x2000000 != 0 && it.obj_flags == 16 {
			return it
		}
	}
	return nil
}

func nox_window_is_child(a1, a2 *nox_window) int32 {
	if a1 == nil || a2 == nil {
		return 0
	}
	for cur := a2.parent; cur != nil; cur = cur.parent {
		if cur == a1 {
			return 1
		}
	}
	return 0
}
