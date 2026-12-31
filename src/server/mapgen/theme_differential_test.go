package mapgen

import (
	"fmt"
	"strings"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestDifferentialThemeDirectivesConditionsAndOperators(t *testing.T) {
	initThemeMemmap(t)
	h := newDiffHost()
	g := New(h)

	// SpellIDByName
	h.spellIDs["SPELL_HEAL"] = 17
	if g.SpellIDByName("heal") != 17 {
		t.Fatal("SpellIDByName mismatch")
	}

	// SkipLine: normal newline increments ThemeLineNum; EOF returns -1
	h.binFiles["s1"] = []byte("hello\nworld")
	f := h.BinfileOpen("s1", 0)
	*g.s.ThemeLineNum = 0
	if g.SkipLine(f) != 0 || *g.s.ThemeLineNum != 1 {
		t.Fatalf("SkipLine newline failed: line=%d", *g.s.ThemeLineNum)
	}
	if g.SkipLine(f) != -1 {
		t.Fatal("SkipLine EOF should return -1")
	}

	// Helper to read all surviving tokens via ReadLine from a snippet
	readAll := func(src string) ([]string, bool) {
		h.binFiles["snippet"] = []byte(src)
		fh := h.BinfileOpen("snippet", 0)
		var out []string
		for g.ReadLine(fh, &g.s.ThemeWordBuf[0]) != 0 {
			out = append(out, cStrFromSlice(g.s.ThemeWordBuf[:]))
		}
		return out, true
	}

	// Comments + IF/ELSE/ENDIF + nested IF in both SkipToEndif and SkipToElseOrEndif
	h.playerClasses = []byte{0, 1, 2} // Warrior, Wizard, Conjurer
	h.playerCount = 3
	src := `
# comment line
IF WARRIOR
	A
ELSE
	IF WIZARD
		NESTED_SKIP
	ENDIF
	B
ENDIF
IF CONJURER
	C
ENDIF
IF WIZARD
	D
ENDIF
`
	toks, _ := readAll(src)
	if strings.Join(toks, ",") != "A,C,D" {
		t.Fatalf("directive tokens = %v, want A,C,D", toks)
	}

	// False IF -> SkipToElseOrEndif with nested IF -> ELSE branch executed -> ENDIF
	h.playerClasses = nil // no classes
	srcFalse := `
IF WIZARD
	IF WARRIOR
		INNER
	ENDIF
	SKIPPED
ELSE
	TAKEN
ENDIF
IF CONJURER
	SKIP2
ENDIF
AFTER
`
	toks, _ = readAll(srcFalse)
	if strings.Join(toks, ",") != "TAKEN,AFTER" {
		t.Fatalf("false directive tokens = %v, want TAKEN,AFTER", toks)
	}

	// EXPERIENCE_LEVEL and NUMPLAYERS with all 4 compare ops (<, >, ==, !=) and % roll
	h.playerCount = 3
	h.randSeq = []int{0} // 1 <= 50 -> true
	h.randIdx = 0
	srcConds := `
IF EXPERIENCE_LEVEL < 5 T1 ENDIF
IF EXPERIENCE_LEVEL > 1 T2 ENDIF
IF EXPERIENCE_LEVEL == 3 T3 ENDIF
IF EXPERIENCE_LEVEL != 4 T4 ENDIF
IF NUMPLAYERS < 5 N1 ENDIF
IF NUMPLAYERS > 1 N2 ENDIF
IF NUMPLAYERS == 3 N3 ENDIF
IF NUMPLAYERS != 4 N4 ENDIF
IF 50% P1 ENDIF
`
	toks, _ = readAll(srcConds)
	if strings.Join(toks, ",") != "T1,T2,T3,T4,N1,N2,N3,N4,P1" {
		t.Fatalf("condition tokens = %v", toks)
	}
	h.randSeq = nil

	// Error / EOF paths in EvalDirective, SkipToEndif, SkipToElseOrEndif, EvalCondition, ReadCompareOp
	eofCases := []string{
		"IF",                           // EOF in EvalCondition
		"IF UNKNOWN_COND",              // unknown condition
		"IF EXPERIENCE_LEVEL BADOP 3",  // bad compare op
		"IF EXPERIENCE_LEVEL <",        // EOF after compare op
		"IF EXPERIENCE_LEVEL",          // EOF in ReadCompareOp
		"IF NUMPLAYERS BADOP 3",        // bad compare op
		"IF NUMPLAYERS ==",             // EOF after compare op
		"IF WARRIOR",                   // true IF followed by EOF
		"IF WIZARD X",                  // false IF -> SkipToElseOrEndif EOF
		"IF WIZARD IF WARRIOR X",       // false IF -> nested SkipToEndif EOF
		"IF WIZARD ELSE",               // false IF -> ELSE followed by EOF
		"IF WARRIOR X ELSE",            // true IF -> ELSE -> SkipToEndif EOF
		"IF WARRIOR X ELSE IF WIZARD",  // true IF -> ELSE -> nested SkipToEndif EOF
		"IF WARRIOR X ELSE Y ENDIF",    // ELSE -> ENDIF followed by EOF
		"ENDIF",                        // bare ENDIF followed by EOF
	}
	h.playerClasses = []byte{0} // Warrior true, Wizard false
	for i, c := range eofCases {
		h.binFiles["eof"] = []byte(c)
		fh := h.BinfileOpen("eof", 0)
		// Drain until 0; just verify termination and coverage of all error returns
		for g.ReadLine(fh, &g.s.ThemeWordBuf[0]) != 0 {
		}
		_ = i
	}
}

func TestDifferentialThemeFullReadAndAllSubReaders(t *testing.T) {
	initThemeMemmap(t)
	h := newDiffHost()
	g := New(h)

	// Collect real table keywords from memmap
	skeleton0, _ := themeTableString(253244, 0)
	wfSub0, _ := themeTableString(253200, 0)
	occur0, _ := themeTableString(253144, 0)
	var kinds [6]string
	for i := range kinds {
		kinds[i], _ = themeTableString(253216, i)
	}

	h.spellIDs["SPELL_FIREBALL"] = 10
	h.spellIDs["SPELL_LIGHTNING"] = 11

	// Build a comprehensive valid theme covering EVERY ReadTheme section and directive!
	fullTheme := fmt.Sprintf(`
ALGORITHM_DATA
	midHallLength 5
	hallLengthVariance 2
	midHallWidth 3
	hallWidthVariance 1
	hallLimit 3
	hallBranchRate 40
	hallRoomRate 20
	midRoomSize 8
	roomVariance 2
	irregularRoomRate 15
	mapSize 1000
	recursionLimit 10
	seed 42
	emptyRoomRate 5
	mergeRate 80
	useDoors true
	useDoors false
	debug true
	debug false
	adjacentPortalRate 50
	skeleton %s
	skeleton UnknownSkel
END
AMBIENT_LIGHT 10 20 30
EXIT
	OBJECT ExitN NORTH
	OBJECT ExitS SOUTH
	OBJECT ExitE EAST
	OBJECT ExitW WEST
	LINKDATA nextmap.map
END
SPELL_SET
	Fireball
	NotASpell
	Lightning
END
WEAPON_SET
	WEAPON TEMPLATE
		EFFECTIVENESS
			ModA
			ModB
			ModC
		END
		MATERIAL
			Mat1
		END
		PRIMARY_ENCHANTMENT
			Ench1
		END
		SECONDARY_ENCHANTMENT
			Sec1
		END
	END
	WEAPON Longsword Sword1
		QUALITY
			-ModA
			-ModC
			-MissingMod
			ModB
			ModD
		END
	END
	WEAPON Axe Axe2
		MATERIAL
			Mat2
		END
	END
	WEAPON Dagger Dagger3
		MATERIAL
			Mat3
		END
	END
END
ARMOR_SET
	ARMOR Breastplate Plate1
		MATERIAL
			Steel
		END
	END
END
PREFAB
	MUST_OCCUR
	AREAMAP Prefab1
	FOREACH Chest CONTAINS
		50 %s Gold
		OR
		* %s * %s *
	END
	AREAMAP Prefab2
END
DECOR TEMPLATE BaseTmpl
	WALL_FLOOR WallA FloorA
	%s SubWall1 SubFloor1
	%s SubWall2 SubFloor2
	%s SubWall3 SubFloor3
	DECOR_SET 1 2
		%s Imp DENSITY 0.5 1 *
		CONTAINS
			100 %s Gold
		END
		CONTAINS
			50 %s Gold
			OR
			* %s *
		END
		%s RoomPrefab 1 2
		FOREACH Chest CONTAINS
			100 %s Gold
		END
		%s
		%s *
		%s *
		%s *
	END
END
DECOR ROOM Room1
	WALL_FLOOR WallR FloorR
	OCCUR_CONSTRAINT %s
	OCCUR_CONSTRAINT NONE
	OCCUR_LIMIT 3
	MUST_OCCUR
	FREQUENCY COMMON
	FREQUENCY UNCOMMON
	FREQUENCY RARE
	FREQUENCY VERY_RARE
	FREQUENCY HARDLY_EVER
	DOOR WoodDoor
	DOUBLE_DOOR DoubleWoodDoor
	ROOM_SIZE_CONSTRAINT 4 20
	ROOM_SIZE_CONSTRAINT 4 *
	COPY BaseTmpl
	DECOR_SET 1 1
		%s Imp 1 2
	END
END
DECOR ROOM RoomCopySameKind
	COPY Room1
	OCCUR_CONSTRAINT NONE
	FREQUENCY COMMON
END
DECOR HALL Hall1
	WALL_FLOOR WallH FloorH
	OCCUR_CONSTRAINT NONE
	FREQUENCY COMMON
END
DECOR BACKDROP Back1
	WALL_FLOOR WallB FloorB
	OCCUR_CONSTRAINT NONE
	FREQUENCY COMMON
END
`,
		skeleton0,
		kinds[0], kinds[3], kinds[5],
		wfSub0, wfSub0, wfSub0,
		kinds[0], kinds[0], kinds[0], kinds[4],
		kinds[1], kinds[0],
		kinds[2], kinds[3], kinds[4], kinds[5],
		occur0+"+"+occur0,
		kinds[0],
	)

	h.binFiles["mapgen/full.thm"] = []byte(fullTheme)
	var th Theme
	if g.ReadTheme(&th, "full") != 1 {
		t.Fatal("ReadTheme(full) failed")
	}
	if th.AmbientLight != [3]uint32{10, 20, 30} || th.ExitCount != 4 || th.SpellCount != 2 || th.PrefabsCount != 2 {
		t.Fatalf("unexpected parsed theme stats: amb=%v exits=%d spells=%d prefabs=%d",
			th.AmbientLight, th.ExitCount, th.SpellCount, th.PrefabsCount)
	}
	g.FreeTheme(&th)

	// ReadTheme failure cases: missing file, crypt fail, ambient EOF at 1/2/3, unknown top-level, sub-reader fail, CheckDecorSettings fail
	if g.ReadTheme(&th, "missing") != 0 {
		t.Fatal("missing theme should return 0")
	}
	h.binFiles["mapgen/cryptfail.thm"] = []byte("END")
	h.binCryptFail = true
	if g.ReadTheme(&th, "cryptfail") != 0 {
		t.Fatal("crypt fail should return 0")
	}
	h.binCryptFail = false

	badThemes := []string{
		"AMBIENT_LIGHT",
		"AMBIENT_LIGHT 1",
		"AMBIENT_LIGHT 1 2",
		"UNKNOWN_TOP_LEVEL",
		"EXIT BAD_KEY",
		// Valid syntax, but missing hall decor so CheckDecorSettings fails!
		"DECOR ROOM OnlyRoom WALL_FLOOR W F OCCUR_CONSTRAINT NONE FREQUENCY COMMON END",
	}
	for i, src := range badThemes {
		name := fmt.Sprintf("bad%d", i)
		h.binFiles["mapgen/"+name+".thm"] = []byte(src)
		if g.ReadTheme(&th, name) != 0 {
			t.Fatalf("badTheme[%d] should return 0", i)
		}
	}
}

func TestDifferentialThemeErrorAndOOMPaths(t *testing.T) {
	initThemeMemmap(t)
	h := newDiffHost()
	g := New(h)

	wfSub0, _ := themeTableString(253200, 0)
	occur0, _ := themeTableString(253144, 0)
	objKw, _ := themeTableString(253216, 0)
	prefabKw, _ := themeTableString(253216, 1)

	open := func(src string) FileHandle {
		h.binFiles["t"] = []byte(src)
		return h.BinfileOpen("t", 0)
	}

	// ReadAlgData EOF
	var th Theme
	if g.ReadAlgData(&th, open("midHallLength")) != 0 || g.ReadAlgData(&th, open("")) != 0 {
		t.Fatal("ReadAlgData EOF should return 0")
	}

	// ReadSpellSet EOF and >= 137 cap
	if g.ReadSpellSet(&th, open("")) != 0 {
		t.Fatal("ReadSpellSet EOF should return 0")
	}
	th.SpellCount = 137
	if g.ReadSpellSet(&th, open("Fireball")) != 1 {
		t.Fatal("ReadSpellSet at 137 cap should break and return 1")
	}

	// readItemSet & ReadItemSetModifiers errors & OOMs
	itemErrs := []string{
		"",                                    // EOF in loop
		"WEAPON",                              // EOF before ObjType
		"WEAPON Sword",                        // EOF before Name
		"WEAPON Sword S1",                     // EOF in ReadItemSetModifiers
		"WEAPON Sword S1 BAD_MOD_SECTION END", // unknown modifier section
		"WEAPON Sword S1 MATERIAL",            // EOF inside modifier list
	}
	for i, s := range itemErrs {
		if g.ReadWeaponSet(&th, open(s)) != 0 {
			t.Fatalf("ReadWeaponSet err[%d] should fail", i)
		}
	}
	// OOM allocating ItemSet
	h.allocCount, h.failAllocAt = 0, 1
	if g.ReadWeaponSet(&th, open("WEAPON Sword S1 END END")) != 0 {
		t.Fatal("ReadWeaponSet OOM should fail")
	}
	// OOM allocating modifier list inside ReadItemSetModifiers
	h.allocCount, h.failAllocAt = 0, 2
	if g.ReadWeaponSet(&th, open("WEAPON Sword S1 MATERIAL Steel END END END")) != 0 {
		t.Fatal("ReadItemSetModifiers OOM should fail")
	}
	h.failAllocAt = 0
	// Remove middle element in template subtraction (exercises m < n-1 loop with >= 3 elements)
	if g.ReadWeaponSet(&th, open(`
		WEAPON TEMPLATE
			MATERIAL M1 M2 M3 M4 END
		END
		WEAPON Sword S1
			MATERIAL -M2 END
		END
	END`)) != 1 {
		t.Fatal("template middle removal failed")
	}

	// ReadExit error paths
	for i, s := range []string{"", "BAD", "LINKDATA", "OBJECT", "OBJECT Ex"} {
		if g.ReadExit(&th, open(s)) != 0 {
			t.Fatalf("ReadExit err[%d] should fail", i)
		}
	}

	// ReadDecor error & OOM paths
	decorErrs := []string{
		"",                                       // EOF before kind
		"ROOM",                                   // EOF before name
		"INVALID_KIND D1 END",                    // bad kind
		"ROOM D1",                                // EOF before END
		"ROOM D1 WALL_FLOOR",                     // EOF in ReadDecorWallFloor (wall)
		"ROOM D1 WALL_FLOOR W",                   // EOF in ReadDecorWallFloor (floor)
		"ROOM D1 OCCUR_CONSTRAINT",               // EOF in ReadDecorOccurConstraint
		"ROOM D1 OCCUR_CONSTRAINT ++BAD++ END",   // unknown occur constraint + leading ++
		"ROOM D1 OCCUR_LIMIT",                    // EOF in ReadDecorOccurLimit
		"ROOM D1 FREQUENCY",                      // EOF in ReadDecorFrequency
		"ROOM D1 DOOR",                           // EOF in ReadDecorDoor
		"ROOM D1 DOUBLE_DOOR",                    // EOF in ReadDecorDoubleDoor
		"ROOM D1 ROOM_SIZE_CONSTRAINT",           // EOF in bounds (lo)
		"ROOM D1 ROOM_SIZE_CONSTRAINT 4",         // EOF in bounds (hi)
		"ROOM D1 COPY",                           // EOF in ReadDecorCopy
		"ROOM D1 COPY NonExistent END",           // COPY target not found
		"ROOM D1 DECOR_SET",                      // EOF in ReadDecorSet (lo)
		"ROOM D1 DECOR_SET 1",                    // EOF in ReadDecorSet (hi)
		"ROOM D1 DECOR_SET 1 2",                  // EOF in decorItems
		"ROOM D1 " + wfSub0 + " W F END",         // sub-item with curWF == nil
		"ROOM D1 WALL_FLOOR W F " + wfSub0,       // EOF in ReadWallFloorItem (wall)
		"ROOM D1 WALL_FLOOR W F " + wfSub0 + " W", // EOF in ReadWallFloorItem (floor)
		"ROOM D1 UNKNOWN_DIRECTIVE END",          // unknown directive
	}
	for i, s := range decorErrs {
		if g.ReadDecor(&th, open(s)) != 0 {
			t.Fatalf("ReadDecor err[%d] (%q) should fail", i, s)
		}
	}
	// Trailing '+' in OCCUR_CONSTRAINT (exercises pos >= len || buf[pos]==0 break)
	var dOcc Decor
	if g.ReadDecorOccurConstraint(&dOcc, open(occur0+"+")) != 1 {
		t.Fatal("OCCUR_CONSTRAINT trailing + should succeed")
	}

	// ReadDecor OOMs: Decor alloc, WallFloor alloc, WallFloorItem alloc, DecorSet alloc, DecorItem alloc
	h.allocCount, h.failAllocAt = 0, 1
	if g.ReadDecor(&th, open("ROOM D1 END")) != 0 {
		t.Fatal("ReadDecor OOM should fail")
	}
	h.allocCount, h.failAllocAt = 0, 2
	if g.ReadDecor(&th, open("ROOM D1 WALL_FLOOR W F END")) != 0 {
		t.Fatal("ReadDecorWallFloor OOM should fail")
	}
	h.allocCount, h.failAllocAt = 0, 3
	if g.ReadDecor(&th, open("ROOM D1 WALL_FLOOR W F "+wfSub0+" W2 F2 END")) != 0 {
		t.Fatal("ReadWallFloorItem OOM should fail")
	}
	h.allocCount, h.failAllocAt = 0, 2
	if g.ReadDecor(&th, open("ROOM D1 DECOR_SET 1 2 END END")) != 0 {
		t.Fatal("ReadDecorSet OOM should fail")
	}
	h.allocCount, h.failAllocAt = 0, 3
	if g.ReadDecor(&th, open("ROOM D1 DECOR_SET 1 2 "+objKw+" Imp 1 1 END END")) != 0 {
		t.Fatal("DecorItem OOM should fail")
	}
	h.failAllocAt = 0

	// ReadDecorCopy OOMs (WallFloor copy & DecorSet copy) + copying onto existing DecorSets
	var thCopy Theme
	if g.ReadDecor(&thCopy, open("TEMPLATE Src WALL_FLOOR W F DECOR_SET 1 1 "+objKw+" Imp 1 1 END END")) != 1 {
		t.Fatal("setup Src decor failed")
	}
	// OOM on WallFloor node copy (alloc 1 is Decor, alloc 2 is WallFloor copy)
	h.allocCount, h.failAllocAt = 0, 2
	if g.ReadDecor(&thCopy, open("ROOM C1 COPY Src END")) != 0 {
		t.Fatal("ReadDecorCopy WallFloor OOM should fail")
	}
	// OOM on DecorSet node copy (alloc 1 Decor, alloc 2 WallFloor, alloc 3 DecorSet copy)
	h.allocCount, h.failAllocAt = 0, 3
	if g.ReadDecor(&thCopy, open("ROOM C2 COPY Src END")) != 0 {
		t.Fatal("ReadDecorCopy DecorSet OOM should fail")
	}
	h.failAllocAt = 0
	// Copy onto BACKDROP (d.Kind == 3 -> skips d.Kind <= 2 branch, falls back to TEMPLATE) with pre-existing DecorSet
	if g.ReadDecor(&thCopy, open("BACKDROP B1 DECOR_SET 1 1 "+objKw+" A 1 1 END COPY Src END")) != 1 {
		t.Fatal("BACKDROP COPY Src onto existing DecorSet failed")
	}

	// ReadDecor with memmap 253200 entry 0 temporarily nil -> hits !ok return 0
	orig253200 := *memmap.PtrPtr(0x587000, 253200)
	*memmap.PtrPtr(0x587000, 253200) = nil
	if g.ReadDecor(&th, open("ROOM D1 WALL_FLOOR W F "+wfSub0+" W2 F2 END")) != 0 {
		*memmap.PtrPtr(0x587000, 253200) = orig253200
		t.Fatal("expected fail when 253200[0] is nil")
	}
	*memmap.PtrPtr(0x587000, 253200) = orig253200

	// ReadContains: >31 entries cap, invalid kind, EOF before entry name, EOF in loop, OOM
	var manyEntries strings.Builder
	manyEntries.WriteString("100 ")
	for i := 0; i < 34; i++ {
		manyEntries.WriteString(objKw + " Gold ")
	}
	manyEntries.WriteString("END")
	if c := g.ReadContains(open(manyEntries.String())); c == nil || c.Cnt != 31 {
		t.Fatalf("ReadContains cap failed: %+v", c)
	}
	for i, s := range []string{"100 BADKIND END", "100 " + objKw, "100"} {
		if g.ReadContains(open(s)) != nil {
			t.Fatalf("ReadContains err[%d] should return nil", i)
		}
	}
	h.allocCount, h.failAllocAt = 0, 1
	if g.ReadContains(open("100 END")) != nil {
		t.Fatal("ReadContains OOM should return nil")
	}
	h.failAllocAt = 0

	// ReadForEach error & OOM paths
	for i, s := range []string{"", "Chest", "Chest NOTCONTAINS", "Chest CONTAINS 100 BADKIND END"} {
		if g.ReadForEach(open(s)) != nil {
			t.Fatalf("ReadForEach err[%d] should return nil", i)
		}
	}
	h.allocCount, h.failAllocAt = 0, 1
	if g.ReadForEach(open("Chest CONTAINS 100 END")) != nil {
		t.Fatal("ReadForEach OOM should return nil")
	}
	h.failAllocAt = 0

	// ReadDecorSet / decorItems error paths (including cleanup of items with Contains and ForEach!)
	decorSetErrs := []string{
		"1 2 FOREACH Chest CONTAINS 100 END END",                                                  // FOREACH with no item
		"1 2 " + prefabKw + " P1 1 1 FOREACH BAD END",                                             // FOREACH fails
		"1 2 CONTAINS 100 END END",                                                                // CONTAINS with no item
		"1 2 " + objKw + " Imp 1 1 CONTAINS 100 BAD END",                                         // CONTAINS fails
		"1 2 UNKNOWN_ITEM END",                                                                    // unknown kind
		"1 2 " + objKw,                                                                            // EOF before name
		"1 2 " + objKw + " Imp",                                                                   // EOF before count/DENSITY
		"1 2 " + objKw + " Imp DENSITY",                                                           // EOF before density float
		"1 2 " + objKw + " Imp DENSITY 0.5",                                                       // EOF in bounds
		"1 2 " + objKw + " Imp 1",                                                                 // EOF before max
		// Valid items with Contains + ForEach followed by invalid token to trigger full cleanup loop!
		"1 2 " + objKw + " Imp 1 1 CONTAINS 100 " + objKw + " Gold END " + prefabKw + " P1 1 1 FOREACH Chest CONTAINS 100 " + objKw + " Gold END BAD_TOKEN END",
	}
	var dSet Decor
	for i, s := range decorSetErrs {
		if g.ReadDecorSet(&dSet, open(s)) != 0 {
			t.Fatalf("ReadDecorSet err[%d] should fail", i)
		}
	}

	// ReadPrefab & ReadPrefabAreaMap errors & OOMs
	for i, s := range []string{"", "AREAMAP", "FOREACH Chest CONTAINS 100 END END", "AREAMAP P1 FOREACH BAD END"} {
		if g.ReadPrefab(&th, open(s)) != 0 {
			t.Fatalf("ReadPrefab err[%d] should fail", i)
		}
	}
	h.allocCount, h.failAllocAt = 0, 1
	if g.ReadPrefab(&th, open("AREAMAP P1 END")) != 0 {
		t.Fatal("ReadPrefabAreaMap OOM should fail")
	}
	h.failAllocAt = 0
}
