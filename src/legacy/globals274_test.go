package legacy

import (
	"image"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/spell"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"github.com/stretchr/testify/require"
)

func putUTF16Z(m cmem, off int, s string) {
	u := utf16.Encode([]rune(s))
	for i, c := range u {
		m.set16(off+2*i, c)
	}
	m.set16(off+2*len(u), 0)
}

func getUTF16Z(m cmem, off int) string {
	var u []uint16
	for i := 0; off+2*i+1 < len(m); i++ {
		c := m.u16(off + 2*i)
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}

// TestGame5_2Remaining covers all remaining functions in GAME5_2.c:
//   - nox_server_makeServerInfoPacket_554040
//   - sub_56F1C0
//   - nox_xxx_protectionCreateStructForFloat_56F480
//   - nox_xxx_protectData_56F5C0
//   - sub_57A1E0
//   - sub_57A3F0
//   - sub_57A4D0
//   - sub_57A620
//   - sub_57A950
//   - sub_57AAA0
//   - sub_57CDB0
func TestGame5_2Remaining(t *testing.T) {
	s := newTestServer(t)
	s.SetUpdateFunc2(nil)
	s.SetTickRate(30)
	s.SetFrame(100)
	require.NotZero(t, s.Walls.Init())
	t.Cleanup(s.Walls.Free)

	oldGameFlags := noxflags.GetGame()
	oldEngineFlags := noxflags.GetEngine()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngineFlags)
	})

	var res []any

	// -------------------------------------------------------------------------
	// 1. nox_server_makeServerInfoPacket_554040
	// -------------------------------------------------------------------------
	{
		g815052 := cvar(ctestvar_dword_5d4594_815052()).restored(t)
		v3Buf := cmemAt(memmap.PtrOff(0x5D4594, 526696), 120).restored(t)
		gameBuf := cmemAt(memmap.PtrOff(0x5D4594, 526880), 80).restored(t)
		srvNameMem := cmemAt(memmap.PtrOff(0x5D4594, 526052), 64).restored(t)
		mapNameMem := cmemAt(memmap.PtrOff(0x85B3FC, 10984), 32).restored(t)
		plrLimitMem := cmemAt(memmap.PtrOff(0x5D4594, 526688), 4).restored(t)
		questStageMem := cmemAt(memmap.PtrOff(0x5D4594, 1556860), 4).restored(t)

		oldSub4D6F30 := Sub_4D6F30
		oldVideoMode := Sub_43BE50_get_video_mode_id
		sub4D6F30Ret := 0
		Sub_4D6F30 = func() int { return sub4D6F30Ret }
		Sub_43BE50_get_video_mode_id = func() int { return 0x05 }
		defer func() {
			Sub_4D6F30 = oldSub4D6F30
			Sub_43BE50_get_video_mode_id = oldVideoMode
		}()

		inBuf := newCmem(t, 16)
		inBuf.set32(8, 0xAABBCCDD)
		outBuf := newCmem(t, 128)

		// Early return when sub_43AF30() == 0
		g815052.set32(0, 0)
		res = append(res, "s554040_no43af30", ctest_nox_server_makeServerInfoPacket_554040(inBuf.ptr(0), 16, outBuf.ptr(0)))

		// Early return when sub_4D6F30() != 0
		g815052.set32(0, 1)
		sub4D6F30Ret = 1
		res = append(res, "s554040_4d6f30", ctest_nox_server_makeServerInfoPacket_554040(inBuf.ptr(0), 16, outBuf.ptr(0)))

		// Normal multiplayer packet
		sub4D6F30Ret = 0
		clear(v3Buf)
		clear(gameBuf)
		clear(srvNameMem)
		clear(mapNameMem)
		v3Buf[100] = 0x35
		v3Buf[101] = 0x7A
		v3Buf[102] = 0x20
		v3Buf.set16(105, 0x1234)
		v3Buf.set16(107, 0x5678)
		v3Buf.set32(44, 0x11223344)
		v3Buf.set32(48, 0x55667788)
		gameBuf.set32(44, 0x01020304)
		gameBuf.set32(48, 0x05060708)
		for i := 0; i < 20; i++ {
			gameBuf[24+i] = byte(0x40 + i)
		}
		copy(srvNameMem, "MyTestServer\x00")
		copy(mapNameMem, "estate\x00")
		plrLimitMem.set32(0, 16)
		questStageMem.set32(0, 7)

		noxflags.ResetGame()
		noxflags.SetGame(noxflags.GameModeArena | noxflags.GameFlag(0x80))
		noxflags.ResetEngine()

		clear(outBuf)
		sz1 := ctest_nox_server_makeServerInfoPacket_554040(inBuf.ptr(0), 16, outBuf.ptr(0))
		res = append(res, "s554040_mp", sz1,
			append([]byte(nil), outBuf[0:22]...),
			append([]byte(nil), outBuf[24:68]...),
			append([]byte(nil), outBuf[72:sz1]...),
		)

		// Dedicated (no rendering) + Quest mode
		noxflags.SetEngine(noxflags.EngineNoRendering)
		noxflags.SetGame(noxflags.GameModeQuest)
		clear(outBuf)
		sz2 := ctest_nox_server_makeServerInfoPacket_554040(inBuf.ptr(0), 16, outBuf.ptr(0))
		res = append(res, "s554040_quest_ded", sz2,
			append([]byte(nil), outBuf[0:22]...),
			append([]byte(nil), outBuf[24:70]...),
			append([]byte(nil), outBuf[72:sz2]...),
		)
	}

	// -------------------------------------------------------------------------
	// 2. sub_56F1C0
	// 3. nox_xxx_protectionCreateStructForFloat_56F480
	// 4. nox_xxx_protectData_56F5C0
	// -------------------------------------------------------------------------
	{
		head := cvar(ctestvar_dword_5d4594_2516344()).restored(t)
		tail := cvar(ctestvar_dword_5d4594_2516352()).restored(t)
		key := cvar(ctestvar_dword_5d4594_2516348()).restored(t)
		sum := cvar(ctestvar_dword_5d4594_2516328()).restored(t)
		nextID := cvar(ctestvar_dword_5d4594_2516356()).restored(t)
		cnt := cmemAt(memmap.PtrOff(0x587000, 311204), 2).restored(t)
		g340 := cmemAt(memmap.PtrOff(0x5D4594, 2516340), 4).restored(t)
		g332 := cmemAt(memmap.PtrOff(0x5D4594, 2516332), 4).restored(t)
		g364 := cmemAt(memmap.PtrOff(0x5D4594, 2516364), 4).restored(t)
		clear(cmemAt(memmap.PtrOff(0x5D4594, 2516388), 40).restored(t))

		freeProtList := func() {
			ctest_prot_freeList((*nox_protection_t)(intPtr(int32(head.u32(0)))))
			head.set32(0, 0)
			tail.set32(0, 0)
			cnt.set16(0, 0)
		}
		defer freeProtList()

		// 2. sub_56F1C0 (uses time(0), so verify exact invariants)
		r56F1C0 := ctest_sub_56F1C0()
		require.Equal(t, int32(657757287), r56F1C0)
		require.Equal(t, uint32(657757288), nextID.u32(0))
		require.Equal(t, uint16(9), cnt.u16(0))
		require.Equal(t, uint32(657757279), g340.u32(0))
		require.Equal(t, uint32(657757287), g332.u32(0))

		// Verify checksum & decoded values across all 9 nodes
		k := key.u32(0)
		calcSum := ^k
		found := map[uint32]uint32{}
		keys, vals := ctest_prot_walk((*nox_protection_t)(intPtr(int32(head.u32(0)))))
		for i := range keys {
			calcSum ^= keys[i]
			calcSum ^= vals[i]
			found[keys[i]^k] = vals[i] ^ k
		}
		require.Equal(t, 9, len(keys))
		require.Equal(t, sum.u32(0), calcSum)
		require.Equal(t, uint32(0), found[657757279])
		require.Equal(t, uint32(1), found[657757287])
		freeProtList()

		// 3. nox_xxx_protectionCreateStructForFloat_56F480
		key.set32(0, 0x13579BDF)
		sum.set32(0, ^uint32(0x13579BDF))
		cnt.set16(0, 0)
		head.set32(0, 0)
		tail.set32(0, 0)
		rFloat := ctest_nox_xxx_protectionCreateStructForFloat_56F480(657757300, 3.25)
		require.Equal(t, int32(1), rFloat)
		require.Equal(t, uint16(1), cnt.u16(0))
		keys, vals = ctest_prot_walk((*nox_protection_t)(intPtr(int32(head.u32(0)))))
		require.Len(t, keys, 1)
		res = append(res, "s56F480", rFloat, cnt.u16(0),
			keys[0]^0x13579BDF,
			vals[0]^0x13579BDF,
			math.Float32bits(3.25),
			sum.u32(0),
		)

		// Add 5 more float nodes so count == 6 (triggers swap loop in nox_xxx_protectData_56F5C0)
		for i := int32(1); i <= 5; i++ {
			require.Equal(t, int32(1), ctest_nox_xxx_protectionCreateStructForFloat_56F480(657757300+i, float32(i)*1.5))
		}
		require.Equal(t, uint16(6), cnt.u16(0))

		// 4. nox_xxx_protectData_56F5C0 with deterministic seed
		clear(cmemAt(memmap.PtrOff(0x5D4594, 2516388), 40))
		s.SetFrame(250)
		g364.set32(0, 10)
		rProt := ctest_nox_xxx_protectData_56F5C0()
		newKey := key.u32(0)
		calcSum = ^newKey
		decoded := map[uint32]uint32{}
		keys, vals = ctest_prot_walk((*nox_protection_t)(intPtr(int32(head.u32(0)))))
		for i := range keys {
			calcSum ^= keys[i]
			calcSum ^= vals[i]
			decoded[keys[i]^newKey] = vals[i] ^ newKey
		}
		require.Equal(t, sum.u32(0), calcSum)
		require.Equal(t, uint32(math.Float32bits(3.25)), decoded[657757300])
		for i := int32(1); i <= 5; i++ {
			require.Equal(t, uint32(math.Float32bits(float32(i)*1.5)), decoded[uint32(657757300+i)])
		}
		res = append(res, "s56F5C0", rProt, newKey, sum.u32(0), g364.u32(0))

		// Also test empty list case
		freeProtList()
		key.set32(0, 0)
		rProtEmpty := ctest_nox_xxx_protectData_56F5C0()
		res = append(res, "s56F5C0_empty", rProtEmpty, key.u32(0), sum.u32(0), g364.u32(0))
	}

	// -------------------------------------------------------------------------
	// 5. sub_57A1E0, 6. sub_57A3F0, 7. sub_57A4D0, 8. sub_57A620,
	// 9. sub_57A950, 10. sub_57AAA0
	// -------------------------------------------------------------------------
	{
		g2523764 := cvar(ctestvar_dword_5d4594_2523764()).restored(t)
		g2650652 := cvar(ctestvar_dword_5d4594_2650652()).restored(t)
		modeTbl := cmemAt(memmap.PtrOff(0x587000, 312208), 7*8).restored(t)

		// Populate the 7-entry game mode table at 0x587000 + 312208
		modeNames := []string{"koth", "ctf", "flagball", "arena", "elim", "chat", "quest"}
		modeFlags := []uint32{0x10, 0x20, 0x40, 0x80, 0x100, 0x200, 0x1000}
		for i := 0; i < 7; i++ {
			nameBuf := newCmem(t, len(modeNames[i])+1)
			copy(nameBuf, modeNames[i]+"\x00")
			modeTbl.setPtr(8*i, nameBuf)
			modeTbl.set32(8*i+4, modeFlags[i])
		}

		// Register an armor type ("StreetShirt") and weapon types ("Bow", "WarHammer")
		// in s.Types so Armor/Weapons init binds them.
		setTestTypes(t, s, "StreetShirt", "Bow", "WarHammer")
		tShirt := s.Types.ByID("StreetShirt")
		tBow := s.Types.ByID("Bow")
		tHammer := s.Types.ByID("WarHammer")
		require.NotNil(t, tShirt)
		require.NotNil(t, tBow)
		require.NotNil(t, tHammer)
		noxflags.ResetGame()
		noxflags.SetGame(noxflags.GameHost | noxflags.GameFlag(1))
		s.Nox_xxx_equipArmor_415AB0()
		s.Nox_xxx_equipWeapon_4157C0()

		// Ensure SPELL_FIREBALL is valid and has flag 0x7000000 bit set
		spDefs := setTestSpells(t, s, spell.SPELL_FIREBALL)
		spDefs[spell.SPELL_FIREBALL].Def.Flags |= 0x1000000

		// 8. sub_57A620 direct tests
		noxflags.ResetGame()
		noxflags.SetGame(noxflags.GameFlag(1))
		a3 := newCmem(t, 64)
		for i := 6; i <= 12; i++ {
			a3.set32(4*i, 0xFFFFFFFF)
		}
		toks := newCmem(t, 4*4)
		makeToks := func(ws ...string) {
			for i, w := range ws {
				b := newCmem(t, 2*(len(w)+1))
				putUTF16Z(b, 0, w)
				toks.setPtr(4*i, b)
			}
		}

		// Mode header match
		makeToks("arena")
		res = append(res, "s57A620_mode_eq", ctest_sub_57A620(1, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x80), g2523764.u32(0))
		res = append(res, "s57A620_mode_ne", ctest_sub_57A620(1, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x20), g2523764.u32(0))

		// Set armor off / on
		makeToks("set", "armor", "StreetShirt", "off")
		res = append(res, "s57A620_armor_off", ctest_sub_57A620(4, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x80), a3.u32(48))
		makeToks("set", "armor", "StreetShirt", "on")
		res = append(res, "s57A620_armor_on", ctest_sub_57A620(4, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x80), a3.u32(48))

		// Set weapon off / on
		makeToks("set", "weapon", "Bow", "off")
		res = append(res, "s57A620_weap_off", ctest_sub_57A620(4, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x80), a3.u32(44))
		makeToks("set", "weapon", "Bow", "on")
		res = append(res, "s57A620_weap_on", ctest_sub_57A620(4, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x80), a3.u32(44))
		makeToks("set", "weapon", "WarHammer", "off")
		res = append(res, "s57A620_weap2_off", ctest_sub_57A620(4, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x80), a3.u32(44))

		// Set spell off
		makeToks("set", "spell", "SPELL_FIREBALL", "off")
		res = append(res, "s57A620_spell_off", ctest_sub_57A620(4, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x80), a3.u32(24), a3.u32(28))

		// Unknown command / bad arg count / game flag off
		makeToks("set", "bogus", "x", "off")
		res = append(res, "s57A620_bogus", ctest_sub_57A620(4, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x80))
		makeToks("set", "armor", "StreetShirt")
		res = append(res, "s57A620_badcnt", ctest_sub_57A620(3, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x80))
		noxflags.UnsetGame(noxflags.GameFlag(1))
		makeToks("set", "armor", "StreetShirt", "off")
		res = append(res, "s57A620_noflag1", ctest_sub_57A620(4, toks.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), 0x80))
		noxflags.SetGame(noxflags.GameFlag(1))

		// 7. sub_57A4D0 direct tests (quoted & unquoted + unmatched append to list)
		listHead := newCmem(t, 12)
		initListHead := func(h cmem) {
			h.setPtr(0, h)
			h.setPtr(4, h)
			h.setPtr(8, h)
		}
		initListHead(listHead)
		lineBuf := newCmem(t, 512)
		putUTF16Z(lineBuf, 0, `set weapon "Bow" off`)
		ctest_sub_57A4D0(lineBuf.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), (*nox_list_item_t)(intPtr(int32(listHead.addr(0)))), 0x80)
		putUTF16Z(lineBuf, 0, `unmatched custom line`)
		ctest_sub_57A4D0(lineBuf.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), (*nox_list_item_t)(intPtr(int32(listHead.addr(0)))), 0x80)
		var listItems []string
		for _, it := range ctest_list_items_ptr((*nox_list_item_t)(listHead.ptr(0))) {
			m := cmemAt(it, 524)
			listItems = append(listItems, getUTF16Z(m, 12))
		}
		res = append(res, "s57A4D0", a3.u32(44), listItems)
		ctest_sub_57ADF0_ptr((*nox_list_item_t)(listHead.ptr(0)))

		// File-based tests for sub_57A3F0, sub_57A1E0, sub_57A950, sub_57AAA0
		oldWd, err := os.Getwd()
		require.NoError(t, err)
		tmpDir := t.TempDir()
		require.NoError(t, ifs.Chdir(tmpDir))
		t.Cleanup(func() { _ = ifs.Chdir(oldWd) })

		require.NoError(t, os.MkdirAll(filepath.Join(tmpDir, "maps", "testmap"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "maps", "testmap", "user.rul"),
			[]byte("arena\nset armor \"StreetShirt\" off\nset spell \"SPELL_FIREBALL\" off\nkeep_me_line\n"), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "maps", "testmap", "testmap.rul"),
			[]byte("arena\nset weapon \"Bow\" off\n"), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "internet.rul"),
			[]byte("arena\nset weapon \"WarHammer\" off\n"), 0o644))

		// 6. sub_57A3F0: missing file vs existing file
		missingPath := newCmem(t, 32)
		copy(missingPath, "maps\\testmap\\nope.rul\x00")
		res = append(res, "s57A3F0_miss", ctest_sub_57A3F0(missingPath.ptr(0), (*server.Settings2)(intPtr(int32(a3.addr(0)))), nil, 0x80), g2523764.u32(0))

		// 5. sub_57A1E0: a4=3 (user.rul exists), a4=4 with internet.rul, a5&0x40
		mapRec := newCmem(t, 64)
		copy(mapRec, "testmap\x00")
		mapRec.set16(52, 0x80)
		g2650652.set32(0, 1)
		initListHead(listHead)
		r57A1E0 := ctest_sub_57A1E0((*server.Settings2)(mapRec.ptr(0)), nil, listHead.ptr(0), 7, 0x80)
		var kept []string
		for _, it := range ctest_list_items_ptr((*nox_list_item_t)(listHead.ptr(0))) {
			m := cmemAt(it, 524)
			kept = append(kept, getUTF16Z(m, 12))
		}
		res = append(res, "s57A1E0_full", r57A1E0,
			mapRec.u32(24), mapRec.u32(28), mapRec.u32(44), mapRec.u32(48), kept)

		// Fallback to testmap.rul when custom file does not exist
		customMissing := newCmem(t, 16)
		copy(customMissing, "missing.rul\x00")
		g2650652.set32(0, 0)
		r57A1E0Fb := ctest_sub_57A1E0((*server.Settings2)(mapRec.ptr(0)), customMissing.ptr(0), nil, 3, 0xC0)
		res = append(res, "s57A1E0_fb", r57A1E0Fb, mapRec.u32(44), mapRec.u32(48))

		// 10. sub_57AAA0: negative byte at offset 52 -> early return
		outRulName := newCmem(t, 16)
		copy(outRulName, "out.rul\x00")
		mapRec.set16(52, 0x80)
		mapRec[52] = 0x80 // signed -128 < 0
		res = append(res, "s57AAA0_neg", ctest_sub_57AAA0(outRulName.ptr(0), mapRec.ptr(0), (*nox_list_item_t)(listHead.ptr(0))))

		// sub_57AAA0: positive byte at offset 52 (0x40 -> flagball, or 0x20 -> ctf)
		mapRec.set16(52, 0x20)
		g2650652.set32(0, 0)
		// Clear one armor bit (StreetShirt) and one weapon bit (Bow) and one spell (SPELL_FIREBALL)
		for i := 6; i <= 12; i++ {
			mapRec.set32(4*i, 0xFFFFFFFF)
		}
		mapRec.set32(48, 0xFFFFFFFF & ^uint32(sub_415D10(tShirt.Ind())))
		mapRec.set32(44, 0xFFFFFFFF & ^uint32(nox_xxx_ammoCheck_415880(tBow.Ind())))
		ctest_sub_453FA0_i32(int32(mapRec.addr(24)), int32(spell.SPELL_FIREBALL), 0)
		r57AAA0 := ctest_sub_57AAA0(outRulName.ptr(0), mapRec.ptr(0), (*nox_list_item_t)(listHead.ptr(0)))
		written, err := os.ReadFile(filepath.Join(tmpDir, "maps", "testmap", "out.rul"))
		require.NoError(t, err)
		res = append(res, "s57AAA0_write", r57AAA0, strings.ReplaceAll(string(written), "\r\n", "\n"))
		ctest_sub_57ADF0_ptr((*nox_list_item_t)(listHead.ptr(0)))

		// 9. sub_57A950
		u191748 := cmemAt(memmap.PtrOff(0x587000, 191748), 9).restored(t)
		copy(u191748, "user.rul\x00")
		u191760 := cmemAt(memmap.PtrOff(0x587000, 191760), 5).restored(t)
		copy(u191760, ".rul\x00")
		mapFile := newCmem(t, 16)
		copy(mapFile, "testmap.map\x00")
		res = append(res, "s57A950", ctest_sub_57A950(mapFile.ptr(0)))
	}

	// -------------------------------------------------------------------------
	// 11. sub_57CDB0
	// -------------------------------------------------------------------------
	{
		s.Walls.Reset()
		grid := newCmem(t, 8)
		grid.set32(0, 5)
		grid.set32(4, 5)
		inFloats := newCmem(t, 16)
		outFloat2 := newCmem(t, 8)

		// Default case (no wall at 5,5)
		inFloats.setf32(0, 5*23+5)
		inFloats.setf32(4, 5*23+10)
		inFloats.setf32(8, 5.0)
		inFloats.setf32(12, 5.0)
		res = append(res, "s57CDB0_none", ctest_sub_57CDB0((*int2)(grid.ptr(0)), inFloats.ptr(0), (*float2)(outFloat2.ptr(0))))

		// Create wall at (5,5) and test all directions 0..10 across all v9 & v4 combos
		wl := s.Walls.CreateAtGrid(image.Pt(5, 5))
		require.NotNil(t, wl)
		v9Pts := [][2]float32{
			{5*23 + 5, 5*23 + 10},  // v9 = 0
			{5*23 + 15, 5*23 + 5},  // v9 = 1
			{5*23 + 20, 5*23 + 10}, // v9 = 2
			{5*23 + 15, 5*23 + 15}, // v9 = 3
		}
		v4Pts := [][2]float32{
			{15.0, 15.0}, // v4 = 4
			{15.0, 5.0},  // v4 = 1
			{5.0, 15.0},  // v4 = 8
			{5.0, 5.0},   // v4 = 2
		}
		for dir := byte(0); dir <= 10; dir++ {
			wl.Dir0 = dir
			for _, p9 := range v9Pts {
				for _, p4 := range v4Pts {
					inFloats.setf32(0, p9[0])
					inFloats.setf32(4, p9[1])
					inFloats.setf32(8, p4[0])
					inFloats.setf32(12, p4[1])
					outFloat2.set32(0, 0)
					outFloat2.set32(4, 0)
					rv := ctest_sub_57CDB0((*int2)(grid.ptr(0)), inFloats.ptr(0), (*float2)(outFloat2.ptr(0)))
					res = append(res, rv, outFloat2.u32(0), outFloat2.u32(4))
				}
			}
		}
	}

	require.Equal(t, "3c42652e485005cf66f560e024d4cfe0ff8293be", hashResults(res...))
}
