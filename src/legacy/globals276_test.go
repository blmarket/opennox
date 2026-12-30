package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
)

// TestSmallLegacyFiles276 covers 14 small C files (20 functions):
//   - client__draw__weapondraw.c: nox_thing_weapon_draw, nox_thing_weapon_animate_draw, nox_thing_spherical_shield_draw
//   - client__draw__glyphdraw.c: nox_thing_glyph_draw
//   - client__draw__canidraw.c: nox_thing_cond_animate_draw
//   - client__io__win95__focus.c: sub_42EBB0
//   - server__system__cscrfunc.c: nox_xxx_netSendChat_528AC0
//   - client__network__deathmsg.c: sub_4952E0
//   - client__draw__maidendraw.c: nox_thing_maiden_draw
//   - client__draw__boulderdraw.c: nox_thing_boulder_draw
//   - client__draw__arrowdraw.c: nox_thing_arrow_draw, nox_thing_weak_arrow_draw
//   - client__draw__partscrn.c: nox_client_screenParticleDraw_489700
//   - client__gui__guigen.c: nox_xxx_mapGenClientText_4A9D00
//   - server__gamemech__explevel.c: sub_56F980, sub_4EF2E0_exp_level, nox_xxx_plyrGiveExp_4EF3A0_exp_level
//   - server__object__objutil.c: nox_xxx_itemGetName_4E77E0_obj_util
//   - server__ability__ability.c: nox_xxx_abilGetSuccess_4FB960_ability, nox_xxx_abilityRewardServ_4FB9C0_ability
func TestSmallLegacyFiles276(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(300)
	newServerObjs(t, s, 16)
	_ = newTestNet(t)
	_ = newTestNetList(t, s)
	_ = traceSounds(t, s)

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
	spawnDr := newCmem(t, int(unsafe.Sizeof(client.Drawable{})))
	rc := &testClient275{
		testClient: &testClient{c: cl},
		r:          &testRender275{testRender201: r201},
		sm:         strman.New(),
		light:      unsafe.Slice((*uint32)(lightMem.ptr(0)), 8),
		calls:      &drawCalls,
		spawn:      (*client.Drawable)(spawnDr.ptr(0)),
	}

	oldClient, oldConsole := GetClient, GetConsole
	GetClient = func() Client { return rc }
	cn := console.New(nil)
	GetConsole = func() *console.Console { return cn }
	t.Cleanup(func() {
		GetClient, GetConsole = oldClient, oldConsole
		cl.Objs.List1 = nil
	})

	cmemAt(memmap.PtrOff(0x587000, 185464), 4).restored(t).set32(0, 10000)

	var res []any
	drSize := int(unsafe.Sizeof(client.Drawable{}))
	vp := newCmem(t, 64)
	vp.set32(0, 10)
	vp.set32(4, 20)
	vp.set32(16, 2)
	vp.set32(20, 4)
	vp.set32(32, 640)
	vp.set32(36, 480)

	imgArr := newCmem(t, 128)
	staticData := newCmem(t, 8)
	animData := newCmem(t, 32)
	animData.set32(0, 1)
	animData.set32(4, 1)
	animData.set32(8, 0)
	animData.setPtr(12, imgArr)

	// 1. weapondraw.c
	{
		dr := newCmem(t, drSize)
		dr.set32(112, 0x40000) // static_draw early skip
		dr.setPtr(304, staticData)
		res = append(res, "weap_draw", ctest_nox_thing_weapon_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))

		dr.setPtr(304, animData)
		res = append(res, "weap_anim", ctest_nox_thing_weapon_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))

		// spherical_shield_draw: missing sprite -> deletes static & returns 0
		dr.set32(432, 0x8001) // high bit set
		res = append(res, "sph_shield_static", ctest_nox_thing_spherical_shield_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
		dr.set32(432, 0x0001) // dynamic
		res = append(res, "sph_shield_dyn", ctest_nox_thing_spherical_shield_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
	}

	// 2. glyphdraw.c
	{
		dr := newCmem(t, drSize)
		dr.setPtr(304, animData)
		dr.set32(12, 50)
		dr.set32(16, 50)
		plrDr := newCmem(t, drSize)
		plrDr.set32(12, 50)
		plrDr.set32(16, 50)
		gPlr := cmemAt(memmap.PtrOff(0x852978, 8), 4).restored(t)

		// Without game flag 2
		noxflags.ResetGame()
		res = append(res, "glyph_nogf", ctest_nox_thing_glyph_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))

		// With game flag 2 + player drawable + far away (>= 22500)
		noxflags.SetGame(noxflags.GameFlag(2))
		gPlr.setPtr(0, plrDr)
		dr.set32(12, 500)
		res = append(res, "glyph_far", ctest_nox_thing_glyph_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))

		// Close (< 22500)
		dr.set32(12, 60)
		res = append(res, "glyph_near", ctest_nox_thing_glyph_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))

		// Flags30 & 0x40000000
		dr.set32(120, 0x40000000)
		res = append(res, "glyph_f30", ctest_nox_thing_glyph_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
	}

	// 3. canidraw.c
	{
		dr := newCmem(t, drSize)
		// nox_thing_cond_animate_draw_t: count[2], frame_dur[2], kind[2], images[2]
		condData := newCmem(t, 48)
		condData.set32(4, 2)        // count[0]
		condData.set32(8, 2)        // count[1]
		condData.set32(12, 1)       // frame_dur[0]
		condData.set32(16, 1)       // frame_dur[1]
		condData.set32(20, 2)       // kind[0] = 2 (loop)
		condData.set32(24, 5)       // kind[1] = 5 (field_77)
		condData.setPtr(28, imgArr) // images[0]
		condData.setPtr(32, imgArr) // images[1]
		dr.setPtr(304, condData)
		dr.set32(308, 1) // field_77

		dr.set32(120, 0x1000000) // uses index 0 (kind 2)
		res = append(res, "cani_0", ctest_nox_thing_cond_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
		dr.set32(120, 0) // uses index 1 (kind 5)
		res = append(res, "cani_1", ctest_nox_thing_cond_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
		condData.set32(24, 99) // invalid kind -> returns 0
		res = append(res, "cani_inv", ctest_nox_thing_cond_animate_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
	}

	// 4. focus.c: sub_42EBB0
	{
		p1, n1, p2, n2 := ctest_focus_state()
		t.Cleanup(func() { ctest_focus_restore((*obj_5D4594_754088_t)(p1), n1, (*obj_5D4594_754088_t)(p2), n2) })
		ctest_focus_restore(nil, 0, nil, 0)

		nm1 := newCmem(t, 16)
		copy(nm1, "FocusOne\x00")
		nm2 := newCmem(t, 16)
		copy(nm2, "FocusTwo\x00")
		ctest_sub_42EBB0(1, 111, nm1.ptr(0))
		ctest_sub_42EBB0(2, 222, nm2.ptr(0))
		ctest_sub_42EBB0(3, 333, nm2.ptr(0)) // ignored
		ap1, an1, ap2, an2 := ctest_focus_state()
		res = append(res, "focus", ap1 != nil, an1, ap2 != nil, an2)
		alloc.FreePinned(ap1)
		alloc.FreePinned(ap2)
	}

	// 5. cscrfunc.c: nox_xxx_netSendChat_528AC0
	{
		u := newObject(t)
		setObjServer(t, u, s)
		u.setf32(56, 123.0)
		u.setf32(60, 456.0)
		msg := newCmem(t, 64)
		putUTF16Z(msg, 0, "Hello Chat")
		res = append(res, "send_chat", ctest_nox_xxx_netSendChat_528AC0((*nox_object_t)(u.ptr(0)), msg.ptr(0), 5))
	}

	// 6. deathmsg.c: sub_4952E0
	{
		fmtMem := cmemAt(memmap.PtrOff(0x587000, 161668), 32).restored(t)
		putUTF16Z(fmtMem, 0, "%s %s")
		pkt := newCmem(t, 16)
		pkt.set16(2, 0)
		pkt.set16(4, 0)
		pkt.set16(6, 0)
		res = append(res, "deathmsg_nasty", ctest_sub_4952E0(pkt.ptr(0)))
	}

	// 7. maidendraw.c: nox_thing_maiden_draw
	{
		dr := newCmem(t, drSize)
		dr.set32(128, 999) // field_32
		noxflags.ResetGame()
		// Without 0x200000 and no NPC -> returns 1
		res = append(res, "maiden_nonpc", ctest_nox_thing_maiden_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
	}

	// 8. boulderdraw.c: nox_thing_boulder_draw
	{
		dr := newCmem(t, drSize)
		randData := newCmem(t, 12)
		randData.setPtr(4, imgArr)
		dr.setPtr(304, randData)
		dr.set32(12, 100)
		dr.set32(16, 100)
		// First call initializes 432,436 -> dist 0 < 100
		res = append(res, "boulder_init", ctest_nox_thing_boulder_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))), dr.u32(432), dr.u32(436))
		// Move (+20, +20) -> v3>0, v4>0
		dr.set32(12, 120)
		dr.set32(16, 120)
		res = append(res, "boulder_pp", ctest_nox_thing_boulder_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))), dr.u32(440), dr.u32(444))
		// Move (-20, +20) -> v3<=0, v4>0
		dr.set32(12, 100)
		dr.set32(16, 140)
		res = append(res, "boulder_np", ctest_nox_thing_boulder_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))), dr.u32(440), dr.u32(444))
		// Move (+20, -20) -> v3>0, v4<=0
		dr.set32(12, 120)
		dr.set32(16, 120)
		res = append(res, "boulder_pn", ctest_nox_thing_boulder_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))), dr.u32(440), dr.u32(444))
		// Move (-20, -20) -> v3<=0, v4<=0
		dr.set32(12, 100)
		dr.set32(16, 100)
		res = append(res, "boulder_nn", ctest_nox_thing_boulder_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))), dr.u32(440), dr.u32(444))
	}

	// 9. arrowdraw.c: nox_thing_arrow_draw, nox_thing_weak_arrow_draw
	{
		gArr1 := cmemAt(memmap.PtrOff(0x5D4594, 1313720), 4).restored(t)
		gArr2 := cmemAt(memmap.PtrOff(0x5D4594, 1313724), 4).restored(t)
		gArr1.set32(0, 10)
		gArr2.set32(0, 11)

		dr := newCmem(t, drSize)
		randData := newCmem(t, 12)
		randData.setPtr(4, imgArr)
		dr.setPtr(304, randData)
		dr.set32(12, 100)
		dr.set32(16, 100)
		dr.set32(324, 100) // a2[81]
		dr.set32(328, 100) // a2[82]
		res = append(res, "arrow_near", ctest_nox_thing_arrow_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
		res = append(res, "warrow_near", ctest_nox_thing_weak_arrow_draw((*nox_draw_viewport_t)(vp.ptr(0)), (*nox_drawable)(dr.ptr(0))))
	}

	// 10. partscrn.c: nox_client_screenParticleDraw_489700
	{
		spAllocVar := cvar(ctestvar_nox_alloc_screenParticles_806044()).restored(t)
		spCls := alloc.NewClass("TestScreenParticles", 64, 8)
		t.Cleanup(spCls.Free)
		spAllocVar.set32(0, uint32(uintptr(spCls.UPtr())))

		partPtr := spCls.NewObject()
		part := cmemAt(partPtr, 64)
		// Out of bounds -> returns 0 (frees part back to spCls)
		part.set32(24, 0)
		part.set32(28, 0)
		res = append(res, "part_oob", ctest_nox_client_screenParticleDraw_489700((*noxrender.Viewport)(vp.ptr(0)), (*nox_screenParticle)(part.ptr(0))))

		// In bounds, growing (field_40[2] == 1)
		part2 := cmemAt(spCls.NewObject(), 64)
		part2.set32(24, 50<<16)
		part2.set32(28, 50<<16)
		part2.set32(16, 1<<16)
		part2.set32(20, 2<<16)
		part2.set32(36, 100)
		part2[40] = 2 // size
		part2[41] = 1 // timer
		part2[42] = 1 // growing
		part2[43] = 3 // reset
		res = append(res, "part_in", ctest_nox_client_screenParticleDraw_489700((*noxrender.Viewport)(vp.ptr(0)), (*nox_screenParticle)(part2.ptr(0))),
			part2[40], part2[41], part2[42], part2.u32(24), part2.u32(28))
	}

	// 11. guigen.c: nox_xxx_mapGenClientText_4A9D00
	{
		gCur := cmemAt(memmap.PtrOff(0x5D4594, 1309668), 4).restored(t)
		gCur.set32(0, 42)
		pkt := newCmem(t, 8)
		pkt[0] = 0x9B
		pkt.set16(1, 42)
		// Same value -> early return
		res = append(res, "guigen_same", ctest_nox_xxx_mapGenClientText_4A9D00(pkt.ptr(0)))
	}

	// 12. explevel.c: sub_56F980
	{
		head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
		key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
		sum := cvar(ctestvar_dword_5d4594_2516328()).restored(t)
		cnt := cmemAt(memmap.PtrOff(0x587000, 311204), 2).restored(t)
		cnt.set16(0, 0)
		clear(cmemAt(memmap.PtrOff(0x5D4594, 2516388), 40).restored(t))
		node := newCmem(t, 16)
		const validID = int32(657757280)
		k := uint32(0x11223344)
		key.set32(0, k)
		sum.set32(0, ^k)
		node.set32(0, uint32(validID)^k)
		node.set32(4, 10^k)
		head.setPtr(0, node)

		res = append(res, "s56F980_lt", ctest_sub_56F980(100, 5))
		res = append(res, "s56F980_hit", ctest_sub_56F980(validID, 5), node.u32(4)^key.u32(0))
	}

	// 13. objutil.c: nox_xxx_itemGetName_4E77E0_obj_util
	{
		outBuf := cmemAt(memmap.PtrOff(0x5D4594, 1565660), 256).restored(t)
		clear(outBuf)
		u := newObject(t)
		setObjServer(t, u, s)
		u.set32(8, 0) // not item/weapon/armor -> NoDescription
		p := ctest_nox_xxx_itemGetName_4E77E0_obj_util(int32(u.addr(0)))
		res = append(res, "itemname_nodesc", p == memmap.PtrOff(0x5D4594, 1565660), getUTF16Z(outBuf, 0))
	}

	// 14. ability.c: nox_xxx_abilGetSuccess_4FB960_ability & nox_xxx_abilityRewardServ_4FB9C0_ability
	{
		tbl := cmemAt(memmap.PtrOff(0x587000, 217092), 24).restored(t)
		sAbil := newCmem(t, 16)
		copy(sAbil, "AbilSuccess\x00")
		tbl.setPtr(4, sAbil)
		ctest_nox_xxx_abilGetSuccess_4FB960_ability(1)

		u := newObject(t)
		setObjServer(t, u, s)
		u.set32(8, 0) // not player -> 0
		res = append(res, "abil_noplr", ctest_nox_xxx_abilityRewardServ_4FB9C0_ability(int32(u.addr(0)), 1, 0))
		u.set32(8, 4) // player
		pl := s.Players.NewRaw(1)
		udPl := newCmem(t, 300)
		udPl.set32(276, uint32(uintptr(unsafe.Pointer(pl))))
		u.setPtr(748, udPl)
		res = append(res, "abil_badid", ctest_nox_xxx_abilityRewardServ_4FB9C0_ability(int32(u.addr(0)), 0, 0))
		res = append(res, "abil_ok", ctest_nox_xxx_abilityRewardServ_4FB9C0_ability(int32(u.addr(0)), 1, 0))
		res = append(res, "abil_dup", ctest_nox_xxx_abilityRewardServ_4FB9C0_ability(int32(u.addr(0)), 1, 0))
	}

	require.Equal(t, "cc7ee584be6d0fbdba90246f83e478cf8827a326", hashResults(res...))
}
