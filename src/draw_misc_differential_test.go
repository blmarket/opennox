package opennox

import (
	"context"
	"image"
	"image/color"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func setupDiffRenderBuf(t testing.TB, c *Client, w, h int) *noximage.Image16 {
	t.Helper()
	origPix := noxPixBuffer.img
	origWinW := nox_win_width
	origWinH := nox_win_height
	origData := c.r.Data()
	rd, freeRD := alloc.New(noxrender.RenderData{})
	img := noximage.NewImage16(image.Rect(0, 0, w, h))
	noxPixBuffer.img = img
	nox_win_width = w
	nox_win_height = h
	c.r.SetData(rd)
	legacy.Set_nox_draw_curDrawData_3799572(rd)
	c.r.SetPixBuffer(img)
	c.r.Data().SetRect3(image.Rect(0, 0, w, h))
	c.r.SetRectFullScreen()
	c.r.Data().SetClip(true)
	t.Cleanup(func() {
		noxPixBuffer.img = origPix
		nox_win_width = origWinW
		nox_win_height = origWinH
		c.r.SetData(origData)
		legacy.Set_nox_draw_curDrawData_3799572(origData)
		if origPix != nil {
			c.r.SetPixBuffer(origPix)
		}
		freeRD()
	})
	return img
}

func countNonZeroPixels16(img *noximage.Image16) int {
	n := 0
	for _, px := range img.Pix {
		if px != 0 {
			n++
		}
	}
	return n
}

func TestDifferentialDrawFade(t *testing.T) {
	_, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 64, 64)

	origDisable := legacy.Get_nox_gameDisableMapDraw_5d4594_2650672()
	origE2E := fadeIsE2EFast
	t.Cleanup(func() {
		c.r.FadeReset()
		legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(origDisable)
		fadeIsE2EFast = origE2E
	})

	// 1. getFadeDuration: E2EFast (10), DevMode (5), Default (25).
	fadeIsE2EFast = func() bool { return true }
	if got := getFadeDuration(); got != 10 {
		t.Fatalf("getFadeDuration(e2e) = %d, want 10", got)
	}
	fadeIsE2EFast = func() bool { return false }
	t.Setenv("NOX_DEV", "true")
	if got := getFadeDuration(); got != 5 {
		t.Fatalf("getFadeDuration(dev) = %d, want 5", got)
	}
	t.Setenv("NOX_DEV", "false")
	if got := getFadeDuration(); got != 25 {
		t.Fatalf("getFadeDuration(default) = %d, want 25", got)
	}

	// 2. fadeDisableGameDraw when FadeOutScreenKey is active vs inactive.
	c.r.FadeReset()
	legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(0)
	c.r.FadeOutScreen(10, false, nil)
	fadeDisableGameDraw()
	if legacy.Get_nox_gameDisableMapDraw_5d4594_2650672() != 0 {
		t.Fatalf("fadeDisableGameDraw should not disable while FadeOut active")
	}
	stopFadeOutScreen()
	fadeDisableGameDraw()
	if legacy.Get_nox_gameDisableMapDraw_5d4594_2650672() != 1 {
		t.Fatalf("fadeDisableGameDraw should disable when FadeOut inactive")
	}

	// 3. sub_44E020 when FadeInScreenKey is active vs inactive.
	c.r.FadeReset()
	legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(0)
	c.r.FadeInScreen(10, false, nil)
	sub_44E020()
	stopFadeInScreen()
	sub_44E020()

	// 4. FadeInScreen when disableMapDraw == 1 (done nil and done non-nil) and == 0.
	c.r.FadeReset()
	legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(1)
	if !c.r.FadeInScreen(5, false, nil) {
		t.Fatalf("FadeInScreen(disabled, nil) = false")
	}
	called := false
	if !c.r.FadeInScreen(5, false, func() { called = true }) || !called {
		t.Fatalf("FadeInScreen(disabled, cb) did not invoke done callback")
	}
	legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(0)
	if !c.r.FadeInScreen(5, false, nil) {
		t.Fatalf("FadeInScreen(enabled) = false")
	}
	if !c.r.CheckFade(noxrender.FadeInScreenKey) {
		t.Fatalf("expected FadeInScreenKey active")
	}

	// 5. nox_video_inFadeTransition_44E0D0: FadeOut -> 1, FadeIn -> 1, disable -> 1, none -> 0.
	c.r.FadeReset()
	legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(0)
	if got := nox_video_inFadeTransition_44E0D0(); got != 0 {
		t.Fatalf("inFadeTransition(none) = %d, want 0", got)
	}
	c.r.FadeOutScreen(5, false, nil)
	if got := nox_video_inFadeTransition_44E0D0(); got != 1 {
		t.Fatalf("inFadeTransition(fadeout) = %d, want 1", got)
	}
	c.r.FadeReset()
	c.r.FadeInScreen(5, false, nil)
	if got := nox_video_inFadeTransition_44E0D0(); got != 1 {
		t.Fatalf("inFadeTransition(fadein) = %d, want 1", got)
	}
	c.r.FadeReset()
	legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(1)
	if got := nox_video_inFadeTransition_44E0D0(); got != 1 {
		t.Fatalf("inFadeTransition(disable) = %d, want 1", got)
	}

	// 6. nox_xxx_cliPlayMapIntro_44E0B0 and Nox_video_stopAllFades44E040.
	nox_xxx_cliPlayMapIntro_44E0B0(1)
	if legacy.Get_nox_gameDisableMapDraw_5d4594_2650672() != 1 {
		t.Fatalf("cliPlayMapIntro should set disableMapDraw=1")
	}
	if !c.r.CheckFade(noxrender.FadeClearScreenKey) {
		t.Fatalf("cliPlayMapIntro should activate FadeClearScreenKey")
	}
	c.Nox_video_stopAllFades44E040()
	if legacy.Get_nox_gameDisableMapDraw_5d4594_2650672() != 0 {
		t.Fatalf("stopAllFades should reset disableMapDraw=0")
	}
	if c.r.CheckFade(noxrender.FadeClearScreenKey) {
		t.Fatalf("stopAllFades should clear FadeClearScreenKey")
	}
	nox_xxx_cliPlayMapIntro_44E0B0(0)
	c.Nox_video_stopAllFades44E040()

	// 7. clientPacketFade both branches (a2=true -> FadeOut, a2=false -> FadeIn).
	c.clientPacketFade(false, true)
	if !c.r.CheckFade(noxrender.FadeOutScreenKey) {
		t.Fatalf("clientPacketFade(a2=true) did not start FadeOutScreen")
	}
	c.Nox_video_stopAllFades44E040()

	c.clientPacketFade(true, false)
	if !c.r.CheckFade(noxrender.FadeInScreenKey) {
		t.Fatalf("clientPacketFade(a2=false) did not start FadeInScreen")
	}
	c.Nox_video_stopAllFades44E040()
}

func TestDifferentialDrawCursor(t *testing.T) {
	_, _ = setupDiffServerClient(t)

	origCursors := noxCursors
	origImgs := nox_images_arr1_787156
	t.Cleanup(func() {
		noxCursors = origCursors
		nox_images_arr1_787156 = origImgs
	})

	cursorNames := []string{
		"CursorSelect",
		"CursorGrab",
		"CursorPickup",
		"CursorTrade",
		"CursorTarget",
		"CursorTalk",
		"CursorIdentify",
		"CursorIdentifyNo",
		"CursorRepair",
		"CursorCreateGame",
		"CursorBusy",
		"CursorBuy",
		"CursorSell",
		"CursorUse",
		"CursorMove",
		"CursorPickupFar",
		"CursorCaution",
	}
	refs := make(map[string]*legacy.ImageRef, len(cursorNames))
	list := make([]*legacy.ImageRef, 0, len(cursorNames))
	for _, name := range cursorNames {
		ref, freeRef := alloc.New(legacy.ImageRef{})
		t.Cleanup(freeRef)
		ref.SetName(name)
		refs[name] = ref
		list = append(list, ref)
	}

	nox_images_arr1_787156 = list
	noxCursors = struct {
		Select     *legacy.ImageRef
		Grab       *legacy.ImageRef
		Pickup     *legacy.ImageRef
		Trade      *legacy.ImageRef
		Talk       *legacy.ImageRef
		Target     *legacy.ImageRef
		Identify   *legacy.ImageRef
		IdentifyNo *legacy.ImageRef
		Repair     *legacy.ImageRef
		CreateGame *legacy.ImageRef
		Busy       *legacy.ImageRef
		Buy        *legacy.ImageRef
		Sell       *legacy.ImageRef
		Use        *legacy.ImageRef
		Move       *legacy.ImageRef
		PickupFar  *legacy.ImageRef
		Caution    *legacy.ImageRef
	}{}

	// First call loads all 17 cursors.
	nox_xxx_cursorLoadAll_477710()
	if noxCursors.Select != refs["CursorSelect"] ||
		noxCursors.Grab != refs["CursorGrab"] ||
		noxCursors.Pickup != refs["CursorPickup"] ||
		noxCursors.Trade != refs["CursorTrade"] ||
		noxCursors.Target != refs["CursorTarget"] ||
		noxCursors.Talk != refs["CursorTalk"] ||
		noxCursors.Identify != refs["CursorIdentify"] ||
		noxCursors.IdentifyNo != refs["CursorIdentifyNo"] ||
		noxCursors.Repair != refs["CursorRepair"] ||
		noxCursors.CreateGame != refs["CursorCreateGame"] ||
		noxCursors.Busy != refs["CursorBusy"] ||
		noxCursors.Buy != refs["CursorBuy"] ||
		noxCursors.Sell != refs["CursorSell"] ||
		noxCursors.Use != refs["CursorUse"] ||
		noxCursors.Move != refs["CursorMove"] ||
		noxCursors.PickupFar != refs["CursorPickupFar"] ||
		noxCursors.Caution != refs["CursorCaution"] {
		t.Fatalf("cursor refs not populated properly")
	}

	// Second call hits early return when Select != nil (does not overwrite Grab).
	noxCursors.Grab = nil
	nox_xxx_cursorLoadAll_477710()
	if noxCursors.Grab != nil {
		t.Fatalf("expected early return when Select != nil")
	}
}

func TestDifferentialSelectCircle(t *testing.T) {
	s, c := setupDiffServerClient(t)
	pix := setupDiffRenderBuf(t, c, 160, 160)

	origSel := legacy.Get_dword_5d4594_1096640()
	t.Cleanup(func() {
		legacy.Set_dword_5d4594_1096640(origSel)
	})

	vp := c.Viewport()
	vp.Screen = image.Rect(0, 0, 160, 160)
	vp.Size = image.Pt(160, 160)
	vp.World = image.Rect(0, 0, 160, 160)

	// 1. Nil selected drawable -> early return, no pixels drawn.
	legacy.Set_dword_5d4594_1096640(nil)
	c.drawSelection(vp)
	if countNonZeroPixels16(pix) != 0 {
		t.Fatalf("expected empty framebuffer for nil selection")
	}

	// 2. drawSelectionCursor(nil) -> early return.
	c.drawSelectionCursor(vp, color.White, nil)
	if countNonZeroPixels16(pix) != 0 {
		t.Fatalf("expected empty framebuffer for nil cursor drawable")
	}

	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	dr.PosVec = image.Pt(80, 80)
	dr.NetCode32 = 999999
	legacy.Set_dword_5d4594_1096640(dr)

	// 3. Hostile unit class (ObjClass&6 != 0 && Sub_495A80 == 0): circle shape, iterate RNG to hit cases 0 & 1.
	s.Rand.Other.Reset(1)
	dr.ObjClass = 2
	dr.Shape.Kind = server.ShapeKindCircle
	dr.Shape.Circle.R = 14
	for i := 0; i < 16; i++ {
		c.drawSelection(vp)
	}
	if countNonZeroPixels16(pix) == 0 {
		t.Fatalf("expected circle selection pixels to be drawn")
	}

	// 4. Non-unit class (else branch): box shape, iterate RNG to hit cases 0, 1, 2.
	c.r.ClearScreen(color.Black)
	s.Rand.Other.Reset(7)
	dr.ObjClass = 0
	dr.Shape.Kind = server.ShapeKindBox
	dr.Shape.Box.W = 20
	dr.Shape.Box.H = 12
	for i := 0; i < 24; i++ {
		c.drawSelection(vp)
	}
	if countNonZeroPixels16(pix) == 0 {
		t.Fatalf("expected box selection pixels to be drawn")
	}

	// 5. ObjClass & 0x200 != 0 -> skips drawSelectionCursor.
	c.r.ClearScreen(color.Black)
	dr.ObjClass = 0x200
	c.drawSelection(vp)
	if countNonZeroPixels16(pix) != 0 {
		t.Fatalf("expected 0x200 class to skip drawing selection cursor")
	}
}

func TestDifferentialDrawDebug(t *testing.T) {
	s, c := setupDiffServerClient(t)
	pix := setupDiffRenderBuf(t, c, 200, 200)
	s.Walls.Init()
	s.AI.Paths.Init(s.Server)
	t.Cleanup(s.AI.Paths.Free)
	saveMemmapBytes(t, 0x5D4594, 2386204, 4)

	vp := c.Viewport()
	vp.Screen = image.Rect(0, 0, 200, 200)
	vp.Size = image.Pt(200, 200)
	vp.World = image.Rect(0, 0, 200, 200)

	// 1. Console commands registered in init(): "extents" and "sight".
	origExtents := noxflags.HasEngine(noxflags.EngineShowExtents)
	origSight := c.Debug.ShowSight
	t.Cleanup(func() {
		if origExtents {
			noxflags.SetEngine(noxflags.EngineShowExtents)
		} else {
			noxflags.UnsetEngine(noxflags.EngineShowExtents)
		}
		c.Debug.ShowSight = origSight
	})
	var cmdExtents, cmdSight *console.Command
	for _, sub := range noxCmdShow.Sub {
		switch sub.Token {
		case "extents":
			cmdExtents = sub
		case "sight":
			cmdSight = sub
		}
	}
	if cmdExtents == nil || cmdSight == nil {
		t.Fatalf("expected show extents and show sight commands to be registered")
	}
	if !cmdExtents.Func(context.Background(), console.New(nil), nil) {
		t.Fatalf("show extents failed")
	}
	if noxflags.HasEngine(noxflags.EngineShowExtents) == origExtents {
		t.Fatalf("show extents did not toggle EngineShowExtents")
	}
	if !cmdSight.Func(context.Background(), console.New(nil), nil) {
		t.Fatalf("show sight failed")
	}
	if c.Debug.ShowSight == origSight {
		t.Fatalf("show sight did not toggle Debug.ShowSight")
	}

	// 2. debugStateStr and debugStateStr2 in-bounds and out-of-bounds.
	if got := debugStateStr2(0); got != "SPECIAL_3" {
		t.Fatalf("debugStateStr2(0) = %q", got)
	}
	if got := debugStateStr2(-1); !strings.HasPrefix(got, "UNK(") {
		t.Fatalf("debugStateStr2(-1) = %q", got)
	}
	if got := debugStateStr2(len(debugStates2)); !strings.HasPrefix(got, "UNK(") {
		t.Fatalf("debugStateStr2(oob) = %q", got)
	}
	if got := debugStateStr(0); got != "IDLE" {
		t.Fatalf("debugStateStr(0) = %q", got)
	}
	if got := debugStateStr(-1); !strings.HasPrefix(got, "UNK(") {
		t.Fatalf("debugStateStr(-1) = %q", got)
	}
	if got := debugStateStr(len(debugStates)); !strings.HasPrefix(got, "UNK(") {
		t.Fatalf("debugStateStr(oob) = %q", got)
	}

	// 3. nox_thing_debug_draw across all 4 class branches + yellow/green + circle/box shapes.
	s.SetFrame(10)
	dr, freeDr := alloc.New(client.Drawable{})
	defer freeDr()
	dr.PosVec = image.Pt(100, 100)
	dr.ZSizeMin = 5
	dr.ZSizeMax = 25
	dr.ZVal = 0

	// Door class (0x80), Field_72 >= Frame -> yellow
	dr.Field_72 = 10
	dr.ObjClass = 0x80
	dr.Field_74_4 = 0
	if res := nox_thing_debug_draw(vp, dr); res != 1 {
		t.Fatalf("debug_draw(door) = %d", res)
	}

	// Monster class (0x2), circle shape, y1 > 0, Field_72 < Frame -> green
	dr.Field_72 = 5
	dr.ObjClass = 0x2
	dr.AnimDir = 1
	dr.AnimInd = 8
	dr.Shape.Kind = server.ShapeKindCircle
	dr.Shape.Circle.R = 12
	if res := nox_thing_debug_draw(vp, dr); res != 1 {
		t.Fatalf("debug_draw(monster circle) = %d", res)
	}

	// Player class (0x4), box shape, p1.Y > 0
	dr.ObjClass = 0x4
	dr.AnimDir = 2
	dr.AnimInd = 4
	dr.Shape.Kind = server.ShapeKindBox
	dr.Shape.Box.LeftTop = -10
	dr.Shape.Box.LeftBottom = 0
	dr.Shape.Box.LeftBottom2 = 0
	dr.Shape.Box.LeftTop2 = 10
	dr.Shape.Box.RightTop = 0
	dr.Shape.Box.RightBottom = -10
	dr.Shape.Box.RightBottom2 = 10
	dr.Shape.Box.RightTop2 = 0
	if res := nox_thing_debug_draw(vp, dr); res != 1 {
		t.Fatalf("debug_draw(player box) = %d", res)
	}

	// Other class (else branch), y1 <= 0 / p1.Y <= 0
	dr.ObjClass = 0
	dr.PosVec = image.Pt(100, 2)
	dr.ZSizeMin = 10
	dr.Shape.Kind = server.ShapeKindCircle
	nox_thing_debug_draw(vp, dr)
	dr.Shape.Kind = server.ShapeKindBox
	nox_thing_debug_draw(vp, dr)

	if countNonZeroPixels16(pix) == 0 {
		t.Fatalf("expected debug draw to render pixels")
	}

	// 4. drawDebugAI: path points (i==cur, negative point, positive point), wall (Sub_57B500 != -1),
	// and all 7 AI map index flag color branches.
	c.r.ClearScreen(color.Black)
	obj := diffNewServerObj(s)
	obj.ObjClass = 2 // monster
	var mdata server.MonsterUpdateData
	obj.UpdateData = unsafe.Pointer(&mdata)

	n4 := &server.AIVisitNode{X0: 5, Y2: 5}
	n3 := &server.AIVisitNode{X0: 4, Y2: 4, Field4: n4}
	n2 := &server.AIVisitNode{X0: 2, Y2: 2, Field4: n3}
	n1 := &server.AIVisitNode{X0: 1, Y2: 1, Field4: n2}
	startNeg := types.Ptf(-10, -10)
	s.AI.Paths.Sub_50C320(obj, n1, &startNeg)
	pts := s.AI.Paths.Points()
	if len(pts) < 4 {
		t.Fatalf("expected >= 4 AI path points, got %d", len(pts))
	}
	// Ensure loop i=0..len(pts)-2 hits red (i==cur=1), blue (negative at i=0), and yellow (positive at i=2).
	pts[0] = types.Ptf(-10, -10)
	*memmap.PtrInt32(0x5D4594, 2386204) = 1

	// Place a wall at grid (1,1) so Sub_57B500(pt, 0x40) != -1.
	w := s.Walls.CreateAtGrid(image.Pt(1, 1))
	w.Dir0 = 1

	// Populate MapIndex cells with all 7 flag branches.
	flagCells := []struct {
		x, y int
		fl   server.AIMapIndexFlags
	}{
		{2, 1, 0x40},
		{3, 1, 0x2},
		{4, 1, 0x1},
		{5, 1, server.AIIndexElevator},
		{2, 2, 0x400},
		{3, 2, 0x200},
		{4, 2, 0x100},
	}
	for _, fc := range flagCells {
		s.AI.Paths.MapIndex(fc.x, fc.y).Flags8 = fc.fl
	}

	drawDebugAI(vp)
	if countNonZeroPixels16(pix) == 0 {
		t.Fatalf("expected drawDebugAI to render pixels")
	}
}
