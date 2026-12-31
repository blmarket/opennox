package client

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

func makeMemFile(t *testing.T, raw []byte) *binfile.MemFile {
	t.Helper()
	var ptr unsafe.Pointer
	if len(raw) > 0 {
		buf, _ := alloc.Make([]byte{}, len(raw))
		copy(buf, raw)
		ptr = unsafe.Pointer(&buf[0])
	}
	mf := binfile.NewMemFile(ptr, len(raw))
	t.Cleanup(func() { mf.Free() })
	return mf
}

func appendStr8(b *bytes.Buffer, s string) {
	b.WriteByte(byte(len(s)))
	b.WriteString(s)
}

func appendU64Align(b *bytes.Buffer, v uint64) {
	if over := b.Len() % 8; over != 0 {
		b.Write(make([]byte, 8-over))
	}
	_ = binary.Write(b, binary.LittleEndian, v)
}

func TestDifferentialDrawableListsAndIndex2D(t *testing.T) {
	initTestSightMemmap(t)
	c := newTestClient(t, nil)

	c.InitDrawableLists()
	require.NotNil(t, c.DrawableQueue)
	require.NotNil(t, c.DrawableList2)
	require.NotNil(t, c.DrawableList3)
	require.NotNil(t, c.DrawableList4)
	require.NotNil(t, c.BackWalls)
	require.NotNil(t, c.FrontWalls)
	require.NotNil(t, c.WallsYyy)

	w := &server.Wall{X5: 3, Y6: 4}
	c.DrawListAppendWallYyy(w)
	require.Equal(t, []*server.Wall{w}, c.WallsYyy)

	c.FreeDrawableLists()
	require.Nil(t, c.DrawableQueue)
	require.Nil(t, c.WallsYyy)

	// LoadError flag.
	require.False(t, c.Objs.LoadError)
	c.Nox_xxx_spriteLoadError_4356E0()
	require.True(t, c.Objs.LoadError)

	// Pool allocation + exhaustion returns nil.
	c.Objs.Init(4)
	t.Cleanup(func() { c.Objs.Free() })
	d1 := c.Objs.New()
	d2 := c.Objs.New()
	d3 := c.Objs.New()
	d4 := c.Objs.New()
	require.NotNil(t, d1)
	require.NotNil(t, d2)
	require.NotNil(t, d3)
	require.NotNil(t, d4)
	require.Nil(t, c.Objs.New())

	// List1 & AllList1 & FirstList1 / FirstList2.
	d1.NetCode32 = 10
	d1.ObjClass = object.ClassMonster
	d2.NetCode32 = 20
	d2.ObjClass = 0x20000000 // static netcode bit
	d1.NextPtr = d2
	c.Objs.List1 = d1
	c.Objs.List2 = d2
	require.Same(t, d1, c.Objs.FirstList1())
	require.Same(t, d2, c.Objs.FirstList2())
	require.Equal(t, []*Drawable{d1, d2}, c.Objs.AllList1())

	// ByNetCode / Static / Dynamic (hit and miss).
	require.Same(t, d1, c.Objs.ByNetCode(10))
	require.Nil(t, c.Objs.ByNetCode(99))
	require.Same(t, d2, c.Objs.ByNetCode(0x8000|20))
	require.Nil(t, c.Objs.ByNetCode(0x8000|99))

	// IsPlayer.
	require.False(t, c.Objs.IsPlayer(d1))
	pl := c.Server.Players.NewRaw(0)
	pl.NetCodeVal = 10
	require.True(t, c.Objs.IsPlayer(d1))
	require.False(t, c.Objs.IsPlayer(d2))

	// List34Add & List34Delete (unflagged no-op, head, mid, tail).
	c.Objs.List34Delete(d1)
	c.Objs.List34Add(d1)
	c.Objs.List34Add(d2)
	c.Objs.List34Add(d3)
	require.Same(t, d3, c.Objs.list3)
	require.Same(t, d1, c.Objs.List4)
	c.Objs.List34Delete(d2) // middle
	c.Objs.List34Delete(d3) // head
	c.Objs.List34Delete(d1) // tail / last
	require.Nil(t, c.Objs.list3)
	require.Nil(t, c.Objs.List4)

	// List5Add & List5Delete (duplicate add, not-in delete, mid, head, tail).
	c.Objs.List5Delete(d1)
	c.Objs.List5Add(d1)
	c.Objs.List5Add(d1) // already in list
	c.Objs.List5Add(d2)
	c.Objs.List5Add(d3)
	require.Same(t, d3, c.Objs.FirstList5())
	c.Objs.List5Delete(d2) // middle (v2 != nil && v3 != nil)
	c.Objs.List5Delete(d1) // tail (v2 != nil && v3 == nil)
	c.Objs.List5Add(d2)
	c.Objs.List5Delete(d2) // head with next (v2 == nil && v4 != nil)
	c.Objs.List5Delete(d3) // last head (v2 == nil && v4 == nil)
	require.Nil(t, c.Objs.FirstList5())

	// List6Add & List6Delete.
	c.Objs.List6Delete(d1)
	c.Objs.List6Add(d1)
	c.Objs.List6Add(d2)
	c.Objs.List6Add(d3)
	c.Objs.List6Delete(d2) // mid
	c.Objs.List6Delete(d3) // head
	c.Objs.List6Delete(d1) // tail
	require.Nil(t, c.Objs.List6)

	// List8Add & FirstList8.
	c.Objs.List8Add(d1)
	c.Objs.List8Add(d2)
	require.Same(t, d2, c.Objs.FirstList8())
	require.Same(t, d1, d2.Field_106)
	require.Same(t, d2, d1.Field_107)

	// MinimapAdd & RemoveHealthBar & Nox_xxx_cliNextMinimapObj_459EC0.
	c.Objs.MinimapAdd(nil, 1)
	c.Objs.RemoveHealthBar(d1, 1) // unflagged no-op
	c.Objs.MinimapAdd(d1, 1)
	c.Objs.MinimapAdd(d1, 2) // already flagged: merges bit, returns early
	require.Equal(t, uint8(3), d1.Field_71_0)
	c.Objs.MinimapAdd(d2, 1)
	c.Objs.MinimapAdd(d3, 1)
	require.Same(t, d3, c.Objs.FirstMinimapList())

	// Duplicate in list without flag (the solo-map-in-arena guard).
	d2.ObjFlags &^= 0x80000000
	c.Objs.MinimapAdd(d2, 1)
	d2.ObjFlags |= 0x80000000

	// Partial removal keeps d1 on minimap list.
	c.Objs.RemoveHealthBar(d1, 1)
	require.Equal(t, uint8(2), d1.Field_71_0)
	require.NotZero(t, d1.ObjFlags&0x80000000)
	// Full removal: middle, head, tail.
	c.Objs.RemoveHealthBar(d2, 1)
	c.Objs.RemoveHealthBar(d3, 1)
	c.Objs.RemoveHealthBar(d1, 2)
	require.Nil(t, c.Objs.FirstMinimapList())

	// Self-loop panic guard in Nox_xxx_cliNextMinimapObj_459EC0.
	d4.Field_102 = d4
	require.Panics(t, func() { d4.Nox_xxx_cliNextMinimapObj_459EC0(d4) })
	d4.Field_102 = nil

	// TransparentDecay & DeadlineRemove.
	c.Objs.DeadlineRemove(d1) // deadline == 0 no-op
	c.Server.IncFrame()       // frame = 1
	c.Objs.TransparentDecay(d1, 20)
	c.Objs.TransparentDecay(d2, 10) // inserted at head (it.Field_88 == nil)
	c.Objs.TransparentDecay(d3, 15) // inserted in middle (it.Field_88 != nil)
	c.Objs.TransparentDecay(d4, 30) // appended at tail
	require.Same(t, d2, c.Objs.DeadlineList)
	// Re-adding d3 removes existing deadline first.
	c.Objs.TransparentDecay(d3, 5)
	require.Same(t, d3, c.Objs.DeadlineList)
	c.Objs.DeadlineRemove(d2) // middle
	c.Objs.DeadlineRemove(d3) // head
	c.Objs.DeadlineRemove(d4) // tail
	c.Objs.DeadlineRemove(d1) // last
	require.Nil(t, c.Objs.DeadlineList)

	// PlayerListAdd & PlayerListDelete.
	c.Objs.PlayerListAdd(d1)
	c.Objs.PlayerListAdd(d2)
	c.Objs.PlayerListAdd(d3)
	require.Same(t, d3, c.Objs.FirstPlayerList())
	require.Same(t, d2, d3.Field104())
	c.Objs.PlayerListDelete(d2) // mid
	c.Objs.PlayerListDelete(d3) // head
	c.Objs.PlayerListDelete(d1) // last
	require.Nil(t, c.Objs.FirstPlayerList())

	// AddIndex2D, Index2DRemove, EachInRect, Nox_xxx_updateSpritePosition_49AA90, Nox_xxx_cliDestroyObj_45A9A0.
	d1.SetPos(image.Pt(256, 256))
	d2.SetPos(image.Pt(256, 256))
	d3.SetPos(image.Pt(256, 256))
	c.Objs.AddIndex2D(d1)
	c.Objs.AddIndex2D(d2)
	c.Objs.AddIndex2D(d3) // cell order: d3 -> d2 -> d1
	// Remove middle (d2), then head (d3) by moving them.
	d2.SetPos(image.Pt(512, 512))
	c.Objs.AddIndex2D(d2)
	d3.SetPos(image.Pt(-128, 10)) // out of X bounds (xi == -1)
	c.Objs.AddIndex2D(d3)
	d4.SetPos(image.Pt(10, -128)) // out of Y bounds (yi == -1)
	c.Objs.AddIndex2D(d4)

	// EachInRect with nil callback and with out-of-bounds clamped rectangle.
	c.Objs.EachInRect(image.Rect(-500, -500, 10000, 10000), nil)
	var seen []*Drawable
	c.Objs.EachInRect(image.Rect(-500, -500, 10000, 10000), func(dr *Drawable) {
		seen = append(seen, dr)
	})
	require.ElementsMatch(t, []*Drawable{d1, d2}, seen)

	// UpdateSpritePosition in-bounds and out-of-bounds (clamps to 50,50 & adds to List34).
	d1.ObjFlags = 0x4
	c.Nox_xxx_updateSpritePosition_49AA90(d1, 300, 400)
	require.Equal(t, image.Pt(300, 400), d1.Pos())
	require.Equal(t, image.Pt(256, 256), d1.Point8())

	c.Nox_xxx_updateSpritePosition_49AA90(d1, 6000, 100)
	require.Equal(t, image.Pt(50, 50), d1.Pos())
	require.NotZero(t, d1.ObjFlags&0x400000)

	c.Nox_xxx_cliDestroyObj_45A9A0(d1)
	require.Zero(t, d1.ObjFlags&0x4)
}

func TestDifferentialDrawableMethodsAndExt(t *testing.T) {
	initTestSightMemmap(t)
	c := newTestClient(t, nil)
	c.Objs.Init(4)
	t.Cleanup(func() { c.Objs.Free() })

	var nilDr *Drawable
	require.Nil(t, nilDr.Client())
	require.Nil(t, nilDr.Next())
	require.False(t, nilDr.HasEnchant(server.ENCHANT_INVISIBLE))
	nilDr.SetLightColor(1, 2, 3)
	require.Nil(t, nilDr.TeamPtr())
	require.False(t, nilDr.HasTeam())
	nilDr.SetLightIntensity(10)
	require.Nil(t, nilDr.GetExt())
	require.Nil(t, nilDr.SetExt())
	bNil, err := nilDr.MarshalJSON()
	require.NoError(t, err)
	require.Equal(t, "null", string(bNil))

	dr := c.Objs.New()
	dr.NetCode32 = 77
	dr.PosVec = image.Pt(11, 22)
	dr.ZVal = 15
	dr.ZSizeMax = 40.5
	dr.Flags70Val = 0x55
	dr.TypeIDVal = 9
	dr.Buffs = 1 << uint(server.ENCHANT_INVISIBLE)
	dr.TeamVal.ID = 2

	require.Equal(t, unsafe.Pointer(dr), dr.C())
	require.Same(t, c, dr.Client())
	require.Equal(t, float32(40.5), dr.GetZSizeMax())
	require.Equal(t, uint(0x55), dr.Flags70())
	require.Equal(t, uint32(9), dr.Field27())
	require.Equal(t, uint32(77), dr.Field32())
	require.Equal(t, 15, dr.Z())
	require.True(t, dr.HasEnchant(server.ENCHANT_INVISIBLE))
	require.False(t, dr.HasEnchant(server.EnchantID(32)))
	require.NotNil(t, dr.TeamPtr())
	require.True(t, dr.HasTeam())
	dr.SetActive()
	require.True(t, dr.Flags().Has(object.FlagActive))

	// Unions.
	require.Panics(t, func() { dr.UnionItem() })
	dr.ObjClass = object.ClassWeapon
	require.NotNil(t, dr.UnionItem())
	require.NotNil(t, dr.UnionMonster())
	require.NotNil(t, dr.UnionEffect())
	require.NotNil(t, dr.UnionDoor())

	// Next, Field100.
	dr2 := c.Objs.New()
	dr.NextPtr = dr2
	dr.Field_100 = dr2
	require.Same(t, dr2, dr.Next())
	require.Same(t, dr2, dr.Field100())

	// CallDraw, CallClientUpdate, CallField115 (nil and non-nil).
	vp := c.Viewport()
	require.Equal(t, 0, dr.CallDraw(vp))
	require.Equal(t, 0, dr.CallClientUpdate(vp))
	dr.CallField115(vp)

	drawCb := NewDrawFunc("diffDraw", func(_ *noxrender.Viewport, _ *Drawable) int { return 7 })
	updCb := NewClientUpdateFunc("diffUpd", func(_ *noxrender.Viewport, _ *Drawable) int { return 11 })
	f115Called := false
	f115Cb := NewClientUpdateFunc("diff115", func(_ *noxrender.Viewport, _ *Drawable) int { f115Called = true; return 1 })
	dr.DrawFuncPtr = drawCb
	dr.ClientUpdateFuncPtr = updCb
	dr.Field_115 = f115Cb
	require.Equal(t, 7, dr.CallDraw(vp))
	require.Equal(t, 11, dr.CallClientUpdate(vp))
	dr.CallField115(vp)
	require.True(t, f115Called)

	// HasFX.
	require.False(t, dr.HasFX(5))
	dr.Field_114 = &DrawableFX{Field0: 3, Next: &DrawableFX{Field0: 5}}
	require.True(t, dr.HasFX(5))
	require.False(t, dr.HasFX(9))

	// SetFrameMB.
	dr.ObjClass = object.ClassMonster
	dr.ObjSubClass = 0x40000
	dr.AnimInd = 8
	dr.AnimFrameSlave = 1
	dr.SetFrameMB(99) // blocked by monster+subclass+animInd==8
	require.Equal(t, uint32(1), dr.AnimFrameSlave)
	dr.AnimInd = 2
	dr.SetFrameMB(99)
	require.Equal(t, uint32(1), dr.Field_78)
	require.Equal(t, uint32(99), dr.AnimFrameSlave)

	// SetLightColor, SetLightIntensity, LightRadius.
	dr.SetLightColor(10, 20, 30)
	require.Equal(t, uint32(2), dr.LightFlags)
	require.Equal(t, noxrender.RGB{R: 10, G: 20, B: 30}, dr.LightColor)
	require.Equal(t, 0, LightRadius(1.0))
	rMid := LightRadius(10.0)
	rHigh := LightRadius(40.0) // clamps intens2 to 31.0
	require.Greater(t, rMid, 0)
	require.Greater(t, rHigh, rMid)
	dr.SetLightIntensity(100.0) // clamps to 63.0
	require.Equal(t, float32(63.0), dr.LightIntensity)
	require.Greater(t, dr.LightIntensityRad, uint32(0))

	// MarshalJSON non-nil.
	dataJSON, err := dr.MarshalJSON()
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(dataJSON, &decoded))
	require.Equal(t, float64(77), decoded["netcode"])

	// Ext map: SetByNetCode, GetByNetCode, Attach, Delete, GetExt, SetExt.
	dr.NetCode32 = 123
	dr.ObjClass = 0
	c.Objs.List1 = dr
	dr.NextPtr = nil
	require.Nil(t, dr.GetExt())
	c.Objs.Ext.Attach(dr) // no entry yet -> no-op
	extData := c.Objs.Ext.SetByNetCode(123)
	require.NotNil(t, extData)
	extData.DisplayName = "Sword"
	extData.DisplayNameColor = color.RGBA{R: 255, A: 255}
	require.Same(t, extData, c.Objs.Ext.GetByNetCode(123))
	require.Same(t, extData, dr.GetExt().Data)

	dr2.NetCode32 = 123
	c.Objs.Ext.Attach(dr2)
	require.Same(t, extData, dr2.GetExt().Data)
	c.Objs.Ext.Delete(dr)
	require.Nil(t, c.Objs.Ext.GetByNetCode(123))

	// LinkType (box shape, negative intensity, LightFlags==0, item class) & DrawableLinkThing.
	typ := &ObjectType{
		HWidth:         10,
		HHeight:        12,
		ObjClass:       object.ClassArmor,
		ShapeKind:      uint16(server.ShapeKindBox),
		ShapeW:         20,
		ShapeH:         30,
		LightIntensity: -8.0,
		Lifetime:       25,
	}
	dr.LinkType(5, typ)
	require.Equal(t, uint32(1), dr.Field_43)
	require.Equal(t, uint32(1), dr.LightFlags)
	require.Equal(t, noxrender.RGB{R: 255, G: 255, B: 255}, dr.LightColor)
	require.Equal(t, int16(-1), dr.UnionItem().Field_112_0)
	require.Equal(t, int16(-1), dr.UnionItem().Field_112_2)

	// DrawableLinkThing miss & hit (with lifetime).
	c.Things.Nox_things_free_44C580_B()
	require.Equal(t, 0, c.DrawableLinkThing(dr, 1))
	var tb bytes.Buffer
	appendStr8(&tb, "MyPotion")
	appendStr8(&tb, "LIFETIME = 12")
	appendStr8(&tb, "")
	require.NoError(t, c.Things.ReadType(makeMemFile(t, tb.Bytes()), make([]byte, 256)))
	require.Equal(t, 1, c.DrawableLinkThing(dr, 1))
	require.NotZero(t, dr.Deadline)
}

type bogusExtent struct {
	things.Extent
}

func TestDifferentialObjectTypesAndDrawFuncs(t *testing.T) {
	// Save & restore global registries and seams.
	origDrawFuncs := make(map[string]*thingsDraw, len(drawFuncs))
	for k, v := range drawFuncs {
		origDrawFuncs[k] = v
	}
	origThingParse := make(map[string]ThingFieldFunc, len(clientThingParseFuncs))
	for k, v := range clientThingParseFuncs {
		origThingParse[k] = v
	}
	origDefault := ThingDrawDefault
	origParseExtent := parseExtent
	t.Cleanup(func() {
		drawFuncs = origDrawFuncs
		clientThingParseFuncs = origThingParse
		ThingDrawDefault = origDefault
		parseExtent = origParseExtent
	})

	// NewDrawFunc & NewClientUpdateFunc nil panics.
	require.Panics(t, func() { NewDrawFunc("nil", nil) })
	require.Panics(t, func() { NewClientUpdateFunc("nil", nil) })

	// RegisterDraw & duplicate panic & DrawableDataKind.
	d1 := NewDrawFunc("DiffDrawA", func(_ *noxrender.Viewport, _ *Drawable) int { return 1 })
	d2 := NewDrawFunc("DiffDrawB", func(_ *noxrender.Viewport, _ *Drawable) int { return 2 })
	dUnreg := NewDrawFunc("DiffDrawUnreg", func(_ *noxrender.Viewport, _ *Drawable) int { return 3 })
	RegisterDraw("DiffDrawA", d1, 42, func(obj *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		obj.Field_60 = 77
		return nil
	})
	RegisterDraw("DiffDrawErr", d2, 43, func(obj *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		return errors.New("parse boom")
	})
	require.Panics(t, func() { RegisterDraw("DiffDrawA", d1, 1, nil) })
	require.Equal(t, 0, DrawableDataKind(nil))
	require.Equal(t, 42, DrawableDataKind(d1))
	require.Equal(t, 0, DrawableDataKind(dUnreg))

	// RegisterThingParse & duplicate panic.
	RegisterThingParse("DIFFCUSTOM", func(typ *ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		typ.Field_7e = 99
		return nil
	})
	require.Panics(t, func() { RegisterThingParse("DIFFCUSTOM", nil) })

	c := newTestClient(t, nil)
	c.Things.Nox_things_free_44C580_B()
	t.Cleanup(func() { c.Things.Nox_things_free_44C580_B() })

	// Nil ObjectType methods.
	var nilTyp *ObjectType
	require.Equal(t, "", nilTyp.ID())
	require.Equal(t, 0, nilTyp.Index())
	require.Equal(t, "", (&ObjectType{}).ID())
	require.Nil(t, c.Things.TypeByInd(0))
	require.Nil(t, c.Things.TypeByInd(99))
	require.Equal(t, 1, c.Things.TypesCnt())

	// ReadType error when MemFile has truncated ID string.
	require.Error(t, c.Things.ReadType(makeMemFile(t, []byte{5}), nil))

	// Build a comprehensive thing stream exercising every attribute, valid + invalid values, and EOF.
	var b bytes.Buffer
	appendStr8(&b, "HeroSword")
	appendStr8(&b, "UNKNOWN_ATTR = foo")
	appendStr8(&b, "CLASS = WEAPON")
	appendStr8(&b, "CLASS = NOT_A_CLASS")
	appendStr8(&b, "SUBCLASS = HEAVY")
	appendStr8(&b, "SUBCLASS = NOT_A_SUBCLASS")
	appendStr8(&b, "FLAGS = ENABLED")
	appendStr8(&b, "FLAGS = NOT_A_FLAG")
	appendStr8(&b, "EXTENT = BAD")
	appendStr8(&b, "EXTENT = NULL")
	appendStr8(&b, "EXTENT = CENTER")
	appendStr8(&b, "EXTENT = CIRCLE 12")
	appendStr8(&b, "EXTENT = BOX 20 30")
	appendStr8(&b, "LIGHTINTENSITY = bad")
	appendStr8(&b, "LIGHTINTENSITY = 14.5")
	appendStr8(&b, "Z = bad")
	appendStr8(&b, "Z = 8")
	appendStr8(&b, "ZSIZE = onlyone")
	appendStr8(&b, "ZSIZE = bad 10")
	appendStr8(&b, "ZSIZE = 5 bad")
	appendStr8(&b, "ZSIZE = 25 10") // max < min clamps max = min
	appendStr8(&b, "ZSIZE = 5 20")
	appendStr8(&b, "SIZE = onlyone")
	appendStr8(&b, "SIZE = bad 10")
	appendStr8(&b, "SIZE = 10 bad")
	appendStr8(&b, "SIZE = 24 32")
	appendStr8(&b, "MENUICON")
	_ = binary.Write(&b, binary.LittleEndian, int32(55))
	appendStr8(&b, "MENUICON")
	_ = binary.Write(&b, binary.LittleEndian, int32(-1))
	b.WriteByte(2)
	appendStr8(&b, "icon.pcx")
	appendStr8(&b, "LIGHTCOLOR = 10 20")
	appendStr8(&b, "LIGHTCOLOR = x 20 30")
	appendStr8(&b, "LIGHTCOLOR = 10 y 30")
	appendStr8(&b, "LIGHTCOLOR = 10 20 z")
	appendStr8(&b, "LIGHTCOLOR = 300 400 500") // clamps to 255
	appendStr8(&b, "AUDIOLOOP = FireLoop")
	appendStr8(&b, "LIFETIME = bad")
	appendStr8(&b, "LIFETIME = 100")
	appendStr8(&b, "WEIGHT = bad")
	appendStr8(&b, "WEIGHT = 15")
	appendStr8(&b, "HEALTH = bad")
	appendStr8(&b, "HEALTH = 250")
	appendStr8(&b, "DIFFCUSTOM = yes")
	// DRAW: unsupported, erroring parser, and working parser.
	appendStr8(&b, "DRAW")
	appendStr8(&b, "NoSuchDraw")
	appendU64Align(&b, 0)
	appendStr8(&b, "DRAW")
	appendStr8(&b, "DiffDrawErr")
	appendU64Align(&b, 0)
	appendStr8(&b, "DRAW")
	appendStr8(&b, "DiffDrawA")
	appendU64Align(&b, 0)
	// End with EOF (no empty terminator) to cover io.EOF in parseThing.

	require.NoError(t, c.Things.ReadType(makeMemFile(t, b.Bytes()), make([]byte, 256)))
	typ := c.Things.TypeByID("herosword")
	require.NotNil(t, typ)
	require.Equal(t, unsafe.Pointer(typ), typ.C())
	require.Equal(t, "HeroSword", typ.ID())
	require.Equal(t, 1, typ.Index())
	require.Equal(t, 1, c.Things.IndByID("HeroSword"))
	require.Same(t, typ, c.Things.TypeByInd(1))
	require.Equal(t, uint8(12), typ.HWidth)
	require.Equal(t, uint8(16), typ.HHeight)
	require.Equal(t, noxrender.RGB{R: 255, G: 255, B: 255}, typ.LightColor)
	require.Equal(t, float32(5), typ.ZSizeMin)
	require.Equal(t, float32(20), typ.ZSizeMax)
	require.Equal(t, int32(100), typ.Lifetime)
	require.Equal(t, uint8(15), typ.Weight)
	require.Equal(t, uint16(250), typ.Health)
	require.Equal(t, uint16(99), typ.Field_7e)
	require.Equal(t, uint32(77), typ.Field_60)
	require.Same(t, d1, typ.DrawFunc)
	require.NotNil(t, typ.PrettyName)
	require.NotNil(t, typ.Desc)

	// Truncated string in parseThing triggers non-EOF error branch (io.ErrUnexpectedEOF),
	// and length byte with 0 trailing bytes triggers io.EOF branch.
	var bTrunc bytes.Buffer
	appendStr8(&bTrunc, "TruncObj")
	bTrunc.WriteByte(50) // claims 50 bytes, only 3 follow -> io.ErrUnexpectedEOF
	bTrunc.WriteString("abc")
	require.NoError(t, c.Things.ReadType(makeMemFile(t, bTrunc.Bytes()), nil))
	require.NotNil(t, c.Things.TypeByID("TruncObj"))

	var bEOF bytes.Buffer
	appendStr8(&bEOF, "EOFObj")
	bEOF.WriteByte(5) // claims 5 bytes, 0 follow -> io.EOF
	require.NoError(t, c.Things.ReadType(makeMemFile(t, bEOF.Bytes()), nil))
	require.NotNil(t, c.Things.TypeByID("EOFObj"))

	// Unsupported Extent concrete type via parseExtent seam.
	parseExtent = func(string) (things.Extent, error) { return bogusExtent{}, nil }
	err := clientThingParseFuncs["EXTENT"](typ, nil, "BOGUS", nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unsupported shape type")
}
