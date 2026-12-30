package legacy

import (
	"reflect"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestUnitPlayerInfo(t *testing.T) {
	obj, ud, pl := newTestPlayerUnit(t)
	pl.set8(2064, 7)     // PlayerInd
	pl.set32(2164, 1234) // GoldVal
	pl.set32(2239, 42)   // Info().Field2239()
	pl.set8(2251, 2)     // PlayerClass()
	pl.set32(3604, 0)    // Field3604
	pl.set32(3600, 0)    // Field3600

	got := unitPlayerInfo((*server.Object)(obj.ptr(0)))
	require.NotNil(t, got)
	require.Equal(t, pl.ptr(0), got.C())
	require.Equal(t, byte(7), got.PlayerInd)
	require.Equal(t, uint32(1234), got.GoldVal)
	require.Equal(t, uint32(42), got.Info().Field2239())
	require.Equal(t, uint8(2), uint8(got.PlayerClass()))
	require.Equal(t, int32(1234), ctest_nox_xxx_playerGetGold_4FA6B0((*server.Object)(intPtr(obj.addr(0)))))
	require.Equal(t, int8(2), ctest_getPlayerClassFromObjPtr((*server.Object)(intPtr(obj.addr(0)))))

	// Verify C boundary reinterpretation via .C() in sub_4E7540.
	s := newTestServer(t)
	s.SetFrame(999)
	obj2, _, pl2 := newTestPlayerUnit(t)
	obj.set32(8, 4)  // ClassPlayer
	obj2.set32(8, 4) // ClassPlayer
	pl2.set8(2064, 11)
	sub_4E7540((*nox_object_t)(obj.ptr(0)), (*nox_object_t)(obj2.ptr(0)))
	got2 := unitPlayerInfo((*server.Object)(obj2.ptr(0)))
	require.Equal(t, uint32(7), got2.Field3604)
	require.Equal(t, uint32(999), (*playerField3608_40)(got2.C()).Field3608)
	require.Equal(t, uint32(1), got2.Field3600)

	// Nil player pointer inside PlayerUpdateData returns nil.
	ud.set32(276, 0)
	require.Nil(t, unitPlayerInfo((*server.Object)(obj.ptr(0))))
}

func TestObjectTypeByIndHealthData(t *testing.T) {
	s := newTestServer(t)
	s.FreeObjectTypes()

	hp := 175
	require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "NoHealthThing"}))
	require.NoError(t, s.Types.ReadObjectType(&things.Thing{Name: "HealthyThing", Health: &hp}))

	noHPType := s.Types.ByID("NoHealthThing")
	require.NotNil(t, noHPType)
	hpType := s.Types.ByID("HealthyThing")
	require.NotNil(t, hpType)

	// Missing / out-of-range indices return nil.
	require.Nil(t, nox_xxx_objectTypeByIndHealthData(0))
	require.Nil(t, nox_xxx_objectTypeByIndHealthData(-1))
	require.Nil(t, nox_xxx_objectTypeByIndHealthData(9999))

	// Valid type without HealthData returns nil.
	require.Nil(t, nox_xxx_objectTypeByIndHealthData(noHPType.Ind()))

	// Valid type with HealthData returns exact *server.HealthData pointer and values.
	got := nox_xxx_objectTypeByIndHealthData(hpType.Ind())
	require.NotNil(t, got)
	require.Same(t, hpType.Health(), got)
	require.Equal(t, unsafe.Pointer(hpType.Health()), unsafe.Pointer(got))
	require.Equal(t, uint16(175), got.Cur)
	require.Equal(t, uint16(175), got.Max)
	var _ *server.HealthData = got
}

func TestGoBoolPredicates(t *testing.T) {
	// 1. Game flags predicate returns Go bool.
	setGameFlags(t, 0)
	var b bool
	b = nox_common_gameFlags_check_40A5C0(0x10)
	require.False(t, b)
	noxflags.SetGame(noxflags.GameFlag(0x10 | 0x40))
	require.True(t, nox_common_gameFlags_check_40A5C0(0x10))
	require.True(t, nox_common_gameFlags_check_40A5C0(0x40))
	require.True(t, nox_common_gameFlags_check_40A5C0(0x50))
	require.False(t, nox_common_gameFlags_check_40A5C0(0x20))
	noxflags.UnsetGame(noxflags.GameFlag(0x10))
	require.False(t, nox_common_gameFlags_check_40A5C0(0x10))
	require.True(t, nox_common_gameFlags_check_40A5C0(0x50))

	// 2. Engine flags predicate returns Go bool.
	origEng := noxflags.GetEngine()
	t.Cleanup(func() {
		noxflags.UnsetEngine(^noxflags.EngineFlag(0))
		noxflags.SetEngine(origEng)
	})
	noxflags.UnsetEngine(^noxflags.EngineFlag(0))
	b = nox_common_getEngineFlag(0x8)
	require.False(t, b)
	noxflags.SetEngine(noxflags.EngineFlag(0x8 | 0x20))
	require.True(t, nox_common_getEngineFlag(0x8))
	require.True(t, nox_common_getEngineFlag(0x28))
	require.False(t, nox_common_getEngineFlag(0x4))

	// 3. Gameplay flags predicate returns Go bool.
	origGP := noxflags.GetGamePlay()
	t.Cleanup(func() {
		noxflags.UnsetGamePlay(^noxflags.GameplayFlag(0))
		noxflags.SetGamePlay(origGP)
	})
	noxflags.UnsetGamePlay(^noxflags.GameplayFlag(0))
	b = nox_xxx_CheckGameplayFlags_417DA0(4)
	require.False(t, b)
	noxflags.SetGamePlay(noxflags.GameplayFlag(4 | 16))
	require.True(t, nox_xxx_CheckGameplayFlags_417DA0(4))
	require.True(t, nox_xxx_CheckGameplayFlags_417DA0(20))
	require.False(t, nox_xxx_CheckGameplayFlags_417DA0(2))

	// 4. Spell predicates return Go bool and preserve nil/invalid handling.
	s := newTestServer(t)
	defs := setTestSpells(t, s, spell.SPELL_FIREBALL, spell.SPELL_BLINK)
	defs[spell.SPELL_FIREBALL].Def.Flags = things.SpellClassWizard | things.SpellOffensive
	defs[spell.SPELL_FIREBALL].Valid = true
	defs[spell.SPELL_FIREBALL].Enabled = true
	defs[spell.SPELL_BLINK].Def.Flags = things.SpellClassConjurer
	defs[spell.SPELL_BLINK].Valid = false
	defs[spell.SPELL_BLINK].Enabled = false

	b = nox_xxx_spellHasFlags_424A50(int(spell.SPELL_FIREBALL), int(things.SpellOffensive))
	require.True(t, b)
	require.False(t, nox_xxx_spellHasFlags_424A50(int(spell.SPELL_FIREBALL), int(things.SpellClassConjurer)))
	require.False(t, nox_xxx_spellHasFlags_424A50(0, int(things.SpellOffensive)))
	require.False(t, nox_xxx_spellHasFlags_424A50(999, int(things.SpellOffensive)))

	b = nox_xxx_spellIsValid_424B50(int(spell.SPELL_FIREBALL))
	require.True(t, b)
	require.False(t, nox_xxx_spellIsValid_424B50(int(spell.SPELL_BLINK)))
	require.False(t, nox_xxx_spellIsValid_424B50(0))

	b = nox_xxx_spellIsEnabled_424B70(int(spell.SPELL_FIREBALL))
	require.True(t, b)
	require.False(t, nox_xxx_spellIsEnabled_424B70(int(spell.SPELL_BLINK)))
	require.False(t, nox_xxx_spellIsEnabled_424B70(0))
}

func TestBool2Cint(t *testing.T) {
	require.Equal(t, int32(0), int32(bool2Cint(false)))
	require.Equal(t, int32(1), int32(bool2Cint(true)))

	// Verify overlapping bool predicate + bool2Cint site in nox_xxx_rateUpdate_40A6D0.
	rate := cmemmap(0x587000, 4728, 4).restored(t)
	rate.set32(0, 1)
	setGameFlags(t, 0)
	require.Equal(t, int32(0), ctest_nox_xxx_rateUpdate_40A6D0(2))
	require.Equal(t, uint32(2), rate.u32(0))
	require.Equal(t, int32(2), ctest_nox_xxx_rateUpdate_40A6D0(2))
}

func TestServerSettingsAdapter(t *testing.T) {
	raw := cmemmap(0x5D4594, 371516, int(unsafe.Sizeof(server.Settings{}))).restored(t)

	s := getServerSettings()
	require.NotNil(t, s)
	require.Equal(t, memmap.PtrOff(0x5D4594, 371516), unsafe.Pointer(s))
	require.Equal(t, sub_416640(), unsafe.Pointer(s))
	require.Equal(t, ctest_sub_416640(), unsafe.Pointer(s))

	s.Flags100 = 0xFF
	s.Field52 = 7
	require.Equal(t, uint8(0xFF), raw[unsafe.Offsetof(s.Flags100)])
	require.Equal(t, uint8(7), raw[unsafe.Offsetof(s.Field52)])

	ret := ctest_sub_4169F0()
	require.Equal(t, unsafe.Pointer(s), ret)
	require.Equal(t, server.ServerFlags(0xEF), s.Flags100)
}

func TestGuiCreatureGetName(t *testing.T) {
	guide := cmemmap(0x5D4594, 740076, 28*42).restored(t)
	for i := range guide {
		guide[i] = 0
	}

	// Out of range indices always return nil / 0.
	for _, idx := range []int{-5, 0, 41, 100} {
		require.Nil(t, guiCreatureGetName(idx))
		require.Equal(t, int32(0), ctest_nox_xxx_guiCreatureGetName_427240(int32(idx)))
	}

	name1, free1 := alloc.CString16("Urchin")
	defer free1()
	name40, free40 := alloc.CString16("Hecubah")
	defer free40()

	// Entry 1: missing flag (+4 == 0) returns nil / 0 even when name pointer is present.
	guide.set32(28*1+0, uint32(uintptr(unsafe.Pointer(name1))))
	guide.set32(28*1+4, 0)
	require.Nil(t, guiCreatureGetName(1))
	require.Equal(t, int32(0), ctest_nox_xxx_guiCreatureGetName_427240(1))

	// Entry 1 enabled: both typed Go accessor and C export return exact native address.
	guide.set32(28*1+4, 1)
	got1 := guiCreatureGetName(1)
	require.Equal(t, unsafe.Pointer(name1), unsafe.Pointer(got1))
	require.Equal(t, "Urchin", GoWString(got1))
	require.Equal(t, int32(uintptr(unsafe.Pointer(name1))), ctest_nox_xxx_guiCreatureGetName_427240(1))

	// Upper boundary entry 40 enabled.
	guide.set32(28*40+0, uint32(uintptr(unsafe.Pointer(name40))))
	guide.set32(28*40+4, 1)
	got40 := guiCreatureGetName(40)
	require.Equal(t, unsafe.Pointer(name40), unsafe.Pointer(got40))
	require.Equal(t, "Hecubah", GoWString(got40))
	require.Equal(t, int32(uintptr(unsafe.Pointer(name40))), ctest_nox_xxx_guiCreatureGetName_427240(40))
}

func TestModifGetDescById(t *testing.T) {
	s := newTestServer(t)

	m1mem := newCmem(t, int(unsafe.Sizeof(server.ModifierEff{})))
	m2mem := newCmem(t, int(unsafe.Sizeof(server.ModifierEff{})))
	n1 := newCstr(t, "TestModOne")
	n2 := newCstr(t, "TestModTwo")
	m1mem.setPtr(0, n1)
	m1mem.set32(4, 12)
	m1mem.setPtr(136, m2mem)
	m2mem.setPtr(0, n2)
	m2mem.set32(4, 34)

	typesField := reflect.ValueOf(&s.Modif).Elem().FieldByName("types")
	typesVal := reflect.NewAt(typesField.Type(), unsafe.Pointer(typesField.UnsafeAddr())).Elem()
	old0 := typesVal.Index(0).Interface()
	t.Cleanup(func() { typesVal.Index(0).Set(reflect.ValueOf(old0)) })
	m1 := (*server.ModifierEff)(m1mem.ptr(0))
	m2 := (*server.ModifierEff)(m2mem.ptr(0))
	typesVal.Index(0).Set(reflect.ValueOf(m1))

	// Invalid / sentinel IDs return nil on both typed and raw paths.
	require.Nil(t, modifGetDescById(255))
	require.Nil(t, nox_xxx_modifGetDescById_413330(255))
	require.Nil(t, modifGetDescById(99))
	require.Nil(t, nox_xxx_modifGetDescById_413330(99))

	// Valid IDs return identical pointer identity across typed and raw adapters.
	got1 := modifGetDescById(12)
	require.Same(t, m1, got1)
	require.Equal(t, 12, got1.Index())
	require.Equal(t, got1.C(), nox_xxx_modifGetDescById_413330(12))

	got2 := modifGetDescById(34)
	require.Same(t, m2, got2)
	require.Equal(t, 34, got2.Index())
	require.Equal(t, got2.C(), nox_xxx_modifGetDescById_413330(34))
}

func TestGameFrameAndFPS(t *testing.T) {
	s := newTestServer(t)
	for _, tc := range []struct {
		frame uint32
		fps   uint32
	}{
		{0, 0},
		{1, 30},
		{123456, 60},
		{0xFFFFFFFF, 0x80000001},
	} {
		s.SetFrame(tc.frame)
		s.SetTickRate(tc.fps)
		var gotFrame uint32 = gameFrame()
		var gotFPS uint32 = gameFPS()
		require.Equal(t, tc.frame, gotFrame)
		require.Equal(t, tc.fps, gotFPS)
	}
}

func TestColorRGB4344A0(t *testing.T) {
	for _, tc := range [][3]int{
		{0, 0, 0},
		{255, 255, 255},
		{255, 0, 0},
		{0, 255, 0},
		{0, 0, 255},
		{144, 104, 64},
		{256, -1, 511},
	} {
		var got uint32 = nox_color_rgb_4344A0(tc[0], tc[1], tc[2])
		want := noxcolor.RGB5551Color(byte(tc[0]), byte(tc[1]), byte(tc[2])).Color32()
		require.Equal(t, want, got)
	}
}

func TestObjectTypeIndByIDC(t *testing.T) {
	s := newTestServer(t)
	setTestTypes(t, s, "Wolf", "Sword", "Gold")

	for _, name := range []string{"Wolf", "Sword", "Gold", "MissingType", ""} {
		cstr := internCStr(name)
		want := s.Types.IndByID(name)
		require.Equal(t, want, nox_xxx_getNameId_4E3AA0(cstr))
		var got uint32 = objectTypeIndByIDC(cstr)
		require.Equal(t, uint32(want), got)
	}
	require.Equal(t, uint32(0), objectTypeIndByIDC(nil))
}

func TestThingTypeIndByIDC(t *testing.T) {
	s := newTestServer(t)
	tg := newTestGUI(t)
	cl := &client.Client{GUI: tg.g, Server: s}
	t.Cleanup(cl.Things.Nox_things_free_44C580_B)
	setThingTypes247(t, cl, []string{"Glyph", "BlueSpark", "Polyp"})

	oldClient := GetClient
	GetClient = func() Client { return &testClient{c: cl} }
	t.Cleanup(func() { GetClient = oldClient })

	for _, name := range []string{"Glyph", "BlueSpark", "Polyp", "glyph", "NoSuchThing", ""} {
		cstr := internCStr(name)
		want := cl.Things.IndByID(name)
		require.Equal(t, want, nox_xxx_getTTByNameSpriteMB_44CFC0(cstr))
		var got uint32 = thingTypeIndByIDC(cstr)
		require.Equal(t, uint32(want), got)
	}
	require.Equal(t, uint32(0), thingTypeIndByIDC(nil))
}
