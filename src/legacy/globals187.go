package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/funcptr"
)

type serverSettingFunc = funcptr.Callback[func() int32]

var (
	serverSettingFuncSub454120 = funcptr.New("sub_454120", func() int32 { return int32(sub_454120()) })
	serverSettingFuncSub453750 = funcptr.New("sub_453750", func() int32 { return int32(sub_453750()) })
)

// Functions of the lists of the spells and the objects of the options of the servers, the moves of
// the buttons of the modes of their window, the headings of the ranks, and the sets of the
// settings of the servers, ported to Go. They keep their C names and signatures, for the C code
// that calls them.

func sub_454120() int8 {
	// Shows the buttons (of the ids 1120 to 1133, of the window at 1045484) of the items (of 524
	// bytes, of their titles at 4) of the list box of the spells (of its data at 32 of the window
	// at 1045480) from its first one shown, and hides the ones of no titles. Sets their flag 4 (of
	// their draw data, at 36) for the spells of the titles set in the flags of the spells (at
	// 1045488), and clears it of the others. The low byte of the flags of the last one.
	lst := (*gui.ScrollListBoxData)(winAt((*nox_window)(intPtr(int32(dword_5d4594_1045480)))).widget_data)
	first := int(sub_4A4800(lst))
	const firstButton, lastButton = 1120, 1133
	items := unsafe.Slice(lst.Items, first+(lastButton-firstButton+1))[first:]
	var v6 uint32
	for i := range items {
		v2 := nox_xxx_wndGetChildByID_46B0C0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1045484)))), firstButton+i)
		v3 := 0
		item := &items[i]
		if item.Text[0] != 0 {
			v3 = nox_xxx_spellByTitle_424960((*wchar2_t)(unsafe.Pointer(&item.Text[0])))
			nox_window_set_hidden(v2, 0)
		} else {
			nox_window_set_hidden(v2, 1)
		}
		set := v3 != 0 && sub_454000(int32(uintptr(memmap.PtrOff(0x5D4594, 1045488))), int32(v3)) != 0
		v6 = uint32(v2.draw_data.field_0)
		if set {
			v6 |= 4
		} else {
			v6 &^= 4
		}
		v2.draw_data.field_0 = uint32(v6)
	}
	return int8(v6)
}

func sub_453750() int8 {
	// Shows the buttons (of the ids 1520 to 1533, of the window at 1045468) of the objects of the
	// indexes (skipping the bits of 0x33) from the first one shown of the list box of the objects
	// (of its data at 32 of the window at 1045464), below the limit (at 1045472 + 4 of the index
	// at 1045460, as a signed int), and hides the others. Sets the flag 4 (of their draw data, at
	// 36) of the shown ones for the objects set (sub_453080), and clears it of the others. The low
	// byte of the flags of the last one, or of the result of its hide.
	v0 := int32(sub_4A4800((*gui.ScrollListBoxData)(winAt((*nox_window)(intPtr(int32(dword_5d4594_1045464)))).widget_data)))
	var v4 uint32
	for i := 1520; i <= 1533; i++ {
		j := nox_xxx_wndGetChildByID_46B0C0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1045468)))), i)
		// (Of the indexes below 32: the C code shifts by them.)
		for (1<<uint32(v0))&0x33 != 0 {
			v0++
		}
		if v0 >= int32(memmap.Uint32(0x5D4594, uintptr(1045472+4*uint32(dword_5d4594_1045460)))) {
			v4 = uint32(nox_window_set_hidden(j, 1))
		} else {
			nox_window_set_hidden(j, 0)
			set := sub_453080(int8(v0)) != 0
			v4 = uint32(j.draw_data.field_0)
			if set {
				v4 |= 4
			} else {
				v4 &^= 4
			}
			j.draw_data.field_0 = uint32(v4)
		}
		v0++
	}
	return int8(v4)
}

func sub_459560(a1 int32) int32 {
	// Moves the buttons of the modes (of the ids 10161 to 10163, of the window at 1046492) other
	// than a1, then the one of a1, to the end of the children of the parent of the one of a1 (at
	// 396), or of the windows of the top of none.
	v1 := nox_xxx_wndGetChildByID_46B0C0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1046492)))), int(a1))
	v2 := v1.parent
	move := func(id int) {
		w := nox_xxx_wndGetChildByID_46B0C0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1046492)))), id)
		sub_46B120(w, nil)
		sub_46B120(w, v2)
	}
	switch a1 {
	case 10161:
		move(10163)
		move(10162)
	case 10162:
		move(10163)
		move(10161)
	case 10163:
		move(10162)
		move(10161)
	}
	sub_46B120(v1, nil)
	return int32(sub_46B120(v1, v2))
}

func sub_46F8F0(a1, a2 int32) *wchar2_t {
	// Sets the headings of the ranks of the column a1 (of the windows at 1090060 + 4*a1, of 5 rows
	// of 8 bytes): a2 lines of the empty texts (at 147124 to 147140), then the player, an empty
	// text (at 147188), the class or the lives, the rank or the health or the score, and the ping
	// or the class, of the mode of the ranks (at 1090120: 1 of the lives, 5 of the ranks). The
	// result of the last set.
	win := func(off uint32) int32 {
		return int32(memmap.Uint32(0x5D4594, uintptr(off+4*uint32(a1))))
	}
	text := func(off uintptr) int32 {
		return int32(uintptr(memmap.PtrOff(0x587000, off)))
	}
	load := func(name string, line int) int32 {
		return int32(uintptr(unsafe.Pointer(nox_strman_loadString_40F1D0(internCStr(name), nil, internCStr(guirankFile), line))))
	}
	for v2 := a2; v2 > 0; v2-- {
		sub_46DC60((*nox_window)(intPtr(win(1090060))), 9, text(147124))
		sub_46DC60((*nox_window)(intPtr(win(1090068))), 9, text(147128))
		sub_46DC60((*nox_window)(intPtr(win(1090076))), 9, text(147132))
		sub_46DC60((*nox_window)(intPtr(win(1090084))), 9, text(147136))
		sub_46DC60((*nox_window)(intPtr(win(1090092))), 9, text(147140))
	}
	sub_46DC60((*nox_window)(intPtr(win(1090060))), 9, load("player", 189))
	sub_46DC60((*nox_window)(intPtr(win(1090068))), 9, text(147188))
	if dword_5d4594_1090120 == 1 {
		sub_46DC60((*nox_window)(intPtr(win(1090076))), 9, load("LivesHeading", 193))
	} else {
		sub_46DC60((*nox_window)(intPtr(win(1090076))), 9, load("class", 195))
	}
	switch {
	case dword_5d4594_1090120 == 5:
		sub_46DC60((*nox_window)(intPtr(win(1090084))), 9, load("rank", 199))
	case dword_5d4594_1090120 == 1:
		sub_46DC60((*nox_window)(intPtr(win(1090084))), 9, load("HealthHeading", 201))
	default:
		sub_46DC60((*nox_window)(intPtr(win(1090084))), 9, load("score", 203))
	}
	if dword_5d4594_1090120 == 1 {
		return sub_46DC60((*nox_window)(intPtr(win(1090092))), 9, load("class", 207))
	}
	return sub_46DC60((*nox_window)(intPtr(win(1090092))), 9, load("ping", 209))
}

func sub_4BDF90(a1 *int32) int32 {
	// Sets the settings of the servers of a1: the flags of the spells (of 20 bytes, at 24), and
	// the bytes (at 44) and the word (at 48) of the flags of the objects; then calls the function
	// (of the table at 180016) of the current list (at 1316704), if any. Its result, or 0.
	s := unsafe.Slice(a1, 13)
	sub_453F70(unsafe.Pointer(&s[6]))
	sub_4535E0(&s[11])
	sub_4535F0(s[12])
	var result int32
	if fnc := (*serverSettingFunc)(*memmap.PtrPtr(0x587000, uintptr(180016+4*uint32(dword_5d4594_1316704)))); fnc != nil {
		result = fnc.Func()()
	}
	return result
}
