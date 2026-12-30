package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/things"
	crypt "github.com/opennox/noxcrypt"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/mapgen"
)

func TestSmallLegacyFiles352(t *testing.T) {
	InitBlobData()
	s := newTestServer(t)
	h := sha1.New()
	oldGet := GetServer
	GetServer = func() Server { return &testServer{s: s} }
	defer func() { GetServer = oldGet }()
	resetTestServer(s)
	s.Walls.Init()
	defer s.Walls.Free()
	s.Map.Init()
	defer s.Map.Free()
	s.Objs.List = nil
	s.Objs.Pending = nil
	s.Objs.Init(128)
	defer func() {
		s.Objs.List = nil
		s.Objs.Pending = nil
		s.Objs.FreeObjects()
	}()
	s.Players.ResetAll()
	t.Cleanup(s.Players.ResetAll)

	tg := newTestGUI(t)
	tg.asClient(t)
	cli := GetClient().Cli()

	cmemmap(0x5D4594, 2487252, 8).restored(t)
	cmemmap(0x5D4594, 2487264, 260).restored(t)

	rec32 := func(tag string, vals ...uint32) {
		h.Write([]byte(tag))
		var tmp [4]byte
		for _, v := range vals {
			binary.LittleEndian.PutUint32(tmp[:], v)
			h.Write(tmp[:])
		}
	}
	recBytes := func(tag string, b []byte) {
		h.Write([]byte(tag))
		h.Write(b)
	}

	// 1. Test sub_51DED0
	{
		s.Types.Free()
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "TestThingA352"}))
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "TestThingB352"}))
		require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "TestThingC352"}))
		setThingTypes247(t, cli, []string{"TestThingA352", "TestThingB352", "TestThingC352"})
		t.Cleanup(cli.Things.Nox_things_free_44C580_B)
		indA := cli.Things.IndByID("TestThingA352")
		indB := cli.Things.IndByID("TestThingB352")
		indC := cli.Things.IndByID("TestThingC352")

		old4E3AD0 := Sub_4E3AD0
		old4E3B80 := Sub_4E3B80
		oldSaveObj := Nox_xxx_xfer_saveObj51DF90
		defer func() {
			Sub_4E3AD0 = old4E3AD0
			Sub_4E3B80 = old4E3B80
			Nox_xxx_xfer_saveObj51DF90 = oldSaveObj
		}()
		Sub_4E3AD0 = func(ind int) int {
			if ind == indA {
				return 1
			}
			return 0
		}
		Sub_4E3B80 = func(ind int) bool {
			return ind == indC
		}
		var savedCount uint32
		Nox_xxx_xfer_saveObj51DF90 = func(cf *cryptfile.CryptFile, obj *server.Object) int {
			savedCount++
			ob := unsafe.Slice((*byte)(obj.CObj()), 256)
			rec32("saveObj",
				binary.LittleEndian.Uint32(ob[16:20]),
				binary.LittleEndian.Uint32(ob[20:24]),
				binary.LittleEndian.Uint32(ob[36:40]),
				binary.LittleEndian.Uint32(ob[40:44]),
				binary.LittleEndian.Uint32(ob[44:48]),
				binary.LittleEndian.Uint32(ob[56:60]),
				binary.LittleEndian.Uint32(ob[60:64]),
			)
			return 1
		}

		// Empty list
		cli.Objs.List1 = nil
		rec32("51DED0_empty", uint32(g352Sub51DED0()), savedCount)

		// Three drawables: A (skipped by 4E3AD0), B (skipped by !4E3B80), C (saved)
		dA, freeA := alloc.New(client.Drawable{})
		defer freeA()
		dB, freeB := alloc.New(client.Drawable{})
		defer freeB()
		dC, freeC := alloc.New(client.Drawable{})
		defer freeC()

		setDr := func(d *client.Drawable, thingType int, x, y, f30, f32, f70 uint32, next *client.Drawable) {
			b := unsafe.Slice((*byte)(d.C()), 512)
			binary.LittleEndian.PutUint32(b[12:16], x)
			binary.LittleEndian.PutUint32(b[16:20], y)
			binary.LittleEndian.PutUint32(b[27*4:28*4], uint32(thingType))
			binary.LittleEndian.PutUint32(b[30*4:31*4], f30)
			binary.LittleEndian.PutUint32(b[32*4:33*4], f32)
			binary.LittleEndian.PutUint32(b[70*4:71*4], f70)
			d.NextPtr = next
		}
		setDr(dC, indC, 100, 200, 0x11223344, 0x55667788, 0x99AABBCC, nil)
		setDr(dB, indB, 10, 20, 1, 2, 3, dC)
		setDr(dA, indA, 30, 40, 4, 5, 6, dB)
		cli.Objs.List1 = dA
		defer func() { cli.Objs.List1 = nil }()

		rec32("51DED0_list", uint32(g352Sub51DED0()), savedCount)
	}

	// 2. Test nox_xxx_mapSaveMap_51E010 and nox_xxx_map_51E140
	{
		tmpDir := t.TempDir()
		oldWriteSec := Nox_xxx_mapWriteSectionsMB_426E20
		oldSetWallDir := Nox_xxx_mapSetWallInGlobalDir0pr1_5004D0
		oldMap5004F0 := Nox_xxx_map_5004F0
		defer func() {
			Nox_xxx_mapWriteSectionsMB_426E20 = oldWriteSec
			Nox_xxx_mapSetWallInGlobalDir0pr1_5004D0 = oldSetWallDir
			Nox_xxx_map_5004F0 = oldMap5004F0
		}()
		var wallDirCalls, map5004F0Calls uint32
		Nox_xxx_mapSetWallInGlobalDir0pr1_5004D0 = func() { wallDirCalls++ }
		Nox_xxx_map_5004F0 = func() { map5004F0Calls++ }

		// Invalid path -> 0
		rec32("saveMap_badpath", uint32(g352MapSaveMap(filepath.Join(tmpDir, "nonexistent", "test.map"), 0)))

		// WriteSections fails -> 0
		Nox_xxx_mapWriteSectionsMB_426E20 = func(a1 unsafe.Pointer) int { return 0 }
		pFail := filepath.Join(tmpDir, "fail.map")
		rec32("saveMap_secfail", uint32(g352MapSaveMap(pFail, 0)))

		// WriteSections succeeds, compress=0
		Nox_xxx_mapWriteSectionsMB_426E20 = func(a1 unsafe.Pointer) int {
			cf := cryptfile.Global()
			cf.WriteU32(0x12345678)
			return 1
		}
		pNoComp := filepath.Join(tmpDir, "nocomp.map")
		rec32("saveMap_nocomp", uint32(g352MapSaveMap(pNoComp, 0)))
		bNoComp, err := os.ReadFile(pNoComp)
		require.NoError(t, err)
		recBytes("saveMap_nocomp_bytes", bNoComp)
		nxzExt := g352GoStr(memmap.PtrOff(0x587000, 253112))
		recBytes("saveMap_nxz_ext", []byte(nxzExt))
		_, err = os.Stat(filepath.Join(tmpDir, "nocomp"+nxzExt))
		rec32("saveMap_nocomp_nxz_exists", uint32(bool2int(err == nil)))

		// WriteSections succeeds, compress=1
		pComp := filepath.Join(tmpDir, "comp.map")
		rec32("saveMap_comp", uint32(g352MapSaveMap(pComp, 1)))
		bComp, err := os.ReadFile(pComp)
		require.NoError(t, err)
		recBytes("saveMap_comp_bytes", bComp)
		bNxz, err := os.ReadFile(filepath.Join(tmpDir, "comp"+nxzExt))
		require.NoError(t, err)
		rec32("saveMap_comp_nxz_len", uint32(len(bNxz)), wallDirCalls, map5004F0Calls)
		recBytes("saveMap_comp_nxz_bytes", bNxz)
	}

	// 3. Test nox_xxx_mapGenSpellIdByName_51E1D0
	{
		for _, name := range []string{"fireball", "Fireball", "MAGIC_MISSILE", "heal_lesser", "nonexistent_spell"} {
			rec32("spellId_"+name, uint32(g352MapGenSpellIdByName(name)))
		}
	}

	// Helper to open an in-memory text snippet as a binfile FILE*
	tmpDir := t.TempDir()
	fileIdx := 0
	openText := func(txt string) unsafe.Pointer {
		fileIdx++
		p := filepath.Join(tmpDir, fmt.Sprintf("snip_%d.txt", fileIdx))
		require.NoError(t, os.WriteFile(p, []byte(txt), 0o644))
		bin, err := binfile.BinfileOpen(p, binfile.ReadOnly)
		require.NoError(t, err)
		return unsafe.Pointer(NewFileHandle(bin.File))
	}
	closeFile := func(f unsafe.Pointer) {
		Nox_fs_close((*FILE)(f))
	}

	// 4. Test sub_51EAF0
	{
		outBuf := newCmem(t, 4)
		for _, tok := range []string{"<", ">", "==", "!=", "<=", ""} {
			f := openText(tok + "\n")
			outBuf.set32(0, 0xDEADBEEF)
			r := g352Sub51EAF0(f, outBuf.ptr(0))
			rec32("51EAF0_"+tok, uint32(r), outBuf.u32(0))
			closeFile(f)
		}
	}

	// 5. Test sub_51E800 (WIZARD, CONJURER, WARRIOR, EXPERIENCE_LEVEL, NUMPLAYERS, %, unknown, EOF)
	{
		outBuf := newCmem(t, 4)
		runCond := func(tag, txt string) {
			f := openText(txt)
			outBuf.set32(0, 0xCAFEBABE)
			r := g352Sub51E800(f, outBuf.ptr(0))
			rec32("51E800_"+tag, uint32(r), outBuf.u32(0))
			closeFile(f)
		}

		// No players
		s.Players.ResetAll()
		runCond("eof", "")
		runCond("unknown", "BOGUS_COND\n")
		runCond("wiz_none", "WIZARD\n")
		runCond("con_none", "CONJURER\n")
		runCond("war_none", "WARRIOR\n")

		// Add Warrior (class 0) and Conjurer (class 2)
		p0 := s.Players.NewRaw(0)
		p0b := unsafe.Slice((*byte)(p0.C()), 2300)
		p0b[2251] = 0 // Warrior
		p1 := s.Players.NewRaw(1)
		p1b := unsafe.Slice((*byte)(p1.C()), 2300)
		p1b[2251] = 2 // Conjurer
		runCond("wiz_02", "WIZARD\n")
		runCond("con_02", "CONJURER\n")
		runCond("war_02", "WARRIOR\n")

		// Add Wizard (class 1)
		p2 := s.Players.NewRaw(2)
		p2b := unsafe.Slice((*byte)(p2.C()), 2300)
		p2b[2251] = 1 // Wizard
		runCond("wiz_012", "WIZARD\n")

		// EXPERIENCE_LEVEL
		for _, op := range []string{"<", ">", "==", "!="} {
			for _, val := range []string{"2", "3", "4"} {
				runCond("exp_"+op+"_"+val, "EXPERIENCE_LEVEL "+op+" "+val+"\n")
			}
		}
		runCond("exp_badop", "EXPERIENCE_LEVEL ~= 3\n")
		runCond("exp_eof", "EXPERIENCE_LEVEL <\n")

		// NUMPLAYERS (currently 3 players)
		for _, op := range []string{"<", ">", "==", "!="} {
			for _, val := range []string{"2", "3", "4"} {
				runCond("numpl_"+op+"_"+val, "NUMPLAYERS "+op+" "+val+"\n")
			}
		}
		runCond("numpl_badop", "NUMPLAYERS ?? 3\n")
		runCond("numpl_eof", "NUMPLAYERS ==\n")

		// Percentage conditions (0% always false, 100% always true)
		runCond("pct_0", "0%\n")
		runCond("pct_100", "100%\n")

		s.Players.ResetAll()
	}

	// 6. Test nox_xxx_mapGenReadLine_51E540, sub_51E670, sub_51E720, sub_51E780
	{
		lineBuf := newCmem(t, 256)
		readAllLines := func(tag, txt string) {
			f := openText(txt)
			defer closeFile(f)
			for i := 0; i < 20; i++ {
				lineBuf.set32(0, 0)
				r := g352MapGenReadLine((*FILE)(f), lineBuf.ptr(0))
				str := g352GoStr(lineBuf.ptr(0))
				rec32("line_"+tag, uint32(r), uint32(len(str)))
				if r == 0 {
					break
				}
				recBytes("line_str_"+tag, []byte(str))
			}
		}

		// True branch with ELSE and nested IF inside skipped ELSE
		readAllLines("if_true_else", `
			ALPHA
			IF EXPERIENCE_LEVEL == 3
				BETA
			ELSE
				SKIP1
				IF EXPERIENCE_LEVEL == 3
					NESTED_SKIP
				ENDIF
				SKIP2
			ENDIF
			GAMMA
		`)

		// False branch with ELSE and nested IF inside skipped IF
		readAllLines("if_false_else", `
			ONE
			IF EXPERIENCE_LEVEL != 3
				SKIP_A
				IF EXPERIENCE_LEVEL == 3
					NESTED_A
				ENDIF
				SKIP_B
			ELSE
				TWO
			ENDIF
			THREE
		`)

		// False branch without ELSE
		readAllLines("if_false_noelse", `
			FIRST
			IF EXPERIENCE_LEVEL < 2
				NEVER
			ENDIF
			LAST
		`)

		// Unclosed IF (EOF)
		readAllLines("if_unclosed", `
			IF EXPERIENCE_LEVEL != 3
				MISSING_ENDIF
		`)
		readAllLines("else_unclosed", `
			IF EXPERIENCE_LEVEL == 3
				OK
			ELSE
				MISSING_ENDIF
		`)
	}

	// Conditional directives are evaluated in the shared token buffer. Reading
	// into a separate destination above only exercises raw tokenization.
	for _, tc := range []struct {
		name, input string
		want        []string
	}{
		{"skip nested else", "IF EXPERIENCE_LEVEL == 3 A ELSE B IF WIZARD C ELSE D ENDIF E ENDIF F", []string{"A", "F"}},
		{"skip nested if", "if EXPERIENCE_LEVEL != 3 A IF WIZARD B ELSE C ENDIF D else E endif F", []string{"E", "F"}},
		{"no else", "IF WIZARD A ENDIF B", []string{"B"}},
		{"missing condition", "IF", nil},
		{"missing true body", "IF EXPERIENCE_LEVEL == 3", nil},
		{"missing else body", "IF WIZARD A ELSE", nil},
		{"unterminated false branch", "IF WIZARD A", nil},
		{"truncated skipped if", "IF WIZARD A IF WIZARD B", nil},
		{"truncated skipped else", "IF EXPERIENCE_LEVEL == 3 A ELSE IF WIZARD B", []string{"A"}},
		{"end at eof", "IF EXPERIENCE_LEVEL == 3 A ENDIF", []string{"A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := openText(tc.input + "\n")
			defer closeFile(f)
			buf := memmap.PtrOff(0x5D4594, 2487264)
			for _, want := range tc.want {
				require.Equal(t, int32(1), g352MapGenReadLine((*FILE)(f), buf))
				require.Equal(t, want, g352GoStr(buf))
			}
			require.Zero(t, g352MapGenReadLine((*FILE)(f), buf))
		})
	}

	// 7. Test nox_xxx_genReadAlgData_51EBB0
	{
		sk0 := g352GoStr(*memmap.PtrPtr(0x587000, 253244))
		sk1 := g352GoStr(*memmap.PtrPtr(0x587000, 253248))
		algDst := newCmem(t, 0x45C)

		f := openText(fmt.Sprintf(`
			midHallLength 7
			hallLengthVariance 3
			midHallWidth 4
			hallWidthVariance 2
			hallLimit 9
			hallBranchRate 55
			hallRoomRate 33
			midRoomSize 12
			roomVariance 6
			irregularRoomRate 25
			mapSize 1500.5
			recursionLimit 80
			seed 123456
			emptyRoomRate 15
			mergeRate 70
			useDoors true
			debug true
			adjacentPortalRate 45
			skeleton %s
			END
		`, sk1))
		r := g352GenReadAlgData((*mapgen.Theme)(algDst.ptr(0)), (*FILE)(f))
		closeFile(f)
		rec32("alg_full", uint32(r))
		recBytes("alg_full_mem", unsafe.Slice((*byte)(algDst.ptr(0)), 80))

		// Test useDoors=false, debug=false, skeleton=sk0, skeleton=unknown
		f2 := openText(fmt.Sprintf(`
			useDoors false
			debug false
			skeleton %s
			END
		`, sk0))
		r2 := g352GenReadAlgData((*mapgen.Theme)(algDst.ptr(0)), (*FILE)(f2))
		closeFile(f2)
		rec32("alg_sk0", uint32(r2))
		recBytes("alg_sk0_mem", unsafe.Slice((*byte)(algDst.ptr(0)), 80))

		f3 := openText("skeleton UNKNOWN_SKEL\nEND\n")
		r3 := g352GenReadAlgData((*mapgen.Theme)(algDst.ptr(0)), (*FILE)(f3))
		closeFile(f3)
		rec32("alg_sk_unk", uint32(r3), algDst.u32(0))

		// Truncated before END and truncated after key
		f4 := openText("midHallLength 11\n")
		rec32("alg_eof1", uint32(g352GenReadAlgData((*mapgen.Theme)(algDst.ptr(0)), (*FILE)(f4))))
		closeFile(f4)

		f5 := openText("midHallLength\n")
		rec32("alg_eof2", uint32(g352GenReadAlgData((*mapgen.Theme)(algDst.ptr(0)), (*FILE)(f5))))
		closeFile(f5)
	}

	// 8. Test nox_xxx_mapGenReadTheme_51E260
	{
		themeDir := filepath.Join(tmpDir, "mapgen")
		require.NoError(t, os.MkdirAll(themeDir, 0o755))
		oldWd, err := os.Getwd()
		require.NoError(t, err)
		require.NoError(t, os.Chdir(tmpDir))
		defer func() { _ = os.Chdir(oldWd) }()

		writeEncTheme := func(name, content string) {
			raw := []byte(content)
			for len(raw)%crypt.Block != 0 {
				raw = append(raw, '\n')
			}
			require.NoError(t, crypt.Encode(raw, 1))
			require.NoError(t, os.WriteFile(filepath.Join(themeDir, name+".thm"), raw, 0o644))
		}

		thmBuf := newCmem(t, 0x45C)
		hashTheme := func(tag string, ret int32) {
			// Zero a1[19] (offset 76) because it is initialized with time(0).
			ts := thmBuf.u32(76)
			require.NotZero(t, ts)
			thmBuf.set32(76, 0)
			rec32(tag, uint32(ret))
			recBytes(tag+"_mem", unsafe.Slice((*byte)(thmBuf.ptr(0)), 0x45C))
		}

		// Missing theme -> returns 0, defaults initialized
		hashTheme("thm_missing", g352MapGenReadTheme((*mapgen.Theme)(thmBuf.ptr(0)), "does_not_exist"))

		// Theme with ALGORITHM_DATA + AMBIENT_LIGHT (no decors -> CheckSettings fails -> returns 0)
		writeEncTheme("basic", `
			ALGORITHM_DATA
				midHallLength 6
				mapSize 1800.25
				seed 777
			END
			AMBIENT_LIGHT 10 20 30
		`)
		rBasic := g352MapGenReadTheme((*mapgen.Theme)(thmBuf.ptr(0)), "basic")
		// Note: seed 777 overwrote a1[19] so it's deterministic!
		rec32("thm_basic", uint32(rBasic), thmBuf.u32(4), thmBuf.u32(64), thmBuf.u32(76), thmBuf.u32(134*4), thmBuf.u32(135*4), thmBuf.u32(136*4))
		require.Equal(t, uint32(math.Float32bits(1800.25)), thmBuf.u32(64))

		// Theme with unknown section -> returns 0
		writeEncTheme("badsec", "UNKNOWN_SECTION\n")
		hashTheme("thm_badsec", g352MapGenReadTheme((*mapgen.Theme)(thmBuf.ptr(0)), "badsec"))

		// Theme with truncated AMBIENT_LIGHT -> returns 0
		writeEncTheme("badamb", "AMBIENT_LIGHT 10 20\n")
		hashTheme("thm_badamb", g352MapGenReadTheme((*mapgen.Theme)(thmBuf.ptr(0)), "badamb"))

		for _, input := range []string{"AMBIENT_LIGHT", "AMBIENT_LIGHT 10", "EXIT UNKNOWN END"} {
			writeEncTheme("partial", input+"\n")
			require.Zero(t, g352MapGenReadTheme((*mapgen.Theme)(thmBuf.ptr(0)), "partial"), input)
		}

		oldTmpl := g353GetTmplPtr()
		defer g353SetTmplPtr(oldTmpl)
		object := g352GoStr(*memmap.PtrPtr(0x587000, 253216))
		group := g352GoStr(*memmap.PtrPtr(0x587000, 253220))
		writeEncTheme("complete", fmt.Sprintf(`
			EXIT LINKDATA NextMap END
			PREFAB MUST_OCCUR AREAMAP Annex END
			SPELL_SET END
			ARMOR_SET END
			WEAPON_SET END
			DECOR TEMPLATE Base DECOR_SET 6 9 %[1]s Lamp 1 2 END END
			DECOR ROOM Vault
				FREQUENCY UNCOMMON
				DECOR_SET 2 5
					%[1]s Chest 1 3
					CONTAINS 20 %[1]s Gold OR * %[1]s Gem OR * %[1]s Key END
					%[2]s Guards DENSITY 0.25 * * FOREACH Guard CONTAINS 35 END
				END
				COPY Base
			END
			DECOR HALL Passage FREQUENCY VERY_RARE END
			DECOR BACKDROP Sky FREQUENCY HARDLY_EVER END
		`, object, group))
		ret := g352MapGenReadTheme((*mapgen.Theme)(thmBuf.ptr(0)), "complete")
		require.Equal(t, int32(1), ret, "last token %q, rooms %d, halls %d, backdrops %d", g352GoStr(memmap.PtrOff(0x5D4594, 2487264)), thmBuf.u32(92), thmBuf.u32(124), thmBuf.u32(188))
		require.Equal(t, "NextMap", g352GoStr(thmBuf.ptr(476)))
		for off, freq := range map[int]uint32{88: 500, 120: 10, 184: 1} {
			require.Equal(t, uint32(1), thmBuf.u32(off+4))
			defer ctestFree(ldPtr(thmBuf.ptr(0), off))
			for i := 0; i < 6; i++ {
				require.Equal(t, freq, thmBuf.u32(off+8+4*i))
			}
		}

		// Sets append in file order, while items prepend within each set.
		room := ldPtr(thmBuf.ptr(0), 88)
		require.Equal(t, uint32(2), ldU32(room, 96))
		first := ldPtr(room, 92)
		require.NotNil(t, first)
		defer ctestFree(first)
		require.Equal(t, uint32(2), ldU32(first, 0))
		require.Equal(t, uint32(5), ldU32(first, 4))
		require.Equal(t, uint32(2), ldU32(first, 12))
		second := ldPtr(first, 20)
		require.NotNil(t, second)
		defer ctestFree(second)
		require.Equal(t, uint32(6), ldU32(second, 0))
		require.Equal(t, uint32(9), ldU32(second, 4))
		require.Nil(t, ldPtr(second, 20))
		prefab := mapGen354Node(t, ldPtr(thmBuf.ptr(0), 80))
		require.Equal(t, "Annex", g352GoStr(prefab))
		require.Equal(t, uint32(1), ldU32(prefab, 72))
		base := mapGen354Node(t, ldPtr(thmBuf.ptr(0), 152))
		original := mapGen354Node(t, ldPtr(base, 92))
		lamp := mapGen354Node(t, ldPtr(original, 8))
		require.Equal(t, "Lamp", g352GoStr(unsafe.Add(lamp, 4)))
		require.True(t, original != second)
		require.Equal(t, lamp, ldPtr(second, 8))
		require.Equal(t, uint32(1), ldU32(second, 16))

		guards := ldPtr(first, 8)
		require.NotNil(t, guards)
		defer ctestFree(guards)
		each := mapGen354Node(t, ldPtr(guards, 84))
		loot := mapGen354Node(t, ldPtr(each, 4))
		require.Equal(t, uint32(35), ldU32(loot, 0))
		require.Equal(t, "Guards", g352GoStr(unsafe.Add(guards, 4)))
		require.Equal(t, uint32(1), ldU32(guards, 64))
		require.Zero(t, ldU32(guards, 68))
		require.Equal(t, uint32(999999), ldU32(guards, 72))
		require.Equal(t, math.Float32bits(0.25), ldU32(guards, 76))
		chest := ldPtr(guards, 88)
		require.NotNil(t, chest)
		defer ctestFree(chest)
		require.Equal(t, "Chest", g352GoStr(unsafe.Add(chest, 4)))
		require.Zero(t, ldU32(chest, 64))
		require.Equal(t, uint32(1), ldU32(chest, 68))
		require.Equal(t, uint32(3), ldU32(chest, 72))
		require.Nil(t, ldPtr(chest, 88))

		// Legacy wildcard chances use remaining / wildcards + 1.
		alt := ldPtr(chest, 80)
		for i, name := range []string{"Gold", "Gem", "Key"} {
			require.NotNil(t, alt)
			defer ctestFree(alt)
			require.Equal(t, []uint32{20, 41, 41}[i], ldU32(alt, 0))
			require.Equal(t, uint32(1), ldU32(alt, 2052))
			require.Equal(t, name, g352GoStr(unsafe.Add(alt, 8)))
			alt = ldPtr(alt, 2056)
		}
		require.Nil(t, alt)
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	require.Equal(t, "3a5a40575812727018274566fc9c1e40a75900ce", got)
}
