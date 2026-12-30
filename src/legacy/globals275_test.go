package legacy

import (
	"image"
	"image/color"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

type testRender275 struct {
	*testRender201
}

func (r *testRender275) SetRectFullScreen()                {}
func (r *testRender275) SetInterlacing(enable bool, y int) {}
func (r *testRender275) SetTextSmooting(enabled bool)      {}
func (r *testRender275) ClearPoints()                      {}
func (r *testRender275) AddPointRel(pos image.Point)       { *r.calls = append(*r.calls, "addRel", pos) }
func (r *testRender275) DrawParticles49ED80(mul2 int) bool { return false }
func (r *testRender275) DrawRectFilledAlpha(x, y, w, h int) {
	*r.calls = append(*r.calls, "rectA", x, y, w, h)
}
func (r *testRender275) DrawBorder(x, y, w, h int, cl color.Color) {
	*r.calls = append(*r.calls, "border", x, y, w, h, cl)
}
func (r *testRender275) DrawPointRad(p image.Point, rad int, cl color.Color) {
	*r.calls = append(*r.calls, "ptRad", p, rad, cl)
}
func (r *testRender275) DrawCircleSegment(cx, cy, rad, ang int, cl color.Color) {}
func (r *testRender275) DrawGlow(pos image.Point, cl color.Color, a3, a4 int) {
	*r.calls = append(*r.calls, "glow", pos, cl, a3, a4)
}
func (r *testRender275) FontHeight(fnt font.Face) int     { return 10 }
func (r *testRender275) GetFonts() *noxrender.RenderFonts { return &noxrender.RenderFonts{} }
func (r *testRender275) TabWidth() int                    { return 4 }
func (r *testRender275) SetTabWidth(w int)                {}
func (r *testRender275) GetStringSizeWrappedStyle(fnt font.Face, s string, maxW int) image.Point {
	return image.Pt(len(s)*8, 10)
}
func (r *testRender275) DrawStringHL(fnt font.Face, str string, pos image.Point) int {
	return len(str) * 8
}
func (r *testRender275) DrawStringStyle(fnt font.Face, str string, pos image.Point) int {
	return len(str) * 8
}
func (r *testRender275) DrawStringWrapped(fnt font.Face, s string, rect image.Rectangle) int {
	return len(s) * 8
}
func (r *testRender275) DrawStringWrappedHL(fnt font.Face, s string, rect image.Rectangle) int {
	return len(s) * 8
}
func (r *testRender275) DrawStringWrappedStyle(fnt font.Face, s string, rect image.Rectangle) int {
	return len(s) * 8
}
func (r *testRender275) FadeInScreen(t int, menu bool, done func()) bool { return true }
func (r *testRender275) FadeOutScreen(t int, menu bool, done func()) int { return 0 }
func (r *testRender275) Set_dword_5d4594_3799484(v int)                  { *r.calls = append(*r.calls, "set3799484", v) }
func (r *testRender275) Sub_49F7C0_def_go()                              {}
func (r *testRender275) SetColorMultAndIntensityRGB(cr, cg, cb byte) byte {
	*r.calls = append(*r.calls, "multRGB", cr, cg, cb)
	return 0
}
func (r *testRender275) SetColorMultAndIntensity(cl color.Color) byte {
	*r.calls = append(*r.calls, "mult", cl)
	return 0
}
func (r *testRender275) DrawImage16(img *noxrender.Image, pos image.Point) {
	*r.calls = append(*r.calls, "img16", img != nil, pos)
}
func (r *testRender275) SetTextColor(cl color.Color) {
	*r.calls = append(*r.calls, "textColor", cl)
}
func (r *testRender275) GetStringSizeWrapped(fnt font.Face, s string, maxW int) image.Point {
	return image.Pt(len(s)*8, 10)
}
func (r *testRender275) DrawString(fnt font.Face, str string, pos image.Point) int {
	*r.calls = append(*r.calls, "str", str, pos)
	return len(str) * 8
}

type testClient275 struct {
	*testClient
	r     *testRender275
	sm    *strman.StringManager
	light []uint32
	calls *[]any
	spawn *client.Drawable
}

func (c *testClient275) R2() Render2                      { return c.r }
func (c *testClient275) Strings() *strman.StringManager   { return c.sm }
func (c *testClient275) Sub469920(p image.Point) []uint32 { return c.light }
func (c *testClient275) Nox_xxx_spriteLoadAdd_45A360_drawable(thingInd int, pos image.Point) *client.Drawable {
	*c.calls = append(*c.calls, "loadAdd", thingInd, pos)
	return c.spawn
}
func (c *testClient275) Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr *client.Drawable) {
	*c.calls = append(*c.calls, "delStatic", dr != nil)
}

// TestSmallLegacyFiles275 covers 15 small C files (21 functions):
//   - client__draw__basedraw.c: nox_thing_base_draw
//   - client__draw__armordraw.c: nox_thing_armor_draw, nox_thing_armor_animate_draw
//   - client__draw__slavedraw.c: nox_thing_slave_draw, nox_things_slave_draw_parse
//   - client__draw__staticdraw.c: nox_thing_static_draw, nox_thing_static_random_draw, nox_things_static_random_draw_parse
//   - client__draw__lvupdraw.c: nox_thing_falling_sparks_draw_4B7740
//   - client__draw__partrain.c: nox_thing_levelup_draw, nox_thing_oblivion_up_draw
//   - client__draw__flagdraw.c: nox_thing_flag_draw
//   - client__draw__triggerdraw.c: nox_thing_trigger_draw
//   - common__system__settings.c: sub_409FB0_settings
//   - server__object__pickdrop__pickup.c: nox_xxx_pickupGold_4F3A60_obj_pickup
//   - client__gui__gamewin__gamewin.c: nox_xxx_clientPickup_46C140
//   - client__gui__servopts__advserv.c: sub_4BE2C0
//   - client__gui__guiobs.c: sub_48C980
//   - client__gui__chaticon.c: nox_xxx_guiChatIconLoad_445650
//   - client__gui__guimsg.c: nox_xxx_printCentered_445490
func TestSmallLegacyFiles275(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(200)
	newServerObjs(t, s, 16)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	snd := traceSounds(t, s)

	oldGameFlags := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.UpdatableList = nil
		s.Players.ResetAll()
	})

	tg := newTestGUI(t)
	var drawCalls []any
	r201 := &testRender201{calls: &drawCalls, data: new(noxrender.RenderData), bag: &noxrender.RenderSprites{}}
	cl := &client.Client{GUI: tg.g, Server: s}
	lightMem := newCmem(t, 32)
	rc := &testClient275{
		testClient: &testClient{c: cl},
		r:          &testRender275{testRender201: r201},
		sm:         strman.New(),
		light:      unsafe.Slice((*uint32)(lightMem.ptr(0)), 8),
		calls:      &drawCalls,
	}

	var imgLoads []string
	oldClient, oldImg := GetClient, Nox_xxx_gLoadImg
	oldConn, oldConsole := Nox_client_isConnected, GetConsole
	GetClient = func() Client { return rc }
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		imgLoads = append(imgLoads, name)
		return nil
	}
	Nox_client_isConnected = func() bool { return false }
	cn := console.New(nil)
	GetConsole = func() *console.Console { return cn }
	t.Cleanup(func() {
		GetClient, Nox_xxx_gLoadImg = oldClient, oldImg
		Nox_client_isConnected, GetConsole = oldConn, oldConsole
		cl.Objs.List1 = nil
	})

	var res []any

	// -------------------------------------------------------------------------
	// 1. Static / Slave / Armor / Base / Flag / Trigger draw functions
	// -------------------------------------------------------------------------
	{
		cmemAt(memmap.PtrOff(0x587000, 185464), 4).restored(t).set32(0, 10000)
		vp := newCmem(t, 64)
		vp.set32(0, 10)
		vp.set32(4, 20)
		vp.set32(16, 2)
		vp.set32(20, 4)

		drSize := int(unsafe.Sizeof(client.Drawable{}))
		dr := newCmem(t, drSize)
		dr.set32(12, 30) // pos.x
		dr.set32(16, 40) // pos.y
		dr.set32(112, 0) // flags28
		dr.set32(120, 0) // flags30
		dr.set32(308, 0) // field_77

		// nox_thing_static_draw_t: { void* img }
		staticData := newCmem(t, 8)
		staticData.set32(0, 0)     // img == nil
		dr.setPtr(304, staticData) // field_76

		// nox_thing_static_draw: hidden branch (flags28 & 0x40000 && !(flags30 & 0x1000000))
		dr.set32(112, 0x40000)
		dr.set32(120, 0)
		res = append(res, "static_hidden", ctest_nox_thing_static_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))

		// nox_thing_static_draw: visible branch (img == nil)
		dr.set32(112, 0)
		res = append(res, "static_vis", ctest_nox_thing_static_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))

		// nox_thing_static_random_draw_t: { uint32 count; void** images; }
		imgArr := newCmem(t, 8)
		imgArr.set32(0, 0)
		randData := newCmem(t, 8)
		randData.set32(0, 1)
		randData.setPtr(4, imgArr)
		dr.setPtr(304, randData)
		dr.set32(308, 0)

		res = append(res, "static_rand", ctest_nox_thing_static_random_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
		res = append(res, "slave_draw", ctest_nox_thing_slave_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))

		// nox_thing_armor_draw & nox_thing_armor_animate_draw & nox_thing_base_draw & nox_thing_flag_draw
		// With field_76 = staticData (nil img) and flags28 = 0x40000 so static_draw returns cleanly
		dr.setPtr(304, staticData)
		dr.set32(112, 0x40000)
		res = append(res, "armor_draw", ctest_nox_thing_armor_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
		res = append(res, "base_draw", ctest_nox_thing_base_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))

		// nox_thing_animate_draw_t: { uint32 cnt; uint32 rate; uint32 kind; void** images; }
		animData := newCmem(t, 32)
		animData.set32(0, 1)
		animData.set32(4, 1)
		animData.set32(8, 0)
		animData.setPtr(12, imgArr)
		dr.setPtr(304, animData)
		res = append(res, "armor_anim_draw", ctest_nox_thing_armor_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))

		noxflags.ResetGame()
		res = append(res, "flag_draw_nogf", ctest_nox_thing_flag_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0))))
		noxflags.SetGame(noxflags.GameFlag(128))
		dr.set32(120, 0x1000000)
		res = append(res, "flag_draw_gf", ctest_nox_thing_flag_draw(vp.ptr(0), (*nox_drawable)(dr.ptr(0))))

		// nox_thing_trigger_draw: verify it draws lines into pix buffer
		// shape box fields in nox_drawable (offset 132+):
		dr.setf32(144, -4)
		dr.setf32(148, 4)
		dr.setf32(152, -4)
		dr.setf32(156, 4)
		dr.setf32(160, -4)
		dr.setf32(164, 4)
		dr.setf32(168, -4)
		dr.setf32(172, 4)
		res = append(res, "trigger_draw", ctest_nox_thing_trigger_draw((*noxrender.Viewport)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))), drawCalls)
	}

	// -------------------------------------------------------------------------
	// 2. nox_thing_falling_sparks_draw_4B7740, nox_thing_levelup_draw, nox_thing_oblivion_up_draw
	// -------------------------------------------------------------------------
	{
		g1313708 := cmemAt(memmap.PtrOff(0x5D4594, 1313708), 4).restored(t)
		g1313712 := cmemAt(memmap.PtrOff(0x5D4594, 1313712), 4).restored(t)
		g1313708.set32(0, 1)
		g1313712.set32(0, 2)

		vp := newCmem(t, 64)
		vp.set32(20, 5)
		dr := newCmem(t, int(unsafe.Sizeof(client.Drawable{})))
		dr.set32(12, 100)
		dr.set32(16, 120)

		res = append(res, "levelup_draw", ctest_nox_thing_levelup_draw((*noxrender.Viewport)(intPtr(int32(vp.addr(0)))), (*nox_drawable)(dr.ptr(0))))
		res = append(res, "oblivion_draw", ctest_nox_thing_oblivion_up_draw((*noxrender.Viewport)(intPtr(int32(vp.addr(0)))), (*nox_drawable)(dr.ptr(0))))
	}

	// -------------------------------------------------------------------------
	// 3. sub_409FB0_settings
	// -------------------------------------------------------------------------
	{
		upd := cvar(ctestvar_nox_server_gameSettingsUpdated()).restored(t)
		tbl := cmemAt(memmap.PtrOff(0x5D4594, 3488), 32).restored(t)
		clear(tbl)
		upd.set32(0, 0)

		// Normal set
		ctest_sub_409FB0_settings(0x10, 50)
		res = append(res, "set_50", upd.u32(0), tbl.u16(0), tbl.u16(2), tbl.u16(4))

		// Same value -> no-op
		upd.set32(0, 0)
		ctest_sub_409FB0_settings(0x10, 50)
		res = append(res, "set_same", upd.u32(0))

		// Clamp > 999 to 999
		ctest_sub_409FB0_settings(0x10, 1500)
		res = append(res, "set_clamp", upd.u32(0), tbl.u16(0), tbl.u16(2), tbl.u16(4))
	}

	// -------------------------------------------------------------------------
	// 4. nox_xxx_pickupGold_4F3A60_obj_pickup
	// -------------------------------------------------------------------------
	{
		snd.evs = snd.evs[:0]
		uPlayer := newObject(t)
		setObjServer(t, uPlayer, s)
		uPlayer.set32(8, 4) // ClassPlayer
		udPlayer := newCmem(t, 256)
		pl := s.Players.NewRaw(1)
		udPlayer.setPtr(276-276, nil)
		// Player updateData has player pointer at offset 276
		udPlayerBig := newCmem(t, 300)
		udPlayerBig.set32(276, uint32(uintptr(unsafe.Pointer(pl))))
		uPlayer.setPtr(748, udPlayerBig)
		pl.GoldVal = 100

		uGold := newObject(t)
		setObjServer(t, uGold, s)
		goldInit := newCmem(t, 8)
		goldInit.set32(0, 25)
		uGold.setPtr(692, goldInit)

		rv := ctest_nox_xxx_pickupGold_4F3A60_obj_pickup(int32(uPlayer.addr(0)), int32(uGold.addr(0)), 0)
		res = append(res, "pickup_gold_plr", rv, pl.GoldVal, uGold.u32(16)&0x20 != 0, len(snd.evs))
		_ = udPlayer
	}

	// -------------------------------------------------------------------------
	// 5. nox_xxx_printCentered_445490
	// -------------------------------------------------------------------------
	{
		idx := cvar(ctestvar_dword_5d4594_825736()).restored(t)
		slots := cmemAt(memmap.PtrOff(0x5D4594, 823804), 3*644).restored(t)
		clear(slots)
		idx.set32(0, 2)

		// nil -> no-op
		ctest_nox_xxx_printCentered_445490(nil)
		res = append(res, "pcent_nil", idx.u32(0))

		msg := newCmem(t, 64)
		putUTF16Z(msg, 0, "Hello Center")
		// idx wraps 2 -> 3 -> 0
		ctest_nox_xxx_printCentered_445490(msg.ptr(0))
		res = append(res, "pcent_wrap", idx.u32(0), getUTF16Z(slots, 0), slots.u32(824440-823804), slots[824444-823804])

		// idx advances 0 -> 1
		putUTF16Z(msg, 0, "Second Msg")
		ctest_nox_xxx_printCentered_445490(msg.ptr(0))
		res = append(res, "pcent_1", idx.u32(0), getUTF16Z(slots, 644), slots.u32(644+824440-823804))
	}

	// -------------------------------------------------------------------------
	// 6. nox_xxx_clientPickup_46C140
	// -------------------------------------------------------------------------
	{
		gGold := cmemAt(memmap.PtrOff(0x5D4594, 1064928), 12).restored(t)
		gGold.set32(0, 77)
		gGold.set32(4, 78)
		gGold.set32(8, 79)

		// nil drawable -> no-op
		ctest_nox_xxx_clientPickup_46C140(nil)

		// Matching Gold type -> queues netlist msg (3 bytes: 115 + unitCode)
		dr := newCmem(t, int(unsafe.Sizeof(client.Drawable{})))
		dr.set32(108, 77)
		dr.set32(128, 42)
		ctest_nox_xxx_clientPickup_46C140((*nox_drawable)(dr.ptr(0)))
		res = append(res, "cli_pickup_gold", "ok")
	}

	// -------------------------------------------------------------------------
	// 7. sub_4BE2C0 (advserv.c)
	// -------------------------------------------------------------------------
	{
		v3Buf := cmemAt(memmap.PtrOff(0x5D4594, 526696), 120).restored(t)
		descBuf := cmemAt(memmap.PtrOff(0x5D4594, 1316716), 256).restored(t)
		advWin := cvar(ctestvar_dword_5d4594_1316972()).restored(t)
		clear(descBuf)
		advWin.set32(0, 0)
		rv := ctest_sub_4BE2C0(42)
		res = append(res, "s4BE2C0", rv, v3Buf.u32(74))
	}

	// -------------------------------------------------------------------------
	// 8. sub_48C980 (guiobs.c) & nox_xxx_guiChatIconLoad_445650 (chaticon.c)
	// -------------------------------------------------------------------------
	{
		obsWin := cvar(ctestvar_dword_5d4594_1193712()).restored(t)
		obsImg := cmemAt(memmap.PtrOff(0x5D4594, 1193716), 4).restored(t)
		chatWin := cvar(ctestvar_dword_5d4594_825744()).restored(t)
		chatImg := cmemAt(memmap.PtrOff(0x5D4594, 825748), 4).restored(t)
		_ = obsImg
		_ = chatImg

		imgLoads = imgLoads[:0]
		rObs := ctest_sub_48C980()
		rChat := ctest_nox_xxx_guiChatIconLoad_445650()
		res = append(res, "obs_chat", rObs, obsWin.u32(0) != 0, rChat, chatWin.u32(0) != 0, imgLoads)
	}

	// -------------------------------------------------------------------------
	// 9. nox_things_slave_draw_parse & nox_things_static_random_draw_parse
	// -------------------------------------------------------------------------
	{
		// Empty memfile with count=0 -> returns false or allocates empty struct
		// Layout per legacy/memfile.h: data (0), size (4), cur (8), end (12).
		mf := newCmem(t, 16)
		data := newCmem(t, 16)
		mf.setPtr(0, data)
		mf.set32(4, 16)
		mf.set32(8, 0)
		mf.set32(12, 16)
		obj := newCmem(t, 128)
		attr := newCmem(t, 8)
		copy(attr, "0\x00")
		r1 := ctest_nox_things_static_random_draw_parse((*nox_thing)(obj.ptr(0)), (*nox_memfile)(mf.ptr(0)), attr.ptr(0))
		res = append(res, "parse_statrand", r1, obj.u32(0x54) != 0)
		r2 := ctest_nox_things_slave_draw_parse((*nox_thing)(obj.ptr(0)), (*nox_memfile)(mf.ptr(0)), attr.ptr(0))
		res = append(res, "parse_slave", r2, obj.u32(0x54) != 0, obj.u32(0x60))
	}

	require.Equal(t, "f17daa6184269f9027e8f34e47c2dca631396107", hashResults(res...))
}
