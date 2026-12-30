package legacy

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server/mapgen"
)

func TestSmallLegacyFiles353(t *testing.T) {
	InitBlobData()
	_ = newTestServer(t)
	h := sha1.New()

	cmemmap(0x5D4594, 2487264, 260).restored(t)
	oldTmpl := g353GetTmplPtr()
	defer g353SetTmplPtr(oldTmpl)

	rec32 := func(tag string, vals ...uint32) {
		h.Write([]byte(tag))
		var tmp [4]byte
		for _, v := range vals {
			binary.LittleEndian.PutUint32(tmp[:], v)
			h.Write(tmp[:])
		}
	}
	recStr := func(tag, s string) {
		h.Write([]byte(tag))
		h.Write([]byte(s))
		h.Write([]byte{0})
	}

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

	hashItemSetList := func(tag string, head unsafe.Pointer, cnt uint32) {
		rec32(tag+"_cnt", cnt)
		idx := 0
		for p := head; p != nil; p = ldPtr(p, 152) {
			recStr(fmt.Sprintf("%s_%d_name", tag, idx), g352GoStr(p))
			recStr(fmt.Sprintf("%s_%d_type", tag, idx), g352GoStr(unsafe.Add(p, 60)))
			for k := 0; k < 4; k++ {
				n := ldU32(p, 136+4*k)
				rec32(fmt.Sprintf("%s_%d_k%d_cnt", tag, idx, k), n)
				lp := ldPtr(p, 120+4*k)
				for j := uint32(0); j < n; j++ {
					recStr(fmt.Sprintf("%s_%d_k%d_%d", tag, idx, k, j), g352GoStr(unsafe.Add(lp, uintptr(60*j))))
				}
			}
			idx++
		}
		require.Equal(t, int(cnt), idx)
	}

	// 1. Test nox_xxx_genReadSpellSet_51EFB0
	{
		dst := newCmem(t, 0x45C)
		f := openText("fireball\nBOGUS_SPELL\nMAGIC_MISSILE\nlesser_heal\nEND\n")
		r := g353GenReadSpellSet((*mapgen.Theme)(dst.ptr(0)), (*FILE)(f))
		closeFile(f)
		cnt := dst.u32(1096)
		rec32("spellset_basic", uint32(r), cnt)
		for i := uint32(0); i < cnt; i++ {
			rec32("spellset_id", dst.u32(int(548+4*i)))
		}
		require.Equal(t, int32(1), r)
		require.Equal(t, uint32(3), cnt)

		// EOF before END -> returns 0
		dst2 := newCmem(t, 0x45C)
		f2 := openText("fireball\n")
		r2 := g353GenReadSpellSet((*mapgen.Theme)(dst2.ptr(0)), (*FILE)(f2))
		closeFile(f2)
		rec32("spellset_eof", uint32(r2), dst2.u32(1096), dst2.u32(548))
		require.Equal(t, int32(0), r2)

		// Cap at 137 spells
		dst3 := newCmem(t, 0x45C)
		var sb strings.Builder
		for i := 0; i < 140; i++ {
			sb.WriteString("fireball\n")
		}
		sb.WriteString("END\n")
		f3 := openText(sb.String())
		r3 := g353GenReadSpellSet((*mapgen.Theme)(dst3.ptr(0)), (*FILE)(f3))
		closeFile(f3)
		rec32("spellset_cap", uint32(r3), dst3.u32(1096), dst3.u32(548+4*136))
		require.Equal(t, int32(1), r3)
		require.Equal(t, uint32(137), dst3.u32(1096))
	}

	// 2. Test nox_xxx_genReadWeaponSet_51F030 + sub_51F230
	{
		dst := newCmem(t, 0x45C)
		f := openText(`
			IGNORED_TOP_TOKEN
			WEAPON
				Longsword
				MySword
				EFFECTIVENESS
					Eff1
					Eff2
				END
				MATERIAL
					Iron
				END
				PRIMARY_ENCHANTMENT
					Fire1
				END
				SECONDARY_ENCHANTMENT
					Shock1
				END
			END
			WEAPON
				TEMPLATE
				QUALITY
					Q1
					Q2
					Q3
				END
				MATERIAL
					Steel
					Gold
				END
				PRIMARY_ENCHANTMENT
					Ice1
				END
			END
			WEAPON
				GreatSword
				TemplatedSword
				QUALITY
					Q4
					-Q4
					-Q1
					Q2
					-NONEXISTENT
					Q5
				END
				MATERIAL
					-Gold
					Silver
				END
				SECONDARY_ENCHANTMENT
					Poison1
				END
			END
			WEAPON
				WarHammer
				SecondTemplated
				MATERIAL
					-Gold
					-Steel
				END
			END
			END
		`)
		r := g353GenReadWeaponSet((*mapgen.Theme)(dst.ptr(0)), (*FILE)(f))
		closeFile(f)
		require.Equal(t, int32(1), r)
		require.Equal(t, uint32(0), g353GetTmplPtr())
		head := ldPtr(dst.ptr(0), 1100)
		cnt := dst.u32(1104)
		rec32("weaponset_ok", uint32(r), cnt)
		hashItemSetList("weaponset", head, cnt)
		g353FreeItemSetList((*nox_mapgen_itemSet_t)(head))

		// Error cases for weapon set & sub_51F230
		for _, tc := range []struct {
			name string
			txt  string
		}{
			{"eof_top", "WEAPON\nLongsword\nS1\nEND\n"},
			{"eof_after_weapon", "WEAPON\n"},
			{"eof_after_type", "WEAPON\nLongsword\n"},
			{"bad_section", "WEAPON\nLongsword\nS1\nBAD_SECTION\nEND\nEND\n"},
			{"eof_in_section", "WEAPON\nLongsword\nS1\nMATERIAL\nIron\n"},
			{"eof_in_sub", "WEAPON\nLongsword\nS1\nMATERIAL\nIron\nEND\n"},
		} {
			edst := newCmem(t, 0x45C)
			ef := openText(tc.txt)
			er := g353GenReadWeaponSet((*mapgen.Theme)(edst.ptr(0)), (*FILE)(ef))
			closeFile(ef)
			rec32("weaponset_err_"+tc.name, uint32(er), edst.u32(1104))
			require.Equal(t, int32(0), er, tc.name)
			if h := ldPtr(edst.ptr(0), 1100); h != nil {
				g353FreeItemSetList((*nox_mapgen_itemSet_t)(h))
			}
		}

		// Direct sub_51F230 test without template (empty lists + all 4 sections)
		g353SetTmplPtr(0)
		item := newCmem(t, 156)
		sf := openText("EFFECTIVENESS\nE1\nEND\nQUALITY\nE2\nEND\nEND\n")
		sr := g353Sub51F230((*nox_mapgen_itemSet_t)(item.ptr(0)), (*FILE)(sf))
		closeFile(sf)
		rec32("sub51F230_direct", uint32(sr), item.u32(136), item.u32(140), item.u32(144), item.u32(148))
		require.Equal(t, int32(1), sr)
		lp := ldPtr(item.ptr(0), 120)
		recStr("sub51F230_e0", g352GoStr(lp))
		recStr("sub51F230_e1", g352GoStr(unsafe.Add(lp, 60)))
	}

	// 3. Test nox_xxx_genReadArmorSet_51F640
	{
		dst := newCmem(t, 0x45C)
		f := openText(`
			IGNORED_TOKEN
			ARMOR
				TEMPLATE
				QUALITY
					AQual1
					AQual2
				END
				MATERIAL
					Leather
				END
			END
			ARMOR
				PlateHelm
				Helm1
				QUALITY
					-AQual2
					AQual3
				END
				PRIMARY_ENCHANTMENT
					Protect1
				END
			END
			ARMOR
				ChainMail
				Mail1
				SECONDARY_ENCHANTMENT
					Regen1
				END
			END
			END
		`)
		r := g353GenReadArmorSet((*mapgen.Theme)(dst.ptr(0)), (*FILE)(f))
		closeFile(f)
		require.Equal(t, int32(1), r)
		require.Equal(t, uint32(0), g353GetTmplPtr())
		head := ldPtr(dst.ptr(0), 1108)
		cnt := dst.u32(1112)
		rec32("armorset_ok", uint32(r), cnt)
		hashItemSetList("armorset", head, cnt)
		g353FreeItemSetList((*nox_mapgen_itemSet_t)(head))

		// Error cases
		for _, tc := range []struct {
			name string
			txt  string
		}{
			{"eof_top", "ARMOR\nHelm\nH1\nEND\n"},
			{"eof_after_armor", "ARMOR\n"},
			{"eof_after_type", "ARMOR\nHelm\n"},
			{"bad_sec", "ARMOR\nHelm\nH1\nBOGUS\nEND\nEND\n"},
		} {
			edst := newCmem(t, 0x45C)
			ef := openText(tc.txt)
			er := g353GenReadArmorSet((*mapgen.Theme)(edst.ptr(0)), (*FILE)(ef))
			closeFile(ef)
			rec32("armorset_err_"+tc.name, uint32(er), edst.u32(1112))
			require.Equal(t, int32(0), er, tc.name)
			if h := ldPtr(edst.ptr(0), 1108); h != nil {
				g353FreeItemSetList((*nox_mapgen_itemSet_t)(h))
			}
		}
	}

	// 4. Test nox_xxx_genReadExit_51F800
	{
		dst := newCmem(t, 0x45C)
		f := openText(`
			OBJECT ExitN NORTH
			OBJECT ExitS SOUTH
			OBJECT ExitE EAST
			OBJECT ExitW WEST
			LINKDATA NextLevelData
			END
		`)
		r := g353GenReadExit((*mapgen.Theme)(dst.ptr(0)), (*FILE)(f))
		closeFile(f)
		require.Equal(t, int32(1), r)
		cnt := dst.u32(472)
		rec32("exit_ok", uint32(r), cnt)
		for i := uint32(0); i < cnt; i++ {
			base := int(216 + i*64)
			recStr(fmt.Sprintf("exit_obj_%d", i), g352GoStr(dst.ptr(base)))
			rec32(fmt.Sprintf("exit_dir_%d", i), dst.u32(base+60))
		}
		recStr("exit_linkdata", g352GoStr(dst.ptr(476)))

		// Unrecognized direction leaves direction slot untouched while incrementing cnt
		dstU := newCmem(t, 0x45C)
		dstU.set32(216+60, 0x77)
		fU := openText("OBJECT ExitU UNKNOWN_DIR\nEND\n")
		rU := g353GenReadExit((*mapgen.Theme)(dstU.ptr(0)), (*FILE)(fU))
		closeFile(fU)
		require.Equal(t, int32(1), rU)
		rec32("exit_unkdir", uint32(rU), dstU.u32(472), dstU.u32(216+60))
		recStr("exit_unkdir_obj", g352GoStr(dstU.ptr(216)))

		for _, tc := range []struct {
			name string
			txt  string
		}{
			{"eof", "OBJECT ExitN NORTH\n"},
			{"bad_kw", "BOGUS\nEND\n"},
			{"eof_link", "LINKDATA\n"},
			{"eof_obj_name", "OBJECT\n"},
			{"eof_obj_dir", "OBJECT ExitN\n"},
		} {
			edst := newCmem(t, 0x45C)
			ef := openText(tc.txt)
			er := g353GenReadExit((*mapgen.Theme)(edst.ptr(0)), (*FILE)(ef))
			closeFile(ef)
			rec32("exit_err_"+tc.name, uint32(er), edst.u32(472))
			require.Equal(t, int32(0), er, tc.name)
		}
	}

	// 5. Test nox_xxx_genDecorReadWallFloor_51FE00 and sub_51FEC0
	{
		decor := newCmem(t, 224)
		f1 := openText("WallA FloorA\n")
		wf1 := g353GenDecorReadWallFloor((*nox_mapgen_decor_t)(decor.ptr(0)), (*FILE)(f1))
		closeFile(f1)
		require.NotNil(t, wf1)

		f2 := openText("WallB FloorB\n")
		wf2 := g353GenDecorReadWallFloor((*nox_mapgen_decor_t)(decor.ptr(0)), (*FILE)(f2))
		closeFile(f2)
		require.NotNil(t, wf2)

		// Add items to wf1 via sub_51FEC0
		fi1 := openText("ItemWall1 ItemFloor1\n")
		ri1 := g353Sub51FEC0((*nox_mapgen_wallFloor_t)(wf1), 0, (*FILE)(fi1))
		closeFile(fi1)
		fi2 := openText("ItemWall2 ItemFloor2\n")
		ri2 := g353Sub51FEC0((*nox_mapgen_wallFloor_t)(wf1), 2, (*FILE)(fi2))
		closeFile(fi2)
		rec32("wf_items_ret", uint32(ri1), uint32(ri2), decor.u32(88))

		// Verify wall_floor list (prepended: wf2 -> wf1)
		wfIdx := 0
		for wf := ldPtr(decor.ptr(0), 84); wf != nil; wf = ldPtr(wf, 124) {
			recStr(fmt.Sprintf("wf_%d_w", wfIdx), g352GoStr(wf))
			recStr(fmt.Sprintf("wf_%d_f", wfIdx), g352GoStr(unsafe.Add(wf, 60)))
			itemIdx := 0
			for it := ldPtr(wf, 120); it != nil; it = ldPtr(it, 124) {
				rec32(fmt.Sprintf("wf_%d_it_%d_kind", wfIdx, itemIdx), ldU32(it, 0))
				recStr(fmt.Sprintf("wf_%d_it_%d_w", wfIdx, itemIdx), g352GoStr(unsafe.Add(it, 4)))
				recStr(fmt.Sprintf("wf_%d_it_%d_f", wfIdx, itemIdx), g352GoStr(unsafe.Add(it, 64)))
				itemIdx++
			}
			wfIdx++
		}
		require.Equal(t, 2, wfIdx)

		// Error cases for WallFloor and sub_51FEC0
		fe1 := openText("OnlyWall\n")
		require.Nil(t, g353GenDecorReadWallFloor((*nox_mapgen_decor_t)(decor.ptr(0)), (*FILE)(fe1)))
		closeFile(fe1)
		fe2 := openText("")
		require.Nil(t, g353GenDecorReadWallFloor((*nox_mapgen_decor_t)(decor.ptr(0)), (*FILE)(fe2)))
		closeFile(fe2)
		fe3 := openText("OnlyWall\n")
		require.Equal(t, int32(0), g353Sub51FEC0((*nox_mapgen_wallFloor_t)(wf1), 1, (*FILE)(fe3)))
		closeFile(fe3)
	}

	// 6. Test nox_xxx_genReadDecor_51F9F0
	{
		// Read the wall-floor sub-item keywords from memmap 0x587000+253200
		wfKw0 := g352GoStr(*memmap.PtrPtr(0x587000, 253200))
		wfKw1 := g352GoStr(*memmap.PtrPtr(0x587000, 253204))
		wfKw2 := g352GoStr(*memmap.PtrPtr(0x587000, 253208))

		thm := newCmem(t, 0x45C)

		// First add a TEMPLATE decor so COPY can reference it
		ft := openText(fmt.Sprintf(`
			TEMPLATE BaseTmpl
			WALL_FLOOR TmplWall TmplFloor
			%s SubW0 SubF0
			%s SubW2 SubF2
			DECOR_SET 1 3 END
			END
		`, wfKw0, wfKw2))
		rt := g353GenReadDecor((*mapgen.Theme)(thm.ptr(0)), (*FILE)(ft))
		closeFile(ft)
		require.Equal(t, int32(1), rt)

		// Add a ROOM decor exercising all keywords
		fr := openText(fmt.Sprintf(`
			ROOM MainRoom
			COPY BaseTmpl
			WALL_FLOOR RoomWall RoomFloor
			%s RoomSubW1 RoomSubF1
			OCCUR_CONSTRAINT NONE
			OCCUR_LIMIT 5
			MUST_OCCUR
			FREQUENCY RARE
			DOOR WoodDoor
			DOUBLE_DOOR BigDoubleDoor
			ROOM_SIZE_CONSTRAINT 4 12
			DECOR_SET 2 4 END
			END
		`, wfKw1))
		rr := g353GenReadDecor((*mapgen.Theme)(thm.ptr(0)), (*FILE)(fr))
		closeFile(fr)
		require.Equal(t, int32(1), rr)

		// Add a HALL decor with defaults
		fh := openText("HALL MainHall\nEND\n")
		rh := g353GenReadDecor((*mapgen.Theme)(thm.ptr(0)), (*FILE)(fh))
		closeFile(fh)
		require.Equal(t, int32(1), rh)

		// Add a BACKDROP decor
		fb := openText("BACKDROP MainBackdrop\nEND\n")
		rb := g353GenReadDecor((*mapgen.Theme)(thm.ptr(0)), (*FILE)(fb))
		closeFile(fb)
		require.Equal(t, int32(1), rb)

		// Hash all 4 decor lists in thm
		for _, slot := range []struct {
			tag     string
			headOff int
			cntOff  int
		}{
			{"room", 22 * 4, 23 * 4},
			{"hall", 30 * 4, 31 * 4},
			{"tmpl", 38 * 4, 39 * 4},
			{"back", 46 * 4, 47 * 4},
		} {
			cnt := thm.u32(slot.cntOff)
			rec32("decor_"+slot.tag+"_cnt", cnt)
			idx := 0
			for d := ldPtr(thm.ptr(0), slot.headOff); d != nil; d = ldPtr(d, 220) {
				recStr(fmt.Sprintf("d_%s_%d_name", slot.tag, idx), g352GoStr(d))
				rec32(fmt.Sprintf("d_%s_%d_fields", slot.tag, idx),
					ldU32(d, 60), // kind
					ldU32(d, 64), // occur_constraint/limit/must_occur packed
					ldU32(d, 72), // frequency
					ldU32(d, 76), // room_size_min
					ldU32(d, 80), // room_size_max
					ldU32(d, 88), // wall_floor_cnt
					ldU32(d, 96), // decor_sets_cnt
				)
				recStr(fmt.Sprintf("d_%s_%d_door", slot.tag, idx), g352GoStr(unsafe.Add(d, 100)))
				recStr(fmt.Sprintf("d_%s_%d_ddoor", slot.tag, idx), g352GoStr(unsafe.Add(d, 160)))
				wfi := 0
				for wf := ldPtr(d, 84); wf != nil; wf = ldPtr(wf, 124) {
					recStr(fmt.Sprintf("d_%s_%d_wf%d_w", slot.tag, idx, wfi), g352GoStr(wf))
					recStr(fmt.Sprintf("d_%s_%d_wf%d_f", slot.tag, idx, wfi), g352GoStr(unsafe.Add(wf, 60)))
					iti := 0
					for it := ldPtr(wf, 120); it != nil; it = ldPtr(it, 124) {
						rec32(fmt.Sprintf("d_%s_%d_wf%d_it%d_k", slot.tag, idx, wfi, iti), ldU32(it, 0))
						recStr(fmt.Sprintf("d_%s_%d_wf%d_it%d_w", slot.tag, idx, wfi, iti), g352GoStr(unsafe.Add(it, 4)))
						recStr(fmt.Sprintf("d_%s_%d_wf%d_it%d_f", slot.tag, idx, wfi, iti), g352GoStr(unsafe.Add(it, 64)))
						iti++
					}
					wfi++
				}
				idx++
			}
			require.Equal(t, int(cnt), idx)
		}

		// Error cases for genReadDecor
		for _, tc := range []struct {
			name string
			txt  string
		}{
			{"eof_kind", ""},
			{"eof_name", "ROOM\n"},
			{"bad_kind", "BOGUS_KIND SomeName\nEND\n"},
			{"eof_body", "ROOM SomeName\n"},
			{"bad_kw", "ROOM SomeName\nBOGUS_KW\nEND\n"},
			{"wf_sub_without_wf", fmt.Sprintf("ROOM SomeName\n%s W F\nEND\n", wfKw0)},
			{"bad_copy", "ROOM SomeName\nCOPY NonExistent\nEND\n"},
			{"bad_wf", "ROOM SomeName\nWALL_FLOOR OnlyW\n"},
			{"bad_decorset", "ROOM SomeName\nDECOR_SET 1\n"},
			{"bad_door", "ROOM SomeName\nDOOR\n"},
			{"bad_ddoor", "ROOM SomeName\nDOUBLE_DOOR\n"},
			{"bad_freq", "ROOM SomeName\nFREQUENCY\n"},
			{"bad_limit", "ROOM SomeName\nOCCUR_LIMIT\n"},
			{"bad_con", "ROOM SomeName\nOCCUR_CONSTRAINT BOGUS_CON\nEND\n"},
			{"bad_rsize", "ROOM SomeName\nROOM_SIZE_CONSTRAINT 4\n"},
		} {
			ef := openText(tc.txt)
			er := g353GenReadDecor((*mapgen.Theme)(thm.ptr(0)), (*FILE)(ef))
			closeFile(ef)
			rec32("decor_err_"+tc.name, uint32(er))
			require.Equal(t, int32(0), er, tc.name)
		}
	}

	got := fmt.Sprintf("%x", h.Sum(nil))
	require.Equal(t, "d970476d032c939d139430910340eabe76e20883", got)
}
