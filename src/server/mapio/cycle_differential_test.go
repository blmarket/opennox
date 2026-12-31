package mapio

import (
	"fmt"
	"testing"
	"unsafe"
)

func TestDifferentialLoadMapCycle(t *testing.T) {
	t.Run("missing_file_clears_fallback_flag", func(t *testing.T) {
		h := newDiffHost()
		h.fsRoot = "C:\\nox"
		h.cycleFallbackFlag = 1
		h.cycleCounts[1] = 5
		m := New(h)
		m.LoadMapCycle()
		if h.cycleFallbackFlag != 0 {
			t.Fatalf("expected fallback flag 0, got %d", h.cycleFallbackFlag)
		}
		if h.cycleCounts[1] != 0 {
			t.Fatalf("expected counts cleared, got %d", h.cycleCounts[1])
		}
		if got := goStringSlice(h.cyclePathBuf[:]); got != "C:\\nox\\mapcycle.txt" {
			t.Fatalf("path = %q", got)
		}
	})

	t.Run("first_line_map_entry_and_subsequent_sections", func(t *testing.T) {
		h := newDiffHost()
		h.fsRoot = "root"
		h.cycleHeaderKinds["[ARENA]"] = 2
		h.cycleHeaderKinds["[CTF]"] = 3
		h.cycleKindFlags[1] = 0x01
		h.cycleKindFlags[2] = 0x02
		h.cycleKindFlags[3] = 0x04
		h.mapTypeInfoFlags = 0x03 // matches kind 1 and 2, NOT kind 3
		h.validMapFiles["arena1"] = true
		h.validMapFiles["arena2"] = true
		h.validMapFiles["ctf1"] = true
		h.validMapFiles[""] = false

		lines := []string{
			"firstmap.map", // first line is not a header => goes to kind=1 unconditionally
			"[ARENA]",      // switches kind to 2
			"arena1.map",   // valid file, matching flag => added to kind 2
			"   ",          // empty after trim => skipped
			"...",          // empty tokens => mapName == "" => CheckMapFile("") false
			"missing.map",  // CheckMapFile false => skipped
			"\x00FAIL",     // FSGets returns false inside loop
			"[CTF]",        // switches kind to 3
			"ctf1.map",     // CheckMapFile true, but flag 0x04 not in 0x03 => skipped
			"[ARENA]",      // back to kind 2
			"arena2.map",   // added to kind 2
		}
		h.fsFiles["root\\mapcycle.txt"] = &memFile{lines: lines}
		m := New(h)
		m.LoadMapCycle()

		if h.cycleCounts[1] != 1 || goStringSlice(h.cycleEntries[1][0][:]) != "firstmap.map" {
			t.Fatalf("kind 1 = %d (%q)", h.cycleCounts[1], goStringSlice(h.cycleEntries[1][0][:]))
		}
		if h.cycleCounts[2] != 2 || goStringSlice(h.cycleEntries[2][0][:]) != "arena1.map" || goStringSlice(h.cycleEntries[2][1][:]) != "arena2.map" {
			t.Fatalf("kind 2 = %d (%q, %q)", h.cycleCounts[2], goStringSlice(h.cycleEntries[2][0][:]), goStringSlice(h.cycleEntries[2][1][:]))
		}
		if h.cycleCounts[3] != 0 {
			t.Fatalf("kind 3 = %d, want 0", h.cycleCounts[3])
		}
		if !h.fsFiles["root\\mapcycle.txt"].closed {
			t.Fatal("expected file closed")
		}
	})

	t.Run("first_line_header_and_cap_25", func(t *testing.T) {
		h := newDiffHost()
		h.fsRoot = "r"
		h.cycleHeaderKinds["[KOTH]"] = 4
		h.cycleKindFlags[4] = 0x10
		h.mapTypeInfoFlags = 0x10
		lines := []string{"[KOTH]"}
		for i := 0; i < 27; i++ {
			name := fmt.Sprintf("m%02d", i)
			h.validMapFiles[name] = true
			lines = append(lines, name+".map")
		}
		h.fsFiles["r\\mapcycle.txt"] = &memFile{lines: lines}
		m := New(h)
		m.LoadMapCycle()
		if h.cycleCounts[4] != 25 {
			t.Fatalf("expected cap at 25, got %d", h.cycleCounts[4])
		}
	})
}

func TestDifferentialGetNextCycleMapName(t *testing.T) {
	h := newDiffHost()
	h.cycleFlagKind = 2
	m := New(h)

	if got := m.GetNextCycleMapName(); got != nil {
		t.Fatalf("empty cycle = %p, want nil", got)
	}
	h.cycleCounts[2] = 2
	copyZeroSlice(h.cycleEntries[2][0][:], "alpha.map")
	copyZeroSlice(h.cycleEntries[2][1][:], "beta.map")

	if got := goStringPtr(m.GetNextCycleMapName()); got != "alpha.map" || h.cycleIndices[2] != 1 {
		t.Fatalf("step 0: %q idx=%d", got, h.cycleIndices[2])
	}
	if got := goStringPtr(m.GetNextCycleMapName()); got != "beta.map" || h.cycleIndices[2] != 0 {
		t.Fatalf("step 1: %q idx=%d", got, h.cycleIndices[2])
	}
	h.cycleIndices[2] = 99
	if got := goStringPtr(m.GetNextCycleMapName()); got != "alpha.map" || h.cycleIndices[2] != 1 {
		t.Fatalf("oob reset: %q idx=%d", got, h.cycleIndices[2])
	}
}

func TestDifferentialSelectFirstQuestMaps(t *testing.T) {
	h := newDiffHost()
	p1, p2, p3, p4 := new(int), new(int), new(int), new(int)
	h.mapListFlags[unsafe.Pointer(p1)] = 0x1000
	h.mapListFlags[unsafe.Pointer(p2)] = 0x0000 // wrong flag
	h.mapListFlags[unsafe.Pointer(p3)] = 0x1000
	h.mapListFlags[unsafe.Pointer(p4)] = 0x1000
	h.mapListEntries = []MapListEntry{
		{Ptr: unsafe.Pointer(p1), Field6: 1, Name: "quest01"},
		{Ptr: unsafe.Pointer(p2), Field6: 1, Name: "noflag"},
		{Ptr: unsafe.Pointer(p3), Field6: 0, Name: "zeroField6"},
		{Ptr: unsafe.Pointer(p4), Field6: 2, Name: "QUEST02"},
	}
	m := New(h)
	got := m.SelectFirstQuestMaps()
	if got != 2 || h.questCount != 2 {
		t.Fatalf("SelectFirstQuestMaps = %d (count=%d), want 2", got, h.questCount)
	}
	if goStringSlice(h.questChoices[0].Name[:]) != "quest01.map" || goStringSlice(h.questChoices[1].Name[:]) != "QUEST02.map" {
		t.Fatalf("unexpected names: %q, %q", goStringSlice(h.questChoices[0].Name[:]), goStringSlice(h.questChoices[1].Name[:]))
	}
	if h.questChoices[0].Group != 1 || h.questChoices[1].Group != 1 {
		t.Fatalf("expected same group 1, got %d and %d", h.questChoices[0].Group, h.questChoices[1].Group)
	}
}

func TestDifferentialGetQuestMapFile(t *testing.T) {
	h := newDiffHost()
	m := New(h)
	copyZeroSlice(h.questEntries[0].Name[:], "q0")
	copyZeroSlice(h.questEntries[1].Name[:], "q1")
	copyZeroSlice(h.questEntries[2].Name[:], "q2")

	// n == 0 -> nil
	h.questCount = 0
	if got := m.GetQuestMapFile(); got != nil {
		t.Fatalf("n=0: got %p, want nil", got)
	}

	// n == 1 -> entry 0
	h.questCount = 1
	if got := m.GetQuestMapFile(); got != unsafe.Pointer(&h.questEntries[0].Name[0]) {
		t.Fatalf("n=1: got %p", got)
	}

	// n < 0 (signed) -> calls RandomInt and hits out-of-range pointer arithmetic when i == len(entries)
	h.questCount = ^uint32(0) // -1
	h.randomFn = func(min, max int) int { return len(h.questEntries) }
	expectedPastEnd := unsafe.Add(unsafe.Pointer(&h.questEntries[0].Name[0]), len(h.questEntries)*int(unsafe.Sizeof(h.questEntries[0])))
	if got := m.GetQuestMapFile(); got != expectedPastEnd {
		t.Fatalf("n<0: got %p, want %p", got, expectedPastEnd)
	}

	// n > 1, most == 0 -> RandomInt(0, n-1)
	h.questCount = 3
	h.questEntries[0] = QuestMapEntry{ID: 1, Count: 0}
	h.questEntries[1] = QuestMapEntry{ID: 2, Count: 0}
	h.questEntries[2] = QuestMapEntry{ID: 3, Count: 0}
	h.randomFn = func(min, max int) int { return max }
	if got := m.GetQuestMapFile(); got != unsafe.Pointer(&h.questEntries[2].Name[0]) {
		t.Fatalf("most==0: got %p", got)
	}

	// n > 1, all equal Count > 0 (same == true -> most++), multiple candidates (exercises seen++ and pick==1)
	h.questCount = 3
	h.questLast = 0
	h.questCycle = 20
	h.questEntries[0] = QuestMapEntry{ID: 10, Count: 2, Last: 19}
	h.questEntries[1] = QuestMapEntry{ID: 20, Count: 2, Last: 1}
	h.questEntries[2] = QuestMapEntry{ID: 30, Count: 2, Last: 2}
	h.randomFn = func(min, max int) int {
		if max != 1 {
			t.Fatalf("expected 2 candidates (max=1), got max=%d", max)
		}
		return 1
	}
	if got := m.GetQuestMapFile(); got != unsafe.Pointer(&h.questEntries[2].Name[0]) {
		t.Fatalf("same count pick=1: got %p", got)
	}

	// n > 1, differing counts (same == false), 0 valid candidates -> falls through to return namePtr(pick)
	h.questCount = 2
	h.questLast = 0
	h.questCycle = 10
	h.questEntries[0] = QuestMapEntry{ID: 10, Count: 3, Last: 9}
	h.questEntries[1] = QuestMapEntry{ID: 10, Count: 1, Last: 1} // same ID as last => ineligible
	h.randomFn = func(min, max int) int { return 0 }
	if got := m.GetQuestMapFile(); got != unsafe.Pointer(&h.questEntries[0].Name[0]) {
		t.Fatalf("no eligible fallback: got %p", got)
	}
}

func TestDifferentialSwitchLevelFreeTiles(t *testing.T) {
	h := newDiffHost()
	m := New(h)
	cell := h.FloorCellAt(3, 5)
	cell.Flags = 3
	cell.First.Tile = 7
	cell.Second.Tile = 9
	sub1 := m.TileAddNewSubtile(1, 2, 3, 4)
	sub2 := m.TileAddNewSubtile(5, 6, 7, 8)
	(*Tile)(unsafe.Pointer(&cell.First)).Next = sub1
	(*Tile)(unsafe.Pointer(&cell.Second)).Next = sub2

	m.SwitchLevelFreeTiles()
	if cell.Flags != 0 || cell.First.Tile != 255 || cell.Second.Tile != 255 {
		t.Fatalf("cell not reset: %+v", *cell)
	}
	if cell.First.Edges != nil || cell.Second.Edges != nil {
		t.Fatal("expected subtile chains cleared")
	}
}
