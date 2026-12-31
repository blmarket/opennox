package mapio

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestDifferentialRWObjectTOC(t *testing.T) {
	dir := t.TempDir()

	t.Run("version_gt_1_fails", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		cf := writeRawCF(t, dir, "toc_bad.bin", appendU16(nil, 2))
		defer cf.Close()
		h.setCF(cf)
		if res := m.RWObjectTOC(); res != 0 {
			t.Fatalf("ver=2 got %d, want 0", res)
		}
	})

	t.Run("write_empty_defs_returns_1", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		cf, _ := openWriteCF(t, dir, "toc_empty.bin")
		defer cf.Close()
		h.setCF(cf)
		if res := m.RWObjectTOC(); res != 1 || h.tocBuilt != 1 {
			t.Fatalf("empty write = %d built=%d", res, h.tocBuilt)
		}
	})

	t.Run("roundtrip_object_and_sprite_modes", func(t *testing.T) {
		h := newDiffHost()
		h.unitNames = []string{"Unused", "Apple", "Sword"}
		h.tocByType[1] = 10
		h.tocByType[2] = 20
		m := New(h)

		cf, path := openWriteCF(t, dir, "toc.bin")
		h.setCF(cf)
		if res := m.RWObjectTOC(); res != 1 {
			t.Fatalf("write TOC = %d", res)
		}
		cf.Close()

		// Read in object lookup mode (!flag 2 || flag 1).
		hObj := newDiffHost()
		hObj.objTypeIDs["Apple"] = 101
		hObj.objTypeIDs["Sword"] = 102
		mObj := New(hObj)
		cf = openReadCF(t, path)
		hObj.setCF(cf)
		if res := mObj.RWObjectTOC(); res != 1 {
			t.Fatalf("read TOC obj = %d", res)
		}
		cf.Close()
		if hObj.tocEntriesSet[101] != 10 || hObj.tocEntriesSet[102] != 20 {
			t.Fatalf("obj TOC entries mismatch: %+v", hObj.tocEntriesSet)
		}

		// Read in sprite lookup mode (flag 2 && !flag 1).
		hSpr := newDiffHost()
		hSpr.setFlags(2)
		hSpr.spriteTypeIDs["Apple"] = 201
		hSpr.spriteTypeIDs["Sword"] = 202
		mSpr := New(hSpr)
		cf = openReadCF(t, path)
		defer cf.Close()
		hSpr.setCF(cf)
		if res := mSpr.RWObjectTOC(); res != 1 {
			t.Fatalf("read TOC spr = %d", res)
		}
		if hSpr.tocEntriesSet[201] != 10 || hSpr.tocEntriesSet[202] != 20 {
			t.Fatalf("sprite TOC entries mismatch: %+v", hSpr.tocEntriesSet)
		}
	})
}

func TestDifferentialRWPolygons(t *testing.T) {
	dir := t.TempDir()

	t.Run("corners_non_nil_and_version_gt_4", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		var corners MapCorners
		if res := m.RWPolygons(&corners); res != 1 {
			t.Fatalf("corners!=nil got %d, want 1", res)
		}
		cf := writeRawCF(t, dir, "poly_bad.bin", appendU16(nil, 5))
		defer cf.Close()
		h.setCF(cf)
		if res := m.RWPolygons(nil); res != 0 {
			t.Fatalf("ver=5 got %d, want 0", res)
		}
	})

	t.Run("write_empty_polygons_returns_1", func(t *testing.T) {
		h := newDiffHost()
		m := New(h)
		cf, _ := openWriteCF(t, dir, "poly_empty.bin")
		defer cf.Close()
		h.setCF(cf)
		if res := m.RWPolygons(nil); res != 1 {
			t.Fatalf("empty write = %d", res)
		}
	})

	t.Run("roundtrip_v4_with_scripts_and_secrets", func(t *testing.T) {
		h := newDiffHost()
		h.setFlags(0x200000) // allocates Scripts
		m := New(h)
		p := makeSquarePoly(h, m, 10, 20, 30, 40, 5)
		saved := (*SavedName)(unsafe.Pointer(p))
		copyZeroSlice(saved.Name[:], "SecretRoom")
		saved.Values = [3]byte{1, 2, 3}
		p.Flags = 1
		scripts := (*PolygonScripts)(p.Scripts)
		copyZeroSlice(scripts.Enter[:], "OnEnter")
		copyZeroSlice(scripts.Exit[:], "OnExit")

		cf, path := openWriteCF(t, dir, "poly_v4.bin")
		h.setCF(cf)
		if res := m.RWPolygons(nil); res != 1 {
			t.Fatalf("write v4 = %d", res)
		}
		cf.Close()

		h2 := newDiffHost()
		h2.setFlags(0x200000)
		m2 := New(h2)
		cf = openReadCF(t, path)
		defer cf.Close()
		h2.setCF(cf)
		if res := m2.RWPolygons(nil); res != 1 {
			t.Fatalf("read v4 = %d", res)
		}
		if h2.secretCount != 1 {
			t.Fatalf("secretCount = %d, want 1", h2.secretCount)
		}
		got := m2.FirstPolygon()
		if got == nil || got.Region != 5 || got.Count != 4 || got.Flags != 1 {
			t.Fatalf("read poly mismatch: %+v", got)
		}
		gotSaved := (*SavedName)(unsafe.Pointer(got))
		if goStringSlice(gotSaved.Name[:]) != "SecretRoom" || gotSaved.Values != ([3]byte{1, 2, 3}) {
			t.Fatalf("saved name/values mismatch: %q %v", goStringSlice(gotSaved.Name[:]), gotSaved.Values)
		}
		gotScripts := (*PolygonScripts)(got.Scripts)
		if goStringSlice(gotScripts.Enter[:]) != "OnEnter" || goStringSlice(gotScripts.Exit[:]) != "OnExit" {
			t.Fatalf("scripts mismatch: %q %q", goStringSlice(gotScripts.Enter[:]), goStringSlice(gotScripts.Exit[:]))
		}
	})

	t.Run("read_v2_legacy_and_error_paths", func(t *testing.T) {
		// Build a valid v2 stream (1 vertex with unused uint32, 1 poly with rgb12 + scripts).
		var raw []byte
		raw = appendU16(raw, 2) // ver=2
		raw = appendU32(raw, 1) // 1 vertex
		raw = appendU32(raw, 7) // fileInd
		raw = appendF32(raw, 10)
		raw = appendF32(raw, 20)
		raw = appendU32(raw, 0) // unused (ver < 3)
		raw = appendU32(raw, 1) // 1 polygon
		raw = append(raw, 2, 'p', '1')
		raw = appendU32(raw, 0) // unused (ver < 3)
		rgb12 := [12]byte{10, 0, 0, 0, 20, 0, 0, 0, 30, 0, 0, 0}
		raw = append(raw, rgb12[:]...)
		raw = append(raw, 4)    // region
		raw = appendU16(raw, 1) // count=1
		raw = appendU32(raw, 7) // vertex fileInd=7
		// Enter & Exit script handlers (ver=1, slen=0 each)
		raw = appendU16(raw, 1)
		raw = appendU32(raw, 0)
		raw = appendU16(raw, 1)
		raw = appendU32(raw, 0)

		h := newDiffHost()
		m := New(h)
		cf := writeRawCF(t, dir, "poly_v2.bin", raw)
		h.setCF(cf)
		if res := m.RWPolygons(nil); res != 1 {
			t.Fatalf("read v2 = %d, want 1", res)
		}
		cf.Close()
		got := m.FirstPolygon()
		gotSaved := (*SavedName)(unsafe.Pointer(got))
		if gotSaved.Values != ([3]byte{10, 20, 30}) || got.IndicesSlice()[0] != 1 {
			t.Fatalf("v2 poly mismatch: values=%v ids=%v", gotSaved.Values, got.IndicesSlice())
		}

		// Error path 1: NewPolygon returns nil (table full).
		hFull := newDiffHost()
		for i := 1; i < len(hFull.polys); i++ {
			hFull.polys[i].Active = 1
		}
		hFull.nextPoly = uint32(len(hFull.polys))
		mFull := New(hFull)
		cf = writeRawCF(t, dir, "poly_v2_full.bin", raw)
		hFull.setCF(cf)
		if res := mFull.RWPolygons(nil); res != 0 {
			t.Fatalf("full table got %d, want 0", res)
		}
		cf.Close()

		// Error path 2: slen >= 100.
		var badName []byte
		badName = appendU16(badName, 4)
		badName = appendU32(badName, 0) // 0 verts
		badName = appendU32(badName, 1) // 1 poly
		badName = append(badName, 100)  // slen == len(saved.Name)
		hName := newDiffHost()
		cf = writeRawCF(t, dir, "poly_badname.bin", badName)
		hName.setCF(cf)
		if res := New(hName).RWPolygons(nil); res != 0 {
			t.Fatalf("long name got %d, want 0", res)
		}
		cf.Close()

		// Error path 3: ids Calloc returns nil.
		hOOM := newDiffHost()
		hOOM.callocFailAt = 2 // 1st is AddPointRemap, 2nd is ids Calloc
		cf = writeRawCF(t, dir, "poly_v2_oom.bin", raw)
		defer cf.Close()
		hOOM.setCF(cf)
		if res := New(hOOM).RWPolygons(nil); res != 0 {
			t.Fatalf("ids OOM got %d, want 0", res)
		}
	})
}

func TestDifferentialRWAmbientData(t *testing.T) {
	dir := t.TempDir()

	// ver < 1 fails.
	hBad := newDiffHost()
	cf := writeRawCF(t, dir, "amb_v0.bin", appendU16(nil, 0))
	hBad.setCF(cf)
	if res := New(hBad).RWAmbientData(); res != 0 {
		t.Fatalf("ver=0 got %d, want 0", res)
	}
	cf.Close()

	// Write & Read with HasGameFlag(2097154) true and false.
	hW := newDiffHost()
	hW.ambient = [3]uint32{10, 20, 30}
	cf, path := openWriteCF(t, dir, "amb.bin")
	hW.setCF(cf)
	if res := New(hW).RWAmbientData(); res != 1 {
		t.Fatalf("write ambient = %d", res)
	}
	cf.Close()

	hR := newDiffHost()
	hR.setFlags(2097154)
	cf = openReadCF(t, path)
	defer cf.Close()
	hR.setCF(cf)
	if res := New(hR).RWAmbientData(); res != 1 {
		t.Fatalf("read ambient = %d", res)
	}
	if hR.setAmbient != ([3]int32{10, 20, 30}) || !hR.clientLightSet || hR.clientLight != ([3]uint32{10, 20, 30}) {
		t.Fatalf("ambient read mismatch: %v %v %v", hR.setAmbient, hR.clientLightSet, hR.clientLight)
	}
}

func TestDifferentialRWMapInfo(t *testing.T) {
	dir := t.TempDir()

	// ver > 3 fails.
	hBad := newDiffHost()
	cf := writeRawCF(t, dir, "mi_v4.bin", appendU16(nil, 4))
	hBad.setCF(cf)
	if res := New(hBad).RWMapInfo(); res != 0 {
		t.Fatalf("ver=4 got %d, want 0", res)
	}
	cf.Close()

	// Round-trip ver=3.
	hW := newDiffHost()
	copyZeroSlice(hW.mapInfo[2408:2472], "Summary")
	copyZeroSlice(hW.mapInfo[3806:3838], "QuestTitle")
	copyZeroSlice(hW.mapInfo[3838:3870], "QuestDesc")
	cf, path := openWriteCF(t, dir, "mi_v3.bin")
	hW.setCF(cf)
	if res := New(hW).RWMapInfo(); res != 1 {
		t.Fatalf("write v3 = %d", res)
	}
	cf.Close()

	hR := newDiffHost()
	cf = openReadCF(t, path)
	hR.setCF(cf)
	if res := New(hR).RWMapInfo(); res != 1 {
		t.Fatalf("read v3 = %d", res)
	}
	cf.Close()
	if goStringSlice(hR.mapInfo[2408:2472]) != "Summary" || hR.mapInfo[3804] != 2 || hR.mapInfo[3805] != 16 ||
		goStringSlice(hR.mapInfo[3806:3838]) != "QuestTitle" || goStringSlice(hR.mapInfo[3838:3870]) != "QuestDesc" {
		t.Fatalf("v3 mapInfo mismatch: summary=%q b3804=%d b3805=%d s1=%q s2=%q",
			goStringSlice(hR.mapInfo[2408:2472]), hR.mapInfo[3804], hR.mapInfo[3805],
			goStringSlice(hR.mapInfo[3806:3838]), goStringSlice(hR.mapInfo[3838:3870]))
	}

	// Read ver=2 (reads 3804, 3805 and sets legacy defaults at 3806, 3838).
	var rawV2 []byte
	rawV2 = appendU16(rawV2, 2)
	rawV2 = append(rawV2, make([]byte, 64+512+16+64+64+128+128+256+128+32+4)...)
	rawV2 = append(rawV2, 7, 9)
	hV2 := newDiffHost()
	hV2.legacyDefaults = [2]byte{'A', 'B'}
	cf = writeRawCF(t, dir, "mi_v2.bin", rawV2)
	defer cf.Close()
	hV2.setCF(cf)
	if res := New(hV2).RWMapInfo(); res != 1 {
		t.Fatalf("read v2 = %d", res)
	}
	if hV2.mapInfo[3804] != 7 || hV2.mapInfo[3805] != 9 || hV2.mapInfo[3806] != 'A' || hV2.mapInfo[3838] != 'B' {
		t.Fatalf("v2 mapInfo mismatch: %d %d %c %c", hV2.mapInfo[3804], hV2.mapInfo[3805], hV2.mapInfo[3806], hV2.mapInfo[3838])
	}
}

func TestDifferentialRWMapIntro(t *testing.T) {
	dir := t.TempDir()

	// ver < 1 fails.
	hBad := newDiffHost()
	cf := writeRawCF(t, dir, "intro_v0.bin", appendU16(nil, 0))
	hBad.setCF(cf)
	if res := New(hBad).RWMapIntro(); res != 0 {
		t.Fatalf("ver=0 got %d, want 0", res)
	}
	cf.Close()

	// Write in non-edit mode -> writes sz=0; Read back -> returns 1 immediately.
	hZero := newDiffHost()
	cf, pathZero := openWriteCF(t, dir, "intro_zero.bin")
	hZero.setCF(cf)
	if res := New(hZero).RWMapIntro(); res != 1 {
		t.Fatalf("write zero intro = %d", res)
	}
	cf.Close()
	cf = openReadCF(t, pathZero)
	hZero.setCF(cf)
	if res := New(hZero).RWMapIntro(); res != 1 {
		t.Fatalf("read zero intro = %d", res)
	}
	cf.Close()

	// Write in edit mode from virtual file.
	hEditW := newDiffHost()
	hEditW.setFlags(0x200000)
	hEditW.fsRoot = "R"
	hEditW.mapName = "estate"
	introPath := "R\\maps\\estate\\estate.txt"
	hEditW.fsFiles[introPath] = &memFile{data: []byte("Hello Nox!")}
	cf, pathIntro := openWriteCF(t, dir, "intro_data.bin")
	hEditW.setCF(cf)
	if res := New(hEditW).RWMapIntro(); res != 1 {
		t.Fatalf("write edit intro = %d", res)
	}
	cf.Close()

	// Read with 0x400000 flag -> seeks past payload.
	hSeek := newDiffHost()
	hSeek.setFlags(0x400000)
	cf = openReadCF(t, pathIntro)
	hSeek.setCF(cf)
	if res := New(hSeek).RWMapIntro(); res != 1 {
		t.Fatalf("read seek intro = %d", res)
	}
	cf.Close()

	// Read in edit mode: FSCreate failure returns 0; success writes file.
	hEditR := newDiffHost()
	hEditR.setFlags(0x200000)
	hEditR.fsRoot = "R"
	hEditR.mapName = "estate"
	hEditR.fsCreateFail = true
	cf = openReadCF(t, pathIntro)
	hEditR.setCF(cf)
	if res := New(hEditR).RWMapIntro(); res != 0 {
		t.Fatalf("FSCreate fail got %d, want 0", res)
	}
	cf.Close()

	hEditR.fsCreateFail = false
	cf = openReadCF(t, pathIntro)
	hEditR.setCF(cf)
	if res := New(hEditR).RWMapIntro(); res != 1 {
		t.Fatalf("read edit intro = %d", res)
	}
	cf.Close()
	if string(hEditR.fsFiles[introPath].data) != "Hello Nox!" || !hEditR.fsFiles[introPath].closed {
		t.Fatalf("written intro mismatch: %q", string(hEditR.fsFiles[introPath].data))
	}

	// Read in normal mode: Calloc failure returns 0; success populates introBuf, then FreeMapIntro frees it.
	hNormR := newDiffHost()
	hNormR.callocFailAt = 1
	cf = openReadCF(t, pathIntro)
	hNormR.setCF(cf)
	if res := New(hNormR).RWMapIntro(); res != 0 {
		t.Fatalf("Calloc fail got %d, want 0", res)
	}
	cf.Close()

	hNormR.callocFailAt = 0
	cf = openReadCF(t, pathIntro)
	defer cf.Close()
	hNormR.setCF(cf)
	mNorm := New(hNormR)
	if res := mNorm.RWMapIntro(); res != 1 || hNormR.introBuf == nil {
		t.Fatalf("read normal intro = %d buf=%p", res, hNormR.introBuf)
	}
	if got := string(unsafe.Slice((*byte)(hNormR.introBuf), 10)); got != "Hello Nox!" {
		t.Fatalf("introBuf = %q", got)
	}
	mNorm.FreeMapIntro()
	if hNormR.introBuf != nil || len(hNormR.freedPtrs) != 1 {
		t.Fatalf("FreeMapIntro failed: buf=%p freed=%d", hNormR.introBuf, len(hNormR.freedPtrs))
	}
}

func makeMapGroup(typ byte, ind uint32, name string, items ...server.MapGroupItem) *server.MapGroup {
	g := &server.MapGroup{Ind: ind}
	*(*byte)(unsafe.Pointer(g)) = typ
	g.SetID(name)
	for i := len(items) - 1; i >= 0; i-- {
		it := new(server.MapGroupItem)
		*it = items[i]
		it.Next8 = g.List
		g.List = it
	}
	return g
}

func TestDifferentialRWGroupData(t *testing.T) {
	dir := t.TempDir()

	// ver > 3 fails.
	hBad := newDiffHost()
	cf := writeRawCF(t, dir, "grp_v4.bin", appendU16(nil, 4))
	hBad.setCF(cf)
	if res := New(hBad).RWGroupData(); res != 0 {
		t.Fatalf("ver=4 got %d, want 0", res)
	}
	cf.Close()

	// Empty groups read (groupCnt <= 0).
	var rawEmpty []byte
	rawEmpty = appendU16(rawEmpty, 3)
	rawEmpty = appendU32(rawEmpty, 0)
	hEmpty := newDiffHost()
	cf = writeRawCF(t, dir, "grp_empty.bin", rawEmpty)
	hEmpty.setCF(cf)
	if res := New(hEmpty).RWGroupData(); res != 1 {
		t.Fatalf("empty groups = %d", res)
	}
	cf.Close()

	// Write groups of types 0, 1, 2, 3 and round-trip in normal and pending modes.
	hW := newDiffHost()
	hW.mapGroups = []*server.MapGroup{
		makeMapGroup(0, 10, "grp0", server.MapGroupItem{Raw0: 111}),
		makeMapGroup(2, 20, "grp2", server.MapGroupItem{Raw0: 222, Raw4: 333}),
		makeMapGroup(3, 30, "grp3", server.MapGroupItem{Raw0: 444}),
	}
	cf, path := openWriteCF(t, dir, "grp_v3.bin")
	hW.setCF(cf)
	if res := New(hW).RWGroupData(); res != 1 {
		t.Fatalf("write v3 groups = %d", res)
	}
	cf.Close()

	// Read normal (flag 2097153).
	hR := newDiffHost()
	hR.setFlags(2097153)
	cf = openReadCF(t, path)
	hR.setCF(cf)
	if res := New(hR).RWGroupData(); res != 1 {
		t.Fatalf("read v3 normal = %d", res)
	}
	cf.Close()
	if len(hR.addedGroups) != 3 || len(hR.addedGrpItems) != 3 || hR.addedGrpItems[1].vals != ([2]uint32{222, 333}) {
		t.Fatalf("normal groups mismatch: %+v %+v", hR.addedGroups, hR.addedGrpItems)
	}

	// Read pending (flag 0x400000).
	hP := newDiffHost()
	hP.setFlags(0x400000)
	cf = openReadCF(t, path)
	hP.setCF(cf)
	if res := New(hP).RWGroupData(); res != 1 {
		t.Fatalf("read v3 pending = %d", res)
	}
	cf.Close()
	if len(hP.pendGroups) != 3 || len(hP.pendGrpItems) != 3 {
		t.Fatalf("pending groups mismatch: %+v %+v", hP.pendGroups, hP.pendGrpItems)
	}

	// Write invalid group kind returns 0.
	hBadKindW := newDiffHost()
	hBadKindW.mapGroups = []*server.MapGroup{makeMapGroup(9, 1, "bad", server.MapGroupItem{Raw0: 1})}
	cf, _ = openWriteCF(t, dir, "grp_badw.bin")
	hBadKindW.setCF(cf)
	if res := New(hBadKindW).RWGroupData(); res != 0 {
		t.Fatalf("invalid write kind = %d, want 0", res)
	}
	cf.Close()

	// Read ver=1 (prefix curMap + ":" + name) & overflow, ver=2 (with & without ":") & overflow, and invalid item kind.
	buildGrpStream := func(ver uint16, name string, kind byte, items int) []byte {
		var b []byte
		b = appendU16(b, ver)
		b = appendU32(b, 1)
		b = append(b, byte(len(name)))
		b = append(b, []byte(name)...)
		b = append(b, kind)
		b = appendU32(b, 55)
		b = appendU32(b, uint32(items))
		for i := 0; i < items; i++ {
			b = appendU32(b, 77)
		}
		return b
	}

	// ver=1 valid
	hV1 := newDiffHost()
	hV1.setFlags(1)
	hV1.curMapFilename = "m1"
	cf = writeRawCF(t, dir, "grp_v1.bin", buildGrpStream(1, "g1", 0, 1))
	hV1.setCF(cf)
	if res := New(hV1).RWGroupData(); res != 1 || hV1.addedGroups[0].name != "m1:g1" {
		t.Fatalf("v1 read mismatch: res=%d groups=%+v", res, hV1.addedGroups)
	}
	cf.Close()

	// ver=1 name overflow (>= 0x35)
	hV1Ovf := newDiffHost()
	hV1Ovf.curMapFilename = "0123456789012345678901234567890123456789"
	cf = writeRawCF(t, dir, "grp_v1_ovf.bin", buildGrpStream(1, "01234567890123456789", 0, 0))
	hV1Ovf.setCF(cf)
	if res := New(hV1Ovf).RWGroupData(); res != 0 {
		t.Fatalf("v1 overflow = %d, want 0", res)
	}
	cf.Close()

	// ver=2 without ":" (rest == "")
	hV2NoColon := newDiffHost()
	hV2NoColon.setFlags(1)
	hV2NoColon.curMapFilename = "m2"
	cf = writeRawCF(t, dir, "grp_v2_nocolon.bin", buildGrpStream(2, "plain", 1, 1))
	hV2NoColon.setCF(cf)
	if res := New(hV2NoColon).RWGroupData(); res != 1 || hV2NoColon.addedGroups[0].name != "m2:" {
		t.Fatalf("v2 no-colon mismatch: res=%d groups=%+v", res, hV2NoColon.addedGroups)
	}
	cf.Close()

	// ver=2 with ":" overflow (>= 0x35)
	hV2Ovf := newDiffHost()
	hV2Ovf.curMapFilename = "0123456789012345678901234567890123456789"
	cf = writeRawCF(t, dir, "grp_v2_ovf.bin", buildGrpStream(2, "old:01234567890123456789", 0, 0))
	hV2Ovf.setCF(cf)
	if res := New(hV2Ovf).RWGroupData(); res != 0 {
		t.Fatalf("v2 overflow = %d, want 0", res)
	}
	cf.Close()

	// Invalid kind on read -> returns 0.
	hBadKindR := newDiffHost()
	cf = writeRawCF(t, dir, "grp_badr.bin", buildGrpStream(3, "g", 9, 1))
	defer cf.Close()
	hBadKindR.setCF(cf)
	if res := New(hBadKindR).RWGroupData(); res != 0 {
		t.Fatalf("bad read kind = %d, want 0", res)
	}
}

func TestDifferentialRWWaypoints(t *testing.T) {
	dir := t.TempDir()

	// ver > 4 fails.
	hBad := newDiffHost()
	cf := writeRawCF(t, dir, "wp_v5.bin", appendU16(nil, 5))
	hBad.setCF(cf)
	if res := New(hBad).RWWaypoints(nil); res != 0 {
		t.Fatalf("ver=5 got %d, want 0", res)
	}
	cf.Close()

	// Write with corners (one inside diamond, one outside) and round-trip.
	corners := MapCorners{
		{X: 20 * 23, Y: 10 * 23},
		{X: 10 * 23, Y: 20 * 23},
		{X: 30 * 23, Y: 20 * 23},
		{X: 20 * 23, Y: 30 * 23},
	}
	wpTarget := &server.Waypoint{Index: 2}
	wpTarget.PosVec.X, wpTarget.PosVec.Y = 50, 50 // outside diamond
	wpIn := &server.Waypoint{Index: 1, Flags: 3, PointsCnt: 1}
	wpIn.PosVec.X, wpIn.PosVec.Y = 20*23, 20*23 // center of diamond
	copyZeroSlice(wpIn.NameBuf[:], "WP_Center")
	wpIn.Points[0].Waypoint = wpTarget
	wpIn.Points[0].Ind = 5

	hW := newDiffHost()
	hW.waypoints = []*server.Waypoint{wpIn, wpTarget}
	cf, pathCorners := openWriteCF(t, dir, "wp_corners.bin")
	hW.setCF(cf)
	if res := New(hW).RWWaypoints(&corners); res != 1 {
		t.Fatalf("write corners wp = %d", res)
	}
	cf.Close()

	// Write without corners as well.
	cf, pathAll := openWriteCF(t, dir, "wp_all.bin")
	hW.setCF(cf)
	if res := New(hW).RWWaypoints(nil); res != 1 {
		t.Fatalf("write all wp = %d", res)
	}
	cf.Close()

	// Read back corners in pending mode (0x400000) and normal mode.
	hPend := newDiffHost()
	hPend.setFlags(0x400000)
	hPend.wallSize = Int2{X: 2, Y: 3}
	cf = openReadCF(t, pathCorners)
	hPend.setCF(cf)
	if res := New(hPend).RWWaypoints(&corners); res != 1 || hPend.pendingWps == nil {
		t.Fatalf("read pending wp = %d", res)
	}
	cf.Close()

	// Read back all in normal mode.
	hNorm := newDiffHost()
	cf = openReadCF(t, pathAll)
	hNorm.setCF(cf)
	if res := New(hNorm).RWWaypoints(nil); res != 1 || len(hNorm.waypoints) != 2 {
		t.Fatalf("read all wp = %d len=%d", res, len(hNorm.waypoints))
	}
	cf.Close()
	if goStringSlice(hNorm.waypoints[0].NameBuf[:]) != "WP_Center" || hNorm.waypoints[0].Field348[0] != 2 || hNorm.waypoints[0].Points[0].Ind != 5 {
		t.Fatalf("read wp[0] mismatch: %+v", hNorm.waypoints[0])
	}

	// Write error paths: PointsCnt > 32 and nil Point.Waypoint.
	badCntWp := &server.Waypoint{Index: 1, PointsCnt: 33}
	hErrW := newDiffHost()
	hErrW.waypoints = []*server.Waypoint{badCntWp}
	cf, _ = openWriteCF(t, dir, "wp_err1.bin")
	hErrW.setCF(cf)
	if res := New(hErrW).RWWaypoints(nil); res != 0 {
		t.Fatalf("write cnt>32 got %d, want 0", res)
	}
	cf.Close()

	nilLinkWp := &server.Waypoint{Index: 1, PointsCnt: 1}
	hErrW.waypoints = []*server.Waypoint{nilLinkWp}
	cf, _ = openWriteCF(t, dir, "wp_err2.bin")
	hErrW.setCF(cf)
	if res := New(hErrW).RWWaypoints(nil); res != 0 {
		t.Fatalf("write nil target got %d, want 0", res)
	}
	cf.Close()

	// Read ver=1 (uint32 coords, no name, uint32 cnt, Ind=2) and ver=3 (slen==0 -> DefaultWaypointNameByte).
	var rawV1 []byte
	rawV1 = appendU16(rawV1, 1)
	rawV1 = appendU32(rawV1, 1) // 1 wp
	rawV1 = appendU32(rawV1, 9) // ind
	rawV1 = appendU32(rawV1, 100)
	rawV1 = appendU32(rawV1, 200)
	rawV1 = appendU32(rawV1, 1) // flags
	rawV1 = appendU32(rawV1, 1) // cnt32
	rawV1 = appendU32(rawV1, 42)
	hV1 := newDiffHost()
	cf = writeRawCF(t, dir, "wp_v1.bin", rawV1)
	hV1.setCF(cf)
	if res := New(hV1).RWWaypoints(nil); res != 1 || hV1.waypoints[0].Points[0].Ind != 2 || hV1.waypoints[0].Field348[0] != 42 {
		t.Fatalf("v1 wp mismatch: res=%d wp=%+v", res, hV1.waypoints)
	}
	cf.Close()

	var rawV3 []byte
	rawV3 = appendU16(rawV3, 3)
	rawV3 = appendU32(rawV3, 1)
	rawV3 = appendU32(rawV3, 10)
	rawV3 = appendU32(rawV3, 11)
	rawV3 = appendU32(rawV3, 22)
	rawV3 = append(rawV3, 0) // slen == 0 => DefaultWaypointNameByte
	rawV3 = appendU32(rawV3, 0)
	rawV3 = appendU32(rawV3, 0)
	hV3 := newDiffHost()
	hV3.defWpNameByte = 'Z'
	cf = writeRawCF(t, dir, "wp_v3.bin", rawV3)
	hV3.setCF(cf)
	if res := New(hV3).RWWaypoints(nil); res != 1 || hV3.waypoints[0].NameBuf[0] != 'Z' {
		t.Fatalf("v3 default name mismatch: res=%d", res)
	}
	cf.Close()

	// Read error paths: slen >= 76, AllocPendingWaypoint fails, NewWaypoint fails, cnt > 32.
	var rawLongName []byte
	rawLongName = appendU16(rawLongName, 4)
	rawLongName = appendU32(rawLongName, 1)
	rawLongName = appendU32(rawLongName, 1)
	rawLongName = appendF32(rawLongName, 1)
	rawLongName = appendF32(rawLongName, 2)
	rawLongName = append(rawLongName, 76)
	hLN := newDiffHost()
	cf = writeRawCF(t, dir, "wp_longname.bin", rawLongName)
	hLN.setCF(cf)
	if res := New(hLN).RWWaypoints(nil); res != 0 {
		t.Fatalf("long wp name = %d, want 0", res)
	}
	cf.Close()

	hPendFail := newDiffHost()
	hPendFail.setFlags(0x400000)
	hPendFail.allocWpNodeFail = true
	cf = openReadCF(t, pathAll)
	hPendFail.setCF(cf)
	if res := New(hPendFail).RWWaypoints(nil); res != 0 {
		t.Fatalf("pending alloc fail = %d, want 0", res)
	}
	cf.Close()

	hNewFail := newDiffHost()
	hNewFail.newWpFail = true
	cf = openReadCF(t, pathAll)
	hNewFail.setCF(cf)
	if res := New(hNewFail).RWWaypoints(nil); res != 0 {
		t.Fatalf("NewWaypoint fail = %d, want 0", res)
	}
	cf.Close()

	var rawTooManyPts []byte
	rawTooManyPts = appendU16(rawTooManyPts, 4)
	rawTooManyPts = appendU32(rawTooManyPts, 1)
	rawTooManyPts = appendU32(rawTooManyPts, 1)
	rawTooManyPts = appendF32(rawTooManyPts, 1)
	rawTooManyPts = appendF32(rawTooManyPts, 2)
	rawTooManyPts = append(rawTooManyPts, 0) // slen=0
	rawTooManyPts = appendU32(rawTooManyPts, 0)
	rawTooManyPts = append(rawTooManyPts, 33) // cnt > 32
	hTooMany := newDiffHost()
	cf = writeRawCF(t, dir, "wp_toomany.bin", rawTooManyPts)
	defer cf.Close()
	hTooMany.setCF(cf)
	if res := New(hTooMany).RWWaypoints(nil); res != 0 {
		t.Fatalf("cnt>32 read = %d, want 0", res)
	}
}

func TestDifferentialSaveMapAndBody(t *testing.T) {
	dir := t.TempDir()

	// SaveStaticDrawables delegates directly.
	h := newDiffHost()
	h.saveStaticRet = 42
	if got := New(h).SaveStaticDrawables(); got != 42 {
		t.Fatalf("SaveStaticDrawables = %d, want 42", got)
	}

	// CryptOpen returns 0 -> SaveMap returns 0.
	h.cryptOpenRet = 0
	if res := New(h).SaveMap("test.map", false); res != 0 {
		t.Fatalf("CryptOpen fail got %d, want 0", res)
	}

	// SaveMapBody succeeds, compress=false -> returns 1.
	h = newDiffHost()
	h.addWall(&server.Wall{X5: 10, Y6: 20})
	h.addWall(&server.Wall{X5: 5, Y6: 15})
	h.cryptFlushRet = 123
	cf, _ := openWriteCF(t, dir, "save1.map")
	h.setCF(cf)
	if res := New(h).SaveMap("foo.map", false); res != 1 {
		t.Fatalf("SaveMap(compress=false) = %d, want 1", res)
	}
	cf.Close()
	if h.wallSize != (Int2{X: 5, Y: 15}) || len(h.checksumOffs) != 1 || h.checksumOffs[0] != 123 || h.saveSetupCalls != 1 || h.saveFinCalls != 1 {
		t.Fatalf("SaveMap state mismatch: wallSize=%+v checksums=%v setup=%d fin=%d", h.wallSize, h.checksumOffs, h.saveSetupCalls, h.saveFinCalls)
	}

	// SaveMap with compress=true: CompressNXZ true -> 1, false -> 0.
	h.compressRet = true
	cf, _ = openWriteCF(t, dir, "save2.map")
	h.setCF(cf)
	if res := New(h).SaveMap("bar.map", true); res != 1 || h.compressDst != "bar.nxz" {
		t.Fatalf("SaveMap(compress=true ok) = %d dst=%q", res, h.compressDst)
	}
	cf.Close()

	h.compressRet = false
	cf, _ = openWriteCF(t, dir, "save3.map")
	h.setCF(cf)
	if res := New(h).SaveMap("bar.map", true); res != 0 {
		t.Fatalf("SaveMap(compress=true fail) = %d, want 0", res)
	}
	cf.Close()

	// SaveMapBody fails (SaveMapSections == false) -> closes cryptfile and returns 0.
	h.saveSectionsOK = false
	h.cryptCloses = 0
	cf, _ = openWriteCF(t, dir, "save4.map")
	defer cf.Close()
	h.setCF(cf)
	if res := New(h).SaveMap("x", false); res != 0 || h.cryptCloses != 2 {
		t.Fatalf("SaveMap body fail = %d closes=%d", res, h.cryptCloses)
	}
}
