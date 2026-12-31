package mapio

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialRWWindowWalls(t *testing.T) {
	dir := t.TempDir()
	corners := MapCorners{
		{X: 20 * 23, Y: 10 * 23},
		{X: 10 * 23, Y: 20 * 23},
		{X: 30 * 23, Y: 20 * 23},
		{X: 20 * 23, Y: 30 * 23},
	}

	// ver > 2 fails.
	hBad := newDiffHost()
	cf := writeRawCF(t, dir, "win_v3.bin", appendU16(nil, 3))
	hBad.setCF(cf)
	if res := New(hBad).RWWindowWalls(nil); res != 0 {
		t.Fatalf("ver=3 got %d, want 0", res)
	}
	cf.Close()

	// Write with corners: one window wall inside, one window wall outside, one non-window inside.
	hW := newDiffHost()
	hW.addWall(&server.Wall{X5: 20, Y6: 20, Flags4: 0x40})
	hW.addWall(&server.Wall{X5: 2, Y6: 2, Flags4: 0x40})
	hW.addWall(&server.Wall{X5: 19, Y6: 20, Flags4: 0})
	cf, path := openWriteCF(t, dir, "win_v2.bin")
	hW.setCF(cf)
	if res := New(hW).RWWindowWalls(&corners); res != 1 || hW.winCnt != 1 {
		t.Fatalf("write window walls = %d cnt=%d", res, hW.winCnt)
	}
	cf.Close()

	// Read in normal mode with corners (bounds.MinX/23=10, MinY/23=10, wsz=(10,10) => offset 0).
	hR := newDiffHost()
	hR.wallSize = Int2{X: 10, Y: 10}
	target := hR.addWall(&server.Wall{X5: 20, Y6: 20, Field2: 3})
	cf = openReadCF(t, path)
	hR.setCF(cf)
	if res := New(hR).RWWindowWalls(&corners); res != 1 || target.Flags4&0x40 == 0 || target.Field2 != 3 {
		t.Fatalf("read v2 window wall mismatch: res=%d wall=%+v", res, *target)
	}
	cf.Close()

	// Read ver=1 in pending mode (0x400000) with 2 entries: 1st hits pending wall, 2nd misses and falls back to last; ver<2 zeroes Field2.
	var rawV1 []byte
	rawV1 = appendU16(rawV1, 1)  // ver=1
	rawV1 = appendU16(rawV1, 2)  // cnt=2
	rawV1 = appendU32(rawV1, 20) // hit
	rawV1 = appendU32(rawV1, 20)
	rawV1 = appendU32(rawV1, 99) // miss => uses last
	rawV1 = appendU32(rawV1, 99)
	hP := newDiffHost()
	hP.setFlags(0x400000)
	mP := New(hP)
	pnode := mP.AllocPendingWall(20, 20)
	pw := (*server.Wall)(pnode.Value)
	pw.Field2 = 5
	cf = writeRawCF(t, dir, "win_v1.bin", rawV1)
	defer cf.Close()
	hP.setCF(cf)
	if res := mP.RWWindowWalls(nil); res != 1 || pw.Flags4&0x40 == 0 || pw.Field2 != 0 {
		t.Fatalf("read v1 pending mismatch: res=%d wall=%+v", res, *pw)
	}
}

func TestDifferentialRWDestructableWalls(t *testing.T) {
	dir := t.TempDir()
	corners := MapCorners{
		{X: 20 * 23, Y: 10 * 23},
		{X: 10 * 23, Y: 20 * 23},
		{X: 30 * 23, Y: 20 * 23},
		{X: 20 * 23, Y: 30 * 23},
	}

	// ver > 1 fails.
	hBad := newDiffHost()
	cf := writeRawCF(t, dir, "destr_v2.bin", appendU16(nil, 2))
	hBad.setCF(cf)
	if res := New(hBad).RWDestructableWalls(nil); res != 0 {
		t.Fatalf("ver=2 got %d, want 0", res)
	}
	cf.Close()

	// Write with corners.
	hW := newDiffHost()
	hW.addWall(&server.Wall{X5: 20, Y6: 20, Flags4: 8})
	hW.addWall(&server.Wall{X5: 2, Y6: 2, Flags4: 8})
	hW.addWall(&server.Wall{X5: 19, Y6: 20, Flags4: 0})
	cf, path := openWriteCF(t, dir, "destr_v1.bin")
	hW.setCF(cf)
	if res := New(hW).RWDestructableWalls(&corners); res != 1 || hW.destrCnt != 1 {
		t.Fatalf("write destr = %d cnt=%d", res, hW.destrCnt)
	}
	cf.Close()

	// Read normal mode with corners.
	hR := newDiffHost()
	hR.wallSize = Int2{X: 10, Y: 10}
	target := hR.addWall(&server.Wall{X5: 20, Y6: 20})
	cf = openReadCF(t, path)
	hR.setCF(cf)
	if res := New(hR).RWDestructableWalls(&corners); res != 1 || target.Flags4&8 == 0 || len(hR.breakableAdded) != 1 || hR.destrSeq != 1 {
		t.Fatalf("read normal destr mismatch: res=%d wall=%+v added=%d", res, *target, len(hR.breakableAdded))
	}
	cf.Close()

	// Read pending mode (0x400000) with hit + miss.
	var raw []byte
	raw = appendU16(raw, 1)
	raw = appendU16(raw, 2)
	raw = appendU32(raw, 20)
	raw = appendU32(raw, 20)
	raw = appendU32(raw, 99)
	raw = appendU32(raw, 99)
	hP := newDiffHost()
	hP.setFlags(0x400000)
	mP := New(hP)
	pnode := mP.AllocPendingWall(20, 20)
	pw := (*server.Wall)(pnode.Value)
	cf = writeRawCF(t, dir, "destr_pend.bin", raw)
	defer cf.Close()
	hP.setCF(cf)
	if res := mP.RWDestructableWalls(nil); res != 1 || pw.Flags4&8 == 0 || hP.destrSeq != 2 || len(hP.breakableAdded) != 0 {
		t.Fatalf("read pending destr mismatch: res=%d seq=%d added=%d", res, hP.destrSeq, len(hP.breakableAdded))
	}
}

func TestDifferentialRWSecretWalls(t *testing.T) {
	dir := t.TempDir()
	corners := MapCorners{
		{X: 20 * 23, Y: 10 * 23},
		{X: 10 * 23, Y: 20 * 23},
		{X: 30 * 23, Y: 20 * 23},
		{X: 20 * 23, Y: 30 * 23},
	}

	// ver > 2 fails.
	hBad := newDiffHost()
	cf := writeRawCF(t, dir, "sec_v3.bin", appendU16(nil, 3))
	hBad.setCF(cf)
	if res := New(hBad).RWSecretWalls(nil); res != 0 {
		t.Fatalf("ver=3 got %d, want 0", res)
	}
	cf.Close()

	// Empty count read returns 1.
	hZero := newDiffHost()
	cf = writeRawCF(t, dir, "sec_zero.bin", appendU16(appendU16(nil, 2), 0))
	hZero.setCF(cf)
	if res := New(hZero).RWSecretWalls(nil); res != 1 {
		t.Fatalf("empty secret read = %d", res)
	}
	cf.Close()

	// Write with corners (two secret walls inside: one State=0 Flags=8, one State=0 Flags=0; one outside; one non-secret).
	secA := &server.SecretWallData{Delay: 5, Flags: 8, State: 0, Progress: 0, Ticks: 10, Players: 1}
	secB := &server.SecretWallData{Delay: 6, Flags: 0, State: 0, Progress: 0, Ticks: 20, Players: 2}
	hW := newDiffHost()
	hW.addWall(&server.Wall{X5: 20, Y6: 20, Flags4: 4, Data: unsafe.Pointer(secA)})
	hW.addWall(&server.Wall{X5: 21, Y6: 20, Flags4: 4, Data: unsafe.Pointer(secB)})
	hW.addWall(&server.Wall{X5: 2, Y6: 2, Flags4: 4, Data: unsafe.Pointer(secA)})
	hW.addWall(&server.Wall{X5: 19, Y6: 20, Flags4: 0})
	cf, path := openWriteCF(t, dir, "sec_v2.bin")
	hW.setCF(cf)
	if res := New(hW).RWSecretWalls(&corners); res != 1 || hW.secCnt != 2 {
		t.Fatalf("write secret walls = %d cnt=%d", res, hW.secCnt)
	}
	cf.Close()

	// Read in normal mode with corners: exercises State==0 with Flags&8 (State=3, Progress=23, Players=-1) and without Flags&8 (State=1, Progress=0, Players=0).
	hR := newDiffHost()
	hR.wallSize = Int2{X: 10, Y: 10}
	wA := hR.addWall(&server.Wall{X5: 20, Y6: 20})
	wB := hR.addWall(&server.Wall{X5: 21, Y6: 20})
	cf = openReadCF(t, path)
	hR.setCF(cf)
	if res := New(hR).RWSecretWalls(&corners); res != 1 || len(hR.secretBlocks) != 2 {
		t.Fatalf("read normal secrets = %d blocks=%d", res, len(hR.secretBlocks))
	}
	cf.Close()
	gotA := (*server.SecretWallData)(wA.Data)
	gotB := (*server.SecretWallData)(wB.Data)
	if gotA.State != 3 || gotA.Progress != 23 || gotA.Players != -1 {
		t.Fatalf("secA mismatch: %+v", *gotA)
	}
	if gotB.State != 1 || gotB.Progress != 0 || gotB.Players != 0 {
		t.Fatalf("secB mismatch: %+v", *gotB)
	}

	// Read ver=1 in pending mode (0x400000) with hit + miss.
	var rawV1 []byte
	rawV1 = appendU16(rawV1, 1) // ver=1
	rawV1 = appendU16(rawV1, 2) // cnt=2
	// Entry 1: hit (20,20)
	rawV1 = appendU32(rawV1, 20)
	rawV1 = appendU32(rawV1, 20)
	rawV1 = appendU32(rawV1, 3)
	rawV1 = append(rawV1, 0)
	// Entry 2: miss (99,99) => falls back to last
	rawV1 = appendU32(rawV1, 99)
	rawV1 = appendU32(rawV1, 99)
	rawV1 = appendU32(rawV1, 4)
	rawV1 = append(rawV1, 8)

	hP := newDiffHost()
	hP.setFlags(0x400000)
	mP := New(hP)
	pnode := mP.AllocPendingWall(20, 20)
	pw := (*server.Wall)(pnode.Value)
	cf = writeRawCF(t, dir, "sec_v1.bin", rawV1)
	defer cf.Close()
	hP.setCF(cf)
	if res := mP.RWSecretWalls(nil); res != 1 || pw.Flags4&4 == 0 || hP.secSeq != 2 || len(hP.secretBlocks) != 0 {
		t.Fatalf("read pending v1 secrets mismatch: res=%d seq=%d blocks=%d", res, hP.secSeq, len(hP.secretBlocks))
	}
}

func TestDifferentialRWWallMap(t *testing.T) {
	dir := t.TempDir()
	corners := MapCorners{
		{X: 20 * 23, Y: 10 * 23},
		{X: 10 * 23, Y: 20 * 23},
		{X: 30 * 23, Y: 20 * 23},
		{X: 20 * 23, Y: 30 * 23},
	}

	t.Run("ver_gt_7_fails_and_empty_stream_returns_1", func(t *testing.T) {
		h := newDiffHost()
		cf := writeRawCF(t, dir, "wm_v8.bin", appendU16(nil, 8))
		h.setCF(cf)
		if res := New(h).RWWallMap(nil); res != 0 {
			t.Fatalf("ver=8 got %d, want 0", res)
		}
		cf.Close()

		// ver=7 with immediate rawX == -1 (0xFF).
		var raw []byte
		raw = appendU16(raw, 7)
		raw = appendU32(raw, 0)
		raw = appendU32(raw, 0)
		raw = appendU32(raw, 1)
		raw = appendU32(raw, 1)
		raw = append(raw, 0xFF)
		h2 := newDiffHost()
		cf = writeRawCF(t, dir, "wm_empty.bin", raw)
		defer cf.Close()
		h2.setCF(cf)
		if res := New(h2).RWWallMap(nil); res != 1 {
			t.Fatalf("empty v7 read = %d, want 1", res)
		}
	})

	t.Run("write_v7_with_and_without_corners_polygons_and_read_modes", func(t *testing.T) {
		hW := newDiffHost()
		mW := New(hW)
		// Polygon covering wall (20,20) center=(471,471)
		makeSquarePoly(hW, mW, 450, 450, 500, 500, 12)
		// Polygon near wall (22,20) center=(517,471) within dist 10
		makeSquarePoly(hW, mW, 520, 450, 560, 500, 13)

		hW.addWall(&server.Wall{X5: 20, Y6: 20, Dir0: 1, Tile1: 2, Field2: 1, Field12: 7})
		hW.addWall(&server.Wall{X5: 22, Y6: 20, Dir0: 2, Tile1: 3, Field2: 2, Field12: 8})
		hW.addWall(&server.Wall{X5: 18, Y6: 20, Dir0: 3, Tile1: 4, Field2: 0, Field12: 9}) // no polygon => region 100
		hW.addWall(&server.Wall{X5: 17, Y6: 20, Dir0: 1, Tile1: 99})                       // magicTile => skipped
		hW.addWall(&server.Wall{X5: 2, Y6: 2, Dir0: 1, Tile1: 2})                          // outside diamond

		// Write without corners (exercises ExtendWallBounds for min/max).
		cf, pathAll := openWriteCF(t, dir, "wm_v7_all.bin")
		hW.setCF(cf)
		if res := mW.RWWallMap(nil); res != 1 {
			t.Fatalf("write v7 all = %d", res)
		}
		cf.Close()

		// Write with corners and edit flag 0x200000 (f12 = 0).
		hW.setFlags(0x200000)
		cf, pathCorners := openWriteCF(t, dir, "wm_v7_corners.bin")
		hW.setCF(cf)
		if res := mW.RWWallMap(&corners); res != 1 {
			t.Fatalf("write v7 corners = %d", res)
		}
		cf.Close()

		// Read back pathAll into empty grid.
		hR := newDiffHost()
		cf = openReadCF(t, pathAll)
		hR.setCF(cf)
		if res := New(hR).RWWallMap(nil); res != 1 {
			t.Fatalf("read v7 all = %d", res)
		}
		cf.Close()
		w20 := hR.GetWallAtGrid(20, 20)
		w22 := hR.GetWallAtGrid(22, 20)
		w18 := hR.GetWallAtGrid(18, 20)
		if w20 == nil || w20.Field8 != 12 || w20.Field12 != 7 || w22 == nil || w22.Field8 != 13 || w18 == nil || w18.Field8 != 100 {
			t.Fatalf("read v7 walls mismatch: w20=%+v w22=%+v w18=%+v", w20, w22, w18)
		}
		if hR.GetWallAtGrid(17, 20) != nil {
			t.Fatal("magicTile wall should have been skipped on write")
		}

		// Read back with existing walls: wallFlags=1 (combine + variation clamp) and wallFlags=0 (overwrite dir).
		hR.wallFlags = 1
		hR.wallMaxVariFn = func(tile, dir, kind int) byte { return 1 }
		cf = openReadCF(t, pathAll)
		hR.setCF(cf)
		if res := New(hR).RWWallMap(nil); res != 1 || w22.Field2 != 0 {
			t.Fatalf("read v7 combine mismatch: res=%d w22=%+v", res, *w22)
		}
		cf.Close()

		hR.wallFlags = 0
		cf = openReadCF(t, pathAll)
		hR.setCF(cf)
		if res := New(hR).RWWallMap(nil); res != 1 {
			t.Fatalf("read v7 overwrite = %d", res)
		}
		cf.Close()

		// Read back with corners and pending flag 0x400000.
		hP := newDiffHost()
		hP.setFlags(0x400000)
		cf = openReadCF(t, pathCorners)
		hP.setCF(cf)
		if res := New(hP).RWWallMap(&corners); res != 1 || hP.pendingWalls == nil {
			t.Fatalf("read v7 pending = %d", res)
		}
		cf.Close()

		// CreateWallAtGrid failure returns 0.
		hFail := newDiffHost()
		hFail.createWallFail = true
		cf = openReadCF(t, pathAll)
		hFail.setCF(cf)
		if res := New(hFail).RWWallMap(nil); res != 0 {
			t.Fatalf("CreateWallAtGrid fail = %d, want 0", res)
		}
		cf.Close()
	})

	t.Run("read_v6_with_hiBit", func(t *testing.T) {
		var raw []byte
		raw = appendU16(raw, 6) // ver=6
		raw = appendU32(raw, 0)
		raw = appendU32(raw, 0)
		raw = appendU32(raw, 1)
		raw = appendU32(raw, 1)
		// 1 wall: x=5, y=6, dir=0x82 (hiBit=1, dir=2), tile=3, vari=1, unused=99, then -1
		raw = append(raw, 5, 6, 0x82, 3, 1, 99, 0xFF)
		h := newDiffHost()
		cf := writeRawCF(t, dir, "wm_v6.bin", raw)
		defer cf.Close()
		h.setCF(cf)
		if res := New(h).RWWallMap(nil); res != 1 {
			t.Fatalf("read v6 = %d", res)
		}
		w := h.GetWallAtGrid(5, 6)
		if w == nil || w.Dir0 != 2 || w.Flags4&0x80 == 0 || w.Field8 != 1 || w.Field12 != 0 {
			t.Fatalf("v6 wall mismatch: %+v", w)
		}
	})
}

func TestDifferentialRWWallMapLegacy(t *testing.T) {
	dir := t.TempDir()
	corners := MapCorners{
		{X: 20 * 23, Y: 10 * 23},
		{X: 10 * 23, Y: 20 * 23},
		{X: 30 * 23, Y: 20 * 23},
		{X: 20 * 23, Y: 30 * 23},
	}

	t.Run("AssignLegacyWallVariation_branches", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		w := &server.Wall{Dir0: 1, X5: 5, Tile1: 2}
		h.wallSpriteFn = func(tile, dir, vari, flags int) uintptr { return 42 }
		if spr := m.AssignLegacyWallVariation(w); spr != 42 || w.Field2 != 2 {
			t.Fatalf("spr=%d Field2=%d, want 42, 2", spr, w.Field2)
		}
		h.wallSpriteFn = func(tile, dir, vari, flags int) uintptr { return 0 }
		if spr := m.AssignLegacyWallVariation(w); spr != 0 || w.Field2 != 0 {
			t.Fatalf("spr=%d Field2=%d, want 0, 0", spr, w.Field2)
		}
	})

	t.Run("legacy_write_with_and_without_corners_and_read_v5", func(t *testing.T) {
		hW := newDiffHost()
		mW := New(hW)
		makeSquarePoly(hW, mW, 450, 450, 500, 500, 15)
		makeSquarePoly(hW, mW, 520, 450, 560, 500, 16)

		hW.addWall(&server.Wall{X5: 20, Y6: 20, Dir0: 1, Tile1: 2, Field2: 1, Field12: 7})
		hW.addWall(&server.Wall{X5: 22, Y6: 20, Dir0: 2, Tile1: 3, Field2: 2, Field12: 8})
		hW.addWall(&server.Wall{X5: 15, Y6: 15, Dir0: 3, Tile1: 4, Field2: 0, Field12: 9})
		hW.addWall(&server.Wall{X5: 10, Y6: 10, Dir0: 1, Tile1: 2}) // outside diamond, inside bbox!

		// Write without corners.
		cf, pathAll := openWriteCF(t, dir, "wml_all.bin")
		hW.setCF(cf)
		if res := mW.RWWallMapLegacy(5, nil); res != 1 {
			t.Fatalf("write legacy all = %d", res)
		}
		cf.Close()

		// Write with corners (covers wall outside diamond -> dir = 0xFF).
		cf, pathCorners := openWriteCF(t, dir, "wml_corners.bin")
		hW.setCF(cf)
		if res := mW.RWWallMapLegacy(5, &corners); res != 1 {
			t.Fatalf("write legacy corners = %d", res)
		}
		cf.Close()

		// Read v5 back (normal, combine, overwrite, pending, CreateWallAtGrid fail).
		hR := newDiffHost()
		cf = openReadCF(t, pathAll)
		hR.setCF(cf)
		if res := New(hR).RWWallMapLegacy(5, nil); res != 1 {
			t.Fatalf("read v5 = %d", res)
		}
		cf.Close()
		w20 := hR.GetWallAtGrid(20, 20)
		w22 := hR.GetWallAtGrid(22, 20)
		w15 := hR.GetWallAtGrid(15, 15)
		if w20 == nil || w20.Field8 != 15 || w20.Field12 != 7 || w22 == nil || w22.Field8 != 16 || w15 == nil || w15.Field8 != 1 {
			t.Fatalf("read v5 mismatch: w20=%+v w22=%+v w15=%+v", w20, w22, w15)
		}

		hR.wallFlags = 1
		hR.wallMaxVariFn = func(tile, dir, kind int) byte { return 1 }
		cf = openReadCF(t, pathAll)
		hR.setCF(cf)
		if res := New(hR).RWWallMapLegacy(5, nil); res != 1 || w22.Field2 != 0 {
			t.Fatalf("read v5 combine mismatch: res=%d w22=%+v", res, *w22)
		}
		cf.Close()

		hR.wallFlags = 0
		cf = openReadCF(t, pathAll)
		hR.setCF(cf)
		if res := New(hR).RWWallMapLegacy(5, nil); res != 1 {
			t.Fatalf("read v5 overwrite = %d", res)
		}
		cf.Close()

		hP := newDiffHost()
		hP.setFlags(0x400000)
		cf = openReadCF(t, pathCorners)
		hP.setCF(cf)
		if res := New(hP).RWWallMapLegacy(5, &corners); res != 1 || hP.pendingWalls == nil {
			t.Fatalf("read v5 pending corners = %d", res)
		}
		cf.Close()

		hFail := newDiffHost()
		hFail.createWallFail = true
		cf = openReadCF(t, pathAll)
		hFail.setCF(cf)
		if res := New(hFail).RWWallMapLegacy(5, nil); res != 0 {
			t.Fatalf("CreateWallAtGrid fail = %d, want 0", res)
		}
		cf.Close()
	})

	t.Run("read_v1_v2_v3_v4_via_RWWallMap_dispatch", func(t *testing.T) {
		// v1: 1x1 cell with hiBit set -> Tile1=0, Field8=1.
		var rawV1 []byte
		rawV1 = appendU16(rawV1, 1)
		rawV1 = appendU32(rawV1, 5)
		rawV1 = appendU32(rawV1, 6)
		rawV1 = appendU32(rawV1, 0)
		rawV1 = appendU32(rawV1, 0)
		rawV1 = append(rawV1, 0x81) // hiBit=1, dir=1
		h1 := newDiffHost()
		cf := writeRawCF(t, dir, "wml_v1.bin", rawV1)
		h1.setCF(cf)
		if res := New(h1).RWWallMap(nil); res != 1 {
			t.Fatalf("v1 dispatch = %d", res)
		}
		cf.Close()
		if w := h1.GetWallAtGrid(5, 6); w == nil || w.Flags4&0x80 == 0 || w.Tile1 != 0 || w.Field8 != 1 {
			t.Fatalf("v1 wall mismatch: %+v", w)
		}

		// v2: calls AssignLegacyWallVariation, Field8=1.
		var rawV2 []byte
		rawV2 = appendU16(rawV2, 2)
		rawV2 = appendU32(rawV2, 5)
		rawV2 = appendU32(rawV2, 6)
		rawV2 = appendU32(rawV2, 0)
		rawV2 = appendU32(rawV2, 0)
		rawV2 = append(rawV2, 0x01, 4) // dir=1, tile=4
		h2 := newDiffHost()
		cf = writeRawCF(t, dir, "wml_v2.bin", rawV2)
		h2.setCF(cf)
		if res := New(h2).RWWallMap(nil); res != 1 {
			t.Fatalf("v2 dispatch = %d", res)
		}
		cf.Close()
		if w := h2.GetWallAtGrid(5, 6); w == nil || w.Tile1 != 4 || w.Field2 != 2 || w.Field8 != 1 {
			t.Fatalf("v2 wall mismatch: %+v", w)
		}

		// v4: reads Tile1, Field2, Field8 (skips f12 because ver < 5).
		var rawV4 []byte
		rawV4 = appendU16(rawV4, 4)
		rawV4 = appendU32(rawV4, 5)
		rawV4 = appendU32(rawV4, 6)
		rawV4 = appendU32(rawV4, 0)
		rawV4 = appendU32(rawV4, 0)
		rawV4 = append(rawV4, 0x02, 7, 3, 21) // dir=2, tile=7, vari=3, field8=21
		h4 := newDiffHost()
		cf = writeRawCF(t, dir, "wml_v4.bin", rawV4)
		defer cf.Close()
		h4.setCF(cf)
		if res := New(h4).RWWallMap(nil); res != 1 {
			t.Fatalf("v4 dispatch = %d", res)
		}
		if w := h4.GetWallAtGrid(5, 6); w == nil || w.Tile1 != 7 || w.Field2 != 3 || w.Field8 != 21 || w.Field12 != 0 {
			t.Fatalf("v4 wall mismatch: %+v", w)
		}
	})
}
