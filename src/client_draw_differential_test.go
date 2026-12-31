//go:build !server

package opennox

import (
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialClientDrawFindAndLists(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 256, 256)
	c.Objs.Init(64)
	t.Cleanup(c.Objs.Free)
	c.InitDrawableLists()
	t.Cleanup(c.FreeDrawableLists)
	c.Sight.Init(256, 256)
	t.Cleanup(c.Sight.Free)
	s.Walls.Init()
	s.Teams.Reset()
	t.Cleanup(s.Teams.Reset)

	origPlr := c.ClientPlayerUnit()
	origFadeObjs := legacy.Get_nox_client_fadeObjects_80836()
	origFrontWalls := nox_client_drawFrontWalls_80812
	saveMemmapBytes(t, 0x5D4594, 1096448, 4)
	saveMemmapBytes(t, 0x5D4594, 1321524, 4)
	saveMemmapBytes(t, 0x852978, 8, 4)
	shinyImgs, freeShinyImgs := alloc.Make([]noxrender.ImageHandle{}, 1)
	defer freeShinyImgs()
	shinyAnim, freeShinyAnim := alloc.New(legacy.ImageRefAnim{})
	defer freeShinyAnim()
	shinyAnim.ImagesPtr = &shinyImgs[0]
	shinyAnim.ImagesSz = 1
	shinyRef, freeShinyRef := alloc.New(legacy.ImageRef{})
	defer freeShinyRef()
	shinyRef.Field_24 = shinyAnim.C()
	*memmap.PtrPtr(0x5D4594, 1321524) = shinyRef.C()
	t.Cleanup(func() {
		c.setClientPlayerUnit(origPlr)
		legacy.Set_nox_client_fadeObjects_80836(origFadeObjs)
		nox_client_drawFrontWalls_80812 = origFrontWalls
	})

	vp := c.Viewport()
	vp.Screen = image.Rect(0, 0, 256, 256)
	vp.Size = image.Pt(256, 256)
	vp.World = image.Rect(0, 0, 256, 256)

	drawCalls := 0
	drawOK := client.NewDrawFunc("cd_ok", func(vp *noxrender.Viewport, d *client.Drawable) int {
		drawCalls++
		return 1
	})
	drawZero := client.NewDrawFunc("cd_zero", func(vp *noxrender.Viewport, d *client.Drawable) int {
		return 0
	})

	// 1. Nox_drawable_find: clamp negative/overflow grid bounds, skip invisible, skip out-of-radius, pick closest.
	drInvisible := c.Objs.New()
	drInvisible.PosVec = image.Pt(50, 50)
	drInvisible.DrawFuncPtr = nil // Nox_xxx_client_4984B0_drawable -> false
	c.Objs.AddIndex2D(drInvisible)

	drFar := c.Objs.New()
	drFar.PosVec = image.Pt(100, 100)
	drFar.DrawFuncPtr = drawOK
	c.Objs.AddIndex2D(drFar)

	drMid := c.Objs.New()
	drMid.PosVec = image.Pt(60, 50)
	drMid.DrawFuncPtr = drawOK
	c.Objs.AddIndex2D(drMid)

	drNear := c.Objs.New()
	drNear.PosVec = image.Pt(52, 50)
	drNear.DrawFuncPtr = drawOK
	c.Objs.AddIndex2D(drNear)

	// Force all non-nil DrawFuncPtr drawables to pass visibility via sight grid or make drNear player unit.
	// Calling with huge radius clamps xs<0, ys<0, xe>=Index2DSize, ye>=Index2DSize!
	c.setClientPlayerUnit(drNear)
	c.Nox_xxx_drawBlack_496150(vp)
	c.nox_xxx_drawBlack_496150_B()
	if got := c.Nox_drawable_find(image.Pt(50, 50), 20); got != drNear {
		t.Fatalf("Nox_drawable_find(r=20) = %v, want drNear", got)
	}
	// Huge radius covers xs<0, ys<0, xe>=Index2DSize, ye>=Index2DSize clamping.
	_ = c.Nox_drawable_find(image.Pt(50, 50), 99999)
	// Also test drMid closer than drFar (when drMid is visible) and d2 >= r2 skip.
	c.setClientPlayerUnit(drMid)
	if got := c.Nox_drawable_find(image.Pt(58, 50), 10); got != drMid {
		t.Fatalf("Nox_drawable_find(r=10) = %v, want drMid", got)
	}
	// Reverse order: add another closer drawable after drMid in the same bucket to hit d2 < min!
	drCloser := c.Objs.New()
	drCloser.PosVec = image.Pt(59, 50)
	drCloser.DrawFuncPtr = drawOK
	c.Objs.AddIndex2D(drCloser)
	// Make both visible by putting them inside sight polygon (set player at 58,50 and run drawBlack).
	c.setClientPlayerUnit(drMid)
	drMid.PosVec = image.Pt(58, 50)
	c.Nox_xxx_drawBlack_496150(vp)
	c.nox_xxx_drawBlack_496150_B()
	_ = c.Nox_drawable_find(image.Pt(59, 50), 15)

	// 2. sub4745F0: invisible skipped, visible drawn with Flags70&0x40, EngineShowExtents, Field_85 updated.
	s.SetFrame(42)
	noxflags.SetEngine(noxflags.EngineShowExtents)
	drStatic := c.Objs.New()
	var emptyStaticRandData [4]uint32 // count=0 so Sub_476AE0 returns nil safely
	drStatic.PosVec = image.Pt(58, 50)
	drStatic.DrawFuncPtr = legacy.Get_nox_thing_static_random_draw()
	drStatic.DrawData = unsafe.Pointer(&emptyStaticRandData[0])
	drStatic.Flags70Val = 0x40 // shiny spot
	c.setClientPlayerUnit(drStatic)
	c.DrawableList2 = append(c.DrawableList2, drInvisible, drStatic)
	c.sub4745F0(vp)
	if len(c.DrawableList2) != 0 || drStatic.Field_85 != 42 {
		t.Fatalf("sub4745F0 did not process/clear DrawableList2")
	}

	// 3. sub_475F10: invisible skipped, visible drawn with Flags70&0x40, EngineShowExtents, Field_85 updated.
	dr3 := c.Objs.New()
	dr3.PosVec = image.Pt(58, 50)
	dr3.DrawFuncPtr = drawOK
	dr3.Flags70Val = 0x40
	c.setClientPlayerUnit(dr3)
	c.DrawableList3 = append(c.DrawableList3, drInvisible, dr3)
	c.sub_475F10(vp)
	if len(c.DrawableList3) != 0 || dr3.Field_85 != 42 {
		t.Fatalf("sub_475F10 did not process/clear DrawableList3")
	}

	// 4. sub_475FE0: invisible skipped, visible drawn with EngineShowExtents, Field_85 updated.
	dr4 := c.Objs.New()
	dr4.PosVec = image.Pt(58, 50)
	dr4.DrawFuncPtr = drawOK
	c.setClientPlayerUnit(dr4)
	c.DrawableList4 = append(c.DrawableList4, drInvisible, dr4)
	c.sub_475FE0(vp)
	if len(c.DrawableList4) != 0 || dr4.Field_85 != 42 {
		t.Fatalf("sub_475FE0 did not process/clear DrawableList4")
	}

	// 5. sub_476160: int8(byte(ObjClass)) >= 0 and < 0 (door 0x80).
	drDoor1 := c.Objs.New()
	drDoor1.PosVec = image.Pt(40, 40)
	drDoor1.ObjClass = 0x80
	drDoor2 := c.Objs.New()
	drDoor2.PosVec = image.Pt(40, 80)
	drDoor2.ObjClass = 0x80
	_ = c.sub_476160(drDoor1, drDoor2)
	if !c.sub_476160(drNear, drFar) {
		t.Fatalf("sub_476160 expected drNear < drFar")
	}

	// 6. nox_client_queueWallsDraw, nox_client_drawBackWalls, nox_client_maybeDrawFrontWalls (true & false).
	wallDefInd := diffRegisterWallDef(t, s, "DiffWall", 0)
	wBack := s.Walls.CreateAtGrid(image.Pt(2, 2))
	wBack.Tile1 = byte(wallDefInd)
	wBack.Flags4 = 0
	wFront := s.Walls.CreateAtGrid(image.Pt(4, 2))
	wFront.Tile1 = byte(wallDefInd)
	wFront.Flags4 = wall.FlagFront | wall.Flag1
	c.BackWalls = c.BackWalls[:0]
	c.FrontWalls = c.FrontWalls[:0]
	c.nox_client_queueWallsDraw(vp, 0, 0)
	if len(c.BackWalls) == 0 || len(c.FrontWalls) == 0 {
		t.Fatalf("expected back and front walls queued, got %d / %d", len(c.BackWalls), len(c.FrontWalls))
	}
	c.nox_client_drawBackWalls(vp)
	nox_client_drawFrontWalls_80812 = true
	c.nox_client_maybeDrawFrontWalls(vp)
	// Queue again and test drawFrontWalls == false branch.
	wFront.Flags4 = wall.FlagFront | wall.Flag1
	c.nox_client_queueWallsDraw(vp, 0, 0)
	nox_client_drawFrontWalls_80812 = false
	c.nox_client_maybeDrawFrontWalls(vp)
	if wFront.Flags4.Has(wall.FlagFront) {
		t.Fatalf("expected drawFrontWalls=false to clear FlagFront")
	}

	// 7. nox_xxx_drawAllMB_475810_draw_E:
	// Multiple walls + multiple objects covering:
	// - sort.Slice on DrawableQueue and WallsYyy
	// - wall-before-object, object-before-wall, last wall, last object
	// - Crown skip (dr.TypeIDVal == memmap(1096448), team exists, player in FirstPlayerList has ENCHANT_CROWN)
	// - stale monster skipped (AnimInd=0) & drawn (AnimInd=9)
	// - stale player skipped (!= ClientPlayerUnit) & drawn (== ClientPlayerUnit)
	// - CallDrawFunc == 0 skipped
	// - CallDrawFunc == 1: EngineShowExtents, shiny spot (0x40), Field_85, MinimapAdd (0x400000 & sub&8), Sub_49A6A0 (0x20006).
	s.SetFrame(100)
	s.Teams.Create(1)
	*memmap.PtrUint32(0x5D4594, 1096448) = 777
	plrCrown := c.Objs.New()
	plrCrown.Buffs = 1 << server.ENCHANT_CROWN
	c.Objs.PlayerListAdd(plrCrown)
	t.Cleanup(func() { c.Objs.PlayerListDelete(plrCrown) })

	drCrown := c.Objs.New()
	drCrown.PosVec = image.Pt(10, 10)
	drCrown.TypeIDVal = 777
	drCrown.DrawFuncPtr = drawOK

	drStaleMonSkip := c.Objs.New()
	drStaleMonSkip.PosVec = image.Pt(20, 20)
	drStaleMonSkip.ObjClass = 2
	drStaleMonSkip.Field_72 = 1
	drStaleMonSkip.AnimInd = 0
	drStaleMonSkip.DrawFuncPtr = drawOK

	drStaleMonDraw := c.Objs.New()
	drStaleMonDraw.PosVec = image.Pt(30, 30)
	drStaleMonDraw.ObjClass = 2 | 0x400000
	drStaleMonDraw.ObjSubClass = 8
	drStaleMonDraw.Field_72 = 1
	drStaleMonDraw.AnimInd = 9
	drStaleMonDraw.Flags70Val = 0x40
	drStaleMonDraw.DrawFuncPtr = drawOK

	drStalePlrSkip := c.Objs.New()
	drStalePlrSkip.PosVec = image.Pt(40, 40)
	drStalePlrSkip.ObjClass = 4
	drStalePlrSkip.Field_72 = 1
	drStalePlrSkip.DrawFuncPtr = drawOK

	drStalePlrDraw := c.Objs.New()
	drStalePlrDraw.PosVec = image.Pt(50, 50)
	drStalePlrDraw.ObjClass = 4
	drStalePlrDraw.Field_72 = 1
	drStalePlrDraw.DrawFuncPtr = drawOK
	c.setClientPlayerUnit(drStalePlrDraw)

	drZero := c.Objs.New()
	drZero.PosVec = image.Pt(90, 90)
	drZero.DrawFuncPtr = drawZero

	w1 := s.Walls.CreateAtGrid(image.Pt(1, 1))
	w2 := s.Walls.CreateAtGrid(image.Pt(1, 3))
	c.WallsYyy = append(c.WallsYyy[:0], w2, w1)
	c.DrawableQueue = append(c.DrawableQueue[:0], drZero, drStalePlrDraw, drStalePlrSkip, drStaleMonDraw, drStaleMonSkip, drCrown)
	c.nox_xxx_drawAllMB_475810_draw_E(vp)
	if len(c.DrawableQueue) != 0 || drStaleMonDraw.Field_85 != 100 {
		t.Fatalf("draw_E did not drain queue or update Field_85")
	}

	// 8. sub_4754F0 & nox_xxx_spriteAddQueue_475560_draw: cover all 4 lists + fade/expire paths.
	c.Objs.Free()
	c.Objs.Init(64)
	legacy.Set_nox_client_fadeObjects_80836(1)
	s.SetFrame(200)
	s.SetTickRate(30)

	// List2: static random draw + flag 1 + flag 0x40
	q2 := c.Objs.New()
	q2.PosVec = image.Pt(40, 40)
	q2.DrawFuncPtr = legacy.Get_nox_thing_static_random_draw()
	q2.ObjFlags = 0x41
	c.Objs.AddIndex2D(q2)

	// List3: non-static draw + flag 1
	q3 := c.Objs.New()
	q3.PosVec = image.Pt(40, 40)
	q3.DrawFuncPtr = drawOK
	q3.ObjFlags = 1
	c.Objs.AddIndex2D(q3)

	// List4: flags 0x4000 | 0x40
	q4 := c.Objs.New()
	q4.PosVec = image.Pt(40, 40)
	q4.DrawFuncPtr = drawOK
	q4.ObjFlags = 0x4040
	c.Objs.AddIndex2D(q4)

	// Queue visible (player unit -> Nox_xxx_client_4984B0_drawable true)
	qVis := c.Objs.New()
	qVis.PosVec = image.Pt(40, 40)
	qVis.DrawFuncPtr = drawOK
	c.setClientPlayerUnit(qVis)
	c.Objs.AddIndex2D(qVis)

	// Queue invisible with Field_121 == 0 -> skipped
	qSkip := c.Objs.New()
	qSkip.PosVec = image.Pt(220, 220)
	qSkip.DrawFuncPtr = drawOK
	qSkip.Field_121 = 0
	c.Objs.AddIndex2D(qSkip)

	// Queue invisible with Field_121 == 1, non-unit, non-expired -> Field_120=1, queued
	qFadeOK := c.Objs.New()
	qFadeOK.PosVec = image.Pt(220, 220)
	qFadeOK.DrawFuncPtr = drawOK
	qFadeOK.Field_121 = 1
	qFadeOK.Field_85 = 195
	c.Objs.AddIndex2D(qFadeOK)

	// Queue invisible with Field_121 == 1, expired -> Field_120=0, not queued
	qFadeExp := c.Objs.New()
	qFadeExp.PosVec = image.Pt(220, 220)
	qFadeExp.DrawFuncPtr = drawOK
	qFadeExp.Field_121 = 1
	qFadeExp.Field_85 = 10
	c.Objs.AddIndex2D(qFadeExp)

	// Reset sight grid so (220,220) is NOT visible while qVis IS visible (player unit).
	c.Sight.Free()
	c.Sight.Init(256, 256)
	c.sub_4754F0(vp)
	if len(c.DrawableList2) != 1 || len(c.DrawableList3) != 1 || len(c.DrawableList4) != 1 {
		t.Fatalf("unexpected sub_4754F0 list counts: %d %d %d", len(c.DrawableList2), len(c.DrawableList3), len(c.DrawableList4))
	}
	if len(c.DrawableQueue) != 2 {
		t.Fatalf("expected 2 items in DrawableQueue (qVis + qFadeOK), got %d", len(c.DrawableQueue))
	}
	if qFadeExp.Field_120 != 0 {
		t.Fatalf("expected expired fade drawable to clear Field_120")
	}
}

func TestDifferentialClientDrawLightsAndTiles(t *testing.T) {
	s, c := setupDiffServerClient(t)
	pix := setupDiffRenderBuf(t, c, 256, 256)
	c.Objs.Init(64)
	t.Cleanup(c.Objs.Free)
	c.nox_xxx_initSight_485F80()
	c.nox_xxx_tileInitBuf_430DB0(256, 256)
	t.Cleanup(c.nox_video_freeFloorBuffer_430EC0)

	origPlr := c.ClientPlayerUnit()
	origTex1 := nox_client_texturedFloors_154956
	origTex2 := nox_client_texturedFloors2_154960
	origHiRes := legacy.Get_nox_client_highResFloors_154952()
	origLockHiRes := nox_client_lockHighResFloors_1193152
	saveMemmapBytes(t, 0x5D4594, 1062536, 4)
	saveMemmapBytes(t, 0x587000, 142308, 24)
	saveMemmapBytes(t, 0x85B3FC, 12260, 4*4096)
	t.Cleanup(func() {
		c.setClientPlayerUnit(origPlr)
		nox_client_texturedFloors_154956 = origTex1
		nox_client_texturedFloors2_154960 = origTex2
		legacy.Set_nox_client_highResFloors_154952(origHiRes)
		nox_client_lockHighResFloors_1193152 = origLockHiRes
		legacy.Set_dword_5d4594_1193156(0)
		legacy.Set_dword_5d4594_1193188(0)
	})

	vp := c.Viewport()
	vp.Screen = image.Rect(0, 0, 256, 256)
	vp.Size = image.Pt(256, 256)
	vp.World = image.Rect(0, 0, 256, 256)

	// 1. drawableUpdateLight: all branches.
	dr := c.Objs.New()

	dr.Buffs = 1 << server.ENCHANT_INVULNERABLE
	if !c.drawableUpdateLight(dr) {
		t.Fatalf("invulnerable should return true")
	}
	dr.Buffs = 1 << server.ENCHANT_LIGHT
	if !c.drawableUpdateLight(dr) {
		t.Fatalf("light should return true")
	}
	dr.Buffs = 0
	c.setClientPlayerUnit(dr)
	*memmap.PtrUint8(0x5D4594, 1062536) = 8
	if !c.drawableUpdateLight(dr) {
		t.Fatalf("player with 467430&8 should return true")
	}
	*memmap.PtrUint8(0x5D4594, 1062536) = 0
	dr.ObjClass = 0
	if c.drawableUpdateLight(dr) {
		t.Fatalf("non-monster non-enchant should return false")
	}
	dr.ObjClass = 2
	dr.AnimInd = 10
	if !c.drawableUpdateLight(dr) || dr.LightIntensityU16 != 0 {
		t.Fatalf("dead monster should return true with 0 intensity")
	}
	dr.AnimInd = 0
	for _, sub := range []object.SubClass{1, 2, 4} {
		dr.ObjSubClass = sub
		if !c.drawableUpdateLight(dr) {
			t.Fatalf("monster subclass %d should return true", sub)
		}
	}

	// 2. sub_468F80 & nox_xxx_cliLight16_469140 & sub_4695E0 & sub_4696B0 & sub_4697C0 & sub_484DC0.
	*memmap.PtrInt32(0x587000, 142320) = 0x10000 // < intens (> 1.0<<16) so intens2 > max clamp hits
	*memmap.PtrUint32(0x587000, 142324) = 0x10000
	*memmap.PtrInt32(0x587000, 142308) = 100 << 16
	*memmap.PtrUint32(0x587000, 142312) = 0x10000

	// sub_468F80 with EngineNoSoftLights on
	noxflags.SetEngine(noxflags.EngineNoSoftLights)
	c.sub_468F80(vp)
	if c.tiles.nox_arr2_853BC0[0][0].R != 255<<16 {
		t.Fatalf("EngineNoSoftLights should fill 255<<16")
	}

	// sub_468F80 with EngineNoSoftLights off & 57AF20 != 0
	noxflags.UnsetEngine(noxflags.EngineNoSoftLights)
	origGet57AF20 := clientGet57AF20
	t.Cleanup(func() { clientGet57AF20 = origGet57AF20 })
	clientGet57AF20 = func() int { return 1 }
	c.sub_468F80(vp)
	clientGet57AF20 = origGet57AF20

	// Point light with flicker, max clamp, negative/overflow grid bounds, and flip (both clamp > 0xFF0000 and < 0).
	c.tiles.noxTilesGpx = 0
	c.tiles.noxTilesGpy = 0
	drL := c.Objs.New()
	drL.ObjClass = 0x80000
	drL.ObjFlags = 0x1000000 | 0x4 | 0x20000000
	drL.LightColor = noxrender.RGB{R: 255, G: 255, B: 255}
	drL.SetLightIntensity(200.0) // > max 100 -> hits intens2 > max clamp
	drL.LightIntensityRad = 6000
	drL.Field_42 = 0xFFFF
	drL.PosVec = image.Pt(20, 20)
	c.tiles.nox_arr2_853BC0[1][1] = noxrender.RGB{R: 0xFE0000, G: 0xFE0000, B: 0xFE0000}
	c.nox_xxx_cliLight16_469140(drL) // flicker + positive add -> clamps > 0xFF0000
	drL.ObjFlags = 0x1000000 | 0x4   // without flicker so LightIntensityRad=6000 clamps xmax>W-1 and ymax>H-1
	drL.LightIntensityRad = 6000
	drL.Field_43 = 1
	c.tiles.nox_arr2_853BC0[1][1] = noxrender.RGB{R: 100, G: 100, B: 100}
	c.nox_xxx_cliLight16_469140(drL) // flip=true -> clamps < 0 & clamps xmax/ymax

	// Non-light early return, 57AF20 != 0 early return, low intensity early return.
	drL.Field_43 = 0
	drL.ObjFlags = 0
	drL.ObjClass = 0
	c.nox_xxx_cliLight16_469140(drL) // not a light

	drL.ObjClass = 0x80000
	drL.ObjFlags = 0x1000000 | 0x4
	drL.LightIntensityRad = 100
	drL.LightIntensityU16 = 0 // <= lightMinIntensity*0x10000
	c.nox_xxx_cliLight16_469140(drL)

	drL.SetLightIntensity(200.0)
	clientGet57AF20 = func() int { return 1 }
	c.setClientPlayerUnit(nil)
	c.nox_xxx_cliLight16_469140(drL) // blocked by 57AF20 != 0
	clientGet57AF20 = origGet57AF20

	// Directional cone light (Field_42 != 0xFFFF): populate trig table at 0x85B3FC+12260.
	for i := uintptr(0); i < 4096; i++ {
		ang := float64(i) * (2 * math.Pi / 4096.0)
		*memmap.PtrInt32(0x85B3FC, 12260+4*i) = int32(math.Sin(ang) * 4096.0)
	}
	drL.Field_42 = 0
	drL.LightDir = 0x2000
	drL.LightPenumbra = 0x1000
	drL.PosVec = image.Pt(200, 200)
	drL.LightIntensityRad = 200
	c.nox_xxx_cliLight16_469140(drL)

	// Exercise all 4 vertex Y-sorting branches & v10.Y < v8.Y / v10.Y > v8.Y in sub_4696B0, plus sub_4697C0 & sub_484DC0 edge cases!
	pcl := noxrender.RGB{R: 255, G: 255, B: 255}
	// 1) a1.Y > a2.Y && a2.Y <= a3.Y, with v10.Y < v8.Y (a3.Y < a1.Y)
	c.sub_4696B0(image.Pt(10<<16, 15<<16), image.Pt(5<<16, 5<<16), image.Pt(15<<16, 10<<16), image.Pt(200, 200), 600<<16, pcl)
	// 2) a1.Y > a2.Y && a2.Y > a3.Y, with v10.Y > v8.Y (a1.Y > a2.Y)
	c.sub_4696B0(image.Pt(10<<16, 15<<16), image.Pt(5<<16, 10<<16), image.Pt(15<<16, 5<<16), image.Pt(200, 200), 600<<16, pcl)
	// 3) a1.Y <= a2.Y && a1.Y <= a3.Y, with v10.Y < v8.Y
	c.sub_4696B0(image.Pt(5<<16, 5<<16), image.Pt(10<<16, 10<<16), image.Pt(15<<16, 15<<16), image.Pt(200, 200), 600<<16, pcl)
	// 4) a1.Y <= a2.Y && a1.Y > a3.Y
	c.sub_4696B0(image.Pt(10<<16, 10<<16), image.Pt(15<<16, 15<<16), image.Pt(5<<16, 5<<16), image.Pt(200, 200), 600<<16, pcl)

	// sub_4697C0: a1[0] < a2[0], v7 > a2[1]+a2[0], v7-v0 <= 1.
	var spanA, spanB [2 * common.GridStep]int
	spanA[0], spanA[1] = 1, 10
	spanB[0], spanB[1] = 5, 2
	spanA[7], spanB[7] = 2, 6
	spanA[8], spanB[8] = 2, 6
	c.sub_4697C0(spanA[:], spanB[:], image.Pt(100, 100), 600<<16, pcl)
	spanB[0], spanB[1] = 10, 1 // v7-v0 <= 1 -> early return
	c.sub_4697C0(spanA[:], spanB[:], image.Pt(100, 100), 600<<16, pcl)

	// sub_484DC0 edge cases: a3[1]<=0, a3[0]<0, v6>44, v7>=v6, v8>>16<0, v9[0]>=56.
	var outSpan [2 * common.GridStep]int
	sub_484DC0(image.Pt(0, 10<<16), image.Pt(0, 5<<16), outSpan[:])    // a3[1] <= 0
	sub_484DC0(image.Pt(0, -10<<16), image.Pt(0, -5<<16), outSpan[:])  // a3[0] < 0 and v7 >= v6
	sub_484DC0(image.Pt(-5<<16, -2<<16), image.Pt(70<<16, 50<<16), outSpan[:]) // a3[0]<0, v6>44, v8>>16<0, v9[0]>=56

	// 3. sub_4C52E0, sub_4C5430, Sub4C5630, sub_4C5500.
	if c.Sub4C5630(0, 10, -1) != 0 || c.Sub4C5630(0, 10, len(c.tiles.nox_arr_956A00)+1) != 0 {
		t.Fatalf("Sub4C5630 OOB should return 0")
	}
	// Polygon with horizontal, vertical up, vertical down, and all 4 diagonal directions.
	poly := []image.Point{
		{X: 20, Y: 20},
		{X: 60, Y: 20}, // horizontal
		{X: 80, Y: 40}, // p1y<p2y, p2x>p1x
		{X: 80, Y: 60}, // vertical down
		{X: 60, Y: 80}, // p1y<p2y, p2x<p1x
		{X: 20, Y: 80}, // horizontal
		{X: 10, Y: 60}, // p1y>p2y, p2x<p1x
		{X: 10, Y: 40}, // vertical up
		// closing edge (10,40)->(20,20): p1y>p2y, p2x>p1x
	}
	c.sub_4C52E0(poly)
	if c.Sub4C5630(30, 50, 50) != 1 {
		t.Fatalf("Sub4C5630 inside polygon should return 1")
	}
	if c.Sub4C5630(150, 180, 50) != 0 {
		t.Fatalf("Sub4C5630 outside polygon should return 0")
	}
	if c.Sub4C5630(0, 10, 5) != 0 {
		t.Fatalf("Sub4C5630 empty row should return 0")
	}
	// sub_4C5430: OOB y, full row (>=32), and sorted insertion shift.
	c.sub_4C5430(10, -1)
	c.sub_4C5430(10, len(c.tiles.nox_arr_956A00)+1)
	c.tiles.nox_arr_956A00[5] = 0
	c.sub_4C5430(50, 5)
	c.sub_4C5430(10, 5) // shifts 50 right
	c.tiles.nox_arr_956A00[6] = 32
	c.sub_4C5430(10, 6) // >= 32 early return

	// sub_4C5500: top cutoff, middle spans, bottom cutoff, EngineSoftShadowEdge.
	noxflags.SetEngine(noxflags.EngineSoftShadowEdge)
	c.Sight.Init(256, 256)
	c.tiles.dword_5d4594_3679320 = 20
	c.tiles.dword_5d4594_3798156 = 80
	c.sub_4C5500(vp)

	// 4. Sub4C42A0: comprehensive coverage of horizontal and sloped branches.
	// Reset rows cleanly.
	c.tiles.nox_arr_956A00 = [noxMaxHeight + 150]int{}
	for y := 10; y <= 60; y++ {
		c.tiles.nox_arr_956A00[y] = 2
		c.tiles.nox_arr_957820[y].arr[0] = 30
		c.tiles.nox_arr_957820[y].arr[1] = 80
	}
	// Also put a span at y=255 and y=260 (>= nox_win_height=256) to hit v4 >= nox_win_height.
	c.tiles.nox_arr_956A00[255] = 2
	c.tiles.nox_arr_957820[255].arr[0] = 10
	c.tiles.nox_arr_957820[255].arr[1] = 50
	c.tiles.nox_arr_956A00[260] = 2
	c.tiles.nox_arr_957820[260].arr[0] = 10
	c.tiles.nox_arr_957820[260].arr[1] = 50

	var a3, a4 int
	// Horizontal: empty/OOB -> 0
	if c.Sub4C42A0(image.Pt(0, -1), image.Pt(10, -1), &a3, &a4) != 0 {
		t.Fatalf("horiz OOB != 0")
	}
	if c.Sub4C42A0(image.Pt(0, 5), image.Pt(10, 5), &a3, &a4) != 0 {
		t.Fatalf("horiz empty != 0")
	}
	// Horizontal: a1.X > a2.X, v51 < 0, v11it[0] > v51 (updates a3 & a4)
	a3, a4 = 0, 200
	if c.Sub4C42A0(image.Pt(100, 20), image.Pt(-10, 20), &a3, &a4) != 1 || a3 != 30 || a4 != 80 {
		t.Fatalf("horiz span clamp a3=%d a4=%d", a3, a4)
	}
	// Horizontal: v4 >= nox_win_height (clamps to 255), v51 <= v13 && v43 > v13 (updates a4)
	a3, a4 = 0, 200
	if c.Sub4C42A0(image.Pt(20, 260), image.Pt(100, 260), &a3, &a4) != 1 || a4 != 50 {
		t.Fatalf("horiz y>=winH a4=%d", a4)
	}
	// Horizontal: v43 <= v13 (completely inside span)
	a3, a4 = 0, 200
	if c.Sub4C42A0(image.Pt(40, 20), image.Pt(60, 20), &a3, &a4) != 1 {
		t.Fatalf("horiz inside != 1")
	}
	// Horizontal: v51 > nox_win_width -> past all spans -> *a4 = 0
	a3, a4 = 0, 200
	if c.Sub4C42A0(image.Pt(300, 20), image.Pt(320, 20), &a3, &a4) != 1 || a4 != 0 {
		t.Fatalf("horiz past spans a4=%d", a4)
	}

	// Non-horizontal:
	// 1) v15 >= winH && v16 >= winH -> 0
	if c.Sub4C42A0(image.Pt(10, 270), image.Pt(20, 280), &a3, &a4) != 0 {
		t.Fatalf("both >= winH should return 0")
	}
	// 2) a1.X > a2.X, v15 >= winH, v16 < winH (v46=-1), updates *a3
	a3, a4 = 0, 200
	_ = c.Sub4C42A0(image.Pt(40, 200), image.Pt(20, 260), &a3, &a4)
	// 3) v15 < 0, v16 >= winH (updates *a4), v52 < 0, v44 > winW
	a3, a4 = 0, 500
	_ = c.Sub4C42A0(image.Pt(-50, -10), image.Pt(300, 270), &a3, &a4)
	// 4) v16 < 0 (v18 += v16)
	a3, a4 = 0, 200
	_ = c.Sub4C42A0(image.Pt(40, 20), image.Pt(60, -5), &a3, &a4)
	// 5) ok25 == true, v29 == 0 (v18 == 1) -> returns 0
	if c.Sub4C42A0(image.Pt(5, 20), image.Pt(6, 21), &a3, &a4) != 0 {
		t.Fatalf("ok25 v29==0 should return 0")
	}
	// 6) ok25 == true, v29 < 0 (v44 > winW reduces v18 below 1) -> hits if v29 <= 0 { return 1 }
	if c.Sub4C42A0(image.Pt(250, 20), image.Pt(265, 25), &a3, &a4) != 1 {
		t.Fatalf("ok25 v29<0 should return 1")
	}
	// 7) ok25 == true, enters span in loop1 (updates *a3), then exits on empty row (v37 <= 0, updates *a4)
	a3, a4 = 0, 200
	if c.Sub4C42A0(image.Pt(10, 15), image.Pt(60, 70), &a3, &a4) != 1 {
		t.Fatalf("enter then exit empty row != 1")
	}
	// 8) ok25 == true, never enters any span -> loop1 exhausts v29==0 -> returns 0
	if c.Sub4C42A0(image.Pt(0, 15), image.Pt(5, 25), &a3, &a4) != 0 {
		t.Fatalf("never enters span != 0")
	}
	// 9) ok25 == false (starts inside span), exits sideways (v39 >= v37, updates *a4)
	a3, a4 = 0, 200
	if c.Sub4C42A0(image.Pt(70, 20), image.Pt(120, 30), &a3, &a4) != 1 {
		t.Fatalf("exit sideways != 1")
	}
	// 10) ok25 == false, stays inside span until v29 <= 0 -> returns 1
	if c.Sub4C42A0(image.Pt(40, 20), image.Pt(50, 30), &a3, &a4) != 1 {
		t.Fatalf("stay inside != 1")
	}

	// 5. nox_xxx_tileDrawMB_481C20, C_solid, C_textured, noxTileDrawTextured.
	// Fill tile buffer with non-zero pattern.
	for i := range c.tiles.noxTileBuf {
		c.tiles.noxTileBuf[i] = 0x7FFF
	}
	c.tiles.dword_5d4594_3679320 = 10
	c.tiles.dword_5d4594_3798156 = 40
	// Test C_solid: early return when y >= ymax, then normal + wrap-around (sz >= len).
	c.tiles.dword_5d4594_3679320 = 50
	c.nox_xxx_tileDrawMB_481C20_C_solid(vp, image.Pt(0, 0))
	c.tiles.dword_5d4594_3679320 = 10
	c.tiles.dword_5d4594_3798156 = 14
	c.nox_xxx_tileDrawMB_481C20_C_solid(vp, image.Pt(0, 0))
	// Small temp tileBuf to exercise v39i >= len wrap and sz >= len(noxTileBuf) split copy!
	origBuf := c.tiles.noxTileBuf
	c.tiles.noxTileBuf = []uint16{1, 2, 3, 4}
	c.tiles.nox_arr_956A00[0] = 2
	c.tiles.nox_arr_957820[0].arr[0] = 2
	c.tiles.nox_arr_957820[0].arr[1] = 6 // sz=4 == len(noxTileBuf)
	c.tiles.dword_5d4594_3679320 = 0
	c.tiles.dword_5d4594_3798156 = 1
	c.nox_xxx_tileDrawMB_481C20_C_solid(vp, image.Pt(4, 0)) // dp.X=4, v37=2 -> v39i=6 >= 4 -> wraps to 2, n1=2, n2=2!
	// Also test noxTileDrawTextured with EngineNoSoftLights wrap (bi >= len and bi+sz >= len)
	noxflags.SetEngine(noxflags.EngineNoSoftLights)
	dstRow := make([]uint16, 16)
	c.noxTileDrawTextured(image.Pt(2, 0), 0, 0, 4, dstRow) // bi+sz >= len wrap
	c.noxTileDrawTextured(image.Pt(5, 0), 0, 0, 2, dstRow) // bi >= len wrap, then bi+sz < len
	c.tiles.noxTileBuf = origBuf

	// Test C_textured: both highResFloors==1 (with v78 == GridStep wrap & multi-GridStep span & mul<=0/mul>0)
	// and highResFloors==0 (interlacing row duplicate).
	noxflags.UnsetEngine(noxflags.EngineNoSoftLights)
	c.tiles.noxTilesGpx = 0
	c.tiles.noxTilesGpy = 0
	for i := 0; i < 12; i++ {
		for j := 0; j < 12; j++ {
			c.tiles.nox_arr2_853BC0[i][j] = noxrender.RGB{R: 200 << 16, G: 200 << 16, B: 200 << 16}
		}
	}
	c.tiles.nox_arr_956A00 = [noxMaxHeight + 150]int{}
	for y := 0; y < 30; y++ {
		c.tiles.nox_arr_956A00[y] = 2
		c.tiles.nox_arr_957820[y].arr[0] = 0 // mul <= 0
		c.tiles.nox_arr_957820[y].arr[1] = 60 // > 2*GridStep + tail
	}
	// One row with mul > 0 and short sz < csz:
	c.tiles.nox_arr_957820[1].arr[0] = 5
	c.tiles.nox_arr_957820[1].arr[1] = 10
	c.tiles.dword_5d4594_3679320 = 0
	c.tiles.dword_5d4594_3798156 = 28 // crosses GridStep=23 -> hits v78 == common.GridStep!
	legacy.Set_nox_client_highResFloors_154952(1)
	c.nox_xxx_tileDrawMB_481C20_C_textured(vp, image.Pt(0, 0))
	legacy.Set_nox_client_highResFloors_154952(0)
	c.nox_xxx_tileDrawMB_481C20_C_textured(vp, image.Pt(0, 0))

	// nox_xxx_tileDrawMB_481C20: cover all 4 top branches!
	legacy.Nox_xxx_tileAlloc_410F60_init()
	// 1) !texturedFloors && dword_1193156 == 1 -> flips texturedFloors2=false, texturedFloors=true;
	//    Frame%30 == 0 && tileCheckRedrawMB == 0 -> flips back to solid; dword_1193188 != 0 -> Impl.
	s.SetFrame(30)
	nox_client_texturedFloors_154956 = false
	legacy.Set_dword_5d4594_1193156(1)
	legacy.Set_dword_5d4594_1193188(1)
	c.nox_xxx_tileDrawMB_481C20(vp)
	// 2) texturedFloors == true, dword_1193188 == 0 -> A & B + C_textured.
	nox_client_texturedFloors_154956 = true
	legacy.Set_dword_5d4594_1193156(0)
	legacy.Set_dword_5d4594_1193188(0)
	c.nox_xxx_tileDrawMB_481C20(vp)

	if countNonZeroPixels16(pix) == 0 {
		t.Fatalf("expected tile rendering to produce non-zero pixels")
	}
}

func TestDifferentialClientDrawPipeline(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 256, 256)
	c.Objs.Init(64)
	t.Cleanup(c.Objs.Free)
	c.InitDrawableLists()
	t.Cleanup(c.FreeDrawableLists)
	c.Sight.Init(256, 256)
	t.Cleanup(c.Sight.Free)
	c.nox_xxx_initSight_485F80()
	c.nox_xxx_tileInitBuf_430DB0(256, 256)
	t.Cleanup(c.nox_video_freeFloorBuffer_430EC0)
	s.Walls.Init()
	s.AI.Paths.Init(s.Server)
	t.Cleanup(s.AI.Paths.Free)
	legacy.Nox_xxx_tileAlloc_410F60_init()
	c.r.partfx.Init(c.r)
	t.Cleanup(c.r.partfx.Free)

	origPlr := c.ClientPlayerUnit()
	origKeyCheck := clientKeyBindingsCheckActive
	origClosing := nox_xxx_serverIsClosing_825764
	origGuiFlag815132 := nox_client_gui_flag_815132
	origGuiFlag1556112 := legacy.Get_nox_client_gui_flag_1556112()
	origDisableMap := legacy.Get_nox_gameDisableMapDraw_5d4594_2650672()
	origLockHiRes := nox_client_lockHighResFloors_1193152
	origHiResFl := legacy.Get_nox_client_highResFloors_154952()
	origHiResFW := legacy.Get_nox_client_highResFrontWalls_80820()
	origShowSight := c.Debug.ShowSight
	origDrawCnt := c.Debug.DrawCnt
	origNetCode := legacy.ClientPlayerNetCode()
	orig811904 := legacy.Get_dword_5d4594_811904()
	toggle811904 := func(want int) {
		if legacy.Get_dword_5d4594_811904() != want {
			legacy.Nox_cmd_show_info(0, 0, nil)
		}
	}
	origTicks371764 := nox_gameTicks_371764
	origFrame371772 := nox_gameFrame_371772
	saveMemmapBytes(t, 0x5D4594, 754052, 4)
	saveMemmapBytes(t, 0x5D4594, 811908, 12)
	saveMemmapBytes(t, 0x5D4594, 814532, 8)
	saveMemmapBytes(t, 0x5D4594, 815764, 4)
	saveMemmapBytes(t, 0x5D4594, 826068, 4)
	saveMemmapBytes(t, 0x5D4594, 1096448, 4)
	saveMemmapBytes(t, 0x5D4594, 1096520, 4)
	saveMemmapBytes(t, 0x587000, 85724, 28)
	saveMemmapBytes(t, 0x973F18, 68, 4)
	t.Cleanup(func() {
		c.setClientPlayerUnit(origPlr)
		clientKeyBindingsCheckActive = origKeyCheck
		nox_xxx_serverIsClosing_825764 = origClosing
		nox_client_gui_flag_815132 = origGuiFlag815132
		legacy.Set_nox_client_gui_flag_1556112(origGuiFlag1556112)
		legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(origDisableMap)
		nox_client_lockHighResFloors_1193152 = origLockHiRes
		legacy.Set_nox_client_highResFloors_154952(origHiResFl)
		legacy.Set_nox_client_highResFrontWalls_80820(origHiResFW)
		c.Debug.ShowSight = origShowSight
		c.Debug.DrawCnt = origDrawCnt
		legacy.ClientSetPlayerNetCode(origNetCode)
		toggle811904(orig811904)
		nox_gameTicks_371764 = origTicks371764
		nox_gameFrame_371772 = origFrame371772
		c.ctrl.bindings = nil
		c.ctrl.netBuf = nil
	})

	vp := c.Viewport()
	vp.Screen = image.Rect(0, 0, 256, 256)
	vp.Size = image.Pt(256, 256)
	vp.World = image.Rect(0, 0, 256, 256)

	plrDr := c.Objs.New()
	plrDr.PosVec = image.Pt(100, 100)
	plrDr.NetCode32 = 55
	plrDr.AnimInd = 3
	plrDr.DrawFuncPtr = client.NewDrawFunc("cd_plr", func(vp *noxrender.Viewport, d *client.Drawable) int { return 1 })
	c.setClientPlayerUnit(plrDr)

	// 1. nox_xxx_drawAllMB_475810_draw_A: Crown lookup (0), vp.Screen.Min.X != 0 (ValYYY=1 & 0), Min.X == 0.
	*memmap.PtrUint32(0x5D4594, 1096448) = 0
	vp.Screen = image.Rect(16, 16, 240, 240)
	vp.Size = image.Pt(224, 224)
	c.GUI.ValYYY = 1
	c.nox_xxx_drawAllMB_475810_draw_A(vp)
	if c.GUI.ValXXX != 1 || c.GUI.ValYYY != 0 {
		t.Fatalf("draw_A Min.X!=0 state mismatch: XXX=%d YYY=%d", c.GUI.ValXXX, c.GUI.ValYYY)
	}
	vp.Screen = image.Rect(0, 0, 256, 256)
	vp.Size = image.Pt(256, 256)
	c.nox_xxx_drawAllMB_475810_draw_A(vp)
	if c.GUI.ValXXX != 0 {
		t.Fatalf("draw_A Min.X==0 should clear ValXXX")
	}

	// 2. sub_4765F0 / sub_476680: AnimInd=3 and delta >= 4 temporarily disables highRes.
	nox_client_lockHighResFloors_1193152 = false
	legacy.Set_nox_client_highResFloors_154952(1)
	legacy.Set_nox_client_highResFrontWalls_80820(1)
	c.val1096556 = 0
	vp.World.Min = image.Pt(10, 10)
	c.sub_4765F0(vp)
	if legacy.Get_nox_client_highResFloors_154952() != 0 {
		t.Fatalf("sub_4765F0 should disable highResFloors")
	}
	c.sub_476680()
	if legacy.Get_nox_client_highResFloors_154952() != 1 {
		t.Fatalf("sub_476680 should restore highResFloors")
	}

	// 3. nox_xxx_drawAllMB_475810_draw:
	// - Jiggle12 < 0 and > 0
	// - disableDraw (ENCHANT_BLINDED) -> black screen early return
	vp.Jiggle12 = -4
	plrDr.Buffs = 1 << server.ENCHANT_BLINDED
	c.nox_xxx_drawAllMB_475810_draw(vp)
	if vp.Jiggle12 != 3 {
		t.Fatalf("Jiggle12(-4) became %d, want 3", vp.Jiggle12)
	}
	// - flash white (memmap 1096520 != 0) -> white screen early return & reset
	plrDr.Buffs = 0
	legacy.Set_nox_gameDisableMapDraw_5d4594_2650672(0)
	legacy.Set_nox_client_gui_flag_1556112(0)
	*memmap.PtrUint32(0x5D4594, 1096520) = 1
	vp.Jiggle12 = 4
	c.nox_xxx_drawAllMB_475810_draw(vp)
	if vp.Jiggle12 != -3 || memmap.Uint32(0x5D4594, 1096520) != 0 {
		t.Fatalf("flash white did not reset or jiggle wrong: %d", vp.Jiggle12)
	}
	// - full draw with v10 == false (EngineNoFloorRendering) + EngineShowAI + ShowSight
	vp.Jiggle12 = 0
	noxflags.SetEngine(noxflags.EngineNoFloorRendering)
	noxflags.SetEngine(noxflags.EngineShowAI)
	c.Debug.ShowSight = true
	c.nox_xxx_drawAllMB_475810_draw(vp)
	// - full draw with v10 == true (floor rendering enabled & valid tile at viewport)
	noxflags.UnsetEngine(noxflags.EngineNoFloorRendering)
	noxflags.UnsetEngine(noxflags.EngineShowAI)
	c.Debug.ShowSight = false
	vp.World.Max = image.Pt(200, 200)
	c.nox_xxx_drawAllMB_475810_draw(vp)

	// 4. nox_xxx_clientDrawAll_436100_draw:
	// - Pause early return branch: 85724!=0, !isTick, GameHost, ticks_getNext<0, gui_flag==0, !paused, !NoRendering
	noxflags.SetGame(noxflags.GameHost)
	noxflags.UnsetGame(noxflags.GamePause)
	noxflags.UnsetEngine(noxflags.EngineNoRendering)
	nox_client_gui_flag_815132 = 0
	*memmap.PtrUint32(0x587000, 85724) = 1
	*memmap.PtrInt32(0x587000, 85748) = 1000000
	*memmap.PtrUint64(0x5D4594, 814532) = platformTicks()
	nox_gameTicks_371764 = platformTicks() - 5000
	nox_gameFrame_371772 = s.Frame() + 1 // df = -1 -> ticks_getNext() < 0
	c.nox_xxx_clientDrawAll_436100_draw()
	if !noxflags.HasEngine(noxflags.EnginePause) {
		t.Fatalf("expected EnginePause set on early return")
	}

	// - isTick=true, 85744!=0 (resizes viewport and resets at end), ClientPlayerNetCode != 0 (missing -> DrawCnt%30==0 log),
	//   EngineNoRendering branch, 811904 != 0, GameFlag4 with !GameHost and v13 > 10000 (unsets GameFlag4).
	*memmap.PtrInt32(0x587000, 85748) = 0 // isTick=true
	*memmap.PtrUint32(0x587000, 85744) = 1
	noxflags.UnsetGame(noxflags.GameHost)
	noxflags.SetGame(noxflags.GameFlag4)
	*memmap.PtrUint64(0x5D4594, 811908) = platformTicks() - 20000
	noxflags.SetEngine(noxflags.EngineNoRendering)
	legacy.ClientSetPlayerNetCode(99999)
	c.Debug.DrawCnt = 29 // becomes 30 -> logs error
	toggle811904(1)
	c.nox_xxx_clientDrawAll_436100_draw()
	if noxflags.HasGame(noxflags.GameFlag4) || memmap.Uint32(0x587000, 85744) != 0 {
		t.Fatalf("expected GameFlag4 unset and 85744 reset")
	}

	// - ClientPlayerNetCode finds unit (pu != nil), connected + rendering enabled -> drawAllMB + minimap,
	//   and GameFlag4 with GameHost -> draw_B!
	noxflags.UnsetEngine(noxflags.EngineNoRendering)
	noxflags.SetGame(noxflags.GameHost)
	noxflags.SetGame(noxflags.GameFlag4)
	*memmap.PtrUint32(0x5D4594, 815764) = 1 // connected
	plrDr.NetCode32 = 55
	c.Objs.AddIndex2D(plrDr)
	c.Objs.List1 = plrDr
	legacy.ClientSetPlayerNetCode(55)
	toggle811904(0)
	c.nox_xxx_clientDrawAll_436100_draw()
	c.Objs.List1 = nil

	// - Not connected -> ClearScreen(Black).
	*memmap.PtrUint32(0x5D4594, 815764) = 0
	noxflags.UnsetGame(noxflags.GameFlag4)
	legacy.ClientSetPlayerNetCode(0)
	c.nox_xxx_clientDrawAll_436100_draw()

	// 5. nox_xxx_client_435F80_draw: cover ALL branches!
	setupDiffInput(t, c)
	// Branch A: serverIsClosing + keyBindingsCheckActive == 0 -> returns false!
	nox_xxx_serverIsClosing_825764 = true
	clientKeyBindingsCheckActive = func(*Client) int { return 0 }
	noxflags.UnsetGame(noxflags.GameFlag4)
	if c.nox_xxx_client_435F80_draw() {
		t.Fatalf("expected false when keyBindingsCheckActive==0")
	}
	nox_xxx_serverIsClosing_825764 = false
	clientKeyBindingsCheckActive = origKeyCheck

	// Branch B: !clientSendInput -> returns true!
	// Trigger non-empty c.ctrl.netBuf by binding a pressed key, while NetList Kind0 is completely full (to the byte) so AddToMsgListCli returns false.
	s.NetList.Init()
	fillChunk := make([]byte, 256)
	for s.NetList.AddToMsgListCli(ntype.PlayerInd(server.HostPlayerIndex), netlist.Kind0, fillChunk) {
	}
	for s.NetList.AddToMsgListCli(ntype.PlayerInd(server.HostPlayerIndex), netlist.Kind0, []byte{0}) {
	}
	c.inDraw1 = true
	c.Inp.InputEvent(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: true})
	c.ctrl.bindings = &CtrlEventBinding{
		keys:   []keybind.Key{keybind.KeyA},
		events: []keybind.Event{keybind.EventMoveForward},
	}
	if !c.nox_xxx_client_435F80_draw() {
		t.Fatalf("expected true on !clientSendInput")
	}
	if c.inDraw1 {
		t.Fatalf("expected inDraw1 cleared")
	}
	c.ctrl.bindings = nil
	c.Inp.InputEvent(&seat.KeyboardEvent{Key: keybind.KeyA, Pressed: false})

	// Branch C: !clientSendInputMouse -> returns true!
	// netlist.bufSize is 2048; pre-fill 2040 bytes (leaving 8 bytes free):
	// clientSendInput writes 2 + 5 = 7 bytes (CCOrientation) and succeeds (1 byte left),
	// then clientSendInputMouse tries to write 5 bytes (MsgMouse) and returns false!
	s.NetList.ResetAll()
	for i := 0; i < 8; i++ {
		if !s.NetList.AddToMsgListCli(ntype.PlayerInd(server.HostPlayerIndex), netlist.Kind0, make([]byte, 255)) {
			t.Fatalf("failed pre-filling Kind0 buffer at %d", i)
		}
	}
	noxflags.SetGame(noxflags.GameHost)
	c.ctrl.indA = 0
	c.ctrl.indB = 0
	c.ctrl.netBuf = nil
	c.netPrevMouse = image.Pt(-9999, -9999)
	if !c.nox_xxx_client_435F80_draw() {
		t.Fatalf("expected true on !clientSendInputMouse")
	}

	// Branch D: GameHost with nox_netlist_receiveCli_494E90() == 0 -> returns true!
	s.NetList.ResetAll()
	noxflags.SetGame(noxflags.GameHost)
	if !c.nox_xxx_client_435F80_draw() {
		t.Fatalf("expected true when netlist_receiveCli==0")
	}

	// Branch E: GameHost with nox_netlist_receiveCli_494E90() != 0 (enqueue valid packet) +
	//           connected + motd (826068 != 0) + Sub_42EBA0() == 1!
	origConRoot := guiCon.root
	guiCon.root = &gui.Window{Flags: gui.StatusHidden}
	t.Cleanup(func() { guiCon.root = origConRoot })
	noxflags.SetEngine(noxflags.EngineNoRendering)
	s.NetList.ResetAll()
	s.NetList.AddToMsgListCli(ntype.PlayerInd(server.HostPlayerIndex), netlist.Kind1, []byte{byte(netmsg.MSG_TIMESTAMP), 0, 0})
	*memmap.PtrUint32(0x5D4594, 815764) = 1 // connected
	*memmap.PtrUint32(0x5D4594, 826068) = 1 // motd
	*memmap.PtrUint32(0x5D4594, 754052) = 1 // Sub_42EBA0() == 1
	c.Objs.LoadError = false
	if !c.nox_xxx_client_435F80_draw() {
		t.Fatalf("expected true on full host draw")
	}
	if memmap.Uint32(0x5D4594, 754052) != 0 {
		t.Fatalf("expected Sub_42EB90(0) to clear 754052")
	}
	noxflags.UnsetEngine(noxflags.EngineNoRendering)

	// Branch F: !GameHost -> NetXfer.Update + sub_43CCA0()!
	s.SetTickRate(30)
	// Setup loopback Conn so sub_43CCA0 doesn't nil-deref c.Conn.
	opt := &netstr.Options{Port: 28595, Max: 4}
	nsrv, err := s.NetStr.Listen(opt)
	if err != nil {
		t.Fatalf("NetStr.Listen: %v", err)
	}
	t.Cleanup(func() { _ = nsrv.Close() })
	origConn := c.Conn
	c.Conn = &netstr.Client{Conn: nsrv.Conn}
	t.Cleanup(func() { c.Conn = origConn })
	noxflags.UnsetGame(noxflags.GameHost)
	*memmap.PtrUint32(0x5D4594, 815764) = 0
	*memmap.PtrUint32(0x5D4594, 826068) = 0
	lastCliHandlePackets = 0
	_ = c.nox_xxx_client_435F80_draw()
}
