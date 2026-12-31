package render

import (
	"image"
	"reflect"
	"testing"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/noximage"
)

type fakeSurface struct {
	sz        image.Point
	filter    bool
	updates   [][]uint16
	drawRects []image.Rectangle
	destroyed int
}

func (s *fakeSurface) Size() image.Point {
	return s.sz
}

func (s *fakeSurface) Update(data *noximage.Image16) {
	cp := make([]uint16, len(data.Pix))
	copy(cp, data.Pix)
	s.updates = append(s.updates, cp)
}

func (s *fakeSurface) Draw(vp image.Rectangle) {
	s.drawRects = append(s.drawRects, vp)
}

func (s *fakeSurface) Destroy() {
	s.destroyed++
}

type fakeScreen struct {
	sz             image.Point
	maxSz          image.Point
	modes          []seat.ScreenMode
	gamma          float32
	resizeHandlers []func(image.Point)
	surfaces       []*fakeSurface
	clearCount     int
	presentCount   int
}

func (s *fakeScreen) ScreenSize() image.Point         { return s.sz }
func (s *fakeScreen) ScreenMaxSize() image.Point      { return s.maxSz }
func (s *fakeScreen) ResizeScreen(sz image.Point)     { s.sz = sz }
func (s *fakeScreen) SetScreenMode(m seat.ScreenMode) { s.modes = append(s.modes, m) }
func (s *fakeScreen) SetGamma(v float32)              { s.gamma = v }
func (s *fakeScreen) OnScreenResize(fnc func(image.Point)) {
	s.resizeHandlers = append(s.resizeHandlers, fnc)
}
func (s *fakeScreen) NewSurface(sz image.Point, filter bool) seat.Surface {
	sf := &fakeSurface{sz: sz, filter: filter}
	s.surfaces = append(s.surfaces, sf)
	return sf
}
func (s *fakeScreen) Clear()   { s.clearCount++ }
func (s *fakeScreen) Present() { s.presentCount++ }

func (s *fakeScreen) triggerResize(sz image.Point) {
	s.sz = sz
	for _, fn := range s.resizeHandlers {
		fn(sz)
	}
}

func TestDifferentialRendererLifecycleAndPresent(t *testing.T) {
	sc := &fakeScreen{sz: image.Pt(640, 480), maxSz: image.Pt(1920, 1080)}
	r, err := New(sc)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if r.Ticks() != 0 {
		t.Fatalf("initial Ticks = %d, want 0", r.Ticks())
	}
	if r.WindowMode() != -4 || r.IsFullScreen() {
		t.Fatalf("initial WindowMode=%d IsFullScreen=%v, want -4/false", r.WindowMode(), r.IsFullScreen())
	}
	if !r.GetFiltering() || r.GetStretched() {
		t.Fatalf("initial filtering=%v stretched=%v, want true/false", r.GetFiltering(), r.GetStretched())
	}
	if len(sc.surfaces) != 1 || sc.surfaces[0].sz != image.Pt(640, 480) || !sc.surfaces[0].filter {
		t.Fatalf("unexpected initial surface: %+v", sc.surfaces)
	}

	// Second Init must be a no-op because backbuf is already created.
	if err := r.Init(image.Pt(800, 600)); err != nil {
		t.Fatalf("second Init failed: %v", err)
	}
	if len(sc.surfaces) != 1 {
		t.Fatalf("second Init created extra surface: %d", len(sc.surfaces))
	}

	// Reset returns nil.
	if err := r.Reset(image.Pt(640, 480)); err != nil {
		t.Fatalf("Reset failed: %v", err)
	}

	// OnViewResize fires immediately with zero view, then only when view changes.
	var views []image.Rectangle
	r.OnViewResize(func(v image.Rectangle) {
		views = append(views, v)
	})
	if len(views) != 1 || views[0] != (image.Rectangle{}) {
		t.Fatalf("initial OnViewResize views = %v, want [empty]", views)
	}

	// Present a 640x480 image (matches backbuf size and screen aspect ratio).
	img1 := noximage.NewImage16(image.Rect(0, 0, 640, 480))
	img1.Pix[0] = 0x1234
	img1.Pix[len(img1.Pix)-1] = 0xabcd

	// Present three times so buf allocation, double-buffer swap, and buffer reuse all run.
	for i := 1; i <= 3; i++ {
		img1.Pix[1] = uint16(i)
		r.CopyBuffer(img1)
		if got := r.Ticks(); got != uint(i) {
			t.Fatalf("after present %d: Ticks=%d, want %d", i, got, i)
		}
	}
	if len(sc.surfaces) != 1 {
		t.Fatalf("expected surface reuse, got %d surfaces", len(sc.surfaces))
	}
	sf0 := sc.surfaces[0]
	if len(sf0.updates) != 3 || sf0.updates[2][0] != 0x1234 || sf0.updates[2][1] != 3 || sf0.updates[2][len(img1.Pix)-1] != 0xabcd {
		t.Fatalf("surface updates mismatch: count=%d", len(sf0.updates))
	}
	if len(views) != 2 || views[1] != image.Rect(0, 0, 640, 480) {
		t.Fatalf("views after 3 identical presents = %v, want [empty (0,0)-(640,480)]", views)
	}

	// Changing filtering forces surface destruction and recreation.
	r.SetFiltering(false)
	if r.GetFiltering() {
		t.Fatalf("GetFiltering() = true, want false")
	}
	r.CopyBuffer(img1)
	if len(sc.surfaces) != 2 || sf0.destroyed != 1 {
		t.Fatalf("expected sf0 destroyed once and new surface created; surfaces=%d destroyed=%d", len(sc.surfaces), sf0.destroyed)
	}
	sf1 := sc.surfaces[1]
	if sf1.filter || sf1.sz != image.Pt(640, 480) {
		t.Fatalf("recreated surface mismatch: sz=%v filter=%v", sf1.sz, sf1.filter)
	}

	// Changing image dimensions forces buffer reallocation, surface recreation, and viewport update.
	img2 := noximage.NewImage16(image.Rect(0, 0, 400, 200))
	img2.Pix[0] = 0x55aa
	r.CopyBuffer(img2)
	if len(sc.surfaces) != 3 || sf1.destroyed != 1 {
		t.Fatalf("expected sf1 destroyed and sf2 created; surfaces=%d destroyed=%d", len(sc.surfaces), sf1.destroyed)
	}
	sf2 := sc.surfaces[2]
	if sf2.sz != image.Pt(400, 200) || len(sf2.updates) != 1 || sf2.updates[0][0] != 0x55aa {
		t.Fatalf("sf2 mismatch: sz=%v updates=%d", sf2.sz, len(sf2.updates))
	}
	wantLetterbox := image.Rect(0, 80, 640, 400)
	if views[len(views)-1] != wantLetterbox {
		t.Fatalf("letterbox view = %v, want %v", views[len(views)-1], wantLetterbox)
	}

	// Screen resize invokes the registered OnScreenResize handler -> present(nil).
	r.SetStretched(true)
	prevUpdates := len(sf2.updates)
	prevTicks := r.Ticks()
	sc.triggerResize(image.Pt(800, 600))
	if r.Ticks() != prevTicks+1 {
		t.Fatalf("resize did not increment ticks: got %d, want %d", r.Ticks(), prevTicks+1)
	}
	if len(sf2.updates) != prevUpdates {
		t.Fatalf("present(nil) should not call Update: got %d, want %d", len(sf2.updates), prevUpdates)
	}
	if got := sf2.drawRects[len(sf2.drawRects)-1]; got != image.Rect(0, 0, 800, 600) {
		t.Fatalf("stretched resize draw rect = %v, want (0,0)-(800,600)", got)
	}
	if sc.clearCount != int(r.Ticks()) || sc.presentCount != int(r.Ticks()) {
		t.Fatalf("clear=%d present=%d ticks=%d mismatch", sc.clearCount, sc.presentCount, r.Ticks())
	}
}

func TestDifferentialRendererViewportAndRotation(t *testing.T) {
	sc := &fakeScreen{sz: image.Pt(1000, 500)}
	r, err := New(sc)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	// Pillarbox: 4:3 image on 1000x500 screen -> offx=int(1000-500*4/3)/2=166, vpw=int(500*4/3)=666.
	ratio43 := float32(4) / float32(3)
	got := r.setViewport(ratio43)
	wantPillar := image.Rect(166, 0, 166+666, 500)
	if got != wantPillar {
		t.Fatalf("pillarbox viewport = %v, want %v", got, wantPillar)
	}

	// Letterbox: 4:3 image on 500x1000 screen -> height=int(500/(4/3))=375, offy=(1000-375)/2=312.
	sc.sz = image.Pt(500, 1000)
	got = r.setViewport(ratio43)
	wantLetter := image.Rect(0, 312, 500, 312+375)
	if got != wantLetter {
		t.Fatalf("letterbox viewport = %v, want %v", got, wantLetter)
	}

	// Stretched mode ignores aspect ratio and fills the screen.
	r.SetStretched(true)
	if !r.GetStretched() {
		t.Fatalf("GetStretched() = false, want true")
	}
	if got := r.setViewport(ratio43); got != image.Rect(0, 0, 500, 1000) {
		t.Fatalf("stretched viewport = %v, want (0,0)-(500,1000)", got)
	}
	r.SetStretched(false)

	// Auto-rotation on portrait screen with landscape ratio.
	r.rotate = true
	sc.sz = image.Pt(400, 800)
	got = r.setViewport(2.0)
	if !r.rotated || got != image.Rect(0, 0, 400, 800) {
		t.Fatalf("rotated viewport: rotated=%v rect=%v, want true (0,0)-(400,800)", r.rotated, got)
	}

	// Auto-rotation disabled when screen orientation already matches.
	sc.sz = image.Pt(800, 400)
	got = r.setViewport(2.0)
	if r.rotated || got != image.Rect(0, 0, 800, 400) {
		t.Fatalf("non-rotated viewport: rotated=%v rect=%v, want false (0,0)-(800,400)", r.rotated, got)
	}
}

func TestDifferentialRendererWindowModes(t *testing.T) {
	sc := &fakeScreen{sz: image.Pt(640, 480)}
	r, err := New(sc)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	cases := []struct {
		mode       int
		wantScreen seat.ScreenMode
		wantFS     bool
	}{
		{-1, seat.Fullscreen, true},
		{1, seat.Fullscreen, true},
		{-2, seat.Borderless, true},
		{2, seat.Borderless, true},
		{0, seat.Windowed, false},
		{-3, seat.Windowed, false},
		{-4, seat.Windowed, false},
	}
	for _, tc := range cases {
		sc.modes = nil
		r.SetWindowMode(tc.mode)
		if r.WindowMode() != tc.mode {
			t.Fatalf("mode %d: WindowMode() = %d", tc.mode, r.WindowMode())
		}
		if r.IsFullScreen() != tc.wantFS {
			t.Fatalf("mode %d: IsFullScreen() = %v, want %v", tc.mode, r.IsFullScreen(), tc.wantFS)
		}
		if !reflect.DeepEqual(sc.modes, []seat.ScreenMode{tc.wantScreen}) {
			t.Fatalf("mode %d: SetScreenMode calls = %v, want [%v]", tc.mode, sc.modes, tc.wantScreen)
		}
	}

	// Toggle from windowed (default borderless=false) -> fullscreen (-1) -> windowed (-3) -> fullscreen (-1).
	r.SetWindowMode(-4)
	r.borderless = false
	r.ToggleWindowMode()
	if r.WindowMode() != -1 || !r.IsFullScreen() {
		t.Fatalf("toggle from windowed -> %d", r.WindowMode())
	}
	r.ToggleWindowMode()
	if r.WindowMode() != -3 || r.IsFullScreen() || r.borderless {
		t.Fatalf("toggle from -1 -> mode=%d borderless=%v", r.WindowMode(), r.borderless)
	}

	// Toggle from borderless (2) -> windowed (-3, borderless=true) -> borderless (-2).
	r.SetWindowMode(2)
	r.ToggleWindowMode()
	if r.WindowMode() != -3 || r.IsFullScreen() || !r.borderless {
		t.Fatalf("toggle from 2 -> mode=%d borderless=%v", r.WindowMode(), r.borderless)
	}
	r.ToggleWindowMode()
	if r.WindowMode() != -2 || !r.IsFullScreen() {
		t.Fatalf("toggle from windowed(borderless) -> mode=%d", r.WindowMode())
	}
}
