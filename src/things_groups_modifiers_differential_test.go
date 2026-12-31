package opennox

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxcrypt"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func diffSetDataDir(t testing.TB, dir string) {
	t.Helper()
	datapath.SetData(dir)
	t.Chdir(dir)
}

func diffLoadBinFilesNoAudio(t testing.TB) {
	t.Helper()
	was22 := noxflags.HasGame(noxflags.GameFlag22)
	noxflags.SetGame(noxflags.GameFlag22)
	err := nox_xxx_loadAllBinFiles_415470()
	if !was22 {
		noxflags.UnsetGame(noxflags.GameFlag22)
	}
	require.NoError(t, err)
}

func diffLoadVideoBag(t testing.TB, c *Client) {
	t.Helper()
	origImgs := nox_images_arr1_787156
	origTOC := objectTypeCode16ByInd
	origTOCLen := objectTypeCode16ByInd_len
	origPixieID := noxPixieObjID
	require.NoError(t, c.r.Bag.ReadVideoBag())
	t.Cleanup(func() {
		nox_images_arr1_787156 = origImgs
		objectTypeCode16ByInd = origTOC
		objectTypeCode16ByInd_len = origTOCLen
		noxPixieObjID = origPixieID
		c.r.Bag.Free()
	})
}

func makeDiffMemFile(t *testing.T, data []byte) *binfile.MemFile {
	t.Helper()
	buf, free := alloc.Make([]byte{}, len(data)+64)
	t.Cleanup(free)
	copy(buf, data)
	return binfile.NewMemFile(unsafe.Pointer(&buf[0]), len(data))
}

func writeDiffEncryptedFile(t *testing.T, path string, key int, plain []byte) {
	t.Helper()
	padded := make([]byte, len(plain))
	copy(padded, plain)
	for len(padded)%8 != 0 {
		padded = append(padded, 0)
	}
	var out bytes.Buffer
	w, err := crypt.NewWriter(&out, key)
	require.NoError(t, err)
	_, err = w.Write(padded)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	diffWriteFile(t, path, out.Bytes())
}

func TestDifferentialGroupsAdjustAndAdd(t *testing.T) {
	s, _ := setupDiffServerClient(t)

	// Prepare a pending object and a pending waypoint to remap.
	obj := diffNewServerObj(s)
	obj.ScriptIDVal = 101
	obj.Extent = 777
	s.Objs.Pending = obj
	t.Cleanup(func() {
		s.Objs.Pending = nil
	})

	wp, freeWP := alloc.New(server.Waypoint{})
	t.Cleanup(freeWP)
	wp.Field1 = 202
	wp.Index = 888
	s.WPs.Pending = wp
	t.Cleanup(func() {
		s.WPs.Pending = nil
	})

	s.MapGroups.Init()
	origMapGroupsRefs := s.MapGroups.Refs
	t.Cleanup(func() {
		s.MapGroups.Refs = origMapGroupsRefs
		s.MapGroups.Reset()
	})

	// Seed an existing group so NextMapGroupIndex() > 0.
	existing, freeExisting := alloc.New(server.MapGroup{})
	t.Cleanup(freeExisting)
	existing.Ind = 5
	s.MapGroups.AddNewMapGroup57C3B0(existing)

	makeGroup := func(kind server.MapGroupKind, id string, ind uint32, raw0, raw4 uint32) (*server.MapGroup, *server.MapGroupItem, *server.MapGroupRef) {
		g, freeG := alloc.New(server.MapGroup{})
		t.Cleanup(freeG)
		*(*byte)(unsafe.Pointer(g)) = byte(kind)
		g.SetID(id)
		g.Ind = ind
		it, freeIt := alloc.New(server.MapGroupItem{})
		t.Cleanup(freeIt)
		it.Raw0 = raw0
		it.Raw4 = raw4
		g.List = it
		ref, freeRef := alloc.New(server.MapGroupRef{})
		t.Cleanup(freeRef)
		ref.Field0 = g
		return g, it, ref
	}

	gObj, itObj, rObj := makeGroup(server.MapGroupObjects, "Objs", 1, 101, 0)
	// Also add an unmapped object item to cover nil branch.
	itObjMiss, freeObjMiss := alloc.New(server.MapGroupItem{})
	t.Cleanup(freeObjMiss)
	itObjMiss.Raw0 = 999
	itObj.Next8 = itObjMiss

	gWP, itWP, rWP := makeGroup(server.MapGroupWaypoints, "WPs", 2, 202, 0)
	itWPMiss, freeWPMiss := alloc.New(server.MapGroupItem{})
	t.Cleanup(freeWPMiss)
	itWPMiss.Raw0 = 999
	itWP.Next8 = itWPMiss

	gWall, itWall, rWall := makeGroup(server.MapGroupWalls, "Walls", 3, 2, 3)
	gGrp, itGrp, rGrp := makeGroup(server.MapGroupGroups, "Grps", 4, 10, 0)

	rObj.Next4 = rWP
	rWP.Next4 = rWall
	rWall.Next4 = rGrp
	s.MapGroups.Refs = rObj

	di := s.MapGroups.NextMapGroupIndex()
	require.Greater(t, di, uint32(0))

	dx := uint32(2 * common.GridStep)
	dy := uint32(3 * common.GridStep)
	res := s.Sub504720(dx, dy)
	require.Equal(t, int32(1), res)

	require.Equal(t, uint32(1)+di, gObj.Ind)
	require.Equal(t, uint32(777), itObj.Raw0)
	require.Equal(t, uint32(999), itObjMiss.Raw0)
	require.Equal(t, uint32(888), itWP.Raw0)
	require.Equal(t, uint32(999), itWPMiss.Raw0)
	require.Equal(t, uint32(4), itWall.Raw0)
	require.Equal(t, uint32(6), itWall.Raw4)
	require.Equal(t, uint32(10)+di, itGrp.Raw0)
	require.Contains(t, gObj.ID(), "Objs%")
	require.Contains(t, gWP.ID(), "WPs%")
	require.Contains(t, gWall.ID(), "Walls%")
	require.Contains(t, gGrp.ID(), "Grps%")
}

func TestDifferentialModifiersColorsAndFireRing(t *testing.T) {
	s, _ := setupDiffServerClient(t)

	saveMemmapBytes(t, 0x5D4594, 1307796, int(unsafe.Sizeof([3][32]types.RGB{})))
	origList := s.Modif.Dword_5d4594_251608
	t.Cleanup(func() {
		legacy.Set_dword_5d4594_1308156(nil)
		legacy.Set_dword_5d4594_1308160(nil)
		legacy.Set_dword_5d4594_1308164(nil)
		s.Modif.Dword_5d4594_251608 = origList
	})

	s.Modif.Colors[0][0] = types.RGB{R: 11, G: 22, B: 33}

	newMod := func(name string) *server.Modifier {
		m, freeM := alloc.New(server.Modifier{})
		t.Cleanup(freeM)
		m.Name0 = alloc.InternCString(name)
		return m
	}
	mPants := newMod("StreetPants")
	mShirt := newMod("StreetShirt")
	mSneak := newMod("StreetSneakers")
	mOther := newMod("OtherMod")
	mPants.Next80 = mShirt
	mShirt.Next80 = mSneak
	mSneak.Next80 = mOther
	s.Modif.Dword_5d4594_251608 = mPants

	sub_4A5E90_A()
	// Also invoke sub_4A62B0 directly in case modifierColorsOnce already fired earlier.
	sub_4A62B0()
	arr := memmap.PtrT[[3][32]types.RGB](0x5D4594, 1307796)
	require.Equal(t, types.RGB{R: 11, G: 22, B: 33}, arr[0][0])

	// Fire ring & blue fire ring effects: nil src is a no-op, non-nil src casts cleansing flame.
	eff, freeEff := alloc.New(server.ModifierEff{})
	t.Cleanup(freeEff)
	eff.Attack40.Val = 2

	nox_xxx_fireRingEffect_4E05B0(unsafe.Pointer(eff), nil, nil, nil)
	nox_xxx_blueFREffect_4E05F0(unsafe.Pointer(eff), nil, nil, nil)

	diffSetDataDir(t, diffDataPath(t))
	closeThings()
	t.Cleanup(func() {
		closeThings()
		nox_xxx_free_42BF80()
	})
	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	noxflags.SetGame(noxflags.GameHost)
	require.NoError(t, s.nox_read_things_alternative_4E2B60())
	require.NoError(t, s.Balance.Read())

	src := diffNewServerObj(s)
	src.PosVec = types.Pointf{X: 200, Y: 200}
	nox_xxx_fireRingEffect_4E05B0(unsafe.Pointer(eff), src, src, src)
	nox_xxx_blueFREffect_4E05F0(unsafe.Pointer(eff), src, src, src)
}

func TestDifferentialObjectDropAndObjectType(t *testing.T) {
	s, c := setupDiffServerClient(t)

	// Nil guards in nox_objectDropAudEvent_4EE2F0.
	require.False(t, nox_objectDropAudEvent_4EE2F0(nil, nil, types.Pointf{}))
	holder := diffNewServerObj(s)
	require.False(t, nox_objectDropAudEvent_4EE2F0(holder, nil, types.Pointf{}))
	item := diffNewServerObj(s)
	require.False(t, nox_objectDropAudEvent_4EE2F0(nil, item, types.Pointf{}))

	// Item not in inventory -> dropDefault returns 0 -> returns false.
	require.False(t, nox_objectDropAudEvent_4EE2F0(holder, item, types.Pointf{X: 100, Y: 100}))

	// Load real thing.bin from nox-data so object types, drop sounds, and client things work.
	dataDir := diffDataPath(t)
	diffSetDataDir(t, dataDir)
	diffLoadVideoBag(t, c)
	closeThings()
	t.Cleanup(func() {
		closeThings()
		nox_xxx_free_42BF80()
	})
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)

	require.NoError(t, s.nox_read_things_alternative_4E2B60())

	// Find a type with DropSound == 0 and a type with DropSound != 0.
	var noSndInd, withSndInd uint16
	var iconNegInd, iconPosInd int
	for ind := 1; ind < s.Types.Count(); ind++ {
		typ := s.Types.ByInd(ind)
		if typ == nil {
			continue
		}
		if typ.Icon == -1 && iconNegInd == 0 {
			iconNegInd = ind
		}
		if typ.Icon != -1 && iconPosInd == 0 {
			iconPosInd = ind
		}
		if s.DropSound(uint16(ind)) == 0 && noSndInd == 0 {
			noSndInd = uint16(ind)
		}
		if s.DropSound(uint16(ind)) != 0 && withSndInd == 0 {
			withSndInd = uint16(ind)
		}
	}
	require.NotZero(t, noSndInd)
	require.NotZero(t, withSndInd)
	require.NotZero(t, iconNegInd)
	require.NotZero(t, iconPosInd)

	// sub_4E3B80 checks Icon != -1.
	require.False(t, sub_4E3B80(iconNegInd))
	require.True(t, sub_4E3B80(iconPosInd))

	// createObject creates and places an object.
	created := s.createObject(s.Types.ByInd(int(noSndInd)), types.Pointf{X: 300, Y: 300})
	require.NotNil(t, created)
	require.Equal(t, noSndInd, created.TypeInd)

	// Drop item with DropSound == 0.
	dropper := diffNewServerObj(s)
	dropper.PosVec = types.Pointf{X: 250, Y: 250}
	itemNoSnd := diffNewServerObj(s)
	itemNoSnd.TypeInd = noSndInd
	itemNoSnd.InvHolder = dropper
	dropper.InvFirstItem = itemNoSnd
	require.True(t, nox_objectDropAudEvent_4EE2F0(dropper, itemNoSnd, types.Pointf{X: 260, Y: 260}))

	// Drop item with DropSound != 0.
	itemWithSnd := diffNewServerObj(s)
	itemWithSnd.TypeInd = withSndInd
	itemWithSnd.InvHolder = dropper
	dropper.InvFirstItem = itemWithSnd
	require.True(t, nox_objectDropAudEvent_4EE2F0(dropper, itemWithSnd, types.Pointf{X: 270, Y: 270}))

	// FreeObjectTypes clears server types and objectTypeCode16ByInd.
	s.FreeObjectTypes()
	require.Nil(t, objectTypeCode16ByInd)

	// Test client Nox_things_free_44C580 both with GameHost unset (clears TOC) and with DrawData != nil.
	diffLoadBinFilesNoAudio(t)
	require.NoError(t, nox_xxx_parseThingBinClient_44C840_read_things())
	require.NotEmpty(t, getThingName(1))
	require.Equal(t, "", getThingName(-1))

	// Verify at least one client type has DrawData != nil and PrettyName / Desc parsed.
	hasDrawData := false
	c.Things.Each(func(it *client.ObjectType) {
		if it.DrawData != nil {
			hasDrawData = true
		}
	})
	require.True(t, hasDrawData)

	// Unset GameHost so Nox_things_free_44C580 also calls nox_xxx_free_42BF80.
	objectTypeCode16ByInd = []uint16{0, 1}
	noxflags.UnsetGame(noxflags.GameHost)
	c.Nox_things_free_44C580()
	require.Nil(t, objectTypeCode16ByInd)
}

func TestDifferentialThingsLoadAllAndSections(t *testing.T) {
	s, c := setupDiffServerClient(t)
	dataDir := diffDataPath(t)
	closeThings()
	t.Cleanup(func() {
		closeThings()
		nox_xxx_free_42BF80()
	})

	// 1. closeThings on nil is safe; openThings with missing file returns error.
	closeThings()
	emptyDir := t.TempDir()
	diffSetDataDir(t, emptyDir)
	_, err := openThings()
	require.Error(t, err)

	// 2. nox_xxx_loadAllBinFiles_415470 error stages:
	// 2a. Missing soundset.bin
	require.Error(t, nox_xxx_loadAllBinFiles_415470())

	// 2b. Valid soundset.bin, missing modifier.bin
	ssData, err := os.ReadFile(filepath.Join(dataDir, "soundset.bin"))
	require.NoError(t, err)
	diffWriteFile(t, filepath.Join(emptyDir, "soundset.bin"), ssData)
	require.Error(t, nox_xxx_loadAllBinFiles_415470())

	// 2c. Valid soundset.bin + modifier.bin, missing thing.bin
	modData, err := os.ReadFile(filepath.Join(dataDir, "modifier.bin"))
	require.NoError(t, err)
	diffWriteFile(t, filepath.Join(emptyDir, "modifier.bin"), modData)
	require.Error(t, nox_xxx_loadAllBinFiles_415470())

	// 2d. Bad thing.bin (IMAG with unsupported kind) -> loadAllBinFileSections error.
	var badThing bytes.Buffer
	_ = binary.Write(&badThing, binary.LittleEndian, uint32(0x494D4147)) // IMAG
	_ = binary.Write(&badThing, binary.LittleEndian, uint32(1))          // count=1
	badThing.WriteByte(3)                                                // name len
	badThing.WriteString("Bad")
	badThing.WriteByte(99) // unsupported kind
	writeDiffEncryptedFile(t, filepath.Join(emptyDir, "thing.bin"), crypt.ThingBin, badThing.Bytes())
	closeThings()
	require.Error(t, nox_xxx_loadAllBinFiles_415470())
	closeThings()

	// 3. Real nox-data loadAllBinFiles with GameClient unset (covers SPEL !GameClient and AUD/AVNT read branches).
	// Re-init audio engine so audio.bag pointer is valid even if earlier tests freed it.
	diffSetDataDir(t, dataDir)
	diffLoadVideoBag(t, c)
	origAudioEnable := nox_enable_audio
	nox_enable_audio = 1
	t.Cleanup(func() {
		nox_enable_audio = origAudioEnable
	})
	require.Equal(t, 1, nox_audio_initall(1))
	noxflags.UnsetGame(noxflags.GameClient | noxflags.GameFlag22)
	require.NoError(t, nox_xxx_loadAllBinFiles_415470())

	// 4. Real nox-data loadAllBinFiles with GameClient + GameFlag22 set (covers SPEL GameClient and AUD/AVNT skip branches).
	noxflags.SetGame(noxflags.GameClient | noxflags.GameFlag22)
	require.NoError(t, nox_xxx_loadAllBinFiles_415470())
	noxflags.UnsetGame(noxflags.GameFlag22)

	// 5. Synthetic loadAllBinFileSections branches:
	buf, freeBuf := newThingsBuffer()
	defer freeBuf()

	// 5a. Empty (sect == 0) returns nil.
	var zbuf bytes.Buffer
	_ = binary.Write(&zbuf, binary.LittleEndian, uint32(0))
	require.NoError(t, loadAllBinFileSections(makeDiffMemFile(t, zbuf.Bytes()), buf))

	// 5b. SPEL error (huge count / EOF).
	var spelErr bytes.Buffer
	_ = binary.Write(&spelErr, binary.LittleEndian, uint32(0x5350454C))
	_ = binary.Write(&spelErr, binary.LittleEndian, uint32(1))
	spelErr.WriteByte(200) // truncated string
	require.Error(t, loadAllBinFileSections(makeDiffMemFile(t, spelErr.Bytes()), buf))

	// 5c. AUD failure: count=1, known sound event name + priority >= 3.
	var audErr bytes.Buffer
	_ = binary.Write(&audErr, binary.LittleEndian, uint32(0x41554420))
	_ = binary.Write(&audErr, binary.LittleEndian, uint32(1))
	evName := "PotionUse"
	audErr.WriteByte(byte(len(evName)))
	audErr.WriteString(evName)
	_ = binary.Write(&audErr, binary.LittleEndian, int16(0)) // Field8
	audErr.WriteByte(0)                                      // Volume
	_ = binary.Write(&audErr, binary.LittleEndian, int16(0)) // Delay
	audErr.WriteByte(0)                                      // Field56
	audErr.WriteByte(0)                                      // Field76
	audErr.WriteByte(0)                                      // Field80
	audErr.WriteByte(5)                                      // Priority >= 3 -> returns 0!
	require.Error(t, loadAllBinFileSections(makeDiffMemFile(t, audErr.Bytes()), buf))

	// 5d. AVNT failure: known sound event name + unknown opcode 0xFF.
	var avntErr bytes.Buffer
	_ = binary.Write(&avntErr, binary.LittleEndian, uint32(0x41564E54))
	avntErr.WriteByte(byte(len(evName)))
	avntErr.WriteString(evName)
	avntErr.WriteByte(0xFF) // default -> returns 0!
	require.Error(t, loadAllBinFileSections(makeDiffMemFile(t, avntErr.Bytes()), buf))

	// 5e. WALL error: malformed wall section (truncated).
	var wallErr bytes.Buffer
	_ = binary.Write(&wallErr, binary.LittleEndian, uint32(0x57414C4C))
	_ = binary.Write(&wallErr, binary.LittleEndian, uint32(0))
	wallErr.WriteByte(250) // name len > available bytes -> ReadWall error
	require.Error(t, loadAllBinFileSections(makeDiffMemFile(t, wallErr.Bytes()), buf))

	// 5f. FLOR failure: 177 minimal FLOR sections in one call (limit is 176).
	var florErr bytes.Buffer
	for i := 0; i < 177; i++ {
		_ = binary.Write(&florErr, binary.LittleEndian, uint32(0x464C4F52))
		_ = binary.Write(&florErr, binary.LittleEndian, uint32(0))
		florErr.WriteByte(1)
		florErr.WriteByte('A')
		florErr.Write([]byte{0xFF, 0, 0xFF})                       // color
		_ = binary.Write(&florErr, binary.LittleEndian, uint32(0)) // field_36
		_ = binary.Write(&florErr, binary.LittleEndian, uint32(0)) // field_40
		florErr.Write([]byte{0, 0, 0, 0, 0})                       // dims=0 so 0 images
	}
	require.Error(t, loadAllBinFileSections(makeDiffMemFile(t, florErr.Bytes()), buf))

	// 5g. EDGE failure: flag byte == 1 returns 0.
	var edgeErr bytes.Buffer
	_ = binary.Write(&edgeErr, binary.LittleEndian, uint32(0x45444745))
	_ = binary.Write(&edgeErr, binary.LittleEndian, uint32(0))
	edgeErr.WriteByte(1)
	edgeErr.WriteByte('E')
	_ = binary.Write(&edgeErr, binary.LittleEndian, uint32(0))
	_ = binary.Write(&edgeErr, binary.LittleEndian, uint32(0))
	edgeErr.Write([]byte{0, 0, 0, 1}) // flag == 1 -> returns 0!
	require.Error(t, loadAllBinFileSections(makeDiffMemFile(t, edgeErr.Bytes()), buf))

	// 5h. ABIL error: truncated ABIL section.
	var abilErr bytes.Buffer
	_ = binary.Write(&abilErr, binary.LittleEndian, uint32(0x4142494C))
	_ = binary.Write(&abilErr, binary.LittleEndian, uint32(1))
	abilErr.WriteByte(200) // truncated
	require.Error(t, loadAllBinFileSections(makeDiffMemFile(t, abilErr.Bytes()), buf))

	// 6. nox_thing_read_IMAG_one_42F660 all branches:
	origLoadExt := loadExternalImage
	t.Cleanup(func() { loadExternalImage = origLoadExt })

	// 6a. kind=1, ind=-1 with loadExternalImage returning nil and non-nil; ind=1;
	//     kind=2 Loop and OneShot with ind=-1 and ind=1.
	var imgOK bytes.Buffer
	_ = binary.Write(&imgOK, binary.LittleEndian, uint32(5))
	// #0: kind=1, ind=1
	imgOK.WriteByte(2)
	imgOK.WriteString("I0")
	imgOK.WriteByte(1)
	_ = binary.Write(&imgOK, binary.LittleEndian, int32(1))
	// #1: kind=1, ind=-1 (ext nil)
	imgOK.WriteByte(2)
	imgOK.WriteString("I1")
	imgOK.WriteByte(1)
	_ = binary.Write(&imgOK, binary.LittleEndian, int32(-1))
	imgOK.WriteByte(3)
	imgOK.WriteByte(4)
	imgOK.WriteString("nilx")
	// #2: kind=1, ind=-1 (ext non-nil)
	imgOK.WriteByte(2)
	imgOK.WriteString("I2")
	imgOK.WriteByte(1)
	_ = binary.Write(&imgOK, binary.LittleEndian, int32(-1))
	imgOK.WriteByte(4)
	imgOK.WriteByte(3)
	imgOK.WriteString("okx")
	// #3: kind=2, Loop, 2 frames (ind=-1 and ind=1)
	imgOK.WriteByte(2)
	imgOK.WriteString("I3")
	imgOK.WriteByte(2)
	imgOK.WriteByte(2) // sz=2
	imgOK.WriteByte(1) // Field_2_1
	imgOK.WriteByte(4)
	imgOK.WriteString("Loop")
	_ = binary.Write(&imgOK, binary.LittleEndian, int32(-1))
	imgOK.WriteByte(2)
	imgOK.WriteByte(3)
	imgOK.WriteString("ext")
	_ = binary.Write(&imgOK, binary.LittleEndian, int32(1))
	// #4: kind=2, OneShot, 1 frame
	imgOK.WriteByte(2)
	imgOK.WriteString("I4")
	imgOK.WriteByte(2)
	imgOK.WriteByte(1)
	imgOK.WriteByte(1)
	imgOK.WriteByte(7)
	imgOK.WriteString("OneShot")
	_ = binary.Write(&imgOK, binary.LittleEndian, int32(1))

	// First call with default loadExternalImage (nil) to cover default closure too.
	require.NoError(t, nox_thing_read_IMAG_415700(makeDiffMemFile(t, imgOK.Bytes())))
	fakeImg := &noxrender.Image{}
	loadExternalImage = func(typ byte, name string) *noxrender.Image {
		if name == "okx" {
			return fakeImg
		}
		return nil
	}
	require.NoError(t, nox_thing_read_IMAG_415700(makeDiffMemFile(t, imgOK.Bytes())))
	require.Len(t, nox_images_arr1_787156, 5)
	require.Equal(t, int8(-1), nox_images_arr1_787156[1].Field_25_0)
	require.Equal(t, int8(4), nox_images_arr1_787156[2].Field_25_0)

	// 6b. kind=2 unexpected anim type.
	var imgBadAnim bytes.Buffer
	_ = binary.Write(&imgBadAnim, binary.LittleEndian, uint32(1))
	imgBadAnim.WriteByte(2)
	imgBadAnim.WriteString("BA")
	imgBadAnim.WriteByte(2)
	imgBadAnim.WriteByte(1)
	imgBadAnim.WriteByte(1)
	imgBadAnim.WriteByte(4)
	imgBadAnim.WriteString("Nope")
	require.Error(t, nox_thing_read_IMAG_415700(makeDiffMemFile(t, imgBadAnim.Bytes())))

	// 7. Synthetic error paths in nox_read_things_alternative_4E2B60 and nox_xxx_parseThingBinClient_44C840_read_things.
	errDir := t.TempDir()
	diffSetDataDir(t, errDir)

	// 7a. openThings error for both server & client readers.
	closeThings()
	require.Error(t, s.nox_read_things_alternative_4E2B60())
	require.Error(t, nox_xxx_parseThingBinClient_44C840_read_things())

	runWithSynthThing := func(raw []byte, fn func() error) {
		closeThings()
		writeDiffEncryptedFile(t, filepath.Join(errDir, "thing.bin"), crypt.ThingBin, raw)
		err := fn()
		require.Error(t, err)
		closeThings()
	}

	// Server alternative reader error cases:
	// - WALL fail: cnt > 8
	var srvWallFail bytes.Buffer
	_ = binary.Write(&srvWallFail, binary.LittleEndian, uint32(0x57414C4C))
	_ = binary.Write(&srvWallFail, binary.LittleEndian, uint32(0))
	srvWallFail.WriteByte(1)
	srvWallFail.WriteByte('W')
	srvWallFail.Write(make([]byte, 14))
	srvWallFail.WriteByte(10) // cnt > 8 -> fail!
	srvWallFail.Write(make([]byte, 64))
	runWithSynthThing(srvWallFail.Bytes(), s.nox_read_things_alternative_4E2B60)

	// - FLOR fail: bad END marker
	var srvFlorFail bytes.Buffer
	_ = binary.Write(&srvFlorFail, binary.LittleEndian, uint32(0x464C4F52))
	_ = binary.Write(&srvFlorFail, binary.LittleEndian, uint32(0))
	srvFlorFail.WriteByte(1)
	srvFlorFail.WriteByte('F')
	srvFlorFail.Write(make([]byte, 12))
	srvFlorFail.Write([]byte{0, 0, 0, 0, 0, 0, 0})
	_ = binary.Write(&srvFlorFail, binary.LittleEndian, uint32(0x11223344)) // not END
	runWithSynthThing(srvFlorFail.Bytes(), s.nox_read_things_alternative_4E2B60)

	// - EDGE fail: flag == 1
	var srvEdgeFail bytes.Buffer
	_ = binary.Write(&srvEdgeFail, binary.LittleEndian, uint32(0x45444745))
	_ = binary.Write(&srvEdgeFail, binary.LittleEndian, uint32(0))
	srvEdgeFail.WriteByte(1)
	srvEdgeFail.WriteByte('E')
	srvEdgeFail.Write(make([]byte, 12))
	srvEdgeFail.WriteByte(1) // flag == 1 -> fail!
	srvEdgeFail.Write(make([]byte, 16))
	runWithSynthThing(srvEdgeFail.Bytes(), s.nox_read_things_alternative_4E2B60)

	// - THNG ReadThingSect error (truncated THNG)
	var srvThngSectErr bytes.Buffer
	_ = binary.Write(&srvThngSectErr, binary.LittleEndian, uint32(0x54484E47))
	srvThngSectErr.WriteByte(250) // truncated name
	runWithSynthThing(srvThngSectErr.Bytes(), s.nox_read_things_alternative_4E2B60)

	// - THNG ReadObjectType error (unknown XFER in valid THNG)
	var thBuf bytes.Buffer
	_ = binary.Write(&thBuf, binary.LittleEndian, uint32(0x54484E47))
	thBuf.WriteByte(4)
	thBuf.WriteString("BadT")
	xferAttr := "XFER = NoSuchXfer"
	thBuf.WriteByte(byte(len(xferAttr)))
	thBuf.WriteString(xferAttr)
	thBuf.WriteByte(0) // end of attrs
	_ = binary.Write(&thBuf, binary.LittleEndian, uint32(0))
	runWithSynthThing(thBuf.Bytes(), s.nox_read_things_alternative_4E2B60)

	// - CheckTypes error: valid THNG with Collide set and oversized EXTENT (2*R >= 85).
	var bigThing bytes.Buffer
	_ = binary.Write(&bigThing, binary.LittleEndian, uint32(0x54484E47))
	bigThing.WriteByte(4)
	bigThing.WriteString("BigT")
	for _, attr := range []string{"COLLIDE = DefaultCollide", "EXTENT = CIRCLE 100"} {
		bigThing.WriteByte(byte(len(attr)))
		bigThing.WriteString(attr)
	}
	bigThing.WriteByte(0) // end of attrs
	_ = binary.Write(&bigThing, binary.LittleEndian, uint32(0))
	runWithSynthThing(bigThing.Bytes(), s.nox_read_things_alternative_4E2B60)

	// Client reader error cases:
	// - WALL fail
	runWithSynthThing(wallErr.Bytes(), nox_xxx_parseThingBinClient_44C840_read_things)
	// - FLOR fail (unknown tile name)
	var cliFlorFail bytes.Buffer
	_ = binary.Write(&cliFlorFail, binary.LittleEndian, uint32(0x464C4F52))
	_ = binary.Write(&cliFlorFail, binary.LittleEndian, uint32(0))
	cliFlorFail.WriteByte(7)
	cliFlorFail.WriteString("NoTileX")
	cliFlorFail.Write(make([]byte, 32))
	runWithSynthThing(cliFlorFail.Bytes(), nox_xxx_parseThingBinClient_44C840_read_things)
	// - EDGE fail (unknown edge name)
	var cliEdgeFail bytes.Buffer
	_ = binary.Write(&cliEdgeFail, binary.LittleEndian, uint32(0x45444745))
	_ = binary.Write(&cliEdgeFail, binary.LittleEndian, uint32(0))
	cliEdgeFail.WriteByte(7)
	cliEdgeFail.WriteString("NoEdgeX")
	cliEdgeFail.Write(make([]byte, 32))
	runWithSynthThing(cliEdgeFail.Bytes(), nox_xxx_parseThingBinClient_44C840_read_things)
	// - THNG fail (truncated name -> ReadString8 EOF)
	var cliThngFail bytes.Buffer
	_ = binary.Write(&cliThngFail, binary.LittleEndian, uint32(0x54484E47))
	cliThngFail.WriteByte(250) // longer than remaining bytes
	runWithSynthThing(cliThngFail.Bytes(), nox_xxx_parseThingBinClient_44C840_read_things)

	// 8. TOC helpers: sub_42BF10, sub_42BFB0, sub_42C310, sub_42C2E0, sub_42C300, nox_xxx_objectTOCgetTT, sub_42BFE0, sub_4E3AD0.
	diffSetDataDir(t, dataDir)
	closeThings()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	diffLoadBinFilesNoAudio(t)
	require.NoError(t, s.nox_read_things_alternative_4E2B60())
	require.NoError(t, nox_xxx_parseThingBinClient_44C840_read_things())

	// nil TOC guards.
	nox_xxx_free_42BF80()
	sub_42C310(1, 7)
	require.Equal(t, uint16(0), sub_42C2E0(1))
	require.Equal(t, 0, nox_xxx_objectTOCgetTT(7))

	// sub_42BF10 with neither Host/Flag22 nor Client -> returns early (stays nil).
	noxflags.UnsetGame(noxflags.GameHost | noxflags.GameFlag22 | noxflags.GameClient)
	sub_42BF10()
	require.Nil(t, objectTypeCode16ByInd)

	// sub_42BF10 with GameClient only -> allocates Things.TypesCnt().
	noxflags.SetGame(noxflags.GameClient)
	sub_42BF10()
	require.NotNil(t, objectTypeCode16ByInd)
	// Calling again when non-nil returns early.
	sub_42BF10()

	// sub_42BFE0 with neither Host nor Flag22 -> returns early.
	sub_42BFE0()

	// sub_42BF10 with GameHost -> allocates server Types.Count().
	nox_xxx_free_42BF80()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	noxflags.UnsetGame(noxflags.GameFlag22 | noxflags.GameFlag23)
	sub_42BF10()
	require.Equal(t, s.Types.Count(), len(objectTypeCode16ByInd))

	sub_42C310(2, 42)
	require.Equal(t, uint16(42), sub_42C2E0(2))
	require.Equal(t, 2, nox_xxx_objectTOCgetTT(42))
	require.Equal(t, 0, nox_xxx_objectTOCgetTT(9999))

	// Build objects in List (with inventory + MonsterGenerator), Pending (with MonsterGenerator), MissileList, and Client List1.
	origObjsList := s.Objs.List
	origObjsPending := s.Objs.Pending
	origObjsMissiles := s.Objs.MissileList
	origCliList1 := c.Objs.List1
	t.Cleanup(func() {
		s.Objs.List = origObjsList
		s.Objs.Pending = origObjsPending
		s.Objs.MissileList = origObjsMissiles
		c.Objs.List1 = origCliList1
	})

	listObj := diffNewServerObj(s)
	listObj.TypeInd = 1
	listObj.ObjClass = object.ClassMonsterGenerator
	genUD, freeGenUD := alloc.New(server.MonsterGenUpdateData{})
	t.Cleanup(freeGenUD)
	listObj.UpdateData = unsafe.Pointer(genUD)
	invItem := diffNewServerObj(s)
	invItem.TypeInd = 2
	listObj.InvFirstItem = invItem
	genMon := diffNewServerObj(s)
	genMon.TypeInd = 3
	genMonItem := diffNewServerObj(s)
	genMonItem.TypeInd = 4
	genMon.InvFirstItem = genMonItem
	genUD.Field0[0] = genMon
	s.Objs.List = listObj

	pendObj := diffNewServerObj(s)
	pendObj.TypeInd = 5
	pendObj.ObjClass = object.ClassMonsterGenerator
	pendUD, freePendUD := alloc.New(server.MonsterGenUpdateData{})
	t.Cleanup(freePendUD)
	pendObj.UpdateData = unsafe.Pointer(pendUD)
	pendMon := diffNewServerObj(s)
	pendMon.TypeInd = 6
	pendUD.Field0[1] = pendMon
	s.Objs.Pending = pendObj

	misObj := diffNewServerObj(s)
	misObj.TypeInd = 7
	s.Objs.MissileList = misObj

	// Find a type where sub_4E3AD0(ind) == 0 && sub_4E3B80(ind) == true, and one where sub_4E3AD0(ind) == 1.
	saveMemmapBytes(t, 0x5D4594, 1563904, 4)
	*memmap.PtrUint32(0x5D4594, 1563904) = 0 // triggers PixieID cache init

	var staticVisInd, otherInd int
	for ind := 1; ind < s.Types.Count(); ind++ {
		if sub_4E3AD0(ind) == 0 && sub_4E3B80(ind) && staticVisInd == 0 {
			staticVisInd = ind
		}
		if sub_4E3AD0(ind) == 1 && otherInd == 0 {
			otherInd = ind
		}
	}
	require.NotZero(t, staticVisInd)
	require.Equal(t, 0, sub_4E3AD0(staticVisInd))
	require.True(t, sub_4E3B80(staticVisInd))
	require.Equal(t, 1, sub_4E3AD0(otherInd))

	dr1, freeDr1 := alloc.New(client.Drawable{})
	t.Cleanup(freeDr1)
	dr1.TypeIDVal = uint32(staticVisInd)
	dr2, freeDr2 := alloc.New(client.Drawable{})
	t.Cleanup(freeDr2)
	dr2.TypeIDVal = uint32(otherInd)
	dr1.NextPtr = dr2
	c.Objs.List1 = dr1

	sub_42BFE0()
	require.Greater(t, sub_42C300(), uint16(0))
	require.NotZero(t, sub_42C2E0(staticVisInd))
	require.NotZero(t, sub_42C2E0(1))
	require.NotZero(t, sub_42C2E0(6))
	require.NotZero(t, sub_42C2E0(7))
}

func TestDifferentialUnitMonsterCreateAndInit(t *testing.T) {
	s, c := setupDiffServerClient(t)
	dataDir := diffDataPath(t)
	diffSetDataDir(t, dataDir)
	diffLoadVideoBag(t, c)
	closeThings()
	t.Cleanup(func() {
		closeThings()
		nox_xxx_free_42BF80()
	})

	s.Walls.Init()
	t.Cleanup(s.Walls.Free)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeCoop)
	require.NoError(t, s.nox_read_things_alternative_4E2B60())
	require.NotZero(t, legacy.Nox_xxx_loadMonsterBin_517010())
	require.NotZero(t, legacy.Nox_xxx_monsterList_517520())

	newMonObj := func(typeInd int, sub object.SubClass) (*server.Object, *server.MonsterUpdateData) {
		obj := diffNewServerObj(s)
		obj.TypeInd = uint16(typeInd)
		obj.ObjClass = object.ClassMonster
		obj.ObjSubClass = sub
		h, freeH := alloc.New(server.HealthData{})
		t.Cleanup(freeH)
		h.Cur = 100
		h.Max = 100
		obj.HealthData = h
		ud, freeUD := alloc.New(server.MonsterUpdateData{})
		t.Cleanup(freeUD)
		obj.UpdateData = unsafe.Pointer(ud)
		mdef, freeMDef := alloc.New(server.MonsterDef{})
		t.Cleanup(freeMDef)
		mdef.MeleeAttackRange112 = 20
		ud.MonsterDef = mdef
		ud.Field338 = 0.8
		ud.Field332 = 0.5
		ud.Field333 = 7
		obj.SpeedBase = 2.0
		return obj, ud
	}

	// 1. nox_xxx_monsterCreateFn_54C480 with valid MonsterDef and nil MonsterDef.
	urchinID := 0
	for id := 1; id < s.Types.Count(); id++ {
		if legacy.Nox_xxx_monsterDefByTT_517560(id) != nil {
			urchinID = id
			break
		}
	}
	require.Greater(t, urchinID, 0)
	monUrchin, udUrchin := newMonObj(urchinID, 0)
	nox_xxx_monsterCreateFn_54C480(monUrchin)
	require.Equal(t, uint32(0xDEADFACE), udUrchin.Field0)
	require.NotNil(t, udUrchin.MonsterDef)

	// Shopkeeper + FemaleNPC branches in nox_xxx_monsterCreateFn_54C480.
	shopObj, udShop := newMonObj(1, object.SubClass(object.MonsterShopkeeper|object.MonsterFemaleNPC))
	shopInit, freeShopInit := alloc.New(server.ShopkeeperInitData{})
	t.Cleanup(freeShopInit)
	shopObj.InitData = unsafe.Pointer(shopInit)
	nox_xxx_monsterCreateFn_54C480(shopObj)
	require.InDelta(t, float32(1.0), shopInit.Field1716, 1e-4)
	require.InDelta(t, float32(0.33333), shopInit.Field1720, 1e-4)
	require.Equal(t, server.Color3{R: 210, G: 174, B: 121}, udShop.Color[0])

	// 2. objectMonsterInit for each special monster type:
	// 2a. CarnivorousPlant
	plantObj, plantUD := newMonObj(s.Types.CarnivorousPlantID(), 0)
	plantObj.Shape.Circle.R = 12
	objectMonsterInit(plantObj)
	require.InDelta(t, float32(42.0), plantUD.SightRange, 1e-3)
	require.Equal(t, uint32(ai.ACTION_INVALID), plantUD.AIAction340)

	// 2b. Rat
	ratObj, ratUD := newMonObj(s.Types.RatID(), 0)
	objectMonsterInit(ratObj)
	require.InDelta(t, float32(0.16), ratUD.Aggression, 1e-4)

	// 2c. FishSmall & FishBig
	fishS, _ := newMonObj(s.Types.FishSmallID(), 0)
	objectMonsterInit(fishS)
	fishB, _ := newMonObj(s.Types.FishBigID(), 0)
	objectMonsterInit(fishB)

	// 2d. GreenFrog
	frogObj, frogUD := newMonObj(s.Types.GreenFrogID(), 0)
	objectMonsterInit(frogObj)
	require.True(t, frogUD.StatusFlags.Has(object.MonStatusAlert))

	// 2e. NPC (mix of zero and non-zero colors + MonsterNPC speed branch)
	npcObj, npcUD := newMonObj(s.Types.NPCID(), object.SubClass(object.MonsterNPC))
	npcUD.Color[0] = server.Color3{R: 1, G: 2, B: 3}
	npcUD.AIAction340 = uint32(ai.ACTION_ESCORT)
	objectMonsterInit(npcObj)
	require.Equal(t, server.Color3{R: 1, G: 2, B: 3}, npcUD.Color[0])
	require.InDelta(t, float32(1.95), npcObj.SpeedBase, 1e-3)

	// 3. AIAction340 branches + flags + CanCast + dead flag (use generic typeInd=1 so special type switch doesn't overwrite AIAction340):
	// 3a. ACTION_FIGHT + h.Cur != h.Max + MonStatusAlwaysRun
	fightObj, fightUD := newMonObj(1, 0)
	fightObj.HealthData.Cur = 50
	fightUD.AIAction340 = uint32(ai.ACTION_FIGHT)
	fightUD.StatusFlags = object.MonStatusAlwaysRun
	objectMonsterInit(fightObj)
	require.True(t, fightUD.StatusFlags.Has(object.MonStatusRunning))

	// 3b. ACTION_ROAM with CanAttackAtWill == false
	roamObj, roamUD := newMonObj(1, 0)
	roamUD.AIAction340 = uint32(ai.ACTION_ROAM)
	roamUD.StatusFlags = 0
	objectMonsterInit(roamObj)

	// 3c. ACTION_ROAM with CanAttackAtWill == true (Aggression > 0.66) + HoldYourGround
	huntObj, huntUD := newMonObj(1, 0)
	huntUD.AIAction340 = uint32(ai.ACTION_ROAM)
	huntUD.StatusFlags = object.MonStatusCanCastSpells | object.MonStatusHoldYourGround
	huntUD.Aggression = 1.0
	objectMonsterInit(huntObj)
	require.Equal(t, float32(0), huntUD.FleeRange)

	// 3d. CanCast true without HoldYourGround -> FleeRange = 100, and default AIAction340 with AIStackInd < 0 and FlagDead
	castObj, castUD := newMonObj(1, 0)
	castObj.ObjFlags |= object.FlagDead
	castUD.AIAction340 = uint32(ai.ACTION_IDLE) // default case
	castUD.AIStackInd = -1
	castUD.StatusFlags = object.MonStatusCanCastSpells
	objectMonsterInit(castObj)
	require.Equal(t, float32(100), castUD.FleeRange)
	require.GreaterOrEqual(t, int(castUD.AIStackInd), 0)
}
