package legacy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestGUIWindowFuncPtrLayoutAndStability(t *testing.T) {
	var w gui.Window
	var nw nox_window
	require.Equal(t, unsafe.Sizeof(nw), unsafe.Sizeof(w))
	require.Equal(t, uintptr(372), unsafe.Offsetof(nw.field_93))
	require.Equal(t, uintptr(376), unsafe.Offsetof(nw.field_94))
	require.Equal(t, uintptr(380), unsafe.Offsetof(nw.draw_func))
	require.Equal(t, uintptr(384), unsafe.Offsetof(nw.tooltip_func))
	require.Equal(t, uintptr(384), unsafe.Offsetof(w.TooltipFuncPtr))

	procs := []*gui.WindowProcFunc{
		winProc_nox_xxx_menuGameOnButton_445840,
		winProc_sub_4A18E0,
		winProc_nox_xxx_quickBarWnd_45EF50,
		winProc_nox_xxx_wndRadioButtonProcPre_4A93C0,
		winProc_nox_xxx_wndEditProcPre_488710,
	}
	draws := []*gui.WindowDrawCallback{
		winDraw_sub_4A22A0,
		winDraw_nox_xxx_quickBarWarriorDraw_45FDE0,
		winDraw_nox_xxx_quickBarDrawFn_45FBD0,
		winDraw_nox_xxx_bookDrawFn_45C7D0,
	}
	tooltips := []*gui.WindowTooltipFunc{
		winTooltip_sub_466E20,
		winTooltip_nox_xxx_book_45CF00,
		winTooltip_nox_xxx_quickbarButtonBook_45F3F0,
	}

	seen := make(map[uintptr]string)
	for _, p := range procs {
		require.NotNil(t, p)
		addr := uintptr(unsafe.Pointer(p))
		require.NotContains(t, seen, addr)
		seen[addr] = p.Name()
	}
	for _, d := range draws {
		require.NotNil(t, d)
		addr := uintptr(unsafe.Pointer(d))
		require.NotContains(t, seen, addr)
		seen[addr] = d.Name()
	}
	for _, tt := range tooltips {
		require.NotNil(t, tt)
		addr := uintptr(unsafe.Pointer(tt))
		require.NotContains(t, seen, addr)
		seen[addr] = tt.Name()
	}

	// Verify descriptor addresses stay stable across GC cycles.
	beforeProc := uintptr(unsafe.Pointer(winProc_sub_4A18E0))
	beforeDraw := uintptr(unsafe.Pointer(winDraw_sub_4A22A0))
	beforeTip := uintptr(unsafe.Pointer(winTooltip_sub_466E20))
	beforeFocus := uintptr(unsafe.Pointer(focusFuncInputReset))
	runtime.GC()
	runtime.GC()
	require.Equal(t, beforeProc, uintptr(unsafe.Pointer(winProc_sub_4A18E0)))
	require.Equal(t, beforeDraw, uintptr(unsafe.Pointer(winDraw_sub_4A22A0)))
	require.Equal(t, beforeTip, uintptr(unsafe.Pointer(winTooltip_sub_466E20)))
	require.Equal(t, beforeFocus, uintptr(unsafe.Pointer(focusFuncInputReset)))

	// Verify gui_widgets.go init saw non-nil winProc_nox_xxx_wndRadioButtonProcPre_4A93C0.
	require.NotNil(t, Nox_xxx_wndRadioButtonProcPre_4A93C0)
}

func TestLegacyAnimationCallbacks(t *testing.T) {
	var a nox_gui_animation
	require.Equal(t, unsafe.Sizeof(gui.Anim{}), unsafe.Sizeof(a))
	calls := 0
	fn := gui.NewAnimFunc("test_anim", func() int { calls++; return 1 })
	nox_go_set_anim_283(&a, fn, nil)
	view := (*gui.Anim)(unsafe.Pointer(&a))
	require.Same(t, fn, view.Func12Ptr)
	require.Nil(t, view.FncDoneOutPtr)
	view.Func13Ptr = fn
	view.FncDoneInPtr = fn
	require.Same(t, fn, a.fnc_done_in)
	callAnimFuncPtr(a.field_13)
	callAnimFuncPtr(a.fnc_done_out)
	require.Equal(t, 1, calls)
}
