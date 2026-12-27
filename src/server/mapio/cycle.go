package mapio

import (
	"strings"
	"unsafe"
)

// LoadMapCycle implements nox_xxx_loadMapCycle_4D0A30.
func (m *MapIO) LoadMapCycle() {
	kind := 1
	counts := m.h.MapCycleCounts()
	clear(counts[:])
	path := m.h.FSRoot() + "\\mapcycle.txt"
	copyZeroSlice(m.h.MapCyclePathBuf(), path)
	f := m.h.FSOpenText(path)
	if f == nil {
		*m.h.MapCycleFallbackFlagPtr() = 0
		return
	}
	var lineBuf [128]byte
	if m.h.FSGets(f, lineBuf[:127]) {
		m.h.TrimMapCycleLine(lineBuf[:])
		line := goStringSlice(lineBuf[:])
		if k := m.h.MapCycleKindFromHeader(line); k < 0 {
			idx := int(counts[1])
			copyZeroSlice(m.h.MapCycleEntryBuf(1, idx), line)
			counts[1] = uint32(idx + 1)
		} else {
			kind = k
		}
	}
	for !m.h.FSEOF(f) {
		if m.h.FSGets(f, lineBuf[:127]) {
			m.h.TrimMapCycleLine(lineBuf[:])
			line := goStringSlice(lineBuf[:])
			if k := m.h.MapCycleKindFromHeader(line); k < 0 {
				if int32(counts[kind]) < 25 && line != "" {
					wantFlag := m.h.MapCycleFlagForKind(kind)
					toks := strings.FieldsFunc(line, func(r rune) bool { return r == '.' || r == '\n' })
					mapName := ""
					if len(toks) > 0 {
						mapName = toks[0]
					}
					if m.h.CheckMapFile(mapName) {
						if (m.h.MapTypeFlagsFromInfo() & wantFlag) != 0 {
							idx := int(counts[kind])
							copyZeroSlice(m.h.MapCycleEntryBuf(kind, idx), line)
							counts[kind] = uint32(idx + 1)
						}
					}
				}
			} else {
				kind = k
			}
		}
	}
	m.h.FSClose(f)
}

// GetNextCycleMapName implements nox_xxx_getSomeMapName_4D0CF0.
func (m *MapIO) GetNextCycleMapName() unsafe.Pointer {
	kind := m.h.MapCycleKindFromGameFlags(m.h.GameFlags())
	counts := m.h.MapCycleCounts()
	n := int32(counts[kind])
	if n <= 0 {
		return nil
	}
	indices := m.h.MapCycleIndices()
	cur := int32(indices[kind])
	if cur < 0 || cur >= n {
		indices[kind] = 0
		cur = 0
	}
	indices[kind] = (indices[kind] + 1) % uint32(n)
	buf := m.h.MapCycleEntryBuf(kind, int(cur))
	return unsafe.Pointer(&buf[0])
}

// SelectFirstQuestMaps implements nox_xxx_mapSelectFirst_4D0E00.
func (m *MapIO) SelectFirstQuestMaps() int {
	choices := m.h.QuestChoices()
	cntPtr := m.h.QuestChoicesCountPtr()
	*cntPtr = 0
	suffix := m.h.QuestMapSuffix()
	for _, item := range m.h.MapListEntries() {
		if item.Field6 == 0 || m.h.MapListEntryFlags(item.Ptr)&0x1000 == 0 || int(*cntPtr) >= len(choices) {
			continue
		}
		entry := &choices[*cntPtr]
		entry.Group = 0
		copyZeroSlice(entry.Name[:], item.Name)
		AppendMapSuffix(entry.Name[:], suffix[:])
		*cntPtr++
	}
	GroupMapChoices(choices[:*cntPtr])
	return int(*cntPtr)
}

// GetQuestMapFile implements nox_xxx_getQuestMapFile_4D0F60.
func (m *MapIO) GetQuestMapFile() unsafe.Pointer {
	n := int32(*m.h.QuestChoicesCountPtr())
	entries := m.h.QuestMapEntries()
	namePtr := func(i int) unsafe.Pointer {
		if i >= 0 && i < len(entries) {
			return unsafe.Pointer(&entries[i].Name[0])
		}
		// Original code computes base+32*i without bounds checks; callers/tests can pass i < 0 when n <= 0 or cnt == 0.
		return unsafe.Add(unsafe.Pointer(&entries[0].Name[0]), int(int32(i))*int(unsafe.Sizeof(entries[0]))) //pointeraudit:ignore Native C ABI computes &entries[i].Name[0] with negative i when n < 0 or no map matches.
	}
	if n == 0 {
		return nil
	}
	if n == 1 {
		return namePtr(0)
	}
	if n <= 0 {
		return namePtr(m.h.RandomInt(0, int(int32(uint32(n)-1))))
	}
	var most uint32
	for i := int32(0); i < n; i++ {
		if entries[i].Count > most {
			most = entries[i].Count
		}
	}
	if most == 0 {
		return namePtr(m.h.RandomInt(0, int(n-1)))
	}
	same := true
	for k := int32(0); k < n; k++ {
		for j := int32(1); j < n; j++ {
			if entries[k].Count != entries[j].Count {
				same = false
			}
		}
	}
	if same {
		most++
	}
	last := m.h.QuestLastMapIndex()
	lastID := entries[last].ID
	cycle := m.h.QuestMapCycleCounter()
	ok := func(i int32) bool {
		e := &entries[i]
		return e.Count < most && uint32(i) != last && e.ID != lastID && cycle-e.Last > 4
	}
	var cnt int32
	for i := int32(0); i < n; i++ {
		if ok(i) {
			cnt++
		}
	}
	pick := m.h.RandomInt(0, int(cnt-1))
	seen := 0
	for i := int32(0); i < n; i++ {
		if ok(i) {
			if seen == pick {
				return namePtr(int(i))
			}
			seen++
		}
	}
	return namePtr(pick)
}

// SwitchLevelFreeTiles implements nox_xxx_mapSwitchLevel_4D12E0_tileFree.
func (m *MapIO) SwitchLevelFreeTiles() {
	n := m.h.FloorGridCap()
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			cell := m.h.FloorCellAt(x, y)
			cell.Flags = 0
			cell.First.Tile = 255
			cell.Second.Tile = 255
			m.TileFreeChain((*Tile)(unsafe.Pointer(&cell.First)))
			m.TileFreeChain((*Tile)(unsafe.Pointer(&cell.Second)))
		}
	}
}
