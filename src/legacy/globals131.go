package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
)

// Functions of the classes of the types of things of the client, the calls of the functions of
// windows, and the shows and hides of the windows of the observers, the flags and the selections of
// characters, ported to Go. They keep their C names and signatures, for the C code that calls them.

// callField94 calls the function (at 94) of the window p with the event a2 (of the args a3 and a4),
// as the macro nox_window_call_field_94 (of no file and line, for the log).
func callField94(p *nox_window, a2, a3, a4 int) int {
	return nox_window_call_field_94_fnc(p, a2, a3, a4, nil, 0)
}

func sub_44D040(i int32) int32 {
	// Whether the type i of things is of the class 0x400000 (at 32).
	t := nox_get_thing(int(i))
	if t == nil {
		return 0
	}
	return int32(uint32(t.pri_class) >> 22 & 1)
}

func sub_44D060(a1 int32) int32 {
	// Whether the type a1 of things is of the class 0x400000 (at 32), and of the subclasses 0x18 (at 36).
	t := nox_get_thing(int(a1))
	return bool2Cint(t != nil && uint32(t.pri_class)&0x400000 != 0 && uint8(t.sub_class)&0x18 != 0)
}

func sub_44D090(a1 int32) int32 {
	// Whether the type a1 of things is of the classes 0x20400000 (at 32).
	t := nox_get_thing(int(a1))
	return bool2Cint(t != nil && uint32(t.pri_class)&0x20400000 != 0)
}

func sub_46AEE0(a1 *nox_window, a2 int32) int32 {
	// Sets the text a2 of the window a1.
	callField94(a1, 16385, int(a2), 0)
	return 0
}

func sub_46DC00(a1 *nox_window, a2 uint8, a3 int32) int32 {
	// Calls the window a1 with the event 16397, of a3 and a2.
	callField94(a1, 16397, int(a3), int(a2))
	return 1
}

func sub_4379C0() {
	// Calls the window of the list of games with the event 16399, of the page (at 87408) of 1.
	if dword_587000_87408 == 1 {
		callField94(winAt((*nox_window)(intPtr(int32(uint32(nox_wol_wnd_gameList_815012))))), 16399, 0, 0)
	}
}

func sub_455C10() int32 {
	// Hides the window (at 1045604) of the flags, of its flag (at 1045608) reset.
	*memmap.PtrUint32(0x5D4594, 1045608) = 0
	return sub_455A00(0)
}

func sub_4705B0() {
	// Shows the window (at 1090048) of the selections, of its mode (at 1090120) reset.
	if p := dword_5d4594_1090048; p != nil {
		if wndIsShown_nox_xxx_wndIsShown_46ACC0(p) != 0 {
			nox_window_set_hidden(p, 0)
		}
		dword_5d4594_1090120 = 0
		sub_4703F0()
	}
}

func nox_xxx_cliToggleObsWindow_4357A0() int32 {
	// Hides the window of the observers for the player of the client of the flag 1 at 3680, or
	// shows it.
	if pi := dword_8531A0_2576; pi != 0 && uint8(AsPlayerP(intPtr(int32(pi))).Field3680)&1 != 0 {
		return nox_xxx_showObserverWindow_48CA70(0)
	}
	return nox_xxx_showObserverWindow_48CA70(1)
}

func sub_4C4260() {
	// Shows the window (at 1321228) of the selections of characters as modal.
	sub_4C3B70()
	nox_xxx_wndShowModalMB_46A8C0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1321228)))))
	sub_413A00(1)
}
