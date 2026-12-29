package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/alloc"
)

// Unit tests of C functions of the draws of the bars of the health and the mana, of the
// allocations of the changes of the health, and of the images of the summons. The expected values
// are those of the original C code.

// testFonts237 is a set of fonts of the renderer (of the names, of the pointers of the fonts).
func testFonts237(fonts map[string]unsafe.Pointer) *noxrender.RenderFonts {
	r := &noxrender.RenderFonts{}
	ff := reflect.ValueOf(r).Elem().FieldByName("byName")
	byName := reflect.MakeMap(ff.Type())
	for name, p := range fonts {
		e := reflect.New(ff.Type().Elem().Elem())
		e.Elem().FieldByName("Name").SetString(name)
		e.Elem().FieldByName("Ptr").Set(reflect.ValueOf(p))
		byName.SetMapIndex(reflect.ValueOf(name), e)
	}
	reflect.NewAt(ff.Type(), unsafe.Pointer(ff.UnsafeAddr())).Elem().Set(byName)
	return r
}

func TestHealthBarsSummonsAlloc(t *testing.T) {
	initHandles()
	tg := newTestGUI(t)
	tg.asClient(t)
	var calls []any
	r := &testRender210{calls: &calls, bag: &noxrender.RenderSprites{}}
	rc := &testClient210{testClient: GetClient().(*testClient), r: r}
	oldClient := GetClient
	GetClient = func() Client { return rc }
	t.Cleanup(func() { GetClient = oldClient })
	// The bars: the windows of the bars (of 7, of their values at 4 and 8, and their colors at 12),
	// the player of the client (of its observer flags at 2092 and 3680, or none), the flag of no
	// draws of the map, the size of the screen, and the colors (black, violet, at 944 and 984 of
	// 0x85B3FC) and the flag (at 1096264) of the borders.
	arr := cvar(ctestvar_nox_windows_arr_1093036()).restored(t)
	plr := cvar(ctestvar_dword_8531A0_2576()).restored(t)
	oldDraw := Get_nox_gameDisableMapDraw_5d4594_2650672()
	t.Cleanup(func() { Set_nox_gameDisableMapDraw_5d4594_2650672(oldDraw) })
	width := cvar(ctestvar_nox_win_width()).restored(t)
	height := cvar(ctestvar_nox_win_height()).restored(t)
	black := cvar(ctestvar_nox_color_black_2650656()).restored(t)
	violet := cvar(ctestvar_nox_color_violet_2598268()).restored(t)
	cl944 := cmemmap(0x85B3FC, 944, 4).restored(t)
	cl984 := cmemmap(0x85B3FC, 984, 4).restored(t)
	flag := cvar(ctestvar_dword_5d4594_1096264()).restored(t)
	win := newCmem(t, 404)
	pl := newCmem(t, 3684)
	// The changes of the health: their class and their font (of the fonts of the names, of the
	// pointers of C memory, as their indexes).
	health := cvar(ctestvar_nox_alloc_healthChange_1301772()).restored(t)
	hfont := cvar(ctestvar_dword_5d4594_1301780()).restored(t)
	var fptrs []unsafe.Pointer
	for i := 0; i < 3; i++ {
		fptrs = append(fptrs, newCmem(t, 4).ptr(0))
	}
	fontSets := []*noxrender.RenderFonts{
		testFonts237(nil),
		testFonts237(map[string]unsafe.Pointer{"default": fptrs[0], "large": fptrs[1]}),
		testFonts237(map[string]unsafe.Pointer{"default": fptrs[0], "numbers": fptrs[1], "small": fptrs[2]}),
		testFonts237(map[string]unsafe.Pointer{"numbers": fptrs[2]}),
		testFonts237(map[string]unsafe.Pointer{"numbers": nil, "large": fptrs[0]}),
	}
	fontInd := func(v uint32) any {
		for i, p := range fptrs {
			if v == uint32(uintptr(p)) {
				return []int{i}
			}
		}
		return v
	}
	// The summons: the types of the things (of the indexes from 1), the guides (of the 41 at 70500
	// of 0x587000, of names), and the images of the creatures (of 28 bytes, at 740088).
	names := []string{"Bat", "Wolf", "Ghost", "Imp", "Zombie", "Mimic"}
	testThingTypesNamed(t, GetClient().Cli(), names...)
	guides := cmemmap(0x587000, 70500, 4*41).restored(t)
	imgs := cmemmap(0x5D4594, 740088, 28*42).restored(t)
	var strs testMems
	for _, w := range append([]string{"", "Other", "bat", "Wolf2"}, names...) {
		strs = append(strs, newCstr(t, w))
	}
	var res []any
	for seed := uint64(0); seed < 3000; seed++ {
		rnd := newTestRand(seed)
		// (Of a new slice of the calls of each seed: the results keep them.)
		calls = nil
		r.data = &noxrender.RenderData{}
		r.data.SetColor2(noxcolor.RGBA5551(rnd.Uint32()))
		var ret any
		switch rnd.IntN(4) {
		case 0, 1:
			for i := range arr {
				v := uint8(rnd.Uint32())
				if i%20 < 4 {
					arr[i] = 0
					continue
				}
				arr[i] = v
			}
			ind := []int{0, 0, 1, 1, 2, 3, 6, rnd.IntN(7)}[rnd.IntN(8)]
			win.set32(32, uint32(ind))
			// (Of the values of the bar: of no division by 0 nor of overflows of it.)
			val := func() uint32 {
				return []uint32{0, 1, 0xFFFFFFFF, 24, 47, 48, 49, 96, 100, 0x7FFFFFFF, 0x80000000, uint32(rnd.IntN(200)), rnd.Uint32()}[rnd.IntN(13)]
			}
			v1, v2 := val(), val()
			for v2 == 0 || (int32(48*v1) == -0x80000000 && v2 == 0xFFFFFFFF) {
				v2 = val()
			}
			arr.set32(20*ind+4, v1)
			arr.set32(20*ind+8, v2)
			// (Of a player that is an observer or not, or none.)
			plr.set32(0, 0)
			if rnd.IntN(4) != 0 {
				plr.setPtr(0, pl)
				pl.set32(2092, []uint32{0, 1, 1, 1, 2, rnd.Uint32()}[rnd.IntN(6)])
				pl.set32(3680, []uint32{0, 0, 1, 2, 3, 4, rnd.Uint32()}[rnd.IntN(7)])
			}
			Set_nox_gameDisableMapDraw_5d4594_2650672([]int{0, 0, 0, 1}[rnd.IntN(4)])
			setGameFlags(t, noxflags.GameFlag([]uint32{0, 0, 0, 0, 0, 0x100000, 0x800000, 0x900000, 0x6FFFFF, rnd.Uint32()}[rnd.IntN(10)]))
			size := func() uint32 {
				return []uint32{0, 1, 0xFFFFFFFF, 640, 641, 1024, 0xFFFFFD7F, 0x7FFFFFFF, 0x80000000, uint32(rnd.IntN(2000)), rnd.Uint32()}[rnd.IntN(11)]
			}
			width.set32(0, size())
			height.set32(0, size())
			black.set32(0, rnd.Uint32())
			violet.set32(0, rnd.Uint32())
			cl944.set32(0, rnd.Uint32())
			cl984.set32(0, rnd.Uint32())
			flag.set32(0, []uint32{0, 0, 1, rnd.Uint32()}[rnd.IntN(4)])
			ret = ctest_nox_xxx_drawHealthManaBar_471C00(win.addr(0))
			res = append(res, arr.clone())
		case 2:
			// (Of a set of fonts, of the font of the numbers or not.)
			r.fonts = fontSets[rnd.IntN(len(fontSets))]
			health.set32(0, 0xEE)
			hfont.set32(0, 0xEE)
			v := ctest_nox_xxx_allocArrayHealthChanges_49A5F0()
			h := unsafe.Pointer(uintptr(health.u32(0)))
			name, n, d := classInfo(h)
			alloc.AsClass(h).Free()
			ret = []any{v, h == nil, name, n, d, fontInd(hfont.u32(0))}
		default:
			// (Of the guides of names of none, of some or of all of the types, at random places.)
			for i := 0; i < 41; i++ {
				guides.setPtr(4*i, strs[rnd.IntN(4)])
				if rnd.IntN(8) == 0 {
					guides.setPtr(4*i, strs[rnd.IntN(len(strs))])
				}
			}
			if rnd.IntN(2) == 0 {
				guides.setPtr(4*[]int{0, 1, 39, 40, rnd.IntN(41)}[rnd.IntN(5)], strs[4+rnd.IntN(len(names))])
			}
			for i := range imgs {
				imgs[i] = uint8(rnd.Uint32())
			}
			a1 := int32([]int{-1, 0, 1, 2, 3, 4, 5, 6, 7, 0x10000 + 1, rnd.IntN(8)}[rnd.IntN(11)])
			ret = ctest_nox_xxx_guiDrawSummon_4C2440(a1)
		}
		res = append(res, ret, calls, *r.data)
	}
	// Expected hash reflects keeping nox_windows_arr_1093036[i].win nil (GC-scanned pointer field).
	require.Equal(t, "9c237250402593b644453bfcb3e729d83d1b8e1a", hashResults(res...))
}
