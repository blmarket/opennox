package mapgen

import (
	"fmt"
	"strings"
	"time"
	"unsafe"
)

// SpellIDByName resolves a theme spell name (prefixed with "SPELL_") via Host (51E1D0).
func (g *Generator) SpellIDByName(name string) int32 {
	return int32(g.host.SpellIDByName("SPELL_" + strings.ToUpper(name)))
}

// SkipLine skips bytes in f up to '\n' (incrementing ThemeLineNum) or error (sub_51E630).
func (g *Generator) SkipLine(f FileHandle) int32 {
	for {
		var b byte
		g.host.BinfileRead(unsafe.Pointer(&b), 1, 1, f)
		res := int32(g.host.BinfileLastErr(f))
		if res == -1 {
			return res
		}
		if b == '\n' {
			*g.s.ThemeLineNum++
			return res
		}
	}
}

// ReadWordRaw reads one word from f, skipping comments and counting lines (sub_51E570).
func (g *Generator) ReadWordRaw(f FileHandle, dst *byte) int32 {
	return int32(g.host.ReadWord(f, dst, func(fh FileHandle) { g.SkipLine(fh) }, true))
}

// ReadLine reads the next non-skipped token from a theme file, processing IF/ELSE/ENDIF (51E540).
func (g *Generator) ReadLine(f FileHandle, dst *byte) int32 {
	if g.ReadWordRaw(f, dst) != 0 {
		if g.EvalDirective(f) != 0 {
			return 1
		}
	}
	return 0
}

// EvalDirective evaluates IF / ELSE / ENDIF directives stored in ThemeWordBuf (sub_51E670).
func (g *Generator) EvalDirective(f FileHandle) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	tok := cStrFromSlice(g.s.ThemeWordBuf[:])
	if !strings.EqualFold(tok, "IF") {
		if !strings.EqualFold(tok, "ELSE") {
			if !strings.EqualFold(tok, "ENDIF") {
				return 1
			}
		} else {
			if g.SkipToEndif(f) == 0 {
				return 0
			}
		}
		if g.ReadLine(f, wordPtr) != 0 {
			return 1
		}
		return 0
	}
	var cond uint32
	res := g.EvalCondition(f, &cond)
	if res != 0 {
		if cond != 0 {
			if g.ReadLine(f, wordPtr) != 0 {
				return 1
			}
			return 0
		}
		res = g.SkipToElseOrEndif(f)
		if res != 0 {
			if g.ReadLine(f, wordPtr) != 0 {
				return 1
			}
			return 0
		}
	}
	return res
}

// SkipToEndif skips tokens until matching ENDIF (sub_51E720).
func (g *Generator) SkipToEndif(f FileHandle) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	for {
		for {
			if g.ReadWordRaw(f, wordPtr) == 0 {
				return 0
			}
			if !strings.EqualFold(cStrFromSlice(g.s.ThemeWordBuf[:]), "IF") {
				break
			}
			if g.SkipToEndif(f) == 0 {
				return 0
			}
		}
		if strings.EqualFold(cStrFromSlice(g.s.ThemeWordBuf[:]), "ENDIF") {
			return 1
		}
	}
}

// SkipToElseOrEndif skips tokens until matching ELSE or ENDIF (sub_51E780).
func (g *Generator) SkipToElseOrEndif(f FileHandle) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	for {
		for {
			if g.ReadWordRaw(f, wordPtr) == 0 {
				return 0
			}
			if !strings.EqualFold(cStrFromSlice(g.s.ThemeWordBuf[:]), "IF") {
				break
			}
			if g.SkipToEndif(f) == 0 {
				return 0
			}
		}
		tok := cStrFromSlice(g.s.ThemeWordBuf[:])
		if strings.EqualFold(tok, "ENDIF") || strings.EqualFold(tok, "ELSE") {
			return 1
		}
	}
}

// EvalCondition evaluates a theme IF condition (sub_51E800).
func (g *Generator) EvalCondition(f FileHandle, out *uint32) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	if g.ReadLine(f, wordPtr) == 0 {
		return 0
	}
	tok := cStrFromSlice(g.s.ThemeWordBuf[:])
	hasClass := func(want byte) uint32 {
		for _, cl := range g.host.PlayerClasses() {
			if cl == want {
				return 1
			}
		}
		return 0
	}
	if strings.EqualFold(tok, "WIZARD") {
		*out = hasClass(1)
		return 1
	}
	if strings.EqualFold(tok, "CONJURER") {
		*out = hasClass(2)
		return 1
	}
	if strings.EqualFold(tok, "WARRIOR") {
		*out = hasClass(0)
		return 1
	}
	if strings.EqualFold(tok, "EXPERIENCE_LEVEL") {
		var op uint32
		if g.ReadCompareOp(f, &op) != 0 && g.ReadLine(f, wordPtr) != 0 {
			v := catoi(cStrFromSlice(g.s.ThemeWordBuf[:]))
			switch op {
			case 0:
				*out = uint32(bool2int(v > 3))
			case 1:
				*out = uint32(bool2int(v < 3))
			case 2:
				*out = uint32(bool2int(v == 3))
			case 3:
				*out = uint32(bool2int(v != 3))
			}
			return 1
		}
		return 0
	}
	if !strings.EqualFold(tok, "NUMPLAYERS") {
		if strings.IndexByte(tok, '%') >= 0 {
			pct := catoi(tok)
			*out = uint32(bool2int(g.RandInt(1, 100) <= pct))
			return 1
		}
		return 0
	}
	cnt := int32(g.host.PlayerCount())
	var op uint32
	if g.ReadCompareOp(f, &op) == 0 || g.ReadLine(f, wordPtr) == 0 {
		return 0
	}
	rhs := catoi(cStrFromSlice(g.s.ThemeWordBuf[:]))
	switch op {
	case 0:
		*out = uint32(bool2int(cnt < rhs))
	case 1:
		*out = uint32(bool2int(cnt > rhs))
	case 2:
		*out = uint32(bool2int(cnt == rhs))
	case 3:
		*out = uint32(bool2int(cnt != rhs))
	}
	return 1
}

// ReadCompareOp parses <, >, ==, != (sub_51EAF0).
func (g *Generator) ReadCompareOp(f FileHandle, out *uint32) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	if g.ReadLine(f, wordPtr) == 0 {
		return 0
	}
	tok := cStrFromSlice(g.s.ThemeWordBuf[:])
	switch {
	case strings.EqualFold(tok, "<"):
		*out = 0
		return 1
	case strings.EqualFold(tok, ">"):
		*out = 1
		return 1
	case strings.EqualFold(tok, "=="):
		*out = 2
		return 1
	case strings.EqualFold(tok, "!="):
		*out = 3
		return 1
	default:
		return 0
	}
}

// ReadTheme loads mapgen/<name>.thm into dst (nox_xxx_mapGenReadTheme_51E260).
func (g *Generator) ReadTheme(dst *Theme, name string) int32 {
	path := fmt.Sprintf("mapgen/%s.thm", name)
	*dst = Theme{
		MidHallLength: 5, HallLengthVariance: 2, MidHallWidth: 3, HallWidthVariance: 1,
		HallLimit: 3, HallBranchRate: 40, HallRoomRate: 20, MidRoomSize: 10, RoomVariance: 5,
		IrregularRoomRate: 20, MergeRate: 100, AdjacentPortalRate: 100, UseDoors: 1,
		MapSize: 2000, RecursionLimit: 100, Seed: uint32(time.Now().Unix()),
	}
	*g.s.ThemeLineNum = 0

	f := g.host.BinfileOpen(path, 0)
	if f == nil || g.host.BinfileCryptSet(f, 1) == 0 {
		return 0
	}

	wordPtr := &g.s.ThemeWordBuf[0]
	ok := int32(1)
	for g.ReadLine(f, wordPtr) != 0 {
		tok := cStrFromSlice(g.s.ThemeWordBuf[:])
		var step int32
		switch {
		case strings.EqualFold(tok, "ALGORITHM_DATA"):
			step = g.ReadAlgData(dst, f)
		case strings.EqualFold(tok, "EXIT"):
			step = g.ReadExit(dst, f)
		case strings.EqualFold(tok, "PREFAB"):
			step = g.ReadPrefab(dst, f)
		case strings.EqualFold(tok, "AMBIENT_LIGHT"):
			if g.ReadLine(f, wordPtr) == 0 {
				ok = 0
				goto done
			}
			dst.AmbientLight[0] = uint32(catoi(cStrFromSlice(g.s.ThemeWordBuf[:])))
			if g.ReadLine(f, wordPtr) == 0 {
				ok = 0
				goto done
			}
			dst.AmbientLight[1] = uint32(catoi(cStrFromSlice(g.s.ThemeWordBuf[:])))
			if g.ReadLine(f, wordPtr) == 0 {
				ok = 0
				goto done
			}
			dst.AmbientLight[2] = uint32(catoi(cStrFromSlice(g.s.ThemeWordBuf[:])))
			continue
		case strings.EqualFold(tok, "SPELL_SET"):
			step = g.ReadSpellSet(dst, f)
		case strings.EqualFold(tok, "ARMOR_SET"):
			step = g.ReadArmorSet(dst, f)
		case strings.EqualFold(tok, "WEAPON_SET"):
			step = g.ReadWeaponSet(dst, f)
		case strings.EqualFold(tok, "DECOR"):
			step = g.ReadDecor(dst, f)
		default:
			ok = 0
			goto done
		}
		ok = step
		if step == 0 {
			goto done
		}
	}
	ok = 1
done:
	g.host.BinfileClose(f)
	if ok != 1 ||
		(CheckDecorSettings(&dst.Decor[0]) != 0 &&
			CheckDecorSettings(&dst.Decor[1]) != 0 &&
			(dst.Decor[3].Head == 0 || CheckDecorSettings(&dst.Decor[3]) != 0)) {
		return ok
	}
	return 0
}

// ReadAlgData parses an ALGORITHM_DATA block (nox_xxx_genReadAlgData_51EBB0).
func (g *Generator) ReadAlgData(dst *Theme, f FileHandle) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	var valBuf [60]byte
	for g.ReadLine(f, wordPtr) != 0 {
		key := cStrFromSlice(g.s.ThemeWordBuf[:])
		if strings.EqualFold(key, "END") {
			return 1
		}
		if g.ReadLine(f, &valBuf[0]) == 0 {
			break
		}
		val := cStrFromSlice(valBuf[:])
		switch {
		case strings.EqualFold(key, "midHallLength"):
			dst.MidHallLength = uint32(catoi(val))
		case strings.EqualFold(key, "hallLengthVariance"):
			dst.HallLengthVariance = uint32(catoi(val))
		case strings.EqualFold(key, "midHallWidth"):
			dst.MidHallWidth = uint32(catoi(val))
		case strings.EqualFold(key, "hallWidthVariance"):
			dst.HallWidthVariance = uint32(catoi(val))
		case strings.EqualFold(key, "hallLimit"):
			dst.HallLimit = uint32(catoi(val))
		case strings.EqualFold(key, "hallBranchRate"):
			dst.HallBranchRate = uint32(catoi(val))
		case strings.EqualFold(key, "hallRoomRate"):
			dst.HallRoomRate = uint32(catoi(val))
		case strings.EqualFold(key, "midRoomSize"):
			dst.MidRoomSize = uint32(catoi(val))
		case strings.EqualFold(key, "roomVariance"):
			dst.RoomVariance = uint32(catoi(val))
		case strings.EqualFold(key, "irregularRoomRate"):
			dst.IrregularRoomRate = uint32(catoi(val))
		case strings.EqualFold(key, "mapSize"):
			dst.MapSize = float32(catof(val))
		case strings.EqualFold(key, "recursionLimit"):
			dst.RecursionLimit = uint32(catoi(val))
		case strings.EqualFold(key, "seed"):
			dst.Seed = uint32(catoi(val))
		case strings.EqualFold(key, "emptyRoomRate"):
			dst.EmptyRoomRate = uint32(catoi(val))
		case strings.EqualFold(key, "mergeRate"):
			dst.MergeRate = uint32(catoi(val))
		case strings.EqualFold(key, "useDoors"):
			if strings.EqualFold(val, "true") {
				dst.UseDoors = 1
			} else {
				dst.UseDoors = 0
			}
		case strings.EqualFold(key, "debug"):
			if strings.EqualFold(val, "true") {
				dst.Debug = 1
			} else {
				dst.Debug = 0
			}
		case strings.EqualFold(key, "adjacentPortalRate"):
			dst.AdjacentPortalRate = uint32(catoi(val))
		case strings.EqualFold(key, "skeleton"):
			idx := themeIndex(253244, val)
			if idx >= 0 {
				dst.Skeleton = uint32(idx)
			} else {
				dst.Skeleton = 0
			}
		}
	}
	return 0
}

// ReadSpellSet parses a SPELL_SET block (nox_xxx_genReadSpellSet_51EFB0).
func (g *Generator) ReadSpellSet(dst *Theme, f FileHandle) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	for {
		if g.ReadLine(f, wordPtr) == 0 {
			return 0
		}
		tok := cStrFromSlice(g.s.ThemeWordBuf[:])
		if strings.EqualFold("END", tok) || dst.SpellCount >= 137 {
			break
		}
		if id := g.SpellIDByName(tok); id != 0 {
			dst.Spells[dst.SpellCount] = uint32(id)
			dst.SpellCount++
		}
	}
	return 1
}

// FreeItemSet frees an ItemSet and its allocated modifier lists (nox_xxx_mapGenFreeStr_51F1F0).
func (g *Generator) FreeItemSet(it *ItemSet) {
	for i := 0; i < 4; i++ {
		if it.ListCnt[i] != 0 {
			g.host.Free(unsafe.Pointer(it.Lists[i]))
		}
	}
	g.host.Free(unsafe.Pointer(it))
}

func (g *Generator) readItemSet(dst *Theme, f FileHandle, keyword string, kind int) int32 {
	set := &dst.ItemSets[kind]
	wordPtr := &g.s.ThemeWordBuf[0]
	*g.s.TempItemTemplate = 0
	for {
		if g.ReadLine(f, wordPtr) == 0 {
			return 0
		}
		tok := cStrFromSlice(g.s.ThemeWordBuf[:])
		if strings.EqualFold("END", tok) {
			break
		}
		if strings.EqualFold(keyword, tok) {
			item := allocStruct[ItemSet](g.host)
			if item == nil || g.ReadLine(f, wordPtr) == 0 {
				return 0
			}
			copyCStr(item.ObjType[:], cStrFromSlice(g.s.ThemeWordBuf[:]))
			isTmpl := strings.EqualFold("TEMPLATE", cStrFromSlice(item.ObjType[:]))
			if !isTmpl {
				if g.ReadLine(f, wordPtr) == 0 {
					return 0
				}
				copyCStr(item.Name[:], cStrFromSlice(g.s.ThemeWordBuf[:]))
			}
			if g.ReadItemSetModifiers(item, f) == 0 {
				return 0
			}
			if !strings.EqualFold("TEMPLATE", cStrFromSlice(item.ObjType[:])) {
				item.Next = nil
				head := (*ItemSet)(u32Ptr(set.Head))
				if head != nil {
					for i := head.Next; i != nil; i = i.Next {
						head = i
					}
					head.Next = item
					set.Count++
				} else {
					set.Head = ptrU32(unsafe.Pointer(item))
					set.Count++
				}
			} else {
				*g.s.TempItemTemplate = ptrU32(unsafe.Pointer(item))
			}
		}
	}
	if *g.s.TempItemTemplate != 0 {
		g.FreeItemSet((*ItemSet)(u32Ptr(*g.s.TempItemTemplate)))
	}
	*g.s.TempItemTemplate = 0
	return 1
}

// ReadWeaponSet parses WEAPON_SET (nox_xxx_genReadWeaponSet_51F030).
func (g *Generator) ReadWeaponSet(dst *Theme, f FileHandle) int32 {
	return g.readItemSet(dst, f, "WEAPON", 0)
}

// ReadArmorSet parses ARMOR_SET (nox_xxx_genReadArmorSet_51F640).
func (g *Generator) ReadArmorSet(dst *Theme, f FileHandle) int32 {
	return g.readItemSet(dst, f, "ARMOR", 1)
}

// ReadItemSetModifiers parses item modifier lists (sub_51F230).
func (g *Generator) ReadItemSetModifiers(dst *ItemSet, f FileHandle) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	var cnt [4]int32
	var v60 [15360]byte
	var v61 [61440]byte

	for {
		if g.ReadLine(f, wordPtr) == 0 {
			return 0
		}
		tok := cStrFromSlice(g.s.ThemeWordBuf[:])
		if strings.EqualFold("END", tok) {
			for k := 0; k < 4; k++ {
				base61 := k * 15360
				var n int32
				if *g.s.TempItemTemplate != 0 {
					tmpl := (*ItemSet)(u32Ptr(*g.s.TempItemTemplate))
					n = tmpl.ListCnt[k]
					srcList := unsafe.Slice((*ModName)(unsafe.Pointer(tmpl.Lists[k])), int(n))
					for i := int32(0); i < n; i++ {
						copyCStrBytes(v60[60*i:], srcList[i].Name[:])
					}
					for i := int32(0); i < cnt[k]; i++ {
						entry := v61[base61+int(60*i):]
						if entry[0] == '-' {
							target := cStrFromSlice(entry[1:])
							j := int32(0)
							for j < n && !strings.EqualFold(cStrFromSlice(v60[60*j:]), target) {
								j++
							}
							if j < n {
								if j+1 < n {
									for m := j; m < n-1; m++ {
										copyCStrBytes(v60[60*m:], v60[60*(m+2):])
									}
								}
								n--
							}
						} else {
							target := cStrFromSlice(entry)
							j := int32(0)
							for j < n && !strings.EqualFold(cStrFromSlice(v60[60*j:]), target) {
								j++
							}
							if j == n {
								copyCStrBytes(v60[60*n:], entry)
								n++
							}
						}
					}
				} else {
					n = cnt[k]
					for i := int32(0); i < n; i++ {
						copyCStrBytes(v60[60*i:], v61[base61+int(60*i):])
					}
				}
				if n != 0 {
					mem := g.host.Calloc(uintptr(n), 60)
					dst.Lists[k] = (*byte)(mem)
					if mem == nil {
						return 0
					}
					dstList := unsafe.Slice((*ModName)(mem), int(n))
					for i := int32(0); i < n; i++ {
						copyCStr(dstList[i].Name[:], cStrFromSlice(v60[60*i:]))
					}
				}
				dst.ListCnt[k] = n
			}
			return 1
		}

		var slot int
		switch {
		case strings.EqualFold("EFFECTIVENESS", tok) || strings.EqualFold("QUALITY", tok):
			slot = 0
		case strings.EqualFold("MATERIAL", tok):
			slot = 1
		case strings.EqualFold("PRIMARY_ENCHANTMENT", tok):
			slot = 2
		case strings.EqualFold("SECONDARY_ENCHANTMENT", tok):
			slot = 3
		default:
			return 0
		}
		for {
			if g.ReadLine(f, wordPtr) == 0 {
				return 0
			}
			w := cStrFromSlice(g.s.ThemeWordBuf[:])
			if strings.EqualFold("END", w) {
				break
			}
			c := cnt[slot]
			copyCStr(v61[60*(int(c)+(slot<<8)):], w)
			cnt[slot] = c + 1
		}
	}
}

// ReadExit parses an EXIT block (nox_xxx_genReadExit_51F800).
func (g *Generator) ReadExit(dst *Theme, f FileHandle) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	for {
		if g.ReadLine(f, wordPtr) == 0 {
			return 0
		}
		tok := cStrFromSlice(g.s.ThemeWordBuf[:])
		if strings.EqualFold("END", tok) {
			break
		}
		if !strings.EqualFold("OBJECT", tok) {
			if !strings.EqualFold("LINKDATA", tok) || g.ReadLine(f, wordPtr) == 0 {
				return 0
			}
			copyCStr(dst.ExitLinkData[:], cStrFromSlice(g.s.ThemeWordBuf[:]))
		} else {
			if g.ReadLine(f, wordPtr) == 0 {
				return 0
			}
			cnt := dst.ExitCount
			copyCStr(dst.Exits[cnt].Name[:], cStrFromSlice(g.s.ThemeWordBuf[:]))
			if g.ReadLine(f, wordPtr) == 0 {
				return 0
			}
			dirTok := cStrFromSlice(g.s.ThemeWordBuf[:])
			cnt = dst.ExitCount
			switch {
			case strings.EqualFold("NORTH", dirTok):
				dst.Exits[cnt].Direction = 0
			case strings.EqualFold("SOUTH", dirTok):
				dst.Exits[cnt].Direction = 1
			case strings.EqualFold("EAST", dirTok):
				dst.Exits[cnt].Direction = 2
			case strings.EqualFold("WEST", dirTok):
				dst.Exits[cnt].Direction = 3
			}
			dst.ExitCount = cnt + 1
		}
	}
	return 1
}

// ReadDecor parses a DECOR block (nox_xxx_genReadDecor_51F9F0).
func (g *Generator) ReadDecor(dst *Theme, f FileHandle) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	var curWF *WallFloor
	d := allocStruct[Decor](g.host)
	if d == nil {
		return 0
	}
	d.OccurConstraint = 0
	d.Frequency = 1000
	d.RoomSizeMin = 0
	d.RoomSizeMax = 999999
	if g.ReadLine(f, wordPtr) == 0 {
		return 0
	}
	if g.ReadLine(f, &d.Name[0]) == 0 {
		return 0
	}
	kindTok := cStrFromSlice(g.s.ThemeWordBuf[:])
	switch {
	case strings.EqualFold("ROOM", kindTok):
		d.Kind = 0
	case strings.EqualFold("HALL", kindTok):
		d.Kind = 1
	case strings.EqualFold("TEMPLATE", kindTok):
		d.Kind = 2
	case strings.EqualFold("BACKDROP", kindTok):
		d.Kind = 3
	default:
		return 0
	}
	for {
		if g.ReadLine(f, wordPtr) == 0 {
			return 0
		}
		tok := cStrFromSlice(g.s.ThemeWordBuf[:])
		if strings.EqualFold("END", tok) {
			if d.Kind < 4 {
				group := &dst.Decor[d.Kind]
				d.Next = (*Decor)(u32Ptr(group.Head))
				group.Head = ptrU32(unsafe.Pointer(d))
				group.Count++
			}
			return 1
		}
		switch {
		case strings.EqualFold("WALL_FLOOR", tok):
			curWF = g.ReadDecorWallFloor(d, f)
			if curWF == nil {
				return 0
			}
		case strings.EqualFold("OCCUR_CONSTRAINT", tok):
			if g.ReadDecorOccurConstraint(d, f) == 0 {
				return 0
			}
		case strings.EqualFold("OCCUR_LIMIT", tok):
			if g.ReadDecorOccurLimit(d, f) == 0 {
				return 0
			}
		case strings.EqualFold("MUST_OCCUR", tok):
			d.MustOccur = 1
		case strings.EqualFold("FREQUENCY", tok):
			if g.ReadDecorFrequency(d, f) == 0 {
				return 0
			}
		case strings.EqualFold("DOOR", tok):
			if g.ReadDecorDoor(d, f) == 0 {
				return 0
			}
		case strings.EqualFold("DOUBLE_DOOR", tok):
			if g.ReadDecorDoubleDoor(d, f) == 0 {
				return 0
			}
		case strings.EqualFold("ROOM_SIZE_CONSTRAINT", tok):
			if g.ReadDecorRoomSizeCon(d, f) == 0 {
				return 0
			}
		case strings.EqualFold("COPY", tok):
			if g.ReadDecorCopy(dst, d, f) == 0 {
				return 0
			}
		case strings.EqualFold("DECOR_SET", tok):
			if g.ReadDecorSet(d, f) == 0 {
				return 0
			}
		default:
			if _, ok := themeTableString(253200, 0); !ok {
				return 0
			}
			matched := false
			for i := 0; ; i++ {
				sp, ok := themeTableString(253200, i)
				if !ok {
					break
				}
				if strings.EqualFold(sp, tok) {
					if curWF == nil || g.ReadWallFloorItem(curWF, int32(i), f) == 0 {
						return 0
					}
					matched = true
				}
			}
			if !matched {
				return 0
			}
		}
	}
}

// ReadDecorWallFloor parses a WALL_FLOOR header (nox_xxx_genDecorReadWallFloor_51FE00).
func (g *Generator) ReadDecorWallFloor(d *Decor, f FileHandle) *WallFloor {
	wordPtr := &g.s.ThemeWordBuf[0]
	wf := allocStruct[WallFloor](g.host)
	if wf == nil {
		return nil
	}
	if g.ReadLine(f, wordPtr) == 0 {
		return nil
	}
	copyCStr(wf.Wall[:], cStrFromSlice(g.s.ThemeWordBuf[:]))
	if g.ReadLine(f, wordPtr) == 0 {
		return nil
	}
	copyCStr(wf.Floor[:], cStrFromSlice(g.s.ThemeWordBuf[:]))
	wf.Next = d.WallFloor
	d.WallFloor = wf
	d.WallFloorCnt++
	return wf
}

// ReadWallFloorItem appends a sub-floor entry to wf (sub_51FEC0).
func (g *Generator) ReadWallFloorItem(wf *WallFloor, kind int32, f FileHandle) int32 {
	wordPtr := &g.s.ThemeWordBuf[0]
	it := allocStruct[WallFloorItem](g.host)
	if it == nil {
		return 0
	}
	it.Kind = uint32(kind)
	if g.ReadLine(f, wordPtr) == 0 {
		return 0
	}
	copyCStr(it.Wall[:], cStrFromSlice(g.s.ThemeWordBuf[:]))
	if g.ReadLine(f, wordPtr) == 0 {
		return 0
	}
	copyCStr(it.Floor[:], cStrFromSlice(g.s.ThemeWordBuf[:]))
	tail := wf.Items
	if tail != nil {
		for i := tail.Next; i != nil; i = i.Next {
			tail = i
		}
		tail.Next = it
	} else {
		wf.Items = it
	}
	return 1
}

type themeReader struct {
	g    *Generator
	file FileHandle
}

func (g *Generator) newThemeReader(f FileHandle) themeReader {
	return themeReader{g: g, file: f}
}

func (r themeReader) read() bool {
	return r.g.ReadLine(r.file, &r.g.s.ThemeWordBuf[0]) != 0
}

func (r themeReader) word() string {
	return cStrFromSlice(r.g.s.ThemeWordBuf[:])
}

func (r themeReader) token() string {
	return strings.ToUpper(r.word())
}

func (r themeReader) bounds(lo, hi *int32) int32 {
	if !r.read() {
		return 0
	}
	*lo = catoi(r.word())
	if !r.read() {
		return 0
	}
	if r.word() == "*" {
		*hi = 999999
	} else {
		*hi = catoi(r.word())
	}
	return 1
}

func (g *Generator) freeThemeContents(p *Contains) {
	for p != nil {
		next := p.Next
		g.host.Free(unsafe.Pointer(p))
		p = next
	}
}

// ReadContains parses a CONTAINS ... END block (nox_xxx_gen_520380).
func (g *Generator) ReadContains(f FileHandle) *Contains {
	r := g.newThemeReader(f)
	var head *Contains
	tail := &head
	remaining, stars := int32(100), int32(0)
alternatives:
	for r.read() {
		alt := allocStruct[Contains](g.host)
		if alt == nil {
			break
		}
		*tail = alt
		tail = &alt.Next
		if r.word() == "*" {
			alt.Chance = -1
			stars++
		} else {
			alt.Chance = catoi(r.word())
			remaining -= alt.Chance
		}
		for r.read() {
			switch r.token() {
			case "OR":
				continue alternatives
			case "END":
				if stars != 0 {
					for p := head; p != nil; p = p.Next {
						if p.Chance < 0 {
							p.Chance = remaining/stars + 1
						}
					}
				}
				return head
			}
			kind := themeIndex(253216, r.word())
			if kind < 0 {
				break alternatives
			}
			entry := &alt.Entries[alt.Cnt]
			entry.Kind = uint32(kind)
			if g.ReadLine(f, &entry.Name[0]) == 0 {
				break alternatives
			}
			if alt.Cnt < 31 {
				alt.Cnt++
			}
		}
		break
	}
	g.freeThemeContents(head)
	return nil
}

// ReadForEach parses a FOREACH <type> CONTAINS ... block (nox_xxx_gen_5205B0).
func (g *Generator) ReadForEach(f FileHandle) *ForEach {
	r := g.newThemeReader(f)
	if !r.read() {
		return nil
	}
	id := g.host.ObjectTypeID(r.word())
	if !r.read() || r.token() != "CONTAINS" {
		return nil
	}
	each := allocStruct[ForEach](g.host)
	if each == nil {
		return nil
	}
	each.TypeID = uint32(id)
	each.Contains = g.ReadContains(f)
	if each.Contains == nil {
		g.host.Free(unsafe.Pointer(each))
		return nil
	}
	return each
}

// ReadDecorSet parses a DECOR_SET block (nox_xxx_genDecorReadDecorSet_51FFA0).
func (g *Generator) ReadDecorSet(d *Decor, f FileHandle) int32 {
	r := g.newThemeReader(f)
	if !r.read() {
		return 0
	}
	lo := catoi(r.word())
	if !r.read() {
		return 0
	}
	set := allocStruct[DecorSet](g.host)
	if set == nil {
		return 0
	}
	set.Min, set.Max = lo, catoi(r.word())
	if r.decorItems(set) {
		link := &d.DecorSets
		for *link != nil {
			link = &(*link).Next
		}
		*link = set
		d.DecorSetsCnt++
		return 1
	}
	for item := set.Items; item != nil; {
		next := item.Next
		g.freeThemeContents(item.Contains)
		for each := item.ForEach; each != nil; {
			following := each.Next
			g.freeThemeContents(each.Contains)
			g.host.Free(unsafe.Pointer(each))
			each = following
		}
		g.host.Free(unsafe.Pointer(item))
		item = next
	}
	g.host.Free(unsafe.Pointer(set))
	return 0
}

func (r themeReader) decorItems(set *DecorSet) bool {
	for r.read() {
		item := set.Items
		switch r.token() {
		case "END":
			return true
		case "FOREACH":
			if item == nil || item.Kind != 1 {
				return false
			}
			each := r.g.ReadForEach(r.file)
			if each == nil {
				return false
			}
			each.Next = item.ForEach
			item.ForEach = each
		case "CONTAINS":
			if item == nil || item.Kind != 0 {
				return false
			}
			r.g.freeThemeContents(item.Contains)
			item.Contains = r.g.ReadContains(r.file)
			if item.Contains == nil {
				return false
			}
		default:
			kind := themeIndex(253216, r.word())
			if kind < 0 {
				return false
			}
			item = allocStruct[DecorItem](r.g.host)
			if item == nil {
				return false
			}
			item.Kind = uint32(kind)
			item.Next = set.Items
			set.Items = item
			set.ItemsCnt++
			if kind == 2 || kind > 5 {
				continue
			}
			if !r.read() {
				return false
			}
			copyCStr(item.Name[:], r.word())
			if kind > 1 {
				continue
			}
			if !r.read() {
				return false
			}
			if r.token() == "DENSITY" {
				item.UseDensity = 1
				if !r.read() {
					return false
				}
				item.Density = float32(catof(r.word()))
				if r.bounds(&item.Min, &item.Max) == 0 {
					return false
				}
			} else {
				item.Min = catoi(r.word())
				if !r.read() {
					return false
				}
				item.Max = catoi(r.word())
			}
		}
	}
	return false
}

// ReadDecorCopy parses COPY <decorName> (nox_xxx_genDecorReadCopy_520660).
func (g *Generator) ReadDecorCopy(theme *Theme, d *Decor, f FileHandle) int32 {
	r := g.newThemeReader(f)
	if !r.read() {
		return 0
	}
	name := r.word()
	find := func(p *Decor) *Decor {
		for ; p != nil; p = p.Next {
			if cStrFromSlice(p.Name[:]) == name {
				return p
			}
		}
		return nil
	}
	src := d
	if d.Kind <= 2 {
		src = (*Decor)(u32Ptr(theme.Decor[d.Kind].Head))
	}
	src = find(src)
	if src == nil {
		src = find((*Decor)(u32Ptr(theme.Decor[2].Head)))
	}
	if src == nil {
		return 0
	}
	for w := src.WallFloor; w != nil; w = w.Next {
		node := allocStruct[WallFloor](g.host)
		if node == nil {
			return 0
		}
		*node = *w
		node.Next = d.WallFloor
		d.WallFloor = node
		d.WallFloorCnt++
	}
	link := &d.DecorSets
	for *link != nil {
		link = &(*link).Next
	}
	for s := src.DecorSets; s != nil; s = s.Next {
		node := allocStruct[DecorSet](g.host)
		if node == nil {
			return 0
		}
		*node = *s
		node.Field16 = 1
		node.Next = nil
		if d.DecorSets == nil {
			d.DecorSetsCnt = 1
		} else {
			d.DecorSetsCnt++
		}
		*link = node
		link = &node.Next
	}
	return 1
}

// ReadDecorOccurConstraint parses OCCUR_CONSTRAINT (nox_xxx_genDecorReadOccurConstraint_520810).
// Matches C strtok(word, "+") in-place mutation of ThemeWordBuf.
func (g *Generator) ReadDecorOccurConstraint(d *Decor, f FileHandle) int32 {
	d.OccurConstraint = 0
	r := g.newThemeReader(f)
	if !r.read() {
		return 0
	}
	if r.token() == "NONE" {
		return 1
	}
	buf := g.s.ThemeWordBuf[:]
	pos := 0
	for pos < len(buf) {
		for pos < len(buf) && buf[pos] == '+' {
			pos++
		}
		if pos >= len(buf) || buf[pos] == 0 {
			break
		}
		start := pos
		for pos < len(buf) && buf[pos] != 0 && buf[pos] != '+' {
			pos++
		}
		part := string(buf[start:pos])
		if pos < len(buf) && buf[pos] == '+' {
			buf[pos] = 0
			pos++
		}
		idx := themeIndex(253144, part)
		if idx < 0 {
			return 0
		}
		d.OccurConstraint |= 1 << idx
	}
	return 1
}

// ReadDecorOccurLimit parses OCCUR_LIMIT (nox_xxx_genDecorReadOccurLimit_5208D0).
func (g *Generator) ReadDecorOccurLimit(d *Decor, f FileHandle) int32 {
	r := g.newThemeReader(f)
	if !r.read() {
		return 0
	}
	d.OccurLimit = uint8(catoi(r.word()))
	return 1
}

// ReadDecorFrequency parses FREQUENCY (nox_xxx_genDecorReadFrequency_520910).
func (g *Generator) ReadDecorFrequency(d *Decor, f FileHandle) int32 {
	r := g.newThemeReader(f)
	if !r.read() {
		return 0
	}
	switch r.token() {
	case "COMMON":
		d.Frequency = 1000
	case "UNCOMMON":
		d.Frequency = 500
	case "RARE":
		d.Frequency = 100
	case "VERY_RARE":
		d.Frequency = 10
	case "HARDLY_EVER":
		d.Frequency = 1
	}
	return 1
}

// ReadDecorRoomSizeCon parses ROOM_SIZE_CONSTRAINT (nox_xxx_genDecorReadRoomSizeCon_5209F0).
func (g *Generator) ReadDecorRoomSizeCon(d *Decor, f FileHandle) int32 {
	return g.newThemeReader(f).bounds(&d.RoomSizeMin, &d.RoomSizeMax)
}

// ReadDecorDoor parses DOOR (nox_xxx_genDecorReadDoor_520A90).
func (g *Generator) ReadDecorDoor(d *Decor, f FileHandle) int32 {
	return g.ReadLine(f, &d.Door[0])
}

// ReadDecorDoubleDoor parses DOUBLE_DOOR (nox_xxx_genDecorReadDoubleDoor_520AB0).
func (g *Generator) ReadDecorDoubleDoor(d *Decor, f FileHandle) int32 {
	return g.ReadLine(f, &d.DoubleDoor[0])
}

// ReadPrefab parses a PREFAB block (nox_xxx_genReadPrefab_520BF0).
func (g *Generator) ReadPrefab(theme *Theme, f FileHandle) int32 {
	r := g.newThemeReader(f)
	var prefab *Prefab
	var required uint32
	for r.read() {
		switch r.token() {
		case "END":
			return 1
		case "MUST_OCCUR":
			required = 1
		case "AREAMAP":
			prefab = g.ReadPrefabAreaMap(theme, f)
			if prefab == nil {
				return 0
			}
			if required != 0 {
				prefab.MustOccur = 1
				required = 0
			}
		case "FOREACH":
			if prefab == nil {
				return 0
			}
			each := g.ReadForEach(f)
			if each == nil {
				return 0
			}
			each.Next = prefab.ForEach
			prefab.ForEach = each
		}
	}
	return 0
}

// ReadPrefabAreaMap allocates and links a Prefab from an AREAMAP directive (sub_520CE0).
func (g *Generator) ReadPrefabAreaMap(theme *Theme, f FileHandle) *Prefab {
	r := g.newThemeReader(f)
	if !r.read() {
		return nil
	}
	p := allocStruct[Prefab](g.host)
	if p == nil {
		return nil
	}
	copyCStr(p.Name[:], r.word())
	p.Next = (*Prefab)(u32Ptr(theme.PrefabsHead))
	theme.PrefabsHead = ptrU32(unsafe.Pointer(p))
	theme.PrefabsCount++
	return p
}

// FreeTheme frees theme lists allocated during ReadTheme (sub_520D50).
func (g *Generator) FreeTheme(theme *Theme) {
	for _, group := range theme.Decor[:2] {
		for d := (*Decor)(u32Ptr(group.Head)); d != nil; {
			next := d.Next
			g.host.Free(unsafe.Pointer(d))
			d = next
		}
	}
	for _, group := range theme.ItemSets {
		for it := (*ItemSet)(u32Ptr(group.Head)); it != nil; {
			next := it.Next
			g.FreeItemSet(it)
			it = next
		}
	}
	for p := (*Prefab)(u32Ptr(theme.PrefabsHead)); p != nil; {
		next := p.Next
		g.host.Free(unsafe.Pointer(p))
		p = next
	}
}
