package opennox

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func diffMemFile(data []byte) *binfile.MemFile {
	return binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
}

func diffRegisterClientThing(t *testing.T, c *Client, name string) *client.ObjectType {
	t.Helper()
	var buf bytes.Buffer
	buf.WriteByte(byte(len(name)))
	buf.WriteString(name)
	buf.WriteByte(0)
	f := diffMemFile(buf.Bytes())
	if err := c.Things.ReadType(f, make([]byte, 256)); err != nil {
		t.Fatalf("ReadType(%q): %v", name, err)
	}
	typ := c.Things.TypeByID(name)
	if typ == nil {
		t.Fatalf("TypeByID(%q) returned nil", name)
	}
	return typ
}

func diffInitClientDrawables(t *testing.T, c *Client, cnt int) {
	t.Helper()
	c.Objs.Init(cnt)
	c.Things.Nox_things_free_44C580_B()
	nox_xxx_allocArrayDrawableFX_495AB0()
	c.nox_video_initFloorBuffer_430BA0(image.Pt(256, 256))
	t.Cleanup(func() {
		c.Nox_xxx_spriteDeleteAll_45A5E0(false)
		sub_495AE0()
		c.nox_video_freeFloorBuffer_430EC0()
		c.Objs.Free()
		c.Things.Nox_things_free_44C580_B()
	})
}

func diffSetupViewport(w, h int) *noxrender.Viewport {
	return &noxrender.Viewport{
		Screen: image.Rect(0, 0, w, h),
		World:  image.Rect(0, 0, w, h),
		Size:   image.Pt(w, h),
	}
}

func diffMakeAnimVector(cnt uint16, val42 uint16, kind client.AnimKind, img *noxrender.Image) *client.AnimationVector {
	ani, _ := alloc.New(client.AnimationVector{})
	ani.Size = uint32(unsafe.Sizeof(client.AnimationVector{}))
	ani.Cnt40 = cnt
	ani.Val42 = val42
	ani.Kind = kind
	if cnt > 0 {
		for i := 0; i < 8; i++ {
			k := i
			if i >= 4 {
				k = i + 1
			}
			arr, _ := alloc.Make([]noxrender.ImageHandle{}, int(cnt))
			for j := range arr {
				arr[j] = img.C()
			}
			ani.Frames[k] = &arr[0]
		}
	}
	return ani
}

func diffMakePlayerEquipAnim(cnt int, img *noxrender.Image) *client.PlayerEquipAnimation {
	p, _ := alloc.New(client.PlayerEquipAnimation{})
	p.Size = uint32(unsafe.Sizeof(client.PlayerEquipAnimation{}))
	if cnt > 0 {
		for i := 0; i < 8; i++ {
			k := i
			if i >= 4 {
				k = i + 1
			}
			arr, _ := alloc.Make([]noxrender.ImageHandle{}, cnt)
			for j := range arr {
				arr[j] = img.C()
			}
			p.Frames[k] = &arr[0]
		}
	}
	return p
}

func diffWriteStr8(b *bytes.Buffer, s string) {
	b.WriteByte(byte(len(s)))
	b.WriteString(s)
}

func diffWriteU32(b *bytes.Buffer, v uint32) {
	var tmp [4]byte
	binary.LittleEndian.PutUint32(tmp[:], v)
	b.Write(tmp[:])
}

func diffWriteI32(b *bytes.Buffer, v int32) {
	diffWriteU32(b, uint32(v))
}

func TestDifferentialDrawableCore(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 128, 128)
	diffInitClientDrawables(t, c, 8)

	saveMemmapBytes(t, 0x5D4594, 811916, 4)
	saveMemmapBytes(t, 0x5D4594, 1203868, 8)
	orig1096640 := legacy.Get_dword_5d4594_1096640()
	orig1096644 := legacy.Get_nox_client_spriteUnderCursorXxx_1096644()
	t.Cleanup(func() {
		legacy.Set_dword_5d4594_1096640(orig1096640)
		legacy.Set_nox_client_spriteUnderCursorXxx_1096644(orig1096644)
	})

	// Register synthetic thing types covering all drawable creation branches.
	tPlain := diffRegisterClientThing(t, c, "PlainObj")
	tPlain.ObjFlags |= 0x10000 | 0x200000
	tPlain.AudioLoop = 1
	var updCalled1, updCalled2 int
	updFn1 := client.NewClientUpdateFunc("diffUpd1", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		updCalled1++
		return 1
	})
	updFn2 := client.NewClientUpdateFunc("diffUpd2", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		updCalled2++
		return 1
	})
	tPlain.ClientUpdate = updFn1

	tCrown := diffRegisterClientThing(t, c, "Crown")
	tBall := diffRegisterClientThing(t, c, "GameBall")
	tFlag := diffRegisterClientThing(t, c, "FlagThing")
	tFlag.ObjClass |= object.ClassFlag

	tPlayer := diffRegisterClientThing(t, c, "PlayerThing")
	tPlayer.ObjClass |= 0x4

	tFX := diffRegisterClientThing(t, c, "FXThing")
	tFX.ObjClass |= 0x1000000
	tFX.ObjSubClass |= 0x40
	tFX.ObjFlags |= 0x4000

	tStaticRand := diffRegisterClientThing(t, c, "StaticRand")
	srData, freeSR := alloc.New(client.StaticRandomDrawData{})
	defer freeSR()
	srData.Count = 4
	tStaticRand.DrawFunc = legacy.Get_nox_thing_static_random_draw()
	tStaticRand.DrawData = unsafe.Pointer(srData)

	tSpark := diffRegisterClientThing(t, c, "RedSpark")
	tSpark.DrawFunc = legacy.Get_nox_thing_red_spark_draw()

	tAnimRemove := diffRegisterClientThing(t, c, "AnimRemove")
	animData, freeAnim := alloc.New(client.AnimateDrawData{})
	defer freeAnim()
	animData.Kind = client.AnimOneShotRemove
	tAnimRemove.DrawFunc = legacy.Get_nox_thing_animate_draw()
	tAnimRemove.DrawData = unsafe.Pointer(animData)

	tSummon := diffRegisterClientThing(t, c, "SummonEffect")
	_ = tSummon

	// 1. Nox_new_drawable_for_thing: invalid typeID returns nil.
	if got := c.Nox_new_drawable_for_thing(9999); got != nil {
		t.Fatalf("expected nil for invalid typeID, got %v", got)
	}
	// Static random draw and spark draw.
	drSR := c.Nox_new_drawable_for_thing(tStaticRand.Index())
	if drSR == nil {
		t.Fatalf("expected static random drawable")
	}
	c.Nox_xxx_spriteDelete_45A4B0(drSR)

	drSp := c.Nox_new_drawable_for_thing(tSpark.Index())
	if drSp == nil || drSp.ZVal != 35 || drSp.VelZ != 2 {
		t.Fatalf("spark drawable ZVal=%d VelZ=%d, want 35/2", drSp.ZVal, drSp.VelZ)
	}
	c.Nox_xxx_spriteDelete_45A4B0(drSp)

	// 2. Nox_xxx_spriteLoadAdd_45A360_drawable: nil on invalid typeID.
	if got := c.Nox_xxx_spriteLoadAdd_45A360_drawable(9999, image.Pt(10, 10)); got != nil {
		t.Fatalf("expected nil for invalid typeID loadAdd")
	}

	// 3. Nox_xxx_spriteCreate_48E970: error path (invalid type), Crown, GameBall, Flag, and update existing.
	if got := c.Nox_xxx_spriteCreate_48E970(9999, 10, 100, 100); got != nil {
		t.Fatalf("expected nil on invalid type create")
	}
	drCrown := c.Nox_xxx_spriteCreate_48E970(tCrown.Index(), 10, 100, 100)
	if drCrown == nil || drCrown.NetCode32 != 10 {
		t.Fatalf("Crown create failed")
	}
	// Re-calling with same netcode updates position instead of creating new.
	drCrown2 := c.Nox_xxx_spriteCreate_48E970(tCrown.Index(), 10, 150, 160)
	if drCrown2 != drCrown || drCrown.PosVec != image.Pt(150, 160) {
		t.Fatalf("expected position update on existing netcode, pos=%v", drCrown.PosVec)
	}
	drBall := c.Nox_xxx_spriteCreate_48E970(tBall.Index(), 11, 200, 200)
	drFlag := c.Nox_xxx_spriteCreate_48E970(tFlag.Index(), 12, 300, 300)
	if drBall == nil || drFlag == nil {
		t.Fatalf("Ball/Flag create failed")
	}
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(drCrown)
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(drBall)
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(drFlag)

	// 4. List1, List2, List5, List6, List8, PlayerList, Team, FX, cursor refs, audio handle.
	dr1 := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tPlain.Index(), image.Pt(50, 50))
	dr2 := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tPlain.Index(), image.Pt(60, 60))
	dr3 := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tPlain.Index(), image.Pt(70, 70))
	dr1.Field_115 = updFn2
	dr2.ClientUpdateFuncPtr = nil
	dr2.Field_115 = updFn2

	// sub_49BD70: paused skips updates, unpaused runs both fnc1 and fnc2.
	vp := diffSetupViewport(128, 128)
	noxflags.SetGame(noxflags.GamePause)
	c.sub_49BD70(vp)
	if updCalled1 != 0 || updCalled2 != 0 {
		t.Fatalf("expected no updates while paused")
	}
	noxflags.UnsetGame(noxflags.GamePause)
	c.sub_49BD70(vp)
	if updCalled1 == 0 || updCalled2 == 0 {
		t.Fatalf("expected updates to run, got upd1=%d upd2=%d", updCalled1, updCalled2)
	}

	// sub_45AB40 iterates List8 with AudioLoop != 0 (pass non-nil ClientPlayerUnit so legacy.Sub_45A9B0 never derefs nil).
	c.setClientPlayerUnit(dr1)
	c.sub_45AB40()
	c.setClientPlayerUnit(nil)

	// sub_452EB0: mismatch clears *a0; match returns pointer (with Flags&1=1 so Sub_4523D0 safely no-ops).
	ah, freeAH := alloc.New(drawableAudioHandle{})
	defer freeAH()
	// Set Flags bit 0 at byte offset 24 inside soundInstance so legacy.Sub_4523D0 returns immediately.
	*(*uint32)(unsafe.Add(unsafe.Pointer(ah), 24)) = 1
	ah.Field36 = 0x1111
	ah.Field280 = 0x2222
	var a0 unsafe.Pointer = unsafe.Pointer(ah)
	var a1, a2 uint32 = 0x9999, 0x1111
	if got := sub_452EB0(&a0, &a1, &a2); got != nil || a0 != nil {
		t.Fatalf("expected mismatch to clear pointer")
	}
	dr2.Field_124 = unsafe.Pointer(ah)
	dr2.Field_125 = 0x2222
	dr2.Field_126 = 0x1111

	// Cursor globals cleared on delete.
	legacy.Set_dword_5d4594_1096640(dr2)
	legacy.Set_nox_client_spriteUnderCursorXxx_1096644(dr2)
	// Team on dr2 exercises HasTeam() branch on delete.
	dr2.TeamVal.ID = 1

	// Delete middle element dr2 (exercises Field_93!=nil, NextPtr!=nil, Field_91!=nil, Field_90!=nil, Field_106!=nil, Field_107!=nil).
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr2)
	if legacy.Get_dword_5d4594_1096640() != nil || legacy.Get_nox_client_spriteUnderCursorXxx_1096644() != nil {
		t.Fatalf("expected cursor globals cleared on sprite delete")
	}
	// Delete head dr3 and tail dr1.
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr3)
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr1)

	// 5. FX attachment (sub_495F70) and deletion (sub_495B00 with 2 FX nodes).
	drFX := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tFX.Index(), image.Pt(80, 80))
	if drFX == nil || drFX.Field_114 == nil {
		t.Fatalf("expected DrawableFX attached via nox_xxx_sprite_45A480_drawable")
	}
	// Attach a second FX node via legacy.Sub_495FC0 so sub_495B00 traverses >1 node AND nil tail.
	aclass := alloc.AsClassT[client.DrawableFX](*memmap.PtrPtr(0x5D4594, 1203868))
	fx2 := aclass.NewObject()
	fx2.Field0 = 2
	legacy.Sub_495FC0(fx2, drFX)
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(drFX)

	// 6. DestroyDrawable: nil, AnimOneShotRemove, static (low bit), dynamic (high bit).
	c.DestroyDrawable(999)
	drAR := c.Nox_xxx_spriteCreate_48E970(tAnimRemove.Index(), 20, 40, 40)
	c.DestroyDrawable(20) // should NOT delete AnimOneShotRemove
	if c.Objs.ByNetCode(20) == nil {
		t.Fatalf("AnimOneShotRemove should not be destroyed by DestroyDrawable")
	}
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(drAR)

	drStat := c.Nox_xxx_spriteCreate_48E970(tCrown.Index(), 21, 40, 40)
	_ = drStat
	c.DestroyDrawable(21)
	if c.Objs.ByNetCode(21) != nil {
		t.Fatalf("expected static drawable destroyed")
	}
	drDyn := c.Nox_xxx_spriteCreate_48E970(tPlain.Index(), 0x8000|22, 40, 40)
	if drDyn == nil {
		t.Fatalf("expected drawable for high-bit DestroyDrawable")
	}
	drDyn.ObjClass |= 0x400000
	c.DestroyDrawable(0x8000 | 22)
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(drDyn)

	// 7. sub_49BA70 (DeadlineList) and sub_49BB40 (List6).
	s.SetFrame(50)
	drDead1 := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tCrown.Index(), image.Pt(10, 10))
	drDead2 := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tCrown.Index(), image.Pt(20, 20))
	c.Objs.TransparentDecay(drDead1, 10)  // deadline 60
	c.Objs.TransparentDecay(drDead2, 150) // deadline 200
	s.SetFrame(100)
	c.sub_49BA70()
	if c.Objs.DeadlineList != drDead2 {
		t.Fatalf("expected drDead1 expired and drDead2 remaining")
	}
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(drDead2)

	drL6 := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tPlain.Index(), image.Pt(10, 10))
	drL6.Field_85 = 10
	*memmap.PtrUint32(0x5D4594, 811916) = 50
	if sub_435590() != 50 {
		t.Fatalf("sub_435590 = %d, want 50", sub_435590())
	}
	c.sub_49BB40()
	if c.Objs.List6 != nil {
		t.Fatalf("expected drL6 pruned by sub_49BB40")
	}

	// 8. Sub_45A670: looks up SummonEffect and deletes old drawables.
	c.dword_5d4594_1046604 = 0
	drOld := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tCrown.Index(), image.Pt(10, 10))
	drOld.Field_80 = 5
	c.Sub_45A670(50)
	if c.dword_5d4594_1046604 != tSummon.Index() {
		t.Fatalf("expected SummonEffect index cached")
	}
	if c.Objs.List1 != nil {
		t.Fatalf("expected drOld deleted by Sub_45A670")
	}

	// 9. Nox_xxx_spriteDeleteAll_45A5E0(true) preserves players, (false) deletes all.
	pl := s.Players.NewRaw(server.HostPlayerIndex)
	pl.NetCodeVal = 55
	drPl := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tPlayer.Index(), image.Pt(30, 30))
	drPl.NetCode32 = 55
	_ = c.Nox_xxx_spriteLoadAdd_45A360_drawable(tCrown.Index(), image.Pt(40, 40))
	c.Nox_xxx_spriteDeleteAll_45A5E0(true)
	if c.Objs.List1 != drPl {
		t.Fatalf("expected player drawable preserved when a1=true")
	}
	c.Nox_xxx_spriteDeleteAll_45A5E0(false)
	if c.Objs.List1 != nil {
		t.Fatalf("expected all drawables deleted when a1=false")
	}

	// 10. Allocator exhaustion -> nox_xxx_spriteFromCache_45A330_drawable (empty List4 -> nil; non-empty List4 -> recycles).
	var filled []*client.Drawable
	for {
		d := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tCrown.Index(), image.Pt(1, 1))
		if d == nil {
			break
		}
		filled = append(filled, d)
	}
	if len(filled) == 0 {
		t.Fatalf("expected to allocate at least one drawable")
	}
	// Allocator is now full and List4 is nil -> Nox_new_drawable_for_thing returns nil.
	if got := c.Nox_new_drawable_for_thing(tCrown.Index()); got != nil {
		t.Fatalf("expected nil when allocator full and List4 empty")
	}
	// Put one drawable onto List4 -> Nox_new_drawable_for_thing recycles it!
	c.Objs.List34Add(filled[0])
	recycled := c.Nox_new_drawable_for_thing(tCrown.Index())
	if recycled == nil {
		t.Fatalf("expected recycled drawable from List4")
	}
	c.Nox_xxx_spriteDelete_45A4B0(recycled)
	c.Nox_xxx_spriteDeleteAll_45A5E0(false)
}

func TestDifferentialDrawableInfo(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 128, 128)
	diffInitClientDrawables(t, c, 4)

	var drawCalls int
	noopDraw := client.NewDrawFunc("diffInfoDraw", func(vp *noxrender.Viewport, dr *client.Drawable) int {
		drawCalls++
		return 1
	})
	tSkull := diffRegisterClientThing(t, c, "SpinningSkull")
	tSkull.DrawFunc = noopDraw
	tCrown := diffRegisterClientThing(t, c, "SpinningCrown")
	tCrown.DrawFunc = noopDraw
	tFlag := diffRegisterClientThing(t, c, "Flag")
	tFlag.DrawFunc = noopDraw

	c.info.Init(c)
	// Free when all nil is safe.
	c.info.Free()

	vp := diffSetupViewport(128, 128)
	host := c.Nox_new_drawable_for_thing(tFlag.Index())
	host.PosVec = image.Pt(64, 64)

	// Fill remaining 3 slots so Nox_new_drawable_for_thing returns nil -> nil-return guards on Skull/Crown/Flag!
	var fillers []*client.Drawable
	for {
		d := c.Nox_new_drawable_for_thing(tFlag.Index())
		if d == nil {
			break
		}
		fillers = append(fillers, d)
	}
	c.DrawSpinningSkull(vp, host)
	c.DrawSpinningCrown(vp, host)
	c.DrawFlagOn(vp, host, nil)
	if drawCalls != 0 {
		t.Fatalf("expected 0 draw calls when allocator full, got %d", drawCalls)
	}
	for _, f := range fillers {
		c.Nox_xxx_spriteDelete_45A4B0(f)
	}

	// Now allocate and draw Skull, Crown, Flag via DrawEnchantsTop and DrawFlagOn.
	host.Buffs = (1 << server.ENCHANT_DEATH) | (1 << server.ENCHANT_CROWN)
	c.DrawEnchantsTop(vp, host)
	if drawCalls != 2 {
		t.Fatalf("expected 2 draw calls for skull+crown, got %d", drawCalls)
	}
	var weapons server.EquipWeaponData
	weapons[1].Field0 = 1
	c.DrawFlagOn(vp, host, &weapons)
	if drawCalls != 3 {
		t.Fatalf("expected 3 draw calls after DrawFlagOn, got %d", drawCalls)
	}
	// Free deletes cached skull, crown, flag drawables.
	c.info.Free()
	if c.info.skull != nil || c.info.crown != nil || c.info.flag != nil {
		t.Fatalf("expected info drawables cleared after Free")
	}

	// EnchantColorize: invulnerable (even & odd frame), freeze, poison (normal & saturating).
	colors := []noxcolor.RGBA5551{
		noxcolor.RGB5551Color(10, 20, 30),
		noxcolor.RGB5551Color(10, 200, 30),
	}
	host.Buffs = 1 << server.ENCHANT_INVULNERABLE
	s.SetFrame(2)
	c.EnchantColorize(host, false, colors)
	if colors[0] != nox_color_blue_2650684 {
		t.Fatalf("even invuln color = %v, want blue", colors[0])
	}
	s.SetFrame(3)
	c.EnchantColorize(host, false, colors)
	if colors[0] != nox_color_white_2523948 {
		t.Fatalf("odd invuln color = %v, want white", colors[0])
	}
	host.Buffs = 1 << server.ENCHANT_FREEZE
	c.EnchantColorize(host, false, colors)
	if colors[0] != nox_color_blue_2650684 {
		t.Fatalf("freeze color = %v, want blue", colors[0])
	}
	host.Buffs = 0
	colors[0] = noxcolor.RGB5551Color(10, 20, 30)
	colors[1] = noxcolor.RGB5551Color(10, 200, 30)
	c.EnchantColorize(host, true, colors)
	if noxrender.SplitColor(colors[1]).G < 248 {
		t.Fatalf("expected saturated green on poison, got %v", noxrender.SplitColor(colors[1]))
	}
	c.Nox_xxx_spriteDelete_45A4B0(host)
}

func TestDifferentialDrawableVectorAndMonsterAndMaiden(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 128, 128)
	diffSetDataDir(t, diffDataPath(t))
	diffLoadVideoBag(t, c)
	diffInitClientDrawables(t, c, 16)
	saveMemmapBytes(t, 0x5D4594, 1200916, 32*16)

	legacy.Nox_xxx_allocClassListFriends_495980()
	t.Cleanup(func() {
		legacy.Sub_4959D0()
		c.setClientPlayerUnit(nil)
		nox_xxx_gameSetCliConnected(false)
	})

	// 1. parseAnimVectorDraw (including external image id == -1 and numeric id >= 0).
	var vbuf bytes.Buffer
	vbuf.WriteByte(2) // Cnt40 = 2
	vbuf.WriteByte(1) // Val42 = 1
	diffWriteStr8(&vbuf, "Loop")
	for i := 0; i < 8; i++ {
		diffWriteI32(&vbuf, 0)
		diffWriteI32(&vbuf, -1)
		vbuf.WriteByte(1)
		diffWriteStr8(&vbuf, "extImg")
	}
	var objType client.ObjectType
	if err := parseAnimVectorDraw(&objType, diffMemFile(vbuf.Bytes()), "", nil); err != nil {
		t.Fatalf("parseAnimVectorDraw failed: %v", err)
	}
	if objType.DrawFunc != legacy.Get_nox_thing_vector_animate_draw() || objType.DrawData == nil {
		t.Fatalf("parseAnimVectorDraw did not populate DrawFunc/DrawData")
	}

	// 2. parseMonsterDraw & parseMaidenDraw: valid and invalid animation index.
	var mbuf bytes.Buffer
	diffWriteU32(&mbuf, 0x53544154) // "STAT"
	mbuf.WriteByte(0)               // ind = 0
	diffWriteStr8(&mbuf, "snd1")
	diffWriteStr8(&mbuf, "snd2")
	mbuf.WriteByte(1) // Cnt40 = 1
	mbuf.WriteByte(0) // Val42 = 0
	diffWriteStr8(&mbuf, "OneShot")
	for i := 0; i < 8; i++ {
		diffWriteI32(&mbuf, 0)
	}
	diffWriteU32(&mbuf, 0x454E4420) // "END "
	var mType client.ObjectType
	if err := parseMonsterDraw(&mType, diffMemFile(mbuf.Bytes()), "", nil); err != nil {
		t.Fatalf("parseMonsterDraw failed: %v", err)
	}
	if mType.DrawFunc != legacy.Get_nox_thing_monster_draw() {
		t.Fatalf("unexpected monster DrawFunc")
	}
	var maidenType client.ObjectType
	if err := parseMaidenDraw(&maidenType, diffMemFile(mbuf.Bytes()), "", nil); err != nil {
		t.Fatalf("parseMaidenDraw failed: %v", err)
	}
	if maidenType.DrawFunc != legacy.Get_nox_thing_maiden_draw() {
		t.Fatalf("unexpected maiden DrawFunc")
	}
	var badM bytes.Buffer
	diffWriteU32(&badM, 0x53544154)
	badM.WriteByte(99) // out of bounds
	if err := parseMonsterDraw(&mType, diffMemFile(badM.Bytes()), "", nil); err == nil {
		t.Fatalf("expected error on invalid monster anim index")
	}

	// 3. getAnimFrameInd & DrawAnimVector & DrawAnimState (all AnimKind variants and flags).
	vp := diffSetupViewport(128, 128)
	tBasic := diffRegisterClientThing(t, c, "VecThing")
	dr := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tBasic.Index(), image.Pt(64, 64))
	ani := diffMakeAnimVector(3, 1, client.AnimOneShot, nil)
	dr.DrawData = unsafe.Pointer(ani)
	dr.AnimStart = 10
	s.SetFrame(12) // (12-10)/2 = 1
	if got := c.getAnimFrameInd(dr, ani); got != 1 {
		t.Fatalf("AnimOneShot in-bounds = %d, want 1", got)
	}
	s.SetFrame(50) // clamped to 2
	if got := c.getAnimFrameInd(dr, ani); got != 2 {
		t.Fatalf("AnimOneShot clamped = %d, want 2", got)
	}
	if got := c.DrawAnimVector(vp, dr); got != 1 {
		t.Fatalf("DrawAnimVector = %d, want 1", got)
	}
	ani.Kind = client.AnimLoop
	dr.NetCode32 = 0
	s.SetFrame(2)
	if got := c.getAnimFrameInd(dr, ani); got != 1 {
		t.Fatalf("AnimLoop in-bounds = %d, want 1", got)
	}
	s.SetFrame(10) // (10)/2 = 5 % 3 = 2
	if got := c.getAnimFrameInd(dr, ani); got != 2 {
		t.Fatalf("AnimLoop wrap = %d, want 2", got)
	}
	ani.Kind = client.AnimRandom
	if got := c.getAnimFrameInd(dr, ani); got < 0 || got >= 3 {
		t.Fatalf("AnimRandom out of bounds: %d", got)
	}
	ani.Kind = client.AnimSlave
	dr.AnimFrameSlave = 2
	if got := c.getAnimFrameInd(dr, ani); got != 2 {
		t.Fatalf("AnimSlave = %d, want 2", got)
	}
	ani.Kind = client.AnimKind(99)
	if got := c.getAnimFrameInd(dr, ani); got != 0 {
		t.Fatalf("AnimKind default = %d, want 0", got)
	}

	// DrawAnimState: flags&2, flags&4, else (0 and 2), Cnt40==0, and AnimLoop.
	stData, freeSt := alloc.New(client.AnimateStateDrawData{})
	defer freeSt()
	stData.States[0] = *diffMakeAnimVector(2, 0, client.AnimLoop, nil)
	stData.States[1] = *diffMakeAnimVector(0, 0, client.AnimOneShot, nil)
	stData.States[2] = *diffMakeAnimVector(2, 0, client.AnimOneShot, nil)
	dr.DrawData = unsafe.Pointer(stData)
	dr.Flags70Val = 2
	if got := c.DrawAnimState(vp, dr); got != 1 {
		t.Fatalf("DrawAnimState(flags=2) = %d", got)
	}
	dr.Flags70Val = 4 // Cnt40 == 0
	if got := c.DrawAnimState(vp, dr); got != 1 {
		t.Fatalf("DrawAnimState(flags=4, Cnt40=0) = %d", got)
	}
	dr.Flags70Val = 8 // (8>>2)&2 == 2
	if got := c.DrawAnimState(vp, dr); got != 1 {
		t.Fatalf("DrawAnimState(flags=8) = %d", got)
	}

	// AnimOneShotRemove: in-bounds then past end deletes drawable and returns 0.
	aniRem := diffMakeAnimVector(2, 0, client.AnimOneShotRemove, nil)
	dr.DrawData = unsafe.Pointer(aniRem)
	dr.AnimStart = 10
	s.SetFrame(10)
	if got := c.getAnimFrameInd(dr, aniRem); got != 0 {
		t.Fatalf("AnimOneShotRemove in-bounds = %d, want 0", got)
	}
	s.SetFrame(20)
	if got := c.DrawAnimVector(vp, dr); got != 0 {
		t.Fatalf("DrawAnimVector(AnimOneShotRemove expired) = %d, want 0", got)
	}

	// 4. drawMonsterUpdate: all switch branches.
	mDr := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tBasic.Index(), image.Pt(64, 64))
	// Not MonsterLookAround -> early return
	c.drawMonsterUpdate(mDr)
	mDr.ObjSubClass = object.SubClass(object.MonsterLookAround)
	// AnimInd != 8 -> early return
	mDr.AnimInd = 0
	c.drawMonsterUpdate(mDr)
	mDr.AnimInd = 8
	// Frame&3 != 0 -> early return
	s.SetFrame(1)
	c.drawMonsterUpdate(mDr)
	s.SetFrame(4)
	// AnimFrameSlave == 0: loop until random < 15 increments it.
	for i := 0; i < 200; i++ {
		mDr.AnimFrameSlave = 0
		c.drawMonsterUpdate(mDr)
		if mDr.AnimFrameSlave == 1 {
			break
		}
	}
	if mDr.AnimFrameSlave != 1 {
		t.Fatalf("expected AnimFrameSlave 0 -> 1")
	}
	// AnimFrameSlave == 2: hit both v < 5 (-> 1) and 5 <= v < 10 (-> 3).
	var hitDown, hitUp bool
	for i := 0; i < 500 && !(hitDown && hitUp); i++ {
		mDr.AnimFrameSlave = 2
		c.drawMonsterUpdate(mDr)
		if mDr.AnimFrameSlave == 1 && mDr.Field_74_4 == 1 {
			hitDown = true
		}
		if mDr.AnimFrameSlave == 3 && mDr.Field_74_4 == 2 {
			hitUp = true
		}
	}
	if !hitDown || !hitUp {
		t.Fatalf("expected both branches at AnimFrameSlave==2, hitDown=%v hitUp=%v", hitDown, hitUp)
	}
	// AnimFrameSlave == 4: loop until v < 15 decrements it.
	for i := 0; i < 200; i++ {
		mDr.AnimFrameSlave = 4
		c.drawMonsterUpdate(mDr)
		if mDr.AnimFrameSlave == 3 {
			break
		}
	}
	// default (AnimFrameSlave == 1 and 3): Field_74_4 in {0 (<2 & >=2), 1, 2, 99}.
	mDr.AnimFrameSlave = 1
	mDr.Field_74_4 = 0
	c.drawMonsterUpdate(mDr) // 1 -> 2
	mDr.AnimFrameSlave = 3
	mDr.Field_74_4 = 0
	c.drawMonsterUpdate(mDr) // 3 -> 2
	mDr.AnimFrameSlave = 1
	mDr.Field_74_4 = 1
	c.drawMonsterUpdate(mDr) // 1 -> 0
	mDr.AnimFrameSlave = 3
	mDr.Field_74_4 = 2
	c.drawMonsterUpdate(mDr) // 3 -> 4
	mDr.AnimFrameSlave = 1
	mDr.Field_74_4 = 99
	c.drawMonsterUpdate(mDr) // resets to 2, Field_74_4 = 0
	if mDr.AnimFrameSlave != 2 || mDr.Field_74_4 != 0 {
		t.Fatalf("default Field_74_4 reset failed: slave=%d f74=%d", mDr.AnimFrameSlave, mDr.Field_74_4)
	}

	// 5. DrawMonster & DrawMonsterHP & drawMonsterHP.
	tGhost := diffRegisterClientThing(t, c, "Ghost")
	mdd, freeMDD := alloc.New(client.MonsterDrawData{})
	defer freeMDD()
	mDr.DrawData = unsafe.Pointer(mdd)
	mDr.AnimInd = 0
	// Cnt40 == 0 -> early return 1
	if got := c.DrawMonster(vp, mDr); got != 1 {
		t.Fatalf("DrawMonster(Cnt40=0) = %d, want 1", got)
	}
	// Populate Anim[0] with 2 frames.
	mdd.Anim[0] = *diffMakeAnimVector(2, 0, client.AnimOneShot, nil)

	// Direction throttling (!GameFlag22, AnimDir != Field_108_0, AnimInd == 0).
	s.SetTickRate(30)
	s.SetFrame(100)
	mDr.AnimDir = 2
	mDr.UnionMonster().Field_108_0 = 1
	mDr.UnionMonster().Field_109 = 99 // elapsed 1 < 7 -> reverts AnimDir
	c.DrawMonster(vp, mDr)
	if mDr.AnimDir != 1 {
		t.Fatalf("expected AnimDir reverted to 1, got %d", mDr.AnimDir)
	}
	mDr.AnimDir = 2
	mDr.UnionMonster().Field_109 = 50 // elapsed 50 >= 7 -> accepts AnimDir=2
	c.DrawMonster(vp, mDr)
	if mDr.UnionMonster().Field_108_0 != 2 {
		t.Fatalf("expected Field_108_0 updated to 2")
	}

	// Ghost visibility: far (not drawn), close (< 40000), infravision.
	plUnit := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tBasic.Index(), image.Pt(10, 10))
	c.setClientPlayerUnit(plUnit)
	mDr.TypeIDVal = uint32(tGhost.Index())
	mDr.PosVec = image.Pt(500, 500) // far
	c.DrawMonster(vp, mDr)
	mDr.PosVec = image.Pt(20, 20) // close (< 40000)
	c.DrawMonster(vp, mDr)
	plUnit.Buffs = 1 << server.ENCHANT_INFRAVISION
	c.DrawMonster(vp, mDr)
	plUnit.Buffs = 0

	// Team dot (non-host + host + shopkeeper quest suppression) & Ally HP bar.
	mDr.TypeIDVal = uint32(tBasic.Index())
	mDr.NetCode32 = 55
	tm := s.Teams.Create(1)
	if tm == nil {
		t.Fatalf("Teams.Create(1) returned nil")
	}
	mDr.TeamVal.ID = tm.ID()
	plUnit.TeamVal.ID = tm.ID()

	// Register mDr in ally HP table at memmap (0x5D4594, 1200916): ID=55, Field4=1 (alt), X=50 (cur), Y=100 (max), Active=1.
	allyBase := memmap.PtrOff(0x5D4594, 1200916)
	*(*uint32)(unsafe.Add(allyBase, 0)) = 55
	*(*uint8)(unsafe.Add(allyBase, 4)) = 1
	*(*uint16)(unsafe.Add(allyBase, 6)) = 50
	*(*uint16)(unsafe.Add(allyBase, 8)) = 100
	*(*uint32)(unsafe.Add(allyBase, 12)) = 1

	// Register mDr as friend via MSG_OBJECT_FRIEND_ADD (opcode 52).
	nox_xxx_gameSetCliConnected(true)
	c.nox_xxx_netOnPacketRecvCli48EA70(0, []byte{52, 55, 0})

	// Non-host path with GameplayFlag4 + friend dot + ally HP.
	noxflags.UnsetGame(noxflags.GameHost)
	noxflags.SetGamePlay(noxflags.GameplayFlag4)
	c.DrawMonster(vp, mDr)

	// Host path with HostPlayerIndex unit + Quest shopkeeper dot suppression.
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeQuest)
	hostPl := s.Players.ByIndRaw(server.HostPlayerIndex)
	hostPl.PlayerInd = byte(server.HostPlayerIndex)
	hostPl.Active = 1
	hostObj := diffNewServerObj(s)
	hostObj.TeamVal.ID = tm.ID()
	hostPl.PlayerUnit = hostObj
	mDr.ObjClass = object.ClassMonster
	mDr.ObjSubClass = object.SubClass(object.MonsterShopkeeper)
	c.DrawMonster(vp, mDr)
	hostPl.PlayerUnit = nil
	hostPl.Active = 0

	// drawMonsterHP edge cases: nil dr, maxHP==0, alt==false, alt==true, zsz < 30.
	c.drawMonsterHP(vp, nil, 10, 20, false)
	mDr.ZSizeMin = 0
	mDr.ZSizeMax = 10 // < 30 -> clamped to 30
	c.drawMonsterHP(vp, mDr, 10, 0, false)
	c.drawMonsterHP(vp, mDr, 10, 20, false)
	c.drawMonsterHP(vp, mDr, 10, 20, true)

	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(mDr)
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(plUnit)
}

func TestDifferentialDrawableNPCAndPlayer(t *testing.T) {
	s, c := setupDiffServerClient(t)
	setupDiffRenderBuf(t, c, 256, 256)
	diffSetDataDir(t, diffDataPath(t))
	diffLoadVideoBag(t, c)
	diffInitClientDrawables(t, c, 16)

	saveMemmapBytes(t, 0x5D4594, 1197368, 4)
	saveMemmapBytes(t, 0x5D4594, 1093176, 4)
	saveMemmapBytes(t, 0x587000, 215824, server.PlayerWeaponCnt*4)
	origCliNetCode := legacy.ClientPlayerNetCode()
	origCurPl := getCurPlayer()
	t.Cleanup(func() {
		c.setClientPlayerUnit(nil)
		setCurPlayer(origCurPl)
		legacy.Nox_xxx_cliShowHideTubes_470AA0(0)
		legacy.ClientSetPlayerNetCode(origCliNetCode)
	})

	// 1. parsePlayerDraw: immediate END, invalid anim name, invalid equip name, full valid multi-STAT.
	{
		var b bytes.Buffer
		diffWriteU32(&b, 0x454E4420)
		var ot client.ObjectType
		if err := parsePlayerDraw(&ot, diffMemFile(b.Bytes()), "", nil); err == nil {
			t.Fatalf("expected error on immediate END")
		}
	}
	{
		var b bytes.Buffer
		diffWriteU32(&b, 0x53544154)
		diffWriteStr8(&b, "BOGUS_ANIM")
		var ot client.ObjectType
		if err := parsePlayerDraw(&ot, diffMemFile(b.Bytes()), "", nil); err == nil {
			t.Fatalf("expected error on unsupported player anim")
		}
	}
	{
		var b bytes.Buffer
		diffWriteU32(&b, 0x53544154)
		diffWriteStr8(&b, server.PlayerAnimNames[0])
		b.WriteByte(1)
		b.WriteByte(0)
		diffWriteStr8(&b, "OneShot")
		diffWriteU32(&b, 0x45515549) // non-END, non-STAT
		diffWriteStr8(&b, "BOGUS_EQUIP")
		var ot client.ObjectType
		if err := parsePlayerDraw(&ot, diffMemFile(b.Bytes()), "", nil); err == nil {
			t.Fatalf("expected error on unsupported player equip")
		}
	}
	{
		var b bytes.Buffer
		diffWriteU32(&b, 0x53544154)
		// First STAT: anim 0 with NAKED, one armor, one weapon (with id=-1 external ref).
		diffWriteStr8(&b, server.PlayerAnimNames[0])
		b.WriteByte(1)
		b.WriteByte(0)
		diffWriteStr8(&b, "OneShot")
		for _, eq := range []string{"NAKED", server.PlayerArmorNames[0], server.PlayerWeaponNames[1]} {
			diffWriteU32(&b, 0x45515549)
			diffWriteStr8(&b, eq)
			for i := 0; i < 8; i++ {
				if i == 0 {
					diffWriteI32(&b, -1)
					b.WriteByte(1)
					diffWriteStr8(&b, "extEq")
				} else {
					diffWriteI32(&b, 0)
				}
			}
		}
		// Second STAT: anim 1 with NAKED then END.
		diffWriteU32(&b, 0x53544154)
		diffWriteStr8(&b, server.PlayerAnimNames[1])
		b.WriteByte(1)
		b.WriteByte(0)
		diffWriteStr8(&b, "Loop")
		diffWriteU32(&b, 0x45515549)
		diffWriteStr8(&b, "NAKED")
		for i := 0; i < 8; i++ {
			diffWriteI32(&b, 0)
		}
		diffWriteU32(&b, 0x454E4420)
		var ot client.ObjectType
		if err := parsePlayerDraw(&ot, diffMemFile(b.Bytes()), "", nil); err != nil {
			t.Fatalf("parsePlayerDraw valid failed: %v", err)
		}
		if ot.DrawFunc != legacy.Get_nox_thing_player_draw() || ot.DrawData == nil {
			t.Fatalf("parsePlayerDraw did not populate DrawFunc/DrawData")
		}
	}

	// Build a PlayerDrawData usable by both DrawNPC and DrawPlayer.
	sampleImg := c.r.Bag.ImageByIndex(1)
	if sampleImg == nil {
		t.Fatalf("expected non-nil sample image from video.bag")
	}
	pdd, freePDD := alloc.New(client.PlayerDrawData{})
	defer freePDD()
	setupPAnim := func(idx int, cnt uint16, kind client.AnimKind) {
		pa := &pdd.Anim[idx]
		pa.Base = *diffMakeAnimVector(cnt, 0, kind, sampleImg)
		pa.Naked = diffMakePlayerEquipAnim(int(cnt), sampleImg)
		pa.Armor[1] = diffMakePlayerEquipAnim(int(cnt), sampleImg)  // cloak bit 2
		pa.Armor[2] = diffMakePlayerEquipAnim(int(cnt), sampleImg)  // regular armor bit 4
		pa.Armor[24] = diffMakePlayerEquipAnim(int(cnt), sampleImg) // shield 0x1000000
		pa.Armor[25] = diffMakePlayerEquipAnim(int(cnt), sampleImg) // shield 0x2000000
		pa.Weapon[1] = diffMakePlayerEquipAnim(int(cnt), sampleImg) // quiver bit 2
		pa.Weapon[2] = diffMakePlayerEquipAnim(int(cnt), sampleImg) // weapon bit 4
	}
	setupPAnim(0, 2, client.AnimOneShot)
	setupPAnim(1, 2, client.AnimOneShot)
	setupPAnim(4, 2, client.AnimOneShot)
	setupPAnim(19, 2, client.AnimOneShot)
	setupPAnim(53, 2, client.AnimSlave)
	// Anim 21: OneShotRemove so we can test fi < 0!
	setupPAnim(21, 1, client.AnimOneShotRemove)

	tNewPlayer := diffRegisterClientThing(t, c, "NewPlayer")
	tNewPlayer.DrawData = unsafe.Pointer(pdd)
	tFlag := diffRegisterClientThing(t, c, "Flag")
	tFlag.DrawFunc = client.NewDrawFunc("diffFlagNoop", func(vp *noxrender.Viewport, dr *client.Drawable) int { return 1 })
	defer c.info.Free()

	vp := diffSetupViewport(256, 256)
	plUnit := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tNewPlayer.Index(), image.Pt(100, 100))
	plUnit.DrawData = unsafe.Pointer(pdd)
	c.setClientPlayerUnit(plUnit)

	// 2. DrawNPC:
	npcDr := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tNewPlayer.Index(), image.Pt(120, 120))
	npcDr.NetCode32 = 77
	// GameFlag22 with Cnt40 > 0 and Cnt40 == 0
	noxflags.SetGame(noxflags.GameFlag22)
	c.DrawNPC(vp, npcDr)
	savedCnt := pdd.Anim[0].Base.Cnt40
	pdd.Anim[0].Base.Cnt40 = 0
	c.DrawNPC(vp, npcDr)
	pdd.Anim[0].Base.Cnt40 = savedCnt
	noxflags.UnsetGame(noxflags.GameFlag22)

	// npc == nil -> return 1
	if got := c.DrawNPC(vp, npcDr); got != 1 {
		t.Fatalf("DrawNPC(npc==nil) = %d, want 1", got)
	}
	// Create NPC via s.NPCs.New(77)
	s.NPCs.Init()
	npc := s.NPCs.New(77)
	if npc == nil {
		t.Fatalf("NPCs.New(77) returned nil")
	}
	// Empty anim (ind = 2, Cnt40 == 0) -> return 1
	npcDr.AnimInd = 10 // case 9 -> returns ind=2 (Cnt40==0)
	if got := c.DrawNPC(vp, npcDr); got != 1 {
		t.Fatalf("DrawNPC(Cnt40==0) = %d, want 1", got)
	}
	// Expired AnimOneShotRemove (ind = 21) -> fi < 0 -> return 0
	npcDr.AnimInd = 7 // case 6 -> ind=21
	npcDr.AnimStart = 0
	s.SetFrame(50)
	if got := c.DrawNPC(vp, npcDr); got != 0 {
		t.Fatalf("DrawNPC(fi<0) = %d, want 0", got)
	}
	// Re-create npcDr (since AnimOneShotRemove deleted it!) and run full DrawNPC with team.
	npcDr = c.Nox_xxx_spriteLoadAdd_45A360_drawable(tNewPlayer.Index(), image.Pt(120, 120))
	npcDr.NetCode32 = 77
	npcDr.AnimInd = 9 // case 8 -> ind=1
	tm := s.Teams.Create(1)
	npcDr.TeamVal.ID = tm.ID()
	noxflags.UnsetGame(noxflags.GameHost)
	if got := c.DrawNPC(vp, npcDr); got != 1 {
		t.Fatalf("DrawNPC(full) = %d, want 1", got)
	}

	// 3. nox_xxx_spriteNPCInfo_49A4B0 & sub_4FA280: all switch cases and sub-branches.
	*memmap.PtrUint32(0x587000, uintptr(2*4)+215824) = 33
	if got := sub_4FA280(0); got != 0 {
		t.Fatalf("sub_4FA280(0) = %d, want 0", got)
	}
	if got := sub_4FA280(1 << 2); got != 33 {
		t.Fatalf("sub_4FA280(1<<2) = %d, want 33", got)
	}
	// cases 0..3: no weapon (res==0 -> random 23..24, then cached res with AnimFrameSlave!=0), and with weapon
	npcDr.AnimInd = 1
	npcDr.UnionEffect().Field_108 = 0
	npcDr.AnimFrameSlave = 0
	r1 := c.nox_xxx_spriteNPCInfo_49A4B0(npcDr, 0, 0)
	if r1 < 23 || r1 > 24 {
		t.Fatalf("case 0 unarmed = %d, want 23..24", r1)
	}
	npcDr.AnimFrameSlave = 1
	if r2 := c.nox_xxx_spriteNPCInfo_49A4B0(npcDr, 0, 0); r2 != r1 {
		t.Fatalf("case 0 cached = %d, want %d", r2, r1)
	}
	if got := c.nox_xxx_spriteNPCInfo_49A4B0(npcDr, 1<<2, 0); got != 33 {
		t.Fatalf("case 0 armed = %d, want 33", got)
	}
	// cases 4, 5: weapons&0x400 (fresh & cached), weapons&0x7FF8000, armor&0x3000000==0, armor&0x3000000!=0
	npcDr.AnimInd = 5
	npcDr.UnionEffect().Field_108 = 0
	npcDr.AnimFrameSlave = 0
	r4 := c.nox_xxx_spriteNPCInfo_49A4B0(npcDr, 0x400, 0)
	if r4 < 47 || r4 > 49 {
		t.Fatalf("case 4 w=0x400 = %d, want 47..49", r4)
	}
	npcDr.AnimFrameSlave = 1
	if r4b := c.nox_xxx_spriteNPCInfo_49A4B0(npcDr, 0x400, 0); r4b != r4 {
		t.Fatalf("case 4 cached = %d, want %d", r4b, r4)
	}
	if got := c.nox_xxx_spriteNPCInfo_49A4B0(npcDr, 0x8000, 0); got != 30 {
		t.Fatalf("case 4 w=0x8000 = %d, want 30", got)
	}
	if got := c.nox_xxx_spriteNPCInfo_49A4B0(npcDr, 0, 0); got != 0 {
		t.Fatalf("case 4 unarmed/unarmored = %d, want 0", got)
	}
	if got := c.nox_xxx_spriteNPCInfo_49A4B0(npcDr, 0, 0x1000000); got != 40 {
		t.Fatalf("case 4 shield = %d, want 40", got)
	}
	// cases 6, 7 (with/without 0x400), 8, 9, 11, 12, 13, default
	cases := []struct {
		animInd uint32
		weapons uint32
		want    int
	}{
		{7, 0, 21},
		{8, 0x400, 0x26},
		{8, 0, 0},
		{9, 0, 1},
		{10, 0, 2},
		{12, 0, 4},
		{13, 0, 6},
		{14, 0, 50},
		{20, 0, 0},
	}
	for _, tc := range cases {
		npcDr.AnimInd = tc.animInd
		if got := c.nox_xxx_spriteNPCInfo_49A4B0(npcDr, tc.weapons, 0); got != tc.want {
			t.Fatalf("AnimInd=%d w=%#x got %d, want %d", tc.animInd, tc.weapons, got, tc.want)
		}
	}
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(npcDr)

	// 4. DrawPlayer, sub_4B8FA0, DrawObjectName, DrawArmorAndWeapon, DrawArmor, sub_4B8CA0, DrawWeapon, sub_4B8E10, drawOtherPlayerHP.
	// Load fonts so DrawObjectName can measure/render strings cleanly.
	dataDir := diffDataPath(t)
	diffSetDataDir(t, dataDir)
	if err := c.loadGameFonts(); err != nil {
		t.Fatalf("loadGameFonts: %v", err)
	}
	t.Cleanup(func() { c.r.Fonts.Free() })

	pl1 := s.Players.NewRaw(server.HostPlayerIndex)
	pl1.SetName("HeroOne")
	pl1.NetCodeVal = 101
	pl2 := s.Players.NewRaw(1)
	pl2.SetName("HeroTwo")
	pl2.NetCodeVal = 102

	pDr1 := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tNewPlayer.Index(), image.Pt(100, 100))
	pDr1.DrawData = unsafe.Pointer(pdd)
	pDr1.NetCode32 = 101
	pDr1.TeamVal.ID = tm.ID()

	pDr2 := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tNewPlayer.Index(), image.Pt(150, 120))
	pDr2.DrawData = unsafe.Pointer(pdd)
	pDr2.NetCode32 = 102
	pDr2.TeamVal.ID = tm.ID()

	// Unknown player netcode -> pl == nil -> returns 1.
	pDrUnknown := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tNewPlayer.Index(), image.Pt(50, 50))
	pDrUnknown.NetCode32 = 999
	if got := c.DrawPlayer(vp, pDrUnknown); got != 1 {
		t.Fatalf("DrawPlayer(pl==nil) = %d, want 1", got)
	}
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(pDrUnknown)

	// Set curPlayer (pl1) and ClientPlayerNetCode = 101.
	setCurPlayer(pl1)
	legacy.ClientSetPlayerNetCode(101)
	c.setClientPlayerUnit(pDr1)

	// Self with flag + armor + weapon + team.
	pl1.WeaponEquip = 1 | 2 | 4
	pl1.ArmorEquip = 2 | 4 | (1 << 24)
	pl1.Weapon[0].Field0 = 1
	pDr1.AnimInd = 0
	pDr1.AnimDir = 7 // cloak early + shield late
	pDr1.AnimStart = 0
	pDr2.AnimStart = 0
	s.SetFrame(2)
	if got := c.DrawPlayer(vp, pDr1); got != 1 {
		t.Fatalf("DrawPlayer(self) = %d, want 1", got)
	}

	// Other player with Field3680&1 != 0 -> returns 1 early.
	pl2.Field3680 = 1
	if got := c.DrawPlayer(vp, pDr2); got != 1 {
		t.Fatalf("DrawPlayer(other observer) = %d, want 1", got)
	}
	// Other player invisible (enchant 0), different team, local player not observer/infravision -> returns 1 before name.
	pl2.Field3680 = 0
	pDr2.TeamVal.ID = 0
	pDr2.Buffs = 1 << 0
	if got := c.DrawPlayer(vp, pDr2); got != 1 {
		t.Fatalf("DrawPlayer(other invisible) = %d, want 1", got)
	}
	// Other player visible with same team, local player observer (v30=true), tubes shown, Quest mode -> draws otherPlayerHP!
	pl1.Field3680 = 1
	pDr2.TeamVal.ID = tm.ID()
	pDr2.Buffs = 0
	pl2.Field2282 = 75
	pl2.Field3680 = 0
	*memmap.PtrUint32(0x5D4594, 1093176) = 0
	legacy.Nox_xxx_cliShowHideTubes_470AA0(1)
	noxflags.SetGame(noxflags.GameModeQuest)
	if got := c.DrawPlayer(vp, pDr2); got != 1 {
		t.Fatalf("DrawPlayer(other quest HP) = %d, want 1", got)
	}
	// Also test drawOtherPlayerHP directly for nil and alt==true.
	c.drawOtherPlayerHP(vp, nil, 50, false)
	c.drawOtherPlayerHP(vp, pDr2, 50, true)
	pl1.Field3680 = 0
	noxflags.UnsetGame(noxflags.GameModeQuest)

	// sub_4B8FA0: chat bubble -> aind 19; AnimInd 4 without/with SNEAK -> 4 / 53 (with clamping!); Cnt40==0 -> nil; fi<0 -> nil.
	// Allocate a chat bubble in 32-bit handle memory pointing to pDr1.NetCode32.
	bubbleBuf, freeBubble := alloc.Malloc(700)
	defer freeBubble()
	// net_code is at offset 656 inside c_struct_nox_chat_bubble_t (318*2=636, +4+4+2+2+4+4=656).
	*(*uint32)(unsafe.Add(bubbleBuf, 656)) = pDr1.NetCode32
	*memmap.PtrUint32(0x5D4594, 1197368) = uint32(uintptr(bubbleBuf))
	pDr1.AnimInd = 0
	if _, panim, _ := c.sub_4B8FA0(pDr1); panim != &pdd.Anim[19] {
		t.Fatalf("expected chat bubble anim 19")
	}
	// DrawObjectName returns early when chat bubble active.
	c.DrawObjectName(vp, pDr1, tm, "BubbleName")
	*memmap.PtrUint32(0x5D4594, 1197368) = 0

	pDr1.AnimInd = 4
	pDr1.Buffs = 0
	if _, panim, _ := c.sub_4B8FA0(pDr1); panim != &pdd.Anim[4] {
		t.Fatalf("expected anim 4 without sneak")
	}
	pDr1.Buffs = 1 << server.ENCHANT_SNEAK
	pDr1.AnimFrameSlave = 99 // exceeds len(arr)=2 -> clamped to 1!
	if _, panim, fi := c.sub_4B8FA0(pDr1); panim != &pdd.Anim[53] || fi != 1 {
		t.Fatalf("expected anim 53 clamped fi=1, got fi=%d", fi)
	}
	pDr1.Buffs = 0
	// Cnt40 == 0 -> sub_4B8FA0 returns nil -> DrawPlayer returns 0.
	pDr1.AnimInd = 2
	if got := c.DrawPlayer(vp, pDr1); got != 0 {
		t.Fatalf("DrawPlayer(Cnt40==0) = %d, want 0", got)
	}
	// Expired AnimOneShotRemove in sub_4B8FA0 -> fi < 0 -> returns nil.
	pDrTemp := c.Nox_xxx_spriteLoadAdd_45A360_drawable(tNewPlayer.Index(), image.Pt(10, 10))
	pDrTemp.DrawData = unsafe.Pointer(pdd)
	pDrTemp.AnimInd = 21
	pDrTemp.AnimStart = 0
	s.SetFrame(50)
	if img, _, fi := c.sub_4B8FA0(pDrTemp); img != nil || fi != -1 {
		t.Fatalf("expected nil/-1 for expired AnimOneShotRemove")
	}

	// DrawObjectName: empty name, coop suppression, ext DisplayName + DisplayNameColor.
	c.DrawObjectName(vp, pDr1, nil, "")
	noxflags.SetGame(noxflags.GameModeCoop)
	c.DrawObjectName(vp, pDr1, nil, "SuppressedInCoop")
	c.Objs.Ext.Attach(pDr1)
	pDr1.GetExt().Data = &client.DrawableExtData{
		DisplayName:      "CustomName",
		DisplayNameColor: color.RGBA{R: 255, G: 0, B: 0, A: 255},
	}
	c.DrawObjectName(vp, pDr1, nil, "Ignored")
	pDr1.GetExt().Data = nil
	noxflags.UnsetGame(noxflags.GameModeCoop)

	// DrawArmorAndWeapon, DrawArmor, DrawWeapon: cover ALL branches (dirs, invuln even/odd, freeze even/odd, cloak early/late, shield 0x1000000 & 0x2000000 early/late).
	var earr server.EquipArmorData
	var warr server.EquipWeaponData
	panim := &pdd.Anim[0]

	// Set up modifier definitions so sub_4B8CA0 and sub_4B8E10 hit found==nil, m==nil, AND m!=nil with modifier effects!
	// First call with empty earr/warr -> found == nil.
	sub_4B8CA0(&earr, 4)
	c.sub_4B8E10(&warr, 4)

	// Populate earr[0] and warr[0] with Field0=4 and a modifier effect -> m == nil first.
	modEff, freeModEff := alloc.New(server.ModifierEff{})
	defer freeModEff()
	modEff.Color24 = types.RGB{R: 12, G: 34, B: 56}
	earr[0].Field0 = 4
	earr[0].Field4[0] = unsafe.Pointer(modEff)
	warr[0].Field0 = 4
	warr[0].Field4[0] = unsafe.Pointer(modEff)
	sub_4B8CA0(&earr, 4)
	c.sub_4B8E10(&warr, 4)

	// Load real modifier.bin + thing.bin definitions or register modifier defs so m != nil!
	s.Server.Modif.Nox_xxx_parseModifierBin_412930("modifier.bin")
	if defA := s.Server.Modif.Nox_xxx_equipClothFindDefByTT413270(0); defA == nil {
		// Find first valid armor & weapon modifier bit IDs.
		for bit := uint32(1); bit != 0; bit <<= 1 {
			if id := s.Server.Armor.Sub_415CD0(bit); id != 0 {
				if m := s.Server.Modif.Nox_xxx_equipClothFindDefByTT413270(id); m != nil {
					earr[1].Field0 = bit
					earr[1].Field4[0] = unsafe.Pointer(modEff)
					sub_4B8CA0(&earr, bit)
					break
				}
			}
		}
		for bit := uint32(1); bit != 0; bit <<= 1 {
			if id := s.Server.Weapons.Sub_415840(bit); id != 0 {
				if m := s.Server.Modif.Nox_xxx_getProjectileClassById413250(id); m != nil {
					warr[1].Field0 = bit
					warr[1].Field4[0] = unsafe.Pointer(modEff)
					c.sub_4B8E10(&warr, bit)
					break
				}
			}
		}
	}

	// DrawArmor with:
	// (a) AnimDir=7 (cloak early, shield 0x2000000 late), invuln=true, odd frame
	pDr1.AnimInd = 0
	pDr1.AnimDir = 7
	pDr1.Buffs = 1 << server.ENCHANT_INVULNERABLE
	s.SetFrame(3)
	c.DrawArmor(vp, pDr1, 2|4|(1<<25), &earr, panim, 0)
	// (b) AnimDir=1 (cloak late, shield 0x1000000 in main loop), invuln=true, even frame
	pDr1.AnimDir = 1
	s.SetFrame(2)
	c.DrawArmor(vp, pDr1, 2|4|(1<<24), &earr, panim, 0)
	// (c) AnimDir=1 (cloak late, shield 0x1000000 in main loop), invuln=false
	pDr1.Buffs = 0
	c.DrawArmor(vp, pDr1, 2|4|(1<<24), &earr, panim, 0)
	// (d) AnimDir=0 (cloak late, shield 0x1000000 late), invuln=false
	pDr1.AnimDir = 0
	c.DrawArmor(vp, pDr1, 2|(1<<24), &earr, panim, 0)

	// DrawWeapon with:
	// (a) ENCHANT_FREEZE on odd frame, bit 2 + bit 4 + bit 8 (eani==nil skipped)
	pDr1.Buffs = 1 << server.ENCHANT_FREEZE
	s.SetFrame(3)
	c.DrawWeapon(vp, pDr1, 2|4|8, &warr, panim, 0)
	// (b) no freeze on even frame
	pDr1.Buffs = 0
	s.SetFrame(2)
	c.DrawWeapon(vp, pDr1, 2|4|8, &warr, panim, 0)
	// DrawArmorAndWeapon with AnimDir=1 (else branch)
	pDr1.AnimDir = 1
	c.DrawArmorAndWeapon(vp, pDr1, pl1, panim, 0)

	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(pDr1)
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(pDr2)
}
