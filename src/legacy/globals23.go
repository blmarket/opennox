package legacy

import "github.com/opennox/opennox/v1/common/memmap"

// Functions that destroy, capture and release windows, ported to Go. They keep their C names and
// signatures, for the C code that calls them.

// destroyWin destroys the window of the global v, and clears it.
func destroyWin(v *uint32) int32 {
	res := int32(nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(*v))))))
	*v = 0
	return res
}

// destroyWinIf destroys the window of the global v (if any), and clears it.
func destroyWinIf(v *uint32) int32 {
	res := int32(*v)
	if res != 0 {
		res = int32(nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(*v))))))
	}
	*v = 0
	return res
}

func nox_xxx_quitDialogNo_445B30() int32 {
	return int32(nox_xxx_wndSetCaptureMain_46ADC0(nox_wnd_quitMenu_825760))
}

func sub_445770() int32 {
	return destroyWin(&dword_5d4594_825744)
}

func sub_49B490() int32 {
	return destroyWin(&dword_5d4594_1303452)
}

func sub_4C34A0() int32 {
	return destroyWin(&dword_5d4594_1321216)
}

func sub_4AE3B0() int32 {
	return destroyWin(&dword_5d4594_1309820)
}

func sub_479D10() int32 {
	nox_xxx_windowDestroyMB_46C4E0((*nox_window)(dword_5d4594_1123524))
	dword_5d4594_1123524 = nil
	dword_5d4594_1123520 = 0
	return 0
}

func nox_xxx_closeP2PTradeWnd_4C12A0() int32 {
	destroyWin(&dword_5d4594_1320940)
	dword_5d4594_1320964 = 0
	return 0
}

func sub_4A2890() int32 {
	res := int32(dword_5d4594_1307716)
	if res != 0 {
		res = destroyWin(&dword_5d4594_1307716)
	}
	return res
}

func sub_4AB470() int32 {
	nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1309748)))))
	nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1309756)))))
	dword_5d4594_1309756 = 0
	dword_5d4594_1309748 = 0
	return 0
}

func sub_455EE0() int32 {
	res := destroyWinIf(&dword_5d4594_1045604)
	*memmap.PtrUint32(0x5D4594, 1045608) = 0
	return res
}

func sub_456240() int32 {
	res := destroyWinIf(&dword_5d4594_1045636)
	dword_5d4594_1045640 = 0
	return res
}

func sub_4557D0(a1 int32) int32 {
	res := a1
	if a1 != 0 {
		return destroyWinIf(&dword_5d4594_1045516)
	}
	dword_5d4594_1045516 = 0
	return res
}

func sub_460660() int32 {
	// Releases the capture of the window, and clears it with the two others, if any of them.
	res := int32(dword_5d4594_1049532)
	if dword_5d4594_1049532 != 0 || memmap.Uint32(0x5D4594, 1047928) != 0 || dword_5d4594_1047932 != 0 {
		nox_xxx_wndClearCaptureMain_46ADE0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1049532)))))
		dword_5d4594_1049532 = 0
		*memmap.PtrUint32(0x5D4594, 1047928) = 0
		dword_5d4594_1047932 = 0
		res = 1
	}
	return res
}

func sub_46A860() int32 {
	res := int32(dword_5d4594_1064856)
	if res != 0 {
		res = destroyWin(&dword_5d4594_1064856)
	}
	dword_5d4594_1064860 = 0
	dword_5d4594_1064864 = 0
	dword_5d4594_1064868 = 0
	*memmap.PtrUint32(0x5D4594, 1064872) = 0
	return res
}

func sub_4C4220() int32 {
	nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1321228)))))
	nox_xxx_windowDestroyMB_46C4E0(winAt((*nox_window)(intPtr(int32(dword_5d4594_1321232)))))
	dword_5d4594_1321228 = 0
	dword_5d4594_1321232 = 0
	dword_5d4594_1321236 = nil
	dword_5d4594_1321240 = nil
	dword_5d4594_1321244 = nil
	dword_5d4594_1321248 = nil
	return 0
}

func sub_48D450() int32 {
	// Destroys the window (out of the stack of windows and of the capture), and clears its values.
	win := winAt((*nox_window)(intPtr(int32(dword_5d4594_1197312))))
	nox_xxx_wnd_46C6E0(win)
	nox_xxx_wndClearCaptureMain_46ADE0(win)
	nox_xxx_windowDestroyMB_46C4E0(win)
	for _, v := range []*uint32{
		&dword_5d4594_1197312, &dword_5d4594_1197316, &dword_5d4594_1197320, &dword_5d4594_1197324,
		&dword_5d4594_1197328, &dword_5d4594_1197332, &dword_5d4594_1197336,
	} {
		*v = 0
	}
	return 0
}
